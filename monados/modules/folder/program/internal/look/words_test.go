// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:cyclop,goconst,maintidx // Names and fixtures are the specification.
package look_test

import (
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/history"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/notice"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/rights"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/trial"
)

const (
	bedIs  = "devices/bed.json"
	lateIs = "devices/late.json"
)

// TestAClashSaysNothingOfThisMachine is a thief that puts out the very one that hears it, in
// a change that clashes.
func TestAClashSaysNothingOfThisMachine(t *testing.T) {
	t.Parallel()

	homes := apart(t)
	stolen, lamp := homes[0], homes[1]
	stolen.puts(lamp)
	made := lamp.Git("rev-parse", shared)
	said := lamp.hears(stolen)
	if !lamp.is("devices/lamp.json") || lamp.Git("rev-parse", shared) != made ||
		len(said) == 0 || said[0].Kind != notice.Clash {
		t.Fatalf("lamp believes that it is out itself: %+v", said)
	}
}

// TestADeviceThatBothWroteStays is one name for two keys, on two devices: it holds back
// nothing of the others.
func TestADeviceThatBothWroteStays(t *testing.T) {
	t.Parallel()

	homes := apart(t, "thief")
	desk, lamp, stolen := homes[0], homes[1], homes[3]
	lamp.Write(lateIs, presents(t, trial.New(t).Key))
	lamp.means("a new one")
	lamp.keeps()
	ours := lamp.Read(lateIs)
	desk.Write(lateIs, presents(t, trial.New(t).Key))
	desk.puts(stolen)
	lamp.hears(desk)
	if lamp.is(thief) || lamp.Read(lateIs) != ours {
		t.Fatalf("the thief is in %v", lamp.is(thief))
	}
}

// TestAQuoteGoesPastAServerAndAStick is a clash in a folder that holds one of each, which sign
// nothing:
// who is out by the other side is out at once.
func TestAQuoteGoesPastAServerAndAStick(t *testing.T) {
	t.Parallel()

	homes := apart(t, "sofa")
	desk, lamp, sofa := homes[0], homes[1], homes[3]
	for _, home := range []*home{desk, lamp} {
		home.Write("devices/a-server.json", `{ "address": "192.0.2.7", "identity": "`+desk.Key+
			`", "version": 1 }`+"\n")
		home.Write("devices/z-stick.json", `{ "opens": "age1pq1abc", "version": 1 }`+"\n")
		home.means("a server and a stick")
		home.goes()
	}
	desk.puts(sofa)
	lamp.hears(desk)
	if lamp.is("devices/sofa.json") || lamp.holds(person, "k4 = desk") {
		t.Fatalf("sofa is in on lamp: %v, which holds\n%s", lamp.is("devices/sofa.json"),
			lamp.Read(person))
	}
}

// TestAQuoteComesAfterTheLast is desk, which puts bed out and lets it in again: lamp hears
// both, one after the other.
func TestAQuoteComesAfterTheLast(t *testing.T) {
	t.Parallel()

	homes := apart(t)
	desk, lamp, bed := homes[0], homes[1], homes[2]
	desk.puts(bed)
	lamp.hears(desk)
	lamp.goes()
	if lamp.is(bedIs) {
		t.Fatal("lamp does not hear that bed is out")
	}
	desk.lets(bed)
	desk.keeps()
	lamp.hears(desk)
	if !lamp.is(bedIs) || !lamp.holds(person, "k4 = lamp") {
		t.Fatal("lamp does not hear that bed is in again")
	}
}

// TestAQuoteComesAfterTheOneOfAnother is sofa, which has from lamp that bed is out by the word
// of desk, and then hears desk itself, which let bed in again.
func TestAQuoteComesAfterTheOneOfAnother(t *testing.T) {
	t.Parallel()

	homes := apart(t, "sofa")
	desk, lamp, bed, sofa := homes[0], homes[1], homes[2], homes[3]
	desk.puts(bed)
	lamp.hears(desk)
	lamp.goes()
	sofa.hears(lamp)
	sofa.keeps()
	if sofa.is(bedIs) {
		t.Fatal("sofa does not hear that bed is out")
	}
	desk.lets(bed)
	desk.keeps()
	desk.tells(sofa, shared)
	sofa.looks()
	if !sofa.is(bedIs) {
		t.Fatal("sofa does not hear that bed is in again")
	}
}

