// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:funlen,goconst,godoclint,maintidx // Names and fixtures are the specification.
package main

import (
	"maps"
	"slices"
	"strings"
	"syscall"
	"testing"
)

const (
	dropShown = "rm --force --dir /run/monad-disks-read"
	halfway   = "it stopped halfway: while monad-disks status shows what is set aside, run this " +
		"again"
	lostBeside = lostInUse + ". sudo journalctl --since='2026-12-24 12:00' " +
		"--grep='scrub.*path' names the files that hold them, not all when they are many"
)

func TestKeepErasesNothingBesideFilesThatDoNotRead(t *testing.T) {
	t.Parallel()

	const lost = "monad-disks: nothing was erased: files in use do not read, and the journal " +
		"names them as said above. /disk/b may still have them, and sudo monad-disks look " +
		"%/disk/b shows them: copy each over the one in use, then run this again"
	system := strings.Replace(lost, "%", "", 1) + fromMenu + "\n"
	unread := "monad-disks: nothing was erased: a line " +
		"above says why the disks in use were not read\n"
	for name, test := range map[string]struct {
		change func(test *trial)
		says   string
		text   string
	}{
		"of the system": {func(test *trial) {
			test.prints[part1] = "damaged"
		}, lostBeside, system},
		"at the start of the system": {func(test *trial) {
			test.fails = headers
		}, lostBeside, system},
		"of a disk that has blocks it could not write, beside a whole one": {func(test *trial) {
			test.changed[system0+"bad_blocks"], test.prints[part1] = "8 8", "damaged"
			test.changed[system2+"state"] = "in_sync"
		}, lostBeside, system},
		"of the closed fast data": {
			func(test *trial) {
				asideInBoth(test)
				closes(test)
				test.prints[partFast] = "damaged"
			}, strings.NewReplacer("system", "fast").Replace(lostBeside),
			strings.Replace(lost, "%", "--write ", 1) + ". If it names none, what does not " +
				"read is in no file: copy what you need of both to another machine, and install " +
				"this server again\n",
		},
		"as a file swaps": {func(test *trial) {
			test.changed["proc/swaps"] = "Filename Type\n/swap file"
		}, "a swap file is in use, and a scrub skips the blocks around it: run sudo swapoff " +
			"/swap, then sudo monad-disks keep /disk/a", unread},
		"as a person reads them too": {func(test *trial) {
			test.fails, test.how = part1, syscall.EINPROGRESS
		}, syscall.EINPROGRESS.Error() + ": run sudo btrfs scrub cancel /, then sudo " +
			"monad-disks keep /disk/a", unread},
		"as the closed fast data do not open": {func(test *trial) {
			asideInBoth(test)
			closes(test)
			test.fails = openOld
		}, strings.TrimSuffix(lostFast, tryAgain) + ". To try again: sudo monad-disks keep " +
			"/disk/a", unread},
		"as nothing can hold what the opening of the fast data changes": {func(test *trial) {
			asideInBoth(test)
			closes(test)
			test.fails = hideNew
		}, unread1 + "a step failed. To try again: sudo monad-disks keep /disk/a", unread},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			kept := asideOne()
			unpaired(kept)
			test.change(kept)
			code, text, seen := runKeep(t, kept)
			if code != 65 || text != test.text || !slices.Contains(seen, test.says) ||
				slices.Contains(seen, askErase) || slices.Contains(seen, takes) {
				t.Errorf("run() = %d, %q after %q, want %q, %q", code, text, seen, test.says,
					test.text)
			}
		})
	}
}

func TestKeepReadsUntilThisStartHasReadAll(t *testing.T) {
	t.Parallel()

	const began = `{"began":"2026-12-24T11:00:00Z","start":"%","disks":["integrity-system-0"],` +
		`"parts":[0]}`
	for name, test := range map[string]struct {
		change func(test *trial)
		reads  []string
	}{
		"from where it was cut": {func(test *trial) {
			test.changed[wasRead] = strings.Replace(began, "%", "this start", 1)
		}, []string{part2}},
		"again after another start": {func(test *trial) {
			test.changed[wasRead] = strings.Replace(began, "%", "one before", 1)
		}, []string{part1, part2}},
		"again after a read before an old disk": {func(test *trial) {
			test.changed[wasRead] = strings.Replace(began, `"start":"%",`, "", 1)
		}, []string{part1, part2}},
		"of a disk that has blocks it could not write, beside a whole one": {func(test *trial) {
			test.changed[system0+"bad_blocks"], test.changed[system2+"state"] = "8 8", "in_sync"
			test.size = 16 << 30
		}, []string{part1}},
		"once beside two old disks": {func(test *trial) {
			asideTwo(test)
			test.size = 1 << 30
		}, []string{part1}},
		"and nothing with two whole disks in use": {func(test *trial) {
			test.changed[system2+"state"] = "in_sync"
		}, nil},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			kept := asideOne()
			unpaired(kept)
			kept.size = 17 << 30
			test.change(kept)
			code, _, seen := runKeep(t, kept)
			reads := slices.DeleteFunc(slices.Clone(seen), func(line string) bool {
				return !strings.HasPrefix(line, "scrub ") && line != allSystem
			})
			if code != 0 || !slices.Equal(reads, test.reads) || !slices.Contains(seen, enterOld) ||
				times(seen, headers) > 1 ||
				slices.Contains(seen, keepsOn) != (test.reads != nil) {
				t.Errorf("run() = %d after %q, want %q read", code, seen, test.reads)
			}
		})
	}
}

