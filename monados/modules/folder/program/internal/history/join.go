// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // As in history.go.
package history

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/command"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/device"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/place"
)

// Side is whose lines stay where two changes wrote the same ones.
type Side string

// Sides of a join.
const (
	// Neither leaves the lines that clash to the owner.
	Neither Side = ""
	// Ours keeps the lines of the first change.
	Ours Side = "ours"
	// Theirs keeps the lines of the second.
	Theirs Side = "theirs"
)

// meeting is two states to join, and the one that they come from: Git finds it when empty.
type meeting struct {
	base   string
	ours   string
	theirs string
	side   Side
}

// open is a version of a file that Git did not join: of the base, of ours or of theirs.
type open struct {
	mode   string
	object string
	stage  string
	file   string
	// Made is the name that Git made up for a file which stands where the other side has a folder,
	// or none.
	made string
}

// node is one input of a lock: what it takes from others, and what it is.
type node struct {
	Inputs map[string]any `json:"inputs"`
	Locked Release        `json:"locked"`
}

// Release is the monadOS that a lock names.
type Release struct {
	// Revision is its commit.
	Revision string `json:"rev"`
	// Made is when that was made, in seconds.
	Made int64 `json:"lastModified"`
}

// Out is the changes that who made a join took out, and that count after all.
type Out struct{ Changes map[string]bool }

// Void is what is taken out of a history. Gone are the changes that do not count, and Back is
// what comes back in, for each join that took it out.
type Void struct {
	Gone map[string]bool
	Back map[string]*Out
	// Parents are the ones of each change, and Place where it is in the order: after them.
	Parents map[string][]string
	Place   map[string]int
}

// remade is a history without some changes: each one that is not as it was, made again once,
// or none when nothing is left of it. Then are the same histories for who made a join.
type remade struct {
	history *History
	void    *Void
	gone    map[string]bool
	back    map[string]*Out
	done    map[string]bool
	now     map[string]string
	then    map[*Out]*remade
	joined  map[string]string
	kept    *kept
}

// kept is what was made again, by what it was made of, also by the looks before: each takes
// some 24 ms, and a thief may leave thousands to make.
type kept struct {
	made  map[string]string
	file  string
	fresh []string
}

// rewrite is a change to make on what is left of its parents, which together are onto.
type rewrite struct {
	change string
	onto   string
	from   []string
	left   []string
}

// as is a change as it is now.
func (again *remade) as(change string) string {
	if now, made := again.now[change]; made {
		return now
	}

	return change
}

// before is the parents of a join without what who made it took out, and what counts after
// all: what they did not say themselves is no word of theirs.
func (again *remade) before(ctx context.Context, join string) ([]string, error) {
	out := again.back[join]
	if out == nil {
		return again.void.Parents[join], nil
	}
	then := again.then[out]
	if then == nil {
		then = &remade{
			done: make(map[string]bool), gone: out.Changes, history: again.history,
			joined: again.joined, kept: again.kept, now: make(map[string]string),
			void: again.void,
		}
		again.then[out] = then
	}
	err := then.until(ctx, join)

	return then.left(again.void.Parents[join]), err
}

// left is what there is now of some changes.
func (again *remade) left(changes []string) []string {
	left := make([]string, 0, len(changes))
	for _, change := range changes {
		if now := again.as(change); now != "" && !slices.Contains(left, now) {
			left = append(left, now)
		}
	}

	return left
}

// one makes a change again, once all that it comes from is.
func (again *remade) one(ctx context.Context, change string) error {
	parents := again.void.Parents[change]
	left := again.left(parents)
	if !again.gone[change] && again.back[change] == nil && slices.Equal(left, parents) {
		return nil
	}
	if again.gone[change] {
		onto, err := again.together(ctx, left)
		again.now[change] = onto

		return err
	}
	from, err := again.before(ctx, change)
	if err != nil {
		return err
	}
	name := digest(slices.Concat([]string{change}, left, []string{""}, from))
	if again.now[change] = again.kept.made[name]; again.now[change] != "" {
		return nil
	}
	onto, err := again.together(ctx, left)
	if err != nil {
		return err
	}
	again.now[change], err = again.history.again(ctx, &rewrite{
		change: change, from: from, left: left, onto: onto,
	})

	return errors.Join(err, again.kept.keep(name, again.now[change]))
}

// together is some changes in one, worked out once.
func (again *remade) together(ctx context.Context, changes []string) (string, error) {
	name := strings.Join(changes, " ")
	if one, known := again.joined[name]; known {
		return one, nil
	}
	one, err := again.history.gather(ctx, changes)
	again.joined[name] = one

	return one, err
}

