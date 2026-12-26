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

	"github.com/andreaaazo/monad/monados/modules/disks/program/internal/halves"
)

const (
	active = "Active device 1"
	backs  = "read | mdadm --examine /dev/mapper/integrity-"
	byHand = ". It may be the only copy of the last writes, so leave it. First connect each " +
		"disk that monad-disks status calls missing, and restart; or take this one out, and " +
		"put a new one in its place. Last, as it erases this one for good: " +
		"sudo mdadm /dev/md_system --add-spare /dev/mapper/integrity-system-"
	bits       = "read | mdadm --examine-bitmap /dev/mapper/integrity-"
	block      = " bs=4096 skip=1 count=1 iflag=direct status=none"
	failed     = "monad-disks: a disk stays out for a failure, which is named above\n"
	foreign    = "it stays out: its superblock is not that of a mirror, or is broken"
	idle       = 0xffff
	noProof    = "no disk in use shows that it holds nothing of its own" + byHand
	ourArray   = "ours"
	out2       = "integrity-system-2 stays out of md_system, as it is: "
	raw        = "read | dd if=/dev/mapper/integrity-"
	returnLast = "mdadm /dev/md_system --add-spare /dev/mapper/integrity-system-3"
	slower     = "2 && echo writemostly | sudo tee /sys/block/md_system/md/" +
		"dev-$(basename $(realpath /dev/mapper/integrity-system-2))/state"
	strayed = " is not in its array: run sudo systemctl restart monad-disks-return.service; " +
		"if it stays out, sudo journalctl --unit=monad-disks-return.service says why\n"

	superblock = `/dev/mapper/integrity-system-2:
   Raid Devices : 2
Internal Bitmap : 8 sectors from superblock
   Device Role : spare
   Array State : AA ('A' == active, '.' == missing, 'R' == replacing)
`
	untouched = `        Filename : /dev/mapper/integrity-system-2
           State : OK
          Bitmap : 63 bits (chunks), 63 dirty (100.0%)
`
	copiedBits = "63 bits (chunks), 1 dirty (1.6%)"
	fullBits   = "63 bits (chunks), 63 dirty (100.0%)"
	fullState  = "Array State : AA ("
	nearlyFull = "10000 bits (chunks), 9999 dirty (100.0%)"
	shortState = "Array State : A. ("
)

type returned struct {
	change func(test *trial)
	want   []string
}

func TestReturnAddsEachSpareThatTheStartLeftOut(t *testing.T) {
	t.Parallel()

	first, whole, last := asked()
	enter := []string{bits + "system-2", enterRest, markRest}
	both := slices.Concat(first, whole, enter, last)
	alone := slices.Concat(last[:2], whole, last[2:])
	placed := func(n string) string {
		return "integrity-system-" + n + ", of md_system: " + halves.ErrApart.Error()
	}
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
		}, alone},
		"a disk of the array that says spare, and its check is for other blocks": {
			func(test *trial) {
				test.gone = []string{fast + "dev-dm-5/"}
			},
			returnFast(),
		},
		"no disk that had a place": {func(test *trial) {
			test.prints[first[0]] = strings.Replace(superblock, "spare", active, 1)
			test.prints[last[0]] = strings.Replace(superblock, "spare", "Replacement device 1", 1)
		}, []string{first[0], placed("2"), last[0], placed("3")}},
	})
}

