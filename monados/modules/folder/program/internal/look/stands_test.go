// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,gosec,maintidx // Names and fixtures are the specification.
package look_test

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/notice"
)

// TestJudgesWhatASwitchReads is a flake.nix that is one machine in a copy of the folder, and
// another beside what the folder alone holds.
func TestJudgesWhatASwitchReads(t *testing.T) {
	t.Parallel()

	for name, makes := range map[string]func(place string) error{
		".git":   func(string) error { return nil },
		"copied": func(place string) error { return os.WriteFile(place, nil, 0o600) },
		"empty":  func(place string) error { return os.Mkdir(place, 0o700) },
		"result": func(place string) error { return os.Symlink("/nix/store/0-system", place) },
	} {
		homes := house(t, "desk", "bed")
		desk, bed := homes[0], homes[1]
		if err := makes(filepath.Join(bed.Folder, name)); err != nil {
			t.Fatal(err)
		}
		bed.looks()
		bed.looks()
		desk.Write("flake.nix", "ASKS FOR "+name+"\n")
		desk.tells(bed, desk.signs(shared))
		said := slices.DeleteFunc(bed.looks(), func(one notice.Notice) bool {
			return one.Kind == notice.Left
		})
		if len(said) != 1 || said[0].Text != isBehind+"desk changed flake.nix"+toRead {
			t.Errorf("of one that asks for %s it says %+v", name, said)
		}
	}
}

// TestJudgesWhatASwitchBuilds is a flake.nix by which this machine says that it is the one which
// runs, and is built as another.
func TestJudgesWhatASwitchBuilds(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed")
	desk, bed := homes[0], homes[1]
	bed.looks()
	desk.Write("flake.nix", "LIES\n")
	desk.tells(bed, desk.signs(shared))
	said := bed.looks()
	if len(said) != 1 || said[0].Text != isBehind+"desk changed flake.nix"+toRead {
		t.Fatalf("it says %+v", said)
	}
	bed.switches()
	if said = bed.looks(); len(said) > 0 {
		t.Errorf("after the switch it says %+v", said)
	}
}

// TestJudgesTheFolderOnceForEachThatItWas is a folder that nobody touches, and then one where what
// Nix reads is another, with no file that the history would hold.
func TestJudgesTheFolderOnceForEachThatItWas(t *testing.T) {
	t.Parallel()

	bed := house(t, "desk", "bed")[1]
	link, file := filepath.Join(bed.Folder, "result"), filepath.Join(bed.Folder, person)
	copied := filepath.Join(bed.Folder, "copied")
	for _, one := range []struct {
		moves func() error
		name  string
		asks  int
	}{
		{name: "nothing", moves: func() error { return nil }},
		{name: "a time", asks: 1, moves: func() error {
			return still(file)
		}},
		{name: "a right", asks: 1, moves: func() error { return os.Chmod(file, 0o400) }},
		{name: "a link", asks: 1, moves: func() error {
			return errors.Join(os.Symlink("/nix/store/0-system", link),
				still(bed.Folder))
		}},
		{name: "where it leads", asks: 1, moves: func() error {
			return errors.Join(os.Remove(link), os.Symlink("/nix/store/1-system", link),
				still(bed.Folder))
		}},
		{name: "a name alone", asks: 1, moves: func() error {
			return errors.Join(os.Rename(link, link+"-2"), still(bed.Folder))
		}},
		{name: "a file", asks: 1, moves: func() error {
			return errors.Join(os.WriteFile(copied, []byte("1"), 0o600), still(copied),
				still(bed.Folder))
		}},
		{name: "its size alone", asks: 1, moves: func() error {
			return errors.Join(os.WriteFile(copied, []byte("12"), 0o600), still(copied))
		}},
	} {
		asked := bed.stand.asked
		if err := one.moves(); err != nil {
			t.Fatal(err)
		}
		bed.looks()
		bed.looks()
		if bed.stand.asked != asked+one.asks {
			t.Errorf("after %s it asks %d times", one.name, bed.stand.asked-asked)
		}
		kept, err := os.ReadFile(filepath.Join(bed.State, "looked.json"))
		if err != nil || strings.Count(string(kept), `"here `) != 1 {
			t.Errorf("after %s it keeps %s: %v", one.name, kept, err)
		}
	}
}

