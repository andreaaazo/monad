// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:gosec,maintidx,wrapcheck // As in history.go.
package history

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/command"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/place"
)

// Met is where the last change of each other device is, as it was last fetched.
const Met = "refs/devices/"

// arriving is the note of an arrival: its parents are the change that comes and the state that
// the folder had, and it holds the state that the folder gets.
const arriving = "refs/monad/arriving"

// offered is what the owner is shown, until they say yes to it or to something else.
const offered = "refs/monad/offered"

// Beginning is the change by whose state a device knows whom it trusted at its beginning. It
// never moves: a change that another device gives must not choose whom this one trusts.
const Beginning = "refs/monad/first"

const unlisted = "the changes of the folder: %w"

// quoted begins the line of a change that says what it quotes.
const quoted = "Quotes"

const fullHistory = "--full-history"

// Aside holds the versions of files that are for the owner alone.
const Aside = "refs/monad/aside"

// atOnce is how many signatures Git reads at once: a look that is stopped among many leaves
// less to the next.
const atOnce = 500

// ErrUnsigned is a change that nobody signed.
var ErrUnsigned = errors.New("it holds a change that nobody signed")

var errTold = errors.New("an answer of Git does not read")

// ClashError is two changes that wrote the same lines apart.
type ClashError struct {
	// Theirs is the change of the other side.
	Theirs string
	// Files are the ones that both wrote.
	Files []string
}

// Coming is a change on its way into the folder: the state that the folder had, and the one
// that it gets.
type Coming struct {
	Change, Was, Gets string
}

// Quote is what a change of ours says by the word of another device: who is in, by a change of
// that one that is not among ours yet.
type Quote struct {
	// Change is the one that says so, and Key is of who signed it.
	Change, Key string
}

// Quotes is what each change quotes, of those that do.
type Quotes map[string]Quote

// Move is a file that differs between two states: its mode in the second, and its object in
// each, none where it is not.
type Move struct {
	File, Mode, From, To string
}

// Error is what the owner reads when nobody asks them.
func (clash *ClashError) Error() string {
	return "the same lines changed apart in " + strings.Join(clash.Files, ", ")
}

// Of is the words of a change that makes this quote.
func (quote Quote) Of(subject string) string {
	return subject + "\n\n" + quoted + ": " + quote.Change + " " + quote.Key
}

// add notes a change by its line, and what follows its name there, and gives back the name.
func (quotes Quotes) add(line string) string {
	const parts = 3

	words := strings.Fields(line)
	if len(words) == parts {
		quotes[words[0]] = Quote{Change: words[1], Key: words[2]}
	}

	return words[0]
}

// Arrive notes that a change comes into the folder, before any file moves: whatever cuts
// it, the next look ends it.
func (history *History) Arrive(ctx context.Context, change, was, gets string) error {
	had, err := history.Draft(ctx, was)
	if err != nil {
		return err
	}
	note, err := history.Draft(ctx, gets, change, had)
	if err != nil {
		return err
	}

	return history.move(ctx, "update "+arriving+" "+note)
}

// Arrived gives the others the change that came, moves the branch of the owner to it unless
// they wrote by hand after our last one, and forgets the arrival, all in one step. The disk
// has the folder first: after a power cut, a history that is ahead of it would pass for a
// change that the owner took back.
func (history *History) Arrived(ctx context.Context, change string) error {
	if failed := place.Settle(history.folder); failed != nil {
		return failed
	}
	tips, err := history.Tips(ctx)
	if err != nil {
		return err
	}
	none := strings.Repeat("0", len(change))
	moves := []string{
		"update " + Shared + " " + change + " " + cmp.Or(tips.Shared, none), "delete " + arriving,
	}
	if tips.Shared != "" && tips.Own != tips.Shared {
		return history.move(ctx, moves...)
	}

	return history.follow(ctx, change, func(whole context.Context) error {
		return history.move(whole, append(moves,
			"update "+owned+" "+change+" "+cmp.Or(tips.Own, none))...)
	})
}

