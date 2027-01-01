// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:dogsled,funlen,goconst,godoclint,maintidx // Names and fixtures are the specification.
package main

import (
	"context"
	"encoding/binary"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/andreaaazo/monad/monados/modules/disks/program/internal/sets"
)

const (
	onceAdded  = ", once added"
	alonePlace = "integrity-system-1 stays out of md_system, as it is: it had a place, and may " +
		"hold writes that the disks in use lack" + leaveIt + "; then do what it says"
	comesBack = "integrity-system-1 comes back to md_system once monad-disks-read.service has " +
		"read what the disks in use hold: monad-disks status says how much is left, and sudo " +
		"journalctl --unit=monad-disks-read.service says how it goes"
	dropRead  = "rm --force /" + wasRead
	firstRead = `{"began":"2026-12-24T12:00:00Z","moved":"2026-12-24T12:00:00Z",` + ofLegs +
		`"parts":[0]}`
	headers = "read | dd if=/dev/md_system of=/dev/null bs=1M count=17 iflag=direct status=none"

	lostNow = `{"began":"2026-12-24T12:00:00Z","moved":"2026-12-24T12:00:00Z",` +
		`"since":"2026-12-24T12:00:00Z",` + ofLegs + `"parts":[0]}`
	lostBlocks = lostInUse + ". monad-disks status says what to do"
	lostInUse  = "md_system holds blocks that do not read. Not added again, and left as on the " +
		"day it went out: integrity-system-1 of /disk/b, which may be the only one that still " +
		"has them. What else that disk holds may be in use: leave it connected"
	lastWeek = "2026-12-17T12:00:00Z"
	later    = ", again"
	notWhole = "integrity-system-1 stays out of md_system, as it is: no disk in use is a whole " +
		"copy of its array"
	ofLegs    = `"disks":["integrity-system-0"],"waits":["integrity-system-1"],`
	oldLeg    = "integrity-system-1 of /disk/b"
	oldLegs   = oldLeg + " and integrity-system-2 of /disk/c"
	part1     = "scrub / 0 17179869184"
	part2     = "scrub / 17179869184 34359738368"
	sound     = "each block that md_system holds reads"
	readUnit  = "monad-disks-read.service"
	startRead = "systemctl start --no-block " + readUnit
	stopRead  = "systemctl stop monad-disks-read.service"
	twoLeft   = "reading what md_system holds on integrity-system-0 before it adds " +
		"integrity-system-1 of /disk/b again: 2 of 2 parts of 16 GiB are left, and monad-disks " +
		"status says how much is left"
	unwritable = 8
	wasRead    = results + "md_system-read.json"
)

func TestReturnLeavesToAReadADiskThatHadAPlace(t *testing.T) {
	t.Parallel()

	asks := []string{
		backs + "5", backs + "1", raw + "1" + block, raw + "0" + block,
	}
	waits := slices.Concat(asks, []string{comesBack, startRead})
	added := slices.Concat(asks, []string{raw + "2" + block, dropRead},
		unchecked("md_system"),
		[]string{enterOld, "writemostly | tee /sys/block/md_system/md/dev-dm-1/state"})
	wasOut := func(test *trial) {
		wasIn(test)
		test.layout = withRead(test.layout)
	}
	took := func(test *trial) {
		wasOut(test)
		test.changed[system+"dev-dm-2/state"] = "in_sync"
	}
	returns(t, map[string]returned{
		"with one disk in use": {wasOut, waits},
		"with the slower one in use": {func(test *trial) {
			wasOut(test)
			test.changed[system+"dev-dm-0/state"] = "in_sync,write_mostly"
		}, waits},
		"with one that has blocks not written": {func(test *trial) {
			wasOut(test)
			test.changed[system+"dev-dm-0/bad_blocks"] = "8 16"
			test.prints[raw+"0"+block] = stamped(0, 0, 1, idle, idle)
		}, waits},
		"with a second one that has them": {func(test *trial) {
			took(test)
			test.changed[system+"dev-dm-2/bad_blocks"] = "8 16"
		}, append(added[:5:5], comesBack, startRead)},
		"but not with two whole ones": {took, added},
		"but none that ran alone": {func(test *trial) {
			wasOut(test)
			test.prints[asks[2]] = written(ourArray, 1, idle, 1, idle, idle)
		}, append(asks[:4:4], alonePlace, "integrity-system-1"+noted)},
		"nor a spare that had none": {func(test *trial) {
			wasOut(test)
			test.gone = []string{system + "dev-dm-2/"}
			test.changed[system+"dev-dm-1/state"] = "faulty"
		}, func() []string {
			before, whole, _ := asked()

			return slices.Concat(before, whole[:1], []string{
				bits + "2", dropRead, enterRest, markRest,
			})
		}()},
	})
	mute := away()
	wasOut(mute)
	mute.gone, mute.fails = append(mute.gone, system+"dev-dm-2/"), raw+"2"+block
	joins(t, mute, 70, failed, slices.Concat(asks, []string{
		backs + "2", raw + "2" + block,
		out2 + errStep.Error(), comesBack, startRead,
	}))
	refused := away()
	wasOut(refused)
	refused.fails = startRead
	joins(t, refused, 70, "monad-disks: a step failed\n", waits)
}

