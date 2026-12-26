// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:godoclint,gosec,maintidx // Names and fixtures are the specification.
package running

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"syscall"
	"testing"
)

const (
	lock  = "guard"
	place = "run/monad-boot"
)

func TestTheGuardIsSeenAsLongAsItLives(t *testing.T) {
	t.Parallel()

	root := t.TempDir()

	err := Watched(root)
	if !errors.Is(err, ErrAlone) {
		t.Errorf("before the guard: %v", err)
	}

	guard, err := Hold(root)
	if err != nil {
		t.Fatal(err)
	}

	err = errors.Join(Watched(root), Watched(root))
	if err != nil {
		t.Errorf("while the guard lives: %v", err)
	}

	_, err = Hold(root)
	if !errors.Is(err, syscall.EWOULDBLOCK) {
		t.Errorf("a second guard: %v", err)
	}

	other, err := os.Open(filepath.Join(root, place, lock))

	err = errors.Join(err, guard.Close(), syscall.Flock(int(other.Fd()), syscall.LOCK_SH))
	if err != nil {
		t.Fatal(err)
	}

	err = Watched(root)
	if !errors.Is(err, ErrAlone) {
		t.Errorf("once the guard is dead, while another asks too: %v", err)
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

	if got := Kept(root); got != nil {
		t.Errorf("before any switch: %q", got)
	}

	err := errors.Join(os.MkdirAll(filepath.Join(root, place), private),
		os.WriteFile(filepath.Join(root, place, "kept"), []byte("a\nb\n"), secret))
	if err != nil {
		t.Fatal(err)
	}

	if got := Kept(root); !slices.Equal(got, []string{"a", "b"}) {
		t.Errorf("after two switches: %q", got)
	}
}
