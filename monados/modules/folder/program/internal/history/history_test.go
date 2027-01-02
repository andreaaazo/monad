// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,gosec,maintidx,wrapcheck // Names and fixtures are the specification.
package history_test

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/history"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/trial"
)

const (
	arriving = "refs/monad/arriving"
	host     = "hosts/desk/host.nix"
	person   = "people/alice/person.nix"
)

// TestBeginsBesideTheFolder is the first time: Git works in the folder, and the folder
// holds one line of it.
func TestBeginsBesideTheFolder(t *testing.T) {
	t.Parallel()

	device, kept := begin(t)
	place := filepath.Join(device.State, "history")
	if pointer := device.Read(".git"); pointer != "gitdir: "+place+"\n" {
		t.Fatalf(".git holds %q", pointer)
	}
	if change := sign(t, kept, "one"); len(change) != 64 {
		t.Fatalf("a change is not named by SHA-256: %s", change)
	}
	if _, err := open(t, device); err != nil {
		t.Fatalf("the second time: %v", err)
	}
	if branch := device.Git("branch", "--show-current"); branch != "folder" {
		t.Fatalf("the owner is on %q", branch)
	}
}

// TestLeavesAnotherHistoryAlone is a folder that its owner already keeps in Git.
func TestLeavesAnotherHistoryAlone(t *testing.T) {
	t.Parallel()

	device := trial.New(t)
	device.Git("init", "--quiet")
	if _, err := open(t, device); !errors.Is(err, history.ErrOther) {
		t.Fatalf("a history of the owner: %v", err)
	}

	device = trial.New(t)
	device.Write(".git", "gitdir: /elsewhere\n")
	if _, err := open(t, device); !errors.Is(err, history.ErrOther) {
		t.Fatalf("a pointer to another history: %v", err)
	}
}

// TestSignsWithTheKeyOfTheDevice asks ssh-keygen, through Git, who made the change.
func TestSignsWithTheKeyOfTheDevice(t *testing.T) {
	t.Parallel()

	device, kept := begin(t)
	change := sign(t, kept, "one")
	other := trial.New(t)
	for key, trusted := range map[string]bool{device.Key: true, other.Key: false} {
		if signed := device.Signed(change, key); signed != trusted {
			t.Fatalf("signed by %s: %v", key, signed)
		}
	}
}

// TestTakesEachFileOfTheFolder is what the .gitignore of the template would hide, and
// what is not of the folder.
func TestTakesEachFileOfTheFolder(t *testing.T) {
	t.Parallel()

	device, kept := begin(t)
	device.Write("copied", "the state of a stick\n")
	device.Write("people/.monad-folder-123", "half a file\n")
	device.Write("notes/copied", "of the owner\n")
	files, err := kept.Files(t.Context(), here(t, kept))
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{".gitignore", host, "notes/copied", person}; !slices.Equal(files, want) {
		t.Fatalf("the files are %v, not %v", files, want)
	}
}

// TestIsLeftNamesWhatHereLeavesOut is the same name asked of both.
func TestIsLeftNamesWhatHereLeavesOut(t *testing.T) {
	t.Parallel()

	device, kept := begin(t)
	names := []string{
		".monad-folder-1", ".monad-folder-5/inside", "Copied", "copied/deep/inside", "copied2",
		"deep/.monad-folder-2/in/side",
		"deep/a.monad-folder-3", "deep/copied/inside", "devices/.monad-folder-4.json",
		"devices/.monad-folder", ".monad-folders/inside",
	}
	for _, name := range names {
		device.Write(name, "one\n")
	}
	files, err := kept.Files(t.Context(), here(t, kept))
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range names {
		if slices.Contains(files, name) == history.IsLeft(name) {
			t.Errorf("%s: a look and IsLeft say otherwise", name)
		}
	}
}

// TestEveryDateIsRead is a change of a year that no clock shows.
func TestEveryDateIsRead(t *testing.T) {
	t.Parallel()

	const late = 99_999_999_999_999

	device, kept := begin(t)
	device.Git("init", "--quiet")
	device.Git("add", "--force", "--all")
	device.Git("commit", "--quiet", "--date", "@"+strconv.Itoa(late)+" +0000", "--message", "x")
	change := device.Git("rev-parse", "HEAD")
	when, err := kept.When(t.Context(), change)
	if err != nil || when.Unix() != late {
		t.Fatalf("it says %v: %v", when, err)
	}
}

// TestWrittenNamesEachFileAsItIs is a name that Git would write in another way for a terminal.
func TestWrittenNamesEachFileAsItIs(t *testing.T) {
	t.Parallel()

	const odd = "devices/o\"d\n\\d\xff.json"

	device, kept := begin(t)
	device.Write(odd, "one\n")
	change, err := kept.Record(t.Context(), here(t, kept), "x")
	if err != nil {
		t.Fatal(err)
	}
	device.Delete(odd)
	device.Write("devices/plain.json", "two\n")
	next, err := kept.Record(t.Context(), here(t, kept), "x", change)
	if err != nil {
		t.Fatal(err)
	}
	written, _, err := kept.Written(t.Context(), "devices/", next)
	if err != nil || written[change][odd] == "" || len(written[change]) != 1 ||
		written[next]["devices/plain.json"] == "" || len(written[next]) != 2 {
		t.Fatalf("it says %q: %v", written, err)
	}
	if object, isGone := written[next][odd]; object != "" || !isGone {
		t.Fatalf("what went is %q, said %v", object, isGone)
	}
}

