// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:funlen,goconst,godoclint,maintidx,wrapcheck // Names and fixtures are the specification.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"testing"
)

const (
	askClose  = "systemd-ask-password -n --timeout=0 --echo=yes Type close to go on:"
	dumpsKeys = "read | cryptsetup luksDump --dump-json-metadata --disable-locks /dev/md_system"
	keysShut  = "closed: only this stick and the recovery passphrase open the disks in use"
	olderStay = "nothing was closed, as close was not typed: the older keys still open the " +
		"system of this server, for whoever has one and a disk of it. Run this again with this " +
		"stick to close them, or destroy the older sticks once the server restarted by itself"
	olderDisks = "\nThese do not hold the system in use, and what they may hold of it from " +
		"before still opens with the older keys, so destroy the older sticks all the same:"
	spareDisks  = olderDisks + "\n  /disk/c\n  /disk/d"
	stillOpened = "\nthis stick opens the system of this server, and so does each older key that " +
		"was not closed yet: run this again with this stick\n"
)

type statusError int

func (status statusError) Error() string { return "exit status " + strconv.Itoa(int(status)) }

func (status statusError) ExitCode() int { return int(status) }

func TestStickClosesTheOlderKeysOnceCloseIsTyped(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		change func(test *trial)
		slots  map[int]string
		left   map[int]string
		want   []string
	}{
		"one": {
			func(*trial) {},
			map[int]string{0: "older", 1: "typed", 2: "key"},
			map[int]string{1: "typed", 2: "key"},
			slices.Concat(
				[]string{counts(3), askKey, keyOpens, triesTyped(0), triesTyped(1), triesTyped(2)},
				[]string{triesKey(0), triesKey(2), closing(1, "0") + spareDisks, untyped},
				[]string{askClose, killsSlot("0"), keysShut}, keptTry(2),
			),
		},
		"each of many, whatever their place, and no second one of what stays": {
			func(*trial) {},
			map[int]string{
				0: "key", 1: "older", 2: "typed", 3: "key", 4: "by hand", 9: "typed", 10: "lost",
			},
			map[int]string{0: "key", 2: "typed", 3: "key", 9: "typed"},
			slices.Concat(
				[]string{counts(7), askKey, keyOpens, triesTyped(0), triesTyped(1), triesTyped(2)},
				[]string{triesTyped(3), triesTyped(4), triesTyped(9), triesTyped(10)},
				[]string{triesKey(0), triesKey(1), triesKey(3), triesKey(4), triesKey(10)},
				[]string{closing(3, "1, 4, 10") + spareDisks, untyped, askClose},
				[]string{killsSlot("1"), killsSlot("4"), killsSlot("10"), keysShut}, keptTry(4),
			),
		},
		"and names no disk when each holds the system in use": {
			func(test *trial) {
				test.changed[system+"dev-dm-2/state"] = "in_sync,write_mostly"
				test.changed[system+"dev-dm-3/state"] = "in_sync"
			},
			map[int]string{0: "older", 1: "typed", 2: "key"},
			map[int]string{1: "typed", 2: "key"},
			slices.Concat(
				[]string{counts(3), askKey, keyOpens, triesTyped(0), triesTyped(1), triesTyped(2)},
				[]string{triesKey(0), triesKey(2), closing(1, "0"), untyped, askClose},
				[]string{killsSlot("0"), keysShut}, keptTry(2),
			),
		},
		"but asks nothing when each is one of the two that stay": {
			func(*trial) {},
			map[int]string{0: "typed", 1: "key", 2: "typed"},
			map[int]string{0: "typed", 1: "key", 2: "typed"},
			[]string{
				counts(3), askKey, keyOpens, triesTyped(0), triesTyped(1), triesTyped(2),
				triesKey(1), "each of them is the one of this stick or the recovery passphrase: " +
					"nothing to close",
			},
		},
		"and says nothing of them with none": {
			func(*trial) {},
			map[int]string{0: "typed", 1: "key"},
			map[int]string{0: "typed", 1: "key"},
			nil,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			made := goodStick(test.slots)
			test.change(made)
			code, text, seen := attempt(t, made)
			want := slices.Concat([]string{onTerminal, seesStick, triesStick},
				keptTry(len(test.slots)), []string{stickLeft, dumpsKeys}, test.want)
			if code != 0 || text != stickOpens || !slices.Equal(seen, want) ||
				!maps.Equal(made.slots, test.left) {
				t.Errorf("run() = %d, %q, %q, and leaves %v, want %q, and %v",
					code, text, seen, made.slots, want, test.left)
			}
		})
	}
}

