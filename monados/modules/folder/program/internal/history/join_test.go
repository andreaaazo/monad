// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:cyclop,gocognit,goconst,gosec,maintidx // Names and fixtures are the specification.
package history_test

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/history"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/trial"
)

const (
	secret = "people/alice/mail.sops.json"
	known  = "devices/bed.json"
	words  = "one\ntwo\nthree\nfour\nfive\n"
)

// pair is a state that two devices had, and what each made of it.
type pair struct {
	tb    testing.TB
	desk  *trial.Device
	kept  *history.History
	files map[string]string
	base  string
}

// alone is a change that comes from no other.
func (from *pair) alone() string {
	base := from.base
	from.base = ""
	change := from.makes(map[string]string{"notes": "a\n"})
	from.base = base

	return change
}

// clashes wants a question about these files, and the change of the other side in it.
func (from *pair) clashes(ours, theirs string, files ...string) {
	from.tb.Helper()

	_, err := from.kept.Join(from.tb.Context(), ours, theirs, history.Neither)
	clash, isClash := errors.AsType[*history.ClashError](err)
	if !isClash || clash.Theirs != theirs || !slices.Equal(clash.Files, files) {
		from.tb.Fatalf("it is no question about %v: %+v", files, err)
	}
	if said := "the same lines changed apart in " + strings.Join(files, ", "); err.Error() != said {
		from.tb.Fatalf("it says %v", err)
	}
}

// gives wants the join to hold these files, and the first state for the others.
func (from *pair) gives(ours, theirs string, side history.Side, files map[string]string) {
	from.tb.Helper()

	tree, err := from.kept.Join(from.tb.Context(), ours, theirs, side)
	if err != nil {
		from.tb.Fatalf("with %q: %v", side, err)
	}
	from.is(tree, files)
}

// is wants a state to hold these files and no other.
func (from *pair) is(state string, files map[string]string) {
	from.tb.Helper()

	held := make(map[string]string)
	for file := range strings.FieldsSeq(from.desk.Git("ls-tree", "-r", "--name-only", state)) {
		held[file] = from.desk.Git("show", state+":"+file)
	}
	for file, content := range files {
		if held[file] != strings.TrimSpace(content) {
			from.tb.Errorf("%s holds %q, not %q", file, held[file], content)
		}
		delete(held, file)
	}
	if len(held) > 0 {
		from.tb.Errorf("there is more: %v", held)
	}
}

// makes is a change that gives the files these contents, none for a file that goes.
func (from *pair) makes(files map[string]string, parents ...string) string {
	from.tb.Helper()

	from.desk.Delete("hosts")
	for file := range from.files {
		from.desk.Delete(file)
	}
	for file, content := range from.files {
		if _, changed := files[file]; !changed {
			from.desk.Write(file, content)
		}
	}
	for file, content := range files {
		if content != "" {
			from.desk.Write(file, content)
		}
	}
	tree, err := from.kept.Here(from.tb.Context())
	if err != nil {
		from.tb.Fatal(err)
	}
	if len(parents) == 0 && from.base != "" {
		parents = []string{from.base}
	}
	change, err := from.kept.Record(from.tb.Context(), tree, "x", parents...)
	if err != nil {
		from.tb.Fatal(err)
	}
	from.desk.Delete("hosts")
	for file := range files {
		from.desk.Delete(file)
	}

	return change
}

// without takes the void ones out of a change.
func (from *pair) without(change string, void ...string) string {
	from.tb.Helper()

	gone := make(map[string]bool)
	for _, one := range void {
		gone[one] = true
	}
	walk, err := from.kept.Walk(from.tb.Context(), change)
	if err != nil {
		from.tb.Fatal(err)
	}
	parents := make(map[string][]string)
	place := make(map[string]int, len(walk))
	for at, line := range walk {
		place[line[0]] = at
		parents[line[0]] = line[1:]
	}
	left, err := from.kept.Without(from.tb.Context(), change,
		&history.Void{Gone: gone, Parents: parents, Place: place})
	if err != nil {
		from.tb.Fatal(err)
	}

	return left
}

// TestACopyIsNoOtherFile is a machine made from another: a change of the first is not one
// of the copy, though they have the same words.
func TestACopyIsNoOtherFile(t *testing.T) {
	t.Parallel()

	from := meets(t, map[string]string{host: words})
	moves := from.makes(map[string]string{host: "", "hosts/sofa/host.nix": words})
	writes := from.makes(map[string]string{host: words + "six\n"})
	from.clashes(moves, writes, host)
}

