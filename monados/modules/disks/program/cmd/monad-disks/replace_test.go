// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Names and fixtures are the specification.
package main

import (
	"maps"
	"slices"
	"strings"
	"syscall"
	"testing"
	"testing/synctest"
	"time"
)

const (
	copyLarge = "btrfs replace start -B -r 2 /dev/mapper/large-2 /run/monad-disks/large"
	dropFast  = "mdadm /dev/md_fast --fail /dev/mapper/integrity-fast-0 --remove " +
		"/dev/mapper/integrity-fast-0"
	dropOld    = "dmsetup remove --retry large-2-old"
	dropSystem = "mdadm /dev/md_system --fail /dev/mapper/integrity-system-0 --remove " +
		"/dev/mapper/integrity-system-0"
	emptied   = "btrfs balance start -dusage=0 -musage=0 /run/monad-disks/large"
	enterFast = "mdadm /dev/md_fast --add-spare /dev/mapper/integrity-fast-0"
	enterRest = "mdadm /dev/md_system --add-spare /dev/mapper/integrity-system-2"
	enterRoot = "mdadm /dev/md_system --add-spare /dev/mapper/integrity-system-0"
	dropRest  = "mdadm /dev/md_system --fail /dev/mapper/integrity-system-2 --remove " +
		"/dev/mapper/integrity-system-2"
	leave    = "umount /run/monad-disks/large"
	mirrored = "btrfs balance start -dconvert=raid1,soft,profiles=single " +
		"-mconvert=raid1,soft,profiles=single /run/monad-disks/large"
	moveLarge = "dmsetup rename large-2 large-2-old"
	reach     = "mount --mkdir=0700 --types btrfs --options degraded,subvolid=5,nosuid,nodev," +
		"noexec /dev/mapper/large-1 /run/monad-disks/large"
	renewed    = replaced + "fast: whole\nlarge: whole\nsystem: whole\n" + unread
	reread     = "udevadm trigger --settle /dev/mapper/large-2"
	shutFast   = "dmsetup remove --retry integrity-fast-0"
	shutRest   = "dmsetup remove --retry integrity-system-2"
	shutRoot   = "dmsetup remove --retry integrity-system-0"
	startFast  = "systemctl start /persist/fast"
	runFast    = "mdadm --run /dev/md_fast"
	startLarge = "systemctl start /persist/large"
	swapSpare  = "mdadm /dev/md_system --replace /dev/mapper/integrity-system-2 --with " +
		"/dev/mapper/integrity-system-0"
	takeRest = "mdadm /dev/md_system --remove /dev/mapper/integrity-system-2"
	markRest = "writemostly | tee /sys/block/md_system/md/dev-dm-2/state"
)

func TestReplaceGivesTheDiskThePlaceOfTheDeadOne(t *testing.T) {
	t.Parallel()

	mirrors := []string{
		signatures, tryFast, trySystem, dropFast, shutFast, dropSystem, shutRoot, partitions,
		"make e", enterFast, enterRoot,
	}
	checks := []string{signatures, trySystem, askKey, keyOpens, reach, tryFast}
	copies := []string{partitions, "make e", addKey, enterRest, copyLarge, mirrored, leave, reread}
	running := slices.Concat(checks, []string{moveLarge, dropRest, shutRest}, copies)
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
			[]string{
				signatures, tryFast, trySystem, runFast, tryFast, partitions, "make e",
				enterFast, enterRoot, startFast,
			}, *closed("1024000"),
		},
		"a disk of a btrfs, and a spare": {append(running, dropOld), *volume(nil)},
		"a btrfs that a reboot left unmounted": {
			slices.Concat(checks, copies, []string{startLarge}), *unmounted(),
		},
		"the btrfs that a replace cut halfway did not copy": {
			[]string{reach, copyLarge, mirrored, leave, reread, dropOld},
			*volume(entered(nil)),
		},
		"a btrfs whose first disk is the new one, with a wider metadata": {
			[]string{reach, fifth, wider, leave, reread, dropOld}, *first,
		},
		"nothing but the copies to spread, once the disk holds them": {
			[]string{reach, mirrored, leave, reread},
			*volume(entered(map[string]string{newLarge: "", "sys/class/block/dm-7/dm/name": ""})),
		},
	})
}