func TestStickKeepsTheOlderKeysUnlessCloseIsTyped(t *testing.T) {
	t.Parallel()

	for _, given := range []func() *trial{blankStick, olderStick} {
		for _, typed := range []string{
			"", "\n", "yes\n", "erase\n", "Close\n", "close it\n", "do not close\n",
		} {
			leavesOlder(t, given(), func(test *trial) { test.prints[askClose] = typed })
		}
		leavesOlder(t, given(), func(test *trial) { test.fails = askClose })
		leavesOlder(t, given(), func(test *trial) { test.cut = askClose })
		leavesOlder(t, given(), func(test *trial) { test.cut = triesTyped(0) })
	}
}

func TestStickClosesNoKeyWhenItIsNotSureWhichAreOlder(t *testing.T) {
	t.Parallel()

	const (
		someKey = "which keys are the one of this stick and the recovery passphrase is not known"
		unread  = "read which keys open the system: unexpected end of JSON input"
	)
	for name, test := range map[string]struct {
		change func(test *trial)
		want   string
		code   int
	}{
		"no passphrase": {
			func(test *trial) { test.fails = askKey },
			"no passphrase was given: a step failed", 65,
		},
		"a wrong passphrase": {
			func(test *trial) { test.prints[askKey] = "wrong" },
			"the passphrase does not open the system of this server: exit status 2", 65,
		},
		"an empty passphrase, with which cryptsetup closes any": {
			func(test *trial) { test.prints[askKey] = "" },
			"the passphrase does not open the system of this server: exit status 1", 65,
		},
		"no slot opens with the passphrase": {
			func(test *trial) { test.fails, test.how = triesTyped(1), statusError(2) },
			someKey, 70,
		},
		"no slot opens with the stick": {
			func(test *trial) { test.fails, test.how = triesKey(2), statusError(2) },
			someKey, 70,
		},
		"no memory for the try of a slot": {
			func(test *trial) { test.fails, test.how = triesTyped(0), statusError(3) },
			"exit status 3", 70,
		},
		"a try that a signal ended": {
			func(test *trial) { test.fails, test.how = triesTyped(0), statusError(-1) },
			"exit status -1", 70,
		},
		"the stick is pulled out before its try": {
			func(test *trial) { test.fails, test.how = triesKey(0), statusError(1) },
			"exit status 1", 70,
		},
		"a try that never started": {
			func(test *trial) { test.fails = triesTyped(2) }, "a step failed", 70,
		},
		"a disk whose state does not read": {
			func(test *trial) {
				test.effects = map[string]map[string]string{
					triesKey(2): {system + "dev-dm-0/state": folder},
				}
			},
			"read the kernel: read " + system + "dev-dm-0/state: is a directory", 70,
		},
		"what was typed before is not forgotten": {
			func(test *trial) { test.fails = untyped }, "a step failed", 70,
		},
		"the slots read as nothing": {
			func(test *trial) { test.prints[dumpsKeys+later] = "" }, unread, 70,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			made := olderStick()
			test.change(made)
			before := maps.Clone(made.slots)
			code, text, _ := attempt(t, made)
			if code != test.code || text != "monad-disks: "+test.want+stillOpened ||
				!maps.Equal(made.slots, before) {
				t.Errorf("run() = %d, %q, and leaves %v, want %d, %q",
					code, text, made.slots, test.code, test.want+stillOpened)
			}
		})
	}
}

