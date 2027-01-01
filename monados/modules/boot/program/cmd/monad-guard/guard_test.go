// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:funlen,godoclint,maintidx // Names and fixtures are the specification.
package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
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

	initrdPath  = "1/root/etc/initrd-release"
	keptPath    = "1/root/run/monad-boot/kept"
	kmsgPath    = "1/root/dev/kmsg"
	lockPath    = "1/root/run/nixos/switch-to-configuration.lock"
	locksPath   = "locks"
	runningPath = "1/root/run/current-system"
	waitsPath   = "1/root/run/monad-boot/waits"
	writePath   = "1/root/run/monad-boot-start/lock"

	day      = 24 * time.Hour
	forced   = "systemd did not restart the server in 31m0s: it restarts now."
	noSwitch = "1: POSIX  ADVISORY  WRITE 7 00:1a:1 0 EOF\n"
	started  = "the server started " + before + " and stays on it, whatever fails. Another " +
		"version that runs for 10m0s goes back alone, unless a switch writes it on a disk."
	onTrial = "the server started " + second + " on trial: in 10m0s it goes back alone to " +
		before + ", unless sudo monad-boot confirm " + second + ", over a new connection from " +
		"another machine, writes it on a disk."
	hung      = "a switch did not end"
	itSaid    = "it said %q"
	later     = 2 * time.Hour
	luks      = "CRYPT-LUKS2-0"
	partly    = " runs, but its switch did not end: "
	tries     = ". The server tries again in 10m0s."
	restarts  = " in 10m0s" + anew
	anew      = ": the server restarts into the newest version on its disks."
	unwritten = " runs, and no switch wrote it on a disk"
)

var (
	errBus  = errors.New("no bus")
	errBusy = errors.New("busy")
)

type restart struct {
	begun         time.Time
	after, forced time.Duration
}

type way struct {
	wrong, spared error
	to            string
	at            time.Duration
	alive         bool
}

type event struct {
	change func(t *testing.T, proc string)
	at     time.Duration
}

func TestTheServerGoesBackOnceFromAVersionNoSwitchWrote(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		why, took string
		events    []event
		at        time.Duration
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
		"confirmed by a write that ends past its last minute, then a third one tested": {
			events: []event{
				{runs(second), time.Minute},
				{confirms(second, 5*time.Minute), 10*time.Minute + 50*time.Second},
				{runs(third), day},
			},
			at:  day + 10*time.Minute,
			why: third + unwritten,
		},
		"undone by hand while another is written, then tested again": {
			events: []event{
				{runs(second), time.Minute},
				{confirms(third, 5*time.Minute), 10*time.Minute + 50*time.Second},
				{runs(before), 15 * time.Minute},
				{runs(second), day},
			},
			at:  day + 10*time.Minute,
			why: second + unwritten,
		},
		"confirmed by a write that ends past its last minute, while a switch begins": {
			events: []event{
				{runs(second), time.Minute},
				{confirms(second, 5*time.Minute), 10*time.Minute + 50*time.Second},
				{switches, 15*time.Minute + 45*time.Second},
				{ends, 17 * time.Minute},
				{runs(third), day},
			},
			at:  day + 10*time.Minute,
			why: third + unwritten,
		},
		"written past its last minute, with a third one tested over it": {
			events: []event{
				{runs(second), time.Minute},
				{confirms(second, 5*time.Minute), 10*time.Minute + 50*time.Second},
				{runs(third), 15 * time.Minute},
			},
			at:  25 * time.Minute,
			why: third + unwritten,
		},
		"left while a write never ends": {
			events: []event{
				{runs(second), time.Minute},
				{confirms(second, 30*time.Minute), 2 * time.Minute},
			},
			at:   21 * time.Minute,
			why:  second + unwritten,
			took: " in 20m0s",
		},
		"a switch that dies while its write goes on, then a third one tested": {
			events: []event{
				{switches, time.Minute},
				{confirms(second, 3*time.Minute), 10*time.Minute + 50*time.Second},
				{ends, 13 * time.Minute},
				{runs(second), 13 * time.Minute},
				{runs(third), day},
			},
			at:  day + 10*time.Minute,
			why: third + unwritten,
		},
		"a switch still at work, once its write ends past its last minute": {
			events: []event{
				{switches, time.Minute},
				{confirms(second, 3*time.Minute), 10*time.Minute + 50*time.Second},
			},
			at:   13*time.Minute + 50*time.Second,
			why:  hung,
			took: " in 12m0s",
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
		"switched to again just before its last minute ends": {
			events: []event{
				{runs(second), time.Minute},
				{switches, 5 * time.Minute},
				{ends, 5*time.Minute + 10*time.Second},
				{switches, 10*time.Minute + 50*time.Second},
				{ends, 12 * time.Minute},
			},
			at:  12 * time.Minute,
			why: second + unwritten,
		},
		"a test that hangs": {
			events: []event{{switches, time.Minute}, {runs(second), 2 * time.Minute}},
			at:     11 * time.Minute,
			why:    hung,
		},
		"a lock that does not read, then a version tested": {
			events: []event{
				{switches, time.Minute}, {loses(locksPath), 2 * time.Minute}, {runs(second), day},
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
				if (asked - test.at).Abs() > 2*time.Second {
					t.Errorf("restarted after %s, not %s", asked, test.at)
				}

				if !slices.Equal(said, []string{
					started, test.why + cmp.Or(test.took, " in 10m0s") + anew, forced,
				}) {
					t.Errorf(itSaid, said)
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
				if (asked-test.at).Abs() > 2*time.Second ||
					!slices.Equal(said, append(test.said, forced)) {
					t.Errorf("restarted after %s, not %s: %q", asked, test.at, said)
				}
			})
		})
	}
}

