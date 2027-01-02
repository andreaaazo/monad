// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Names and fixtures are the specification.
package main

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"syscall"
	"testing"
	"testing/synctest"
	"time"
)

const (
	again = "\nfast: whole\nlarge: not whole\n  its system has one copy of what a missing disk " +
		"did not get\nsystem: whole\n" + unread + warning
	anew = "mount --mkdir=0700 --types btrfs --options subvolid=5,nosuid,nodev,noexec " +
		"/dev/mapper/large-2 /run/monad-disks/large"
	advanced   = "btrfs balance start --force -s /run/monad-disks/large"
	copyLarge  = "btrfs replace start -B -r 2 /dev/mapper/large-2 /run/monad-disks/large"
	dropFast   = "mdadm /dev/md_fast --fail /dev/dm-4 --remove /dev/dm-4"
	dropDate   = `{"version":1} | tee /` + results + "large.json.new"
	dropOld    = "dmsetup remove --retry large-2-old"
	dropSystem = "mdadm /dev/md_system --fail /dev/dm-0 --remove /dev/dm-0"
	emptied    = "btrfs balance start -dusage=0 -musage=0 /run/monad-disks/large"
	enterRest  = "mdadm /dev/md_system --add-spare /dev/dm-2"
	dropRest   = "mdadm /dev/md_system --fail /dev/dm-2 --remove /dev/dm-2"
	leave      = "umount /run/monad-disks/large"
	listed     = "read | btrfs inspect-internal list-chunks --raw /run/monad-disks/large"
	makeCopy   = "with /persist/large mounted, move files away and run btrfs balance start " +
		"-dusage=90 /persist/large, until btrfs device usage /persist/large shows 2 GiB " +
		"unallocated on each disk, then run the replace again"
	makeRoom = "/run/monad-disks/large stays mounted until a restart, after which the replace " +
		"mounts it again; with /run/monad-disks/large mounted, move files away and run btrfs " +
		"balance start -dusage=90 /run/monad-disks/large, until btrfs device usage " +
		"/run/monad-disks/large shows 2 GiB unallocated on each disk, then run the replace again"
	mirrored = "btrfs balance start -dconvert=raid1,soft,profiles=single " +
		"-mconvert=raid1,soft,profiles=single /run/monad-disks/large"
	moveLarge = "dmsetup rename large-2 large-2-old"
	noRoom    = "monad-disks: no space left on device: "
	oneCopy   = "the new disk has its place, but one copy is left of a part of /persist/large, " +
		"which the death of a disk it had before can lose whole: "
	reach = "mount --mkdir=0700 --types btrfs --options degraded,subvolid=5,nosuid,nodev," +
		"noexec /dev/mapper/large-1 /run/monad-disks/large"
	renewed    = replaced + "fast: whole\nlarge: whole\nsystem: whole\n" + unread + warning
	reread     = "udevadm trigger --settle /dev/mapper/large-2"
	restart    = "restart the server and run the replace again"
	saveDate   = "mv /" + results + "large.json.new /" + results + "large.json"
	shutFast   = "dmsetup remove --retry integrity-fast-0"
	shutLarge  = "dmsetup remove --retry large-2"
	shutRest   = "dmsetup remove --retry integrity-system-2"
	shutRoot   = "dmsetup remove --retry integrity-system-0"
	single     = btrfs + "allocation/system/single/total"
	soon       = ": right after a start, try again in a minute"
	bootAgain  = "systemctl start --no-block default.target"
	startFast  = "systemctl start /persist/fast"
	askFast    = "read | mdadm --examine /dev/dm-5"
	askThird   = "read | mdadm --examine /dev/dm-10"
	runFast    = "mdadm --assemble --run --name=fast /dev/md/fast /dev/dm-5"
	startLarge = "systemctl start /persist/large"
	stopScrub  = "systemctl stop " + largeScrub
	swapSpare  = "mdadm /dev/md_system --replace /dev/dm-2 --with /dev/dm-8"
	syncDate   = "sync --file-system /" + results + "large.json"
	takeRest   = "mdadm /dev/md_system --remove /dev/dm-2"
	markRest   = "writemostly | tee /sys/block/md_system/md/dev-dm-2/state"
	waits      = "replace waits for the %s of /persist/large, which can take hours"
	goesBack   = "md_fast starts from the disks left: integrity-fast-1 was last written " +
		"Sun Dec 20 08:02:11 2026%s. What was written after, if anything, is only on a disk that " +
		"it does not start from, and lost if that one is dead"
)

func TestReplaceGivesTheDiskThePlaceOfTheDeadOne(t *testing.T) {
	t.Parallel()

	newCopies := slices.Concat(
		unchecked("md_fast"), []string{addFast}, unchecked("md_system"), []string{addSystem},
	)
	mirrors := append([]string{
		readable, signatures, tryFast, trySystem, dropFast, shutFast, dropSystem, shutRoot,
		nameE, stopE, partitions, settled, "make e",
	}, newCopies...)
	checks := []string{readable, signatures, trySystem, askKey, keyOpens, reach, tryFast}
	formats := append([]string{
		nameE, stopE, partitions, settled, "make e", addKey, addSystem,
	}, begins()[1:]...)
	copies := []string{copyLarge, emptied, mirrored, leave, reread}
	running := slices.Concat(checks, []string{moveLarge, dropRest, shutRest}, formats, copies)
	released := mirror(nil)
	released.gone = append(released.gone, system+"dev-dm-0/")
	delete(released.changed, system+"dev-dm-0/state")
	first, fifth, wider := foremost()
	gives(t, map[string]*gift{
		"a copy of the system and of the fast data": {mirrors, *mirror(nil)},
		"a copy of both, after md let the dead disk go": {
			slices.DeleteFunc(slices.Clone(mirrors), func(line string) bool {
				return line == dropSystem
			}), *released,
		},
		"a copy that a declared spare took, which is a spare again": {
			append(slices.Clone(mirrors), swapSpare, takeRest, enterRest, markRest),
			*spared(),
		},
		"the fast data that a reboot left closed": {
			slices.Concat([]string{
				readable, signatures, tryFast, trySystem, askFast, fmt.Sprintf(goesBack, ""),
				runFast, tryFast, nameE, stopE, partitions, settled, "make e",
			}, newCopies, []string{startFast, bootAgain}), *closed("1024000"),
		},
		"a disk of a btrfs, and a spare": {append(running, dropOld), *volume(nil)},
		"a btrfs that a reboot left unmounted": {
			slices.Concat(
				checks,
				formats,
				[]string{listed, advanced},
				copies,
				[]string{startLarge, bootAgain},
			),
			*unmounted(),
		},
		"the btrfs that a replace cut halfway did not copy": {
			begins(copyLarge, emptied, mirrored, leave, reread, dropOld),
			*volume(entered(nil)),
		},
		"a btrfs whose first disk is the new one, with a wider metadata": {
			begins(fifth, emptied, wider, leave, reread, dropOld), *first,
		},
		"nothing but the copies to spread, once the disk holds them": {
			[]string{reach, emptied, mirrored, leave, reread},
			*volume(entered(map[string]string{newLarge: "", "sys/class/block/dm-7/dm/name": ""})),
		},
	})
}

