// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:cyclop,funlen,gocritic,goconst,maintidx // Names and fixtures are the specification.
package look_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/notice"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/trial"
)

// TestAChangeReachesTheOther is the day of every day: one change here, one visit there.
func TestAChangeReachesTheOther(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed")
	desk, bed := homes[0], homes[1]
	desk.edits(person, "k1 = 1", "k1 = 9")
	desk.Write("hosts/bed/more/new.nix", "{ }\n")
	desk.keeps()
	said := bed.hears(desk)
	heard := bed.fetched()
	if bed.looks(); !bed.fetched().Equal(heard) {
		t.Fatal("a look writes where a visit starts one: it would start itself")
	}
	if !alike(desk, bed) || !bed.holds(person, "k1 = 9") {
		t.Fatalf("the change did not arrive: %+v", said)
	}
	if len(said) != 1 || said[0].Kind != notice.Behind {
		t.Fatalf("the machine that is behind says %+v", said)
	}

	bed.Delete("hosts/bed/more")
	bed.keeps()
	desk.hears(bed)
	if desk.is("hosts/bed/more") || !alike(desk, bed) {
		t.Fatal("an empty folder stays")
	}
}

// TestTwoPCsOfTheGuideBecomeAlike is the ISO of the newer built in the folder of the older, which
// then lets it in, by a commit that took the link too.
func TestTwoPCsOfTheGuideBecomeAlike(t *testing.T) {
	t.Parallel()

	desk := house(t, "desk")[0]
	desk.Link("/nix/store/0-monados.iso", "result")
	desk.Write("hosts/sofa/host.nix", "sofa\n")
	sofa := enter(t, trial.New(t), "sofa")
	sofa.madeFrom(desk)
	desk.lets(sofa)
	desk.goes()
	sofa.hears(desk)
	sofa.goes()
	desk.hears(sofa)
	desk.edits(person, "k1 = 1", "k1 = 9")
	desk.goes()
	sofa.hears(desk)
	if !alike(desk, sofa) || !sofa.holds(person, "k1 = 9") {
		t.Fatalf("they are not alike: %+v, %+v", desk.looks(), sofa.looks())
	}
	sofa.edits(person, "k2 = 2", "k2 = 8")
	sofa.keeps()
	desk.hears(sofa)
	if !alike(desk, sofa) || !desk.holds(person, "k2 = 8") || sofa.is("result") {
		t.Fatalf("they are not alike: %+v, %+v", desk.looks(), sofa.looks())
	}
	if _, err := os.Lstat(filepath.Join(desk.Folder, "result")); err != nil {
		t.Fatalf("what the owner built is gone: %v", err)
	}
}

// TestSticksAreNoDevicesToHear is two of them, which open copies and sign nothing, in a
// folder where a device comes, one goes, and one begins again.
func TestSticksAreNoDevicesToHear(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed", "sofa")
	desk, bed, sofa := homes[0], homes[1], homes[2]
	for _, name := range []string{"stick-1", "stick-2"} {
		desk.Write("devices/"+name+".json", `{ "opens": "age1pq1abc", "version": 1 }`+"\n")
	}
	desk.means("two sticks of mine")
	desk.keeps()
	sofa.edits(person, "k3 = 3", "k3 = 33")
	sofa.keeps()
	desk.Delete("devices/sofa.json")
	desk.means("sofa is lost")
	desk.keeps()
	for _, home := range []*home{bed, desk, bed} {
		if said := others(home.hears(desk, bed, sofa)); len(said) > 0 {
			t.Fatalf("%s says %+v", home.name, said)
		}
	}
	if !alike(desk, bed) || bed.is("devices/sofa.json") || !bed.is("devices/stick-2.json") ||
		bed.holds(person, "k3 = 33") {
		t.Fatal("a folder with two sticks takes nothing, or takes what is out")
	}

	again := enter(t, trial.New(t), "again")
	for _, file := range []string{
		".gitignore", "flake.nix", lock, person, "hosts/desk/host.nix", "devices/stick-1.json",
	} {
		again.Write(file, desk.Read(file))
	}
	again.Write("hosts/again/host.nix", "again\n")
	again.keeps()
	if made := again.Git("for-each-ref", shared); made == "" {
		t.Fatal("it waits for the visit of a stick")
	}
}