func TestNoWriteBeginsOnceTheServerRestarts(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		server, _, asked := trial(t, "")
		write(t, server.proc, filepath.Dir(writePath)+"/turn", "")
		happen(t, server, asked.begun, []event{{runs(before), 0}, {runs(second), time.Minute}})
		time.Sleep(20 * time.Minute)
		runtime.GC()

		lock, err := os.OpenInRoot(server.proc, writePath)
		if err != nil {
			t.Fatal(err)
		}

		file, err := lock.Stat()
		taken := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)

		err = errors.Join(err, lock.Close())
		if err != nil || file.Mode() != 0o600 || !errors.Is(taken, syscall.EWOULDBLOCK) {
			t.Errorf("a write may begin after %s: %v, %v, %v", asked.after, err, file.Mode(), taken)
		}

		time.Sleep(time.Hour)
	})
}

func TestNoWriteBeginsUntilTheSwitchThatHangsIsEnded(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		server, _, asked := trial(t, "")
		server.inPlace = true
		write(t, server.proc, writePath, "")

		taken, after := syscall.EINVAL, syscall.EINVAL
		server.end = func(string) error {
			taken = locks(t, server.proc)
			ends(t, server.proc)

			return nil
		}
		server.run = func(string, time.Duration) error {
			after = locks(t, server.proc)

			runtime.Goexit()

			return nil
		}

		happen(t, server, asked.begun, []event{{runs(before), 0}, {switches, time.Minute}})
		time.Sleep(25 * time.Minute)
		synctest.Wait()

		if taken != syscall.EWOULDBLOCK || after != 0 {
			t.Errorf("a write begins while a switch is ended, or waits for a way back: %v, %v",
				taken, after)
		}
	})
}

