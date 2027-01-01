// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:cyclop,gocognit,goconst,maintidx // The names are the specification.
package look_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/history"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/notice"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/question"
)

const (
	elsewhere = "people/alice/notes.nix"

	moved = "It changed meanwhile, and nothing was done. If there is still something to choose, " +
		"type this again."
	unfit = "That version cannot come yet, and nothing changed. The line of the folder says why."
)

// answers is the owner who chooses in the terminal.
func (home *home) answers(asked *question.Question, stays int) {
	home.tb.Helper()

	if err := asked.Answer(home.State, stays); err != nil {
		home.tb.Fatal(err)
	}
}

// asked is the question that waits for the owner, or nothing.
func (home *home) asked() *question.Question {
	home.tb.Helper()

	asked, err := question.Open(home.State)
	if err != nil {
		home.tb.Fatal(err)
	}

	return asked
}

// came is what the terminal says of an answer, or nothing while it waits.
func (home *home) came(asked *question.Question) string {
	home.tb.Helper()

	came, err := asked.Came(home.State)
	if err != nil {
		home.tb.Fatal(err)
	}
	if came == nil {
		return ""
	}

	return came.Says
}

// shows types the line that the owner reads, in a shell.
func (home *home) shows(line string) string {
	home.tb.Helper()

	typed := line[strings.LastIndex(line, "folder: ")+len("folder: "):]
	//nolint:gosec // It is the line that the owner copies.
	shell := exec.CommandContext(home.tb.Context(), "sh", "-c", typed)
	shell.Dir = home.Folder
	shell.Env = []string{
		"GIT_CONFIG_NOSYSTEM=1", "GIT_PAGER=cat", "HOME=/var/empty", "PATH=" + os.Getenv("PATH"),
	}
	shown, err := shell.CombinedOutput()
	if err != nil {
		home.tb.Errorf("%q: %v: %s", typed, err, shown)
	}

	return string(shown)
}

// TestAChoiceThatDoesNotEvaluateIsAskedAgain is the version of desk, with which the rest of what
// bed
// has makes no machine: it does not come, and the question stays with the reason beside it.
func TestAChoiceThatDoesNotEvaluateIsAskedAgain(t *testing.T) {
	t.Parallel()

	desk, bed := differ(t)
	bed.edits(person, "k3 = bed", "k3 = GOOD")
	bed.keeps()
	bed.hears(desk)
	asked := bed.asked()
	bed.stand.worse = true
	bed.answers(asked, 2)
	said := bed.looks()
	left := bed.asked()
	if left == nil || left.ID != asked.ID || !bed.holds(person, "k3 = GOOD") ||
		!slices.ContainsFunc(
			said,
			func(one notice.Notice) bool { return one.Kind == notice.Broken },
		) {
		t.Fatalf("it asks %+v, and says %+v", left, said)
	}
	if came := bed.came(asked); came != unfit {
		t.Errorf("of the answer it says %q", came)
	}
	bed.answers(left, 1)
	if said = bed.looks(); slices.ContainsFunc(said, isAsked) || bed.asked() != nil {
		t.Fatalf("with its own version it still says %+v", said)
	}
}

// TestAFileTakenAwayLeavesNothingApart is an edit that took away a file, and gives way.
func TestAFileTakenAwayLeavesNothingApart(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed")
	desk, bed := homes[0], homes[1]
	desk.Write(elsewhere, "1\n")
	desk.keeps()
	bed.hears(desk)
	desk.Write(elsewhere, "2\n")
	desk.keeps()
	if err := os.Remove(filepath.Join(bed.Folder, elsewhere)); err != nil {
		t.Fatal(err)
	}
	bed.edits(person, "k5 = 5", "k5 = 55")
	bed.looks()
	said := bed.hears(desk)
	asked := bed.asked()
	if asked == nil {
		t.Fatalf("it says %+v", said)
	}
	bed.answers(asked, 2)
	said = bed.looks()
	if bed.Read(elsewhere) != "2\n" || slices.ContainsFunc(said, isKept) {
		t.Errorf("it says %+v, and %q", said, bed.came(asked))
	}
}

// TestAnAnswerThatMeetsAnEditIsGivenAgain is an owner who answers, and then writes the same lines
// while the version that they chose comes in.
func TestAnAnswerThatMeetsAnEditIsGivenAgain(t *testing.T) {
	t.Parallel()

	desk, bed := differ(t)
	bed.hears(desk)
	asked := bed.asked()
	types := sync.OnceFunc(func() { bed.edits(person, "k3 = bed", "k3 = typing") })
	bed.one.Step = func() error {
		types()

		return nil
	}
	bed.answers(asked, 2)
	bed.looks()
	if bed.came(asked) != moved || !bed.holds(person, "k3 = typing") {
		t.Fatalf("it says %q, and holds:\n%s", bed.came(asked), bed.Read(person))
	}
}