// TestADeviceIsKnownByWhatItsHostSays is one let in by another, heard of from the joins of a
// third, then from itself.
func TestADeviceIsKnownByWhatItsHostSays(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed", "sofa")
	desk, bed, sofa := homes[0], homes[1], homes[2]
	friend := enter(t, trial.New(t), "friend")
	desk.lets(friend)
	desk.keeps()
	bed.lets(enter(t, trial.New(t), "lamp"))
	bed.keeps()
	bed.hears(desk)
	sofa.hears(bed)
	sofa.keeps()
	friend.copies(sofa)
	friend.Write("hosts/friend/host.nix", "friend\n")
	friend.keeps()
	if said := sofa.hears(friend); !alike(sofa, friend) {
		t.Fatalf("it is not heard: %+v", said)
	}
	desk.hears(friend)
	if !alike(desk, friend) {
		t.Fatal("who hears of it by itself alone does not take it")
	}
}

// TestAFileComesAsItIs is one that runs, and a folder in the place of a file.
func TestAFileComesAsItIs(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed")
	desk, bed := homes[0], homes[1]
	desk.Write("notes", "one\n")
	desk.keeps()
	bed.hears(desk)
	desk.Delete("notes")
	desk.Write("notes/a", "two\n")
	for file, mode := range map[string]os.FileMode{"flake.nix": 0o755, "notes/a": 0o755} {
		if err := os.Chmod(filepath.Join(desk.Folder, file), mode); err != nil {
			t.Fatal(err)
		}
	}
	desk.keeps()
	if said := bed.hears(desk); !alike(desk, bed) || !bed.holds("notes/a", "two") {
		t.Fatalf("it says %+v", said)
	}
	for _, file := range []string{"flake.nix", "notes/a"} {
		state, err := os.Stat(filepath.Join(bed.Folder, file))
		if err != nil || state.Mode().Perm() != 0o755 {
			t.Errorf("%s comes as %v: %v", file, state.Mode(), err)
		}
	}
}

// TestAStrangerIsNotHeard is a change that nobody signed, one of a device that nobody let
// in, one that lets itself in, one with another start, one with the signature of another
// change, and an old one.
func TestAStrangerIsNotHeard(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed")
	desk, bed := homes[0], homes[1]
	thief := enter(t, trial.New(t), "thief")
	old := desk.Git("rev-parse", shared)
	desk.edits(person, "k1 = 1", "k1 = 9")
	desk.keeps()
	bed.hears(desk)
	bed.keeps()

	thief.copies(desk)
	tip := thief.Git("rev-parse", shared)
	thief.Write("hosts/desk/host.nix", "evil\n")
	signed := thief.signs(tip)
	lies := map[string]string{
		"an older one":         old,
		"borrows a signature":  borrows(t, thief, tip, signed),
		"nobody signs it":      thief.Git("commit-tree", "-p", tip, "-m", "x", signed+"^{tree}"),
		"of no parent":         thief.signs(),
		"signed by a stranger": signed,
	}
	thief.lets(thief)
	lies["a stranger lets itself in"] = thief.signs(tip)
	for what, lie := range lies {
		thief.tells(bed, lie)
		said := bed.looks()
		unsigned := what == "nobody signs it" || what == "borrows a signature"
		if unsigned != (len(said) == 1 && said[0].Text == unsignedSays) ||
			!unsigned && len(said) > 0 || !alike(desk, bed) {
			t.Errorf("%s: %+v", what, said)
		}
	}
}

const (
	opens  = `{ "opens": "age1pq1qqqq", "version": 1 }`
	server = `{ "address": "192.0.2.7", "identity": ` +
		`"ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIME1tQ6XE3Yi7Ai/MDlpOeq4XtNRpQL5tcLXCZ5eJ0MW", ` +
		`"version": 1 }`
)