func TestTheGuardReadsWhatTheDisksTookWithTheirLockInHand(t *testing.T) {
	t.Parallel()

	server := &machine{proc: t.TempDir(), limit: interval, rest: time.Sleep}
	runs(second)(t, server.proc)
	write(t, server.proc, writePath, "")
	write(t, server.proc, waitsPath, "")

	kept := filepath.Join(server.proc, keptPath)
	seen, err := running.Hold(filepath.Join(server.proc, rootFolder))

	err = errors.Join(err, syscall.Mkfifo(kept, 0o600))
	if err != nil {
		t.Fatal(err)
	}

	read := make(chan syscall.Errno, 1)

	go func() {
		//nolint:gosec // The file is one of the fixture.
		reader, openErr := os.OpenFile(kept, os.O_WRONLY, 0)
		taken := locks(t, server.proc)

		openErr = errors.Join(openErr, reader.Close())
		if openErr != nil {
			t.Error(openErr)
		}

		read <- taken
	}()

	_, held := server.wait(seen, second, before)

	taken, after := <-read, locks(t, server.proc)
	if taken != syscall.EWOULDBLOCK || after != syscall.EWOULDBLOCK {
		t.Errorf("a write may end after the guard read what the disks took: %v, %v", taken, after)
	}

	err = held.Close()
	if err != nil {
		t.Error(err)
	}
}

func TestASwitchThatHangsIsSeenAtTheNextLookAtTheLocks(t *testing.T) {
	t.Parallel()

	begins := time.Minute + 2*time.Second

	for name, test := range map[string]struct {
		events      []event
		least, most time.Duration
	}{
		"before its version runs": {least: 25 * time.Second, most: 31 * time.Second},
		"after its version runs": {
			events: []event{{runs(second), begins + 18*time.Second}},
			least:  15 * time.Second,
			most:   20 * time.Second,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				events := append([]event{{runs(before), 0}, {switches, begins}}, test.events...)

				_, asked := watched(t, "", events, nil)

				late := asked - begins - 10*time.Minute
				if late < test.least || late > test.most {
					t.Errorf("restarted %s past the minutes of a switch", late)
				}
			})
		})
	}
}

func TestTheLocksOfAServerAtRestAreReadTwiceAMinute(t *testing.T) {
	t.Parallel()

	for name, version := range map[string]string{"started": before, "written since": second} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				var heard, looks int

				watched(t, "", []event{
					{runs(before), 0},
					{writes(second + "\n"), time.Second},
					{switches, 2 * time.Second},
					{runs(version), 3 * time.Second},
					{ends, 4 * time.Second},
					{hears(&heard), time.Minute},
					{counts(&heard, &looks), 11 * time.Minute},
					{runs(third), 12 * time.Minute},
				}, nil)

				if looks < 19 || looks > 21 {
					t.Errorf("at rest the locks are read %d times in 10 minutes, not 20", looks)
				}
			})
		})
	}
}

func TestASwitchInTheFirstSecondFindsWhatTheGuardSaw(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		saw    func(*testing.T, string)
		begins time.Duration
	}{
		"begun after the guard":  {sees(before), time.Second},
		"begun before the guard": {unseen, 0},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				watched(t, "", []event{
					{runs(before), 0},
					{switches, test.begins},
					{test.saw, time.Second + 100*time.Millisecond},
					{runs(second), 3 * time.Second},
					{test.saw, 9 * time.Second},
					{ends, 10 * time.Second},
					{sees(second), 10*time.Second + 200*time.Millisecond},
				}, nil)
			})
		})
	}
}

func TestAVersionThatTheDisksTookRunsSinceItsSwitchEndsToo(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		watched(t, "", []event{
			{runs(before), 0},
			{writes(second + "\n"), 2 * time.Second},
			{switches, time.Minute + 2*time.Second},
			{runs(second), time.Minute + 5*time.Second},
			{sees(before), time.Minute + 10*time.Second},
			{ends, time.Minute + 20*time.Second},
			{sees(second), time.Minute + 20*time.Second + 200*time.Millisecond},
			{runs(third), time.Hour},
		}, nil)
	})
}

func TestAVersionRunsSinceItsSwitchEnds(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		watched(t, "", []event{
			{runs(before), 0},
			{sees(before), 2 * time.Second},
			{switches, time.Minute},
			{runs(second), 2 * time.Minute},
			{sees(before), 3 * time.Minute},
			{ends, 4 * time.Minute},
			{sees(second), 4*time.Minute + 200*time.Millisecond},
			{runs(before), 5 * time.Minute},
			{sees(before), 5*time.Minute + time.Second},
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
		if (asked - 23*time.Minute).Abs() > 2*time.Second {
			t.Errorf("restarted after %s, not 10 minutes after the test", asked)
		}

		if !slices.Contains(said, "systemd cannot be asked to restart: operation not permitted.") {
			t.Errorf("said %q", said)
		}
	})
}

