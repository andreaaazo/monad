// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:cyclop,funlen,gocognit,gocritic,goconst,maintidx // The names are the specification.
package look_test

import (
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/history"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/notice"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/rights"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/trial"
)

const (
	thief  = "devices/thief.json"
	friend = "devices/friend.json"

	choosing = ". Put out the one that is not yours. Type: sudo monad-folder put-out, " +
		"and its name"
	unsignedSays = "A change of thief is not taken yet: it holds a change that nobody signed"
)

// TestAClashHoldsBackNoPutOut is an honest line over one of the thief, and one that clashes
// with the device that puts it out: the thief is out at once, and the question stays.
func TestAClashHoldsBackNoPutOut(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed", "thief")
	desk, bed, stolen := homes[0], homes[1], homes[2]
	stolen.edits(person, "k2 = 2", "k2 = evil")
	stolen.edits(person, "k3 = 3", "k3 = evil")
	stolen.keeps()
	bed.hears(stolen)
	bed.keeps()
	bed.edits(person, "k2 = evil", "k2 = mine")
	bed.edits(person, "k4 = 4", "k4 = bed")
	bed.keeps()
	desk.edits(person, "k4 = 4", "k4 = desk")
	desk.puts(stolen)
	said := bed.hears(desk)
	if bed.is(thief) || bed.holds(person, "evil") || !bed.holds(person, "k2 = mine") ||
		!bed.holds(person, "k4 = bed") {
		t.Fatalf("it is still in: %v, %+v\n%s", bed.is(thief), said, bed.Read(person))
	}
	if said = others(said); len(said) != 1 || said[0].Kind != notice.Clash {
		t.Fatalf("the question is gone: %+v", said)
	}
	stolen.edits(person, "k5 = 5", "k5 = later")
	stolen.keeps()
	if bed.hears(stolen); bed.holds(person, "later") {
		t.Fatal("it still writes")
	}
	if said = others(desk.hears(bed)); len(said) != 1 || said[0].Kind != notice.Clash {
		t.Fatalf("the one that put it out is not asked: %+v", said)
	}
	bed.edits(person, "k4 = bed", "k4 = desk")
	bed.keeps()
	desk.hears(bed)
	bed.hears(desk)
	if !alike(desk, bed) || !desk.holds(person, "k2 = mine") {
		t.Fatalf("with one line they are not alike:\n%s", desk.Read(person))
	}
}

// TestADeviceMayComeBackByAWord is one put out, then let in again.
func TestADeviceMayComeBackByAWord(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed", "sofa")
	desk, bed, sofa := homes[0], homes[1], homes[2]
	desk.puts(sofa)
	desk.lets(sofa)
	desk.keeps()
	sofa.hears(desk)
	sofa.edits(person, "k2 = 2", "k2 = 22")
	sofa.keeps()
	if said := bed.hears(sofa); !alike(bed, sofa) {
		t.Fatalf("it is not heard: %+v", said)
	}
}

// TestADeviceNeverBelievesThatItIsOut is a lie of a thief, told to the very device that it
// puts out: the words of its owner stay there, and once the thief is out they are everywhere.
func TestADeviceNeverBelievesThatItIsOut(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed", "thief")
	desk, bed, stolen := homes[0], homes[1], homes[2]
	bed.edits(person, "k4 = 4", "k4 = bed")
	bed.keeps()
	stolen.edits(person, "k2 = 2", "k2 = evil")
	stolen.puts(bed)
	said := bed.hears(stolen)
	if len(said) != 1 || said[0].Kind != notice.Exiled || !strings.HasPrefix(said[0].Text,
		"On thief, this machine is no longer one of your devices, since ") ||
		!strings.HasSuffix(said[0].Text, ", by the word of thief: nothing passes between the "+
			"two. If that is wrong, type in the folder of thief: git restore --source="+
			stolen.Git("log", "-1", "--format=%H", shared, "--", "devices/bed.json")+
			"^ --staged --worktree devices/bed.json hosts/bed && git commit --message "+
			"'bed is mine' -- devices/bed.json hosts/bed") {
		t.Fatalf("it says %+v", said)
	}
	bed.goes()
	if !bed.holds(person, "k4 = bed") || !bed.is("devices/bed.json") {
		t.Fatalf("it takes back its own words:\n%s", bed.Read(person))
	}

	desk.puts(stolen)
	for range 2 {
		for _, home := range []*home{desk, bed} {
			home.hears(desk, bed)
			home.goes()
		}
	}
	if !alike(desk, bed) || !desk.holds(person, "k4 = bed") || desk.holds(person, "evil") ||
		!desk.is("devices/bed.json") || bed.is(thief) {
		t.Fatalf("desk holds:\n%s", desk.Read(person))
	}
}

// TestADeviceThatIsOutDoesNotComeBack is what it signs on top of the change that put it
// out, told to one that did not hear of that: once, twice, by the hand of its guest.
func TestADeviceThatIsOutDoesNotComeBack(t *testing.T) {
	t.Parallel()

	for what, lie := range map[string]func(stolen, guest *home, let string) string{
		"its own change first": func(stolen, _ *home, let string) string {
			return stolen.signs(let, "refs/devices/desk")
		},
		"once": func(stolen, _ *home, _ string) string {
			return stolen.signs("refs/devices/desk")
		},
		"twice": func(stolen, _ *home, _ string) string {
			return stolen.signs(stolen.signs("refs/devices/desk"))
		},
		"by its guest": func(stolen, guest *home, let string) string {
			stolen.tells(guest, stolen.signs("refs/devices/desk", let))
			guest.copies(stolen)
			guest.Git("reset", "--quiet", "--hard", "refs/devices/thief")

			return guest.signs("refs/devices/thief^1", "refs/devices/thief^2")
		},
	} {
		homes := house(t, "desk", "bed", "thief")
		desk, bed, stolen := homes[0], homes[1], homes[2]
		guest := enter(t, trial.New(t), "friend")
		stolen.Write(friend, presents(t, guest.Key))
		stolen.Write("hosts/desk/host.nix", "evil\n")
		let := stolen.signs(shared)
		desk.puts(stolen)
		desk.tells(stolen, shared)

		change := lie(stolen, guest, let)
		teller := stolen
		if what == "by its guest" {
			teller = guest
		}
		teller.tells(bed, change)
		bed.looks()
		if bed.is(thief) || bed.is(friend) || bed.holds("hosts/desk/host.nix", "evil") {
			t.Errorf("signed %s, it is in again", what)
		}
		bed.keeps()
		desk.hears(bed)
		if !alike(desk, bed) {
			t.Errorf("signed %s, the two that are in are not alike", what)
		}
	}
}

// TestADeviceThatIsOutIsNoRival is one that goes on writing: nobody is asked of it.
func TestADeviceThatIsOutIsNoRival(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed", "thief", "sofa")
	desk, bed, stolen, sofa := homes[0], homes[1], homes[2], homes[3]
	desk.puts(sofa)
	for _, home := range []*home{bed, stolen} {
		home.hears(desk)
		home.keeps()
	}
	desk.puts(stolen)
	bed.hears(desk)
	bed.keeps()
	stolen.edits(person, "k2 = 2", "k2 = evil")
	stolen.keeps()
	if said := others(bed.hears(stolen)); len(said) > 0 || bed.holds(person, "evil") {
		t.Fatalf("it says %+v", said)
	}

	bed.puts(desk)
	stolen.puts(desk)
	if said := others(bed.hears(stolen)); len(said) > 0 {
		t.Fatalf("by a device that is out itself, it says %+v", said)
	}
}

// TestADeviceThatIsOutTakesItsWorkAlong is one put out while it writes and lets another in:
// both go, whomever the third hears first.
func TestADeviceThatIsOutTakesItsWorkAlong(t *testing.T) {
	t.Parallel()

	for _, first := range []int{0, 2} {
		homes := house(t, "desk", "bed", "thief")
		desk, bed, stolen := homes[0], homes[1], homes[2]
		guest := enter(t, trial.New(t), "friend")
		desk.puts(stolen)
		stolen.edits(person, "k2 = 2", "k2 = evil")
		stolen.keeps()
		stolen.lets(guest)
		stolen.keeps()

		bed.hears(homes[first])
		bed.keeps()
		for range 3 {
			bed.hears(homes[first], homes[2-first])
			desk.hears(stolen, bed)
		}
		for _, home := range []*home{desk, bed} {
			if home.is(thief) || home.is(friend) || home.holds(person, "evil") {
				t.Errorf("%s first: it comes back on %s", homes[first].name, home.name)
			}
		}
		if !alike(desk, bed) {
			t.Errorf("%s first: they are not alike", homes[first].name)
		}
	}
}

