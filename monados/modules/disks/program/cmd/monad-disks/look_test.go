// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Names and fixtures are the specification.
package main

import (
	"context"
	"maps"
	"os/exec"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/andreaaazo/monad/monados/modules/disks/program/internal/sets"
)

const (
	endLook  = "systemctl stop monad-disks-look*"
	holdFast = "dmsetup create look-old-fast-leg --readonly --table 0 8192 linear " +
		"/dev/dm-5 2048"
	holdSystem = "dmsetup create look-old-system-leg --readonly --table 0 8192 linear " +
		"/dev/dm-1 2048"
	ended    = "monad-disks: context canceled\n"
	header   = "read | mdadm --examine /dev/dm-"
	hideLook = "hide /run/monad-disks-look 268435456"
	openLook = "hand | systemd-run --pty --wait --collect --quiet --unit=monad-disks-look " +
		"--setenv=PATH --property=User=root --property=PrivateMounts=yes " +
		"--property=TemporaryFileSystem=/run/monad-disks-look:mode=0700,size=768M " +
		"--property=WorkingDirectory=/run/monad-disks-look --property=SendSIGHUP=yes " +
		"--property=TimeoutStopSec=5 --property=ExecStopPost=/self close-disk /self " +
		"open-disk 256 /disk/b"
	hidden  = "monad-disks: read the kernel: read sys/class/block/dm-39/dm/name: is a directory\n"
	places  = "     Array Size : 4096 KiB (4.00 MiB 4.19 MB)\n    Data Offset : 2048 sectors\n"
	letGo   = "umount --lazy /run/monad-disks-look/fast"
	resumes = "to go on with the read: sudo systemctl start --no-block monad-disks-read.service. " +
		"After it /disk/b may be written over: copy first what only that disk holds"
	shell    = "hand | bash --login"
	showsAll = "read only in /run/monad-disks-look: old/fast and old/system and fast, with their " +
		"subvolumes at the top. Copy files out of here: no disk changes. exit ends it"
	stuck = "monad-disks: a disk gives no answer, so what look opened is still held: all of it " +
		"closes by itself once that disk answers, and a restart of the server does not end before"
)

func TestLookOpensAShellThatAUnitHolds(t *testing.T) {
	t.Parallel()

	joins(t, toLook("look /disk/b"), 0, "", []string{stopRead, openLook, resumes})

	for memory, want := range map[string]string{
		"8388608 3145728": openLook,
		"8388608 2097152": strings.NewReplacer("768M", "510M", " 256 ", " 170 ").Replace(openLook),
		"8388608 1146880": strings.NewReplacer("768M", "48M", " 256 ", " 16 ").Replace(openLook),
		"983040 589824":   strings.NewReplacer("768M", "48M", " 256 ", " 16 ").Replace(openLook),
	} {
		tight := toLook("look /disk/b")
		total, free, _ := strings.Cut(memory, " ")
		tight.changed["proc/meminfo"] = "MemTotal: " + total + " kB\nMemFree: 1 kB\n" +
			"MemAvailable:   " + free + " kB\n"
		joins(t, tight, 0, "", []string{stopRead, want, resumes})
	}

	left := toLook("look /disk/b")
	left.changed["sys/class/block/dm-20/dm/name"] = "read-fast"
	steps := []string{stopRead, "dmsetup remove --retry read-fast", openLook, resumes}
	joins(t, left, 0, "", steps)
	for place, line := range steps[:3] {
		left.fails = line
		code, text, seen := attempt(t, left)
		if code != 70 || text != "monad-disks: a step failed\n" || seen[place] != line ||
			slices.Contains(seen[place+1:], openLook) || seen[len(seen)-1] != resumes {
			t.Errorf("run() = %d, %q, %q, want it to stop at %q", code, text, seen, line)
		}
	}
}

