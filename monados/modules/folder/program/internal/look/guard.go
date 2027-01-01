// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:gosmopolitan,maintidx,wrapcheck // The owner reads the clock of this machine.
package look

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/device"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/history"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/notice"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/place"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/rights"
)

const (
	day   = "2 January 2006 at 15:04"
	dying = "taking"
	words = " words"

	restores = "git restore --source="
	inBoth   = " --staged --worktree"

	// It is when a look tries again what one ended over: a slow line may have been all.
	again = time.Hour
)

// Limits is how much of the changes of others a look takes on. A device that is in other
// hands writes thousands in a second.
type Limits struct {
	// Read is how many signatures one look reads, some 5 ms each: the next goes on from there.
	Read int
	// Told is how many changes since a state it reads to say who changed a device.
	Told int
	// Hold is how many changes of the devices that are in the folder may have, some 1.5 kB of
	// memory each.
	Hold int
	// Wait is how long a state may take to be judged at a command that its owner waits for, or none
	// for as long as it takes.
	Wait time.Duration
}

// back is what the owner types to have a device again as a state held it, with its machine. The
// change that put it out may hold more than that, or be a join: it is not taken back.
func (look *Look) back(ctx context.Context, state, name string) (string, error) {
	return look.backWith(ctx, state, state, name)
}

// backWith is back, with the file of the device as another state held it.
func (look *Look) backWith(ctx context.Context, state, keys, name string) (string, error) {
	files, err := look.History.Files(ctx, state)
	its, machine := notice.Typed(device.Place(name)), notice.Typed("hosts/"+name)
	takes, places := restores+keys+inBoth+" "+its, its
	if slices.ContainsFunc(files, func(file string) bool {
		return strings.HasPrefix(file, "hosts/"+name+"/")
	}) {
		places += " " + machine
		if takes = restores + state + inBoth + " " + places; keys != state {
			takes = restores + keys + inBoth + " " + its + " && " + restores + state + inBoth +
				" " + machine
		}
	}

	return takes + " && git commit --message " + notice.Typed(
		name+" is mine",
	) + " -- " + places, err
}

// ended is the note of a look that ended while it took this very change, less than an hour
// ago, or none.
func (look *Look) ended(name string) (string, error) {
	const broken = "what the last look took: %w"

	left, err := os.Stat(filepath.Join(look.Run, dying))
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf(broken, err)
	}
	note, err := os.ReadFile(filepath.Join(look.Run, dying))
	if err != nil {
		return "", fmt.Errorf(broken, err)
	}
	if strings.TrimSuffix(string(note), words) != name || time.Since(left.ModTime()) > again {
		return "", nil
	}

	return string(note), nil
}

// exiled says that a device which is in here has no place for this machine any more: neither
// gives the other anything, and only the owner can mend it.
func (look *Look) exiled(ctx context.Context, taking *taking) ([]notice.Notice, error) {
	tips, err := look.History.Tips(ctx)
	if err != nil || tips.Shared == "" {
		return nil, err
	}
	in, err := look.History.Content(ctx, tips.Shared, device.Place(taking.from))
	if err != nil || len(in) == 0 {
		return nil, err
	}
	there, err := look.History.Content(ctx, taking.tip, device.Place(look.Host))
	if err != nil || len(there) > 0 {
		return nil, err
	}
	deleted, when, err := look.History.Deleted(ctx, taking.tip, device.Place(look.Host))
	if err != nil || deleted == "" {
		return nil, err
	}
	who, err := look.who(ctx, tips, taking.tip, deleted)
	if err != nil {
		return nil, err
	}
	back, err := look.back(ctx, deleted+"^", look.Host)

	return []notice.Notice{{
		Kind: notice.Exiled, Text: "On " + taking.from + ", this machine is no longer one of " +
			"your devices, since " + when.Local().Format(day) + ", by the word of " + who +
			": nothing passes between the two. If that is wrong, type in the folder of " +
			taking.from + ": " + back,
	}}, err
}

// full says that the folder would hold too many changes of the devices that are in, and which
// of them made the most. Those of a device that is out take no room, or it would stay full.
func (look *Look) full(ctx context.Context, taking *taking) ([]notice.Notice, error) {
	tips, err := look.History.Tips(ctx)
	if err != nil || tips.Shared == "" {
		return nil, err
	}
	signers, err := look.signers(ctx, tips.Shared)
	if err != nil {
		return nil, err
	}
	keys, err := look.known(ctx, tips.Shared)
	if err != nil {
		return nil, err
	}
	signed, err := look.History.Signed(ctx, holds(tips, taking)...)
	if err != nil {
		return nil, err
	}
	count, most, name := signed[rights.Fingerprint(look.Own.Signs)], 0, ""
	for at, one := range signers {
		made := signed[keys[at]]
		count += made
		if made > most {
			most, name = made, one
		}
	}
	if count <= look.Limits.Hold {
		return nil, nil
	}

	return []notice.Notice{{
		Kind: notice.Refused, Text: fmt.Sprintf("Nothing more is taken from %s: with it the "+
			"folder would hold %d changes, more than %d, and %s made %d of them. If you did "+
			"not, %s is in other hands. Type: sudo monad-folder put-out %s", taking.from, count,
			look.Limits.Hold, name, most, name, notice.Typed(name)),
	}}, nil
}

