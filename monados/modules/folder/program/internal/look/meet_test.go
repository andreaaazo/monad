// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:cyclop,funlen,gocognit,goconst,maintidx // Names and fixtures are the specification.
package look_test

import (
	"strings"
	"testing"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/notice"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/trial"
)

// TestAFirstMeetingUndoesNothing is a machine made from an older copy of the folder: it
// takes the history that is there, and brings itself, and a person whom only it has.
func TestAFirstMeetingUndoesNothing(t *testing.T) {
	t.Parallel()

	const (
		carol = "people/carol/person.nix"
		gone  = "people/bob/person.nix"
		host  = "hosts/sofa/host.nix"
	)

	desk := house(t, "desk", "bed")[0]
	desk.Write(gone, "bob\n")
	desk.keeps()
	sofa := enter(t, trial.New(t), "sofa")
	for _, file := range []string{
		".gitignore", "flake.nix", lock, person, gone, bed, "hosts/desk/host.nix",
		"devices/desk.json", "devices/bed.json",
	} {
		sofa.Write(file, desk.Read(file))
	}
	sofa.Write(host, "sofa\n")
	sofa.Write(carol, "carol\n")
	sofa.means("by hand, before any visit")
	desk.edits(person, "k2 = 2", "k2 = 22")
	desk.Delete("people/bob")
	desk.Write("devices/sofa.json", presents(t, trial.New(t).Key))
	desk.means("an older key")
	desk.keeps()

	const alone = "The folder waits for the first visit of bed or desk, and gives nothing " +
		"before. If one is gone for good, type: sudo monad-folder put-out <name>"
	for range 3 {
		if said := sofa.looks(); len(said) != 1 || said[0].Kind != notice.Waits ||
			said[0].Text != alone {
			t.Fatalf("before the first visit it says %+v", said)
		}
	}
	if made := sofa.Git("for-each-ref", shared); made != "" {
		t.Fatalf("it began a history of its own: %s", made)
	}

	sofa.hears(desk)
	if key := sofa.Git("show", shared+":devices/sofa.json"); key+"\n" != presents(t, sofa.Key) {
		t.Errorf("it comes in with another key: %s", key)
	}
	sofa.keeps()
	desk.lets(sofa)
	desk.keeps()
	desk.hears(sofa)
	desk.keeps()
	sofa.hears(desk)
	if !alike(desk, sofa) {
		t.Fatal("they are not alike")
	}
	if !sofa.holds(person, "k2 = 22") || sofa.is(gone) {
		t.Error("the older copy undid something")
	}
	if !desk.holds(host, "sofa") || !desk.holds(carol, "carol") {
		t.Error("what only the new machine had is lost")
	}
	words := desk.Git("log", "--format=%s", shared)
	if !strings.Contains(words, "by hand, before") {
		t.Errorf("the words of its owner are lost: %s", words)
	}
	held := desk.Git("log", "--format=%H", "--grep=by hand, before any visit", shared)
	if was := desk.Git("show", held+":"+person); was+"\n" != five {
		t.Errorf("what it held is not in the history: %s", was)
	}
}

// TestAFirstMeetingHearsNoStranger is a visit to one that the folder does not name.
func TestAFirstMeetingHearsNoStranger(t *testing.T) {
	t.Parallel()

	desk := house(t, "desk")[0]
	sofa := enter(t, trial.New(t), "sofa")
	for _, file := range []string{"flake.nix", lock, person, "hosts/desk/host.nix"} {
		sofa.Write(file, desk.Read(file))
	}
	sofa.Write("hosts/sofa/host.nix", "sofa\n")
	sofa.Write("devices/desk.json", presents(t, trial.New(t).Key))
	desk.lets(sofa)
	desk.keeps()
	sofa.looks()
	sofa.looks()
	if said := sofa.hears(desk); len(said) != 1 || said[0].Kind != notice.Waits {
		t.Fatalf("it says %+v", said)
	}
	if last := sofa.Git("for-each-ref", shared); last != "" {
		t.Fatalf("it took %s", last)
	}
}

// TestADeviceThatIsGoneForGoodIsNotAwaited is a machine made from the folder of one that is
// no more.
func TestADeviceThatIsGoneForGoodIsNotAwaited(t *testing.T) {
	t.Parallel()

	desk := house(t, "desk")[0]
	sofa := enter(t, trial.New(t), "sofa")
	for _, file := range []string{"flake.nix", lock, person, "hosts/desk/host.nix"} {
		sofa.Write(file, desk.Read(file))
	}
	sofa.Write("hosts/sofa/host.nix", "sofa\n")
	sofa.Write("devices/desk.json", desk.Read("devices/desk.json"))
	sofa.looks()
	sofa.looks()
	sofa.Delete("devices/desk.json")
	sofa.looks()
	sofa.keeps()
	if given := sofa.Git("show", shared+":"+person); given+"\n" != five {
		t.Fatalf("it begins no history: %s", given)
	}
}

// TestAMachineMadeAgainUndoesNothing is one that comes back from an older stick: what others
// wrote since then stays, what it alone has comes, and what gives way is kept and said.
func TestAMachineMadeAgainUndoesNothing(t *testing.T) {
	t.Parallel()

	const host = "hosts/desk/host.nix"

	homes := house(t, "desk", "bed")
	desk, bed := homes[0], homes[1]
	desk.Write("hosts/desk/facter.json", "the old disk\n")
	desk.Write("people/bob/person.nix", "bob\n")
	desk.keeps()
	bed.hears(desk)
	bed.keeps()
	again := enter(t, trial.New(t), "desk")
	for file := range strings.FieldsSeq(desk.Git("ls-tree", "-r", "--name-only", shared)) {
		again.Write(file, desk.Read(file))
	}
	again.Write("hosts/desk/facter.json", "the new disk\n")
	again.edits(person, "k5 = 5", "k5 = mine")
	bed.Write(host, "desk, with a service\n")
	bed.edits(person, "k1 = 1", "k1 = 9")
	bed.keeps()

	again.looks()
	again.looks()
	said := again.hears(bed)
	if again.Read(host) != "desk, with a service\n" || !again.holds(person, "k1 = 9") {
		t.Errorf("the older copy undid something: %s", again.Read(host))
	}
	if again.Read("hosts/desk/facter.json") != "the new disk\n" {
		t.Error("the machine is not the one that it is")
	}
	last := said[len(said)-1]
	if last.Kind != notice.Kept || strings.Join(last.Files, " ") != person ||
		!strings.Contains(again.Git("show", "refs/monad/aside:"+person), "k5 = mine") {
		t.Errorf("what gave way is not said: %+v", said)
	}
}
