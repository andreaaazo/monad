// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:funlen,goconst,godoclint,maintidx // Names and fixtures are the specification.
package main

import (
	"fmt"
	"io/fs"
	"slices"
	"strings"
	"syscall"
	"testing"
)

const (
	eachMonth = ", and " + tryUnit + " tries it each month"
	moreKeys  = " keys open it, and this stick and the recovery passphrase need two: sudo " +
		"monad-disks stick with the name of this stick, one of /dev/disk/by-id/usb-*, says " +
		"whether the others are older ones, and closes those once you type it"
	opened1  = "it opened the system on "
	stickGap = "it is not plugged in, or does not read: a start asks for the recovery " +
		"passphrase on the screen of the server. Put it back, or make a new one, as " +
		"monad-disks --help says"
	tryNow    = ": run sudo systemctl start --no-block " + tryUnit
	tryFile   = "/" + results + "stick.json"
	tryUnit   = "monad-disks-try-stick.service"
	unlearned = "monad-disks: the stick opens the system, but monad-disks status does not know " +
		"it: a step failed\n"
	unitTry = "cryptsetup open --test-passphrase --key-file=/dev/disk/by-partuuid/5d4b " +
		"--keyfile-size=4096 --disable-locks /dev/md_system"
)

func TestStatusSaysWhetherTheKeyStickOpensTheSystem(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		kept string
		seen string
		want string
		code int
	}{
		"lately": {scrubbed, "", "whole\n  " + opened1 + "2026-12-01" + eachMonth, 0},
		"on the last day that counts": {
			`{"full": "2026-11-19T12:00:00Z"}`, "",
			"whole\n  " + opened1 + "2026-11-19" + eachMonth, 0,
		},
		"too long ago": {
			`{"full": "2026-11-19T11:59:00Z"}`, "",
			"whole\n  " + opened1 + "2026-11-19" + old + tryNow, 3,
		},
		"in the future": {
			`{"full": "2027-02-01T12:00:00Z"}`, "",
			"whole\n  " + opened1 + "2027-02-01" + old + tryNow, 3,
		},
		"never": {"", "", "whole\n  no try of its key yet" + tryNow, 3},
		"lately, and with it the passphrase alone": {
			`{"full": "2026-12-01T12:00:00Z", "keys": 2}`, "",
			"whole\n  " + opened1 + "2026-12-01" + eachMonth, 0,
		},
		"lately, as an older one": {
			`{"full": "2026-12-01T12:00:00Z", "keys": 3}`, "",
			"whole\n  " + opened1 + "2026-12-01" + eachMonth + "\n  3" + moreKeys, 0,
		},
		"too long ago, as two older ones": {
			`{"full": "2026-11-19T11:59:00Z", "keys": 4}`, "",
			"whole\n  " + opened1 + "2026-11-19" + old + tryNow + "\n  4" + moreKeys, 3,
		},
		"no more, but older ones may": {
			`{"full": "2026-12-01T12:00:00Z", "cut": "2026-12-20T12:00:00Z", "keys": 3}`, "",
			stickDead("2026-12-20"), 1,
		},
		"but is gone, and older ones open it": {
			`{"full": "2026-12-01T12:00:00Z", "keys": 3}`, erased,
			"not whole\n  " + stickGap, 1,
		},
		"no more": {
			`{"full": "2026-12-01T12:00:00Z", "cut": "2026-12-20T12:00:00Z"}`, "",
			stickDead("2026-12-20"), 1,
		},
		"not once": {`{"cut": "2026-12-20T12:00:00Z"}`, "", stickDead("2026-12-20"), 1},
		"no more, when the clock was behind": {
			`{"full": "2026-12-01T12:00:00Z", "cut": "2000-01-01T00:00:00Z"}`, "",
			stickDead("2000-01-01"), 1,
		},
		"but is gone": {scrubbed, erased, "not whole\n  " + stickGap, 1},
		"but another stick is there": {
			scrubbed, "PARTNAME=PARTUUID=5d4b\nPARTUUID=77aa", "not whole\n  " + stickGap, 1,
		},
		"no more, and is gone": {
			`{"cut": "2026-12-20T12:00:00Z"}`, erased, "not whole\n  " + stickGap, 1,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			changed := map[string]string{results + "stick.json": test.kept}
			if test.seen != "" {
				changed[plugged] = test.seen
			}
			want := "fast: whole\nlarge: whole\nsystem: whole\nstick: " + test.want + "\n"
			answers(t, "status", server(t, changed), test.code, unscrubbed(want))
		})
	}

	files, stays := server(t, nil).(fs.ReadLinkFS)
	if !stays {
		t.Fatal("the files of the server have no links")
	}
	answers(t, "status", leaving{files, syscall.ENODEV, plugged}, 1,
		"fast: whole\nlarge: whole\nsystem: whole\nstick: not whole\n  "+stickGap+"\n")
	answers(t, "status", server(t, map[string]string{plugged: folder}), 70,
		"monad-disks: read the kernel: read "+plugged+": is a directory\n")
}