func TestReplaceOfAFullDiskEmptiesNoOtherChunk(t *testing.T) {
	t.Parallel()

	files := entered(map[string]string{"sys/class/block/dm-7/dm/name": ""})
	twice := []string{reach, copyLarge, emptied, copyLarge}
	refusedOnce := volume(files)
	refusedOnce.fails, refusedOnce.times, refusedOnce.how = copyLarge, 1, syscall.ENOSPC
	again := append(slices.Clone(twice), mirrored, leave, reread)
	joins(t, refusedOnce, 0, "/disk/e"+renewed, again)

	halted := volume(files)
	halted.fails, halted.times, halted.how = copyLarge, 1, syscall.ENOSPC
	halted.prints = map[string]string{emptied: ""}
	joins(t, halted, 70, "monad-disks: /run/monad-disks/large: the balance was stopped "+
		"before its end: run monad-disks again\n", append(slices.Clone(twice[:3]), leave))

	full := volume(files)
	full.fails, full.how = copyLarge, syscall.ENOSPC
	joins(t, full, 70, "monad-disks: no space left on device: the btrfs has no chunk to empty: "+
		"pack the data with btrfs balance start -dusage=90 /run/monad-disks/large, which stays "+
		"mounted for it, then run the replace again\n", twice)

	broken := volume(files)
	broken.fails = copyLarge
	joins(t, broken, 70, "monad-disks: a step failed\n", []string{reach, copyLarge, leave})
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
		joins(t, resumed, 0, "/disk/e"+renewed, []string{reach, mirrored, leave, reread})

		rebuilt := mirror(nil)
		rebuilt.effects[enterRoot] = map[string]string{
			newSystem + "state": "spare", newSystem + "slot": "0",
			system + "sync_action": "recover",
		}
		rebuilt.late, rebuilt.later = time.Hour, map[string]string{
			newSystem + "state": "in_sync", system + "sync_action": "idle",
			system + "degraded": "0",
		}
		for _, state := range []string{"spare", "in_sync"} {
			rebuilt.effects[enterRoot][newSystem+"state"] = state
			begun := time.Now()
			code, text, _ := attempt(t, rebuilt)
			if took := time.Since(begun); code != 0 || took < time.Hour {
				t.Errorf("run() = %d, %q after %v, want the end of the copies", code, text, took)
			}
		}
	})
}

func TestReplaceSaysWhatMdDoesNotCopy(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		for _, placed := range []string{"0", "none"} {
			alone := mirror(nil)
			alone.effects[enterRoot] = map[string]string{
				newSystem + "state": "spare", newSystem + "slot": placed,
				system + "sync_action": "idle", system + "degraded": "0",
			}
			want := "monad-disks: the new disk is not a copy yet: /dev/md_system\n"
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
		joins(t, copying, 70, "monad-disks: context deadline exceeded\n", []string{reach, leave})

		taken := spared()
		taken.leaves = time.Minute
		taken.effects[enterRoot][system+"sync_action"] = "recover"
		code, text, seen := attempt(t, taken)
		if code != 70 || text != "monad-disks: context deadline exceeded\n" ||
			seen[len(seen)-1] != enterRoot {
			t.Errorf("run() = %d, %q after %q, want no step once stopped", code, text, seen)
		}
	})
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
		third := strings.Replace(enterRest, "system-2", "system-3", 1)
		cut.effects[third] = map[string]string{system + "dev-dm-3/state": "spare"}
		cut.late, cut.later = time.Hour, map[string]string{
			newSystem + "state": "in_sync", system + "sync_action": "idle",
			system + "dev-dm-2/state": "faulty", system + "dev-dm-2/slot": "none",
		}
		joins(t, cut, 0, "/disk/e"+renewed, []string{
			takeRest, enterRest, markRest,
			strings.Replace(takeRest, "system-2", "system-3", 1), third,
		})

		whole := spared()
		whole.late, whole.later = cut.late, cut.later
		whole.effects[swapSpare] = map[string]string{
			newSystem + "state": "spare,replacement", newSystem + "slot": "0",
			system + "sync_action": "recover",
		}
		_, text, seen := attempt(t, whole)
		if text != "/disk/e"+renewed || !slices.Equal(
			seen[len(seen)-4:], []string{swapSpare, takeRest, enterRest, markRest},
		) {
			t.Errorf("run() = %q after %q, want the spare back at the end", text, seen)
		}
	})
}

