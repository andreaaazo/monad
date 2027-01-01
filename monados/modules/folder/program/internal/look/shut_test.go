// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,maintidx // As in look_test.go.
package look_test

import (
	"errors"
	"io/fs"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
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
	if _, err := os.Lstat(filepath.Join(bed.State, "shut.json")); err == nil {
		t.Error("it keeps a list of nobody")
	}
}

// TestTheOldKeyGetsNothing is a stolen device whose name was given to a new one, while its file was
// written here too: the old key gets nothing while a commit by hand waits, and then until the owner
// chooses between the two files.
func TestTheOldKeyGetsNothing(t *testing.T) {
	t.Parallel()

	const (
		gave = "desk gave sofa another key, so this machine gives nothing more to the one with " +
			"the key of before. That leaves the folder here once that change comes in. "
		mine = "If you did not install sofa again, put out the one that is not yours: type sudo " +
			"monad-folder put-out, and its name."
	)

	homes := house(t, "desk", "bed", "sofa")
	desk, bed, sofa := homes[0], homes[1], homes[2]
	old := bed.rewritten(sofa)
	bed.Write(device.Place("sofa"), old)
	bed.waits()
	desk.renews(sofa)
	for _, then := range []string{
		"", "Until then what it writes may still come in: type no nh os switch before. ",
	} {
		if said := says(bed.hears(desk)); !slices.Contains(said, gave+then+mine) {
			t.Errorf("it says %q", said)
		}
		bed.shuts("sofa")
		bed.goes()
		if bed.Read(device.Place("sofa")) != old {
			t.Fatal("the new key came in: the test tries nothing")
		}
	}
}

// TestAStolenMachineKeepsNothingByItsOwnFile is one that wrote its file anew, which this machine
// took and the one that gives its name away did not hear: the same, and then the new key comes in.
func TestAStolenMachineKeepsNothingByItsOwnFile(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed", "sofa")
	desk, bed, sofa := homes[0], homes[1], homes[2]
	old := bed.rewritten(sofa)
	sofa.Write(device.Place("sofa"), old)
	sofa.tells(bed, sofa.signs(shared))
	bed.looks()
	bed.waits()
	desk.renews(sofa)
	bed.hears(desk)
	bed.shuts("sofa")
	bed.goes()
	bed.shuts()
	if bed.Read(device.Place("sofa")) == old {
		t.Error("the old key is in")
	}
}

// TestTheOldKeyIsNamedBesideOtherNews is the same with more in each change: a device that the other
// lets in, which comes, and one that is in here alone, which stays.
func TestTheOldKeyIsNamedBesideOtherNews(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed", "sofa")
	desk, bed, sofa := homes[0], homes[1], homes[2]
	bed.Write(device.Place("sofa"), bed.rewritten(sofa))
	bed.lets(enter(t, trial.New(t), "radio"))
	bed.keeps()
	desk.lets(enter(t, trial.New(t), "lamp"))
	desk.renews(sofa)
	bed.hears(desk)
	for range 2 {
		if !bed.is(device.Place("lamp")) || !bed.is(device.Place("radio")) {
			t.Error("a device that is in did not come, or went")
		}
		bed.shuts("sofa")
		bed.looks()
	}
}

// TestTheOldKeyGetsNothingUnderAnotherQuestion is the same file while the owner is asked of another
// one first, until they put that device out here.
func TestTheOldKeyGetsNothingUnderAnotherQuestion(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed", "alto", "sofa")
	desk, bed, alto, sofa := homes[0], homes[1], homes[2], homes[3]
	bed.Write(device.Place("sofa"), bed.rewritten(sofa))
	bed.edits(person, "k1 = 1", "k1 = 2")
	bed.means("sofa is mine")
	bed.keeps()
	alto.edits(person, "k1 = 1", "k1 = 3")
	alto.keeps()
	desk.renews(sofa)
	bed.hears(alto, desk)
	if asked := bed.asked(); asked == nil || !slices.Equal(asked.Notice.Files, []string{person}) {
		t.Fatalf("it asks %+v: the test tries nothing", asked)
	}
	bed.looks()
	bed.shuts("sofa")
	bed.Delete(device.Place("sofa"))
	bed.means("it is stolen")
	bed.goes()
	bed.shuts()
}

