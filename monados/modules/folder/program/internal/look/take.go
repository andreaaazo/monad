// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // As in look.go.
package look

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/arrival"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/device"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/history"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/judge"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/notice"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/rights"
)

var errTwice = errors.New("another device has the same key")

// haltError is a fault of this machine while it brings something in: nothing goes on over that. Any
// other one, over what a device gave, is of that device, and the look goes on to the next.
type haltError struct{ why error }

// stayError is a change of another device that is not taken, with the reason that the owner
// reads.
type stayError struct {
	why string
	// Comes is what it says of the answer of the owner, when it is not that the version does not
	// fit.
	comes  string
	notice notice.Notice
	// Ended says that Nix did not come to its end over what it is about.
	ended bool
}

// taking is one change of another device on its way into the folder, and how many of those
// that it holds this look may read.
type taking struct {
	now *change
	// Side is whose version stays, once the owner said so.
	side history.Side
	// Back is what to say of the version that gives way to it.
	back string
	from string
	tip  string
	// Apart is each file that both wrote: ours stays, until the owner chooses.
	apart []string
	some  int
}

// says is whether a device is the one that gave this change.
func (taking *taking) says(by string) bool { return by == taking.from }

// gift is a state that the folder may get, and what signs it once it is taken: nothing, for
// a change that another device signed.
type gift struct {
	signs   func(ctx context.Context) (string, error)
	state   string
	parents []string
	// Whole says that the state holds what the owner is writing too, as they approved it.
	whole bool
	// Anyway says that the owner wants it whatever the folder makes of it then.
	anyway bool
}

// nexts is how a look finds what the folder gets from another device, or nothing.
type nexts func(ctx context.Context, taking *taking) (*gift, error)

func (stays *stayError) Error() string { return stays.notice.Text }

func (halt *haltError) Error() string { return halt.why.Error() }

func (halt *haltError) Unwrap() error { return halt.why }

func (look *Look) arrival() *arrival.Arrival {
	return &arrival.Arrival{
		Folder: look.Folder, History: look.History, State: look.State, Step: look.Step,
	}
}

// both is ours and the pick together, each without what does not count beside the other. On the
// lines that both wrote a side stays, or it is a ClashError.
func (look *Look) both(
	ctx context.Context,
	held *rights.Rights,
	side history.Side,
	pick, subject string,
) (*gift, error) {
	ours, err := held.Ours(ctx, pick)
	if err != nil {
		return nil, err
	}
	theirs, err := held.Theirs(ctx, pick)
	if err != nil {
		return nil, err
	}
	tree, err := look.History.Join(ctx, ours, theirs, side)
	if err != nil {
		return nil, err
	}

	return &gift{
		parents: []string{held.Last, pick}, state: tree,
		signs: func(ctx context.Context) (string, error) {
			return look.History.Record(ctx, tree, subject, held.Last, pick)
		},
	}, nil
}

// bring judges what a gift makes of the machines, then signs it and lets it into the folder,
// under what the owner is writing. One that does not fit is judged once, not at each look.
func (look *Look) bring(ctx context.Context, taking *taking, gift *gift) error {
	seen, err := look.remember()
	if err != nil {
		return err
	}
	if stay := look.passes(ctx, seen, taking.from, gift); stay != nil {
		return wrong(ctx, taking.from, stay)
	}
	gets, err := look.under(ctx, taking, gift)
	if err == nil {
		err = look.gaveUp(ctx, taking, gift)
	}
	if err != nil {
		return err
	}
	change, err := gift.signs(ctx)
	if err != nil {
		return halts(err)
	}
	if stopped := look.arrival().Bring(ctx, change, taking.now.here, gets); stopped != nil {
		if _, isClash := errors.AsType[*history.ClashError](stopped); isClash {
			return fmt.Errorf("%w: %w", errTyped, stopped)
		}

		return halts(stopped)
	}
	here, err := look.History.Here(ctx)
	if err != nil {
		return halts(err)
	}

	return halts(look.keep(&looked{
		Judged: map[string]*verdict{change: seen.Judged[gift.state]}, Seen: here,
	}))
}

// halts is an error once the folder began to change, or nothing.
func halts(err error) error {
	if err == nil {
		return nil
	}

	return &haltError{err}
}