// Arriving is the arrival that is not whole yet, or nothing.
func (history *History) Arriving(ctx context.Context) (*Coming, error) {
	const count = 2

	note, err := history.tip(ctx, arriving)
	if err != nil || note == "" {
		return nil, err
	}
	parents, err := history.Parents(ctx, note)
	if err == nil && len(parents) != count {
		err = fmt.Errorf(strange, errTold, note)
	}
	if err != nil {
		return nil, err
	}

	return &Coming{Change: parents[0], Gets: note, Was: parents[1]}, nil
}

// Base is the last change that two others have in common, or none.
func (history *History) Base(ctx context.Context, one, other string) (string, error) {
	same, err := history.git.Answers(ctx, common, one, other)
	if err != nil || !same {
		return "", err
	}

	return history.git.Text(ctx, common, one, other)
}

// Blend is an edit joined with what comes, both made from the same lines, and whether they
// meet nowhere: with a side its lines stay where they do.
func (history *History) Blend(
	ctx context.Context,
	side Side,
	mine, base, theirs string,
) (joined []byte, whole bool, err error) {
	const wrong = 128

	words := []string{"merge-file", "--stdout", mine, base, theirs}
	if side != Neither {
		words = slices.Insert(words, 1, "--"+string(side))
	}
	joined, err = history.git.Output(ctx, nil, words...)
	if ended, failed := errors.AsType[*command.EndError](err); failed && ended.Code < wrong {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("an edit is not joined: %w", err)
	}

	return joined, true, nil
}

// Blob is what an object holds.
func (history *History) Blob(ctx context.Context, object string) ([]byte, error) {
	content, err := history.git.Output(ctx, nil, show, blob, object)
	if err != nil {
		return nil, fmt.Errorf("an object of the history: %w", err)
	}

	return content, nil
}

// Blobs is what each of some objects holds, asked of Git at once.
func (history *History) Blobs(ctx context.Context, objects []string) (map[string][]byte, error) {
	contents := make(map[string][]byte, len(objects))
	if len(objects) == 0 {
		return contents, nil
	}
	told, err := history.git.Output(ctx, []byte(strings.Join(objects, "\n")+"\n"), show, "--batch")
	if err != nil {
		return nil, fmt.Errorf("some objects of the history: %w", err)
	}
	for _, object := range objects {
		var (
			kind, name string
			size       int
		)
		line, rest, _ := bytes.Cut(told, []byte("\n"))
		if _, err = fmt.Sscan(string(line), &name, &kind, &size); err != nil ||
			name != object || size >= len(rest) {
			return nil, fmt.Errorf(strange, errTold, line)
		}
		contents[object], told = rest[:size], rest[size+1:]
	}

	return contents, nil
}

// Count is how many changes some of them hold together, less what one with a ^ before it holds.
func (history *History) Count(ctx context.Context, changes ...string) (int, error) {
	told, err := history.git.Text(ctx, append([]string{lists, "--count"}, changes...)...)
	if err != nil {
		return 0, fmt.Errorf("how many changes there are: %w", err)
	}

	return strconv.Atoi(told)
}

// Deleted is the last change that took a file away, and when, or none.
func (history *History) Deleted(
	ctx context.Context,
	change, file string,
) (deleted string, when time.Time, err error) {
	told, err := history.git.Text(ctx,
		logs, "-1", "--diff-filter=D", "--format=%H %at", change, "--", file)
	if err != nil || told == "" {
		return "", when, err
	}
	deleted, seconds, _ := strings.Cut(told, " ")
	when, err = moment(seconds)

	return deleted, when, err
}

// Differ shows how two states differ: the lines of the first with a minus, those of the
// second with a plus.
func (history *History) Differ(ctx context.Context, first, second string) (string, error) {
	shown, err := history.git.Output(ctx, nil, differ, "-r", "--patch", "--unified=1", alike,
		"--no-ext-diff", "--no-textconv", "--no-color", "--src-prefix=1/", "--dst-prefix=2/",
		first, second)
	if err != nil {
		return "", fmt.Errorf("the two versions: %w", err)
	}

	return string(shown), nil
}

