// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:cyclop,funlen,gocognit,gocritic,goconst,gosec,maintidx,wrapcheck // One story each.
package look_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/notice"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/place"
)

const (
	late      = "hosts/bed/late.nix"
	swapped   = "hosts/bed/swapped"
	asideSays = "A version of yours gave way to that of another device, and is kept apart: " +
		person + ". To see it, type in the folder: git show refs/monad/aside:" + person +
		". To forget it: git update-ref -d refs/monad/aside "
)

var errCut = errors.New("the plug is pulled")

// isCut writes before one step of an arrival and pulls the plug before the next: it says
// whether the arrival had that many.
func (home *home) isCut(t *testing.T, cut int) bool {
	t.Helper()

	steps := 0
	home.one.Step = func() error {
		steps++
		if steps == cut-1 {
			home.edits(person, "k5 = 5", "k5 = 55")
		}
		if steps == cut {
			return errCut
		}

		return nil
	}
	err := home.one.Once(t.Context())
	home.one.Step = nil

	return err != nil
}

// TestACutAnywhereIsEndedByTheNextLook pulls the plug before each step of an arrival, with
// a try of the owner in the folder.
func TestACutAnywhereIsEndedByTheNextLook(t *testing.T) {
	t.Parallel()

	again := arrivesOddly(t)
	for cut := 1; ; cut++ {
		desk, bed := again()
		bed.edits(person, "k5 = 5", "k5 = trying")
		bed.looks()
		desk.tells(bed, shared)
		steps := 0
		bed.one.Step = func() error {
			if steps++; steps == cut {
				return errCut
			}

			return nil
		}
		err := bed.one.Once(t.Context())
		if err == nil {
			if cut < 9 {
				t.Fatalf("there were %d steps: the test tries too little", cut-1)
			}

			break
		}
		if !errors.Is(err, errCut) {
			t.Fatal(err)
		}
		bed.one.Step = nil
		bed.looks()
		bed.looks()
		if bed.Git("rev-parse", shared) != desk.Git("rev-parse", shared) ||
			!bed.holds(person, "k1 = 9") || !bed.holds(person, "k5 = trying") ||
			!bed.is(late) || bed.is("hosts/bed/old") || bed.left() != "" ||
			!bed.holds(swapped, "a file") || !bed.holds(wordy(), "theirs") {
			t.Fatalf("cut %d: the folder is not whole: %s\n%s", cut, bed.left(), bed.Read(person))
		}
	}
}

// TestADiskThatKeepsNothingMovesNoName is one that fails when the folder should reach it: at
// the end of an arrival, beside a commit by hand or not, and of one that is taken out.
func TestADiskThatKeepsNothingMovesNoName(t *testing.T) {
	t.Parallel()

	again := arrives(t)
	for what, does := range map[string]func(bed *home){
		"an arrival": func(*home) {},
		"a commit by hand": func(bed *home) {
			bed.Git("commit", "--quiet", "--allow-empty", "--message", "typed meanwhile")
		},
		"one taken out": func(bed *home) { bed.saves("k1 = 1", "k1 = 7") },
	} {
		last := 0
		for _, breaks := range []bool{false, true} {
			desk, bed := again()
			desk.tells(bed, shared)
			before := bed.Git("rev-parse", shared)
			steps := 0
			bed.one.Step = func() error {
				if steps++; steps == 2 {
					does(bed)
				}
				if breaks && steps == last {
					return os.Chmod(bed.Folder, 0o300)
				}

				return nil
			}
			err := bed.one.Once(t.Context())
			if failed := os.Chmod(bed.Folder, 0o700); failed != nil {
				t.Fatal(failed)
			}
			if !breaks {
				last = steps

				continue
			}
			if !errors.Is(err, os.ErrPermission) || bed.Git("rev-parse", shared) != before ||
				bed.Git("for-each-ref", "refs/monad/arriving") == "" {
				t.Errorf("%s: it says %v, and the note is gone or a name moved", what, err)
			}
		}
	}
}

