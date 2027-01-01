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

// hearing is a change of which one thing is taken, with what it takes to hear it right: it and
// what both have cleared of what does not count, and each key that is out.
type hearing struct {
	cleared func(change string) (string, error)
	quote   history.Quote
	outs    []string
}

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

// notOut is the devices of a state but those whose key is out. Those that it has not stay.
func (look *Look) notOut(
	ctx context.Context,
	state string,
	names, outs []string,
) ([]string, error) {
	files, err := look.History.Files(ctx, state)
	if err != nil {
		return nil, err
	}
	keys, err := look.known(ctx, state)
	if err != nil {
		return nil, err
	}
	for place, name := range look.others(files) {
		if slices.Contains(outs, keys[place]) {
			names = slices.DeleteFunc(names, func(one string) bool { return one == name })
		}
	}

	return names, nil
}

// quoted is ours with a quote that says a state, after a change. One that was made before is
// none, unless it has more to say by what is known now.
func (look *Look) quoted(
	ctx context.Context,
	taking *taking,
	hearing *hearing,
	tree, from string,
) (*gift, error) {
	says := "the devices of " + taking.from
	change, err := look.History.Record(ctx, tree, hearing.quote.Of(says), from)
	if err != nil {
		return nil, err
	}
	held, err := look.read(ctx, taking.now, change)
	if err != nil {
		return nil, err
	}
	gift, err := look.both(ctx, held, history.Neither, change, "joined with "+says)
	if err != nil || !held.HasQuoted(hearing.quote.Change) {
		return gift, err
	}
	more, err := look.History.Changed(ctx, held.Last, gift.state)
	if err != nil || len(more) == 0 {
		return nil, err
	}

	return gift, nil
}

// quotes takes one thing of a change, who is in and who is not, by the word of who signed it:
// the rest of it clashes, waits, or is not read yet. This machine alone says of itself. A word
// that changes no file is one all the same, once: who is out may have gone by itself before.
func (look *Look) quotes(
	ctx context.Context,
	held *rights.Rights,
	taking *taking,
	hearing *hearing,
) (*gift, error) {
	from, err := look.follows(ctx, held, hearing.quote)
	if err != nil || from == "" {
		return nil, err
	}
	state, err := hearing.cleared(hearing.quote.Change)
	if err != nil {
		return nil, err
	}
	names, err := look.said(ctx, from, state, hearing)
	if err != nil {
		return nil, err
	}
	tree, err := look.whoIsIn(ctx, held.Last, from, state, names)
	if err != nil || tree == "" {
		return nil, err
	}

	return look.quoted(ctx, taking, hearing, tree, from)
}

// said is each device of which a state says something, after a change that both have: one that
// it has not, one that is not as it was, and one that came back by the word of its maker. Both
// are cleared first: what came back by that alone nobody says, and nobody says that one is in
// which is out.
func (look *Look) said(
	ctx context.Context,
	from, state string,
	hearing *hearing,
) ([]string, error) {
	before, err := hearing.cleared(from)
	if err != nil {
		return nil, err
	}
	news, err := look.History.Changed(ctx, before, state)
	if err != nil {
		return nil, err
	}
	files := make(map[string][]string)
	for _, one := range []string{from, state, hearing.quote.Change} {
		if files[one], err = look.History.Files(ctx, one); err != nil {
			return nil, err
		}
	}
	gone := except(files[from], files[state])
	back := except(files[state], files[from])
	came := except(back, except(back, files[hearing.quote.Change]))
	names := look.others(slices.Concat(news, gone, came))
	slices.Sort(names)

	return look.notOut(ctx, state, slices.Compact(names), hearing.outs)
}

// whoIsIn is a state with some devices of another one, or none when it says nothing that the
// change before it did not. A device that both wrote stays as ours has it.
func (look *Look) whoIsIn(
	ctx context.Context,
	last, from, other string,
	names []string,
) (string, error) {
	for {
		tree, err := look.withDevices(ctx, last, from, other, names)
		clash, isClash := errors.AsType[*history.ClashError](err)
		if isClash {
			names = slices.DeleteFunc(names, func(name string) bool {
				return slices.Contains(clash.Files, device.Place(name))
			})

			continue
		}
		if err != nil {
			return "", err
		}
		more, err := look.History.Changed(ctx, from, tree)
		if err != nil || len(more) == 0 {
			return "", err
		}

		return tree, nil
	}
}

// withDevices is a state with some devices of another one. It is a ClashError for what ours
// wrote too.
func (look *Look) withDevices(
	ctx context.Context,
	last, from, other string,
	names []string,
) (string, error) {
	says := func(file string) bool { return slices.Contains(names, device.Name(file)) }
	tree, err := look.History.Over(ctx, from, other, says,
		func(file, _ string) bool { return says(file) })
	if err != nil {
		return "", err
	}
	draft, err := look.History.Draft(ctx, tree, from)
	if err != nil {
		return "", err
	}
	_, err = look.History.Join(ctx, last, draft, history.Neither)

	return tree, err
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

	outs, err := held.Outs(ctx)
	if err != nil {
		return nil, err
	}

	return look.quotes(ctx, held, taking, &hearing{
		cleared: func(change string) (string, error) { return change, nil }, outs: outs,
		quote: history.Quote{Change: taking.tip, Key: signs[taking.tip]},
	})
}

// except is the files that are not among the others.
func except(files, others []string) []string {
	return slices.DeleteFunc(slices.Clone(files), func(file string) bool {
		return slices.Contains(others, file)
	})
}
