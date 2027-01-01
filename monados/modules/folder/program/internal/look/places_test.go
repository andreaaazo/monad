// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:cyclop,funlen,gocognit,goconst,maintidx // As in look_test.go.
package look_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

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

// TestWhatWasThereFirstHasItsPlaceAgain is a device that made a file a folder, or a folder a file,
// where another then wrote, twice. Once it is out, what was there has its place again, what it
// alone wrote is nowhere, and the work of the other is beside that: each terminal says so until the
// owner kept one.
func TestWhatWasThereFirstHasItsPlaceAgain(t *testing.T) {
	t.Parallel()

	for _, wasFile := range []bool{true, false} {
		homes := house(t, "desk", "bed", "thief")
		desk, bed, thief := homes[0], homes[1], homes[2]
		file := map[string]string{"notes": "one\n"}
		folder := map[string]string{"notes/a": "a\n", "notes/b": "b\n"}
		was, made, mine, beside := file, folder, "notes/a", "notes~as-a-folder"
		want := "notes=one notes~as-a-folder/a=of bed"
		if !wasFile {
			was, made, mine, beside = folder, file, "notes", "notes~as-a-file"
			want = "notes/a=a notes/b=b notes~as-a-file=of bed"
		}
		desk.writes(was)
		desk.keeps()
		bed.hears(desk)
		thief.hears(desk)
		thief.Delete("notes")
		thief.writes(made)
		thief.keeps()
		bed.hears(thief)
		bed.keeps()
		for _, words := range []string{"of me\n", "of bed\n"} {
			bed.Write(mine, words)
			bed.keeps()
		}
		desk.puts(thief)
		bed.hears(desk)
		bed.switches()
		bed.looks()
		said := bed.looks()
		desk.hears(bed)
		if held := desk.notes(); held != want || !alike(desk, bed) {
			t.Errorf("it was a file %v: desk holds %q, as bed %v", wasFile, held, alike(desk, bed))
		}
		line := "notes and '" + beside + "' had one name, one as a file and one as a folder, and " +
			"the device that chose between them is out. Keep what you need, then delete the " +
			"second or give it another name"
		if !slices.Contains(says(said), line) || !slices.Contains(says(desk.looks()), line) {
			t.Errorf("it was a file %v: bed says %q", wasFile, says(said))
		}
		bed.Delete(beside)
		if said = bed.looks(); slices.Contains(says(said), line) {
			t.Errorf("once the owner kept one bed says %q", says(said))
		}
	}
}

// TestTwoFilesOfSuchNamesSayNothing is an owner who has them with no device that is out.
func TestTwoFilesOfSuchNamesSayNothing(t *testing.T) {
	t.Parallel()

	desk := house(t, "desk")[0]
	desk.writes(map[string]string{
		"a":               "1\n",
		"a~as-a-file":     "2\n",
		"b/c":             "3\n",
		"b~as-a-folder/c": "4\n",
		"c~as-a-file":     "5\n",
	})
	desk.goes()
	if said := desk.looks(); len(said) > 0 {
		t.Errorf("desk says %+v", said)
	}
}

// TestADeviceWhoseFileBecameAFolderIsInAgain is a stolen one that put another out by a folder in
// the place of its file, and an honest one that took that, wrote beside it, or in it. Once the
// stolen one
// is out the other has its file again, where each device reads it.
func TestADeviceWhoseFileBecameAFolderIsInAgain(t *testing.T) {
	t.Parallel()

	for _, writes := range []string{"", "notes", "devices/sofa.json/mine"} {
		homes := house(t, "desk", "bed", "thief", "sofa")
		desk, bed, thief, sofa := homes[0], homes[1], homes[2], homes[3]
		want := desk.Read("devices/sofa.json")
		thief.Delete("devices/sofa.json")
		thief.Write("devices/sofa.json/evil", "evil\n")
		thief.means("sofa is a folder")
		thief.goes()
		bed.hears(thief)
		bed.goes()
		if writes != "" {
			bed.Write(writes, "of bed\n")
			bed.means("more")
			bed.goes()
		}
		if !bed.is("devices/sofa.json/evil") {
			t.Fatal("bed does not take what the stolen one says")
		}
		desk.puts(thief)
		for range 2 {
			for _, home := range []*home{bed, desk, sofa} {
				home.hears(desk, bed, sofa)
				home.goes()
			}
		}
		for _, home := range []*home{desk, bed, sofa} {
			if home.Read("devices/sofa.json") != want || !alike(desk, home) {
				t.Errorf("bed wrote %q: on %s sofa has %q", writes, home.name,
					home.Git("ls-tree", "-r", "--name-only", shared, "--", "devices"))
			}
		}
	}
}

