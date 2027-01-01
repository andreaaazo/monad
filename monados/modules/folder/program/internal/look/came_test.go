// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,maintidx // One story each.
package look_test

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/device"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/history"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/notice"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/rights"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/trial"
)

const (
	cousin   = "devices/cousin.json"
	mail     = "devices/mail.json"
	entrants = "came.json"
)

// slips writes some files, and gives another device a change with them, whatever the looks say.
func (home *home) slips(other *home, files map[string]string) {
	home.tb.Helper()

	home.commits(files)
	home.tells(other, shared)
}

// unsays makes a machine say no more of who came before now.
func (home *home) unsays() {
	home.tb.Helper()

	err := os.Remove(filepath.Join(home.State, entrants))
	if err != nil && !os.IsNotExist(err) {
		home.tb.Fatal(err)
	}
}

// TestADeviceWithItsOwnNewKeyGetsNoneBack is a stolen PC that changes its key, once, or twice
// with a look between or none: the line puts it out, and offers no key that the thief has too.
func TestADeviceWithItsOwnNewKeyGetsNoneBack(t *testing.T) {
	t.Parallel()

	for times, sees := range []bool{true, true, false} {
		homes := house(t, "desk", "lap")
		desk, lap := homes[0], homes[1]
		for range min(times, 1) + 1 {
			next := enter(t, trial.New(t), "lap")
			lap.slips(desk, map[string]string{device.Place("lap"): presents(t, next.Key)})
			if sees {
				desk.looks()
			}
			next.copies(lap)
			lap = next
		}
		said := desk.looks()
		if len(said) != 1 || desk.Git("rev-parse", shared) != lap.Git("rev-parse", shared) ||
			!strings.HasPrefix(said[0].Text, "Of lap this changed: signs, by the word of lap. ") ||
			!strings.HasSuffix(said[0].Text, "type: sudo monad-folder put-out lap") {
			t.Fatalf("%d times: desk says %+v", times, said)
		}
	}
}

// TestWhoIsOutIsNamedByWhatItDid is a PC that changed the key of a server, and was put out: once
// its owner gives the server another address, each of the two is told by who did it.
func TestWhoIsOutIsNamedByWhatItDid(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "lap", "bed")
	desk, lap, bed := homes[0], homes[1], homes[2]
	first, second := trial.New(t).Key, trial.New(t).Key
	desk.fills(map[string]string{mail: carries("192.0.2.7", first)})
	for _, home := range homes[1:] {
		home.hears(desk)
		home.goes()
	}
	bed.unsays()
	lap.fills(map[string]string{mail: carries("192.0.2.7", second)})
	bed.hears(lap)
	desk.hears(lap)
	desk.goes()
	desk.puts(lap)
	bed.hears(desk)
	bed.goes()
	desk.fills(map[string]string{mail: carries("192.0.2.8", second)})
	said := bed.hears(desk)
	if len(said) != 2 ||
		!strings.HasPrefix(said[1].Text, "Of mail, a server, this changed: address, "+
			"by the word of desk, identity, by the word of lap. ") {
		t.Fatalf("bed says %+v", said)
	}
}

// TestWhoLetItInIsNotItself is a PC that desk let in, and that then wrote in its own file how it is
// met.
func TestWhoLetItInIsNotItself(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed")
	desk, bed := homes[0], homes[1]
	lap := enter(t, trial.New(t), "lap")
	own := device.Place("lap")
	desk.fills(map[string]string{own: presents(t, lap.Key), "hosts/lap/host.nix": "lap\n"})
	lap.copies(desk)
	content := strings.Replace(lap.Read(own), "{\n", "{\n  \"opens\": \"age1pq1abc\",\n", 1)
	lap.slips(bed, map[string]string{own: content})
	text := bed.device(own)
	if !strings.HasPrefix(text, "lap came into your folder, let in by desk. ") ||
		bed.Read(own) != content {
		t.Fatalf("bed says %q of\n%s", text, bed.Read(own))
	}
}

