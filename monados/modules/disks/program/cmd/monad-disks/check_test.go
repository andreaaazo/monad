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
	askA      = "read | dmsetup status integrity-fast-0"
	askB      = "read | dmsetup status integrity-fast-1"
	begin     = "check | tee /sys/block/md_fast/md/sync_action"
	beingRead = " is being checked: wait, or run sudo mdadm --action=idle /dev/md_"
	fromTop   = "0 | tee /sys/block/md_fast/md/sync_min"
	halt      = "idle | tee /sys/block/md_fast/md/sync_action"
	ear       = "sys/kernel/tracing/instances/monad-disks-md_fast/"
	earOpens  = "mkdir /sys/kernel/tracing/instances/monad-disks-md_fast"
	earCloses = "rmdir /sys/kernel/tracing/instances/monad-disks-md_fast"
	earRoom   = "64 | tee /" + ear + "buffer_size_kb"
	earHears  = "1 | tee /" + ear + "events/block/block_rq_error/enable"
	toEnd     = "4611686018427387904 | tee /sys/block/md_fast/md/sync_max"

	aFailure = "  kworker/0:0-10  [000] .....  13.252428: block_rq_error: "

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

func TestStatusNamesADiskWhoseBlocksMdWroteAgain(t *testing.T) {
	t.Parallel()

	const (
		gave = " gave blocks that did not read, and md wrote them again from the other copy"
		file = results + "md_fast.json"
		rest = "large: whole\nsystem: whole\n"
		step = gave + ": run sudo systemctl start --no-block " + fastCheck + ", and this line " +
			"goes once it meets no more; if it comes back, have a new disk ready, as that one " +
			"may be about to die\n"
		met = `{"full": "2026-12-01T12:00:00Z", "met": ["integrity-fast-1 /disk/b"]}`
	)
	for name, test := range map[string]struct {
		files map[string]string
		want  string
		gone  []string
		code  int
	}{
		"which a program met": {
			files: map[string]string{fast + "dev-dm-4/errors": "16"},
			want:  "fast: whole, but /disk/a" + step + rest,
		},
		"of a disk that was there before": {
			files: map[string]string{file: strings.Replace(met, "/disk/b", "/disk/old", 1)},
			want:  "fast: whole\n" + rest,
		},
		"which a check met": {
			files: map[string]string{file: met},
			want:  "fast: whole, but /disk/b" + step + rest,
		},
		"which a disk did not read for a check": {
			files: map[string]string{file: `{"full": "2026-12-01T12:00:00Z",` +
				`"fails": {"integrity-fast-1 /disk/b": 3, "integrity-fast-1 /disk/old": 9}}`},
			want: "fast: whole, but /disk/b (failed reads: 3)" + step + rest,
		},
		"which a disk did not read for a check that was cut": {
			files: map[string]string{file: `{"full": "2026-12-01T12:00:00Z", "cut": ` +
				`"2026-12-24T12:00:00Z", "fails": {"integrity-fast-1 /disk/b": 3}}`},
			want: "fast: whole, but /disk/b (failed reads: 3) gave blocks that did not read\n" +
				"  last full check 2026-12-01, and the one of 2026-12-24 was cut" + rescrub +
				fastCheck + whyCut + fastCheck + "\n" + rest,
			code: 3,
		},
		"with a kernel that said nothing of the disks": {
			files: map[string]string{file: `{"full": "2026-12-01T12:00:00Z", "deaf": true}`},
			want: "fast: whole, but the kernel did not say which disk fails to read: sudo " +
				"journalctl --unit " + fastCheck + " says why\n" + rest,
		},
		"with a kernel that said nothing of the disks, and one that md says": {
			files: map[string]string{
				file:                     `{"full": "2026-12-01T12:00:00Z", "deaf": true}`,
				fast + "dev-dm-4/errors": "16",
			},
			want: "fast: whole, but /disk/a" + step + rest,
		},
		"with such a kernel, of a set that is not whole": {
			files: map[string]string{file: `{"full": "2026-12-01T12:00:00Z", "deaf": true}`},
			gone:  []string{"disk/a", "disk/a-part2"},
			want: "fast: not whole\n  /disk/a: the disk is missing\n  the kernel did not say " +
				"which disk fails to read\nlarge: whole\nsystem: not whole\n  /disk/a: the disk " +
				"is missing\n",
			code: 1,
		},
		"of both disks, one met by a check that is late now": {
			files: map[string]string{
				fast + "dev-dm-4/errors": "8", file: strings.Replace(met, "12-01", "11-01", 1),
			},
			want: "fast: whole, but /disk/a and /disk/b" + step + "  last full check 2026-11-01" +
				old + rescrub + fastCheck + "\n" + rest,
			code: 3,
		},
		"of a set that is not whole": {
			files: map[string]string{file: met},
			gone:  []string{"disk/a", "disk/a-part2"},
			want: "fast: not whole\n  /disk/a: the disk is missing\n  /disk/b" + gave +
				"\nlarge: whole\nsystem: not whole\n  /disk/a: the disk is missing\n",
			code: 1,
		},
		"of a leg that goes away as it is read": {
			files: map[string]string{fast + "dev-dm-4/errors": erased},
			want:  "fast: whole\n" + rest,
		},
		"of a spare that waits": {
			files: map[string]string{system + "dev-dm-2/errors": "8"},
			want:  "fast: whole\n" + rest,
		},
		"of a spare in use": {
			files: map[string]string{
				system + "dev-dm-2/errors": "8", system + "dev-dm-2/slot": "0",
				system + "dev-dm-2/state": "in_sync",
			},
			want: "fast: whole\nlarge: whole\nsystem: not whole\n  /disk/c: the spare " +
				"integrity-system-2 is in use\n  /disk/c" + gave + "\n",
			code: 1,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			answers(t, "status", server(t, test.files, test.gone...), test.code, test.want)
		})
	}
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
				append(checked(),
					writes(result, file)...))
		})
	}
	synctest.Test(t, func(t *testing.T) {
		rotten := reading(map[string]string{
			fast + "mismatch_cnt": "128", fast + "dev-dm-4/errors": "32",
		})
		rotten.changed = map[string]string{
			fast + "dev-dm-4/errors": "24", fast + "dev-dm-5/errors": "0",
		}
		rotten.prints[askA], rotten.prints[askB] = integrity("7"), integrity("2")
		rotten.prints[askA+later], rotten.prints[askB+later] = integrity("7"), integrity("3")
		joins(t, rotten, 0, "", append(checked(),
			append(writes(`{"full":"2026-12-24T12:00:00Z","met":["integrity-fast-1 /disk/b"],`+
				`"mismatches":128}`, file), "8 | tee /"+fast+"dev-dm-4/errors")...))
	})
	synctest.Test(t, func(t *testing.T) {
		const spare, none = "read | dmsetup status integrity-system-2", "0 4096 integrity 0 4096 -"
		used := reading(nil)
		used.asked = "check-array md_system"
		used.changed = map[string]string{
			system + "dev-dm-2/slot": "0", system + "dev-dm-2/state": "in_sync",
			system + "dev-dm-0/state": "faulty", system + "dev-dm-2/errors": "8",
		}
		ofSystem := strings.NewReplacer("md_fast", "md_system")
		for file, content := range maps.Clone(used.later) {
			used.later[ofSystem.Replace(file)] = content
		}
		used.effects[ofSystem.Replace(begin)] = map[string]string{system + "sync_action": "check"}
		one := ofSystem.Replace(strings.Replace(askB, "fast", "system", 1))
		used.prints = map[string]string{one: none, spare: none, spare + later: "0 4096 integrity 1"}
		steps := strings.Split(ofSystem.Replace(strings.Join(checked(), "\n")), "\n")
		steps = slices.Concat([]string{one, spare}, steps[2:len(steps)-2])
		used.effects[ofSystem.Replace(earOpens)] = map[string]string{
			ofSystem.Replace(ear) + "trace": aFailure + "8,32 R () 2000000 + 8\n" +
				aFailure + "8,0 R () 2000000 + 8\n",
		}
		kept := writes(`{"full":"2026-12-24T12:00:00Z","fails":{"integrity-system-2 /disk/c":1},`+
			`"met":["integrity-system-2 /disk/c"]}`,
			"/"+results+"md_system.json")
		joins(t, used, 0, "", slices.Concat(steps, []string{one, spare}, kept,
			[]string{"0 | tee /" + system + "dev-dm-2/errors"}))
	})
	synctest.Test(t, func(t *testing.T) {
		waits := reading(nil)
		waits.changed = map[string]string{
			fast + "sync_action": "recover", fast + "dev-dm-5/state": "spare",
		}
		waits.effects[halt][fast+"dev-dm-5/state"] = "in_sync"
		waits.effects[begin], waits.later = waits.later, waits.effects[halt]
		begun := time.Now()
		code, text, seen := attempt(t, waits)
		if took := time.Since(begun); code != 0 || took < time.Minute ||
			!slices.Equal(seen[:3], []string{askA, askB, earOpens}) {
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
	counted := checked()
	halted := slices.Insert(checked(), slices.Index(checked(), earCloses), halt)
	for name, test := range map[string]struct {
		end, changed map[string]string
		prints       map[string]string
		begins, want string
		fails, stops string
		gone, steps  []string
		leaves       time.Duration
	}{
		"a disk died": {
			end: map[string]string{fast + "degraded": "1"}, steps: counted,
		},
		"an array of one disk": {
			end:   map[string]string{fast + "raid_disks": "1"},
			steps: counted,
		},
		"a recovery took its turn": {
			end:   map[string]string{fast + "last_sync_action": "recover"},
			steps: counted,
		},
		"a person stopped it, or md met a stretch that no copy reads whole": {
			end:   map[string]string{fast + "sync_max": "4611686018427387904"},
			steps: counted,
		},
		"its unit stopped": {
			leaves: time.Second, want: late, steps: halted,
		},
		"its unit stopped, and md goes on": {
			leaves: time.Second, want: late + "a step failed\n", fails: halt,
			steps: halted,
		},
		"its unit stopped while md starts it": {
			stops: begin, want: "context canceled\n", steps: counted,
		},
		"its unit stopped while md copies a disk again": {
			begins: "recover", leaves: time.Second, want: late,
			steps: counted,
		},
		"its unit stopped before its turn": {
			changed: map[string]string{fast + "sync_action": "check"}, leaves: time.Second,
			want: late,
		},
		"md refuses it": {
			fails: toEnd, want: "a step failed\n",
			steps: slices.DeleteFunc(checked(), func(step string) bool { return step == begin }),
		},
		"a count that dm-integrity does not give": {
			fails: askB, want: "a step failed\n", steps: []string{askA, askB},
		},
		"an answer of dm-integrity with no count": {
			prints: map[string]string{askA: "0 4096 integrity"}, steps: []string{askA},
			want: "dm-integrity does not say how many blocks did not match in integrity-fast-0\n",
		},
		"a count that dm-integrity does not give at the end": {
			prints: map[string]string{askB + later: "0 4096 integrity"},
			steps:  counted,
			want:   "dm-integrity does not say how many blocks did not match in integrity-fast-1\n",
		},
		"an array that does not run": {
			gone: []string{fast}, want: "the array does not run\n",
		},
		"a count that is no number": {
			end:   map[string]string{fast + "mismatch_cnt": "many"},
			want:  unfit + `strconv.Atoi: parsing "many": invalid syntax` + "\n",
			steps: counted,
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
				maps.Copy(cut.prints, test.prints)
				cut.effects[begin][fast+"sync_action"] = cmp.Or(test.begins, "check")
				joins(t, cut, 70, "monad-disks: "+cmp.Or(test.want, unread),
					slices.Concat(test.steps, keeps))
			})
		})
	}
}

