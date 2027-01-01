// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:funlen,goconst,godoclint,maintidx // Names and fixtures are the specification.
package main

import (
	"encoding/binary"
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

const (
	entersB    = "enters integrity-system-1\n"
	entersC    = "enters integrity-system-2\n"
	fastRoll   = results + "md_fast-roll"
	since41    = "since 41\n"
	sharedD    = "since 41 1797672600 41\n"
	systemRoll = results + "md_system-roll"
	wentOnA    = "integrity-system-0 /disk/a 1797672600 55\n"
	wroteD     = 1797672600
	lacks      = "integrity-system-1 stays out of md_system, as it is: it had a place, and may " +
		"hold writes that the disks in use lack" + leaveIt + "; then do what it says"
	unproven = ": a disk that is only old may stay out of md_system"
)

type side struct {
	places   []uint16
	counter  uint64
	moment   uint64
	second   uint64
	number   uint32
	identity byte
}

func TestAStartThatFindsAnArrayWholeWritesWhoIsInIt(t *testing.T) {
	t.Parallel()

	all := map[string]string{fastRoll: rolled("ef"), systemRoll: rolled("abcd")}
	for name, test := range map[string]struct {
		change func(test *trial)
		want   []string
		code   int
	}{
		"for the first time": {func(*trial) {}, slices.Concat(
			inscribes(fastRoll, "ef"), inscribes(systemRoll, "abcd"),
		), 0},
		"over one of before": {func(test *trial) {
			test.changed[fastRoll], test.changed[systemRoll] = rolled("ef"), rolled("abcdg")
		}, inscribes(systemRoll, "abcd"), 0},
		"over one that says nothing clear": {func(test *trial) {
			test.changed[fastRoll], test.changed[systemRoll] = rolled("ef"), "a\nzz\n0a0b\n"
		}, inscribes(systemRoll, "abcd"), 0},
		"but not again": {func(test *trial) { maps.Copy(test.changed, all) }, nil, 0},
		"without a disk that is faulty in it": {func(test *trial) {
			maps.Copy(test.changed, all)
			test.changed[system+"dev-dm-2/state"] = "faulty"
		}, inscribes(systemRoll, "abd"), 0},
		"but not of one with a disk that does not read": {func(test *trial) {
			test.changed[systemRoll], test.fails = rolled("abg"), raw+"3"+block
		}, append([]string{"integrity-system-3, in use: a step failed" + unproven},
			inscribes(fastRoll, "ef")...), 0},
		"but not of one with a disk that has no name": {func(test *trial) {
			test.changed[fastRoll] = rolled("ef")
			test.gone = []string{"sys/class/block/dm-3/dm/name"}
		}, []string{"dm-3, in use: the kernel gives it no name" + unproven}, 0},
		"but not again, whatever the order of the disks": {func(test *trial) {
			maps.Copy(test.changed, all)
			test.prints[raw+"0"+block], test.prints[raw+"3"+block] =
				test.prints[raw+"3"+block], test.prints[raw+"0"+block]
		}, nil, 0},
		"and names one that does not read": {func(test *trial) {
			maps.Copy(test.changed, all)
			test.changed[systemRoll] = folder
		}, inscribes(systemRoll, "abcd"), 70},
		"not of one that does not run": {func(test *trial) {
			maps.Copy(test.changed, all)
			test.gone = []string{fast}
		}, nil, 0},
		"not while it misses a disk": {func(test *trial) {
			maps.Copy(test.changed, all)
			test.changed[system+"degraded"] = "1"
			test.changed[systemRoll] = rolled("abcdg", since41)
		}, nil, 0},
		"while it misses a disk too, once a person added one": {func(test *trial) {
			maps.Copy(test.changed, all)
			test.changed[system+"degraded"] = "1"
			test.changed[systemRoll] = rolled("abcg", since41)
		}, inscribes(systemRoll, "abcd", since41), 0},
		"and says that it cannot": {func(test *trial) {
			maps.Copy(test.changed, all)
			delete(test.changed, systemRoll)
			test.fails = inscribes(systemRoll, "abcd")[0]
		}, inscribes(systemRoll, "abcd")[:1], 70},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			returned := enlisted()
			returned.gone = nil
			delete(returned.changed, system+"degraded")
			delete(returned.changed, fastRoll)
			delete(returned.changed, systemRoll)
			test.change(returned)
			does(t, returned, test.code, test.want)
		})
	}
}

