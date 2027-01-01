// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Names and fixtures are the specification.
package main

import (
	"encoding/binary"
	"fmt"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

const (
	active = "Active device 1"
	backs  = "read | monad-disk-answers /dev/dm-"
	byHand = leaveIt + opens + ". Last, as it erases this one for good: " +
		"sudo mdadm /dev/md_system --add-spare /dev/mapper/integrity-system-"
	bits     = "read | mdadm --examine-bitmap /dev/dm-"
	block    = " bs=4096 skip=1 count=2 iflag=direct status=none"
	enterOld = "mdadm /dev/md_system --add-spare /dev/dm-1"
	failed   = "monad-disks: a disk stays out for a failure, which is named above\n"
	foreign  = "it stays out: its superblock is not that of a mirror, or is broken"
	idle     = 0xffff
	leaveIt  = ". It may be the only copy of the last writes, so leave it. First connect each " +
		"disk that monad-disks status calls missing, and restart"
	noted      = " last written Sun Dec 20 08:02:11 2026\n | tee /run/monad-disks-return/aside"
	noProof    = "no disk in use shows that it holds nothing of its own" + byHand
	ourArray   = "ours"
	opens      = "; then do what it says of each one not open"
	out2       = "integrity-system-2 stays out of md_system, as it is: "
	raw        = "read | dd if=/dev/dm-"
	renews     = "; or take this one out, and put a new one in its place"
	returnLast = "mdadm /dev/md_system --add-spare /dev/dm-3"
	silent     = " is not in its array, for its disk gave no answer at the last start: " +
		"run sudo systemctl restart monad-disks-return.service; if it stays out, sudo " +
		"journalctl --unit=monad-disks-return.service says why"
	shut1  = "integrity-system-1 is not open: " + settles
	slower = "2 && echo writemostly | sudo tee /sys/block/md_system/md/" +
		"dev-$(basename $(realpath /dev/mapper/integrity-system-2))/state"
	strayed = " is not in its array: run sudo systemctl restart monad-disks-return.service; " +
		"if it stays out, sudo journalctl --unit=monad-disks-return.service says why\n"

	superblock = `/dev/mapper/integrity-system-2:
    Update Time : Sun Dec 20 08:02:11 2026
   Raid Devices : 2
Internal Bitmap : 8 sectors from superblock
   Device Role : spare
   Array State : AA ('A' == active, '.' == missing, 'R' == replacing)
`
	untouched = `        Filename : /dev/mapper/integrity-system-2
           State : OK
          Bitmap : 63 bits (chunks), 63 dirty (100.0%)
`
	changing = "; if it gives none again, take it out and put a new one in its place: " +
		"monad-disks --help says how\n"
	copiedBits = "63 bits (chunks), 1 dirty (1.6%)"
	fullBits   = "63 bits (chunks), 63 dirty (100.0%)"
	fullState  = "Array State : AA ("
	nearlyFull = "10000 bits (chunks), 9999 dirty (100.0%)"
	shortState = "Array State : A. ("
)

type marked struct {
	change func(test *trial)
	want   []string
	code   int
}

type returned struct {
	change func(test *trial)
	want   []string
}

func TestReturnAddsEachSpareThatTheStartLeftOut(t *testing.T) {
	t.Parallel()

	first, whole, last := asked()
	enter := []string{bits + "2", enterRest, markRest}
	both := slices.Concat(first, whole, enter, last)
	alone := slices.Concat(last[:2], whole, last[2:])
	returns(t, map[string]returned{
		"to a whole array": {func(*trial) {}, both},
		"to an array that was replacing a disk": {func(test *trial) {
			for _, spare := range []string{first[0], last[0]} {
				test.prints[spare] = strings.Replace(superblock, fullState, "Array State : AR (", 1)
			}
		}, both},
		"to an array that misses a disk": {func(test *trial) {
			test.changed[system+"degraded"] = "1"
		}, both},
		"none, when none is out": {func(test *trial) { test.gone = nil }, nil},
		"none, to an array that does not run": {func(test *trial) {
			test.gone = []string{system}
		}, nil},
		"none that is not open": {func(test *trial) {
			test.gone = append(test.gone, "sys/class/block/dm-2/")
		}, append(alone, "integrity-system-2"+reopens)},
		"a disk of the array that says spare, and its check is for other blocks": {
			func(test *trial) {
				test.gone = []string{fast + "dev-dm-5/"}
			},
			returnFast(),
		},
	})
}

func TestReturnAddsADiskThatHadAPlace(t *testing.T) {
	t.Parallel()

	reads := []string{
		backs + "5", backs + "1", raw + "1" + block, raw + "0" + block,
	}
	enter := append(unchecked("md_system"), enterOld,
		"writemostly | tee /sys/block/md_system/md/dev-dm-1/state")
	first, whole, last := asked()
	stays := "integrity-system-1 stays out of md_system, as it is: "
	wrote := "it had a place, and may hold writes that the disks in use lack" + leaveIt +
		"; then do what it says"
	returns(t, map[string]returned{
		"that a disk in use replaced, whatever its places say": {func(test *trial) {
			wasIn(test)
			test.prints[reads[1]] = strings.Replace(superblock, fullState, shortState, 1)
		}, slices.Concat(reads, enter)},
		"to both arrays": {func(test *trial) {
			wasIn(test)
			test.gone = append(test.gone, fast+"dev-dm-5/")
			test.changed[fast+"degraded"] = "1"
			test.prints[raw+"5"+block] = written(ourArray, 1, 0, 1)
			test.effects[returnFast()[9]] = map[string]string{fast + "dev-dm-5/slot": "1"}
		}, slices.Concat(returnFast()[:4], returnFast()[5:], reads[2:], enter)},
		"and strikes what was written down of it": {func(test *trial) {
			wasIn(test)
			test.changed[ranFile], test.changed[apartFile] = wroteA+wroteB, parted+partedO
		}, slices.Concat(reads, enter, strikes(wroteA), putDown(partedO))},
		"a spare that had taken one": {func(test *trial) {
			test.gone = test.gone[:1]
			test.prints[first[1]] = written(ourArray, 2, 0, idle, 1)
		}, slices.Concat(first, whole, []string{enterRest, markRest})},
		"none that ran alone, and gives no command that erases it": {func(test *trial) {
			wasIn(test)
			test.prints[reads[2]] = written(ourArray, 1, idle, 1, idle, idle)
		}, append(reads[:4:4], stays+wrote, "integrity-system-1"+noted)},
		"none that was faulty, with no such command too": {func(test *trial) {
			wasIn(test)
			test.prints[reads[2]] = written(ourArray, 1, 0, 0xfffe, idle, idle)
		}, append(reads[:4:4], stays+wrote, "integrity-system-1"+noted)},
		"no spare that ran alone in a place, with no such command too": {func(test *trial) {
			test.prints[first[1]] = written(ourArray, 2, idle, idle, 0, idle)
			test.prints[last[1]] = written(ourArray, 3, idle, idle, idle, 0)
		}, slices.Concat(first, whole, last[:2], []string{
			out2 + wrote, strings.Replace(out2, "-2", "-3", 1) + wrote,
			"integrity-system-2 last written Sun Dec 20 08:02:11 2026\nintegrity-system-3" + noted,
		})},
		"none that may hold what a disk in use could not write": {func(test *trial) {
			wasIn(test)
			test.changed[system+"dev-dm-0/bad_blocks"] = "8 16"
		}, append(reads[:4:4], stays+"integrity-system-0, in use: it has blocks that it could "+
			"not write, which this one may hold")},
		"none of another array": {func(test *trial) {
			wasIn(test)
			test.prints[reads[2]] = written("hers", 1, 0, 1, idle, idle)
		}, append(reads[:4:4], stays+"no disk in use is a whole copy of its array")},
	})
}

func TestADiskThatEntersKeepsWhyItWasOutUntilItEntersAgain(t *testing.T) {
	t.Parallel()

	for ran, struck := range map[string]string{
		wroteA + wroteB: strikes(wroteA)[0],
		wroteA:          "integrity-fast-0 /disk/a\n | tee /" + behindFile,
	} {
		test := away()
		wasIn(test)
		test.changed[ranFile], test.changed[apartFile] = ran, parted+partedO
		test.changed[behindFile] = "integrity-fast-0 /disk/a\n" + behindB
		_, _, seen := attempt(t, test)
		wrote := slices.DeleteFunc(seen, func(line string) bool {
			return !strings.Contains(line, "| tee /run/")
		})
		if !slices.Equal(wrote, []string{struck}) {
			t.Errorf("with %q before: %q, want %q", ran, wrote, struck)
		}
	}
}

func TestReturnJudgesADiskWithUnreadableBlocks(t *testing.T) {
	t.Parallel()

	reads := []string{
		backs + "5", backs + "1", raw + "1" + block, raw + "0" + block,
	}
	stays := "integrity-system-1 stays out of md_system, as it is: "
	returns(t, map[string]returned{
		"and brings it back when merely old": {func(test *trial) {
			wasIn(test)
			test.prints[reads[2]] = stamped(1, 0, 1, idle, idle)
		}, slices.Concat(reads, unchecked("md_system"), []string{
			enterOld, "writemostly | tee /sys/block/md_system/md/dev-dm-1/state",
		})},
		"and leaves it out when it ran alone": {func(test *trial) {
			wasIn(test)
			test.prints[reads[2]] = stamped(1, idle, 1, idle, idle)
		}, append(reads[:4:4], stays+"it had a place, and may hold writes that the disks in use "+
			"lack"+leaveIt+"; then do what it says", "integrity-system-1"+noted)},
		"and leaves it out when the disk in use has some too": {func(test *trial) {
			wasIn(test)
			test.changed[system+"dev-dm-0/bad_blocks"] = "8 16"
			test.prints[reads[2]] = stamped(1, 0, 1, idle, idle)
		}, append(reads[:4:4], stays+"integrity-system-0, in use: it has blocks that it could "+
			"not write, which this one may hold")},
	})
}

func TestReturnListsTheDisksThatItLeavesAside(t *testing.T) {
	t.Parallel()

	apart := func(listed string) *trial {
		test := away()
		wasIn(test)
		test.prints[raw+"1"+block] = written(ourArray, 1, idle, 1, idle, idle)
		test.changed[asideDisks] = listed

		return test
	}
	const listed = "integrity-system-1 last written Sun Dec 20 08:02:11 2026\n"
	const line = listed + " | tee /run/monad-disks-return/aside"
	stays := "integrity-system-1 stays out of md_system, as it is: it had a place, and may hold " +
		"writes that the disks in use lack" + leaveIt + "; then do what it says"
	seen := []string{
		backs + "5",
		backs + "1",
		raw + "1" + block,
		raw + "0" + block,
		stays,
	}
	joins(t, apart("integrity-fast-1 of a run before\n"), 0, "", append(seen[:5:5], line))
	joins(t, apart(listed), 0, "", seen)
	other := apart("")
	other.gone = append(other.gone, system+"dev-dm-3/")
	other.fails = backs + "3"
	joins(t, other, 70, failed, slices.Concat(seen[:4], []string{
		backs + "3", "integrity-system-3 stays out of md_system, as it is: a step failed",
		strings.Replace(stays, "missing, ", "missing, "+meanwhile, 1), line,
	}))
	synctest.Test(t, func(t *testing.T) {
		mute := apart("integrity-fast-1 of a run before\n" + listed)
		mute.hangs = backs + "1"
		joins(t, mute, 70, failed, append(seen[:2:2],
			"integrity-system-1 stays out of md_system, as it is: it gave no answer in 15s", line))
	})
	unwritten := apart("")
	unwritten.fails = line
	joins(t, unwritten, 70, "monad-disks: a step failed\n", append(seen[:5:5], line))

	back := away()
	wasIn(back)
	back.changed[asideDisks] = listed
	joins(t, back, 0, "", slices.Concat(seen[:4], unchecked("md_system"), []string{
		enterOld, "writemostly | tee /sys/block/md_system/md/dev-dm-1/state",
		"tee /run/monad-disks-return/aside",
	}))
}

func TestADiskThatWentOnBesideASpareIsNeverCalledOlder(t *testing.T) {
	t.Parallel()

	const none, faulty = idle, 0xfffe
	started := away()
	started.gone = []string{system + "dev-dm-0/", system + "dev-dm-2/"}
	started.changed[system+"degraded"] = "1"
	started.prints[backs+"0"] = superblock
	started.prints[raw+"0"+block] = written(ourArray, 0, 0, faulty, 1)
	started.prints[raw+"1"+block] = written(ourArray, 1, none, 1, none)
	started.prints[raw+"2"+block] = written(ourArray, 2, 0, faulty, 1)
	code, text, seen := attempt(t, started)
	listed, isListed := strings.CutSuffix(seen[len(seen)-1], " | tee /"+asideDisks)
	if code != 0 || !isListed {
		t.Fatalf("run() = %d, %q, after %q", code, text, seen)
	}

	answers(t, "status", server(t, map[string]string{
		asideDisks: listed, whyFile: "latest", system + "degraded": "1",
		ranFile: "integrity-system-0 /disk/a 1797667200 21\n" +
			"integrity-system-1 /disk/b 1797672600 41\nintegrity-system-2 /disk/c 1797667200 21\n",
	}, system+"dev-dm-0/", system+"dev-dm-2/"), 1, "fast: whole\nlarge: whole\nsystem: not whole"+
		kept+"  leave /disk/a in: it holds files of fast too\n  leave /disk/c in: it holds files "+
		"of large too\n"+look+keepOne+"b\n  in use: /disk/b"+before+"; taken as the one written "+
		"most\n"+
		"  set aside: /disk/a"+lastWrite+"  set aside: /disk/c"+lastWrite+missesOne)
}

func TestReturnWaitsForThePlaceOfADisk(t *testing.T) {
	t.Parallel()

	place := system + "dev-dm-1/slot"
	noPlace := "integrity-system-1 is in md_system, with no place yet: md gives it one, and " +
		"copies it, when it ends its other work"
	for name, test := range map[string]struct {
		change func(test *trial)
		want   time.Duration
	}{
		"until md gives it": {func(test *trial) {
			test.effects[enterOld] = map[string]string{place: "none"}
			test.later, test.late = map[string]string{place: "1"}, time.Second
		}, time.Second},
		"for 5 seconds at most": {func(*trial) {}, 5 * time.Second},
		"never of a whole array": {func(test *trial) {
			test.changed[system+"degraded"] = "0"
		}, 0},
		"never for a spare": {func(test *trial) {
			test.gone = append(test.gone, system+"dev-dm-2/")
			test.effects[enterOld] = map[string]string{place: "1"}
		}, 0},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			synctest.Test(t, func(t *testing.T) {
				returned, began := away(), time.Now()
				wasIn(returned)
				delete(returned.effects, enterOld)
				test.change(returned)
				code, text, seen := attempt(t, returned)
				took := time.Since(began).Truncate(time.Second)
				if code != 0 || text != "" || slices.Contains(seen, enterOld) ==
					slices.Contains(seen, strings.TrimSuffix(startRead, readUnit)) ||
					took != test.want || slices.Contains(seen, noPlace) != (took == 5*time.Second) {
					t.Errorf("run() = %d, %q, %q in %v, want %v", code, text, seen, took, test.want)
				}
			})
		})
	}
	synctest.Test(t, func(t *testing.T) {
		slow, began := away(), time.Now()
		wasIn(slow)
		slow.hangs, slow.leaves = enterOld, 10*time.Second
		code, text, seen := attempt(t, slow)
		if took := time.Since(began); took != slow.leaves {
			t.Errorf("run() = %d, %q, %q in %v, want mdadm not cut", code, text, seen, took)
		}
	})
	unknown := away()
	wasIn(unknown)
	unknown.effects[enterOld] = map[string]string{place + "/none": ""}
	code, text, seen := attempt(t, unknown)
	if code != 70 || !strings.HasPrefix(seen[len(seen)-1], "read the kernel: ") {
		t.Errorf("run() = %d, %q, %q, want a place that does not read named", code, text, seen)
	}
}