// TestADraftThatDoesNotReadStays is an edit of a cut on a disk that gives it back no more.
func TestADraftThatDoesNotReadStays(t *testing.T) {
	t.Parallel()

	again := arrives(t)
	for cut := 2; ; cut++ {
		desk, bed := again()
		desk.tells(bed, shared)
		if !bed.isCut(t, cut) {
			t.Fatal("no cut left an edit: the test tries nothing")
		}
		content, err := os.ReadFile(bed.draft())
		if err != nil || !strings.Contains(string(content), "k5 = 55") {
			continue
		}
		if err = os.Chmod(bed.draft(), 0); err != nil {
			t.Fatal(err)
		}
		if err = bed.one.Once(t.Context()); !errors.Is(err, os.ErrPermission) {
			t.Fatalf("it says %v", err)
		}
		if _, err = os.Stat(bed.draft()); err != nil {
			t.Fatalf("the draft is gone: %v", err)
		}

		return
	}
}

// TestAFolderInThePlaceOfAFileGoesBack is one that the owner makes there at each step.
func TestAFolderInThePlaceOfAFileGoesBack(t *testing.T) {
	t.Parallel()

	again := arrivesOddly(t)
	for _, stands := range []string{person, "hosts/bed/old/notes", swapped} {
		for moment := 1; ; moment++ {
			desk, bed := again()
			desk.tells(bed, shared)
			steps := 0
			bed.one.Step = func() error {
				if steps++; steps == moment {
					bed.Delete(stands)
					bed.Write(stands+"/notes", "mine\n")
				}

				return nil
			}
			bed.looks()
			bed.one.Step = nil
			if steps < moment {
				break
			}
			bed.looks()
			if !bed.is(stands+"/notes") || bed.left() != "" {
				t.Fatalf("%s, at step %d: it is gone, left %q", stands, moment, bed.left())
			}
		}
	}
}

// TestANewFileMayBeWrittenAtOnce is one that the owner changes as soon as it is there: the
// change that brought it is taken all the same.
func TestANewFileMayBeWrittenAtOnce(t *testing.T) {
	t.Parallel()

	desk, bed := arrives(t)()
	desk.tells(bed, shared)
	wrote := false
	bed.one.Step = func() error {
		if !wrote && bed.is(late) && bed.holds(person, "k1 = 9") {
			bed.edits(late, "theirs", "theirs and mine")
			wrote = true
		}

		return nil
	}
	said := bed.looks()
	if !wrote || bed.Git("rev-parse", shared) != desk.Git("rev-parse", shared) ||
		!bed.holds(late, "theirs and mine") {
		t.Fatalf("written %v, it says %+v", wrote, said)
	}
}

// TestAProgramThatHoldsTheFileOpenIsHeard is an editor that opened the person before the
// change came, and writes there once the file has another place, until that is taken away.
func TestAProgramThatHoldsTheFileOpenIsHeard(t *testing.T) {
	t.Parallel()

	const opens = 2

	again := arrives(t)
	heard := 0
	for moment := opens + 1; ; moment++ {
		desk, bed := again()
		desk.tells(bed, shared)
		var open *os.File
		steps, gone := 0, false
		bed.one.Step = func() (err error) {
			steps++
			switch steps {
			case opens:
				open, err = os.OpenFile(filepath.Join(bed.Folder, person), os.O_WRONLY, 0)
			case moment:
				_, statErr := os.Stat(bed.draft())
				gone = statErr != nil && bed.holds(person, "k1 = 9")
				_, err = open.WriteString(strings.Replace(five, "k5 = 5", "k5 = 6", 1))
			default:
			}

			return err
		}
		bed.looks()
		if err := open.Close(); err != nil {
			t.Fatal(err)
		}
		if steps < moment || gone {
			break
		}
		heard++
		if !bed.holds(person, "k5 = 6") || bed.left() != "" {
			t.Fatalf("at step %d it is lost, left %q:\n%s", moment, bed.left(), bed.Read(person))
		}
	}
	if heard < 8 {
		t.Fatalf("it wrote at %d steps: the test tries too little", heard)
	}
}

// TestAStopWaitsForAWholeFolder is nh, which stops the unit in the middle of an arrival.
func TestAStopWaitsForAWholeFolder(t *testing.T) {
	t.Parallel()

	desk, bed := arrives(t)()
	desk.tells(bed, shared)
	stopped, stop := context.WithCancel(t.Context())
	steps := 0
	bed.one.Step = func() error {
		if steps++; steps == 3 {
			stop()
		}

		return nil
	}
	if err := bed.one.Once(stopped); err != nil && !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if stopped.Err() == nil || !alike(desk, bed) || bed.left() != "" {
		t.Fatalf("it leaves half a change: %q\n%s", bed.left(), bed.Git("status", "--porcelain"))
	}
}

