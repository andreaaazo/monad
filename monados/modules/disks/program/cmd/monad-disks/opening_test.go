// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:dogsled,funlen,goconst,godoclint,maintidx // Names and fixtures are the specification.
package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"testing/synctest"
	"time"

	"github.com/andreaaazo/monad/monados/modules/disks/program/internal/sets"
)

const (
	staysShut = "the data stay closed of md_fast: "
	copyFast  = "dmsetup create read-fast-copy --table 0 4096 snapshot /dev/mapper/read-fast " +
		"/dev/mapper/read-fast-new N 8"
	addOld    = "mdadm /dev/md_fast --add-spare /dev/dm-5"
	keptFast  = results + "md_fast-read.json"
	fills     = "read | dmsetup status read-fast-copy"
	hideNew   = "hide /var/lib/monad-disks 1073741824"
	leaveFast = "umount /run/monad-disks-read"
	loopNew   = "losetup --find --show /proc/1/fd/3"
	noneYet   = "integrity-fast-1 is in md_fast, with no place yet: md gives it one, and copies " +
		"it, when it ends its other work"
	lostFast = "md_fast does not open, so it was not read: a step failed. Not added again, and " +
		"left as on the day it went out: integrity-fast-1 of /disk/b, which may be the only one " +
		"that still has what it held. What else that disk holds may be in use: leave it " +
		"connected. sudo monad-disks look /disk/b shows it" + tryAgain
	mountFast = "mount --mkdir=0700 --types btrfs --options ro,nosuid,nodev,noexec " +
		"/dev/mapper/read-fast-copy /run/monad-disks-read"
	newKey = "cryptsetup open --type plain --cipher aes-xts-plain64 --key-size 512 --key-file " +
		"/dev/urandom /dev/loop7 read-fast-new"
	openOld = "cryptsetup open --readonly --disable-locks --key-file=/keys/fast /dev/md_fast " +
		"read-fast"
	opensAll = "systemctl start --no-block /persist/fast default.target"
	partFast = "scrub /run/monad-disks-read 0 17179869184"
	tryAgain = ". To try again: sudo systemctl start --no-block monad-disks-read.service"
	unread1  = "md_fast was not read, so nothing comes back to it: "
	unwound  = "dmsetup remove --deferred read-fast-copy read-fast-new read-fast"
)

type leaving struct {
	fs.ReadLinkFS

	failure error
	name    string
}

func (files leaving) Open(name string) (fs.File, error) {
	if name == files.name {
		return nil, &fs.PathError{Op: "open", Path: name, Err: files.failure}
	}

	return files.ReadLinkFS.Open(name) //nolint:wrapcheck // As the files under it give it.
}

func TestReadOpensTheClosedDataOnTheirOwn(t *testing.T) {
	t.Parallel()

	begins, reads, enters := openings()
	joins(t, toOpen(), 0, "", slices.Concat(begins, reads, enters, []string{opensAll}))

	luks := toOpen()
	luks.changed["sys/class/block/dm-29/dm/name"] = "fast"
	luks.prints["read | blockdev --getsz /dev/mapper/fast"] = "4096"
	if _, _, seen := attempt(t, luks); slices.Contains(seen, openOld) || !slices.Contains(
		seen, strings.Replace(copyFast, "read-fast ", "fast ", 1),
	) || !slices.Contains(seen, strings.TrimSuffix(unwound, " read-fast")) {
		t.Errorf("run() does %q, want the data read through the LUKS that is open", seen)
	}
	larger := toOpen()
	larger.large = "/run/monad-disks-read"
	_, _, second := attempt(t, larger)
	inUse := toOpen()
	inUse.large = "/persist/fast"
	delete(inUse.changed, "proc/self/mountinfo")
	inUse.changed[keptFast] = strings.ReplaceAll(firstRead, "system", "fast")
	_, _, seen := attempt(t, inUse)
	if slices.Contains(seen, hideNew) || slices.Contains(seen, opensAll) ||
		!slices.Contains(seen, "reading what md_fast holds on integrity-fast-0 before it adds "+
			"integrity-fast-1 of /disk/b again: 1 of 2 parts of 16 GiB are left, and "+
			"monad-disks status says how much is left") {
		t.Errorf("run() does %q, want the data in use read at their place", seen)
	}
	for mount, lines := range map[string][]string{larger.large: second, inUse.large: seen} {
		if !slices.Contains(lines, "scrub "+mount+" 17179869184 34359738368") {
			t.Errorf("run() does %q, want each part of %s read", lines, mount)
		}
	}
}

