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
	"testing"

	"github.com/andreaaazo/monad/monados/modules/disks/program/internal/sets"
)

const (
	keptLook  = "var/lib/monad-disks/look.json"
	copyWaits = "the changes that look --write made on 2026-12-24 wait for an answer, and take " +
		"12 MiB: run sudo monad-disks look --write /disk/b, and at its end write keep or drop. " +
		"Until then no disk comes back, and only a keep changes the data"
	noAnswer = "the changes that look --write made on 2026-12-24 wait for an answer, and take " +
		"12 MiB, but none can be given while md_fast does not run. Start it as monad-disks " +
		"status says: nothing is lost. "
	asksHow = noAnswer + "When a dead disk keeps you from it, sudo monad-disks look --write " +
		"/disk/b says how to go on, and what that loses. Until then no disk comes back"
	goesOn = noAnswer + "When a dead disk keeps you from it, a replace goes on without the " +
		"answer, and without a restart. %s. md_fast starts from the disks left: integrity-fast-1 " +
		"was last written Sun Dec 20 08:02:11 2026. What was written after, if anything, is only " +
		"on a disk that it does not start from, and lost if that one is dead. Each old disk that " +
		"comes back is written over. Then: sudo rm /" + keptLook + ", and run the replace\n"
	oneDisk   = `["integrity-fast-0"]`
	written12 = `{"began":"2026-12-24T12:00:00Z","device":"/disk/b",` +
		`"disks":` + oneDisk + `,"used":5000,"takes":12}`
)

func TestNoDiskComesBackWhileACopyWaits(t *testing.T) {
	t.Parallel()

	const held = "integrity-system-1 stays out of md_system, as it is: no disk comes back before " +
		"look --write has its answer"
	whole := away()
	wasIn(whole)
	for name, test := range map[string]*trial{
		"old": toLook(returnName), "beside two whole ones": whole, "in the read": toLook(readName),
	} {
		if _, _, seen := attempt(t, test); !slices.ContainsFunc(seen, moves) {
			t.Errorf("run() with one %s does %q, want it back with no copy", name, seen)
		}
		test.layout, test.changed[keptLook] = withLook(test.layout), written12
		code, text, seen := attempt(t, test)
		if code != 70 || !strings.HasSuffix(text, "monad-disks: "+copyWaits+"\n") ||
			slices.ContainsFunc(seen, moves) || slices.Contains(seen, held) != (len(seen) > 0) {
			t.Errorf("run() with one %s = %d, %q, %q, want it to wait", name, code, text, seen)
		}
	}
}

func TestNoDiskComesBackOnARecordThatDoesNotRead(t *testing.T) {
	t.Parallel()

	for _, asked := range []string{returnName, readName} {
		for _, unread := range []string{folder, ""} {
			test := toLook(asked)
			test.layout, test.changed[keptLook] = withLook(test.layout), unread
			code, _, seen := attempt(t, test)
			if code != 70 || slices.ContainsFunc(seen, moves) {
				t.Errorf("run(%s) = %d, %q, want it out on %q", asked, code, seen, unread)
			}
		}
	}
}

func TestReturnListsAHalfWhileACopyWaits(t *testing.T) {
	t.Parallel()

	half := away()
	wasIn(half)
	half.prints[raw+"1"+block] = written(ourArray, 1, idle, 1, idle, idle)
	code, text, seen := attempt(t, half)
	half.layout, half.changed[keptLook] = withLook(half.layout), written12
	joins(t, half, 70, "monad-disks: "+copyWaits+"\n", seen)
	if code != 0 || text != "" || !strings.HasSuffix(seen[len(seen)-1], noted) {
		t.Errorf("run() = %d, %q, %q, want the half listed for the status", code, text, seen)
	}
}

func TestStatusSaysThatACopyWaits(t *testing.T) {
	t.Parallel()

	unmeasured := strings.Replace(copyWaits, "take 12 MiB", "take a room that was not measured", 1)
	for record, want := range map[string]string{
		written12: copyWaits,
		strings.Replace(written12, "12}", "0}", 1): unmeasured,
		"{": strings.NewReplacer("2026-12-24", "0001-01-01", "/disk/b", "<disk>").
			Replace(unmeasured),
	} {
		changed := map[string]string{keptLook: record, layout: withLook(strings.Replace(
			declared, `"array": "md_fast"`, `"read": {"key": "/keys/fast"}, "array": "md_fast"`, 1,
		))}
		answers(t, "status", server(t, changed), 1,
			"fast: not whole\n  "+want+"\nlarge: whole\nsystem: whole\n")
		changed["sys/block/md_fast/md/degraded"] = "1"
		const step = ": it comes back once look --write has its answer, as fast says\n"
		away := server(t, changed, fast+"dev-dm-5/", system+"dev-dm-1/")
		answers(t, "status", away, 1, "fast: not whole\n  "+want+"\n  md_fast misses 1 of its 2 "+
			"disks\n  /disk/b: integrity-fast-1 is not in its array"+step+"large: whole\n"+
			"system: not whole\n  /disk/b: integrity-system-1 is not in its array"+step)
	}
}