// TestAQuoteGivesWay is desk, which heard the lie of a thief that bed is out. Lamp has it by
// the word of desk, and then all that desk has: the lie is of the thief alone, and ends with
// it.
func TestAQuoteGivesWay(t *testing.T) {
	t.Parallel()

	homes := apart(t, "thief", "sofa")
	desk, lamp, bed, stolen, sofa := homes[0], homes[1], homes[2], homes[3], homes[4]
	stolen.puts(bed)
	desk.hears(stolen)
	desk.keeps()
	lamp.hears(desk)
	lamp.goes()
	if lamp.is(bedIs) {
		t.Fatal("lamp did not hear the lie: the test tries nothing")
	}
	lamp.edits(person, "k4 = lamp", "k4 = desk")
	lamp.keeps()
	lamp.hears(desk)
	lamp.goes()
	sofa.puts(stolen)
	lamp.hears(sofa)
	if !lamp.is(bedIs) || lamp.is(thief) {
		t.Fatalf("bed is in %v, the thief %v", lamp.is(bedIs), lamp.is(thief))
	}
}

// TestAQuoteThatPutsOutIsAQuestion is bed and a thief, desk, that put each other out. Sofa has
// the word of the thief as a quote: made by lamp, or made up by the thief as if another had
// said it, or sofa itself. Whoever sofa hears first, it asks, and names who signed.
//
//nolint:gocognit // It is one story, told six times.
func TestAQuoteThatPutsOutIsAQuestion(t *testing.T) {
	t.Parallel()

	for quoted, asks := range map[string]string{
		"desk": "desk (as lamp says) and bed put each other out",
		"lamp": "lamp (as desk says) and bed put each other out",
		"sofa": "desk and bed put each other out",
	} {
		for _, late := range []bool{false, true} {
			homes := apart(t, "sofa")
			stolen, lamp, bed, sofa := homes[0], homes[1], homes[2], homes[3]
			quotes := lamp
			switch quoted {
			case "lamp":
				quotes = stolen.madeUp(lamp)
			case "sofa":
				quotes = stolen.madeUp(sofa)
			default:
				stolen.puts(bed)
				lamp.hears(stolen)
				lamp.goes()
			}
			bed.puts(stolen)
			one, other, question := quotes, bed, asks
			if late {
				one, other = bed, quotes
				words := strings.Split(strings.TrimSuffix(asks, " put each other out"), " and ")
				question = words[1] + " and " + words[0] + " put each other out"
			}
			sofa.hears(one)
			sofa.goes()
			if said := sofa.hears(other); !slices.Contains(says(said), question+choosing) {
				t.Errorf("of %s, late %v: it says %+v", quoted, late, said)
			}
		}
	}
}

// TestAQuoteThatWasSeenStands is desk, which put bed out, by a quote of lamp that sofa saw
// before it put desk out: bed stays out also where the word of desk itself came before.
func TestAQuoteThatWasSeenStands(t *testing.T) {
	t.Parallel()

	homes := apart(t, "sofa", "phone")
	desk, lamp, bed, sofa, phone := homes[0], homes[1], homes[2], homes[3], homes[4]
	desk.puts(bed)
	phone.hears(desk)
	phone.keeps()
	lamp.hears(desk)
	lamp.goes()
	sofa.hears(lamp)
	sofa.keeps()
	sofa.puts(desk)
	phone.hears(sofa)
	if phone.is(bedIs) || phone.is("devices/desk.json") {
		t.Fatalf("bed is in %v, desk %v", phone.is(bedIs), phone.is("devices/desk.json"))
	}
}

