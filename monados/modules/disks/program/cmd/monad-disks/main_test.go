// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:funlen,goconst,godoclint,maintidx // Names and fixtures are the specification.
package main

import (
	"cmp"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/andreaaazo/monad/monados/modules/disks/program/internal/sets"
)

const (
	asideDisks = "run/monad-disks-return/aside"
	apartNow   = "; this start found it one write apart from the disks in use, as a power cut " +
		"can leave a good disk, so it has to be copied again"
	behindB    = "integrity-system-1 /disk/b\n"
	behindFile = "run/monad-disks-behind"
	btrfs      = "sys/fs/btrfs/1b4e28ba/"
	shut       = "\n  nothing changes on these files: they stay closed until each of their disks " +
		"is back or replaced\n"
	barred    = "  they stay closed while one of their disks is set aside\n"
	clean     = "write_errs 0\nread_errs 0\nflush_errs 0\ncorruption_errs 0\ngeneration_errs 0"
	fast      = "sys/block/md_fast/md/"
	erased    = "nothing, as the file goes away"
	folder    = "a folder, which cannot be read as a file"
	first     = reached + dead
	answered  = ", but only once /disk/b gives an answer again: until then it does not end"
	afterCopy = "connect each disk that is missing, " + meanwhile +
		"then run sudo systemctl reboot" + dead
	plugged = "sys/class/block/sdk1/uevent"
	reached = "connect each disk that is missing, then run sudo systemctl reboot"
	dead    = "; if one is dead, put a new one in its place: monad-disks --help says how"
	freed   = " as it is, or take it out and put a new disk in its place: monad-disks --help " +
		"says how. Keep it: it may hold the only copy of some files\n"
	kept = "\n  each copy of these files is kept: one was used without the other, so each may " +
		"hold files that the other lacks\n"
	keepIt = "  once you have looked at both, to keep the disks in use, and erase for good what " +
		"is set aside of "
	keepOne   = keepIt + "system" + keepRun
	keepRun   = ", run sudo monad-disks keep /disk/"
	lastWrite = "," + wroteOn
	pieces    = "  no copy holds some of those blocks, and a file may have lost a piece there\n"
	layout    = "etc/monad-disks/layout.json"
	never     = "  never mount them by hand with the option degraded: on one disk, then on the " +
		"other, it loses files of both\n"
	allBack  = ", and each of its disks is back: "
	restarts = allBack + "run sudo systemctl reboot; if it still does " +
		"not run, sudo journalctl --boot --unit=monad-arrays.service says why\n"
	silentDisks = "run/monad-disks-silent"
	starts      = "31 21 8:1 / /boot/esp-1 rw - vfat /dev/sdb1 rw,fmask=0077\n" +
		"32 21 8:2 / /boot/esp-2 rw - vfat /dev/sdc1 rw,fmask=0077\n" +
		"33 21 8:3 / /boot/esp-3 rw - vfat /dev/sdd1 rw,fmask=0077\n" +
		"34 21 8:4 / /boot/esp-4 rw - vfat /dev/sde1 rw,fmask=0077\n"
	settles = "first mend, or wait for, each other fault that monad-disks status names, or " +
		"copy the data elsewhere, as a restart now may close more of it"
	reopens = " is not open: run sudo systemctl reboot, which may not end while its disk " +
		"gives no answer"
	stopped   = "fast: not whole\n  md_fast does not run\nlarge: whole\nsystem: whole\n"
	system    = "sys/block/md_system/md/"
	together  = " as it is, " + first + ". With each of them, it may come back by itself\n"
	onceEnded = " as it is, " + keeps + typed + connects + dead + ". With each of them, it may " +
		"come back by itself\n"
	wroteOn = " last written Sun Dec 20 08:02:11 2026\n"
)

const declared = `{"systemSize": 512, "stick": "5d4b", "stickSize": 4096,
	"try": {"unit": "monad-disks-try-stick.service",
		"result": "/var/lib/monad-disks/stick.json"}, "apart": "/var/lib/monad-disks/apart",
	"mounts": {"fast": "/persist/fast", "large": "/persist/large"}, "sets": {
		"fast": {"check": {"unit": "monad-disks-md-check@md_fast.service",
			"result": "/var/lib/monad-disks/md_fast.json"},
			"scrub": {"unit": "btrfs-scrub@persist-fast.service",
			"result": "/var/lib/monad-disks/fast.json"},
			"return": "monad-disks-return.service", "array": "md_fast", "members": [
			{"name": "integrity-fast-0", "disk": "/disk/a", "partition": "/disk/a-part3"},
			{"name": "integrity-fast-1", "disk": "/disk/b", "partition": "/disk/b-part4"}]},
		"large": {"scrub": {"unit": "btrfs-scrub@persist-large.service",
			"result": "/var/lib/monad-disks/large.json"}, "metadata": "raid1", "members": [
			{"name": "large-1", "disk": "/disk/b", "partition": "/disk/b-part3"},
			{"name": "large-2", "disk": "/disk/c", "partition": "/disk/c-part3"}]},
		"system": {"check": {"unit": "monad-disks-md-check@md_system.service",
			"result": "/var/lib/monad-disks/md_system.json"},
			"scrub": {"unit": "btrfs-scrub@-.service",
			"result": "/var/lib/monad-disks/system.json"},
			"return": "monad-disks-return.service", "array": "md_system", "members": [
			{"name": "integrity-system-0", "disk": "/disk/a", "partition": "/disk/a-part2"},
			{"name": "integrity-system-1", "disk": "/disk/b", "partition": "/disk/b-part2"}
		], "spares": [
			{"name": "integrity-system-2", "disk": "/disk/c", "partition": "/disk/c-part2"},
			{"name": "integrity-system-3", "disk": "/disk/d", "partition": "/disk/d-part2"}]}}}`