func TestReplaceGoesOnForAVersionThatTheDeadDiskAloneHeld(t *testing.T) {
	t.Parallel()

	whole, _, steps := attempt(t, mirror(nil))

	code, text, seen := attempt(t, mirror(map[string]string{leftWord: isLeft}))
	if whole != 0 || code != 0 || !slices.Equal(seen, steps) {
		t.Errorf("run() = %d, %q after %q, want %q", code, text, seen, steps)
	}
}

func TestReplaceStrikesWhatWasWrittenDownInThePlaceOfTheDeadDisk(t *testing.T) {
	t.Parallel()

	dead := strings.Replace(parted, "/b", "/a", 1)
	code, text, seen := attempt(t, mirror(map[string]string{
		ranFile: wroteA + wroteB, apartFile: dead + strings.Replace(parted, "/b", "/e", 1),
	}))
	wrote := slices.DeleteFunc(slices.Clone(seen), func(line string) bool {
		return !strings.Contains(line, "/"+ranFile) && !strings.Contains(line, "/"+apartFile)
	})
	want := slices.Concat(strikes(wroteB), putDown(dead))
	if code != 0 || !slices.Equal(wrote, want) || seen[slices.Index(seen, addSystem)+1] != want[0] {
		t.Errorf("run() = %d, %q after %q, want %q once it entered", code, text, seen, want)
	}
}

func TestReplaceOfAFullDiskEmptiesNoOtherChunk(t *testing.T) {
	t.Parallel()

	files := entered(map[string]string{
		"sys/class/block/dm-7/dm/name": "", btrfs + "devinfo/2/writeable": "0",
	})
	copies := begins(listed, advanced, copyLarge)
	halted, undated := volume(files), volume(files)
	halted.prints = map[string]string{emptied: ""}
	joins(t, halted, 70, "monad-disks: /run/monad-disks/large: the balance was stopped "+
		"before its end: run monad-disks again\n"+warning, begins(leave))
	undated.fails, undated.how = dropDate, syscall.ENOSPC
	joins(t, undated, 70, "monad-disks: no space left on device\n"+warning,
		[]string{reach, stopScrub, dropDate, leave})
	scrubbing := volume(files)
	scrubbing.fails, scrubbing.how = copyLarge, syscall.EINPROGRESS
	joins(t, scrubbing, 70, "monad-disks: operation now in progress: run btrfs scrub cancel "+
		"/persist/large, then run the replace again\n"+warning, append(slices.Clone(copies), leave))

	for place, line := range copies {
		if place < slices.Index(copies, emptied) || line == listed {
			continue
		}
		full, broken := volume(files), volume(files)
		full.fails, full.how, broken.fails = line, syscall.ENOSPC, line
		joins(t, full, 70, "monad-disks: no space left on device: the btrfs has no room for the "+
			"copy: "+makeRoom+"\n"+warning, copies[:place+1])
		joins(t, broken, 70, "monad-disks: a step failed\n"+warning,
			append(slices.Clone(copies[:place+1]), leave))
	}
}

func TestReplaceMovesTheSystemChunkOnlyWhenItComesLast(t *testing.T) {
	t.Parallel()

	const other = "    1       1     System/RAID1     22020096    8388608    30408704       1    " +
		"22020096   0.20\n"
	for name, test := range map[string]struct {
		table string
		held  string
		want  []string
	}{
		"after the data": {
			chunks("Metadata", "Data", "Data", "System"), "0", []string{listed, advanced},
		},
		"after some data": {
			chunks("Data", "System", "Data"), "0", []string{listed, advanced},
		},
		"after the data of the dead disk, and first on the other": {
			other + chunks("Data", "System"), "0", []string{listed, advanced},
		},
		"before the data": {chunks("System", "Metadata", "Data"), "0", []string{listed}},
		"before the data, and after": {
			chunks("System", "Data", "System"), "0", []string{listed},
		},
		"moved already":  {other + chunks("Metadata", "Data"), "0", []string{listed}},
		"with no data":   {chunks("Metadata", "System"), "0", []string{listed}},
		"on two writers": {chunks("Metadata", "Data", "System"), "1", nil},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			moved := volume(entered(map[string]string{
				"sys/class/block/dm-7/dm/name": "", btrfs + "devinfo/2/writeable": test.held,
			}))
			moved.prints = map[string]string{listed: test.table}
			joins(t, moved, 0, "/disk/e"+renewed, slices.Concat(begins(),
				test.want, []string{copyLarge, emptied, mirrored, leave, reread}))
		})
	}
}

func TestReplaceMountsAgainForTheSecondCopy(t *testing.T) {
	t.Parallel()

	first := begins(copyLarge, emptied, mirrored, leave, anew)
	short := volume(entered(nil))
	short.fails, short.times, short.how = mirrored, 1, syscall.ENOSPC
	joins(t, short, 0, "/disk/e"+renewed,
		slices.Concat(first, []string{emptied, mirrored, leave, reread, dropOld}))

	packed := volume(entered(map[string]string{newLarge: "", "sys/class/block/dm-7/dm/name": ""}))
	packed.fails, packed.times, packed.how = emptied, 1, syscall.ENOSPC
	joins(t, packed, 0, "/disk/e"+renewed,
		[]string{reach, emptied, leave, anew, emptied, mirrored, leave, reread})

	for _, test := range []struct {
		breaks, cut, text string
		want              []string
	}{
		{leave, "", "a step failed\na step failed", append(slices.Clone(first[:10]), leave)},
		{anew, "", "a step failed", first},
		{"", anew, "context canceled", first},
		{mirrored, "", "a step failed", slices.Concat(first, []string{emptied, mirrored, leave})},
	} {
		stuck := volume(entered(map[string]string{single: "1"}))
		stuck.fails, stuck.times, stuck.how = mirrored, 1, syscall.ENOSPC
		stuck.breaks, stuck.cut = test.breaks, test.cut
		joins(t, stuck, 70, "monad-disks: "+test.text+": "+oneCopy+restart+again,
			append(slices.Clone(test.want), reread, dropOld))
	}
}