func TestReplaceSaysWhatIsNotWhole(t *testing.T) {
	t.Parallel()

	shut, bad := mirror(map[string]string{"sys/class/block/dm-2/dm/name": ""}), mirror(nil)
	bad.effects[enterRoot][newSystem+"bad_blocks"] = "8 16"
	beside := volume(map[string]string{
		system + "dev-dm-0/slot": "none", system + "dev-dm-3/state": "in_sync",
		system + "dev-dm-3/slot": "0",
	})
	for fault, test := range map[string]struct {
		trial *trial
		last  string
	}{
		"/disk/c: integrity-system-2 is not open":                        {shut, enterRoot},
		"/disk/e: integrity-system-0 has blocks that it could not write": {bad, enterRoot},
		"/disk/a: integrity-system-0 is a spare, not a copy\n  /disk/d: the spare " +
			"integrity-system-3 is in use": {beside, dropOld},
	} {
		code, text, seen := attempt(t, test.trial)
		want := "/disk/e" + replaced + "fast: whole\nlarge: whole\nsystem: not whole\n  " +
			fault + "\n" + unread
		if code != 1 || text != want || seen[len(seen)-1] != test.last ||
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
	joins(t, stopped, 70, "monad-disks: context canceled\n", []string{reach, copyLarge, leave})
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
	late.effects[enterRoot] = map[string]string{newSystem + "slot": folder}
	refuses(t, volume(map[string]string{"sys/class/block/dm-6/size": ""}), 70,
		`read the kernel: strconv.Atoi: parsing "": invalid syntax`+"\n")
	for unread, test := range map[string]struct {
		trial *trial
		last  string
	}{
		btrfs + "exclusive_operation":   {busy, leave},
		"sys/class/block/dm-12/dm/name": {blind, leave},
		newSystem + "slot":              {late, enterRoot},
	} {
		code, text, seen := attempt(t, test.trial)
		want := "monad-disks: read the kernel: read " + unread + ": is a directory\n"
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
	undeclared.layout = declared
	unnamed.gone = append(unnamed.gone, "sys/class/block/dm-7")
	unsized := volume(nil)
	unsized.gone = append(unsized.gone, btrfs+"devinfo/2")
	unsized.changed[btrfs+"devinfo/4/missing"] = "1"
	for want, test := range map[string]*trial{
		"/disk/e is not a disk of this server: declare it, and deploy\n":        undeclared,
		"/disk/b is still declared: declare /disk/e in its place, and deploy\n": again,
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

func TestReplaceMeasuresAnArrayOnceItRuns(t *testing.T) {
	t.Parallel()

	joins(t, closed("1024001"), 65, "monad-disks: /disk/e is too small: /disk/e-part3 would hold "+
		"1000 MiB, and the smallest of md_fast holds 1000 MiB\n",
		[]string{signatures, tryFast, trySystem, runFast, tryFast})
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
		"md_system is at work: check\n": mirror(map[string]string{system + "sync_action": "check"}),
		"integrity-system-0 is faulty\n": mirror(opened(map[string]string{
			"sys/class/block/dm-0/dm/name": "", "sys/class/block/dm-4/dm/name": "",
			"sys/class/block/dm-8/dm/name": "integrity-system-0",
			"sys/class/block/dm-9/dm/name": "integrity-fast-0",
			newFast + "state":              "in_sync", newFast + "slot": "0",
			newSystem + "state": "faulty",
		})),
		"no other disk of /persist/large is open\n": volume(map[string]string{
			"sys/class/block/dm-6/dm/name": "",
		}),
		"/persist/large is at work: balance paused\n": volume(map[string]string{
			btrfs + "exclusive_operation": "balance paused",
		}),
		"/persist/large is at work: device replace\n": volume(map[string]string{
			btrfs + "exclusive_operation": "device replace",
		}),
	} {
		refuses(t, test, 65, "no disk can be replaced now:\n  "+want)
	}
	early := unmounted()
	early.layout = strings.Replace(early.layout, `"/disk/e-part3"}`, `"/disk/e-part3"},
		{"name": "large-3", "disk": "/disk/d", "partition": "/disk/d-part3"}`, 1)
	refuses(t, early, 65, "no disk can be replaced now:\n  large-3 is not open\n")
	stopped := mirror(nil)
	stopped.gone = append(stopped.gone, fast)
	refuses(t, stopped, 65, "no disk can be replaced now:\n  md_fast does not run, and none of "+
		"its disks is open\n")
	healthy := volume(map[string]string{
		"sys/class/block/dm-7/slaves/sdg3": "", "sys/class/block/sdg3/size": "1",
		"sys/class/block/dm-7/dm/name": "home",
	})
	refuses(t, healthy, 65, "/persist/large misses no disk\n")
	maps.Copy(healthy.changed, entered(map[string]string{"sys/class/block/dm-7/dm/name": "home"}))
	joins(t, healthy, 65, "monad-disks: /persist/large misses no disk\n", []string{reach, leave})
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
		[]string{signatures, trySystem, askKey, keyOpens, through, tryFast, leave})
}

func closed(size string) *trial {
	test := mirror(map[string]string{
		fast + "degraded": "", fast + "sync_action": "", fast + "component_size": "2048000",
		"proc/self/mountinfo":          mounted("/", "/persist/large"),
		"sys/class/block/dm-0/dm/name": "", "sys/class/block/dm-4/dm/name": "",
	})
	test.effects[startFast] = map[string]string{"proc/self/mountinfo": whole()}
	test.effects[runFast] = map[string]string{
		fast + "degraded": "1", fast + "sync_action": "idle", fast + "component_size": size,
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
	fifth = strings.Replace(copyLarge, "-r 2", "-r 5", 1)
	first.effects[fifth] = map[string]string{newLarge: ""}

	return first, fifth, wider
}

func given(old, more string) string {
	return strings.NewReplacer(
		`{"systemSize"`, `{"stick": "5d4b", "disks": [{"device": "/disk/e", "table": "--new=2",
			"format": ["make e"]`+more+`}, {"device": "/disk/b"}], "systemSize"`,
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
			`}, {"device": "/disk/c", "writeMostly": true},
				{"device": "/disk/d"}], "systemSize"`, 1),
		effects: map[string]map[string]string{
			shutFast: {"sys/class/block/dm-4/dm/name": ""},
			shutRoot: {"sys/class/block/dm-0/dm/name": ""},
			"make e": opened(map[string]string{
				"sys/class/block/dm-8/dm/name": "integrity-system-0",
				"sys/class/block/dm-9/dm/name": "integrity-fast-0",
			}),
			enterFast: {
				newFast + "state": "in_sync", newFast + "slot": "0", fast + "degraded": "0",
			},
			enterRoot: {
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
	test.effects[enterRoot] = map[string]string{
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
		btrfs + "devinfo/2/missing": "1", btrfs + "exclusive_operation": "none",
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
			enterRest: {newSystem + "state": "spare", newSystem + "slot": "none"},
			copyLarge: {newLarge: "", btrfs + "devinfo/2/missing": "0"},
			leave:     {"proc/self/mountinfo": whole()},
		},
	}
}

func whole(more ...any) string {
	return mounted(append([]any{"/", "/persist/fast", "/persist/large"}, more...)...)
}
