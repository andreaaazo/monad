// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:cyclop,gocognit,gosec,maintidx,wrapcheck // Names and fixtures are the specification.
package place_test

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/place"
)

const mode = 0o640

// TestAFileIsWholeOrNotThere is the file, its mode, and no draft beside it.
func TestAFileIsWholeOrNotThere(t *testing.T) {
	t.Parallel()

	folder := t.TempDir()
	file := filepath.Join(folder, "file")
	for _, content := range []string{"one", "two"} {
		if err := place.Write(file, []byte(content), mode); err != nil {
			t.Fatal(err)
		}
		written, err := os.ReadFile(file)
		if err != nil || string(written) != content {
			t.Fatalf("it holds %q: %v", written, err)
		}
	}
	if state, err := os.Stat(file); err != nil || state.Mode().Perm() != mode {
		t.Fatalf("its mode is %v: %v", state.Mode(), err)
	}

	taken := filepath.Join(folder, "taken")
	err := os.MkdirAll(filepath.Join(taken, "inside"), 0o700)
	if err != nil {
		t.Fatal(err)
	}
	if err = place.Write(taken, nil, mode); err == nil {
		t.Fatal("a folder gave way to a file")
	}
	left, err := filepath.Glob(filepath.Join(folder, place.Draft+"*"))
	if err != nil || len(left) > 0 {
		t.Fatalf("a draft is left: %v %v", left, err)
	}
}

// TestOneProgramAtATime is a second one, which does not get what the first holds.
func TestOneProgramAtATime(t *testing.T) {
	t.Parallel()

	file := filepath.Join(t.TempDir(), "held")
	release, err := place.Hold(file)
	if err != nil {
		t.Fatal(err)
	}
	if err = try(t, file); !errors.Is(err, syscall.EWOULDBLOCK) {
		t.Fatalf("two hold it at once: %v", err)
	}
	if err = release(); err != nil {
		t.Fatal(err)
	}
	if err = try(t, file); err != nil {
		t.Fatalf("once released, nobody gets it: %v", err)
	}
}

// TestTheFolderReachesTheDisk is the call alone: what it is worth, only a power cut shows.
func TestTheFolderReachesTheDisk(t *testing.T) {
	t.Parallel()

	folder := t.TempDir()
	if err := place.Settle(folder); err != nil {
		t.Fatal(err)
	}
	if err := place.Settle(filepath.Join(folder, "none")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("a folder that is not there: %v", err)
	}
}

// TestAloneWaitsForNobody is a second one, which is told at once.
func TestAloneWaitsForNobody(t *testing.T) {
	t.Parallel()

	file := filepath.Join(t.TempDir(), "alone")
	release, err := place.Alone(file)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = place.Alone(file); !errors.Is(err, place.ErrHeld) {
		t.Fatalf("two are alone: %v", err)
	}
	if err = release(); err != nil {
		t.Fatal(err)
	}
	if release, err = place.Alone(file); err != nil {
		t.Fatalf("once released, nobody is alone: %v", err)
	}
	if err = release(); err != nil {
		t.Fatal(err)
	}
	if _, err = place.Alone(t.TempDir()); err == nil || errors.Is(err, place.ErrHeld) {
		t.Fatalf("a folder is held: %v", err)
	}
}

// TestAReleaseLetsTheOthersIn is one while another program has the same open file, as each one that
// starts has for a moment.
func TestAReleaseLetsTheOthersIn(t *testing.T) {
	t.Parallel()

	for _, holds := range []func(string) (func() error, error){place.Alone, place.Hold} {
		file := filepath.Join(t.TempDir(), "freed")
		release, err := holds(file)
		if err != nil {
			t.Fatal(err)
		}
		also := again(t, file)
		if err = release(); err != nil {
			t.Fatal(err)
		}
		release, err = place.Alone(file)
		if err != nil {
			t.Fatalf("once released it is held: %v", err)
		}
		if err = errors.Join(release(), syscall.Close(also)); err != nil {
			t.Fatal(err)
		}
	}
}

// TestFitsIsWhatTheDiskTakes is a file in a folder as deep as the disk takes, and a little more:
// what fits is written, with what waits beside it.
func TestFitsIsWhatTheDiskTakes(t *testing.T) {
	t.Parallel()

	const most = 4095

	top := t.TempDir()
	for _, name := range []string{"x", strings.Repeat("n", 100), strings.Repeat("n", 250)} {
		for length := most - 40; length <= most+1; length++ {
			folder := top
			for left := length - len(top) - len("/") - len(name); left > 0; {
				part := min(left-1, 200)
				if left-1-part == 1 {
					part--
				}
				folder = filepath.Join(folder, strings.Repeat("d", part))
				left -= part + 1
			}
			file := filepath.Join(folder, name)
			err := os.MkdirAll(folder, 0o700)
			for _, one := range []string{place.Beside(file), file} {
				err = errors.Join(err, place.Write(one, nil, 0o600))
			}
			if len(file) != length || place.Fits(file) && err != nil {
				t.Fatalf("%d bytes, not %d, end in %d: %v", len(file), length, len(name), err)
			}
			if length == most-40 && !place.Fits(file) && len(name) < 200 {
				t.Fatalf("%d bytes that end in %d do not fit", length, len(name))
			}
		}
	}
	for length, want := range map[int]bool{place.Longest: true, place.Longest + 1: false} {
		if place.Fits("/a/"+strings.Repeat("n", length)) != want {
			t.Errorf("a name of %d bytes fits: %v", length, !want)
		}
	}
}

func try(t *testing.T, file string) error {
	t.Helper()

	other, err := os.Open(file)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if closeErr := other.Close(); closeErr != nil {
			t.Error(closeErr)
		}
	}()

	return syscall.Flock(int(other.Fd()), syscall.LOCK_SH|syscall.LOCK_NB)
}

// again is the file that this program has open, once more, as a program that it starts gets it.
func again(t *testing.T, file string) int {
	t.Helper()

	const opened = "/proc/self/fd"

	all, err := os.ReadDir(opened)
	if err != nil {
		t.Fatal(err)
	}
	for _, one := range all {
		target, readErr := os.Readlink(opened + "/" + one.Name())
		number, numberErr := strconv.Atoi(one.Name())
		if readErr != nil || numberErr != nil || target != file {
			continue
		}
		also, dupErr := syscall.Dup(number)
		if dupErr != nil {
			t.Fatal(dupErr)
		}

		return also
	}
	t.Fatalf("%s is not open", file)

	return 0
}
