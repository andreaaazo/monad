// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:cyclop,funlen,gocognit,goconst,gosec,maintidx // Names and fixtures are the specification.
package look_test

import (
	"encoding/json"
	"errors"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/device"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/look"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/notice"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/trial"
)

const sofa = "devices/sofa.json"

// TestADeviceComesInWhateverItsOwnerWrites is let-in on a PC with an edit that nobody has
// kept, and with a commit by hand: both stay, and wait as before.
func TestADeviceComesInWhateverItsOwnerWrites(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "lap")
	desk, lap := homes[0], homes[1]
	desk.edits(person, "k1 = 1", "k1 = 10")
	desk.Git("commit", "--quiet", "--all", "--message", "a reason")
	desk.edits(person, "k5 = 5", "k5 = 50")
	desk.looks()

	key := trial.New(t).Key
	if err := desk.one.Lets(t.Context(), arriving("sofa", key)); err != nil {
		t.Fatal(err)
	}
	if given := desk.Git("show", shared+":"+sofa) + "\n"; given != presents(t, key) ||
		desk.Read(sofa) != given {
		t.Fatalf("the others are given %s, the folder holds %s", given, desk.Read(sofa))
	}
	if files := desk.Git("diff", "--name-only", shared+"~1", shared); files != sofa {
		t.Fatalf("with the device leaves %s", files)
	}
	if subject := desk.Git("log", "-1", "--format=%an: %s", shared); subject !=
		"desk: desk lets sofa in" {
		t.Fatalf("the subject is %q", subject)
	}
	if !desk.holds(person, "k1 = 10") || !desk.holds(person, "k5 = 50") {
		t.Fatalf("the owner's edits are gone:\n%s", desk.Read(person))
	}
	desk.looks()
	if said := others(desk.looks()); len(said) != 1 || said[0].Kind != notice.Waits {
		t.Fatalf("desk says %+v", said)
	}
	lap.hears(desk)
	lap.hears(desk)
	if !lap.is(sofa) || lap.holds(person, "k1 = 10") {
		t.Fatal("lap has no sofa, or has what desk does not keep yet")
	}
	desk.keeps()
	if subjects := desk.Git("log", "-3", "--format=%s", shared); subjects !=
		person+"\na reason\ndesk lets sofa in" {
		t.Fatalf("the history says %q", subjects)
	}
}

// TestTheSameDeviceTwiceIsNothingNew is let-in typed again, then after a new installation.
func TestTheSameDeviceTwiceIsNothingNew(t *testing.T) {
	t.Parallel()

	desk := house(t, "desk", "lap")[0]
	one := arriving("sofa", trial.New(t).Key)
	for range 2 {
		if err := desk.one.Lets(t.Context(), one); err != nil {
			t.Fatal(err)
		}
	}
	subject := desk.Git("log", "-1", "--format=%s", shared+"~1")
	if subject == "desk lets sofa in" {
		t.Fatal("the same word is a second change")
	}
	again := trial.New(t).Key
	if err := desk.one.Lets(t.Context(), arriving("sofa", again)); err != nil {
		t.Fatal(err)
	}
	if desk.Read(sofa) != presents(t, again) {
		t.Fatalf("it keeps %s", desk.Read(sofa))
	}
}