func TestReplaceSaysNothingOfTheKeyStick(t *testing.T) {
	t.Parallel()

	present, absent := mirror(nil), mirror(map[string]string{plugged: erased})
	code, text, _ := attempt(t, present)
	if other, said, _ := attempt(t, absent); other != code || said != text ||
		strings.Contains(text, "stick") {
		t.Errorf("run() = %d, %q with no stick, and %d, %q with one", other, said, code, text)
	}
}

func TestTryStickKeepsWhetherItOpensTheSystem(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		change func(test *trial)
		text   string
		want   []string
		code   int
	}{
		"it does, whatever has the turn": {
			func(test *trial) { test.holder = holder }, "",
			append([]string{unitTry}, keptTry(2)...), 0,
		},
		"it does, as an older one": {
			func(test *trial) { test.slots[0] = "older" }, "",
			append([]string{unitTry}, keptTry(3)...), 0,
		},
		"it does, and how many do is not known": {
			func(test *trial) { test.fails = dumpsKeys }, unlearned,
			[]string{unitTry, dumpsKeys},
			70,
		},
		"it does not": {
			func(test *trial) { test.fails = unitTry }, "monad-disks: a step failed\n",
			append([]string{unitTry}, deadTry()...), 70,
		},
		"the try was cut": {
			func(test *trial) { test.cut, test.fails = unitTry, unitTry },
			"monad-disks: a step failed\n",
			[]string{unitTry},
			70,
		},
		"it is gone": {
			func(test *trial) { test.changed[plugged] = erased },
			"monad-disks: the key stick is not plugged in\n", nil, 65,
		},
		"the kernel does not read": {
			func(test *trial) { test.changed[plugged] = folder },
			"monad-disks: read the kernel: read " + plugged + ": is a directory\n", nil, 70,
		},
		"it does, and nothing can be kept": {
			func(test *trial) { test.fails = keptTry(2)[1] }, unlearned,
			append([]string{unitTry}, keptTry(2)[:2]...),
			70,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			tried := &trial{
				asked: "try-stick", layout: declared, changed: make(map[string]string),
				prints: map[string]string{readStick: "key"},
				slots:  map[int]string{1: "typed", 2: "key"},
			}
			test.change(tried)
			code, text, seen := attempt(t, tried)
			if code != test.code || text != test.text || !slices.Equal(seen, test.want) {
				t.Errorf("run() = %d, %q, %q, want %d, %q, %q",
					code, text, seen, test.code, test.text, test.want)
			}
		})
	}
}

func TestStickSaysWhenStatusDoesNotLearnOfIt(t *testing.T) {
	t.Parallel()

	for _, uevent := range []string{"", "PARTN=1\nPARTUUID=5d4b"} {
		made := blankStick()
		made.changed["sys/class/block/sdg1/uevent"], made.fails = uevent, keptTry(3)[1]
		if uevent != "" {
			made.slots[4] = "key"
		}
		code, text, _ := attempt(t, made)
		if code != 70 || text != unlearned || made.slots[0] != "older" {
			t.Errorf("run() = %d, %q, %v, want 70, %q", code, text, made.slots, unlearned)
		}
	}
}

func TestStickSaysWhenStatusDoesNotLearnThatTheOlderKeysAreClosed(t *testing.T) {
	t.Parallel()

	made := olderStick()
	made.fails = keptTry(2)[1]
	code, text, _ := attempt(t, made)
	if code != 70 || text != unlearned || len(made.slots) != 2 {
		t.Errorf("run() = %d, %q, and leaves %v, want 70, %q", code, text, made.slots, unlearned)
	}
}

func TestTryStickNeedsRootAndNoName(t *testing.T) {
	t.Parallel()

	answers(t, "try-stick", nil, 77, "monad-disks: try-stick needs root: run it through sudo\n")
	answers(t, "try-stick /dev/disk/by-id/usb-new", nil, 64, usage)
	if !strings.Contains(usage, "\n       monad-disks try-stick\n") {
		t.Errorf("the usage does not name try-stick: %q", usage)
	}
}

func deadTry() []string {
	return writes(`{"full":"2026-12-01T12:00:00Z","cut":"2026-12-24T12:00:00Z"}`, tryFile)
}

func keptTry(keys int) []string {
	kept := fmt.Sprintf(`{"full":"2026-12-24T12:00:00Z","keys":%d}`, keys)

	return append([]string{dumpsKeys}, writes(kept, tryFile)...)
}

func stickDead(date string) string {
	return "not whole\n  on " + date + " it did not open the system: before the next restart, " +
		"run sudo monad-disks stick with its name, one of /dev/disk/by-id/usb-*, which tries it " +
		"again, and makes a new one of it only when it still does not. When it refuses that one, " +
		"pull it out, and name another USB stick. sudo journalctl --unit=" + tryUnit +
		" says why, unless stick tried it"
}