func TestLookRefusesWhatHoldsNothingOld(t *testing.T) {
	t.Parallel()

	const inUse = "/disk/%s has nothing old to show:\n  "
	for want, change := range map[string]func(test *trial){
		"/disk/z is not a disk of this server: monad-disks status names those that are out\n": func(
			test *trial,
		) {
			test.asked = "look /disk/z"
		},
		strings.Replace(inUse, "%s", "a", 1) + "integrity-fast-0 is in md_fast\n  " +
			"integrity-system-0 is in md_system\n": func(test *trial) {
			test.asked = "look /disk/a"
		},
		strings.Replace(inUse, "%s", "b", 1) + "the disk is missing\n  large-1 is of a btrfs, " +
			"which only its other disks open\n  the disk is missing\n": func(test *trial) {
			test.gone = append(test.gone, "disk/b")
		},
		strings.Replace(inUse, "%s", "a", 1) + "md_fast does not run, so integrity-fast-0 may be " +
			"the only copy in use, not an old one: monad-disks status says what it misses\n  " +
			"integrity-system-0 is in md_system\n": func(test *trial) {
			test.asked = "look /disk/a"
			test.gone = append(test.gone, "sys/block/md_fast/")
		},
		strings.Replace(inUse, "%s", "b", 1) + "integrity-fast-1 is in md_fast\n  large-1 is of " +
			"a btrfs, which only its other disks open\n  " +
			"integrity-system-1 is in md_system\n": func(test *trial) {
			test.gone = nil
			test.changed[system+"dev-dm-1/state"] = "faulty"
			test.changed[system+"dev-dm-1/slot"] = "none"
		},
		"nothing was opened: it needs 1120 MiB of memory free, and 1119 are\n": func(test *trial) {
			test.changed["proc/meminfo"] = "MemTotal: 8388608 kB\nMemAvailable: 1145856 kB\n"
		},
	} {
		test := toLook("look /disk/b")
		change(test)
		joins(t, test, 65, "monad-disks: "+want, nil)
	}
	joins(t, lookedAt("look /disk/b"), 65, "monad-disks: look is open already. To end it: sudo "+
		"systemctl stop 'monad-disks-look*' && sudo monad-disks close-disk\n", nil)
	unnamed := toLook("look /disk/b")
	unnamed.lost = errStep
	joins(t, unnamed, 70, "monad-disks: a step failed\n", nil)
	broken := toLook("look /disk/b")
	broken.changed["proc/meminfo"] = folder
	joins(t, broken, 70, "monad-disks: read the kernel: read proc/meminfo: is a directory\n", nil)
	for _, asked := range []string{"look /disk/b", "look /disk/a", "open-disk 256 /disk/b"} {
		blind := toLook(asked)
		blind.changed["sys/class/block/dm-39/dm/name"] = folder
		joins(t, blind, 70, hidden, nil)
	}
}

func TestLookSaysThatItEnded(t *testing.T) {
	t.Parallel()

	for want, how := range map[string]error{
		"look ended: a line above says why, or another command ended it, as join, replace, or a " +
			"start of the return or of the read": &exec.ExitError{},
		"executable file not found in $PATH": exec.ErrNotFound,
	} {
		test := toLook("look /disk/b")
		test.fails, test.how = openLook, how
		joins(t, test, 70, "monad-disks: "+want+"\n", []string{stopRead, openLook, resumes})
	}
}

func TestOpenDiskShowsEachPartReadOnly(t *testing.T) {
	t.Parallel()

	steps := slices.Concat(
		[]string{header + "5", holdFast, header + "1", holdSystem},
		opensLook("old-fast", "--key-file=/keys/fast /dev/mapper/look-old-fast-leg"),
		opensLook("old-system", "--key-file=/dev/disk/by-partuuid/5d4b --keyfile-size=4096 "+
			"/dev/mapper/look-old-system-leg"),
		opensLook("fast", "--key-file=/keys/fast /dev/md_fast"),
	)
	ends := []string{
		"not here: large-1 is of a btrfs, which only its other disks open", showsAll, shell, letGo,
	}
	joins(t, toLook("open-disk 256 /disk/b"), 0, "", slices.Concat(steps, ends))
	for shown, lines := range map[string][]string{
		"old/system and fast":     {header + "5", holdFast, lastOf("old-fast")},
		"old/fast and fast":       {header + "1", holdSystem, lastOf("old-system")},
		"old/fast and old/system": {lastOf("fast")},
	} {
		others := strings.Replace(showsAll, "old/fast and old/system and fast", shown, 1)
		for _, line := range lines {
			showsOthers(t, line, others)
		}
	}
	nothing := toLook("open-disk 256 /disk/b")
	nothing.fails = hideLook
	code, text, seen := attempt(t, nothing)
	if code != 70 || text != "monad-disks: nothing opens: the lines above say why\n" ||
		slices.Contains(seen, shell) {
		t.Errorf("run() = %d, %q, %q, want no shell with nothing in it", code, text, seen)
	}
}