// TestALineToTypeStartsNothing is a file that another device named as a command.
func TestALineToTypeStartsNothing(t *testing.T) {
	t.Parallel()

	for file, want := range map[string]string{
		"people/a;touch PWNED": "git show '",
		"people/a\x1b[2Jb":     "git show ",
		"people/a'b.nix":       "git show '",
	} {
		homes := house(t, "desk", "bed")
		desk, bed := homes[0], homes[1]
		desk.Write(file, "1\n")
		desk.keeps()
		bed.hears(desk)
		desk.Write(file, "2\n")
		desk.keeps()
		bed.Write(file, "3\n")
		bed.keeps()
		bed.hears(desk)
		asked := bed.asked()
		bed.answers(asked, 1)
		bed.looks()
		_, line, _ := strings.Cut(bed.came(asked), "folder: ")
		if !strings.HasPrefix(line, want) || strings.Contains(line, "\x1b") ||
			!strings.Contains(bed.shows(bed.came(asked)), "2") {
			t.Errorf("of %q it says %q", file, line)
		}
		if _, err := os.Stat(filepath.Join(bed.Folder, "PWNED")); err == nil {
			t.Errorf("%q started a command", line)
		}
	}
}

// TestAVersionThatIsGoneIsSaidSo is a file that the version which gave way had taken away.
func TestAVersionThatIsGoneIsSaidSo(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed")
	desk, bed := homes[0], homes[1]
	desk.Write(elsewhere, "1\n")
	desk.keeps()
	bed.hears(desk)
	if err := os.Remove(filepath.Join(desk.Folder, elsewhere)); err != nil {
		t.Fatal(err)
	}
	desk.keeps()
	bed.Write(elsewhere, "2\n")
	bed.keeps()
	bed.hears(desk)
	asked := bed.asked()
	bed.answers(asked, 1)
	bed.looks()
	if came := bed.came(asked); came !=
		"Done. The version that gave way was without "+elsewhere+"." {
		t.Errorf("of a file that is gone it says %q", came)
	}
}

// TestAnAnswerIsToItsQuestionAlone is one that the owner gives after desk wrote again: they
// did not see that version.
func TestAnAnswerIsToItsQuestionAlone(t *testing.T) {
	t.Parallel()

	desk, bed := differ(t)
	bed.hears(desk)
	seen := bed.asked()
	desk.edits(person, "k3 = desk", "k3 = later")
	desk.keeps()
	bed.answers(seen, 2)
	said := bed.hears(desk)
	if !slices.ContainsFunc(said, isAsked) || !bed.holds(person, "k3 = bed") ||
		!strings.Contains(bed.asked().Difference, "+k3 = later;") {
		t.Fatalf("it says %+v, and holds:\n%s", said, bed.Read(person))
	}
	if came := bed.came(seen); came != moved {
		t.Errorf("of the answer it says %q", came)
	}
	bed.answers(bed.asked(), 2)
	bed.looks()
	if !bed.holds(person, "k3 = later") {
		t.Errorf("answered again it holds:\n%s", bed.Read(person))
	}
}

// TestAnAnswerThatIsNoneDoesNothing is a file of the state that names no version.
func TestAnAnswerThatIsNoneDoesNothing(t *testing.T) {
	t.Parallel()

	desk, bed := differ(t)
	bed.hears(desk)
	asked := bed.asked()
	for _, stays := range []int{0, 3} {
		bed.answers(asked, stays)
		said := bed.looks()
		if !slices.ContainsFunc(said, isAsked) || bed.asked() == nil || bed.came(asked) != moved {
			t.Errorf("answered %d it says %+v, and %q", stays, said, bed.came(asked))
		}
	}
}