// TestAnAnswerKeepsNothingOfWhoIsOut is an honest folder in which a device wrote more, and a file
// of its
// name: the owner keeps the folder, and another PC, which never heard of that device, puts it out.
func TestAnAnswerKeepsNothingOfWhoIsOut(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed", "thief", "sofa")
	desk, bed, thief, sofa := homes[0], homes[1], homes[2], homes[3]
	bed.Write("notes/a", "a\n")
	bed.keeps()
	thief.hears(bed)
	thief.keeps()
	thief.Write("notes/evil", "evil\n")
	thief.keeps()
	bed.hears(thief)
	bed.keeps()
	desk.Write("notes", "one file\n")
	desk.keeps()
	desk.hears(bed)
	desk.answers(desk.asked(), 2)
	desk.looks()
	desk.keeps()
	sofa.puts(thief)
	for range 2 {
		for _, home := range []*home{desk, bed, sofa} {
			home.hears(desk, bed, sofa)
			home.keeps()
		}
	}
	if held := desk.notes(); held != "notes/a=a" || !alike(desk, bed) || !alike(desk, sofa) {
		t.Errorf("desk holds %q, as bed %v, as sofa %v", held, alike(desk, bed), alike(desk, sofa))
	}
}

// TestAFileComesWhereAFolderHoldsNoFile is a folder in which the owner left another with nothing in
// it: no device hears of that, so the file takes the place, by an answer and with no question.
func TestAFileComesWhereAFolderHoldsNoFile(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed")
	desk, bed := homes[0], homes[1]
	desk.Write("notes", "one file\n")
	bed.Write("notes/first", "the first\n")
	bed.folder("notes/empty/deep")
	desk.goes()
	bed.goes()
	bed.hears(desk)
	bed.answers(bed.asked(), 2)
	bed.looks()
	if bed.Read("notes") != "one file\n" {
		t.Fatalf("the answer says %q", bed.came(bed.asked()))
	}
	bed.keeps()
	desk.hears(bed)
	desk.Delete("notes")
	desk.Write("notes/first", "the first\n")
	desk.keeps()
	bed.hears(desk)
	bed.keeps()
	bed.folder("notes/empty")
	desk.Delete("notes")
	desk.Write("notes", "one file again\n")
	desk.keeps()
	if said := bed.hears(desk); bed.Read("notes") != "one file again\n" {
		t.Errorf("with no question: %+v", said)
	}
}

// TestAFolderWithTheLinkOfABuildStays is one in the place of a file that comes, by an answer and
// with
// no question: the line names the link, and no look takes the folder apart until that is gone.
func TestAFolderWithTheLinkOfABuildStays(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed")
	desk, bed := homes[0], homes[1]
	bed.Write("notes/first", "the first\n")
	bed.keeps()
	desk.hears(bed)
	desk.keeps()
	bed.Link("/nix/store/x-result", "notes/result")
	desk.Delete("notes")
	desk.Write("notes", "one file\n")
	desk.keeps()
	want := "A change of desk is not taken yet: it has a file where notes/result is, which a " +
		"build of Nix left. Once you need it no more, take it away"
	bed.one.Step = func() error {
		if !bed.is("notes/first") {
			t.Error("the folder is taken apart")
		}

		return nil
	}
	if said := says(bed.hears(desk)); said[0] != want {
		t.Errorf("with no question bed says %q", said)
	}
	bed.Write("notes/first", "the first again\n")
	bed.goes()
	bed.looks()
	asked := bed.asked()
	bed.answers(asked, 2)
	if said := says(bed.looks()); said[0] != want || bed.came(asked) != unfit {
		t.Errorf("with an answer bed says %q, and %q of that", said, bed.came(asked))
	}
	bed.one.Step = nil
	bed.Delete("notes/result")
	bed.looks()
	bed.answers(bed.asked(), 2)
	if said := says(bed.looks()); bed.Read("notes") != "one file\n" {
		t.Errorf("once it is gone: %q", said)
	}
}

