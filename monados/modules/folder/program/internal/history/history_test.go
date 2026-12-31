// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,gosec,maintidx,wrapcheck // Names and fixtures are the specification.
package history_test

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/history"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/trial"
)

const (
	host   = "hosts/desk/host.nix"
	person = "people/alice/person.nix"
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

// TestRefusesWhatIsNoPlainFile is a link and a clone, which another device could not have.
func TestRefusesWhatIsNoPlainFile(t *testing.T) {
	t.Parallel()

	device, kept := begin(t)
	link := filepath.Join(device.Folder, filepath.Dir(host), "facter.json")
	if err := os.Symlink("/etc/passwd", link); err != nil {
		t.Fatal(err)
	}
	_, err := kept.Here(t.Context())
	if !errors.Is(err, history.ErrFile) || !strings.Contains(err.Error(), "facter.json") {
		t.Fatalf("a link: %v", err)
	}
	device.Delete("hosts/desk/facter.json")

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

// TestKeepsTheWordsOfTheOwner is what they wrote by hand, on a branch too.
func TestKeepsTheWordsOfTheOwner(t *testing.T) {
	t.Parallel()

	device, kept := begin(t)
	sign(t, kept, "one")
	device.Git("switch", "--quiet", "--create", "try")
	device.Write(person, "alice 2\n")
	device.Git("commit", "--quiet", "--all", "--message", "a second alice\n\nfor a reason")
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
	body := device.Git("log", "--format=%b", "--grep=a second alice", last)
	if body != "for a reason" {
		t.Fatalf("the reason is %q", body)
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

// TestMovesNothingUnderTheOwner is a commit by hand while a change is being signed.
func TestMovesNothingUnderTheOwner(t *testing.T) {
	t.Parallel()

	device, kept := begin(t)
	given := sign(t, kept, "one")
	device.Write(host, "desk 2\n")
	tree := here(t, kept)

	late := filepath.Join(device.State, "git")
	script := "#!/bin/sh\ncase \"$*\" in *commit-tree*)\n" +
		"git -c user.name=owner -c user.email=owner commit --quiet --allow-empty " +
		"-m meanwhile ;;\n" +
		"esac\nexec git \"$@\"\n"
	if err := os.WriteFile(late, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	slow := device.History(t, "desk", late)
	if _, err := slow.Sign(t.Context(), tree, "two"); err == nil {
		t.Fatal("it was signed over the commit of the owner")
	}
	if last, err := kept.Last(t.Context()); err != nil || last != given {
		t.Fatalf("the others are given %s: %v", last, err)
	}
	if subject := device.Git("log", "-1", "--format=%s", "folder"); subject != "meanwhile" {
		t.Fatalf("the branch of the owner says %q", subject)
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
	if _, err := kept.Sign(t.Context(), here(t, kept), "two"); err == nil {
		t.Fatal("the locks of Git hold nothing: this test proves nothing")
	}
	if err := kept.Unlock(); err != nil {
		t.Fatal(err)
	}
	sign(t, kept, "two")
	drafts, err := filepath.Glob(filepath.Join(device.State, "index-*"))
	if err != nil || len(drafts) > 0 {
		t.Fatalf("drafts are left: %v %v", drafts, err)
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

func begin(t *testing.T) (*trial.Device, *history.History) {
	t.Helper()

	device := trial.New(t)
	device.Write(".gitignore", "*\n")
	device.Write(host, "desk 1\n")
	device.Write(person, "alice 1\n")

	kept := device.History(t, "desk", "git")

	return device, kept
}

func here(t *testing.T, kept *history.History) string {
	t.Helper()

	tree, err := kept.Here(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	return tree
}

func open(t *testing.T, device *trial.Device) (*history.History, error) {
	t.Helper()

	return history.Open(t.Context(), device.Settings("desk", "git"))
}

func sign(t *testing.T, kept *history.History, subject string) string {
	t.Helper()

	change, err := kept.Sign(t.Context(), here(t, kept), subject)
	if err != nil {
		t.Fatal(err)
	}

	return change
}
