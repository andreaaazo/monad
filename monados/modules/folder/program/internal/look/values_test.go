// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,gosec,maintidx // The words of Git.
package look_test

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/notice"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/place"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/trial"
)

const (
	film  = "people/alice/a film.mkv"
	notes = "people/notes"
)

// crafts is a change that the device signs, with one more file, by words and a time of its own.
func (home *home) crafts(file, content, words, when string, less ...string) string {
	home.tb.Helper()

	index := home.State + "/crafted"
	run := func(input string, args ...string) string {
		made := exec.CommandContext(home.tb.Context(), "git", args...)
		made.Dir, made.Stdin = home.Folder, strings.NewReader(input)
		made.Env = append(os.Environ(), "GIT_INDEX_FILE="+index, "GIT_AUTHOR_DATE="+when,
			"GIT_COMMITTER_DATE=@1000 +0000")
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

// holding is a change with one thing in folders in folders, twenty in each: a little change, and
// any number of them.
func (home *home) holding(deep int, entry string) string {
	home.tb.Helper()

	for range deep {
		lines := make([]string, 20)
		for at := range lines {
			lines[at] = entry + "\tn" + strconv.Itoa(1000+at)
		}
		entry = "040000 tree " + home.mktree(strings.Join(lines, "\n"))
	}

	return home.recorded(home.mktree(home.Git("ls-tree", shared)+"\n"+entry+"\tnotes"), shared)
}

// TestOneBadValueStopsNoLook is a thief who gives each of them to bed: bed says what it does not
// take, goes on with its looks, and hears desk, which puts that one out.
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

// TestAFileThatGrowsFillsNoHistory is a download on a PC with no other device: each look keeps what
// it
// finds, and once the history is full and an hour went by, the next look that finds it changed
// clears that. Then the rest leaves as ever.
func TestAFileThatGrowsFillsNoHistory(t *testing.T) {
	t.Parallel()

	desk := house(t, "desk")[0]
	desk.Write("download", "a part of it\n")
	desk.looks()
	part := desk.Git("hash-object", "download")
	file := filepath.Join(desk.State, "history", "objects", part[:2], part[2:])
	if err := errors.Join(os.Chmod(file, 0o600), os.Truncate(file, 1<<30)); err != nil {
		t.Fatal(err)
	}
	desk.Write("download", "another part of it\n")
	desk.looks()
	if _, err := os.Lstat(file); err != nil {
		t.Fatalf("what is younger than an hour goes: %v", err)
	}
	desk.Rests()
	desk.Delete("download")
	desk.edits(person, "k1 = 1", "k1 = 10")
	desk.goes()
	if _, err := os.Lstat(file); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("the part stays in the history: %v", err)
	}
	if given := desk.Git("show", shared+":"+person); !strings.Contains(given, "k1 = 10") {
		t.Errorf("the others are given\n%s", given)
	}
}

// TestAHarmedNameStopsNoLookOfAFullHistory is the name of another device that the disk lost, while
// a file grows: the history cannot be cleared, and each look goes on.
func TestAHarmedNameStopsNoLookOfAFullHistory(t *testing.T) {
	t.Parallel()

	desk := house(t, "desk")[0]
	desk.Write("download", "a part of it\n")
	desk.looks()
	part := desk.Git("hash-object", "download")
	file := filepath.Join(desk.State, "history", "objects", part[:2], part[2:])
	if err := errors.Join(os.Chmod(file, 0o600), os.Truncate(file, 1<<30)); err != nil {
		t.Fatal(err)
	}
	trial.Fill(t, filepath.Join(desk.State, "history"), map[string]string{"refs/devices/lap": ""})
	for _, words := range []string{"one\n", "two\n"} {
		desk.Write("download", words)
		desk.looks()
	}
}

// TestAClearingThatIsCutStopsNoJoin is a put-out with a question open, and a PC that stops while
// Git
// takes away what nothing names: of what was made again a part is there without its files.
func TestAClearingThatIsCutStopsNoJoin(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed", "thief")
	desk, bed, stolen := homes[0], homes[1], homes[2]
	stolen.edits(person, "k2 = 2", "k2 = evil")
	stolen.edits(person, "k3 = 3", "k3 = evil")
	stolen.keeps()
	bed.hears(stolen)
	bed.keeps()
	bed.edits(person, "k2 = evil", "k2 = mine")
	bed.edits(person, "k4 = 4", "k4 = bed")
	bed.keeps()
	desk.edits(person, "k4 = 4", "k4 = desk")
	desk.puts(stolen)
	bed.hears(desk)
	for _, home := range []*home{desk, bed} {
		home.cuts()
	}
	bed.edits(person, "k4 = bed", "k4 = desk")
	bed.keeps()
	desk.hears(bed)
	bed.hears(desk)
	if !alike(desk, bed) || !desk.holds(person, "k2 = mine") {
		t.Errorf("they are not alike, and bed says %.700v", bed.looks())
	}
}

// cuts is a clearing of the history that ends once each tree that nothing names is gone, and
// nothing
// else yet.
func (home *home) cuts() {
	home.tb.Helper()

	history := filepath.Join(home.State, "history")
	err := os.Remove(filepath.Join(history, "remade"))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		home.tb.Fatal(err)
	}
	for line := range strings.Lines(home.Git("prune", "--dry-run", "--expire=now")) {
		name, kind, _ := strings.Cut(strings.TrimSpace(line), " ")
		if kind != "tree" {
			continue
		}
		if err = os.Remove(filepath.Join(history, "objects", name[:2], name[2:])); err != nil {
			home.tb.Fatal(err)
		}
	}
}