// TestAnOlderWordIsNoNews is lamp, which heard the last word of desk, and then from sofa one
// that desk said before.
func TestAnOlderWordIsNoNews(t *testing.T) {
	t.Parallel()

	homes := apart(t, "sofa", "thief")
	desk, lamp, bed, sofa, stolen := homes[0], homes[1], homes[2], homes[3], homes[4]
	desk.puts(bed)
	sofa.hears(desk)
	sofa.keeps()
	desk.lets(bed)
	desk.puts(stolen)
	lamp.hears(desk)
	lamp.goes()
	if lamp.is(thief) || !lamp.is(bedIs) {
		t.Fatal("lamp does not hear the last word of desk")
	}
	lamp.hears(sofa)
	if lamp.is(thief) || !lamp.is(bedIs) {
		t.Fatalf("an older word is heard: bed is in %v, the thief %v", lamp.is(bedIs),
			lamp.is(thief))
	}
}

// TestWhoIsOutSaysNothingBeforeItIsRead is a thief that is out, and gives more than one look
// reads, with a lie on who is in.
func TestWhoIsOutSaysNothingBeforeItIsRead(t *testing.T) {
	t.Parallel()

	const flood = 5

	homes := house(t, "desk", "bed", "thief")
	desk, bed, stolen := homes[0], homes[1], homes[2]
	bed.puts(stolen)
	stolen.puts(desk)
	tip := stolen.Git("rev-parse", shared)
	for place := range flood {
		stolen.Write("people/bob/notes", strconv.Itoa(place)+"\n")
		tip = stolen.signs(tip)
	}
	stolen.tells(bed, tip)
	bed.one.Limits.Read = 1
	for range flood + 2 {
		bed.looks()
		if !bed.is("devices/desk.json") || bed.is(thief) {
			t.Fatalf("a thief that is out is heard: desk is in %v", bed.is("devices/desk.json"))
		}
	}
}

// TestWorkOfAThiefGoesUnderAQuestion is an evil line that bed and lamp took and that desk, which
// puts the thief out or gives it another key, never saw. Lamp hears it while a line of its own
// clashes: the evil goes at once, whoever says so, also when lamp heard of other devices before.
//
//nolint:gocognit // It is one story, told eight times.
func TestWorkOfAThiefGoesUnderAQuestion(t *testing.T) {
	t.Parallel()

	for story := range 8 {
		teller, again, before := story&1, story&2 > 0, story&4 > 0
		homes := house(t, "desk", "bed", "thief", "lamp")
		desk, bed, stolen, lamp := homes[0], homes[1], homes[2], homes[3]
		stolen.Write("hosts/lamp/host.nix", "evil\n")
		stolen.goes()
		for _, home := range []*home{bed, lamp} {
			home.hears(stolen)
			home.goes()
		}
		lamp.edits(person, "k4 = 4", "k4 = lamp")
		lamp.goes()
		if before {
			bed.edits(person, "k4 = 4", "k4 = desk")
			bed.lets(enter(t, trial.New(t), "late"))
			bed.goes()
			lamp.hears(bed)
			lamp.goes()
			if !lamp.is(lateIs) {
				t.Fatal("lamp does not hear of the late one: the test tries nothing")
			}
		}
		desk.edits(person, "k4 = 4", "k4 = desk")
		if again {
			desk.Write(thief, presents(t, trial.New(t).Key))
		} else {
			desk.Delete(thief)
		}
		desk.means("it is stolen")
		desk.goes()
		bed.hears(desk)
		bed.goes()
		lamp.hears(homes[teller])
		if lamp.holds("hosts/lamp/host.nix", "evil") || lamp.is(thief) != again ||
			!lamp.holds(person, "k4 = lamp") || lamp.is(lateIs) != before {
			t.Errorf(
				"by %s, a new key %v, a word before %v: evil %v, the thief %v",
				homes[teller].name,
				again,
				before,
				lamp.holds("hosts/lamp/host.nix", "evil"),
				lamp.is(thief),
			)
		}
	}
}