func TestReplaceSaysWhatKeepsOneCopy(t *testing.T) {
	t.Parallel()

	refused := volume(entered(map[string]string{single: "1"}))
	refused.fails, refused.how = mirrored, syscall.ENOSPC
	joins(t, refused, 70, noRoom+oneCopy+restart+"; refused again, "+makeCopy+again, []string{
		reach, stopScrub, dropDate, saveDate, syncDate, emptied, copyLarge, emptied, mirrored,
		leave, anew, emptied, mirrored, leave, reread, dropOld,
	})
	refused.breaks = mountE
	if _, text, _ := attempt(t, refused); !strings.Contains(text, toFinish+"no space left") {
		t.Errorf("run() = %q, want both what does not mount and what has one copy", text)
	}

	packed := volume(entered(map[string]string{
		single: "1", newLarge: "", "sys/class/block/dm-7/dm/name": "",
	}))
	packed.fails, packed.how = emptied, syscall.ENOSPC
	joins(t, packed, 70, noRoom+oneCopy+restart+"; refused again, "+makeCopy+again,
		[]string{reach, emptied, leave, anew, emptied, leave, reread})

	shut := unmounted()
	shut.fails, shut.how = mirrored, syscall.ENOSPC
	shut.effects[leave][btrfs+"devices"] = erased
	shut.effects[anew] = map[string]string{
		"proc/self/mountinfo": mounted("/", "/persist/fast", "/run/monad-disks/large"),
		newLarge:              "",
	}
	_, text, seen := attempt(t, shut)
	if !strings.HasPrefix(text, noRoom+oneCopy+makeCopy) ||
		!slices.Equal(seen[len(seen)-6:], []string{
			leave, reread, startLarge, bootAgain, reload, mountE,
		}) {
		t.Errorf("run() = %q after %q, want the data in use at the end", text, seen)
	}
	shut.breaks = anew
	_, text, seen = attempt(t, shut)
	if !strings.HasPrefix(text, "monad-disks: a step failed: "+oneCopy+restart+"\n") ||
		!slices.Equal(seen[len(seen)-6:], []string{
			anew, reread, startLarge, bootAgain, reload, mountE,
		}) {
		t.Errorf("run() = %q after %q, want the data in use after no new mount", text, seen)
	}

	blind := unmounted()
	blind.fails, blind.how = mirrored, syscall.ENOSPC
	blind.effects[leave]["sys/class/block/dm-12/dm/name"] = folder
	code, text, _ := attempt(t, blind)
	if code != 70 || !strings.HasPrefix(text, "monad-disks: read the kernel: ") ||
		!strings.Contains(text, makeCopy) {
		t.Errorf("run() = %d, %q, want the later error and the one copy", code, text)
	}
}

func TestReplaceWaitsForWhatTheKernelCopies(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		resumed := volume(entered(map[string]string{
			btrfs + "exclusive_operation": "device replace", newLarge: "",
			"sys/class/block/dm-7/dm/name": "",
		}))
		resumed.late, resumed.later = time.Minute, map[string]string{
			btrfs + "exclusive_operation": "none",
		}
		joins(t, resumed, 0, "/disk/e"+renewed, []string{
			reach, fmt.Sprintf(waits, "device replace"), emptied, mirrored, leave, reread,
		})

		rebuilt := mirror(nil)
		rebuilt.effects[addSystem] = map[string]string{
			newSystem + "state": "spare", newSystem + "slot": "0",
			system + "sync_action": "recover",
		}
		rebuilt.late, rebuilt.later = time.Hour, map[string]string{
			newSystem + "state": "in_sync", system + "sync_action": "idle",
			system + "degraded": "0",
		}
		for _, state := range []string{"spare", "in_sync"} {
			rebuilt.effects[addSystem][newSystem+"state"] = state
			begun := time.Now()
			code, text, _ := attempt(t, rebuilt)
			if took := time.Since(begun); code != 0 || took < time.Hour {
				t.Errorf("run() = %d, %q after %v, want the end of the copies", code, text, took)
			}
		}
	})
}

func TestReplaceWaitsForABalanceThatAPowerCutLeftHalfway(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		moving := unmounted()
		moving.effects[reach][btrfs+"exclusive_operation"] = "balance"
		moving.late, moving.later = time.Hour, map[string]string{
			btrfs + "exclusive_operation": "none",
		}
		begun := time.Now()
		code, text, _ := attempt(t, moving)
		if took := time.Since(begun); code != 0 || took < time.Hour {
			t.Errorf("run() = %d, %q after %v, want the end of the balance", code, text, took)
		}

		moving.leaves = time.Minute
		_, text, seen := attempt(t, moving)
		if text != "monad-disks: context deadline exceeded\n"+warning ||
			slices.Contains(seen, emptied) {
			t.Errorf("run() = %q after %q, want no step before the end", text, seen)
		}

		placed := volume(entered(map[string]string{
			btrfs + "exclusive_operation": "balance", newLarge: "",
			"sys/class/block/dm-7/dm/name": "",
		}))
		placed.late, placed.later = time.Hour, moving.later
		joins(t, placed, 0, "/disk/e"+renewed,
			[]string{reach, fmt.Sprintf(waits, "balance"), emptied, mirrored, leave, reread})
	})
}

func TestReplaceSaysWhatMdDoesNotCopy(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		for _, placed := range []string{"0", "none"} {
			alone := mirror(nil)
			alone.effects[addSystem] = map[string]string{
				newSystem + "state": "spare", newSystem + "slot": placed,
				system + "sync_action": "idle", system + "degraded": "0",
			}
			want := "monad-disks: the new disk is not a copy yet: /dev/md_system\n" + warning
			begun := time.Now()
			code, text, _ := attempt(t, alone)
			if took := time.Since(begun); code != 70 || text != want || took > time.Minute {
				t.Errorf("run() = %d, %q after %v, want 70, %q in a minute", code, text, took, want)
			}
		}
	})
}