func TestReturnAddsASpareOnlyByTheWordOfAWholeDisk(t *testing.T) {
	t.Parallel()

	first, whole, last := asked()
	enter := []string{bits + "2", enterRest, markRest}
	busy := strings.Replace(noProof, "missing, ", "missing, "+meanwhile, 1)
	unread := "integrity-system-0, in use: a step failed"
	returns(t, map[string]returned{
		"none that knows only a disk that is out": {func(test *trial) {
			test.gone = append(test.gone, system+"dev-dm-1/", "sys/class/block/dm-1/")
			test.prints[first[1]] = written(ourArray, 2, idle, 1, idle, idle)
		}, slices.Concat(
			first, whole[:1], last, []string{
				out2 + noProof + slower, "integrity-system-1" + reopens,
			},
		)},
		"none that a grow left out, one with no slow disk to mark": {func(test *trial) {
			test.gone = test.gone[1:]
			test.prints[last[1]] = written(ourArray, 3, 2, 3, idle, idle)
		}, slices.Concat(last[:2], whole, []string{
			strings.NewReplacer("system-2", "system-3", ". Last", renews+". Last").
				Replace(out2+noProof) + "3",
		})},
		"none of another array": {func(test *trial) {
			test.prints[first[1]] = written("hers", 2, 0, 1, idle, idle)
		}, slices.Concat(first, whole, []string{
			out2 + "no disk in use is a whole copy of its array",
		}, last)},
		"none by the word of a faulty disk": {func(test *trial) {
			test.changed[system+"dev-dm-0/state"] = "faulty"
			test.prints[first[1]] = written(ourArray, 2, 0, idle, idle, idle)
		}, slices.Concat(first, whole[1:], last, []string{out2 + busy + slower})},
		"none by the word of a disk that fails as it is read": {func(test *trial) {
			test.effects[whole[0]] = map[string]string{system + "dev-dm-0/state": "faulty"}
			test.prints[first[1]] = written(ourArray, 2, 0, idle, idle, idle)
		}, slices.Concat(first, whole, last, []string{out2 + busy + slower})},
		"by the word of a spare that took a place": {func(test *trial) {
			test.gone = []string{
				system + "dev-dm-1/", "sys/class/block/dm-1/", system + "dev-dm-3/",
			}
			test.changed[system+"dev-dm-0/state"] = "faulty"
			test.changed[system+"dev-dm-2/state"] = "in_sync"
			test.prints[last[1]] = written(ourArray, 3, idle, idle, 1, idle)
			test.prints[first[1]] = written(ourArray, 2, idle, idle, 1, idle)
		}, slices.Concat(last[:2], first[1:], last[2:], []string{shut1})},
		"by the word of one, when the other does not read": {func(test *trial) {
			test.fails = whole[0]
		}, slices.Concat(first, whole, []string{unread}, enter,
			last[:2], []string{unread}, last[2:])},
	})
}