func TestStatusNamesEachFault(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		files map[string]string
		want  string
		gone  []string
	}{
		"a dead disk": {
			gone: []string{"disk/a"},
			want: `fast: not whole
  /disk/a: the disk is missing
large: whole
system: not whole
  /disk/a: the disk is missing
`,
		},
		"disks that came back empty, or under another name, or after the initrd": {
			files: map[string]string{"disk/c-part3": "->../dev/sde3"},
			gone:  []string{"disk/b-part3", "sys/class/block/dm-3/"},
			want: `fast: whole
large: not whole
  /disk/b: large-1 is open on a disk that went away
  /disk/c: large-2 is open on a disk that went away
system: not whole
  /disk/d: integrity-system-3 is not open: ` + settles + "\n",
		},
		"sets that never started, for a disk that is dead": {
			files: map[string]string{
				"proc/self/mountinfo":   mounted("/"),
				fast + "dev-dm-5/state": "write_mostly,spare",
				fast + "dev-dm-5/slot":  "none",
			},
			gone: []string{
				fast + "degraded", "sys/class/block/dm-4/", "sys/class/block/dm-7/",
				btrfs + "devices/",
			},
			want: `fast: not whole` + shut + `  not mounted at /persist/fast
  md_fast does not run
  /disk/a: integrity-fast-0` + reopens + `
large: not whole` + shut + never + `  not mounted at /persist/large
  /disk/c: large-2` + reopens + `
system: whole
`,
		},
		"members that never joined": {
			files: map[string]string{
				btrfs + "allocation/data/single/total":     "1",
				btrfs + "allocation/metadata/single/total": "1",
				btrfs + "allocation/system/single/total":   "1",
				btrfs + "devinfo/1/missing":                "1",
			},
			gone: []string{
				btrfs + "devices/dm-6", fast + "dev-dm-5/", system + "dev-dm-3/",
			},
			want: `fast: not whole
  /disk/b: integrity-fast-1` + strayed + `large: not whole
  its data has one copy of what a missing disk did not get
  its metadata has one copy of what a missing disk did not get
  its system has one copy of what a missing disk did not get
  device 1 is gone
  /disk/b: large-1 is not in its btrfs
system: not whole
  /disk/d: integrity-system-3` + strayed,
		},
		"legs out of their arrays, one of a disk that gave no answer at the start": {
			files: map[string]string{silentDisks: "/disk/c out\n/disk/b out"},
			gone:  []string{fast + "dev-dm-5/", system + "dev-dm-1/", system + "dev-dm-3/"},
			want: `fast: not whole
  /disk/b: integrity-fast-1` + silent + `
large: whole
system: not whole
  /disk/b: integrity-system-1` + silent + `
  /disk/d: integrity-system-3` + strayed,
		},
		"legs out of their arrays, of a silent disk that no other set uses": {
			files: map[string]string{silentDisks: "/disk/b out"},
			gone: []string{
				fast + "dev-dm-5/", system + "dev-dm-1/", btrfs + "devices/dm-6",
				"sys/class/block/dm-6/",
			},
			want: `fast: not whole
  /disk/b: integrity-fast-1` + silent + changing + `large: not whole
  /disk/b: large-1` + silentStep + changing + `system: not whole
  /disk/b: integrity-system-1` + silent + changing,
		},
		"legs out of their arrays, of a silent disk whose btrfs misses the other copy": {
			files: map[string]string{
				silentDisks: "/disk/b out", "proc/self/mountinfo": mounted("/", "/persist/fast"),
			},
			gone: []string{
				"disk/c", fast + "dev-dm-5/", system + "dev-dm-1/", btrfs + "devices/",
			},
			want: `fast: not whole
  /disk/b: integrity-fast-1` + silent + `
large: not whole` + shut + "  " + reached + answered + dead + "\n" + never +
				`  not mounted at /persist/large
  /disk/c: the disk is missing
system: not whole
  /disk/b: integrity-system-1` + silent + `
  /disk/c: the disk is missing
`,
		},
		"legs out of their arrays, of a silent disk with no part in the btrfs": {
			files: map[string]string{silentDisks: "/disk/a out"},
			gone:  []string{fast + "dev-dm-4/", system + "dev-dm-0/"},
			want: `fast: not whole
  /disk/a: integrity-fast-0` + silent + changing + `large: whole
system: not whole
  /disk/a: integrity-system-0` + silent + changing,
		},
		"a leg out of its array, of a silent disk that the other array uses": {
			files: map[string]string{silentDisks: "/disk/a out"},
			gone:  []string{system + "dev-dm-0/"},
			want: `fast: whole
large: whole
system: not whole
  /disk/a: integrity-system-0` + silent + "\n",
		},
		"a leg out of its array, of a disk with a silent part that the start uses": {
			files: map[string]string{silentDisks: "/disk/b used"},
			gone:  []string{system + "dev-dm-1/"},
			want: `fast: whole
large: whole
system: not whole
  /disk/b: integrity-system-1` + silent + "\n",
		},
		"an array that did not start, whose disk is back": {
			files: map[string]string{silentDisks: "/disk/b out"},
			gone:  []string{fast + "degraded"},
			want: `fast: not whole
  md_fast does not run` + restarts + `large: whole
system: whole
`,
		},
		"an array that did not start, with a version on trial": {
			files: map[string]string{leftWord: isLeft},
			gone:  []string{fast + "degraded"},
			want: `fast: not whole
  md_fast does not run` + allBack + keeps + `
large: whole
system: whole
`,
		},
		"an array that did not start, with a copy not whole": {
			files: map[string]string{system + "dev-dm-0/bad_blocks": "8 16"},
			gone:  []string{fast + "degraded"},
			want: `fast: not whole
  md_fast does not run` + allBack + settles + `
large: whole
system: not whole
  /disk/a: integrity-system-0 has unreadable blocks
`,
		},
		"an array that did not start, whose disk is still silent": {
			files: map[string]string{
				silentDisks: "/disk/b out", system + "dev-dm-1/state": "faulty",
			},
			gone: []string{fast + "degraded"},
			want: `fast: not whole
  md_fast does not run
large: whole
system: not whole
  /disk/b: integrity-system-1 is faulty
`,
		},
		"an array that did not start, whose disk has a silent part": {
			files: map[string]string{silentDisks: "/disk/b used"},
			gone:  []string{fast + "degraded"},
			want:  stopped,
		},
		"an array that did not start, on a server where no unit adds its disks": {
			files: map[string]string{
				layout: strings.ReplaceAll(declared, "monad-disks-return.service", ""),
			},
			gone: []string{fast + "degraded"},
			want: stopped,
		},
		"a btrfs closed, for a disk that is missing": {
			files: map[string]string{"proc/self/mountinfo": mounted("/", "/persist/fast")},
			gone:  []string{"disk/c", btrfs + "devices/"},
			want: `fast: whole
large: not whole` + shut + "  " + first + "\n" + never + `  not mounted at /persist/large
  /disk/c: the disk is missing
system: not whole
  /disk/c: the disk is missing
`,
		},
		"a btrfs closed, for a disk that is missing, with a version on trial": {
			files: map[string]string{
				"proc/self/mountinfo": mounted("/", "/persist/fast"),
				leftWord:              isLeft,
			},
			gone: []string{"disk/c", btrfs + "devices/"},
			want: `fast: whole
large: not whole` + shut + "  " + keeps + typed + connects + dead + "\n" + never +
				`  not mounted at /persist/large
  /disk/c: the disk is missing
system: not whole
  /disk/c: the disk is missing
`,
		},
		"a btrfs closed, for a disk that is missing, with a copy at work": {
			files: map[string]string{
				"proc/self/mountinfo":   mounted("/", "/persist/fast"),
				fast + "dev-dm-4/state": "spare",
			},
			gone: []string{"disk/c", btrfs + "devices/"},
			want: `fast: not whole
  /disk/a: integrity-fast-0 is being rebuilt
large: not whole` + shut + "  " + afterCopy + "\n" +
				never + `  not mounted at /persist/large
  /disk/c: the disk is missing
system: not whole
  /disk/c: the disk is missing
`,
		},
		"an array closed, for a disk that is missing": {
			files: map[string]string{"proc/self/mountinfo": mounted("/", "/persist/large")},
			gone:  []string{"disk/a", fast + "degraded"},
			want: `fast: not whole` + shut + "  " + first + `
  not mounted at /persist/fast
  md_fast does not run
  /disk/a: the disk is missing
large: whole
system: not whole
  /disk/a: the disk is missing
`,
		},
		"an array closed, for a disk that is missing, with another out of its btrfs": {
			files: map[string]string{"proc/self/mountinfo": mounted("/", "/persist/large")},
			gone:  []string{"disk/a", fast + "degraded", btrfs + "devices/dm-6"},
			want: `fast: not whole` + shut + "  " + afterCopy + `
  not mounted at /persist/fast
  md_fast does not run
  /disk/a: the disk is missing
large: not whole
  /disk/b: large-1 is not in its btrfs
system: not whole
  /disk/a: the disk is missing
`,
		},
		"a btrfs closed, with each of its disks": {
			files: map[string]string{"proc/self/mountinfo": mounted("/", "/persist/fast")},
			gone:  []string{btrfs + "devices/"},
			want: `fast: whole
large: not whole
  not mounted at /persist/large
system: whole
`,
		},
		"a disk set aside, which other sets use": {
			files: map[string]string{
				asideDisks:          "integrity-system-1" + wroteOn,
				behindFile:          "integrity-system-1 /disk/b\n",
				ranFile:             "integrity-system-1 /disk/b 1797672601 41\n",
				system + "degraded": "1",
			},
			gone: []string{system + "dev-dm-1/"},
			want: `fast: whole
large: whole
system: not whole` + kept + `  leave /disk/b in: it holds files of fast and large too
` + look + keepOne + `a
  in use: /disk/a` + untold + `  set aside: /disk/b` +
				strings.TrimSuffix(lastWrite, "\n") + ", one write apart from the disks in use " +
				"when this server started: a power cut can leave a good disk so, and two disks " +
				"that ran apart can be so too\n" +
				`  md_system misses 1 of its 2 disks
`,
		},
		"a disk set aside, whose parts in the other sets are not open": {
			files: map[string]string{
				asideDisks: "integrity-system-1" + wroteOn,
				behindFile: behindB,
			},
			gone: []string{
				system + "dev-dm-1/", fast + "dev-dm-5/", btrfs + "devices/dm-6",
				"sys/class/block/dm-5/", "sys/class/block/dm-6/",
			},
			want: `fast: not whole
  /disk/b: integrity-fast-1 is not open
large: not whole
  /disk/b: large-1 is not open
system: not whole` + kept + `  leave /disk/b in: it holds files of fast and large too
` + look + keepOne + `a
  in use: /disk/a` + untold + `  set aside: /disk/b` + lastWrite,
		},
		"a spare set aside, with a leg not open on it and one on another disk": {
			files: map[string]string{asideDisks: "integrity-system-2" + wroteOn},
			gone: []string{
				system + "dev-dm-2/", fast + "dev-dm-4/", btrfs + "devices/dm-7",
				"sys/class/block/dm-4/", "sys/class/block/dm-7/",
			},
			want: `fast: not whole
  /disk/a: integrity-fast-0` + reopens + `
large: not whole
  /disk/c: large-2 is not open
system: not whole` + kept + `  leave /disk/c in: it holds files of large too
` + look + keepOne + `a
  in use: /disk/a, /disk/b` + untold + `  set aside: /disk/c` + lastWrite,
		},
		"a disk set aside, whose data stay closed": {
			files: map[string]string{
				asideDisks:            "integrity-fast-0" + wroteOn,
				"proc/self/mountinfo": mounted("/", "/persist/large"),
			},
			gone: []string{fast + "dev-dm-4/"},
			want: `fast: not whole` + kept + barred +
				`  leave /disk/a in: it holds files of system too
` + keepIt + "fast" + keepRun + `b
  in use: /disk/b
  set aside: /disk/a` + lastWrite + `  not mounted at /persist/fast
large: whole
system: whole
`,
		},
		"a disk set aside whole, which gave no answer at the start and then did": {
			files: map[string]string{
				asideDisks: "integrity-fast-0" + wroteOn +
					"integrity-system-0" + wroteOn,
				silentDisks: "/disk/a out",
			},
			gone: []string{fast + "dev-dm-4/", system + "dev-dm-0/"},
			want: `fast: not whole` + kept + `  leave /disk/a` + freed + keepIt +
				"fast and system" + keepRun + `b
  in use: /disk/b
  set aside: /disk/a` + lastWrite + `large: whole
system: not whole` + kept + `  leave /disk/a` + freed + look +
				keepIt + "fast and system" + keepRun + "b\n" + `  in use: /disk/b` + untold +
				`  set aside: /disk/a` + lastWrite,
		},
		"a disk set aside in one array, and out of the other": {
			files: map[string]string{
				asideDisks:  "integrity-system-0" + wroteOn,
				silentDisks: "/disk/a out",
			},
			gone: []string{fast + "dev-dm-4/", system + "dev-dm-0/"},
			want: `fast: not whole
  /disk/a: integrity-fast-0` + strayed + `large: whole
system: not whole` + kept + `  leave /disk/a in: it holds files of fast too
` + lastLine + settles + "\n" + keepOne + `b
  in use: /disk/b` + untold + `  set aside: /disk/a` + lastWrite,
		},
		"a disk set aside, with another one missing": {
			files: map[string]string{
				asideDisks: "integrity-system-0" + wroteOn,
			},
			gone: []string{"disk/d", system + "dev-dm-0/"},
			want: `fast: whole
large: whole
system: not whole` + kept + `  leave /disk/a` + together + `  in use: /disk/b` + untold +
				`  set aside: /disk/a` + lastWrite + `  /disk/d: the disk is missing
`,
		},
		"a disk set aside, with another one missing and a version on trial": {
			files: map[string]string{
				asideDisks: "integrity-system-0" + wroteOn, leftWord: isLeft,
			},
			gone: []string{"disk/d", system + "dev-dm-0/"},
			want: `fast: whole
large: whole
system: not whole` + kept + `  leave /disk/a` + onceEnded + `  in use: /disk/b` + untold +
				`  set aside: /disk/a` + lastWrite + `  /disk/d: the disk is missing
`,
		},
		"a disk set aside whole, with a spare missing": {
			files: map[string]string{
				asideDisks: "integrity-fast-0" + wroteOn +
					"integrity-system-0" + wroteOn,
			},
			gone: []string{"disk/d", fast + "dev-dm-4/", system + "dev-dm-0/"},
			want: `fast: not whole` + kept + `  leave /disk/a` + together + `  in use: /disk/b
  set aside: /disk/a` + lastWrite + `large: whole
system: not whole` + kept + `  leave /disk/a` + together + `  in use: /disk/b` + untold +
				`  set aside: /disk/a` + lastWrite + `  /disk/d: the disk is missing
`,
		},
		"a disk set aside, and a spare that is not a whole copy yet": {
			files: map[string]string{
				asideDisks:               "integrity-system-0" + wroteOn,
				system + "dev-dm-2/slot": "0", system + "dev-dm-2/state": "write_mostly,spare",
			},
			gone: []string{system + "dev-dm-0/"},
			want: `fast: whole
large: whole
system: not whole` + kept + `  leave /disk/a in: it holds files of fast too
` + lastLine + settles + "\n" + keepOne + `b
  in use: /disk/b` + untold + `  set aside: /disk/a` + lastWrite +
				`  /disk/c: the spare integrity-system-2 is in use
`,
		},
		"a disk set aside in the system, the other in the fast data": {
			files: map[string]string{
				asideDisks: "integrity-fast-0" + wroteOn + "integrity-system-1" + wroteOn,
			},
			gone: []string{fast + "dev-dm-4/", system + "dev-dm-1/"},
			want: `fast: not whole` + kept + `  leave /disk/a in: it holds files of system too
` + keepIt + "fast" + keepRun + `b
  in use: /disk/b
  set aside: /disk/a` + lastWrite + `large: whole
system: not whole` + kept + `  leave /disk/b in: it holds files of fast and large too
` + look + keepOne + `a
  in use: /disk/a` + untold + `  set aside: /disk/b` + lastWrite,
		},
		"a disk set aside in the fast data, with a spare of the system missing": {
			files: map[string]string{asideDisks: "integrity-fast-0" + wroteOn},
			gone:  []string{fast + "dev-dm-4/", "disk/d", system + "dev-dm-3/"},
			want: `fast: not whole` + kept + `  leave /disk/a in: it holds files of system too
` + keepIt + "fast" + keepRun + `b
  in use: /disk/b
  set aside: /disk/a` + lastWrite + `large: whole
system: not whole
  /disk/d: the disk is missing
`,
		},
		"disks set aside before, one copied again since and one plugged in again": {
			files: map[string]string{
				asideDisks: "integrity-system-1" + wroteOn +
					"integrity-system-3" + wroteOn,
				system + "dev-dm-1/state": "spare", "disk/d-part2": "->../dev/sdx2",
			},
			gone: []string{system + "dev-dm-3/"},
			want: `fast: whole
large: whole
system: not whole
  /disk/b: integrity-system-1 is being rebuilt
  /disk/d: integrity-system-3 is open on a disk that went away
`,
		},
		"disks that this start found one write apart, copied again and still out": {
			files: map[string]string{
				behindFile: behindB + "integrity-fast-0 /disk/a\n" +
					"integrity-system-2 /disk/c\n",
				ranFile:                   "integrity-fast-0 /disk/a 1797672601 41\n",
				system + "dev-dm-1/state": "spare",
			},
			gone: []string{fast + "dev-dm-4/"},
			want: `fast: not whole
  /disk/a: integrity-fast-0 is not in its array: run sudo ` +
				`systemctl restart monad-disks-return.service; if it stays out, sudo journalctl ` +
				`--unit=monad-disks-return.service says why` + apartNow + `
large: whole
system: not whole
  /disk/b: integrity-system-1 is being rebuilt` + apartNow + `
`,
		},
		"disks that this start found one write apart, since faulty, back and out, or another": {
			files: map[string]string{
				behindFile: "integrity-system-0 /disk/a\nintegrity-system-1 /disk/b\n" +
					"integrity-fast-0 /disk/a\nintegrity-fast-1 /disk/x\n",
				ranFile:                        "integrity-fast-1 /disk/b 1797672601 41\n",
				system + "dev-dm-0/bad_blocks": "8 16",
				system + "dev-dm-1/state":      "faulty",
			},
			gone: []string{fast + "dev-dm-4/", fast + "dev-dm-5/"},
			want: `fast: not whole
  /disk/a: integrity-fast-0 is not in its array: run sudo ` +
				`systemctl restart monad-disks-return.service; if it stays out, sudo journalctl ` +
				`--unit=monad-disks-return.service says why
  /disk/b: integrity-fast-1 is not in its array: run sudo ` +
				`systemctl restart monad-disks-return.service; if it stays out, sudo journalctl ` +
				`--unit=monad-disks-return.service says why
large: whole
system: not whole
  /disk/a: integrity-system-0 has unreadable blocks
  /disk/b: integrity-system-1 is faulty
` + unheld("btrfs-scrub@-.service", "/"),
		},
		"two disks set aside, a spare in use": {
			files: map[string]string{
				asideDisks: "integrity-system-1" + wroteOn +
					"integrity-system-2" + wroteOn,
				system + "dev-dm-3/slot": "1", system + "dev-dm-3/state": "in_sync",
			},
			gone: []string{system + "dev-dm-1/", system + "dev-dm-2/"},
			want: `fast: whole
large: whole
system: not whole` + kept + `  leave /disk/b in: it holds files of fast and large too
  leave /disk/c in: it holds files of large too
` + look + keepOne + `a
  in use: /disk/a, /disk/d` + untold + `  set aside: /disk/b` + lastWrite +
				`  set aside: /disk/c` + lastWrite +
				`  /disk/d: the spare integrity-system-3 is in use
`,
		},
		"disks set aside before, one back since and one taken out": {
			files: map[string]string{
				asideDisks: "integrity-system-0" + wroteOn +
					"integrity-system-3" + wroteOn,
			},
			gone: []string{"disk/d", system + "dev-dm-3/"},
			want: `fast: whole
large: whole
system: not whole
  /disk/d: the disk is missing
`,
		},
		"a disk set aside in an array that no disk serves": {
			files: map[string]string{
				asideDisks: "integrity-fast-0" + wroteOn,
			},
			gone: []string{fast + "dev-dm-4/", fast + "dev-dm-5/"},
			want: `fast: not whole` + kept + `  leave /disk/a in: it holds files of system too
` + "  in use: \n" + `  set aside: /disk/a` + lastWrite +
				`  /disk/b: integrity-fast-1` + strayed + `large: whole
system: whole
`,
		},
		"a disk set aside in an array that stopped since": {
			files: map[string]string{
				asideDisks: "integrity-fast-0" + wroteOn,
			},
			gone: []string{fast},
			want: `fast: not whole
  md_fast does not run` + restarts + `large: whole
system: whole
`,
		},
		"a leg out of its array, on a server where no unit adds it": {
			files: map[string]string{
				layout: strings.ReplaceAll(declared, "monad-disks-return.service", ""),
			},
			gone: []string{system + "dev-dm-1/"},
			want: `fast: whole
large: whole
system: not whole
  /disk/b: integrity-system-1 is not in its array
`,
		},
		"a btrfs whose join was cut before its end": {
			files: map[string]string{
				btrfs + "allocation/metadata/raid1c3": folder,
				btrfs + "allocation/metadata/single":  folder,
				layout: strings.Replace(
					declared, "raid1", "raid1c3", 1,
				),
			},
			want: `fast: whole
large: not whole
  its metadata has one copy of what a missing disk did not get
  its metadata is raid1, not raid1c3: run monad-disks join on the last disk of the set
  its system is raid1, not raid1c3: run monad-disks join on the last disk of the set
system: whole
`,
		},
		"a spare that takes the place of a faulty disk": {
			files: map[string]string{
				system + "degraded":       "1",
				system + "sync_action":    "recover",
				system + "sync_completed": "512 / 2048",
				system + "dev-dm-0/state": "faulty",
				system + "dev-dm-0/slot":  "none",
				system + "dev-dm-2/slot":  "0",
				system + "dev-dm-3/state": "faulty,write_mostly",
			},
			want: `fast: whole
large: whole
system: not whole
  md_system misses 1 of its 2 disks
  md_system is at work: recover (512 / 2048)
  /disk/a: integrity-system-0 is faulty
  /disk/c: the spare integrity-system-2 is in use
  /disk/d: integrity-system-3 is faulty
`,
		},
		"copies that are not whole, and a btrfs mounted elsewhere": {
			files: map[string]string{
				"proc/self/mountinfo": mounted("/persist/large/sub", "/persist/fast") +
					"30 21 0:28 /@root / rw - btrfs /dev/mapper/system ro,ssd",
				fast + "dev-dm-4/state":        "spare",
				system + "dev-dm-0/bad_blocks": "8 16",
				system + "dev-dm-1/state":      "spare,write_mostly",
				system + "dev-dm-1/slot":       "none",
				system + "sync_action":         "resync",
			},
			gone: []string{btrfs + "devices/dm-7"},
			want: `fast: not whole
  /disk/a: integrity-fast-0 is being rebuilt
large: not whole
  not mounted at /persist/large
  /disk/c: large-2 is not in its btrfs
system: not whole
  / is read-only
  md_system is at work: resync (none)
  /disk/a: integrity-system-0 has unreadable blocks
  /disk/b: integrity-system-1 is a spare, not a copy
` + pieces,
		},
		"blocks that no copy holds, by the start of each, and blocks of one copy": {
			files: map[string]string{
				fast + "dev-dm-4/bad_blocks":   "2056 16\n9000 8",
				fast + "dev-dm-5/offset":       "4096",
				fast + "dev-dm-5/bad_blocks":   "4096 8\n4119 8",
				system + "dev-dm-1/bad_blocks": "8 16",
			},
			want: `fast: not whole
  /disk/a: integrity-fast-0 has unreadable blocks
  /disk/b: integrity-fast-1 has unreadable blocks
` + unheld("btrfs-scrub@persist-fast.service", "/persist/fast") + `large: whole
system: not whole
  /disk/b: integrity-system-1 has unreadable blocks
`,
		},
		"blocks of each copy that the other holds": {
			files: map[string]string{
				fast + "dev-dm-4/bad_blocks": "2056 16",
				fast + "dev-dm-5/offset":     "4096",
				fast + "dev-dm-5/bad_blocks": "2056 16\n4096 8\n4120 8",
			},
			want: `fast: not whole
  /disk/a: integrity-fast-0 has unreadable blocks
  /disk/b: integrity-fast-1 has unreadable blocks
large: whole
system: whole
`,
		},
		"blocks that a spare in use holds": {
			files: map[string]string{
				system + "dev-dm-0/bad_blocks": "8 16",
				system + "dev-dm-1/bad_blocks": "8 16",
				system + "dev-dm-2/state":      "in_sync,write_mostly",
				system + "dev-dm-2/slot":       "2",
			},
			want: `fast: whole
large: whole
system: not whole
  /disk/a: integrity-system-0 has unreadable blocks
  /disk/b: integrity-system-1 has unreadable blocks
  /disk/c: the spare integrity-system-2 is in use
`,
		},
		"blocks that no copy holds, of a btrfs that is closed": {
			files: map[string]string{
				"proc/self/mountinfo":        mounted("/persist/large", "/"),
				fast + "dev-dm-4/bad_blocks": "8 16",
				fast + "dev-dm-5/bad_blocks": "8 16",
			},
			want: `fast: not whole
  not mounted at /persist/fast
  /disk/a: integrity-fast-0 has unreadable blocks
  /disk/b: integrity-fast-1 has unreadable blocks
large: whole
system: whole
`,
		},
		"blocks that no copy holds, once a scrub met their files": {
			files: map[string]string{
				fast + "dev-dm-4/bad_blocks": "8 16",
				fast + "dev-dm-5/bad_blocks": "8 16",
				results + "fast.json":        `{"full": "2026-12-01T12:00:00Z", "lost": true}`,
			},
			want: `fast: not whole
  /disk/a: integrity-fast-0 has unreadable blocks
  /disk/b: integrity-fast-1 has unreadable blocks
  a full scrub met blocks that no copy repairs: restore the files that sudo journalctl ` +
				`--grep=BTRFS names, then, as root, run systemctl start --wait ` +
				`btrfs-scrub@persist-fast.service && btrfs device stats --reset /persist/fast
large: whole
system: whole
`,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			answers(t, "status", server(t, test.files, test.gone...), 1, test.want)
		})
	}
}