// TestTheChangeThatCountsIsWeighedToo is a flood of folders by a device that is in, under a light
// change
// of a stranger: what counts is the one below, and no part of it is read.
func TestTheChangeThatCountsIsWeighedToo(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed", "a-thief")
	bed, stolen := homes[1], homes[2]
	light := stolen.Git("rev-parse", shared+"^{tree}")
	empty := stolen.Git("hash-object", "-t", "tree", "-w", "/dev/null")
	heavy := stolen.holding(9, "040000 tree "+empty)
	stranger := enter(t, trial.New(t), "a-thief")
	stranger.copies(stolen)
	stranger.Git("fetch", "--quiet", stolen.State+"/history", heavy+":refs/heads/heavy")
	stranger.tells(bed, stranger.recorded(light, heavy))
	ctx, stop := context.WithTimeout(t.Context(), 20*time.Second)
	defer stop()
	if err := bed.one.Once(ctx); err != nil {
		t.Fatalf("the look does not end by itself: %v", err)
	}
	if said := bed.looks(); len(said) != 1 ||
		!strings.Contains(said[0].Text, "10000 files and folders") {
		t.Fatalf("bed says %+v", said)
	}
}

// TestOneBadValueAsksAllTheSame is a thief who changes what bed changed too, in a file or at a date
// out
// of all measure: bed asks, and hears desk, which puts that one out.
func TestOneBadValueAsksAllTheSame(t *testing.T) {
	t.Parallel()

	for file, when := range map[string]string{
		notes: "@99999999999999 +0000", "people/-a\n\"\\\xff\x1b[2J": "@1000 +0000",
	} {
		homes := house(t, "desk", "bed", "a-thief")
		desk, bed, stolen := homes[0], homes[1], homes[2]
		bed.fills(map[string]string{file: "of bed\n"})
		stolen.tells(bed, stolen.crafts(file, "of a thief\n", "x", when))
		said := bed.looks()
		if len(said) != 1 || said[0].Kind != notice.Clash || bed.asked() == nil {
			t.Fatalf("%q: bed says %.900v", file, said)
		}
		desk.puts(stolen)
		bed.hears(desk)
		bed.goes()
		if said = bed.looks(); bed.is("devices/a-thief.json") || !bed.holds(file, "of bed") {
			t.Fatalf("%q: bed does not hear desk: %.900v", file, said)
		}
	}
}

// TestACommitOfAnyDateIsSigned is one that the owner makes by hand of a change that has a date out
// of all
// measure, as Git keeps it: it leaves for the others.
func TestACommitOfAnyDateIsSigned(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed")
	desk, bed := homes[0], homes[1]
	desk.edits(person, "k1 = 1", "k1 = desk")
	desk.Git("add", "--force", person)
	desk.Git("commit", "--quiet", "--date", "@99999999999999 +0200", "--message", "one day")
	desk.keeps()
	bed.hears(desk)
	if !alike(desk, bed) || !bed.holds(person, "k1 = desk") ||
		desk.Git("log", "-1", "--date=raw", "--format=%ad", shared) != "99999999999999 +0200" {
		t.Fatalf("bed has not what desk made: %s", desk.Git("log", "-1", "--date=raw", shared))
	}
}

