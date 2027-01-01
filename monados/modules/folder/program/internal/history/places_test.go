// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,maintidx // As in join_test.go.
package history_test

import (
	"maps"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/history"
)

// TestAFileInThePlaceOfAFolderIsOneSideWhole is a folder that one made a file, while the other
// changed a part of it, beside a name that only looks like the one that Git makes up.
func TestAFileInThePlaceOfAFolderIsOneSideWhole(t *testing.T) {
	t.Parallel()

	from := meets(t, map[string]string{
		"hosts/first": "1\n", "hosts/second": "2\n", "hosts~old": "3\n", "hosts-too": "4\n",
	})
	file := from.makes(map[string]string{"hosts/first": "", "hosts/second": "", "hosts": "one\n"})
	folder := from.makes(map[string]string{"hosts/first": "1 and more\n"})
	beside := map[string]string{"hosts~old": "3\n", "hosts-too": "4\n"}
	asFile, asFolder := maps.Clone(beside), maps.Clone(beside)
	asFile["hosts"] = "one\n"
	asFolder["hosts/first"], asFolder["hosts/second"] = "1 and more\n", "2\n"
	from.clashes(file, folder, "hosts")
	from.clashes(folder, file, "hosts")
	from.gives(file, folder, history.Ours, asFile)
	from.gives(file, folder, history.Theirs, asFolder)
	from.gives(folder, file, history.Ours, asFolder)
	from.gives(folder, file, history.Theirs, asFile)
}

// TestWhatWasThereFirstHasItsPlaceAgain is a change over one that does not count, which made a file
// a folder, or a folder a file: what it took away is back in its place, what it alone wrote is
// nowhere,
// and the work of the other stays beside it, under a name that nobody has.
func TestWhatWasThereFirstHasItsPlaceAgain(t *testing.T) {
	t.Parallel()

	for _, taken := range []string{
		"", "hosts~as-a-folder", "hosts~as-a-folder/a", "hosts~as-a-file", "hosts~as-a-file/a",
	} {
		with := func(files map[string]string) map[string]string {
			files["k"] = "k\n"
			if taken != "" {
				files[taken] = "of the owner\n"
			}

			return files
		}
		folder, file := "hosts~as-a-folder/a", "hosts~as-a-file"
		if strings.HasPrefix(taken, "hosts~as-a-folder") {
			folder = "hosts~as-a-folder_1/a"
		}
		if strings.HasPrefix(taken, "hosts~as-a-file") {
			file = "hosts~as-a-file_1"
		}
		from := meets(t, with(map[string]string{"hosts": "one\n"}))
		void := from.makes(map[string]string{"hosts": "", "hosts/a": "a\n", "hosts/b": "b\n"})
		from.files = with(map[string]string{"hosts/a": "a\n", "hosts/b": "b\n"})
		mine := from.makes(map[string]string{"hosts/a": "min\n"}, void)
		mine = from.makes(map[string]string{"hosts/a": "mine\n"}, mine)
		from.is(
			from.without(mine, void),
			with(map[string]string{"hosts": "one\n", folder: "mine\n"}),
		)

		from = meets(t, with(map[string]string{"hosts/a": "a\n", "hosts/b": "b\n"}))
		void = from.makes(map[string]string{"hosts/a": "", "hosts/b": "", "hosts": "one\n"})
		from.files = with(map[string]string{"hosts": "one\n"})
		mine = from.makes(map[string]string{"hosts": "one\nmin\n"}, void)
		mine = from.makes(map[string]string{"hosts": "one\nmine\n"}, mine)
		from.is(from.without(mine, void), with(map[string]string{
			"hosts/a": "a\n", "hosts/b": "b\n", file: "one\nmine\n",
		}))
	}
}

// TestWhatIsTakenAwayComesBackUnderItsName is such a name that the owner had, which who is out took
// away
// together with the place: it is theirs again, and what came later has the next one.
func TestWhatIsTakenAwayComesBackUnderItsName(t *testing.T) {
	t.Parallel()

	from := meets(t, map[string]string{"hosts/a": "a\n", "k": "k\n"})
	owner := from.makes(map[string]string{"hosts~as-a-file": "of the owner\n"})
	other := from.makes(map[string]string{"more": "more\n"})
	void := from.makes(map[string]string{"hosts/a": "", "hosts": "one\n"}, owner)
	from.files = map[string]string{"hosts": "one\n", "k": "k\n", "more": "more\n"}
	for _, parents := range [][]string{{void}, {other, void}, {void, other}} {
		mine := from.makes(map[string]string{"hosts": "min\n"}, parents...)
		mine = from.makes(map[string]string{"hosts": "mine\n"}, mine)
		from.is(from.without(mine, void), map[string]string{
			"hosts/a": "a\n", "hosts~as-a-file": "of the owner\n",
			"hosts~as-a-file_1": "mine\n", "k": "k\n", "more": "more\n",
		})
	}
}

