// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:cyclop,gocognit,goconst,maintidx // Names and fixtures are the specification.
package look_test

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/device"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/look"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/notice"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/trial"
)

const (
	lost     = "devices/lost.json"
	lostHost = "hosts/lost/host.nix"
)

// TestADevicePutOutByItsOwnerStaysOut is one that has not heard and goes on, and one that acts
// first: it puts the third out, and lets a guest in. What the owner is writing stays.
func TestADevicePutOutByItsOwnerStaysOut(t *testing.T) {
	t.Parallel()

	for _, first := range []bool{false, true} {
		homes := house(t, "desk", "bed", "lost")
		desk, bed, gone := homes[0], homes[1], homes[2]
		acts := func() {
			gone.lets(enter(t, trial.New(t), "friend"))
			gone.edits("flake.nix", "{ }", "{ evil }")
			gone.keeps()
			gone.puts(bed)
			bed.hears(gone)
		}
		if first {
			acts()
		}
		desk.Write("notes", "half a word\n")
		change, err := desk.one.PutsOut(t.Context(), parts(loss(), false))
		if err != nil || desk.Git("log", "-1", "--format=%H %an: %s", shared) !=
			change+" desk: desk puts lost out" {
			t.Fatalf("it goes out by %s: %v", change, err)
		}
		if !first {
			acts()
		}
		for range 3 {
			bed.hears(gone, desk)
			desk.hears(gone, bed)
			gone.hears(bed, desk)
		}
		for _, home := range []*home{desk, bed} {
			if home.is(lost) || home.is(friend) || home.is(lostHost) ||
				!home.is("devices/bed.json") || home.holds("flake.nix", "evil") ||
				!home.holds(person, "without its key") {
				t.Errorf("first %t: %s holds\n%s", first, home.name, home.Git("ls-tree", "-r",
					"--name-only", shared))
			}
			went, wentErr := home.one.Went(t.Context(), "lost")
			if wentErr != nil || went != change {
				t.Errorf("first %t: by %s it went by %s: %v", first, home.name, went, wentErr)
			}
		}
		if desk.Read("notes") != "half a word\n" {
			t.Errorf("first %t: what the owner writes is lost", first)
		}
	}
}

// TestAPutOutEndsTheQuestionOfTwo is two that put each other out, where the word of one is in: the
// owner puts out the one that is not theirs, whether it is still in the folder or went already, and
// is asked no more.
func TestAPutOutEndsTheQuestionOfTwo(t *testing.T) {
	t.Parallel()

	for _, stolen := range []string{"desk", "sofa"} {
		homes := house(t, "desk", "bed", "sofa")
		desk, bed, sofa := homes[0], homes[1], homes[2]
		asks := func() bool {
			return slices.ContainsFunc(bed.looks(), func(one notice.Notice) bool {
				return one.Kind == notice.Clash
			})
		}
		sofa.puts(desk)
		desk.puts(sofa)
		bed.hears(desk, sofa)
		bed.goes()
		if !asks() || !bed.is(device.Place("desk")) || bed.is(device.Place("sofa")) {
			t.Fatal("it asks nothing, or sofa came first: the test tries nothing")
		}
		for range 2 {
			bed.expels(stolen)
			bed.goes()
			if asks() {
				t.Errorf("once %s is out it still asks: %q", stolen, says(bed.looks()))
			}
		}
		if bed.is(device.Place("desk")) != (stolen == "sofa") || bed.is(device.Place("sofa")) {
			t.Errorf("once %s is out, desk is in %v, sofa %v", stolen,
				bed.is(device.Place("desk")), bed.is(device.Place("sofa")))
		}
		_, err := bed.one.PutsOut(t.Context(), &look.Parting{
			Files: map[string][]byte{"notes": []byte("no name of Git\n")}, Name: "old pc",
		})
		if err != nil {
			t.Errorf("one that never gave anything does not go: %v", err)
		}
	}
}