func TestReplaceStopsWhileItWaits(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		copying := volume(entered(map[string]string{
			btrfs + "exclusive_operation": "device replace", newLarge: "",
		}))
		copying.leaves = time.Minute
		joins(t, copying, 70, "monad-disks: context deadline exceeded\n"+warning,
			[]string{reach, fmt.Sprintf(waits, "device replace"), leave})

		taken := spared()
		taken.leaves = time.Minute
		taken.effects[addSystem][system+"sync_action"] = "recover"
		code, text, seen := attempt(t, taken)
		if code != 70 || text != "monad-disks: context deadline exceeded\n"+warning ||
			seen[len(seen)-1] != addSystem {
			t.Errorf("run() = %d, %q after %q, want no step once stopped", code, text, seen)
		}
	})
}

func TestReplaceGivesBackThePlaceThatASpareTook(t *testing.T) {
	t.Parallel()

	taken := spared()
	maps.Copy(taken.changed, opened(map[string]string{
		"sys/class/block/dm-0/dm/name": "", "sys/class/block/dm-4/dm/name": "",
		"sys/class/block/dm-8/dm/name": "integrity-system-0",
		"sys/class/block/dm-9/dm/name": "integrity-fast-0",
		newFast + "state":              "in_sync", newFast + "slot": "0", fast + "degraded": "0",
		newSystem + "state": "spare", newSystem + "slot": "none",
	}))
	joins(t, taken, 0, "/disk/e"+renewed, slices.Concat(unchecked("md_system"), []string{
		strings.Replace(takeRest, "dm-2", "dm-8", 1), addSystem, swapSpare,
		takeRest, enterRest, markRest,
	}))
}

func TestReplaceGoesOnWhileASpareGivesItsPlaceBack(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		cut := spared()
		maps.Copy(cut.changed, opened(map[string]string{
			"sys/class/block/dm-0/dm/name": "", "sys/class/block/dm-4/dm/name": "",
			"sys/class/block/dm-8/dm/name": "integrity-system-0",
			"sys/class/block/dm-9/dm/name": "integrity-fast-0",
			newFast + "state":              "in_sync", newFast + "slot": "0",
			fast + "degraded":   "0",
			newSystem + "state": "spare,replacement", newSystem + "slot": "0",
			system + "sync_action": "recover", system + "dev-dm-3/state": "faulty",
		}))
		third := strings.Replace(enterRest, "dm-2", "dm-3", 1)
		cut.effects[third] = map[string]string{system + "dev-dm-3/state": "spare"}
		cut.late, cut.later = time.Hour, map[string]string{
			newSystem + "state": "in_sync", system + "sync_action": "idle",
			system + "dev-dm-2/state": "faulty", system + "dev-dm-2/slot": "none",
		}
		joins(t, cut, 0, "/disk/e"+renewed, []string{
			takeRest, enterRest, markRest,
			strings.Replace(takeRest, "dm-2", "dm-3", 1), third,
		})

		whole := spared()
		whole.late, whole.later = cut.late, cut.later
		whole.effects[swapSpare] = map[string]string{
			newSystem + "state": "spare,replacement", newSystem + "slot": "0",
			system + "sync_action": "recover",
		}
		_, text, seen := attempt(t, whole)
		if text != "/disk/e"+renewed || !slices.Equal(
			seen[len(seen)-6:], []string{swapSpare, takeRest, enterRest, markRest, reload, mountE},
		) {
			t.Errorf("run() = %q after %q, want the spare back at the end", text, seen)
		}

		long := volume(map[string]string{system + "dev-dm-3/state": "faulty"})
		long.layout = strings.Replace(long.layout, `}], "systemSize"`,
			`}, {"device": "/disk/d"}], "systemSize"`, 1)
		long.fails = third
		code, text, seen := attempt(t, long)
		back := slices.Index(seen, third)
		if code != 70 || back < 0 || slices.Index(seen, copyLarge) < back {
			t.Errorf("run() = %d, %q after %q, want the long copy last, and made", code, text, seen)
		}

		lost, slaves := volume(entered(map[string]string{
			btrfs + "exclusive_operation": "device replace", newLarge: "",
		})), "sys/class/block/dm-3/slaves"
		lost.layout, lost.gone, lost.leaves = long.layout, append(lost.gone, slaves+"/"), time.Hour
		lost.effects[reach][slaves] = "a file"
		joins(t, lost, 70, "monad-disks: read the kernel: lstat "+slaves+
			"/sdd2: not a directory\n"+warning,
			[]string{reach, leave})
	})
}

func TestReplaceSaysWhatIsNotWhole(t *testing.T) {
	t.Parallel()

	shut, bad := mirror(map[string]string{"sys/class/block/dm-2/dm/name": ""}), mirror(nil)
	bad.effects[addSystem][newSystem+"bad_blocks"] = "8 16"
	apart := mirror(nil)
	apart.gone = append(apart.gone, system+"dev-dm-2/")
	delete(apart.changed, system+"dev-dm-2/state")
	beside := volume(map[string]string{
		system + "dev-dm-0/slot": "none", system + "dev-dm-3/state": "in_sync",
		system + "dev-dm-3/slot": "0",
	})
	for fault, test := range map[string]struct {
		trial *trial
		last  string
	}{
		"/disk/c: integrity-system-2" + reopens:                           {shut, addSystem},
		"/disk/c: integrity-system-2" + strings.TrimSuffix(strayed, "\n"): {apart, addSystem},
		"/disk/e: integrity-system-0 has unreadable blocks":               {bad, addSystem},
		"/disk/a: integrity-system-0 is a spare, not a copy\n  /disk/d: the spare " +
			"integrity-system-3 is in use": {beside, dropOld},
	} {
		code, text, seen := attempt(t, test.trial)
		want := "/disk/e" + replaced + "fast: whole\nlarge: whole\nsystem: not whole\n  " +
			fault + "\n" + unread + warning
		if code != 1 || text != want ||
			!slices.Equal(seen[len(seen)-3:], []string{test.last, reload, mountE}) ||
			slices.ContainsFunc(seen, func(line string) bool {
				return strings.Contains(line, "--with")
			}) {
			t.Errorf("run() = %d, %q after %q, want 1, %q", code, text, seen, want)
		}
	}
}