// until makes again a change and all that it comes from, the oldest first, but what is done.
func (again *remade) until(ctx context.Context, change string) error {
	var over []string
	for next := []string{change}; len(next) > 0; {
		one := next[len(next)-1]
		next = next[:len(next)-1]
		if !again.done[one] {
			again.done[one] = true
			over = append(over, one)
			next = append(next, again.void.Parents[one]...)
		}
	}
	slices.SortFunc(over, func(one, other string) int {
		return cmp.Compare(again.void.Place[one], again.void.Place[other])
	})
	for _, one := range over {
		if err := again.one(ctx, one); err != nil {
			return err
		}
	}

	return nil
}

func (kept *kept) flush() error {
	lines := make(map[string]string, len(kept.fresh))
	for _, name := range kept.fresh {
		lines[name] = kept.made[name]
	}
	kept.fresh = nil
	if len(lines) == 0 {
		return nil
	}

	return place.Append(kept.file, linesOf(lines))
}

// keep notes one that was made, and writes some at a time.
func (kept *kept) keep(name, change string) error {
	const some = 100

	if change == "" {
		return nil
	}
	kept.made[name] = change
	if kept.fresh = append(kept.fresh, name); len(kept.fresh) < some {
		return nil
	}

	return kept.flush()
}

// Join is the state that holds what both changes did. What clashes stays with a side, or
// is a ClashError. A device that one of them put out is out, and of two releases the newer
// stays, when both went forward.
func (history *History) Join(
	ctx context.Context,
	ours, theirs string,
	side Side,
) (string, error) {
	return history.meet(ctx, &meeting{ours: ours, side: side, theirs: theirs})
}

// Less is a state without what went from one change to the other, but where the state says more.
func (history *History) Less(ctx context.Context, state, from, until string) (string, error) {
	return history.meet(ctx, &meeting{base: from, ours: state, side: Ours, theirs: until})
}

// Without is a change made again with nothing that the void ones did: each of the others
// comes after what is left of its parents, and where it wrote over void lines its own stay.
func (history *History) Without(ctx context.Context, change string, void *Void) (string, error) {
	kept, err := history.remade(ctx)
	if err != nil {
		return "", err
	}
	again := &remade{
		back: void.Back, done: make(map[string]bool), gone: void.Gone, history: history,
		joined: make(map[string]string), kept: kept, now: make(map[string]string),
		then: make(map[*Out]*remade), void: void,
	}
	err = again.until(ctx, change)

	return again.as(change), errors.Join(err, kept.flush())
}

// again is a change made on what is left of its parents: what it did is what it holds beyond
// those from which it came.
func (history *History) again(ctx context.Context, one *rewrite) (string, error) {
	if one.onto == "" {
		return one.change, nil
	}
	base, err := history.gather(ctx, one.from)
	if err != nil {
		return "", err
	}
	tree, err := history.meet(ctx,
		&meeting{base: base, ours: one.onto, side: Theirs, theirs: one.change})
	if err != nil {
		return "", err
	}

	return history.Draft(ctx, tree, one.left...)
}

// gather is the join that Git alone makes of the parents of a change: what of them has no
// common state with the first says nothing.
func (history *History) gather(ctx context.Context, parents []string) (string, error) {
	if len(parents) == 0 {
		return "", nil
	}
	one := parents[0]
	for _, other := range parents[1:] {
		common, err := history.git.Answers(ctx, common, one, other)
		if err != nil {
			return "", err
		}
		if !common {
			continue
		}
		tree, err := history.Join(ctx, one, other, Ours)
		if err != nil {
			return "", err
		}
		if one, err = history.Draft(ctx, tree, one, other); err != nil {
			return "", err
		}
	}

	return one, nil
}

// meet is two states in one. Of a place that is a file on one side and a folder on the other, one of
// the two has all in a join. In a history that is made again both stay, the file by the name that Git
// makes up: what the owner never chose between is not to go.
func (history *History) meet(ctx context.Context, meeting *meeting) (string, error) {
	tree, opened, err := history.merge(ctx, meeting, Neither)
	if err != nil {
		return "", err
	}
	places, err := history.places(ctx, meeting, opened)
	if err != nil || len(opened)+len(places) == 0 {
		return tree, err
	}
	sides, clash := history.sides(ctx, opened)
	clash = slices.AppendSeq(slices.DeleteFunc(clash, func(file string) bool {
		return isIn(places, file)
	}), slices.Values(slices.Sorted(maps.Keys(places))))
	if len(clash) == 0 {
		return history.settle(ctx, tree, opened, sides)
	}
	if meeting.side == Neither {
		return "", &ClashError{Files: clash, Theirs: meeting.theirs}
	}

	tree, left, err := history.merge(ctx, meeting, meeting.side)
	if err != nil {
		return "", err
	}
	for _, file := range clash {
		sides[file] = meeting.side
	}
	tree, err = history.settle(ctx, tree, append(slices.DeleteFunc(opened, func(one open) bool {
		return slices.Contains(clash, one.file)
	}), left...), sides)
	if err != nil || len(places) == 0 {
		return tree, err
	}

	return history.whole(ctx, meeting, tree, left, places)
}

