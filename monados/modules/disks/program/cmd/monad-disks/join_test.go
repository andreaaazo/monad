// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:funlen,goconst,godoclint,maintidx // Names and fixtures are the specification.
package main

import (
	"fmt"
	"maps"
	"os/exec"
	"path"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

const (
	closeLarge  = "dmsetup remove --retry large-4"
	closeSystem = "dmsetup remove --retry integrity-system-4"
	markFast    = "writemostly | tee /sys/block/md_fast/md/dev-dm-9/state"
	markSystem  = "writemostly | tee /sys/block/md_system/md/dev-dm-8/state"
	stopLarge   = stopE + " unlock-large-4.service"
	unready     = "monad-disks: no disk can join now:\n  "
)

func TestJoinGivesTheDiskToEachSet(t *testing.T) {
	t.Parallel()

	newFastCopy := []string{addFast, markFast, growFast}
	newSystemCopy := append(unchecked("md_system"), addSystem, markSystem, growSystem)
	mirrors := slices.Concat([]string{
		readable, signatures, tryFast, trySystem, nameE, stopE, partitions, settled, "make e",
	}, unchecked("md_fast"), newFastCopy, newSystemCopy)
	gives(t, map[string]*gift{
		"a copy of the system and of the fast data": {mirrors, trial{layout: copied()}},
		"a spare of the system": {
			[]string{
				readable, signatures, trySystem, nameE, stopE, partitions, settled, "make e",
				addSystem,
			},
			trial{layout: spare()},
		},
		"what a join cut before the sets left open": {
			append([]string{
				readFast, readSystem, closeFast, closeSystem,
				"dmsetup remove --retry temporary-cryptsetup-1",
			}, mirrors...),
			trial{layout: copied(), changed: opened(map[string]string{
				"sys/class/block/dm-10/dm/name": "temporary-cryptsetup-1",
				"sys/class/block/dm-11/dm/name": "temporary-cryptsetup-2",
				"sys/class/block/dm-12/dm/name": "home", "sys/class/block/dm-10/slaves/sde2": "",
				"sys/class/block/dm-11/slaves/sdz2": "", "sys/class/block/dm-12/slaves/sde2": "",
			})},
		},
		"the sets that a join cut halfway left out": {
			slices.Concat(
				[]string{readSystem}, unchecked("md_fast"), []string{takeFast}, newFastCopy,
				newSystemCopy,
			),
			trial{layout: copied(), changed: opened(map[string]string{
				newFast + "state": "spare,write_mostly", newFast + "slot": "none",
			})},
		},
		"a disk of a server whose version stays": {
			append([]string{asksTrial}, mirrors...),
			trial{layout: copied(), changed: map[string]string{boots: ""}},
		},
		"nothing, once each copy has its place": {
			nil, trial{layout: copied(), changed: opened(map[string]string{
				newFast + "state": "write_mostly", newFast + "slot": "2", fast + "degraded": "1",
				newSystem + "state": "in_sync,write_mostly", newSystem + "slot": "2",
				newSystem + "errors": "8",
			})},
		},
		"nothing, once the spare is there": {
			nil, trial{layout: spare(), changed: opened(map[string]string{
				newSystem + "state": "spare", newSystem + "slot": "none", system + "degraded": "1",
			})},
		},
	})
}

func TestJoinStrikesWhatWasWrittenDownOfTheDisk(t *testing.T) {
	t.Parallel()

	const (
		wroteE = "integrity-system-4 /disk/e 1797672601 41\n"
		wroteO = "integrity-system-40 /disk/e2 1797672601 41\n"
	)
	both := parted + strings.Replace(parted, "/b", "/e", 1)
	gives(t, map[string]*gift{
		"once it entered each array": {
			slices.Concat(
				[]string{
					readable, signatures, tryFast, trySystem, nameE, stopE, partitions, settled,
					"make e",
				},
				unchecked("md_fast"), []string{addFast, markFast}, strikes(wroteA+wroteE),
				[]string{growFast}, unchecked("md_system"), []string{addSystem, markSystem},
				strikes(wroteA), putDown(parted), []string{growSystem},
			),
			trial{
				layout: copied(),
				changed: map[string]string{
					ranFile:   wroteA + wroteE + "integrity-fast-4 /disk/e 1797672601 41\n",
					apartFile: both,
				},
				effects: map[string]map[string]string{
					strikes(wroteA + wroteE)[0]: {ranFile: wroteA + wroteE},
				},
			},
		},
		"and no other, when a join was cut just before": {
			slices.Concat(strikes(wroteA+wroteO), putDown(parted+partedO)),
			trial{layout: copied(), changed: opened(map[string]string{
				newFast + "state": "write_mostly", newFast + "slot": "2", fast + "degraded": "1",
				newSystem + "state": "in_sync,write_mostly", newSystem + "slot": "2",
				ranFile: wroteA + wroteE + wroteO, apartFile: both + partedO,
			})},
		},
	})
}

func TestJoinRefusesADisk(t *testing.T) {
	t.Parallel()

	for want, test := range map[string]trial{
		"/disk/e is not a disk of this server: declare it, and deploy\n": {layout: declared},
		"/disk/e is missing\n": {gone: []string{"disk/e"}},
		"/disk/e is the stick that unlocks this server\n": {changed: map[string]string{
			"dev/disk/by-partuuid/5d4b": "->../../sde1", "sys/class/block/sde/sde1": "",
		}},
		"/disk/e cannot be read, and nothing was written to it: a step failed\n": {
			fails: readable,
		},
		"/disk/e cannot be searched: a step failed\n": {fails: signatures},
		"/disk/e is not blank, it holds gpt, PMBR: if nothing on it counts, run sudo wipefs " +
			"--all /disk/e-part1 /disk/e-part2 /disk/e, then try again\n": {
			prints: map[string]string{signatures: strings.Repeat("gpt\n", 2) + "PMBR\n"},
			changed: map[string]string{
				"sys/class/block/sde/sde1/partition": "1",
				"sys/class/block/sde/sde2/partition": "2",
			},
		},
		"/disk/e is not blank, /boot/esp-4 is mounted from it: if nothing on it counts, run sudo " +
			"umount /boot/esp-4 && sudo wipefs --all /disk/e-part1 /disk/e, then try again\n": {
			changed: startsFromE("8:65"), busy: errStep,
		},
		"/disk/e is not blank, it holds vfat: if nothing on it counts, run sudo wipefs " +
			"--all /disk/e-part1 /disk/e, then try again\n": {
			prints: map[string]string{signatures: "vfat\n"}, changed: startsFromE("8:9"),
		},
		"/disk/e has no room for its partitions: a step failed\n": {fails: tryFast},
		"no passphrase was given: a step failed\n": {
			layout: spread(), fails: askKey,
		},
		"the passphrase does not open the system of this server: a step failed\n": {
			layout: spread(), fails: keyOpens,
		},
		"/disk/e is too small: /disk/e-part3 would hold 999 MiB, and the smallest of md_fast " +
			"holds 1000 MiB\n": {
			prints:  map[string]string{tryFast: "Partition size: 255999 sectors (1000.0 MiB)\n"},
			changed: map[string]string{"sys/class/block/sda3/size": "4096000"},
		},
		"/disk/e is too small: /disk/e-part2 would hold 999 MiB, and the smallest of md_system " +
			"holds 1000 MiB\n": {
			prints: map[string]string{trySystem: "Partition size: 2047999 sectors (1000.0 MiB)\n"},
			changed: map[string]string{
				"sys/class/block/sde/queue/logical_block_size": "512",
				"sys/class/block/sdb2/size":                    "4096000",
			},
			layout: spare(),
		},
	} {
		refuses(t, &test, 65, want)
	}
	joins(t, &trial{busy: errStep}, 65,
		"monad-disks: /disk/e is in use, see lsblk, or cannot be read: a step failed\n",
		[]string{readable})
}

func TestJoinNeedsRootAndAServer(t *testing.T) {
	t.Parallel()

	answers(t, "join /disk/e", nil, 77, "monad-disks: join needs root: run it through sudo\n")
	answers(t, "join", nil, 64, usage)
	answers(t, "join /disk/e /disk/f", nil, 64, usage)
	refuses(t, &trial{gone: []string{layout}}, 78,
		"read the layout: open "+layout+": no such file or directory\n")
}

func TestNoDiskEntersDuringATrial(t *testing.T) {
	t.Parallel()

	for exit, want := range map[int]string{
		65: "no disk can enter now: an update is not over: the server may start another version, " +
			"in the middle of the copy or after it. Type the command that monad-boot names " +
			"above, and this one again once nothing is left\n",
		64: "no disk can enter now: the version that started the server cannot say whether the " +
			"one that runs stays. Restart the server, then type this command again\n",
		70: "find whether the version that runs stays: exit status 70\n",
	} {
		//nolint:gosec // The exit is one of these three.
		left := exec.CommandContext(t.Context(), "sh", "-c", fmt.Sprint("exit ", exit)).Run()
		for _, old := range []string{"", "/disk/b"} {
			code, said, seen := attempt(t, &trial{
				fails: asksTrial, how: left, old: old, changed: map[string]string{boots: ""},
			})
			if code != max(exit, exitRefused) || said != prefix+want ||
				!slices.Equal(seen, []string{asksTrial}) {
				t.Errorf("run() = %d, %q after %q, want %d, %q", code, said, seen, exit, want)
			}
		}
	}
}

func TestOnlyADiskThatEntersAsksForATrial(t *testing.T) {
	t.Parallel()

	for words, want := range map[string]bool{
		"join /disk/e": true, "replace /disk/b /disk/e": true, "check-array md_fast": false,
		"record-scrub /persist/fast 0": false, "return-disks": false, "end-check md_fast": false,
	} {
		for name, files := range map[string]map[string]string{
			"a program": {boots: ""}, "what cannot be read": {path.Dir(path.Dir(boots)): ""},
		} {
			_, _, seen := attempt(t, &trial{asked: words, fails: asksTrial, changed: files})
			if slices.Contains(seen, asksTrial) != want {
				t.Errorf("%s, with %s: it ran %q", words, name, seen)
			}
		}
	}
}

func TestJoinRefusesASet(t *testing.T) {
	t.Parallel()

	for want, test := range map[string]trial{
		"no disk can join now:\n  md_fast" + beingRead + "fast\n  md_system" + beingRead +
			"system\n": {
			changed: opened(map[string]string{
				newFast + "state": "spare", newFast + "slot": "none", fast + "sync_action": "check",
				system + "sync_action": "check",
			}),
		},
		"no disk can join now:\n  integrity-system-4 is faulty\n": {
			layout: spare(), changed: opened(map[string]string{
				newSystem + "state": "faulty", newSystem + "slot": "none",
			}),
		},
		"no disk can join now:\n  md_fast misses 1 of its 2 disks\n  md_fast is at work: " +
			"repair (none)\n": {
			changed: map[string]string{fast + "degraded": "1", fast + "sync_action": "repair"},
		},
		"no disk can join now:\n  md_fast does not run\n": {gone: []string{fast}},
		"no disk can join now:\n  integrity-fast-4 is open on another disk: a new disk is " +
			"declared last, and one put back needs a reboot\n": {
			changed: opened(map[string]string{
				newFast + "state": "in_sync", newFast + "slot": "2",
				"disk/e-part3": "->../dev/sdg3",
			}),
		},
		"no disk can join now:\n  md_fast holds its 4 disks already\n": {
			changed: map[string]string{fast + "raid_disks": "4"},
		},
		"no disk can join now:\n  md_system misses 1 of its 2 disks\n": {
			layout: spare(), changed: map[string]string{system + "degraded": "1"},
		},
	} {
		refuses(t, &test, 65, want)
	}
}

func TestJoinRefusesABtrfs(t *testing.T) {
	t.Parallel()

	for want, test := range map[string]trial{
		"no disk can join now:\n  not mounted at /persist/large\n": {
			gone: []string{btrfs + "devices/"},
		},
		"no disk can join now:\n  /persist/large is read-only\n  its data has one copy of what a " +
			"missing disk did not get\n  device 2 is gone\n  /disk/b: the disk is missing\n": {
			gone: []string{"disk/b"}, changed: map[string]string{
				"proc/self/mountinfo": strings.Replace(
					mounted("/persist/large"), "rw,ssd", "ro,ssd", 1,
				),
				btrfs + "allocation/data/single": folder, btrfs + "devinfo/2/missing": "1",
			},
		},
		"no disk can join now:\n  /disk/c: large-2 had errors: as root, run systemctl start " +
			"--wait " + largeScrub + " && btrfs device stats --reset /persist/large\n": {
			changed: map[string]string{
				btrfs + "devinfo/2/error_stats": "read_errs 1",
			},
		},
		"no disk can join now:\n  large-4 is open on another disk: a new disk is declared last, " +
			"and one put back needs a reboot\n": {
			changed: unlocked(map[string]string{
				newLarge: "", "disk/e-part3": "->../dev/sdg3",
			}),
		},
		"no disk can join now:\n  large-4 is not open, and another set holds its disk\n": {
			changed: map[string]string{
				"sys/class/block/dm-8/dm/name":     "integrity-system-4",
				"sys/class/block/dm-8/slaves/sde2": "",
				newSystem + "state":                "spare", newSystem + "slot": "none",
			},
		},
	} {
		test.layout = spread()
		refuses(t, &test, 65, want)
	}
	for work, files := range map[string]map[string]string{
		"device replace": {}, "balance paused": unlocked(map[string]string{newLarge: ""}),
	} {
		maps.Copy(files, map[string]string{
			btrfs + "devices/dm-20": "", btrfs + "devices/dm-21": "",
			btrfs + "devinfo/2/missing": "1", btrfs + "exclusive_operation": work,
		})
		refuses(t, &trial{layout: spread(), changed: files}, 65, "no disk can join now:\n  "+
			"device 2 is gone\n  /persist/large is at work: "+work+"\n  /persist/large holds "+
			"its 4 disks already\n")
	}
}

func TestJoinRefusesALegLeftOut(t *testing.T) {
	t.Parallel()

	for left, inside := range map[*trial]string{
		{layout: spare(), changed: opened(nil)}:                                "",
		{layout: spread(), changed: unlocked(map[string]string{newLarge: ""})}: warning,
	} {
		left.changed["dev/dm-8"] = leg(mark)
		joins(t, left, 65, unready+leftOut, []string{readSystem})
		for head, fault := range map[string]string{
			leg(""): "unexpected EOF",
			erased:  "open dev/dm-8: no such file or directory",
		} {
			left.changed["dev/dm-8"] = head
			want := "monad-disks: read the kernel: " + fault + "\n" + inside
			joins(t, left, 70, want, []string{readSystem})
		}
		left.fails = readSystem
		joins(t, left, 65, "monad-disks: "+unreadLeg, []string{readSystem})
	}
}

func TestADiskOfAnotherArrayHasItsWholeStep(t *testing.T) {
	t.Parallel()

	const (
		other   = "6f757273-2c20-616c-6c20-6f662069742f"
		foreign = "/disk/e is not blank, it ran in another array than md_system: if nothing on " +
			"it counts, run sudo dmsetup remove --retry "
		names = "integrity-fast-4 integrity-system-4 && "
		wipes = "sudo wipefs --all /disk/e-part1 /disk/e, then try again\n"
		stays = "no disk can join now:\n  "
		reads = "read | mdadm --examine /dev/dm-"
		hers  = "     Array UUID : 6f757273:2c20616c:6c206f66:2069742f\n"
		mine  = "     Array UUID : 6f757273:2c20616c:6c206f66:2069742e\n"
	)
	both := stays + strings.NewReplacer("system-4", "fast-4", "md_system", "md_fast").
		Replace(leftOut) + "  " + leftOut
	for want, tests := range map[string]map[string]trial{
		foreign + names + wipes: {
			"both parts": {changed: map[string]string{fast + "uuid": other}},
			"beside fast data closed": {
				gone:   []string{fast + "uuid"},
				prints: map[string]string{reads + "4": hers, reads + "9": mine},
			},
			"with one never used": {changed: map[string]string{"dev/dm-9": leg("none")}},
		},
		foreign + names + "sudo umount /boot/esp-4 && " + wipes: {
			"that is mounted": {
				changed: startsFromE("8:65"), gone: []string{fast + "uuid"},
				prints: map[string]string{reads + "4": hers, reads + "9": mine},
			},
		},
		foreign + "integrity-system-4 && " + wipes: {
			"with one not open": {changed: map[string]string{"sys/class/block/dm-9/dm/name": ""}},
		},
		both: {
			"not one left out":            {changed: map[string]string{system + "uuid": ours}},
			"not one half of this server": {},
			"not one of who knows which":  {gone: []string{fast + "uuid"}},
			"not one of the fast data of this server, closed": {
				gone:   []string{fast + "uuid"},
				prints: map[string]string{reads + "4": mine},
			},
		},
		stays + leftOut: {
			"not one with fast data in use": {changed: map[string]string{
				fast + "uuid": other, newFast + "state": "in_sync", newFast + "slot": "2",
			}},
		},
	} {
		for name, test := range tests {
			t.Run(name, func(t *testing.T) {
				t.Parallel()

				files := opened(startsFromE("8:9"))
				files["dev/dm-8"], files["dev/dm-9"] = leg(mark), leg(mark)
				files[system+"uuid"] = other
				maps.Copy(files, test.changed)
				test.changed = files
				refuses(t, &test, 65, want)
			})
		}
	}
	joins(t, &trial{changed: opened(map[string]string{
		"dev/dm-8": leg(mark), "dev/dm-9": leg(""), system + "uuid": other,
	})}, 70, "monad-disks: read the kernel: unexpected EOF\n", []string{readFast, readSystem})
}

func TestJoinSaysWhenTheDiskStaysASpare(t *testing.T) {
	t.Parallel()

	added := slices.Concat(
		[]string{
			readable, signatures, tryFast, trySystem, nameE, stopE, partitions, settled, "make e",
		},
		unchecked("md_fast"), []string{addFast, markFast},
	)
	synctest.Test(t, func(t *testing.T) {
		joins(
			t,
			&trial{effects: map[string]map[string]string{growFast: {newFast + "slot": ""}}},
			70,
			"monad-disks: the new disk is not a copy yet: /dev/md_fast\n"+warning,
			append(slices.Clone(added), growFast),
		)
		begun := time.Now()
		code, text, _ := attempt(t, &trial{late: 20 * time.Second})
		if took := time.Since(begun); code != 0 || took < 20*time.Second {
			t.Errorf("run() = %d, %q after %v, want it to wait for the place", code, text, took)
		}
	})
	uncounted := &trial{effects: map[string]map[string]string{markFast: {fast + "raid_disks": ""}}}
	joins(t, uncounted, 70, `monad-disks: read the kernel: strconv.Atoi: parsing "": `+
		"invalid syntax\n"+warning, added)
}

func TestJoinStopsOnWhatItCannotRead(t *testing.T) {
	t.Parallel()

	for want, changed := range map[string]map[string]string{
		"read sys/class/block/dm-0/dm/name: is a directory\n": {
			"sys/class/block/dm-0/dm/name": folder,
		},
		"read sys/block/md_fast/md/sync_action: is a directory\n": {fast + "sync_action": folder},
		`strconv.Atoi: parsing "": invalid syntax` + "\n": {
			"sys/class/block/sde/queue/logical_block_size": "",
		},
		`strconv.Atoi: parsing "two": invalid syntax` + "\n": {fast + "raid_disks": "two"},
	} {
		refuses(t, &trial{changed: changed}, 70, "read the kernel: "+want)
	}
	refuses(t, &trial{changed: opened(nil), fails: closeFast}, 70, "a step failed\n")
	refuses(t, &trial{prints: map[string]string{tryFast: ""}}, 70,
		`read the kernel: strconv.Atoi: parsing "": invalid syntax`+"\n")
	joins(t, &trial{layout: spare(), effects: map[string]map[string]string{
		"make e": opened(map[string]string{"sys/class/block/dm-10/dm/name": folder}),
	}}, 70, "monad-disks: read the kernel: read sys/class/block/dm-10/dm/name: is a directory\n"+
		warning,
		[]string{
			readable, signatures, trySystem, nameE, stopE, partitions, settled, "make e", addSystem,
		})
}

func TestJoinSpreadsABtrfsOnTheDisk(t *testing.T) {
	t.Parallel()

	gives(t, map[string]*gift{
		"a spare of the system, and a disk of a btrfs": {
			[]string{
				readable, signatures, trySystem, askKey, keyOpens, nameE, stopLarge,
				partitions, settled, "make e", addKey, addLarge, addSystem, spreadData, convert,
			},
			trial{layout: spread()},
		},
		"a disk of a btrfs that a join cut before the sets left open": {
			[]string{
				readSystem, closeSystem, closeLarge, readable, signatures, trySystem, askKey,
				keyOpens, nameE, stopLarge, partitions, settled, "make e", addKey, addLarge,
				addSystem, spreadData, convert,
			},
			trial{layout: spread(), changed: unlocked(nil)},
		},
		"the btrfs that a join cut halfway did not spread": {
			[]string{readSystem, addSystem, spreadData, convert},
			trial{layout: spread(), changed: unlocked(map[string]string{newLarge: ""})},
		},
		"the btrfs of the fast data": {
			[]string{readSystem, addSystem, spreadData, convert},
			trial{
				layout: strings.NewReplacer(`"fast":`, `"large":`, `"large":`, `"fast":`).
					Replace(spread()),
				changed: unlocked(map[string]string{newLarge: ""}),
			},
		},
	})
}

func TestJoinSaysWhenTheDataAreNotSpread(t *testing.T) {
	t.Parallel()

	done := map[string]string{
		newLarge:            "",
		newSystem + "state": "spare",
		newSystem + "slot":  "none",
	}
	for place, line := range []string{spreadData, convert} {
		joins(t, &trial{
			layout: spread(), changed: unlocked(done), prints: map[string]string{line: ""},
		}, 70, "monad-disks: /persist/large: the balance was stopped before its end: run "+
			"monad-disks again\n"+warning, []string{spreadData, convert}[:place+1])
	}
}

func startsFromE(device string) map[string]string {
	return map[string]string{
		"disk/e-part1":                       "->../dev/sde1",
		"sys/class/block/sde/sde1/partition": "1",
		"sys/class/block/sde1/dev":           "8:65",
		"proc/self/mountinfo": whole() + "36 21 " + device +
			" / /boot/esp-4 rw - vfat /dev/sde1 rw,fmask=0077\n",
	}
}