func TestReplaceLeavesNoMountWhenItIsStopped(t *testing.T) {
	t.Parallel()

	stopped := volume(entered(nil))
	stopped.cut = copyLarge
	joins(t, stopped, 70, "monad-disks: context canceled\n"+warning, begins(copyLarge, leave))
}

func TestReplaceStopsOnWhatItCannotRead(t *testing.T) {
	t.Parallel()

	busy, blind, late := unmounted(), volume(entered(nil)), mirror(nil)
	busy.gone = append(busy.gone, btrfs+"exclusive_operation")
	busy.effects[reach][btrfs+"exclusive_operation"] = folder
	busy.effects[reach][newLarge] = ""
	maps.Copy(busy.changed, map[string]string{
		"sys/class/block/dm-8/dm/name":     "integrity-system-2",
		"sys/class/block/dm-9/dm/name":     "large-2",
		"sys/class/block/dm-8/slaves/sde2": "", "sys/class/block/dm-9/slaves/sde3": "",
		newSystem + "state": "spare", newSystem + "slot": "none",
	})
	blind.effects[leave]["sys/class/block/dm-12/dm/name"] = folder
	dark := volume(entered(map[string]string{btrfs + "devinfo/2/writeable": folder}))
	torn := volume(map[string]string{results + "large.json": folder})
	torn.breaks = emptied
	late.effects[addSystem] = map[string]string{newSystem + "slot": folder}
	refuses(t, volume(map[string]string{"sys/class/block/dm-6/size": ""}), 70,
		`read the kernel: strconv.Atoi: parsing "": invalid syntax`+"\n")
	for unread, test := range map[string]struct {
		trial *trial
		last  string
	}{
		btrfs + "exclusive_operation":   {busy, leave},
		"sys/class/block/dm-12/dm/name": {blind, leave},
		btrfs + "devinfo/2/writeable":   {dark, leave},
		newSystem + "slot":              {late, addSystem},
		results + "large.json":          {torn, leave},
	} {
		code, text, seen := attempt(t, test.trial)
		want := "monad-disks: read the kernel: read " + unread + ": is a directory\n" + warning
		if code != 70 || text != want || seen[len(seen)-1] != test.last ||
			slices.Contains(seen, mirrored) != (test.trial == blind) {
			t.Errorf("run() = %d, %q after %q, want %q", code, text, seen, want)
		}
	}
}

func TestReplaceRefusesADisk(t *testing.T) {
	t.Parallel()

	answers(t, "replace /disk/a /disk/e", nil, 77,
		"monad-disks: replace needs root: run it through sudo\n")
	answers(t, "replace /disk/e", nil, 64, usage)
	present, again, small := mirror(nil), mirror(nil), volume(nil)
	present.gone, again.old = nil, "/disk/b"
	small.prints = map[string]string{tryFast: "Partition size: 255999 sectors (1000.0 MiB)\n"}
	short := mirror(map[string]string{fast + "component_size": "1024001"})
	undeclared, unnamed := mirror(nil), volume(map[string]string{
		"sys/class/block/dm-6/dm/name": "large-1",
	})
	undeclared.layout, undeclared.old = declared, "/disk/b"
	wordless, nameless, lettered := mirror(nil), mirror(nil), mirror(nil)
	wordless.old, lettered.old, nameless.asked = "a-disk", "/dev/sda", "replace /disk/a /dev/sde"
	unnamed.gone = append(unnamed.gone, "sys/class/block/dm-7")
	unsized := volume(nil)
	unsized.gone = append(unsized.gone, btrfs+"devinfo/2")
	unsized.changed[btrfs+"devinfo/4/missing"] = "1"
	for want, test := range map[string]*trial{
		"/disk/e is not a disk of this server: declare it, and deploy\n":        undeclared,
		"/dev/sde is not a disk of this server: declare it, and deploy\n":       nameless,
		"/disk/b is still declared: declare /disk/e in its place, and deploy\n": again,
		"a-disk is no name of a disk: give the one that /disk/e takes the place of as the host " +
			"file named it, /disk/NAME\n": wordless,
		"/dev/sda is no name of a disk: give the one that /disk/e takes the place of as the host " +
			"file named it, /disk/NAME\n": lettered,
		"/disk/a is still in this server: replace takes the place of a disk that is dead and " +
			"taken out\n": present,
		"/disk/e is too small: /disk/e-part3 would hold 983 MiB, and the disk it replaces held " +
			"984 MiB\n": small,
		"/disk/e is too small: /disk/e-part3 would hold 1000 MiB, and the smallest of md_fast " +
			"holds 1000 MiB\n": short,
	} {
		refuses(t, test, 65, want)
	}
	refuses(t, unnamed, 70,
		"the kernel does not name each device of the btrfs: /persist/large, dm-7\n")
	refuses(t, unsized, 70,
		"the kernel does not name each device of the btrfs: /persist/large, device 4\n")
}

func TestReplaceStartsTheFastDataOnlyFromDisksThatRanTogether(t *testing.T) {
	t.Parallel()

	const out = " stays out: nothing shows that it ran to the end with the disks used, and it " +
		"may hold files that they lack"
	runThird, runBoth := strings.Replace(runFast, "5", "10", 1), runFast+" /dev/dm-10"
	newer := side{places: []uint16{idle, idle, 1}, counter: 43, moment: 42, number: 2, identity: 57}
	for name, test := range map[string]struct {
		first, second, says string
		want                []string
	}{
		"both, that one update wrote": {
			first: ofLeg(1, "7", idle, 0, 1), second: ofLeg(2, "9", idle, 0, 1),
			want: []string{runBoth},
		},
		"the first of two halves that count alike": {
			first: ofLeg(1, "7", idle, 0, 1), second: ofLeg(2, "9", idle, idle, 1),
			want: []string{"integrity-fast-2" + out, runFast},
		},
		"the second, written more": {
			first: ofLeg(1, "7", idle, 0, 1), second: newer.bytes(),
			want: []string{"integrity-fast-1" + out, runThird},
		},
		"none, when none is a whole copy": {
			first: ofLeg(1, "7", 0, 1), second: ofLeg(0, "9", 1, 0),
			says: "which of integrity-fast-1 and integrity-fast-2 ran together: no disk named " +
				"holds a whole copy that no other disk went on from",
		},
		"none, when one does not read": {
			first: ofLeg(1, "7", idle, 0, 1), second: "torn",
			says: "integrity-fast-2 does not read: it stays out: its superblock is not that of a " +
				"mirror, or is broken",
		},
	} {
		three := withThird(closed("1024001"))
		three.prints[askThird] = strings.Replace(three.prints[askFast], "device 0", "device 1", 1)
		three.prints[raw+"5"+block], three.prints[raw+"10"+block] = test.first, test.second
		three.effects[runThird] = three.effects[runFast]
		three.effects[runBoth] = three.effects[runFast]
		_, text, seen := attempt(t, three)
		seen = slices.DeleteFunc(seen, func(line string) bool {
			return !strings.Contains(line, "--assemble") && !strings.HasSuffix(line, out)
		})
		if !slices.Equal(seen, test.want) || !strings.Contains(text, test.says) {
			t.Errorf("%s: run() = %q, %q, want %q, %q", name, text, seen, test.says, test.want)
		}
	}
}