// merge is what Git makes of a meeting, and the files that it leaves open.
func (history *History) merge(
	ctx context.Context,
	meeting *meeting,
	side Side,
) (tree string, opened []open, err error) {
	const clashed, parts = 1, 3

	words := []string{"merge-tree", "--write-tree", "-z", "--no-messages", "-X", "no-renames"}
	if side != Neither {
		words = append(words, "-X", string(side))
	}
	if meeting.base != "" {
		words = append(words, "--merge-base="+meeting.base)
	}
	printed, err := history.git.Output(ctx, nil, append(words, meeting.ours, meeting.theirs)...)
	if ended, failed := errors.AsType[*command.EndError](err); failed && ended.Code == clashed {
		printed, err = ended.Printed, nil
	}
	if err != nil {
		return "", nil, fmt.Errorf("two changes are not joined: %w", err)
	}

	told := split(printed)
	opened = make([]open, 0, len(told))
	for _, line := range told[1:] {
		stage, file, _ := strings.Cut(line, "\t")
		read := strings.Fields(stage)
		if len(read) != parts {
			return "", nil, fmt.Errorf(strange, errTold, line)
		}
		one := open{file: meeting.place(file), mode: read[0], object: read[1], stage: read[2]}
		if one.file != file {
			one.made = file
		}
		opened = append(opened, one)
	}

	return told[0], opened, nil
}

// newer is the side whose release is the newer, when both went forward and nothing else is
// different: one that gained an input would lose it.
func (history *History) newer(ctx context.Context, base, ours, theirs string) Side {
	from, _ := history.release(ctx, base)
	here, inputs := history.release(ctx, ours)
	there, others := history.release(ctx, theirs)
	switch {
	case here <= from || there <= from || here == there || !slices.Equal(inputs, others):
		return Neither
	case here > there:
		return Ours
	default:
		return Theirs
	}
}

// release is when the monadOS that a lock names was made, or zero for a lock that names
// none, and the inputs that it locks.
func (history *History) release(
	ctx context.Context,
	object string,
) (made int64, inputs []string) {
	content, err := history.Blob(ctx, object)
	if err != nil {
		return 0, nil
	}
	names, inputs := Released(content)
	if names == nil {
		return 0, nil
	}

	return names.Made, inputs
}

// remade is what was made again and is still there: Git clears what nothing names, in time.
func (history *History) remade(ctx context.Context) (*kept, error) {
	kept := &kept{file: filepath.Join(history.place, "remade"), made: make(map[string]string)}
	made, err := pairs(kept.file)
	if err != nil || len(made) == 0 {
		return kept, err
	}
	changes := slices.Compact(slices.Sorted(maps.Values(made)))
	told, err := history.git.Output(ctx, []byte(strings.Join(changes, "\n")+"\n"), show,
		"--batch-check=%(objectname) %(objecttype)")
	if err != nil {
		return nil, fmt.Errorf("what was made again: %w", err)
	}
	there := make(map[string]bool, len(changes))
	for line := range strings.Lines(string(told)) {
		if name, isThere := strings.CutSuffix(strings.TrimSpace(line), " commit"); isThere {
			there[name] = true
		}
	}
	for name, change := range made {
		if there[change] {
			kept.made[name] = change
		}
	}

	return kept, nil
}

// rule is the side of a file that no owner has to choose: a device that is out on one side
// is out, the newer release of two that went forward stays, and what takes a change back
// takes no release back.
func (history *History) rule(ctx context.Context, opened []open, file string) Side {
	const base, ours, theirs = "1", "2", "3"

	stages := make(map[string]string)
	for _, one := range opened {
		if one.file == file {
			stages[one.stage] = one.object
		}
	}
	if file == Lock {
		return history.newer(ctx, stages[base], stages[ours], stages[theirs])
	}
	if device.Name(file) == "" {
		return Neither
	}
	if stages[ours] == "" {
		return Ours
	}
	if stages[theirs] == "" {
		return Theirs
	}

	return Neither
}