// TestWarnsOfASwitchWhileNoCommitWaits is who is out elsewhere and still in here: what it writes
// comes in when no commit by hand waits, however its put-out was heard, and a switch would build
// it. The next change of the one that said so is refused, so that nothing of it is heard again.
func TestWarnsOfASwitchWhileNoCommitWaits(t *testing.T) {
	t.Parallel()

	for _, waits := range []bool{true, false} {
		homes := house(t, "desk", "bed", "sofa")
		desk, bed, sofa := homes[0], homes[1], homes[2]
		if !waits {
			bed.waits()
		}
		desk.puts(sofa)
		bed.stand.ill = waits
		bed.hears(desk)
		if waits {
			bed.waits()
		} else {
			bed.Git("reset", "--quiet", "--hard", shared)
		}
		desk.tells(bed, desk.Git("-c", "commit.gpgsign=false", "commit-tree", "-p", shared,
			"-m", "nobody signed it", shared+"^{tree}"))
		bed.stand.ill = false
		bed.looks()
		said := says(bed.looks())
		bed.shuts("sofa")
		if slices.ContainsFunc(said, func(text string) bool {
			return strings.Contains(text, "type no nh os switch before")
		}) == waits {
			t.Errorf("a commit waits, %v: it says %q", waits, said)
		}
	}
}

// TestWhoIsOutGetsNothingWhileNothingIsJudged is a put-out and another key with no commit that
// waits, which cannot come yet; a commit by hand that waits from then on changes nothing of it.
func TestWhoIsOutGetsNothingWhileNothingIsJudged(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed", "lamp", "sofa")
	desk, bed, lamp, sofa := homes[0], homes[1], homes[2], homes[3]
	desk.puts(lamp)
	desk.renews(sofa)
	bed.stand.ill = true
	bed.hears(desk)
	bed.shuts("lamp", "sofa")
	bed.waits()
	bed.looks()
	bed.shuts("lamp", "sofa")
	bed.stand.ill = false
	bed.goes()
	bed.shuts()
}

// TestANewMachineSaysThatItCannotJudge is the first meeting with no network: nobody is known yet,
// so nobody is out, and the line says why nothing comes.
func TestANewMachineSaysThatItCannotJudge(t *testing.T) {
	t.Parallel()

	desk := house(t, "desk", "lamp")[0]
	bed := enter(t, trial.New(t), "bed")
	desk.Write("hosts/bed/host.nix", "bed\n")
	desk.lets(bed)
	desk.keeps()
	bed.madeFrom(desk)
	bed.stand.ill = true
	said := bed.hears(desk)
	if len(said) != 1 || said[0].Kind != notice.Unjudged {
		t.Errorf("it says %+v", said)
	}
	bed.stand.ill = false
	bed.looks()
	if !bed.is(device.Place("lamp")) {
		t.Error("the folder did not come once it could be judged")
	}
}

// TestANameThatGotNothingBeforeShutsNobody is the name of a server, or of a device that this
// monadOS does not read, which another one gave to a device: who had it got nothing that opens, so
// nobody is on the list, and it reads.
func TestANameThatGotNothingBeforeShutsNobody(t *testing.T) {
	t.Parallel()

	const vader = "devices/vader.json"

	homes := house(t, "desk", "bed")
	server, err := (&device.Device{Address: "192.0.2.3", Identity: homes[0].Key}).Content()
	if err != nil {
		t.Fatal(err)
	}
	for name, file := range map[string]string{
		"a server": string(server), "a newer one": `{ "version": 2 }` + "\n",
	} {
		homes = house(t, "desk", "bed")
		desk, bed := homes[0], homes[1]
		bed.Write(vader, file)
		bed.means(name)
		bed.keeps()
		desk.Write(vader, presents(t, trial.New(t).Key))
		desk.means("a device")
		desk.keeps()
		for _, waits := range []bool{false, true} {
			if waits {
				bed.waits()
			}
			bed.stand.ill = !waits
			bed.hears(desk)
			bed.looks()
			bed.shuts()
		}
	}
}

// TestTheOldKeyGetsNothingBesideAnEdit is the same file written here, and in no commit.
func TestTheOldKeyGetsNothingBesideAnEdit(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed", "sofa")
	desk, bed, sofa := homes[0], homes[1], homes[2]
	bed.Write(device.Place("sofa"), bed.rewritten(sofa))
	desk.renews(sofa)
	for range 2 {
		bed.hears(desk)
	}
	bed.shuts("sofa")
}

// TestAChoiceEndsWhatTheOldKeyLost is the same file with no commit that waits, and then each answer
// of the owner: the one that stays gets the folder.
func TestAChoiceEndsWhatTheOldKeyLost(t *testing.T) {
	t.Parallel()

	for _, stays := range []int{1, 2} {
		homes := house(t, "desk", "bed", "sofa")
		desk, bed, sofa := homes[0], homes[1], homes[2]
		old := bed.rewritten(sofa)
		bed.Write(device.Place("sofa"), old)
		bed.means("sofa is mine")
		bed.keeps()
		desk.renews(sofa)
		bed.hears(desk)
		bed.shuts("sofa")
		bed.answers(bed.asked(), stays)
		bed.looks()
		bed.shuts()
		if (bed.Read(device.Place("sofa")) == old) != (stays == 1) {
			t.Errorf("after the answer %d the folder has %s", stays, bed.Read(device.Place("sofa")))
		}
	}
}