// TestAThiefStopsNoPutOutOfItself is one whose last change holds more than is read, and two that
// put each other out, of which one gave more than a look reads at once, or may hold: it goes out,
// and what it gave stays until it can be read.
func TestAThiefStopsNoPutOutOfItself(t *testing.T) {
	t.Parallel()

	homes := house(t, "bed", "sofa")
	homes[1].tells(homes[0], homes[1].crowds(0, 1100))
	homes[0].looks()
	homes[0].expels("sofa")
	homes[0].expels("sofa")
	if homes[0].is(device.Place("sofa")) {
		t.Error("it is in")
	}
	for name, limits := range map[string]look.Limits{
		"more than is read": {Hold: 50_000, Read: 1, Told: 5_000},
		"more than it may":  {Hold: 1, Read: 10_000, Told: 5_000},
	} {
		homes = house(t, "desk", "bed", "sofa")
		desk, bed, sofa := homes[0], homes[1], homes[2]
		sofa.puts(desk)
		for _, word := range []string{"one", "two", "three"} {
			sofa.Write("notes", word+"\n")
			sofa.keeps()
		}
		desk.puts(sofa)
		bed.hears(desk)
		bed.goes()
		sofa.tells(bed, shared)
		whole := bed.one.Limits
		for _, limit := range []look.Limits{limits, whole} {
			bed.one.Limits = limit
			bed.expels("sofa")
			if isThere := bed.Git("for-each-ref", "refs/devices/sofa") != ""; isThere !=
				(limit == limits) {
				t.Errorf("%s: with %+v what sofa gave is there, %v", name, limit, isThere)
			}
		}
	}
}

// TestAPutOutReadsNoPileOfAThief is a rival whose last change holds more files than a folder may:
// no look reads it, as it could take all the memory, and no put-out does.
func TestAPutOutReadsNoPileOfAThief(t *testing.T) {
	t.Parallel()

	const most = 10_000

	homes := house(t, "desk", "bed", "sofa")
	desk, bed, sofa := homes[0], homes[1], homes[2]
	sofa.puts(desk)
	desk.puts(sofa)
	bed.hears(desk)
	bed.goes()
	blob := sofa.Git("rev-parse", shared+":flake.nix")
	files := make([]string, 0, most+1)
	for place := range most + 1 {
		files = append(files, fmt.Sprintf("100644 blob %s\t%05d", blob, place))
	}
	pile := sofa.Git("ls-tree", shared) + "\n040000 tree " +
		sofa.mktree(strings.Join(files, "\n")) + "\tpile"
	sofa.tells(bed, sofa.recorded(sofa.mktree(pile), shared))
	bed.expels("sofa")
	if bed.is(device.Place("sofa")) || bed.Git("for-each-ref", "refs/devices/sofa") == "" {
		t.Error("it is in, or the pile was read")
	}
}

// TestAPutOutLosesNoWorkOfOthers is a device that alone brought what another wrote, and whom that
// one put out, and none of it came yet. Both come later, though the owner puts out the one that
// brought them, in the folder still or out, once or twice. A question on lines is still asked.
func TestAPutOutLosesNoWorkOfOthers(t *testing.T) {
	t.Parallel()

	waits := func(bed, sofa *home) {
		bed.waits()
		bed.hears(sofa)
	}
	cannotJudge := func(bed, sofa *home) {
		bed.stand.ill = true
		bed.hears(sofa)
	}
	for name, story := range map[string]struct {
		before      func(bed, sofa *home)
		isOut, asks bool
	}{
		"a commit by hand waits":                {before: waits},
		"a commit by hand waits, and it is out": {before: waits, isOut: true},
		"nothing can be judged":                 {before: cannotJudge},
		"nothing can be judged, and it is out":  {before: cannotJudge, isOut: true},
		"no look came since": {isOut: true, before: func(bed, sofa *home) {
			sofa.tells(bed, shared)
		}},
		"a question on lines": {isOut: true, asks: true, before: func(bed, sofa *home) {
			bed.edits(person, "k3 = 3", "k3 = bed")
			bed.keeps()
			bed.hears(sofa)
		}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			homes := house(t, "desk", "bed", "lamp", "sofa", "thief")
			desk, bed, lamp, sofa, thief := homes[0], homes[1], homes[2], homes[3], homes[4]
			lamp.edits(person, "k3 = 3", "k3 = lamp")
			lamp.puts(thief)
			sofa.hears(lamp)
			sofa.keeps()
			if story.isOut {
				desk.puts(sofa)
				bed.hears(desk)
				bed.keeps()
			}
			story.before(bed, sofa)
			bed.expels("sofa")
			bed.expels("sofa")
			bed.stand.ill = false
			bed.goes()
			bed.goes()
			isIn := bed.holds(person, "k3 = lamp")
			if bed.is(device.Place("sofa")) || bed.is(device.Place("thief")) ||
				isIn == story.asks || (bed.asked() != nil) != story.asks {
				t.Errorf("sofa is in %v, the thief %v, what lamp wrote %v: it asks %+v",
					bed.is(device.Place("sofa")), bed.is(device.Place("thief")), isIn, bed.asked())
			}
		})
	}
}

