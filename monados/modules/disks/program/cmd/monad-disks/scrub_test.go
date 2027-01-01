// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Names and fixtures are the specification.
package main

import (
	"cmp"
	"io/fs"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/andreaaazo/monad/monados/modules/disks/program/internal/sets"
)

const (
	old      = ", not in the last 35 days"
	rescrub  = ": run sudo systemctl start --no-block "
	results  = "var/lib/monad-disks/"
	scrubbed = `{"full":"2026-12-01T12:00:00Z"}`
	whyCut   = ", and when it is cut again read why with sudo journalctl --unit "

	fastScrub   = "btrfs-scrub@persist-fast.service"
	soundStick  = `stick: whole\n  it opened the system on 2026-12-01, and \S+ tries .*\n`
	largeScrub  = "btrfs-scrub@persist-large.service"
	systemScrub = "btrfs-scrub@-.service"
)

func TestStatusSaysWhenEachSetWasScrubbed(t *testing.T) {
	t.Parallel()

	const read, never = "last full scrub 2026-12-01", "no full scrub of its disks yet"
	for name, test := range map[string]struct {
		large string
		want  string
		code  int
	}{
		"lately": {scrubbed, read + " by " + largeScrub, 0},
		"on the last day that counts": {
			`{"full": "2026-11-19T12:00:00Z"}`, "last full scrub 2026-11-19 by " + largeScrub, 0,
		},
		"too long ago": {
			`{"full": "2026-11-19T11:59:00Z"}`,
			"last full scrub 2026-11-19" + old + rescrub + largeScrub, 3,
		},
		"in the future": {
			`{"full": "2027-02-01T12:00:00Z"}`,
			"last full scrub 2027-02-01" + old + rescrub + largeScrub, 3,
		},
		"cut after a full one": {
			`{"full": "2026-12-01T12:00:00Z", "cut": "2026-12-24T12:00:00Z"}`,
			read + ", and the one of 2026-12-24 was cut" + rescrub + largeScrub + whyCut +
				largeScrub, 3,
		},
		"cut at first": {
			`{"cut": "2026-12-24T12:00:00Z"}`,
			never + ", and the one of 2026-12-24 was cut" + rescrub + largeScrub + whyCut +
				largeScrub, 3,
		},
		"never, or in a result that a power cut emptied": {"", never + rescrub + largeScrub, 3},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			says(t, server(t, map[string]string{results + "large.json": test.large}), test.code,
				"fast: whole\n  "+read+" by "+fastScrub+fastRead+"large: whole\n  "+test.want+
					"\nsystem: whole\n  "+read+" by "+systemScrub+systemRead)
		})
	}
}

func TestStatusSaysThatASetLostBlocks(t *testing.T) {
	t.Parallel()

	const never = "no full scrub of its disks yet" + rescrub
	files := map[string]string{
		results + "large.json": `{"full": "2026-12-01T12:00:00Z", "lost": true}`,
	}
	says(t, server(t, files, results+"fast.json", results+"system.json"), 1,
		"fast: whole\n  "+never+fastScrub+fastRead+"large: not whole\n  a "+
			"full scrub met blocks that no copy repairs: restore the files that sudo journalctl "+
			"--grep=BTRFS names, then, as root, run systemctl start --wait "+
			largeScrub+" && btrfs device stats --reset /persist/large\n  last full scrub "+
			"2026-12-01 by "+largeScrub+"\nsystem: whole\n  "+
			never+systemScrub+systemRead)
	files[results+"fast.json"] = folder
	says(t, server(t, files), 70,
		"monad-disks: read the kernel: read "+results+"fast.json: is a directory\n")
}

func TestReplaceTakesBackTheDateOfTheDeadDisk(t *testing.T) {
	t.Parallel()

	const file = results + "large.json"
	forgets := func(kept, left string) *trial {
		test := volume(map[string]string{file: kept})
		test.effects[writes(left, "/"+file)[0]] = map[string]string{file + ".new": left}
		test.effects[saveDate] = map[string]string{file: left}

		return test
	}
	code, text, _ := attempt(t, forgets(scrubbed, "{}"))
	want := "large: whole\n  no full scrub of its disks yet" + rescrub + largeScrub + "\n"
	if code != 3 || !strings.Contains(text, want) || !strings.HasSuffix(text, unread+warning) {
		t.Errorf("run() = %d, %q, want 3 and %q", code, text, want)
	}
	const lost = `{"lost":true}`
	code, _, seen := attempt(t, forgets(`{"cut": "2026-12-01T12:00:00Z", "lost": true}`, lost))
	if code != 1 || !slices.Contains(seen, writes(lost, "/"+file)[0]) {
		t.Errorf("run() = %d after %q, want 1 and the loss kept", code, seen)
	}
}

