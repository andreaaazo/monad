// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // As in restore.go.
package restore

import (
	"cmp"
	"context"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/history"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/notice"
)

const (
	// Root on each machine runs what this file names.
	source = "flake.nix"
	// Sure is the one answer that takes what a server had.
	sure = "no"

	question = `The newest copy on the stick is %[1]s: %[2]s changed it on %[3]s.
%[4]s
  %[5]s
Does someone else have a PC of yours, or may they have had one since %[6]s?
The stick knows %[7]s. Think also of one that came in later, or that you sold or threw away.
Type no only if you are sure: then the one of the server is taken, with all that they wrote.
Anything else takes %[8]s: `

	apart  = "A server has another one. Each holds what the other lacks. They differ in "
	ahead  = "A server has a newer one. It changes "
	choice = "none of them, and says how to choose"
	lacks  = "What only the stick has is not in it. To see that, type the command again in an " +
		"empty folder, with this in place of the stick: "
	offline = "No server was asked whether it has a newer one. To see, type the command with the " +
		"stick alone in an empty folder: today, and before you copy this folder to the stick."
	older  = "It is older than the copy of the stick, and lacks what changed after it: "
	renews = "Its flake.lock is not the one of the stick. Before anything else take the newest " +
		"release. Type here: nix --extra-experimental-features 'nix-command flakes' flake update " +
		"monad --flake path:."
	safe  = "the copy of the stick"
	stays = `A server has changes that this one lacks. Nothing of them is taken.
To read them, type the command again in an empty folder, and answer no there: today, and ` +
		`before you copy this folder to the stick. A day after a PC with monadOS has it, your ` +
		`servers drop them.
If another PC of yours still has the folder, first type on it, with the name of the lost ` +
		`one: sudo monad-folder put-out`
)

// plain is what a machine is called. Any other name that came in may be a sentence.
var plain = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]{0,62}$`)

// trusted is the copy that is taken, when the one that was chosen came from a server. Who had a
// PC of the owner since the stick was last in may have signed a change by it, or have let in
// another: no program can tell, and each name that came in since may be one that they chose. So
// the person is asked for what only they know, and without their word the stick is taken.
func (taking *taking) trusted(
	ctx context.Context,
	stick []*copied,
	chosen *copied,
) (*copied, error) {
	before, last, err := taking.latest(ctx, stick)
	if err != nil {
		return nil, err
	}
	isOlder, err := taking.kept.Follows(ctx, before.change, chosen.change)
	if err != nil {
		return nil, err
	}
	if isOlder {
		taking.next = append(taking.next, older+before.name+".")

		return chosen, nil
	}
	instead := safe
	if !last {
		instead = choice
	}
	isSure, err := taking.sure(ctx, before, chosen, instead)
	switch {
	case err != nil:
		return nil, err
	case isSure:
		return chosen, nil
	case !last:
		taking.said = append(taking.said, "Nothing is taken of "+chosen.name+".")

		return nil, taking.apart(stick)
	}

	return before, nil
}

// sure asks, and notes what is left to do with the one of the server. It asks of the time since
// the two parted: the stick may have gone on since, from a PC that nobody else had.
func (taking *taking) sure(
	ctx context.Context,
	before, chosen *copied,
	instead string,
) (bool, error) {
	files, err := taking.kept.Changed(ctx, before.change, chosen.change)
	if err != nil || taking.Asks == nil {
		return false, err
	}
	isAhead, err := taking.kept.Follows(ctx, chosen.change, before.change)
	if err != nil {
		return false, err
	}
	how := ahead
	var next []string
	if !isAhead {
		how, next = apart, []string{lacks + before.name + "."}
	}
	if slices.Contains(files, history.Lock) {
		next = append(next, renews)
	}
	parted, err := taking.kept.Parted(ctx, chosen.change, before.change)
	if err != nil {
		return false, err
	}
	shown, err := taking.shown(ctx, before, files)
	if err != nil {
		return false, err
	}
	answer, err := taking.Asks(ctx, fmt.Sprintf(question, before.name, before.by, before.day,
		how+counted(files), shown, since(parted), strings.Join(
			slices.Compact(slices.Sorted(maps.Values(taking.known))), ", ",
		), instead))
	if err != nil || !strings.EqualFold(strings.TrimSpace(answer), sure) {
		return false, err
	}
	taking.next = next

	return true, nil
}

// leftOut notes what a server has, and the copy that is taken lacks.
func (taking *taking) leftOut(ctx context.Context, taken *copied, ones []*copied) error {
	for _, one := range ones {
		if !one.left {
			continue
		}
		holds, err := taking.kept.Follows(ctx, taken.change, one.change)
		if err != nil {
			return err
		}
		if !holds {
			taking.next = append(taking.next, stays)

			return nil
		}
	}

	return nil
}

// since is a day that the person can think of: the clock of who signed may have gone ahead.
func since(parted string) string {
	if parted == "" {
		return "the first day"
	}

	return min(parted, time.Now().Format(time.DateOnly))
}

// rank puts the file first by which root builds each machine, then the one that says from what.
func rank(file string) int {
	if place := slices.Index([]string{source, history.Lock}, file); place >= 0 {
		return place
	}

	return 2
}

func counted(files []string) string {
	if len(files) == 1 {
		return "one file:"
	}

	return strconv.Itoa(len(files)) + " files:"
}

// shown is the files as the person reads them: first the one by which root builds each machine, as
// thousands would push it off the screen. One that the stick lacks is counted alone, since who
// wrote it chose its name.
func (taking *taking) shown(
	ctx context.Context,
	before *copied,
	files []string,
) (string, error) {
	const most = 20

	known, err := taking.kept.Files(ctx, before.change)
	if err != nil {
		return "", err
	}
	names := slices.DeleteFunc(slices.Clone(files), func(file string) bool {
		return rank(file) == rank("") && !slices.Contains(known, file)
	})
	fresh := len(files) - len(names)
	slices.SortStableFunc(names, func(one, other string) int {
		return cmp.Compare(rank(one), rank(other))
	})
	lines := make([]string, 0, most)
	for _, file := range names[:min(most, len(names))] {
		lines = append(lines, notice.Shown(file))
	}
	if rest := len(names) - len(lines); rest > 0 {
		lines = append(lines, "and "+strconv.Itoa(rest)+" more")
	}
	if fresh > 0 {
		lines = append(lines, "and "+strconv.Itoa(fresh)+" that the stick lacks")
	}

	return strings.Join(lines, "\n  "), nil
}

// called is the name of a device that came in, unless it may be a sentence.
func called(name string) string {
	if !plain.MatchString(name) {
		return "a device of an odd name"
	}

	return name
}