// TestWentIsOfADeviceThatIsOut is one that is in, one that came back, and one that never was.
func TestWentIsOfADeviceThatIsOut(t *testing.T) {
	t.Parallel()

	desk := house(t, "desk", "lost")[0]
	went := func(name, want string) {
		t.Helper()

		if change, err := desk.one.Went(t.Context(), name); err != nil || change != want {
			t.Fatalf("%s went by %q, not %q: %v", name, change, want, err)
		}
	}
	went("lost", "")
	went("friend", "")
	change, err := desk.one.PutsOut(t.Context(), parts(loss(), false))
	if err != nil {
		t.Fatal(err)
	}
	desk.edits("flake.nix", "{ }", "{ more }")
	desk.keeps()
	went("lost", change)
	if err = desk.one.Lets(t.Context(), arriving("lost", trial.New(t).Key)); err != nil {
		t.Fatal(err)
	}
	went("lost", "")
}

// TestADeviceDoesNotHideThatItWrote is one that says of itself that it is a stick, then goes.
func TestADeviceDoesNotHideThatItWrote(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "lost")
	desk, gone := homes[0], homes[1]
	wrote := func(name string, want ...string) {
		t.Helper()

		said, err := desk.one.Versions(t.Context(), name)
		var keys []string
		for _, content := range said {
			signs, others := device.Keys(content)
			keys = append(keys, append(others, signs)...)
		}
		slices.Sort(keys)
		if err != nil || !slices.Equal(keys, want) {
			t.Fatalf("%s says %q: %v", name, keys, err)
		}
	}
	wrote("friend")
	wrote("lost", gone.Key)
	gone.Write(lost, `{"opens":"age1pq1lost","version":1}`)
	gone.tells(desk, gone.signs(shared))
	desk.looks()
	if !desk.holds(lost, "opens") {
		t.Fatal("desk does not take it: the test tries nothing")
	}
	wrote("lost", "", "age1pq1lost", gone.Key)
	if _, err := desk.one.PutsOut(t.Context(), parts(loss(), false)); err != nil {
		t.Fatal(err)
	}
	wrote("lost", "", "age1pq1lost", gone.Key)
}

// TestAPutOutThatCannotBeChangesNothing is each state of the folder that takes no word, with a
// history and without.
func TestAPutOutThatCannotBeChangesNothing(t *testing.T) {
	t.Parallel()

	for _, makes := range []func(t *testing.T) *home{three, newcomer} {
		for want, does := range map[string]func(desk *home){
			"cannot be judged without a network": func(desk *home) { desk.stand.offline = true },
			"bed does not evaluate":              func(desk *home) { desk.stand.worse = true },
			"git switch folder": func(desk *home) {
				desk.Git("switch", "--quiet", "--create", "try")
			},
			"notes/key": func(desk *home) { desk.Write("notes/key", "AGE-SECRET-KEY-1ABC\n") },
		} {
			desk := makes(t)
			does(desk)
			before := desk.all()
			_, err := desk.one.PutsOut(t.Context(), parts(loss(), false))
			if stays, isStay := errors.AsType[*look.StayError](err); !isStay ||
				!strings.Contains(stays.Why, want) {
				t.Errorf("wanted %q, it says %v", want, err)
			}
			if after := desk.all(); !maps.Equal(before, after) {
				t.Errorf("after %q the folder holds %v", want, after)
			}
		}
	}

	desk := three(t)
	desk.edits(person, "k1 = 1", "k1 = 10")
	_, err := desk.one.PutsOut(t.Context(), parts(loss(), false))
	if err == nil || !strings.HasPrefix(err.Error(), "you are writing in "+person+
		" too, and no switch before this may keep it") ||
		!desk.is(lost) || !desk.holds(person, "k1 = 10") {
		t.Errorf("under an edit of the same file it says %v", err)
	}
}