func TestStickClosesTheRestOnTheNextRunWhenOneStopsHalfway(t *testing.T) {
	t.Parallel()

	for stopped, left := range map[string]map[int]string{
		"0": {0: "older", 1: "typed", 2: "key", 3: "lost"}, "3": {1: "typed", 2: "key", 3: "lost"},
	} {
		made := olderStick()
		made.slots[3] = "lost"
		made.fails = killsSlot(stopped)
		code, text, _ := attempt(t, made)
		if code != 70 || text != "monad-disks: a step failed"+stillOpened ||
			!maps.Equal(made.slots, left) {
			t.Errorf(
				"stopped at %q: run() = %d, %q, and leaves %v",
				stopped,
				code,
				text,
				made.slots,
			)
		}
		again, want := goodStick(made.slots), map[int]string{1: "typed", 2: "key"}
		if code, _, _ = attempt(t, again); code != 0 || !maps.Equal(again.slots, want) {
			t.Errorf("after %q: run() = %d, and leaves %v", stopped, code, again.slots)
		}
	}
}

func TestStickClosesAllOnceItBeganAlsoWhenItsSessionCloses(t *testing.T) {
	t.Parallel()

	for _, step := range []string{killsSlot("0"), killsSlot("3"), keptTry(2)[1]} {
		made := olderStick()
		made.slots[3], made.cut = "lost", step
		code, text, _ := attempt(t, made)
		want := map[int]string{1: "typed", 2: "key"}
		if code != 0 || text != stickOpens || !maps.Equal(made.slots, want) {
			t.Errorf("closed at %q: run() = %d, %q, and leaves %v", step, code, text, made.slots)
		}
	}
}

func TestStickHoldsItsTurnUntilTheLastOlderKeyIsClosed(t *testing.T) {
	t.Parallel()

	for _, given := range []func() *trial{blankStick, olderStick} {
		made := given()
		made.slots[9] = "lost"
		code, text, _ := attempt(t, made)
		if code != 0 || text != stickOpens || len(made.letGo) != 2 ||
			!maps.Equal(made.letGo, made.slots) {
			t.Errorf("run() = %d, %q, lets its turn go with %v, and leaves %v",
				code, text, made.letGo, made.slots)
		}
	}
	failed := olderStick()
	failed.slots[9], failed.fails = "lost", killsSlot("9")
	if code, _, _ := attempt(t, failed); code != 70 || !maps.Equal(failed.letGo, failed.slots) {
		t.Errorf("run() = %d, lets its turn go with %v, and leaves %v",
			code, failed.letGo, failed.slots)
	}
}

func TestTheFakeHeaderAnswersAsCryptsetup(t *testing.T) {
	t.Parallel()

	const (
		kill = "cryptsetup luksKillSlot --batch-mode --key-file=- /dev/md_system "
		try  = "cryptsetup open --test-passphrase --key-file=- --key-slot="
	)
	for _, test := range []struct {
		want        error
		given, line string
		left        int
	}{
		{nil, "typed", try + "1 /dev/md_system", 3},
		{statusError(2), "typed", try + "0 /dev/md_system", 3},
		{statusError(1), "typed", try + "3 /dev/md_system", 3},
		{statusError(1), "", try + "1 /dev/md_system", 3},
		{nil, "typed", kill + "0", 2},
		{statusError(2), "typed", kill + "1", 3},
		{nil, "typed", kill + "2", 2},
		{statusError(1), "typed", kill + "3", 3},
		{statusError(2), "wrong", kill + "0", 3},
		{nil, "", kill + "1", 2},
	} {
		made := olderStick()
		_, failure := made.unlocks(test.given, strings.Fields(test.line))
		if !errors.Is(failure, test.want) || len(made.slots) != test.left {
			t.Errorf("%q | %s = %v, and leaves %v", test.given, test.line, failure, made.slots)
		}
	}
}

func asksToClose(apart string) []string {
	return []string{
		dumpsKeys, counts(3), triesTyped(0), triesTyped(1), triesTyped(2),
		triesKey(0), triesKey(2), closing(1, "0") + apart, untyped, askClose,
	}
}

func closesOne(apart string) []string {
	return slices.Concat(
		asksToClose(apart), []string{killsSlot("0"), keysShut}, keptTry(2),
	)
}

func closing(keys int, slots string) string {
	return fmt.Sprintf("keys that open the system of this server beside this stick and the "+
		"recovery passphrase: %d, in slot %s of sudo cryptsetup luksDump /dev/md_system. They "+
		"are those of the older sticks, which each copy of one has too, and any added by hand. "+
		"Once closed they open no disk in use any more, and there is no way back. Then only this "+
		"stick and the recovery passphrase do: have that passphrase at hand, as nothing else "+
		"starts the server if this stick does not", keys, slots)
}

