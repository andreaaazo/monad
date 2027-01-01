// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,gosec,maintidx,wrapcheck // Names and fixtures are the specification.
package restore_test

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/history"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/restore"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/rights"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/trial"
)

const (
	early  = "2026-01-01"
	files  = 0o600
	host   = "hosts/desk/host.nix"
	late   = "2026-01-09"
	person = "people/alice/person.nix"
	shared = "refs/monad/folder"
	stand  = `group() { cut -d ' ' -f 5 "/proc/$1/stat"; }
case "$*" in
"--decrypt -- "*) [ "$(group $$)" = "$(group "$PPID")" ] && cat "$3" ;;
*) exec age "$@" ;;
esac
`
)

// home is a device of the owner, or of a thief.
type home struct {
	testing.TB
	*trial.Device

	kept *history.History
	name string
}

// stick is the one of the copies. Its key lies open: a stand-in for the passphrase of age.
type stick struct {
	tb     testing.TB
	age    string
	answer string
	asked  string
	folder string
	opens  string
	secret string
}

// TestTakesTheNewestOfADeviceThatIsIn is one that the stick knows, or that such a one let in:
// by what the histories hold, whatever the days say.
func TestTakesTheNewestOfADeviceThatIsIn(t *testing.T) {
	t.Parallel()

	stick, desk := begin(t)
	stick.closes(desk)
	stick.copies(desk, late)
	bed := live(t, "bed")
	desk.lets(bed)
	bed.follows(desk)
	bed.Write(person, "alice 2\n")
	if err := os.Chmod(filepath.Join(bed.Folder, person), 0o700); err != nil {
		t.Fatal(err)
	}
	bed.gives()
	newest := stick.copies(bed, early)

	folder := t.TempDir()
	write(t, folder, host, "installed\n")
	today := time.Now().Format(time.DateOnly)
	stick.takes(
		folder,
		"Your folder is back, as bed, which desk let in, changed it on "+today+": "+newest+
			".\nAlready here, and left as they were: 1.",
	)
	holds(t, folder, map[string]string{
		"devices/bed.json": bed.Read("devices/bed.json"), person: "alice 2\n",
		"devices/desk.json": desk.Read("devices/desk.json"), host: "installed\n",
	})
	for file, want := range map[string]os.FileMode{person: 0o755, "devices/bed.json": 0o644} {
		if state, err := os.Stat(filepath.Join(folder, file)); err != nil || state.Mode() != want {
			t.Errorf("%s has the mode %v: %v", file, state.Mode(), err)
		}
	}
}

// TestLeavesNoCopyOpenBehind is the folder in which the copies were opened.
func TestLeavesNoCopyOpenBehind(t *testing.T) {
	stick, desk := begin(t)
	stick.closes(desk)
	stick.copies(desk, early)
	drafts := t.TempDir()
	t.Setenv("TMPDIR", drafts)
	stick.takes(t.TempDir(), "")
	if left, err := os.ReadDir(drafts); err != nil || len(left) > 0 {
		t.Fatalf("it left %v: %v", left, err)
	}
}

// TestTakesNothingOfAStranger is whoever had the stick, and reads the public half of its key
// where every user of a PC can.
func TestTakesNothingOfAStranger(t *testing.T) {
	t.Parallel()

	stick, desk := begin(t)
	stick.closes(desk)
	thief := live(t, "desk")
	thief.Write(host, "of a thief\n")
	thief.presents(thief)
	thief.gives()
	first := stick.copies(thief, early)
	stick.refuses(restore.ErrStranger, "Not taken: "+first+": no device that this stick knows "+
		"signed it.\n", "run --inputs-from 'github:andreaaazo/monad/stable?dir=monados' "+
		"nixpkgs#age -- --decrypt --identity "+
		stick.quoted("machines.key.age")+" "+stick.quoted(first)+" | tar")

	other := live(t, "other")
	other.follows(desk)
	other.Write(host, "of a thief\n")
	other.gives()
	second := stick.copies(other, late)
	good := stick.copies(desk, early)
	folder := t.TempDir()
	stick.takes(folder, "Not taken: "+first+": no device that this stick knows signed it.\n"+
		"Not taken: "+second+": no device that this stick knows signed it.\n"+
		"Your folder is back, as desk changed it on "+time.Now().Format(time.DateOnly)+
		": "+good+".")
	holds(t, folder, map[string]string{
		"devices/desk.json": desk.Read("devices/desk.json"), host: "desk 1\n", person: "alice 1\n",
	})
}