// TestOnceItWasOfSomeoneElseADeviceGoesAnyway is each thing that a thief may have written to
// stay, with a history and without: the word that someone else had it changes what the other did
// not.
func TestOnceItWasOfSomeoneElseADeviceGoesAnyway(t *testing.T) {
	t.Parallel()

	for _, makes := range []func(t *testing.T) *home{three, newcomer} {
		for want, does := range map[string]func(nix *machines){
			"the folder does not evaluate: " + lost + " is needed": func(nix *machines) {
				nix.needs = lost
			},
			"cannot be judged without a network": func(nix *machines) { nix.offline = true },
			"bed cannot be judged now: why":      func(nix *machines) { nix.ill = true },
			"the folder cannot be judged now: Nix did not end in 200ms": func(nix *machines) {
				nix.endless = true
			},
		} {
			desk := makes(t)
			desk.one.Limits.Wait = 200 * time.Millisecond
			does(desk.stand)
			_, err := desk.one.PutsOut(t.Context(), parts(loss(), false))
			stays, isStay := errors.AsType[*look.StayError](err)
			isLater := desk.stand.offline || desk.stand.ill
			if !isStay || stays.IsLater != isLater || stays.IsWrong == isLater ||
				stays.Why != want || !desk.is(lost) {
				t.Errorf("wanted %q, it says %v", want, err)
			}
			_, err = desk.one.PutsOut(t.Context(), parts(loss(), true))
			if err != nil || desk.is(lost) || desk.is(lostHost) ||
				!desk.holds(person, "without its key") {
				t.Errorf("%q: it stays in: %v", want, err)
			}
		}
	}
}

