// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx // Each test reads as one story.
package main

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

const (
	heldPath = rootFolder + "/run/monad-boot/guard"
	soon     = interval / 2
)

// TestASwitchIsSeenAsItEnds has each switch begin right after a look, the farthest from the next.
// The folder is there from before, as tmpfiles makes it at each start.
func TestASwitchIsSeenAsItEnds(t *testing.T) {
	t.Parallel()

	for name, meanwhile := range map[string]func(t *testing.T, proc, version string){
		"alone":                    func(*testing.T, string, string) {},
		"while another is refused": refusesAnother,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			proc, rests := listens(t)
			for _, version := range []string{second, third, before} {
				looks(t, rests)
				switchesTo(t, proc, version, meanwhile)

				if !isSeen(proc, version) {
					t.Errorf("%s is not seen as its switch ends", version)
				}
			}
		})
	}
}

// TestARestEndsWhenAFileOfItsFolderIsClosed has the folder come late, and be made again.
func TestARestEndsWhenAFileOfItsFolderIsClosed(t *testing.T) {
	t.Parallel()

	proc := t.TempDir()
	folder := filepath.Join(proc, filepath.Dir(lockFile))
	rings := hang(folder)

	restsWhole(t, rings, "no folder")

	for range 2 {
		lock := takes(t, proc)
		rings.rest(soon)

		restsWhole(t, rings, "the file open")

		begun := time.Now()

		time.AfterFunc(soon, func() { closes(t, lock) })
		rings.rest(interval)

		if rested := time.Since(begun); rested < soon || rested >= interval {
			t.Errorf("a file closed after %s ends the rest after %s", soon, rested)
		}

		err := os.RemoveAll(folder)
		if err != nil {
			t.Fatal(err)
		}
	}
}

// TestNoSwitchInheritsTheWatch is of the switch that the guard runs to go back in place.
func TestNoSwitchInheritsTheWatch(t *testing.T) {
	t.Parallel()

	flags, _, failed := syscall.Syscall(syscall.SYS_FCNTL, uintptr(hang(t.TempDir()).watch),
		syscall.F_GETFD, 0)
	if failed != 0 || flags&syscall.FD_CLOEXEC == 0 {
		t.Errorf("a program that the guard starts keeps the watch: %d, %v", flags, failed)
	}
}

// TestAKernelThatTellsNothingLeavesTheRestWhole closes the file while the guard rests, unheard.
func TestAKernelThatTellsNothingLeavesTheRestWhole(t *testing.T) {
	t.Parallel()

	proc := t.TempDir()
	lock := takes(t, proc)
	deaf := &bell{folder: filepath.Join(proc, filepath.Dir(lockFile)), watch: -1}

	time.AfterFunc(soon/2, func() { closes(t, lock) })

	restsWhole(t, deaf, "nothing told")
}

func closes(t *testing.T, lock *os.File) {
	t.Helper()

	err := lock.Close()
	if err != nil {
		t.Error(err)
	}
}

func isSeen(proc, version string) bool {
	for begun := time.Now(); time.Since(begun) < soon; time.Sleep(time.Millisecond) {
		//nolint:gosec // The file is one of the fixture.
		text, err := os.ReadFile(filepath.Join(proc, heldPath))
		if err == nil && strings.HasSuffix(string(text), " "+version+"\n") {
			return true
		}
	}

	return false
}

// listens starts a guard on a folder of its own, and tells of each rest that it begins.
func listens(t *testing.T) (proc string, rests <-chan time.Duration) {
	t.Helper()

	//nolint:dogsled // What it says and restarts is not what is tried.
	server, _, _ := trial(t, "")
	rings := hang(filepath.Join(server.proc, filepath.Dir(lockFile)))
	begun := make(chan time.Duration)
	server.rest = func(pause time.Duration) {
		select {
		case begun <- pause:
		default:
		}

		rings.rest(pause)
	}

	runs(before)(t, server.proc)
	closes(t, takes(t, server.proc))

	go server.watch()

	return server.proc, begun
}

// looks waits until the guard has just looked, and rests for its longest pause.
func looks(t *testing.T, rests <-chan time.Duration) {
	t.Helper()

	late := time.After(10 * interval)

	for {
		select {
		case pause := <-rests:
			if pause == interval {
				return
			}
		case <-late:
			t.Fatal("the guard rests by another way")
		}
	}
}

// refusesAnother is a second switch, which closes the file of the lock in the middle of the first.
func refusesAnother(t *testing.T, proc, version string) {
	t.Helper()

	closes(t, takes(t, proc))

	if isSeen(proc, version) {
		t.Fatalf("%s is seen in the middle of its switch", version)
	}
}

// restsWhole is of a rest that nothing ends before its pause, and that nothing makes longer.
func restsWhole(t *testing.T, rings *bell, with string) {
	t.Helper()

	begun := time.Now()

	rings.rest(soon)

	if rested := time.Since(begun); rested < soon || rested >= 2*soon {
		t.Errorf("with %s it rests %s, not %s", with, rested, soon)
	}
}

// switchesTo is a switch from its first step to its end.
func switchesTo(
	t *testing.T, proc, version string, meanwhile func(t *testing.T, proc, version string),
) {
	t.Helper()

	lock := takes(t, proc)
	switches(t, proc)
	runs(version)(t, proc)
	meanwhile(t, proc, version)
	ends(t, proc)
	closes(t, lock)
}

// takes is what a switch does with the lock of NixOS, from its first step until it ends.
func takes(t *testing.T, proc string) *os.File {
	t.Helper()

	path := filepath.Join(proc, lockFile)

	err := os.MkdirAll(filepath.Dir(path), 0o700)
	if err != nil {
		t.Fatal(err)
	}

	//nolint:gosec // The file is one of the fixture.
	lock, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatal(err)
	}

	return lock
}
