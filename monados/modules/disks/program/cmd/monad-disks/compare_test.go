// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Names and fixtures are the specification.
package main

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"

	"github.com/andreaaazo/monad/monados/modules/disks/program/internal/sets"
)

type about struct {
	fs.FileInfo

	stat any
}

func (held about) Sys() any {
	return held.stat
}

func TestCompareNamesWhatDiffers(t *testing.T) {
	t.Parallel()

	was, now := t.TempDir(), t.TempDir()
	for _, name := range []string{
		"same", "new", "gone", "file", "left/a", "left/b/c", "in/same", "in/a\xff", "turned/a",
	} {
		place(t, filepath.Join(was, name), "old")
	}
	for _, name := range []string{"new", "in/more", "file/inside", "folder/inside", "turned"} {
		place(t, filepath.Join(now, name), "old")
	}
	var failure error
	for _, name := range []string{"same", "in/same", "in/a\xff"} {
		failure = errors.Join(
			failure, os.Link(filepath.Join(was, name), filepath.Join(now, name)),
		)
	}
	if failure != nil {
		t.Fatal(failure)
	}

	want := []string{
		"changed .", "changed file", "added file/inside", "added folder", "added folder/inside",
		"removed gone", "changed in", "added in/more", "removed left", "removed left/a",
		"removed left/b", "removed left/b/c", "changed new", "changed turned", "removed turned/a",
	}
	if found := differences(t, was, now); !slices.Equal(found, want) {
		t.Errorf("Compare() = %q, want %q", found, want)
	}
	if found := differences(t, was, was); found != nil {
		t.Errorf("Compare() of a folder with itself = %q, want nothing", found)
	}
}

func TestCompareGoesOnPastWhatItCannotRead(t *testing.T) {
	t.Parallel()

	was, now := t.TempDir(), t.TempDir()
	place(t, filepath.Join(was, "shut", "a"), "old")
	place(t, filepath.Join(now, "z"), "new")
	failure := errors.Join(os.Chmod(filepath.Join(was, "shut"), 0), os.Symlink(
		filepath.Join(was, "shut"), filepath.Join(now, "shut"),
	))
	t.Cleanup(func() {
		//nolint:gosec // The end of the test removes it.
		if openErr := os.Chmod(filepath.Join(was, "shut"), 0o700); openErr != nil {
			t.Error(openErr)
		}
	})
	want := []string{"changed .", "changed shut", "not read shut", "added z"}
	if found := differences(t, was, now); failure != nil || !slices.Equal(found, want) {
		t.Errorf("Compare() = %q, %v, want %q", found, failure, want)
	}

	for _, places := range [][2]string{{was, "/nowhere"}, {"/nowhere", was}} {
		if sets.Compare(t.Context(), places[0], places[1], func(string, string) {}) == nil {
			t.Errorf("Compare(%q) = nil, want it said", places)
		}
	}
	if found := differences(t, was, was); !slices.Equal(found, []string{"not read shut"}) {
		t.Errorf("Compare() = %q, want what no copy reads said once", found)
	}
}

func TestCompareStopsWhereItIs(t *testing.T) {
	t.Parallel()

	was, now := t.TempDir(), t.TempDir()
	for _, name := range []string{"a/b", "a/c", "d"} {
		place(t, filepath.Join(now, name), "new")
	}
	for place, want := range []string{"changed .", "added a", "added a/b", "added a/c"} {
		ctx, cancel := context.WithCancel(t.Context())
		var found []string
		failure := sets.Compare(ctx, was, now, func(how, name string) {
			if found = append(found, how+" "+name); len(found) == place+1 {
				cancel()
			}
		})
		if failure == nil || len(found) != place+1 || found[place] != want {
			t.Errorf("Compare() = %v, %q, want it to stop at %q", failure, found, want)
		}
	}
}

func TestSameSeesEachChange(t *testing.T) {
	t.Parallel()

	was := syscall.Stat_t{Ino: 7, Ctim: syscall.Timespec{Sec: 5, Nsec: 5}}
	for name, test := range map[string]struct {
		now  any
		want bool
	}{
		"nothing":     {&syscall.Stat_t{Ino: 7, Ctim: was.Ctim, Mtim: was.Ctim}, true},
		"another one": {&syscall.Stat_t{Ino: 8, Ctim: was.Ctim}, false},
		"a change":    {&syscall.Stat_t{Ino: 7, Ctim: syscall.Timespec{Sec: 5, Nsec: 6}}, false},
		"no answer":   {nil, false},
	} {
		if sets.Same(about{nil, &was}, about{nil, test.now}) != test.want ||
			sets.Same(about{nil, test.now}, about{nil, &was}) != test.want {
			t.Errorf("Same() on %s is not %t", name, test.want)
		}
	}
}

func comparer(step sets.Runner) sets.Comparer {
	//nolint:wrapcheck // The program under test sees the failure as the comparer gives it.
	return func(ctx context.Context, was, now string, found func(how, name string)) error {
		said, failure := step(ctx, "", "compare", was, now)
		for line := range strings.Lines(said) {
			how, name, _ := strings.Cut(strings.TrimSuffix(line, "\n"), " ")
			found(strings.Replace(how, "-", " ", 1), name)
		}

		return failure
	}
}

func differences(t *testing.T, was, now string) []string {
	t.Helper()

	var found []string
	failure := sets.Compare(t.Context(), was, now, func(how, name string) {
		found = append(found, how+" "+name)
	})
	if failure != nil {
		t.Error(failure)
	}

	return found
}
