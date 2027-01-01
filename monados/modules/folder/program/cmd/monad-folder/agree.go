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
	flakeNix = "flake.nix"
	never    = "never"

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
	day := one.from
	if day.IsZero() && (one.Wrote || len(one.Went) > 0) {
		var err error
		if day, err = one.day(ctx); err != nil {
			return one.stays(err)
		}
	}
	if !day.IsZero() {
		one.since, word.Since = day.Format(time.DateOnly), day.Unix()
	}
	isGiven, err := false, error(nil)
	for err == nil && !isGiven {
		if err = one.shown(ctx, word); err != nil {
			return one.stays(err)
		}
		isGiven, err = one.approves(ctx, word)
	}
	one.Servers = one.seen.Servers

	return err
}

// approves makes the tree that the owner saw the folder of each device, unless the folder is not
// the one that they saw any more.
func (one *exit) approves(ctx context.Context, word *asking) (isGiven bool, err error) {
	said := &answer{}
	err = one.tells(context.WithoutCancel(ctx), approvesWord, &approval{
		Ground: one.seen.Ground, Back: word.Back, Name: one.name, Tree: one.seen.Tree,
		Whole: one.since != "",
	}, said)
	switch {
	case err != nil || said.IsGiven:
	case len(said.By) == 0:
		err = one.prints("\nYour folder changed while you were reading: look again.\n")
	default:
		err = one.prints(
			"\nYour folder changed while you were reading, by ",
			strings.Join(
				said.By,
				", ",
			),
			": look again. What may be in other hands goes out first: ",
			"type no, then sudo monad-folder put-out <name>.\n",
		)
	}

	return said.IsGiven, err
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
	for err == nil && len(one.seen.Changed)+len(one.seen.Goes)+len(one.seen.Stays)+
		len(one.seen.Holders) > 0 {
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

	return one.sees()
}

// sees says that there is nothing to look at, and is a stop when nobody read it, unless nothing can
// be made of the tree: that is why it ends.
func (one *exit) sees() error {
	err := errors.Join(one.prints(one.same()...), one.broken())
	if err == nil && len(one.lost) > 0 {
		return context.Canceled
	}

	return err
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

	return stop("your key stays closed, and no server is updated. ", one.stillThen(), "Once the ",
		"folder is as you want it, type again: sudo monad-folder put-out ", notice.Typed(one.name))
}

// broken is a yes to a tree of which nothing can be made, or nothing for one that is whole.
func (one *exit) broken() error {
	if one.seen.Wrong == "" {
		return nil
	}

	again := thenAgain
	if one.since == "" {
		again = ", or say the day if someone else may have had it. Type again: sudo monad-folder " +
			"put-out "
	}

	return stop("nothing can be made of it: ", one.seen.Wrong, ". Your key stays closed, and no ",
		"server is updated. ", one.stillThen(), "Mend it in ", one.given.Folder, again,
		notice.Typed(one.name))
}

// keyless is a lock that nobody can trust, and no other one.
func (one *exit) keyless() error {
	return stop("flake.lock says whose code your machines run, and who had ", one.name,
		" may have written it. This machine knows none of before ", one.since,
		", and the newest monadOS does not come: ", one.seen.Renewed.Late,
		". Your key stays closed, and no server is updated. ", one.stillThen(), "Once that is ",
		"mended, type again: sudo monad-folder put-out ", notice.Typed(one.name))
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
	words = append(words, one.files()...)
	if seen.WentBack {
		words = append(words, "The clock of this machine was wrong once before that day, so more ",
			"may be listed than changed since.\n")
	}
	words = append(words, one.keyed()...)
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
		": git diff --text ", seen.Base[:shortest], " ", seen.Tree[:shortest], look.Less,
		"\nIs it all as you want it? Type yes, or the numbers of those to have back as they were, ",
		"as 1 3-5: ")
}