func TestReadGoesBeforeAnOldDisk(t *testing.T) {
	t.Parallel()

	begins, reads, enters := readings()
	pair := func(test *trial, line string) {
		test.size = 1 << 30
		test.changed[system+"dev-dm-2/state"] = "in_sync"
		test.changed[system+"dev-dm-2/bad_blocks"] = "8 16"
		test.effects[line] = map[string]string{system + "dev-dm-2/state": "faulty"}
		test.prints[line] = test.prints[strings.TrimSuffix(line, later)]
	}
	onTwo := func(parts string) []string {
		return recordOf(strings.Replace(firstRead, `"]`, `","integrity-system-2"]`, 1), parts)
	}
	one := func(lines ...string) []string {
		return append([]string{strings.Replace(lines[0], "2 of 2", "1 of 1", 1)}, lines[1:]...)
	}
	both := slices.Concat(begins[:4], []string{raw + "2" + block}, one(strings.Replace(
		begins[4], "system-0", "system-0 and integrity-system-2", 1,
	), headers), onTwo("null"), []string{part1})
	alone := slices.Concat(one(begins[4:]...), reads[:4], []string{sound}, enters)
	for name, test := range map[string]struct {
		change func(test *trial)
		want   []string
	}{
		"each part of what it holds": {func(*trial) {}, slices.Concat(begins, reads, enters)},
		"nothing, with none out":     {func(test *trial) { test.gone = nil }, nil},
		"nothing, with one out of an array that no read goes before": {func(test *trial) {
			test.gone = []string{fast + "dev-dm-5/"}
		}, nil},
		"nothing, in an array that does not run": {func(test *trial) {
			test.gone = append(test.gone, system+"degraded")
		}, nil},
		"alone, though one is out of another array too": {func(test *trial) {
			test.gone = append(test.gone, fast+"dev-dm-5/")
		}, slices.Concat(begins, reads, enters)},
		"nothing, once it may have written alone": {func(test *trial) {
			test.prints[enters[2]] = written(ourArray, 1, idle, 1, idle, idle)
		}, append(begins[:4:4], alonePlace)},
		"after it stops the scrub of the month": {func(test *trial) {
			test.fails, test.how, test.times = part1, syscall.EINPROGRESS, 1
		}, slices.Concat(begins, []string{part1, "systemctl stop " + systemScrub}, reads, enters)},
		"what a disk that died in it may have hidden": {func(test *trial) {
			pair(test, part1)
		}, slices.Concat(both, alone)},
		"what a disk that died after it may have hidden": {func(test *trial) {
			pair(test, enters[3]+later)
		}, slices.Concat(both, onTwo("[0]"), []string{sound}, enters[:4], alone)},
		"with blocks not written, which hold nothing": {func(test *trial) {
			test.changed[system+"dev-dm-0/bad_blocks"] = "8 16"
			test.prints[enters[3]] = stamped(0, 0, 1, idle, idle)
		}, slices.Concat(begins, reads, enters)},
		"with blocks that neither disk could write": {func(test *trial) {
			test.changed[system+"dev-dm-0/bad_blocks"] = "8 16"
			test.prints[enters[2]] = stamped(1, 0, 1, idle, idle)
			test.prints[enters[3]] = stamped(0, 0, 1, idle, idle)
		}, slices.Concat(begins, reads, enters)},
		"and leaves it out, once the disk in use is of another array": {func(test *trial) {
			test.prints[enters[3]+later] = written("theirs", 0, 0, 1, idle, idle)
		}, slices.Concat(begins, reads, enters[:4], []string{notWhole})},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			read := toRead()
			test.change(read)
			joins(t, read, 0, "", test.want)
		})
	}
}