func TestStatusNamesEachStartThatIsNotMounted(t *testing.T) {
	t.Parallel()

	const sound = "fast: whole\nlarge: whole\nsystem: "
	lines := strings.SplitAfter(starts, "\n")
	first, last := lines[0], lines[3]
	data := mounted("/", "/persist/fast", "/persist/large")
	booting := strings.Replace(declared, `{"systemSize"`,
		`{"disks": [{`+starting(1)+`}, {`+starting(4)+`}], "systemSize"`, 1)
	for name, test := range map[string]struct {
		files map[string]string
		want  string
		gone  []string
		code  int
	}{
		"each mounted": {want: sound + "whole\n"},
		"one not mounted": {
			files: map[string]string{
				"proc/self/mountinfo": data + last,
			},
			want: sound + "not whole\n  /disk/b: not mounted at /boot/esp-1\n", code: 1,
		},
		"one that the kernel made read-only": {
			files: map[string]string{
				"proc/self/mountinfo": strings.Replace(whole(), "rw,fmask", "ro,fmask", 1),
			},
			want: sound + "not whole\n  /disk/b: /boot/esp-1 is read-only\n", code: 1,
		},
		"one of a disk that went away, below that of its successor, and the reverse": {
			files: map[string]string{
				"proc/self/mountinfo": strings.Replace(first, "8:1", "8:9", 1) + whole() +
					strings.Replace(last, "8:4", "8:9", 1),
			},
			want: sound + "not whole\n  /disk/e: another disk is mounted at /boot/esp-4\n",
			code: 1,
		},
		"a blank disk": {
			files: map[string]string{"proc/self/mountinfo": data + first},
			gone:  []string{"disk/e-part1"},
			want:  sound + "not whole\n  /disk/e: not mounted at /boot/esp-4\n", code: 1,
		},
		"a blank disk below the mount of the dead one": {
			files: map[string]string{
				"proc/self/mountinfo": data + first + strings.Replace(last, "8:4", "8:9", 1),
			},
			gone: []string{"disk/e-part1"},
			want: sound + "not whole\n  /disk/e: another disk is mounted at /boot/esp-4\n",
			code: 1,
		},
		"one not mounted beside a dead disk": {
			files: map[string]string{"proc/self/mountinfo": data},
			gone:  []string{"disk/b"},
			want: strings.ReplaceAll("fast?large?system?", "?",
				": not whole\n  /disk/b: the disk is missing\n") +
				"  /disk/e: not mounted at /boot/esp-4\n",
			code: 1,
		},
		"a dead disk": {
			files: map[string]string{"proc/self/mountinfo": data + first},
			gone:  []string{"disk/e"},
			want:  sound + "whole\n",
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			files := map[string]string{layout: booting}
			maps.Copy(files, test.files)
			answers(t, "status", server(t, files, test.gone...), test.code, test.want)
		})
	}
}