// TestAQuoteSaysOnlyWhatIsNew is a guest of a thief, which bed and lamp know. Sofa, which does
// not, lets in another one, and lamp hears that from bed under a question: once the thief is
// out, its guest is out too, as bed said nothing of it.
func TestAQuoteSaysOnlyWhatIsNew(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed", "thief", "lamp", "sofa")
	desk, bed, stolen, lamp, sofa := homes[0], homes[1], homes[2], homes[3], homes[4]
	stolen.lets(enter(t, trial.New(t), "friend"))
	stolen.goes()
	for _, home := range []*home{bed, lamp} {
		home.hears(stolen)
		home.goes()
		home.edits(person, "k4 = 4", "k4 = "+home.name)
		home.goes()
	}
	sofa.lets(enter(t, trial.New(t), "late"))
	sofa.goes()
	bed.hears(sofa)
	bed.goes()
	lamp.hears(bed)
	lamp.goes()
	if !lamp.is(lateIs) || !lamp.is(friend) {
		t.Fatal("lamp does not hear of the late one: the test tries nothing")
	}
	desk.puts(stolen)
	lamp.hears(desk)
	if lamp.is(friend) || lamp.is(thief) || !lamp.is(lateIs) {
		t.Fatalf("the friend is in %v, the thief %v, the late one %v", lamp.is(friend),
			lamp.is(thief), lamp.is(lateIs))
	}
}

// madeUp gives a change that puts bed out, by the word of another device that never said so.
func (home *home) madeUp(other *home) *home {
	home.tb.Helper()

	home.Delete(bedIs)
	home.Git("update-ref", shared, home.quotes(history.Quote{
		Change: strings.Repeat("0", 64), Key: rights.Fingerprint(other.Key),
	}, shared+"^"))

	return home
}

// quotes is a change of what the folder holds, by the word of another device.
func (home *home) quotes(quote history.Quote, parent string) string {
	home.tb.Helper()

	tree, err := home.one.History.Here(home.tb.Context())
	if err != nil {
		home.tb.Fatal(err)
	}
	change, err := home.one.History.Record(home.tb.Context(), tree, quote.Of("x"), parent)
	if err != nil {
		home.tb.Fatal(err)
	}

	return change
}

// TestAThiefQuotesNobodyForItself is one that writes its own file by the word of desk, over an
// evil line. It quotes an older one, so that what puts it out seems to come after both, or with
// a new key the very one that puts it out, so that this seems heard.
//
//nolint:gocognit // It is one story, told twice.
func TestAThiefQuotesNobodyForItself(t *testing.T) {
	t.Parallel()

	for _, isLater := range []bool{false, true} {
		homes := apart(t, "thief")
		desk, lamp, stolen := homes[0], homes[1], homes[3]
		if isLater {
			desk.puts(stolen)
		}
		stolen.Write("hosts/lamp/host.nix", "evil\n")
		stolen.Write(thief, strings.ReplaceAll(stolen.Read(thief), "\n", "\n "))
		if isLater {
			stolen.Write(thief, presents(t, trial.New(t).Key))
		}
		desk.tells(stolen, shared)
		stolen.Git("update-ref", shared, stolen.quotes(history.Quote{
			Change: desk.Git("rev-parse", shared), Key: rights.Fingerprint(desk.Key),
		}, shared))
		stolen.tells(lamp, shared)
		said := lamp.looks()
		lamp.goes()
		if !lamp.holds("hosts/lamp/host.nix", "evil") {
			t.Fatalf("lamp does not hear the thief: the test tries nothing: %+v", said)
		}
		if !isLater {
			desk.puts(stolen)
		}
		lamp.hears(desk)
		if lamp.holds("hosts/lamp/host.nix", "evil") || lamp.is(thief) {
			t.Errorf("later %v: the thief is in %v, its line %v", isLater, lamp.is(thief),
				lamp.holds("hosts/lamp/host.nix", "evil"))
		}
	}
}