func TestReturnJudgesByEachDiskInUse(t *testing.T) {
	t.Parallel()

	first, whole, _ := asked()
	unwritten := out2 + "integrity-system-0, in use: it has blocks that it could not write, " +
		"which this one may hold"
	returns(t, map[string]returned{
		"none when each disk in use has blocks not written": {func(test *trial) {
			test.gone = append(test.gone[:1:1], system+"dev-dm-1/", "sys/class/block/dm-1/")
			test.changed[system+"dev-dm-0/bad_blocks"] = "8 16"
		}, slices.Concat(first, whole[:1], []string{unwritten, shut1})},
		"none when the disk in use says so only once it was read": {func(test *trial) {
			test.gone = append(test.gone[:1:1], system+"dev-dm-1/", "sys/class/block/dm-1/")
			test.effects[whole[0]] = map[string]string{system + "dev-dm-0/bad_blocks": "8 16"}
		}, slices.Concat(first, whole[:1], []string{unwritten, shut1})},
		"none, for the blocks of one, when the other proves nothing": {func(test *trial) {
			test.gone = test.gone[:1]
			test.changed[system+"dev-dm-0/bad_blocks"] = "8 16"
			test.prints[first[1]] = written(ourArray, 2, 0, idle, idle, idle)
		}, slices.Concat(first, whole, []string{unwritten})},
		"each of two arrays by its own superblocks": {func(test *trial) {
			test.gone = append(test.gone[:1:1], fast+"dev-dm-5/")
			test.prints[raw+"4"+block] = written("fast", 0, 0, idle, idle)
			test.prints[raw+"5"+block] = written("fast", 2, 0, 1, idle)
		}, slices.Concat(returnFast(), first, whole, []string{
			bits + "2", enterRest, markRest,
		})},
		"none, with the mark of a slow disk that is no spare": {func(test *trial) {
			test.gone = []string{fast + "dev-dm-5/"}
			test.prints[raw+"5"+block] = written(ourArray, 2, idle, 1, idle)
		}, append(returnFast()[:4:4], strings.NewReplacer("md_system", "md_fast", "system-2",
			"fast-1", "dm-2", "dm-5").Replace(out2+noProof+slower))},
	})
}

