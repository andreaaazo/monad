// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:cyclop,gocognit,goconst,gosec,maintidx,wrapcheck // Fixtures are the specification.
package look_test

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/device"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/judge"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/look"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/notice"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/trial"
)

const (
	bed   = "hosts/bed/host.nix"
	desk  = "hosts/desk/host.nix"
	guest = "devices/guest.json"
	lock  = "flake.lock"
	held  = "A commit by hand holds a private key, so nothing leaves the folder: " + bed +
		". To take your commits back and keep your files, type in it: "
	meets   = "ZGVzayBkZXNrIGRlc2sgZGVzayBkZXNrIGRlc2sgZGU="
	mean    = "git commit --all --message '<why>'"
	name    = "desk"
	own     = "devices/desk.json"
	person  = "people/alice/person.nix"
	started = "alice 1\n"
	changed = "alice 2\n"
)

// TestAChangeForThisMachineLeavesOnceItKeepsIt is nh os switch, or its absence.
func TestAChangeForThisMachineLeavesOnceItKeepsIt(t *testing.T) {
	t.Parallel()

	story := begin(t)
	story.device.Write(person, changed)
	story.look()
	story.expect(notice.Waits,
		"The change of "+person+" waits here until this machine keeps it. Type: nh os switch",
		person)
	story.expect(notice.Waits,
		"The change of "+person+" waits here until this machine keeps it. Type: nh os switch",
		person)
	story.gives(person, started)

	story.stand.switches()
	story.quiet()
	story.gives(person, changed)
	if subject := story.device.Git("log", "-1", "--format=%an: %s"); subject != "desk: "+person {
		t.Fatalf("the subject is %q", subject)
	}
}

// TestAChangeForAnotherMachineLeavesAfterTwoLooks is one that this machine never waits for.
func TestAChangeForAnotherMachineLeavesAfterTwoLooks(t *testing.T) {
	t.Parallel()

	story := begin(t)
	story.device.Write(bed, "bed 2\n")
	story.quiet()
	story.gives(bed, "bed 1\n")
	story.device.Write(bed, "bed 1\n")
	story.quiet()
	story.device.Write(bed, "bed 2\n")
	story.quiet()
	story.gives(bed, "bed 1\n")
	story.device.Write(bed, "bed 3\n")
	story.quiet()
	story.gives(bed, "bed 1\n")
	story.quiet()
	story.gives(bed, "bed 3\n")
}

// TestAChangeByHandWaitsToo is a commit of the owner before nh os switch.
func TestAChangeByHandWaitsToo(t *testing.T) {
	t.Parallel()

	story := begin(t)
	story.device.Write(person, changed)
	story.device.Git("commit", "--quiet", "--all", "--message", "a reason")
	story.look()
	story.expect(notice.Waits,
		"The change of "+person+" waits here until this machine keeps it. Type: nh os switch",
		person)
	story.gives(person, started)
	story.stand.switches()
	story.quiet()
	story.gives(person, changed)
	if subject := story.device.Git("log", "-1", "--format=%an: %s"); subject != "owner: a reason" {
		t.Fatalf("the subject is %q", subject)
	}
}

// TestOnlyItsOwnerLocksAnInput is a change whose inputs are not those of its lock: by hand here,
// where a switch locks them, and of another device, where nothing typed here does.
func TestOnlyItsOwnerLocksAnInput(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed")
	desk, bed := homes[0], homes[1]
	desk.Write(lock, "UNLOCKED\n")
	desk.looks()
	const why = "the folder does not evaluate: flake.lock does not match flake.nix"
	if said := desk.looks(); len(said) != 1 || said[0].Text != "The change of "+lock+
		" stays here: "+why+". Type: nh os switch" {
		t.Errorf("desk says %+v", said)
	}
	desk.tells(bed, desk.signs(shared))
	if said := bed.looks(); len(said) != 1 || !strings.HasSuffix(said[0].Text, why) {
		t.Errorf("bed says %+v", said)
	}
}

// TestAWrongChangeNeverLeaves is one with which a machine, any machine, does not evaluate.
func TestAWrongChangeNeverLeaves(t *testing.T) {
	t.Parallel()

	story := begin(t)
	story.device.Write(bed, "BROKEN\n")
	story.look()
	asked := story.stand.asked
	for range 3 {
		story.expect(notice.Broken,
			"The change of "+bed+" stays here: bed does not evaluate: why", bed)
	}
	if story.stand.asked != asked+1 {
		t.Fatalf("the same folder was evaluated %d times", story.stand.asked-asked)
	}
	story.gives(bed, "bed 1\n")
	story.device.Write(bed, "bed 2\n")
	story.quiet()
	story.quiet()
	story.gives(bed, "bed 2\n")
}