func TestReadGoesOnWithTheFastDataAfterTheSystem(t *testing.T) {
	t.Parallel()

	for name, damaged := range map[string]bool{"that reads": false, "that does not": true} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			both, text := toOpen(), ""
			both.gone = append(both.gone, system+"dev-dm-1/")
			both.changed[system+"degraded"] = "1"
			both.effects[enterOld] = map[string]string{system + "dev-dm-1/slot": "1"}
			if damaged {
				both.prints["scrub / 0 17179869184"], text = "damaged", failed
			}
			_, said, seen := attempt(t, both)
			first := slices.Index(seen, "scrub / 0 17179869184")
			if said != text || first < 0 || slices.Index(seen, hideNew) < first ||
				slices.Contains(seen, enterOld) == damaged ||
				slices.Contains(seen, lostBlocks) != damaged || !slices.Contains(seen, addOld) ||
				seen[len(seen)-1] != opensAll {
				t.Errorf("run() = %q, %q, want the system first, then the fast data", said, seen)
			}
		})
	}
}

func TestReadReadsAnArrayOnceWhenItsDiskIsRefused(t *testing.T) {
	t.Parallel()

	for name, refused := range map[string][]string{
		"by the system": {enterOld, ""}, "by both": {enterOld, addOld},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			both := toOpen()
			both.gone = append(both.gone, system+"dev-dm-1/")
			both.changed[system+"degraded"] = "1"
			both.fails, both.breaks = refused[0], refused[1]
			both.effects[dropRead] = map[string]string{wasRead: ""}
			both.effects["rm --force /"+keptFast] = map[string]string{keptFast: ""}
			code, text, seen := attempt(t, both)
			if code != 70 || text != failed || times(seen, partFast) != 1 ||
				times(seen, "scrub / 0 17179869184") != 1 {
				t.Errorf("run() = %d, %q, %q, want each array read once", code, text, seen)
			}
		})
	}
}