func TestALockIsThatOfItsFileAlone(t *testing.T) {
	t.Parallel()

	const locks = "1: FLOCK  ADVISORY  WRITE 813 103:1ff:70 0 EOF\n" +
		"2: FLOCK  ADVISORY  WRITE 812 00:0a:9 0 EOF\n" +
		"2: -> FLOCK  ADVISORY  WRITE 814 00:0a:9 0 EOF\n"

	for file, want := range map[[2]uint64]string{
		{0x0a, 9}:      "812",
		{0x1103ff, 70}: "813",
		{0x1103ff, 7}:  "",
		{0x0103ff, 70}: "",
		{0x1003ff, 70}: "",
	} {
		got := holder(locks, file[0], file[1])
		if got != want {
			t.Errorf("%x is held by %q, not %q", file, got, want)
		}
	}
}

func TestTheServerGoesBackInPlaceEachTime(t *testing.T) {
	t.Parallel()

	const (
		again = before + " runs again."
		back  = " in 10m0s: the server goes back to "
		stops = ", and does not restart."
	)

	left := func(why, version string) string { return why + unwritten + back + version + stops }
	took := func(said, passed string) string { return strings.Replace(said, "10m", passed, 1) }

	for name, test := range map[string]struct {
		base   string
		events []event
		ways   []way
		said   []string
	}{
		"a version tested and left, then another one": {
			events: []event{{runs(before), 0}, {runs(second), time.Minute}, {runs(third), later}},
			ways: []way{
				{to: before, at: 11 * time.Minute}, {to: before, at: later + 10*time.Minute},
			},
			said: []string{started, left(second, before), again, left(third, before), again},
		},
		"one tested over the last one written": {
			events: []event{
				{runs(before), 0},
				{runs(second), time.Minute},
				{writes(before + "\n" + second + "\n"), 2 * time.Minute},
				{runs(third), later},
			},
			ways: []way{{to: second, at: later + 10*time.Minute, wrong: exits(t, 2)}},
			said: []string{
				started, left(third, second),
				second + " runs again, but not all of it: exit status 2.",
			},
		},
		"one tested over the last one that ran, with a later one written that never did": {
			events: []event{
				{runs(before), 0},
				{runs(second), time.Minute},
				{writes(before + "\n" + second + "\nlast\n"), 2 * time.Minute},
				{runs(third), later},
			},
			ways: []way{{to: second, at: later + 10*time.Minute}},
			said: []string{started, left(third, second), second + " runs again."},
		},
		"one left, then written with no check, and a third one tested": {
			events: []event{
				{runs(before), 0},
				{runs(second), time.Minute},
				{writes(second + "\n"), 30 * time.Minute},
				{runs(third), later},
			},
			ways: []way{
				{to: before, at: 11 * time.Minute}, {to: before, at: later + 10*time.Minute},
			},
			said: []string{started, left(second, before), again, left(third, before), again},
		},
		"one left by hand, then in a switch that hangs, then written with no check": {
			events: []event{
				{runs(before), 0},
				{runs(second), time.Minute},
				{runs(before), 5 * time.Minute},
				{switches, 20 * time.Minute},
				{runs(second), 21 * time.Minute},
				{writes(second + "\n"), 40 * time.Minute},
				{runs(third), later},
			},
			ways: []way{
				{to: before, at: 30 * time.Minute}, {to: before, at: later + 10*time.Minute},
			},
			said: []string{
				started, hung + back + before + stops, again, left(third, before), again,
			},
		},
		"one left, then run again and written, and a third one tested": {
			events: []event{
				{runs(before), 0},
				{runs(second), time.Minute},
				{runs(second), 20 * time.Minute},
				{writes(second + "\n"), 25 * time.Minute},
				{runs(third), later},
			},
			ways: []way{
				{to: before, at: 11 * time.Minute}, {to: second, at: later + 10*time.Minute},
			},
			said: []string{
				started, left(second, before), again, left(third, second),
				second + " runs again.",
			},
		},
		"one that a way back did not move, then written, and a third one tested": {
			events: []event{
				{runs(before), 0},
				{runs(second), time.Minute},
				{writes(second + "\n"), 15 * time.Minute},
				{runs(third), later},
			},
			ways: []way{
				{at: 11 * time.Minute, wrong: errBus}, {to: second, at: later + 10*time.Minute},
			},
			said: []string{
				started, left(second, before), second + " still runs: no bus" + tries,
				left(third, second), second + " runs again.",
			},
		},
		"a switch that hangs over the last one written": {
			events: []event{
				{writes(second + "\n"), 0}, {runs(second), time.Minute}, {switches, later},
			},
			ways: []way{{to: second, at: later + 10*time.Minute}},
			said: []string{
				strings.ReplaceAll(started, before, second), hung + back + second + stops,
				second + " runs again.",
			},
		},
		"a switch that hangs": {
			events: []event{{runs(before), 0}, {switches, time.Minute}},
			ways:   []way{{to: before, at: 11 * time.Minute}},
			said:   []string{started, hung + back + before + stops, again},
		},
		"a switch still at work, once its late write of one that never ran ends": {
			events: []event{
				{runs(before), 0},
				{switches, time.Minute},
				{confirms(second, 3*time.Minute), 10*time.Minute + 50*time.Second},
			},
			ways: []way{{to: before, at: 13*time.Minute + 50*time.Second}},
			said: []string{started, hung + took(back, "12m") + before + stops, again},
		},
		"a switch that nobody can end": {
			events: []event{{runs(before), 0}, {switches, time.Minute}, {ends, 15 * time.Minute}},
			ways: []way{
				{to: before, at: 11*time.Minute + 10*time.Second, alive: true, wrong: errBusy},
				{to: before, at: 21*time.Minute + 10*time.Second},
			},
			said: []string{
				started, hung + back + before + stops, before + partly + "busy" + tries,
				broken + back + before + stops, again,
			},
		},
		"a way back that breaks off, then a version tested by hand": {
			events: []event{
				{runs(before), 0}, {runs(second), time.Minute}, {runs(third), 15 * time.Minute},
			},
			ways: []way{
				{to: before, at: 11 * time.Minute, wrong: exits(t, 1)},
				{to: before, at: 25 * time.Minute},
			},
			said: []string{
				started, left(second, before), before + partly + "exit status 1" + tries,
				left(third, before), again,
			},
		},
		"a way back with a unit that fails": {
			events: []event{{runs(before), 0}, {runs(second), time.Minute}},
			ways:   []way{{to: before, at: 11 * time.Minute, wrong: exits(t, 4)}},
			said: []string{
				started, left(second, before),
				before + " runs again, but not all of it: exit status 4.",
			},
		},
		"a version that the disks take at the last minute": {
			events: []event{
				{runs(before), 0},
				{runs(second), time.Minute},
				{confirms(second, time.Minute), 10*time.Minute + 50*time.Second},
				{runs(third), later},
			},
			ways: []way{{to: second, at: later + 10*time.Minute}},
			said: []string{started, left(third, second), second + " runs again."},
		},
		"a version whose write never ends": {
			events: []event{
				{runs(before), 0},
				{runs(second), time.Minute},
				{confirms(before, 30*time.Minute), 2 * time.Minute},
			},
			ways: []way{{to: before, at: 21 * time.Minute}},
			said: []string{started, took(left(second, before), "20m"), again},
		},
		"a switch whose process is not to be killed": {
			events: []event{{runs(before), 0}, {switches, time.Minute}, {ends, 15 * time.Minute}},
			ways:   []way{{to: before, at: 11 * time.Minute, spared: errBusy}},
			said: []string{
				started, hung + back + before + stops,
				before + " runs again, but not all of it: end the switch of the process 812: busy.",
			},
		},
		"a way back that fails, then does not": {
			events: []event{{runs(before), 0}, {runs(second), time.Minute}},
			ways: []way{
				{at: 11 * time.Minute, wrong: errBus},
				{to: before, at: 21 * time.Minute},
			},
			said: []string{
				started, left(second, before),
				second + " still runs: no bus" + tries,
				left(second, before), again,
			},
		},
		"a trial that nobody confirms, unlocked after hours": {
			base: before,
			events: []event{
				{opens(luks), later},
				{starts(second), later + time.Minute},
				{switchesRoot, later + 9*time.Minute},
			},
			ways: []way{{to: before, at: later + 19*time.Minute}},
			said: []string{onTrial, left(second, before), again},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				said, proc := returned(t, test.base, test.ways, test.events)
				if !slices.Equal(said, test.said) {
					t.Errorf(itSaid, said)
				}

				version, err := running.Started(filepath.Join(proc, rootFolder))
				if want := test.ways[len(test.ways)-1].to; version != want || err != nil {
					t.Errorf("%s counts as started, not %s: %v", version, want, err)
				}
			})
		})
	}
}