// TestWithoutANetworkItTriesAgain is a verdict that nobody can give now.
func TestWithoutANetworkItTriesAgain(t *testing.T) {
	t.Parallel()

	story := begin(t)
	story.device.Write(bed, "bed 2\n")
	story.look()
	story.stand.offline = true
	for range 2 {
		story.expect(notice.Unjudged, "The change of "+bed+" waits here until it can be judged: "+
			"cannot be judged without a network", bed)
	}
	story.gives(bed, "bed 1\n")
	story.stand.offline = false
	story.quiet()
	story.gives(bed, "bed 2\n")
}

// TestAQuietFolderNeedsNoNetwork is a new PC that no cable reaches yet.
func TestAQuietFolderNeedsNoNetwork(t *testing.T) {
	t.Parallel()

	story := unseen(t)
	story.stand.kept = "an older system"
	story.look()
	story.stand.offline = true
	if said := story.look(); len(said) != 1 || said[0].Kind != notice.Unjudged {
		t.Fatalf("it says %v", said)
	}
	story.stand.offline = false
	story.quiet()
	if err := os.Remove(filepath.Join(story.device.State, "looked.json")); err != nil {
		t.Fatal(err)
	}
	story.stand.offline = true
	story.quiet()
}

// TestWhatDisappearsIsAsked is a machine, a person and a device, put back or meant.
func TestWhatDisappearsIsAsked(t *testing.T) {
	t.Parallel()

	story := begin(t)
	story.lets(guest)
	for what, file := range map[string]string{
		"hosts/bed": bed, "people/bob": "people/bob/person.nix", guest: guest,
	} {
		story.device.Delete(what)
		story.look()
		story.expect(notice.Gone, what+" is gone, so nothing leaves the folder. To put it back, "+
			"type in it: git restore --source=refs/monad/folder --staged --worktree "+what+
			". If you mean it: "+mean, what)
		story.device.Git("rm", "-r", "--quiet", "--cached", what)
		story.device.Git("restore", "--source=refs/monad/folder", "--staged", "--worktree", what)
		story.quiet()
		story.gives(file, story.device.Read(file))

		story.device.Delete(what)
		story.device.Git("commit", "--quiet", "--all", "--message", "it is sold")
		story.look()
		story.quiet()
		if left := story.holds(file); left != "" {
			t.Fatalf("%s is still given", left)
		}
	}
}

// TestAFileOfAMachineMayGo is one that takes no machine away.
func TestAFileOfAMachineMayGo(t *testing.T) {
	t.Parallel()

	story := begin(t)
	story.device.Write("hosts/bed/notes", "a note\n")
	story.look()
	story.quiet()
	story.device.Delete("hosts/bed/notes")
	story.look()
	story.quiet()
	if left := story.holds("hosts/bed"); left != bed {
		t.Fatalf("the machine is left with %s", left)
	}
}

// TestADeviceEntersOnAWordAlone is a file of devices/ that a hand, or a program, writes.
func TestADeviceEntersOnAWordAlone(t *testing.T) {
	t.Parallel()

	story := begin(t)
	story.device.Write(guest, story.device.Read(own))
	story.look()
	story.expect(notice.Refused, "The device guest would write your folder, so nothing leaves it. "+
		"If you mean it, type in it: git add --force "+guest+" && "+mean+". If not, delete "+guest,
		guest)
	story.device.Write(guest, `{ "opens": "age1pq1abc", "version": 1 }`+"\n")
	story.look()
	if said := story.look(); len(said) != 1 ||
		!strings.HasPrefix(said[0].Text, "The device guest would open your folder, so") {
		t.Fatalf("a key that opens each copy came in: %v", said)
	}
	story.device.Write(guest, `{ "opens": "age1pq1abc", "version": 2 }`+"\n")
	story.look()
	if said := story.look(); len(said) != 1 ||
		!strings.HasPrefix(said[0].Text, "The device guest would write your folder, so") {
		t.Fatalf("a file that nobody can judge is said to open alone: %v", said)
	}
	story.device.Delete(guest)
	story.quiet()

	story.lets(guest)
	story.gives(guest, story.device.Read(own))
	story.device.Write(guest, "{ }\n")
	story.look()
	if said := story.look(); len(said) != 1 || said[0].Kind != notice.Refused {
		t.Fatalf("another key for a device that is in: %v", said)
	}
}