func TestOpenDiskAsksThePassphraseWhenTheKeyDoesNotOpen(t *testing.T) {
	t.Parallel()

	const key = "--key-file=/dev/disk/by-partuuid/5d4b --keyfile-size=4096 "
	unlocks := "cryptsetup open --readonly --disable-locks " + key +
		"/dev/mapper/look-old-system-leg look-old-system"
	asks := "hand | " + strings.Replace(unlocks, key, "", 1)
	test := toLook("open-disk 256 /disk/b")
	test.fails = unlocks
	code, text, seen := attempt(t, test)
	place := slices.Index(seen, asks)
	if code != 0 || text != "" || place < 1 || seen[place-1] != unlocks ||
		!slices.Contains(seen, shell) {
		t.Errorf("run() = %d, %q, %q, want it to ask after the key", code, text, seen)
	}
	test.breaks = asks
	code, text, seen = attempt(t, test)
	if code != 0 || text != "" ||
		!slices.Contains(seen, "not here: old/system does not open: a step failed") {
		t.Errorf("run() = %d, %q, %q, want no system without the passphrase", code, text, seen)
	}
}

func TestOpenDiskShowsOnlyWhatIsOut(t *testing.T) {
	t.Parallel()

	inUse := toLook("open-disk 16 /disk/b")
	inUse.changed["proc/self/mountinfo"] = mounted("/", "/persist/large", "/persist/fast")
	inUse.changed[system+"dev-dm-1/state"] = "in_sync"
	inUse.gone = slices.DeleteFunc(inUse.gone, func(name string) bool {
		return strings.HasPrefix(name, system)
	})
	_, text, seen := attempt(t, inUse)
	said := strings.Replace(showsAll, ": old/fast and old/system and fast,", ": old/fast,", 1)
	if text != "" || !slices.Contains(seen, "not here: integrity-system-1 is in md_system") ||
		!slices.Contains(seen, said) || slices.Contains(seen, holdSystem) ||
		!slices.Contains(seen, "hide /run/monad-disks-look 16777216") {
		t.Errorf("run() = %q, %q, want only the old fast data", text, seen)
	}

	open := toLook("open-disk 256 /disk/b")
	open.changed["sys/class/block/dm-29/dm/name"] = "fast"
	open.prints["read | blockdev --getsz /dev/mapper/fast"] = "4096"
	_, text, seen = attempt(t, open)
	if text != "" || !slices.Contains(seen, "dmsetup create look-fast-copy --table 0 4096 "+
		"snapshot /dev/mapper/fast /dev/mapper/look-fast-new N 8") {
		t.Errorf("run() = %q, %q, want the data read through the LUKS that is open", text, seen)
	}
}

func TestOpenDiskSaysWhyADiskDoesNotOpen(t *testing.T) {
	t.Parallel()

	const (
		fills = "read | dmsetup status look-old-fast-copy"
		mount = "mount --mkdir=0700 --types btrfs --options ro,nosuid,nodev,noexec " +
			"/dev/mapper/look-old-fast-copy /run/monad-disks-look/old/fast"
	)
	for want, change := range map[string]func(test *trial){
		"integrity-fast-1 does not open: its array header does not say where its data are": func(
			test *trial,
		) {
			test.prints[header+"5"] = "Data Offset : 2048 sectors\n"
		},
		"integrity-system-1 does not open: its array header does not say where its data are": func(
			test *trial,
		) {
			test.prints[header+"1"] = "Array Size : 4096 KiB\n"
		},
		"old/fast does not open: the copy of what its opening changes filled up or was not " +
			"written: 256 MiB in /run/monad-disks-look": func(test *trial) {
			test.fails, test.prints[fills] = mount, "0 4096 snapshot Invalid"
		},
		"old/fast does not open: executable file not found in $PATH": func(test *trial) {
			test.fails, test.how, test.breaks = mount, exec.ErrNotFound, fills
		},
	} {
		test := toLook("open-disk 256 /disk/b")
		change(test)
		code, text, seen := attempt(t, test)
		if code != 0 || text != "" || !slices.Contains(seen, "not here: "+want) {
			t.Errorf("run() = %d, %q, %q, want the others, and %q", code, text, seen, want)
		}
	}
	joins(t, toLook("open-disk x /disk/b"), 70,
		"monad-disks: strconv.Atoi: parsing \"x\": invalid syntax\n", nil)
	gone := toLook("open-disk 256 /disk/a")
	joins(t, gone, 65, "monad-disks: /disk/a has nothing old to show:\n  "+
		"integrity-fast-0 is in md_fast\n  integrity-system-0 is in md_system\n", nil)

	synctest.Test(t, func(t *testing.T) {
		silent := toLook("open-disk 256 /disk/b")
		silent.hangs = header + "5"
		code, _, seen := attempt(t, silent)
		if code != 0 || !slices.Contains(seen, "not here: integrity-fast-1 does not open: it gave "+
			"no answer in 15s") {
			t.Errorf("run() = %d, %q, want the others, and the silent one named", code, seen)
		}
	})
}

