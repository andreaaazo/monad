// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,gosec,maintidx // Names and fixtures are the specification.
package look_test

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const (
	brings   = "The switch brings what came since the last one: "
	isBehind = "The folder holds a change that this machine does not run yet. " + brings
	toRead   = ". To read it first, type in the folder: git diff --text refs/monad/runs | " +
		"less -+R -U. Then type: nh os switch"
)

// TestASwitchSaysWhoWroteWhat is a machine behind two others: the line names each with what it
// wrote, first what this machine is made of, and what it shows is all that changed.
func TestASwitchSaysWhoWroteWhat(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed", "sofa")
	desk, bed, sofa := homes[0], homes[1], homes[2]
	bed.looks()
	for _, file := range []string{"a", "b", "c", "hosts/bed/more.nix", "hosts/desk/more.nix"} {
		sofa.Write(file, "sofa\n")
	}
	sofa.Write(lock, "lock 2\n")
	sofa.keeps()
	desk.Write(".gitattributes", "*.nix -diff\n")
	desk.edits(person, "k1 = 1", "k1 = \x1b[8m9")
	desk.keeps()
	said := bed.hears(desk, sofa)
	want := isBehind + "sofa changed flake.lock, hosts/bed/more.nix, a and 3 more; desk changed " +
		".gitattributes, " + person + toRead
	if len(said) != 1 || said[0].Text != want {
		t.Fatalf("it says %+v\nnot %s", said, want)
	}
	bed.switches()
	if said = bed.looks(); len(said) > 0 {
		t.Fatalf("after the switch it says %+v", said)
	}
	desk.edits(person, "k2 = 2", "k2 = 22")
	desk.keeps()
	said = bed.hears(desk)
	if len(said) != 1 || said[0].Text != isBehind+"desk changed "+person+toRead {
		t.Fatalf("after the switch and another change it says %+v", said)
	}
}

// TestTheLineShowsAllThatChanged is a device that says of its files that they are no text.
func TestTheLineShowsAllThatChanged(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed")
	desk, bed := homes[0], homes[1]
	bed.looks()
	desk.Write(".gitattributes", "*.nix -diff\n")
	desk.Write("hosts/bed/more.nix", "more\n")
	desk.edits(person, "k1 = 1", "k1 = 9")
	desk.keeps()
	said := bed.hears(desk)
	words := strings.Split(strings.Split(said[0].Text, " | ")[0], "type in the folder: git ")
	line := strings.Fields(words[len(words)-1])
	shown := bed.Git(line...)
	if !strings.Contains(shown, "+k1 = 9;") || !strings.Contains(shown, "+more") {
		t.Errorf("git %q shows:\n%s", line, shown)
	}
}

// TestNobodyHidesBehindAnother is a line of one device in a file that another one, honest, wrote
// in and joined after.
func TestNobodyHidesBehindAnother(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed", "sofa")
	desk, bed, sofa := homes[0], homes[1], homes[2]
	bed.looks()
	for _, word := range []string{"k5", "k4"} {
		sofa.edits(person, word+" = "+word[1:], word+" = 99")
		sofa.keeps()
	}
	desk.edits(person, "k1 = 1", "k1 = 9")
	desk.keeps()
	desk.hears(sofa)
	desk.keeps()
	said := bed.hears(desk)
	if len(said) != 1 || !slices.Contains([]string{
		isBehind + "desk changed " + person + "; sofa changed " + person + toRead,
		isBehind + "sofa changed " + person + "; desk changed " + person + toRead,
	}, said[0].Text) {
		t.Fatalf("it says %+v", said)
	}
}

// TestWhatDidNothingIsToldLater is a device that writes first what changes no machine, then what
// makes it do something.
func TestWhatDidNothingIsToldLater(t *testing.T) {
	t.Parallel()

	homes := house(t, "bed", "sofa")
	bed, sofa := homes[0], homes[1]
	bed.looks()
	sofa.Write("flake.nix", "{ asleep }\n")
	sofa.keeps()
	said := bed.hears(sofa)
	if len(said) > 0 {
		t.Fatalf("of what changes nothing here it says %+v", said)
	}
	wakes(t, bed, sofa)
}

// TestWhatComesDuringASwitchIsToldLater is the same, which comes while the owner switches to the
// change of another device that they read, or to one of their own.
func TestWhatComesDuringASwitchIsToldLater(t *testing.T) {
	t.Parallel()

	for _, isOwn := range []bool{false, true} {
		homes := house(t, "desk", "bed", "sofa")
		desk, bed, sofa := homes[0], homes[1], homes[2]
		bed.looks()
		if isOwn {
			bed.Write("hosts/bed/host.nix", "bed 2\n")
			bed.looks()
		} else {
			desk.edits(person, "k1 = 1", "k1 = 9")
			desk.keeps()
			sofa.hears(desk)
			sofa.keeps()
		}
		bed.hears(desk)
		sofa.Write("flake.nix", "{ asleep }\n")
		sofa.keeps()
		bed.hears(sofa)
		bed.switches()
		bed.looks()
		said := bed.looks()
		if len(said) > 0 {
			t.Fatalf("after the switch it says %+v", said)
		}
		wakes(t, bed, sofa)
	}
}