// TestAFolderWithNoHistoryAwaitsNoServer is a new PC whose folder names a server and a stick:
// neither ever visits it, so it begins its own history. One that it cannot read it awaits.
func TestAFolderWithNoHistoryAwaitsNoServer(t *testing.T) {
	t.Parallel()

	for file, awaits := range map[string]bool{
		"devices/r2d2.json": false, "devices/stick-0.json": false, "devices/new.json": true,
	} {
		story := begin(t)
		story.device.Git("update-ref", "-d", shared)
		story.device.Git("update-ref", "-d", "refs/heads/folder")
		content := map[string]string{
			"devices/r2d2.json": server, "devices/stick-0.json": opens,
			"devices/new.json": `{ "version": 2 }`,
		}[file]
		story.device.Write(file, content)
		story.look()
		said := story.look()
		begun := story.device.Git("for-each-ref", shared) != ""
		if begun == awaits || (len(said) > 0) != awaits {
			t.Errorf("with %s it begins a history: %v, and says %v", file, begun, said)
		}
	}
}

// TestWhoSignsNothingStopsNoChange is two servers and two sticks, which have no key to sign
// with: they come and go as any file, and are not one device with two names.
func TestWhoSignsNothingStopsNoChange(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed")
	desk, bed := homes[0], homes[1]
	for file, content := range map[string]string{
		"devices/r2d2.json": server, "devices/stick-0.json": opens, "devices/stick-1.json": opens,
		"devices/web.json": strings.Replace(server, "192.0.2.7", "192.0.2.8", 1),
	} {
		desk.Write(file, content)
	}
	desk.means("two servers and two sticks")
	desk.keeps()
	bed.hears(desk)
	if !alike(desk, bed) || !bed.is("devices/web.json") {
		t.Fatal("the servers and the sticks did not arrive")
	}
	bed.keeps()
	bed.Delete("devices/r2d2.json")
	bed.means("a server less")
	bed.keeps()
	desk.hears(bed)
	if !alike(desk, bed) || desk.is("devices/r2d2.json") {
		t.Fatal("a server that goes does not go everywhere")
	}
}

// TestAnEditStaysUnderWhatComes is a try that the machine does not keep yet.
func TestAnEditStaysUnderWhatComes(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed")
	desk, bed := homes[0], homes[1]
	bed.edits(person, "k5 = 5", "k5 = trying")
	bed.looks()
	desk.edits(person, "k1 = 1", "k1 = 10")
	desk.keeps()
	said := bed.hears(desk)
	if len(said) != 1 || said[0].Kind != notice.Waits || !bed.holds(person, "k1 = 10") ||
		!bed.holds(person, "k5 = trying") {
		t.Fatalf("they are not together: %+v\n%s", said, bed.Read(person))
	}
	if said = bed.looks(); len(said) != 1 || said[0].Kind != notice.Waits {
		t.Fatalf("the next look says %+v", said)
	}
	if given := bed.Git("show", shared+":"+person); strings.Contains(given, "trying") {
		t.Fatal("the try is given to the others")
	}

	bed.edits(person, "k1 = 10", "k1 = mine")
	bed.looks()
	desk.edits(person, "k1 = 10", "k1 = 11")
	desk.keeps()
	if said = bed.hears(desk); len(said) != 2 || said[1].Kind != notice.Clash ||
		!bed.holds(person, "k1 = mine") {
		t.Fatalf("an edit of the same line: %+v", said)
	}
	bed.Git("restore", ".")
	bed.looks()
	if bed.looks(); !alike(desk, bed) {
		t.Fatal("once given up, the change does not come")
	}
}