// TestTheOthersTakeAPutOutWithTheFolderThatItsOwnerChose is a thief whose flake.nix needs their
// PC, on the two others. The word of the first is nothing that bed can run, so bed takes it with
// the folder that the owner says yes to.
func TestTheOthersTakeAPutOutWithTheFolderThatItsOwnerChose(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed", "lost")
	desk, bed, gone := homes[0], homes[1], homes[2]
	gone.Write("flake.nix", "NEEDS "+lost+"\n")
	change := gone.signs(shared)
	for _, home := range []*home{desk, bed} {
		gone.tells(home, change)
		home.looks()
	}
	if _, err := desk.one.PutsOut(t.Context(), parts(loss(), true)); err != nil {
		t.Fatal(err)
	}
	said := says(bed.hears(desk))
	if !bed.is(lost) || !bed.holds("flake.nix", "NEEDS") {
		t.Fatal("bed takes a folder of which nothing can be made")
	}
	bed.shuts("lost")
	want := "desk put lost out of your folder, so this machine gives it nothing more. It leaves " +
		"the folder here once that change comes in. Until then what it writes may still come in: " +
		"type no nh os switch before. If lost is yours, put out the one that is not: type sudo " +
		"monad-folder put-out, and its name."
	if !slices.Contains(said, want) {
		t.Errorf("bed says %q", said)
	}
	ground, err := desk.one.Ground(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	tree, err := desk.one.History.With(t.Context(), ground.Here,
		map[string][]byte{"flake.nix": []byte("{ }\n")})
	if err == nil {
		err = desk.one.Becomes(t.Context(), &look.Approval{
			Ground: *ground, State: tree, Subject: "desk keeps the folder", Whole: true,
		})
	}
	if err != nil {
		t.Fatal(err)
	}
	said = says(bed.hears(desk))
	if bed.is(lost) || bed.is(lostHost) || bed.holds("flake.nix", "NEEDS") {
		t.Fatalf("bed holds %s and says %q", bed.Git("ls-tree", "-r", "--name-only", shared), said)
	}
	bed.shuts()
}

// TestACutLeavesTheRestToTheSameWord pulls the plug before each step of a put-out in a folder
// with no history: the next one ends the work, and an edit made meanwhile stays.
func TestACutLeavesTheRestToTheSameWord(t *testing.T) {
	t.Parallel()

	const left = ".gitignore devices/desk.json flake.lock flake.nix hosts/bed/host.nix " +
		"hosts/desk/host.nix " + person

	for cut, whole := 0, false; !whole; cut++ {
		desk := newcomer(t)
		step := 0
		desk.one.Step = func() error {
			step++
			if step > cut {
				return errCut
			}

			return nil
		}
		_, err := desk.one.PutsOut(t.Context(), parts(loss(), false))
		desk.one.Step = nil
		if whole = err == nil; !whole {
			if !errors.Is(err, errCut) || !desk.is(lost) {
				t.Fatalf("cut at %d, the next word finds no device: %v", cut, err)
			}
			_, err = desk.one.PutsOut(t.Context(), parts(loss(), false))
		}
		if files := strings.Join(slices.Sorted(maps.Keys(desk.all())), " "); err != nil ||
			files != left || desk.is("hosts/lost") {
			t.Fatalf("cut at %d, the folder holds %s: %v", cut, files, err)
		}
	}

	const aaron = "people/aaron/person.nix"

	desk, files := newcomer(t), loss()
	desk.Write(aaron, "aaron\n")
	files[aaron] = []byte("aaron, without his key\n")
	desk.one.Step = func() error {
		desk.edits(person, "k1 = 1", "k1 = 10")
		desk.one.Step = nil

		return nil
	}
	_, err := desk.one.PutsOut(t.Context(), parts(files, false))
	if err == nil || !desk.holds(person, "k1 = 10") || desk.Read(aaron) != "aaron\n" ||
		!desk.is(lost) || !desk.is(lostHost) || desk.left() != "" {
		t.Fatalf("an edit at that moment leaves %v: %v", desk.all(), err)
	}
}

// TestAFileOfAnotherDeviceHoldsBackNoPutOut is a device that gives a file which would stop each
// later look, as one with a private key or in a folder whose name is no text, and goes out after.
func TestAFileOfAnotherDeviceHoldsBackNoPutOut(t *testing.T) {
	t.Parallel()

	for file, given := range map[string]struct{ content, why string }{
		"notes/a": {
			content: "\x00\n-----BEGIN PRIVATE KEY-----\n",
			why:     "it holds a private key: notes/a",
		},
		"notes/\xff/a": {
			content: "words\n",
			why:     "the folder does not read whole: readdir notes/\ufffd: invalid argument",
		},
	} {
		homes := house(t, "desk", "bed", "sofa")
		desk, bed, sofa := homes[0], homes[1], homes[2]
		tree, err := sofa.one.History.With(t.Context(), shared, map[string][]byte{
			file: []byte(given.content),
		})
		if err != nil {
			t.Fatal(err)
		}
		sofa.tells(bed, sofa.recorded(tree, shared))
		said := bed.looks()
		if len(said) != 1 || bed.is(file) || said[0].Text !=
			"A change of sofa is not taken yet: "+given.why {
			t.Fatalf("bed says %+v", said)
		}
		kept, err := os.ReadFile(filepath.Join(bed.State, "looked.json"))
		if err != nil || !strings.Contains(string(kept), given.why[:20]) {
			t.Errorf("each look works it out again: %v, %s", err, kept)
		}
		desk.puts(sofa)
		if said = bed.hears(desk); bed.is("devices/sofa.json") {
			t.Fatalf("sofa is still in, and bed says %+v", said)
		}
	}
}

// expels is the word of the owner that puts a device out with its machine, whatever the folder
// makes without it.
func (home *home) expels(name string) {
	home.tb.Helper()

	_, err := home.one.PutsOut(home.tb.Context(), &look.Parting{
		Anyway: true, Name: name, Files: map[string][]byte{
			device.Place(name): nil, "hosts/" + name + "/host.nix": nil,
		},
	})
	if err != nil {
		home.tb.Fatalf("%s: %s does not go out: %v", home.name, name, err)
	}
}

// parts is the word that puts the lost one out with these files.
func parts(files map[string][]byte, anyway bool) *look.Parting {
	return &look.Parting{Anyway: anyway, Files: files, Name: "lost"}
}

// loss is what the word of the owner takes away: a device, its machine, and a key.
func loss() map[string][]byte {
	return map[string][]byte{lost: nil, lostHost: nil, person: []byte("alice, without its key\n")}
}

// all is each file of the folder that is of its owner: a cut leaves drafts, which no state holds.
func (home *home) all() map[string]string {
	home.tb.Helper()

	all := make(map[string]string)
	err := filepath.WalkDir(home.Folder, func(file string, entry os.DirEntry, err error) error {
		name, relErr := filepath.Rel(home.Folder, file)
		if err == nil && relErr == nil && entry.Type().IsRegular() && name != ".git" &&
			!strings.HasPrefix(entry.Name(), ".monad-folder-") {
			all[name] = home.Read(name)
		}

		return errors.Join(err, relErr)
	})
	if err != nil {
		home.tb.Fatal(err)
	}

	return all
}

// newcomer is a new machine with the folder of a desk and the name of it, and no history: the
// third device is out of its folder, and one is lost.
func newcomer(t *testing.T) *home {
	t.Helper()

	alone := enter(t, trial.New(t), "desk")
	for file, content := range three(t).all() {
		alone.Write(file, content)
	}
	alone.Delete("devices/bed.json")
	alone.Write("devices/desk.json", presents(t, alone.Key))
	alone.switches()
	alone.looks()

	return alone
}

// three is the desk of a house where one device is lost.
func three(t *testing.T) *home {
	t.Helper()

	return house(t, "desk", "bed", "lost")[0]
}