// TestACutCheckKeepsWhatItMet is the one that md wrote again before the cut: the next check meets
// nothing of it.
func TestACutCheckKeepsWhatItMet(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		cut := reading(map[string]string{fast + "sync_max": "4611686018427387904"})
		cut.changed = map[string]string{
			fast + "dev-dm-4/errors": "8",
			results + "md_fast.json": `{"full":"2026-12-01T12:00:00Z",` +
				`"met":["integrity-fast-0 /disk/a"],"fails":{"integrity-fast-1 /disk/b":2}}`,
		}
		cut.prints[askB+later] = integrity("900")
		cut.effects[begin][ear+"trace"] = aFailure + "8,16 R () 4000128 + 8\n"
		code, text, seen := attempt(t, cut)
		want := writes(`{"full":"2026-12-01T12:00:00Z","cut":"2026-12-24T12:00:00Z",`+
			`"fails":{"integrity-fast-1 /disk/b":3},"met":["integrity-fast-0 /disk/a",`+
			`"integrity-fast-1 /disk/b"]}`, "/"+results+"md_fast.json")
		if code != 70 || !slices.Equal(seen[max(0, len(seen)-len(want)):], want) {
			t.Errorf("run() = %d, %q after %q, want it to end with %q", code, text, seen, want)
		}
	})
}