// TestAGuestIsSaidWhateverItsKey is one that a thief lets in, gives another key, and then the first
// again: each look says that it came.
func TestAGuestIsSaidWhateverItsKey(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "thief")
	desk, stolen := homes[0], homes[1]
	first, second := presents(t, trial.New(t).Key), presents(t, trial.New(t).Key)
	for _, content := range []string{first, second, first} {
		stolen.slips(desk, map[string]string{cousin: content})
		said := desk.looks()
		if len(said) != 1 || !desk.holds(cousin, strings.Fields(content)[3]) ||
			!strings.HasPrefix(said[0].Text, "cousin came into your folder, let in by thief. ") {
			t.Fatalf("desk says %+v", said)
		}
		stolen.hears(desk)
	}
}

// TestNoFileOfADeviceStopsALook is one that becomes a folder, and one told against a state that is
// no more.
func TestNoFileOfADeviceStopsALook(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "thief")
	desk, stolen := homes[0], homes[1]
	desk.fills(map[string]string{mail: carries("192.0.2.7", trial.New(t).Key)})
	stolen.hears(desk)
	stolen.goes()
	note := `{"thief":{"what":{"opens":"desk"},"in":true,"looks":2,"from":"` +
		strings.Repeat("1", 64) + `"}}`
	err := os.WriteFile(filepath.Join(desk.State, entrants), []byte(note), 0o600)
	if err != nil {
		t.Fatal(err)
	}
	stolen.Delete(mail)
	stolen.slips(desk, map[string]string{mail + "/x": "x\n"})
	said := desk.looks()
	if len(said) != 2 || !strings.HasPrefix(said[0].Text, "mail, a server, went out of your ") {
		t.Fatalf("desk says %+v", said)
	}
	desk.looks()
	if said = desk.looks(); len(said) != 1 {
		t.Fatalf("what is said against a state that is no more never ends: %+v", said)
	}
}

// TestTheLineOfAServerKeepsTheWorkOfTheDay is one whose address changed, whose machine its owner
// then worked on, and which went: it is back with its first address and that work. The line of the
// change commits that file alone.
func TestTheLineOfAServerKeepsTheWorkOfTheDay(t *testing.T) {
	t.Parallel()

	const host = "hosts/mail/host.nix"

	homes := house(t, "desk", "lap")
	desk, lap := homes[0], homes[1]
	identity := trial.New(t).Key
	desk.fills(map[string]string{mail: carries("192.0.2.7", identity), host: "one\n"})
	lap.hears(desk)
	lap.goes()
	desk.unsays()
	lap.fills(map[string]string{mail: carries("192.0.2.9", identity)})
	said := desk.hears(lap)
	desk.edits(person, "k1 = 1", "k1 = half")
	desk.Git("add", "--all", "--force")
	desk.shell(said[len(said)-1].Text, "in the folder: ")
	if files := desk.Git("show", "--name-only", "--format=", "HEAD"); files != mail {
		t.Fatalf("the line commits %q", files)
	}
	desk.Git("reset", "--quiet", "--hard", shared)
	desk.goes()
	desk.fills(map[string]string{host: "a day of work\n"})
	lap.hears(desk)
	lap.goes()
	lap.Delete(mail)
	lap.Delete("hosts/mail")
	lap.means("gone")
	lap.keeps()
	said = desk.hears(lap)
	desk.shell(said[len(said)-1].Text, "in the folder: ")
	if !desk.holds(mail, "192.0.2.7") || !desk.holds(host, "a day of work") {
		t.Fatalf("it is back as\n%s%s", desk.Read(mail), desk.Read(host))
	}
}