func TestReturnAddsAnOldDiskBesideAnyNumberByTheRoll(t *testing.T) {
	t.Parallel()

	joined := slices.Concat(unchecked("md_system"), inscribes(systemRoll, "abcd", since41, entersB),
		[]string{enterOld}, inscribes(systemRoll, "acdh"),
		[]string{"writemostly | tee /sys/block/md_system/md/dev-dm-1/state"})
	aside := "integrity-system-1" + noted
	for name, test := range map[string]struct {
		change func(test *trial)
		want   []string
	}{
		"that the array had to the end": {func(*trial) {}, joined},
		"not one that it does not name": {func(test *trial) {
			test.changed[systemRoll] = rolled("acdg", since41)
		}, []string{lacks, aside}},
		"not without one": {func(test *trial) {
			delete(test.changed, systemRoll)
		}, append(inscribes(systemRoll, "acd", since41), lacks, aside)},
		"that it saw whole at the start before": {func(test *trial) {
			test.changed[systemRoll] = rolled("abcd")
			test.changed[ranFile] = wentOnA
			test.effects[inscribes(systemRoll, "abcd", since41)[0]] = map[string]string{
				systemRoll: rolled("abcd", since41),
			}
		}, append(inscribes(systemRoll, "abcd", since41), joined...)},
		"that was stopped whole with it": {func(test *trial) {
			stoppedWhole(test, wroteD)
			test.changed[systemRoll] = rolled("abcd")
			test.effects[inscribes(systemRoll, "abcd", sharedD)[0]] = map[string]string{
				systemRoll: rolled("abcd", sharedD),
			}
		}, slices.Concat(inscribes(systemRoll, "abcd", sharedD), joined[:4],
			inscribes(systemRoll, "abcd", sharedD, entersB), joined[7:])},
		"that was stopped whole with it, some starts ago": {func(test *trial) {
			stoppedWhole(test, wroteD)
			test.changed[systemRoll] = rolled("abcd", sharedD)
		}, slices.Concat(joined[:4], inscribes(systemRoll, "abcd", sharedD, entersB),
			joined[7:])},
		"not when md may have raised the last whole moment": {func(test *trial) {
			stoppedWhole(test, wroteD+1)
			test.changed[systemRoll] = rolled("abcd")
		}, append(inscribes(systemRoll, "abcd", sharedD), lacks, aside)},
		"not when it was written once more, in that very second": {func(test *trial) {
			stoppedWhole(test, wroteD)
			test.changed[systemRoll] = rolled("abcd")
			test.changed[ranFile] = strings.Replace(wentOnA, "55", "40", 1)
		}, append(inscribes(systemRoll, "abcd", strings.Replace(sharedD, "600 41", "600 40", 1)),
			lacks, aside)},
		"not when two disks in use do not agree on their last write": {func(test *trial) {
			stoppedWhole(test, wroteD)
			test.changed[systemRoll] = rolled("abcd")
			test.changed[system+"dev-dm-3/state"] = "in_sync"
			test.changed[ranFile] += "integrity-system-3 /disk/d 1797672601 41\n"
		}, append(inscribes(systemRoll, "acd", since41), lacks, aside)},
		"not when md may have raised it some starts ago": {func(test *trial) {
			stoppedWhole(test, wroteD+1)
			test.changed[systemRoll] = rolled("abcd", sharedD)
		}, []string{lacks, aside}},
		"not when the last write before the start is not known": {func(test *trial) {
			test.changed[systemRoll] = rolled("abcd")
		}, append(inscribes(systemRoll, "acd", since41), lacks, aside)},
		"not when the array was whole since, with a disk that it never had": {func(test *trial) {
			test.changed[systemRoll] = rolled("abcd", "since 40\n")
		}, append(inscribes(systemRoll, "acd", since41), lacks, aside)},
		"not when it was first written as a whole array since": {func(test *trial) {
			test.changed[systemRoll] = rolled("abcd", "since 0\n")
		}, append(inscribes(systemRoll, "acd", since41), lacks, aside)},
		"not when it does not say when the array was whole": {func(test *trial) {
			test.changed[systemRoll] = rolled("abcd", "since 41 then\n")
		}, append(inscribes(systemRoll, "acd", since41), lacks, aside)},
		"not when it lacks a disk in use": {func(test *trial) {
			test.changed[systemRoll] = rolled("abc", since41)
		}, append(inscribes(systemRoll, "acd", since41), lacks, aside)},
		"not when a disk in use does not read": {func(test *trial) {
			test.fails = raw + "3" + block
		}, []string{"integrity-system-3, in use: a step failed" + unproven, lacks, aside}},
		"not one that went on alone": {func(test *trial) {
			test.prints[raw+"1"+block] = side{
				identity: 'b', number: 5, counter: 42, moment: 40, places: later45(),
			}.bytes()
		}, []string{lacks, aside}},
		"not a second one, once the first may have its number": {func(test *trial) {
			test.gone = append(test.gone, system+"dev-dm-2/")
			test.prints[raw+"2"+block] = side{
				identity: 'c', number: 6, counter: 41, moment: 40,
				places: []uint16{idle, idle, idle, idle, 0, idle, 1},
			}.bytes()
		}, slices.Concat(unchecked("md_system"), inscribes(systemRoll, "abd", since41, entersB),
			[]string{enterOld}, inscribes(systemRoll, "adh"),
			[]string{"writemostly | tee /sys/block/md_system/md/dev-dm-1/state"},
			[]string{
				strings.Replace(strings.Replace(lacks, "-1", "-2", 1), "missing, ",
					"missing, "+meanwhile, 1),
				"integrity-system-2" + noted,
			})},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			returned := enlisted()
			test.change(returned)
			does(t, returned, 0, test.want)
		})
	}
}

