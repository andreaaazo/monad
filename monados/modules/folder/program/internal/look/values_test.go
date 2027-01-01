// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,gosec,maintidx // The words of Git.
package look_test

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/place"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/trial"
)

const notes = "people/notes"

// crafts is a change that the device signs, with one more file, by words and a time of its own.
func (home *home) crafts(file, content, words, when string, less ...string) string {
	home.tb.Helper()

	index := home.State + "/crafted"
	run := func(input string, args ...string) string {
		made := exec.CommandContext(home.tb.Context(), "git", args...)
		made.Dir, made.Stdin = home.Folder, strings.NewReader(input)
		made.Env = append(os.Environ(), "GIT_INDEX_FILE="+index, "GIT_AUTHOR_DATE="+when,
			"GIT_COMMITTER_DATE="+when)
		said, err := made.Output()
		if err != nil {
			home.tb.Fatalf("git %q: %v", args, err)
		}

		return strings.TrimSpace(string(said))
	}
	run("", "read-tree", shared)
	for _, gone := range less {
		run("", "rm", "-r", "--quiet", "--cached", gone)
	}
	if file != "" {
		object := run(content, "hash-object", "-w", "--stdin")
		run("100644 "+object+"\t"+file+"\x00", "update-index", "-z", "--index-info")
	}

	return run(words, "-c", "gpg.format=ssh", "-c", "user.signingKey="+home.Secret(), "-c",
		"user.name=aaa", "-c", "user.email=aaa@example.org", "commit-tree", "-S", "-F", "-", "-p",
		shared, run("", "write-tree"))
}

// odd is a change that no program of ours writes, and what the one who hears it says, or nothing.
type odd struct {
	crafts func(home *home) string
	says   string
}

// holding is a change with one file in folders in folders, each so many times as the one above: a
// little
// change, and any number of files.
func (home *home) holding(deep string, times int, makes ...string) string {
	home.tb.Helper()

	entry := "100644 blob " + home.Git(makes...)
	for range deep {
		lines := make([]string, times)
		for at := range lines {
			lines[at] = entry + "\tn" + strconv.Itoa(1000+at)
		}
		entry = "040000 tree " + home.mktree(strings.Join(lines, "\n"))
	}

	return home.recorded(home.mktree(home.Git("ls-tree", shared)+"\n"+entry+"\tnotes"), shared)
}

// TestOneBadValueStopsNoLook is a thief who gives each of them to bed: bed says what it does not
// take,
// goes on with its looks, and hears desk, which puts that one out.
func TestOneBadValueStopsNoLook(t *testing.T) {
	t.Parallel()

	for what, odd := range oddities(t) {
		t.Run(what, func(t *testing.T) {
			t.Parallel()

			homes := house(t, "desk", "bed", "a-thief")
			desk, bed, stolen := homes[0], homes[1], homes[2]
			desk.fills(map[string]string{notes: "1\n", "people/deep/er/notes": "1\n"})
			bed.hears(desk)
			bed.goes()
			stolen.hears(desk)
			stolen.goes()
			bed.Git("-c", "fetch.fsckObjects=true", "fetch", "--quiet", stolen.State+"/history",
				"+"+odd.crafts(stolen)+":refs/devices/a-thief")
			said := bed.looks()
			if odd.says == "" != (len(said) == 0) ||
				!strings.Contains(fmt.Sprint(said), odd.says) {
				t.Errorf("bed says %.900v", said)
			}
			bed.goes()
			desk.Write(lock, "lock 2\n")
			desk.puts(stolen)
			bed.hears(desk)
			bed.goes()
			if said = bed.looks(); bed.is("devices/a-thief.json") || !bed.holds(lock, "lock 2") ||
				strings.Contains(bed.Git("ls-files", "-z", "devices"), "-a") {
				t.Fatalf("bed does not hear desk: %.900v", said)
			}
		})
	}
}

