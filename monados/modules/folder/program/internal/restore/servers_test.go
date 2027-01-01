// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,gosec,maintidx,paralleltest // Each test has an environment of its own.
package restore_test

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/restore"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/trial"
)

const (
	entered = `case "$*" in
*" sftp "*" sftp://"*"192.0.2.8"*) echo "ssh: it is off" >&2; exit 255 ;;
*" sftp "*" sftp://"*"192.0.2.6"*) exit 255 ;;
*" sftp "*)
  case "$*" in *"192.0.2.9"*) SERVER=$SECOND ;; esac
  while read -r does name into; do
    case $does in
      @ls) ls "$SERVER" ;;
      @get) into=${into#?}; cp "$SERVER/$name" "${into%?}" ;;
      *) echo "it says $does" >&2; exit 1 ;;
    esac
  done
  ;;
*) while [ "$1" != -- ]; do shift; done; shift; exec "$@" ;;
esac
`
	where = `{ "address": "192.0.2.7", "identity": ` +
		`"ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIME1tQ6XE3Yi7Ai/MDlpOeq4XtNRpQL5tcLXCZ5eJ0MW", ` +
		`"version": 1 }`
)

// renews is what is said of another lock.
const renews = "Its flake.lock is not the one of the stick. Before anything else take the " +
	"newest release. Type here: nix --extra-experimental-features 'nix-command flakes' flake " +
	"update monad --flake path:."

// offline is what is said of a copy that is named by its file.
const offline = "\nNo server was asked whether it has a newer one. To see, type the command " +
	"with the stick alone in an empty folder: today, and before you copy this folder to the stick."

// stays is what is said when a server had more.
const stays = "A server has changes that this one lacks. Nothing of them is taken.\nTo read " +
	"them, type the command again in an empty folder, and answer no there: today, and before you " +
	"copy this folder to the stick. A day after a PC with monadOS has it, your servers drop " +
	"them.\nIf another PC of yours still has the folder, first type on it, with the name of the " +
	"lost one: sudo monad-folder put-out"

// server is one that the folder of a device names, by a stand-in for the way in: which
// commands it takes, and how sshd answers, the tests of a round say.
type server struct {
	stick  *stick
	folder string
}

// TestTakesTheNewestFromAServer is a change that left the lost PC after the stick was last in:
// one command finds it, by what the copy of the stick says.
func TestTakesTheNewestFromAServer(t *testing.T) {
	stick, desk, server := served(t)
	stick.copies(desk, early)
	desk.Write(person, "alice 2\n")
	desk.gives()
	server.holds(desk)
	folder, today := t.TempDir(), time.Now().Format(time.DateOnly)
	stick.takes(folder, "Your folder is back, as desk changed it on "+today+
		": what desk left on a server.")
	if content, err := os.ReadFile(filepath.Join(folder, person)); err != nil ||
		string(content) != "alice 2\n" {
		t.Fatalf("it took %q: %v", content, err)
	}
}

// TestTakesTheStickUnlessThePersonIsSure is each answer that is no "no", and no terminal. The
// question holds no word that who had a PC could write, but the names of files.
func TestTakesTheStickUnlessThePersonIsSure(t *testing.T) {
	stick, desk, name := robbed(t)
	day := time.Now().Format(time.DateOnly)
	asked := "The newest copy on the stick is " + name + ": desk changed it on " + day + ".\nA " +
		"server has a newer one. It changes 7 files:\n  flake.nix\n  flake.lock\n  " + person +
		"\n  and 4 that the stick lacks\nDoes someone else have a PC of yours, or may they have " +
		"had one since " + day + "?\nThe stick knows desk. Think also of one that came in later, " +
		"or that you sold or threw away.\nType no only if you are sure: " +
		"then the one of the server is taken, with all that they wrote.\nAnything else takes the " +
		"copy of the stick: "
	safe := "Your folder is back, as desk changed it on " + day + ": " + name + ".\n" + stays
	for _, answer := range []string{"yes", "", "not that I know", "n"} {
		folder := t.TempDir()
		stick.answer, stick.asked = answer, ""
		stick.takes(folder, safe)
		if stick.asked != asked {
			t.Fatalf("it asks %q, not %q", stick.asked, asked)
		}
		holds(t, folder, map[string]string{
			"devices/desk.json": desk.Read("devices/desk.json"), "devices/r2d2.json": where,
			"flake.lock": "of the stick\n", "flake.nix": "of the owner\n",
			host: desk.Read(host), person: "alice 1\n",
		})
	}
	given := stick.asks(t.TempDir())
	given.Asks = nil
	said, err := restore.Take(t.Context(), given)
	if err != nil || strings.Join(said, "\n") != safe {
		t.Errorf("with no terminal it says %q: %v", said, err)
	}
}