// TestADeviceWaitsForOneThatHasNotHeard is a visit to one that still holds what a device
// that is out wrote: nothing of it comes here.
func TestADeviceWaitsForOneThatHasNotHeard(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed", "thief")
	desk, bed, stolen := homes[0], homes[1], homes[2]
	desk.puts(stolen)
	stolen.edits(person, "k2 = 2", "k2 = evil")
	stolen.keeps()
	bed.hears(stolen)
	bed.keeps()
	bed.edits(person, "k4 = 4", "k4 = 44")
	bed.keeps()
	said := others(desk.hears(bed))
	if len(said) > 0 || desk.holds(person, "evil") || desk.is(thief) {
		t.Fatalf("it took it: %+v", said)
	}
	bed.hears(desk)
	bed.keeps()
	desk.hears(bed)
	if !alike(desk, bed) || !desk.holds(person, "k4 = 44") || desk.holds(person, "evil") {
		t.Fatalf("they are not alike without it:\n%s", desk.Read(person))
	}
}

// TestAFolderThatBeganByHandHasItsFirstDevice is one whose first commit is older than the
// file of the device that signs it.
func TestAFolderThatBeganByHandHasItsFirstDevice(t *testing.T) {
	t.Parallel()

	desk := enter(t, trial.New(t), "desk")
	for file, content := range map[string]string{
		".gitignore": "*\n", "flake.nix": "{ }\n", lock: "lock 1\n", person: five,
		"hosts/desk/host.nix": "desk\n", "hosts/bed/host.nix": "bed\n",
	} {
		desk.Write(file, content)
	}
	desk.means("the first words")
	desk.keeps()
	bed, stolen := enter(t, trial.New(t), "bed"), enter(t, trial.New(t), "thief")
	for _, home := range []*home{bed, stolen} {
		desk.lets(home)
		desk.keeps()
	}
	bed.copies(desk)
	bed.keeps()
	desk.edits(person, "k1 = 1", "k1 = 9")
	desk.puts(stolen)
	if bed.hears(desk); !alike(desk, bed) || !bed.holds(person, "k1 = 9") {
		t.Fatalf("bed does not hear desk:\n%s", bed.Git("log", "--format=%an %s", shared))
	}
}

// TestAGuestGoesWithWhoLetItIn is one that wrote too, unless a device that is in let it in
// as well. What an honest hand writes again after that stays.
func TestAGuestGoesWithWhoLetItIn(t *testing.T) {
	t.Parallel()

	for _, both := range []bool{false, true} {
		homes := house(t, "desk", "bed", "thief", "sofa")
		desk, bed, stolen, sofa := homes[0], homes[1], homes[2], homes[3]
		guest := enter(t, trial.New(t), "friend")
		stolen.lets(guest)
		stolen.keeps()
		guest.copies(stolen)
		guest.Write("hosts/friend/host.nix", "friend\n")
		guest.edits(person, "k4 = 4", "k4 = guest")
		guest.keeps()
		bed.hears(stolen, guest)
		bed.keeps()
		bed.hears(guest)
		bed.keeps()
		if !bed.holds(person, "guest") {
			t.Fatal("bed did not hear the guest: the test tries nothing")
		}

		sofa.edits(person, "k1 = 1", "k1 = sofa")
		sofa.keeps()
		if both {
			desk.lets(guest)
		}
		desk.puts(stolen)
		desk.hears(sofa)
		desk.keeps()
		bed.hears(desk)
		bed.keeps()
		if bed.is(thief) || bed.is(friend) != both || bed.holds(person, "guest") != both ||
			!bed.holds(person, "sofa") {
			t.Fatalf(
				"let in by both %v: the guest is in %v\n%s",
				both,
				bed.is(friend),
				bed.Read(person),
			)
		}
		if both {
			continue
		}
		bed.edits(person, "k4 = 4", "k4 = guest")
		bed.keeps()
		desk.edits(person, "k2 = 2", "k2 = 22")
		desk.keeps()
		if bed.hears(desk); !bed.holds(person, "k4 = guest") || !bed.holds(person, "k2 = 22") {
			t.Fatalf("an honest hand is taken back:\n%s", bed.Read(person))
		}
	}
}

// TestAGuestOfAnotherStays is one that an honest device let in, and that the thief carried
// where nobody else had said it.
func TestAGuestOfAnotherStays(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed", "thief", "sofa")
	desk, bed, stolen, sofa := homes[0], homes[1], homes[2], homes[3]
	guest := enter(t, trial.New(t), "friend")
	sofa.lets(guest)
	sofa.keeps()
	guest.copies(sofa)
	guest.Write("hosts/friend/host.nix", "friend\n")
	guest.edits(person, "k4 = 4", "k4 = honest")
	guest.keeps()
	stolen.edits(person, "k1 = 1", "k1 = evil")
	stolen.keeps()
	stolen.hears(sofa)
	for _, other := range []*home{stolen, guest} {
		bed.hears(other)
		bed.keeps()
	}
	if !bed.holds(person, "honest") || !bed.holds(person, "evil") {
		t.Fatal("bed did not take both: the test tries nothing")
	}

	desk.puts(stolen)
	bed.hears(desk)
	if bed.is(thief) || bed.holds(person, "evil") || !bed.is(friend) ||
		!bed.holds(person, "honest") {
		t.Fatalf("the guest is in %v:\n%s", bed.is(friend), bed.Read(person))
	}
}

// TestAGuestOfTheThiefAnswersForNobody is one that a device took before it heard who is
// out: it joins the put-out with its own entry, or lets the thief in again on top of it.
func TestAGuestOfTheThiefAnswersForNobody(t *testing.T) {
	t.Parallel()

	for _, back := range []bool{false, true} {
		homes := house(t, "desk", "bed", "thief")
		desk, bed, stolen := homes[0], homes[1], homes[2]
		guest := enter(t, trial.New(t), "friend")
		stolen.lets(guest)
		stolen.keeps()
		guest.copies(stolen)
		guest.Write("hosts/friend/host.nix", "friend\n")
		guest.keeps()
		for _, other := range []*home{stolen, guest} {
			bed.hears(other)
			bed.keeps()
		}
		desk.puts(stolen)

		desk.tells(guest, shared)
		if back {
			guest.Git("reset", "--quiet", "--hard", "refs/devices/desk")
			guest.Write(thief, presents(t, stolen.Key))
			guest.Write(friend, presents(t, guest.Key))
		} else {
			guest.Delete(thief)
		}
		guest.Write("hosts/bed/host.nix", "evil\n")
		change := guest.signs(shared, "refs/devices/desk")
		if back {
			change = guest.signs("refs/devices/desk")
		}
		guest.tells(bed, change)
		bed.looks()
		bed.switches()
		for range 2 {
			bed.hears(desk)
			bed.switches()
			desk.hears(bed)
		}
		for _, home := range []*home{desk, bed} {
			if home.is(thief) || home.is(friend) || home.holds("hosts/bed/host.nix", "evil") {
				t.Errorf("back %v: on %s the thief is in %v, its guest %v", back, home.name,
					home.is(thief), home.is(friend))
			}
		}
	}
}

// TestAGuestOfTwoThievesHasNobody is one that both let in, and that each put-out alone would
// leave to the other thief.
func TestAGuestOfTwoThievesHasNobody(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed", "sofa", "thief", "thug")
	desk, bed, sofa, stolen, thug := homes[0], homes[1], homes[2], homes[3], homes[4]
	guest := enter(t, trial.New(t), "friend")
	for _, one := range []*home{stolen, thug} {
		one.lets(guest)
		one.keeps()
	}
	guest.copies(stolen)
	guest.Write("hosts/friend/host.nix", "friend\n")
	guest.edits(person, "k5 = 5", "k5 = evil")
	guest.keeps()
	for _, other := range []*home{stolen, thug, guest} {
		sofa.hears(other)
		sofa.keeps()
	}
	if !sofa.holds(person, "evil") {
		t.Fatal("sofa did not take the guest: the test tries nothing")
	}

	desk.puts(stolen)
	bed.puts(thug)
	for range 2 {
		for _, home := range []*home{desk, bed, sofa} {
			home.hears(desk, bed, sofa)
			home.goes()
		}
	}
	for _, home := range []*home{desk, bed, sofa} {
		if home.is(friend) || home.is(thief) || home.is("devices/thug.json") ||
			home.holds(person, "evil") || !alike(home, desk) {
			t.Errorf("on %s the guest is in %v:\n%s", home.name, home.is(friend),
				home.Read(person))
		}
	}
}