func TestReturnLeavesOutASpareWhoseCopyMayHaveBeenCut(t *testing.T) {
	t.Parallel()

	first, whole, last := asked()
	asks := bits + "2"
	short := out2 + "it lists an array not whole, so it may hold part of a cut copy"
	held := out2 + "it had a place, so it may hold part of a cut copy"
	unclear := out2 + "its bitmap does not say whether it had a place"
	for name, test := range map[string]struct {
		at, old, now, want string
	}{
		"by the array that it lists":    {first[0], fullState, shortState, short},
		"when its first place is free":  {first[0], fullState, "Array State : .A (", short},
		"with one missing of three":     {first[0], fullState, "Array State : AA. (", short},
		"with a place held three times": {first[0], fullState, "Array State : A? (", short},
		"with places in other words":    {first[0], fullState, "Array State : A . (", short},
		"with more places than it says": {first[0], "Devices : 2", "Devices : 3", short},
		"with no word on its places":    {first[0], "Raid Devices", "Devices", short},
		"with no word on its array":     {first[0], "Array State", "Array", short},
		"by its bitmap":                 {asks, fullBits, copiedBits, held},
		"by one chunk of many":          {asks, fullBits, nearlyFull, held},
		"with a bitmap of no bits":      {asks, fullBits, "0 bits (chunks), 0 dirty", unclear},
		"with a bitmap in other words":  {asks, "bits (chunks)", "chunks", unclear},
		"with no word on what is dirty": {asks, fullBits, "63 bits (chunks), 63 clean", unclear},
		"with a bitmap that is missing": {first[0], "Internal Bitmap", "PPL", unclear},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			returned, steps := besideLaterNumbers(), slices.Concat(first, whole)
			said := returned.prints[test.at]
			returned.prints[test.at] = strings.Replace(said, test.old, test.now, 1)
			if test.at == asks {
				steps = append(steps, asks)
			}
			joins(t, returned, 0, "",
				slices.Concat(steps, last, []string{test.want + byHand + slower}))
		})
	}
}

