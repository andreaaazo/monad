// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:funlen,godoclint,maintidx // Names and fixtures are the specification.
package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"testing"
	"testing/synctest"
	"time"

	"github.com/andreaaazo/monad/monados/modules/boot/program/internal/running"
)

const (
	before = "/nix/store/a-before"
	second = "/nix/store/b-second"
	third  = "/nix/store/c-third"

	keptPath    = "1/root/run/monad-boot/kept"
	lockPath    = "1/root/run/nixos/switch-to-configuration.lock"
	runningPath = "1/root/run/current-system"
	waitsPath   = "1/root/run/monad-boot/waits"

	day      = 24 * time.Hour
	forced   = "systemd did not restart the server in 31m0s: it restarts now."
	noSwitch = "1: POSIX  ADVISORY  WRITE 7 00:1a:1 0 EOF\n"
	started  = "the server started " + before + " and stays on it, whatever fails. Another " +
		"version that runs for 10m0s goes back alone, unless a switch writes it on a disk."
	onTrial = "the server started " + second + " on trial: in 10m0s it goes back alone to " +
		before + ", unless sudo monad-boot confirm " + second + ", over a new connection from " +
		"another machine, writes it on a disk."
	hung      = "a switch did not end"
	restarts  = " in 10m0s: the server restarts into the newest version on its disks."
	unwritten = " runs, and no switch wrote it on a disk"
)

type event struct {
	change func(t *testing.T, proc string)
	at     time.Duration
}

func TestTheServerGoesBackOnceFromAVersionNoSwitchWrote(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		why    string
		events []event
		at     time.Duration
	}{
		"tested and left": {
			events: []event{{runs(second), time.Minute}},
			at:     11 * time.Minute,
			why:    second + unwritten,
		},
		"written in time, then a third one tested": {
			events: []event{
				{runs(second), time.Minute},
				{writes(before + "\n" + second + "\nlast\n"), 10 * time.Minute},
				{runs(third), day},
			},
			at:  day + 10*time.Minute,
			why: third + unwritten,
		},
		"left to wait for its restart, then a third one tested": {
			events: []event{
				{runs(second), time.Minute},
				{func(t *testing.T, proc string) {
					t.Helper()
					write(t, proc, waitsPath, second+"\n")
				}, 10 * time.Minute},
				{runs(third), day},
			},
			at:  day + 10*time.Minute,
			why: third + unwritten,
		},
		"undone by hand, then tested again": {
			events: []event{
				{runs(second), time.Minute},
				{runs(before), 10 * time.Minute},
				{runs(second), day},
			},
			at:  day + 10*time.Minute,
			why: second + unwritten,
		},
		"another one tested over it": {
			events: []event{{runs(second), time.Minute}, {runs(third), 10 * time.Minute}},
			at:     20 * time.Minute,
			why:    third + unwritten,
		},
		"switched to again in the meantime": {
			events: []event{
				{runs(second), time.Minute},
				{switches, 5 * time.Minute},
				{ends, 6 * time.Minute},
			},
			at:  11 * time.Minute,
			why: second + unwritten,
		},
		"switched to again at its end": {
			events: []event{
				{runs(second), time.Minute},
				{switches, 10 * time.Minute},
				{ends, 12 * time.Minute},
			},
			at:  12 * time.Minute,
			why: second + unwritten,
		},
		"written at its end, then a third one tested": {
			events: []event{
				{runs(second), time.Minute},
				{switches, 10 * time.Minute},
				{writes(second + "\n"), 12 * time.Minute},
				{ends, 19 * time.Minute},
				{runs(third), day},
			},
			at:  day + 10*time.Minute,
			why: third + unwritten,
		},
		"its link lost while it runs": {
			events: []event{{runs(second), time.Minute}, {loses(runningPath), 2 * time.Minute}},
			at:     11 * time.Minute,
			why:    second + unwritten,
		},
		"a switch that hangs, after one that ended": {
			events: []event{
				{switches, time.Minute}, {ends, 10 * time.Minute}, {switches, day},
			},
			at:  day + 10*time.Minute,
			why: hung,
		},
		"a test that hangs": {
			events: []event{{switches, time.Minute}, {runs(second), 2 * time.Minute}},
			at:     11 * time.Minute,
			why:    hung,
		},
		"a lock that does not read, then a version tested": {
			events: []event{
				{switches, time.Minute}, {loses(locksFile), 2 * time.Minute}, {runs(second), day},
			},
			at:  day + 10*time.Minute,
			why: second + unwritten,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				events := append([]event{{runs(before), 0}}, test.events...)

				said, asked := watched(t, "", events, nil)
				if (asked - test.at).Abs() > 2*interval {
					t.Errorf("restarted after %s, not %s", asked, test.at)
				}

				if !slices.Equal(said, []string{started, test.why + restarts, forced}) {
					t.Errorf("it said %q", said)
				}
			})
		})
	}
}