// TestAJoinOfThreeHidesNothing is a join that Git does not make again by itself.
func TestAJoinOfThreeHidesNothing(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed", "sofa")
	desk, bed, sofa := homes[0], homes[1], homes[2]
	bed.looks()
	before := desk.Git("rev-parse", shared)
	desk.edits(person, "k1 = 1", "k1 = 9")
	desk.keeps()
	tip := desk.Git("rev-parse", shared)
	sofa.Git("fetch", "--quiet", desk.State+"/history", tip)
	tree, err := sofa.one.History.With(t.Context(), tip, map[string][]byte{
		person: []byte(strings.Replace(desk.Read(person), "k5 = 5", "k5 = 55", 1)),
	})
	if err != nil {
		t.Fatal(err)
	}
	sofa.tells(bed, sofa.recorded(tree, tip, before, desk.Git("rev-parse", before+"^")))
	said := bed.looks()
	if len(said) != 1 ||
		!strings.Contains(said[0].Text, "sofa changed "+person) {
		t.Fatalf("it says %+v", said)
	}
}

// TestAnEditOfTheOwnerHidesNobody is a change of another device that comes in beside an edit which
// waits for a switch: that switch takes both.
func TestAnEditOfTheOwnerHidesNobody(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed")
	desk, bed := homes[0], homes[1]
	bed.looks()
	desk.edits(person, "k5 = 5", "k5 = 55")
	desk.keeps()
	bed.Write("hosts/bed/host.nix", "bed 2\n")
	bed.looks()
	said := bed.hears(desk)
	if len(said) != 1 || said[0].Text != "The change of hosts/bed/host.nix "+
		"waits here until this machine keeps it. "+brings+"desk changed "+person+toRead {
		t.Fatalf("it says %+v", said)
	}
	bed.switches()
	bed.looks()
	said = bed.looks()
	if len(said) > 0 {
		t.Fatalf("after the switch it says %+v", said)
	}
}

// TestTheLineFollowsWhatComes is a second change while the first waits, a way back to the system
// of before, and a change of the owner here, which is no news.
func TestTheLineFollowsWhatComes(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed")
	desk, bed := homes[0], homes[1]
	bed.edits(person, "k5 = 5", "k5 = 55")
	bed.looks()
	bed.keeps()
	before := bed.stand.kept
	desk.hears(bed)
	desk.keeps()
	for _, file := range []string{lock, "notes/a"} {
		desk.Write(file, "lock 2\n")
		desk.keeps()
		bed.hears(desk)
	}
	said := bed.looks()
	if len(said) != 1 || said[0].Text != isBehind+"desk changed flake.lock, notes/a"+toRead {
		t.Errorf("it says %+v", said)
	}
	bed.switches()
	bed.looks()
	bed.stand.kept = before
	said = bed.looks()
	if len(said) != 1 || said[0].Text != isBehind+"desk changed notes/a"+toRead {
		t.Errorf("after a way back it says %+v", said)
	}
}

// TestANameIsNoPartOfTheLine is a device that names its files as the words of the line, and as
// those that matter.
func TestANameIsNoPartOfTheLine(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed")
	desk, bed := homes[0], homes[1]
	bed.looks()
	long := "flake.nix. To read it first, type in the folder: git diff --stat. Then " +
		"type: nh os switch" + strings.Repeat(" ", 60)
	for _, file := range []string{"flake.nix.a", "flake.nix.b", long} {
		desk.Write(file, "x\n")
	}
	desk.Write(lock, "lock 2\n")
	desk.keeps()
	said := bed.hears(desk)
	if len(said) != 1 || said[0].Text != isBehind+
		"desk changed flake.lock, '"+long[:80]+"…', flake.nix.a and 1 more"+toRead {
		t.Fatalf("it says %+v", said)
	}
}

// TestWhatCannotBeToldStopsNoLook is a state to compare with that is none.
func TestWhatCannotBeToldStopsNoLook(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed")
	desk, bed := homes[0], homes[1]
	bed.looks()
	desk.edits(person, "k1 = 1", "k1 = 9")
	desk.keeps()
	bed.Git("update-ref", "refs/monad/runs", bed.Git("rev-parse", shared+":"+person))
	said := bed.hears(desk)
	if len(said) != 1 || !strings.Contains(said[0].Text,
		"and who changed it cannot be told: ") || !strings.HasSuffix(said[0].Text, toRead) {
		t.Fatalf("it says %+v", said)
	}
}