// TestAnArrivalThatMeetsAnEditLeavesNothing is the same lines written while a change comes,
// at each step: what came with them goes again, or it would pass for what the owner did.
func TestAnArrivalThatMeetsAnEditLeavesNothing(t *testing.T) {
	t.Parallel()

	met := 0
	again := arrives(t)
	for moment := 2; ; moment++ {
		desk, bed := again()
		desk.tells(bed, shared)
		steps := 0
		bed.one.Step = func() error {
			if steps++; steps == moment {
				bed.saves("k1 = 1", "k1 = 7", "k2 = 2", "k2 = 27")
			}

			return nil
		}
		said := bed.looks()
		bed.one.Step = nil
		if steps < moment {
			break
		}
		if len(said) != 1 || said[0].Kind != notice.Clash {
			continue
		}
		met++
		if !bed.holds(person, "k1 = 7") || bed.is(late) || !bed.is("hosts/bed/old/notes") ||
			bed.left() != "" || bed.Git("for-each-ref", "refs/monad/arriving") != "" {
			t.Fatalf("at step %d half of it stays: %s", moment, bed.Git("status", "--porcelain"))
		}
	}
	if met < 3 {
		t.Fatalf("only %d met: the test tries too little", met)
	}
}

// TestAnEditAnywhereIsNotLost writes in the folder before each step of an arrival: it is
// joined, or the owner is asked, and it is there.
func TestAnEditAnywhereIsNotLost(t *testing.T) {
	t.Parallel()

	for what, edit := range map[string]struct {
		does  func(bed *home)
		there func(one *home) bool
		then  []func(bed *home)
	}{
		"a line after another": {
			does: func(bed *home) { bed.edits(person, "k5 = 5", "k5 = 55") },
			then: []func(bed *home){
				func(bed *home) { bed.edits(person, "k4 = 4", "k4 = 44") },
				func(bed *home) { bed.edits(person, "k3 = 3", "k3 = 33") },
			},
			there: func(one *home) bool {
				return one.holds(person, "k5 = 55") && one.holds(person, "k4 = 44") &&
					one.holds(person, "k3 = 33") && one.holds(person, "k1 = 9")
			},
		},
		"a commit": {
			does: func(bed *home) {
				bed.Write("notes", "mine\n")
				bed.Git("add", "--force", "notes")
				bed.Git("commit", "--quiet", "--message", "typed meanwhile", "--", "notes")
			},
			there: func(one *home) bool {
				return one.holds("notes", "mine") &&
					strings.Contains(one.Git("log", "--format=%s", "folder"), "typed meanwhile")
			},
		},
		"saved twice": {
			does: func(bed *home) { bed.saves("k5 = 5", "k5 = 55") },
			then: []func(bed *home){
				func(bed *home) { bed.saves("k5 = 5", "k5 = 565", "k4 = 4", "k4 = 44") },
			},
			there: func(one *home) bool {
				return one.holds(person, "k5 = 565") && one.holds(person, "k4 = 44")
			},
		},
		"another line": {
			does: func(bed *home) { bed.edits(person, "k5 = 5", "k5 = 55") },
			there: func(one *home) bool {
				return one.holds(person, "k5 = 55") && one.holds(person, "k1 = 9")
			},
		},
		"the same line": {
			does: func(bed *home) {
				bed.Write(person, strings.NewReplacer("k1 = 1;", "k1 = 7;", "k1 = 9;", "k1 = 7;").
					Replace(bed.Read(person)))
			},
			there: func(one *home) bool { return one.holds(person, "k1 = 7") },
		},
		"two of the lines": {
			does: func(bed *home) {
				bed.Write(person, strings.NewReplacer("k1 = 1;", "k1 = 7;", "k1 = 9;", "k1 = 7;",
					"k2 = 2;", "k2 = 7;", "k2 = 9;", "k2 = 7;").Replace(bed.Read(person)))
			},
			there: func(one *home) bool {
				return one.holds(person, "k1 = 7") && one.holds(person, "k2 = 7")
			},
		},
		"a new file": {
			does:  func(bed *home) { bed.Write(late, "mine\n") },
			there: func(one *home) bool { return one.holds(late, "mine") },
		},
		"a file away": {
			does:  func(bed *home) { bed.Delete(person) },
			there: func(one *home) bool { return !one.is(person) },
		},
		"a file that goes": {
			does:  func(bed *home) { bed.Write("hosts/bed/old/notes", "mine\n") },
			there: func(one *home) bool { return one.holds("hosts/bed/old/notes", "mine") },
		},
		"a folder in the way": {
			does: func(bed *home) {
				bed.Delete(late)
				bed.Write(late+"/notes", "mine\n")
			},
			there: func(one *home) bool { return one.holds(late+"/notes", "mine") },
		},
	} {
		t.Run(what, func(t *testing.T) {
			t.Parallel()

			again := arrives(t)
			for moment := 1; ; moment++ {
				desk, bed := again()
				desk.tells(bed, shared)
				steps := 0
				bed.one.Step = func() error {
					steps++
					if steps == moment {
						edit.does(bed)
					}
					if after := steps - moment - 1; after >= 0 && after < len(edit.then) {
						edit.then[after](bed)
					}

					return nil
				}
				bed.looks()
				bed.one.Step = nil
				if steps < moment+len(edit.then) {
					break
				}
				if !edit.there(bed) || bed.left() != "" {
					t.Fatalf(
						"at step %d it is lost, left %q:\n%s",
						moment,
						bed.left(),
						strings.Join(strings.Fields(bed.Read(person)), " "),
					)
				}
				bed.looks()
				bed.looks()
				if !edit.there(bed) {
					t.Fatalf("at step %d it is lost by the next look", moment)
				}
			}
		})
	}
}