func TestStatusNamesTheDiskOfEachError(t *testing.T) {
	t.Parallel()

	const mend = " had errors: as root, run systemctl start --wait " + largeScrub + " && " +
		"btrfs device stats --reset /persist/large\n"
	for _, counter := range []string{
		"write_errs", "read_errs", "flush_errs", "corruption_errs", "generation_errs",
	} {
		seen := strings.Replace(clean, counter+" 0", counter+" 10", 1)
		for device, fault := range map[string]string{
			"1": "/disk/b: large-1" + mend, "2": "/disk/c: large-2" + mend, "3": "device 3" + mend,
		} {
			answers(t, "status", server(t, map[string]string{
				btrfs + "devinfo/3/missing": "0", btrfs + "devinfo/3/error_stats": clean,
				btrfs + "devinfo/" + device + "/error_stats": seen,
			}), 1, "fast: whole\nlarge: not whole\n  "+fault+"system: whole\n")
		}
	}

	seen := strings.Replace(clean, "read_errs 0", "read_errs 1", 1)
	answers(t, "status", server(t, map[string]string{
		btrfs + "devinfo/2/error_stats": seen,
		"proc/self/mountinfo":           sealed("/persist/large", "/", "/persist/fast"),
	}), 1, "fast: whole\nlarge: not whole\n  /persist/large is read-only\n  /disk/c: large-2 had "+
		"errors\nsystem: whole\n")
	answers(t, "status", server(t, map[string]string{
		btrfs + "devinfo/2/error_stats": seen,
		results + "large.json":          `{"full": "2026-12-01T12:00:00Z", "lost": true}`,
	}), 1, "fast: whole\nlarge: not whole\n  /disk/c: large-2 had errors\n  a full scrub met "+
		"blocks that no copy repairs: restore the files that sudo journalctl --grep=BTRFS names, "+
		"then, "+strings.TrimPrefix(mend, " had errors: ")+"system: whole\n")

	files := server(t, map[string]string{btrfs + "devinfo/2/error_stats": "invalid"}, "disk/c")
	answers(t, "status", files, 1, "fast: whole\nlarge: not whole\n  /disk/c: the disk is "+
		"missing\nsystem: not whole\n  /disk/c: the disk is missing\n")
	answers(t, "status", server(t, map[string]string{
		system + "sync_action": "check", btrfs + "allocation/metadata/raid1c3": folder,
	}), 0,
		"fast: whole\nlarge: whole\nsystem: whole\n")
	answers(t, "status", server(t, map[string]string{
		layout: strings.Replace(declared, "raid1", "raid1c3", 1),
	}, btrfs+"allocation/metadata/raid1", btrfs+"allocation/system/raid1"), 0,
		"fast: whole\nlarge: whole\nsystem: whole\n")
	if name, size := sets.NameDevice(t.TempDir(), "7"); name != "device 7" || size != 0 {
		t.Errorf("NameDevice() = %s, %d, want device 7, 0 where there is no btrfs", name, size)
	}
}