func TestATrialInPlaceThatRunsNothingRestarts(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		server, said, asked := trial(t, before)
		server.inPlace = true

		happen(t, server, asked.begun, []event{
			{opens("CRYPT-TEMP-0"), time.Minute},
			{opens(luks), later},
			{starts(second), later + time.Minute},
		})
		time.Sleep(time.Hour)
		synctest.Wait()

		if (asked.after - later - 10*time.Minute).Abs() > 2*time.Second {
			t.Errorf("it restarted after %s, not 10 minutes after the disk opened", asked.after)
		}

		want := []string{"a version on trial did not start" + restarts, forced}
		if !slices.Equal(*said, want) {
			t.Errorf(itSaid, *said)
		}
	})
}

func TestOnlyTheLastWordSaysThatNothingRestarts(t *testing.T) {
	t.Parallel()

	for line, want := range map[string]bool{
		"monad.back=switch\n":                   true,
		"monad.back=restart monad.back=switch":  true,
		"monad.back=switch monad.back=restart":  false,
		"monad.minutes=1 xmonad.back=switch":    false,
		"monad.back=switch monad.back=switches": false,
	} {
		server, err := told("monad.minutes=1 " + line)
		if server.inPlace != want || err != nil {
			t.Errorf("%q: %t, %v", line, server.inPlace, err)
		}
	}
}