// TestNoFileSaysHowToJoin is a folder whose attributes would put two edits of one line one after
// the
// other: each keeps its own.
func TestNoFileSaysHowToJoin(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed")
	desk, bed := homes[0], homes[1]
	desk.fills(map[string]string{".gitattributes": "* merge=union\n"})
	bed.hears(desk)
	bed.goes()
	for _, home := range homes {
		home.edits(person, "k1 = 1", "k1 = "+home.name)
		home.keeps()
	}
	said := bed.hears(desk)
	if len(said) != 1 || bed.holds(person, "k1 = desk") || !bed.holds(person, "k1 = bed") {
		t.Fatalf("bed says %+v, and holds\n%s", said, bed.Read(person))
	}
}

// TestOneBadValueStopsNoFirstMeeting is a thief who gives a new machine no change at all: it meets
// desk all the same.
func TestOneBadValueStopsNoFirstMeeting(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "a-thief")
	desk, stolen := homes[0], homes[1]
	bed := enter(t, trial.New(t), "bed")
	desk.lets(bed)
	desk.Write("hosts/bed/host.nix", "bed\n")
	desk.means("a new machine")
	desk.keeps()
	bed.madeFrom(desk)
	stolen.tells(bed, stolen.Git("rev-parse", shared+":"+person))
	bed.looks()
	desk.edits(person, "k1 = 1", "k1 = desk")
	desk.keeps()
	said := bed.hears(desk)
	if !bed.holds(person, "k1 = desk") {
		t.Fatalf("bed does not meet desk: %+v", said)
	}
}

// fills writes some files, and gives them to the others.
func (home *home) fills(files map[string]string) {
	home.tb.Helper()

	for file, content := range files {
		home.Write(file, content)
	}
	home.means("more of mine")
	home.keeps()
}

// oddities is each kind of value that a device writes and a look reads, out of all measure.
func oddities(t *testing.T) map[string]odd {
	t.Helper()

	const (
		broken  = "A change of a-thief is not taken yet: "
		late    = "@99999999999999 +0000"
		now     = "@1000 +0000"
		tooLong = "no disk here takes so long a name"
		tooMany = broken + "it holds more than 10000 files, or 256 MiB"
	)
	adds := func(file, content string, less ...string) func(home *home) string {
		return func(home *home) string { return home.crafts(file, content, "x", now, less...) }
	}
	names := func(what string) func(home *home) string {
		return func(home *home) string { return home.Git("rev-parse", shared+what) }
	}
	long := strings.Repeat("n", place.Longest+1)

	return map[string]odd{
		"a date": {
			says: "On a-thief, this machine is no longer one of your devices, since ",
			crafts: func(home *home) string {
				return home.crafts("", "", "x", late, "devices/bed.json")
			},
		},
		"a deep name": {
			crafts: adds(strings.Repeat(long[:200]+"/", 21)+"x", "x"), says: "/x: " + tooLong,
		},
		"a device": {
			crafts: adds("devices/x.json", strings.Repeat("[", 200_000)),
			says:   broken + "devices/x.json does not read",
		},
		"a file":              {crafts: names(":" + person), says: broken},
		"a file for a folder": {crafts: adds("people/deep", "x", "people/deep")},
		"a folder for a file": {crafts: adds(notes+"/x", "x", notes)},
		"a flood": {says: tooMany, crafts: func(home *home) string {
			return home.holding(strings.Repeat("n", 10), 10, "hash-object", "-w", "flake.nix")
		}},
		"a flood of bytes": {says: tooMany, crafts: func(home *home) string {
			big := filepath.Join(home.tb.TempDir(), "big")
			if err := os.WriteFile(big, make([]byte, 1<<20), 0o600); err != nil {
				home.tb.Fatal(err)
			}

			return home.holding("nn", 20, "hash-object", "-w", big)
		}},
		"a lock": {
			crafts: adds(lock, `{"nodes":{"monad":{"locked":{"lastModified":1e99}}}}`),
			says:   "The folder holds a change that this machine does not run yet",
		},
		"a long name":   {crafts: adds("people/"+long[1:], "x")},
		"a longer name": {crafts: adds("people/"+long, "x"), says: "nnn: " + tooLong},
		"a state":       {crafts: names("^{tree}"), says: broken},
		"an odd name": {
			crafts: adds("devices/-a\n\"\\\xff\x1b[2J.json", presents(t, trial.New(t).Key)),
			says:   "its name has what no screen shows",
		},
		"no words": {crafts: func(home *home) string { return home.crafts(notes, "x", "", now) }},
	}
}