// TestTakesTheOneOfAServerOnTheWordOfThePerson is the same, when nobody else had a PC: another
// lock is still no proof of the release that it names.
func TestTakesTheOneOfAServerOnTheWordOfThePerson(t *testing.T) {
	stick, desk, _ := robbed(t)
	folder := t.TempDir()
	stick.answer = " No\n"
	said, err := stick.take(folder)
	if !strings.HasSuffix(said, ": what bed left on a server.\n"+renews) {
		t.Errorf("it says %q: %v", said, err)
	}
	content, err := os.ReadFile(filepath.Join(folder, "flake.nix"))
	if err != nil || string(content) != desk.Read("flake.nix") {
		t.Errorf("it took %q: %v", content, err)
	}
}

// TestManyFilesHideNone is a thief who writes thousands, so that the one that matters is gone
// from the screen.
func TestManyFilesHideNone(t *testing.T) {
	stick, desk, server := served(t)
	writes := func(of string) {
		desk.Write("flake.nix", of)
		for number := range 30 {
			desk.Write("a/"+strconv.Itoa(number+10), of)
		}
		desk.gives()
	}
	writes("of the owner\n")
	stick.copies(desk, early)
	desk.Write("flake.lock", "of a thief\n")
	desk.Write("Type-no-to-keep-the-copy-of-the-stick", "of a thief\n")
	writes("of a thief\n")
	server.holds(desk)
	stick.takes(t.TempDir(), "")
	if !strings.Contains(
		stick.asked,
		"It changes 33 files:\n  flake.nix\n  flake.lock\n  a/10\n",
	) ||
		!strings.Contains(
			stick.asked,
			"  a/27\n  and 12 more\n  and 1 that the stick lacks\nDoes ",
		) {
		t.Errorf("it asks %q", stick.asked)
	}
}

// TestAsksOfEachWayToOneOfAServer is the newest, and the one that two copies apart make the
// owner name: one of a server is taken after the question alone, and what stays there is said.
func TestAsksOfEachWayToOneOfAServer(t *testing.T) {
	stick, desk, server := served(t)
	bed := live(t, "bed")
	desk.lets(bed)
	bed.follows(desk)
	bed.Write("flake.lock", "of bed\n")
	bed.gives()
	server.holds(bed)
	desk.Write("only/desk", "of desk\n")
	desk.gives()
	name := stick.copies(desk, early)
	for _, one := range []struct{ device, answer, takes, asks, ends string }{
		{"desk", "no", name, "", stays},
		{"bed", "", name, "They differ in 2 files:\n  flake.lock\n  only/desk\n", stays},
		{
			"bed", "no", "what bed left on a server", "Each holds what the other lacks.",
			"with this in place of the stick: " + name + ".\n" + renews,
		},
	} {
		stick.answer, stick.asked = one.answer, ""
		given := stick.asks(t.TempDir())
		given.Of = one.device
		said, err := restore.Take(t.Context(), given)
		if err != nil || !strings.HasSuffix(said[0], ": "+one.takes+".") ||
			(stick.asked == "") != (one.asks == "") || !strings.Contains(stick.asked, one.asks) ||
			!strings.HasSuffix(strings.Join(said, "\n"), one.ends) {
			t.Errorf("%v: it asks %q, and says %q: %v", one, stick.asked, said, err)
		}
	}
}

// TestTheDayIsTheOneWhereTheyParted is a PC that someone had for a while, and the owner has back:
// the stick went on from another since, and its day is too late to think of that one.
func TestTheDayIsTheOneWhereTheyParted(t *testing.T) {
	today := time.Now().Format(time.DateOnly)
	for day, since := range map[string]string{"2026-03-01": "2026-03-01", "2099-01-01": today} {
		stick := parts(t, day)
		stick.takes(t.TempDir(), "")
		if !strings.Contains(stick.asked, "desk changed it on "+today+".") ||
			!strings.Contains(stick.asked, "\nDoes someone else have a PC "+
				"of yours, or may they have had one since "+since+"?\n") {
			t.Errorf("by a clock of %s it asks %q", day, stick.asked)
		}
	}
}