// TestTwoAnswersThatWhoIsOutJoinedBothStay is the file kept on one device and the folder on the
// other at
// once, and a device that chose one of the two and is out: nobody else did, so both are there.
func TestTwoAnswersThatWhoIsOutJoinedBothStay(t *testing.T) {
	t.Parallel()

	from := meets(t, map[string]string{"k": "k\n"})
	asFile := map[string]string{"hosts": "one\n"}
	asFolder := map[string]string{"hosts/a": "a\n"}
	file, folder := from.makes(asFile), from.makes(asFolder)
	one, other := from.makes(asFile, file, folder), from.makes(asFolder, folder, file)
	asFolder["hosts~as-a-folder"] = "of the owner\n"
	other = from.makes(asFolder, other)
	for _, tree := range []map[string]string{asFile, asFolder} {
		void := from.makes(tree, one, other)
		later := maps.Clone(tree)
		later["more"] = "more\n"
		from.is(from.without(from.makes(later, void), void), map[string]string{
			"hosts":                 "one\n",
			"hosts~as-a-folder_1/a": "a\n",
			"hosts~as-a-folder":     "of the owner\n",
			"k":                     "k\n",
			"more":                  "more\n",
		})
	}
}

// TestAnAnswerWritesNothingOfWhoIsOut is a file and a folder, of which somebody chose one, and the
// lines
// of who is out in the one that stays: made again, the choice holds, and those lines are nowhere.
func TestAnAnswerWritesNothingOfWhoIsOut(t *testing.T) {
	t.Parallel()

	from := meets(t, map[string]string{"k": "k\n"})
	asFolder := map[string]string{"hosts/a": "a\n"}
	withVoid := map[string]string{"hosts/a": "a\n", "hosts/b": "void\n"}
	file, folder := from.makes(map[string]string{"hosts": "one\n"}), from.makes(asFolder)
	void := from.makes(withVoid, folder)
	asFolder["k"] = "k\n"
	for _, parents := range [][]string{{file, void}, {void, file}} {
		from.is(from.without(from.makes(withVoid, parents...), void), asFolder)
	}

	void = from.makes(map[string]string{"hosts": "one\nvoid\n"}, file)
	for _, parents := range [][]string{{folder, void}, {void, folder}} {
		answer := from.makes(map[string]string{"hosts": "one\nvoid\n"}, parents...)
		from.is(from.without(answer, void), map[string]string{"hosts": "one\n", "k": "k\n"})
	}
}

// TestTwoAnswersAreMadeAgainEachAsItWas is the file kept on one device and the folder on the other
// at
// once, and then the folder on both, with the lines of who is out in it.
func TestTwoAnswersAreMadeAgainEachAsItWas(t *testing.T) {
	t.Parallel()

	from := meets(t, map[string]string{"k": "k\n"})
	withVoid := map[string]string{"hosts/a": "a\n", "hosts/b": "void\n"}
	asFile := map[string]string{"hosts": "one\n"}
	file, folder := from.makes(asFile), from.makes(map[string]string{"hosts/a": "a\n"})
	void := from.makes(withVoid, folder)
	one, other := from.makes(asFile, file, void), from.makes(withVoid, file, void)
	for _, parents := range [][]string{{one, other}, {other, one}} {
		ended := from.makes(withVoid, parents...)
		from.is(from.without(ended, void), map[string]string{"hosts/a": "a\n", "k": "k\n"})
	}
}

// TestAPlaceIsAskedOfWhateverItIs is a file against a folder where the program has rules for the
// file: none of them is for a folder.
func TestAPlaceIsAskedOfWhateverItIs(t *testing.T) {
	t.Parallel()

	for _, place := range []string{known, history.Lock, "people/alice/person.nix"} {
		from := meets(t, map[string]string{place: "{}\n", "k": "k\n"})
		from.desk.Delete(place)
		folder := from.makes(map[string]string{place: "", place + "/caffè": "1\n"})
		from.desk.Delete(place)
		file := from.makes(map[string]string{place: "{ }\n"})
		from.clashes(file, folder, place)
		from.clashes(folder, file, place)
		from.gives(folder, file, history.Theirs, map[string]string{place: "{ }\n", "k": "k\n"})
		tree, err := from.kept.Join(t.Context(), folder, file, history.Ours)
		if err != nil || from.desk.Git("show", tree+":"+place+"/caffè") != "1" {
			t.Errorf("%s: the folder is not whole: %v", place, err)
		}
	}
}