func TestReadGoesOnFromWhatItKept(t *testing.T) {
	t.Parallel()

	began := func(at string) string {
		return strings.Replace(firstRead, "2026-12-24T12:00:00Z", at, 1)
	}
	for name, test := range map[string]struct {
		kept string
		want []string
	}{
		"of today":         {firstRead, []string{part2}},
		"of a week ago":    {began(lastWeek), []string{part2}},
		"of longer ago":    {began("2026-12-17T11:59:59Z"), []string{part1, part2}},
		"of a day to come": {began("2026-12-24T12:00:01Z"), []string{part1, part2}},
		"of another disk":  {strings.Replace(firstRead, "-0", "-2", 1), []string{part1, part2}},
		"of one disk more": {
			strings.Replace(firstRead, `"]`, `","x"]`, 1), []string{part1, part2},
		},
		"in words not its own": {
			strings.Replace(firstRead, "[0]", `[0,"1"]`, 1), []string{part1, part2},
		},
		"of the second part": {strings.Replace(firstRead, "[0]", "[1]", 1), []string{part1}},
		"of both":            {strings.Replace(firstRead, "[0]", "[0,1]", 1), nil},
		"of keep, before a restart": {
			strings.Replace(firstRead, `"disks"`, `"start":"another","disks"`, 1), []string{part2},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			read := toRead()
			read.changed[wasRead] = test.kept
			code, text, seen := attempt(t, read)
			scrubs := slices.DeleteFunc(slices.Clone(seen), func(line string) bool {
				return !strings.HasPrefix(line, "scrub ")
			})
			if code != 0 || text != "" || !slices.Equal(scrubs, test.want) ||
				!slices.Contains(seen, headers) || !slices.Contains(seen, enterOld) {
				t.Errorf("run() = %d, %q, %q, want %q", code, text, seen, test.want)
			}
		})
	}
	read := toRead()
	read.changed[wasRead] = began(lastWeek)
	grown := writes(strings.Replace(began(lastWeek), "[0]", "[0,1]", 1), "/"+wasRead)
	if _, _, seen := attempt(t, read); !slices.Contains(seen, grown[0]) {
		t.Errorf("run() writes %q, want the day that the read began kept", seen)
	}
	old := toRead()
	old.changed[wasRead] = strings.Replace(
		began("2026-12-17T11:59:59Z"), "[0]", `[0],"read":41,"held":100,"took":2460000000000`, 1,
	)
	if _, _, seen := attempt(t, old); !slices.Contains(seen, recordOf(firstRead, "[0]")[0]) {
		t.Errorf("run() writes %q, want nothing counted from longer than a week ago", seen)
	}
}