func TestReplaceNamesADiskThatDoesNotReadBesideTwoThatRanTogether(t *testing.T) {
	t.Parallel()

	four, runBoth := withThird(closed("1024001")), runFast+" /dev/dm-10"
	four.layout = strings.Replace(four.layout, `"/disk/c-part4"}`, `"/disk/c-part4"},
		{"name": "integrity-fast-3", "disk": "/disk/d", "partition": "/disk/d-part4"}`, 1)
	maps.Copy(four.changed, map[string]string{
		"sys/class/block/dm-11/dm/name": "integrity-fast-3", "disk/d-part4": "->../dev/sdd4",
		"sys/class/block/dm-11/slaves/sdd4": "", "sys/class/block/sdd4/size": "4096000",
	})
	four.prints[askThird] = four.prints[askFast]
	four.prints[raw+"5"+block] = ofLeg(1, "7", idle, 0, 1)
	four.prints[raw+"10"+block] = ofLeg(2, "9", idle, 0, 1)
	four.effects[runBoth] = four.effects[runFast]
	four.fails = strings.Replace(askThird, "10", "11", 1)
	code, _, seen := attempt(t, four)
	if !slices.Contains(seen, "integrity-fast-3 does not read: a step failed") {
		t.Errorf("run() = %d, and does not name it: %q", code, seen)
	}
}

func TestReplaceMeasuresAnArrayOnceItRuns(t *testing.T) {
	t.Parallel()

	short := "monad-disks: /disk/e is too small: /disk/e-part3 would hold 1000 MiB, and the " +
		"smallest of md_fast holds 1000 MiB\n"
	pulled := closed("1024001")
	delete(pulled.changed, "sys/class/block/dm-4/dm/name")
	alone := []string{fmt.Sprintf(goesBack, ""), runFast, tryFast}
	for _, test := range []*trial{closed("1024001"), pulled} {
		joins(t, test, 65, short, slices.Concat(
			[]string{readable, signatures, tryFast, trySystem, askFast}, alone,
		))
	}

	three, runBoth := withThird(closed("1024001")), runFast+" /dev/dm-10"
	three.effects[runBoth] = three.effects[runFast]
	three.prints[askThird] = "   Device Role : Replacement device 1\n" +
		"   Update Time : Sat Dec 19 07:00:00 2026\n"
	three.prints[raw+"5"+block] = ofLeg(1, "7", idle, 0, 1)
	three.prints[raw+"10"+block] = ofLeg(2, "9", idle, 0, 1)
	asks := []string{readable, signatures, tryFast, trySystem, askFast, askThird}
	reads := slices.Concat(asks, []string{raw + "5" + block, raw + "10" + block})
	joins(t, three, 65, short, slices.Concat(reads, []string{fmt.Sprintf(goesBack,
		" and integrity-fast-2 was last written Sat Dec 19 07:00:00 2026"), runBoth, tryFast}))
	three.fails = askThird
	joins(t, three, 65, short, slices.Concat(asks, []string{
		fmt.Sprintf(goesBack, ""),
		"integrity-fast-2 does not read: a step failed", runFast, tryFast,
	}))
	three.prints[askThird], three.fails = superblock, ""
	joins(t, three, 65, short, slices.Concat(asks, alone))
	three.prints[askFast] = superblock
	joins(t, three, 70, "monad-disks: no open disk has a place in the array: md_fast\n", asks)
}

func TestReplaceRefusesASet(t *testing.T) {
	t.Parallel()

	still := map[string]string{
		"sys/class/block/dm-0/slaves/sdg2": "", "sys/class/block/sdg2/size": "1",
	}
	for want, test := range map[string]*trial{
		"integrity-system-0 is open on another disk, which still answers\n": mirror(still),
		"md_system misses no disk\n": mirror(map[string]string{
			system + "degraded": "0", "sys/class/block/dm-0/dm/name": "",
		}),
		"md_system is at work: repair\n": mirror(map[string]string{
			system + "sync_action": "repair", "sys/class/block/dm-1/dm/name": "",
		}),
		"md_system" + beingRead + "system\n": mirror(map[string]string{
			system + "sync_action": "check",
		}),
		"integrity-system-0 is faulty\n": mirror(opened(map[string]string{
			"sys/class/block/dm-0/dm/name": "", "sys/class/block/dm-4/dm/name": "",
			"sys/class/block/dm-8/dm/name": "integrity-system-0",
			"sys/class/block/dm-9/dm/name": "integrity-fast-0",
			newFast + "state":              "in_sync", newFast + "slot": "0",
			newSystem + "state": "faulty",
		})),
		"no other disk of /persist/large is open" + soon + "\n": volume(map[string]string{
			"sys/class/block/dm-6/dm/name": "",
		}),
		"/persist/large is at work: balance paused\n": volume(map[string]string{
			btrfs + "exclusive_operation": "balance paused",
		}),
		"/persist/large is at work: device replace\n": volume(map[string]string{
			btrfs + "exclusive_operation": "device replace",
		}),
		"/persist/large is at work: balance\n": volume(map[string]string{
			btrfs + "exclusive_operation": "balance",
		}),
	} {
		refuses(t, test, 65, "no disk can be replaced now:\n  "+want)
	}
	early := unmounted()
	early.layout = strings.Replace(early.layout, `"/disk/e-part3"}`, `"/disk/e-part3"},
		{"name": "large-3", "disk": "/disk/d", "partition": "/disk/d-part3"}`, 1)
	refuses(t, early, 65, "no disk can be replaced now:\n  large-3 is not open"+soon+"\n")
	stopped := mirror(map[string]string{"sys/class/block/dm-5/dm/name": ""})
	stopped.gone = append(stopped.gone, fast)
	refuses(t, stopped, 65, "no disk can be replaced now:\n  md_fast does not run, and none of "+
		"its disks is open"+soon+"\n")
	healthy := volume(map[string]string{
		"sys/class/block/dm-7/slaves/sdg3": "", "sys/class/block/sdg3/size": "1",
		"sys/class/block/dm-7/dm/name": "home",
	})
	refuses(t, healthy, 65, "/persist/large misses no disk\n")
	maps.Copy(healthy.changed, entered(map[string]string{"sys/class/block/dm-7/dm/name": "home"}))
	healthy.fails = leave
	refuses(t, healthy, 65, "/persist/large misses no disk\na step failed\n")
}