// TestAKeyNeverLeaves is each form of a private key, and what only holds one inside.
func TestAKeyNeverLeaves(t *testing.T) {
	t.Parallel()

	story := begin(t)
	for _, key := range []string{
		"-----BEGIN OPENSSH PRIVATE KEY-----\n", "-----BEGIN PRIVATE KEY-----\n",
		"-----BEGIN PGP PRIVATE KEY BLOCK-----\n", "# made\nAGE-SECRET-KEY-1ABC\n",
		"AGE-SECRET-KEY-PQ-1ABC\n", "age-encryption.org/v1\n", "PuTTY-User-Key-File-3: x\n",
		"-----BEGIN AGE ENCRYPTED FILE-----\n",
	} {
		story.device.Write("notes/key", key)
		story.expect(notice.Refused, "A private key is in the folder, so nothing leaves it. "+
			"Move it out, and make another if no passphrase guards it: notes/key", "notes/key")
	}
	if held := story.device.Git("count-objects"); held != story.objects {
		t.Fatalf("the history kept a key: %s, not %s", held, story.objects)
	}
	secret := `{ "enc": "-----BEGIN AGE ENCRYPTED FILE-----\n" }` + "\n"
	story.device.Write("notes/key", secret)
	story.quiet()
	story.quiet()
	story.gives("notes/key", secret)
}

// TestAKeyInACommitNeverLeaves is one that the owner commits, then takes away.
func TestAKeyInACommitNeverLeaves(t *testing.T) {
	t.Parallel()

	story := begin(t)
	story.device.Write(bed, "AGE-SECRET-KEY-1ABC\n")
	story.device.Git("commit", "--quiet", "--all", "--message", "a mistake")
	story.device.Write(bed, "bed 2\n")
	story.device.Git("commit", "--quiet", "--all", "--message", "its cure")
	story.look()
	story.expect(notice.Refused, held+"git reset refs/monad/folder", bed)
	story.device.Git("reset", "--quiet", "refs/monad/folder")
	story.quiet()
	story.gives(bed, "bed 2\n")
}

// TestAKeyBeforeTheFirstChangeNeverLeaves is the same mistake on the first day.
func TestAKeyBeforeTheFirstChangeNeverLeaves(t *testing.T) {
	t.Parallel()

	story := unseen(t)
	story.look()
	story.device.Write(bed, "AGE-SECRET-KEY-1ABC\n")
	story.device.Git("add", "--force", ".")
	story.device.Git("commit", "--quiet", "--message", "a mistake")
	story.device.Write(bed, "bed 2\n")
	story.device.Git("commit", "--quiet", "--all", "--message", "its cure")
	story.look()
	story.expect(notice.Refused, held+"git update-ref -d HEAD", bed)
	story.device.Git("update-ref", "-d", "HEAD")
	story.look()
	story.quiet()
	story.gives(bed, "bed 2\n")
	if changes := story.device.Git("rev-list", "--count", "refs/monad/folder"); changes != "1" {
		t.Fatalf("the others are given %s changes", changes)
	}
}

// TestTheFirstStateIsTheOneOfTheMachine is a PC just installed: its key joined the folder
// after it was built, so it keeps another system than the folder makes.
func TestTheFirstStateIsTheOneOfTheMachine(t *testing.T) {
	t.Parallel()

	story := unseen(t)
	story.stand.kept = "the installed system"
	story.look()
	story.quiet()
	story.gives(person, started)
	story.expect(notice.Behind,
		"The folder holds a change that this machine does not run yet. Type: nh os switch")
	story.device.Write(person, changed)
	story.look()
	if said := story.look(); len(said) != 1 || said[0].Kind != notice.Waits {
		t.Fatalf("it says %v", said)
	}
	story.gives(person, started)
}

