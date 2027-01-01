// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,maintidx // As in join_test.go.
package history_test

import (
	"maps"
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

// TestAFileBesideAFolderStaysInAHistoryMadeAgain is a change over one that does not count, which
// made a file a folder, or a folder a file: what it took away is back, what it alone wrote is not,
// and the
// work of the other stays.
func TestAFileBesideAFolderStaysInAHistoryMadeAgain(t *testing.T) {
	t.Parallel()

	from := meets(t, map[string]string{"hosts": "one\n", "k": "k\n"})
	void := from.makes(map[string]string{"hosts": "", "hosts/a": "a\n", "hosts/b": "b\n"})
	from.files = map[string]string{"hosts/a": "a\n", "hosts/b": "b\n", "k": "k\n"}
	left := from.without(from.makes(map[string]string{"hosts/a": "mine\n"}, void), void)
	from.is(left, map[string]string{"hosts/a": "mine\n", "hosts~" + from.base: "one\n", "k": "k\n"})

	from = meets(t, map[string]string{"hosts/a": "a\n", "hosts/b": "b\n", "k": "k\n"})
	void = from.makes(map[string]string{"hosts/a": "", "hosts/b": "", "hosts": "one\n"})
	from.files = map[string]string{"hosts": "one\n", "k": "k\n"}
	mine := from.makes(map[string]string{"hosts": "one\nmine\n"}, void)
	from.is(from.without(mine, void), map[string]string{
		"hosts/a": "a\n", "hosts/b": "b\n", "hosts~" + mine: "one\nmine\n", "k": "k\n",
	})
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
// with
// the other side, also when one of them went on: the next answer gives one of the two whole.
func TestAPlaceThatTwoChoseApartIsAskedAgain(t *testing.T) {
	t.Parallel()

	from := meets(t, map[string]string{"k": "k\n"})
	asFile := map[string]string{"hosts": "one\n"}
	asFolder := map[string]string{"hosts/a": "a\n", "hosts/b": "b\n"}
	file, folder := from.makes(asFile), from.makes(asFolder)
	one := from.makes(asFile, file, folder)
	other := from.makes(asFolder, folder, file)
	later := from.makes(map[string]string{"hosts/a": "a\n", "hosts/b": "b and more\n"}, other)
	for _, theirs := range []string{other, later} {
		from.clashes(one, theirs, "hosts")
		from.clashes(theirs, one, "hosts")
		from.gives(theirs, one, history.Theirs, map[string]string{"hosts": "one\n", "k": "k\n"})
	}
	from.gives(one, later, history.Theirs, map[string]string{
		"hosts/a": "a\n", "hosts/b": "b and more\n", "k": "k\n",
	})
	ended := from.makes(asFolder, one, other)
	from.gives(ended, one, history.Neither, map[string]string{
		"hosts/a": "a\n", "hosts/b": "b\n", "k": "k\n",
	})
}

// TestAPlaceThatTwoAgreedOnIsNotAsked is two joins of the same two at once, with one file, which a
// device then makes a folder: nobody else touched it.
func TestAPlaceThatTwoAgreedOnIsNotAsked(t *testing.T) {
	t.Parallel()

	from := meets(t, map[string]string{"hosts": "one\n", "k": "k\n"})
	desk, bed := from.makes(
		map[string]string{"a": "a\n"},
	), from.makes(
		map[string]string{"b": "b\n"},
	)
	both := map[string]string{"a": "a\n", "b": "b\n"}
	one, other := from.makes(both, desk, bed), from.makes(both, bed, desk)
	both["hosts"], both["hosts/a"] = "", "a\n"
	folder := from.makes(both, one)
	for _, ours := range []string{folder, other} {
		theirs := map[string]string{folder: other, other: folder}[ours]
		from.gives(ours, theirs, history.Neither, map[string]string{
			"a": "a\n", "b": "b\n", "hosts/a": "a\n", "k": "k\n",
		})
	}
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