// TestAPlaceThatTwoChoseApartIsAskedAgain is a file and a folder joined twice at once, each time
// with the other side, also when one of them went on, or moved its own away: the next answer gives
// one of
// the two whole, and ends it.
func TestAPlaceThatTwoChoseApartIsAskedAgain(t *testing.T) {
	t.Parallel()

	from := meets(t, map[string]string{"k": "k\n"})
	asFile := map[string]string{"hosts": "one\n"}
	asFolder := map[string]string{"hosts/a": "a\n", "hosts/b": "b\n"}
	file, folder := from.makes(asFile), from.makes(asFolder)
	one := from.makes(asFile, file, folder)
	other := from.makes(asFolder, folder, file)
	onIt := map[string]string{"hosts/a": "a\n", "hosts/b": "b and more\n"}
	later := from.makes(onIt, other)
	moved := map[string]string{"memo": "one\n"}
	within := map[string]string{"hosts/c": "one\n"}
	onIt["k"], asFile["k"] = "k\n", "k\n"
	for _, ours := range []string{one, from.makes(moved, one), from.makes(within, one)} {
		for _, theirs := range []string{other, later} {
			from.clashes(ours, theirs, "hosts")
			from.clashes(theirs, ours, "hosts")
		}
	}
	from.gives(later, one, history.Theirs, asFile)
	from.gives(one, later, history.Theirs, onIt)
	onIt["memo"] = "one\n"
	from.gives(from.makes(moved, one), later, history.Theirs, onIt)
	delete(onIt, "memo")
	from.gives(from.makes(within, one), later, history.Theirs, onIt)
	ended := from.makes(onIt, one, later)
	from.gives(ended, one, history.Neither, onIt)
}

// TestAPlaceThatTwoAgreedOnIsNotAsked is two joins of the same two at once, each with the same
// side,
// where one of them then changed or moved it: nobody else touched it.
func TestAPlaceThatTwoAgreedOnIsNotAsked(t *testing.T) {
	t.Parallel()

	from := meets(t, map[string]string{"k": "k\n"})
	asFolder := map[string]string{"hosts/a": "a\n", "hosts/b": "b\n"}
	file, folder := from.makes(map[string]string{"hosts": "one\n"}), from.makes(asFolder)
	one, other := from.makes(asFolder, file, folder), from.makes(asFolder, folder, file)
	for _, then := range []map[string]string{
		{"hosts/a": "a\n"}, {"hosts": "one again\n"}, {"hosts/a": "a and more\n", "hosts/b": "b\n"},
	} {
		later := from.makes(then, other)
		then["k"] = "k\n"
		from.gives(one, later, history.Neither, then)
		from.gives(later, one, history.Neither, then)
	}
}

// TestAPlaceThatIsAlikeAgainIsNotAsked is one that two chose apart, before one of them made by hand
// what
// the other has.
func TestAPlaceThatIsAlikeAgainIsNotAsked(t *testing.T) {
	t.Parallel()

	from := meets(t, map[string]string{"k": "k\n"})
	asFile, asFolder := map[string]string{"hosts": "one\n"}, map[string]string{"hosts/a": "a\n"}
	file, folder := from.makes(asFile), from.makes(asFolder)
	one, other := from.makes(asFile, file, folder), from.makes(asFolder, folder, file)
	asFolder["more"] = "more\n"
	alike := from.makes(asFolder, one)
	asFolder["k"] = "k\n"
	from.gives(alike, other, history.Neither, asFolder)
	from.gives(other, alike, history.Neither, asFolder)
}

// TestANameThatGitWouldMakeUpIsTaken is a file with that very name: Git adds a number to its own,
// and
// the one that was there stays.
func TestANameThatGitWouldMakeUpIsTaken(t *testing.T) {
	t.Parallel()

	from := meets(t, map[string]string{"hosts/first": "1\n"})
	file := from.makes(map[string]string{"hosts/first": "", "hosts": "one\n"})
	beside := "hosts~" + file
	folder := from.makes(map[string]string{"hosts/first": "2\n", beside: "b\n"})
	from.clashes(file, folder, "hosts")
	from.gives(file, folder, history.Ours, map[string]string{"hosts": "one\n", beside: "b\n"})
	from.gives(file, folder, history.Theirs, map[string]string{"hosts/first": "2\n", beside: "b\n"})
}