func TestReadKeepsTheClosedDataAsTheyAre(t *testing.T) {
	t.Parallel()

	stays, reads, _ := openings()
	full := unread1 + "the copy of what its opening changes filled up or was not written: " +
		"1024 MiB in /var/lib/monad-disks" + tryAgain
	left := func(names ...string) []string {
		lines := make([]string, 0, len(names))
		for _, name := range names {
			lines = append(lines, "dmsetup remove --retry "+name)
		}

		return lines
	}
	for name, test := range map[string]struct {
		change func(test *trial)
		says   string
		want   []string
	}{
		"with what a cut one left, which does not close": {func(test *trial) {
			test.changed["sys/class/block/dm-21/dm/name"] = "read-fast"
			test.fails = left("read-fast")[0]
		}, unread1 + "a step failed" + tryAgain + "\na step failed", slices.Concat(
			stays[:4], left("read-fast", "read-fast"),
		)},
		"when they do not unmount": {func(test *trial) {
			test.fails = leaveFast
		}, "a step failed", slices.Concat(stays, reads)},
		"with no room": {func(test *trial) {
			test.fails = hideNew
		}, unread1 + "a step failed" + tryAgain, stays[:5]},
		"with no loop, and its file let go": {func(test *trial) {
			test.fails = loopNew
		}, unread1 + "a step failed" + tryAgain, stays[:7]},
		"with a file that is not let go": {func(test *trial) {
			test.fails = "let go"
		}, unread1 + "a step failed" + tryAgain, stays[:7]},
		"with no key for the copy, and its loop let go": {func(test *trial) {
			test.fails = newKey
		}, unread1 + "a step failed" + tryAgain, stays[:9]},
		"with a loop that stays": {func(test *trial) {
			test.fails = "losetup --detach /dev/loop7"
		}, unread1 + "a step failed" + tryAgain, append(stays[:9:9], left("read-fast-new")...)},
		"when they do not open": {func(test *trial) {
			test.fails, test.breaks = openOld, fills
		}, lostFast, slices.Concat(stays[:10], []string{fills}, left("read-fast-new"))},
		"when their size does not read": {func(test *trial) {
			test.fails, test.breaks = stays[10], fills
		}, lostFast, slices.Concat(stays[:11], []string{fills}, left(
			"read-fast", "read-fast-new",
		))},
		"when they do not mount": {func(test *trial) {
			test.fails = mountFast
		}, lostFast, slices.Concat(stays[:13], []string{fills}, left(
			"read-fast-copy", "read-fast", "read-fast-new",
		))},
		"when the copy fills up as they mount": {func(test *trial) {
			test.fails, test.prints[fills] = mountFast, "0 4096 snapshot Invalid"
		}, full, slices.Concat(stays[:13], []string{fills}, left(
			"read-fast-copy", "read-fast", "read-fast-new",
		))},
		"when the copy fills up in the read": {func(test *trial) {
			test.prints[fills] = "0 4096 snapshot Invalid"
		}, full, slices.Concat(stays, reads[:7], []string{leaveFast})},
		"when nothing says whether the copy filled up": {func(test *trial) {
			test.fails = fills
		}, unread1 + "a step failed" + tryAgain, slices.Concat(
			stays, reads[:7], []string{leaveFast},
		)},
		"when a block does not read": {func(test *trial) {
			test.prints[partFast] = "damaged"
		}, strings.NewReplacer("md_system", "md_fast", "integrity-system", "integrity-fast").
			Replace(lostBlocks), slices.Concat(
			stays, reads[:7], writes(strings.NewReplacer(
				"system", "fast", "[0]", `null,"lost":[0]`,
			).Replace(lostNow), "/"+keptFast), []string{leaveFast},
		)},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			closed := toOpen()
			test.change(closed)
			joins(t, closed, 70, failed, endsAs(test.want, "fast", test.says))
		})
	}
	unmounted := toOpen()
	delete(unmounted.changed, "proc/self/mountinfo")
	unmounted.effects["scrub /persist/fast 0 17179869184"] = map[string]string{
		"proc/self/mountinfo": mounted("/"),
	}
	_, _, seen := attempt(t, unmounted)
	if slices.Contains(seen, addOld) || !slices.Contains(seen, unread1+
		"its data were unmounted meanwhile"+tryAgain) || slices.ContainsFunc(
		seen, func(line string) bool { return strings.Contains(line, `"parts":[0]`) },
	) {
		t.Errorf("run() does %q, want nothing added once the data are unmounted", seen)
	}
}

func TestReadClosesWhatACutOneLeftOpen(t *testing.T) {
	t.Parallel()

	cut := toOpen()
	cut.changed["sys/class/block/dm-21/dm/name"] = "read-fast"
	const closes = "dmsetup remove --retry read-fast"
	cut.effects[closes] = map[string]string{"sys/class/block/dm-21/dm/name": ""}
	_, text, seen := attempt(t, cut)
	if text != "" || slices.Index(seen, closes) != slices.Index(seen, hideNew)-1 {
		t.Errorf("run() = %q, %q, want what was left open closed before", text, seen)
	}
	loop := toOpen()
	loop.changed["sys/class/block/dm-20/dm/name"], loop.cut = "read-fast-new", newKey
	loop.effects["losetup --detach /dev/loop7"] = map[string]string{
		"sys/class/block/dm-20/dm/name": "",
	}
	if _, _, seen = attempt(t, loop); times(seen, closes+"-new") != 1 {
		t.Errorf("run() does %q, want the loop let go by a stop", seen)
	}
	begins, reads, _ := openings()
	stopped := toOpen()
	stopped.cut = partFast
	joins(t, stopped, 0, "", slices.Concat(begins, reads[:7], []string{
		leaveFast, "stopped before its end: the next start goes on with it",
	}))
	lost := toOpen()
	lost.cut, lost.prints[partFast] = partFast, "damaged"
	if _, _, seen = attempt(t, lost); !slices.ContainsFunc(seen, func(line string) bool {
		return strings.Contains(line, `"parts":null,"lost":[0]}`)
	}) {
		t.Errorf("run() does %q, want the block that it lost kept by a stop", seen)
	}
	stuck := toOpen()
	stuck.cut, stuck.fails = partFast, leaveFast
	joins(t, stuck, 0, "", slices.Concat(begins, reads[:7], []string{
		leaveFast, "a step failed", "stopped before its end: the next start goes on with it",
	}))
	synctest.Test(t, func(t *testing.T) {
		began := time.Now()
		if _, _, does := attempt(t, toOpen()); time.Since(began) > 0 {
			t.Errorf("run() does %q in %v, want no wait", does, time.Since(began))
		}
		held := toOpen()
		delete(held.effects, leaveFast)
		_, _, does := attempt(t, held)
		at, want := slices.Index(does, leaveFast), closes+"-copy,"+closes+","+closes+"-new"
		if strings.Join(does[at+1:at+4], ",") != want || time.Since(began) != 2*time.Second {
			t.Errorf("run() does %q, want %q after 2 seconds", does, want)
		}
	})
}