// TestOnlyWhatTheOwnerWroteIsKeptApart is a folder of three files that gives its place to a file
// while
// the owner writes in one, and took another away: the first alone is kept apart.
func TestOnlyWhatTheOwnerWroteIsKeptApart(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed")
	desk, bed := homes[0], homes[1]
	desk.writes(map[string]string{"notes/a": "a\n", "notes/b": "b\n", "notes/c": "c\n"})
	desk.keeps()
	bed.hears(desk)
	bed.keeps()
	desk.Delete("notes")
	desk.Write("notes", "one file\n")
	desk.keeps()
	bed.edits("hosts/bed/host.nix", "bed", "bed 2")
	bed.Write("notes/a", "")
	bed.Delete("notes/b")
	bed.looks()
	bed.hears(desk)
	asked := bed.asked()
	bed.answers(asked, 2)
	bed.looks()
	if apart := bed.Git("ls-tree", "-r", "--name-only", "refs/monad/aside"); apart != "notes/a" ||
		!strings.HasSuffix(bed.came(asked), ":notes/a") || bed.Read("notes") != "one file\n" {
		t.Errorf("kept apart are %q, and the answer says %q", apart, bed.came(asked))
	}
}

// TestAPlaceThatTwoChoseApartIsAskedAgain is an owner who kept the file on one device and the
// folder
// on the other at once, and then moved that file or not: both stay, and the next answer ends it.
func TestAPlaceThatTwoChoseApartIsAskedAgain(t *testing.T) {
	t.Parallel()

	for _, then := range []string{"", "memo", "notes/other"} {
		homes := house(t, "desk", "bed")
		desk, bed := homes[0], homes[1]
		desk.Write("notes", "one file\n")
		bed.Write("notes/first", "the first\n")
		desk.goes()
		bed.goes()
		desk.hears(bed)
		bed.hears(desk)
		for _, home := range homes {
			home.answers(home.asked(), 1)
			home.looks()
			home.keeps()
		}
		if then != "" {
			desk.Delete("notes")
			desk.Write(then, "one file\n")
			desk.keeps()
		}
		desk.hears(bed)
		bed.hears(desk)
		if bed.notes() != "notes/first=the first" || desk.asked() == nil || bed.asked() == nil {
			t.Fatalf("%q: bed has %q, and desk asks %+v", then, bed.notes(), desk.asked())
		}
		desk.answers(desk.asked(), 2)
		desk.looks()
		desk.keeps()
		bed.hears(desk)
		if desk.notes() != "notes/first=the first" || !alike(desk, bed) || bed.asked() != nil ||
			then == "memo" && !bed.is(then) {
			t.Errorf("%q: desk has %q, and bed asks %+v", then, desk.notes(), bed.asked())
		}
	}
}

// folder is one of the owner with nothing in it.
func (home *home) folder(name string) {
	home.tb.Helper()

	if err := os.MkdirAll(filepath.Join(home.Folder, name), 0o750); err != nil {
		home.tb.Fatal(err)
	}
}

// notes is what this home gave under that name, each with what it holds.
func (home *home) notes() string {
	home.tb.Helper()

	var held []string
	for file := range strings.FieldsSeq(home.Git("ls-tree", "-r", "--name-only", shared)) {
		if strings.HasPrefix(file, "notes") {
			held = append(held, file+"="+home.Git("show", shared+":"+file))
		}
	}

	return strings.Join(held, " ")
}

func (home *home) writes(files map[string]string) {
	home.tb.Helper()

	for file, content := range files {
		home.Write(file, content)
	}
}