// Draft makes a change that this device does not sign, for itself alone. It has no time, so
// that the same one made at each look is one object.
func (history *History) Draft(
	ctx context.Context,
	state string,
	parents ...string,
) (string, error) {
	const never = "@0 +0000"

	git := history.git.With("GIT_AUTHOR_DATE="+never, "GIT_COMMITTER_DATE="+never)
	change, err := git.Text(ctx,
		append([]string{record, "-m", "draft", state + "^{tree}"}, onTop(parents)...)...)
	if err != nil {
		return "", fmt.Errorf("a draft is not kept: %w", err)
	}

	return change, nil
}

// Ever is each version of each file that a change or one before it held.
func (history *History) Ever(
	ctx context.Context,
	change string,
) (map[string]map[string]bool, error) {
	written, _, err := history.Written(ctx, ".", change)
	if err != nil {
		return nil, err
	}

	ever := make(map[string]map[string]bool)
	for _, files := range written {
		for file, object := range files {
			if ever[file] == nil {
				ever[file] = make(map[string]bool)
			}
			ever[file][object] = true
		}
	}

	return ever, nil
}

// First is the change at Beginning: without one, what this device holds now, from here on.
func (history *History) First(ctx context.Context, shared string) (string, error) {
	begun, err := history.tip(ctx, Beginning)
	if err != nil || begun != "" || shared == "" {
		return begun, err
	}

	return shared, history.move(ctx, "update "+Beginning+" "+shared)
}

// Follows says whether a change is the other one, or comes after it. One that is not here does
// not.
func (history *History) Follows(ctx context.Context, change, before string) (bool, error) {
	follows, err := history.git.Answers(ctx, common, ancestor, before, change)
	if err == nil {
		return follows, nil
	}
	for _, one := range []string{change, before} {
		if has, hasErr := history.git.Answers(ctx, show, "-e", one); hasErr == nil && !has {
			return false, nil
		}
	}

	return false, err
}

// Keep holds a version of a file that nobody else has, for the owner to see: the ones that
// they do not take are never thrown away unread. A second version of one file has a number
// at the end of its name, which it gives back.
func (history *History) Keep(
	ctx context.Context,
	where, file string,
	content []byte,
) (string, error) {
	written, err := history.git.Output(ctx, content, "hash-object", "-w", input)
	if err != nil {
		return "", fmt.Errorf(unkept, err)
	}
	object := strings.TrimSpace(string(written))
	before, err := history.tip(ctx, where)
	if err != nil {
		return "", err
	}
	var parents []string
	held := make(map[string]string)
	if before != "" {
		parents = []string{before}
		if held, err = history.objects(ctx, before); err != nil {
			return "", err
		}
	}
	name := file
	for number := 2; held[name] != "" && held[name] != object; number++ {
		name = file + "." + strconv.Itoa(number)
	}
	if held[name] == object {
		return name, nil
	}
	tree, err := history.edit(ctx, before, []string{"100644 " + object + "\t" + name})
	if err != nil {
		return "", err
	}
	kept, err := history.Draft(ctx, tree, parents...)
	if err != nil {
		return "", err
	}

	return name, history.move(ctx, "update "+where+" "+kept)
}

// Kept is each file of which a version is held for the owner alone, and the change that
// holds them.
func (history *History) Kept(ctx context.Context) (change string, files []string, err error) {
	change, err = history.tip(ctx, Aside)
	if err != nil || change == "" {
		return "", nil, err
	}
	files, err = history.Files(ctx, change)

	return change, files, err
}

// Leave forgets an arrival that was taken out again, once the disk has the folder without it.
func (history *History) Leave(ctx context.Context) error {
	if err := place.Settle(history.folder); err != nil {
		return err
	}

	return history.move(ctx, "delete "+arriving)
}

// Offer names some states in place of the ones that it named before, or none: their owner may look
// at them for hours, and what nothing names goes in time.
func (history *History) Offer(ctx context.Context, states ...string) error {
	before, err := history.tip(ctx, offered)
	if err == nil && before != "" {
		err = history.move(ctx, "delete "+offered)
	}
	named := ""
	for _, state := range slices.DeleteFunc(states, func(state string) bool { return state == "" }) {
		if err != nil {
			return err
		}
		parents := []string{named}
		if named == "" {
			parents = nil
		}
		named, err = history.Draft(ctx, state, parents...)
	}
	if err != nil || named == "" {
		return err
	}

	return history.move(ctx, "update "+offered+" "+named)
}