// TestAnAnswerTravels is each answer, given on one device alone: both have the version that
// stays and what else each did, the other one is a command away, and nobody is asked again.
func TestAnAnswerTravels(t *testing.T) {
	t.Parallel()

	for stays, line := range map[int]string{1: "k3 = bed", 2: "k3 = desk"} {
		desk, bed := differ(t)
		desk.hears(bed)
		bed.hears(desk)
		asked := bed.asked()
		bed.answers(asked, stays)
		if said := bed.looks(); slices.ContainsFunc(said, isAsked) || bed.asked() != nil ||
			!question.Taken(bed.State) {
			t.Fatalf("answered %d, it still asks: %+v", stays, said)
		}
		bed.keeps()
		if said := desk.hears(bed); slices.ContainsFunc(said, isAsked) || desk.asked() != nil {
			t.Fatalf("answered %d, the other one asks: %+v", stays, said)
		}
		if !alike(desk, bed) || !desk.holds(person, line) || !desk.holds(person, "k5 = 55") {
			t.Fatalf("answered %d, desk holds:\n%s", stays, desk.Read(person))
		}
		gone := desk.shows(bed.came(asked))
		if strings.Contains(gone, line) || !strings.Contains(gone, "k3 = ") {
			t.Errorf("answered %d, %q gives back:\n%s", stays, bed.came(asked), gone)
		}
	}
}

// TestAFileAndAFolderOfOneNameAreOneQuestion is a name that is a file on one device and a folder on
// the other, in each way: the question names it as it is, and the side that stays takes the whole
// place, here and there. What gave way is shown.
func TestAFileAndAFolderOfOneNameAreOneQuestion(t *testing.T) {
	t.Parallel()

	for _, isFile := range []bool{false, true} {
		for stays := 1; stays <= 2; stays++ {
			homes := house(t, "desk", "bed")
			desk, bed := homes[0], homes[1]
			one, other := bed, desk
			if isFile {
				one, other = desk, bed
			}
			one.Write("notes/first", "the first\n")
			one.Write("notes/second", "the second\n")
			other.Write("notes", "one file\n")
			desk.goes()
			bed.goes()
			desk.hears(bed)
			bed.hears(desk)
			asked := bed.asked()
			if asked == nil ||
				!strings.HasSuffix(asked.What, " changed the same lines apart, in notes:") {
				t.Fatalf("bed has a file %v, and asks %+v", isFile, asked)
			}
			bed.answers(asked, stays)
			bed.looks()
			bed.keeps()
			desk.hears(bed)
			hasFile := isFile == (stays == 1)
			for _, home := range homes {
				files := home.Git("ls-tree", "-r", "--name-only", shared)
				if strings.Contains(files, "~") || home.is("notes/first") == hasFile ||
					home.is("notes/second") == hasFile || !home.is("notes") {
					t.Errorf(
						"bed has a file %v, and %d stays: %s holds\n%s",
						isFile,
						stays,
						home.name,
						files,
					)
				}
			}
			if gone := desk.shows(bed.came(asked)); strings.Contains(gone, "one file") == hasFile ||
				strings.Contains(gone, "first") != hasFile || !alike(desk, bed) {
				t.Errorf("bed has a file %v, and %d stays: %q shows\n%s", isFile, stays,
					bed.came(asked), gone)
			}
		}
	}
}

// TestAFolderThatIsBeingWrittenIsKept is files that the owner wrote and keeps not yet, in the place
// of a file of another device: who gives them up finds each of them apart.
func TestAFolderThatIsBeingWrittenIsKept(t *testing.T) {
	t.Parallel()

	for stays := 1; stays <= 2; stays++ {
		homes := house(t, "desk", "bed")
		desk, bed := homes[0], homes[1]
		desk.Write("notes", "one file\n")
		desk.goes()
		bed.edits("hosts/bed/host.nix", "bed", "bed 2")
		bed.Write("notes/first", "the first\n")
		bed.Write("notes/second", "the second\n")
		bed.looks()
		bed.hears(desk)
		asked := bed.asked()
		if asked == nil || !strings.HasSuffix(asked.What, "you are changing here, in notes:") {
			t.Fatalf("bed asks %+v: %+v", asked, bed.looks())
		}
		bed.answers(asked, stays)
		bed.looks()
		for file, words := range map[string]string{"first": "the first", "second": "the second"} {
			if stays == 1 && bed.Read("notes/"+file) != words+"\n" {
				t.Errorf("%s is %q", file, bed.Read("notes/"+file))
			}
			if stays == 2 && bed.Git("show", "refs/monad/aside:notes/"+file) != words {
				t.Errorf("%s is not apart", file)
			}
		}
		if stays == 2 && bed.Read("notes") != "one file\n" {
			t.Errorf("the other version is not here: %q", bed.Read("notes"))
		}
	}
}