// TestACheckCountsTheReadsThatADiskFails is a sector that only the check reads: md mends it, and
// none of its counts nor of dm-integrity says so. The kernel names the disk and the sector. What
// it does not say, or says of a disk that is none here, is written down as that. The unit has a
// /dev of its own, with no name of a disk in it.
func TestACheckCountsTheReadsThatADiskFails(t *testing.T) {
	t.Parallel()

	const (
		ofB    = aFailure + "8,16 R () 4000000 + 128 none,0,0 [-61]\n"
		lastB  = aFailure + "8,16 RA () 6047999 + 1 none,0,0 [-5]\n"
		others = aFailure + "8,16 R () 3999999 + 1 none,0,0 [-61]\n" +
			aFailure + "8,16 R () 6048000 + 8 none,0,0 [-61]\n" +
			aFailure + "8,32 R () 4000128 + 8 none,0,0 [-61]\n" +
			aFailure + "8,16 W () 4000128 + 8 none,0,0 [-5]\n"
		head = "# tracer: nop\n#\n# entries-in-buffer/entries-written: "
		full = `{"full":"2026-12-24T12:00:00Z"`
		once = full + `,"fails":{"integrity-fast-1 /disk/b":1}`
		deaf = once + `,"deaf":true}`
	)
	for name, test := range map[string]struct{ said, kept string }{
		"of a leg, and not beside it": {
			head + "6/6   #P:8\n" + ofB + others + lastB,
			full + `,"fails":{"integrity-fast-1 /disk/b":2}}`,
		},
		"of none":                         {head + "4/4   #P:8\n" + others, full + "}"},
		"in words that it cannot read":    {ofB + aFailure + "8,16 R\n", deaf},
		"with a sector that is none":      {ofB + aFailure + "8,16 R () many + 8\n", deaf},
		"with a count of it that is none": {head + "some/4   #P:8\n" + ofB, deaf},
		"of more than the kernel kept":    {head + "1/90000   #P:8\n" + ofB, deaf},
		"of a disk that is none here": {
			ofB + aFailure + "259,7 R () 4000128 + 8 none,0,0 [-61]\n", deaf,
		},
		"of a write, by a disk that is none here": {
			ofB + aFailure + "259,7 W () 4000128 + 8 none,0,0 [-61]\n", once + "}",
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			hears := reading(nil)
			hears.effects[begin][ear+"trace"] = test.said
			hears.gone = []string{"disk/"}
			keepsOf(t, hears, 0, test.kept)
		})
	}
}