// TestNoFileSaysHowToJoin is a folder whose attributes would put two edits of one line one after
// the other: each keeps its own.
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

// TestAFolderThatNoOtherTakesSaysSo is one with more than the others would take: it is this
// machine that says so, whatever they give.
func TestAFolderThatNoOtherTakesSaysSo(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed")
	desk, bed := homes[0], homes[1]
	bed.piles("people/many", 101)
	desk.edits(person, "k1 = 1", "k1 = desk")
	desk.keeps()
	desk.tells(bed, shared)
	said := bed.looks()
	if len(said) != 1 ||
		!strings.HasPrefix(said[0].Text, "Nothing leaves the folder, nor comes: it "+
			"holds more than 10000 files") {
		t.Fatalf("bed says %.500v", said)
	}
	bed.Delete("people/many")
	bed.looks()
	if said = bed.looks(); !bed.holds(person, "k1 = desk") {
		t.Fatalf("with less it takes nothing: %+v", said)
	}
	for _, home := range homes {
		home.goes()
		home.piles("people/"+home.name, 60)
		home.goes()
	}
	want := "A change of desk is not taken yet: it holds more than 10000 files and folders, or 256 " +
		"MiB. Both of you may have added to it: move a large file out of the folder, on the " +
		"machine that has it"
	if said = bed.hears(desk); len(said) != 1 || said[0].Text != want {
		t.Fatalf("of two halves bed says %.500v", said)
	}
}

// TestALargeFileStaysHere is a film that the owner put in the folder: it leaves for nobody, and the
// rest
// goes on both ways.
func TestALargeFileStaysHere(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed")
	desk, bed := homes[0], homes[1]
	desk.grows(film, 1<<40)
	desk.edits(person, "k1 = 1", "k1 = desk")
	desk.goes()
	said := desk.looks()
	if len(said) != 1 || said[0].Kind != notice.Left || !strings.HasPrefix(said[0].Text,
		"With 'people/alice/a film.mkv' the folder would hold more than 256 MiB, ") {
		t.Fatalf("desk says %+v", said)
	}
	bed.hears(desk)
	bed.goes()
	bed.edits(person, "k2 = 2", "k2 = bed")
	bed.goes()
	desk.hears(bed)
	desk.goes()
	if bed.is(film) || !desk.is(film) || !bed.holds(person, "k1 = desk") ||
		!desk.holds(person, "k2 = bed") {
		t.Fatalf("the film is on bed %v, on desk %v", bed.is(film), desk.is(film))
	}
}

// TestALargeFileGivesWayToNobody is one where another device has a small one: what that device
// gives
// is refused by name, and nothing reads the large one. Once it is moved, all comes.
func TestALargeFileGivesWayToNobody(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed")
	desk, bed := homes[0], homes[1]
	desk.grows(film, 1<<40)
	bed.Write(film, "small\n")
	bed.edits(person, "k2 = 2", "k2 = bed")
	bed.goes()
	for range 2 {
		said := desk.hears(bed)
		if len(said) != 2 || desk.holds(person, "k2 = bed") || !strings.HasPrefix(
			said[0].Text,
			"A change of bed is not taken yet: it has a file where 'people/alice/a film.mkv' is, ",
		) {
			t.Fatalf("desk says %+v", said)
		}
	}
	desk.Delete(film)
	desk.looks()
	desk.looks()
	if !desk.holds(film, "small") || !desk.holds(person, "k2 = bed") {
		t.Fatal("with the large one moved, nothing comes")
	}
}

