// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Names and fixtures are the specification.
package main

import (
	"slices"
	"strings"
	"testing"
)

const (
	addsStick = "typed | cryptsetup luksAddKey --batch-mode --key-file=- " +
		"--new-keyfile=/dev/disk/by-partuuid/5d4b --new-keyfile-size=4096 /dev/md_system"
	drawsKey  = "read | dd bs=4096 count=1 iflag=fullblock status=none if=/dev/urandom"
	newStick  = "/dev/disk/by-id/usb-new"
	readStick = "read | dd bs=4096 count=1 iflag=fullblock status=none " +
		"if=/dev/disk/by-partuuid/5d4b iflag=direct"
	seesStick = "monad-disk-readable /dev/disk/by-id/usb-new"
	showStick = "read | lsblk --properties-by=blkid " +
		"--output=NAME,SIZE,FSTYPE,LABEL,PARTLABEL,MODEL /dev/disk/by-id/usb-new"
	stickHolds = "this erases for good all that /dev/disk/by-id/usb-new holds. A part with no " +
		"FSTYPE may hold data too, and monad-key is the key of a server:\nsdg 58G vfat HOLIDAYS"
	stickKnown = "the key on this stick does not open the system"
	stickLeft  = "nothing was written: this stick opens the system already"
	stickOpens = "/dev/disk/by-id/usb-new opens the system of this server: leave it in the " +
		"server.\nRestart once near its screen: if it asks for the recovery passphrase, type it, " +
		"then run this again with another stick.\n"
	tableStick = "label: gpt\nsize=1MiB, uuid=5d4b, name=monad-key\n | " +
		"sfdisk --wipe=always --wipe-partitions=always /dev/disk/by-id/usb-new"
	triesStick = "cryptsetup open --test-passphrase --key-file=/dev/disk/by-partuuid/5d4b " +
		"--keyfile-size=4096 /dev/md_system"
	writeStick = "key | dd bs=4096 count=1 iflag=fullblock status=none " +
		"of=/dev/disk/by-id/usb-new-part1 conv=nocreat,fsync"
)

func TestStickGivesTheServerANewKey(t *testing.T) {
	t.Parallel()

	asks := []string{askKey, keyOpens, showStick, stickHolds, untyped, askErase}
	looks := []string{onTerminal, seesStick}
	apart := []string{leavesOut("/disk/a"), leavesOut("/disk/b")}
	makes := slices.Concat(deadTry(), stickWrites(), keptTry(3), closesOne(spareDisks))
	usual := slices.Concat(looks, asks, makes)
	opens := slices.Concat([]string{triesStick}, keptTry(2), []string{stickLeft, dumpsKeys})
	bothOut := olderDisks + "\n  /disk/a\n  /disk/b\n  /disk/c\n  /disk/d"
	for name, test := range map[string]struct {
		change func(test *trial)
		want   []string
	}{
		"on a stick from a shop": {func(*trial) {}, usual},
		"on one that a cut run left with a key that opens nothing": {func(test *trial) {
			test.changed["sys/class/block/sdg1/uevent"] = "PARTN=1\nPARTUUID=5d4b"
		}, slices.Concat(looks, []string{triesStick}, deadTry(), []string{stickKnown}, asks,
			makes)},
		"unless the stick, said dead, opens the system already": {func(test *trial) {
			test.changed[results+"stick.json"] = `{"cut": "2026-12-20T12:00:00Z"}`
			test.changed["sys/class/block/sdg1/uevent"] = "PARTN=1\nPARTUUID=5d4b"
			test.slots = map[int]string{1: "typed", 4: "key"}
		}, slices.Concat(looks, opens)},
		"while a version is on trial": {func(test *trial) {
			test.changed[boots], test.fails = "", asksTrial
		}, usual},
		"whatever became of the fast data": {func(test *trial) {
			test.changed[fast+"dev-dm-4/state"] = "faulty"
			test.changed[fast+"dev-dm-5/state"] = "faulty"
		}, usual},
		"and names first each disk whose copy of the system does not get it": {
			func(test *trial) {
				test.changed[system+"dev-dm-0/state"] = "faulty"
				test.gone = []string{system + "dev-dm-1/"}
			}, slices.Concat(looks, apart, asks, deadTry(), stickWrites(), keptTry(3),
				closesOne(bothOut)),
		},
		"or did not get the one that this stick holds": {func(test *trial) {
			test.changed["sys/class/block/sdg1/uevent"] = "PARTN=1\nPARTUUID=5d4b"
			test.changed[system+"dev-dm-0/state"] = "faulty"
			test.gone = []string{system + "dev-dm-1/"}
			test.slots = map[int]string{1: "typed", 4: "key"}
		}, slices.Concat(looks, apart, opens)},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			made := blankStick()
			test.change(made)
			code, text, seen := attempt(t, made)
			if code != 0 || text != stickOpens || !slices.Equal(seen, test.want) {
				t.Errorf("run() = %d, %q, %q, want 0, %q", code, text, seen, test.want)
			}
		})
	}
}