// TestAFaultOfGitIsNotRemembered is a look over a put-out in which one call of Git fails, among
// the last ones, where it works out who is out: the next look works that out again.
func TestAFaultOfGitIsNotRemembered(t *testing.T) {
	t.Parallel()

	const last, step = 30, 3

	homes := house(t, "desk", "bed", "sofa")
	desk, bed, sofa := homes[0], homes[1], homes[2]
	bed.waits()
	desk.puts(sofa)
	desk.tells(bed, shared)
	looksWith := bed.faulty(t, "git", "-eq", "exit 128")
	calls := looksWith(0)
	for fault := calls - last; fault <= calls; fault += step {
		looksWith(fault)
		bed.looks()
		bed.shuts("sofa")
	}
}

// TestACheckThatIsStoppedIsNotRemembered is a look over a put-out with more in it than one look
// reads, in which the program that checks who signed is killed, from one call of it on: that looks
// like a signature that is not good, and the next look works it out.
func TestACheckThatIsStoppedIsNotRemembered(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed", "sofa")
	desk, bed, sofa := homes[0], homes[1], homes[2]
	bed.waits()
	desk.Write("notes", "one\n")
	desk.keeps()
	desk.puts(sofa)
	desk.tells(bed, shared)
	bed.one.Limits.Read = 1
	looksWith := bed.faulty(t, "ssh-keygen", "-ge", "kill -9 $$")
	calls := looksWith(0)
	if calls == 0 {
		t.Fatal("nothing checks who signed: the test tries nothing")
	}
	for fault := range calls {
		looksWith(fault + 1)
		bed.looks()
		bed.shuts("sofa")
	}
}

// TestAWordIsReadAgainOverANewKey is a device that another put out, and that the owner of this
// machine installed again: the look that gives its new key away ends by a fault, and then another
// commit waits. As long as it is in the folder that key gets nothing either, by the same word.
func TestAWordIsReadAgainOverANewKey(t *testing.T) {
	t.Parallel()

	const step = 6

	homes := house(t, "desk", "bed", "sofa")
	desk, bed, sofa := homes[0], homes[1], homes[2]
	bed.waits()
	desk.puts(sofa)
	bed.hears(desk)
	bed.Write(device.Place("sofa"), presents(t, trial.New(t).Key))
	bed.means("sofa is installed again")
	bed.switches()
	bed.looks()
	old := bed.Git("rev-parse", shared)
	looksWith := bed.faulty(t, "git", "-eq", "exit 128")
	given, calls := 0, looksWith(0)
	for fault := step; fault <= calls; fault += step {
		looksWith(fault)
		isGiven := bed.Git("rev-parse", shared) != old
		bed.Write("hosts/bed/host.nix", "mine, later\n")
		bed.means("mine, later")
		bed.looks()
		bed.looks()
		if bed.Git("ls-tree", shared, device.Place("sofa")) == "" {
			bed.shuts()

			continue
		}
		bed.shuts("sofa")
		if isGiven {
			given++
		}
	}
	if given == 0 {
		t.Error("no fault came between the new key and the word: the test tries nothing")
	}
}

// TestALookWithNothingNewLeavesNothing is a word that waits, a minute later: whether it lets
// somebody in or puts somebody out, the history holds no more than before.
func TestALookWithNothingNewLeavesNothing(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed", "sofa")
	desk, bed, sofa := homes[0], homes[1], homes[2]
	bed.waits()
	desk.lets(enter(t, trial.New(t), "lamp"))
	desk.keeps()
	for _, out := range [][]string{nil, {"sofa"}} {
		bed.hears(desk)
		before := bed.Git("count-objects")
		time.Sleep(1100 * time.Millisecond) // A change made in the same second has the same name.
		bed.looks()
		if after := bed.Git("count-objects"); after != before {
			t.Errorf("with %v out the history had %s, and has %s", out, before, after)
		}
		bed.shuts(out...)
		if out == nil {
			desk.puts(sofa)
		}
	}
}

