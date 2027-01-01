// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,maintidx // As in look_test.go.
package look_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/device"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/notice"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/place"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/trial"
)

const leaves = " put sofa out of your folder, so this machine gives it nothing more. It leaves " +
	"the folder here once that change comes in. If sofa is yours, put out the one that is not: " +
	"type sudo monad-folder put-out, and its name."

// TestWhoIsOutElsewhereGetsNothing is a put-out while a commit by hand waits: nothing of the owner
// is touched, and each look says it.
func TestWhoIsOutElsewhereGetsNothing(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed", "sofa")
	desk, bed, sofa := homes[0], homes[1], homes[2]
	stands := func() string {
		return bed.Git("rev-parse", "HEAD", shared) + bed.Git("status", "--porcelain")
	}
	bed.waits()
	desk.puts(sofa)
	before := stands()
	for _, said := range [][]notice.Notice{bed.hears(desk), bed.looks()} {
		if !slices.Contains(says(said), "desk"+leaves) {
			t.Errorf("it says %+v", said)
		}
	}
	bed.shuts("sofa")
	if after := stands(); after != before {
		t.Errorf("what waits was %s, and is %s", before, after)
	}
}

// TestWhatALostMachineWroteGoesAfterACommit is what only this machine took of it: after the commit
// by hand it goes here and elsewhere, as with no commit.
func TestWhatALostMachineWroteGoesAfterACommit(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed", "sofa")
	desk, bed, sofa := homes[0], homes[1], homes[2]
	sofa.edits(person, "k3 = 3", "k3 = 66")
	sofa.Write("people/alice/more.nix", "more\n")
	sofa.keeps()
	bed.hears(sofa)
	bed.keeps()
	bed.waits()
	desk.puts(sofa)
	bed.hears(desk)
	bed.goes()
	desk.hears(bed)
	desk.goes()
	bed.hears(desk)
	bed.goes()
	bed.shuts()
	for _, one := range homes[:2] {
		if one.is(device.Place("sofa")) || one.holds(person, "k3 = 66") ||
			one.is("people/alice/more.nix") || one.Read("hosts/bed/host.nix") != "mine\n" {
			t.Errorf("%s still has something of sofa, or not what bed wrote", one.name)
		}
	}
}

// TestWhoComesBackGetsTheFolderAgain is a device put out by two, and let in again by each. Under
// its name another one comes with its own key: the old one still gets nothing.
func TestWhoComesBackGetsTheFolderAgain(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed", "lamp", "sofa")
	desk, bed, lamp, sofa := homes[0], homes[1], homes[2], homes[3]
	bed.waits()
	key := desk.Read(device.Place("sofa"))
	desk.puts(sofa)
	lamp.puts(sofa)
	if said := says(bed.hears(desk, lamp)); !slices.Contains(said, "desk, lamp"+leaves) {
		t.Errorf("of two it says %q", said)
	}
	desk.Write(device.Place("sofa"), presents(t, trial.New(t).Key))
	desk.means("another sofa")
	desk.keeps()
	if said := says(bed.hears(desk)); !slices.Contains(said, "desk, lamp"+leaves) {
		t.Errorf("of another one with its name it says %q", said)
	}
	for _, home := range []*home{desk, lamp} {
		bed.shuts("sofa")
		home.Write(device.Place("sofa"), key)
		home.means("it is found")
		home.keeps()
		bed.hears(home)
	}
	bed.shuts()
}

// TestAStolenMachineThatSpeaksFirstGainsNothing is one that puts out the others before they put it
// out: while the commit waits none of them gets anything, and all are heard. Then it ends as with
// no commit.
func TestAStolenMachineThatSpeaksFirstGainsNothing(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed", "sofa")
	desk, bed, sofa := homes[0], homes[1], homes[2]
	bed.waits()
	sofa.puts(desk)
	bed.hears(sofa)
	bed.shuts("desk")
	desk.puts(sofa)
	bed.hears(desk)
	bed.shuts("desk", "sofa")
	bed.goes()
	bed.shuts()
	if bed.is(device.Place("sofa")) || !bed.is(device.Place("desk")) {
		t.Error("the stolen machine is in, or the other is out")
	}
}

// TestWhoseWordCameInPutsNobodyOut is another PC that took the put-out too: once both are alike
// with this one, neither has anything new to say, and the list is empty.
func TestWhoseWordCameInPutsNobodyOut(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed", "lamp", "sofa")
	desk, bed, lamp, sofa := homes[0], homes[1], homes[2], homes[3]
	bed.waits()
	desk.puts(sofa)
	lamp.hears(desk)
	lamp.keeps()
	if said := says(bed.hears(desk, lamp)); !slices.Contains(said, "desk, lamp"+leaves) {
		t.Errorf("of two it says %q", said)
	}
	bed.goes()
	bed.shuts()
}

