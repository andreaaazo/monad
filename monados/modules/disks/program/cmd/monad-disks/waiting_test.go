// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Names and fixtures are the specification.
package main

import (
	"maps"
	"slices"
	"strings"
	"testing"
)

const (
	keptLook  = "var/lib/monad-disks/look.json"
	copyWaits = "the changes that look --write made on 2026-12-24 wait for an answer, and take " +
		"12 MiB: run sudo monad-disks look --write /disk/b, and at its end write keep or drop. " +
		"Until then no disk comes back, and only a keep changes the data"
	written12 = `{"began":"2026-12-24T12:00:00Z","device":"/disk/b","used":5000,"takes":12}`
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

func withLook(layout string) string {
	return strings.Replace(layout, `"mounts"`, `"look": "/`+keptLook+`", "mounts"`, 1)
}
