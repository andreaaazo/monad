// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:gosec,maintidx,wrapcheck // As in history.go.
package history

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/command"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/place"
)

const hand = "the changes by hand: %w"

// Tips is where the history was when a look began: what was judged is what is signed.
type Tips struct {
	// Shared is the last change that the others are given, or none.
	Shared string
	// Own is the last change on the branch of the owner, or none.
	Own string
	// Follows says whether Own holds Shared: not after a git reset, or an amend.
	Follows bool
}

// Holds is each file that the pattern finds in a change by hand, also one that a later
// change took away: a history keeps what it once held.
func (history *History) Holds(ctx context.Context, tips *Tips, pattern string) ([]string, error) {
	changes, err := history.after(ctx, tips)
	if err != nil {
		return nil, err
	}

	var found []string

	for _, change := range changes {
		files, searchErr := history.search(ctx, pattern, change)
		if searchErr != nil {
			return nil, searchErr
		}
		found = append(found, files...)
	}
	slices.Sort(found)

	return slices.Compact(found), nil
}

// Make signs a state of the folder and gives it to nobody yet: first each change that the
// owner wrote by hand, with their words, then the rest under the subject.
func (history *History) Make(
	ctx context.Context,
	tips *Tips,
	tree, subject string,
) (string, error) {
	last, err := history.byHand(ctx, tips)
	if err != nil {
		return "", err
	}

	return history.rest(ctx, last, tree, subject)
}

// Sign gives the others a state of the folder, as Make signs it. It moves both names in one
// step, and neither when the owner moved theirs since. The index of the owner follows, or
// nothing moves, and the folder is on the disk before its history says so.
func (history *History) Sign(
	ctx context.Context,
	tips *Tips,
	tree, subject string,
) (string, error) {
	last, err := history.Make(ctx, tips, tree, subject)
	if err != nil {
		return "", err
	}

	if failed := place.Settle(history.folder); failed != nil {
		return "", failed
	}

	none := strings.Repeat("0", len(last))
	moves := fmt.Sprintf("update %s %s %s\nupdate %s %s %s\n",
		Shared, last, cmp.Or(tips.Shared, none), owned, last, cmp.Or(tips.Own, none))
	err = history.follow(ctx, last, func(whole context.Context) error {
		_, moveErr := history.git.Output(whole, []byte(moves), moveName, input)

		return moveErr
	})
	if err != nil {
		return "", fmt.Errorf(unkept, err)
	}

	return last, nil
}

// Tips is where the history is now.
func (history *History) Tips(ctx context.Context) (*Tips, error) {
	named, err := history.named(ctx, Shared, owned)
	if err != nil {
		return nil, err
	}
	own, shared := named[owned], named[Shared]
	tips := &Tips{Own: own, Shared: shared, Follows: shared == "" || own == shared}
	if own != "" && !tips.Follows {
		tips.Follows, err = history.git.Answers(ctx, common, ancestor, shared, own)
	}

	return tips, err
}

// after is each change of the owner that the others are not given, oldest first.
func (history *History) after(ctx context.Context, tips *Tips) ([]string, error) {
	if tips.Own == "" || tips.Own == tips.Shared {
		return nil, nil
	}

	words := []string{lists, oldest, ordered, tips.Own}
	if tips.Shared != "" {
		words = append(words, "^"+tips.Shared)
	}
	listed, err := history.git.Text(ctx, words...)
	if err != nil {
		return nil, fmt.Errorf(hand, err)
	}

	return strings.Fields(listed), nil
}

// Heavy is the first change by hand that holds more than the others take, by itself or with all
// that
// came before it, and what it holds, or none: signed, it would stay in the history of each of them.
func (history *History) Heavy(ctx context.Context, tips *Tips) (change string, why, err error) {
	changes, err := history.after(ctx, tips)
	if err != nil {
		return "", nil, err
	}
	for _, one := range changes {
		why = history.Weigh(ctx, one)
		if why == nil {
			why = history.outgrows(ctx, tips.Shared, one)
		}
		if errors.Is(why, ErrMany) {
			return one, why, nil
		}
		if why != nil {
			return "", nil, why
		}
	}

	return "", nil, nil
}

// outgrows is ErrPast for a change by which the history holds more than a copy of it may, unless it
// did before: then no change is to blame.
func (history *History) outgrows(ctx context.Context, shared, change string) error {
	past, err := history.past(ctx)
	if err != nil || past > mostBytes {
		return err
	}
	changes := []string{change}
	if shared != "" {
		changes = append(changes, "^"+shared)
	}
	more, err := history.used(ctx, changes...)
	if err == nil && past+more > mostBytes {
		return ErrPast
	}

	return err
}

// byHand signs again what the owner wrote after the last change that was given. When
// they took that one away, as by git commit --amend, theirs come after it: a history is
// only added to.
func (history *History) byHand(ctx context.Context, tips *Tips) (string, error) {
	changes, err := history.after(ctx, tips)
	if err != nil {
		return "", err
	}

	last, other := tips.Shared, ""
	if !tips.Follows {
		other = tips.Shared
	}
	signed := make(map[string]string, len(changes))
	for _, change := range changes {
		if last, err = history.signAgain(ctx, change, other, signed); err != nil {
			return "", err
		}
		signed[change] = last
	}

	return last, nil
}