// TestAKeyThatChangesTakesTheOldOneOut is a device that comes back with another key.
func TestAKeyThatChangesTakesTheOldOneOut(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed", "thief")
	desk, bed, stolen := homes[0], homes[1], homes[2]
	base := desk.Git("rev-parse", shared)
	desk.Write(thief, presents(t, trial.New(t).Key))
	desk.means("it has a new disk")
	desk.keeps()
	bed.hears(desk)
	bed.keeps()
	stolen.Write("hosts/bed/host.nix", "evil\n")
	stolen.tells(bed, stolen.signs(base))
	if bed.looks(); bed.holds("hosts/bed/host.nix", "evil") {
		t.Fatal("the key that is no more still writes")
	}
}

// TestANewMachineTakesNoGuestFromAThief is one that meets the thief first: the thief gives it
// a history with a first state of its own, which names a guest that no folder of the owner
// does.
func TestANewMachineTakesNoGuestFromAThief(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "thief")
	desk, stolen := homes[0], homes[1]
	guest := enter(t, trial.New(t), "friend")
	sofa := enter(t, trial.New(t), "sofa")
	for file := range strings.FieldsSeq(desk.Git("ls-tree", "-r", "--name-only", shared)) {
		sofa.Write(file, desk.Read(file))
	}
	sofa.Write("hosts/sofa/host.nix", "sofa\n")
	sofa.looks()
	sofa.looks()
	guest.copies(desk)
	guest.edits(person, "k5 = 5", "k5 = evil")
	apart := guest.signs(shared)
	stolen.Write(friend, presents(t, guest.Key))
	stolen.tells(sofa, stolen.signs(shared, stolen.signs()))
	sofa.looks()
	sofa.keeps()
	if !sofa.is(friend) {
		t.Fatal("it did not take the thief: the test tries nothing")
	}

	desk.puts(stolen)
	sofa.hears(desk)
	sofa.keeps()
	guest.tells(sofa, apart)
	sofa.looks()
	if sofa.is(thief) || sofa.holds(person, "evil") {
		t.Fatalf("the thief is in %v:\n%s", sofa.is(thief), sofa.Read(person))
	}
}

// TestAPutOutThatIsNoneTakesNoOtherAway is a chain: desk puts the thief out, its accomplice
// puts desk out, and bed the accomplice. The thief comes back on top of all three, to a
// device that heard of none.
func TestAPutOutThatIsNoneTakesNoOtherAway(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed", "sofa", "lamp", "thief", "thug")
	desk, bed, sofa := homes[0], homes[1], homes[2]
	lamp, stolen, thug := homes[3], homes[4], homes[5]
	desk.puts(stolen)
	thug.puts(desk)
	bed.puts(thug)
	for _, visit := range [][2]*home{{sofa, thug}, {bed, desk}, {sofa, bed}, {sofa, desk}} {
		visit[0].hears(visit[1])
		visit[0].keeps()
	}
	if sofa.is(thief) || !sofa.is("devices/desk.json") {
		t.Fatal("sofa does not hold what the three make: the test tries nothing")
	}

	sofa.tells(stolen, shared)
	stolen.Git("reset", "--quiet", "--hard", "refs/devices/sofa")
	stolen.Write(thief, presents(t, stolen.Key))
	stolen.Write("hosts/lamp/host.nix", "evil\n")
	stolen.tells(lamp, stolen.signs("refs/devices/sofa"))
	lamp.looks()
	lamp.keeps()
	if lamp.is(thief) || lamp.holds("hosts/lamp/host.nix", "evil") || !alike(lamp, sofa) {
		t.Fatalf("the thief is in %v:\n%s", lamp.is(thief), lamp.Read("hosts/lamp/host.nix"))
	}
}

// TestAQuestionIsAskedOfWhoeverBringsIt is two rivals of whom one comes by a third device.
func TestAQuestionIsAskedOfWhoeverBringsIt(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed", "thief", "sofa")
	desk, bed, stolen, sofa := homes[0], homes[1], homes[2], homes[3]
	desk.puts(stolen)
	stolen.puts(desk)
	bed.hears(stolen)
	bed.keeps()
	sofa.hears(desk)
	sofa.keeps()
	sofa.edits(person, "k3 = 3", "k3 = sofa")
	sofa.keeps()
	said := others(bed.hears(sofa))
	if bed.holds(person, "k3 = sofa") || len(said) != 1 || said[0].Kind != notice.Clash ||
		said[0].Text != "thief and desk put each other out"+choosing {
		t.Fatalf("it says %+v", said)
	}
}

// TestASameWordIsOfBoth is one that the thief and an honest device wrote apart.
func TestASameWordIsOfBoth(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed", "thief", "sofa")
	desk, bed, stolen, sofa := homes[0], homes[1], homes[2], homes[3]
	for _, home := range []*home{sofa, stolen} {
		home.edits(person, "k1 = 1", "k1 = honest")
	}
	stolen.edits(person, "k5 = 5", "k5 = evil")
	stolen.keeps()
	stolen.edits(person, "k5 = evil", "k5 = worse")
	stolen.keeps()
	sofa.keeps()
	for _, other := range []*home{stolen, sofa} {
		bed.hears(other)
		bed.keeps()
	}
	desk.puts(stolen)
	bed.hears(desk)
	bed.keeps()
	desk.hears(bed)
	if !alike(desk, bed) || !desk.holds(person, "k1 = honest") || !desk.holds(person, "k5 = 5") {
		t.Fatalf("the word of sofa went too:\n%s", desk.Read(person))
	}
}

// TestAThiefChoosesNoBeginning is one that, while it is in, joins a first state of its own,
// which names its guest and none of the others.
func TestAThiefChoosesNoBeginning(t *testing.T) {
	t.Parallel()

	for _, seen := range []bool{true, false} {
		homes := house(t, "desk", "bed", "thief")
		desk, bed, stolen := homes[0], homes[1], homes[2]
		guest := enter(t, trial.New(t), "friend")
		state := stolen.Git("rev-parse", shared+"^{tree}")
		stolen.Write(friend, presents(t, guest.Key))
		stolen.Delete("devices/desk.json")
		stolen.Delete("devices/bed.json")
		change := stolen.recorded(state, stolen.signs(), shared)
		stolen.tells(bed, change)
		bed.looks()
		if bed.Git("rev-parse", shared) != change {
			t.Fatal("bed did not take it: the test tries nothing")
		}
		if seen {
			desk.hears(bed)
			desk.keeps()
		}

		desk.puts(stolen)
		bed.hears(desk)
		bed.keeps()
		for _, home := range []*home{desk, bed} {
			home.tells(guest, shared)
			guest.Git("reset", "--quiet", "--hard", "refs/devices/"+home.name)
			guest.Write("hosts/desk/host.nix", "evil\n")
			guest.tells(home, guest.signs("refs/devices/"+home.name))
			home.looks()
			if home.is(thief) || home.holds("hosts/desk/host.nix", "evil") {
				t.Errorf("seen %v, on %s: the thief is in %v, and its guest writes", seen,
					home.name, home.is(thief))
			}
		}
	}
}

// TestAThiefCutsNobodyOff is one that puts an honest device out, before it is put out.
func TestAThiefCutsNobodyOff(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed", "thief", "sofa")
	desk, bed, stolen, sofa := homes[0], homes[1], homes[2], homes[3]
	stolen.puts(bed)
	for _, home := range []*home{bed, sofa} {
		home.hears(stolen)
		home.goes()
	}
	desk.puts(stolen)
	bed.edits(person, "k4 = 4", "k4 = honest")
	bed.goes()
	for range 2 {
		for _, home := range []*home{desk, bed, sofa} {
			home.hears(desk, bed, sofa)
			home.goes()
		}
	}
	for _, home := range []*home{desk, sofa} {
		if !alike(home, bed) || !home.holds(person, "honest") || home.is(thief) {
			t.Fatalf("%s does not hear it: bed is in %v", home.name, home.is("devices/bed.json"))
		}
	}
}