func TestAnOldDiskBesideALaterNumberWaitsForTheRead(t *testing.T) {
	t.Parallel()

	waiting := enlisted()
	waiting.layout = withRead(waiting.layout)
	code, text, seen := attempt(t, waiting)
	if code != 0 || !slices.Contains(seen, startRead) || slices.Contains(seen, enterOld) ||
		slices.Contains(seen, lacks) {
		t.Errorf("run() = %d, %q, %q, want the disk to wait for the read", code, text, seen)
	}
}

func TestTheRollIsWrittenAroundEachAdd(t *testing.T) {
	t.Parallel()

	first, last := inscribes(systemRoll, "abcd", since41, entersB), inscribes(systemRoll, "acdh")
	for name, test := range map[string]struct {
		fails string
		want  []string
	}{
		"which waits for it": {first[0], first[:1]},
		"on its disk":        {first[2], first},
		"which fails":        {enterOld, append(first[:3:3], enterOld)},
		"and says when it cannot after": {
			last[0], slices.Concat(first, []string{enterOld}, last[:1]),
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			cut := enlisted()
			cut.fails = test.fails
			does(t, cut, 70, slices.Concat(unchecked("md_system"), test.want,
				[]string{"a step failed"}))
		})
	}
	never := enlisted()
	never.changed[systemRoll], never.fails = rolled("abcd", "since 0\n"), enterOld
	never.prints[raw+"0"+block] = side{identity: 'a', number: 0, places: later45()[4:]}.bytes()
	never.prints[raw+"1"+block] = side{identity: 'b', number: 1, places: later45()[4:]}.bytes()
	never.prints[raw+"3"+block] = side{identity: 'd', number: 3, places: later45()}.bytes()
	does(t, never, 70, slices.Concat(unchecked("md_system"),
		inscribes(systemRoll, "abcd", "since 0\n", entersB), []string{enterOld, "a step failed"}))
	unread := enlisted()
	unread.prints[raw+"1"+block+later+later] = "no superblock"
	does(t, unread, 70, slices.Concat(unchecked("md_system"), first, []string{enterOld, foreign}))
}

func TestADiskInUseThatIsMuteIsAskedOnce(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		mute, began := enlisted(), time.Now()
		mute.hangs = raw + "3" + block
		mute.prints[raw+"0"+block] = side{identity: 'a', number: 0, places: []uint16{0}}.bytes()
		mute.prints[raw+"1"+block] = side{
			identity: 'b', number: 2, places: []uint16{0, idle, 1},
		}.bytes()
		_, _, seen := attempt(t, mute)
		if took := time.Since(began); took != 15*time.Second || !slices.Contains(seen, enterOld) {
			t.Errorf("it took %v, and ran %q, want 15 s, and the old disk added", took, seen)
		}
	})
}