// comes is what came of the side that the owner chose, when they chose one.
func (look *Look) comes(taking *taking, says string) {
	if taking.side != history.Neither {
		look.outcome.Says = says
	}
}

// fits refuses a change with which a machine does not evaluate, that has not this machine, that
// a newer monadOS wrote, with more devices than a person has, or with a link or a name, which no
// device may give.
func (look *Look) fits(ctx context.Context, seen *looked, from, next string) error {
	strange, why, err := look.History.Strange(ctx, next)
	if err != nil {
		return err
	}
	if why != nil {
		return stays(from, strange+": "+why.Error())
	}
	keys, err := look.known(ctx, next)
	if err == nil && len(keys) >= rights.Most {
		err = rights.ErrMany
	}
	if err != nil {
		return stays(from, err.Error())
	}
	made, err := look.soon(ctx, seen, from, next)
	if judge.IsLater(err) {
		return &stayError{
			ended: errors.Is(
				err,
				judge.ErrStopped,
			),
			notice: refused(notice.Unjudged, from, err.Error()),
			why:    err.Error(),
		}
	}
	if err != nil {
		return err
	}
	if made.Wrong != "" {
		return stays(from, made.Wrong)
	}
	if made.Makes[look.Host] == "" {
		return stays(from, "it has no machine "+look.Host)
	}

	return nil
}

// heeds takes one thing of a change that does not come yet: who is in by it, and who is not, is
// so here at once, and what counts no more by that goes.
func (look *Look) heeds(
	ctx context.Context,
	held *rights.Rights,
	taking *taking,
	pick string,
) (*gift, error) {
	outs, err := held.Outs(ctx, pick)
	if err != nil {
		return nil, err
	}
	says, err := look.quotes(ctx, held, taking, &hearing{
		cleared: func(change string) (string, error) { return held.Cleared(ctx, change, pick) },
		outs:    outs, quote: history.Quote{Change: pick, Key: held.Signer(pick)},
	})
	if err != nil {
		return nil, err
	}

	return look.less(ctx, held, pick, says)
}

// join is ours and the pick together, or what we heed of it when the two clash.
func (look *Look) join(
	ctx context.Context,
	held *rights.Rights,
	taking *taking,
	pick string,
) (*gift, error) {
	gift, err := look.both(ctx, held, taking.side, pick, "joined with "+taking.from)
	if _, isClash := errors.AsType[*history.ClashError](err); !isClash {
		return gift, err
	}
	heeded, heedErr := look.heeds(ctx, held, taking, pick)
	if heeded != nil || heedErr != nil {
		return heeded, heedErr
	}

	return nil, err
}

// joined is what the folder gets: the change of the other device when it holds all of ours,
// and nothing that a thief took out is missing there, or a join of the two. Two devices that made
// the same of the same agree on one of their
// changes, by its name.
func (look *Look) joined(
	ctx context.Context,
	held *rights.Rights,
	taking *taking,
	pick string,
) (*gift, error) {
	last := taking.now.tips.Shared
	if last == "" {
		return look.meets(ctx, taking.now, pick)
	}
	follows, err := look.History.Follows(ctx, pick, last)
	if err != nil {
		return nil, err
	}
	if follows {
		var theirs string
		if theirs, err = held.Theirs(ctx, pick); err != nil || theirs == pick {
			return given(pick), err
		}

		return look.join(ctx, held, taking, pick)
	}
	twins, err := look.twins(ctx, last, pick)
	if err != nil {
		return nil, err
	}
	if twins {
		return given(either(last, pick)), nil
	}

	return look.join(ctx, held, taking, pick)
}

// passes is fits, of what is not too much, and has no file in the place of one that stays here, as
// it is too large or a build left it: nothing reads that one, to join or to keep it.
func (look *Look) passes(ctx context.Context, seen *looked, from string, gift *gift) error {
	if gift.anyway {
		return nil
	}
	next := gift.state
	err := look.History.Weigh(ctx, next)
	if errors.Is(err, history.ErrMany) {
		return stays(from, err.Error()+". Both of you may have added to it: move a large file out "+
			"of the folder, on the machine that has it")
	}
	if err != nil {
		return err
	}
	stays, err := look.History.Left(ctx)
	if err != nil {
		return err
	}
	files, err := look.History.Files(ctx, next)
	if err != nil {
		return err
	}
	if stay := onWhatStays(from, files, stays); stay != nil {
		return stay
	}

	return look.fits(ctx, seen, from, next)
}