// TestRefusesWhatIsNoPlainFile is a link, a pipe and a clone, which another device could not
// have.
func TestRefusesWhatIsNoPlainFile(t *testing.T) {
	t.Parallel()

	device, kept := begin(t)
	device.Link("/etc/passwd", "hosts/desk/facter.json")
	_, err := kept.Here(t.Context())
	if !errors.Is(err, history.ErrFile) || !strings.Contains(err.Error(), "facter.json") {
		t.Fatalf("a link: %v", err)
	}
	device.Delete("hosts/desk/facter.json")

	if err = syscall.Mkfifo(filepath.Join(device.Folder, "pipe"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err = kept.Here(t.Context()); !errors.Is(err, history.ErrFile) {
		t.Fatalf("a pipe: %v", err)
	}
	device.Delete("pipe")

	device.Write("clone/file", "of another\n")
	device.Git("init", "--quiet", "clone")
	device.Git("-C", "clone", "add", "file")
	device.Git("-C", "clone", "commit", "--quiet", "--message", "one")
	if _, err = kept.Here(t.Context()); !errors.Is(err, history.ErrFile) {
		t.Fatalf("a clone: %v", err)
	}
	device.Delete("clone")
	here(t, kept)
}

// TestLeavesOutWhatABuildLeft is the links of Nix, which the store may no longer hold, and a
// commit by hand that took them too.
func TestLeavesOutWhatABuildLeft(t *testing.T) {
	t.Parallel()

	device, kept := begin(t)
	before := here(t, kept)
	left := []string{"hosts/desk/result-man", "res[u]lt *", "result"}
	for _, link := range left {
		device.Link("/nix/store/0-monados.iso", link)
	}
	for _, file := range []string{"hosts/desk/result", "result of mine"} {
		device.Write(file, "of the owner\n")
	}
	tree := here(t, kept)
	device.Git("add", "--force", "--all")
	device.Git("commit", "--quiet", "--message", "all of it")
	last := sign(t, kept, "the rest")
	for _, state := range []string{tree, last} {
		added, err := kept.Changed(t.Context(), before, state)
		if err != nil || !slices.Equal(added, []string{"hosts/desk/result", "result of mine"}) {
			t.Fatalf("the others are given %v: %v", added, err)
		}
	}
	if found, err := kept.Left(t.Context()); err != nil || !slices.Equal(found.Links, left) {
		t.Fatalf("a build left %v, not %v: %v", found, left, err)
	}
}

// TestLeavesOutWhatIsLargeAndNew is a folder that holds too much: what stays here is the largest
// that
// the others do not have, and no more than it takes.
func TestLeavesOutWhatIsLargeAndNew(t *testing.T) {
	t.Parallel()

	device, kept := begin(t)
	sign(t, kept, "one")
	for file, size := range map[string]int64{
		"a film": 100, "a longer film": 150, "copied": 1 << 20, host: 100, "notes": 10,
	} {
		grows(t, device, file, size)
	}
	for size, want := range map[int64][]string{
		100: {"a longer film"}, 240: {"a longer film", "a film"},
	} {
		grows(t, device, host, size)
		left, err := kept.Left(t.Context())
		if err != nil || !slices.Equal(left.Large, want) {
			t.Fatalf(
				"beside %d MiB of the others it leaves out %+v, not %v: %v",
				size,
				left,
				want,
				err,
			)
		}
	}
}

// TestSaysWhatMakesAFolderTooLarge is one that the others have and that grew, beside a larger one
// that
// did not, and then a hundred new ones.
func TestSaysWhatMakesAFolderTooLarge(t *testing.T) {
	t.Parallel()

	device, kept := begin(t)
	grows(t, device, person, 150)
	sign(t, kept, "one")
	refuses := func(why string) {
		t.Helper()

		_, err := kept.Left(t.Context())
		if !errors.Is(err, history.ErrMany) || !strings.HasSuffix(err.Error(), why) {
			t.Fatalf("it says %v, not %q", err, why)
		}
	}
	grows(t, device, host, 110)
	refuses(": " + host + " grew here")
	grows(t, device, host, 1)
	for at := range 101 {
		grows(t, device, "photos/"+strconv.Itoa(at), 110)
	}
	refuses(", the largest in photos")
}

// TestCountsWhatTheHistoryHolds is a file that nothing makes smaller, given in two versions and
// then
// deleted: both count, and each change adds what it brought.
func TestCountsWhatTheHistoryHolds(t *testing.T) {
	t.Parallel()

	device, kept := begin(t)
	before := 0
	for version, isNew := range []bool{true, true, false} {
		device.Delete("noise")
		if isNew {
			device.Write("noise", noise(t))
		}
		change := sign(t, kept, "version "+strconv.Itoa(version))
		_, err := kept.IsPast(t.Context())
		content, readErr := os.ReadFile(filepath.Join(device.State, "history", "past.json"))
		var known struct {
			Change string `json:"change"`
			Kept   int    `json:"since"`
		}
		failed := errors.Join(err, readErr, json.Unmarshal(content, &known))
		if failed != nil || known.Change != change {
			t.Fatalf("after %s it knows %s: %v", change, content, failed)
		}
		count := known.Kept
		if grew := count - before; grew < 1 || isNew != (grew > 2<<20) {
			t.Errorf("version %d adds %d bytes", version, grew)
		}
		before = count
	}
}

// TestCountsAgainWhatItDoesNotKnow is what was known of a change that is not here, of one that the
// history no longer goes on from, or of none that reads: all of it is counted.
func TestCountsAgainWhatItDoesNotKnow(t *testing.T) {
	t.Parallel()

	device, kept := begin(t)
	device.Write("noise", noise(t))
	change := sign(t, kept, "one")
	other := device.Git("commit-tree", "-m", "another", change+"^{tree}")
	place := filepath.Join(device.State, "history")
	for _, known := range []string{
		`{"change":"` + strings.Repeat("a", 64) + `","since":1}`,
		`{"change":"` + other + `","since":1}`, "", "{}", "torn {",
	} {
		trial.Fill(t, place, map[string]string{"past.json": known})
		if _, err := kept.IsPast(t.Context()); err != nil {
			t.Errorf("after %q: %v", known, err)
		}
		content, err := os.ReadFile(filepath.Join(place, "past.json"))
		var now struct {
			Change string `json:"change"`
			Kept   int    `json:"since"`
		}
		if failed := errors.Join(err, json.Unmarshal(content, &now)); failed != nil ||
			now.Change != change || now.Kept < 2<<20 {
			t.Errorf("after %q it knows %s: %v", known, content, failed)
		}
	}
	trial.Fill(t, place, map[string]string{
		"past.json": `{"change":"` + change + `","packed":1,"with":{"a":1}}`,
	})
	device.Write("notes", "more\n")
	sign(t, kept, "two")
	_, err := kept.IsPast(t.Context())
	content, readErr := os.ReadFile(filepath.Join(place, "past.json"))
	if failed := errors.Join(err, readErr); failed != nil ||
		!strings.Contains(string(content), `"with":null`) {
		t.Errorf("after one more it knows %s: %v", content, failed)
	}
}

// TestWhatWaitsIsWeighedOnce is two commits by hand of one large file that the others have, near
// the
// limit: what the pack holds with each set of their objects is kept, until there are many.
func TestWhatWaitsIsWeighedOnce(t *testing.T) {
	t.Parallel()

	device, kept := begin(t)
	device.Write("log", noise(t))
	change := sign(t, kept, "one")
	with := make([]string, 0, 30)
	for at := range cap(with) {
		with = append(with, strconv.Quote(strconv.Itoa(at))+":1")
	}
	trial.Fill(t, filepath.Join(device.State, "history"), map[string]string{
		"past.json": `{"change":"` + change + `","packed":266338304,"with":{` +
			strings.Join(with, ",") + `}}`,
	})
	for _, subject := range []string{"two", "three"} {
		device.Write("log", noise(t))
		device.Git("add", "--force", "log")
		device.Git("commit", "--quiet", "--message", subject)
	}
	_, leftErr := kept.Left(t.Context())
	_, why, err := kept.Heavy(t.Context(), tips(t, kept))
	content, readErr := os.ReadFile(filepath.Join(device.State, "history", "past.json"))
	var known struct {
		With map[string]int `json:"with"`
	}
	failed := errors.Join(leftErr, why, err, readErr, json.Unmarshal(content, &known))
	if failed != nil || len(known.With) != 3 {
		t.Fatalf("it knows %s: %v", content, failed)
	}
	for objects, size := range known.With {
		if most := (len(strings.Fields(objects)) + 1) * 2 << 20; size < most || size > most+10_000 {
			t.Errorf("with %s the pack holds %d bytes", objects, size)
		}
	}
}

// TestAFolderWithNoHistoryYetTakesNoMoreThanACopy is the first look at one with a file that a state
// may
// hold and a copy may not: it stays.
func TestAFolderWithNoHistoryYetTakesNoMoreThanACopy(t *testing.T) {
	t.Parallel()

	device, kept := begin(t)
	device.Write("film", "")
	if err := os.Truncate(filepath.Join(device.Folder, "film"), 256<<20-1000); err != nil {
		t.Fatal(err)
	}
	left, err := kept.Left(t.Context())
	if err != nil || !slices.Equal(left.Large, []string{"film"}) {
		t.Errorf("there stays %+v: %v", left, err)
	}
}

// TestRefusesALinkBesideTheStore is one that no build of Nix leaves.
func TestRefusesALinkBesideTheStore(t *testing.T) {
	t.Parallel()

	device, kept := begin(t)
	for _, target := range []string{"/nix/store", "/nix/storeroom/a", "../nix/store/a"} {
		device.Link(target, "beside")
		_, err := kept.Here(t.Context())
		link, isLink := errors.AsType[*history.LinkError](err)
		if !isLink || link.File != "beside" || !errors.Is(err, history.ErrFile) {
			t.Fatalf("a link to %s: %v", target, err)
		}
		device.Delete("beside")
	}
}

// TestKeepsTheWordsOfTheOwner is what they wrote by hand, on a branch too.
func TestKeepsTheWordsOfTheOwner(t *testing.T) {
	t.Parallel()

	device, kept := begin(t)
	sign(t, kept, "one")
	device.Git("switch", "--quiet", "--create", "try")
	device.Write(person, "alice 2\n")
	device.Git("commit", "--quiet", "--all", "--date", "2020-02-03T04:05:06+01:00",
		"--message", "a second alice\n\nfor a reason")
	device.Git("switch", "--quiet", "folder")
	device.Write(host, "desk 2\n")
	device.Git("commit", "--quiet", "--all", "--message", "a second desk")
	device.Git("merge", "--quiet", "--message", "both", "try")
	device.Write(host, "desk 3\n")

	last := sign(t, kept, "the rest")
	log := strings.Split(device.Git("log", "--format=%an: %s", history.Shared), "\n")
	slices.Sort(log)
	want := []string{
		"desk: one",
		"desk: the rest",
		"owner: a second alice",
		"owner: a second desk",
		"owner: both",
	}
	if !slices.Equal(log, want) {
		t.Fatalf("the history says %v", log)
	}
	if parents := device.Git("rev-list", "--merges", "--count", last); parents != "1" {
		t.Fatalf("it has %s changes of two parents", parents)
	}
	told := device.Git("log", "--format=%aI %ae %b", "--grep=a second alice", last)
	if told != "2020-02-03T04:05:06+01:00 owner@example.org for a reason" {
		t.Fatalf("the owner's change says %q", told)
	}
	for change := range strings.FieldsSeq(device.Git("rev-list", last)) {
		if !device.Signed(change, device.Key) {
			t.Fatalf("%s is not signed", change)
		}
	}
	if own := device.Git("rev-parse", "folder"); own != last {
		t.Fatal("the branch of the owner did not follow")
	}
}

// TestAHistoryIsOnlyAddedTo is an owner who takes back a change that the others may have.
func TestAHistoryIsOnlyAddedTo(t *testing.T) {
	t.Parallel()

	device, kept := begin(t)
	sign(t, kept, "one")
	device.Write(host, "desk 2\n")
	given := sign(t, kept, "two")
	device.Git("reset", "--quiet", "--hard", "folder~1")
	if content := device.Read(host); content != "desk 1\n" {
		t.Fatalf("Git gave back %q", content)
	}

	last := sign(t, kept, "back")
	if parent := device.Git("rev-parse", last+"^"); parent != given {
		t.Fatalf("the change that was given is no longer in the history: %s", parent)
	}
	content, err := kept.Content(t.Context(), last, host)
	if err != nil || string(content) != "desk 1\n" {
		t.Fatalf("the others are given %q: %v", content, err)
	}
}

// TestAnAmendedChangeKeepsItsWords is git commit --amend on a change that was given.
func TestAnAmendedChangeKeepsItsWords(t *testing.T) {
	t.Parallel()

	device, kept := begin(t)
	sign(t, kept, "one")
	device.Write(host, "desk 2\n")
	given := sign(t, kept, "two")
	device.Write(host, "desk 3\n")
	device.Git("commit", "--quiet", "--all", "--amend", "--message", "why I did it")

	last := sign(t, kept, "three")
	log := device.Git("log", "--format=%s", history.Shared)
	if log != "why I did it\ntwo\none" {
		t.Fatalf("the history says\n%s", log)
	}
	if parent := device.Git("rev-parse", last+"^"); parent != given {
		t.Fatalf("the change that was given is no longer in the history: %s", parent)
	}
}

// TestMovesNothingUnderTheOwner is a commit by hand after the look began: it was not
// judged, so nothing is given.
func TestMovesNothingUnderTheOwner(t *testing.T) {
	t.Parallel()

	device, kept := begin(t)
	given := sign(t, kept, "one")
	device.Write(host, "desk 2\n")
	tree, before := here(t, kept), tips(t, kept)
	device.Git("commit", "--quiet", "--allow-empty", "--message", "meanwhile")
	if _, err := kept.Sign(t.Context(), before, tree, "two"); err == nil {
		t.Fatal("it was signed over the commit of the owner")
	}
	if now := tips(t, kept); now.Shared != given {
		t.Fatalf("the others are given %s", now.Shared)
	}
	if subject := device.Git("log", "-1", "--format=%s", "folder"); subject != "meanwhile" {
		t.Fatalf("the branch of the owner says %q", subject)
	}
	if staged := device.Git("diff", "--cached", "--name-only"); staged != "" {
		t.Fatalf("the next commit of the owner would take %s along", staged)
	}
}

// TestGivesNothingThatGitCannotTell is an index that another Git holds.
func TestGivesNothingThatGitCannotTell(t *testing.T) {
	t.Parallel()

	device, kept := begin(t)
	given := sign(t, kept, "one")
	device.Write(host, "desk 2\n")
	held := filepath.Join(device.State, "history", "index.lock")
	if err := os.WriteFile(held, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := kept.Sign(t.Context(), tips(t, kept), here(t, kept), "two"); err == nil {
		t.Fatal("it went on with the index held")
	}
	if now := tips(t, kept); now.Shared != given || now.Own != given {
		t.Fatalf("the history moved to %+v", now)
	}
}

// TestAStopLeavesNoLock is a look that is stopped while both names move.
func TestAStopLeavesNoLock(t *testing.T) {
	t.Parallel()

	device, kept := begin(t)
	sign(t, kept, "one")
	device.Write(host, "desk 2\n")
	tree, before := here(t, kept), tips(t, kept)
	mark := filepath.Join(t.TempDir(), "moves")
	slow := device.History(t, "desk", trial.Stand(t, "git", "../trial/testdata/stand",
		"case \"$*\" in *update-ref*) : >"+mark+"; sleep 0.3 ;; esac\nexec git \"$@\"\n"))
	stopped, stop := context.WithCancel(t.Context())
	go func() {
		for {
			if _, err := os.Stat(mark); err == nil {
				stop()

				return
			}
		}
	}()
	change, err := slow.Sign(stopped, before, tree, "two")
	if err != nil || stopped.Err() == nil {
		t.Fatalf("stopped (%v), it ends with %v", stopped.Err(), err)
	}
	if now := tips(t, kept); now.Shared != change || now.Own != change {
		t.Fatalf("the names are at %+v, not at %s", now, change)
	}
}

// TestGitObeysNobodyElse is each word and variable that each call gets.
func TestGitObeysNobodyElse(t *testing.T) {
	t.Parallel()

	device := trial.New(t)
	log := filepath.Join(t.TempDir(), "log")
	const story = "{ echo \"$*\"; pwd; env | LC_ALL=C sort | " +
		"grep -v '^PWD=\\|^SHLVL=\\|^_=\\|^OLDPWD='; } >"

	git := trial.Stand(t, "git", "../trial/testdata/stand", story+log+"\n")
	if _, err := device.History(t, "desk", git).On(t.Context()); err != nil {
		t.Fatal(err)
	}
	said, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	place := filepath.Join(device.State, "history")
	want := "-c core.autocrlf=false -c core.fsync=all -c core.hooksPath=/dev/null " +
		"-c gpg.format=ssh -c gpg.ssh.program=ssh-keygen -c maintenance.auto=false " +
		"-c pack.threads=1 -c pack.windowMemory=1g -c user.email=desk -c user.name=desk " +
		"-c user.signingKey=key::" + device.Key + " branch --show-current\n" +
		device.Folder + "\n" +
		"GIT_ATTR_NOSYSTEM=1\nGIT_CONFIG_GLOBAL=/dev/null\nGIT_CONFIG_SYSTEM=/dev/null\n" +
		"GIT_DIR=" + place + "\nGIT_WORK_TREE=" + device.Folder + "\nHOME=/var/empty\nLC_ALL=C\n" +
		"PATH=" + os.Getenv(
		"PATH",
	) + "\nSSH_AUTH_SOCK=" + device.Agent + "\n"
	if string(said) != want {
		t.Fatalf("Git gets\n%s\nnot\n%s", said, want)
	}
}

// TestChangesNoFileOnItsWay is what a .gitattributes of the folder would do to a file.
func TestChangesNoFileOnItsWay(t *testing.T) {
	t.Parallel()

	device, kept := begin(t)
	device.Write(
		".gitattributes",
		"* text=auto eol=lf ident filter=x working-tree-encoding=UTF-16\n",
	)
	const content, file = "one\r\ntwo $Id$\r\n", "dos"
	device.Write(file, content)
	change := sign(t, kept, "one")
	copied := t.TempDir()
	if err := kept.Export(t.Context(), change, copied); err != nil {
		t.Fatal(err)
	}
	have, err := os.ReadFile(filepath.Join(copied, file))
	if err != nil || string(have) != content {
		t.Fatalf("the copy holds %q: %v", have, err)
	}
	have, err = kept.Content(t.Context(), change, file)
	if err != nil || string(have) != content {
		t.Fatalf("the history holds %q: %v", have, err)
	}
}

// TestASearchThatFailsIsNoAnswer is a key that nobody looked for.
func TestASearchThatFailsIsNoAnswer(t *testing.T) {
	t.Parallel()

	device, kept := begin(t)
	sign(t, kept, "one")
	device.Write(host, "a key\n")
	device.Git("commit", "--quiet", "--all", "--message", "by hand")
	found, err := kept.Holds(t.Context(), tips(t, kept), "^a (key|lock)")
	if err != nil || !slices.Equal(found, []string{host}) {
		t.Fatalf("it finds %v: %v", found, err)
	}
	if _, err = kept.Holds(t.Context(), tips(t, kept), "("); err == nil {
		t.Fatal("a search that fails finds nothing, and says nothing")
	}
}

// TestANameThatDoesNotReadIsNotMissing is a disk that cut a file short, took its rights away, or
// lost it.
// Git lists such a name as if it were not there, and who asks would begin again over it: whom
// this device trusts, what it keeps aside for its owner, what the others gave.
func TestANameThatDoesNotReadIsNotMissing(t *testing.T) {
	t.Parallel()

	device, kept := begin(t)
	change := sign(t, kept, "one")
	_, err := kept.First(t.Context(), change)
	err = errors.Join(err, failure(
		kept.Keep(t.Context(), history.Aside, host, []byte("of the owner\n")),
	))
	if err != nil {
		t.Fatal(err)
	}
	device.Git("update-ref", history.Met+"bed", change)

	asksTips := func(ctx context.Context) error { return failure(kept.Tips(ctx)) }
	for name, asks := range map[string]func(ctx context.Context) error{
		"refs/heads/folder": asksTips,
		history.Aside: func(ctx context.Context) error {
			return failure(kept.Keep(ctx, history.Aside, person, []byte("of the owner too\n")))
		},
		history.Beginning: func(ctx context.Context) error {
			return failure(kept.First(ctx, change))
		},
		history.Met + "bed": func(ctx context.Context) error {
			return failure(kept.Given(ctx, history.Met+"bed"))
		},
		history.Shared: asksTips,
	} {
		file := filepath.Join(device.State, "history", name)
		for told, harms := range map[string]func() error{
			"Invalid argument":  func() error { return os.Truncate(file, 0) },
			"Permission denied": func() error { return os.Chmod(file, 0) },
			"the disk lost it":  func() error { return os.Remove(file) },
			"or it moves now": func() error {
				return os.WriteFile(file, []byte(strings.Repeat("0", len(change))+"\n"), 0o600)
			},
		} {
			asksHarmed(t, file, told, asks, harms)
		}
	}
}

// TestANameCutAsItBeganIsMissing is a power cut between the log of a new name and the name, which
// Git writes in that order: it leaves the log and the lock. The first change that is given, and
// the note of each arrival, are such names. Beside them one that does not read, and one that the
// disk lost, whose log tells of more than one change: that one stays lost.
func TestANameCutAsItBeganIsMissing(t *testing.T) {
	t.Parallel()

	device, kept := begin(t)
	change := sign(t, kept, "one")
	device.Git("update-ref", history.Met+"bed", change)
	device.Git("update-ref", "-d", history.Shared)
	began := strings.Repeat("0", len(change)) + " " + change + " desk <desk> 1798800000 +0100\n"
	place := filepath.Join(device.State, "history")
	err := errors.Join(
		cutsAt(place, history.Shared, began), cutsAt(place, arriving, began),
		cutsAt(place, "refs/heads/folder", ""), cutsAt(place, history.Aside, began+began),
		cutsAt(place, history.Met+"bed", ""),
		os.Truncate(filepath.Join(place, history.Met+"bed"), 0),
	)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = kept.Tips(t.Context()); err == nil {
		t.Fatal("before the locks go, the name that began is taken for none")
	}
	if err = kept.Unlock(t.Context()); err != nil {
		t.Fatal(err)
	}
	if now := tips(t, kept); now.Shared != "" {
		t.Fatalf("the name that began holds %q", now.Shared)
	}
	comes, err := kept.Arriving(t.Context())
	if comes != nil || err != nil {
		t.Fatalf("an arrival that began is %v: %v", comes, err)
	}
	if _, _, err = kept.Kept(t.Context()); err == nil {
		t.Fatal("what was kept aside, and is lost, is taken for none")
	}
	device.Git("reflog", "exists", "refs/heads/folder")
}

// TestANameWithNoRoomToBeginIsMissing is a disk that was full as an arrival began: Git takes its
// lock away, and leaves the log that it could not write.
func TestANameWithNoRoomToBeginIsMissing(t *testing.T) {
	t.Parallel()

	device, kept := begin(t)
	sign(t, kept, "one")
	log := filepath.Join(device.State, "history", "logs", arriving)
	if err := os.WriteFile(log, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if comes, err := kept.Arriving(t.Context()); comes != nil || err != nil {
		t.Fatalf("an arrival that had no room is %v: %v", comes, err)
	}
	if err := os.WriteFile(log, []byte("a change\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := kept.Arriving(t.Context()); err == nil {
		t.Fatal("an arrival that the disk lost is taken for none")
	}
}

// TestTheLocksGoAfterTheLogs is a second cut, or an error, while the locks go: what is left of
// them must still say which name began.
func TestTheLocksGoAfterTheLogs(t *testing.T) {
	t.Parallel()

	device, kept := begin(t)
	change := sign(t, kept, "one")
	stuck := filepath.Join(device.State, "stuck")
	err := errors.Join(
		os.Mkdir(stuck, 0o700), os.WriteFile(filepath.Join(stuck, "a.lock"), nil, 0o600),
		os.Chmod(stuck, 0o500),
		cutsAt(filepath.Join(device.State, "history"), arriving, change+"\n"),
	)
	if err != nil {
		t.Fatal(err)
	}
	if kept.Unlock(t.Context()) == nil {
		t.Fatal("a lock that stays is no error")
	}
	if err = os.Chmod(stuck, 0o700); err != nil {
		t.Fatal(err)
	}
	if comes, failed := kept.Arriving(t.Context()); comes != nil || failed != nil {
		t.Fatalf("after a cut in the middle an arrival is %v: %v", comes, failed)
	}
}

// TestTheLocksGoWhileTheOwnerTypes is a commit by hand in the first minute of a machine: behind it
// Git packs the objects, and takes away the folders that held them, while the locks are looked for.
func TestTheLocksGoWhileTheOwnerTypes(t *testing.T) {
	t.Parallel()

	const rounds, folders = 300, 64

	device, kept := begin(t)
	sign(t, kept, "one")
	objects := filepath.Join(device.State, "history", "objects")
	ended, packed := make(chan struct{}), make(chan error, 1)
	go func() {
		var err error

		for number := 0; err == nil; number = (number + 1) % folders {
			folder := filepath.Join(objects, "gone"+strconv.Itoa(number))
			select {
			case <-ended:
				packed <- nil

				return
			default:
				err = errors.Join(os.Mkdir(folder, 0o700), os.Remove(folder))
			}
		}
		packed <- err
	}()
	for range rounds {
		if err := kept.Unlock(t.Context()); err != nil {
			t.Errorf("the locks stay: %v", err)

			break
		}
	}
	close(ended)
	if err := <-packed; err != nil {
		t.Fatal(err)
	}
}

// TestASearchOfAFileThatIsGoneIsNoAnswer is an object that the disk lost: what nobody can read
// may be a private key.
func TestASearchOfAFileThatIsGoneIsNoAnswer(t *testing.T) {
	t.Parallel()

	device, kept := begin(t)
	sign(t, kept, "one")
	device.Write(host, "a key\n")
	device.Git("commit", "--quiet", "--all", "--message", "by hand")
	object := device.Git("rev-parse", "HEAD:"+host)
	err := os.Remove(filepath.Join(device.State, "history", "objects", object[:2], object[2:]))
	if err != nil {
		t.Fatal(err)
	}
	if found, failed := kept.Holds(t.Context(), tips(t, kept), "^a key"); failed == nil {
		t.Fatalf("a file that is gone is no key: it finds %v", found)
	}
}

// TestGitTellsTheOwnerTheTruth is what git status and git restore read after a change.
func TestGitTellsTheOwnerTheTruth(t *testing.T) {
	t.Parallel()

	device, kept := begin(t)
	first := sign(t, kept, "one")
	device.Write(host, "desk 2\n")
	sign(t, kept, "two")
	if status := device.Git("status", "--porcelain"); status != "" {
		t.Fatalf("something is left: %s", status)
	}
	device.Write(host, "a mistake\n")
	device.Git("restore", host)
	if content := device.Read(host); content != "desk 2\n" {
		t.Fatalf("git restore gave %q", content)
	}
	device.Git("restore", "--source="+first, ".")
	if content := device.Read(host); content != "desk 1\n" {
		t.Fatalf("git restore from the first change gave %q", content)
	}
}

// TestGoesOnAfterAPowerCut is what Git leaves when it ends in the middle.
func TestGoesOnAfterAPowerCut(t *testing.T) {
	t.Parallel()

	device, kept := begin(t)
	sign(t, kept, "one")
	left := []string{"history/index.lock", "history/refs/heads/folder.lock", "index-123/index"}
	for _, file := range left {
		file = filepath.Join(device.State, file)
		err := errors.Join(os.MkdirAll(filepath.Dir(file), 0o700), os.WriteFile(file, nil, 0o600))
		if err != nil {
			t.Fatal(err)
		}
	}
	device.Write(host, "desk 2\n")
	if _, err := kept.Sign(t.Context(), tips(t, kept), here(t, kept), "two"); err == nil {
		t.Fatal("the locks of Git hold nothing: this test proves nothing")
	}
	if err := kept.Unlock(t.Context()); err != nil {
		t.Fatal(err)
	}
	sign(t, kept, "two")
	drafts, err := filepath.Glob(filepath.Join(device.State, "index-*"))
	if err != nil || len(drafts) > 0 {
		t.Fatalf("drafts are left: %v %v", drafts, err)
	}
}

// TestTheIndexFollowsAfterAPowerCut is one between the change and the index of the owner.
func TestTheIndexFollowsAfterAPowerCut(t *testing.T) {
	t.Parallel()

	device, kept := begin(t)
	first := sign(t, kept, "one")
	device.Write(host, "desk 2\n")
	sign(t, kept, "two")
	device.Git("read-tree", first)
	for held, staged := range map[bool]string{false: host, true: ""} {
		if held {
			lock := filepath.Join(device.State, "history", "index.lock")
			if err := os.WriteFile(lock, nil, 0o600); err != nil {
				t.Fatal(err)
			}
		}
		if err := kept.Unlock(t.Context()); err != nil {
			t.Fatal(err)
		}
		if now := device.Git("diff", "--cached", "--name-only"); now != staged {
			t.Fatalf("held %v: the index differs in %q", held, now)
		}
		device.Git("read-tree", first)
	}
}

// TestGivesAStateAgain is a copy of a state, and one file of it.
func TestGivesAStateAgain(t *testing.T) {
	t.Parallel()

	device, kept := begin(t)
	first := sign(t, kept, "one")
	device.Write(host, "desk 2\n")
	device.Delete(person)
	second := sign(t, kept, "two")

	copied := t.TempDir()
	if err := kept.Export(t.Context(), first, copied); err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(filepath.Join(copied, person))
	if err != nil || string(content) != "alice 1\n" {
		t.Fatalf("the copy holds %q: %v", content, err)
	}
	content, err = kept.Content(t.Context(), second, person)
	if err != nil || len(content) > 0 {
		t.Fatalf("a file that is not there holds %q: %v", content, err)
	}
	changed, err := kept.Changed(t.Context(), first, second)
	if want := []string{host, person}; err != nil || !slices.Equal(changed, want) {
		t.Fatalf("%v changed, not %v: %v", changed, want, err)
	}
}

// TestTheStateBeforeADay is the last that this machine shared before it, and none after an entry by
// which its clock went back.
func TestTheStateBeforeADay(t *testing.T) {
	t.Parallel()

	device, kept := begin(t)
	changes := make([]string, 0, 4)
	for _, word := range []string{"one", "two", "three", "four"} {
		device.Write(person, word+"\n")
		device.Git("add", "--force", "--all")
		device.Git(
			"-c",
			"user.name=a",
			"-c",
			"user.email=a",
			"commit",
			"--quiet",
			"--message",
			word,
		)
		device.Git("update-ref", history.Shared, "HEAD")
		changes = append(changes, device.Git("rev-parse", "HEAD"))
	}
	log := filepath.Join(device.State, "history", "logs", history.Shared)
	content, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	for _, story := range []struct {
		stamps, before string
		isWrong        bool
	}{
		{stamps: "1000 1500 4000 5000", before: changes[1]},
		{stamps: "1000 1000 1999 2000", before: changes[2]},
		{stamps: "2000 2000 3000 4000"},
		{stamps: "1000 3000 0500 4000", before: changes[0]},
		{stamps: "1000 0500 1100 4000", before: changes[0], isWrong: true},
		{stamps: "9000 1000 1500 5000"},
	} {
		lines := slices.Collect(strings.Lines(string(content)))
		for number, stamp := range strings.Fields(story.stamps) {
			lines[number] = regexp.MustCompile(`> \d+ `).
				ReplaceAllString(lines[number], "> "+stamp+" ")
		}
		trial.Fill(
			t,
			filepath.Dir(log),
			map[string]string{filepath.Base(log): strings.Join(lines, "")},
		)
		found, isWrong, atErr := kept.At(t.Context(), time.Unix(2000, 0))
		if atErr != nil || found != story.before || isWrong != story.isWrong {
			t.Errorf("by %s it is %q, %v: %v", story.stamps, found, isWrong, atErr)
		}
	}
}

// TestWhatNothingNamesFillsNoHistory is a file that grew while the looks went by: each state of it
// is as an object of Git that no name holds, and together they are more than the history takes. An
// hour later they go, and what a name, a log or the index of the owner holds stays.
func TestWhatNothingNamesFillsNoHistory(t *testing.T) {
	t.Parallel()

	device, kept := begin(t)
	first := sign(t, kept, "one")
	device.Write(person, "alice 2\n")
	device.Git("add", "--force", person)
	chosen := device.Git("rev-parse", ":"+person)
	device.Write("film", "half of it\n")
	here(t, kept)
	passing := device.Git("hash-object", "film")
	device.Delete("film")
	swells(t, device, passing)
	if err := kept.Full(t.Context()); !errors.Is(err, history.ErrFull) {
		t.Fatalf("what is younger than an hour goes, or the history has room: %v", err)
	}
	device.Rests()
	if err := kept.Full(t.Context()); err != nil {
		t.Fatalf("an hour later: %v", err)
	}
	for object, stays := range map[string]bool{first: true, chosen: true, passing: false} {
		if has, err := kept.Has(t.Context(), object); err != nil || has != stays {
			t.Errorf("%s is there: %v, %v", object, has, err)
		}
	}
}

// TestNothingGoesWhileTheOwnerIsAtWork is the lock that Git holds while they write the words of a
// commit, and a merge that they did not end: what they chose is in no index that Git would spare.
func TestNothingGoesWhileTheOwnerIsAtWork(t *testing.T) {
	t.Parallel()

	device, kept := begin(t)
	sign(t, kept, "one")
	device.Write("film", "half of it\n")
	here(t, kept)
	swells(t, device, device.Git("hash-object", "film"))
	device.Rests()
	for _, holds := range []string{
		"index.lock", "next-index-7.lock", "MERGE_HEAD", "MERGE_AUTOSTASH",
		"rebase-apply/autostash",
		"worktrees/other/index.lock", "worktrees/other/MERGE_HEAD",
	} {
		place := filepath.Join(device.State, "history")
		trial.Fill(t, place, map[string]string{holds: ""})
		first, _, _ := strings.Cut(holds, "/")
		err := errors.Join(kept.Full(t.Context()), os.RemoveAll(filepath.Join(place, first)))
		if !errors.Is(err, history.ErrFull) {
			t.Errorf("with %s: %v", holds, err)
		}
	}
}

// TestWhatGitPackedGoesToo is a history with so many objects that a commit by hand has Git pack
// them, and what nothing names apart: hours later that pack goes as well, and a name keeps its own.
func TestWhatGitPackedGoesToo(t *testing.T) {
	t.Parallel()

	device, kept := begin(t)
	first := sign(t, kept, "one")
	passing := packs(t, device)
	device.Write("film", "half of it\n")
	here(t, kept)
	swells(t, device, device.Git("hash-object", "film"))
	device.Rests()
	if err := kept.Full(t.Context()); err != nil {
		t.Fatalf("hours later: %v", err)
	}
	for object, stays := range map[string]bool{first: true, passing: false} {
		if has, err := kept.Has(t.Context(), object); err != nil || has != stays {
			t.Errorf("%s is there: %v, %v", object, has, err)
		}
	}
	if left := apart(t, device); len(left) != 0 {
		t.Errorf("the pack stays: %v", left)
	}
}

// TestAHistoryThatCannotBeClearedIsFull is one with a name of another device that does not read: it
// says both, and what it made again before goes, as a stop amid the work may leave a half of it.
func TestAHistoryThatCannotBeClearedIsFull(t *testing.T) {
	t.Parallel()

	device, kept := begin(t)
	sign(t, kept, "one")
	device.Write("film", "half of it\n")
	here(t, kept)
	swells(t, device, device.Git("hash-object", "film"))
	device.Rests()
	place := filepath.Join(device.State, "history")
	trial.Fill(t, place, map[string]string{"refs/devices/lap": "", "remade": "a b\n"})
	err := kept.Full(t.Context())
	if !errors.Is(err, history.ErrFull) || !strings.Contains(err.Error(), "what nothing names") {
		t.Errorf("it says %v", err)
	}
	if _, left := os.Lstat(filepath.Join(place, "remade")); !errors.Is(left, fs.ErrNotExist) {
		t.Errorf("what was made again stays: %v", left)
	}
}

// asksHarmed asks once the file of a name is harmed, which must fail, and again once it is mended.
func asksHarmed(
	t *testing.T, file, told string, asks func(ctx context.Context) error, harms func() error,
) {
	t.Helper()

	held, err := os.ReadFile(file)
	if err = errors.Join(err, harms()); err != nil {
		t.Fatal(err)
	}
	if err = asks(t.Context()); err == nil || !strings.Contains(err.Error(), told) {
		t.Errorf("%s does not read, and the answer is not %q: %v", file, told, err)
	}
	if err = os.Chmod(file, 0o600); errors.Is(err, fs.ErrNotExist) {
		err = nil
	}
	if err = errors.Join(err, os.WriteFile(file, held, 0o600)); err != nil {
		t.Fatal(err)
	}
	if err = asks(t.Context()); err != nil {
		t.Errorf("%s reads again, and the answer is %v", file, err)
	}
}

// cutsAt is what a power cut leaves of a name: its lock, and its log when there was none.
func cutsAt(place, name, told string) error {
	err := os.WriteFile(filepath.Join(place, name+".lock"), nil, 0o600)
	if told == "" {
		return err
	}

	return errors.Join(err, os.WriteFile(filepath.Join(place, "logs", name), []byte(told), 0o600))
}

// apart is each pack of what nothing names.
func apart(t *testing.T, device *trial.Device) []string {
	t.Helper()

	packs, err := filepath.Glob(
		filepath.Join(device.State, "history", "objects", "pack", "*.mtimes"),
	)
	if err != nil {
		t.Fatal(err)
	}

	return packs
}

func begin(t *testing.T) (*trial.Device, *history.History) {
	t.Helper()

	device := trial.New(t)
	device.Write(".gitignore", "*\n")
	device.Write(host, "desk 1\n")
	device.Write(person, "alice 1\n")

	kept := device.History(t, "desk", "git")

	return device, kept
}

func failure[Any any](_ Any, err error) error { return err }

// swells makes an object of the history as large as the history may be.
func swells(t *testing.T, device *trial.Device, object string) {
	t.Helper()

	file := filepath.Join(device.State, "history", "objects", object[:2], object[2:])
	if err := errors.Join(os.Chmod(file, 0o600), os.Truncate(file, 1<<30)); err != nil {
		t.Fatal(err)
	}
}

func here(t *testing.T, kept *history.History) string {
	t.Helper()

	tree, err := kept.Here(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	return tree
}

// noise is 2 MiB that nothing makes smaller.
func noise(t *testing.T) string {
	t.Helper()

	made := make([]byte, 2<<20)
	if _, err := rand.Read(made); err != nil {
		t.Fatal(err)
	}

	return string(made)
}

func open(t *testing.T, device *trial.Device) (*history.History, error) {
	t.Helper()

	return history.Open(t.Context(), device.Settings("desk", "git"))
}

// packs has Git pack some thousands of objects that nothing names, and is one of them.
func packs(t *testing.T, device *trial.Device) string {
	t.Helper()

	const many = 12_000

	folder, states := t.TempDir(), make(map[string]string, many)
	words := append(make([]string, 0, 2+many), "hash-object", "-w")
	for number := range many {
		name := strconv.Itoa(number)
		states[name] = name + " of a file that grew\n"
		words = append(words, filepath.Join(folder, name))
	}
	trial.Fill(t, folder, states)
	passing := strings.Fields(device.Git(words...))[0]
	device.Git("commit", "--quiet", "--allow-empty", "--message", "by hand")
	if len(apart(t, device)) != 1 {
		t.Fatal("Git packs nothing apart: the test tries nothing")
	}

	return passing
}

func sign(t *testing.T, kept *history.History, subject string) string {
	t.Helper()

	change, err := kept.Sign(t.Context(), tips(t, kept), here(t, kept), subject)
	if err != nil {
		t.Fatal(err)
	}

	return change
}

func tips(t *testing.T, kept *history.History) *history.Tips {
	t.Helper()

	now, err := kept.Tips(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	return now
}

// grows makes a file of so many MiB, of which the disk keeps none.
func grows(t *testing.T, device *trial.Device, file string, size int64) {
	t.Helper()

	device.Write(file, "")
	if err := os.Truncate(filepath.Join(device.Folder, file), size<<20); err != nil {
		t.Fatal(err)
	}
}