func TestReadKeepsAnOldDiskOut(t *testing.T) {
	t.Parallel()

	begins, reads, _ := readings()
	lost := func(parts string) []string { return recordOf(lostNow, parts) }
	second := lost(`[1],"lost":[0]`)
	const busy = "a step failed: run sudo btrfs scrub cancel /, then sudo systemctl " +
		"start --no-block monad-disks-read.service"
	for name, test := range map[string]struct {
		change func(test *trial)
		says   string
		want   []string
	}{
		"for a block of a part, with the other read": {func(test *trial) {
			test.prints[part1] = "damaged"
		}, lostBlocks, slices.Concat(
			begins, []string{part1}, lost(`null,"lost":[0]`), []string{part2}, second,
		)},
		"for a block of a part, with the next that fails": {func(test *trial) {
			test.prints[part1], test.fails = "damaged", part2
		}, lostBlocks + "\na step failed", slices.Concat(
			begins, []string{part1}, lost(`null,"lost":[0]`), []string{part2},
		)},
		"for a tree of a part, with the other read": {func(test *trial) {
			test.fails, test.how = part1, syscall.EIO
		}, lostBlocks, slices.Concat(
			begins, []string{part1, syscall.EIO.Error()}, lost(`null,"lost":[0]`),
			[]string{part2}, second,
		)},
		"for a tree that contradicts itself": {func(test *trial) {
			test.fails, test.how = part2, syscall.EUCLEAN
		}, lostBlocks, slices.Concat(
			begins, reads[:5], []string{syscall.EUCLEAN.Error()},
			lost(`[0],"lost":[1]`),
		)},
		"for a block met once the scrub of the month stopped": {func(test *trial) {
			test.fails, test.how, test.times = part2, syscall.EINPROGRESS, 1
			test.prints[part2] = "damaged"
		}, lostBlocks, slices.Concat(
			begins, reads[:5], []string{"systemctl stop " + systemScrub, part2},
			lost(`[0],"lost":[1]`),
		)},
		"for a block of the last part": {func(test *trial) {
			test.prints[part2] = "damaged"
		}, lostBlocks, slices.Concat(begins, reads[:5], lost(`[0],"lost":[1]`))},
		"for a block, with two disks out": {func(test *trial) {
			test.gone, test.size = append(test.gone, system+"dev-dm-2/"), 1
			test.prints[raw+"2"+block] = written(ourArray, 2, 0, idle, 1, idle)
			test.prints[part1] = "damaged"
		}, strings.Replace(lostBlocks, oldLeg, oldLegs, 1), slices.Concat(
			begins[:2], []string{backs + "2"}, begins[2:4], []string{
				raw + "2" + block,
				strings.NewReplacer(oldLeg, oldLegs, "2 of 2", "1 of 1").Replace(twoLeft),
			}, forBoth(slices.Concat(
				begins[5:], []string{part1}, lost(`null,"lost":[0]`),
			)),
		)},
		"for the start of the array, with the rest read": {func(test *trial) {
			test.fails = headers
		}, lostBlocks, slices.Concat(
			begins[:6], lost(`null,"lost":[-1]`), []string{part1},
			lost(`[0],"lost":[-1]`),
			[]string{part2}, lost(`[0,1],"lost":[-1]`),
		)},
		"with a scrub that fails": {func(test *trial) {
			test.fails = part2
		}, "a step failed", slices.Concat(begins, reads[:5])},
		"with a scrub that a person began": {func(test *trial) {
			test.fails, test.how = part1, fmt.Errorf("%w%w", errStep, syscall.EINPROGRESS)
		}, strings.Replace(busy, "failed", "failed"+syscall.EINPROGRESS.Error(), 1), slices.Concat(
			begins, []string{part1, "systemctl stop " + systemScrub, part1},
		)},
		"with a scrub of the month that does not stop": {func(test *trial) {
			test.fails, test.how = part1, syscall.EINPROGRESS
			test.breaks = "systemctl stop " + systemScrub
		}, "a step failed", slices.Concat(
			begins, []string{part1, "systemctl stop " + systemScrub},
		)},
		"with a part that is not kept": {func(test *trial) {
			test.fails = reads[1]
		}, "a step failed", slices.Concat(begins, reads[:2])},
		"with no size": {
			func(test *trial) {
				test.size = 0
			}, "the kernel does not say how large the btrfs is",
			begins[:4],
		},
		"with a file that swaps": {
			func(test *trial) {
				test.changed["proc/swaps"] = "Filename Type\n/dev/dm-9 partition\n/swap file"
			}, "a swap file is in use, and a scrub skips the blocks around it: run sudo " +
				"swapoff /swap, then sudo systemctl start --no-block monad-disks-read.service",
			begins[:4],
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			read := toRead()
			test.change(read)
			joins(t, read, 70, failed, endsAs(test.want, "system", test.says))
		})
	}
}