// Strange is the first thing of a state that no Here gives, and why: it is no plain file, it has
// a name that Here leaves out, so that no look would show it, or one that the disk does not
// take.
func (history *History) Strange(ctx context.Context, state string) (file string, why, err error) {
	listed, err := history.git.Output(ctx, nil, listTree, "-r", "-z", state)
	if err != nil {
		return "", nil, fmt.Errorf(unread, err)
	}
	for _, entry := range split(listed) {
		_, file, _ = strings.Cut(entry, "\t")
		switch {
		case !strings.HasPrefix(entry, "100"):
			return file, ErrFile, nil
		case IsLeft(file):
			return file, ErrLeft, nil
		case !place.Fits(filepath.Join(history.folder, file)):
			return file, ErrLong, nil
		default:
		}
	}

	return "", nil, nil
}

// Weigh refuses a state that is far more than a folder, before anything else reads it: a small
// change may hold one of any size, also in folders with no file.
func (history *History) Weigh(ctx context.Context, state string) error {
	const room, size = 4 << 20, 3

	git := *history.git
	git.Ends, git.Most = true, room
	listed, err := git.Output(ctx, nil, listTree, "-r", "-t", "-l", "-z", state)
	if errors.Is(err, command.ErrMuch) {
		return ErrMany
	}
	if err != nil {
		return fmt.Errorf(unread, err)
	}
	entries, sum, most, heaviest := split(listed), 0, 0, ""
	for _, entry := range entries {
		meta, file, _ := strings.Cut(entry, "\t")
		if has, readErr := strconv.Atoi(strings.Fields(meta)[size]); readErr == nil {
			sum += has
			if has > most {
				most, heaviest = has, file
			}
		}
	}
	switch {
	case len(entries) > mostFiles:
		return ErrMany
	case sum > mostBytes:
		return fmt.Errorf(largest, ErrMany, heaviest)
	default:
		return nil
	}
}

// Moves is each file that differs between two states, those that go first.
func (history *History) Moves(ctx context.Context, from, until string) ([]Move, error) {
	const parts, mode, before, after = 5, 1, 2, 3

	told, err := history.git.Output(ctx, nil,
		differ, "-r", "-z", raw, fullName, alike, from, until)
	if err != nil {
		return nil, fmt.Errorf("what comes into the folder: %w", err)
	}

	var gone, come []Move
	for pair := range slices.Chunk(split(told), 2) {
		words := strings.Fields(strings.TrimPrefix(pair[0], ":"))
		if len(words) != parts || len(pair) == 1 {
			return nil, fmt.Errorf(strange, errTold, pair[0])
		}
		move := Move{File: pair[1], From: words[before], Mode: words[mode], To: words[after]}
		if strings.Trim(move.From, "0") == "" {
			move.From = ""
		}
		if strings.Trim(move.To, "0") == "" {
			move.To = ""
			gone = append(gone, move)
		} else {
			come = append(come, move)
		}
	}

	return slices.Concat(gone, come), nil
}

// Others is the last change that each other device gave, by its name.
func (history *History) Others(ctx context.Context) (map[string]string, error) {
	told, err := history.git.Text(ctx,
		eachRef, "--format=%(refname:lstrip=2) %(objectname)", Met)
	if err != nil {
		return nil, fmt.Errorf("what the other devices gave: %w", err)
	}

	tips := make(map[string]string)
	for line := range strings.Lines(told) {
		name, tip, _ := strings.Cut(strings.TrimSpace(line), " ")
		tips[name] = tip
	}

	return tips, nil
}