func TestASwitchIsEndedByItsNumber(t *testing.T) {
	t.Parallel()

	program := exec.CommandContext(t.Context(), "sleep", "60")

	err := errors.Join(program.Start(), end(strconv.Itoa(program.Process.Pid)))
	if err != nil {
		t.Fatal(err)
	}

	err = program.Wait()
	if err == nil || err.Error() != "signal: killed" {
		t.Errorf("it ended by %v", err)
	}

	for _, wrong := range []string{"-1", "", "x"} {
		if end(wrong) == nil {
			t.Errorf("%q is taken for a process", wrong)
		}
	}
}

func TestTheWayBackRunsInTheSystemWithNoCheck(t *testing.T) {
	t.Parallel()

	command := inSystem(t.Context(), before)
	said := strings.Join(slices.Concat(command.Env, command.Args), " ")

	want := "NIXOS_NO_CHECK=1 NIXOS_NO_SYNC=1 " + before + "/sw/bin/nsenter " +
		"--mount=/proc/1/ns/mnt " + before + "/bin/switch-to-configuration test"
	if said != want || command.Dir != "/" || command.SysProcAttr.Chroot != "1/root" {
		t.Errorf("%s in %s of %s", said, command.Dir, command.SysProcAttr.Chroot)
	}

	if command.Cancel == nil || command.WaitDelay != 10*time.Second {
		t.Errorf("at its limit it waits %s more for what it started", command.WaitDelay)
	}
}