func TestReadKeepsHowMuchItRead(t *testing.T) {
	t.Parallel()

	counted := toRead()
	counted.met, counted.pace = sets.Met{Read: 7, Held: 100}, 2*time.Minute
	_, _, seen := attempt(t, counted)
	for _, want := range []string{
		`00:00Z",` + ofLegs + `"parts":null}`,
		`02:00Z",` + ofLegs + `"parts":[0],"read":7,"held":100,"took":120000000000}`,
		`04:00Z",` + ofLegs + `"parts":[0,1],"read":14,"held":100,"took":240000000000}`,
	} {
		record := `{"began":"2026-12-24T12:00:00Z","moved":"2026-12-24T12:` + want
		if !slices.Contains(seen, writes(record, "/"+wasRead)[0]) {
			t.Errorf("run() does %q, want it to keep %q", seen, record)
		}
	}

	mended := toRead()
	mended.changed[wasRead] = strings.Replace(
		firstRead, "[0]", `[1],"lost":[-1,0],"fault":["a step failed"],"ended":true`, 1,
	)
	mended.met = sets.Met{Read: 7, Held: 100}
	_, _, seen = attempt(t, mended)
	for _, parts := range []string{`[1],"lost":[0]`, `[1,0],"read":7,"held":100`} {
		if !slices.Contains(seen, recordOf(firstRead, parts)[0]) {
			t.Errorf("run() does %q, want it to keep %s", seen, parts)
		}
	}
}

func TestReadKeepsWhenTheOneThatLostABlockBegan(t *testing.T) {
	t.Parallel()

	const (
		again = `{"began":"2026-12-24T09:00:00Z","moved":"2026-12-24T09:30:00Z",` +
			`"since":"2026-12-24T09:10:00Z",` + ofLegs + `"parts":null,"lost":[0,1]}`
		want = `{"began":"2026-12-24T09:00:00Z","moved":"2026-12-24T12:04:00Z",` +
			`"since":"2026-12-24T12:00:00Z",` + ofLegs + `"parts":[0],"lost":[1],"read":7,` +
			`"held":100,"took":120000000000}`
	)
	lost := toRead()
	lost.changed[wasRead], lost.prints[part2] = again, "damaged"
	lost.met, lost.pace = sets.Met{Read: 7, Held: 100}, 2*time.Minute
	if _, _, seen := attempt(t, lost); !slices.Contains(seen, writes(want, "/"+wasRead)[0]) {
		t.Errorf("run() does %q, want it to keep %q", seen, want)
	}
}

func TestReadCallsNothingLostWhenAStopCutsItsStart(t *testing.T) {
	t.Parallel()

	begins, _, _ := readings()
	stopped := toRead()
	stopped.cut = headers
	joins(t, stopped, 0, "", append(
		begins[:6:6], "stopped before its end: the next start goes on with it",
	))
}

func TestReadKeepsWhatItLostWhenADiskDies(t *testing.T) {
	t.Parallel()

	pair := toRead()
	pair.size, pair.prints[part1], pair.pace = 1<<30, "damaged", time.Minute
	pair.changed[system+"dev-dm-2/state"] = "in_sync"
	pair.changed[system+"dev-dm-2/bad_blocks"] = "8 16"
	pair.effects[part1] = map[string]string{system + "dev-dm-2/state": "faulty"}
	code, _, seen := attempt(t, pair)
	last := recordOf(strings.NewReplacer(
		`began":"2026-12-24T12:00`, `began":"2026-12-24T12:01`,
		`moved":"2026-12-24T12:00`, `moved":"2026-12-24T12:01`,
	).Replace(lostNow), `null,"lost":[0]`)[0]
	if code != 70 || !slices.Contains(seen, last) || !slices.Contains(seen, lostBlocks) {
		t.Errorf("run() = %d, %q, want the block still lost", code, seen)
	}
}

