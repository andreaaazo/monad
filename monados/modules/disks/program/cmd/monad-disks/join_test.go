// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Names and fixtures are the specification.
package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"testing/synctest"
	"time"

	"github.com/andreaaazo/monad/monados/modules/disks/program/internal/sets"
)

const (
	addKey      = "typed | cryptsetup luksAddKey /disk/e-part3 -"
	addLarge    = "btrfs device add /dev/mapper/large-4 /persist/large"
	addFast     = "mdadm /dev/md_fast --add-spare /dev/dm-9"
	addSystem   = "mdadm /dev/md_system --add-spare /dev/dm-8"
	askKey      = "systemd-ask-password -n --timeout=0 Recovery passphrase of this server:"
	closeFast   = "dmsetup remove --retry integrity-fast-4"
	closeLarge  = "dmsetup remove --retry large-4"
	closeSystem = "dmsetup remove --retry integrity-system-4"
	convert     = "btrfs balance start -mconvert=raid1c3,soft /persist/large"
	disks       = `{"stick": "5d4b", "disks": [{"start": "/boot/esp-0"}, {"device": "/disk/e",
		"table": "--new=2", "start": "/boot/esp-4", "partitions": {"esp": "/disk/e-part1"},
		"format": ["make e"]}], "systemSize"`
	growFast   = "mdadm --grow /dev/md_fast --raid-devices=3"
	growSystem = "mdadm --grow /dev/md_system --raid-devices=3"
	largest    = "Partition size: 256000 sectors (1000.0 MiB)\n"
	keyOpens   = "typed | cryptsetup open --test-passphrase --key-file=- /dev/md_system"
	markFast   = "writemostly | tee /sys/block/md_fast/md/dev-dm-9/state"
	markSystem = "writemostly | tee /sys/block/md_system/md/dev-dm-8/state"
	nameE      = "read | systemd-escape --path --template=systemd-fsck@.service /disk/e-part1"
	newFast    = "sys/block/md_fast/md/dev-dm-9/"
	newSystem  = "sys/block/md_system/md/dev-dm-8/"
	newLarge   = btrfs + "devices/dm-9"
	mountE     = "systemctl start /boot/esp-4"
	reload     = "systemctl daemon-reload"
	partitions = "sgdisk --new=2 /disk/e"
	mark       = "\xfc\x4e\x2b\xa9"
	leftOut    = "integrity-system-4 was left out of md_system, and may hold writes that it " +
		"lacks: restart, and if it stays out compare Array State in mdadm --examine of each disk\n"
	readable   = "monad-disk-readable /disk/e"
	readFast   = "monad-disk-readable /dev/dm-9"
	readSystem = "monad-disk-readable /dev/dm-8"
	relocated  = "Done, had to relocate 3 out of 5 chunks\n"
	signatures = "wipefs --noheadings --output TYPE /disk/e"
	stopE      = "systemctl stop /boot/esp-4 systemd-fsck@e.service"
	stopLarge  = stopE + " unlock-large-4.service"
	spreadData = "btrfs balance start -d /persist/large"
	asksTrial  = "read | /run/booted-system/sw/bin/monad-boot stays"
	takeFast   = "mdadm /dev/md_fast --remove /dev/dm-9"
	tryFast    = "sgdisk --pretend --new=2 --info=3 /disk/e"
	trySystem  = "sgdisk --pretend --new=2 --info=2 /disk/e"
	unready    = "monad-disks: no disk can join now:\n  "
	unreadLeg  = "/disk/e-part2, of md_system, cannot be read, and nothing was written to it: " +
		"a step failed\n"
	toFinish = "\nthis run has ended its copies, but the start partition of the new disk is " +
		"not mounted: run sudo systemctl daemon-reload && sudo " + mountE + "\n" +
		"Keep any disk it replaces until monad-disks status exits 0\n"
	warning = "A monadOS from before /disk/e was declared starts without it: an older one of the " +
		"start menu, or one that nh writes once you type monad-boot without. The data of its " +
		"sets may stay unmounted, as its monad-disks status says: they are still there. To go " +
		"back, when nh brought the older one, run nh os test on the commit that declares the " +
		"disk, then nh os switch over a new connection from another machine; then sudo " +
		"systemctl reboot, and choose nothing in the menu. The disk enters its sets again by " +
		"itself, which can take hours; if status still names it, see monad-disks --help.\n"
)