func TestReturnKeepsTheOnlyCopyOfAWrite(t *testing.T) {
	t.Parallel()

	for place, change := range map[string][2]string{
		backs + "3": {fullState, shortState},
		bits + "3":  {fullBits, copiedBits},
	} {
		test := away()
		test.gone = []string{system + "dev-dm-0/", "sys/class/block/dm-0/", system + "dev-dm-3/"}
		test.changed[system+"dev-dm-2/state"] = "in_sync"
		test.prints[raw+"1"+block] = written(ourArray, 1, idle, 1, 0, idle)
		test.prints[raw+"2"+block] = written(ourArray, 2, idle, 1, 0, idle)
		test.prints[raw+"3"+block] = written(ourArray, 3, idle, idle, 0, idle)
		test.prints[place] = strings.Replace(test.prints[place], change[0], change[1], 1)
		code, text, seen := attempt(t, test)
		if code != 0 || slices.Contains(seen, returnLast) {
			t.Errorf("run() = %d, %q, want the only copy, told by %q, kept", code, text, place)
		}
	}
}

func TestReturnLeavesOutWhatDoesNotReadAndGoesOn(t *testing.T) {
	t.Parallel()

	first, whole, last := asked()
	rest := slices.Concat(last[:2], whole, last[2:])
	broken := away()
	broken.prints[first[1]] = "no superblock"
	joins(t, broken, 70, failed, slices.Concat(first, []string{out2 + foreign}, rest))
	for step, seen := range map[string][]string{
		first[0]: first[:1], first[1]: first,
		bits + "2": slices.Concat(first, whole, []string{bits + "2"}),
	} {
		unread, others := away(), rest
		unread.fails = step
		if len(seen) > 2 {
			others = last
		}
		joins(t, unread, 70, failed,
			slices.Concat(seen, []string{out2 + "a step failed"}, others))
	}
	refused := away()
	refused.fails = enterRest
	joins(t, refused, 70, failed,
		slices.Concat(first, whole, []string{bits + "2", enterRest, "a step failed"}, last))

	half := away()
	wasIn(half)
	half.gone, half.fails = append(half.gone, fast+"dev-dm-5/"), backs+"5"
	joins(t, half, 70, failed, slices.Concat([]string{
		half.fails, backs + "1",
		"integrity-fast-1 stays out of md_fast, as it is: a step failed",
		raw + "1" + block, raw + "0" + block,
	}, unchecked("md_system"), []string{
		enterOld, "writemostly | tee /sys/block/md_system/md/dev-dm-1/state",
	}))

	unknown := away()
	unknown.changed[system+"dev-dm-0/state"] = folder
	unknown.changed[system+"dev-dm-1/state"] = folder
	code, text, seen := attempt(t, unknown)
	if code != 70 || !strings.Contains(text, "read the kernel: ") ||
		slices.Contains(seen, enterRest) {
		t.Errorf("run() = %d, %q, %q, want no disk added by an unknown state", code, text, seen)
	}
	answers(t, "return-disks", nil, 77,
		"monad-disks: return-disks needs root: run it through sudo\n")
	answers(t, "return-disks now", nil, 64, usage)
}