func TestReturnAddsASpareOnlyByTheWordOfAWholeDisk(t *testing.T) {
	t.Parallel()

	first, whole, last := asked()
	enter := []string{bits + "system-2", enterRest, markRest}
	unread := "integrity-system-0, in use: a step failed"
	returns(t, map[string]returned{
		"none that knows only a disk that is out": {func(test *trial) {
			test.gone = append(test.gone, system+"dev-dm-1/", "sys/class/block/dm-1/")
			test.prints[first[1]] = written(ourArray, 2, idle, 1, idle, idle)
		}, slices.Concat(first, whole[:1], []string{out2 + noProof + slower}, last)},
		"none that a grow left out, one with no slow disk to mark": {func(test *trial) {
			test.gone = test.gone[1:]
			test.prints[last[1]] = written(ourArray, 3, 2, 3, idle, idle)
		}, slices.Concat(last[:2], whole, []string{
			strings.Replace(out2, "-2", "-3", 1) + noProof + "3",
		})},
		"none of another array": {func(test *trial) {
			test.prints[first[1]] = written("hers", 2, 0, 1, idle, idle)
		}, slices.Concat(first, whole, []string{
			out2 + "no disk in use is a whole copy of its array",
		}, last)},
		"none by the word of a faulty disk": {func(test *trial) {
			test.changed[system+"dev-dm-0/state"] = "faulty"
			test.prints[first[1]] = written(ourArray, 2, 0, idle, idle, idle)
		}, slices.Concat(first, whole[1:], []string{out2 + noProof + slower}, last)},
		"none by the word of a disk that fails as it is read": {func(test *trial) {
			test.effects[whole[0]] = map[string]string{system + "dev-dm-0/state": "faulty"}
			test.prints[first[1]] = written(ourArray, 2, 0, idle, idle, idle)
		}, slices.Concat(first, whole, []string{out2 + noProof + slower}, last)},
		"by the word of a spare that took a place": {func(test *trial) {
			test.gone = []string{
				system + "dev-dm-1/", "sys/class/block/dm-1/", system + "dev-dm-3/",
			}
			test.changed[system+"dev-dm-0/state"] = "faulty"
			test.changed[system+"dev-dm-2/state"] = "in_sync"
			test.prints[last[1]] = written(ourArray, 3, idle, idle, 1, idle)
			test.prints[first[1]] = written(ourArray, 2, idle, idle, 1, idle)
		}, slices.Concat(last[:2], first[1:], last[2:])},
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
		}, slices.Concat(first, whole[:1], []string{unwritten})},
		"none when the disk in use says so only once it was read": {func(test *trial) {
			test.gone = append(test.gone[:1:1], system+"dev-dm-1/", "sys/class/block/dm-1/")
			test.effects[whole[0]] = map[string]string{system + "dev-dm-0/bad_blocks": "8 16"}
		}, slices.Concat(first, whole[:1], []string{unwritten})},
		"none, for the blocks of one, when the other proves nothing": {func(test *trial) {
			test.gone = test.gone[:1]
			test.changed[system+"dev-dm-0/bad_blocks"] = "8 16"
			test.prints[first[1]] = written(ourArray, 2, 0, idle, idle, idle)
		}, slices.Concat(first, whole, []string{unwritten})},
		"each of two arrays by its own superblocks": {func(test *trial) {
			test.gone = append(test.gone[:1:1], fast+"dev-dm-5/")
			test.prints[raw+"fast-0"+block] = written("fast", 0, 0, idle, idle)
			test.prints[raw+"fast-1"+block] = written("fast", 2, 0, 1, idle)
		}, slices.Concat(returnFast(), first, whole, []string{
			bits + "system-2", enterRest, markRest,
		})},
		"none, with the mark of a slow disk that is no spare": {func(test *trial) {
			test.gone = []string{fast + "dev-dm-5/"}
			test.prints[raw+"fast-1"+block] = written(ourArray, 2, idle, 1, idle)
		}, append(returnFast()[:3:3], strings.NewReplacer("md_system", "md_fast", "system-2",
			"fast-1", "dm-2", "dm-5").Replace(out2+noProof+slower))},
	})
}

func TestReturnLeavesOutASpareWhoseCopyMayHaveBeenCut(t *testing.T) {
	t.Parallel()

	first, whole, last := asked()
	asks := bits + "system-2"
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

			returned, steps := away(), slices.Concat(first, whole)
			said := returned.prints[test.at]
			returned.prints[test.at] = strings.Replace(said, test.old, test.now, 1)
			if test.at == asks {
				steps = append(steps, asks)
			}
			joins(t, returned, 0, "",
				slices.Concat(steps, []string{test.want + byHand + slower}, last))
		})
	}
}

func TestReturnKeepsTheOnlyCopyOfAWrite(t *testing.T) {
	t.Parallel()

	for place, change := range map[string][2]string{
		backs + "system-3": {fullState, shortState},
		bits + "system-3":  {fullBits, copiedBits},
	} {
		test := away()
		test.gone = []string{system + "dev-dm-0/", "sys/class/block/dm-0/", system + "dev-dm-3/"}
		test.changed[system+"dev-dm-2/state"] = "in_sync"
		test.prints[raw+"system-1"+block] = written(ourArray, 1, idle, 1, 0, idle)
		test.prints[raw+"system-2"+block] = written(ourArray, 2, idle, 1, 0, idle)
		test.prints[raw+"system-3"+block] = written(ourArray, 3, idle, idle, 0, idle)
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
		bits + "system-2": slices.Concat(first, whole, []string{bits + "system-2"}),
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
		slices.Concat(first, whole, []string{bits + "system-2", enterRest, "a step failed"}, last))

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
			[]string{strings.Replace(said, "-2", "-3", 1)})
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
		first[0]:          slices.Concat(first[:1], quiet, last[:2], whole, last[2:]),
		bits + "system-2": slices.Concat(first, whole, []string{bits + "system-2"}, quiet, last),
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
		backs + "fast-1", raw + "fast-1" + block, raw + "fast-0" + block, bits + "fast-1",
	}, unchecked("md_fast"), []string{
		"mdadm /dev/md_fast --add-spare /dev/mapper/integrity-fast-1",
		"writemostly | tee /sys/block/md_fast/md/dev-dm-5/state",
	})
}

func asked() (first, whole, last []string) {
	return []string{backs + "system-2", raw + "system-2" + block},
		[]string{raw + "system-0" + block, raw + "system-1" + block},
		[]string{backs + "system-3", raw + "system-3" + block, bits + "system-3", returnLast}
}

func away() *trial {
	prints := map[string]string{
		backs + "fast-1": superblock, backs + "system-2": superblock,
		backs + "system-3": superblock,
		bits + "fast-1":    untouched, bits + "system-2": untouched, bits + "system-3": untouched,
		raw + "fast-0" + block: written(ourArray, 0, 0, idle, idle),
		raw + "fast-1" + block: written(ourArray, 2, 0, 1, idle),
	}
	for number := range uint32(4) {
		line := fmt.Sprint(raw, "system-", number, block)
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
		effects: map[string]map[string]string{enterRest: {system + "dev-dm-2/state": "spare"}},
	}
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