func TestAJoinWritesWhoIsInEachArray(t *testing.T) {
	t.Parallel()

	system := slices.Concat(
		inscribes(systemRoll, "abcd", "enters integrity-system-4\n"), []string{addSystem},
		inscribes(systemRoll, "abcdh"),
	)
	left := side{identity: 'g', number: 6}.bytes()
	fresh := side{identity: 'i', number: 6}.bytes()
	for name, test := range map[string]struct {
		changed map[string]string
		held    [2]string
		enters  []string
	}{
		"before and after": {nil, [2]string{"blank", fresh}, []string{addFast}},
		"without the disk that a cut join left with no place": {opened(map[string]string{
			newFast + "state": "spare,write_mostly", newFast + "slot": "none",
		}), [2]string{left, left}, []string{takeFast, addFast}},
		"never of one that holds the disk": {opened(map[string]string{
			newFast + "state": "write_mostly", newFast + "slot": "2", fast + "degraded": "1",
		}), [2]string{left, left}, nil},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			joining := &trial{
				layout: enrolled(copied()), prints: enlisted().prints, changed: test.changed,
			}
			maps.Copy(joining.prints, map[string]string{
				raw + "8" + block:         "blank",
				raw + "8" + block + later: side{identity: 'h', number: 6}.bytes(),
				raw + "9" + block:         test.held[0],
				raw + "9" + block + later: test.held[1],
			})
			joining.prints[raw+"9"+block+later+later] = fresh
			_, _, seen := attempt(t, joining)
			want := system
			if test.enters != nil {
				want = slices.Concat(
					inscribes(fastRoll, "ef", "enters integrity-fast-4\n"), test.enters,
					inscribes(fastRoll, "efi"), system,
				)
			}
			rolls := slices.DeleteFunc(seen, func(line string) bool {
				return !strings.Contains(line, "-roll") && !slices.Contains(want, line)
			})
			if !slices.Equal(rolls, want) {
				t.Errorf("a join runs %q, want %q", rolls, want)
			}
		})
	}
}

func TestTheRollNamesTheDiskThatEnteredJustBefore(t *testing.T) {
	t.Parallel()

	both := enlisted()
	both.gone = []string{system + "dev-dm-2/", system + "dev-dm-3/"}
	delete(both.changed, system+"degraded")
	both.changed[systemRoll] = rolled("ab")
	both.effects = away().effects
	for node, identity := range map[string]byte{"2": 'h', "3": 'i'} {
		both.prints[raw+node+block+later] = both.prints[raw+node+block]
		both.prints[raw+node+block+later+later] = side{identity: identity, number: 6}.bytes()
	}
	if _, _, seen := attempt(t, both); times(seen, raw+"2"+block) != 3 {
		t.Errorf("run() = %q, want the disk that entered not asked again", seen)
	}
	does(t, both, 0, slices.Concat(
		inscribes(systemRoll, "ab", entersC), []string{enterRest},
		inscribes(systemRoll, "abh"), []string{markRest},
		inscribes(systemRoll, "abh", "enters integrity-system-3\n"), []string{returnLast},
		inscribes(systemRoll, "abhi"),
	))
}

func TestReturnAddsASpareCutBeforeItsPlace(t *testing.T) {
	t.Parallel()

	stays := "integrity-system-2 stays out of md_system, as it is: it lists an array not " +
		"whole, so it may hold part of a cut copy" + byHand + slower
	for name, test := range map[string]struct {
		change func(test *trial)
		want   []string
	}{
		"beside a disk whose number is given once": {
			func(*trial) {}, []string{enterRest, markRest},
		},
		"not by a disk that does not read": {func(test *trial) {
			besideTwo(test)
			test.fails = raw + "0" + block
		}, []string{"integrity-system-0, in use: a step failed", stays}},
		"not one that holds part of a copy": {func(test *trial) {
			test.prints[bits+"2"] = strings.Replace(untouched, fullBits, copiedBits, 1)
		}, []string{strings.Replace(stays, "it lists an array not whole", "it had a place", 1)}},
		"not beside a later number alone": {func(test *trial) {
			test.prints[raw+"0"+block] = side{number: 4, places: later45()[:5]}.bytes()
			test.prints[raw+"2"+block] = side{number: 3, places: later45()[:5]}.bytes()
		}, []string{stays}},
		"not by a disk in use that has blocks not written": {func(test *trial) {
			besideTwo(test)
			test.changed[system+"dev-dm-0/bad_blocks"] = "8 16"
		}, []string{strings.Replace(stays, "missing, ", "missing, "+meanwhile, 1)}},
		"not by a disk that fails as it is read": {func(test *trial) {
			besideTwo(test)
			test.effects[raw+"0"+block] = map[string]string{system + "dev-dm-0/state": "faulty"}
		}, []string{strings.Replace(stays, "missing, ", "missing, "+meanwhile, 1)}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			cut := away()
			cut.gone = []string{system + "dev-dm-1/", "sys/class/block/dm-1/", system + "dev-dm-2/"}
			cut.changed[system+"degraded"] = "1"
			cut.prints[backs+"2"] = strings.Replace(superblock, fullState, shortState, 1)
			cut.prints[raw+"0"+block] = side{number: 0, places: []uint16{0}}.bytes()
			cut.prints[raw+"2"+block] = side{number: 2, places: []uint16{0}}.bytes()
			test.change(cut)
			does(t, cut, 0, test.want)
		})
	}
}