func TestReplaceRefusesALegLeftOut(t *testing.T) {
	t.Parallel()

	copied := volume(entered(map[string]string{newLarge: ""}))
	delete(copied.changed, newSystem+"state")
	delete(copied.changed, newSystem+"slot")
	copied.changed["dev/dm-8"] = leg(mark)
	refuses(t, copied, 65, "no disk can be replaced now:\n  "+
		strings.Replace(leftOut, "system-4", "system-2", 1))
	copied.fails = readSystem
	refuses(t, copied, 65, unreadLeg)
	copied.old = "/disk/b"
	refuses(t, copied, 65, "/disk/b is still declared: declare /disk/e in its place, and deploy\n")

	foreign := mirror(opened(map[string]string{
		"sys/class/block/dm-0/dm/name": "", "sys/class/block/dm-8/dm/name": "integrity-system-0",
		"sys/class/block/dm-4/dm/name": "", "sys/class/block/dm-9/dm/name": "integrity-fast-0",
		"dev/dm-8": leg(mark), system + "uuid": "of another server",
	}))
	refuses(t, foreign, 65, "/disk/e is not blank, it ran in another array than md_system: if "+
		"nothing on it counts, run sudo dmsetup remove --retry integrity-fast-0 "+
		"integrity-system-0 && sudo wipefs --all /disk/e, then try again\n")
}

func TestReplaceRefusesABtrfsThatMissesTwoDisks(t *testing.T) {
	t.Parallel()

	third := volume(map[string]string{
		btrfs + "devices/dm-20": "", btrfs + "devinfo/3/missing": "0",
		"sys/class/block/dm-20/dm/name": "large-3", "sys/class/block/dm-20/slaves/sdf3": "",
		"sys/class/block/dm-20/size": "2015232", "sys/class/block/sdf3/size": "2048000",
		"disk/f": "->../dev/sdf", "disk/f-part3": "->../dev/sdf3",
	})
	third.layout = strings.Replace(third.layout, `"/disk/e-part3"}`, `"/disk/e-part3"},
		{"name": "large-3", "disk": "/disk/f", "partition": "/disk/f-part3"}`, 1)
	third.gone = append(third.gone, "disk/b", "sys/class/block/sdb")
	through := strings.Replace(reach, "large-1", "large-3", 1)
	third.effects[through] = third.effects[reach]
	joins(t, third, 65, "monad-disks: /persist/large misses more than one disk: put back each one "+
		"that still works, as replace needs every other disk\n",
		[]string{readable, signatures, trySystem, askKey, keyOpens, through, tryFast, leave})
}

func chunks(kinds ...string) string {
	const (
		header = "Devid PNumber      Type/profile      PStart     Length        PEnd LNumber" +
			"      LStart Usage%\n----- ------- ----------------- ----------- ---------- " +
			"----------- ------- ----------- ------\n"
		line = "    2 %7d %10s/RAID1  %11d 1073741824 %11d %7d %11d   0.00\n"
	)
	lines := append(make([]string, 0, len(kinds)+1), header)
	for place, kind := range kinds {
		at := (place + 1) << 30
		lines = append(lines, fmt.Sprintf(line, place+1, kind, at, at+1<<30, place+1, at))
	}

	return strings.Join(lines, "")
}

func closed(size string) *trial {
	test := mirror(map[string]string{
		"proc/self/mountinfo":          mounted("/", "/persist/large"),
		"sys/class/block/dm-0/dm/name": "", "sys/class/block/dm-4/dm/name": "",
	})
	test.gone = append(test.gone, fast)
	test.prints = map[string]string{askFast: strings.Replace(superblock, "spare", active, 1)}
	test.effects[startFast] = map[string]string{"proc/self/mountinfo": whole()}
	test.effects[runFast] = map[string]string{
		fast + "degraded": "1", fast + "raid_disks": "2", fast + "sync_action": "idle",
		fast + "component_size": size, fast + "dev-dm-5/slot": "1",
		fast + "dev-dm-5/state": "in_sync,write_mostly",
	}

	return test
}

func entered(more map[string]string) map[string]string {
	files := map[string]string{
		"sys/class/block/dm-2/dm/name":     "",
		"sys/class/block/dm-7/dm/name":     "large-2-old",
		"sys/class/block/dm-8/dm/name":     "integrity-system-2",
		"sys/class/block/dm-9/dm/name":     "large-2",
		"sys/class/block/dm-8/slaves/sde2": "", "sys/class/block/dm-9/slaves/sde3": "",
		"sys/class/block/sde2/size": "2048000", "sys/class/block/sde3/size": "2048000",
		newSystem + "state": "spare", newSystem + "slot": "none",
	}
	maps.Copy(files, more)

	return files
}