func TestStatusNamesTheDisksOfEachErrorOnAnArray(t *testing.T) {
	t.Parallel()

	const (
		errorsOf = "sys/fs/btrfs/%s/devinfo/1/error_stats"
		fastMend = "as root, run systemctl start --wait btrfs-scrub@persist-fast.service && " +
			"btrfs device stats --reset /persist/fast\n"
		lost = "  a full scrub met blocks that no copy repairs: restore the files that sudo " +
			"journalctl --grep=BTRFS names"
		scrubLost = `{"full": "2026-12-01T12:00:00Z", "lost": true}`
		fastSet   = "fast: not whole\n  "
		systemSet = "system: not whole\n  "
		whole     = "large: whole\nsystem: whole\n"
	)
	met := strings.Replace(clean, "corruption_errs 0", "corruption_errs 3", 1)
	ofFast := map[string]string{fmt.Sprintf(errorsOf, "fast"): met}
	with := func(more map[string]string) map[string]string {
		files := maps.Clone(ofFast)
		maps.Copy(files, more)

		return files
	}
	readOnly := sealed("/persist/fast", "/", "/persist/large")
	alone := `{"mounts": {"fast": "/persist/fast"}, "stick": "5d4b",
		"apart": "/var/lib/monad-disks/apart", "sets": {
		"fast": {"scrub": {"unit": "btrfs-scrub@persist-fast.service",
			"result": "/var/lib/monad-disks/fast.json"}, "array": "md_fast", "members": [
			{"name": "integrity-fast-0", "disk": "/disk/a", "partition": "/disk/a-part3"}]},
		"system": {"scrub": {"unit": "btrfs-scrub@-.service",
			"result": "/var/lib/monad-disks/system.json"}, "array": "md_system", "members": [
			{"name": "integrity-system-0", "disk": "/disk/a", "partition": "/disk/a-part2"}]}},
		"try": {"unit": "monad-disks-try-stick.service",
			"result": "/var/lib/monad-disks/stick.json"}}`
	for name, test := range map[string]struct {
		files map[string]string
		want  string
		gone  []string
	}{
		"the fast data": {
			files: ofFast,
			want:  "fast: not whole\n  /disk/a and /disk/b: fast had errors: " + fastMend + whole,
		},
		"the system, a spare in use": {
			files: map[string]string{
				fmt.Sprintf(errorsOf, "system"): met, system + "dev-dm-2/state": "in_sync",
				system + "dev-dm-2/slot": "0",
			},
			want: "fast: whole\nlarge: whole\n" + systemSet +
				"/disk/c: the spare integrity-system-2 is in use\n  /disk/a and /disk/b and " +
				"/disk/c: system had errors: as root, run systemctl start --wait " + systemScrub +
				" && btrfs device stats --reset /\n",
		},
		"a server of one disk": {
			files: with(map[string]string{
				layout: alone, fmt.Sprintf(errorsOf, "system"): met,
			}),
			want: "fast: not whole\n  /disk/a: fast had errors: " + fastMend + systemSet +
				"/disk/a: system had errors: as root, run systemctl start --wait " + systemScrub +
				" && btrfs device stats --reset /\n",
		},
		"a server of one disk, with blocks that do not read": {
			files: with(map[string]string{layout: alone, fast + "dev-dm-4/bad_blocks": "8 16"}),
			want: "fast: not whole\n  /disk/a: integrity-fast-0 has unreadable blocks\n" +
				unheld(fastScrub, "/persist/fast") + "  /disk/a: fast had errors\nsystem: whole\n",
		},
		"the system, with a dead spare": {
			files: map[string]string{fmt.Sprintf(errorsOf, "system"): met},
			gone:  []string{"disk/d"},
			want: "fast: whole\nlarge: whole\n" + systemSet + "/disk/d: the disk is missing\n  " +
				"/disk/a and /disk/b: system had errors: as root, run systemctl start --wait " +
				systemScrub + " && btrfs device stats --reset /\n",
		},
		"an array with a disk that died in it": {
			files: with(map[string]string{
				fast + "degraded": "1", fast + "dev-dm-5/state": "faulty",
			}),
			want: "fast: not whole\n  md_fast misses 1 of its 2 disks\n  /disk/b: " +
				"integrity-fast-1 is faulty\n  /disk/a: fast had errors: " + fastMend + whole,
		},
		"an array that has not seen yet that a disk went away": {
			files: ofFast,
			gone:  []string{"disk/b-part4"},
			want: fastSet + "/disk/b: integrity-fast-1 is open on a disk that went away\n" +
				"  /disk/a and /disk/b: fast had errors\n" + whole,
		},
		"an array that lost a disk": {
			files: with(map[string]string{fast + "dev-dm-5/state": "faulty"}),
			gone:  []string{"disk/b-part4"},
			want: fastSet + "/disk/b: integrity-fast-1 is open on a disk that went away\n" +
				"  /disk/a: fast had errors\n" + whole,
		},
		"an array that does not run": {
			files: with(map[string]string{
				layout: strings.ReplaceAll(declared, "monad-disks-return.service", ""),
			}),
			gone: []string{fast + "degraded"},
			want: "fast: not whole\n  md_fast does not run\n" + whole,
		},
		"a btrfs that went read-only": {
			files: with(map[string]string{"proc/self/mountinfo": readOnly}),
			want: fastSet + "/persist/fast is read-only\n  /disk/a and /disk/b: fast had errors\n" +
				whole,
		},
		"blocks that no copy holds": {
			files: with(map[string]string{
				fast + "dev-dm-4/bad_blocks": "8 16", fast + "dev-dm-5/bad_blocks": "8 16",
			}),
			want: "fast: not whole\n  /disk/a: integrity-fast-0 has unreadable blocks\n" +
				"  /disk/b: integrity-fast-1 has unreadable blocks\n" +
				unheld(fastScrub, "/persist/fast") +
				"  /disk/a and /disk/b: fast had errors\n" + whole,
		},
		"blocks that no copy holds, of a btrfs that went read-only": {
			files: with(map[string]string{
				fast + "dev-dm-4/bad_blocks": "8 16", fast + "dev-dm-5/bad_blocks": "8 16",
				"proc/self/mountinfo": readOnly,
			}),
			want: fastSet + "/persist/fast is read-only\n  /disk/a: integrity-fast-0 has " +
				"unreadable blocks\n  /disk/b: integrity-fast-1 has unreadable blocks\n" + pieces +
				"  /disk/a and /disk/b: fast had errors\n" + whole,
		},
		"files that a scrub lost": {
			files: with(map[string]string{results + "fast.json": scrubLost}),
			want: "fast: not whole\n  /disk/a and /disk/b: fast had errors\n" + lost + ", then, " +
				fastMend + whole,
		},
		"files that a scrub lost, of a btrfs that is not mounted": {
			files: map[string]string{
				results + "fast.json": scrubLost,
				"proc/self/mountinfo": mounted("/", "/persist/large"),
			},
			want: "fast: not whole\n  not mounted at /persist/fast\n" + lost + "\n" + whole,
		},
		"files that a scrub lost, of a btrfs on its own disks that went read-only": {
			files: map[string]string{
				results + "large.json": scrubLost,
				"proc/self/mountinfo":  sealed("/persist/large", "/", "/persist/fast"),
			},
			want: "fast: whole\nlarge: not whole\n  /persist/large is read-only\n" + lost +
				"\nsystem: whole\n",
		},
		"files that a scrub lost, of a btrfs that went read-only": {
			files: with(map[string]string{
				results + "fast.json": scrubLost, "proc/self/mountinfo": readOnly,
			}),
			want: fastSet + "/persist/fast is read-only\n  /disk/a and /disk/b: fast had errors\n" +
				lost + "\n" + whole,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			answers(t, "status", server(t, test.files, test.gone...), 1, test.want)
		})
	}
}