func TestReadSaysThatItIsSlow(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		const slow = "no part of md_% ended in 30m0s: a disk in use is very slow, or gives " +
			"no answer"
		waits := func(mute *trial, step, line string) {
			mute.hangs, mute.leaves = step, 100*time.Minute
			_, _, seen := attempt(t, mute)
			if said := times(seen, line); said != 3 {
				t.Errorf("run() does %q, and says %d times %q, want 3", seen, said, line)
			}
		}
		waits(toRead(), part1, strings.Replace(slow, "%", "system", 1))
		waits(toOpen(), openOld, strings.Replace(slow, "%", "fast", 1))
		waits(toOpen(), mountFast, strings.Replace(slow, "%", "fast", 1))
		spare := toOpen()
		spare.prints[raw+"5"+block] = written(ourArray, 2, 0, 1, idle)
		for _, adds := range []*trial{toOpen(), spare} {
			waits(adds, addOld, "no old disk came back in 30m0s: one that md takes is very slow, "+
				"or gives no answer")
		}
		steady := toRead()
		steady.takes = 20 * time.Minute
		_, _, seen := attempt(t, steady)
		if slices.Contains(seen, strings.Replace(slow, "%", "system", 1)) {
			t.Errorf("run() does %q, want no word on a read that goes on", seen)
		}
	})
}

func TestTheClosedDataOpenOnceEachDiskHasAPlace(t *testing.T) {
	t.Parallel()

	const stuck = "md_fast gave no place to a disk in 30m0s, so its data stay closed: cat " +
		"/proc/mdstat says what it does"
	place := fast + "dev-dm-5/slot"
	for name, test := range map[string]struct {
		change func(test *trial)
		want   []string
		took   time.Duration
	}{
		"which md gives after its other work": {func(test *trial) {
			test.later, test.late = map[string]string{place: "1"}, 110*time.Minute
		}, []string{stuck, stuck, stuck, opensAll}, 110 * time.Minute},
		"with what a killed read left closed before": {func(test *trial) {
			test.changed[place] = "1"
			test.changed["sys/class/block/dm-21/dm/name"] = "read-fast"
		}, []string{"dmsetup remove --retry read-fast", opensAll}, 0},
		"with a spare besides": {func(test *trial) {
			test.changed[place], test.changed[fast+"dev-dm-7/slot"] = "1", "none"
			test.changed["sys/class/block/dm-7/dm/name"] = "integrity-fast-7"
			test.changed[fast+"dev-dm-7/state"] = "spare"
			test.layout = strings.Replace(test.layout, `{"name": "integrity-fast-1"`,
				`{"name": "integrity-fast-7", "disk": "/disk/z"}, {"name": "integrity-fast-1"`, 1)
		}, []string{opensAll}, 0},
		"not with one that is out": {func(test *trial) {
			test.gone = []string{fast + "dev-dm-5/"}
			test.layout = strings.Replace(test.layout, `"return"`, `"back"`, 1)
			test.prints[backs+"5"] = superblock
			test.prints[raw+"5"+block] = written("hers", 1, 0, 1)
		}, []string{
			backs + "5", backs + "1", raw + "5" + block, raw + "4" + block,
			"integrity-fast-1 stays out of md_fast, as it is: no disk in use is a whole copy of " +
				"its array",
			staysShut + "integrity-fast-1 is not in its array",
		}, 0},
		"not with a broken one": {func(test *trial) {
			test.changed[fast+"dev-dm-5/state"] = "faulty"
		}, []string{staysShut + "integrity-fast-1 is faulty"}, 0},
		"not of an array that does not run": {func(test *trial) {
			test.gone = []string{fast + "degraded"}
		}, []string{staysShut + "it does not run"}, 0},
		"not of data in use": {func(test *trial) {
			delete(test.changed, "proc/self/mountinfo")
		}, nil, 0},
		"not of data with no key": {func(test *trial) {
			test.layout = strings.Replace(test.layout, `"key"`, `"lock"`, 1)
		}, nil, 0},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			synctest.Test(t, func(t *testing.T) {
				closed, began := toOpen(), time.Now()
				closed.gone, closed.changed[place] = nil, "none"
				closed.changed[fast+"sync_action"] = "resync"
				test.change(closed)
				code, text, seen := attempt(t, closed)
				took := time.Since(began).Truncate(time.Minute)
				if code != 0 || text != "" || !slices.Equal(seen, test.want) || took != test.took {
					t.Errorf("run() = %d, %q, %q in %v, want %q in %v", code, text, seen, took,
						test.want, test.took)
				}
			})
		})
	}
}