// onWhatStays refuses files of which one has the place of what stays here.
func onWhatStays(from string, files []string, stays *history.Left) error {
	for _, one := range stays.Large {
		if stands(files, one) {
			return staysHere(from, one, "is too large for it. Move that one out of the folder")
		}
	}
	for _, one := range stays.Links {
		if stands(files, one) {
			return staysHere(
				from,
				one,
				"a build of Nix left. Once you need it no more, take it away",
			)
		}
	}

	return nil
}

// stands says whether one of some files has the place of another, or is in it, or around it.
func stands(files []string, one string) bool {
	return slices.ContainsFunc(files, func(file string) bool {
		return strings.HasPrefix(file+"/", one+"/") || strings.HasPrefix(one, file+"/")
	})
}

// staysHere refuses a change with a file in the place of one that no other device gets.
func staysHere(from, file, why string) error {
	return stays(from, "it has a file where "+named(file)+" is, which "+why)
}

// known is the key of each other device in a state, as a signature names it. Two with one
// key are one that would stay when the other is put out; a server and a stick have none.
func (look *Look) known(ctx context.Context, state string) ([]string, error) {
	names, err := look.signers(ctx, state)
	if err != nil {
		return nil, err
	}
	keys := make([]string, 0, len(names))
	for _, name := range names {
		content, readErr := look.History.Content(ctx, state, device.Place(name))
		if readErr != nil {
			return nil, readErr
		}
		one, readErr := device.Read(device.Place(name), content)
		if readErr != nil {
			return nil, readErr
		}
		key := rights.Fingerprint(one.Signs)
		if key == "" {
			continue
		}
		if slices.Contains(keys, key) {
			return nil, fmt.Errorf("%s: %w", device.Place(name), errTwice)
		}
		keys = append(keys, key)
	}

	return keys, nil
}

// less is a gift, or ours when there is none, without what counts no more by a change that
// clashes: that one is read whole, and what it took out does not come. It is none when that
// makes no difference.
func (look *Look) less(
	ctx context.Context,
	held *rights.Rights,
	pick string,
	says *gift,
) (*gift, error) {
	left, err := held.Fallen(ctx, pick)
	if err != nil || left == held.Last {
		return says, err
	}
	state, parents := held.Last, []string{held.Last}
	if says != nil {
		parents = says.parents
		if state, err = look.History.Draft(ctx, says.state, parents...); err != nil {
			return nil, err
		}
	}
	tree, err := look.History.Less(ctx, state, held.Last, left)
	if err != nil {
		return nil, err
	}
	tree, err = look.saysNobody(ctx, parents, state, tree)
	if err != nil || tree == "" {
		return says, err
	}

	return &gift{parents: parents, state: tree, signs: func(ctx context.Context) (string, error) {
		return look.History.Record(ctx, tree, "without what counts no more", parents...)
	}}, nil
}

// next is what the folder gets from another device, or nothing. A change whose maker has first
// to hear who is out waits, but for what we heed of it: that one may wait for us too.
func (look *Look) next(ctx context.Context, taking *taking) (*gift, error) {
	held, err := look.read(ctx, taking.now, taking.tip)
	if err != nil {
		return nil, err
	}
	pick, waits, err := look.pick(ctx, held)
	if err != nil {
		return nil, err
	}
	if pick == "" {
		return nil, strangers(taking, held.Strangers())
	}
	if waits && held.Last != "" {
		return look.heeds(ctx, held, taking, pick)
	}
	if waits {
		return nil, nil //nolint:nilnil // There is nothing here yet.
	}

	return look.joined(ctx, held, taking, pick)
}

// outs is what we heed of a change that cannot come whole, as one with which a machine does not
// evaluate: who is in by it, and who is not. Who put a device out is heard whatever else they
// wrote.
func (look *Look) outs(ctx context.Context, taking *taking) (*gift, error) {
	held, err := look.read(ctx, taking.now, taking.tip)
	if err != nil {
		return nil, err
	}
	pick, _, err := look.pick(ctx, held)
	if err != nil || pick == "" || held.Last == "" {
		return nil, err
	}

	return look.heeds(ctx, held, taking, pick)
}