// Over is a state with the files of another one that take is true for, in place of its own.
func (history *History) Over(
	ctx context.Context,
	state, other string,
	own func(file string) bool,
	take func(file, object string) bool,
) (string, error) {
	files, err := history.Files(ctx, state)
	if err != nil {
		return "", err
	}
	listed, err := history.git.Output(ctx, nil, listTree, "-r", "-z", other)
	if err != nil {
		return "", fmt.Errorf(unread, err)
	}

	entries := make([]string, 0, len(files))
	for _, file := range files {
		if own(file) {
			entries = append(entries, gone(len(state), file))
		}
	}
	for _, entry := range split(listed) {
		const object = 2

		meta, file, _ := strings.Cut(entry, "\t")
		if take(file, strings.Fields(meta)[object]) {
			entries = append(entries, entry)
		}
	}

	return history.edit(ctx, state, entries)
}

// Parents are the changes that a change comes from.
func (history *History) Parents(ctx context.Context, change string) ([]string, error) {
	told, err := history.git.Text(ctx, lists, "--no-walk", withParents, change)
	if err != nil {
		return nil, fmt.Errorf("where a change comes from: %w", err)
	}

	return strings.Fields(told)[1:], nil
}

// Reads reads who signed the changes that one holds and the other, or none, does not, and as
// many as it may at once. It says how many are left. One that nobody signed ends it: each
// change costs who makes it a signature.
func (history *History) Reads(
	ctx context.Context,
	change, other string,
	some int,
) (left int, err error) {
	words := []string{lists, ordered, oldest, change}
	if other != "" {
		words = append(words, "^"+other)
	}
	told, err := history.git.Text(ctx, words...)
	if err != nil {
		return 0, fmt.Errorf(unlisted, err)
	}
	signs, err := pairs(history.signers())
	if err != nil {
		return 0, err
	}
	unknown := slices.DeleteFunc(strings.Fields(told), func(change string) bool {
		return signs[change] != ""
	})
	for part := range slices.Chunk(unknown[:min(some, len(unknown))], atOnce) {
		good, verifyErr := history.verify(ctx, part)
		if verifyErr != nil {
			return 0, verifyErr
		}
		if len(good) < len(part) {
			return 0, ErrUnsigned
		}
	}

	return max(0, len(unknown)-some), nil
}

// Record makes a change of a state, signed by this device, and gives it to nobody yet.
func (history *History) Record(
	ctx context.Context,
	tree, subject string,
	parents ...string,
) (string, error) {
	change, err := history.git.Text(ctx,
		append([]string{record, "-S", "-m", subject, tree}, onTop(parents)...)...)
	if err != nil {
		return "", fmt.Errorf(unsigned, err)
	}

	return change, nil
}

// Signed is how many of the changes that some hold each key signed.
func (history *History) Signed(ctx context.Context, changes ...string) (map[string]int, error) {
	told, err := history.git.Text(ctx, append([]string{lists}, changes...)...)
	if err != nil {
		return nil, fmt.Errorf(unlisted, err)
	}
	signs, err := history.Signs(ctx, strings.Fields(told))
	if err != nil {
		return nil, err
	}
	signed := make(map[string]int)
	for change := range strings.FieldsSeq(told) {
		signed[signs[change]]++
	}

	return signed, nil
}

// Signs is the fingerprint of the key that signed each of the changes, and none for one
// that nobody signed, or whose signature is of something else. A good one is read once and
// kept beside the history, a line for each: it never changes. A bad one is read again, since
// a program that was stopped looks the same.
func (history *History) Signs(ctx context.Context, changes []string) (map[string]string, error) {
	signs, err := pairs(history.signers())
	if err != nil {
		return nil, err
	}
	unknown := slices.DeleteFunc(slices.Clone(changes), func(change string) bool {
		return signs[change] != ""
	})
	for part := range slices.Chunk(unknown, atOnce) {
		good, verifyErr := history.verify(ctx, part)
		if verifyErr != nil {
			return nil, verifyErr
		}
		maps.Copy(signs, good)
	}

	return signs, nil
}

// Tree is the state of a change.
func (history *History) Tree(ctx context.Context, change string) (string, error) {
	return history.git.Text(ctx, parse, verify, change+"^{tree}")
}