// TestAWordThatDoesNotReadChangesNothing is a change whose devices hold what is no file: a line
// names it, and who was out still is.
func TestAWordThatDoesNotReadChangesNothing(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed", "sofa")
	desk, bed, sofa := homes[0], homes[1], homes[2]
	bed.waits()
	desk.puts(sofa)
	bed.hears(desk)
	devices := desk.Git("rev-parse", shared+":devices")
	link := desk.mktree(desk.Git("ls-tree", devices) + "\n160000 commit " +
		desk.Git("rev-parse", shared) + "\tlamp.json")
	whole := strings.Replace(desk.Git("ls-tree", shared), devices, link, 1)
	desk.tells(bed, desk.recorded(desk.mktree(whole), shared))
	said := bed.looks()
	if !slices.ContainsFunc(said, func(one notice.Notice) bool {
		return one.Kind == notice.Broken
	}) {
		t.Errorf("it says %+v", said)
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

	const unread = "This machine could not read who was put out elsewhere, so until now it gave " +
		"the folder to nobody. It works that out again once a look hears the others: if this " +
		"line stays, another one says what stops the look."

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
	for _, torn := range []string{
		"", "null", `{"sofa":{"by":{},"key":"k"}}`, `{"heard":{}}`, `{"outs":{}}`,
		`{"heard":{},"outs":{"sofa":null}}`, `{"heard":{},"outs":{"sofa":{"by":["desk"]}}}`,
	} {
		err := os.WriteFile(filepath.Join(bed.State, "shut.json"), []byte(torn), 0o600)
		if err != nil {
			t.Fatal(err)
		}
		said := says(bed.looks())
		if _, err = place.Shuts(bed.State); err == nil || !slices.Contains(said, unread) {
			t.Errorf("%q passes for nobody, or it says %q", torn, said)
		}
	}
	bed.Git("switch", "--quiet", "-")
	bed.looks()
	if said := says(bed.looks()); slices.Contains(said, unread) {
		t.Errorf("once the list is written again it says %q", said)
	}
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

// faulty gives this home a Git of which one call, or each from one on, goes wrong, or of the
// program that it signs with. With it a look starts from the home as it is now, with a fault in the
// call of that number, or in none, and it says how many calls there were.
func (home *home) faulty(t *testing.T, name, when, fault string) func(call int) int {
	t.Helper()

	git, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	program, box := git, t.TempDir()
	if name != "git" {
		program = name
	}
	count, fails := filepath.Join(box, "count"), filepath.Join(box, "fails")
	stand := trial.Stand(t, name, "../trial/testdata/stand", `
if [ -e '`+fails+`' ]; then
	echo >>'`+count+`'
	! [ "$(wc -l <'`+count+`')" `+when+` "$(cat '`+fails+`')" ] || `+fault+`
fi
exec '`+program+`' "$@"
`)
	if name != "git" {
		stand = trial.Stand(t, "git", "../trial/testdata/stand", `
for word; do
	shift
	case $word in gpg.ssh.program=*) word='gpg.ssh.program=`+stand+`' ;; esac
	set -- "$@" "$word"
done
exec '`+git+`' "$@"
`)
	}
	home.one.History = home.History(t, home.name, stand)
	again := home.saved(t)

	return func(call int) int {
		again()
		if call == 0 {
			call = math.MaxInt32
		}
		trial.Fill(t, box, map[string]string{"count": "", "fails": strconv.Itoa(call)})
		if lookErr := home.one.Once(t.Context()); lookErr != nil {
			t.Logf("with a fault in the call %d the look ends: %v", call, lookErr)
		}
		made, readErr := fs.ReadFile(os.DirFS(box), "count")
		if err = errors.Join(readErr, os.Remove(fails)); err != nil {
			t.Fatal(err)
		}

		return len(made)
	}
}

// renews gives the name of another home to a new device, with a key of its own.
func (home *home) renews(other *home) {
	home.tb.Helper()

	home.Write(device.Place(other.name), presents(home.tb, trial.New(home.tb).Key))
	home.means(other.name + " is installed again")
	home.keeps()
}

// rewritten is the file of another home, said otherwise.
func (home *home) rewritten(other *home) string {
	return strings.Replace(home.Read(device.Place(other.name)), "{", "{ ", 1)
}

// shuts checks who gets nothing from this home.
func (home *home) shuts(names ...string) {
	home.tb.Helper()

	shut, err := place.Shuts(home.State)
	if err != nil {
		home.tb.Fatal(err)
	}
	if len(shut.Outs) != len(names) {
		home.tb.Errorf("%s gives nothing to %v, not to %v", home.name, shut.Outs, names)
	}
	for _, name := range names {
		file := device.Place(name)
		one, readErr := device.Read(file, []byte(home.Git("show", shared+":"+file)))
		if readErr != nil || !shut.Has(name, one.Key()) {
			home.tb.Fatalf("%s: of %s it keeps %+v: %v", home.name, name, shut.Outs[name], readErr)
		}
		if by := shut.Outs[name].By; len(slices.Compact(slices.Clone(by))) != len(by) {
			home.tb.Errorf("%s: of %s it says twice who put it out: %v", home.name, name, by)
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