// guarded takes what a device gave, when that is new. When it cannot be read at once, or at
// all, the owner reads which device it is, and who is in by its word is so here all the same.
func (look *Look) guarded(
	ctx context.Context,
	taking *taking,
) (stay []notice.Notice, came bool, err error) {
	tips, err := look.History.Tips(ctx)
	if err != nil {
		return nil, false, err
	}
	news, err := look.isNew(ctx, tips, taking)
	if err != nil {
		return nil, false, err
	}
	if !news {
		look.shut.Forgets(taking.says)
	}
	if news {
		note, noteErr := look.ended(visit(tips, taking))
		if noteErr != nil {
			return nil, false, noteErr
		}
		if note != "" {
			return look.little(ctx, taking, visit(tips, taking), note)
		}
		if stay, came, err = look.reads(ctx, tips, taking); err != nil {
			return nil, false, err
		}
	}
	exiled, err := look.exiled(ctx, taking)

	return append(stay, exiled...), came, err
}

// inOrder is the names of who gave something. One over which the last look ended goes after the
// others: what they say may be that it is out.
func (look *Look) inOrder(tips map[string]string) []string {
	note, err := os.ReadFile(filepath.Join(look.Run, dying))
	isLast := func(name string) int {
		if err == nil && strings.HasPrefix(string(note), name+" ") {
			return 1
		}

		return 0
	}

	return slices.SortedFunc(maps.Keys(tips), func(one, other string) int {
		return cmp.Or(cmp.Compare(isLast(one), isLast(other)), cmp.Compare(one, other))
	})
}

// isNew says whether a device gave what the folder does not hold.
func (look *Look) isNew(
	ctx context.Context,
	tips *history.Tips,
	taking *taking,
) (bool, error) {
	if tips.Shared == "" {
		return true, nil
	}
	held, err := look.History.Follows(ctx, tips.Shared, taking.tip)

	return !held, err
}

// little takes from a change over which a look ended only who is in, unless one ended even
// there. The note stays, by what the folder holds now.
func (look *Look) little(
	ctx context.Context,
	taking *taking,
	name, note string,
) (stay []notice.Notice, came bool, err error) {
	if note != name+words {
		err = look.noted(ctx, name+words, func() (stepErr error) {
			stay, came, stepErr = look.take(ctx, taking, look.words)

			return stepErr
		})
		if err != nil {
			return nil, false, err
		}
		tips, tipsErr := look.History.Tips(ctx)
		if tipsErr != nil {
			return nil, false, tipsErr
		}
		err = place.Write(
			filepath.Join(look.Run, dying),
			[]byte(visit(tips, taking)+words),
			readable,
		)
	}

	return append(stay, notice.Notice{
		Kind: notice.Refused, Text: "A look ended while it read what " + taking.from +
			" gave. It tries again within the hour",
	}), came, err
}

// noted does something with a note of it, that stays when the look ends meanwhile, by the
// kernel or by its time. A start of the machine clears it, as a power cut says nothing of a
// device.
func (look *Look) noted(ctx context.Context, note string, does func() error) error {
	mark := filepath.Join(look.Run, dying)
	if err := place.Write(mark, []byte(note), readable); err != nil {
		return err
	}
	err := does()
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return err
	}

	return errors.Join(err, os.Remove(mark))
}

// partly takes who is in alone, and the rest when that made room for it.
func (look *Look) partly(
	ctx context.Context,
	taking *taking,
	left int,
) (stay []notice.Notice, came bool, err error) {
	stay, came, err = look.take(ctx, taking, look.words)
	if err != nil {
		return nil, false, err
	}
	if left > 0 {
		return append(stay, notice.Notice{
			Kind: notice.Reading, Text: fmt.Sprintf(
				"Still reading what %s gave: %d changes are left", taking.from, left,
			),
		}), came, nil
	}
	full, err := look.full(ctx, taking)
	if err != nil || full != nil {
		return append(stay, full...), came, err
	}
	more, took, err := look.taken(ctx, taking)

	return append(stay, more...), came || took, err
}

// piece takes what a device gave once each signature in it is read, and when the folder has
// room for it. Else it takes who is in, and that may be what makes room.
func (look *Look) piece(
	ctx context.Context,
	tips *history.Tips,
	taking *taking,
) (stay []notice.Notice, came bool, err error) {
	left, err := look.History.Reads(ctx, taking.tip, tips.Shared, taking.some)
	if errors.Is(err, history.ErrUnsigned) {
		return []notice.Notice{refused(notice.Broken, taking.from, err.Error())}, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	count, err := look.History.Count(ctx, holds(tips, taking)...)
	if err != nil {
		return nil, false, err
	}
	if left == 0 && count <= look.Limits.Hold {
		return look.taken(ctx, taking)
	}

	return look.partly(ctx, taking, left)
}

// reads is piece, once what the device gave is weighed, with a note of it.
func (look *Look) reads(
	ctx context.Context,
	tips *history.Tips,
	taking *taking,
) (stay []notice.Notice, came bool, err error) {
	err = look.noted(ctx, visit(tips, taking), func() error {
		stepErr := look.History.Weigh(ctx, taking.tip)
		if stepErr == nil {
			stay, came, stepErr = look.piece(ctx, tips, taking)
		}

		return stepErr
	})

	return stay, came, err
}

// who is the name of the device that signed a change of a tip.
func (look *Look) who(
	ctx context.Context,
	tips *history.Tips,
	tip, made string,
) (string, error) {
	held, err := look.read(ctx, &change{tips: tips}, tip)
	if err != nil {
		return "", err
	}

	return held.Who(ctx, made)
}

// holds is the changes that the folder would hold with what a device gave.
func holds(tips *history.Tips, taking *taking) []string {
	if tips.Shared == "" {
		return []string{taking.tip}
	}

	return []string{taking.tip, tips.Shared}
}

// visit names a change on its way in, as it is until one of the two moves.
func visit(tips *history.Tips, taking *taking) string {
	return strings.Join([]string{taking.from, taking.tip, tips.Shared}, " ")
}
