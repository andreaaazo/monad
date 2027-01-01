// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:cyclop,gocognit,goconst,maintidx // Names and fixtures are the specification.
package look_test

import (
	"errors"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/look"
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
		change, err := desk.one.PutsOut(t.Context(), "lost", loss())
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
	change, err := desk.one.PutsOut(t.Context(), "lost", loss())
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

// TestSaysWhatADeviceChanged is all that one wrote and that stays, also where another wrote
// since, but not what it only carried from others.
func TestSaysWhatADeviceChanged(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "lost")
	desk, gone := homes[0], homes[1]
	wrote := func(name string, want ...string) {
		t.Helper()

		found, err := desk.one.Wrote(t.Context(), name)
		if err != nil || !slices.Equal(found, want) {
			t.Fatalf("%s wrote %q, not %q: %v", name, found, want, err)
		}
	}
	for _, name := range []string{"evil", "friend"} {
		if err := gone.one.Lets(t.Context(), arriving(name, trial.New(t).Key)); err != nil {
			t.Fatal(err)
		}
	}
	gone.edits(person, "k2 = 2", "k2 = evil")
	gone.edits("flake.nix", "{ }", "{ more }")
	gone.keeps()
	desk.Write("notes/a", "of desk\n")
	desk.keeps()
	gone.hears(desk)
	gone.keeps()
	desk.hears(gone)
	desk.keeps()
	if gone.Git("rev-list", "--count", "--merges", shared) == "0" || !desk.is("notes/a") {
		t.Fatal("lost carries nothing of desk")
	}
	evil := []string{"devices/evil.json", "devices/friend.json", "flake.nix", person}
	wrote("lost", evil...)
	wrote("nobody")
	desk.edits(person, "k4 = 4", "k4 = 44")
	desk.keeps()
	wrote("lost", evil...)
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
			_, err := desk.one.PutsOut(t.Context(), "lost", loss())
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
	_, err := desk.one.PutsOut(t.Context(), "lost", loss())
	if err == nil || !strings.HasPrefix(err.Error(), "you are writing in "+person+" too") ||
		!desk.is(lost) || !desk.holds(person, "k1 = 10") {
		t.Errorf("under an edit of the same file it says %v", err)
	}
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
		_, err := desk.one.PutsOut(t.Context(), "lost", loss())
		desk.one.Step = nil
		if whole = err == nil; !whole {
			if !errors.Is(err, errCut) || !desk.is(lost) {
				t.Fatalf("cut at %d, the next word finds no device: %v", cut, err)
			}
			_, err = desk.one.PutsOut(t.Context(), "lost", loss())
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
	_, err := desk.one.PutsOut(t.Context(), "lost", files)
	if err == nil || !desk.holds(person, "k1 = 10") || desk.Read(aaron) != "aaron\n" ||
		!desk.is(lost) || !desk.is(lostHost) || desk.left() != "" {
		t.Fatalf("an edit at that moment leaves %v: %v", desk.all(), err)
	}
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