// TestWhoDidItIsNamedByTheGraph is lap in other hands, which changes the key that opens for bed:
// under a key that it takes for a moment, in two branches of its own, or by the word of bed. It
// is named each time, and alone can be put out. The line has the file of bed as it was, but
// where the word of bed stands over it: bed may have done that.
func TestWhoDidItIsNamedByTheGraph(t *testing.T) {
	t.Parallel()

	const (
		unsure = "it, one of your devices is in other hands, or a program there did it: put that " +
			"one out, by sudo monad-folder put-out and its name"
		one = "it, lap is in other hands, or a program there did it: type: sudo monad-folder " +
			"put-out lap. Then type in the folder: git restore "
	)
	beds := device.Place("bed")
	for what, does := range disguises(t) {
		homes := house(t, "desk", "lap", "bed")
		desk, lap, bed := homes[0], homes[1], homes[2]
		good := bed.Read(beds)
		evil := strings.Replace(good, "{\n", "{\n  \"opens\": \"age1pq1evil\",\n", 1)
		does(lap, good, evil).tells(desk, shared)
		text, isBoth := desk.device(beds), what == "a quote" || what == "a key of bed"
		if !strings.HasPrefix(text, "Of bed this changed: opens, by the word of ") ||
			strings.Contains(text, unsure) != isBoth || strings.Contains(text, one) == isBoth {
			t.Fatalf("%s: desk says %q", what, text)
		}
		if !isBoth {
			desk.shell(text, "in the folder: ")
		}
		if desk.holds(beds, "evil") != isBoth {
			t.Fatalf("%s: the file of bed is\n%s", what, desk.Read(beds))
		}
	}
}

// TestWhoLeftIsPutOutByNoLine is lap, which gives a server another address and takes itself out:
// nobody can put it out any more.
func TestWhoLeftIsPutOutByNoLine(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "lap")
	desk, lap := homes[0], homes[1]
	identity := trial.New(t).Key
	desk.fills(map[string]string{mail: carries("192.0.2.7", identity)})
	lap.hears(desk)
	desk.unsays()
	lap.Delete(device.Place("lap"))
	lap.slips(desk, map[string]string{mail: carries("192.0.2.8", identity)})
	text := desk.device(mail)
	if !strings.Contains(text, "address, by the word of lap. ") ||
		!strings.Contains(text, "it, one of your devices is in other hands, ") {
		t.Fatalf("desk says %q", text)
	}
}

// TestAKeyOfTheDayNamesNobodyAlone is lap in other hands, in two visits: it gives bed, or a
// guest, a key of its own, and with that changes another device. What it did is told with its
// name, and no line puts out who had the key, or gives lap its own back.
func TestAKeyOfTheDayNamesNobodyAlone(t *testing.T) {
	t.Parallel()

	for who, changes := range map[string]string{"bed": "sofa", "cousin": "lap"} {
		homes := house(t, "desk", "lap", "bed", "sofa")
		desk, lap := homes[0], homes[1]
		next, given := enter(t, trial.New(t), who), device.Place(who)
		before := ""
		if lap.is(given) {
			before = lap.Read(given)
		}
		lap.slips(desk, map[string]string{given: presents(t, next.Key)})
		desk.looks()
		next.copies(lap)
		next.name = "lap"
		changed := device.Place(changes)
		next.commits(map[string]string{changed: presents(t, trial.New(t).Key)})
		if before != "" {
			next.commits(map[string]string{given: before})
		}
		next.tells(desk, shared)
		text := desk.device(changed)
		if !strings.HasPrefix(text, "Of "+changes+" this changed: signs, by the word of "+who+
			" (let in by lap). ") || strings.Contains(text, "git restore") ||
			!strings.Contains(text, "it, one of your devices is in other hands, ") {
			t.Fatalf("%s: desk says %q", who, text)
		}
	}
}

// TestAGuestOfTheDayComesBackByNobody is one that lap let in, and took out at a later visit.
func TestAGuestOfTheDayComesBackByNobody(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "lap")
	desk, lap := homes[0], homes[1]
	lap.slips(desk, map[string]string{cousin: presents(t, trial.New(t).Key)})
	desk.looks()
	lap.Delete(cousin)
	lap.slips(desk, nil)
	text := desk.device(cousin)
	if !strings.HasPrefix(
		text,
		"cousin went out of your folder, put out by lap. It came, or got ",
	) ||
		strings.Contains(text, "git restore") {
		t.Fatalf("desk says %q", text)
	}
}

// TestTheFirstLookOfThisVersionTellsToo is one on a PC where nothing says yet what was last told.
func TestTheFirstLookOfThisVersionTellsToo(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "lap", "bed")
	desk, lap := homes[0], homes[1]
	if err := os.Remove(filepath.Join(desk.State, "told")); err != nil {
		t.Fatal(err)
	}
	beds := device.Place("bed")
	lap.slips(desk, map[string]string{beds: presents(t, trial.New(t).Key)})
	text := desk.device(beds)
	if !strings.HasPrefix(text, "Of bed this changed: signs, by the word of lap. ") {
		t.Fatalf("desk says %q", text)
	}
}

