// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Names and fixtures are the specification.
package main

import (
	"io/fs"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/monados/modules/disks/program/internal/sets"
)

const (
	byNewer = "a newer monadOS wrote this down: update this server to that one again, which " +
		"knows how to go on"
	newerCut   = noneGoesOn + byNewer + forgetIt
	newerCopy  = "the changes that look --write made wait for an answer: " + byNewer
	newerWaits = newerCopy + ". Until then no disk comes back"
)

// TestARecordSaysItsVersion wants each record read the same with the version of this program and
// with none, as those of before, and one of a newer program never read as if it were ours.
func TestARecordSaysItsVersion(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		holds        func(record string) fs.FS
		record, want string
	}{
		"replace": {func(record string) fs.FS {
			cut := restarted(record)
			cut.changed[layout] = cut.layout

			return server(t, cut.changed, cut.gone...)
		}, cutA, newerCut},
		"look": {func(record string) fs.FS {
			return server(t, map[string]string{keptLook: record, layout: lookable(declared)})
		}, written12, newerWaits},
		"read": {func(record string) fs.FS {
			return os.DirFS(partRead(t, map[string]string{wasRead: record}, nil))
		}, halfRead, "  /disk/b: integrity-system-1" + strayed},
		"scrub": {func(record string) fs.FS {
			return server(t, map[string]string{results + "large.json": record})
		}, `{"lost":true}`, ""},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			says := func(record string) string {
				files := test.holds(record)
				host := &sets.Host{
					Files: files, Namer: named, Ask: nil, Claim: nil, Now: today, Run: nil,
				}
				text, _ := run(t.Context(), []string{"status"}, host, 1000)

				return text
			}
			none, ours := says(test.record), says(versioned(test.record))
			newer := says(ofNewer(test.record))
			if none != ours || (newer == ours) != (test.want == "") ||
				!strings.Contains(newer, test.want) {
				t.Errorf("status says %q with no version, %q with ours and %q with a newer one, "+
					"want the same twice, then %q", none, ours, newer, test.want)
			}
		})
	}
}

func TestNothingIsDoneOnARecordOfANewerVersion(t *testing.T) {
	t.Parallel()

	typed, again := restarted(ofNewer(cutA)), restarted(ofNewer(cutA))
	typed.asked, again.asked = "replace /disk/a /disk/e", "replace /disk/c /disk/e"
	writes, returns := toLook("look --write /disk/b"), toLook(returnName)
	for _, test := range []*trial{writes, returns} {
		test.layout, test.changed[keptLook] = lookable(test.layout), ofNewer(written12)
	}
	for test, want := range map[*trial]string{
		typed: newerCut, again: newerCut, writes: newerWaits, returns: newerWaits,
	} {
		code, text, seen := attempt(t, test)
		acts := slices.ContainsFunc(seen, func(line string) bool {
			return test != returns || !strings.HasPrefix(line, "read | ") &&
				!strings.Contains(line, " stays out of ")
		})
		if code == 0 || acts || !strings.HasSuffix(text, "monad-disks: "+want+"\n") {
			t.Errorf("run(%s) = %d, %q after %q, want %q", test.asked, code, text, seen, want)
		}
	}
	if code, _, seen := attempt(t, restarted(ofNewer(cutA))); code != 0 ||
		!slices.Equal(seen, []string{newerCut}) {
		t.Errorf("run() at a start = %d after %q, want %q", code, seen, newerCut)
	}
}

// TestTheDiskOfANewerReplaceIsLeftToIt wants no failure at a start, before the disk has a place.
func TestTheDiskOfANewerReplaceIsLeftToIt(t *testing.T) {
	t.Parallel()

	for _, record := range []string{cutA, ofNewer(cutA)} {
		entering := restarted(record)
		entering.asked = returnName
		if code, text, seen := attempt(t, entering); code != 0 ||
			!strings.Contains(strings.Join(seen, "\n"), "it enters with its replace") {
			t.Errorf(
				"run() on %s = %d, %q after %q, want the disk left out",
				record,
				code,
				text,
				seen,
			)
		}
	}
}

func TestACutScrubKeepsTheLossOfANewerRecord(t *testing.T) {
	t.Parallel()

	test := &trial{
		asked: "record-scrub /persist/large 1", layout: declared,
		changed: map[string]string{results + "large.json": ofNewer(`{"lost":true}`)},
	}
	want := writes(`{"cut":"2026-12-24T12:00:00Z","lost":true}`, "/"+results+"large.json")
	if _, text, seen := attempt(t, test); !slices.Equal(seen, want) {
		t.Errorf("run() = %q after %q, want %q", text, seen, want)
	}
}

// TestAStoppedArrayGivesAWayOutOfANewerRecord is a dead disk beside a copy that waits, on a server
// that went back to an older version.
func TestAStoppedArrayGivesAWayOutOfANewerRecord(t *testing.T) {
	t.Parallel()

	code, text, _ := attempt(t, unanswerable("look --write /disk/b", ofNewer(written12)))
	if code != 65 || !strings.HasPrefix(text, "monad-disks: "+newerCopy+". When a dead disk") ||
		!strings.Contains(text, "is not known: only the newer monadOS reads which had them.") {
		t.Errorf("run() = %d, %q, want the way on without the answer", code, text)
	}
	code, text, _ = attempt(t, unanswerable(returnName, ofNewer(written12)))
	want := "monad-disks: " + strings.Replace(asksHow, noAnswer, newerCopy+". ", 1) + "\n"
	if code != 70 || !strings.HasSuffix(text, want) {
		t.Errorf("run() = %d, %q, want %q", code, text, want)
	}
}

// ofNewer is a record that a later version of the program wrote.
func ofNewer(record string) string {
	return strings.Replace(versioned(record), `"version":1`, `"version":2`, 1)
}