func TestKeepAsksOnlyWithTheReadThatStillHolds(t *testing.T) {
	t.Parallel()

	const (
		stopped = "monad-disks: nothing was erased: it was stopped before it had read all\n"
		old     = "monad-disks: what the disks in use hold was read too long ago, or they " +
			"changed since: run this again\n"
	)
	for name, test := range map[string]struct {
		change func(test *trial)
		text   string
		asks   bool
	}{
		"not when it is stopped": {func(test *trial) { test.cut = part1 }, stopped, false},
		"not when a week went by since": {func(test *trial) {
			test.effects[askErase] = map[string]string{
				wasRead: strings.NewReplacer("24T12:00:00", "17T11:59:59", `"disks"`,
					`"start":"this start","disks"`).Replace(firstRead),
			}
		}, old, true},
		"nor when another disk is in use too since": {func(test *trial) {
			test.effects[askErase] = map[string]string{
				system2 + "state": "in_sync", system2 + "bad_blocks": "8 8",
			}
		}, old, true},
		"nor when one of two whole ones is not since": {func(test *trial) {
			test.changed[system2+"state"] = "in_sync"
			test.effects[askErase] = map[string]string{system0 + "bad_blocks": "8 8"}
		}, old, true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			kept := asideOne()
			unpaired(kept)
			test.change(kept)
			code, text, seen := runKeep(t, kept)
			if code != 65 || text != test.text || slices.Contains(seen, askErase) != test.asks ||
				slices.Contains(seen, enterOld) {
				t.Errorf("run() = %d, %q after %q, want %q", code, text, seen, test.text)
			}
		})
	}
}

func TestKeepTakesAwayTheFolderOfItsRead(t *testing.T) {
	t.Parallel()

	stays := asideOne()
	asideInBoth(stays)
	closes(stays)
	unpaired(stays)
	stays.fails = dropShown
	if code, text, seen := runKeep(t, stays); code != 70 || slices.Contains(seen, askErase) ||
		text != "monad-disks: "+errStep.Error()+"\n" {
		t.Errorf("run() = %d, %q after %q, want nothing asked", code, text, seen)
	}

	cut := asideOne()
	asideInBoth(cut)
	closes(cut)
	unpaired(cut)
	cut.cut = partFast
	if code, _, seen := runKeep(t, cut); code != 65 || !slices.Contains(seen, dropShown) {
		t.Errorf("run() = %d after %q, want %q", code, seen, dropShown)
	}
}

func TestKeepGoesOnAfterACut(t *testing.T) {
	t.Parallel()

	first := asideOne()
	asideInBoth(first)
	drop := "rm --force /" + keptFast
	first.fails = drop + "\n" + enterOld
	last := slices.Concat([]string{drop}, unchecked("md_system"),
		[]string{enterOld, startRead})
	code, text, seen := runKeep(t, first)
	if code != 70 || !strings.HasSuffix(text, halfway+" to go on. The next starts go on from the "+
		"disks in use\n"+errStep.Error()+"\n") || !slices.Contains(seen, enterCache) ||
		!slices.Equal(seen[len(seen)-len(last):], last) {
		t.Errorf("run() = %d, %q after %q, want %q last", code, text, seen, last)
	}

	again := asideOne()
	asideInBoth(again)
	again.gone = []string{system + "dev-dm-1/"}
	again.changed[fast+"dev-dm-5/state"] = "spare"
	code, text, seen = runKeep(t, again)
	if code != 0 || text != "/disk/a"+keeping || slices.Contains(seen, enterCache) ||
		!slices.Contains(seen, enterOld) {
		t.Errorf("run() = %d, %q after %q, want it to erase the system alone", code, text, seen)
	}
}

func TestKeepSaysNothingOfTheStartsAfterAFailureOnTheFastData(t *testing.T) {
	t.Parallel()

	alone := asideOne()
	asideInFast(alone)
	alone.fails = enterCache
	if code, text, seen := runKeep(t, alone); code != 70 || !strings.HasSuffix(text, halfway+"\n") {
		t.Errorf("run() = %d, %q after %q, want nothing said of the starts", code, text, seen)
	}
}

// closes leaves the fast data closed, as while a disk of them is set aside, and lets a read open
// them on their own.
func closes(test *trial) {
	const file = "proc/self/mountinfo"
	mounts := strings.Replace(whole(), "/persist/fast", "/elsewhere", 1) + startA
	open := toOpen()
	maps.Copy(test.effects, open.effects)
	maps.Copy(test.prints, map[string]string{
		loopNew: open.prints[loopNew], fills: open.prints[fills],
		"read | blockdev --getsz /dev/mapper/read-fast": "4096\n",
	})
	test.changed[file] = mounts
	test.effects[mountFast] = map[string]string{
		file: mounts + strings.TrimPrefix(open.effects[mountFast][file],
			mounted("/", "/persist/large")),
	}
	test.effects[leaveFast][file] = mounts
}

func asideInFast(test *trial) {
	asideInBoth(test)
	test.gone = append(test.gone, system+"dev-dm-0/")
	test.changed[asideDisks] += "integrity-system-0" + wroteOn
	test.changed[system+"dev-dm-2/state"] = "in_sync"
	test.changed["proc/self/mountinfo"] = whole()
}