func TestASpareThatACutCaughtAsItTookItsPlaceWaitsForTheRead(t *testing.T) {
	t.Parallel()

	waits := []string{strings.Replace(comesBack, "system-1", "system-2", 1), startRead}
	stays := "integrity-system-2 stays out of md_system, as it is: it had a place, so it may " +
		"hold part of a cut copy" + byHand + slower
	for name, test := range map[string]struct {
		change func(test *trial)
		want   []string
	}{
		"alone in use, a disk whose number is given once": {func(*trial) {}, waits},
		"whatever places it lists": {func(test *trial) {
			test.prints[backs+"2"] = superblock
		}, waits},
		"but not beside two whole disks": {
			besideTwo, []string{dropRead, enterRest, markRest},
		},
		"which goes before it when one of the two has blocks not written": {func(test *trial) {
			besideTwo(test)
			test.changed[system+"dev-dm-1/bad_blocks"] = "8 16"
		}, waits},
		"beside a disk with blocks not written": {leavesBlocks, waits},
		"with no sign of a copy, beside such a disk": {func(test *trial) {
			leavesBlocks(test)
			test.prints[backs+"2"], test.prints[bits+"2"] = superblock, untouched
		}, waits},
		"cut before its place, when such a disk alone proves it": {func(test *trial) {
			besideTwo(test)
			leavesBlocks(test)
			test.prints[bits+"2"] = untouched
		}, waits},
		"but not cut before its place, when a whole one does": {func(test *trial) {
			test.prints[bits+"2"] = untouched
		}, []string{dropRead, enterRest, markRest}},
		"never beside a later number alone": {func(test *trial) {
			besideLater(test)
		}, []string{stays}},
		"never beside a later number alone, with blocks not written": {func(test *trial) {
			besideLater(test)
			test.changed[system+"dev-dm-0/bad_blocks"] = "8 16"
		}, []string{strings.Replace(stays, "missing, ", "missing, "+meanwhile, 1)}},
		"with a bitmap that says nothing clear": {func(test *trial) {
			test.prints[bits+"2"] = strings.Replace(untouched, "bits (chunks)", "chunks", 1)
		}, waits},
		"with no bitmap yet": {func(test *trial) {
			test.prints[backs+"2"] = strings.Replace(superblock, "Internal Bitmap", "PPL", 1)
		}, waits},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			caught := caughtAsItEntered("2", system+"dev-dm-1/", "sys/class/block/dm-1/",
				system+"dev-dm-2/")
			test.change(caught)
			does(t, caught, 0, test.want)
		})
	}
}

func TestTheReadGoesBeforeASpareThatACutCaught(t *testing.T) {
	t.Parallel()

	begins, reads, enters := readings()
	want := slices.DeleteFunc(slices.Concat(begins, reads, enters), func(line string) bool {
		return strings.HasPrefix(line, "read ")
	})
	var caught *trial
	for _, change := range []func(test *trial){leavesBlocks, func(*trial) {}} {
		caught = caughtAsItEntered("1", system+"dev-dm-1/")
		caught.asked, caught.size = "read-disks", 17<<30
		caught.effects[enterOld] = map[string]string{system + "dev-dm-1/slot": "1"}
		change(caught)
		does(t, caught, 0, want)
	}
	caught.prints[part1] = "damaged"
	code, text, seen := attempt(t, caught)
	if code != 70 || slices.Contains(seen, enterOld) || !slices.Contains(seen, lostBlocks) {
		t.Errorf("run() = %d, %q, %q, want it out beside a block that does not read",
			code, text, seen)
	}
}