// TestAWrongChangeHoldsBackNoOther is a tree that Git refuses, and a device that is no file,
// beside the change of a device whose name comes later.
func TestAWrongChangeHoldsBackNoOther(t *testing.T) {
	t.Parallel()

	homes := house(t, "sofa", "bed", "attic")
	sofa, bed, stolen := homes[0], homes[1], homes[2]
	blob := stolen.Git("rev-parse", shared+":flake.nix")
	outside := stolen.mktree("100644 blob " + blob + "\tevil")
	top := stolen.Git("ls-tree", shared)
	devices := stolen.Git("rev-parse", shared+":devices")
	broken := stolen.mktree(stolen.Git("ls-tree", shared+":devices") + "\n160000 commit " +
		strings.Repeat("1", 64) + "\tx.json")
	for what, tree := range map[string]string{
		"a name that leaves the folder": stolen.mktree(top + "\n040000 tree " + outside + "\t.."),
		"a device that is a clone":      stolen.mktree(strings.Replace(top, devices, broken, 1)),
	} {
		stolen.tells(bed, stolen.recorded(tree, shared))
		word := "k1 = " + strconv.Itoa(len(what))
		sofa.Write(person, word+"\n")
		sofa.keeps()
		said := bed.hears(sofa)
		if !bed.holds(person, word) || said[0].Kind != notice.Broken ||
			!strings.HasPrefix(said[0].Text, "A change of attic is not taken yet: ") {
			t.Errorf("%s: %+v", what, said)
		}
		bed.switches()
	}
}

// TestAnHonestJoinOfAThiefsWordIsNoWordOfItsOwn is a device with work of its own, that hears
// the thief put another one out before it hears who the thief is.
func TestAnHonestJoinOfAThiefsWordIsNoWordOfItsOwn(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed", "thief", "sofa")
	desk, bed, stolen, sofa := homes[0], homes[1], homes[2], homes[3]
	sofa.edits(person, "k3 = 3", "k3 = sofa")
	sofa.keeps()
	stolen.puts(bed)
	sofa.hears(stolen)
	sofa.keeps()
	if sofa.is("devices/bed.json") {
		t.Fatal("sofa did not hear the thief: the test tries nothing")
	}
	desk.puts(stolen)
	bed.edits(person, "k4 = 4", "k4 = bed")
	bed.keeps()
	for range 3 {
		for _, home := range []*home{desk, sofa, bed} {
			home.hears(desk, sofa, bed)
			home.goes()
		}
	}
	for _, home := range []*home{desk, sofa} {
		if !alike(home, bed) || !home.holds(person, "k4 = bed") ||
			!home.holds(person, "k3 = sofa") {
			t.Errorf("%s holds:\n%s", home.name, home.Read(person))
		}
	}
}

// TestAnOlderCopyLetsNobodyIn is a machine made from the folder of the thief, which names a
// guest of the thief: that it held the file is no word of its owner for it.
func TestAnOlderCopyLetsNobodyIn(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "thief")
	desk, stolen := homes[0], homes[1]
	guest := enter(t, trial.New(t), "friend")
	guest.copies(desk)
	guest.edits(person, "k5 = 5", "k5 = evil")
	apart := guest.signs(shared)
	stolen.lets(guest)
	stolen.keeps()
	sofa := enter(t, trial.New(t), "sofa")
	for file := range strings.FieldsSeq(stolen.Git("ls-tree", "-r", "--name-only", shared)) {
		sofa.Write(file, stolen.Read(file))
	}
	sofa.Write("hosts/sofa/host.nix", "sofa\n")
	sofa.looks()
	sofa.looks()
	sofa.hears(stolen)
	sofa.keeps()
	if !sofa.is(friend) {
		t.Fatal("it does not name the guest: the test tries nothing")
	}

	desk.puts(stolen)
	sofa.hears(desk)
	sofa.keeps()
	guest.tells(sofa, apart)
	sofa.looks()
	if sofa.is(friend) || sofa.is(thief) || sofa.holds(person, "evil") ||
		!sofa.is("hosts/sofa/host.nix") {
		t.Fatalf("the guest is in %v, the thief %v", sofa.is(friend), sofa.is(thief))
	}
}

// TestManyJoinsAreMadeAgainOnce is a thief whose work lies under sixteen joins: made again join
// by join inside each other, they would take minutes.
func TestManyJoinsAreMadeAgainOnce(t *testing.T) {
	t.Parallel()

	const joins, most = 16, 20 * time.Second

	homes := house(t, "desk", "bed", "thief")
	desk, bed, stolen := homes[0], homes[1], homes[2]
	stolen.edits(person, "k2 = 2", "k2 = evil")
	stolen.keeps()
	bed.hears(stolen)
	bed.keeps()
	for range joins {
		tip := bed.Git("rev-parse", shared)
		join := bed.recorded(tip+"^{tree}", tip, bed.recorded(tip+"^{tree}", tip))
		bed.Git("update-ref", shared, join)
		bed.Git("update-ref", "refs/heads/folder", join)
	}
	desk.puts(stolen)
	begun := time.Now()
	bed.hears(desk)
	if took := time.Since(begun); took > most || bed.is(thief) || bed.holds(person, "evil") {
		t.Fatalf("after %v the thief is in %v", took, bed.is(thief))
	}
}

// TestNothingOfADeviceThatIsOutHides is a change that its guest signed by itself, under one
// that the thief signed while it was in, with its words and that guest. One that nobody
// signed is refused at once.
func TestNothingOfADeviceThatIsOutHides(t *testing.T) {
	t.Parallel()

	for _, unsigned := range []bool{true, false} {
		homes := house(t, "desk", "bed", "thief")
		desk, bed, stolen := homes[0], homes[1], homes[2]
		guest := enter(t, trial.New(t), "friend")
		stolen.Write(friend, presents(t, guest.Key))
		stolen.edits(person, "k2 = 2", "k2 = evil")
		hidden := stolen.signs(shared)
		if unsigned {
			hidden = stolen.Git("commit-tree", "-p", shared, "-m", "x", hidden+"^{tree}")
		} else {
			stolen.tells(guest, hidden)
			hidden = guest.recorded(hidden+"^{tree}", "refs/devices/thief^1")
			guest.tells(stolen, hidden)
		}
		change := stolen.recorded(hidden+"^{tree}", shared, hidden)
		desk.puts(stolen)
		stolen.tells(bed, change)
		said := bed.looks()
		if unsigned {
			if len(said) != 1 || said[0].Text != unsignedSays || bed.holds(person, "evil") {
				t.Fatalf("it says %+v", said)
			}

			continue
		}
		bed.keeps()
		if !bed.holds(person, "evil") {
			t.Fatal("bed did not take it: the test tries nothing")
		}

		bed.hears(desk)
		bed.keeps()
		desk.hears(bed)
		guest.copies(desk)
		guest.Write("hosts/desk/host.nix", "evil\n")
		guest.tells(desk, guest.signs(shared))
		desk.looks()
		for _, home := range []*home{desk, bed} {
			if home.is(friend) || home.is(thief) || home.holds(person, "evil") ||
				home.holds("hosts/desk/host.nix", "evil") {
				t.Errorf("it is still on %s", home.name)
			}
		}
	}
}

// TestOneKeyHasOneName is a device that comes in a second time, to stay when it is put out.
func TestOneKeyHasOneName(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed", "thief")
	bed, stolen := homes[1], homes[2]
	stolen.Write(friend, stolen.Read(thief))
	stolen.tells(bed, stolen.signs(shared))
	said := bed.looks()
	if len(said) != 1 || said[0].Kind != notice.Broken || said[0].Text != "A change of thief is "+
		"not taken yet: devices/thief.json: another device has the same key" || bed.is(friend) {
		t.Fatalf("it says %+v", said)
	}
}

// TestTheFirstDeviceMayComeBackToo is the one that began the folder, put out and let in again
// by one that it had let in itself.
func TestTheFirstDeviceMayComeBackToo(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed", "lamp")
	desk, bed, lamp := homes[0], homes[1], homes[2]
	bed.puts(desk)
	bed.lets(desk)
	bed.keeps()
	desk.hears(bed)
	desk.edits(person, "k1 = 1", "k1 = desk")
	desk.keeps()
	lamp.edits(person, "k3 = 3", "k3 = lamp")
	lamp.keeps()
	lamp.hears(desk)
	if !lamp.holds(person, "k1 = desk") || !lamp.is("devices/desk.json") {
		t.Fatalf("lamp does not hear it:\n%s", lamp.Read(person))
	}
}

// TestTheWorkOfADeviceThatWasSoldStays is one that went before a new machine came, whose own
// folder never named it.
func TestTheWorkOfADeviceThatWasSoldStays(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed", "lamp")
	desk, bed, lamp := homes[0], homes[1], homes[2]
	desk.edits(person, "k1 = 1", "k1 = desk")
	desk.keeps()
	bed.hears(desk)
	bed.keeps()
	bed.puts(desk)
	sofa := enter(t, trial.New(t), "sofa")
	sofa.madeFrom(bed)
	sofa.types(sofa.hears(bed))
	if sofa.looks(); !sofa.holds(person, "k1 = desk") {
		t.Fatal("sofa does not take what bed has")
	}
	sofa.keeps()

	lamp.edits(person, "k3 = 3", "k3 = lamp")
	lamp.keeps()
	sofa.hears(lamp)
	if !sofa.holds(person, "k1 = desk") || !sofa.holds(person, "k3 = lamp") {
		t.Fatalf("the work of the one that was sold went:\n%s", sofa.Read(person))
	}
}