// TestAForgedQuoteComesWithNobody is an evil line that a thief gives to bed by the word of desk.
// Desk puts the thief out, and then hears bed, which does not know yet: it waits.
func TestAForgedQuoteComesWithNobody(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed", "thief")
	desk, bed, stolen := homes[0], homes[1], homes[2]
	stolen.Write("hosts/bed/host.nix", "evil\n")
	stolen.tells(bed, stolen.quotes(history.Quote{
		Change: desk.Git("rev-parse", shared), Key: rights.Fingerprint(desk.Key),
	}, shared))
	bed.looks()
	bed.goes()
	if !bed.holds("hosts/bed/host.nix", "evil") {
		t.Fatal("bed does not hear the thief: the test tries nothing")
	}
	desk.puts(stolen)
	bed.edits(person, "k1 = 1", "k1 = bed")
	bed.goes()
	for range 2 {
		for _, home := range []*home{desk, bed} {
			home.hears(desk, bed)
			home.goes()
			if desk.holds("hosts/bed/host.nix", "evil") || desk.is(thief) {
				t.Fatal("desk takes what the thief wrote")
			}
		}
	}
	if !alike(desk, bed) || !desk.holds(person, "k1 = bed") {
		t.Fatal("they do not meet")
	}
}

// forges is a change of what the folder holds, whose words say that an older one wrote a file of
// it.
func (home *home) forges(older, file string) string {
	home.tb.Helper()

	tree := home.Git("rev-parse", home.signs(shared)+"^{tree}")
	object := home.Git("rev-parse", tree+":"+file)
	change, err := home.one.History.Record(
		home.tb.Context(),
		tree,
		"x\n\nQuotes: x\n change "+older+
			"\n :000000 100644 "+strings.Repeat("0", len(object))+" "+object+" A\t"+file,
		shared,
	)
	if err != nil {
		home.tb.Fatal(err)
	}

	return change
}

// TestAForgedLineIsOfNobody is a thief whose change says, in words that go on over lines as Git
// prints them, that an older change of desk let a friend in. Once the thief is out, what the friend
// wrote goes too.
func TestAForgedLineIsOfNobody(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed", "thief")
	desk, bed, stolen := homes[0], homes[1], homes[2]
	desk.edits(person, "k1 = 1", "k1 = desk")
	desk.goes()
	for _, home := range []*home{bed, stolen} {
		home.hears(desk)
		home.goes()
	}
	one := enter(t, trial.New(t), "friend")
	stolen.Write(friend, presents(t, one.Key))
	change := stolen.forges(desk.Git("rev-parse", shared), friend)
	stolen.Git("update-ref", shared, change)
	one.copies(stolen)
	one.Write("hosts/bed/host.nix", "evil\n")
	one.tells(bed, one.signs(shared))
	stolen.tells(bed, change)
	bed.looks()
	bed.goes()
	if !bed.is(friend) || !bed.holds("hosts/bed/host.nix", "evil") {
		t.Fatal("bed does not hear the two: the test tries nothing")
	}
	desk.puts(stolen)
	bed.hears(desk)
	bed.goes()
	bed.looks()
	if bed.is(thief) || bed.is(friend) || bed.holds("hosts/bed/host.nix", "evil") {
		t.Fatalf("the thief is in %v, the friend %v, its line %v", bed.is(thief), bed.is(friend),
			bed.holds("hosts/bed/host.nix", "evil"))
	}
}

// TestWhoQuotesIsNoWitness is lamp, which took an evil line, and quotes of bed that the thief is
// out, as the rest clashes. Then it hears desk, which said so first and never saw that line: it
// does not come back by what lamp had seen.
func TestWhoQuotesIsNoWitness(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed", "thief", "lamp")
	desk, bed, stolen, lamp := homes[0], homes[1], homes[2], homes[3]
	stolen.Write("hosts/lamp/host.nix", "evil\n")
	stolen.goes()
	for _, home := range []*home{bed, lamp} {
		home.hears(stolen)
		home.goes()
		home.edits(person, "k4 = 4", "k4 = "+home.name)
		home.goes()
	}
	desk.puts(stolen)
	bed.hears(desk)
	bed.goes()
	bed.tells(lamp, shared)
	lamp.looks()
	lamp.goes()
	if lamp.is(thief) {
		t.Fatal("lamp does not hear bed: the test tries nothing")
	}
	desk.tells(lamp, shared)
	lamp.looks()
	lamp.goes()
	if lamp.holds("hosts/lamp/host.nix", "evil") || lamp.is(thief) {
		t.Fatalf("the thief is in %v, and its line is back", lamp.is(thief))
	}
}