func TestADiskErasedAsItEnteredWaitsForTheReadByTheRoll(t *testing.T) {
	t.Parallel()

	waits := []string{comesBack, startRead}
	stays := []string{"integrity-system-1 stays out of md_system, as it is: a step failed"}
	for name, test := range map[string]struct {
		change func(test *trial)
		want   []string
		code   int
	}{
		"which says that it was entering": {func(*trial) {}, waits, 0},
		"whatever mdadm left after the place of its superblock": {func(test *trial) {
			test.prints[raw+"1"+block] = strings.Repeat("\x00", 512) + strings.Repeat("x", 7680)
		}, waits, 0},
		"but not beside two whole disks": {func(test *trial) {
			test.changed[system+"dev-dm-2/state"] = "in_sync"
		}, slices.Concat([]string{dropRead}, unchecked("md_system"),
			inscribes(systemRoll, "acd", since41, entersB), []string{enterOld},
			inscribes(systemRoll, "acdh"),
			[]string{"writemostly | tee /sys/block/md_system/md/dev-dm-1/state"}), 0},
		"never when another one was": {func(test *trial) {
			test.changed[systemRoll] = rolled("abcd", since41, "enters integrity-system-10\n")
		}, stays, 70},
		"never when none was": {func(test *trial) {
			test.changed[systemRoll] = rolled("abcd", since41)
		}, stays, 70},
		"never when part of a superblock is there": {func(test *trial) {
			test.prints[raw+"1"+block] = strings.Repeat("\x00", 511) + strings.Repeat("x", 7681)
		}, []string{"integrity-system-1 stays out of md_system, as it is: " + foreign}, 70},
		"never when mdadm fails on a whole superblock": {func(test *trial) {
			test.prints[raw+"1"+block] = enlisted().prints[raw+"1"+block]
		}, stays, 70},
		"not while a copy of the data waits for an answer": {func(test *trial) {
			test.layout, test.changed[keptLook] = withLook(test.layout), written12
		}, []string{"integrity-system-1 stays out of md_system, as it is: no disk comes back " +
			"before look --write has its answer"}, 70},
		"never where no read can go first": {func(test *trial) {
			test.layout = enlisted().layout
		}, stays, 70},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			erased := erasedAsItEntered()
			test.change(erased)
			does(t, erased, test.code, test.want)
		})
	}
	for _, silent := range []string{backs + "1", raw + "1" + block} {
		synctest.Test(t, func(t *testing.T) {
			mute, began := erasedAsItEntered(), time.Now()
			mute.fails, mute.hangs = "", silent
			_, _, seen := attempt(t, mute)
			if took := time.Since(began); took != 15*time.Second ||
				slices.Contains(seen, startRead) {
				t.Errorf("it took %v, and ran %q, want a mute disk asked once", took, seen)
			}
		})
	}
}

func TestTheRollKeepsEachDiskThatWasEntering(t *testing.T) {
	t.Parallel()

	both := erasedAsItEntered()
	both.gone = append(both.gone, system+"dev-dm-2/")
	both.changed[system+"dev-dm-3/state"] = "in_sync"
	both.changed[systemRoll] = rolled("abcd", since41, entersB, entersC)
	both.prints[raw+"2"+block] = both.prints[raw+"1"+block]
	both.prints[raw+"2"+block+onceAdded] = side{
		identity: 'i', number: 7, places: later45(),
	}.bytes()
	both.effects[enterOld] = map[string]string{
		system + "dev-dm-1/state": "spare", system + "dev-dm-1/slot": "1",
	}
	both.effects[enterRest] = map[string]string{
		system + "dev-dm-2/state": "spare", system + "dev-dm-2/slot": "none",
	}
	both.effects[inscribes(systemRoll, "adh", entersC)[0]] = map[string]string{
		systemRoll: rolled("adh", entersC),
	}
	code, text, seen := attempt(t, both)
	rolls := slices.DeleteFunc(seen, func(line string) bool {
		return !strings.HasSuffix(line, " | tee /"+systemRoll+".new") && line != enterOld &&
			line != enterRest
	})
	want := []string{
		inscribes(systemRoll, "ad", since41, entersB, entersC)[0], enterOld,
		inscribes(systemRoll, "adh", entersC)[0],
		inscribes(systemRoll, "adh", entersC)[0], enterRest,
		inscribes(systemRoll, "adhi")[0],
	}
	if !slices.Equal(rolls, want) {
		t.Errorf("run() = %d, %q, writes %q, want each disk kept until it is in, %q", code, text,
			rolls, want)
	}
}