// TestAnEditBeforeACutIsNotLost writes in the folder before a step of an arrival, writes
// again before the next one, and pulls the plug there.
func TestAnEditBeforeACutIsNotLost(t *testing.T) {
	t.Parallel()

	again := arrives(t)
	for cut := 2; ; cut++ {
		desk, bed := again()
		desk.tells(bed, shared)
		steps := 0
		bed.one.Step = func() error {
			steps++
			if steps == cut-1 {
				bed.edits(person, "k5 = 5", "k5 = 55")
			}
			if steps == cut {
				bed.edits(person, "k4 = 4", "k4 = 44")

				return errCut
			}

			return nil
		}
		if err := bed.one.Once(t.Context()); err == nil {
			break
		}
		bed.one.Step = nil
		bed.looks()
		bed.looks()
		if !bed.holds(person, "k5 = 55") || !bed.holds(person, "k4 = 44") ||
			!bed.holds(person, "k1 = 9") || bed.left() != "" {
			t.Fatalf("cut %d: left %q:\n%s", cut, bed.left(), bed.Read(person))
		}
	}
}

// TestAnEditOfACutIsKeptThroughMore is one that only a cut has seen, while the owner saves
// twice and then writes the line of the other device.
func TestAnEditOfACutIsKeptThroughMore(t *testing.T) {
	t.Parallel()

	again := arrives(t)
	tried := 0
	for cut := 2; ; cut++ {
		desk, bed := again()
		cuts := func() bool {
			again()
			desk.tells(bed, shared)

			return bed.isCut(t, cut)
		}
		if !cuts() {
			break
		}
		if bed.holds(person, "k5 = 55") {
			continue
		}
		for moment := 1; ; moment++ {
			cuts()
			bed.saves("k4 = 4", "k4 = 44")
			steps := 0
			bed.one.Step = func() error {
				switch steps++; steps {
				case moment:
					bed.saves("k4 = 4", "k4 = 45")
				case moment + 1:
					bed.saves("k4 = 4", "k4 = 46", "k1 = 1", "k1 = 7")
				default:
				}

				return nil
			}
			bed.looks()
			bed.one.Step = nil
			if steps <= moment {
				break
			}
			bed.looks()
			tried++
			if !bed.holds(person, "k5 = 55") && !bed.isAside("k5 = 55") {
				t.Fatalf("cut %d, saved at %d: it is nowhere", cut, moment)
			}
		}
	}
	if tried == 0 {
		t.Fatal("no cut left an edit: the test tries nothing")
	}
}