// settle is a joined tree with the version of each file of the side that stays. What stands beside a
// folder is as Git put it.
func (history *History) settle(
	ctx context.Context,
	tree string,
	opened []open,
	sides map[string]Side,
) (string, error) {
	stages := map[Side]string{Neither: "", Ours: "2", Theirs: "3"}
	entries := make([]string, 0, len(opened)+len(sides))
	for _, one := range opened {
		if one.made == "" {
			entries = append(entries, gone(len(tree), one.file))
		}
	}
	for _, one := range opened {
		if one.stage == stages[sides[one.file]] && one.made == "" {
			entries = append(entries, one.mode+" "+one.object+"\t"+one.file)
		}
	}

	return history.edit(ctx, tree, entries)
}

// sides is the side of each open file that no owner has to choose, and the others.
func (history *History) sides(
	ctx context.Context,
	opened []open,
) (sides map[string]Side, clash []string) {
	sides = make(map[string]Side)
	for _, one := range opened {
		if _, known := sides[one.file]; known {
			continue
		}
		sides[one.file] = history.rule(ctx, opened, one.file)
		if sides[one.file] == Neither {
			clash = append(clash, one.file)
		}
	}

	return sides, clash
}

// places is each place that is a file on one side and a folder on the other, which the owner chooses
// whole. Two answers, each the other way, leave Git both in what they come from, and there the file
// that one of them has is new: it would take the folder of the other with no question.
func (history *History) places(
	ctx context.Context,
	meeting *meeting,
	opened []open,
) (map[string]bool, error) {
	places := make(map[string]bool)
	if meeting.base != "" {
		return places, nil
	}
	for _, one := range opened {
		if one.made != "" {
			places[one.file] = true
		}
	}
	bases, err := history.git.Text(ctx, common, "--all", meeting.ours, meeting.theirs)
	if ended, failed := errors.AsType[*command.EndError](err); failed && ended.Code == 1 {
		return places, nil
	}
	if err != nil {
		return nil, fmt.Errorf("where two changes come from: %w", err)
	}
	from := strings.Fields(bases)
	if len(from) == 1 {
		return places, nil
	}
	now, err := history.split(ctx, meeting.ours, meeting.theirs)
	if err != nil || len(now) == 0 {
		return places, err
	}
	before, err := history.split(ctx, from...)
	maps.DeleteFunc(now, func(place string, _ bool) bool { return !before[place] })
	maps.Copy(places, now)

	return places, err
}

// split is each place that is a file in one of some states, and a folder in another.
func (history *History) split(ctx context.Context, states ...string) (map[string]bool, error) {
	files, folders := make(map[string]bool), make(map[string]bool)
	for _, state := range states {
		held, err := history.Files(ctx, state)
		if err != nil {
			return nil, err
		}
		for _, file := range held {
			files[file] = true
			for folder := path.Dir(file); folder != "." && !folders[folder]; {
				folders[folder] = true
				folder = path.Dir(folder)
			}
		}
	}
	maps.DeleteFunc(files, func(file string, _ bool) bool { return !folders[file] })

	return files, nil
}

// whole is a joined tree with some places as the side that stays has them, a file or a folder, and
// nothing else there.
func (history *History) whole(
	ctx context.Context,
	meeting *meeting,
	tree string,
	opened []open,
	places map[string]bool,
) (string, error) {
	state := meeting.ours
	if meeting.side == Theirs {
		state = meeting.theirs
	}
	held, err := history.Files(ctx, tree)
	if err != nil {
		return "", err
	}
	listed, err := history.git.Output(ctx, nil, listTree, "-r", "-z", state)
	if err != nil {
		return "", fmt.Errorf(unread, err)
	}
	var entries []string
	for _, one := range opened {
		if one.made != "" {
			entries = append(entries, gone(len(tree), one.made))
		}
	}
	for _, file := range held {
		if isIn(places, file) {
			entries = append(entries, gone(len(tree), file))
		}
	}
	for _, entry := range split(listed) {
		if _, file, _ := strings.Cut(entry, "\t"); isIn(places, file) {
			entries = append(entries, entry)
		}
	}

	return history.edit(ctx, tree, entries)
}

// isIn says whether a file is one of some places, or in one.
func isIn(places map[string]bool, file string) bool {
	for ; file != "."; file = path.Dir(file) {
		if places[file] {
			return true
		}
	}

	return false
}

// Released is the monadOS that a lock names, or none, and the inputs that it locks.
func Released(content []byte) (names *Release, inputs []string) {
	var lock struct {
		Nodes map[string]node `json:"nodes"`
		Root  string          `json:"root"`
	}

	if json.Unmarshal(content, &lock) != nil {
		return nil, nil
	}
	takes := lock.Nodes[lock.Root].Inputs
	name, isName := takes[Monad].(string)
	if !isName {
		return nil, nil
	}
	locked := lock.Nodes[name].Locked

	return &locked, slices.Sorted(maps.Keys(takes))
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

func digest(words []string) string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(strings.Join(words, " "))))
}