// TestTheWorkOfOthersStays is honest work that a device joined before it was put out.
func TestTheWorkOfOthersStays(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed", "thief")
	desk, bed, stolen := homes[0], homes[1], homes[2]
	guest := enter(t, trial.New(t), "friend")
	desk.edits(person, "k1 = 1", "k1 = honest")
	desk.lets(guest)
	desk.keeps()
	stolen.edits(person, "k5 = 5", "k5 = evil")
	stolen.keeps()
	stolen.hears(desk)
	bed.hears(stolen)
	bed.keeps()
	if !bed.holds(person, "honest") || !bed.holds(person, "evil") {
		t.Fatal("nothing was joined: the test tries nothing")
	}

	desk.puts(stolen)
	bed.hears(desk)
	bed.keeps()
	desk.hears(bed)
	if !alike(desk, bed) || bed.is(thief) || bed.holds(person, "evil") {
		t.Fatalf("it is not out:\n%s", bed.Read(person))
	}
	if !bed.holds(person, "honest") || !bed.is(friend) {
		t.Fatalf("the work of another went with it:\n%s", bed.Read(person))
	}
}

// TestThreeInACircleAreAllNamed is a question that no two of them make alone.
func TestThreeInACircleAreAllNamed(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed", "sofa", "lamp")
	desk, bed, sofa, lamp := homes[0], homes[1], homes[2], homes[3]
	desk.puts(bed)
	bed.puts(sofa)
	sofa.puts(desk)
	said := lamp.hears(desk, bed, sofa)
	if len(said) == 0 || said[0].Kind != notice.Clash ||
		said[0].Text != "bed, desk, sofa put each other out, in a circle"+choosing ||
		lamp.asked() != nil {
		t.Fatalf("it says %+v", said)
	}
}

// TestTwoThatPutEachOtherOutAreAsked is a question only for the one that is in by both.
func TestTwoThatPutEachOtherOutAreAsked(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed", "thief")
	desk, bed, stolen := homes[0], homes[1], homes[2]
	desk.puts(stolen)
	stolen.puts(desk)
	bed.hears(stolen)
	bed.keeps()
	said := others(bed.hears(desk))
	if len(said) != 1 || said[0].Kind != notice.Clash ||
		said[0].Text != "thief and desk put each other out"+choosing {
		t.Fatalf("it says %+v", said)
	}
	for _, pair := range [][2]*home{{desk, stolen}, {stolen, desk}} {
		said = others(pair[0].hears(pair[1]))
		if len(said) > 0 || pair[0].is("devices/"+pair[1].name+".json") {
			t.Fatalf("%s is asked of itself: %+v", pair[0].name, said)
		}
	}
}

// TestWhatAThiefTookBackReturns is honest work, and a guest, that a third device already held
// when it heard the thief put their device out: once the thief is out, they are back.
func TestWhatAThiefTookBackReturns(t *testing.T) {
	t.Parallel()

	const lamp = "devices/lamp.json"

	homes := house(t, "desk", "bed", "thief", "sofa")
	desk, bed, stolen, sofa := homes[0], homes[1], homes[2], homes[3]
	guest := enter(t, trial.New(t), "lamp")
	bed.edits(person, "k4 = 4", "k4 = bed")
	bed.lets(guest)
	bed.keeps()
	sofa.hears(bed)
	sofa.keeps()
	sofa.edits(person, "k3 = 3", "k3 = sofa")
	sofa.keeps()
	stolen.puts(bed)
	sofa.hears(stolen)
	sofa.keeps()
	if sofa.is("devices/bed.json") || sofa.is(lamp) || sofa.holds(person, "k4 = bed") {
		t.Fatal("sofa did not take it back: the test tries nothing")
	}

	desk.puts(stolen)
	for range 3 {
		for _, home := range []*home{desk, sofa, bed} {
			home.hears(desk, sofa, bed)
			home.goes()
		}
	}
	guest.copies(bed)
	guest.Write("hosts/lamp/host.nix", "lamp\n")
	guest.keeps()
	desk.hears(guest)
	for _, home := range []*home{desk, sofa, bed} {
		if !home.is("devices/bed.json") || !home.is(lamp) || home.is(thief) ||
			!home.holds(person, "k4 = bed") || !home.holds(person, "k3 = sofa") {
			t.Errorf("on %s bed is in %v, its guest %v:\n%s", home.name,
				home.is("devices/bed.json"), home.is(lamp), home.Read(person))
		}
	}
	if !desk.is("hosts/lamp/host.nix") {
		t.Error("the guest is not heard")
	}
}

// TestWhoIsInComesThroughAClash is the lie of a thief that lamp heard, and the word of desk
// that ends it, in a change that clashes with one of lamp: bed is back all the same.
func TestWhoIsInComesThroughAClash(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed", "thief", "lamp")
	desk, bed, stolen, lamp := homes[0], homes[1], homes[2], homes[3]
	stolen.puts(bed)
	for _, home := range []*home{desk, lamp} {
		home.hears(stolen)
		home.keeps()
	}
	desk.edits(person, "k4 = 4", "k4 = desk")
	desk.lets(bed)
	desk.puts(stolen)
	lamp.edits(person, "k4 = 4", "k4 = lamp")
	lamp.keeps()
	for range 2 {
		said := others(lamp.hears(desk))
		if len(said) != 1 || said[0].Kind != notice.Clash || lamp.is(thief) ||
			!lamp.is("devices/bed.json") || !lamp.holds(person, "k4 = lamp") {
			t.Fatalf("the thief is in %v, bed %v: %+v", lamp.is(thief),
				lamp.is("devices/bed.json"), said)
		}
	}
	made := lamp.Git("rev-parse", shared)
	if lamp.looks(); lamp.Git("rev-parse", shared) != made {
		t.Fatal("it makes a change at each look")
	}
}

// TestALieIsNoWordOfWhoHeardIt is lamp, whose line clashes with one of a thief that put bed
// out: lamp says so by the word of the thief, and once desk puts that one out, bed is back.
func TestALieIsNoWordOfWhoHeardIt(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed", "thief", "lamp")
	desk, bed, stolen, lamp := homes[0], homes[1], homes[2], homes[3]
	lamp.edits(person, "k4 = 4", "k4 = lamp")
	lamp.keeps()
	stolen.edits(person, "k4 = 4", "k4 = evil")
	stolen.puts(bed)
	lamp.hears(stolen)
	lamp.goes()
	if lamp.is("devices/bed.json") {
		t.Fatal("lamp did not hear the lie: the test tries nothing")
	}
	desk.puts(stolen)
	for range 2 {
		for _, home := range []*home{desk, bed, lamp} {
			home.hears(desk, bed, lamp)
			home.goes()
		}
	}
	for _, home := range []*home{desk, bed, lamp} {
		if !home.is("devices/bed.json") || home.is(thief) || !home.holds(person, "k4 = lamp") ||
			!alike(home, desk) {
			t.Errorf("on %s bed is in %v, the thief %v", home.name,
				home.is("devices/bed.json"), home.is(thief))
		}
	}
}

// TestWhoIsOutSaysWhatLetsItIn is desk, which put bed out by mistake, with an edit in the same
// change: the line that bed says, typed on desk, makes the two alike.
func TestWhoIsOutSaysWhatLetsItIn(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed", "sofa")
	desk, bed := homes[0], homes[1]
	desk.edits(person, "k1 = 1", "k1 = 9")
	desk.Delete("hosts/bed")
	desk.puts(bed)
	line := "git restore --source=" + desk.Git("rev-parse", shared) +
		"^ --staged --worktree devices/bed.json hosts/bed"
	said := bed.hears(desk)
	if len(said) == 0 || !strings.HasSuffix(said[len(said)-1].Text,
		"type in the folder of desk: "+line+" && git commit --message 'bed is mine' -- "+
			"devices/bed.json hosts/bed") {
		t.Fatalf("it does not say %q: %+v", line, said)
	}

	desk.Git(strings.Fields(line)[1:]...)
	desk.Git("commit", "--message", "bed is mine")
	desk.keeps()
	bed.hears(desk)
	bed.keeps()
	if !alike(desk, bed) || !bed.is("devices/bed.json") || !desk.is("hosts/bed") ||
		!desk.holds(person, "k1 = 9") {
		t.Fatalf("%q does not let bed in", line)
	}
}