// follow makes the index of the owner the one of the change, if the move succeeds. It
// holds that index as Git does, by its lock, so that no commit of the owner reads it
// halfway, and a move that is refused leaves it as it was. A stop waits for its end: cut
// here, Git would leave its locks to every later look.
func (history *History) follow(
	ctx context.Context,
	change string,
	move func(whole context.Context) error,
) error {
	ctx = context.WithoutCancel(ctx)
	index := filepath.Join(history.place, indexed)

	held, err := os.OpenFile(index+locked, os.O_CREATE|os.O_EXCL|os.O_WRONLY, ours)
	if err != nil {
		return fmt.Errorf("another Git works in the folder: %w", err)
	}

	err = errors.Join(held.Close(), history.apart(func(git *command.Command, own string) error {
		_, readErr := git.Text(ctx, reads, change)
		if readErr == nil {
			readErr = os.Rename(own, index+locked)
		}

		return readErr
	}))
	if err == nil {
		err = move(ctx)
	}
	if err != nil {
		return errors.Join(err, os.Remove(index+locked))
	}

	return os.Rename(index+locked, index)
}

func (history *History) rest(ctx context.Context, last, tree, subject string) (string, error) {
	words := []string{record, "-S", "-m", subject, tree}
	if last != "" {
		same, err := history.git.Answers(ctx, differ, quiet, last, tree)
		if err != nil || same {
			return last, err
		}
		words = append(words, "-p", last)
	}
	change, err := history.git.Text(ctx, words...)
	if err != nil {
		return "", fmt.Errorf(unsigned, err)
	}

	return change, nil
}

func (history *History) search(ctx context.Context, pattern, change string) ([]string, error) {
	listed, err := history.git.Output(ctx, nil,
		"grep", "-z", names, "--extended-regexp", "-e", pattern, change)
	if ended, failed := errors.AsType[*command.EndError](err); failed && ended.Code == 1 &&
		ended.Said == "" {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf(hand, err)
	}

	files := split(listed)
	for position, file := range files {
		files[position] = strings.TrimPrefix(file, change+":")
	}

	return files, nil
}

// signAgain makes a change again, on its parents as they are now. A parent that is not
// signed again is one that was given, or gives way to the other.
func (history *History) signAgain(
	ctx context.Context,
	change, other string,
	signed map[string]string,
) (string, error) {
	const parts = 5

	said, err := history.git.Output(ctx, nil,
		shows, shortly, "--date=raw", "--format=%an%n%ae%n@%ad%n%T %P%n%B", change)
	if err != nil {
		return "", fmt.Errorf("a change by hand: %w", err)
	}

	told := strings.SplitN(string(said), "\n", parts)
	from := strings.Fields(told[3])
	words := []string{record, "-S", "-F", "-", from[0]}
	for _, parent := range from[1:] {
		words = append(words, "-p", cmp.Or(signed[parent], other, parent))
	}
	again, err := history.git.With("GIT_AUTHOR_DATE="+told[2], "GIT_AUTHOR_EMAIL="+told[1],
		"GIT_AUTHOR_NAME="+told[0]).Output(ctx, []byte(told[4]), words...)
	if err != nil {
		return "", fmt.Errorf("a change by hand is not signed: %w", err)
	}

	return strings.TrimSpace(string(again)), nil
}

func (history *History) tip(ctx context.Context, name string) (string, error) {
	named, err := history.named(ctx, name)

	return named[name], err
}

// named is the change that each of some full names has, of those that are there, asked of Git
// at once.
func (history *History) named(ctx context.Context, names ...string) (map[string]string, error) {
	told, err := history.git.Text(ctx,
		append([]string{eachRef, "--format=%(refname) %(objectname)"}, names...)...)
	if err != nil {
		return nil, fmt.Errorf("the names of the history: %w", err)
	}

	named := make(map[string]string, len(names))
	for line := range strings.Lines(told) {
		name, change, _ := strings.Cut(strings.TrimSpace(line), " ")
		named[name] = change
	}
	for _, name := range names {
		if named[name] != "" {
			continue
		}
		if unread := history.lacks(ctx, name); unread != nil {
			return nil, unread
		}
	}

	return named, nil
}

// lacks fails unless a full name was never there, or Git took it away: Git lists none that it
// cannot read, and one that the disk lost leaves its log. Either would begin again. An empty log
// is of a name that never was: Git found no room for its first line.
func (history *History) lacks(ctx context.Context, name string) error {
	misses, err := history.misses(ctx, name)
	if misses {
		log, unread := os.Stat(filepath.Join(history.place, logged, name))
		if errors.Is(unread, fs.ErrNotExist) || unread == nil && log.Size() == 0 {
			return nil
		}
		err = unread
	}
	if err == nil {
		err = errLost
	}

	return fmt.Errorf("%s does not read: %w", name, err)
}

// misses says whether a full name is not there. One that Git cannot read is no answer.
func (history *History) misses(ctx context.Context, name string) (bool, error) {
	const missing = 2

	_, err := history.git.Output(ctx, nil, "show-ref", "--exists", name)
	if ended, failed := errors.AsType[*command.EndError](err); failed && ended.Code == missing {
		return true, nil
	}

	return false, err
}