func TestATrialGoesBackUnlessItIsConfirmed(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		events []event
		said   []string
		at     time.Duration
	}{
		"one that never starts": {
			at: 10 * time.Minute, said: []string{"a version on trial did not start" + restarts},
		},
		"one that nobody confirms": {
			[]event{{runs(second), 9 * time.Minute}},
			[]string{onTrial, second + unwritten + restarts},
			19 * time.Minute,
		},
		"one that is confirmed, then a third one tested": {
			[]event{
				{runs(second), 0}, {writes(second + "\n"), 9 * time.Minute}, {runs(third), day},
			},
			[]string{onTrial, third + unwritten + restarts},
			day + 10*time.Minute,
		},
		"the one before it brought back, then a third one tested": {
			[]event{{runs(second), 0}, {runs(before), 9 * time.Minute}, {runs(third), day}},
			[]string{onTrial, third + unwritten + restarts},
			day + 10*time.Minute,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				said, asked := watched(t, before, test.events, nil)
				if (asked-test.at).Abs() > 2*interval ||
					!slices.Equal(said, append(test.said, forced)) {
					t.Errorf("restarted after %s, not %s: %q", asked, test.at, said)
				}
			})
		})
	}
}

func TestAVersionRunsSinceItsSwitchEnds(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		watched(t, "", []event{
			{runs(before), 0},
			{sees(before), 2 * interval},
			{switches, time.Minute},
			{runs(second), 2 * time.Minute},
			{sees(before), 3 * time.Minute},
			{ends, 4 * time.Minute},
			{sees(second), 4*time.Minute + 200*time.Millisecond},
			{runs(before), 5 * time.Minute},
			{sees(before), 5*time.Minute + interval},
			{runs(second), 6 * time.Minute},
			{func(t *testing.T, proc string) {
				t.Helper()
				runtime.GC()
				sees(second)(t, proc)
			}, 20 * time.Minute},
		}, nil)
	})
}

func TestAGuardThatCannotReadWhatTheDisksTookSaysSo(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		said, _ := watched(t, "", []event{
			{runs(before), 0},
			{func(t *testing.T, proc string) {
				t.Helper()
				write(t, proc, keptPath+"/folder", "")
				runs(second)(t, proc)
			}, time.Minute},
		}, nil)
		if !strings.Contains(said[1], " runs, and what the disks took does not read, read ") {
			t.Errorf("with a folder for a file it said %q", said)
		}
	})
}

func TestAGuardThatNobodyCanSeeSaysSo(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		said, _ := watched(t, "", []event{
			{func(t *testing.T, proc string) {
				t.Helper()
				write(t, proc, "1/root/run/monad-boot", "")
				runs(before)(t, proc)
			}, 0},
			{runs(second), time.Minute},
		}, nil)

		wanted := "no other version can be written until the next start: "
		if len(said) != 6 || !strings.HasPrefix(said[1], wanted+"mkdir ") ||
			said[3] != wanted+"invalid argument." {
			t.Errorf("a guard with no file said %q", said)
		}
	})
}

func TestALongStartTakesNothingFromTheMinutes(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		events := []event{{runs(before), 12 * time.Minute}, {runs(second), 13 * time.Minute}}

		said, asked := watched(t, "", events, syscall.EPERM)
		if (asked - 23*time.Minute).Abs() > 2*interval {
			t.Errorf("restarted after %s, not 10 minutes after the test", asked)
		}

		if !slices.Contains(said, "systemd cannot be asked to restart: operation not permitted.") {
			t.Errorf("said %q", said)
		}
	})
}