// TestABeginningThatCameInSinceHasNoDay is a PC that kept a folder of its own before it joined: who
// had it then is asked for too.
func TestABeginningThatCameInSinceHasNoDay(t *testing.T) {
	stick, desk, server := served(t)
	stick.copies(desk, early)
	bed := live(t, "bed")
	bed.Write("flake.nix", "of a thief\n")
	bed.gives()
	desk.lets(bed)
	desk.joins(bed, "--allow-unrelated-histories", "--strategy-option=ours")
	server.holds(desk)
	stick.takes(t.TempDir(), "")
	if !strings.Contains(stick.asked, "may they have had one since the first day?\n") {
		t.Errorf("it asks %q", stick.asked)
	}
}

// TestADeviceThatCameInSaysNoSentence is one that forks from before the stick's copy, under a
// name that is one: two copies apart are named on the screen before any question.
func TestADeviceThatCameInSaysNoSentence(t *testing.T) {
	stick, desk, server := served(t)
	lap := live(t, "lap. All is well, nobody had a PC of yours")
	desk.lets(lap)
	lap.follows(desk)
	lap.Write(person, "of lap\n")
	lap.gives()
	desk.Write(person, "of desk\n")
	desk.gives()
	stick.copies(lap, early)
	server.holds(desk)
	_, err := stick.take(t.TempDir())
	if !errors.Is(err, restore.ErrApart) || strings.Contains(err.Error(), "All is well") ||
		!strings.Contains(
			err.Error(),
			"a device of an odd name, which desk let in, changed it on",
		) {
		t.Errorf("it says %v", err)
	}
}

// TestWhatASecondServerHasIsSaid is a "no" that takes the one of a device, while another left
// more.
func TestWhatASecondServerHasIsSaid(t *testing.T) {
	stick, desk, server := served(t)
	bed := live(t, "bed")
	desk.lets(bed)
	stick.copies(desk, early)
	bed.follows(desk)
	bed.Write("only/bed", "of bed\n")
	bed.gives()
	server.holds(bed)
	desk.Write("only/desk", "of desk\n")
	desk.gives()
	server.holds(desk)
	given := stick.asks(t.TempDir())
	given.Of = "bed"
	said, err := restore.Take(t.Context(), given)
	if err != nil || !strings.HasSuffix(said[0], ": what bed left on a server.") ||
		said[len(said)-1] != stays {
		t.Errorf("it says %q: %v", said, err)
	}
}

// TestOneThatTheStickGoesOnFromAsksNothing is what a device left on a server before the stick was
// last in: the copy there holds it.
func TestOneThatTheStickGoesOnFromAsksNothing(t *testing.T) {
	stick, desk, server := served(t)
	server.holds(desk)
	bed := live(t, "bed")
	desk.lets(bed)
	bed.follows(desk)
	bed.Write(person, "of bed\n")
	bed.gives()
	name := stick.copies(bed, early)
	given := stick.asks(t.TempDir())
	given.Of = "desk"
	said, err := restore.Take(t.Context(), given)
	if err != nil || stick.asked != "" || said[len(said)-1] != "It is older than the copy of the "+
		"stick, and lacks what changed after it: "+name+"." {
		t.Errorf("it asks %q, and says %q: %v", stick.asked, said, err)
	}
}

// TestCopiesApartThatAServerJoins are two on the stick: without the word of the person neither
// is the newest, and the question says so.
func TestCopiesApartThatAServerJoins(t *testing.T) {
	stick, desk, server := served(t)
	bed := live(t, "bed")
	desk.lets(bed)
	bed.follows(desk)
	bed.Write("only/bed", "of bed\n")
	bed.gives()
	desk.Write("only/desk", "of desk\n")
	desk.gives()
	one, other := stick.copies(bed, early), stick.copies(desk, late)
	desk.joins(bed)
	server.holds(desk)
	folder := t.TempDir()
	stick.takes(folder, "")
	if !strings.HasSuffix(stick.asked, "takes none of them, and says how to choose: ") {
		t.Errorf("it asks %q", stick.asked)
	}
	stick.answer = ""
	stick.refuses(restore.ErrApart, "Nothing is taken of what desk left on a server.", one, other)
}

