// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:dogsled,godoclint,gosec,maintidx // Names and fixtures are the specification.
package running

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

const (
	first  = "/nix/store/a"
	lock   = "guard"
	place  = "run/monad-boot"
	second = "/nix/store/b"
)

func TestAVersionBroughtBackCountsAsStarted(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	link := filepath.Join(root, booted)

	failure := errors.Join(os.MkdirAll(filepath.Dir(link), private), os.Symlink(first, link))
	if failure != nil {
		t.Fatal(failure)
	}

	for _, want := range []string{first, second} {
		version, err := Started(root)
		if version != want || err != nil {
			t.Errorf("%s started, not %s: %v", version, want, err)
		}

		err = Return(root, second)
		if err != nil {
			t.Fatal(err)
		}
	}
}

func TestTheGuardIsSeenAsLongAsItLives(t *testing.T) {
	t.Parallel()

	root, before := t.TempDir(), Now()
	alone(t, root)

	guard, err := Hold(root)

	err = errors.Join(err, guard.See(first), guard.See(second), guard.See(second))
	if err != nil {
		t.Fatal(err)
	}

	version, since, err := Watched(root)
	if version != second || since <= before || since >= Now() || err != nil {
		t.Errorf("while the guard lives: %s since %s, %v", version, since, err)
	}

	err = guard.See(second)

	_, again, againErr := Watched(root)
	if again != since || errors.Join(err, againErr) != nil {
		t.Errorf("seen again, it runs since %s, not %s: %v, %v", again, since, err, againErr)
	}

	_, err = Hold(root)
	if !errors.Is(err, syscall.EWOULDBLOCK) {
		t.Errorf("a second guard: %v", err)
	}

	other, err := os.Open(filepath.Join(root, place, lock))

	err = errors.Join(err, guard.file.Close(), syscall.Flock(int(other.Fd()), syscall.LOCK_SH))
	if err != nil {
		t.Fatal(err)
	}

	alone(t, root)
}

func TestAGuardThatHasNotLookedYetIsNoGuardThatDied(t *testing.T) {
	t.Parallel()

	root := t.TempDir()

	guard, err := Hold(root)
	if err != nil {
		t.Fatal(err)
	}

	version, since, err := Watched(root)
	if version != "" || since != 0 || !errors.Is(err, ErrUnseen) {
		t.Errorf("before it looks: %q since %s, %v", version, since, err)
	}

	runtime.KeepAlive(guard)
}

func TestEachVersionSeenIsKnownWithNoRecordToo(t *testing.T) {
	t.Parallel()

	guard := &Record{}

	for _, version := range []string{first, second} {
		if guard.Saw(version) {
			t.Errorf("%s was seen before it ran", version)
		}

		err := guard.See(version)
		if err == nil || !guard.Saw(version) || !guard.Saw(first) {
			t.Errorf("once %s ran, with no file to write it in: %v", version, err)
		}
	}
}

func TestAVersionThatTheGuardLeftIsSeenOnlyOnceItRunsAgain(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	guard, err := Hold(root)
	err = errors.Join(err, guard.See(first), guard.See(second))

	_, before, readErr := Watched(root)
	if errors.Join(err, readErr) != nil {
		t.Fatal(err, readErr)
	}

	guard.Forget(second, first)

	if !guard.Saw(second) || guard.Saw(first) {
		t.Error("the version that stays is forgotten, or the one that ran is known still")
	}

	err = errors.Join(err, guard.See(first), guard.See(second))
	guard.Forget(first, first)

	if guard.Saw(second) || !guard.Saw(first) {
		t.Error("the version left is known still, or the one before it no more")
	}

	err = errors.Join(err, guard.See(second))

	version, since, readErr := Watched(root)
	if !guard.Saw(second) || version != second || since <= before ||
		errors.Join(err, readErr) != nil {
		t.Errorf("run again, it is %s since %s: %v, %v", version, since, err, readErr)
	}
}