// TestNoMeetingSignsALargeFile is a new PC whose owner made a commit of a film before it met
// another:
// it says so, and the film is in the history of nobody.
func TestNoMeetingSignsALargeFile(t *testing.T) {
	t.Parallel()

	desk := house(t, "desk", "bed")[0]
	sofa := enter(t, trial.New(t), "sofa")
	sofa.madeFrom(desk)
	sofa.grows(film, 1<<28)
	sofa.means("a film")
	sofa.looks()
	said := sofa.hears(desk)
	if len(said) == 0 || !strings.Contains(said[0].Text, ", the largest in "+film+". ") ||
		sofa.Git("for-each-ref", shared) != "" {
		t.Fatalf("sofa says %+v, and shares %q", said, sofa.Git("for-each-ref", shared))
	}
}

// TestALargeFileBesideACloneIsNotRead is one in a folder that is refused for another reason.
func TestALargeFileBesideACloneIsNotRead(t *testing.T) {
	t.Parallel()

	desk := house(t, "desk")[0]
	desk.grows(film, 1<<40)
	desk.Write("people/alice/a clone/.git/HEAD", "x")
	said := desk.looks()
	if len(said) != 1 ||
		!strings.HasPrefix(said[0].Text, "Nothing leaves the folder. In it, people/alice/a clone") {
		t.Fatalf("desk says %+v", said)
	}
}

// TestALargeFileOfTheOthersIsRefused is one that they have, and that grew: without it they would
// lose
// it, so nothing leaves.
func TestALargeFileOfTheOthersIsRefused(t *testing.T) {
	t.Parallel()

	desk := house(t, "desk", "bed")[0]
	desk.grows(person, 1<<40)
	said := desk.looks()
	if len(said) != 1 ||
		!strings.HasPrefix(said[0].Text, "Nothing leaves the folder, nor comes: it "+
			"holds more than ") ||
		!strings.Contains(said[0].Text, ": "+person+" grew here. ") {
		t.Fatalf("with a large file that bed has desk says %+v", said)
	}
	desk.Git("restore", "--source="+shared, person)
	if said = desk.looks(); len(said) > 0 {
		t.Fatalf("as it was before desk says %+v", said)
	}
}

// TestACommitOfALargeFileIsTakenBack is one that the owner made by hand: nothing leaves until the
// line that they type takes it back, and the history of no device has the film.
func TestACommitOfALargeFileIsTakenBack(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed")
	desk, bed := homes[0], homes[1]
	desk.grows(film, 1<<28)
	desk.means("a film")
	desk.edits(person, "k3 = 3", "k3 = desk")
	desk.goes()
	said := desk.looks()
	if len(said) < 2 || !strings.HasSuffix(said[0].Text, ", the largest in "+film+". To have your "+
		"files as they are, and none of those commits, type in the folder: git reset "+shared) {
		t.Fatalf("with a commit of it desk says %+v", said)
	}
	desk.shell(said[0].Text, "in the folder: ")
	desk.Delete(film)
	desk.goes()
	said = desk.looks()
	if len(said) > 0 || desk.Git("log", "--all", "--format=%H", "--", film) != "" {
		t.Fatalf("with the film gone desk says %+v", said)
	}
	bed.hears(desk)
	if !alike(desk, bed) || !bed.holds(person, "k3 = desk") {
		t.Fatal("bed has not what desk wrote")
	}
}

// grows makes a file of so many bytes, of which the disk keeps none.
func (home *home) grows(file string, size int64) {
	home.tb.Helper()

	home.Write(file, "")
	if err := os.Truncate(filepath.Join(home.Folder, file), size); err != nil {
		home.tb.Fatal(err)
	}
}

// piles writes so many folders of a hundred files.
func (home *home) piles(under string, folders int) {
	home.tb.Helper()

	for at := range folders * 100 {
		home.Write(under+"/"+strconv.Itoa(at/100)+"/"+strconv.Itoa(at), "x")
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
		tooMany = broken + "it holds more than 10000 files and folders, or 256 MiB"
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
			return home.holding(10, "100644 blob "+home.Git("hash-object", "-w", "flake.nix"))
		}},
		"a flood of folders": {says: tooMany, crafts: func(home *home) string {
			empty := home.Git("hash-object", "-t", "tree", "-w", "/dev/null")

			return home.holding(10, "040000 tree "+empty)
		}},
		"a flood of bytes": {says: tooMany, crafts: func(home *home) string {
			home.Write("big", strings.Repeat("x", 1<<20))

			return home.holding(2, "100644 blob "+home.Git("hash-object", "-w", "big"))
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