// TestJudgesAgainAFolderThatMoved is an owner who writes while Nix reads, and a folder that makes
// no machine.
func TestJudgesAgainAFolderThatMoved(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed")
	desk, bed := homes[0], homes[1]
	empty := filepath.Join(bed.Folder, "empty")
	bed.stand.meanwhile = func() {
		if err := os.Mkdir(empty, 0o700); err != nil && !errors.Is(err, os.ErrExist) {
			t.Error(err)
		}
	}
	err := os.Chtimes(filepath.Join(bed.Folder, person), time.Time{}, time.Unix(1, 0))
	if err != nil {
		t.Fatal(err)
	}
	asked := bed.stand.asked
	bed.looks()
	bed.looks()
	bed.looks()
	if bed.stand.asked != asked+2 {
		t.Errorf("it asks %d times", bed.stand.asked-asked)
	}

	bed.stand.meanwhile = nil
	desk.Write("flake.nix", "ASKS FOR empty OR BREAKS\n")
	desk.tells(bed, desk.signs(shared))
	said := bed.looks()
	if len(said) != 1 || said[0].Kind != notice.Broken || said[0].Text != "The folder makes no "+
		"machine as it stands here: the folder does not evaluate: why. Since the last switch "+
		"here: desk changed flake.nix. To read what changed, type in the folder: git diff "+
		"--text refs/monad/runs | less -+R -U" {
		t.Errorf("of one that breaks it says %+v", said)
	}
}

// TestSaysWhoChangedWhatCannotBeJudged is a flake.nix that changes nothing here, and then a Nix
// that says nothing of it: the switch would bring it, so the owner hears of it all the same.
func TestSaysWhoChangedWhatCannotBeJudged(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed")
	desk, bed := homes[0], homes[1]
	bed.looks()
	desk.Write("flake.nix", "{ asleep }\n")
	desk.keeps()
	if said := bed.hears(desk); len(said) > 0 {
		t.Fatalf("of what changes nothing it says %+v", said)
	}
	for _, fails := range []*bool{&bed.stand.ill, &bed.stand.offline} {
		*fails = true
		err := os.Chtimes(filepath.Join(bed.Folder, person), time.Time{}, time.Now())
		if err != nil {
			t.Fatal(err)
		}
		said := bed.looks()
		if len(said) != 1 || said[0].Kind != notice.Unjudged || !strings.HasPrefix(said[0].Text,
			"Whether this machine runs the folder cannot be told: ") ||
			!strings.HasSuffix(said[0].Text, brings+"desk changed flake.nix"+toRead) {
			t.Errorf("it says %+v", said)
		}
		*fails = false
	}
}

// TestAFaultOfThisMachineIsNoFaultOfTheFolder is a Nix that cannot work for a while: nothing is
// said of the folder, a change waits, and each is asked again at once.
func TestAFaultOfThisMachineIsNoFaultOfTheFolder(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed")
	desk, bed := homes[0], homes[1]
	if err := os.Mkdir(filepath.Join(bed.Folder, "moved"), 0o700); err != nil {
		t.Fatal(err)
	}
	bed.stand.ill = true
	if said := bed.looks(); len(said) > 0 {
		t.Errorf("of a Nix that cannot work it says %+v", said)
	}
	desk.edits(person, "k1 = 1", "k1 = 9")
	desk.keeps()
	if said := bed.hears(desk); len(said) != 1 || said[0].Kind != notice.Unjudged {
		t.Errorf("of a change that cannot be judged now it says %+v", said)
	}
	bed.stand.ill = false
	asked := bed.stand.asked
	bed.looks()
	if bed.stand.asked == asked || !bed.holds(person, "k1 = 9") {
		t.Error("it does not ask again")
	}
}

// TestWhatIsWrongIsAskedAgainAfterAnHour is a folder that makes no machine: it may have been this
// one.
func TestWhatIsWrongIsAskedAgainAfterAnHour(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed")
	desk, bed := homes[0], homes[1]
	desk.Write("flake.nix", "ASKS FOR .git OR BREAKS\n")
	desk.tells(bed, desk.signs(shared))
	bed.looks()
	asked := bed.stand.asked
	said := bed.looks()
	if len(said) != 1 || said[0].Kind != notice.Broken || bed.stand.asked != asked {
		t.Errorf("within the hour it asks again, and says %+v", said)
	}
	memory := filepath.Join(bed.State, "looked.json")
	kept, err := os.ReadFile(memory)
	if err == nil {
		kept = regexp.MustCompile(`"at":"[^"]*"`).ReplaceAll(kept,
			[]byte(`"at":"`+time.Now().Add(-2*time.Hour).Format(time.RFC3339)+`"`))
		err = os.WriteFile(memory, kept, 0o600)
	}
	if err != nil {
		t.Fatal(err)
	}
	bed.looks()
	if bed.stand.asked != asked+1 {
		t.Errorf("after an hour it asks %d times", bed.stand.asked-asked)
	}
}

// still gives a file one time, as if nobody had touched it.
func still(file string) error {
	return os.Chtimes(file, time.Time{}, time.Unix(1, 0)) //nolint:wrapcheck // It names the file.
}
