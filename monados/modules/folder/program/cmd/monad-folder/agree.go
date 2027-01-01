// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // As in putout.go.
package main

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/device"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/history"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/look"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/notice"
)

const (
	never = "never"

	opensThem = ": opens secrets"
	holdsThem = ": holds secrets"
	isBuilt   = ": may be installed"
	isCode    = ": whose code your machines run"
	comesIn   = ": comes in"
)

// settles agrees with the owner on one tree, which is then the folder of each device, and what the
// secrets and the servers are made of. Nothing was done to either before.
func (one *exit) settles(ctx context.Context) error {
	word := &asking{}
	word.Keys, word.Name = one.Went, one.name
	if one.Wrote || len(one.Went) > 0 {
		day, err := one.day(ctx)
		if err != nil {
			return one.stays(err)
		}
		if !day.IsZero() {
			one.since, word.Since = day.Format(time.DateOnly), day.Unix()
		}
	}
	isGiven, err := false, error(nil)
	for err == nil && !isGiven {
		if err = one.shown(ctx, word); err != nil {
			return one.stays(err)
		}
		isGiven, err = one.approves(ctx)
	}
	one.Servers = one.seen.Servers

	return err
}

// approves makes the tree that the owner saw the folder of each device, unless the folder is not
// the one that they saw any more.
func (one *exit) approves(ctx context.Context) (isGiven bool, err error) {
	err = one.tells(context.WithoutCancel(ctx), approvesWord, &approval{
		Ground: one.seen.Ground, Name: one.name, Tree: one.seen.Tree, Whole: one.since != "",
	}, &isGiven)
	if err == nil && !isGiven {
		err = one.prints("\nYour folder changed while you were reading: look again.\n")
	}

	return isGiven, err
}

// day asks since when it may have been of someone else. It is zero for never.
func (one *exit) day(ctx context.Context) (time.Time, error) {
	word, err := one.asks(ctx, "\nSince which day may someone else have had ", one.name,
		"? Type it as 2026-12-30, or never: ")
	if err != nil || word == never {
		return time.Time{}, err
	}
	day, err := time.ParseInLocation(time.DateOnly, word, time.Now().Location())
	if err != nil || day.After(time.Now()) {
		return time.Time{}, errStopped
	}

	return day, nil
}

// shown is a tree that the owner says yes to, or an error. Each file that they want as it was makes
// another one.
func (one *exit) shown(ctx context.Context, word *asking) error {
	err := one.offers(ctx, word)
	for err == nil && len(one.seen.Changed) > 0 {
		typed, failed := one.asks(ctx, one.lists()...)
		if failed != nil {
			return failed
		}
		if typed == yes {
			return one.broken()
		}
		back := one.picks(typed)
		if len(back) == 0 {
			return errStopped
		}
		word.Back = append(word.Back, back...)
		err = one.offers(ctx, word)
	}
	if err != nil {
		return err
	}

	return errors.Join(one.prints(one.same()...), one.broken())
}

// offers is the tree for what the owner said so far.
func (one *exit) offers(ctx context.Context, word *asking) error {
	if one.since != "" {
		err := one.prints("\nLooking at your folder, some minutes at most.\n")
		if err != nil {
			return err
		}
	}
	one.seen = &offer{}
	if err := one.tells(ctx, offersWord, word, one.seen); err != nil {
		return errors.Join(err, ctx.Err())
	}
	if one.seen.Tree == "" {
		return one.keyless()
	}

	return nil
}

// stays is the end of a put-out with nothing opened and no server updated, for a no and a stop.
func (one *exit) stays(err error) error {
	if !errors.Is(err, context.Canceled) && !errors.Is(err, errStopped) {
		return err
	}

	return stop("your key stays closed, and no server is updated. Once the folder is as you want ",
		"it, type again: sudo monad-folder put-out ", notice.Typed(one.name))
}

// broken is a yes to a tree of which nothing can be made, or nothing for one that is whole.
func (one *exit) broken() error {
	if one.seen.Wrong == "" {
		return nil
	}

	return stop("nothing can be made of it: ", one.seen.Wrong, ". Your key stays closed, and no ",
		"server is updated. Mend it in ", one.given.Folder, ", then type again: sudo ",
		"monad-folder put-out ", notice.Typed(one.name))
}

// keyless is a lock that nobody can trust, and no other one.
func (one *exit) keyless() error {
	return stop("flake.lock says whose code your machines run, and who had ", one.name,
		" may have written it. This machine knows none of before ", one.since,
		", and the newest monadOS does not come: ", one.seen.Renewed.Late,
		". Your key stays closed, and no server is updated. Once that is mended, type again: ",
		"sudo monad-folder put-out ", notice.Typed(one.name))
}

// same is what the owner reads of a tree with nothing to look at.
func (one *exit) same() []string {
	if one.since == "" {
		return nil
	}

	what := "\nNothing in your folder changed since "
	if one.seen.Renewed != nil {
		what = "\nNothing else in your folder changed since "
	}

	return append(one.renewed(), what, one.since, ".\n")
}