// TestADeviceThatWentOutIsStillNamed is one that wrote, and that another one put out after. It
// also gave a file another name.
func TestADeviceThatWentOutIsStillNamed(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed", "sofa")
	desk, bed, sofa := homes[0], homes[1], homes[2]
	sofa.Write("notes/a", "one\ntwo\nthree\n")
	sofa.keeps()
	desk.hears(sofa)
	desk.keeps()
	bed.hears(desk)
	bed.keeps()
	sofa.hears(desk)
	sofa.Delete("notes/a")
	sofa.Write("notes/b", "one\ntwo\nthree\n")
	sofa.Write(lock, "lock 2\n")
	sofa.keeps()
	desk.hears(sofa)
	desk.keeps()
	desk.puts(sofa)
	said := bed.hears(desk)
	if len(said) == 0 || !strings.Contains(said[0].Text, "sofa changed flake.lock, ") ||
		!strings.Contains(said[0].Text, "notes/") {
		t.Fatalf("it says %+v", said)
	}
}

// TestASwitchIsWorkedOutOnce is a second look at the same changes, which says what the first one
// kept, and one at others.
func TestASwitchIsWorkedOutOnce(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed")
	desk, bed := homes[0], homes[1]
	bed.looks()
	desk.edits(person, "k1 = 1", "k1 = 9")
	desk.keeps()
	bed.hears(desk)
	memory := filepath.Join(bed.State, "looked.json")
	for _, one := range []struct {
		was, is string
		isKept  bool
	}{
		{was: "desk changed", is: "as kept, desk changed", isKept: true},
		{was: `"until":"`, is: `"until":"of another`},
	} {
		kept, err := os.ReadFile(memory)
		if err == nil {
			err = os.WriteFile(
				memory,
				bytes.Replace(kept, []byte(one.was), []byte(one.is), 1),
				0o600,
			)
		}
		if err != nil {
			t.Fatal(err)
		}
		said := bed.looks()
		if len(said) != 1 || strings.Contains(said[0].Text, "as kept, ") != one.isKept {
			t.Errorf("with %s it says %+v", one.is, said)
		}
	}
}

// TestAJoinSaysWhatItWroteItself is a join that holds a line of neither side.
func TestAJoinSaysWhatItWroteItself(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed", "sofa")
	desk, bed, sofa := homes[0], homes[1], homes[2]
	bed.looks()
	desk.edits(person, "k1 = 1", "k1 = 9")
	desk.keeps()
	first := desk.Git("rev-parse", shared)
	sofa.Git("fetch", "--quiet", desk.State+"/history", first)
	sofa.edits(person, "k1 = 1", "k1 = 9")
	sofa.Write("hosts/bed/more.nix", "sofa\n")
	sofa.tells(bed, sofa.signs(shared, first))
	said := bed.looks()
	if len(said) != 1 || said[0].Text !=
		isBehind+"sofa changed hosts/bed/more.nix; desk changed "+person+toRead {
		t.Fatalf("it says %+v", said)
	}
}

// TestAJoinSaysWhatItPutBack is a join that gives a file as it was before the change that this
// machine runs: it differs from one side alone.
func TestAJoinSaysWhatItPutBack(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed", "sofa")
	desk, bed, sofa := homes[0], homes[1], homes[2]
	before, was := desk.Git("rev-parse", shared), desk.Read(person)
	desk.edits(person, "k1 = 1", "k1 = 9")
	desk.keeps()
	runs := desk.Git("rev-parse", shared)
	bed.hears(desk)
	bed.switches()
	bed.looks()
	sofa.Git("fetch", "--quiet", desk.State+"/history", runs)
	tree, err := sofa.one.History.With(t.Context(), runs, map[string][]byte{person: []byte(was)})
	if err != nil {
		t.Fatal(err)
	}
	sofa.tells(bed, sofa.recorded(tree, runs, before))
	said := bed.looks()
	if len(said) != 1 ||
		said[0].Text != isBehind+"sofa changed "+person+toRead {
		t.Fatalf("it says %+v", said)
	}
}

// wakes is the second step: the line names the first one too, and the diff shows it.
func wakes(t *testing.T, bed, sofa *home) {
	t.Helper()

	sofa.Write(lock, "lock 2\n")
	sofa.keeps()
	said := bed.hears(sofa)
	if len(said) != 1 || said[0].Text != isBehind+"sofa changed flake.nix, flake.lock"+toRead {
		t.Fatalf("it says %+v", said)
	}
	shown := bed.Git("diff", "--text", "refs/monad/runs")
	if !strings.Contains(shown, "+{ asleep }") {
		t.Errorf("the diff shows:\n%s", shown)
	}
}