func TestOpenDiskEndsAsItsShellDoes(t *testing.T) {
	t.Parallel()

	for want, how := range map[string]error{
		"": &exec.ExitError{},
		"monad-disks: executable file not found in $PATH\n": exec.ErrNotFound,
	} {
		test := toLook("open-disk 256 /disk/b")
		test.fails, test.how = shell, how
		if code, text, _ := attempt(t, test); text != want || (code == 0) != (want == "") {
			t.Errorf("run() = %d, %q after %v, want %q", code, text, how, want)
		}
	}
	test := toLook("open-disk 256 /disk/b")
	test.fails, test.how, test.cut = shell, &exec.ExitError{}, shell
	code, text, seen := attempt(t, test)
	if code != 70 || text != ended || seen[len(seen)-1] != letGo {
		t.Errorf("run() = %d, %q, %q, want the end by another command said", code, text, seen)
	}
	held := toLook("open-disk 256 /disk/b")
	held.fails = letGo
	code, text, _ = attempt(t, held)
	if code != 70 || text != "monad-disks: a step failed\n" {
		t.Errorf("run() = %d, %q, want it to say what it did not let go", code, text)
	}
}

func TestCloseDiskRemovesEachDeviceAfterWhatHoldsIt(t *testing.T) {
	t.Parallel()

	const closes = "dmsetup remove --deferred look-fast-copy look-old-fast-copy look-fast " +
		"look-fast-new look-old-fast look-old-fast-leg look-old-fast-new"
	joins(t, toLook("close-disk"), 0, "", nil)
	gone, blind := unlooked(lookedAt("close-disk")), "sys/class/block/dm-39/dm/name"
	for want, change := range map[string]func(left *trial){
		"": func(left *trial) { left.later, left.late = gone, time.Second },
		stuck + "\n": func(left *trial) {
			left.later, left.late = gone, 3*time.Second
		},
		"monad-disks: a step failed\n": func(left *trial) { left.fails = closes },
		"monad-disks: context deadline exceeded\n": func(left *trial) {
			left.leaves = time.Second
		},
		hidden: func(left *trial) {
			left.later, left.late = map[string]string{blind: folder}, time.Second
		},
	} {
		synctest.Test(t, func(t *testing.T) {
			left := lookedAt("close-disk")
			change(left)
			joins(t, left, map[bool]int{true: 0, false: 70}[want == ""], want, []string{closes})
		})
	}
}

func TestAnOldDiskComesBackOnceLookEnds(t *testing.T) {
	t.Parallel()

	for _, asked := range []string{returnName, readName} {
		test, left := lookedAt(asked), lookedAt(asked)
		test.effects = maps.Clone(test.effects)
		test.effects[endLook] = unlooked(test)
		_, _, free := attempt(t, toLook(asked))
		_, _, seen := attempt(t, test)
		if !slices.Equal(seen, append([]string{endLook}, free...)) {
			t.Errorf("run(%s) does %q, want look ended first, then %q", asked, seen, free)
		}
		test.fails = endLook
		code, text, _ := attempt(t, test)
		if code != 70 || !strings.Contains(text, "a step failed") {
			t.Errorf("run(%s) = %d, %q, want it to say that look did not end", asked, code, text)
		}
		code, text, seen = attempt(t, left)
		if code != 70 || !strings.HasPrefix(text, stuck) || (asked == readName && len(seen) > 1) {
			t.Errorf("run(%s) = %d, %q, %q, want it to say what is held", asked, code, text, seen)
		}
	}
}