// TestACheckGoesOnWithAKernelThatSaysNothing is each step of the listening that fails: both copies
// are read all the same, and the result says that no disk could be named, and keeps the one named
// before. Only its end changes nothing. Its folder goes: the end of the unit takes one for the mark
// of a check that was killed.
func TestACheckGoesOnWithAKernelThatSaysNothing(t *testing.T) {
	t.Parallel()

	const (
		named = `"fails":{"integrity-fast-1 /disk/b":3}`
		last  = `{"full":"2026-12-01T12:00:00Z",`
	)
	for end, test := range map[string]struct {
		kept string
		code int
	}{
		"max": {`{"full":"2026-12-24T12:00:00Z",` + named + `,"deaf":true}`, 0},
		"500": {last + `"cut":"2026-12-24T12:00:00Z",` + named + `,"deaf":true}`, 70},
	} {
		for _, step := range []string{earOpens, earRoom, earHears} {
			t.Run(step+" "+end, func(t *testing.T) {
				t.Parallel()

				deaf := reading(map[string]string{fast + "sync_max": end})
				deaf.fails = step
				deaf.changed = map[string]string{results + "md_fast.json": last + named + "}"}
				tellsWhy(t, step, keepsOf(t, deaf, test.code, test.kept))
			})
		}
	}
	for _, unseen := range []string{"sdb4/size", "sdb4/start", "sdb/sdb4/", "dm-5/slaves/"} {
		nowhere := reading(nil)
		nowhere.gone = []string{"sys/class/block/" + unseen}
		keepsOf(t, nowhere, 0, `{"full":"2026-12-24T12:00:00Z","deaf":true}`)
	}
	mute := reading(nil)
	delete(mute.effects, earOpens)
	keepsOf(t, mute, 0, `{"full":"2026-12-24T12:00:00Z","deaf":true}`)
	ends := reading(nil)
	ends.fails = earCloses
	ends.effects[begin][ear+"trace"] = aFailure + "8,16 R () 4000128 + 8\n"
	seen := keepsOf(t, ends, 0,
		`{"full":"2026-12-24T12:00:00Z","fails":{"integrity-fast-1 /disk/b":1}}`)
	if !slices.Contains(seen, "a step failed") {
		t.Errorf("run() does %q, and says not that the folder stays", seen)
	}
}

// TestACutCheckTakesBackNoDeafness is one that hears, after a full one that did not.
func TestACutCheckTakesBackNoDeafness(t *testing.T) {
	t.Parallel()

	hears := reading(map[string]string{fast + "sync_max": "500"})
	hears.changed = map[string]string{
		results + "md_fast.json": `{"full":"2026-12-01T12:00:00Z","deaf":true}`,
	}
	keepsOf(t, hears, 70, strings.Replace(checkedCut, "}", `,"deaf":true}`, 1))
}