// pick is the change to take, or none when there is none, and whether it waits until its maker
// hears who is out.
func (look *Look) pick(
	ctx context.Context,
	held *rights.Rights,
) (pick string, waits bool, err error) {
	pick, err = held.Pick(ctx)
	if err == nil && pick != "" {
		err = look.History.Weigh(ctx, pick)
	}
	if err == nil && pick != "" {
		waits, err = held.Late(ctx, pick)
	}
	if rival, isRival := errors.AsType[*rights.RivalError](err); isRival &&
		slices.Contains([]string{rival.Ours, rival.Theirs}, look.Host) {
		return "", false, nil
	}

	return pick, waits, err
}

// read is the rights by what we hold and by another change. At the first meeting we trust each
// device that the folder names.
func (look *Look) read(ctx context.Context, now *change, other string) (*rights.Rights, error) {
	first, err := look.History.First(ctx, now.tips.Shared)
	if err != nil {
		return nil, err
	}
	asked := &rights.Asked{
		First: first, Last: now.tips.Shared, Own: rights.Fingerprint(look.Own.Signs), Tip: other,
	}
	if asked.Last == "" {
		if asked.Named, err = look.known(ctx, now.here); err != nil {
			return nil, err
		}
	}

	return rights.Read(ctx, look.History, asked)
}

// saysNobody is what comes after a state of some parents, but with no word of its own on who is
// in: it brings and changes no device, and takes one away only when a parent, which is a quote,
// has it not. It is none when nothing is left of it.
func (look *Look) saysNobody(
	ctx context.Context,
	parents []string,
	state, next string,
) (string, error) {
	more, err := look.History.Changed(ctx, state, next)
	if err != nil || len(more) == 0 {
		return "", err
	}
	quoted, err := look.History.Files(ctx, parents[len(parents)-1])
	if err != nil {
		return "", err
	}
	others := look.others(more)
	isOther := func(file string) bool { return slices.Contains(others, device.Name(file)) }
	tree, err := look.History.Over(ctx, next, state, isOther, func(file, _ string) bool {
		return isOther(file) && slices.Contains(quoted, file)
	})
	if err != nil {
		return "", err
	}
	left, err := look.History.Changed(ctx, state, tree)
	if err != nil || len(left) == 0 {
		return "", err
	}

	return tree, nil
}

// step brings in one change, and says whether there may be more. A commit by hand that the
// machine does not keep yet goes first: nothing comes over it, but who was put out elsewhere gets
// nothing more from here.
func (look *Look) step(ctx context.Context, taking *taking, next nexts) (bool, error) {
	tips, err := look.History.Tips(ctx)
	if err != nil {
		return false, err
	}
	if tips.Shared != "" && tips.Own != tips.Shared {
		return false, look.shuts(ctx, tips, taking)
	}
	here, err := look.History.Here(ctx)
	if err != nil {
		return false, err
	}
	now, err := look.compare(ctx, tips, here)
	if err != nil {
		return false, err
	}
	taking.now = now

	gift, err := next(ctx, taking)
	if err != nil {
		return false, look.parted(ctx, taking, nil, wrong(ctx, taking.from, err))
	}

	return gift != nil, look.parted(ctx, taking, gift, look.brought(ctx, taking, gift))
}

// brought brings in what there is, and with it, or when there is none, what the device said is in.
func (look *Look) brought(ctx context.Context, taking *taking, gift *gift) error {
	if gift != nil {
		err := look.bring(ctx, taking, gift)
		if errors.Is(err, errTyped) {
			return typed(taking.from, err)
		}
		if err != nil {
			return err
		}
		taking.apart = nil
	}
	look.shut.Forgets(taking.says)

	return nil
}

// take brings in the newest change that counts, then again with what it now knows. A question
// that the owner answered since the last look is settled on the way, or asked again when what
// they chose cannot come.
func (look *Look) take(
	ctx context.Context,
	taking *taking,
	next nexts,
) (stay []notice.Notice, came bool, err error) {
	for {
		took, stepErr := look.step(ctx, taking, next)
		goesOn := taking.side != history.Neither
		stays, isStay := errors.AsType[*stayError](stepErr)
		switch {
		case isStay:
			stay = append(stay, stays.notice)
			look.comes(taking, cmp.Or(stays.comes, unfit))
		case stepErr != nil:
			settled, asked, askErr := look.settles(ctx, taking, stepErr)
			if settled {
				continue
			}

			return append(stay, asked...), came, askErr
		default:
			goesOn, came = took, came || took
			look.comes(taking, map[bool]string{true: "Done. " + taking.back, false: moved}[took])
		}
		if !goesOn {
			return stay, came, nil
		}
		taking.side = history.Neither
	}
}