// TestADeviceThatIsOutStaysOut is one put out here and written there, with no question.
func TestADeviceThatIsOutStaysOut(t *testing.T) {
	t.Parallel()

	from := meets(t, map[string]string{known: "1\n"})
	out := from.makes(map[string]string{known: ""})
	writes := from.makes(map[string]string{known: "2\n"})
	for _, side := range []history.Side{history.Neither, history.Ours, history.Theirs} {
		from.gives(out, writes, side, make(map[string]string))
		from.gives(writes, out, side, make(map[string]string))
	}
	from.clashes(writes, from.makes(map[string]string{known: "3\n"}), known)
}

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

// TestAFileThatGoesIsASideToo is a file that one took away and the other changed, beside a
// line that both wrote.
func TestAFileThatGoesIsASideToo(t *testing.T) {
	t.Parallel()

	from := meets(t, map[string]string{person: words, "notes": "a\n"})
	goes := from.makes(map[string]string{person: "desk\ntwo\nthree\nfour\nfive\n", "notes": ""})
	stays := from.makes(map[string]string{person: "bed\ntwo\nthree\nfour\nfive\n", "notes": "b\n"})
	from.clashes(goes, stays, "notes", person)
	from.gives(goes, stays, history.Ours, map[string]string{
		person: "desk\ntwo\nthree\nfour\nfive\n",
	})
	from.gives(goes, stays, history.Theirs, map[string]string{
		person: "bed\ntwo\nthree\nfour\nfive\n", "notes": "b\n",
	})
	from.gives(stays, goes, history.Ours, map[string]string{
		person: "bed\ntwo\nthree\nfour\nfive\n", "notes": "b\n",
	})
}

// TestASecretIsOfOneSideWhole is two values of one file, changed apart: its code of control
// is of all of it, so the lines of both make a file that no key opens.
func TestASecretIsOfOneSideWhole(t *testing.T) {
	t.Parallel()

	const mail = `{ "one": "%s",
  "a": 0,
  "b": 0,
  "c": 0,
  "two": "%s",
  "d": 0,
  "e": 0,
  "f": 0,
  "mac": "%s" }
`

	from := meets(t, map[string]string{secret: fmt.Sprintf(mail, "1", "1", "0")})
	mine, other := fmt.Sprintf(mail, "2", "1", "desk"), fmt.Sprintf(mail, "1", "2", "bed")
	ours := from.makes(map[string]string{secret: mine})
	theirs := from.makes(map[string]string{secret: other})
	from.clashes(ours, theirs, secret)
	from.gives(ours, theirs, history.Ours, map[string]string{secret: mine})
	from.gives(ours, theirs, history.Theirs, map[string]string{secret: other})
}

// TestKeepsEachVersionOnce is two versions of one file that gave way, and the first again.
func TestKeepsEachVersionOnce(t *testing.T) {
	t.Parallel()

	from := meets(t, map[string]string{person: words})
	for _, content := range []string{"one\n", "two\n", "one\n", "two\n"} {
		_, err := from.kept.Keep(
			t.Context(),
			history.Aside,
			person,
			[]byte(content),
		)
		if err != nil {
			t.Fatal(err)
		}
	}
	from.is(history.Aside, map[string]string{person: "one\n", person + ".2": "two\n"})
	if kept := from.desk.Git("rev-list", "--count", history.Aside); kept != "2" {
		t.Errorf("they are kept %s times", kept)
	}
}

// TestKeepsTheLinesOfOneSide is a clash on one line: with a side its lines stay, and what
// the other changed elsewhere comes in all the same.
func TestKeepsTheLinesOfOneSide(t *testing.T) {
	t.Parallel()

	from := meets(t, map[string]string{person: words})
	ours := from.makes(map[string]string{person: "desk\ntwo\nthree\nfour\nfive\n"})
	theirs := from.makes(map[string]string{person: "bed\ntwo\nthree\nfour\nFIVE\n"})
	from.clashes(ours, theirs, person)
	from.gives(ours, theirs, history.Ours, map[string]string{
		person: "desk\ntwo\nthree\nfour\nFIVE\n",
	})
	from.gives(ours, theirs, history.Theirs, map[string]string{
		person: "bed\ntwo\nthree\nfour\nFIVE\n",
	})
}