func counts(keys int) string {
	return fmt.Sprintf("%d keys open the system: this stick, the recovery passphrase, and maybe "+
		"older ones. Which those are takes some seconds for each key", keys)
}

func goodStick(slots map[int]string) *trial {
	made := blankStick()
	made.changed["sys/class/block/sdg1/uevent"] = "PARTN=1\nPARTUUID=5d4b"
	made.slots = maps.Clone(slots)

	return made
}

func leavesOlder(t *testing.T, made *trial, change func(test *trial)) {
	t.Helper()

	change(made)
	code, text, seen := attempt(t, made)
	if code != 0 || text != stickOpens || seen[len(seen)-1] != olderStay ||
		made.slots[0] != "older" || len(made.slots) != 3 {
		t.Errorf("run() = %d, %q, %q, and leaves %v", code, text, seen, made.slots)
	}
}

func killsSlot(slot string) string {
	return "typed | cryptsetup luksKillSlot --batch-mode --key-file=- /dev/md_system " + slot
}

func olderStick() *trial {
	return goodStick(map[int]string{0: "older", 1: "typed", 2: "key"})
}

func triesKey(slot int) string {
	return fmt.Sprintf("cryptsetup open --test-passphrase --key-slot=%d "+
		"--key-file=/dev/disk/by-partuuid/5d4b --keyfile-size=4096 /dev/md_system", slot)
}

func triesTyped(slot int) string {
	return fmt.Sprintf("typed | cryptsetup open --test-passphrase --key-slot=%d --key-file=- "+
		"/dev/md_system", slot)
}

func (test *trial) says(
	given string, words []string, prints map[string]string, line string,
) (string, error) {
	said, isSet := prints[line]
	if isSet || test.slots == nil || words[0] != "cryptsetup" {
		return said, nil
	}

	return test.unlocks(given, words)
}

// unlocks answers as cryptsetup 2.8.9 does on a header with these slots: when nothing is typed, it
// closes any of them.
func (test *trial) unlocks(given string, words []string) (string, error) {
	place := words[len(words)-1]
	for _, word := range words {
		if slot, isSlot := strings.CutPrefix(word, "--key-slot="); isSlot {
			place = slot
		}
		if strings.HasPrefix(word, "--key-file=/dev/") {
			given = test.prints[readStick]
		}
	}
	slot, noSlot := strconv.Atoi(place)
	if noSlot != nil {
		slot = -1
	}
	if _, isThere := test.slots[slot]; slot >= 0 && !isThere {
		return "", statusError(1)
	}

	return map[string]func(given string, slot int) (string, error){
		"luksAddKey": test.addsKey, "luksDump": test.dumpsSlots, "luksKillSlot": test.killsKey,
		"open": test.opensKey,
	}[words[1]](given, slot)
}

func (test *trial) addsKey(given string, _ int) (string, error) {
	if !test.hasKey(given, func(int) bool { return true }) {
		return "", statusError(2)
	}
	free := 0
	for test.slots[free] != "" {
		free++
	}
	test.slots[free] = test.prints[readStick]

	return "", nil
}

func (test *trial) dumpsSlots(string, int) (string, error) {
	printed, failure := json.Marshal(map[string]any{"keyslots": test.slots})

	return string(printed), failure
}

func (test *trial) hasKey(given string, asked func(slot int) bool) bool {
	for slot, key := range test.slots {
		if asked(slot) && key == given {
			return true
		}
	}

	return false
}

func (test *trial) killsKey(given string, slot int) (string, error) {
	if given != "" && !test.hasKey(given, func(other int) bool { return other != slot }) {
		return "", statusError(2)
	}
	delete(test.slots, slot)

	return "", nil
}

func (test *trial) opensKey(given string, slot int) (string, error) {
	if given == "" {
		return "", statusError(1)
	}
	if !test.hasKey(given, func(other int) bool { return slot < 0 || other == slot }) {
		return "", statusError(2)
	}

	return "", nil
}