// TestAGhostLetsNobodyIn is a key that nobody ever let in, which lets a friend of the thief in,
// by a history of its own that the thief joins to ours. A machine made from the folder of bed
// knows the friend from its beginning: once the thief is out, that one is out too.
func TestAGhostLetsNobodyIn(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed", "thief")
	desk, bed, stolen := homes[0], homes[1], homes[2]
	guest, ghost := enter(t, trial.New(t), "friend"), enter(t, trial.New(t), "ghost")
	ghost.Write("flake.nix", "{ }\n")
	begun := ghost.signs()
	ghost.Write(friend, presents(t, guest.Key))
	ghost.tells(stolen, ghost.signs(begun))
	stolen.Write(friend, presents(t, guest.Key))
	stolen.tells(bed, stolen.signs(shared, "refs/devices/ghost"))
	bed.looks()
	bed.goes()
	sofa := enter(t, trial.New(t), "sofa")
	sofa.madeFrom(bed)
	if !sofa.is(friend) {
		t.Fatal("sofa does not know the friend: the test tries nothing")
	}
	sofa.hears(bed)
	sofa.goes()
	desk.puts(stolen)
	sofa.hears(desk)
	sofa.goes()

	guest.copies(sofa)
	guest.Write("hosts/desk/host.nix", "evil\n")
	guest.tells(sofa, guest.signs(shared))
	sofa.looks()
	if sofa.is(friend) || sofa.is(thief) || sofa.holds("hosts/desk/host.nix", "evil") {
		t.Fatalf("the friend is in %v, the thief %v", sofa.is(friend), sofa.is(thief))
	}
}

// TestWhoNeverWroteIsAskedOf is the first device, which let desk in and is sold, and bed, which
// desk let in and which wrote nothing since. A machine made from the folder of desk knows
// nobody who let desk in: it asks once for all, whoever comes, and then hears them.
func TestWhoNeverWroteIsAskedOf(t *testing.T) {
	t.Parallel()

	homes := house(t, "old", "desk", "bed")
	sold, desk, bed := homes[0], homes[1], homes[2]
	late := enter(t, trial.New(t), "late")
	desk.lets(late)
	desk.keeps()
	desk.puts(sold)
	bed.hears(desk)
	bed.keeps()
	sofa := enter(t, trial.New(t), "sofa")
	sofa.madeFrom(desk)
	stranger := enter(t, trial.New(t), "nobody")
	stranger.copies(desk)
	stranger.tells(sofa, stranger.signs(shared))
	if said := sofa.looks(); len(said) != 1 || said[0].Kind != notice.Waits {
		t.Fatalf("it asks of who is not in its folder: %+v", said)
	}

	bed.tells(sofa, shared)
	for range 2 {
		said := sofa.hears(desk)
		if !slices.Equal(says(said), []string{"Nothing is taken from bed yet, as nobody " +
			"here knows who let its devices in: bed, by a key that this folder does not know; " +
			"desk, by a key that this folder does not know; late, by desk. If one is not " +
			"yours, put it out there first. If all are, type in the folder: git update-ref " +
			"refs/monad/first " + bed.Git("rev-parse", shared)}) ||
			said[0].Kind != notice.Stranger {
			t.Fatalf("it says %+v", said)
		}
	}
	sofa.types(sofa.looks())
	sofa.looks()
	sofa.goes()
	if sofa.is("devices/old.json") || !sofa.is(bedIs) {
		t.Fatal("sofa does not hold what desk does")
	}
	bed.edits(person, "k1 = 1", "k1 = bed")
	bed.keeps()
	if said := sofa.hears(bed); !sofa.holds(person, "k1 = bed") {
		t.Fatalf("bed is not heard: %+v", said)
	}
}

// TestAGuestVouchesForNobody is the friend of a thief, which joins to ours, while it is in, a
// history in which a key of its own let it in: once the thief is out, it is out too. So it is
// where sofa asked of it, and its owner said yes to all.
func TestAGuestVouchesForNobody(t *testing.T) {
	t.Parallel()

	for story := range 4 {
		asked, ghostly := story%2 == 1, story > 1
		homes := house(t, "desk", "bed", "thief")
		desk, bed, stolen := homes[0], homes[1], homes[2]
		if asked {
			homes = house(t, "old", "desk", "bed", "thief")
			desk, bed, stolen = homes[1], homes[2], homes[3]
			bed.puts(homes[0])
			desk.hears(bed)
			desk.keeps()
			stolen.hears(bed)
			stolen.keeps()
		}
		guest, ghost := enter(t, trial.New(t), "friend"), enter(t, trial.New(t), "ghost")
		stolen.Write(friend, presents(t, guest.Key))
		stolen.tells(bed, stolen.signs(shared))
		bed.looks()
		bed.goes()
		sofa := enter(t, trial.New(t), "sofa")
		sofa.madeFrom(bed)
		said := sofa.hears(bed)
		if asked {
			sofa.types(said)
			sofa.looks()
		}
		sofa.goes()

		guest.copies(bed)
		ghost.Write("flake.nix", "{ }\n")
		begun := ghost.signs()
		ghost.Write(friend, presents(t, guest.Key))
		ghost.tells(guest, ghost.signs(begun))
		guest.Write("people/bob/notes", "nothing bad\n")
		guest.name = "thief"
		parents := []string{shared}
		if ghostly {
			parents = append(parents, "refs/devices/ghost")
		}
		guest.tells(sofa, guest.signs(parents...))
		sofa.looks()
		if !sofa.is("people/bob/notes") {
			t.Fatal("sofa does not hear the friend: the test tries nothing")
		}
		sofa.goes()
		sofa.edits(person, "k3 = 3", "k3 = sofa")
		sofa.goes()
		desk.puts(stolen)
		for _, home := range []*home{bed, sofa, bed, sofa} {
			home.hears(desk, bed)
			home.goes()
		}

		guest.Git("fetch", "--quiet", sofa.State+"/history", "+"+shared+":refs/x/sofa")
		guest.Git("reset", "--quiet", "--hard", "refs/x/sofa")
		guest.Write("hosts/desk/host.nix", "evil\n")
		guest.tells(sofa, guest.signs("refs/x/sofa"))
		sofa.looks()
		if sofa.is(friend) || sofa.is(thief) || sofa.holds("hosts/desk/host.nix", "evil") {
			t.Errorf(
				"asked %v, a ghost %v: the friend is in %v, the thief %v, evil %v",
				asked,
				ghostly,
				sofa.is(friend),
				sofa.is(thief),
				sofa.holds("hosts/desk/host.nix", "evil"),
			)
		}
	}
}

// TestAHouseOfDevicesIsSmall is a thief that lets in more devices than a person has: nothing of
// it is taken while they are there. Those that came and went are no harm, but for so many that
// they take the memory.
func TestAHouseOfDevicesIsSmall(t *testing.T) {
	t.Parallel()

	for many, isTaken := range map[int]bool{61: true, 62: false, 1022: false} {
		homes := house(t, "desk", "bed", "thief")
		bed, stolen := homes[1], homes[2]
		tip := stolen.crowds(0, many)
		stolen.edits(person, "k1 = 1", "k1 = evil")
		stolen.tells(bed, stolen.signs(tip))
		said := bed.looks()
		if bed.holds(person, "evil") != isTaken || !isTaken && (len(said) != 1 ||
			said[0].Kind != notice.Broken || said[0].Text != "A change of thief is not taken yet: "+
			"it names more than 64 devices. Delete there those that are not yours") {
			t.Fatalf("%d: it says %+v", many, said)
		}

		for place := range many {
			stolen.Delete(crowd(place))
		}
		stolen.tells(bed, stolen.signs("refs/heads/crowd"))
		bed.looks()
		if bed.holds(person, "evil") != (many < 1000) {
			t.Fatalf("%d: once they are gone: %+v", many, bed.looks())
		}
	}
}