func TestReturnNamesADiskInUseThatDoesNotRead(t *testing.T) {
	t.Parallel()

	first, whole, last := asked()
	names := func(reason string) []string {
		said := out2 + "integrity-system-0, in use: " + reason

		return slices.Concat(first, whole[:1], []string{said}, last[:2],
			[]string{strings.Replace(said, "-2", "-3", 1), shut1})
	}
	lone := func() *trial {
		test := away()
		test.gone = append(test.gone, system+"dev-dm-1/", "sys/class/block/dm-1/")

		return test
	}
	unread := lone()
	unread.fails = whole[0]
	joins(t, unread, 70, failed, names("a step failed"))
	other := away()
	other.gone, other.fails = other.gone[:1], whole[0]
	other.prints[first[1]] = written(ourArray, 2, 0, idle, idle, idle)
	joins(t, other, 70, failed,
		slices.Concat(first, whole, []string{out2 + "integrity-system-0, in use: a step failed"}))

	synctest.Test(t, func(t *testing.T) {
		mute, began := lone(), time.Now()
		mute.hangs = whole[0]
		joins(t, mute, 70, failed, names("it gave no answer in 15s"))
		if took := time.Since(began); took != 15*time.Second {
			t.Errorf("a disk in use that is mute took %v for two spares, want 15 s", took)
		}
	})
	quiet := []string{out2 + "it gave no answer in 15s"}
	for step, want := range map[string][]string{
		first[0]:   slices.Concat(first[:1], quiet, last[:2], whole, last[2:]),
		bits + "2": slices.Concat(first, whole, []string{bits + "2"}, quiet, last),
	} {
		synctest.Test(t, func(t *testing.T) {
			silent, began := away(), time.Now()
			silent.hangs = step
			joins(t, silent, 70, failed, want)
			if took := time.Since(began); took != 15*time.Second {
				t.Errorf("a spare mute to %q took %v, want 15 s", step, took)
			}
		})
	}
}

func TestReturnLeavesOutADiskWithOneSilentPart(t *testing.T) {
	t.Parallel()

	silent := " stays out of md_%s, as it is: it gave no answer in 15s"
	system1 := "integrity-system-1" + fmt.Sprintf(silent, "system")
	fast1 := "integrity-fast-1" + fmt.Sprintf(silent, "fast")
	both := []string{backs + "5", backs + "1"}
	for name, test := range map[string]struct {
		hangs      string
		gone, want []string
	}{
		"the one in its place": {both[0], nil, append(both[:2:2], system1)},
		"the one that is out":  {both[1], nil, append(both[:2:2], system1)},
		"the one of an array that does not run": {
			both[0], []string{fast}, append(both[:2:2], system1),
		},
		"and names each that is out, asked once": {
			both[0], []string{fast + "dev-dm-5/"}, append(both[:2:2], fast1, system1),
		},
		"nor the one that answers": {
			both[1], []string{fast + "dev-dm-5/"}, append(both[:2:2], fast1, system1),
		},
		"nor the next, once a superblock does not read": {
			raw + "5" + block,
			[]string{fast + "dev-dm-5/"},
			append(both[:2:2], raw+"5"+block, fast1, system1),
		},
		"nor the next, once a bitmap does not read": {
			bits + "5",
			[]string{fast + "dev-dm-5/"},
			append(both[:2:2], raw+"5"+block, raw+"4"+block, bits+"5", fast1, system1),
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			mute := away()
			wasIn(mute)
			mute.gone, mute.hangs = append(mute.gone, test.gone...), test.hangs
			waitsOnce(t, mute, test.want)
		})
	}
}

func TestReturnGivesAllTheDisksOneTimeToAnswer(t *testing.T) {
	t.Parallel()

	const (
		silent = " stays out of md_%s, as it is: it gave no answer in 15s"
		judged = " stays out of md_system, as it is: integrity-system-1, in use: it gave no " +
			"answer in 15s"
	)
	stays := func(leg, set string) string {
		return "integrity-" + set + "-" + leg + fmt.Sprintf(silent, set)
	}
	every := []string{
		backs + "4", backs + "0", backs + "5", backs + "1", backs + "2", backs + "3",
	}
	first, whole, last := asked()
	enter := []string{bits + "2", enterRest, markRest}
	for name, test := range map[string]struct {
		hangs      string
		gone, want []string
	}{
		"a mute disk, and one that comes back before": {
			last[0], nil, slices.Concat(first[:1], last[:1], first[1:], whole, enter,
				[]string{stays("3", "system")}),
		},
		"four mute disks": {
			backs, []string{fast + "dev-dm-4/", system + "dev-dm-1/"}, append(
				every[:6:6], stays("0", "fast"), stays("1", "system"), stays("2", "system"),
				stays("3", "system"),
			),
		},
		"a mute disk, and one that comes back after": {
			first[0], nil, slices.Concat(first[:1], last[:1], []string{stays("2", "system")},
				last[1:2], whole, last[2:]),
		},
		"a mute disk in use, which still proves another one": {
			backs + "1",
			[]string{fast + "dev-dm-5/"},
			slices.Concat(every[2:], []string{stays("1", "fast")}, first[1:], whole, enter,
				last[1:]),
		},
		"a disk that answered, then went mute as another one is judged by it": {
			raw + "1" + block,
			[]string{system + "dev-dm-0/", fast + "dev-dm-5/"},
			slices.Concat(every, []string{
				raw + "0" + block, raw + "1" + block, "integrity-system-0" + judged,
				stays("1", "fast"),
				raw + "2" + block, "integrity-system-2" + judged,
				raw + "3" + block, "integrity-system-3" + judged,
			}),
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			mute := away()
			mute.gone, mute.hangs = append(mute.gone, test.gone...), test.hangs
			mute.prints[backs+"0"], mute.prints[backs+"4"] = superblock, superblock
			mute.prints[backs+"1"] = superblock
			waitsOnce(t, mute, test.want)
		})
	}
}