// taken is take of all that a device gave. When that cannot come whole, who is out by it is out
// here
// all the same.
func (look *Look) taken(
	ctx context.Context,
	taking *taking,
) (stay []notice.Notice, came bool, err error) {
	stay, came, err = look.take(ctx, taking, look.next)
	if err != nil || len(stay) == 0 {
		return stay, came, err
	}
	_, heard, err := look.take(ctx, taking, look.outs)

	return stay, came || heard, err
}

// takes brings in what each other device gave, and says whether something came. One question of
// strangers is for all, and it is none once one device is known.
func (look *Look) takes(ctx context.Context) (stay []notice.Notice, came bool, err error) {
	tips, err := look.History.Others(ctx)
	if err != nil {
		return nil, false, err
	}
	for _, name := range look.inOrder(tips) {
		said, took, takeErr := look.guarded(ctx, &taking{
			from: name, some: max(1, look.Limits.Read/len(tips)), tip: tips[name],
		})
		stay, came = append(stay, said...), came || took
		takeErr = wrong(ctx, name, takeErr)
		if one, isStay := errors.AsType[*stayError](takeErr); isStay {
			stay = append(stay, one.notice)
		} else if takeErr != nil {
			return nil, false, takeErr
		}
	}
	look.isThrough = true
	known := came

	return slices.DeleteFunc(stay, func(one notice.Notice) bool {
		asks := one.Kind == notice.Stranger
		isMore := asks && known
		known = known || asks

		return isMore
	}), came, nil
}

// twins says whether two devices made the same of the same: one of the two is enough.
func (look *Look) twins(ctx context.Context, one, other string) (bool, error) {
	of, err := look.History.Changed(ctx, one, other)
	if err != nil || len(of) > 0 {
		return false, err
	}
	parents, err := look.History.Parents(ctx, one)
	if err != nil {
		return false, err
	}
	others, err := look.History.Parents(ctx, other)
	slices.Sort(parents)
	slices.Sort(others)

	return err == nil && slices.Equal(parents, others), err
}

// under is what the folder holds once it has a gift under the edit of the owner.
func (look *Look) under(ctx context.Context, taking *taking, gift *gift) (string, error) {
	now := taking.now
	if gift.whole || len(now.files) == 0 || now.tips.Shared == "" {
		return gift.state, nil
	}
	edit, err := look.History.Draft(ctx, now.here, now.tips.Shared)
	if err != nil {
		return "", err
	}
	comes := gift.state
	if len(gift.parents) > 0 {
		if comes, err = look.History.Draft(ctx, gift.state, gift.parents...); err != nil {
			return "", err
		}
	}

	return look.History.Join(ctx, edit, comes, taking.side)
}

func either(one, other string) string {
	if cmp.Less(one, other) {
		return ""
	}

	return other
}

// given is a change that is signed already, or nothing for none.
func given(change string) *gift {
	if change == "" {
		return nil
	}

	return &gift{
		signs: func(context.Context) (string, error) { return change, nil }, state: change,
	}
}

func refused(kind notice.Kind, from, why string) notice.Notice {
	return notice.Notice{Kind: kind, Text: "A change of " + from + " is not taken yet: " + why}
}

func stays(from, why string) error {
	return &stayError{why: why, notice: refused(notice.Broken, from, why)}
}

// wrong is what the owner reads of a change that this program cannot work out: it is of the
// device that gave it, and holds back nothing else.
func wrong(ctx context.Context, from string, err error) error {
	_, isClash := errors.AsType[*history.ClashError](err)
	_, isRival := errors.AsType[*rights.RivalError](err)
	_, isStay := errors.AsType[*stayError](err)
	_, isHalt := errors.AsType[*haltError](err)
	if err == nil || ctx.Err() != nil || isClash || isHalt || isRival || isStay {
		return err
	}

	return stays(from, err.Error())
}
