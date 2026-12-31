// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,gosec,maintidx,wrapcheck // Names and fixtures are the specification.
package look_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/device"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/judge"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/look"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/notice"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/trial"
)

const (
	bed     = "hosts/bed/host.nix"
	desk    = "hosts/desk/host.nix"
	guest   = "devices/guest.json"
	lock    = "flake.lock"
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
		"A change of the folder waits here until this machine keeps it. Type: nh os switch", person)
	story.expect(notice.Waits,
		"A change of the folder waits here until this machine keeps it. Type: nh os switch", person)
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
		"A change of the folder waits here until this machine keeps it. Type: nh os switch", person)
	story.gives(person, started)
	story.stand.switches()
	story.quiet()
	story.gives(person, changed)
	if subject := story.device.Git("log", "-1", "--format=%an: %s"); subject != "owner: a reason" {
		t.Fatalf("the subject is %q", subject)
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
			"A change of the folder stays here: bed does not evaluate: why", bed)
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
	if err := story.one.Once(t.Context()); !errors.Is(err, judge.ErrFetch) {
		t.Fatalf("it says %v", err)
	}
	story.gives(bed, "bed 1\n")
	story.stand.offline = false
	story.quiet()
	story.gives(bed, "bed 2\n")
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
			"type in it: git restore "+what+". If you mean it: "+mean, what)
		story.device.Git("restore", what)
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
	story.expect(
		notice.Refused,
		"A commit by hand holds a private key, so nothing leaves the folder: "+
			bed+". To take the commit back and keep your files, type in it: git reset "+
			"refs/monad/folder",
		bed,
	)
	story.device.Git("reset", "--quiet", "refs/monad/folder")
	story.quiet()
	story.gives(bed, "bed 2\n")
}

// TestALinkNeverLeaves is a file that another device could not have.
func TestALinkNeverLeaves(t *testing.T) {
	t.Parallel()

	story := begin(t)
	if err := os.Symlink("/etc/passwd", filepath.Join(story.device.Folder, "link")); err != nil {
		t.Fatal(err)
	}
	story.expect(notice.Refused, "Nothing leaves the folder. In it, link: it is a link, "+
		"or a folder with a Git history of its own")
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
	want := "{\n  \"signs\": \"" + story.device.Key + "\",\n  \"version\": 1\n}\n"
	story.gives(own, want)
	story.device.Write(own, strings.Replace(want, story.device.Key, trial.New(t).Key, 1))
	story.look()
	if content := story.device.Read(own); content != want {
		t.Fatalf("with another key in its file it keeps %s", content)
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
	tb      testing.TB
	folder  string
	kept    string
	asked   int
	offline bool
}

func (stand *machines) Keeps() (string, error) { return stand.kept, nil }

func (stand *machines) Makes(_ context.Context, folder string) (map[string]string, error) {
	stand.asked++
	if stand.offline {
		return nil, judge.ErrFetch
	}
	hosts, err := os.ReadDir(filepath.Join(folder, "hosts"))
	if err != nil {
		return nil, err
	}

	made := make(map[string]string, len(hosts))
	for _, host := range hosts {
		parts := make([]string, 0, 3)
		for _, file := range []string{"hosts/" + host.Name() + "/host.nix", person, lock} {
			content, readErr := os.ReadFile(filepath.Join(folder, file))
			if readErr != nil {
				return nil, readErr
			}
			parts = append(parts, string(content))
		}
		system := strings.Join(parts, "")
		if strings.Contains(system, "BROKEN") {
			return nil, judge.Wrong(host.Name(), "why")
		}
		made[host.Name()] = system
	}

	return made, nil
}

// switches is nh os switch: the machine keeps what the folder makes now.
func (stand *machines) switches() {
	stand.tb.Helper()

	made, err := stand.Makes(stand.tb.Context(), stand.folder)
	if err != nil {
		stand.tb.Fatal(err)
	}
	stand.kept = made[name]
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

	owner := trial.New(t)
	for file, content := range map[string]string{
		".gitignore": "*\n", bed: "bed 1\n", desk: "desk 1\n", lock: "lock 1\n", person: started,
		"flake.nix": "{ }\n", "people/bob/person.nix": "bob 1\n",
	} {
		owner.Write(file, content)
	}
	stand := &machines{folder: owner.Folder, tb: t}
	stand.switches()
	begun := &story{device: owner, stand: stand, tb: t, one: &look.Look{
		Folder: owner.Folder, History: owner.History(t, name, "git"), Host: name, Judge: stand,
		Key: owner.Key, State: owner.State,
	}}
	begun.look()
	begun.quiet()
	begun.objects = owner.Git("count-objects")

	return begun
}

// expect looks, and wants one notice.
func (story *story) expect(kind notice.Kind, text string, files ...string) {
	story.tb.Helper()

	said := story.look()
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
	story.quiet()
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

// quiet looks, and wants nothing to say.
func (story *story) quiet() {
	story.tb.Helper()

	if said := story.look(); len(said) > 0 {
		story.tb.Fatalf("it says %+v", said)
	}
}