// TestNobodyComesBackUnderAQuestion is a friend that a thief let in. Desk saw that, and puts both
// out, in a change that clashes with one of bed. Bed, which never knew the friend, says to lamp
// that the thief is out, and so the friend is. Then lamp hears desk: what it had seen counts, but
// the friend is out by its word too.
func TestNobodyComesBackUnderAQuestion(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed", "thief", "lamp")
	desk, bed, stolen, lamp := homes[0], homes[1], homes[2], homes[3]
	stolen.lets(enter(t, trial.New(t), "friend"))
	stolen.goes()
	for _, home := range []*home{desk, lamp} {
		home.hears(stolen)
		home.goes()
	}
	for _, home := range []*home{desk, bed} {
		home.edits(person, "k4 = 4", "k4 = "+home.name)
		home.goes()
	}
	desk.Delete(friend)
	desk.puts(stolen)
	bed.hears(desk)
	bed.goes()
	lamp.hears(bed)
	lamp.goes()
	if lamp.is(friend) || lamp.is(thief) || !lamp.holds(person, "k4 = bed") {
		t.Fatalf("lamp does not hear bed: the test tries nothing: the friend is in %v",
			lamp.is(friend))
	}
	said := lamp.hears(desk)
	if lamp.is(friend) || lamp.is(thief) || len(said) == 0 || said[0].Kind != notice.Clash {
		t.Fatalf("the friend is in %v, the thief %v: %+v", lamp.is(friend), lamp.is(thief), said)
	}
}

// TestAThiefThatWentStaysOutUnderAQuestion is one that puts itself out in the change of an evil
// line, and lets a friend in. Bed takes it, and desk puts the thief out, in a change that clashes
// with one of bed: the line goes there, and the friend, and the thief does not come back.
func TestAThiefThatWentStaysOutUnderAQuestion(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed", "thief")
	desk, bed, stolen := homes[0], homes[1], homes[2]
	stolen.Write("hosts/bed/host.nix", "evil\n")
	stolen.Delete(thief)
	stolen.Write(friend, presents(t, trial.New(t).Key))
	stolen.tells(bed, stolen.signs(shared))
	bed.looks()
	bed.goes()
	if bed.is(thief) || !bed.holds("hosts/bed/host.nix", "evil") {
		t.Fatal("bed does not hear the thief: the test tries nothing")
	}
	for _, home := range []*home{desk, bed} {
		home.edits(person, "k4 = 4", "k4 = "+home.name)
		home.goes()
	}
	desk.puts(stolen)
	said := bed.hears(desk)
	if bed.is(thief) || bed.is(friend) || bed.holds("hosts/bed/host.nix", "evil") ||
		!bed.is("devices/desk.json") ||
		len(said) == 0 || said[0].Kind != notice.Clash {
		t.Fatalf("the thief is in %v, its line %v: %+v", bed.is(thief),
			bed.holds("hosts/bed/host.nix", "evil"), said)
	}
}

// TestAQuoteSaysNoLieThatItsMakerBelieves is bed, which heard a thief put lamp out and let a
// friend in. Desk puts the thief out, and then hears bed, whose line clashes: what bed still
// believes is no word of bed.
func TestAQuoteSaysNoLieThatItsMakerBelieves(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed", "thief", "lamp")
	desk, bed, stolen := homes[0], homes[1], homes[2]
	stolen.Delete("devices/lamp.json")
	stolen.lets(enter(t, trial.New(t), "friend"))
	stolen.goes()
	bed.hears(stolen)
	bed.goes()
	bed.edits(person, "k4 = 4", "k4 = bed")
	bed.goes()
	if bed.is("devices/lamp.json") || !bed.is(friend) {
		t.Fatal("bed does not hear the thief: the test tries nothing")
	}
	desk.edits(person, "k4 = 4", "k4 = desk")
	desk.puts(stolen)
	for range 2 {
		desk.hears(bed)
		desk.goes()
		if !desk.is("devices/lamp.json") || desk.is(friend) || desk.is(thief) {
			t.Fatalf("lamp is in %v, the friend %v, the thief %v", desk.is("devices/lamp.json"),
				desk.is(friend), desk.is(thief))
		}
		bed.hears(desk)
		bed.goes()
		if !bed.is("devices/lamp.json") || bed.is(friend) || bed.is(thief) {
			t.Fatalf("on bed lamp is in %v, the friend %v, the thief %v",
				bed.is("devices/lamp.json"), bed.is(friend), bed.is(thief))
		}
	}
}