// TestTheClosedDataSayWhyADiskThatCameBackOpensNone is a disk that was added, after a read and with
// none to do.
func TestTheClosedDataSayWhyADiskThatCameBackOpensNone(t *testing.T) {
	t.Parallel()

	noted := fast + "dev-dm-5/state"
	for why, afters := range map[string][]map[string]string{
		"": {nil, {noted: "faulty,blocked,spare"}, {noted: "faulty,in_sync,blocked"}},
		"integrity-fast-1 is faulty": {
			{noted: "faulty,blocked"}, {noted: "faulty"}, {noted: "faulty,write_mostly"},
		},
		"integrity-fast-1 is not in its array":            {{noted: ""}},
		"it does not run":                                 {{fast + "degraded": ""}},
		"it has 3 places, and this version names 2 disks": {{fast + "raid_disks": "3"}},
	} {
		for _, after := range afters {
			t.Run(why+after[noted], func(t *testing.T) {
				t.Parallel()
				saysWhyOrOpens(t, why, after, written(ourArray, 1, 0, 1))
				saysWhyOrOpens(t, why, after, written(ourArray, 2, 0, 1, idle))
			})
		}
	}
}

func TestTheClosedDataOpenAfterADiskThatNeedsNoRead(t *testing.T) {
	t.Parallel()

	for mounts, closed := range map[string]bool{
		mounted("/", "/persist/large"):                  true,
		mounted("/", "/persist/large", "/persist/fast"): false,
	} {
		empty := toOpen()
		empty.asked, empty.changed["proc/self/mountinfo"] = returnName, mounts
		empty.prints[raw+"5"+block] = written(ourArray, 2, 0, 1, idle)
		code, text, seen := attempt(t, empty)
		if code != 0 || !slices.Contains(seen, addOld) ||
			(seen[len(seen)-1] == startRead) != closed {
			t.Errorf("run() = %d, %q, %q, want closed data, %t, to open", code, text, seen, closed)
		}
	}
}

func TestADeviceThatTheKernelRemovesHasNoName(t *testing.T) {
	t.Parallel()

	const leaves = "sys/class/block/dm-21/dm/name"
	files, links := server(t, map[string]string{leaves: "read-fast"}).(fs.ReadLinkFS)
	if !links {
		t.Fatal("the files have no links")
	}
	for _, gone := range []error{syscall.EINVAL, syscall.ENODEV, syscall.EIO} {
		answers(t, "status", leaving{files, gone, leaves}, 0,
			"fast: whole\nlarge: whole\nsystem: whole\n")
	}
	answers(t, "status", leaving{files, syscall.EACCES, leaves}, 70,
		"monad-disks: read the kernel: open "+leaves+": permission denied\n")
}

