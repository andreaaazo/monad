// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // As in history.go.
package history

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/command"
)

// ErrLarge says that a copy holds something that no folder of machines holds.
var ErrLarge = errors.New("it is larger than a copy can be")

// copies holds the last change of each copy of a stick: nobody knows yet who made it.
const copies = "refs/copies/"

// Copied is the last change of the history that a copy of a stick packed in a file.
func (history *History) Copied(
	ctx context.Context,
	name, file string,
	largest int64,
) (string, error) {
	_, err := history.git.Text(ctx,
		fetch, quiet, noTags, noTrace, file, Shared+":"+copies+name)
	if err != nil {
		return "", fmt.Errorf("the history of a copy does not open: %w", err)
	}

	change, err := history.tip(ctx, copies+name)
	if err != nil {
		return "", err
	}

	return change, bounded(ctx, history.git, change, largest)
}

// bounded refuses a change with an object that would fill the memory once it is read: a
// small bundle can hold one of any size.
func bounded(ctx context.Context, git *command.Command, change string, largest int64) error {
	objects, err := git.Output(
		ctx,
		nil,
		"rev-list",
		"--objects",
		"--no-object-names",
		change,
	)
	if err != nil {
		return fmt.Errorf(unread, err)
	}
	sizes, err := git.Output(ctx, objects, show, "--batch-check=%(objectsize)")
	if err != nil {
		return fmt.Errorf(unread, err)
	}
	for line := range strings.Lines(string(sizes)) {
		size, readErr := strconv.ParseInt(strings.TrimSpace(line), 10, 64)
		if readErr != nil || size > largest {
			return ErrLarge
		}
	}

	return nil
}

// Day is when a change was signed, by the clock of who signed it.
func (history *History) Day(ctx context.Context, change string) (string, error) {
	return history.git.Text(ctx, logs, "-1", "--format=%cs", change)
}

// Parted is the day of the oldest change, among those that one holds too, from which another
// went on by what the first one lacks. Each is by the clock of who signed it, before they
// parted. A beginning of its own that came in since has no such day, so there is none.
func (history *History) Parted(ctx context.Context, change, from string) (string, error) {
	told, err := history.git.Text(ctx, lists, "--boundary", withParents, change, "^"+from)
	if err != nil {
		return "", fmt.Errorf(unlisted, err)
	}
	oldest := ""
	for line := range strings.Lines(told) {
		one := strings.Fields(line)
		shared, isShared := strings.CutPrefix(one[0], "-")
		if !isShared && len(one) == 1 {
			return "", nil
		}
		if !isShared {
			continue
		}
		day, dayErr := history.Day(ctx, shared)
		if dayErr != nil {
			return "", dayErr
		}
		oldest = min(day, cmp.Or(oldest, day))
	}

	return oldest, nil
}