// TestAHistoryThatDoesNotMoveIsAFailure is one that another Git holds, with nothing typed.
func TestAHistoryThatDoesNotMoveIsAFailure(t *testing.T) {
	t.Parallel()

	story := begin(t)
	story.device.Write(bed, "bed 2\n")
	story.look()
	held := filepath.Join(story.device.State, "history", "index.lock")
	if err := os.WriteFile(held, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := story.one.Once(t.Context()); err == nil {
		t.Fatal("it says nothing of a change that it could not give")
	}
}

// TestACommitWhileItLooksWaitsForTheNext is one that nobody judged.
func TestACommitWhileItLooksWaitsForTheNext(t *testing.T) {
	t.Parallel()

	story := begin(t)
	story.device.Write(bed, "bed 2\n")
	story.look()
	story.stand.meanwhile = func() {
		story.stand.meanwhile = nil
		story.device.Write(person, changed)
		story.device.Git("commit", "--quiet", "--all", "--message", "meanwhile")
	}
	story.quiet()
	story.gives(bed, "bed 1\n")
	story.gives(person, started)
	story.look()
	if said := story.look(); len(said) != 1 || said[0].Kind != notice.Waits {
		t.Fatalf("it says %v", said)
	}
	if subject := story.device.Git("log", "-1", "--format=%s", "folder"); subject != "meanwhile" {
		t.Fatalf("the commit of the owner is gone: %s", subject)
	}
}

// TestACommitWhileTheFolderIsReadWaitsToo is one between the tree and its verdict.
func TestACommitWhileTheFolderIsReadWaitsToo(t *testing.T) {
	t.Parallel()

	story := begin(t)
	story.device.Write(bed, "bed 2\n")
	story.look()
	once := filepath.Join(t.TempDir(), "once")
	git := `git "$@" || exit
case "$*" in *write-tree*)
  if ! [ -e ` + once + ` ]; then
    : >` + once + `
    echo 'alice 2' >` + filepath.Join(story.device.Folder, person) + `
    git -c user.name=me -c user.email=me commit --quiet --all --message meanwhile
  fi
esac
`
	story.one.History = story.device.History(t, name,
		trial.Stand(t, "git", "../trial/testdata/stand", git))
	story.quiet()
	story.gives(person, started)
	story.look()
	if said := story.look(); len(said) != 1 || said[0].Kind != notice.Waits {
		t.Fatalf("it says %v", said)
	}
}

// TestAServerNeedsNoWord is a file of who only carries the folder, one that takes the place
// of a device, and one that does not read.
func TestAServerNeedsNoWord(t *testing.T) {
	t.Parallel()

	const (
		asks   = "your folder, so nothing leaves it. "
		r2d2   = "devices/r2d2.json"
		tablet = "devices/tablet.json"
	)

	story := begin(t)
	moved := strings.Replace(server, "192.0.2.7", "192.0.2.8", 1)
	for _, content := range []string{server, moved} {
		story.device.Write(r2d2, content)
		story.look()
		story.quiet()
		story.gives(r2d2, content)
	}
	story.lets(tablet)
	for file, content := range map[string]string{tablet: server, r2d2: story.device.Read(own)} {
		before := story.device.Read(file)
		story.device.Write(file, content)
		story.look()
		does := map[string]string{tablet: "would carry ", r2d2: "would write "}[file]
		if said := story.look(); len(said) != 1 || !strings.Contains(said[0].Text, does+asks) {
			t.Fatalf("of %s it says %v", file, said)
		}
		story.device.Write(file, before)
	}
	for _, content := range []string{
		"{ }", strings.Replace(server, "{", `{ "later": { "signs": "`+story.device.Key+`" },`, 1),
		strings.Replace(server, "{", `{ "signs": "`+story.device.Key+`", "signs": "",`, 1),
	} {
		story.device.Write("devices/bb8.json", content)
		story.look()
		if said := story.look(); len(said) != 1 || !strings.Contains(said[0].Text, asks) {
			t.Fatalf("of %s it says %v", content, said)
		}
	}
}

// TestAStoppedLookGivesNoVerdict is a machine that shuts down while Nix works.
func TestAStoppedLookGivesNoVerdict(t *testing.T) {
	t.Parallel()

	story := begin(t)
	story.device.Write(bed, "bed 2\n")
	story.look()
	stopped, stop := context.WithCancel(t.Context())
	story.stand.meanwhile = stop
	if err := story.one.Once(stopped); err == nil {
		t.Fatal("a stopped look ends well")
	}
	story.stand.meanwhile = nil
	story.quiet()
	story.gives(bed, "bed 2\n")
	left, err := filepath.Glob(filepath.Join(story.device.State, "*-*"))
	if err != nil || len(left) > 0 {
		t.Fatalf("copies of the folder are left: %v %v", left, err)
	}
}

// TestAnOlderStateLetsNobodyBackIn is git reset over the change that put a device out.
func TestAnOlderStateLetsNobodyBackIn(t *testing.T) {
	t.Parallel()

	story := begin(t)
	story.lets(guest)
	story.device.Delete(guest)
	story.device.Git("commit", "--quiet", "--all", "--message", "it was stolen")
	story.look()
	story.quiet()
	story.device.Git("reset", "--quiet", "--hard", "folder~1")
	story.look()
	const back = "git reset refs/monad/folder && "
	story.expect(notice.Refused, "The device guest would write your folder, so nothing leaves it. "+
		"If you mean it, type in it: git add --force "+guest+" && "+back+mean+
		". If not, delete "+guest, guest)
	if left := story.holds(guest); left != "" {
		t.Fatalf("the device is back: %s", left)
	}
}

// TestAMergeIsNoState is what the folder holds until the owner ends it.
func TestAMergeIsNoState(t *testing.T) {
	t.Parallel()

	story := begin(t)
	story.device.Git("switch", "--quiet", "--create", "try")
	story.device.Write(bed, "bed 2\n")
	story.device.Git("commit", "--quiet", "--all", "--message", "two")
	story.device.Git("switch", "--quiet", "folder")
	story.device.Write(bed, "bed 3\n")
	story.device.Git("commit", "--quiet", "--all", "--message", "three")
	story.device.Git("-c", "alias.join=!git merge --quiet try || true", "join")
	before := story.device.Git("status", "--porcelain")
	for range 3 {
		story.expect(notice.Aside, "The folder is in the middle of a merge, or of the like: "+
			"nothing leaves it. To see how to end it, type in it: git status")
	}
	if after := story.device.Git("status", "--porcelain"); after != before {
		t.Fatalf("Git said %s, and says %s", before, after)
	}
	story.device.Write(bed, "bed 4\n")
	story.device.Git("commit", "--quiet", "--all", "--message", "both")
	story.look()
	story.quiet()
	story.gives(bed, "bed 4\n")
}

// TestAStateThatWentWrongHoldsBackNoCure is one that evaluated when it was given.
func TestAStateThatWentWrongHoldsBackNoCure(t *testing.T) {
	t.Parallel()

	story := begin(t)
	story.stand.worse = true
	story.device.Write(bed, "bed 2\n")
	story.look()
	story.expect(
		notice.Broken,
		"The change of "+bed+" stays here: bed does not evaluate: why",
		bed,
	)
	story.stand.kept = "of before"
	story.device.Write(bed, "GOOD\n")
	story.look()
	if said := story.look(); len(said) != 1 || said[0].Kind != notice.Waits {
		t.Fatalf("it says %v", said)
	}
}

// TestAFolderWithoutThisMachineStaysHere is a machine that its own folder does not name.
func TestAFolderWithoutThisMachineStaysHere(t *testing.T) {
	t.Parallel()

	story := unseen(t)
	story.device.Delete("hosts/desk")
	story.look()
	files := []string{".gitignore", own, lock, "flake.nix", bed, person, "people/bob/person.nix"}
	story.expect(
		notice.Broken,
		"The change of .gitignore, "+own+", "+lock+" and 4 more stays here: it has no hosts/desk, "+
			"which is this machine",
		files...,
	)
}

// TestALinkNeverLeaves is a file that another device could not have.
func TestALinkNeverLeaves(t *testing.T) {
	t.Parallel()

	story := begin(t)
	story.device.Link("/etc/passwd", "people/my link")
	story.expect(notice.Refused, "Nothing leaves the folder. In it, people/my link: it is a link. "+
		"Put the file that it names in its place, or delete it: type in the folder: "+
		"rm 'people/my link'", "people/my link")
	story.device.Delete("people/my link")
	story.device.Write("clone/.git", "gitdir: /elsewhere\n")
	story.expect(notice.Refused, "Nothing leaves the folder. In it, clone/.git: it is a link, "+
		"or a folder with a Git history of its own")
}

// TestWhatABuildLeftStopsNothing is the link of nix build, typed in the folder.
func TestWhatABuildLeftStopsNothing(t *testing.T) {
	t.Parallel()

	const left = ": no other device gets that. Once you need it no more, type in the folder: rm "

	story := begin(t)
	story.device.Link("/nix/store/0-monados.iso", "result")
	story.device.Write(bed, "bed 2\n")
	for range 2 {
		story.expect(notice.Left, "A build of Nix left result in the folder"+left+"result",
			"result")
	}
	story.gives(bed, "bed 2\n")
	story.device.Link("/nix/store/0-system", "hosts/a b")
	story.expect(notice.Left, "A build of Nix left hosts/a b, result in the folder"+left+
		"'hosts/a b' result", "hosts/a b", "result")
	story.device.Delete("hosts/a b")
	story.device.Delete("result")
	story.quiet()
}

// TestALinkTakesNoFileFromTheOthers is a file that they have, and a folder, once a link into the
// store stands in its place.
func TestALinkTakesNoFileFromTheOthers(t *testing.T) {
	t.Parallel()

	const note = "notes/list"

	story := begin(t)
	story.device.Write(note, "one\n")
	story.look()
	story.quiet()
	for _, place := range []string{note, "notes"} {
		story.device.Delete(place)
		story.device.Link("/nix/store/0-list", place)
		back := "git restore --source=refs/monad/folder --staged --worktree " + place
		for range 2 {
			story.expect(notice.Refused, "Nothing leaves the folder. In it, "+place+": it is a "+
				"link. Put the file that it names in its place, or take back what was there: "+
				"type in the folder: "+back, place)
		}
		story.gives(note, "one\n")
		story.device.Git(strings.Fields(back)[1:]...)
		story.quiet()
		if content := story.device.Read(note); content != "one\n" {
			t.Fatalf("it holds %q again", content)
		}
	}
}

// TestABranchOfItsOwnerHoldsEverything is a trial for another machine, and an older state.
func TestABranchOfItsOwnerHoldsEverything(t *testing.T) {
	t.Parallel()

	story := begin(t)
	story.device.Git("switch", "--quiet", "--create", "try")
	story.device.Write(bed, "bed 2\n")
	const back = ": nothing leaves it. To go back, type in it: git switch folder"
	for range 2 {
		story.expect(notice.Aside, "The folder is on the branch try"+back)
	}
	story.device.Git("commit", "--quiet", "--all", "--message", "a try")
	story.device.Git("switch", "--quiet", "--detach", "folder")
	story.expect(notice.Aside, "The folder is on an older state"+back)
	story.device.Git("switch", "--quiet", "folder")
	story.quiet()
	story.gives(bed, "bed 1\n")
	story.device.Git("merge", "--quiet", "try")
	story.look()
	story.quiet()
	story.gives(bed, "bed 2\n")
}

// TestAnEmptyLockComesBack is what a power cut leaves of a file that Nix was writing.
func TestAnEmptyLockComesBack(t *testing.T) {
	t.Parallel()

	story := begin(t)
	story.device.Write(lock, "")
	story.quiet()
	if content := story.device.Read(lock); content != "lock 1\n" {
		t.Fatalf("the lock holds %q", content)
	}
}

// TestTheDeviceIsInTheFolder is the file that says by which key it signs.
func TestTheDeviceIsInTheFolder(t *testing.T) {
	t.Parallel()

	story := begin(t)
	want := "{\n  \"meets\": \"" + meets + "\",\n  \"person\": \"alice\",\n  \"signs\": \"" +
		story.device.Key + "\",\n  \"version\": 1\n}\n"
	story.gives(own, want)
	for from, into := range map[string]string{
		story.device.Key: trial.New(t).Key, meets: strings.ToUpper(meets[:4]) + meets[4:],
		"alice": "bob",
	} {
		story.device.Write(own, strings.Replace(want, from, into, 1))
		story.look()
		if content := story.device.Read(own); content != want {
			t.Fatalf("with another key or person in its file it keeps %s", content)
		}
	}

	newer := strings.Replace(want, `"version": 1`, `"version": 2`, 1)
	story.device.Write(own, newer)
	if err := story.one.Once(t.Context()); !errors.Is(err, device.ErrVersion) {
		t.Fatalf("a file of a newer version: %v", err)
	}
	if content := story.device.Read(own); content != newer {
		t.Fatalf("a file of a newer version is written over: %s", content)
	}
}

// TestSaysWhatThereIsToSayOfTheOthers is a device that is silent, whatever the look finds.
func TestSaysWhatThereIsToSayOfTheOthers(t *testing.T) {
	t.Parallel()

	story := begin(t)
	silent := notice.Notice{Files: []string{guest}, Kind: notice.Silent, Text: "guest is silent"}
	story.one.Others = []notice.Notice{silent}
	story.expect(notice.Silent, silent.Text, guest)
	story.device.Git("switch", "--quiet", "--create", "draft")
	if said := story.look(); len(said) != 2 || said[0].Kind != notice.Aside ||
		said[1].Text != silent.Text {
		t.Fatalf("on a branch it says %+v", said)
	}
}

// TestTheFolderMayHoldMoreThanTheMachineRuns is a machine behind its folder.
func TestTheFolderMayHoldMoreThanTheMachineRuns(t *testing.T) {
	t.Parallel()

	story := begin(t)
	story.stand.kept = "an older system"
	story.expect(notice.Behind,
		"The folder holds a change that this machine does not run yet. Type: nh os switch")
	story.stand.switches()
	story.quiet()
}

// TestALongChangeHasAShortSubject is one of more files than a line holds.
func TestALongChangeHasAShortSubject(t *testing.T) {
	t.Parallel()

	story := begin(t)
	for _, file := range []string{"notes/a", "notes/b", "notes/c", "notes/d", "notes/e"} {
		story.device.Write(file, "x\n")
	}
	story.look()
	story.quiet()
	subject := story.device.Git("log", "-1", "--format=%s")
	if subject != "notes/a, notes/b, notes/c and 2 more" {
		t.Fatalf("the subject is %q", subject)
	}
}

// TestAFailureIsSaid is what the owner reads when a look does not end.
func TestAFailureIsSaid(t *testing.T) {
	t.Parallel()

	state := t.TempDir()
	if err := look.Fail(state, judge.ErrFetch); !errors.Is(err, judge.ErrFetch) {
		t.Fatalf("it gives back %v", err)
	}
	said, err := notice.Read(filepath.Join(state, "notices.json"))
	if err != nil || len(said) != 1 || said[0].Kind != notice.Failed ||
		said[0].Text != "The folder could not be looked at: cannot be judged without a network" {
		t.Fatalf("it says %v: %v", said, err)
	}
}

// machines stands for Nix: the system of a machine is what its files, its people and the
// lock hold, and one of BROKEN does not evaluate.
type machines struct {
	tb testing.TB
	// Meanwhile is what happens while Nix works.
	meanwhile func()
	folder    string
	kept      string
	// Needs is a file without which the folder does not evaluate.
	needs string
	// Newest is the lock with the newest release, or none when no input takes it.
	newest string
	// On is the lock that it was asked to make newer.
	on      string
	asked   int
	offline bool
	// Ill is a Nix that cannot work for now.
	ill bool
	// Endless is a Nix that never ends by itself, and silent a network that never answers it.
	endless, silent bool
	// Worse is a Nix for which only a file that says GOOD still evaluates.
	worse bool
}

// Builds is what nh would build: another system than the one that a flake.nix which LIES says.
func (stand *machines) Builds(ctx context.Context, folder, host string) (string, error) {
	made, err := stand.Makes(ctx, folder)
	if err != nil {
		return "", err
	}
	if made[host] == "" {
		return "", judge.Wrong(host, "it is not there")
	}
	flake, err := os.ReadFile(filepath.Join(folder, "flake.nix"))
	if err == nil && strings.Contains(string(flake), "LIES") {
		made[host] += "another machine"
	}

	return made[host], nil
}

func (stand *machines) Keeps() (string, error) { return stand.kept, nil }

func (stand *machines) Makes(ctx context.Context, folder string) (map[string]string, error) {
	stand.asked++
	if stand.meanwhile != nil {
		stand.meanwhile()
	}
	if err := stand.fails(ctx); err != nil {
		return nil, err
	}
	hosts, err := os.ReadDir(filepath.Join(folder, "hosts"))
	if err != nil {
		return nil, err
	}

	flake, err := asked(folder)
	if _, missing := os.Lstat(filepath.Join(folder, stand.needs)); missing != nil {
		err = judge.Wrong("the folder", stand.needs+" is needed")
	}
	if err != nil {
		return nil, err
	}

	hosts = slices.DeleteFunc(hosts, func(host os.DirEntry) bool { return !host.IsDir() })
	made := make(map[string]string, len(hosts))
	for _, host := range hosts {
		parts := make([]string, 0, 3)
		for _, file := range []string{"hosts/" + host.Name() + "/host.nix", person, lock} {
			content, readErr := os.ReadFile(filepath.Join(folder, file))
			if readErr != nil {
				return nil, judge.Wrong(host.Name(), readErr.Error())
			}
			parts = append(parts, string(content))
		}
		system := strings.Join(parts, "")
		if strings.Contains(system, "UNLOCKED") {
			return nil, judge.Wrong("the folder", judge.Unlocked)
		}
		wrong := stand.worse && host.Name() == "bed" && !strings.Contains(system, "GOOD")
		if wrong || strings.Contains(system, "BROKEN") {
			return nil, judge.Wrong(host.Name(), "why")
		}
		made[host.Name()] = system + flake
	}

	return made, nil
}

// Renews stands for nix flake update: the lock that it finds stays below the newest release.
func (stand *machines) Renews(ctx context.Context, folder, input string) error {
	if stand.silent {
		<-ctx.Done()

		return ctx.Err()
	}
	if stand.offline {
		return judge.ErrFetch
	}
	if input != "monad" {
		return judge.Wrong("the folder", input)
	}
	old, err := os.ReadFile(filepath.Join(folder, lock))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	stand.on = string(old)
	if stand.newest == "" {
		return nil
	}

	return os.WriteFile(filepath.Join(folder, lock), []byte(stand.newest), 0o600)
}

// fails is why this Nix does not work, or nothing.
func (stand *machines) fails(ctx context.Context) error {
	switch {
	case ctx.Err() != nil:
		return ctx.Err()
	case stand.endless:
		<-ctx.Done()

		return ctx.Err()
	case stand.offline:
		return judge.ErrFetch
	case stand.ill:
		return fmt.Errorf("bed %w: why", judge.ErrLater)
	default:
		return nil
	}
}

// switches is nh os switch: the machine keeps what the folder makes now.
func (stand *machines) switches() {
	stand.tb.Helper()

	kept, err := stand.Builds(stand.tb.Context(), stand.folder, name)
	if err != nil {
		stand.tb.Fatal(err)
	}
	stand.kept = kept
}

type story struct {
	tb      testing.TB
	device  *trial.Device
	stand   *machines
	one     *look.Look
	objects string
}

func begin(t *testing.T) *story {
	t.Helper()

	begun := unseen(t)
	begun.look()
	begun.quiet()
	begun.objects = begun.device.Git("count-objects")

	return begun
}

// expect looks, and wants one notice.
func (story *story) expect(kind notice.Kind, text string, files ...string) {
	story.tb.Helper()

	said := others(story.look())
	if len(said) != 1 || said[0].Kind != kind || said[0].Text != text ||
		strings.Join(said[0].Files, " ") != strings.Join(files, " ") {
		story.tb.Fatalf("it says %+v, not %s of %v:\n%s", said, kind, files, text)
	}
}

// gives wants a file as the others are given it.
func (story *story) gives(file, content string) {
	story.tb.Helper()

	given := story.device.Git("show", "refs/monad/folder:"+file)
	if given != strings.TrimSpace(content) {
		story.tb.Fatalf("the others are given %q in %s, not %q", given, file, content)
	}
}

// holds is the files that the others are given in a folder.
func (story *story) holds(folder string) string {
	return story.device.Git("ls-tree", "-r", "--name-only", "refs/monad/folder", folder)
}

// lets is the owner who lets a device in by hand.
func (story *story) lets(file string) {
	story.tb.Helper()

	story.device.Write(file, story.device.Read(own))
	story.device.Git("add", "--force", file)
	story.device.Git("commit", "--quiet", "--all", "--message", "a device of mine")
	story.look()
	if said := others(story.look()); len(said) > 0 {
		story.tb.Fatalf("it says %+v", said)
	}
	known(story.device)
}

func (story *story) look() []notice.Notice {
	story.tb.Helper()

	if err := story.one.Once(story.tb.Context()); err != nil {
		story.tb.Fatal(err)
	}
	said, err := notice.Read(filepath.Join(story.device.State, "notices.json"))
	if err != nil {
		story.tb.Fatal(err)
	}

	return said
}

// quiet looks, and wants nothing to say beyond who came in and who went.
func (story *story) quiet() {
	story.tb.Helper()

	if said := others(story.look()); len(said) > 0 {
		story.tb.Fatalf("it says %+v", said)
	}
}

// unseen is a folder that no look saw yet, and a machine that keeps what it makes.
func unseen(t *testing.T) *story {
	t.Helper()

	owner := trial.New(t)
	for file, content := range map[string]string{
		".gitignore": "*\n", bed: "bed 1\n", desk: "desk 1\n", lock: "lock 1\n", person: started,
		"flake.nix": "{ }\n", "people/bob/person.nix": "bob 1\n",
	} {
		owner.Write(file, content)
	}
	stand := &machines{folder: owner.Folder, tb: t}
	stand.switches()

	return &story{device: owner, stand: stand, tb: t, one: &look.Look{
		Folder: owner.Folder, History: owner.History(t, name, "git"), Host: name, Judge: stand,
		Own:    device.Device{Meets: meets, Person: "alice", Signs: owner.Key},
		Limits: look.Limits{Hold: 50_000, Read: 10_000, Told: 5_000}, Run: t.TempDir(),
		State: owner.State,
	}}
}

// asked is what a flake.nix makes of a machine which ASKS FOR a name that the folder may have, or
// what is wrong when it BREAKS by that.
func asked(folder string) (string, error) {
	content, err := os.ReadFile(filepath.Join(folder, "flake.nix"))
	if _, name, needs := strings.Cut(strings.TrimSpace(string(content)), "NEEDS "); needs {
		if _, err = os.Lstat(filepath.Join(folder, name)); err != nil {
			return "", judge.Wrong("the folder", name+" is needed")
		}
	}
	_, name, asks := strings.Cut(strings.TrimSpace(string(content)), "ASKS FOR ")
	if err != nil || !asks {
		return "", nil //nolint:nilerr // Most folders of these tests have no flake.nix.
	}
	name, breaks := strings.CutSuffix(name, " OR BREAKS")
	if _, err = os.Lstat(filepath.Join(folder, name)); err != nil {
		return "", nil //nolint:nilerr // The name is not there.
	}
	if breaks {
		return "", judge.Wrong("the folder", "why")
	}

	return "another machine", nil
}