func TestTheWayBackReadsTheNullOfTheSystemAndHasALimit(t *testing.T) {
	t.Chdir(t.TempDir())

	fails := func(limit time.Duration, want string) {
		t.Helper()

		err := run(before, limit)
		if err == nil || !strings.HasPrefix(err.Error(), want) {
			t.Errorf("it ended with %v, not with %s", err, want)
		}
	}

	fails(time.Minute, "open 1/root/dev/null: ")
	write(t, ".", "1/root/dev/null", "")
	fails(time.Minute, "fork/exec "+before+"/sw/bin/nsenter: ")
	fails(0, context.DeadlineExceeded.Error())
}

func TestEachLineOfTheWayBackIsSaidAsItComes(t *testing.T) {
	t.Parallel()

	var said []string

	output := &lines{say: func(message string) { said = append(said, message) }}

	for _, part := range []string{"stopping", " sshd\nactivating\n", "starting"} {
		_, err := output.Write([]byte(part))
		if err != nil {
			t.Fatal(err)
		}
	}

	if !slices.Equal(said, []string{"stopping sshd", "activating"}) {
		t.Errorf(itSaid, said)
	}
}

func TestAMessageEndsItsLineSoThatTheKernelShowsIt(t *testing.T) {
	t.Chdir(t.TempDir())
	write(t, ".", kmsgPath, "")
	say(started)

	said, err := os.ReadFile(kmsgPath)
	if string(said) != "<3>monad-guard: "+started+"\n" || err != nil {
		t.Errorf(itSaid+": %v", said, err)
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

func returned(
	t *testing.T, base string, ways []way, events []event,
) (words []string, proc string) {
	t.Helper()

	server, said, asked := trial(t, base)
	server.inPlace = true
	server.end = func(process string) error {
		if process == "812" && !ways[0].alive && ways[0].spared == nil {
			ends(t, server.proc)
		}

		return ways[0].spared
	}

	done := 0
	server.run = func(version string, limit time.Duration) error {
		done++
		if done > len(ways) {
			runtime.Goexit()
		}

		one, after := ways[done-1], time.Since(asked.begun)
		if (after-one.at).Abs() > 2*time.Second || limit != server.limit {
			t.Errorf("it goes back after %s, not %s, within %s", after, one.at, limit)
		}

		return one.goes(t, server.proc, version)
	}

	happen(t, server, asked.begun, events)
	time.Sleep(25 * time.Minute)
	synctest.Wait()

	if done != len(ways) || asked.after != 0 {
		t.Errorf("it went back %d times, and restarted after %s", done, asked.after)
	}

	words = slices.Clone(*said)

	runs("/nix/store/z-last")(t, server.proc)
	time.Sleep(11 * time.Minute)
	synctest.Wait()

	return words, server.proc
}

func (one way) goes(t *testing.T, proc, version string) error {
	t.Helper()

	counts, err := running.Started(filepath.Join(proc, rootFolder))
	if counts != version || err != nil {
		t.Errorf("%s counts as started before %s runs: %v", counts, version, err)
	}

	if one.to != "" {
		runs(version)(t, proc)
	}

	return one.wrong
}

func watched(
	t *testing.T, base string, events []event, refused error,
) ([]string, time.Duration) {
	t.Helper()

	server, said, asked := trial(t, base)
	ask := server.restart
	server.restart = func() error { return errors.Join(ask(), refused) }

	happen(t, server, asked.begun, events)
	time.Sleep(time.Hour)
	synctest.Wait()

	if asked.forced-asked.after != 31*time.Minute {
		t.Errorf("forced %s after it asked", asked.forced-asked.after)
	}

	return *said, asked.after
}

func happen(t *testing.T, server *machine, begun time.Time, events []event) {
	t.Helper()

	go server.watch()

	for _, one := range events {
		time.Sleep(one.at + 550*time.Millisecond - time.Since(begun))
		one.change(t, server.proc)
	}
}

func trial(t *testing.T, base string) (server *machine, said *[]string, asked *restart) {
	t.Helper()

	said, asked = new([]string), &restart{begun: time.Now()}

	return &machine{
		say: func(message string) { *said = append(*said, message) },
		restart: func() error {
			asked.after = time.Since(asked.begun)

			return nil
		},
		force: func() { asked.forced = time.Since(asked.begun) },
		base:  base,
		proc:  t.TempDir(),
		limit: 10 * time.Minute,
		rest:  time.Sleep,
	}, said, asked
}

func starts(version string) func(*testing.T, string) {
	return func(t *testing.T, proc string) {
		t.Helper()
		write(t, proc, initrdPath, "")
		runs(version)(t, proc)
	}
}

func switchesRoot(t *testing.T, proc string) {
	t.Helper()

	err := os.Remove(filepath.Join(proc, initrdPath))
	if err != nil {
		t.Fatal(err)
	}
}

func locks(t *testing.T, proc string) syscall.Errno {
	t.Helper()

	lock, err := os.OpenInRoot(proc, writePath)
	if err != nil {
		t.Error(err)

		return syscall.ENOENT
	}

	taken := syscall.Errno(0)
	errors.As(syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB), &taken)

	err = lock.Close()
	if err != nil {
		t.Error(err)
	}

	return taken
}

func confirms(version string, lasts time.Duration) func(*testing.T, string) {
	return func(t *testing.T, proc string) {
		t.Helper()

		write(t, proc, writePath, "")

		lock, err := os.OpenInRoot(proc, writePath)
		if err != nil {
			t.Fatal(err)
		}

		err = syscall.Flock(int(lock.Fd()), syscall.LOCK_EX)
		if err != nil {
			t.Fatal(err)
		}

		time.AfterFunc(lasts, func() {
			writes(version+"\n")(t, proc)

			closed := lock.Close()
			if closed != nil {
				t.Error(closed)
			}
		})
	}
}

func exits(t *testing.T, code int) error {
	t.Helper()

	//nolint:gosec,wrapcheck // The code is one of the cases, and run gives the same error.
	return exec.CommandContext(t.Context(), "sh", "-c", "exit "+strconv.Itoa(code)).Run()
}

func opens(kind string) func(*testing.T, string) {
	return func(t *testing.T, proc string) {
		t.Helper()
		write(t, proc, "1/root/sys/block/dm-0/dm/uuid", kind)
	}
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

func unseen(t *testing.T, proc string) {
	t.Helper()

	seen, _, err := running.Watched(filepath.Join(proc, rootFolder))
	if !errors.Is(err, running.ErrUnseen) {
		t.Errorf("before it looks the guard sees %q: %v", seen, err)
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

	write(t, proc, locksPath, fmt.Sprintf("%s2: FLOCK  ADVISORY  WRITE 812 %02x:%02x:%d 0 EOF\n",
		noSwitch, file.Dev>>8, file.Dev&0xff, file.Ino))
}

func hears(heard *int) func(*testing.T, string) {
	return func(t *testing.T, proc string) {
		t.Helper()

		var err error

		*heard, err = syscall.InotifyInit1(syscall.IN_NONBLOCK | syscall.IN_CLOEXEC)
		if err != nil {
			t.Fatal(err)
		}

		_, err = syscall.InotifyAddWatch(*heard, filepath.Join(proc, locksPath),
			syscall.IN_OPEN|syscall.IN_CLOSE_NOWRITE)
		if err != nil {
			t.Fatal(err)
		}
	}
}

func counts(heard, looks *int) func(*testing.T, string) {
	return func(t *testing.T, _ string) {
		t.Helper()

		size, err := syscall.Read(*heard, make([]byte, 3600*syscall.SizeofInotifyEvent))

		err = errors.Join(err, syscall.Close(*heard))
		if err != nil {
			t.Fatal(err)
		}

		*looks = size / syscall.SizeofInotifyEvent / 2
	}
}

func ends(t *testing.T, proc string) {
	t.Helper()
	write(t, proc, locksPath, noSwitch)
}