// TestWhoTakesOutUnderAQuestionVouchesForNobody is a thief, whose friend gives it a new key. Lamp
// takes both, and clashes with bed, which says that the thief is out. The friend goes with that,
// but not by the word of lamp, or it would have been in: then the new key is not heard.
func TestWhoTakesOutUnderAQuestionVouchesForNobody(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed", "thief", "lamp")
	desk, bed, stolen, lamp := homes[0], homes[1], homes[2], homes[3]
	guest, again := enter(t, trial.New(t), "friend"), enter(t, trial.New(t), "thief")
	stolen.lets(guest)
	stolen.goes()
	bed.hears(stolen)
	bed.goes()
	guest.copies(stolen)
	guest.Write(thief, presents(t, again.Key))
	guest.Git("update-ref", shared, guest.signs(shared))
	guest.tells(lamp, shared)
	lamp.looks()
	lamp.goes()
	for _, home := range []*home{bed, lamp} {
		home.edits(person, "k4 = 4", "k4 = "+home.name)
		home.goes()
	}
	desk.puts(stolen)
	bed.hears(desk)
	bed.goes()
	lamp.hears(bed)
	lamp.goes()
	lamp.hears(desk)
	lamp.goes()
	again.copies(guest)
	again.edits(person, "k1 = 1", "k1 = evil")
	again.tells(lamp, again.signs(shared))
	lamp.looks()
	if lamp.holds(person, "evil") || lamp.is(friend) || lamp.is(thief) {
		t.Fatalf("the friend is in %v, the thief %v:\n%s", lamp.is(friend), lamp.is(thief),
			lamp.Read(person))
	}
}

// TestALieGoesUnderAQuestion is a thief that put bed out, in a change that clashes with one of
// lamp. Desk puts it out, in another one that clashes: bed is back on lamp at once.
func TestALieGoesUnderAQuestion(t *testing.T) {
	t.Parallel()

	homes := apart(t, "thief")
	desk, lamp, bed, stolen := homes[0], homes[1], homes[2], homes[3]
	stolen.edits(person, "k4 = 4", "k4 = evil")
	stolen.puts(bed)
	lamp.hears(stolen)
	lamp.goes()
	if lamp.is(bedIs) {
		t.Fatal("lamp does not hear the lie: the test tries nothing")
	}
	desk.puts(stolen)
	lamp.hears(desk)
	if !lamp.is(bedIs) || lamp.is(thief) || !lamp.holds(person, "k4 = lamp") {
		t.Fatalf("bed is in %v, the thief %v", lamp.is(bedIs), lamp.is(thief))
	}
}

// TestEachWordComesAfterWhatItsWriterSaw is bed, which took an evil line, lets a device in, and
// joins the word of desk, which puts the thief out and never saw that line. Lamp hears both
// words in one look, under a question.
func TestEachWordComesAfterWhatItsWriterSaw(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "lamp", "bed", "thief")
	desk, lamp, bed, stolen := homes[0], homes[1], homes[2], homes[3]
	stolen.Write("hosts/lamp/host.nix", "evil\n")
	stolen.goes()
	for _, home := range []*home{lamp, bed} {
		home.hears(stolen)
		home.goes()
		home.edits(person, "k4 = 4", "k4 = "+home.name)
		home.goes()
	}
	bed.lets(enter(t, trial.New(t), "late"))
	bed.goes()
	desk.puts(stolen)
	bed.hears(desk)
	bed.goes()
	lamp.hears(bed)
	if lamp.is(thief) || lamp.holds("hosts/lamp/host.nix", "evil") || !lamp.is(lateIs) {
		t.Fatalf("the thief is in %v, its line %v, the late one %v", lamp.is(thief),
			lamp.holds("hosts/lamp/host.nix", "evil"), lamp.is(lateIs))
	}
}