func TestRunRefusesWhatItCannotAnswer(t *testing.T) {
	t.Parallel()

	answers(t, "--help", nil, 0, usage)
	answers(t, "", nil, 64, usage)
	answers(t, "status fast", nil, 64, usage)
	answers(t, "status", server(t, nil, layout), 78, "monad-disks: read the layout: open "+
		layout+": no such file or directory\n")
	answers(t, "status", server(t, map[string]string{layout: `{"sets": {"system": {}}}`}), 78,
		"monad-disks: the layout names no disk of the system\n")
	answers(t, "status", server(t, map[string]string{layout: ""}), 78,
		"monad-disks: decode the layout: unexpected end of JSON input\n")
	answers(t, "status", server(t, nil, "sys/fs/btrfs/"), 70,
		"monad-disks: read the kernel: open sys/fs/btrfs: no such file or directory\n")
	for _, name := range []string{
		"proc/self/mountinfo", "sys/class/block/dm-0/dm/name", system + "dev-dm-0/state",
		btrfs + "devinfo/1/missing",
	} {
		answers(t, "status", server(t, map[string]string{name: folder}), 70,
			"monad-disks: read the kernel: read "+name+": is a directory\n")
	}
}

func TestTheKernelAnswersWithTheWholeSize(t *testing.T) {
	t.Parallel()

	const used, total, held = 24, 32, 3072
	answer := &[4096]byte{}
	binary.NativeEndian.PutUint64(answer[used:], 1)
	binary.NativeEndian.PutUint64(answer[total:], 984<<20)
	copy(answer[held:], "/dev/mapper/large-1")
	if name, size := sets.Device(answer); name != "/dev/mapper/large-1" || size != 984<<20 {
		t.Errorf("Device() = %q, %d, want the path and the size of the device", name, size)
	}
}