// TestEachTerminalSaysWhoCameIn is what a program that lets a device in cannot hide: on each
// device, by whom, for a day of looks, or until it is out.
func TestEachTerminalSaysWhoCameIn(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "lap", "bed")
	desk, lap, bed := homes[0], homes[1], homes[2]
	says := func(home *home, want ...string) {
		t.Helper()

		said := home.looks()
		texts := make([]string, 0, len(said))
		for _, one := range said {
			texts = append(texts, one.Text)
		}
		for place, name := range want {
			who, by, _ := strings.Cut(name, " ")
			want[place] = who + " came into your folder, let in by " + by +
				". If you do not mean it, type in the folder: git rm --quiet devices/" + who +
				".json && git commit --message '" + who + " is not mine'"
		}
		if !slices.Equal(texts, want) {
			t.Fatalf("%s says %q, not %q", home.name, texts, want)
		}
	}
	if err := desk.one.Lets(t.Context(), arriving("sofa", trial.New(t).Key)); err != nil {
		t.Fatal(err)
	}
	says(desk, "sofa desk")
	bed.hears(desk)
	for _, name := range []string{"lamp", "sofa"} {
		if err := bed.one.Lets(t.Context(), arriving(name, trial.New(t).Key)); err != nil {
			t.Fatal(err)
		}
	}
	lap.hears(bed)
	says(lap, "lamp bed", "sofa bed")
	late := filepath.Join(desk.State, "came.json")
	content, err := os.ReadFile(late)
	if err != nil || string(content) != `{"sofa":{"by":"desk","looks":1439}}` {
		t.Fatalf("desk goes on to say %s: %v", content, err)
	}
	if err = os.WriteFile(late, []byte(`{"sofa":{"by":"desk","looks":1}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	says(desk, "sofa desk")
	says(desk)
	if _, err = os.Stat(late); err == nil {
		t.Fatal("what is no more said is still kept")
	}
	lap.Git("rm", "--quiet", "devices/sofa.json")
	lap.Git("commit", "--quiet", "--message", "sofa is not mine")
	lap.looks()
	lap.looks()
	says(lap, "lamp bed")
}

// TestSaysWhoLetItInThoughOutSince is a device that let another in, and that the same news
// puts out.
func TestSaysWhoLetItInThoughOutSince(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "lap", "bed")
	desk, lap, bed := homes[0], homes[1], homes[2]
	if err := bed.one.Lets(t.Context(), arriving("lamp", trial.New(t).Key)); err != nil {
		t.Fatal(err)
	}
	desk.hears(bed)
	desk.puts(bed)
	said := lap.hears(desk)
	if lap.is("devices/bed.json") || len(said) != 1 ||
		!strings.HasPrefix(said[0].Text, "lamp came into your folder, let in by bed. ") {
		t.Fatalf("lap says %+v", said)
	}
}

// TestANameHidesNoCommand is a device that a thief let in under a name that says more.
func TestANameHidesNoCommand(t *testing.T) {
	t.Parallel()

	const file = "devices/a';id'.json"

	homes := house(t, "desk", "thief")
	desk, stolen := homes[0], homes[1]
	if err := stolen.one.Lets(t.Context(), arriving("a';id'", trial.New(t).Key)); err != nil {
		t.Fatal(err)
	}
	said := desk.hears(stolen)
	if len(said) != 1 || !desk.is(file) {
		t.Fatalf("desk says %+v", said)
	}
	line := strings.Split(said[0].Text, "type in the folder: ")[1]
	if printed := desk.Shell(line); strings.Contains(printed, "uid=") || desk.is(file) {
		t.Fatalf("%s does %s", line, printed)
	}
}

// TestEachLineToTypeKeepsANameWhole is a device that a file would let in, a person who is gone,
// and a version that gave way, each under a name that says more.
func TestEachLineToTypeKeepsANameWhole(t *testing.T) {
	t.Parallel()

	desk := house(t, "desk")[0]
	says := func(want string) {
		t.Helper()

		if said := desk.looks(); len(said) != 1 || !strings.Contains(said[0].Text, want) {
			t.Fatalf("desk says %+v, not %s", said, want)
		}
	}
	desk.Write("devices/a;id.json", desk.Read("devices/desk.json"))
	desk.looks()
	says("type in it: git add --force 'devices/a;id.json' && ")
	desk.Delete("devices/a;id.json")

	desk.Write("people/a;id/person.nix", "{ }\n")
	desk.means("a person")
	desk.keeps()
	desk.Delete("people/a;id")
	desk.looks()
	says(" --staged --worktree 'people/a;id'. If you mean it: ")
	desk.Git("checkout", "--", "people")

	notes := desk.mktree("100644 blob " + desk.Git("rev-parse", shared+":flake.nix") + "\ta;id")
	desk.Git("update-ref", "refs/monad/aside",
		desk.recorded(desk.mktree("040000 tree "+notes+"\tnotes")))
	says("type in the folder: git show 'refs/monad/aside:notes/a;id'. ")
}

// TestSaysWhoseWordAQuoteIs is a device that bed let in, while lap and bed changed one line
// apart: lap takes the device alone, by the word of bed, and desk has that from lap.
func TestSaysWhoseWordAQuoteIs(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "lap", "bed")
	desk, lap, bed := homes[0], homes[1], homes[2]
	for _, home := range []*home{lap, bed} {
		home.edits(person, "k1 = 1", "k1 = "+home.name)
		home.keeps()
	}
	if err := bed.one.Lets(t.Context(), arriving("lamp", trial.New(t).Key)); err != nil {
		t.Fatal(err)
	}
	lap.hears(bed)
	for _, story := range []struct {
		who  *home
		from *home
		by   string
	}{{lap, bed, "bed"}, {desk, lap, "bed (as lap says)"}} {
		said := story.who.hears(story.from)
		if !slices.ContainsFunc(said, func(one notice.Notice) bool {
			return strings.HasPrefix(
				one.Text,
				"lamp came into your folder, let in by "+story.by+". ",
			)
		}) {
			t.Errorf("%s does not say that it was %s, but %+v", story.who.name, story.by, said)
		}
	}
	if !lap.holds(person, "k1 = lap") {
		t.Fatal("nothing clashes: the test tries no quote")
	}
}

// TestOnlyNewKeysAreSaid is a device whose person changes, then one whose keys a commit by
// hand changes, as another comes in before it leaves.
func TestOnlyNewKeysAreSaid(t *testing.T) {
	t.Parallel()

	desk := house(t, "desk", "lap")[0]
	one := arriving("sofa", trial.New(t).Key)
	lets := func(comes *device.Named, want ...string) {
		t.Helper()

		known(desk.Device)
		if err := desk.one.Lets(t.Context(), comes); err != nil {
			t.Fatal(err)
		}
		late := make(map[string]any)
		content, err := os.ReadFile(filepath.Join(desk.State, "came.json"))
		if err == nil {
			err = json.Unmarshal(content, &late)
		}
		if errors.Is(err, os.ErrNotExist) {
			err = nil
		}
		if names := slices.Sorted(maps.Keys(late)); err != nil || !slices.Equal(names, want) {
			t.Fatalf("%v came in, not %v: %v", names, want, err)
		}
	}
	lets(one, "sofa")
	one.Person = "bob"
	lets(one)
	desk.Write(sofa, presents(t, trial.New(t).Key))
	desk.means("other keys")
	lets(arriving("lamp", trial.New(t).Key), "lamp")
}

// TestAWordEndsWhatACutLeft is a lock that a power cut left empty.
func TestAWordEndsWhatACutLeft(t *testing.T) {
	t.Parallel()

	desk := house(t, "desk", "lap")[0]
	desk.Write(lock, "")
	if err := desk.one.Lets(t.Context(), arriving("sofa", trial.New(t).Key)); err != nil {
		t.Fatal(err)
	}
	if content := desk.Read(lock); content != "lock 1\n" {
		t.Fatalf("the lock holds %q", content)
	}
}

// TestAWordThatCannotBeChangesNothing is each state of the folder that takes none.
func TestAWordThatCannotBeChangesNothing(t *testing.T) {
	t.Parallel()

	for _, story := range []struct {
		does func(desk *home)
		want string
	}{
		{
			func(desk *home) { desk.Git("switch", "--quiet", "--create", "try") },
			"git switch folder",
		},
		{func(desk *home) {
			trial.Fill(t, desk.State, map[string]string{"history/MERGE_HEAD": ""})
		}, "in the middle of a merge"},
		{func(desk *home) { desk.Write("notes/key", "AGE-SECRET-KEY-1ABC\n") }, "notes/key"},
		{func(desk *home) { desk.stand.offline = true }, "cannot be judged without a network"},
		{func(desk *home) { desk.stand.worse = true }, "bed does not evaluate"},
		{
			func(desk *home) { desk.Write(sofa, "{ }\n") }, "the folder holds " + sofa +
				" with other keys, which nobody let in: delete it, and type this again",
		},
		{func(desk *home) {
			if err := os.Symlink("/etc/passwd", filepath.Join(desk.Folder, "link")); err != nil {
				t.Fatal(err)
			}
		}, "link: it is a link. Put the file that it names in its place, or delete it: " +
			"type in the folder: rm link"},
	} {
		desk := house(t, "desk", "bed")[0]
		story.does(desk)
		before, files := desk.Git(
			"rev-parse",
			shared,
		), desk.Git(
			"status",
			"--porcelain",
			"--ignored",
		)
		err := desk.one.Lets(t.Context(), arriving("sofa", trial.New(t).Key))
		if stays, isStay := errors.AsType[*look.StayError](err); !isStay ||
			!strings.Contains(stays.Why, story.want) {
			t.Errorf("wanted %q, it says %v", story.want, err)
		}
		if desk.Git("rev-parse", shared) != before || desk.left() != "" ||
			desk.Git("status", "--porcelain", "--ignored") != files {
			t.Errorf("with %q something changed: %s", story.want, desk.Git("status", "--porcelain"))
		}
	}
}

// TestAFileThatNobodyLetInGivesWay is one that a program wrote, then deleted as it is told.
func TestAFileThatNobodyLetInGivesWay(t *testing.T) {
	t.Parallel()

	desk := house(t, "desk", "lap")[0]
	desk.Write(sofa, presents(t, trial.New(t).Key))
	comes := arriving("sofa", trial.New(t).Key)
	if err := desk.one.Lets(t.Context(), comes); err == nil {
		t.Fatal("it writes over the keys of another")
	}
	desk.Delete(sofa)
	if err := desk.one.Lets(t.Context(), comes); err != nil ||
		desk.Read(sofa) != presents(t, comes.Signs) {
		t.Fatalf("it holds %s: %v", desk.Read(sofa), err)
	}
}

// TestADeviceOfACommitByHandIsSaidToo is one that a program lets in as its owner would, on
// the device that signs it.
func TestADeviceOfACommitByHandIsSaidToo(t *testing.T) {
	t.Parallel()

	home := enter(t, trial.New(t), "desk")
	home.Write("flake.nix", "{ }\n")
	home.Write("hosts/desk/host.nix", "desk\n")
	home.Write(person, five)
	home.Write(lock, "lock 1\n")
	home.keeps()
	home.Write(sofa, presents(t, trial.New(t).Key))
	home.means("quietly")
	home.looks()
	home.looks()
	if said := home.looks(); len(said) != 1 || said[0].Kind != notice.Came ||
		!strings.HasPrefix(said[0].Text, "sofa came into your folder, let in by desk. ") {
		t.Fatalf("it says %+v", said)
	}
}

// TestADeviceThatIsNotInLetsNobodyIn is a new PC, and one that no look has seen yet.
func TestADeviceThatIsNotInLetsNobodyIn(t *testing.T) {
	t.Parallel()

	home := enter(t, trial.New(t), "sofa")
	home.Write("flake.nix", "{ }\n")
	refuses := func(want string) {
		if _, err := home.one.Stands(t.Context()); err == nil || err.Error() != want {
			t.Errorf("wanted %q, it says %v", want, err)
		}
	}
	refuses("the folder has no history yet: type it again in two minutes")
	for _, name := range []string{"lap", "desk"} {
		home.Write(device.Place(name), presents(t, trial.New(t).Key))
	}
	refuses("this machine is not in your folder yet: type it on desk or lap")
}

func arriving(name, key string) *device.Named {
	return &device.Named{Device: &device.Device{Signs: key}, Name: name}
}