// TestAJoinOfManyOldStatesIsNotRead is one change with more sides than a look reads: each who
// signed any change since is named.
func TestAJoinOfManyOldStatesIsNotRead(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "lap", "bed", "sofa")
	desk, lap, sofa := homes[0], homes[1], homes[3]
	sides := strings.Fields(lap.Git("rev-list", shared))
	sofa.commits(map[string]string{"people/alice/notes": "of sofa\n"})
	lap.copies(sofa)
	lap.Write(device.Place("bed"), presents(t, trial.New(t).Key))
	desk.one.Limits.Told = len(sides)
	lap.tells(desk, lap.signs(append([]string{shared}, sides...)...))
	text := desk.device(device.Place("bed"))
	if !strings.HasPrefix(text, "Of bed this changed: signs, by the word of lap and sofa. ") {
		t.Fatalf("of %d sides desk says %q", len(sides), text)
	}
}

// TestAKeyOfThreeVisitsComesBackByNobody is bed, which lap puts out, lets in with a key of its
// own, and puts out again.
func TestAKeyOfThreeVisitsComesBackByNobody(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "lap", "bed")
	desk, lap := homes[0], homes[1]
	beds := device.Place("bed")
	for _, content := range []string{"", presents(t, trial.New(t).Key), ""} {
		if content == "" {
			lap.Delete(beds)
		} else {
			lap.Write(beds, content)
		}
		lap.slips(desk, nil)
		desk.looks()
	}
	text := desk.device(beds)
	if !strings.HasPrefix(text, "bed went out of your folder, put out by lap. It came, or got ") ||
		strings.Contains(text, "git restore") {
		t.Fatalf("desk says %q", text)
	}
}

// TestAmongTooManyChangesWhoSignedAnyIsNamed is a flood of changes, in which a server has another
// address.
func TestAmongTooManyChangesWhoSignedAnyIsNamed(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "lap", "bed")
	desk, lap := homes[0], homes[1]
	identity := trial.New(t).Key
	desk.fills(map[string]string{mail: carries("192.0.2.7", identity)})
	lap.hears(desk)
	desk.goes()
	desk.unsays()
	desk.one.Limits.Told = 2
	for at := range 3 {
		lap.commits(map[string]string{mail: carries("192.0.2."+strconv.Itoa(at), identity)})
	}
	lap.tells(desk, shared)
	text := desk.device(mail)
	if !strings.Contains(text, "address, by the word of lap. ") ||
		!strings.Contains(text, "type: sudo monad-folder put-out lap. Then type in the folder: ") {
		t.Fatalf("desk says %q", text)
	}
}

// TestALookThatEndsBeforeItTellsLosesNothing is one that fails once the folder moved, where it
// notes what it has to say: the next look says what came by it.
func TestALookThatEndsBeforeItTellsLosesNothing(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "lap")
	desk, lap := homes[0], homes[1]
	lap.slips(desk, map[string]string{cousin: presents(t, trial.New(t).Key)})
	note := filepath.Join(desk.State, entrants)
	if err := os.MkdirAll(filepath.Join(note, "deep"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := desk.one.Once(t.Context()); err == nil || !desk.is(cousin) {
		t.Fatalf("the look does not end there: %v", err)
	}
	if err := os.RemoveAll(note); err != nil {
		t.Fatal(err)
	}
	text := desk.device(cousin)
	if !strings.HasPrefix(text, "cousin came into your folder, let in by lap. ") {
		t.Fatalf("the next look says %q", text)
	}
}

// TestAJoinThatGoesBackIsNamed is lap, which joins what is now with an older change of desk, of
// the same day, and so has the older address of a server again.
func TestAJoinThatGoesBackIsNamed(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "lap", "bed")
	desk, lap, bed := homes[0], homes[1], homes[2]
	identity := trial.New(t).Key
	desk.fills(map[string]string{mail: carries("192.0.2.7", identity)})
	bed.hears(desk)
	bed.goes()
	bed.unsays()
	desk.goes()
	desk.fills(map[string]string{mail: carries("192.0.2.8", identity)})
	older := desk.Git("rev-parse", shared)
	desk.goes()
	desk.fills(map[string]string{mail: carries("192.0.2.9", identity)})
	for _, home := range homes[1:] {
		home.hears(desk)
		home.goes()
	}
	text := bed.device(mail)
	if !strings.Contains(text, "address, by the word of desk. ") {
		t.Fatalf("before the join bed says %q", text)
	}
	lap.Write(mail, carries("192.0.2.8", identity))
	lap.tells(bed, lap.signs(shared, older))
	text = bed.device(mail)
	if !bed.holds(mail, "192.0.2.8") ||
		!strings.Contains(text, "address, by the word of desk and lap. ") {
		t.Fatalf("bed says %q", text)
	}
}