func TestStickEndsItsWritesWhenItsSessionCloses(t *testing.T) {
	t.Parallel()

	makes := slices.Concat(deadTry(), stickWrites(), keptTry(3))
	ends := slices.Concat(makes, []string{dumpsKeys, counts(3), olderStay})
	for _, step := range makes {
		made := blankStick()
		made.cut = step
		code, text, seen := attempt(t, made)
		if code != 0 || text != stickOpens || made.slots[0] != "older" ||
			!slices.Equal(seen[8:], ends) {
			t.Errorf("closed at %q: run() = %d, %q, %q", step, code, text, seen)
		}
	}
}

func TestStickLetsNoKeyInThatTheStickDoesNotGiveBack(t *testing.T) {
	t.Parallel()

	const after = "\nthe disks lost nothing, and what opened them still does, but what " +
		"/dev/disk/by-id/usb-new held may be lost, and it may not start this server: until this " +
		"ends well, a start with no other key stick asks for the recovery passphrase. Run this " +
		"again, with another stick if it stops here again\n"
	stops := func(test *trial, last, why string) {
		code, text, seen := attempt(t, test)
		ran := slices.Concat(deadTry(), stickWrites()[:slices.Index(stickWrites(), last)+1])
		if code != 70 || text != "monad-disks: "+why+after || !slices.Equal(seen[8:], ran) {
			t.Errorf("stopped at %q: run() = %d, %q, %q", last, code, text, seen)
		}
	}
	for _, step := range stickWrites() {
		failed := blankStick()
		failed.fails = step
		stops(failed, step, "a step failed")
	}
	for _, back := range []string{"", "ke", "another key"} {
		lies := blankStick()
		lies.prints[readStick] = back
		stops(lies, readStick, "the stick does not give back the key written on it")
	}
}

func TestStickRefusesWhatItMustNotErase(t *testing.T) {
	t.Parallel()

	for want, change := range map[string]func(test *trial){
		"stick asks before it erases: run it in a terminal": func(test *trial) {
			test.fails = onTerminal
		},
		"/dev/sdg is not the name of a USB stick: ls /dev/disk/by-id/usb-* shows them": func(
			test *trial,
		) {
			test.asked = "stick /dev/sdg"
			test.changed["dev/sdg"] = ""
		},
		newStick + " is missing": func(test *trial) {
			test.gone = []string{"dev/disk/by-id/usb-new"}
		},
		newStick + " is a part of a stick: name the whole stick": func(test *trial) {
			test.changed["sys/class/block/sdg/partition"] = "1"
		},
		newStick + " is a disk of this server": func(test *trial) {
			test.changed["disk/d"] = "->../dev/sdg"
		},
		"/dev/sdf1 is on another key stick of this server, and a start could take that one: pull " +
			"it out, then run this again": func(test *trial) {
			test.changed["sys/class/block/sdf1/uevent"] = "PARTN=1\nPARTUUID=5d4b"
		},
		newStick + " cannot be read, and nothing was written to it: a step failed": func(
			test *trial,
		) {
			test.fails = seesStick
		},
		newStick + " is in use, see lsblk, or cannot be read: a step failed": func(test *trial) {
			test.busy = errStep
		},
		"no passphrase was given: a step failed": func(test *trial) { test.fails = askKey },
		"the passphrase does not open the system of this server: a step failed": func(
			test *trial,
		) {
			test.fails = keyOpens
		},
		"nothing was erased: what " + newStick + " holds is not known: a step failed": func(
			test *trial,
		) {
			test.fails = showStick
		},
		"nothing was erased: erase was not typed": func(test *trial) {
			test.prints[askErase] = "yes\n"
		},
		"no disk can enter now: " + holder + " runs. Wait for its end, then type this command " +
			"again": func(test *trial) {
			test.holder = holder
		},
	} {
		sparesStick(t, want, change)
	}
}