func TestARecordTakesTheCodeOfTheScrub(t *testing.T) {
	t.Parallel()

	const (
		large = "/persist/large "
		cut   = `{"full":"2026-12-01T12:00:00Z","cut":"2026-12-24T12:00:00Z"}`
		full  = `{"full":"2026-12-24T12:00:00Z"}`
		lost  = `{"full":"2026-12-24T12:00:00Z","lost":true}`
		both  = `{"full":"2026-12-01T12:00:00Z","cut":"2026-12-24T12:00:00Z","lost":true}`
	)
	missing := []string{btrfs + "devices/dm-7"}
	for name, test := range map[string]struct {
		changed map[string]string
		asked   string
		fault   string
		set     string
		result  string
		gone    []string
	}{
		"every block read":        {asked: large + "0", result: full},
		"blocks with no copy":     {asked: large + "3", result: lost},
		"canceled":                {asked: large + "1", result: cut},
		"nothing to resume":       {asked: large + "2", result: cut},
		"killed":                  {asked: large + "TERM", result: cut},
		"on md":                   {asked: "/persist/fast 0", set: "fast", result: full},
		"a disk of another btrfs": {asked: "/ 0", gone: missing, set: "system", result: full},
		"a disk missing":          {asked: large + "0", gone: missing, result: cut},
		"canceled, after blocks with no copy": {
			asked: large + "1", result: both, changed: map[string]string{
				results + "large.json": strings.Replace(both, "24", "20", 1),
			},
		},
		"a disk that died in use": {asked: large + "3", gone: []string{"disk/c"}, result: cut},
		"a btrfs that went away": {
			asked: large + "0", gone: []string{btrfs + "devices/"}, result: cut,
		},
		"a file that the kernel does not give": {
			asked: "/ 0", changed: map[string]string{"sys/class/block/dm-7/dm/name": folder},
			set: "system", result: cut,
			fault: "read the kernel: read sys/class/block/dm-7/dm/name: is a directory\n",
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			code, text := 0, ""
			if strings.Contains(test.result, "cut") {
				code = 70
				text = "monad-disks: the scrub was cut before it read every block\n" + test.fault
			}
			file := "/" + results + cmp.Or(test.set, "large") + ".json"
			joins(t, &trial{
				asked: "record-scrub " + test.asked, layout: declared, changed: test.changed,
				gone: test.gone,
			}, code, text, writes(test.result, file))
		})
	}
}

func TestARecordSaysThatItWasNotKept(t *testing.T) {
	t.Parallel()

	const file = "/" + results + "system.json"
	steps := writes(`{"full":"2026-12-24T12:00:00Z"}`, file)
	for place, step := range steps {
		joins(t, &trial{asked: "record-scrub / 0", layout: declared, fails: step}, 70,
			"monad-disks: a step failed\n", steps[:place+1])
	}
}

func TestARecordRefusesWhatIsNotASet(t *testing.T) {
	t.Parallel()

	refuses(t, &trial{asked: "record-scrub /persist/old 0", layout: declared}, 65,
		"/persist/old holds no set of this server\n")
	answers(t, "record-scrub / 0", nil, 77,
		"monad-disks: record-scrub needs root: run it through sudo\n")
	answers(t, "record-scrub /", nil, 64, usage)
	answers(t, "scrub", nil, 64, usage)
}

func says(t *testing.T, files fs.FS, code int, want string) {
	t.Helper()

	host := &sets.Host{Files: files, Namer: named, Ask: nil, Claim: nil, Now: today, Run: nil}
	found, status := run(t.Context(), []string{"status"}, host, 1000)
	if found = regexp.MustCompile(soundStick).ReplaceAllString(found, ""); status != code ||
		found != want {
		t.Errorf("run(status) = %d, %q, want %d, %q", status, found, code, want)
	}
}

func today() time.Time {
	return time.Date(2026, time.December, 24, 12, 0, 0, 0, time.UTC)
}

func writes(result, file string) []string {
	return []string{
		versioned(result) + " | tee " + file + ".new", "mv " + file + ".new " + file,
		"sync --file-system " + file,
	}
}

// versioned is a record as the program writes it: the ones here have no version, as those of
// before.
func versioned(record string) string {
	fields, isRecord := strings.CutPrefix(record, "{")
	if isRecord && !strings.HasPrefix(fields, `"version"`) {
		return strings.Replace(`{"version":1,`+fields, ",}", "}", 1)
	}

	return record
}

func unscrubbed(text string) string {
	return regexp.MustCompile(` {2}last full (scrub|check) 2026-12-01 by \S+\n|`+soundStick).
		ReplaceAllString(text, "")
}