func TestTheClosedDataSayWhyTheyStayClosed(t *testing.T) {
	t.Parallel()

	place := fast + "dev-dm-5/slot"
	synctest.Test(t, func(t *testing.T) {
		never := toOpen()
		never.gone, never.changed[place] = nil, "none"
		code, text, seen := attempt(t, never)
		if code != 70 || slices.Contains(seen, opensAll) {
			t.Errorf("run() = %d, %q, %q, want a place that never comes named", code, text, seen)
		}
		held := toOpen()
		held.gone, held.fails = nil, "dmsetup remove --retry read-fast"
		held.changed["sys/class/block/dm-21/dm/name"] = "read-fast"
		joins(t, held, 70, "monad-disks: a step failed\n", []string{held.fails})
		whole := toOpen()
		whole.gone, whole.fails = nil, opensAll
		joins(t, whole, 70, "monad-disks: a step failed\n", []string{opensAll})
		for _, file := range []string{place, fast + "degraded"} {
			unread := toOpen()
			unread.gone, unread.changed[file] = nil, folder
			joins(
				t,
				unread,
				70,
				"monad-disks: read the kernel: read "+file+": is a directory\n",
				nil,
			)
		}
	})
}

func TestReturnLeavesToAReadTheWaitForAPlace(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		closed := toOpen()
		closed.asked = returnName
		closed.prints[raw+"5"+block] = written(ourArray, 2, 0, 1, idle)
		closed.effects[addOld] = map[string]string{fast + "dev-dm-5/slot": "none"}
		closed.changed[fast+"sync_action"] = "resync"
		code, text, seen := attempt(t, closed)
		if want := []string{noneYet, startRead}; code != 0 || text != "" ||
			!slices.Equal(seen[len(seen)-2:], want) {
			t.Errorf("run() = %d, %q, %q, want it to end with %q", code, text, seen, want)
		}
	})
}

func TestHideMakesAFileThatNobodySees(t *testing.T) {
	t.Parallel()

	home := t.TempDir()
	file, letGo, hideErr := sets.Hide(home, 1<<20)
	if hideErr != nil {
		t.Fatal(hideErr)
	}
	held, statErr := os.Stat(file)
	if statErr != nil || held.Size() != 1<<20 || held.Mode() != 0o600 {
		t.Fatalf("Hide() gives %v, %v, want 1 MiB that only root reads", held, statErr)
	}
	seen, listErr := os.ReadDir(home)
	if listErr != nil || len(seen) > 0 {
		t.Errorf("Hide() leaves %v, %v, want a file with no name", seen, listErr)
	}
	if after := unhidden(t, file, letGo); after != nil && os.SameFile(held, after) {
		t.Error("Hide() holds the file after it is let go")
	}
}

func TestHideSaysWhyItCannot(t *testing.T) {
	t.Parallel()

	home := t.TempDir()
	for name, test := range map[string]struct {
		folder string
		want   string
		size   int
	}{
		"in a folder that is not there": {home + "/none", "measure " + home + "/none: no such", 0},
		"in a system that takes no writes": {"/proc/self", "the system takes no writes, and sudo " +
			"journalctl --boot --grep=BTRFS may say why: open /proc/self: ", 0},
		"with no room": {home, "too little room in the system: " + home + " has ", 1 << 60},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			_, _, hideErr := sets.Hide(test.folder, test.size)
			if hideErr == nil || !strings.HasPrefix(hideErr.Error(), test.want) {
				t.Errorf("Hide() = %v, want %q", hideErr, test.want)
			}
		})
	}
	_, _, hideErr := sets.Hide(home, 1<<60)
	var free, size, more int
	_, said, _ := strings.Cut(hideErr.Error(), " has ")
	_, scanErr := fmt.Sscanf(
		said, "%d MiB free of the %d that this needs, so free %d there", &free, &size, &more,
	)
	if scanErr != nil || size != 1<<40 || free+more != size && free+more != size+1 {
		t.Errorf("Hide() = %v, %v, want the room that is missing", hideErr, scanErr)
	}
}

func hider(step sets.Runner) sets.Hider {
	//nolint:wrapcheck // The program under test sees the failure as the kernel gives it.
	return func(folder string, size int) (string, func() error, error) {
		_, failure := step(context.Background(), "", "hide", folder, strconv.Itoa(size))

		return "/proc/1/fd/3", func() error {
			_, goErr := step(context.Background(), "", "let", "go")

			return goErr
		}, failure
	}
}

