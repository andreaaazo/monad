// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // As in history.go.
package history

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/command"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/place"
)

const (
	// The note is the change that a device signs over the last one it gives: who packed the
	// history, and when.
	note = "refs/monad/packed"

	inFile = "file"
	taking = "taking"
)

// ErrNote says that a pack has not the note of the device that it says it is of.
var ErrNote = errors.New("the device that it names did not sign it")

// Room is what Git may use to open what comes from outside, before anybody knows who made
// it: a small file can ask for all that a machine has.
type Room struct {
	// Largest is the size of an object, in bytes.
	Largest int64
	// Memory is in bytes.
	Memory int64
	// Time is the one of the processor.
	Time time.Duration
}

// Pack writes in a file a change that the others are given, with all that comes before it,
// under a note of this device.
func (history *History) Pack(ctx context.Context, change, file string) error {
	err := history.beside(ctx, func(git *command.Command, _ string) error {
		git = git.With("GIT_ALTERNATE_OBJECT_DIRECTORIES=" + filepath.Join(history.place, objects))
		signed, err := git.Text(ctx, record, "-S", "-m", "packed", "-p", change, change+"^{tree}")
		if err == nil {
			_, err = git.Text(ctx, moveName, note, signed)
		}
		if err == nil {
			_, err = git.Text(ctx, "bundle", "create", quiet, file, note)
		}

		return err
	})
	if err != nil {
		return fmt.Errorf("the history is not packed: %w", err)
	}

	return nil
}

// Unpack keeps, under the name of another device, what it packed in a file, and says when it
// did. The history sees nothing of the file before the note is found to be of the device
// with that key; an older state than the one that is there changes nothing.
func (history *History) Unpack(
	ctx context.Context,
	name, key, file string,
	room Room,
) (packed time.Time, err error) {
	err = history.beside(ctx, func(git *command.Command, folder string) error {
		_, openErr := room.within(git).Text(ctx, fetches(inFile, file, note, note)...)
		if openErr != nil {
			return openErr
		}
		change, when, noteErr := signed(ctx, git, folder, key)
		if noteErr != nil {
			return noteErr
		}
		packed = when
		if largeErr := bounded(ctx, git, change, room.Largest); largeErr != nil {
			return largeErr
		}

		return history.adopt(ctx, git, change, name)
	})
	if err != nil {
		return time.Time{}, fmt.Errorf("what %s packed is not taken: %w", name, err)
	}

	return packed, nil
}

// adopt takes a change of a history beside this one under the name of a device, unless what
// is there holds it. A stop waits for its end, as in follow.
func (history *History) adopt(
	ctx context.Context,
	beside *command.Command,
	change, name string,
) error {
	known, err := history.gave(ctx, name, change)
	if err == nil && !known {
		err = history.Takes(ctx)
	}
	if err != nil || known {
		return err
	}
	if _, err = beside.Text(ctx, moveName, Shared, change); err != nil {
		return err
	}
	from, err := beside.Text(ctx, parse, "--absolute-git-dir")
	if err != nil {
		return err
	}
	release, err := place.Hold(filepath.Join(history.place, taking))
	if err != nil {
		return err
	}
	_, err = history.git.Text(context.WithoutCancel(ctx),
		fetches(inFile, from, Shared, Met+name)...)

	return errors.Join(err, release())
}

// beside uses Git with a history of its own, which goes away.
func (history *History) beside(
	ctx context.Context,
	use func(git *command.Command, folder string) error,
) error {
	folder, err := os.MkdirTemp("", "beside-*")
	if err != nil {
		return fmt.Errorf("a history beside: %w", err)
	}
	git := history.git.With("GIT_DIR=" + filepath.Join(folder, pointer))
	if err = begin(ctx, git); err == nil {
		err = use(git, folder)
	}

	return errors.Join(err, os.RemoveAll(folder))
}

// gave says whether what a device gave last holds a change.
func (history *History) gave(ctx context.Context, name, change string) (bool, error) {
	tip, err := history.tip(ctx, Met+name)
	if err != nil || tip == "" {
		return false, err
	}
	has, err := history.Has(ctx, change)
	if err != nil || !has {
		return false, err
	}

	return history.Follows(ctx, tip, change)
}

// within is Git with no more than that room, and each program that it starts. It works in one
// thread: each takes room of its own, and a machine with more processors starts more.
func (room Room) within(git *command.Command) *command.Command {
	bound := *git
	bound.Name = "prlimit"
	bound.Words = append([]string{
		"--as=" + strconv.FormatInt(room.Memory, 10),
		"--cpu=" + strconv.FormatInt(int64(room.Time/time.Second), 10), "--", git.Name,
		"-c", "pack.threads=1",
	}, git.Words...)

	return &bound
}

// signed is the change that a note is about, and when the device with that key signed it.
func signed(
	ctx context.Context,
	git *command.Command,
	folder, key string,
) (change string, when time.Time, err error) {
	known := filepath.Join(folder, "known")
	err = errors.Join(os.WriteFile(known, []byte(`device namespaces="git" `+key+"\n"), ours))
	if err != nil {
		return "", when, err
	}
	is, err := git.Answers(ctx, "-c", "gpg.ssh.allowedSignersFile="+known, "verify-commit", note)
	if err == nil && !is {
		err = ErrNote
	}
	if err != nil {
		return "", when, err
	}
	said, err := git.Text(ctx, shows, shortly, "--format=%ct %P", note)
	if err != nil {
		return "", when, err
	}
	seconds, change, _ := strings.Cut(said, " ")
	since, err := strconv.ParseInt(seconds, 10, 64)
	if err != nil || strings.Contains(change, " ") || change == "" {
		return "", when, errors.Join(ErrNote, err)
	}

	return change, time.Unix(since, 0), nil
}