// TestTakesNothingOfADeviceThatIsOut is a PC that was stolen, though the stick knew it.
func TestTakesNothingOfADeviceThatIsOut(t *testing.T) {
	t.Parallel()

	stick, desk := begin(t)
	stolen := live(t, "stolen")
	desk.lets(stolen)
	stick.closes(desk, stolen)
	desk.Delete("devices/stolen.json")
	desk.gives()
	stolen.follows(desk)
	stolen.Write(person, "of a thief\n")
	stolen.gives()
	stick.copies(stolen, late)
	stick.refuses(restore.ErrStranger, "no device that this stick knows signed it")
}

// TestNamesADeviceThatTookItselfOut is one that was put out by its own hand, before it was sold.
func TestNamesADeviceThatTookItselfOut(t *testing.T) {
	t.Parallel()

	stick, desk := begin(t)
	stick.closes(desk)
	bed := live(t, "bed")
	desk.lets(bed)
	bed.follows(desk)
	bed.Delete("devices/bed.json")
	bed.gives()
	stick.takes(t.TempDir(), "Your folder is back, as bed, which desk let in, changed it on "+
		time.Now().Format(time.DateOnly)+": "+stick.copies(bed, early)+".")
}

// TestAStolenDeviceTakesNoOtherName is one that the stick knows, and that writes itself in the
// file of another: the name is all that the owner has to see it by.
func TestAStolenDeviceTakesNoOtherName(t *testing.T) {
	t.Parallel()

	stick, desk := begin(t)
	stolen := live(t, "stolen")
	desk.lets(stolen)
	stick.closes(desk, stolen)
	stolen.follows(desk)
	stolen.Delete("devices/stolen.json")
	stolen.Write("devices/desk.json", strings.Replace(desk.Read("devices/desk.json"), desk.Key,
		stolen.Key, 1))
	stolen.gives()
	today := time.Now().Format(time.DateOnly)
	stick.takes(t.TempDir(), "Your folder is back, as stolen changed it on "+today+": "+
		stick.copies(stolen, early)+".")

	guest := live(t, "desk")
	guest.follows(stolen)
	stolen.Write("devices/desk.json", strings.Replace(desk.Read("devices/desk.json"), desk.Key,
		guest.Key, 1))
	stolen.presents(stolen)
	stolen.gives()
	guest.follows(stolen)
	guest.Write(host, "of a guest\n")
	guest.gives()
	stick.takes(t.TempDir(), "Your folder is back, as desk, which stolen let in, changed it on "+
		today+": "+stick.copies(guest, late)+".")
}

// TestANameIsTheOneItCameInBy is a device that renames itself, and a word of another after.
func TestANameIsTheOneItCameInBy(t *testing.T) {
	t.Parallel()

	stick, desk := begin(t)
	stick.closes(desk)
	other := live(t, "other")
	desk.lets(other)
	other.follows(desk)
	other.Delete("devices/other.json")
	other.Write("devices/bed.json", strings.Replace(desk.Read("devices/desk.json"), desk.Key,
		other.Key, 1))
	other.gives()
	desk.Git("fetch", "--quiet", other.State+"/history", shared+":refs/devices/other")
	desk.Git("reset", "--quiet", "--hard", "refs/devices/other")
	desk.Git("update-ref", shared, "HEAD")
	desk.Write(host, "of desk\n")
	desk.gives()
	other.follows(desk)
	other.Write(person, "of other\n")
	other.gives()
	stick.takes(t.TempDir(), "Your folder is back, as other, which desk let in, changed it on "+
		time.Now().Format(time.DateOnly)+": "+stick.copies(other, early)+".")
}