func TestReadSaysWhyItEndsBefore(t *testing.T) {
	t.Parallel()

	begins, reads, enters := readings()
	const unread = "read the kernel: read proc/swaps: is a directory"
	for name, test := range map[string]struct {
		change func(test *trial)
		text   string
		want   []string
		code   int
	}{
		"with a kernel that reads no more": {
			func(test *trial) {
				test.effects[part1] = map[string]string{"proc/swaps": folder}
			}, failed + unread + "\n",
			endsAs(slices.Concat(begins, reads[:4]), "system", unread), 70,
		},
		"with a kernel that does not read": {
			func(test *trial) {
				test.changed[system+"dev-dm-0/state"] = folder
			}, "monad-disks: read the kernel: read " + system + "dev-dm-0/state: is a directory\n",
			append(begins[:3:3], notWhole), 70,
		},
		"when it is stopped, which is no failure": {func(test *trial) {
			test.cut = part2
		}, "", slices.Concat(begins, reads[:5], []string{
			"stopped before its end: the next start goes on with it",
		}), 0},
		"when it is stopped, after a block that does not read": {func(test *trial) {
			test.prints[part1], test.cut = "damaged", part2
		}, "", slices.Concat(begins, []string{part1}, recordOf(
			lostNow, `null,"lost":[0]`,
		), []string{
			part2, lostBlocks,
			"stopped before its end: the next start goes on with it",
		}), 0},
		"when it is stopped in a part that lost a block": {func(test *trial) {
			test.prints[part1], test.cut = "damaged", part1
		}, "", slices.Concat(begins, []string{part1}, recordOf(
			lostNow, `null,"lost":[0]`,
		), []string{
			lostBlocks, "stopped before its end: the next start goes on with it",
		}), 0},
		"when it is stopped as it keeps a part": {func(test *trial) {
			test.cut = recordOf(firstRead, "[0]")[0]
		}, "", slices.Concat(begins, reads[:5], []string{
			"stopped before its end: the next start goes on with it",
		}), 0},
		"with what it read not forgotten first": {func(test *trial) {
			test.fails = enters[4]
		}, failed, slices.Concat(begins, reads, enters[:5], []string{"a step failed"}), 70},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			read := toRead()
			test.change(read)
			joins(t, read, test.code, test.text, test.want)
		})
	}
	answers(t, "read-disks", nil, 77, "monad-disks: read-disks needs root: run it through sudo\n")
}

func TestANewDiskStopsTheRead(t *testing.T) {
	t.Parallel()

	replace, again := mirror(nil), mirror(opened(map[string]string{
		"sys/class/block/dm-0/dm/name": "", "sys/class/block/dm-4/dm/name": "",
		"sys/class/block/dm-8/dm/name":  "integrity-system-0",
		"sys/class/block/dm-9/dm/name":  "integrity-fast-0",
		"dev/mapper/integrity-system-0": leg("none"),
		newFast + "state":               "in_sync", newFast + "slot": "0", fast + "degraded": "0",
	}))
	for name, test := range map[string]struct {
		trial  *trial
		layout string
		before string
	}{
		"that joins":             {&trial{}, copied(), partitions},
		"that joins again":       {&trial{changed: opened(nil)}, copied(), addSystem},
		"that replaces another":  {replace, replace.layout, dropFast},
		"that replaces it again": {again, again.layout, addSystem},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			killed := map[string]string{
				"sys/class/block/dm-21/dm/name": "read-fast",
				"sys/class/block/dm-22/dm/name": "look-fast",
			}
			maps.Copy(killed, test.trial.changed)
			test.trial.layout, test.trial.changed = withRead(test.layout), killed
			test.trial.effects = maps.Clone(test.trial.effects)
			if test.trial.effects == nil {
				test.trial.effects = make(map[string]map[string]string)
			}
			test.trial.effects[endLook] = map[string]string{"sys/class/block/dm-22/dm/name": ""}
			code, text, seen := attempt(t, test.trial)
			begun, stopped := slices.Index(seen, test.before), slices.Index(seen, stopRead)
			if code > 1 || stopped < 1 || begun < stopped || !slices.Equal(
				seen[stopped-1:stopped+3],
				[]string{endLook, stopRead, dropRead, "dmsetup remove --retry read-fast"},
			) {
				t.Errorf("run() = %d, %q, %q, want look and the read ended", code, text, seen)
			}
			endsFirst(t, test.trial, test.before)
			waitsFirst(t, test.trial, test.before)
		})
	}
}

