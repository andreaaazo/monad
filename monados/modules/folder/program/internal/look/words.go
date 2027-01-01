// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // As in look.go.
package look

import (
	"context"
	"errors"
	"slices"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/device"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/history"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/rights"
)

// follows is the change that a quote comes after: the last one of the same device among ours,
// when this comes after what that one quoted, or else the last change in common. There is none
// when something newer was quoted.
func (look *Look) follows(
	ctx context.Context,
	held *rights.Rights,
	quote history.Quote,
) (string, error) {
	last, before, err := held.Quoted(ctx, quote.Key)
	if err != nil {
		return "", err
	}
	common, err := look.History.Base(ctx, held.Last, quote.Change)
	if err != nil || last == "" {
		return common, err
	}
	newer, err := look.History.Follows(ctx, quote.Change, before.Change)
	if err != nil || newer {
		return last, err
	}
	older, err := look.History.Follows(ctx, before.Change, quote.Change)
	if err != nil || older {
		return "", err
	}

	return common, nil
}

// quotes takes one thing of a change, who is in and who is not, by the word of who signed it:
// the rest of it clashes, or is not read yet. This machine alone says of itself.
func (look *Look) quotes(
	ctx context.Context,
	held *rights.Rights,
	taking *taking,
	quote history.Quote,
) (*gift, error) {
	from, err := look.follows(ctx, held, quote)
	if err != nil || from == "" {
		return nil, err
	}
	tree, err := look.whoIsIn(ctx, held.Last, from, quote.Change)
	if err != nil || tree == "" {
		return nil, err
	}
	says := "the devices of " + taking.from
	change, err := look.History.Record(ctx, tree, quote.Of(says), from)
	if err != nil {
		return nil, err
	}
	only, err := look.read(ctx, taking.now, change)
	if err != nil {
		return nil, err
	}

	return look.both(ctx, only, held.Last, change, "joined with "+says)
}

// whoIsIn is a state with the devices of another one, or none when ours has them already. A
// device that both wrote stays as ours has it.
func (look *Look) whoIsIn(ctx context.Context, last, from, other string) (string, error) {
	var apart []string

	for {
		tree, more, err := look.withDevices(ctx, last, from, other, apart)
		clash, isClash := errors.AsType[*history.ClashError](err)
		if !isClash {
			if err != nil || !more {
				return "", err
			}

			return tree, nil
		}
		apart = append(apart, clash.Files...)
	}
}

// withDevices is a state with the devices of another one, but for some files, and whether ours
// has less.
func (look *Look) withDevices(
	ctx context.Context,
	last, from, other string,
	apart []string,
) (tree string, more bool, err error) {
	says := func(file string) bool {
		name := device.Name(file)

		return name != "" && name != look.Host && !slices.Contains(apart, file)
	}
	tree, err = look.History.Over(ctx, from, other, says,
		func(file, _ string) bool { return says(file) })
	if err != nil {
		return "", false, err
	}
	draft, err := look.History.Draft(ctx, tree, from)
	if err != nil {
		return "", false, err
	}
	both, err := look.History.Join(ctx, last, draft, history.Neither)
	if err != nil {
		return "", false, err
	}
	files, err := look.History.Changed(ctx, last, both)

	return tree, len(files) > 0, err
}

// words is who is in by a change that is not read yet, when a device that is in signed it.
func (look *Look) words(ctx context.Context, taking *taking) (*gift, error) {
	last := taking.now.tips.Shared
	if last == "" {
		return nil, nil //nolint:nilnil // Nobody is known before the first meeting.
	}
	signs, err := look.History.Signs(ctx, []string{taking.tip})
	if err != nil {
		return nil, err
	}
	held, err := look.read(ctx, taking.now, last)
	if err != nil || !held.In(signs[taking.tip]) {
		return nil, err
	}

	return look.quotes(ctx, held, taking, history.Quote{
		Change: taking.tip, Key: signs[taking.tip],
	})
}