// TestAnAnswerWaitsForItsLook is an answer given while the folder is on its way: another file is
// being written, or the folder is on another branch. The question stays, and so does its line.
func TestAnAnswerWaitsForItsLook(t *testing.T) {
	t.Parallel()

	for name, turns := range map[string][2]func(bed *home){
		"a file": {func(bed *home) { bed.Write(elsewhere, "1\n") }, func(*home) {}},
		"a branch": {
			func(bed *home) { bed.Git("switch", "--quiet", "--create", "try") },
			func(bed *home) { bed.Git("switch", "--quiet", "-") },
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			desk, bed := differ(t)
			bed.hears(desk)
			asked := bed.asked()
			turns[0](bed)
			bed.answers(asked, 2)
			said := bed.looks()
			if !slices.ContainsFunc(said, isAsked) || bed.asked() == nil ||
				bed.came(asked) != "" || !bed.holds(person, "k3 = bed") {
				t.Fatalf("it says %+v, and %q of the answer", said, bed.came(asked))
			}
			turns[1](bed)
			bed.looks()
			said = bed.looks()
			if slices.ContainsFunc(said, isAsked) || !bed.holds(person, "k3 = desk") ||
				!strings.HasPrefix(bed.came(asked), "Done. ") {
				t.Fatalf("then it says %+v, and %q of the answer", said, bed.came(asked))
			}
		})
	}
}

// TestAnEditThatGivesWayIsKept is two edits that no change held, one after the other.
func TestAnEditThatGivesWayIsKept(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed")
	desk, bed := homes[0], homes[1]
	was := "k3 = 3"
	for _, word := range []string{"first", "second"} {
		desk.edits(person, was, "k3 = desk"+word)
		desk.keeps()
		bed.edits(person, was, "k3 = try"+word)
		bed.looks()
		said := bed.hears(desk)
		asked := bed.asked()
		if asked == nil || !slices.ContainsFunc(said, func(one notice.Notice) bool {
			return one.Text == "desk changed the lines that you are changing here, in "+person+
				". Yours stay until you choose. Type: monad-folder choose"
		}) || asked.Versions[0] != "what you wrote here, and this machine does not keep yet" {
			t.Fatalf("it says %+v, and asks %+v", said, asked)
		}
		bed.answers(asked, 2)
		said = bed.looks()
		if !alike(desk, bed) || !slices.ContainsFunc(said, isKept) {
			t.Fatalf("it says %+v, and holds:\n%s", said, bed.Read(person))
		}
		if gone := bed.shows(bed.came(asked)); !strings.Contains(gone, "try"+word) {
			t.Errorf("%q gives back:\n%s", bed.came(asked), gone)
		}
		was = "k3 = desk" + word
	}
	if held := bed.Git("ls-tree", "-r", "--name-only", history.Aside); held !=
		person+"\n"+person+".2" {
		t.Errorf("kept apart are:\n%s", held)
	}
}

// TestAsksOneThingAtATime is a device that wrote the same line as two others.
func TestAsksOneThingAtATime(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed", "sofa")
	for _, home := range homes {
		home.edits(person, "k3 = 3", "k3 = "+home.name)
		home.keeps()
	}
	desk, bed, sofa := homes[0], homes[1], homes[2]
	said := slices.DeleteFunc(bed.hears(desk, sofa), func(one notice.Notice) bool {
		return !isAsked(one)
	})
	if len(said) != 1 || !strings.Contains(bed.asked().Difference, "+k3 = desk;") {
		t.Fatalf("it says %+v, and shows:\n%s", said, bed.asked().Difference)
	}
	bed.answers(bed.asked(), 1)
	bed.looks()
	if asked := bed.asked(); asked == nil || !strings.Contains(asked.Difference, "+k3 = sofa;") {
		t.Fatalf("then it asks %+v", asked)
	}
}

// TestTheQuestionShowsBothVersions is one line that two devices wrote apart: the lines of
// each, who wrote them and when, and one line in the terminal that says what to type.
func TestTheQuestionShowsBothVersions(t *testing.T) {
	t.Parallel()

	desk, bed := differ(t)
	said := bed.hears(desk)
	if len(said) != 1 || said[0].Text != "bed and desk changed the same lines apart, in "+person+
		". Each keeps its own until you choose. Type: monad-folder choose" {
		t.Fatalf("it says %+v", said)
	}
	asked := bed.asked()
	if asked == nil {
		t.Fatal("there is no question")
	}
	if asked.What != "bed and desk changed the same lines apart, in "+person+":" ||
		!strings.Contains(asked.Difference, "\n-k3 = bed;\n+k3 = desk;\n") ||
		strings.Contains(asked.Difference, "k5") {
		t.Errorf("it shows %q:\n%s", asked.What, asked.Difference)
	}
	written := func(home *home) string {
		return home.Git(
			"log",
			"-1",
			"--date=format-local:%-d %B %Y at %H:%M",
			"--format=%ad",
			shared,
		)
	}
	want := [2]string{
		"bed, on " + written(bed) + ", as this machine has it", "desk, on " + written(desk),
	}
	if asked.Versions != want {
		t.Errorf("they are %q, not %q", asked.Versions, want)
	}
}