func TestTheReadGoesBeforeADiskErasedAsItEntered(t *testing.T) {
	t.Parallel()

	erased := erasedAsItEntered()
	erased.asked, erased.size = "read-disks", 1<<30
	code, text, seen := attempt(t, erased)
	read, added := slices.Index(seen, part1), slices.Index(seen, enterOld)
	if code != 0 || read < 0 || added < read {
		t.Errorf("run() = %d, %q, %q, want the read, then the disk added", code, text, seen)
	}
	erased.prints[part1] = "damaged"
	code, text, seen = attempt(t, erased)
	if code != 70 || slices.Contains(seen, enterOld) {
		t.Errorf("run() = %d, %q, %q, want it out beside a lost block", code, text, seen)
	}
}

func TestTheRollForgetsWhoEnteredOnceItIsIn(t *testing.T) {
	t.Parallel()

	whole := enlisted()
	whole.gone = nil
	delete(whole.changed, system+"degraded")
	whole.changed[systemRoll] = rolled("abcd", entersB)
	does(t, whole, 0, inscribes(systemRoll, "abcd"))

	other := enlisted()
	other.gone = []string{system + "dev-dm-2/", "sys/class/block/dm-2/"}
	delete(other.changed, system+"degraded")
	other.changed[systemRoll] = rolled("abd", entersC)
	does(t, other, 0, nil)
}

func TestKeepErasesNoDiskThatTheRollProvesOld(t *testing.T) {
	t.Parallel()

	kept := enlisted()
	kept.asked = "keep /disk/a"
	kept.changed[asideDisks] = "integrity-system-1" + wroteOn
	kept.changed[ranFile] = wroteA
	code, text, seen := attempt(t, kept)
	want := "monad-disks: /disk/b holds nothing of its own, and comes back by itself: run sudo " +
		"systemctl restart monad-disks-return.service\n"
	if code != 65 || text != want || slices.ContainsFunc(seen, func(line string) bool {
		return !strings.HasPrefix(line, "read ") && line != onTerminal
	}) {
		t.Errorf("run() = %d, %q, %q, want %q, and nothing written", code, text, seen, want)
	}
}

// erasedAsItEntered gives a disk whose superblock mdadm erased, and had not written again when the
// power went: the roll names it, and mdadm finds nothing on it.
func erasedAsItEntered() *trial {
	test := enlisted()
	test.layout = withRead(test.layout)
	test.changed[systemRoll] = rolled("abcd", since41, entersB)
	test.prints[raw+"1"+block+onceAdded] = test.prints[raw+"1"+block+later+later]
	delete(test.prints, raw+"1"+block+later)
	delete(test.prints, raw+"1"+block+later+later)
	test.prints[raw+"1"+block] = strings.Repeat("\x00", 8192)
	test.fails = backs + "1"

	return test
}

// caughtAsItEntered gives a leg that md was giving a place when the power went: its bitmap is that
// of md already, and its superblock still that of a spare.
func caughtAsItEntered(node string, gone ...string) *trial {
	test := away()
	test.layout, test.gone = withRead(test.layout), gone
	test.changed[system+"degraded"] = "1"
	test.prints[backs+node] = strings.Replace(superblock, fullState, shortState, 1)
	test.prints[bits+node] = strings.Replace(untouched, fullBits, copiedBits, 1)
	test.prints[raw+"0"+block] = side{number: 0, places: []uint16{0}}.bytes()
	test.prints[raw+node+block] = side{number: 2, places: []uint16{0}}.bytes()

	return test
}

func besideLater(test *trial) {
	test.prints[backs+"2"] = superblock
	test.prints[raw+"0"+block] = side{number: 4, places: later45()[:5]}.bytes()
	test.prints[raw+"2"+block] = side{number: 3, places: later45()[:5]}.bytes()
}

func leavesBlocks(test *trial) {
	test.changed[system+"dev-dm-0/bad_blocks"] = "8 16"
	test.prints[raw+"0"+block] = stamped(0, 0)
}

// besideLaterNumbers gives the disks in use numbers that prove nothing of a spare.
func besideLaterNumbers() *trial {
	test := away()
	for node, number := range []uint32{4, 5, 2, 3} {
		test.prints[fmt.Sprint(raw, node, block)] = side{number: number, places: later45()}.bytes()
	}

	return test
}

func besideTwo(test *trial) {
	places := []uint16{0, idle, idle, idle, idle, 1}
	test.gone = test.gone[2:]
	test.prints[raw+"1"+block] = side{number: 5, places: places}.bytes()
	test.prints[raw+"2"+block] = side{number: 3, places: places}.bytes()
}