// TestAnEditThatOnlyACutHasSeenIsKept is one that came out of its place when the plug was
// pulled, before its owner wrote the same line as the other device, or the line of that
// very edit, or took their edit back.
func TestAnEditThatOnlyACutHasSeenIsKept(t *testing.T) {
	t.Parallel()

	for what, then := range map[string]func(bed *home){
		"the line of the other": func(bed *home) {
			bed.Write(person, strings.NewReplacer("k1 = 1;", "k1 = 7;", "k1 = 9;", "k1 = 7;").
				Replace(bed.Read(person)))
		},
		"its own line again": func(bed *home) {
			bed.Write(person, strings.NewReplacer("k5 = 5;", "k5 = 66;", "k5 = 55;", "k5 = 66;").
				Replace(bed.Read(person)))
		},
		"nothing any more": func(bed *home) { bed.Git("restore", person) },
	} {
		t.Run(what, func(t *testing.T) {
			t.Parallel()

			kept := 0
			again := arrives(t)
			for cut := 2; ; cut++ {
				desk, bed := again()
				desk.tells(bed, shared)
				if !bed.isCut(t, cut) {
					break
				}
				seen := bed.holds(person, "k5 = 55")
				then(bed)
				bed.looks()
				said := bed.looks()
				if seen || bed.holds(person, "k5 = 55") {
					continue
				}
				kept++
				change := bed.Git("rev-parse", "refs/monad/aside")
				if !strings.Contains(bed.Git("show", change+":"+person), "k5 = 55") ||
					said[len(said)-1].Text != asideSays+change {
					t.Fatalf("cut %d: it is lost: %+v", cut, said)
				}
				bed.Git("update-ref", "-d", "refs/monad/aside", change)
				if said = bed.looks(); len(said) > 0 && said[len(said)-1].Kind == notice.Kept {
					t.Fatalf("once forgotten it says %+v", said)
				}
			}
			if kept == 0 {
				t.Fatal("no cut left one: the test tries nothing")
			}
		})
	}
}

// TestWhatAProgramWritesIsNeverBlended is a secret, or a lock, that changes while another
// comes: two halves of it make none.
func TestWhatAProgramWritesIsNeverBlended(t *testing.T) {
	t.Parallel()

	for _, file := range []string{"people/alice/mail.sops.json", lock} {
		homes := house(t, "desk", "bed")
		desk, bed := homes[0], homes[1]
		desk.Write(file, five)
		desk.keeps()
		bed.hears(desk)
		desk.edits(file, "k1 = 1", "k1 = 9")
		desk.keeps()
		desk.tells(bed, shared)
		bed.one.Step = func() error {
			if !bed.holds(file, "k5 = 55") {
				bed.edits(file, "k5 = 5", "k5 = 55")
			}

			return nil
		}
		if said := bed.looks(); len(said) == 0 || said[len(said)-1].Kind != notice.Clash ||
			bed.holds(file, "k1 = 9") {
			t.Fatalf("%s is blended: %+v\n%s", file, said, bed.Read(file))
		}
	}
}

// wordy is a file with a name as long as the disk takes.
func wordy() string { return "hosts/bed/" + strings.Repeat("n", place.Longest) }

// arrives is a change of desk that bed did not hear yet: other words, a new file, and one that goes
// with its folder. It gives back the two devices as they were then, each time.
func arrives(t *testing.T) (again func() (desk, bed *home)) {
	t.Helper()

	return after(t, func(*home) {}, func(*home) {})
}

// arrivesOddly is the same change with a name as long as the disk takes, and a file that takes the
// place of a folder. Each file more is some steps more, so only the tests of the steps pay for it.
func arrivesOddly(t *testing.T) (again func() (desk, bed *home)) {
	t.Helper()

	return after(t, func(desk *home) { desk.Write(swapped+"/one", "a note\n") }, func(desk *home) {
		desk.Write(wordy(), "theirs\n")
		desk.Delete(swapped)
		desk.Write(swapped, "a file\n")
	})
}

// after is a change of desk, beside what it did before and does then.
func after(t *testing.T, before, then func(desk *home)) (again func() (desk, bed *home)) {
	t.Helper()

	homes := house(t, "desk", "bed")
	desk, bed := homes[0], homes[1]
	desk.Write("hosts/bed/old/notes", "a note\n")
	before(desk)
	desk.keeps()
	bed.hears(desk)
	bed.keeps()
	desk.edits(person, "k1 = 1", "k1 = 9")
	desk.edits(person, "k2 = 2", "k2 = 9")
	desk.Write(late, "theirs\n")
	desk.Delete("hosts/bed/old")
	then(desk)
	desk.keeps()
	back := []func(){desk.saved(t), bed.saved(t)}

	return func() (*home, *home) {
		for _, one := range back {
			one()
		}

		return desk, bed
	}
}
