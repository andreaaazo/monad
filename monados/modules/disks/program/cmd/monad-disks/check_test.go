// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:funlen,goconst,godoclint,maintidx // Names and fixtures are the specification.
package main

import (
	"cmp"
	"maps"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

const (
	begin     = "check | tee /sys/block/md_fast/md/sync_action"
	beingRead = " is being checked: wait, or run sudo mdadm --action=idle /dev/md_"
	fromTop   = "0 | tee /sys/block/md_fast/md/sync_min"
	halt      = "idle | tee /sys/block/md_fast/md/sync_action"
	toEnd     = "4611686018427387904 | tee /sys/block/md_fast/md/sync_max"

	checkedCut  = `{"full":"2026-12-01T12:00:00Z","cut":"2026-12-24T12:00:00Z"}`
	fastCheck   = "monad-disks-md-check@md_fast.service"
	fastRead    = "\n  last full check 2026-12-01 by " + fastCheck + "\n"
	systemCheck = "monad-disks-md-check@md_system.service"
	systemRead  = "\n  last full check 2026-12-01 by " + systemCheck + "\n"
)

func TestStatusSaysWhenEachArrayWasChecked(t *testing.T) {
	t.Parallel()

	const never = "no full check of its disks yet"
	for want, test := range map[string]struct {
		kept string
		code int
	}{
		"last full check 2026-12-01 by " + fastCheck + ", which met 128 sectors that differed": {
			`{"full": "2026-12-01T12:00:00Z", "mismatches": 128}`, 0,
		},
		"last full check 2026-11-19" + old + rescrub + fastCheck: {
			`{"full": "2026-11-19T11:59:00Z", "mismatches": 128}`, 3,
		},
		"last full check 2026-12-01, and the one of 2026-12-24 was cut" + rescrub + fastCheck +
			whyCut + fastCheck: {checkedCut, 3},
		never + rescrub + fastCheck: {"", 3},
	} {
		says(t, server(t, map[string]string{results + "md_fast.json": test.kept}), test.code,
			"fast: whole\n  last full scrub 2026-12-01 by "+fastScrub+"\n  "+want+
				"\nlarge: whole\n  last full scrub 2026-12-01 by "+largeScrub+
				"\nsystem: whole\n  last full scrub 2026-12-01 by "+systemScrub+systemRead)
	}
	answers(t, "status", server(t, map[string]string{results + "system.json": ""}), 3,
		"fast: whole\nlarge: whole\nsystem: whole\n  no full scrub of its disks yet"+rescrub+
			systemScrub+"\n")
}

func TestStatusNamesNoReadToStartWithADiskMissing(t *testing.T) {
	t.Parallel()

	files := map[string]string{
		results + "fast.json":    `{"full": "2026-12-01T12:00:00Z", "lost": true}`,
		results + "large.json":   `{"full": "2026-11-01T12:00:00Z", "lost": true}`,
		results + "md_fast.json": "", results + "md_system.json": checkedCut,
		btrfs + "devinfo/2/error_stats": "read_errs 1",
	}
	const (
		gone = "  /disk/b: the disk is missing\n"
		lost = "  a full scrub met blocks that no copy repairs: restore the files that sudo " +
			"journalctl --grep=BTRFS names\n"
		scrub = "  last full scrub 2026-12-01 by "
	)
	says(t, server(t, files, "disk/b"), 1, "fast: not whole\n"+gone+lost+scrub+fastScrub+
		"\n  no full check of its disks yet\nlarge: not whole\n  /disk/c: large-2 had errors\n"+
		gone+lost+"  last full scrub 2026-11-01"+old+"\nsystem: not whole\n"+gone+scrub+
		systemScrub+"\n  last full check 2026-12-01, and the one of 2026-12-24 was cut\n")
	answers(t, "status", server(t, map[string]string{
		btrfs + "devinfo/1/error_stats": "read_errs 1",
	}, btrfs+"devices/dm-7"), 1, "fast: whole\nlarge: not whole\n  /disk/b: large-1 had errors\n"+
		"  /disk/c: large-2 is not in its btrfs\nsystem: whole\n")
}

func TestCheckReadsBothCopiesOfAnArray(t *testing.T) {
	t.Parallel()

	const file = "/" + results + "md_fast.json"
	for met, result := range map[string]string{
		"0": `{"full":"2026-12-24T12:00:00Z"}`, "128": `{"full":"2026-12-24T12:00:00Z",` +
			`"mismatches":128}`,
	} {
		synctest.Test(t, func(t *testing.T) {
			joins(t, reading(map[string]string{fast + "mismatch_cnt": met}), 0, "",
				append([]string{fromTop, toEnd, begin}, writes(result, file)...))
		})
	}
	synctest.Test(t, func(t *testing.T) {
		waits := reading(nil)
		waits.changed = map[string]string{fast + "sync_action": "recover"}
		waits.effects[begin], waits.later = waits.later, waits.effects[halt]
		begun := time.Now()
		code, text, seen := attempt(t, waits)
		if took := time.Since(begun); code != 0 || took < time.Minute || seen[0] != fromTop {
			t.Errorf("run() = %d, %q in %v, want it after the recovery", code, text, took)
		}
	})
}

func TestCheckSaysThatItWasCut(t *testing.T) {
	t.Parallel()

	const (
		late   = "context deadline exceeded\n"
		unfit  = "read the kernel: "
		unread = "the check was cut before it read every block: unless a person stopped it or a " +
			"disk died, each copy has a bad block in one stretch, which sudo journalctl --dmesg " +
			"names: run sudo dd if=/dev/md_fast of=/dev/null bs=1M iflag=direct, which writes " +
			"them again, then check it again\n"
	)
	keeps := writes(checkedCut, "/"+results+"md_fast.json")
	for name, test := range map[string]struct {
		end, changed map[string]string
		begins, want string
		fails, stops string
		gone, steps  []string
		leaves       time.Duration
	}{
		"a disk died": {
			end: map[string]string{fast + "degraded": "1"}, steps: []string{fromTop, toEnd, begin},
		},
		"an array of one disk": {
			end:   map[string]string{fast + "raid_disks": "1"},
			steps: []string{fromTop, toEnd, begin},
		},
		"a recovery took its turn": {
			end:   map[string]string{fast + "last_sync_action": "recover"},
			steps: []string{fromTop, toEnd, begin},
		},
		"a person stopped it, or md met a stretch that no copy reads whole": {
			end:   map[string]string{fast + "sync_max": "4611686018427387904"},
			steps: []string{fromTop, toEnd, begin},
		},
		"its unit stopped": {
			leaves: time.Second, want: late, steps: []string{fromTop, toEnd, begin, halt},
		},
		"its unit stopped, and md goes on": {
			leaves: time.Second, want: late + "a step failed\n", fails: halt,
			steps: []string{fromTop, toEnd, begin, halt},
		},
		"its unit stopped while md starts it": {
			stops: begin, want: "context canceled\n", steps: []string{fromTop, toEnd, begin},
		},
		"its unit stopped while md copies a disk again": {
			begins: "recover", leaves: time.Second, want: late,
			steps: []string{fromTop, toEnd, begin},
		},
		"its unit stopped before its turn": {
			changed: map[string]string{fast + "sync_action": "check"}, leaves: time.Second,
			want: late,
		},
		"md refuses it": {fails: toEnd, want: "a step failed\n", steps: []string{fromTop, toEnd}},
		"an array that does not run": {
			gone: []string{fast}, want: "the array does not run\n",
		},
		"a count that is no number": {
			end:   map[string]string{fast + "mismatch_cnt": "many"},
			want:  unfit + `strconv.Atoi: parsing "many": invalid syntax` + "\n",
			steps: []string{fromTop, toEnd, begin},
		},
		"a state that the kernel does not give": {
			changed: map[string]string{fast + "sync_action": folder},
			want:    unfit + "read " + fast + "sync_action: is a directory\n",
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			synctest.Test(t, func(t *testing.T) {
				cut := reading(test.end)
				cut.changed, cut.gone, cut.leaves = test.changed, test.gone, test.leaves
				cut.fails, cut.cut = test.fails, test.stops
				cut.effects[begin][fast+"sync_action"] = cmp.Or(test.begins, "check")
				joins(t, cut, 70, "monad-disks: "+cmp.Or(test.want, unread),
					slices.Concat(test.steps, keeps))
			})
		})
	}
}

func TestCheckRefusesWhatIsNotAMirror(t *testing.T) {
	t.Parallel()

	for array, layout := range map[string]string{
		"md_other": declared, "md_fast": strings.ReplaceAll(declared, `"check"`, `"undeclared"`),
	} {
		refuses(t, &trial{asked: "check-array " + array, layout: layout}, 65,
			array+" is not a mirrored array of this server\n")
	}
	answers(t, "check-array md_fast", nil, 77,
		"monad-disks: check-array needs root: run it through sudo\n")
	answers(t, "check-array", nil, 64, usage)
}

func reading(end map[string]string) *trial {
	later := map[string]string{
		fast + "sync_action": "idle", fast + "sync_max": "max",
		fast + "last_sync_action": "check", fast + "mismatch_cnt": "0",
	}
	maps.Copy(later, end)

	return &trial{
		asked: "check-array md_fast", layout: declared, late: time.Minute, later: later,
		effects: map[string]map[string]string{
			begin: {fast + "sync_action": "check"}, halt: {fast + "sync_action": "idle"},
		},
	}
}

func unchecked(array string) []string {
	return append([]string{"systemctl stop monad-disks-md-check@" + array + ".service"},
		writes("{}", "/"+results+array+".json")...)
}