func TestReturnWritesDownHowTheDisksRanApart(t *testing.T) {
	t.Parallel()

	const later, wrote = "1797672601 30", "/disk/b 1797672600 40 1797672601 30\n"
	marks(t, map[string]marked{
		"with one written later": {func(test *trial) { apart(test, later) }, putDown(wrote), 0},
		"with one that is older": {
			func(test *trial) { apart(test, "1797667200 30") },
			putDown("/disk/b 1797672600 40 1797667200 30\n"),
			0,
		},
		"with one that is missing": {absent(""), putDown("/disk/b 1797672600 40 " + unseen), 0},
		"when the other one does not answer": {func(test *trial) {
			apart(test, later)
			test.fails = backs + "1"
		}, putDown(wrote), 70},
		"when the one in use cannot judge the other": {func(test *trial) {
			apart(test, later)
			test.changed[system+"dev-dm-0/bad_blocks"] = "8 8"
		}, putDown(wrote), 0},
		"not when the one in use has no date": {func(test *trial) {
			apart(test, later)
			delete(test.changed, ranFile)
		}, nil, 0},
		"not over what does not read": {func(test *trial) {
			apart(test, later)
			test.changed[apartFile] = folder
		}, nil, 70},
		"and fails, when it cannot": {func(test *trial) {
			apart(test, later)
			test.fails = putDown(wrote)[0]
		}, putDown(wrote)[:1], 70},
	})
}

func TestReturnKeepsHowTheDisksPartedUntilTheyJoin(t *testing.T) {
	t.Parallel()

	const parted = "/disk/b 1797660000 20 1797667200 30\n"
	inside := func(name, state string) func(test *trial) {
		return func(test *trial) {
			test.gone = nil
			test.changed[apartFile], test.changed[system+name] = parted, state
		}
	}
	marks(t, map[string]marked{
		"at the next start": {func(test *trial) {
			apart(test, "1797667200 30")
			test.changed[apartFile] = parted
		}, nil, 0},
		"when the other ran again": {func(test *trial) {
			apart(test, "1797679800 50")
			test.changed[apartFile] = parted
		}, putDown("/disk/b 1797660000 20 1797679800 50\n"), 0},
		"while the other is missing": {absent(parted), nil, 0},
		"while the other is missing, and a spare has its place": {func(test *trial) {
			absent(parted)(test)
			test.changed[system+"degraded"] = "0"
		}, nil, 0},
		"while md copies it":     {inside("degraded", "1"), nil, 0},
		"while it is faulty":     {inside("dev-dm-1/state", "faulty"), nil, 0},
		"no more, once it joins": {inside("degraded", "0"), putDown(""), 0},
		"no more, once it is a spare": {
			inside("dev-dm-1/state", "spare"),
			putDown(""),
			0,
		},
		"no more, when it did not read, once they join": {
			func(test *trial) { test.gone, test.changed[apartFile] = nil, folder },
			putDown(""),
			0,
		},
		"no more, once it joins, as a spare leaves": {func(test *trial) {
			inside("degraded", "0")(test)
			test.gone = []string{system + "dev-dm-3/", "sys/class/block/dm-3/", "disk/d"}
			test.changed[ranFile] = wroteA + "integrity-system-3 /disk/d 1797679800 50\n"
		}, putDown("/disk/d 1797672600 40 1797679800 50\n"), 0},
	})
}

// TestAReturnedDiskHasNoErrorsOfAnother is a leg that comes in with the count of the one that
// mdadm copies the superblock from.
func TestAReturnedDiskHasNoErrorsOfAnother(t *testing.T) {
	t.Parallel()

	const zero = "0 | tee /" + system + "dev-dm-2/errors"
	for count, wanted := range map[string]bool{"128": true, "0": false} {
		test := away()
		test.effects[enterRest][system+"dev-dm-2/errors"] = count
		if _, _, seen := attempt(t, test); slices.Contains(seen, zero) != wanted ||
			!slices.Contains(seen, enterRest) {
			t.Errorf("with %s errors copied, run() does %q", count, seen)
		}
	}
	stays := mirror(map[string]string{newSystem + "errors": "8"})
	stays.fails = addSystem
	if _, text, seen := attempt(t, stays); !strings.Contains(text, "a step failed\n") ||
		slices.Contains(seen, "0 | tee /"+newSystem+"errors") {
		t.Errorf("run() says %q after %q, want the step that failed", text, seen)
	}
}