// TestAStoppedCheckIsNotDeaf is one that a person stops as it begins to listen.
func TestAStoppedCheckIsNotDeaf(t *testing.T) {
	t.Parallel()

	stopped := reading(nil)
	stopped.cut, stopped.fails = earRoom, earRoom
	if seen := keepsOf(t, stopped, 70, checkedCut); !slices.Contains(seen, earCloses) {
		t.Errorf("run() does %q, and leaves the folder that it made", seen)
	}
}

// TestAKilledCheckKeepsWhatItHeard is the end of a unit whose check had no time for its own: md
// wrote that sector again, and the next check would hear nothing of it. After any other end there
// is no folder, and nothing to do.
func TestAKilledCheckKeepsWhatItHeard(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		killed := reading(nil)
		killed.asked = "end-check md_fast"
		killed.changed = map[string]string{
			fast + "sync_action":     "check",
			ear + "trace":            aFailure + "8,16 R () 4000128 + 8\n",
			results + "md_fast.json": `{"full":"2026-12-01T12:00:00Z"}`,
		}
		joins(t, killed, 70, "monad-disks: the check was killed before it read every block\n",
			append([]string{halt, earCloses}, writes(`{"full":"2026-12-01T12:00:00Z",`+
				`"cut":"2026-12-24T12:00:00Z","fails":{"integrity-fast-1 /disk/b":1}}`,
				"/"+results+"md_fast.json")...))
	})
	synctest.Test(t, func(t *testing.T) {
		ended := reading(nil)
		ended.asked = "end-check md_fast"
		joins(t, ended, 0, "", nil)
	})
	refuses(t, &trial{asked: "end-check md_other", layout: declared}, 65,
		"md_other is not a mirrored array of this server\n")
	answers(t, "end-check md_fast", nil, 77,
		"monad-disks: end-check needs root: run it through sudo\n")
	answers(t, "end-check", nil, 64, usage)
}

// TestACheckClearsAFolderThatIsLeft is one that the end of its unit could not take away.
func TestACheckClearsAFolderThatIsLeft(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		left := reading(nil)
		left.changed = map[string]string{ear + "trace": ""}
		joins(t, left, 0, "", append(slices.Insert(checked(), 2, earCloses),
			writes(`{"full":"2026-12-24T12:00:00Z"}`, "/"+results+"md_fast.json")...))
	})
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

// keepsOf is a check that ends by writing that result, and what it did.
func keepsOf(t *testing.T, check *trial, wanted int, result string) (seen []string) {
	t.Helper()

	synctest.Test(t, func(t *testing.T) {
		code, text, did := attempt(t, check)
		kept := writes(result, "/"+results+"md_fast.json")
		if code != wanted || !slices.Equal(did[max(0, len(did)-len(kept)):], kept) {
			t.Errorf("run() = %d, %q after %q, want %d and %q", code, text, did, wanted, kept)
		}
		seen = did
	})

	return seen
}

// checked is what a check of the fast data does, until it writes its result.
func checked() []string {
	return []string{
		askA, askB, earOpens, earRoom, earHears, fromTop, toEnd, begin, earCloses, askA, askB,
	}
}

func integrity(unmatched string) string {
	return "0 905448 integrity " + unmatched + " 905448 -"
}

func reading(end map[string]string) *trial {
	later := map[string]string{
		fast + "sync_action": "idle", fast + "sync_max": "max",
		fast + "last_sync_action": "check", fast + "mismatch_cnt": "0",
	}
	maps.Copy(later, end)

	return &trial{
		asked: "check-array md_fast", layout: declared, late: time.Minute, later: later,
		prints: map[string]string{askA: integrity("0"), askB: integrity("0")},
		effects: map[string]map[string]string{
			begin: {fast + "sync_action": "check"}, halt: {fast + "sync_action": "idle"},
			earOpens: {ear + "trace": "# tracer: nop\n"},
		},
	}
}

func unchecked(array string) []string {
	return append([]string{"systemctl stop monad-disks-md-check@" + array + ".service"},
		writes("{}", "/"+results+array+".json")...)
}

// tellsWhy wants the reason said, and no folder left by a check that made one.
func tellsWhy(t *testing.T, step string, did []string) {
	t.Helper()

	seen := strings.Join(did, "\n")
	if !strings.Contains(seen, "the kernel does not say which reads fail, since ") {
		t.Errorf("run() does %q, and says not why", seen)
	}
	if slices.Contains(did, earCloses) != (step != earOpens) {
		t.Errorf("run() does %q, and leaves the folder that it made", seen)
	}
}