// TestOnlyWhatFitsIsTaken is a change with which a machine does not evaluate, one with no
// machine of ours, and one that nobody can judge now.
func TestOnlyWhatFitsIsTaken(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed")
	desk, bed := homes[0], homes[1]
	before := bed.Git("rev-parse", shared)
	refuses := func(kind notice.Kind, text string) {
		t.Helper()

		said := bed.looks()
		if len(said) != 1 || said[0].Kind != kind || said[0].Text != text ||
			bed.Git("rev-parse", shared) != before {
			t.Fatalf("it says %+v, not %s", said, text)
		}
	}

	desk.Write("hosts/desk/host.nix", "BROKEN\n")
	desk.tells(bed, desk.signs(before))
	refuses(notice.Broken, "A change of desk is not taken yet: desk does not evaluate: why")

	desk.Git("restore", ".")
	desk.Delete("hosts/bed")
	desk.tells(bed, desk.signs(before))
	refuses(notice.Broken, "A change of desk is not taken yet: it has no machine bed")

	desk.Git("restore", ".")
	desk.Write("devices/newer.json", strings.Replace(presents(t, desk.Key), "1\n}", "2\n}", 1))
	desk.tells(bed, desk.signs(before))
	refuses(notice.Broken, "A change of desk is not taken yet: devices/newer.json has version 2: "+
		"this monadOS does not know its version: update this machine first")

	desk.Delete("devices/newer.json")
	object := desk.Git("hash-object", "-w", filepath.Join(desk.Folder, "flake.nix"))
	desk.Git("update-index", "--add", "--cacheinfo", "120000,"+object+",people/link")
	desk.tells(bed, desk.recorded(desk.Git("write-tree"), before))
	desk.Git("read-tree", "HEAD")
	refuses(notice.Broken, "A change of desk is not taken yet: people/link: it is a link, or a "+
		"folder with a Git history of its own")

	for _, file := range []string{
		"copied", "copied/flake.nix", "devices/.monad-folder-x.json",
		"hosts/.monad-folder-x/host.nix",
	} {
		desk.Git("update-index", "--add", "--cacheinfo", "100644,"+object+","+file)
		desk.tells(bed, desk.recorded(desk.Git("write-tree"), before))
		desk.Git("read-tree", "HEAD")
		refuses(
			notice.Broken,
			"A change of desk is not taken yet: "+file+": no device gives a file of that name",
		)
	}

	desk.edits(person, "k1 = 1", "k1 = 9")
	desk.keeps()
	desk.tells(bed, shared)
	bed.stand.offline = true
	refuses(
		notice.Unjudged,
		"A change of desk is not taken yet: cannot be judged without a network",
	)
	bed.stand.offline = false
	if bed.looks(); !alike(desk, bed) {
		t.Fatal("with the network it does not come")
	}
}

// TestAPutOutIsHeardWhateverComesWithIt is bed, which puts a device out in a change that desk
// cannot take whole: with a file where a large one of desk is, or without the machine of desk. The
// device is out on
// desk at once, and the rest waits.
func TestAPutOutIsHeardWhateverComesWithIt(t *testing.T) {
	t.Parallel()

	for what, breaks := range map[string]func(desk, bed *home){
		"a large file": func(desk, bed *home) {
			desk.grows(film, 1<<40)
			bed.Write(film, "small\n")
		},
		"no machine": func(_, bed *home) { bed.Delete("hosts/desk") },
	} {
		homes := house(t, "desk", "bed", "thief")
		desk, bed, stolen := homes[0], homes[1], homes[2]
		breaks(desk, bed)
		bed.edits(person, "k2 = 2", "k2 = bed")
		bed.goes()
		bed.puts(stolen)
		desk.hears(bed)
		if desk.is("devices/thief.json") || desk.holds(person, "k2 = bed") {
			t.Fatalf("%s: the thief is in on desk %v, which holds\n%s", what,
				desk.is("devices/thief.json"), desk.Read(person))
		}
		stolen.edits(person, "k1 = 1", "k1 = thief")
		stolen.goes()
		if said := desk.hears(stolen); desk.holds(person, "k1 = thief") {
			t.Fatalf("%s: desk takes what the thief wrote, and says %+v", what, said)
		}
	}
}

// TestTheWordOfAThiefThatDoesNotFitGoesWithIt is one that breaks a machine on purpose, and by the
// same
// change lets a guest in and puts sofa out: once it is out, all that it said is undone.
func TestTheWordOfAThiefThatDoesNotFitGoesWithIt(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed", "sofa", "thief")
	desk, bed, stolen := homes[0], homes[1], homes[3]
	stolen.Write("devices/guest.json", presents(t, trial.New(t).Key))
	stolen.Delete("devices/sofa.json")
	stolen.Write("hosts/bed/host.nix", "BROKEN\n")
	stolen.tells(bed, stolen.signs(shared))
	bed.looks()
	if !bed.is("devices/guest.json") || bed.is("devices/sofa.json") {
		t.Fatal("bed does not hear the thief: the test tries nothing")
	}
	desk.puts(stolen)
	bed.hears(desk)
	bed.looks()
	if bed.is("devices/thief.json") || bed.is("devices/guest.json") ||
		!bed.is("devices/sofa.json") {
		t.Fatalf("the thief is in %v, its guest %v, sofa %v", bed.is("devices/thief.json"),
			bed.is("devices/guest.json"), bed.is("devices/sofa.json"))
	}
}