// Walk is every change that the given ones hold, each after its parents, with these.
func (history *History) Walk(ctx context.Context, changes ...string) ([][]string, error) {
	told, err := history.git.Text(ctx,
		slices.Concat([]string{lists, ordered, oldest, withParents}, changes)...)
	if err != nil {
		return nil, fmt.Errorf(unlisted, err)
	}

	var walk [][]string
	for line := range strings.Lines(told) {
		walk = append(walk, strings.Fields(line))
	}

	return walk, nil
}

// When is the moment at which a change was written.
func (history *History) When(ctx context.Context, change string) (time.Time, error) {
	told, err := history.git.Text(ctx, logs, "-1", "--format=%at", change)
	if err != nil {
		return time.Time{}, fmt.Errorf("when it was written: %w", err)
	}

	return moment(told)
}

// Written is each object that a change put under a folder, by file, against its first
// parent, and an empty one for a file that it took away, or made no plain file. A change
// that wrote none is left out. With them is what each of them quotes.
func (history *History) Written(
	ctx context.Context,
	folder string,
	changes ...string,
) (written map[string]map[string]string, quotes Quotes, err error) {
	const mark, mode, object, parts = "change ", 1, 3, 5

	told, err := history.git.Output(ctx, nil, slices.Concat([]string{
		logs, "-z", fullHistory, "--diff-merges=first-parent", raw, fullName, alike,
		"--format=" + mark + "%H %(trailers:key=" + quoted + ",valueonly,unfold,separator=%x20)",
	}, changes, []string{"--", folder})...)
	if err != nil {
		return nil, nil, fmt.Errorf("what changed in %s: %w", folder, err)
	}

	written, quotes = make(map[string]map[string]string), make(Quotes)
	change, wrote := "", []string(nil)
	for _, word := range split(told) {
		if len(wrote) == parts {
			written[change][word] = ""
			if strings.HasPrefix(wrote[mode], "100") {
				written[change][word] = wrote[object]
			}
			wrote = nil

			continue
		}
		if named, begins := strings.CutPrefix(word, mark); begins {
			change = quotes.add(named)
			written[change] = make(map[string]string)

			continue
		}
		wrote = strings.Fields(word)
	}

	return written, quotes, nil
}

// Wrote is the last change to the files that one side has and the other does not, and when it
// was written. Git passes over a join that took the files of one parent whole, unless
// nothing else is left: then the join was the choice. It is none when nobody wrote them.
func (history *History) Wrote(
	ctx context.Context,
	side, other string,
	files []string,
) (change string, when time.Time, err error) {
	const written = "%H %at"

	for _, how := range []string{"--dense", fullHistory} {
		told, logErr := history.git.With("GIT_LITERAL_PATHSPECS=1").Text(ctx, slices.Concat(
			[]string{logs, "-1", ordered, "--format=" + written, how, side, "^" + other, "--"},
			files,
		)...)
		if logErr != nil {
			return "", when, fmt.Errorf("who wrote it: %w", logErr)
		}
		if told != "" {
			wrote, seconds, _ := strings.Cut(told, " ")
			when, err = moment(seconds)

			return wrote, when, err
		}
	}

	return "", when, nil
}

// edit is a state with other entries in its index.
func (history *History) edit(
	ctx context.Context,
	state string,
	entries []string,
) (string, error) {
	var tree string

	index := fmt.Append(nil, strings.Join(append(entries, ""), "\x00"))

	err := history.apart(func(git *command.Command, _ string) error {
		words := []string{reads, "--empty"}
		if state != "" {
			words = []string{reads, state}
		}
		_, err := git.Text(ctx, words...)
		if err == nil {
			_, err = git.Output(ctx, index, "update-index", "-z", "--index-info")
		}
		if err == nil {
			tree, err = git.Text(ctx, writes)
		}

		return err
	})
	if err != nil {
		return "", fmt.Errorf("a state of the folder is not made: %w", err)
	}

	return tree, nil
}

func (history *History) move(ctx context.Context, moves ...string) error {
	_, err := history.git.Output(ctx, []byte(strings.Join(moves, "\n")+"\n"), moveName, input)
	if err != nil {
		return fmt.Errorf(unkept, err)
	}

	return nil
}