func TestOnlyRootTouchesWhatTheGuardHolds(t *testing.T) {
	t.Parallel()

	root := t.TempDir()

	_, err := Hold(root)
	if err != nil {
		t.Fatal(err)
	}

	for file, want := range map[string]fs.FileMode{".": 0o700 | fs.ModeDir, lock: 0o600} {
		found, statErr := os.Stat(filepath.Join(root, place, file))
		if statErr != nil || found.Mode() != want {
			t.Errorf("%s: %v, %v", file, found.Mode(), statErr)
		}
	}
}

func TestTheVersionsADiskTookAreKept(t *testing.T) {
	t.Parallel()

	root := t.TempDir()

	got, err := Kept(root)
	if got != nil || err != nil {
		t.Errorf("before any switch: %q, %v", got, err)
	}

	err = errors.Join(os.MkdirAll(filepath.Join(root, place), private),
		os.WriteFile(filepath.Join(root, place, "kept"), []byte("a\nb\n"), secret))
	if err != nil {
		t.Fatal(err)
	}

	got, err = Kept(root)
	if !slices.Equal(got, []string{"a", "b"}) || err != nil {
		t.Errorf("after two switches: %q, %v", got, err)
	}
}

func TestTheVersionThatWaitsForARestartIsNamed(t *testing.T) {
	t.Parallel()

	root := t.TempDir()

	got, err := Waits(root)
	if got != nil || err != nil {
		t.Errorf("with none: %q, %v", got, err)
	}

	err = errors.Join(os.MkdirAll(filepath.Join(root, place), private),
		os.WriteFile(filepath.Join(root, place, "waits"), []byte(second+"\n"), secret))

	got, readErr := Waits(root)
	if !slices.Equal(got, []string{second}) || errors.Join(err, readErr) != nil {
		t.Errorf("with one: %q, %v, %v", got, err, readErr)
	}
}

func TestATrialNamesTheVersionBeforeIt(t *testing.T) {
	t.Parallel()

	for line, want := range map[string]string{
		"init=/x monad.base=" + second + " quiet\n": second,
		"monad.base=/a monad.base=" + second:        second,
		"quiet xmonad.base=/a monad.base":           "",
	} {
		if got := Base(line); got != want {
			t.Errorf("%q names %q", line, got)
		}
	}
}

func TestTheUnitsThatFailAreKept(t *testing.T) {
	t.Parallel()

	root := t.TempDir()

	for _, units := range [][]string{nil, {"a.service", "b.mount"}, {"c.service"}, nil} {
		err := Fail(root, units)

		got, readErr := Failed(root)
		if !slices.Equal(got, units) || err != nil || readErr != nil {
			t.Errorf("%q, not %q: %v, %v", got, units, err, readErr)
		}
	}

	found, err := os.Stat(filepath.Join(root, "var", "lib", "monad-boot"))
	if err != nil || found.Mode().Perm() != private {
		t.Errorf("the folder is open: %v, %v", found, err)
	}
}

func TestTheTimeIsThatOfLogind(t *testing.T) {
	t.Parallel()

	before, now, after := clock(t), Now(), clock(t)
	if now < before || now > after {
		t.Errorf("it is %s, not from %s to %s", now, before, after)
	}
}

func clock(t *testing.T) time.Duration {
	t.Helper()

	var read syscall.Timespec

	_, _, err := syscall.Syscall(syscall.SYS_CLOCK_GETTIME, 1, uintptr(unsafe.Pointer(&read)), 0)
	if err != 0 {
		t.Fatal(err)
	}

	return time.Duration(read.Nano())
}

func alone(t *testing.T, root string) {
	t.Helper()

	version, since, err := Watched(root)
	if version != "" || since != 0 || !errors.Is(err, ErrAlone) {
		t.Errorf("with no guard it told %q since %s, %v", version, since, err)
	}
}