func TestAScrubOfAPartWritesNothing(t *testing.T) {
	t.Parallel()

	question := sets.Asked(5, 7)
	for at, want := range []uint64{1, 5, 7, 1, 0} {
		if given := binary.NativeEndian.Uint64(question[8*at:]); given != want {
			t.Errorf("Asked() gives %d at place %d, want %d", given, at, want)
		}
	}
}

func TestAScrubSaysWhatItMet(t *testing.T) {
	t.Parallel()

	const lost, read = "lost", "read"
	known := map[int]string{48: read, 56: read, 104: lost, 112: lost, 120: lost}
	for place := 32; place < 152; place += 8 {
		answer := &[1024]byte{}
		binary.NativeEndian.PutUint64(answer[place:], 1)
		met := sets.Measured(answer, &syscall.Statfs_t{Bsize: 4096, Blocks: 9, Bfree: 7})
		if met.Damaged != (known[place] == lost) || (met.Read == 1) != (known[place] == read) ||
			met.Held != 8192 {
			t.Errorf("the counter at byte %d gives %v, want %q", place, met, known[place])
		}
	}
	for folder, want := range map[string]string{
		t.TempDir(): "scrub " + t.TempDir()[:4], "/nowhere": "scrub: open /nowhere: no such file",
	} {
		met, failure := sets.ScrubPart(t.Context(), folder, 0, 1<<30)
		if failure == nil || met.Read > 0 || !strings.HasPrefix(failure.Error(), want) {
			t.Errorf("ScrubPart() = %v, %v, want an error that starts with %q", met, failure, want)
		}
	}
}

func TestAScrubSaysHowMuchIsHeld(t *testing.T) {
	t.Parallel()

	home, volume := t.TempDir(), &syscall.Statfs_t{}
	met, _ := sets.ScrubPart(t.Context(), home, 0, 1<<30) //nolint:errcheck // It is no btrfs.
	if statErr := syscall.Statfs(home, volume); statErr != nil {
		t.Fatal(statErr)
	}
	//nolint:gosec // No volume holds 8 EiB.
	apart := int(volume.Blocks-volume.Bfree)*int(volume.Bsize) - met.Held
	if met.Held == 0 || max(apart, -apart) > 1<<30 {
		t.Errorf("ScrubPart() gives %d bytes held, %d from what is used", met.Held, apart)
	}
}

func repeated(seen []string, line string, prints map[string]string) string {
	_, leg, _ := strings.Cut(strings.TrimSuffix(line, block), "if=")
	if _, differs := prints[line+onceAdded]; differs && slices.ContainsFunc(
		seen, func(done string) bool { return strings.HasSuffix(done, " --add-spare "+leg) },
	) {
		return line + onceAdded
	}
	if _, differs := prints[line+later+later]; differs && times(seen, line) > 2 {
		return line + later + later
	}
	if _, differs := prints[line+later]; differs && times(seen, line) > 1 {
		return line + later
	}

	return line
}