// lists is each file to look at, what decides most first, and the question.
func (one *exit) lists() []string {
	seen := one.seen
	words := append(one.renewed(), one.heads()...)
	for at, file := range one.ordered() {
		words = append(words, fmt.Sprintf("%4d  ", at+1), notice.Shown(file), decides(file))
		if slices.Contains(seen.Mine, file) {
			words = append(words, ". Only this machine has it so")
		}
		words = append(words, "\n")
	}
	if seen.WentBack {
		words = append(words, "The clock of this machine was wrong once before that day, so more ",
			"may be listed than changed since.\n")
	}
	for _, server := range seen.Moved {
		words = append(words, server.How, ". If that is not your work, have its file in devices/ ",
			"back. Else it is left to you.\n")
	}
	if seen.Wrong != "" {
		words = append(words, "Nothing can be made of it so: ", seen.Wrong, "\n")
	}
	if seen.Base == "" {
		return append(words, "Is it all as you want it? Type yes: ")
	}

	return append(words, "To see how, type in another terminal, in ", one.given.Folder,
		": git diff --text ", seen.Base[:shortest], " ", seen.Tree[:shortest],
		"\nIs it all as you want it? Type yes, or the numbers of those to have back as they were, ",
		"as 1 3: ")
}

// heads says what the list is of.
func (one *exit) heads() []string {
	switch {
	case one.since == "":
		return []string{
			"\n", one.name, " wrote these itself, and they stay. If one may be of someone else, ",
			"type no, then this again with the day:\n",
		}
	case one.seen.Base == "":
		return []string{
			"\nThis machine does not know how your folder was before ", one.since,
			". It holds these, with what you are writing: look at each.\n",
		}
	default:
		return []string{"\nChanged in your folder since ", one.since, ", by whoever:\n"}
	}
}

// ordered is each file of the list, at its number.
func (one *exit) ordered() []string {
	files := make([]string, 0, len(one.seen.Changed))
	for _, does := range []string{opensThem, holdsThem, comesIn, isCode, isBuilt} {
		for _, file := range one.seen.Changed {
			if decides(file) == does {
				files = append(files, file)
			}
		}
	}

	return files
}

// picks is the file of each number that the owner typed, or none when they typed anything else.
func (one *exit) picks(typed string) []string {
	files, picked := one.ordered(), []string(nil)
	for word := range strings.FieldsFuncSeq(typed, func(letter rune) bool {
		return letter == ' ' || letter == ','
	}) {
		at, err := strconv.Atoi(word)
		if err != nil || one.seen.Base == "" || at < 1 || at > len(files) {
			return nil
		}
		picked = append(picked, files[at-1])
	}

	return picked
}

// renewed is what became of a lock that someone else may have written.
func (one *exit) renewed() []string {
	lock := one.seen.Renewed
	if lock == nil {
		return nil
	}
	words := []string{
		"\nflake.lock says whose code your machines run. It may have changed since ", one.since,
		", and nobody can judge it by eye, so it is made again: ",
	}
	if lock.Late != "" {
		return append(
			words,
			"it is the one of before, with the monadOS ",
			released(lock),
			", as the ",
			"newest does not come: ",
			lock.Late,
			". A machine that has a newer one goes back to ",
			"that, until you update it.\n",
		)
	}
	words = append(words, "it holds the newest monadOS, ", released(lock))
	if one.seen.Base == "" {
		return append(words, ".\n")
	}
	words = append(words, ", and all else as it was")
	if slices.Contains(one.seen.Changed, "flake.nix") {
		words = append(
			words,
			". It takes that from where flake.nix says, which changed too: look at ",
			"that one first",
		)
	}

	return append(words, ".\n")
}

// released is a monadOS as its owner can find it: its commit, and the day of it.
func released(lock *look.Renewed) string {
	const short = 12

	return lock.Release.Revision[:min(short, len(lock.Release.Revision))] + " of " +
		time.Unix(lock.Release.Made, 0).Format(time.DateOnly)
}

// unsure is each server that the owner has to update by hand, by what they know of it.
func (one *exit) unsure() []string {
	names := slices.Concat(one.seen.Came, one.seen.Lost)
	for _, server := range one.seen.Moved {
		names = append(names, server.Name)
	}

	return names
}

// decides is what a file of the folder decides, for who looks at what a thief may have written.
func decides(file string) string {
	isHost, isPerson := strings.HasPrefix(file, hosts), strings.HasPrefix(file, people)

	switch {
	case isHost && strings.HasSuffix(file, "/key.pub"),
		isPerson && strings.HasSuffix(file, "/owner.pub"):
		return opensThem
	case strings.HasSuffix(file, sealed):
		return holdsThem
	case strings.HasPrefix(file, device.Folder), isPerson && strings.HasSuffix(file, person):
		return comesIn
	case file == history.Lock:
		return isCode
	default:
		return isBuilt
	}
}