func TestALockIsThatOfItsFileAlone(t *testing.T) {
	t.Parallel()

	const locks = "1: FLOCK  ADVISORY  WRITE 812 103:1ff:70 0 EOF\n" +
		"2: FLOCK  ADVISORY  WRITE 812 00:0a:9 0 EOF\n"

	for file, want := range map[[2]uint64]bool{
		{0x0a, 9}:      true,
		{0x1103ff, 70}: true,
		{0x1103ff, 7}:  false,
		{0x0103ff, 70}: false,
		{0x1003ff, 70}: false,
	} {
		if holds(locks, file[0], file[1]) != want {
			t.Errorf("%x is held: %t", file, !want)
		}
	}
}

func TestTheMinutesAreThoseOfTheLastWord(t *testing.T) {
	t.Parallel()

	for line, want := range map[string]time.Duration{
		"init=/x monad.minutes=10 quiet\n":    10 * time.Minute,
		"monad.minutes=10 monad.minutes=1":    time.Minute,
		"quiet":                               0,
		"monad.minutes=0":                     0,
		"monad.minutes=-1":                    0,
		"monad.minutes=ten":                   0,
		"xmonad.minutes=3 monad.minutes":      0,
		"monad.minutes=3 monad.minutes=65536": 0,
	} {
		server, err := told(line + " monad.base=" + before)
		if server.limit != want || server.base != before || (err == nil) != (want > 0) {
			t.Errorf("%q gives %s over %s, %v", line, server.limit, server.base, err)
		}
	}
}

func watched(
	t *testing.T, base string, events []event, refused error,
) ([]string, time.Duration) {
	t.Helper()

	var (
		asked, ended time.Duration
		said         []string
	)

	proc, start := t.TempDir(), time.Now()

	go machine{
		say: func(message string) { said = append(said, message) },
		restart: func() error {
			asked = time.Since(start)

			return refused
		},
		force: func() { ended = time.Since(start) },
		base:  base,
		proc:  proc,
		limit: 10 * time.Minute,
	}.watch()

	for _, one := range events {
		time.Sleep(one.at + (interval+brisk)/2 - time.Since(start))
		one.change(t, proc)
	}

	time.Sleep(time.Hour)
	synctest.Wait()

	if ended-asked != 31*time.Minute {
		t.Errorf("forced %s after it asked", ended-asked)
	}

	return said, asked
}

func write(t *testing.T, proc, file, text string) {
	t.Helper()

	file = filepath.Join(proc, file)

	err := errors.Join(os.MkdirAll(filepath.Dir(file), private),
		os.WriteFile(file, []byte(text), 0o600))
	if err != nil {
		t.Fatal(err)
	}
}

func loses(file string) func(*testing.T, string) {
	return func(t *testing.T, proc string) {
		t.Helper()

		err := os.Remove(filepath.Join(proc, file))
		if err != nil {
			t.Fatal(err)
		}
	}
}

func runs(version string) func(*testing.T, string) {
	return func(t *testing.T, proc string) {
		t.Helper()

		link := filepath.Join(proc, runningPath)

		err := errors.Join(os.MkdirAll(filepath.Dir(link), private),
			os.RemoveAll(link), os.Symlink(version, link))
		if err != nil {
			t.Fatal(err)
		}
	}
}

func sees(version string) func(*testing.T, string) {
	return func(t *testing.T, proc string) {
		t.Helper()

		seen, _, err := running.Watched(filepath.Join(proc, rootFolder))
		if seen != version || err != nil {
			t.Errorf("the guard sees %s, not %s: %v", seen, version, err)
		}
	}
}

func writes(versions string) func(*testing.T, string) {
	return func(t *testing.T, proc string) {
		t.Helper()
		write(t, proc, keptPath, versions)
	}
}

func switches(t *testing.T, proc string) {
	t.Helper()
	write(t, proc, lockPath, "")

	var file syscall.Stat_t

	err := syscall.Stat(filepath.Join(proc, lockPath), &file)
	if err != nil {
		t.Fatal(err)
	}

	write(t, proc, locksFile, fmt.Sprintf("%s2: FLOCK  ADVISORY  WRITE 812 %02x:%02x:%d 0 EOF\n",
		noSwitch, file.Dev>>8, file.Dev&0xff, file.Ino))
}

func ends(t *testing.T, proc string) {
	t.Helper()
	write(t, proc, locksFile, noSwitch)
}