func TestStatusOffersNoNewDiskWhileACopyWaits(t *testing.T) {
	t.Parallel()

	const (
		connects = "\n  connect each disk that is missing, then run sudo systemctl reboot"
		offers   = "put a new one in its place"
	)
	lost := []string{"disk/a", fast, system + "dev-dm-0/", "sys/class/block/dm-0/"}
	for record, waits := range map[string]bool{keptLook: true, "run/none": false} {
		stopped := map[string]string{
			layout: lookable(declared), record: written12, "proc/self/mountinfo": mounted("/"),
		}
		text, _ := run(t.Context(), []string{"status"}, &sets.Host{
			Files: server(t, stopped, lost...), Namer: named, Now: today,
		}, 1000)
		if strings.Contains(text, "fast: not whole\n  "+asksHow+"\n") != waits ||
			strings.Contains(text, offers) == waits || !strings.Contains(text, connects) {
			t.Errorf("run() with %s = %q, want a new disk only with no copy", record, text)
		}
	}
}

// TestStatusKeepsADiskSetAsideWhileACopyWaits wants no keep and no new disk for it, also when the
// array of the copy does not run.
func TestStatusKeepsADiskSetAsideWhileACopyWaits(t *testing.T) {
	t.Parallel()

	const (
		taken  = "out and put a new disk in its place"
		leaves = "leave /disk/a as it is until look --write has its answer, as fast says. " +
			"Keep it: it may hold the only copy of some files\n"
	)
	for record, waits := range map[string]bool{keptLook: true, "run/none": false} {
		aside := map[string]string{
			layout: lookable(declared), record: written12,
			asideDisks: "integrity-fast-0" + wroteOn + "integrity-system-0" + wroteOn,
		}
		for _, gone := range []string{fast + "dev-dm-4/", fast} {
			text, _ := run(t.Context(), []string{"status"}, &sets.Host{
				Files: server(t, aside, system+"dev-dm-0/", gone), Namer: named, Now: today,
			}, 1000)
			if strings.Contains(text, "run sudo monad-disks keep /disk/b") == waits ||
				gone != fast && (strings.Contains(text, leaves) != waits ||
					strings.Contains(text, taken) == waits) {
				t.Errorf("run() with %s = %q, want the disk set aside kept in", record, text)
			}
		}
	}
}

func TestReturnOffersNoNewDiskWhileACopyWaits(t *testing.T) {
	t.Parallel()

	const stays = "integrity-system-3 stays out of md_system, as it is: its bitmap"
	for record, waits := range map[string]bool{keptLook: true, "run/none": false} {
		left := away()
		left.prints[backs+"3"] = strings.Replace(superblock, "Internal Bitmap", "None", 1)
		left.layout, left.changed[record] = lookable(left.layout), written12
		_, _, seen := attempt(t, left)
		said := strings.Join(seen, "\n")
		if strings.Contains(said, renews) == waits || !strings.Contains(said, stays) {
			t.Errorf("run() with %s says %q, want a new disk only with no copy", record, said)
		}
	}
}