func answers(t *testing.T, arguments string, files fs.FS, code int, want string) {
	t.Helper()

	found, status := run(t.Context(), strings.Fields(arguments), hosted(files), 1000)
	if status != code || unscrubbed(found) != want {
		t.Errorf("run(%s) = %d, %q, want %d, %q", arguments, status, found, code, want)
	}
}

func hosted(files fs.FS) *sets.Host {
	return &sets.Host{Files: files, Left: wordIn(files), Namer: named, Now: today}
}

func unheld(scrub, mount string) string {
	return strings.TrimSuffix(pieces, "\n") + ": as root, run systemctl start --wait " + scrub +
		" && btrfs device stats --reset " + mount +
		", then this status, which says how to find a lost file. Free space counts too: this " +
		"line can stay after a scrub that finds none\n"
}

func sealed(mount string, others ...any) string {
	return strings.Replace(mounted(mount), "rw,ssd", "ro,ssd", 1) + mounted(others...)
}

func mounted(points ...any) string {
	const line = "30 21 0:28 /@data %s rw - btrfs /dev/mapper/data rw,ssd\n"

	return fmt.Sprintf(strings.Repeat(line, len(points)), points...)
}

func named(mount, device string) (name string, size int) {
	name = map[string]string{
		"large 1": "large-1", "large 2": "dm-7", "large 3": "device 3", "large 5": "large-2",
	}[path.Base(mount)+" "+device]
	if array := map[string]string{"/persist/fast 1": "fast", "/ 1": "system"}; name == "" {
		return cmp.Or(array[mount+" "+device], "device "+device), 0
	}

	return name, 984 << 20
}