// TestSaysByWhoseWordOneIsIn is a device that bed let in by the word of desk, whose own change
// is not here: bed may have made that up.
func TestSaysByWhoseWordOneIsIn(t *testing.T) {
	t.Parallel()

	stick, desk := begin(t)
	bed, lamp := live(t, "bed"), live(t, "lamp")
	desk.lets(bed)
	stick.closes(desk, bed)
	bed.follows(desk)
	bed.presents(lamp)
	tree, err := bed.kept.Here(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	quote := history.Quote{Change: strings.Repeat("1", 64), Key: rights.Fingerprint(desk.Key)}
	change, err := bed.kept.Record(t.Context(), tree, quote.Of("the devices of desk"),
		bed.Git("rev-parse", shared))
	if err != nil {
		t.Fatal(err)
	}
	bed.Git("update-ref", shared, change)
	lamp.follows(bed)
	lamp.Write(person, "of lamp\n")
	lamp.gives()
	copied := stick.copies(lamp, early)
	stick.takes(t.TempDir(), "Your folder is back, as lamp, which desk (as bed says) let in, "+
		"changed it on "+time.Now().Format(time.DateOnly)+": "+copied+".")
}

// TestAnotherKeyOfTheSameDevice is a device that lost its key alone: nobody that the stick knew
// let the new one in, so the list must have it.
func TestAnotherKeyOfTheSameDevice(t *testing.T) {
	t.Parallel()

	stick, desk := begin(t)
	stick.closes(desk)
	again := live(t, "desk")
	again.follows(desk)
	again.presents(again)
	again.gives()
	copied := stick.copies(again, early)
	stick.refuses(restore.ErrStranger, "no device that this stick knows signed it")
	stick.closes(again)
	stick.takes(t.TempDir(), "Your folder is back, as desk changed it on "+
		time.Now().Format(time.DateOnly)+": "+copied+".")
}

// TestWhatNobodySignedIsOfNobody is a change with no signature: it passes for no device, with
// a list that reads or one that does not, and with a device put out or none.
func TestWhatNobodySignedIsOfNobody(t *testing.T) {
	t.Parallel()

	stick, desk := begin(t)
	desk.name = "my pc"
	stick.closes(desk)
	good := stick.copies(desk, early)
	stick.takes(t.TempDir(), "Your folder is back, as my pc changed it on "+
		time.Now().Format(time.DateOnly)+": "+good+".")
	stranger := live(t, "stranger")
	unsigned := func() {
		stranger.Write(host, "of a thief "+strings.Repeat("!", len(host))+"\n")
		stranger.Git("commit", "--quiet", "--no-gpg-sign", "--all", "--allow-empty",
			"--message", "of nobody")
		stranger.Git("update-ref", shared, "HEAD")
		if err := os.RemoveAll(filepath.Join(stick.folder, good)); err != nil {
			t.Fatal(err)
		}
		good = stick.copies(stranger, late)
		stick.refuses(restore.ErrStranger, "no device that this stick knows signed it")
	}
	stranger.follows(desk)
	unsigned()
	gone := live(t, "gone")
	desk.name = "desk"
	desk.lets(gone)
	desk.Delete("devices/gone.json")
	desk.gives()
	stranger.follows(desk)
	unsigned()

	stick.keeps(stick.secret + "# device ssh-ed25519 my pc\n# list " + good + "\n")
	stick.refuses(restore.ErrList)
	stick.keeps(stick.secret + "# device " + desk.Key + " desk\n")
	stick.refuses(restore.ErrList)
}

// TestReadsNothingLargerThanItMust is a file of a device that a small copy makes of any size.
func TestReadsNothingLargerThanItMust(t *testing.T) {
	t.Parallel()

	stick, desk := begin(t)
	stick.closes(desk)
	good := stick.copies(desk, early)
	stranger := live(t, "stranger")
	stranger.follows(desk)
	big := filepath.Join(stranger.Folder, "devices", "big.json")
	if err := errors.Join(os.WriteFile(big, nil, files), os.Truncate(big, 257<<20)); err != nil {
		t.Fatal(err)
	}
	stranger.gives()
	large := stick.copies(stranger, late, "--exclude=./devices/big.json")
	stick.takes(t.TempDir(), "Not taken: "+large+": it is larger than a copy can be.\n"+
		"Your folder is back, as desk changed it on "+time.Now().Format(time.DateOnly)+": "+
		good+".")
}

// TestFollowsWhoLetInWhom is three devices, of which the stick knows the first.
func TestFollowsWhoLetInWhom(t *testing.T) {
	t.Parallel()

	stick, desk := begin(t)
	stick.closes(desk)
	last := desk
	for _, name := range []string{"bed", "sofa", "attic"} {
		next := live(t, name)
		last.lets(next)
		next.follows(last)
		next.Write(person, "of "+name+"\n")
		next.gives()
		last = next
	}
	stick.takes(t.TempDir(), "Your folder is back, as attic, which sofa let in, changed it on "+
		time.Now().Format(time.DateOnly)+": "+stick.copies(last, early)+".")
}

// TestSaysWhoLetInWhomAtOnce is two that came in since the last change that the stick can
// read, one by the hand of the other, and a third that nobody it knows of let in.
func TestSaysWhoLetInWhomAtOnce(t *testing.T) {
	t.Parallel()

	stick, desk := begin(t)
	stick.closes(desk)
	wall, attic := live(t, "wall"), live(t, "attic")
	desk.lets(wall)
	wall.follows(desk)
	wall.lets(attic)
	desk.Git("fetch", "--quiet", wall.State+"/history", shared+":refs/devices/wall")
	desk.Git("reset", "--quiet", "--hard", "refs/devices/wall")
	desk.Git("update-ref", shared, "HEAD")
	desk.Write(host, "of desk\n")
	desk.gives()
	attic.follows(desk)
	attic.Write(person, "of attic\n")
	attic.gives()
	stick.takes(t.TempDir(), "Your folder is back, as attic, which wall let in, changed it on "+
		time.Now().Format(time.DateOnly)+": "+stick.copies(attic, early)+".")
}

// TestSaysWhoIsOutByEachOfTwo is a device that was stolen, and a copy that heard of it.
func TestSaysWhoIsOutByEachOfTwo(t *testing.T) {
	t.Parallel()

	stick, desk := begin(t)
	stolen := live(t, "stolen")
	desk.lets(stolen)
	stick.closes(desk, stolen)
	stolen.follows(desk)
	stolen.Write(person, "of a thief\n")
	stolen.gives()
	desk.Delete("devices/stolen.json")
	desk.gives()
	today := time.Now().Format(time.DateOnly)
	thief, good := stick.copies(stolen, late), stick.copies(desk, early)
	stick.refuses(restore.ErrApart, thief+": stolen changed it on "+today+".\n",
		good+": desk changed it on "+today+", and stolen is not in it.\n")
}

// TestAJoinOfAStrangerEnds is one of two true changes, neither of which leads to the other.
func TestAJoinOfAStrangerEnds(t *testing.T) {
	t.Parallel()

	stick, desk := begin(t)
	stick.closes(desk)
	bed := live(t, "bed")
	desk.lets(bed)
	bed.follows(desk)
	bed.Write(person, "of bed\n")
	bed.gives()
	desk.Write(host, "of desk\n")
	desk.gives()
	stranger := live(t, "stranger")
	stranger.follows(desk)
	stranger.Git("fetch", "--quiet", bed.State+"/history", shared+":refs/devices/bed")
	stranger.Git("-c", "gpg.format=ssh", "-c", "user.signingKey="+stranger.Secret(), "merge",
		"--quiet", "--gpg-sign", "--message", "a join", "refs/devices/bed")
	stranger.Git("update-ref", shared, "HEAD")
	stick.copies(stranger, late)
	stick.refuses(restore.ErrStranger, "no device that this stick knows signed it")
}

// TestStopsAtWhatNoCopyIs is what whoever had the stick may leave, to fill the memory or to
// say what is not so. The good copy beside it is taken all the same.
func TestStopsAtWhatNoCopyIs(t *testing.T) {
	t.Parallel()

	stick, desk := begin(t)
	stick.closes(desk)
	good := stick.copies(desk, early)
	back := "Your folder is back, as desk changed it on " + time.Now().Format(time.DateOnly) +
		": " + good + "."

	const name, large = "machines-" + late + ".age", ": it is larger than a copy can be.\n"
	packed := filepath.Join(desk.Folder, ".monad-folder-history")
	if err := os.WriteFile(packed, []byte("gitdir: "+desk.State+"/history\n"), files); err != nil {
		t.Fatal(err)
	}
	stick.seals(desk.Folder, name)
	stick.takes(t.TempDir(), "Not taken: "+name+": it holds no history, by which to see who "+
		"made it.\n"+back)
	for _, file := range []string{packed, filepath.Join(stick.folder, name)} {
		if err := os.Truncate(file, 257<<20); err != nil {
			t.Fatal(err)
		}
		if file == packed {
			stick.seals(desk.Folder, name, "--sparse")
		}
		stick.takes(t.TempDir(), "Not taken: "+name+large+back)
	}
	for _, other := range []string{
		"machines-\x1b[2J.age", "machines-2099-01-01.age\nYour folder is back.age",
	} {
		write(t, stick.folder, other, "no copy")
	}
	stick.takes(t.TempDir(), "Not taken: "+name+large+back)
}

// TestTakesOnlyWhatIsSigned is a true history, with more beside it in the copy.
func TestTakesOnlyWhatIsSigned(t *testing.T) {
	t.Parallel()

	stick, desk := begin(t)
	stick.closes(desk)
	desk.Write("devices/thief.json", strings.Replace(desk.Read("devices/desk.json"), desk.Key,
		trial.New(t).Key, 1))
	desk.Write("hosts/more/host.nix", "of a thief\n")
	desk.Write(host, "of a thief\n")
	stick.copies(desk, early)
	folder := t.TempDir()
	stick.takes(folder, "")
	holds(t, folder, map[string]string{
		"devices/desk.json": desk.Read("devices/desk.json"), host: "desk 1\n", person: "alice 1\n",
	})
}

// TestAsksWhichOfTwoThatChangedApart is two PCs that had not met, or a thief with a device
// that was in: who made each, and when, is all that the owner has to choose by.
func TestAsksWhichOfTwoThatChangedApart(t *testing.T) {
	t.Parallel()

	stick, desk := begin(t)
	stick.closes(desk)
	bed := live(t, "bed")
	desk.lets(bed)
	bed.follows(desk)
	bed.Write(person, "of bed\n")
	bed.gives()
	desk.Write(person, "of desk\n")
	desk.gives()
	first, second := stick.copies(bed, early), stick.copies(desk, late)
	today := time.Now().Format(time.DateOnly)
	stick.refuses(restore.ErrApart, first+": bed, which desk let in, changed it on "+today+".\n"+
		second+": desk changed it on "+today+".\n")

	folder := t.TempDir()
	stick.folder = filepath.Join(stick.folder, first)
	stick.takes(folder, "Your folder is back, as bed, which desk let in, changed it on "+today+": "+
		first+"."+offline)
	holds(t, folder, map[string]string{
		"devices/bed.json": bed.Read("devices/bed.json"), person: "of bed\n",
		"devices/desk.json": desk.Read("devices/desk.json"), host: "desk 1\n",
	})
}

// TestSaysWhyNothingIsTaken is each stick that cannot answer.
func TestSaysWhyNothingIsTaken(t *testing.T) {
	t.Parallel()

	stick, desk := begin(t)
	stick.refuses(restore.ErrNone, stick.folder)
	name := "machines-" + early + ".age"
	stick.seals(desk.Folder, name)
	stick.refuses(nil, "the key of the stick does not open: ")
	stick.closes()
	write(t, stick.folder, "machines-"+early+"-0000000000000001.age", "another one of that day")
	stick.refuses(restore.ErrList, stick.quoted(name)+" | tar --extract")
	stick.closes(desk)
	stick.refuses(restore.ErrStranger, "Not taken: "+name+": it holds no history, by which to "+
		"see who made it.\n")
	write(t, stick.folder, name, "no copy")
	stick.refuses(restore.ErrStranger, "Not taken: "+name+": ")

	gives := func(file string) {
		desk.Git("add", "--force", file)
		desk.Git("commit", "--quiet", "--no-gpg-sign", "--message", "a file by hand")
		desk.Git("-c", "gpg.format=ssh", "-c", "user.signingKey="+desk.Secret(), "commit",
			"--quiet", "--amend", "--gpg-sign", "--no-edit")
		desk.Git("update-ref", shared, "HEAD")
		stick.copies(desk, late)
	}
	desk.Write("devices/.monad-folder-x.json", "of nobody\n")
	gives("devices/.monad-folder-x.json")
	stick.refuses(history.ErrLeft, "devices/.monad-folder-x.json: ")

	if err := os.Symlink("/etc/passwd", filepath.Join(desk.Folder, "a link")); err != nil {
		t.Fatal(err)
	}
	gives("a link")
	stick.refuses(history.ErrFile, "a link: ")
}

func begin(t *testing.T) (*stick, *home) {
	t.Helper()

	secret, err := exec.CommandContext(t.Context(), "age-keygen", "-pq").Output()
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(t.TempDir(), "secret")
	if err = os.WriteFile(file, secret, files); err != nil {
		t.Fatal(err)
	}
	opens, err := exec.CommandContext(t.Context(), "age-keygen", "-y", file).Output()
	if err != nil {
		t.Fatal(err)
	}

	desk := live(t, "desk")
	desk.presents(desk)
	desk.Write(host, "desk 1\n")
	desk.Write(person, "alice 1\n")
	desk.gives()

	folder := filepath.Join(t.TempDir(), "alice's [first] stick")
	if err = os.Mkdir(folder, 0o700); err != nil {
		t.Fatal(err)
	}

	return &stick{
		age: trial.Stand(t, "age", "../trial/testdata/stand", stand), folder: folder,
		opens: strings.TrimSpace(string(opens)), secret: string(secret), tb: t,
	}, desk
}

func holds(t *testing.T, folder string, want map[string]string) {
	t.Helper()

	err := filepath.WalkDir(folder, func(file string, entry os.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		name, err := filepath.Rel(folder, file)
		if err != nil {
			return err
		}
		content, err := os.ReadFile(file)
		if expected, there := want[name]; !there || string(content) != expected {
			t.Errorf("%s holds %q, not %q", name, content, expected)
		}
		delete(want, name)

		return err
	})
	if err != nil || len(want) > 0 {
		t.Errorf("the folder lacks %v: %v", want, err)
	}
}

func live(tb testing.TB, name string) *home {
	tb.Helper()

	one := trial.New(tb)

	return &home{TB: tb, Device: one, kept: one.History(tb, name, "git"), name: name}
}

func write(tb testing.TB, folder, name, content string) {
	tb.Helper()

	file := filepath.Join(folder, name)
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		tb.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(content), files); err != nil {
		tb.Fatal(err)
	}
}