func TestStickRefusesEachDiskAndEachWordThatIsNotErase(t *testing.T) {
	t.Parallel()

	for _, disk := range []string{"disk/a", "disk/b", "disk/c", "disk/d"} {
		sparesStick(t, newStick+" is a disk of this server", func(test *trial) {
			test.changed[disk] = "->../dev/sdg"
		})
	}
	const inside = "/dev/disk/by-id/ata-new"
	sparesStick(t, inside+" is not the name of a USB stick: ls /dev/disk/by-id/usb-* shows them",
		func(test *trial) {
			test.asked, test.changed[inside[1:]] = "stick "+inside, "->../../sdg"
		})
	sparesStick(t, "/dev/sdf1 is on another key stick of this server, and a start could take that "+
		"one: pull it out, then run this again", func(test *trial) {
		for _, key := range []string{"sdf1", "sdg1"} {
			test.changed["sys/class/block/"+key+"/uevent"] = "PARTN=1\nPARTUUID=5d4b"
		}
	})
	sparesStick(t, "nothing was erased: erase was not typed", func(test *trial) {
		test.prints[askErase] = "do not erase\n"
	})
}

func TestStickWritesNothingWhenAStepBeforeFails(t *testing.T) {
	t.Parallel()

	unread, typed := blankStick(), blankStick()
	unread.changed["sys/class/block/sdf1/uevent"] = folder
	typed.fails = untyped
	for want, test := range map[string]*trial{
		"read the kernel: read sys/class/block/sdf1/uevent: is a directory": unread,
		"nothing was erased: a step failed":                                 typed,
	} {
		if code := unwritten(t, test, want); code != 70 {
			t.Errorf("run() = %d with %q, want 70", code, want)
		}
	}
	for _, step := range deadTry() {
		unmarked := blankStick()
		unmarked.fails = step
		if code := unwritten(t, unmarked, "nothing was erased: a step failed"); code != 70 {
			t.Errorf("stopped at %q: run() = %d, want 70", step, code)
		}
	}
	for _, step := range []string{seesStick, askKey, keyOpens, showStick, askErase} {
		closed := blankStick()
		closed.cut = step
		if code := unwritten(t, closed, ""); code != 65 {
			t.Errorf("closed at %q: run() = %d, want 65", step, code)
		}
	}
}

func TestStickNeedsRootAndOneName(t *testing.T) {
	t.Parallel()

	answers(t, "stick /dev/disk/by-id/usb-new", nil, 77,
		"monad-disks: stick needs root: run it through sudo\n")
	answers(t, "stick", nil, 64, usage)
	answers(t, "stick /dev/disk/by-id/usb-new /dev/disk/by-id/usb-old", nil, 64, usage)
	if !strings.Contains(usage, "closes them once close is typed: no\nolder stick, nor a copy") {
		t.Errorf("the help does not say what no longer opens the system: %q", usage)
	}
}

func TestKeepSaysToMakeAgainAStickThatTheDiskMayNotKnow(t *testing.T) {
	t.Parallel()

	const word = "\nIf you made a new key stick, or closed the older ones, after the disks " +
		"parted, run monad-disks stick again: the disk kept may not know it, and the older ones " +
		"may open it.\n"

	code, text, _ := runKeep(t, asideOne())
	if code != 0 || !strings.HasSuffix(text, word) {
		t.Errorf("run() = %d, %q, with no word on the stick", code, text)
	}
}

func blankStick() *trial {
	return &trial{
		asked:  "stick /dev/disk/by-id/usb-new",
		layout: away().layout,
		changed: map[string]string{
			plugged:                  erased,
			"dev/disk/by-id/usb-new": "->../../sdg", "sys/class/block/sdg/sdg1": "",
			"sys/class/block/sdf1/uevent": "PARTN=1\nPARTNAME=PARTUUID=5d4b\nPARTUUID=77aa",
		},
		prints: map[string]string{
			askClose: "close\n", askErase: "erase\n", drawsKey: "key", readStick: "key",
			showStick: "sdg 58G vfat HOLIDAYS\n",
		},
		slots: map[int]string{0: "older", 1: "typed"},
	}
}

func leavesOut(disk string) string {
	return disk + " is out of the system in use, and does not learn a new key: started from it, " +
		"the server then asks for the recovery passphrase, also when this stick opens it now"
}

func sparesStick(t *testing.T, want string, change func(test *trial)) {
	t.Helper()

	made := blankStick()
	change(made)
	if code := unwritten(t, made, want); code != 65 {
		t.Errorf("run() = %d with %q, want 65", code, want)
	}
}

func stickWrites() []string {
	return []string{
		drawsKey, tableStick, "udevadm settle", writeStick, readStick, addsStick, triesStick,
	}
}

func unwritten(t *testing.T, test *trial, want string) int {
	t.Helper()

	code, text, seen := attempt(t, test)
	if want != "" && text != "monad-disks: "+want+"\n" {
		t.Errorf("run() = %q, want %q", text, want)
	}
	for _, line := range seen {
		if slices.Contains(stickWrites(), line) {
			t.Errorf("run() ran %q before it stopped with %q", line, text)
		}
	}

	return code
}