// TestTheSameLineIsAskedAndHoldsNothing is one line written apart: each keeps its own, and
// both go on.
func TestTheSameLineIsAskedAndHoldsNothing(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed")
	desk, bed := homes[0], homes[1]
	desk.edits(person, "k3 = 3", "k3 = 30")
	bed.edits(person, "k3 = 3", "k3 = 33")
	desk.keeps()
	bed.keeps()
	for _, pair := range [][2]*home{{desk, bed}, {bed, desk}} {
		said := pair[0].hears(pair[1])
		if len(said) != 1 || said[0].Kind != notice.Clash || len(said[0].Files) != 1 ||
			said[0].Files[0] != person {
			t.Fatalf("%s says %+v", pair[0].name, said)
		}
	}
	bed.edits(person, "k5 = 5", "k5 = 55")
	bed.stand.kept = "nothing"
	bed.looks()
	if said := bed.looks(); len(said) != 2 || said[0].Kind != notice.Waits {
		t.Fatalf("an edit under a clash says %+v", said)
	}
	if !desk.holds(person, "k3 = 30") || !bed.holds(person, "k3 = 33") {
		t.Fatal("one lost its own")
	}
}

// TestTheWordsOfTheOwnerStay is a commit by hand that waits for the switch while another
// change comes, and the same work done in two steps here and in one there.
func TestTheWordsOfTheOwnerStay(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed")
	desk, bed := homes[0], homes[1]
	bed.edits(person, "k5 = 5", "k5 = 55")
	bed.means("because of the light")
	bed.looks()
	desk.edits(person, "k1 = 1", "k1 = 9")
	desk.keeps()
	if bed.hears(desk); bed.holds(person, "k1 = 9") {
		t.Fatal("a change comes over a commit that waits")
	}
	bed.switches()
	bed.looks()
	bed.keeps()
	desk.hears(bed)
	desk.keeps()

	desk.edits(person, "k2 = 2", "k2 = 20")
	desk.means("a first step")
	desk.edits(person, "k3 = 3", "k3 = 30")
	desk.means("a second step")
	desk.keeps()
	bed.edits(person, "k2 = 2", "k2 = 20")
	bed.edits(person, "k3 = 3", "k3 = 30")
	bed.means("one step")
	bed.keeps()
	for range 2 {
		bed.hears(desk)
		desk.hears(bed)
	}
	words := bed.Git("log", "--format=%s", shared)
	for _, why := range []string{
		"because of the light", "a first step", "a second step", "one step",
	} {
		if !alike(desk, bed) || !strings.Contains(words, why) {
			t.Fatalf("%q is lost:\n%s", why, words)
		}
	}
}

// TestTwoChangesMeet is one on each device at once, then two joins of the same two.
func TestTwoChangesMeet(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed")
	desk, bed := homes[0], homes[1]
	desk.edits(person, "k1 = 1", "k1 = 9")
	bed.edits(person, "k5 = 5", "k5 = 7")
	desk.keeps()
	bed.keeps()

	first := bed.Git("rev-parse", shared)
	bed.hears(desk)
	desk.Git("fetch", "--quiet", bed.State+"/history", first+":refs/devices/bed")
	desk.looks()
	if alike(desk, bed) {
		t.Fatal("the two joins are one already: the test tries nothing")
	}
	desk.tells(bed, shared)
	bed.tells(desk, shared)
	desk.looks()
	bed.looks()
	if !alike(desk, bed) || !bed.holds(person, "k1 = 9") || !desk.holds(person, "k5 = 7") {
		t.Fatalf("they are not alike:\n%s\n%s", desk.Read(person), bed.Read(person))
	}
}

// borrows puts the state of one change under the signature of another.
func borrows(t *testing.T, thief *home, honest, evil string) string {
	t.Helper()

	said := strings.Replace(thief.Git("cat-file", "commit", honest),
		thief.Git("rev-parse", honest+"^{tree}"), thief.Git("rev-parse", evil+"^{tree}"), 1)
	file := filepath.Join(t.TempDir(), "change")
	if err := os.WriteFile(file, []byte(said+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	return thief.Git("hash-object", "-t", "commit", "-w", file)
}