func foremost() (first *trial, fifth, wider string) {
	first = volume(entered(nil))
	first.layout = strings.NewReplacer(
		`{"name": "large-1", "disk": "/disk/b", "partition": "/disk/b-part3"},`, "",
		`"large-2", "disk": "/disk/e", "partition": "/disk/e-part3"}`,
		`"large-2", "disk": "/disk/e", "partition": "/disk/e-part3"},
			{"name": "large-1", "disk": "/disk/b", "partition": "/disk/b-part3"}`,
		`"metadata": "raid1"`, `"metadata": "raid1c3"`,
	).Replace(first.layout)
	wider = strings.Replace(mirrored, "-mconvert=raid1,", "-mconvert=raid1c3,", 1)
	first.prints = map[string]string{wider: relocated}
	first.gone = append(first.gone, btrfs+"devinfo/2", btrfs+"allocation/metadata/raid1",
		btrfs+"allocation/system/raid1")
	first.changed[btrfs+"devinfo/5/missing"] = "0"
	first.changed[btrfs+"devinfo/5/error_stats"] = clean
	first.changed[btrfs+"devinfo/5/writeable"] = "1"
	fifth = strings.Replace(copyLarge, "-r 2", "-r 5", 1)
	first.effects[fifth] = map[string]string{newLarge: ""}

	return first, fifth, wider
}

func begins(more ...string) []string {
	return append([]string{reach, stopScrub, dropDate, saveDate, syncDate, emptied}, more...)
}

func given(old, more string) string {
	return strings.NewReplacer(
		`{"systemSize"`, `{"disks": [{`+starting(1)+`}, {`+starting(4)+`,
			"table": "--new=2", "format": ["make e"]`+more+`}], "systemSize"`,
		"/disk/"+old, "/disk/e",
	).Replace(declared)
}

func mirror(more map[string]string) *trial {
	files := map[string]string{
		fast + "degraded": "1", fast + "dev-dm-4/state": "faulty",
		fast + "component_size": "1024000",
		system + "degraded":     "1", system + "dev-dm-0/state": "faulty",
		system + "component_size": "1024000", "sys/class/block/sdb4/size": "4096000",
	}
	maps.Copy(files, more)

	return &trial{
		old: "/disk/a", gone: []string{"disk/a", "sys/class/block/sda"}, changed: files,
		layout: strings.Replace(given("a", ""), `}], "systemSize"`,
			`}, {`+starting(2)+`, "writeMostly": true}, {`+starting(3)+`}], "systemSize"`, 1),
		effects: map[string]map[string]string{
			shutFast: {"sys/class/block/dm-4/dm/name": ""},
			shutRoot: {"sys/class/block/dm-0/dm/name": ""},
			"make e": opened(map[string]string{
				"sys/class/block/dm-8/dm/name": "integrity-system-0",
				"sys/class/block/dm-9/dm/name": "integrity-fast-0",
			}),
			addFast: {
				newFast + "state": "in_sync", newFast + "slot": "0", fast + "degraded": "0",
			},
			addSystem: {
				newSystem + "state": "in_sync", newSystem + "slot": "0", system + "degraded": "0",
			},
		},
	}
}

func spared() *trial {
	test := mirror(map[string]string{
		system + "degraded": "0", system + "dev-dm-0/state": "faulty",
		system + "dev-dm-2/state": "in_sync", system + "dev-dm-2/slot": "0",
	})
	test.effects[swapSpare] = map[string]string{
		newSystem + "state": "in_sync", newSystem + "slot": "0",
		system + "dev-dm-2/state": "faulty", system + "dev-dm-2/slot": "none",
	}
	test.effects[addSystem] = map[string]string{
		newSystem + "state": "spare", newSystem + "slot": "none",
	}
	test.effects[enterRest] = map[string]string{system + "dev-dm-2/state": "spare"}

	return test
}

func unmounted() *trial {
	test := volume(map[string]string{
		"proc/self/mountinfo": mounted("/", "/persist/fast"), "sys/fs/btrfs/features": folder,
		"sys/class/block/dm-2/dm/name": "", "sys/class/block/dm-7/dm/name": "",
	})
	test.gone = append(test.gone, btrfs+"devices/", "sys/class/block/dm-7")
	test.effects[startLarge] = map[string]string{"proc/self/mountinfo": whole()}
	maps.Copy(test.effects[reach], map[string]string{
		btrfs + "devinfo/2/missing": "1", btrfs + "devinfo/2/writeable": "0",
		btrfs + "exclusive_operation": "none",
	})
	test.effects[leave] = map[string]string{"proc/self/mountinfo": mounted("/", "/persist/fast")}

	return test
}

func volume(more map[string]string) *trial {
	files := map[string]string{
		"sys/class/block/dm-6/size": "2015232", "proc/self/mountinfo": whole(),
	}
	maps.Copy(files, more)

	return &trial{
		old: "/disk/c", gone: []string{"disk/c", "sys/class/block/sdc"}, changed: files,
		layout: given("c", `, "recovery": "cryptsetup luksAddKey /disk/e-part3 -"`),
		effects: map[string]map[string]string{
			reach: {
				"proc/self/mountinfo":  whole("/run/monad-disks/large"),
				btrfs + "devices/dm-6": "", btrfs + "devinfo/1/missing": "0",
			},
			moveLarge: {"sys/class/block/dm-7/dm/name": "large-2-old"},
			shutRest:  {"sys/class/block/dm-2/dm/name": ""},
			"make e": opened(map[string]string{
				"sys/class/block/dm-8/dm/name": "integrity-system-2",
				"sys/class/block/dm-9/dm/name": "large-2",
			}),
			addSystem: {newSystem + "state": "spare", newSystem + "slot": "none"},
			copyLarge: {newLarge: "", btrfs + "devinfo/2/missing": "0"},
			leave:     {"proc/self/mountinfo": whole()},
			anew:      {"proc/self/mountinfo": whole("/run/monad-disks/large")},
		},
	}
}

func whole(more ...any) string {
	return mounted(append([]any{"/", "/persist/fast", "/persist/large"}, more...)...) + starts
}

// withThird gives the fast data one more disk, open.
func withThird(test *trial) *trial {
	test.layout = strings.Replace(test.layout, `"/disk/b-part4"}`, `"/disk/b-part4"},
		{"name": "integrity-fast-2", "disk": "/disk/c", "partition": "/disk/c-part4"}`, 1)
	maps.Copy(test.changed, map[string]string{
		"sys/class/block/dm-10/dm/name": "integrity-fast-2", "disk/c-part4": "->../dev/sdc4",
		"sys/class/block/dm-10/slaves/sdc4": "", "sys/class/block/sdc4/size": "4096000",
	})

	return test
}