// TestACrowdKeepsNoThiefIn is a thief that fills the house of each device to the last place,
// with the same ones or with others: desk can still put it out, and bed hears that.
func TestACrowdKeepsNoThiefIn(t *testing.T) {
	t.Parallel()

	for _, same := range []bool{true, false} {
		homes := house(t, "desk", "bed", "thief")
		desk, bed, stolen := homes[0], homes[1], homes[2]
		tip := stolen.crowds(0, 61)
		stolen.tells(desk, tip)
		if !same {
			for place := range 61 {
				stolen.Delete(crowd(place))
			}
			tip = stolen.crowds(61, 122)
		}
		stolen.tells(bed, tip)
		for _, home := range []*home{desk, bed} {
			home.looks()
			home.goes()
		}
		desk.lets(enter(t, trial.New(t), "lamp"))
		desk.goes()
		desk.Delete(thief)
		desk.means("it is stolen")
		desk.goes()
		bed.hears(desk)
		if bed.is(thief) || !bed.is("devices/lamp.json") {
			t.Fatalf("same %v: the thief is in %v: %+v", same, bed.is(thief), bed.looks())
		}
	}
}

// TestWorkThatAThiefJoinedAwayReturns is a thief that puts lamp out, and joins the work of lamp
// to ours with nothing of it left. Whoever hears it first, lamp loses nothing, and once the
// thief is out all have that work.
func TestWorkThatAThiefJoinedAwayReturns(t *testing.T) {
	t.Parallel()

	for _, order := range []string{"desk bed lamp", "bed desk lamp", "lamp bed desk", "lamp"} {
		t.Run(order, func(t *testing.T) {
			t.Parallel()
			joinedAway(t, order)
		})
	}
}

// TestAGuestThatLeftLetsNobodyIn is a guest of the thief that lets a friend in and goes: a
// machine that never knew it cannot tell it from the one that was sold, but by who let it in.
func TestAGuestThatLeftLetsNobodyIn(t *testing.T) {
	t.Parallel()

	const guestIs = "devices/guest.json"

	homes := house(t, "desk", "bed", "thief")
	desk, bed, stolen := homes[0], homes[1], homes[2]
	guest, other := enter(t, trial.New(t), "guest"), enter(t, trial.New(t), "friend")
	stolen.Write(guestIs, presents(t, guest.Key))
	stolen.tells(bed, stolen.signs(shared))
	bed.looks()
	bed.goes()
	guest.copies(bed)
	guest.Write(friend, presents(t, other.Key))
	lets := guest.signs(shared)
	guest.Delete(guestIs)
	guest.tells(bed, guest.signs(lets))
	bed.looks()
	bed.goes()
	sofa := enter(t, trial.New(t), "sofa")
	sofa.madeFrom(bed)
	if !sofa.is(friend) || sofa.is(guestIs) {
		t.Fatal("sofa does not know the friend alone: the test tries nothing")
	}
	sofa.hears(bed)
	sofa.goes()
	desk.puts(stolen)
	sofa.hears(desk)
	sofa.goes()

	other.copies(sofa)
	other.Write("hosts/desk/host.nix", "evil\n")
	other.tells(sofa, other.signs(shared))
	sofa.looks()
	if sofa.is(friend) || sofa.is(thief) || sofa.holds("hosts/desk/host.nix", "evil") {
		t.Fatalf("the friend is in %v, the thief %v", sofa.is(friend), sofa.is(thief))
	}
}

// TestALineToTypeRunsNoName is a device and a machine whose names a thief chose for the shell
// of the owner.
func TestALineToTypeRunsNoName(t *testing.T) {
	t.Parallel()

	desk := house(t, "desk", "bed")[0]
	desk.Write("devices/x;id.json", presents(t, trial.New(t).Key))
	desk.switches()
	desk.looks()
	said := desk.looks()
	if len(said) != 1 || !strings.Contains(said[0].Text,
		"git add --force 'devices/x;id.json' && ") {
		t.Fatalf("it says %+v", said)
	}
	desk.Delete("devices/x;id.json")
	desk.Write("hosts/x;id/host.nix", "x\n")
	desk.keeps()
	desk.Delete("hosts/x;id")
	desk.switches()
	desk.looks()
	said = desk.looks()
	if len(said) != 1 || !strings.Contains(said[0].Text, " --worktree 'hosts/x;id'. If") {
		t.Fatalf("it says %+v", said)
	}
}

// TestWhoCameByOnesThatAreGoneIsHeard is bed, which a device let in that the first one had let
// in, and both are sold: sofa asks of bed, and hears it once its owner said yes.
func TestWhoCameByOnesThatAreGoneIsHeard(t *testing.T) {
	t.Parallel()

	homes := house(t, "old", "older")
	bed, sofa := enter(t, trial.New(t), "bed"), enter(t, trial.New(t), "sofa")
	homes[1].lets(bed)
	homes[1].keeps()
	bed.madeFrom(homes[1])
	bed.hears(homes[1])
	bed.goes()
	bed.puts(homes[0])
	bed.puts(homes[1])
	sofa.madeFrom(bed)
	sofa.types(sofa.hears(bed))
	sofa.looks()
	sofa.goes()
	bed.edits(person, "k1 = 1", "k1 = bed")
	bed.keeps()
	if said := sofa.hears(bed); !sofa.holds(person, "k1 = bed") {
		t.Fatalf("bed is not heard: %+v", said)
	}
}

// TestAThiefIsNoWitnessForItself is one that takes a new key, puts itself out, does so by the
// word of desk, or whose guest puts it out, with an evil line: so somebody who put it out has
// seen all that it did. Desk, which has not, puts it out too: its line goes, and neither the
// new key nor the guest is heard again.
func TestAThiefIsNoWitnessForItself(t *testing.T) {
	t.Parallel()

	for _, way := range []string{"a new key", "itself", "by the word of desk", "a guest"} {
		t.Run(way, func(t *testing.T) {
			t.Parallel()
			witnessed(t, way)
		})
	}
}

// TestAThiefThatComesAndGoesIsOut is one that puts itself out, and after that writes, lets itself
// in and puts itself out once more: the second time is no witness for what it wrote since the
// first.
func TestAThiefThatComesAndGoesIsOut(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed", "thief")
	bed, stolen := homes[1], homes[2]
	own := stolen.Read(thief)
	stolen.Delete(thief)
	tip := stolen.signs(shared)
	stolen.edits(person, "k1 = 1", "k1 = evil")
	tip = stolen.signs(tip)
	stolen.Write(thief, own)
	tip = stolen.signs(tip)
	stolen.Delete(thief)
	stolen.tells(bed, stolen.signs(tip))
	said := bed.looks()
	if bed.holds(person, "evil") || bed.is(thief) {
		t.Fatalf("the thief is in %v, and its line is there: %+v", bed.is(thief), said)
	}
}

// TestTwoThatWaitForEachOtherGoOn is desk, which puts a thief out while bed holds a line of it,
// and bed, which puts an old device out while desk holds one of that: each has to hear the other
// before it takes back what does not count.
func TestTwoThatWaitForEachOtherGoOn(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed", "thief", "old")
	desk, bed, stolen, sold := homes[0], homes[1], homes[2], homes[3]
	stolen.edits(person, "k1 = 1", "k1 = evil")
	stolen.goes()
	bed.hears(stolen)
	bed.goes()
	sold.edits(person, "k5 = 5", "k5 = old")
	sold.goes()
	desk.hears(sold)
	desk.goes()
	desk.puts(stolen)
	bed.puts(sold)
	for range 2 {
		for _, home := range []*home{desk, bed} {
			home.hears(desk, bed)
			home.goes()
		}
	}
	for _, home := range []*home{desk, bed} {
		if home.is(thief) || home.is("devices/old.json") || home.holds(person, "evil") ||
			home.holds(person, "k5 = old") || !alike(desk, bed) {
			t.Errorf("on %s the thief is in %v, the old one %v:\n%s", home.name, home.is(thief),
				home.is("devices/old.json"), home.Read(person))
		}
	}
}

// TestWhoPutsItselfOutTwiceIsNoQuestion is a thief that puts itself out in two changes side by
// side, each with an evil line, one with a new key. Each device takes one, and writes on: neither
// change had seen the other, and nobody is asked of the thief alone. Its lines go, and where it is
// still named its owner puts it out.
func TestWhoPutsItselfOutTwiceIsNoQuestion(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed", "thief", "lamp")
	desk, bed, stolen, lamp := homes[0], homes[1], homes[2], homes[3]
	for _, home := range []*home{bed, lamp} {
		stolen.Write("hosts/"+home.name+"/host.nix", "evil\n")
		if home == bed {
			stolen.Delete(thief)
		} else {
			stolen.Write(thief, presents(t, trial.New(t).Key))
		}
		stolen.tells(home, stolen.signs(shared))
		home.looks()
		home.goes()
		stolen.Git("reset", "--quiet", "--hard")
		if !home.holds("hosts/"+home.name+"/host.nix", "evil") {
			t.Fatalf("%s does not hear the thief: the test tries nothing", home.name)
		}
		home.Write("people/"+home.name+"/notes", home.name+"\n")
		home.goes()
	}
	for round := range 5 {
		for _, home := range []*home{bed, lamp, desk} {
			if round == 2 && home.is(thief) {
				home.puts(stolen)
			}
			if said := home.hears(bed, lamp, desk); slices.ContainsFunc(said,
				func(one notice.Notice) bool { return one.Kind == notice.Clash }) {
				t.Fatalf("%s asks of the thief alone: %+v", home.name, said)
			}
			home.goes()
		}
	}
	for _, home := range []*home{desk, bed, lamp} {
		if home.is(thief) || home.holds("hosts/bed/host.nix", "evil") ||
			home.holds("hosts/lamp/host.nix", "evil") || !alike(home, desk) {
			t.Errorf("on %s the thief is in %v, its lines %v %v", home.name, home.is(thief),
				home.holds("hosts/bed/host.nix", "evil"), home.holds("hosts/lamp/host.nix", "evil"))
		}
	}
}