func keptBy(given string, words []string) map[string]string {
	file, kept := strings.CutSuffix(words[len(words)-1], ".new")
	for _, name := range []string{"-read.json", "/look.json", "/replace.json", "/stick.json"} {
		if kept && strings.HasSuffix(file, name) {
			return map[string]string{file: given}
		}
	}

	return nil
}

func stamped(number uint32, places ...uint16) string {
	content := []byte(written(ourArray, number, places...))
	for _, at := range []int{8, 216} {
		binary.LittleEndian.PutUint32(
			content[at:], binary.LittleEndian.Uint32(content[at:])+unwritable,
		)
	}

	return string(content)
}

func readings() (begins, reads, enters []string) {
	judges := []string{
		backs + "5", backs + "1", raw + "1" + block, raw + "0" + block,
	}

	return slices.Concat(judges, []string{twoLeft, headers}, recordOf(firstRead, "null")),
		slices.Concat(
			[]string{part1}, recordOf(firstRead, "[0]"), []string{part2},
			recordOf(firstRead, "[0,1]"), []string{sound},
		),
		slices.Concat(judges, []string{dropRead}, unchecked("md_system"), []string{
			enterOld, "writemostly | tee /sys/block/md_system/md/dev-dm-1/state",
		})
}

// endsAs adds to what a read does how it ends: what it keeps of that, then what it says.
func endsAs(does []string, name, says string) []string {
	last := strings.ReplaceAll(recordOf(firstRead, "null")[0], "system", name)
	for place, line := range does {
		if strings.HasPrefix(line, "{") && place+1 < len(does) {
			last = line
		}
	}
	kept, file, _ := strings.Cut(last, "} | tee ")
	fault := says
	if strings.Contains(says, " holds blocks that do not read") {
		_, fault, _ = strings.Cut(says, "\n")
	}
	if fault != "" {
		kept += `,"fault":["` + strings.ReplaceAll(fault, "\n", `","`) + `"]`
	}

	return slices.Concat(
		does, writes(kept+`,"ended":true}`, strings.TrimSuffix(file, ".new")), []string{says},
	)
}

func forBoth(does []string) []string {
	const old = `"waits":["integrity-system-1"`
	for place, line := range does {
		does[place] = strings.Replace(line, old, old+`,"integrity-system-2"`, 1)
	}

	return does
}

func recordOf(record, parts string) []string {
	return writes(strings.Replace(record, "[0]", parts, 1), "/"+wasRead)
}

func endsFirst(t *testing.T, test *trial, before string) {
	t.Helper()

	for _, step := range []string{endLook, stopRead} {
		test.fails = step
		if code, text, seen := attempt(t, test); code != 70 || slices.Contains(seen, before) {
			t.Errorf("run() = %d, %q, %q, want nothing done after %q", code, text, seen, step)
		}
	}
}

func scrubber(step sets.Runner, met sets.Met) sets.Scrubber {
	//nolint:wrapcheck // The program under test sees the failure as the kernel gives it.
	return func(ctx context.Context, mount string, from, until int) (sets.Met, error) {
		said, failure := step(ctx, "", "scrub", mount, strconv.Itoa(from), strconv.Itoa(until))
		met.Damaged = said == "damaged"

		return met, failure
	}
}

func (test *trial) names(others sets.Namer) sets.Namer {
	return func(mount, device string) (name string, size int) {
		name, size = others(mount, device)
		if device != "1" || size != 0 {
			return name, size
		}

		if mount == test.large {
			return name, 17 << 30
		}

		return name, test.size
	}
}

func toRead() *trial {
	test := away()
	wasIn(test)
	test.asked, test.layout, test.size = "read-disks", withRead(test.layout), 17<<30

	return test
}

func withRead(layout string) string {
	const array = `"return": "monad-disks-return.service", "array": "md_system"`

	return strings.Replace(layout, array, `"read": {"unit": "monad-disks-read.service",
		"result": "/var/lib/monad-disks/md_system-read.json"}, `+array, 1)
}