func apart(test *trial, ran string) {
	wasIn(test)
	test.changed[ranFile] = wroteA + "integrity-system-1 /disk/b " + ran
	test.prints[raw+"1"+block] = written(ourArray, 1, idle, 1, idle, idle)
}

func absent(parted string) func(test *trial) {
	return func(test *trial) {
		test.gone = []string{system + "dev-dm-1/", "disk/b", "sys/class/block/dm-1/"}
		test.changed[apartFile], test.changed[ranFile] = parted, wroteA
		test.changed[system+"degraded"] = "1"
	}
}

func putDown(content string) []string {
	file := "/" + apartFile
	line := strings.TrimPrefix(content+" | tee "+file+".new", " | ")

	return []string{line, "mv " + file + ".new " + file, "sync --file-system " + file}
}

func strikes(left string) []string {
	return []string{strings.TrimPrefix(left+" | tee /"+ranFile, " | ")}
}

func marks(t *testing.T, cases map[string]marked) {
	t.Helper()

	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			returned := away()
			test.change(returned)
			code, text, seen := attempt(t, returned)
			wrote := slices.DeleteFunc(seen, func(line string) bool {
				return !strings.Contains(line, "/"+apartFile)
			})
			if code != test.code || !slices.Equal(wrote, test.want) {
				t.Errorf("run() = %d, %q, %q, want %d, %q", code, text, wrote, test.code, test.want)
			}
		})
	}
}

func returns(t *testing.T, cases map[string]returned) {
	t.Helper()

	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			returned := away()
			test.change(returned)
			joins(t, returned, 0, "", test.want)
		})
	}
}

func returnFast() []string {
	return slices.Concat([]string{
		backs + "5", backs + "1",
		raw + "5" + block, raw + "4" + block, bits + "5",
	}, unchecked("md_fast"), []string{
		"mdadm /dev/md_fast --add-spare /dev/dm-5",
		"writemostly | tee /sys/block/md_fast/md/dev-dm-5/state",
	})
}

func asked() (first, whole, last []string) {
	return []string{backs + "2", raw + "2" + block},
		[]string{raw + "0" + block, raw + "1" + block},
		[]string{backs + "3", raw + "3" + block, bits + "3", returnLast}
}

func away() *trial {
	prints := map[string]string{
		backs + "5": superblock, backs + "2": superblock,
		backs + "3": superblock,
		bits + "5":  untouched, bits + "2": untouched, bits + "3": untouched,
		raw + "4" + block: written(ourArray, 0, 0, idle, idle),
		raw + "5" + block: written(ourArray, 2, 0, 1, idle),
	}
	for number := range uint32(4) {
		line := fmt.Sprint(raw, number, block)
		prints[line] = written(ourArray, number, 0, 1, idle, idle)
	}

	return &trial{
		asked: "return-disks",
		layout: strings.Replace(declared, `{"systemSize"`, `{"disks": [{"device": "/disk/a"},
			{"device": "/disk/b", "writeMostly": true}, {"device": "/disk/c", "writeMostly": true},
			{"device": "/disk/d"}], "systemSize"`, 1),
		changed: make(map[string]string),
		gone:    []string{system + "dev-dm-2/", system + "dev-dm-3/"},
		prints:  prints,
		effects: map[string]map[string]string{
			enterRest:  {system + "dev-dm-2/state": "spare", system + "dev-dm-2/slot": "none"},
			returnLast: {system + "dev-dm-3/state": "spare", system + "dev-dm-3/slot": "none"},
		},
	}
}

func waitsOnce(t *testing.T, mute *trial, want []string) {
	t.Helper()

	synctest.Test(t, func(t *testing.T) {
		began := time.Now()
		joins(t, mute, 70, failed, want)
		if took := time.Since(began); took != 15*time.Second {
			t.Errorf("the disks took %v, want 15 s for all of them", took)
		}
	})
}

func wasIn(test *trial) {
	test.gone = []string{system + "dev-dm-1/"}
	test.prints[backs+"1"] = superblock
	test.changed[system+"degraded"] = "1"
	test.effects[enterOld] = map[string]string{system + "dev-dm-1/slot": "1"}
}

func written(array string, number uint32, places ...uint16) string {
	content := make([]byte, 4096)
	copy(content[16:32], array)
	for at, value := range map[int]uint32{
		0: 0xa92b4efc, 4: 1, 8: 1, 72: 1, 92: 2, 160: number,
		220: uint32(len(places)), //nolint:gosec // A fixture has few places.
	} {
		binary.LittleEndian.PutUint32(content[at:], value)
	}
	for number, place := range places {
		binary.LittleEndian.PutUint16(content[256+2*number:], place)
	}
	sum := uint64(0)
	for at := 0; at < 256+2*len(places); at += 2 {
		sum += uint64(binary.LittleEndian.Uint16(content[at:])) << (8 * (at % 4))
	}
	binary.LittleEndian.PutUint32(content[216:], uint32(sum)+uint32(sum>>32))

	return string(content)
}