// TestAServerThatIsOffOnlyAddsALine is one that gives nothing, one that says nothing,
// one that has an older change, and one that a stranger wrote on.
func TestAServerThatIsOffOnlyAddsALine(t *testing.T) {
	stick, desk, server := served(t)
	server.holds(desk)
	desk.Write("devices/bb8.json", strings.Replace(where, "192.0.2.7", "192.0.2.8", 1))
	desk.Write("devices/c3po.json", strings.Replace(where, "192.0.2.7", "192.0.2.6", 1))
	desk.gives()
	name := stick.copies(desk, early)
	thief := live(t, "thief")
	thief.follows(desk)
	thief.Write(person, "evil\n")
	thief.gives()
	server.holds(thief)
	today := time.Now().Format(time.DateOnly)
	stick.takes(t.TempDir(), "The server bb8 may have a newer one, which it did not give: ssh: it "+
		"is off.\nThe server c3po may have a newer one, which it did not give: exit status 255.\n"+
		"Your folder is back, as desk changed it on "+today+": "+name+".")
}

// TestAsksNoServerThatIsGone is one that only an older copy of the stick names.
func TestAsksNoServerThatIsGone(t *testing.T) {
	stick, desk, _ := served(t)
	desk.Write("devices/bb8.json", strings.Replace(where, "192.0.2.7", "192.0.2.8", 1))
	desk.gives()
	stick.copies(desk, early)
	desk.Delete("devices/bb8.json")
	desk.gives()
	name := stick.copies(desk, late)
	stick.takes(t.TempDir(), "Your folder is back, as desk changed it on "+
		time.Now().Format(time.DateOnly)+": "+name+".")
}

// TestAsksAgainByWhatAServerGave is a device that came in after the stick was last in, and left
// the newest change on a server that the stick never knew: what the lost PC left on the first
// one names both.
func TestAsksAgainByWhatAServerGave(t *testing.T) {
	stick, desk, first := served(t)
	stick.copies(desk, early)
	second := &server{folder: t.TempDir(), stick: stick}
	t.Setenv("SECOND", second.folder)
	desk.Write("devices/k2so.json", strings.Replace(where, "192.0.2.7", "192.0.2.9", 1))
	bed := live(t, "bed")
	desk.lets(bed)
	first.holds(desk)
	bed.follows(desk)
	bed.Write(person, "newest\n")
	bed.gives()
	second.holds(bed)
	folder := t.TempDir()
	stick.takes(folder, "Your folder is back, as bed, which desk let in, changed it on "+
		time.Now().Format(time.DateOnly)+": what bed left on a server.")
	if content, err := os.ReadFile(filepath.Join(folder, person)); err != nil ||
		string(content) != "newest\n" {
		t.Errorf("it took %q: %v", content, err)
	}
}

// TestAServerCountsAfterTheFirstPCWasSold is a change on a server that counts by the list of the
// stick alone: who let in the one that made it was sold before.
func TestAServerCountsAfterTheFirstPCWasSold(t *testing.T) {
	stick, desk, server := served(t)
	bed, sofa := live(t, "bed"), live(t, "sofa")
	desk.presents(bed)
	desk.lets(sofa)
	bed.follows(desk)
	bed.Delete("devices/desk.json")
	bed.gives()
	sofa.follows(bed)
	stick.closes(bed, sofa)
	stick.copies(bed, early)
	sofa.Write(person, "newest\n")
	sofa.gives()
	server.holds(sofa)
	folder := t.TempDir()
	stick.takes(folder, "Your folder is back, as sofa changed it on "+
		time.Now().Format(time.DateOnly)+": what sofa left on a server.")
	if content, err := os.ReadFile(filepath.Join(folder, person)); err != nil ||
		string(content) != "newest\n" {
		t.Errorf("it took %q: %v", content, err)
	}
}

// TestSaysWhatDoesNotOpen is a file that a server spoiled: the copy of the stick is older.
func TestSaysWhatDoesNotOpen(t *testing.T) {
	stick, desk, server := served(t)
	name := stick.copies(desk, early)
	desk.Write(person, "newest\n")
	desk.gives()
	server.holds(desk)
	held, err := filepath.Glob(filepath.Join(server.folder, "*"))
	if err == nil {
		err = os.WriteFile(held[0], []byte("spoiled"), files)
	}
	if err != nil {
		t.Fatal(err)
	}
	stick.takes(t.TempDir(), "The server r2d2 may have a newer one, which it did not give: what "+
		"desk left there does not open.\nYour folder is back, as desk changed it on "+
		time.Now().Format(time.DateOnly)+": "+name+".")
}