// TestAJoinWithAnOlderStateIsNamed is lap, which joins what is now with a state from before a
// day, and so has the older identity of a server again, and no bed.
func TestAJoinWithAnOlderStateIsNamed(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "lap", "bed")
	desk, lap := homes[0], homes[1]
	first, second := carries("192.0.2.7", trial.New(t).Key), carries("192.0.2.7", trial.New(t).Key)
	beds := device.Place("bed")
	before := desk.Git("log", "-1", "--diff-filter=A", "--format=%P", shared, "--", beds)
	desk.fills(map[string]string{mail: first})
	older := desk.Git("rev-parse", shared)
	desk.goes()
	desk.fills(map[string]string{mail: second})
	lap.hears(desk)
	lap.goes()
	desk.unsays()
	lap.Write(mail, first)
	lap.Git("update-ref", shared, lap.signs(shared, older))
	lap.tells(desk, shared)
	text := desk.device(mail)
	if desk.Read(mail) != first || !strings.Contains(text, "identity, by the word of lap. ") {
		t.Fatalf("desk says %q", text)
	}
	lap.tells(desk, lap.without("bed", shared, before))
	text = desk.device(beds)
	if desk.is(beds) || !strings.HasPrefix(text, "bed went out of your folder, put out by lap. ") {
		t.Fatalf("desk says %q", text)
	}
}

// TestAGuestThatWentIsPutOutByNoLine is one that lap let in, that gave a server another address,
// and that went, all in one visit: lap alone can be put out.
func TestAGuestThatWentIsPutOutByNoLine(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "lap")
	desk, lap := homes[0], homes[1]
	identity := trial.New(t).Key
	desk.fills(map[string]string{mail: carries("192.0.2.7", identity)})
	lap.hears(desk)
	desk.unsays()
	guest := enter(t, trial.New(t), "cousin")
	lap.commits(map[string]string{cousin: presents(t, guest.Key)})
	guest.copies(lap)
	guest.commits(map[string]string{mail: carries("192.0.2.8", identity)})
	guest.Delete(cousin)
	guest.name = "lap"
	guest.slips(desk, nil)
	text := desk.device(mail)
	if !strings.Contains(text, "address, by the word of cousin (let in by lap). ") ||
		!strings.Contains(text, "it, one of your devices is in other hands, ") {
		t.Fatalf("desk says %q", text)
	}
}

// TestAKeyOfItsOwnComesBackByNobody is a stolen PC that changes its key, which another quotes,
// or which it says another did: no line has the old one. Put out, it comes back as it last was,
// if at all.
func TestAKeyOfItsOwnComesBackByNobody(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "lap", "bed")
	desk, lap, bed := homes[0], homes[1], homes[2]
	own := device.Place("lap")
	bed.edits(person, "k4 = 4", "k4 = bed")
	bed.goes()
	lap.commits(map[string]string{person: strings.Replace(five, "k4 = 4", "k4 = lap", 1)})
	lap.commits(map[string]string{own: presents(t, trial.New(t).Key)})
	lap.tells(bed, shared)
	bed.looks()
	desk.hears(bed)
	for who, cure := range map[*home]string{
		bed: "it, lap is in other hands", desk: "it, one of your devices is in other hands",
	} {
		text := who.device(own)
		if !strings.HasPrefix(text, "Of lap this changed: signs, ") ||
			!strings.Contains(text, cure) || strings.Contains(text, "git restore") {
			t.Fatalf("%s says %q", who.name, text)
		}
	}
	desk.goes()
	desk.puts(lap)
	text := desk.device(own)
	if !strings.HasPrefix(
		text,
		"lap went out of your folder, put out by "+
			"desk. It came, or got its key, in the last day, so no line has it back: ",
	) {
		t.Fatalf("desk says %q", text)
	}
}

