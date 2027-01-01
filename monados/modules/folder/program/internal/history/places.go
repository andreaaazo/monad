// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // As in history.go.
package history

import (
	"cmp"
	"context"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// What stays beside another one, which has its place, ends so: no person gives such a name.
const (
	asFile   = "~as-a-file"
	asFolder = "~as-a-folder"
)

// beside is such a name, with the one that it had, and what it is.
var beside = regexp.MustCompile(`^(.+)~as-a-(file|folder)(_\d+)?$`)

// places is the side of each place that is a file on one side and a folder on the other.
func (history *History) places(
	ctx context.Context,
	meeting *meeting,
	opened []open,
) (map[string]Side, error) {
	places := make(map[string]Side)
	if meeting.base != "" {
		return places, nil
	}
	for _, one := range opened {
		if one.made != "" {
			places[one.file] = meeting.side
		}
	}
	twice, err := history.twice(ctx, meeting)
	for _, file := range twice {
		places[file] = meeting.side
	}
	if err != nil || len(places) == 0 || meeting.like == "" {
		return places, err
	}

	return places, history.likens(ctx, meeting, places)
}

// aside is each of these entries that is a place, or in one, under a name beside it.
func (history *History) aside(
	ctx context.Context,
	entries []string,
	where string,
	states ...string,
) ([]string, error) {
	moved := slices.DeleteFunc(slices.Clone(entries), func(entry string) bool {
		_, file, _ := strings.Cut(entry, "\t")

		return len(Under([]string{file}, where)) == 0
	})
	if len(moved) == 0 {
		return nil, nil
	}
	form := asFolder
	if strings.HasSuffix(moved[0], "\t"+where) {
		form = asFile
	}
	name, err := history.free(ctx, where+form, states...)
	for place, entry := range moved {
		meta, file, _ := strings.Cut(entry, "\t")
		moved[place] = meta + "\t" + name + strings.TrimPrefix(file, where)
	}

	return moved, err
}

// besideOurs is what the other side has in each place that ours has, under a name beside it.
func (history *History) besideOurs(
	ctx context.Context,
	meeting *meeting,
	places map[string]Side,
) ([]string, error) {
	theirs, err := history.placed(ctx, meeting.theirs, places, Ours)
	if err != nil {
		return nil, err
	}
	var entries []string
	for file := range places {
		moved, movedErr := history.aside(ctx, theirs, file, meeting.ours, meeting.theirs)
		if movedErr != nil {
			return nil, movedErr
		}
		entries = append(entries, moved...)
	}

	return entries, nil
}

// free is a name, or the first one like it, that no change up to some states ever had. What those
// who
// are out took away has its name again, and a later change finds the name that one before it gave.
func (history *History) free(ctx context.Context, name string, states ...string) (string, error) {
	free := name
	for number := 1; ; number++ {
		told, err := history.git.Text(ctx, slices.Concat(
			[]string{"--literal-pathspecs", lists, "-1", "--full-history"}, states,
			[]string{"--", free},
		)...)
		if err != nil {
			return "", fmt.Errorf(unlisted, err)
		}
		if told == "" {
			return free, nil
		}
		free = fmt.Sprintf("%s_%d", name, number)
	}
}

// likens gives each place to the side that somebody took there, in a change that they made of the
// two.
func (history *History) likens(
	ctx context.Context,
	meeting *meeting,
	places map[string]Side,
) error {
	took, err := history.Files(ctx, meeting.like)
	if err != nil {
		return err
	}
	ours, err := history.Files(ctx, meeting.ours)
	for file := range places {
		places[file] = Ours
		if slices.Contains(took, file) != slices.Contains(ours, file) {
			places[file] = Theirs
		}
	}

	return err
}

// twice is each place where two went on from the same two states, a file and a folder, each with
// another one. Git has both in what they come from, and there the file of one is new: it would take
// the folder of the other with no question, also once that one moved the file away.
func (history *History) twice(ctx context.Context, meeting *meeting) ([]string, error) {
	told, err := history.git.Text(ctx, common, "--all", meeting.ours, meeting.theirs)
	from := strings.Fields(told)
	if err != nil || len(from) == 1 {
		return nil, err
	}
	before, err := history.splits(ctx, from...)
	if err != nil {
		return nil, err
	}
	var twice []string
	for states := range before {
		ours, oursErr := history.meets(ctx, meeting.ours, states)
		theirs, theirsErr := history.meets(ctx, meeting.theirs, states)
		if failed := cmp.Or(oursErr, theirsErr); failed != nil {
			return nil, failed
		}
		now, nowErr := history.splits(ctx, ours, theirs)
		if nowErr != nil {
			return nil, nowErr
		}
		twice = slices.Concat(twice, now[[2]string{ours, theirs}], now[[2]string{theirs, ours}])
	}
	if len(twice) == 0 {
		return nil, nil
	}
	changed, err := history.Changed(ctx, meeting.ours, meeting.theirs)

	return slices.DeleteFunc(twice, func(file string) bool {
		return len(Under(changed, file)) == 0
	}), err
}

// meets is the first change, up to one, that comes from both of two states.
func (history *History) meets(
	ctx context.Context,
	change string,
	states [2]string,
) (string, error) {
	var since [2][]string
	for side, state := range states {
		told, err := history.git.Text(ctx, lists, "--topo-order", "--reverse", "--ancestry-path",
			change, "^"+state)
		if err != nil {
			return "", fmt.Errorf(unlisted, err)
		}
		since[side] = strings.Fields(told)
	}
	for _, one := range since[0] {
		if slices.Contains(since[1], one) {
			return one, nil
		}
	}

	return change, nil
}

// splits is each place that is a file in one of some states and a folder in another, by the two.
func (history *History) splits(
	ctx context.Context,
	states ...string,
) (map[[2]string][]string, error) {
	files, folders := make(map[string]string), make(map[string]string)
	for _, state := range states {
		held, err := history.Files(ctx, state)
		if err != nil {
			return nil, err
		}
		for _, file := range held {
			files[file] = state
			around(file, func(folder string) { folders[folder] = state })
		}
	}
	splits := make(map[[2]string][]string)
	for file, state := range files {
		if other := folders[file]; other != "" {
			both := [2]string{state, other}
			splits[both] = append(splits[both], file)
		}
	}

	return splits, nil
}

// whole is what makes each place of a joined tree as its side has it.
func (history *History) whole(
	ctx context.Context,
	meeting *meeting,
	now *settled,
) ([]string, error) {
	if len(now.places) == 0 {
		return nil, nil
	}
	held, err := history.Files(ctx, now.tree)
	if err != nil {
		return nil, err
	}
	var entries []string
	for _, file := range held {
		if _, isIn := within(now.places, file); isIn {
			entries = append(entries, gone(len(now.tree), file))
		}
	}
	ours, err := history.placed(ctx, meeting.ours, now.places, Ours)
	if err != nil {
		return nil, err
	}
	if meeting.beside {
		theirs, theirsErr := history.besideOurs(ctx, meeting, now.places)

		return slices.Concat(entries, ours, theirs), theirsErr
	}
	theirs, err := history.placed(ctx, meeting.theirs, now.places, Theirs)

	return slices.Concat(entries, ours, theirs), err
}

// returns gives each of these places back to what was there before the changes that do not count, a
// file or a folder. What came after them, in the other form, stays beside it.
func (history *History) returns(
	ctx context.Context,
	meeting *meeting,
	tree string,
	opened []open,
) (string, error) {
	if len(opened) == 0 {
		return tree, nil
	}
	came, stage := meeting.ours, "2"
	if meeting.side == Theirs {
		came, stage = meeting.theirs, "3"
	}
	listed, err := history.git.Output(ctx, nil, listTree, "-r", "-z", tree)
	if err != nil {
		return "", fmt.Errorf(unread, err)
	}
	var entries []string
	stands := split(listed)
	for _, one := range opened {
		place := []string{one.mode + " " + one.object + "\t" + one.file}
		later := stands
		if one.stage == stage {
			place, later = nil, place
		}
		moved, movedErr := history.aside(ctx, later, one.file, came)
		if movedErr != nil {
			return "", movedErr
		}
		entries = slices.Concat(entries, moved, place)
	}

	return history.edit(ctx, tree, entries)
}

// placed is what a state holds in each place that its side has.
func (history *History) placed(
	ctx context.Context,
	state string,
	places map[string]Side,
	side Side,
) ([]string, error) {
	listed, err := history.git.Output(ctx, nil, listTree, "-r", "-z", state)
	if err != nil {
		return nil, fmt.Errorf(unread, err)
	}

	return slices.DeleteFunc(split(listed), func(entry string) bool {
		_, file, _ := strings.Cut(entry, "\t")
		stays, isIn := within(places, file)

		return !isIn || stays != side
	}), nil
}

// Under is each of some files that is one, or that stands in the folder of that name.
func Under(files []string, name string) []string {
	return slices.DeleteFunc(slices.Clone(files), func(file string) bool {
		return file != name && !strings.HasPrefix(file, name+"/")
	})
}

// place is where a file is, of which Git may have made up the name: with a folder in its place on
// the other side, it adds the change that holds it, and a number when that name is there too.
func (meeting *meeting) place(file string) string {
	for _, change := range []string{meeting.ours, meeting.theirs} {
		before, after, isMade := strings.Cut(file, "~"+change)
		if isMade && (after == "" || after[0] == '_') {
			return before
		}
	}

	return file
}

// around does something with each folder that a file is in.
func around(file string, does func(folder string)) {
	for folder := path.Dir(file); folder != "."; folder = path.Dir(folder) {
		does(folder)
	}
}

// besides is each of these names of a file, or of a folder, beside another one that has its place.
func (history *History) besides(names map[string]int) []string {
	isFolder := func(name string) bool {
		state, err := os.Stat(filepath.Join(history.folder, name))

		return err == nil && state.IsDir()
	}
	var found []string
	for name := range names {
		parts := beside.FindStringSubmatch(name)
		if parts == nil {
			continue
		}
		_, isThere := names[parts[1]]
		if isThere && isFolder(name) == (parts[2] == "folder") &&
			isFolder(name) != isFolder(parts[1]) {
			found = append(found, name)
		}
	}
	slices.Sort(found)

	return found
}

// within is the side of the place in which a file is, when it is in one.
func within(places map[string]Side, file string) (side Side, isIn bool) {
	for ; file != "." && !isIn; file = path.Dir(file) {
		side, isIn = places[file]
	}

	return side, isIn
}