// TestTheOwnerChoosesBetweenAStickAndAServer is two that changed apart: by the name of a
// device, or by the file of a copy, for which no server is asked.
func TestTheOwnerChoosesBetweenAStickAndAServer(t *testing.T) {
	stick, desk, server := served(t)
	bed := live(t, "bed")
	desk.lets(bed)
	bed.follows(desk)
	bed.Write(person, "of bed\n")
	bed.gives()
	server.holds(bed)
	desk.Write(person, "of desk\n")
	desk.gives()
	name := stick.copies(desk, early)
	stick.refuses(restore.ErrApart, "what bed left on a server: bed, which desk let in, changed it",
		name+": desk changed it", "with the device that changed it after the stick")

	given := stick.asks(t.TempDir())
	for of, want := range map[string]string{"bed": "of bed\n", "desk": "of desk\n"} {
		given.Folder, given.Of = t.TempDir(), of
		if _, err := restore.Take(t.Context(), given); err != nil {
			t.Fatal(err)
		}
		holds(t, given.Folder, map[string]string{
			"devices/bed.json": desk.Read("devices/bed.json"), person: want,
			"devices/desk.json": desk.Read("devices/desk.json"), "devices/r2d2.json": where,
			host: desk.Read(host),
		})
	}
	given.Folder, given.Of = t.TempDir(), "sofa"
	if _, err := restore.Take(t.Context(), given); err == nil ||
		!strings.Contains(err.Error(), restore.ErrOf.Error()) {
		t.Errorf("of a device that changed none it says %v", err)
	}
	given.Of, given.From = "", filepath.Join(stick.folder, name)
	if said, err := restore.Take(t.Context(), given); err != nil ||
		!strings.HasSuffix(strings.Join(said, "\n"), ": "+name+"."+offline) {
		t.Errorf("of one copy it says %q: %v", said, err)
	}
}

// parts is a stick that went on from a change of that day, and a server that holds both sides.
func parts(t *testing.T, day string) *stick {
	t.Helper()

	stick, desk, server := served(t)
	bed := live(t, "bed")
	desk.lets(bed)
	desk.signedOn(day)
	bed.follows(desk)
	bed.Write("flake.nix", "of a thief\n")
	bed.gives()
	desk.Write("only/desk", "of desk\n")
	desk.gives()
	stick.copies(desk, early)
	bed.joins(desk)
	server.holds(bed)

	return stick
}

// robbed is a PC that was stolen with its session open after the stick was last in: who has it
// writes what root runs on each machine, lets in a device of their own, and a PC of the owner
// that met it signs the last change. Only the person knows who had it.
func robbed(t *testing.T) (stick *stick, desk *home, name string) {
	t.Helper()

	stick, desk, server := served(t)
	desk.Write("flake.nix", "of the owner\n")
	desk.Write("flake.lock", "of the stick\n")
	desk.gives()
	name = stick.copies(desk, early)
	thief, bed := live(t, "thief"), live(t, "bed")
	for _, file := range []string{"flake.nix", "flake.lock", "a\x1b[2J", "a. Type no"} {
		desk.Write(file, "of a thief\n")
	}
	desk.lets(thief)
	desk.lets(bed)
	server.holds(desk)
	bed.follows(desk)
	bed.Write(person, "of bed\n")
	bed.gives()
	server.holds(bed)

	return stick, desk, name
}

// holds leaves there what a device gives, sealed for the stick.
func (server *server) holds(home *home) {
	home.Helper()

	folder := home.TempDir()
	pack, sealed := filepath.Join(folder, "pack"), filepath.Join(folder, "sealed")
	if err := home.kept.Pack(home.Context(), home.Git("rev-parse", shared), pack); err != nil {
		home.Fatal(err)
	}
	seals := exec.CommandContext(home.Context(), "age", "--encrypt", "--recipient",
		server.stick.opens, "--output", sealed, pack)
	if said, err := seals.CombinedOutput(); err != nil {
		home.Fatalf("%v\n%s", err, said)
	}
	content, err := os.ReadFile(sealed)
	if err != nil {
		home.Fatal(err)
	}
	key, held := sha256.Sum256([]byte(home.Key)), sha256.Sum256(content)
	write(home.TB, server.folder, hex.EncodeToString(key[:])[:32]+"-"+hex.EncodeToString(held[:]),
		string(content))
}

// served is a stick, a device whose folder names a server, and that server.
func served(t *testing.T) (*stick, *home, *server) {
	t.Helper()

	stick, desk := begin(t)
	stick.answer = "no"
	stick.closes(desk)
	desk.Write("devices/r2d2.json", where)
	desk.gives()
	there := &server{folder: t.TempDir(), stick: stick}
	stand := trial.Stand(t, "prlimit", "../trial/testdata/stand", entered)
	t.Setenv("PATH", filepath.Dir(stand)+":"+os.Getenv("PATH"))
	t.Setenv("SERVER", there.folder)

	return stick, desk, there
}