// heads says what the list is of.
func (one *exit) heads() []string {
	switch {
	case len(one.seen.Changed) == 0:
		return []string{"\n"}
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

// keyed names each key of SSH that the owner did not, and that the device had as well.
func (one *exit) keyed() []string {
	var words []string
	if goes := one.seen.Goes; len(goes) > 0 {
		words = append(words, "These go too, each the same SSH key as one of ", one.name, ": ",
			strings.Join(goes, ", "), ". What else holds it enters no more.\n")
	}
	if missing := one.seen.Missing; len(missing) > 0 {
		words = append(words, "These SSH keys were there before ", one.since, ", and are no more: ",
			strings.Join(missing, ", "), ". To have one back, type the number of the file of its ",
			"person.\n")
	}
	holders := alone(slices.DeleteFunc(slices.Clone(one.seen.Holders), func(file string) bool {
		return slices.Contains(one.seen.Changed, file)
	}))
	if len(holders) > 0 {
		words = append(words, "These stay, each with a key of ", one.name, ": ",
			strings.Join(holders, ", "), ". If one is none of yours, type no, then put it out ",
			"as well.\n")
	}
	if stays := one.seen.Stays; len(stays) > 0 {
		words = append(words, "These stay, each the same SSH key as one that ", one.name, " had: ",
			strings.Join(stays, ", "), ". If one is none of yours, have its file back, or type no ",
			"and take it out.\n")
	}

	return words
}

// files is each file of the list at its number. A thief may have written thousands: of each kind
// the
// first ones are enough to ask.
func (one *exit) files() []string {
	const most = 20

	var words []string
	number := 0
	for _, does := range kinds() {
		files := one.ofKind(does)
		for place, file := range files[:min(most, len(files))] {
			words = append(words, fmt.Sprintf("%4d  ", number+place+1), notice.Shown(file), does,
				one.marks(file), "\n")
		}
		number += len(files)
		if len(files) > most {
			words = append(words, fmt.Sprintf("      and %d more, up to %d%s\n",
				len(files)-most, number, does))
		}
	}

	return words
}

// marks says more of a file of the list.
func (one *exit) marks(file string) string {
	said := ""
	if slices.Contains(one.seen.Mine, file) {
		said += ". Only this machine has it so"
	}
	if slices.Contains(one.seen.Holders, file) {
		said += ". It holds a key that " + one.name + " had"
	}

	return said
}

// ofKind is each file of the list that does one thing.
func (one *exit) ofKind(does string) []string {
	return slices.DeleteFunc(slices.Clone([]string(one.seen.Changed)), func(file string) bool {
		return decides(file) != does
	})
}

// picks is the file of each number that the owner typed, or none when they typed anything else.
func (one *exit) picks(typed string) []string {
	files, picked := make([]string, 0, len(one.seen.Changed)), []string(nil)
	for _, does := range kinds() {
		files = append(files, one.ofKind(does)...)
	}
	for word := range strings.FieldsFuncSeq(typed, func(letter rune) bool {
		return letter == ' ' || letter == ','
	}) {
		first, last, isRange := strings.Cut(word, "-")
		if !isRange {
			last = first
		}
		from, err := strconv.Atoi(first)
		until, lastErr := strconv.Atoi(last)
		if errors.Join(err, lastErr) != nil || one.seen.Base == "" || from < 1 || until < from ||
			until > len(files) {
			return nil
		}
		picked = append(picked, files[from-1:until]...)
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
	if slices.Contains(one.seen.Changed, flakeNix) {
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

// kinds are what a file decides, what decides most first.
func kinds() []string { return []string{isCode, opensThem, holdsThem, comesIn, isBuilt} }

// decides is what a file of the folder decides, for who looks at what a thief may have written.
func decides(file string) string {
	isHost, isPerson := strings.HasPrefix(file, hosts), strings.HasPrefix(file, people)

	switch {
	case file == history.Lock, file == flakeNix:
		return isCode
	case isHost && strings.HasSuffix(file, "/key.pub"),
		isPerson && strings.HasSuffix(file, "/owner.pub"):
		return opensThem
	case strings.HasSuffix(file, sealed):
		return holdsThem
	case strings.HasPrefix(file, device.Folder), isPerson && strings.HasSuffix(file, ".nix"):
		return comesIn
	default:
		return isBuilt
	}
}