// TestACopyOnAStoppedArraySaysTheWayOut wants what giving up the answer loses before the command,
// by the disks that the record of the copy names, and the day that the data go back to.
func TestACopyOnAStoppedArraySaysTheWayOut(t *testing.T) {
	t.Parallel()

	const (
		inData = "The changes stay in the data, as the subvolume look-fast: monad-disks --help " +
			"says how to reach it"
		notKnown = "Whether the disks left have the changes is not known: "
		lost     = "The disks left did not have the changes when look --write ended: unless one " +
			"was copied whole since, they are only on a disk that its array would not start from"
		unsaid = notKnown + "the last look --write did not note which had them at its end"
	)
	for want, change := range map[string]func(test *trial){
		lost: func(*trial) {},
		inData: func(test *trial) {
			test.changed[keptLook] = strings.Replace(written12, "fast-0", "fast-1", 1)
			withThird(test).fails = askThird
		},
		unsaid: func(test *trial) {
			test.changed[keptLook] = strings.Replace(written12, oneDisk, "null", 1)
		},
		notKnown + "integrity-fast-2 does not read: a step failed": func(test *trial) {
			withThird(test).fails = askThird
		},
	} {
		for _, asked := range []string{"look --write /disk/b", "replace /disk/a /disk/e"} {
			stopped := unanswerable(asked, written12)
			change(stopped)
			code, text, seen := attempt(t, stopped)
			if code != 65 || text != "monad-disks: "+fmt.Sprintf(goesOn, want) ||
				slices.ContainsFunc(seen, func(line string) bool {
					return !slices.Contains(
						[]string{askFast, askThird, readable, signatures, tryFast, trySystem}, line,
					)
				}) {
				t.Errorf("run(%s) = %d, %q, %q, want %q", asked, code, text, seen, want)
			}
		}
	}
}

// TestACopyThatNoReplaceCanLeaveKeepsItsRecord wants no command that gives up the answer when the
// replace after it would stop.
func TestACopyThatNoReplaceCanLeaveKeepsItsRecord(t *testing.T) {
	t.Parallel()

	const none = "No replace goes on without it: no open disk has a place in the array: md_fast\n"
	shut := unanswerable("look --write /disk/b", written12)
	shut.changed["sys/class/block/dm-5/dm/name"] = ""
	if code, text, _ := attempt(t, shut); code != 70 || text != "monad-disks: "+noAnswer+none {
		t.Errorf("run() with no open disk = %d, %q, want %q", code, text, none)
	}
	for want, change := range map[string]func(test *trial){
		none: func(test *trial) { test.prints[askFast] = superblock },
		none + "integrity-fast-1 does not read: a step failed\n": func(test *trial) {
			test.fails = askFast
		},
	} {
		for _, asked := range []string{"look --write /disk/b", "replace /disk/a /disk/e"} {
			stopped := unanswerable(asked, written12)
			change(stopped)
			code, text, _ := attempt(t, stopped)
			if code != 70 || text != "monad-disks: "+noAnswer+want {
				t.Errorf("run(%s) = %d, %q, want %q", asked, code, text, want)
			}
		}
	}
}

func TestAStoppedArraySaysWhoSaysTheWayOut(t *testing.T) {
	t.Parallel()

	const unread = `{"disks":["integrity-fast-1"],"takes":"12"}`
	for record, want := range map[string]string{
		written12: asksHow,
		unread: strings.NewReplacer(
			"2026-12-24", "0001-01-01", "/disk/b", "<disk>",
			"take 12 MiB", "take a room that was not measured",
		).Replace(asksHow),
	} {
		code, text, _ := attempt(t, unanswerable(returnName, record))
		if code != 70 || !strings.HasSuffix(text, "monad-disks: "+want+"\n") {
			t.Errorf("run() on %q = %d, %q, want %q", record, code, text, want)
		}
	}
	code, text, _ := attempt(t, unanswerable("look --write /disk/b", unread))
	if code != 65 || !strings.Contains(text, "known: the last look --write did not note which") {
		t.Errorf("run() on %q = %d, %q, want no word on what is left", unread, code, text)
	}
}

// waitsFirst says that a join or a replace changes no disk while a copy waits for an answer.
func waitsFirst(t *testing.T, test *trial, before string) {
	t.Helper()

	waiting := *test
	waiting.fails, waiting.layout = "", withLook(test.layout)
	waiting.changed = maps.Clone(test.changed)
	waiting.changed[keptLook] = written12
	code, text, seen := attempt(t, &waiting)
	if code != 70 || !strings.HasPrefix(text, "monad-disks: "+copyWaits) ||
		slices.Contains(seen, before) || slices.Contains(seen, endLook) {
		t.Errorf("run() = %d, %q, %q, want it to wait for the answer", code, text, seen)
	}
}

func moves(step string) bool {
	return strings.Contains(step, "--add-spare") || strings.HasPrefix(step, "systemctl start")
}

// unanswerable gives a server whose copy waits while the array of its data is stopped.
func unanswerable(asked, record string) *trial {
	test := closed("1024000")
	test.asked, test.layout = asked, withRead(lookable(test.layout))
	test.changed[keptLook] = record

	return test
}

func withLook(layout string) string {
	return strings.Replace(layout, `"mounts"`, `"look": "/`+keptLook+`", "mounts"`, 1)
}