func openings() (begins, reads, enters []string) {
	kept := func(parts string) []string {
		record := strings.ReplaceAll(firstRead, "system", "fast")

		return writes(strings.Replace(record, "[0]", parts, 1), "/"+keptFast)
	}
	judges := []string{
		backs + "5", backs + "1", raw + "5" + block, raw + "4" + block,
	}

	return slices.Concat(judges, []string{
			hideNew, loopNew, "let go", newKey, "losetup --detach /dev/loop7", openOld,
			"read | blockdev --getsz /dev/mapper/read-fast", copyFast, mountFast, unwound,
		}), slices.Concat([]string{
			"reading what md_fast holds on integrity-fast-0 before it adds integrity-fast-1 of " +
				"/disk/b again: 1 of 1 parts of 16 GiB are left, and monad-disks status says how " +
				"much is left",
			strings.Replace(headers, "system", "fast", 1),
		}, kept("null"), []string{partFast, fills}, kept("[0]"), []string{
			"each block that md_fast holds reads", leaveFast,
		}),
		slices.Concat(judges, []string{"rm --force /" + keptFast}, unchecked("md_fast"),
			[]string{addOld, "writemostly | tee /sys/block/md_fast/md/dev-dm-5/state"})
}

func toOpen() *trial {
	test, names := away(), "sys/class/block/dm-2%/dm/name"
	name := func(number string) string { return strings.Replace(names, "%", number, 1) }
	test.asked, test.size = readName, 1<<30
	test.layout = withReads(test.layout)
	test.gone = []string{fast + "dev-dm-5/"}
	test.changed[fast+"degraded"] = "1"
	test.changed["proc/self/mountinfo"] = mounted("/", "/persist/large")
	test.prints[raw+"5"+block] = written(ourArray, 1, 0, 1)
	test.prints[loopNew] = "/dev/loop7\n"
	test.prints["read | blockdev --getsz /dev/mapper/read-fast"] = "4096\n"
	test.prints[fills] = "0 4096 snapshot 16/2097152 16"
	test.effects[newKey] = map[string]string{name("0"): "read-fast-new"}
	test.effects[openOld] = map[string]string{name("1"): "read-fast"}
	test.effects[copyFast] = map[string]string{name("2"): "read-fast-copy"}
	test.effects[mountFast] = map[string]string{
		"proc/self/mountinfo": mounted("/", "/persist/large", "/run/monad-disks-read"),
	}
	test.effects[leaveFast] = map[string]string{
		"proc/self/mountinfo": mounted("/", "/persist/large"),
		name("0"):             "", name("1"): "", name("2"): "",
	}
	test.effects[addOld] = map[string]string{
		fast + "dev-dm-5/state": "spare", fast + "dev-dm-5/slot": "1",
	}

	return test
}

func unhidden(t *testing.T, file string, letGo func() error) os.FileInfo {
	t.Helper()

	kept, openErr := os.DirFS("/").Open(strings.TrimPrefix(file, "/"))
	if failure := errors.Join(openErr, letGo()); failure != nil {
		t.Fatal(failure)
	}
	after, statErr := os.Stat(file)
	if closeErr := kept.Close(); closeErr != nil {
		t.Error(closeErr)
	}
	if statErr != nil {
		return nil
	}

	return after
}

func withReads(layout string) string {
	const array = `"return": "monad-disks-return.service", "array": "md_fast"`

	return strings.Replace(withRead(layout), array, `"read": {
		"unit": "monad-disks-read.service", "key": "/keys/fast",
		"result": "/var/lib/monad-disks/md_fast-read.json"}, `+array, 1)
}

// saysWhyOrOpens adds the disk whose superblock is left, and wants the data open, or the reason.
func saysWhyOrOpens(t *testing.T, why string, after map[string]string, left string) {
	t.Helper()

	synctest.Test(t, func(t *testing.T) {
		back := toOpen()
		maps.Copy(back.effects[addOld], after)
		back.prints[raw+"5"+block] = left
		code, _, seen := attempt(t, back)
		opens, says := slices.Contains(seen, opensAll), slices.Contains(seen, staysShut+why)
		if code != 0 || opens != (why == "") || says == opens {
			t.Errorf("run() = %d, %q, want it to open the data, or say %q", code, seen, why)
		}
	})
}