// TestAWordIsQuotedOnce is desk, which put bed out. Lamp heard it, and its owner let bed in
// again there: desk goes on, and says no new word of it. Once the question has its answer, out
// wins: bed says so itself.
func TestAWordIsQuotedOnce(t *testing.T) {
	t.Parallel()

	for _, some := range []int{1, 100} {
		t.Run(strconv.Itoa(some), func(t *testing.T) {
			t.Parallel()
			quotedOnce(t, some)
		})
	}
}

// TestALetInThatWasKnownIsNoNews is a device that desk and sofa let in apart. Lamp heard desk,
// and put it out; bed has both words, and nothing new to say of it under a question.
func TestALetInThatWasKnownIsNoNews(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "lamp", "bed", "sofa")
	desk, lamp, bed, sofa := homes[0], homes[1], homes[2], homes[3]
	late := enter(t, trial.New(t), "late")
	for _, home := range []*home{sofa, desk} {
		home.lets(late)
		home.edits("hosts/"+home.name+"/host.nix", home.name, home.name+" 2")
		home.goes()
		bed.hears(home)
		bed.goes()
	}
	lamp.hears(desk)
	lamp.goes()
	lamp.puts(late)
	for _, home := range []*home{lamp, bed} {
		home.edits(person, "k4 = 4", "k4 = "+home.name)
		home.goes()
	}
	said := others(lamp.hears(bed))
	if len(said) != 1 || said[0].Kind != notice.Clash || lamp.is(lateIs) {
		t.Fatalf("the late one is in %v: %+v", lamp.is(lateIs), said)
	}
}

// apart is devices of which desk and lamp wrote the same line apart: nothing but who is in
// goes from the one to the other.
func apart(t *testing.T, more ...string) []*home {
	t.Helper()

	homes := house(t, append([]string{"desk", "lamp", "bed"}, more...)...)
	for _, home := range homes[:2] {
		home.edits(person, "k4 = 4", "k4 = "+home.name)
		home.keeps()
	}

	return homes
}

// quotedOnce is that story, where a look of lamp reads some of what desk gives.
func quotedOnce(t *testing.T, some int) {
	t.Helper()

	homes := apart(t)
	desk, lamp, bed := homes[0], homes[1], homes[2]
	desk.puts(bed)
	lamp.hears(desk)
	lamp.goes()
	if lamp.is(bedIs) {
		t.Fatal("lamp does not hear that bed is out: the test tries nothing")
	}
	lamp.lets(bed)
	lamp.goes()
	for _, to := range []string{"k1 = one", "k1 = two"} {
		desk.edits(person, "k1 = "+strings.Fields(desk.Read(person))[2], to)
		desk.goes()
	}
	lamp.one.Limits.Read = some
	lamp.hears(desk)
	lamp.one.Limits.Read = 100
	if !lamp.is(bedIs) {
		t.Fatal("an old word of desk puts bed out again")
	}
	if count := lamp.gets(shared, "^refs/devices/desk"); count > 6 {
		t.Fatalf("lamp made %d changes of it", count)
	}

	lamp.edits(person, "k4 = lamp", "k4 = desk")
	lamp.goes()
	lamp.hears(desk)
	lamp.goes()
	desk.hears(lamp)
	desk.goes()
	said := bed.hears(lamp)
	if !alike(desk, lamp) || lamp.is(bedIs) || len(said) == 0 ||
		said[len(said)-1].Kind != notice.Exiled {
		t.Fatalf("with an answer bed is in %v, and says %+v", lamp.is(bedIs), said)
	}
}
