// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,maintidx // One story each.
package look_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/device"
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

	for file, content := range files {
		home.Write(file, content)
	}
	home.Git("update-ref", shared, home.signs(shared))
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

// TestADeviceWithItsOwnNewKeyGetsNoneBack is a stolen PC that changes its key, once, or twice with
// a
// look between or none: the line puts it out, and offers no key that the thief has too.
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
			!strings.HasPrefix(said[0].Text, "Of lap this changed: signs, ") ||
			!strings.HasSuffix(
				said[0].Text,
				"lap is in other hands: type: sudo monad-folder put-out lap",
			) {
			t.Fatalf("%d times: desk says %+v", times, said)
		}
	}
}

// TestWhoIsOutIsNamedByWhatItDid is a PC that changed the key of a server, and was put out: once
// its
// owner gives the server another address, each of the two is told by who did it.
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

// carries is the file of a server.
func carries(address, identity string) string {
	return `{ "address": "` + address + `", "identity": "` + identity + `", "version": 1 }` + "\n"
}