// TestTheNewerReleaseStays is two that went forward, then one that went back, one that says
// no time, one that changed something else, and two of one time.
func TestTheNewerReleaseStays(t *testing.T) {
	t.Parallel()

	from := meets(t, map[string]string{history.Lock: release(20)})
	late := map[string]string{history.Lock: release(21)}
	later := map[string]string{history.Lock: release(22)}
	ours, theirs := from.makes(late), from.makes(later)
	for _, side := range []history.Side{history.Neither, history.Ours, history.Theirs} {
		from.gives(ours, theirs, side, later)
		from.gives(theirs, ours, side, later)
	}

	back := map[string]string{history.Lock: release(19)}
	from.clashes(ours, from.makes(back), history.Lock)
	from.clashes(from.makes(back), ours, history.Lock)
	from.gives(ours, from.makes(back), history.Theirs, back)
	for _, content := range []string{
		"{ }\n", release(21) + "\n", strings.Replace(release(20), `"more": 0`, `"more": 1`, 1),
	} {
		other := from.makes(map[string]string{history.Lock: content})
		from.clashes(ours, other, history.Lock)
		from.clashes(other, ours, history.Lock)
	}
	more := strings.Replace(release(23), `"os" }`, `"os", "fonts": "f" }`, 1)
	from.clashes(ours, from.makes(map[string]string{history.Lock: more}), history.Lock)

	from = meets(t, map[string]string{person: words})
	from.gives(from.makes(late), from.makes(later), history.Neither, map[string]string{
		person: words, history.Lock: release(22),
	})
}

// TestWhatWasMadeAgainIsKept is what a look that ended leaves to the next: that one takes it
// as it is, but what Git cleared since is made again.
func TestWhatWasMadeAgainIsKept(t *testing.T) {
	t.Parallel()

	from := meets(t, map[string]string{person: words})
	evil := from.makes(map[string]string{person: words, "notes": "evil\n"})
	honest := from.makes(map[string]string{person: words, "notes": "evil\n", known: "{}"}, evil)
	left := from.without(honest, evil)
	file := filepath.Join(from.desk.State, "history", "remade")
	kept, err := os.ReadFile(file)
	if err != nil || strings.Count(string(kept), left) != 1 {
		t.Fatalf("%v: it keeps %q", err, kept)
	}
	for now, want := range map[string]string{
		evil: evil, strings.Repeat("0", len(left)): left, "cut": left,
	} {
		changed := strings.Replace(string(kept), left, now, 1)
		if err = os.WriteFile(file, []byte(changed), 0o600); err != nil {
			t.Fatal(err)
		}
		if again := from.without(honest, evil); again != want {
			t.Errorf("with %s kept it is %s, not %s", now, again, want)
		}
	}
}

// TestWhatIsVoidLeavesNoTrace takes changes out of a history: what others did beside them,
// over them, and as they did, stays.
func TestWhatIsVoidLeavesNoTrace(t *testing.T) {
	t.Parallel()

	line := func(first, last string) map[string]string {
		return map[string]string{person: first + "\ntwo\nthree\nfour\n" + last + "\n"}
	}
	from := meets(t, map[string]string{person: words})
	evil := from.makes(line("evil", "five"))
	worse := from.makes(line("worse", "five"), evil)
	honest := from.makes(line("one", "honest"))
	joined := from.makes(line("worse", "honest"), worse, honest)
	void := []string{evil, worse}
	from.is(from.without(joined, void...), line("one", "honest"))

	third := from.makes(map[string]string{person: words, "notes": "c\n"})
	three := map[string]string{person: line("worse", "honest")[person], "notes": "c\n"}
	octopus := from.makes(three, worse, honest, third)
	from.is(
		from.without(octopus, evil, worse, octopus),
		map[string]string{person: line("one", "honest")[person], "notes": "c\n"},
	)

	over := from.makes(line("mine", "five"), worse)
	from.is(from.without(over, void...), line("mine", "five"))
	also := map[string]string{person: line("evil", "five")[person], "notes": "d\n"}
	same := from.makes(also)
	both := from.makes(also, evil, same)
	from.is(from.without(both, evil), also)

	root := from.alone()
	apart := from.makes(map[string]string{person: words, "notes": "a\n"}, from.base, root)
	from.is(from.without(apart, root, apart), map[string]string{
		person: words,
	})
	if left := from.without(joined); left != joined {
		t.Errorf("with nothing void it is made again: %s", left)
	}
}

// meets gives a device a state with these files, from which two changes come.
func meets(t *testing.T, files map[string]string) *pair {
	t.Helper()

	desk := trial.New(t)
	from := &pair{desk: desk, files: files, kept: desk.History(t, "desk", "git"), tb: t}
	from.base = from.makes(files)

	return from
}

// release is a lock whose monadOS was made at that moment.
func release(made int) string {
	return fmt.Sprintf(`{ "more": 0,


  "nodes": { "root": { "inputs": { "monad": "os" } },
  "os": { "locked": { "lastModified": %d } } }, "root": "root" }
`, made)
}