// TestAMachineThatWentComesBackByItself is a PC that another put out: the line commits it alone,
// beside an edit that the owner had staged.
func TestAMachineThatWentComesBackByItself(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "lap", "bed")
	desk, lap := homes[0], homes[1]
	own := device.Place("bed")
	lap.Delete(own)
	lap.slips(desk, nil)
	text := desk.device(own)
	desk.edits(person, "k1 = 1", "k1 = half")
	desk.Git("add", "--all", "--force")
	desk.shell(text, "in the folder: ")
	files := desk.Git("show", "--name-only", "--format=", "HEAD")
	if !desk.is(own) || files != own {
		t.Fatalf("%s\ncommits %q", text, files)
	}
}

// carries is the file of a server.
func carries(address, identity string) string {
	return `{ "address": "` + address + `", "identity": "` + identity + `", "version": 1 }` + "\n"
}

// commits writes some files, and makes them a change of the device, whatever the looks say.
func (home *home) commits(files map[string]string) {
	home.tb.Helper()

	for file, content := range files {
		home.Write(file, content)
	}
	home.Git("update-ref", shared, home.signs(shared))
}

// device is what a look says of the file of a device.
func (home *home) device(file string) string {
	home.tb.Helper()

	for _, one := range home.looks() {
		if one.Kind == notice.Came && slices.Equal(one.Files, []string{file}) {
			return one.Text
		}
	}

	return ""
}

// disguises is how lap changes the file of bed so that another seems to have done it. Each gives
// the PC that has the last of its changes.
func disguises(t *testing.T) map[string]func(lap *home, good, evil string) *home {
	t.Helper()

	own, beds := device.Place("lap"), device.Place("bed")

	return map[string]func(lap *home, good, evil string) *home{
		"a key of bed": func(lap *home, _, evil string) *home {
			next := enter(t, trial.New(t), "bed")
			lap.commits(map[string]string{beds: presents(t, next.Key)})
			next.copies(lap)
			next.name = "lap"
			next.commits(map[string]string{beds: evil})

			return next
		},
		"an older state": func(lap *home, good, evil string) *home {
			lap.commits(map[string]string{beds: evil})
			older := lap.Git("rev-parse", shared)
			lap.commits(map[string]string{beds: good})
			lap.Write(beds, evil)
			lap.Git("update-ref", shared, lap.signs(shared, older))

			return lap
		},
		"another key": func(lap *home, _, evil string) *home {
			first, next := lap.Read(own), enter(t, trial.New(t), "lap")
			lap.commits(map[string]string{own: presents(t, next.Key)})
			next.copies(lap)
			next.commits(map[string]string{beds: evil})
			next.commits(map[string]string{own: first})

			return next
		},
		"two branches": func(lap *home, good, evil string) *home {
			base := lap.Git("rev-parse", shared)
			lap.Write(beds, evil)
			one := lap.signs(base)
			lap.Write(beds, strings.Replace(evil, "evil", "other", 1))
			other := lap.signs(base)
			lap.Write(beds, good)
			other = lap.signs(other)
			lap.Write(beds, evil)
			lap.Git("update-ref", shared, lap.signs(one, other))

			return lap
		},
		"a quote": func(lap *home, _, evil string) *home {
			lap.Write(beds, evil)
			key := rights.Fingerprint(strings.Split(evil, `"`)[7])
			lap.Git("update-ref", shared, lap.quotes(history.Quote{
				Change: strings.Repeat("0", 64), Key: key,
			}, shared))

			return lap
		},
	}
}