// objects is the object of each file of a state.
func (history *History) objects(ctx context.Context, state string) (map[string]string, error) {
	const object = 2

	listed, err := history.git.Output(ctx, nil, listTree, "-r", "-z", state)
	if err != nil {
		return nil, fmt.Errorf(unread, err)
	}

	files := make(map[string]string)
	for _, entry := range split(listed) {
		meta, file, _ := strings.Cut(entry, "\t")
		files[file] = strings.Fields(meta)[object]
	}

	return files, nil
}

// signers is where the good signatures are kept.
func (history *History) signers() string { return filepath.Join(history.place, "signers") }

// verify asks Git who signed each of the changes, and keeps the good ones.
func (history *History) verify(
	ctx context.Context,
	changes []string,
) (map[string]string, error) {
	const parts = 3

	told, err := history.git.Output(ctx, []byte(strings.Join(changes, "\n")+"\n"),
		"-c", "gpg.ssh.allowedSignersFile=/dev/null",
		logs, "--no-walk=unsorted", input, "--format=%H %G? %GF")
	if err != nil {
		return nil, fmt.Errorf("who signed a change: %w", err)
	}

	good := make(map[string]string, len(changes))
	for line := range strings.Lines(string(told)) {
		words := strings.Fields(line)
		if len(words) == parts && slices.Contains([]string{"G", "U"}, words[1]) {
			good[words[0]] = words[2]
		}
	}

	return good, place.Append(history.signers(), linesOf(good))
}

// gone is the entry of an index that takes a file away, in a history whose names have that
// length.
func gone(length int, file string) string {
	return "0 " + strings.Repeat("0", length) + "\t" + file
}

// linesOf is a line for each pair. Each begins on a line of its own, also after one that a
// power cut left short.
func linesOf(signs map[string]string) string {
	lines := make([]string, 0, len(signs))
	for _, change := range slices.Sorted(maps.Keys(signs)) {
		lines = append(lines, "\n"+change+" "+signs[change])
	}

	return strings.Join(lines, "")
}

// onTop is how Git is told of the parents of a new change.
func onTop(parents []string) []string {
	words := make([]string, 0, len(parents)+len(parents))
	for _, parent := range parents {
		words = append(words, "-p", parent)
	}

	return words
}

// pairs is what a file keeps, two names in each line. One that a power cut left short says
// nothing.
func pairs(file string) (map[string]string, error) {
	const name, shortest = 64, 50

	content, err := os.ReadFile(file)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("what was worked out before: %w", err)
	}

	kept := make(map[string]string)
	for line := range strings.Lines(string(content)) {
		one, other, _ := strings.Cut(strings.TrimSpace(line), " ")
		if len(one) == name && (len(other) == shortest || len(other) == name) {
			kept[one] = other
		}
	}

	return kept, nil
}

// Under is the object of each plain file of a folder, in a state.
func (history *History) Under(
	ctx context.Context,
	state, folder string,
) (map[string]string, error) {
	const object = 2

	listed, err := history.git.Output(ctx, nil, listTree, "-r", "-z", state, "--", folder)
	if err != nil {
		return nil, fmt.Errorf(unread, err)
	}
	held := make(map[string]string)
	for _, entry := range split(listed) {
		meta, file, _ := strings.Cut(entry, "\t")
		if strings.HasPrefix(meta, "100") {
			held[file] = strings.Fields(meta)[object]
		}
	}

	return held, nil
}

// Version is a file of a state, or nil for none.
func (history *History) Version(ctx context.Context, state, file string) ([]byte, error) {
	files, err := history.Files(ctx, state)
	if err != nil || !slices.Contains(files, file) {
		return nil, err
	}
	content, err := history.Content(ctx, state, file)
	if content == nil {
		content = make([]byte, 0)
	}

	return content, err
}

// moment is a time of Git. Read as a number, it has no year that is too far.
func moment(seconds string) (time.Time, error) {
	since, err := strconv.ParseInt(seconds, 10, 64)

	return time.Unix(since, 0), err
}