var errStep = errors.New("a step failed")

type trial struct {
	asked   string
	breaks  string
	busy    error
	changed map[string]string
	cut     string
	lost    error
	hangs   string
	large   string
	effects map[string]map[string]string
	prints  map[string]string
	fails   string
	holder  string
	how     error
	unheld  error
	later   map[string]string
	layout  string
	old     string
	gone    []string
	late    time.Duration
	takes   time.Duration
	leaves  time.Duration
	size    int
	times   int
	pace    time.Duration
	met     sets.Met
	ended   bool
}

type gift struct {
	want  []string
	trial trial
}

func TestJoinGivesTheDiskToEachSet(t *testing.T) {
	t.Parallel()

	newFastCopy := []string{addFast, markFast, growFast}
	newSystemCopy := append(unchecked("md_system"), addSystem, markSystem, growSystem)
	mirrors := slices.Concat([]string{
		readable, signatures, tryFast, trySystem, nameE, stopE, partitions, "make e",
	}, unchecked("md_fast"), newFastCopy, newSystemCopy)
	gives(t, map[string]*gift{
		"a copy of the system and of the fast data": {mirrors, trial{layout: copied()}},
		"a spare of the system": {
			[]string{
				readable, signatures, trySystem, nameE, stopE, partitions, "make e", addSystem,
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
					readable, signatures, tryFast, trySystem, nameE, stopE, partitions, "make e",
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
		"record-scrub /persist/fast 0": false, "return-disks": false,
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

func TestJoinSaysWhenTheDiskStaysASpare(t *testing.T) {
	t.Parallel()

	added := slices.Concat(
		[]string{readable, signatures, tryFast, trySystem, nameE, stopE, partitions, "make e"},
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
			readable, signatures, trySystem, nameE, stopE, partitions, "make e", addSystem,
		})
}

func TestJoinSpreadsABtrfsOnTheDisk(t *testing.T) {
	t.Parallel()

	gives(t, map[string]*gift{
		"a spare of the system, and a disk of a btrfs": {
			[]string{
				readable, signatures, trySystem, askKey, keyOpens, nameE, stopLarge,
				partitions, "make e", addKey, addLarge, addSystem, spreadData, convert,
			},
			trial{layout: spread()},
		},
		"a disk of a btrfs that a join cut before the sets left open": {
			[]string{
				readSystem, closeSystem, closeLarge, readable, signatures, trySystem, askKey,
				keyOpens, nameE, stopLarge, partitions, "make e", addKey, addLarge, addSystem,
				spreadData, convert,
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

type ready func()

func (stop ready) Write(said []byte) (int, error) {
	if string(said) == "ready\n" {
		stop()
	}

	return len(said), nil
}

func TestCommandsReachTheMachine(t *testing.T) {
	t.Parallel()

	output := &strings.Builder{}
	printed, runErr := command(output)(t.Context(), "typed", "sh", "-c", "cat; echo said >&2")
	said := "monad-disks: sh -c cat; echo said >&2\nsaid\n"
	if printed != "typed" || output.String() != said || runErr != nil {
		t.Errorf("command() = %q, %v and says %q, want %q", printed, runErr, output, said)
	}
	limited, stop := context.WithCancel(t.Context())
	defer stop()
	loop := "trap 'exit 7' TERM; echo ready >&2; while :; do sleep 0.1; done"
	_, runErr = command(ready(stop))(limited, "", "sh", "-c", loop)
	if runErr == nil || !strings.HasSuffix(runErr.Error(), "done: exit status 7") {
		t.Errorf("command() = %v, want the program asked to end", runErr)
	}
	output.Reset()
	typed, askErr := ask(strings.NewReader("typed"), output)(t.Context(), "cat")
	if typed != "typed" || askErr != nil || output.String() != "monad-disks: cat\n" {
		t.Errorf("ask() = %q, %v and says %q, want what is typed", typed, askErr, output)
	}
}

func TestAStepThatNothingMayCutOutlivesItsTerminal(t *testing.T) {
	t.Parallel()

	gone, openErr := os.CreateTemp(t.TempDir(), "")
	if closeErr := gone.Close(); openErr != nil || closeErr != nil {
		t.Fatal(openErr, closeErr)
	}
	own := strconv.Itoa(syscall.Getpgrp())
	for ctx, alone := range map[context.Context]bool{
		t.Context(): false, context.WithoutCancel(t.Context()): true,
	} {
		group, runErr := command(gone)(ctx, "", "sh", "-c",
			"echo said >&2; read -r _ _ _ _ group _ </proc/self/stat; echo $group")
		if runErr != nil || (strings.TrimSpace(group) != own) != alone {
			t.Errorf("command() = %q, %v beside %s, want alone: %t", group, runErr, own, alone)
		}
	}
}

func TestTheTerminalReachesACommand(t *testing.T) {
	t.Parallel()

	for exit, want := range map[string]string{
		"0": "", "3": "sh -c cat; echo said >&2; exit 3: exit status 3",
	} {
		shown, output := &strings.Builder{}, &strings.Builder{}
		words := "cat; echo said >&2; exit " + exit
		handErr := hand(strings.NewReader("typed"), shown, output)(t.Context(), "sh", "-c", words)
		if said := "monad-disks: sh -c " + words + "\nsaid\n"; shown.String() != "typed" ||
			output.String() != said || (handErr == nil) != (want == "") ||
			(handErr != nil && handErr.Error() != want) {
			t.Errorf("hand() = %v, shows %q and says %q, want %q", handErr, shown, output, want)
		}
	}
}

func TestAReadSaysNothingUnlessItFails(t *testing.T) {
	t.Parallel()

	for exit, want := range map[string]string{
		"0": "", "3": "monad-disks: sh -c echo said >&2; echo read; exit 3\nsaid\n",
	} {
		output := &strings.Builder{}
		printed, runErr := quiet(output)(
			t.Context(), "", "sh", "-c", "echo said >&2; echo read; exit "+exit,
		)
		if output.String() != want || (runErr == nil) != (exit == "0") ||
			(printed == "read\n") != (exit == "0") {
			t.Errorf("quiet() = %q, %v and says %q, want %q", printed, runErr, output, want)
		}
	}

	shut, openErr := os.Open(os.DevNull)
	if openErr != nil || shut.Close() != nil {
		t.Fatal(openErr)
	}
	if _, runErr := quiet(shut)(t.Context(), "", "false"); !errors.Is(runErr, os.ErrClosed) {
		t.Errorf("quiet() = %v, want the write that failed", runErr)
	}
}

func TestCommandsTellAFullDiskAndAScrub(t *testing.T) {
	t.Parallel()

	for text, reason := range map[string]error{
		"ERROR: x: No space left on device": syscall.ENOSPC,
		"ERROR: ioctl(DEV_REPLACE_START) on '/x' returns error: scrub is in progress": syscall.
			EINPROGRESS,
	} {
		for exit, want := range map[string]error{"0": nil, "1": reason} {
			says := `echo "$0" >&2; exit ` + exit
			_, runErr := command(&strings.Builder{})(t.Context(), "", "sh", "-c", says, text)
			if !errors.Is(runErr, want) {
				t.Errorf("command() = %v after exit %s, want %v", runErr, exit, want)
			}
		}
	}
}

func TestClaimWantsAFreeDisk(t *testing.T) {
	t.Parallel()

	free := filepath.Join(t.TempDir(), "disk")
	if claimErr := claim(free); !errors.Is(claimErr, os.ErrNotExist) {
		t.Errorf("claim() = %v, want no such disk", claimErr)
	}
	place(t, free, "")
	if claimErr := claim(free); claimErr != nil {
		t.Errorf("claim() = %v, want a free disk", claimErr)
	}
}

func TestTheFakeKernelChangesOnlyBetweenReads(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		root := t.TempDir()
		for range 20 {
			becomes(t, root, map[string]string{"state": "spare"}, 0)
			becomes(t, root, map[string]string{"state": "in_sync"}, time.Second)
			for _, want := range []string{"spare\n", "in_sync\n"} {
				time.Sleep(time.Second)
				state, readErr := fs.ReadFile(os.DirFS(root), "state")
				if readErr != nil || string(state) != want {
					t.Fatalf("the state is %q, %v, want %q", state, readErr, want)
				}
			}
		}
	})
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

func attempt(t *testing.T, test *trial) (code int, text string, seen []string) {
	t.Helper()

	root := machine(t, test)
	ctx, cancel := context.WithTimeout(t.Context(), cmp.Or(test.leaves, 24*time.Hour))
	defer cancel()
	becomes(t, root, test.later, test.late)
	effects, prints, lock := outcomes(test), printed(test), &sync.Mutex{}
	step := func(ctx context.Context, given string, words ...string) (string, error) {
		lock.Lock()
		defer lock.Unlock()
		line := strings.TrimPrefix(given+" | "+strings.Join(words, " "), " | ")
		seen = append(seen, line)
		if line == test.cut {
			cancel()
		}
		if test.stops(seen, line) {
			return "", cmp.Or(test.how, errStep)
		}
		if line == test.breaks {
			return "", errStep
		}
		test.waits(ctx, lock, line)
		if ctx.Err() != nil {
			return prints[line], ctx.Err()
		}
		late := time.Duration(0)
		if strings.Contains(line, "--grow") {
			late = test.late
		}
		line = repeated(seen, line, prints)
		becomes(t, root, effects[line], late)
		becomes(t, root, keptBy(given, words), 0)

		return prints[line], nil
	}
	text, code = run(ctx, test.words(), &sets.Host{
		Files: os.DirFS(root), Now: test.clock(lock, &seen),
		Namer: test.names(namer(os.DirFS(root))), Scrub: scrubber(step, test.met),
		Hand: hander(step), Hide: hider(step),
		Empty: func() error {
			_, failure := step(ctx, "", untyped)

			return failure //nolint:wrapcheck // The program sees it as the kernel gives it.
		},
		Claim:   func(string) error { return test.busy },
		Compare: comparer(step),
		Ask: func(ctx context.Context, words ...string) (string, error) {
			return step(ctx, "", words...)
		},
		Read: func(ctx context.Context, _ string, words ...string) (string, error) {
			return step(ctx, "read", words...)
		},
		Run:  runner(step),
		Say:  sayer(lock, &seen),
		Self: func() (string, error) { return "/self", test.lost },
		Take: func() (string, error) { return test.holder, test.unheld },
	}, 0)
	test.goesOn(t)

	return code, unscrubbed(text), inOrder(seen)
}

// asksFirst puts each question beside the first: return-disks asks all of them before it goes on.
func asksFirst(lines []string) []string {
	asks := func(line string) bool { return strings.HasPrefix(line, backs) }
	first := slices.IndexFunc(lines, asks)
	if first < 0 {
		return lines
	}
	var questions, rest []string
	for _, line := range lines {
		if asks(line) {
			questions = append(questions, line)
		} else {
			rest = append(rest, line)
		}
	}

	return inOrder(slices.Concat(rest[:first], questions, rest[first:]))
}

// inOrder puts the questions that were asked at once in the order of the disks and of their sets.
func inOrder(seen []string) []string {
	place := func(line string) int {
		return strings.Index("405123", strings.TrimPrefix(line, backs))
	}
	for start := range seen {
		asked := slices.IndexFunc(seen[start:], func(line string) bool {
			return !strings.HasPrefix(line, backs)
		})
		if asked < 0 {
			asked = len(seen) - start
		}
		slices.SortStableFunc(seen[start:start+asked], func(one, other string) int {
			return cmp.Compare(place(one), place(other))
		})
	}

	return seen
}

// runner starts no command after a stop, as os/exec does.
func runner(step sets.Runner) sets.Runner {
	return func(ctx context.Context, given string, words ...string) (string, error) {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}

		return step(ctx, given, words...)
	}
}

func sayer(lock *sync.Mutex, seen *[]string) func(message ...any) {
	return func(message ...any) {
		lock.Lock()
		defer lock.Unlock()
		*seen = append(*seen, fmt.Sprint(message...))
	}
}

func (test *trial) clock(lock *sync.Mutex, seen *[]string) func() time.Time {
	return func() time.Time {
		lock.Lock()
		defer lock.Unlock()
		parts := slices.DeleteFunc(slices.Clone(*seen), func(line string) bool {
			return !strings.HasPrefix(line, "scrub ")
		})

		return today().Add(time.Duration(len(parts)) * test.pace)
	}
}

func (test *trial) goesOn(t *testing.T) {
	t.Helper()

	if test.hangs == "" {
		return
	}
	synctest.Wait()
	if !test.ended {
		t.Error("a question goes on once nobody waits for it, and writes when the disk wakes")
	}
}

func (test *trial) mute(line string) bool {
	return test.hangs != "" && strings.HasPrefix(line, test.hangs)
}

// stops takes the commands that fail one a line.
func (test *trial) stops(seen []string, line string) bool {
	return strings.Contains("\n"+test.fails+"\n", "\n"+line+"\n") &&
		(test.times == 0 || test.times >= times(seen, line))
}

func becomes(t *testing.T, root string, files map[string]string, late time.Duration) {
	t.Helper()

	if late > 0 && len(files) > 0 {
		time.AfterFunc(late, func() {
			synctest.Wait()
			becomes(t, root, files, 0)
		})

		return
	}
	for name, content := range files {
		place(t, filepath.Join(root, name), content)
	}
}

func copied() string {
	return strings.NewReplacer(
		`{"systemSize"`, strings.Replace(disks, `["make e"]`, `["make e"], "writeMostly": true`, 1),
		`"/disk/b-part4"}`, `"/disk/b-part4"}, {"name": "integrity-fast-4",
			"disk": "/disk/e", "partition": "/disk/e-part3"}, {"name": "integrity-fast-5",
			"disk": "/disk/f", "partition": "/disk/f-part3"}`,
		`"/disk/b-part2"}`, `"/disk/b-part2"}, {"name": "integrity-system-4",
			"disk": "/disk/e", "partition": "/disk/e-part2"}`,
	).Replace(declared)
}

func gives(t *testing.T, gifts map[string]*gift) {
	t.Helper()

	for name, test := range gifts {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			done := map[string]string{
				"join": joined + warning, "replace": renewed,
			}[test.trial.words()[0]]
			joins(t, &test.trial, 0, "/disk/e"+done, test.want)
			test.want = append(test.want, reload, mountE)
			for place, line := range test.want {
				said := strings.Contains(line, "was last written")
				if slices.Index(test.want, line) == place && !said {
					stops(t, test, place)
				}
			}
		})
	}
}

func joins(t *testing.T, test *trial, want int, text string, lines []string) {
	t.Helper()

	if strings.HasPrefix(text, "/disk/e") || strings.Contains(text, oneCopy) {
		lines = slices.Concat(lines, []string{reload, mountE})
	}
	if test.asked == "return-disks" {
		lines = asksFirst(lines)
	}
	code, said, seen := attempt(t, test)
	if code != want || said != text || !slices.Equal(seen, lines) {
		t.Errorf("run() = %d, %q, %q, want %d, %q, %q", code, said, seen, want, text, lines)
	}
}

func opened(more map[string]string) map[string]string {
	files := map[string]string{
		"sys/class/block/dm-8/dm/name":     "integrity-system-4",
		"sys/class/block/dm-9/dm/name":     "integrity-fast-4",
		"sys/class/block/dm-8/slaves/sde2": "", "sys/class/block/dm-9/slaves/sde3": "",
		"sys/class/block/sde2/size": "2048000", "sys/class/block/sde3/size": "2048000",
		"dev/dm-8": leg("none"), "dev/dm-9": leg("none"),
	}
	maps.Copy(files, more)

	return files
}

func leg(head string) string {
	return strings.Repeat("\x00", 4096) + head
}

func outcomes(test *trial) map[string]map[string]string {
	effects := map[string]map[string]string{
		"make e":   opened(nil),
		addFast:    {newFast + "state": "spare", newFast + "slot": "none"},
		addLarge:   {newLarge: ""},
		addSystem:  {newSystem + "state": "spare", newSystem + "slot": "none"},
		growFast:   {newFast + "slot": "2"},
		growSystem: {newSystem + "slot": "2"},
		mountE:     {"disk/e-part1": "->../dev/sde1"},
	}
	if test.layout == spread() {
		effects["make e"] = unlocked(nil)
	}
	maps.Copy(effects, test.effects)

	return effects
}

func refuses(t *testing.T, test *trial, want int, text string) {
	t.Helper()

	code, said, seen := attempt(t, test)
	if code != want || said != "monad-disks: "+text {
		t.Errorf("run() = %d, %q, want %d, %q", code, said, want, text)
	}
	for _, line := range seen {
		if !slices.Contains([]string{
			readable, readFast, readSystem, signatures, trySystem, tryFast, closeFast,
			askKey, keyOpens, reach, leave,
		}, line) {
			t.Errorf("run() ran %q before it refused with %q", line, text)
		}
	}
}

func spare() string {
	first := `"spares": [{"name": "integrity-system-4", "disk": "/disk/e",
			"partition": "/disk/e-part2"},`

	return strings.NewReplacer(`{"systemSize"`, disks, `"spares": [`, first).Replace(declared)
}

func spread() string {
	return strings.NewReplacer(
		`["make e"]`, `["make e"], "recovery": "cryptsetup luksAddKey /disk/e-part3 -"`,
		`"raid1"`, `"raid1c3"`, `"/disk/c-part3"}`, `"/disk/c-part3"},
			{"name": "large-4", "disk": "/disk/e", "partition": "/disk/e-part3",
				"unlock": "unlock-large-4.service"}`,
	).Replace(spare())
}

func times(seen []string, line string) int {
	return len(slices.DeleteFunc(slices.Clone(seen), func(one string) bool { return one != line }))
}

func unlocked(more map[string]string) map[string]string {
	files := opened(map[string]string{"sys/class/block/dm-9/dm/name": "large-4"})
	maps.Copy(files, more)

	return files
}

func namer(files fs.FS) sets.Namer {
	return func(mount, device string) (name string, size int) {
		mounts, readErr := fs.ReadFile(files, "proc/self/mountinfo")
		if readErr != nil || !strings.Contains(string(mounts), " "+mount+" ") {
			return "dm-1", 0
		}

		return named(mount, device)
	}
}

func printed(test *trial) map[string]string {
	prints := map[string]string{
		nameE:      "systemd-fsck@e.service\n",
		askKey:     "typed",
		convert:    relocated,
		spreadData: relocated,
		tryFast:    largest,
		trySystem:  largest,
		emptied:    relocated,
		mirrored:   relocated,
		advanced:   relocated,
		listed:     chunks("Metadata", "Data", "System"),
	}
	maps.Copy(prints, test.prints)

	return prints
}

func machine(t *testing.T, test *trial) string {
	t.Helper()

	files := map[string]string{
		layout: test.layout, "disk/e": "->../dev/sde", "sys/class/block/sdf/sdf1": "",
		"dev/disk/by-partuuid/5d4b": "->../../sdf1",
		"disk/e-part2":              "->../dev/sde2", "disk/e-part3": "->../dev/sde3",
		"sys/class/block/sde/queue/logical_block_size": "4096",
	}
	if test.layout == "" {
		files[layout] = copied()
	}
	maps.Copy(files, test.changed)
	gone := slices.Clone(test.gone)
	if test.changed["disk/e-part1"] == "" {
		gone = append(gone, "disk/e-part1")
	}

	return tree(t, files, gone...)
}

func stops(t *testing.T, test *gift, place int) {
	t.Helper()

	failing := test.trial
	failing.fails = test.want[place]
	code, text, seen := attempt(t, &failing)
	said, least, after := errStep.Error(), 65, []string{failing.fails, leave}
	if place >= len(test.want)-2 {
		said, least = said+toFinish+warning, 70
	}
	if failing.fails == leave {
		after = test.want[place:]
	}
	if code < least || !strings.Contains(text, said) || len(seen) <= place ||
		!slices.Equal(seen[:place+1], test.want[:place+1]) ||
		slices.ContainsFunc(seen[place+1:], func(line string) bool {
			return failing.fails == reach || !slices.Contains(after, line)
		}) {
		t.Errorf("run() = %d, %q after %q, want it to stop at %q", code, text, seen, failing.fails)
	}
}

// waits lets the other commands go on meanwhile.
func (test *trial) waits(ctx context.Context, lock *sync.Mutex, line string) {
	lock.Unlock()
	if strings.HasPrefix(line, "scrub ") {
		time.Sleep(test.takes)
	}
	if test.mute(line) {
		<-ctx.Done()
	}
	lock.Lock()
	test.ended = test.ended || test.mute(line)
}

func (test *trial) words() []string {
	switch {
	case test.asked != "":
		return strings.Fields(test.asked)
	case test.old == "":
		return []string{"join", "/disk/e"}
	default:
		return []string{"replace", test.old, "/disk/e"}
	}
}