// TestALookWithNothingNewLeavesNothing is the same put-out a minute later: the history holds no
// more than before.
func TestALookWithNothingNewLeavesNothing(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed", "sofa")
	desk, bed, sofa := homes[0], homes[1], homes[2]
	bed.waits()
	desk.puts(sofa)
	bed.hears(desk)
	before := bed.Git("count-objects")
	time.Sleep(1100 * time.Millisecond) // A change made in the same second has the same name.
	bed.looks()
	if after := bed.Git("count-objects"); after != before {
		t.Errorf("the history had %s, and has %s", before, after)
	}
	bed.shuts("sofa")
}

// TestAFileOfANewerSystemShutsNobody is a device whose file another one wrote anew, in a way that
// this monadOS does not read: it is in.
func TestAFileOfANewerSystemShutsNobody(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed", "sofa")
	desk, bed := homes[0], homes[1]
	bed.waits()
	desk.Write(device.Place("sofa"), `{ "version": 2 }`+"\n")
	desk.tells(bed, desk.signs(shared))
	bed.looks()
	bed.shuts()
}

// TestAPutOutThatCannotComeStillShuts is one in a change that does not evaluate, once the commit by
// hand is gone: while nothing can be judged here the device stays and gets nothing, and then it is
// out, though the rest of that change does not come.
func TestAPutOutThatCannotComeStillShuts(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed", "sofa")
	desk, bed, sofa := homes[0], homes[1], homes[2]
	bed.waits()
	desk.puts(sofa)
	desk.Write("hosts/bed/host.nix", "BROKEN\n")
	desk.tells(bed, desk.signs(shared))
	bed.looks()
	bed.shuts("sofa")
	bed.Git("reset", "--quiet", "--hard", shared)
	bed.stand.ill = true
	bed.looks()
	bed.looks()
	bed.shuts("sofa")
	bed.stand.ill = false
	bed.looks()
	bed.looks()
	bed.shuts()
	if bed.is(device.Place("sofa")) || bed.holds("hosts/bed/host.nix", "BROKEN") {
		t.Error("the device is in, or the change that does not evaluate came")
	}
}

// TestAStickIsShutAndAServerIsNot is one of each that is put out: a server gets only what it cannot
// open.
func TestAStickIsShutAndAServerIsNot(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed")
	desk, bed := homes[0], homes[1]
	content, err := (&device.Device{Address: "192.0.2.3", Identity: desk.Key}).Content()
	if err != nil {
		t.Fatal(err)
	}
	desk.Write(device.Place("r2d2"), string(content))
	desk.Write(device.Place("stick-0"), `{ "opens": "age1pq1abc", "version": 1 }`+"\n")
	desk.means("a server and a stick")
	desk.keeps()
	bed.hears(desk)
	bed.keeps()
	bed.waits()
	desk.Delete(device.Place("r2d2"))
	desk.Delete(device.Place("stick-0"))
	desk.means("they are sold")
	desk.keeps()
	bed.hears(desk)
	bed.shuts("stick-0")
}

// TestALookThatHearsNobodyForgetsNobody is another branch, and then a list that does not read.
func TestALookThatHearsNobodyForgetsNobody(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed", "sofa")
	desk, bed, sofa := homes[0], homes[1], homes[2]
	bed.waits()
	desk.puts(sofa)
	bed.hears(desk)
	bed.Git("switch", "--quiet", "--create", "other")
	if said := bed.looks(); !slices.Contains(says(said), "desk"+leaves) {
		t.Errorf("on another branch it says %+v", said)
	}
	bed.shuts("sofa")
	for _, torn := range []string{"", "null", `{"sofa":null}`} {
		err := os.WriteFile(filepath.Join(bed.State, "shut.json"), []byte(torn), 0o600)
		if err != nil {
			t.Fatal(err)
		}
		bed.looks()
		if _, err = place.Shuts(bed.State); err == nil {
			t.Errorf("%q passes for nobody", torn)
		}
	}
	bed.Git("switch", "--quiet", "-")
	bed.looks()
	bed.looks()
	bed.shuts("sofa")
}

// TestAMachineThatIsOutShutsNotItself is this one, put out while its commit by hand waits.
func TestAMachineThatIsOutShutsNotItself(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed", "sofa")
	desk, bed := homes[0], homes[1]
	bed.waits()
	desk.puts(bed)
	bed.hears(desk)
	bed.shuts()
}

// shuts checks who gets nothing from this home.
func (home *home) shuts(names ...string) {
	home.tb.Helper()

	shuts, err := place.Shuts(home.State)
	if err != nil {
		home.tb.Fatal(err)
	}
	if _, err = os.Lstat(filepath.Join(home.State, "shut.json")); len(names) == 0 && err == nil {
		home.tb.Errorf("%s writes a list of nobody", home.name)
	}
	if len(shuts) != len(names) {
		home.tb.Errorf("%s gives nothing to %d devices, not to %v", home.name, len(shuts), names)
	}
	for _, name := range names {
		if !shuts.Has(name, []byte(home.Git("show", shared+":"+device.Place(name))+"\n")) {
			home.tb.Errorf("%s: of %s it keeps %+v", home.name, name, shuts[name])
		}
	}
}

// waits is a commit by hand that this home does not keep yet.
func (home *home) waits() {
	home.tb.Helper()

	home.Write("hosts/"+home.name+"/host.nix", "mine\n")
	home.means("mine")
	home.looks()
}