func onArrays(mounts string) map[string]string {
	files := make(map[string]string)
	for name, held := range map[string][2]string{
		"fast": {"dm-30", " /persist/fast "}, "system": {"dm-31", " / "},
	} {
		if volume := "sys/fs/btrfs/" + name + "/"; strings.Contains(mounts, held[1]) {
			files["sys/class/block/"+held[0]+"/dm/name"] = name
			files[volume+"devices/"+held[0]], files[volume+"devinfo/1/missing"] = "", "0"
			files[volume+"devinfo/1/error_stats"] = clean
		}
	}

	return files
}

// wordIn answers as what starts the server: with the word that a file of the test holds, which
// fails when there is none.
func wordIn(files fs.FS) sets.Runner {
	return func(ctx context.Context, _ string, words ...string) (string, error) {
		if end, limited := ctx.Deadline(); !limited || time.Until(end) > time.Second ||
			!slices.Equal(words, []string{"/" + boots, "left-to-type"}) {
			return "", errStep
		}
		word, readErr := fs.ReadFile(files, leftWord)

		return string(word), readErr
	}
}

func place(t *testing.T, name, content string) {
	t.Helper()

	target, link := strings.CutPrefix(content, "->")
	placeErr := os.MkdirAll(filepath.Dir(name), 0o700)
	switch {
	case placeErr != nil || content == folder:
		placeErr = errors.Join(os.RemoveAll(name), os.MkdirAll(name, 0o700))
	case link:
		placeErr = errors.Join(os.RemoveAll(name), os.Symlink(target, name))
	case content == erased:
		placeErr = os.RemoveAll(name)
	default:
		placeErr = os.WriteFile(name, []byte(strings.TrimSuffix(content, "\n")+"\n"), 0o600)
	}
	if placeErr != nil {
		t.Fatal(placeErr)
	}
}

func server(t *testing.T, changed map[string]string, gone ...string) fs.FS {
	t.Helper()

	return os.DirFS(tree(t, changed, gone...))
}

func starting(number int) string {
	disk := "/disk/" + "abcde"[number:number+1]

	return fmt.Sprintf(`"device": %q, "start": "/boot/esp-%d", "partitions": {"esp": %q}`,
		disk, number, disk+"-part1")
}

func tree(t *testing.T, changed map[string]string, gone ...string) string {
	t.Helper()

	files := map[string]string{
		layout:                                declared,
		"proc/self/mountinfo":                 whole(),
		btrfs + "allocation/global_size":      "1",
		btrfs + "allocation/data/raid1/total": "1",
		btrfs + "allocation/metadata/raid1":   folder,
		btrfs + "allocation/system/raid1":     folder,
		btrfs + "exclusive_operation":         "none",
		leftWord:                              "nothing",
		plugged:                               "PARTN=1\nPARTUUID=5d4b",
	}
	for _, name := range []string{"fast", "large", "md_fast", "md_system", "stick", "system"} {
		files[results+name+".json"] = scrubbed
	}
	for device, held := range []string{
		"integrity-system-0 sda2", "integrity-system-1 sdb2", "integrity-system-2 sdc2",
		"integrity-system-3 sdd2", "integrity-fast-0 sda3", "integrity-fast-1 sdb4",
		"large-1 sdb3", "large-2 sdc3",
	} {
		name, partition, _ := strings.Cut(held, " ")
		block := fmt.Sprintf("sys/class/block/dm-%d/", device)
		files[block+"dm/name"], files[block+"slaves/"+partition] = name, ""
		files["disk/"+partition[2:3]+"-part"+partition[3:]] = "->../dev/" + partition
		files["sys/class/block/"+partition+"/size"] = "2048000"
		files["sys/class/block/"+partition+"/start"] = partition[3:] + "000000"
		files["sys/class/block/"+partition[:3]+"/"+partition+"/partition"] = partition[3:]
		files["dev/mapper/"+name] = fmt.Sprintf("->../dm-%d", device)
	}
	for number, disk := range []string{"a", "b", "c", "d", "e"} {
		files["disk/"+disk] = "->../dev/sd" + disk
		files["disk/"+disk+"-part1"] = "->../dev/sd" + disk + "1"
		files["sys/class/block/sd"+disk+"1/dev"] = fmt.Sprintf("8:%d", number)
		files["sys/class/block/sd"+disk+"/dev"] = fmt.Sprintf("8:%d", 16*number)
	}
	for member, held := range map[string][2]string{
		fast + "dev-dm-4/":   {"in_sync", "0"},
		fast + "dev-dm-5/":   {"in_sync,write_mostly", "1"},
		system + "dev-dm-0/": {"in_sync", "0"},
		system + "dev-dm-1/": {"in_sync,write_mostly", "1"},
		system + "dev-dm-2/": {"write_mostly,spare", "none"},
		system + "dev-dm-3/": {"write_mostly,spare", "none"},
	} {
		array, _, _ := strings.Cut(member, "dev-")
		files[array+"degraded"], files[array+"raid_disks"], files[array+"uuid"] = "0", "2", ours
		files[array+"sync_action"], files[array+"sync_completed"] = "idle", "none"
		files[member+"state"], files[member+"slot"] = held[0], held[1]
		files[member+"bad_blocks"], files[member+"offset"] = "", "2048"
		files[member+"errors"] = "0"
	}
	for device, name := range map[string]string{"1/": "dm-6", "2/": "dm-7"} {
		files[btrfs+"devices/"+name], files[btrfs+"devinfo/"+device+"missing"] = "", "0"
		files[btrfs+"devinfo/"+device+"error_stats"] = clean
		files[btrfs+"devinfo/"+device+"writeable"] = "1"
	}
	mounts := cmp.Or(changed["proc/self/mountinfo"], files["proc/self/mountinfo"])
	maps.Copy(files, onArrays(mounts))
	maps.Copy(files, changed)

	root := t.TempDir()
	for name, content := range files {
		if !slices.ContainsFunc(gone, func(prefix string) bool {
			return strings.HasPrefix(name, prefix)
		}) {
			place(t, filepath.Join(root, name), content)
		}
	}

	return root
}