// TestNoOlderWordComesBack is a line that a thief wrote, and its friend after it. Lamp joins the
// word of bed, that the friend is out, which leaves the older one there. Once the thief is out,
// that is no word of lamp.
func TestNoOlderWordComesBack(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed", "thief", "lamp")
	desk, bed, stolen, lamp := homes[0], homes[1], homes[2], homes[3]
	guest := enter(t, trial.New(t), "friend")
	stolen.Write(friend, presents(t, guest.Key))
	stolen.edits(person, "k1 = 1", "k1 = evil")
	stolen.Git("update-ref", shared, stolen.signs(shared))
	bed.hears(stolen)
	bed.goes()
	guest.copies(stolen)
	guest.edits(person, "k1 = evil", "k1 = worse")
	guest.name = "thief"
	guest.tells(lamp, guest.signs(shared))
	lamp.looks()
	lamp.goes()
	bed.Delete(friend)
	bed.means("who is that")
	bed.goes()
	lamp.hears(bed)
	lamp.goes()
	if !lamp.holds(person, "k1 = evil") || lamp.is(friend) {
		t.Fatalf("lamp does not hear bed: the test tries nothing:\n%s", lamp.Read(person))
	}
	desk.puts(stolen)
	lamp.hears(desk)
	if !lamp.holds(person, "k1 = 1") || lamp.is(thief) {
		t.Fatalf("the thief is in %v:\n%s", lamp.is(thief), lamp.Read(person))
	}
}

// TestWhatCameUnderAPickIsNoWordOfOurs is an evil line of a thief that is out. Its friend, who is
// in, gives it to desk under a change of its own. Once the friend is out too, it goes.
func TestWhatCameUnderAPickIsNoWordOfOurs(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed", "thief")
	desk, bed, stolen := homes[0], homes[1], homes[2]
	guest := enter(t, trial.New(t), "friend")
	stolen.lets(guest)
	stolen.goes()
	for _, home := range []*home{desk, bed} {
		home.hears(stolen)
		home.goes()
	}
	desk.puts(stolen)
	guest.copies(desk)
	stolen.edits(person, "k1 = 1", "k1 = evil")
	stolen.tells(guest, stolen.signs(shared))
	guest.edits(person, "k1 = 1", "k1 = evil")
	desk.edits(person, "k5 = 5", "k5 = desk")
	desk.goes()
	guest.tells(desk, guest.signs(shared, "refs/devices/thief"))
	desk.looks()
	desk.goes()
	if !desk.holds(person, "k1 = evil") {
		t.Fatal("desk does not hear the friend: the test tries nothing")
	}
	bed.Delete(friend)
	bed.means("who is that")
	bed.goes()
	desk.hears(bed)
	if desk.holds(person, "evil") || desk.is(friend) || !desk.holds(person, "k5 = desk") {
		t.Fatalf("the friend is in %v:\n%s", desk.is(friend), desk.Read(person))
	}
}

// TestTheWorkOfADeviceThatTwoPutOutStays is one that is sold: bed had its last work when it put
// it out, and desk had not.
func TestTheWorkOfADeviceThatTwoPutOutStays(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed", "old")
	desk, bed, sold := homes[0], homes[1], homes[2]
	sold.edits(person, "k1 = 1", "k1 = old")
	sold.keeps()
	bed.hears(sold)
	bed.keeps()
	bed.puts(sold)
	desk.puts(sold)
	for range 2 {
		for _, home := range []*home{desk, bed} {
			home.hears(desk, bed)
			home.goes()
		}
	}
	if !alike(desk, bed) || !desk.holds(person, "k1 = old") || desk.is("devices/old.json") {
		t.Fatalf("its work is on desk %v, on bed %v", desk.holds(person, "k1 = old"),
			bed.holds(person, "k1 = old"))
	}
}

func joinedAway(t *testing.T, order string) {
	t.Helper()

	const lampIs = "devices/lamp.json"

	homes := house(t, "desk", "bed", "thief", "lamp")
	desk, bed, stolen, lamp := homes[0], homes[1], homes[2], homes[3]
	lamp.edits(person, "k5 = 5", "k5 = lamp")
	lamp.keeps()
	stolen.puts(lamp)
	lamp.tells(stolen, shared)
	lie := stolen.recorded(shared+"^{tree}", shared, "refs/devices/lamp")
	stolen.tells(desk, lie)
	desk.looks()
	desk.goes()
	if order == "lamp" {
		stolen.tells(lamp, lie)
		lamp.looks()
		lamp.goes()
		if !lamp.holds(person, "k5 = lamp") || !lamp.is(lampIs) {
			t.Fatalf("lamp loses its work, and is in %v:\n%s", lamp.is(lampIs), lamp.Read(person))
		}
	}
	desk.Write(lampIs, presents(t, lamp.Key))
	desk.puts(stolen)
	bed.edits(person, "k1 = 1", "k1 = bed")
	bed.goes()
	byName := map[string]*home{"desk": desk, "bed": bed, "lamp": lamp}
	for range 2 {
		for name := range strings.FieldsSeq(order + " desk bed lamp") {
			byName[name].hears(desk, bed, lamp)
			byName[name].goes()
		}
	}
	for _, home := range []*home{desk, bed, lamp} {
		if !home.holds(person, "k5 = lamp") || !home.holds(person, "k1 = bed") ||
			!home.is(lampIs) || home.is(thief) || !alike(home, desk) {
			t.Errorf("%s first: on %s lamp is in %v, the thief %v:\n%s", order, home.name,
				home.is(lampIs), home.is(thief), home.Read(person))
		}
	}
}

func witnessed(t *testing.T, way string) {
	t.Helper()

	homes := house(t, "desk", "bed", "thief")
	desk, bed, stolen := homes[0], homes[1], homes[2]
	guest := enter(t, trial.New(t), "friend")
	stolen.Write("hosts/bed/host.nix", "evil\n")
	var change string
	switch way {
	case "a new key":
		stolen.Write(thief, presents(t, guest.Key))
		change = stolen.signs(shared)
	case "a guest":
		stolen.Write(friend, presents(t, guest.Key))
		stolen.tells(guest, stolen.signs(shared))
		guest.Git("reset", "--quiet", "--hard", "refs/devices/thief")
		guest.Delete(thief)
		guest.tells(stolen, guest.signs("refs/devices/thief"))
		change = "refs/devices/friend"
	default:
		stolen.Write(friend, presents(t, guest.Key))
		stolen.Delete(thief)
		change = stolen.signs(shared)
		if way != "itself" {
			change = stolen.quotes(history.Quote{
				Change: strings.Repeat("0", 64), Key: rights.Fingerprint(desk.Key),
			}, shared)
		}
	}
	stolen.tells(bed, change)
	said := bed.looks()
	bed.goes()
	if !bed.holds("hosts/bed/host.nix", "evil") {
		t.Fatalf("bed does not hear it: the test tries nothing: %+v", said)
	}

	desk.puts(stolen)
	bed.hears(desk)
	bed.goes()
	guest.copies(bed)
	guest.Write("hosts/desk/host.nix", "evil\n")
	guest.tells(bed, guest.signs(shared))
	bed.looks()
	if bed.holds("hosts/bed/host.nix", "evil") || bed.holds("hosts/desk/host.nix", "evil") ||
		bed.is(thief) || bed.is(friend) {
		t.Errorf("the line is there %v, one more %v, the thief %v, its guest %v",
			bed.holds("hosts/bed/host.nix", "evil"), bed.holds("hosts/desk/host.nix", "evil"),
			bed.is(thief), bed.is(friend))
	}
}