func TestLookNeedsRootAndADisk(t *testing.T) {
	t.Parallel()

	for asked, want := range map[string]string{
		"look": usage, "look /disk/a /disk/b": usage, "open-disk /disk/b": usage,
		"close-disk /disk/b": usage,
		"look /disk/b":       "monad-disks: look needs root: run it through sudo\n",
		"open-disk 1 /b":     "monad-disks: open-disk needs root: run it through sudo\n",
		"close-disk":         "monad-disks: close-disk needs root: run it through sudo\n",
	} {
		code := map[bool]int{true: 64, false: 77}[want == usage]
		answers(t, asked, nil, code, want)
	}
}

func TestOpenDiskFindsTheDataOfADiskWhoseSuperblockWasErased(t *testing.T) {
	t.Parallel()

	for left, opened := range map[string]bool{
		strings.Repeat("\x00", 8192): true, "no superblock": false,
	} {
		test := toLook("open-disk 256 /disk/b")
		test.fails, test.prints[raw+"1"+block] = header+"1", left
		test.prints[header+"0"] = places
		code, text, seen := attempt(t, test)
		if slices.Contains(seen, holdSystem) != opened {
			t.Errorf("run() = %d, %q, %q, want the old system opened: %t", code, text, seen, opened)
		}
	}
}

func unlooked(test *trial) map[string]string {
	gone := make(map[string]string)
	for name := range test.changed {
		if strings.HasPrefix(name, "sys/class/block/dm-3") {
			gone[name] = ""
		}
	}

	return gone
}

func showsOthers(t *testing.T, line, others string) {
	t.Helper()

	test := toLook("open-disk 256 /disk/b")
	test.fails = line
	code, text, seen := attempt(t, test)
	named := slices.ContainsFunc(seen, func(said string) bool {
		return strings.HasPrefix(said, "not here: ") &&
			strings.HasSuffix(said, " does not open: a step failed")
	})
	if code != 0 || text != "" || !named || !slices.Contains(seen, others) ||
		slices.Contains(seen, letGo) != strings.Contains(others, "and fast,") {
		t.Errorf("run() = %d, %q, %q, want %q", code, text, seen, others)
	}
}

func hander(step sets.Runner) sets.Hander {
	//nolint:wrapcheck // The program under test sees the failure as the command gives it.
	return func(ctx context.Context, words ...string) error {
		_, handErr := step(ctx, "hand", words...)

		return handErr
	}
}

func lastOf(name string) string {
	lines := opensLook(name, "")

	return lines[len(lines)-1]
}

func opensLook(name, from string) []string {
	mapped := "/dev/mapper/look-" + name

	return []string{
		hideLook, loopNew, "let go", "cryptsetup open --type plain --cipher aes-xts-plain64 " +
			"--key-size 512 --key-file /dev/urandom /dev/loop7 look-" + name + "-new",
		"losetup --detach /dev/loop7",
		"cryptsetup open --readonly --disable-locks " + from + " look-" + name,
		"read | blockdev --getsz " + mapped,
		"dmsetup create look-" + name + "-copy --table 0 4096 snapshot " + mapped + " " + mapped +
			"-new N 8",
		"mount --mkdir=0700 --types btrfs --options ro,nosuid,nodev,noexec " + mapped + "-copy " +
			"/run/monad-disks-look/" + strings.Replace(name, "-", "/", 1),
	}
}

func lookedAt(asked string) *trial {
	test := toLook(asked)
	for number, name := range []string{
		"look-old-fast-leg", "look-old-fast", "look-old-fast-new", "look-old-fast-copy",
		"look-fast", "look-fast-new", "look-fast-copy",
	} {
		test.changed["sys/class/block/dm-3"+string(rune('0'+number))+"/dm/name"] = name
	}

	return test
}

func toLook(asked string) *trial {
	test := toOpen()
	test.asked = asked
	test.gone = append(test.gone, system+"dev-dm-1/")
	test.changed["proc/meminfo"] = "MemTotal: 8388608 kB\nMemAvailable: 3145728 kB\n"
	for _, leg := range []string{"1", "5"} {
		test.prints[header+leg] = places
	}
	for _, name := range []string{"fast", "old-fast", "old-system"} {
		test.prints["read | blockdev --getsz /dev/mapper/look-"+name] = "4096\n"
		test.prints["read | dmsetup status look-"+name+"-copy"] = "0 4096 snapshot 16/2048 16"
	}

	return test
}