// TestTwoAnswersAreAQuestionAgain is an owner who chose otherwise on each device.
func TestTwoAnswersAreAQuestionAgain(t *testing.T) {
	t.Parallel()

	desk, bed := differ(t)
	desk.hears(bed)
	bed.hears(desk)
	for _, home := range []*home{desk, bed} {
		home.answers(home.asked(), 1)
		home.looks()
		home.keeps()
	}
	for _, pair := range [][2]*home{{desk, bed}, {bed, desk}} {
		if said := pair[0].hears(pair[1]); !slices.ContainsFunc(said, isAsked) ||
			!pair[0].holds(person, "k3 = "+pair[0].name) {
			t.Fatalf("%s says %+v", pair[0].name, said)
		}
	}
	bed.answers(bed.asked(), 2)
	bed.looks()
	bed.keeps()
	desk.hears(bed)
	if !alike(desk, bed) || !bed.holds(person, "k3 = desk") {
		t.Fatalf("bed holds:\n%s", bed.Read(person))
	}
}

// TestWhatElseIsWrittenIsNoOtherQuestion is an answer that comes after the other device wrote
// another file.
func TestWhatElseIsWrittenIsNoOtherQuestion(t *testing.T) {
	t.Parallel()

	desk, bed := differ(t)
	bed.hears(desk)
	asked := bed.asked()
	desk.Write(elsewhere, "1\n")
	desk.keeps()
	bed.answers(asked, 2)
	bed.hears(desk)
	if !strings.HasPrefix(bed.came(asked), "Done. ") || !bed.holds(person, "k3 = desk") ||
		bed.Read(elsewhere) != "1\n" {
		t.Errorf("it says %q, and holds:\n%s", bed.came(asked), bed.Read(person))
	}
}

// TestWhatIsJoinedIsNotKeptApart is an edit of two files, of which one alone has lines that give
// way.
func TestWhatIsJoinedIsNotKeptApart(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed")
	desk, bed := homes[0], homes[1]
	desk.Write(elsewhere, "1\n2\n3\n4\n5\n")
	desk.keeps()
	bed.hears(desk)
	desk.edits(elsewhere, "1\n", "desk\n")
	desk.edits(person, "k3 = 3", "k3 = desk")
	desk.keeps()
	bed.edits(elsewhere, "5\n", "bed\n")
	bed.edits(person, "k3 = 3", "k3 = bed")
	bed.looks()
	bed.hears(desk)
	bed.answers(bed.asked(), 2)
	bed.looks()
	if held := bed.Read(elsewhere); held != "desk\n2\n3\n4\nbed\n" {
		t.Errorf("the other file holds:\n%s", held)
	}
	if held := bed.Git("ls-tree", "-r", "--name-only", history.Aside); held != person {
		t.Errorf("kept apart are:\n%s", held)
	}
}

// TestWhatIsTypedMeanwhileIsNoQuestion is an owner who writes the same lines while the version
// of another device comes in.
func TestWhatIsTypedMeanwhileIsNoQuestion(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed")
	desk, bed := homes[0], homes[1]
	desk.edits(person, "k3 = 3", "k3 = desk")
	desk.keeps()
	types := sync.OnceFunc(func() { bed.edits(person, "k3 = 3", "k3 = typing") })
	bed.one.Step = func() error {
		types()

		return nil
	}
	said := bed.hears(desk)
	if len(said) != 1 || said[0].Text != "desk changed the lines that you are writing, in "+person+
		". Yours stay, and you choose once you are done." || bed.asked() != nil ||
		!bed.holds(person, "k3 = typing") {
		t.Fatalf("it says %+v, and holds:\n%s", said, bed.Read(person))
	}
	bed.looks()
	bed.looks()
	if bed.asked() == nil {
		t.Error("the next looks do not ask")
	}
}

func differ(t *testing.T) (desk, bed *home) {
	t.Helper()

	homes := house(t, "desk", "bed")
	desk, bed = homes[0], homes[1]
	desk.edits(person, "k3 = 3", "k3 = desk")
	desk.keeps()
	bed.edits(person, "k3 = 3", "k3 = bed")
	bed.edits(person, "k5 = 5", "k5 = 55")
	bed.keeps()

	return desk, bed
}

func isAsked(one notice.Notice) bool { return one.Kind == notice.Clash }

// differ is a line that two devices wrote each its own way, beside one of bed alone.
func isKept(one notice.Notice) bool { return one.Kind == notice.Kept }