func does(t *testing.T, test *trial, want int, lines []string) {
	t.Helper()

	code, text, seen := attempt(t, test)
	seen = slices.DeleteFunc(seen, func(line string) bool {
		return strings.HasPrefix(line, "read ") || strings.Contains(line, "/"+apartFile) ||
			strings.Contains(line, " is not open: ")
	})
	if code != want || !slices.Equal(seen, lines) {
		t.Errorf("run() = %d, %q, %q, want %d, %q", code, text, seen, want, lines)
	}
}

// enlisted leaves out the disk b, with the number 5 beside a disk with the number 4, whose array
// had it to the end.
func enlisted() *trial {
	test := away()
	wasIn(test)
	test.layout = enrolled(test.layout)
	test.changed[fastRoll], test.changed[systemRoll] = rolled("ef"), rolled("abcd", since41)
	for node, each := range map[string]side{
		"0": {identity: 'a', number: 4, counter: 60, moment: 40, places: later45()},
		"1": {identity: 'b', number: 5, counter: 41, moment: 40, places: later45()},
		"2": {identity: 'c', number: 2, places: later45()},
		"3": {identity: 'd', number: 3, moment: 41, places: later45()},
		"4": {identity: 'e', number: 0, places: []uint16{0, 1}},
		"5": {identity: 'f', number: 1, places: []uint16{0, 1}},
	} {
		test.prints[raw+node+block] = each.bytes()
	}
	test.prints[raw+"1"+block+later] = test.prints[raw+"1"+block]
	test.prints[raw+"1"+block+later+later] = side{
		identity: 'h', number: 6, places: later45(),
	}.bytes()

	return test
}

// stoppedWhole makes the disk in use say that nothing came after its last whole moment, and the
// disk that is out that it was last written at that second.
func stoppedWhole(test *trial, second uint64) {
	test.changed[ranFile] = strings.Replace(wentOnA, "55", "41", 1)
	test.prints[raw+"1"+block] = side{
		identity: 'b', number: 5, counter: 41, moment: 40, second: second, places: later45(),
	}.bytes()
	test.prints[raw+"1"+block+later] = test.prints[raw+"1"+block]
}

func enrolled(layout string) string {
	for _, array := range []string{"md_fast", "md_system"} {
		layout = strings.Replace(layout, `"array": "`+array+`"`,
			`"array": "`+array+`", "roll": "/`+results+array+`-roll"`, 1)
	}

	return layout
}

func later45() []uint16 {
	return []uint16{idle, idle, idle, idle, 0, 1}
}

func rolled(identities string, more ...string) string {
	lines := make([]string, 0, len(identities))
	for _, each := range []byte(identities) {
		lines = append(lines, strings.Repeat(string("0123456789abcdef"[each>>4])+
			string("0123456789abcdef"[each&15]), 16)+"\n")
	}

	return strings.Join(append(lines, more...), "")
}

func inscribes(roll, identities string, more ...string) []string {
	return []string{
		rolled(identities, more...) + " | tee /" + roll + ".new",
		"mv /" + roll + ".new /" + roll, "sync --file-system /" + roll,
	}
}

// bytes gives the superblock that md writes on a leg, and its bitmap.
func (one side) bytes() string {
	content := []byte(written(ourArray, one.number, one.places...))
	places := max(len(one.places), int(one.number)+1)
	binary.LittleEndian.PutUint32(content[96:], 8)
	copy(content[168:184], strings.Repeat(string(one.identity), 16))
	binary.LittleEndian.PutUint64(content[192:], one.second)
	binary.LittleEndian.PutUint64(content[200:], one.counter)
	binary.LittleEndian.PutUint32(content[216:], 0)
	//nolint:gosec // It has few places.
	binary.LittleEndian.PutUint32(content[220:], uint32(places))
	for number := len(one.places); number < places; number++ {
		binary.LittleEndian.PutUint16(content[256+2*number:], idle)
	}
	sum := uint64(0)
	for at := 0; at < 256+2*places; at += 2 {
		sum += uint64(binary.LittleEndian.Uint16(content[at:])) << (8 * (at % 4))
	}
	binary.LittleEndian.PutUint32(content[216:], uint32(sum)+uint32(sum>>32))
	log := make([]byte, 4096)
	binary.LittleEndian.PutUint32(log, 0x6d746962)
	copy(log[8:24], content[16:32])
	binary.LittleEndian.PutUint64(log[32:], one.moment)

	return string(append(content, log...))
}
