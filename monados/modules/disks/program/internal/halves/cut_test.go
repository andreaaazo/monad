// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,gosec,maintidx,varnamelen,wrapcheck // A seed must replay its story.
package halves_test

import (
	"errors"
	"fmt"
	"math/bits"
	"math/rand/v2"
	"slices"
	"testing"
)

type (
	guard struct {
		ask                 rule
		tells               sign
		hears, trusts, past bool
	}
	sign func(left *disk, blind bool) bool
	toll struct{ back, lost, placed, gone, heard, wronged int }
)

var errCut = errors.New("its copy was cut")

func (s *story) giveUp() {
	copying := s.having(guided, copied)
	if len(copying) == 0 {
		return
	}
	for _, each := range copying {
		s.tellf("the source of %v fails, and md turns it back into a spare", each)
		each.seat = seat{number: each.number, identity: each.identity}
		each.next, each.cut = copied, true
	}
	s.update()
	if len(s.legs) > 0 && s.toss(2) {
		blank := &disk{here: true, name: fmt.Sprintf("disk %d+", len(s.disks))}
		s.disks = append(s.disks, blank)
		s.add(blank)
	}
}

func (s *story) renew() {
	for at, each := range s.disks {
		if each.broken && len(s.legs) > 0 && s.toss(2) {
			blank := &disk{here: true, name: each.name + "'"}
			s.tellf("a person replaces %v, which broke", each)
			s.graves, s.disks[at] = append(s.graves, each), blank
			s.add(blank)
		}
	}
}

func (s *story) wear() {
	if s.chained && s.toss(6) {
		s.disks[s.dice.IntN(len(s.disks))].broken = true
	}
}

func (s *story) alone(left *disk) uint64 {
	return left.data & s.confirmed &^ left.stale &^ s.sound(left)
}

func (s *story) sound(but *disk) uint64 {
	held := uint64(0)
	for _, each := range s.disks {
		if each != but && !each.broken {
			held |= each.data
		}
	}

	return held
}

func TestEachSignOfACutCopyLosesLess(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		sign        sign
		least, most int
	}{
		"no sign": {func(*disk, bool) bool { return false }, 7, 99},
		"the bitmap, when one look in four does not tell": {marked, 1, 10},
		"the places that it lists":                        {short, 1, 10},
		"both":                                            {both, 0, 3},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			sum := chains(stories/4, guard{ask: consult, tells: test.sign})
			t.Logf("%+v", sum)
			if sum.lost < test.least || sum.lost > test.most || sum.placed != 0 {
				t.Errorf("%+v, want %d to %d lost, by spares", sum, test.least, test.most)
			}
		})
	}
}

func TestEachFactOfALegWithAPlaceKeepsAWrite(t *testing.T) {
	t.Parallel()

	const shares = "the last write of a mirror whose moment md raised"

	for dropped, story := range map[string]struct {
		seed  uint64
		shape [2]uint16
	}{
		"the record":                {6247, [2]uint16{4, 2}},
		"the limit":                 {16, [2]uint16{3, 2}},
		"the place that it lists":   {173, [2]uint16{5, 2}},
		"the moment that it shares": {624, [2]uint16{3, 2}},
		shares:                      {70040, [2]uint16{5, 2}},
	} {
		lost, kept := &toll{}, &toll{}
		chain(
			story.shape,
			story.seed,
			guard{ask: without(dropped), tells: both, hears: true, trusts: dropped == shares},
			lost,
		)
		tale := chain(story.shape, story.seed, guard{ask: consult, tells: both, hears: true}, kept)
		if lost.placed != 1 || tale.fault != "" || tale.back == 0 {
			t.Errorf("%s: %+v without it, %q with it", dropped, lost, tale.fault)
		}
	}
}

func TestNoWordOfADiskInUseBringsBackASpareWithAWriteOfItsOwn(t *testing.T) {
	t.Parallel()

	marks := guard{ask: consult, tells: both, hears: true}
	past := marks
	past.past = true
	for name, test := range map[string]struct {
		by    guard
		least int
	}{
		"with a bitmap all marked":      {marks, stories / 8},
		"whatever its bitmap says, too": {past, stories / 4},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			sum := chains(stories/8, test.by)
			t.Logf("%+v", sum)
			if sum.heard < test.least || sum.wronged+sum.placed != 0 || sum.lost > 3 {
				t.Errorf("%+v, want spares that a cut copy keeps out let back, none with its own",
					sum)
			}
		})
	}
}

func TestADiskThatHadAPlaceSavesMoreThanItsReturnCosts(t *testing.T) {
	t.Parallel()
	back := chains(stories/4, guard{ask: consult, tells: both})
	out := chains(stories/4, guard{ask: consult, tells: func(left *disk, blind bool) bool {
		return left.kind != idle || both(left, blind)
	}})
	t.Logf("back: %+v, out: %+v", back, out)
	if back.gone >= out.gone {
		t.Errorf("%d stories end without a write, and %d with it out", back.gone, out.gone)
	}
}

func (by guard) weighs(left *disk, inside []*disk, blind bool) (stays bool, heard int) {
	switch {
	case !by.tells(left, blind):
		return false, 0
	case by.hears && (by.past || !marked(left, blind)) && vouches(left, inside):
		return false, 1
	default:
		return true, 0
	}
}

func both(left *disk, blind bool) bool { return marked(left, blind) || short(left, blind) }

func chains(seeds uint64, by guard) *toll {
	sum := &toll{}
	for _, shape := range [][2]uint16{{3, 2}, {4, 2}, {5, 2}, {4, 3}, {5, 3}} {
		for seed := range seeds {
			tale := chain(shape, seed, by, sum)
			sum.back += tale.back
			sum.lost += min(1, len(tale.fault))
			sum.gone += min(1, bits.OnesCount64(tale.confirmed&^tale.sound(nil)))
		}
	}

	return sum
}

func marked(left *disk, blind bool) bool { return left.kind == idle && left.cut && !blind }

func short(left *disk, _ bool) bool {
	held := 0
	for _, place := range left.super.roles {
		held += map[bool]int{true: 1}[place > 0 && place <= left.super.places]
	}

	return left.kind == idle && held < int(left.super.places)
}

func vouches(left *disk, inside []*disk) bool {
	return left.kind == idle && slices.ContainsFunc(inside, func(each *disk) bool {
		return each.super.leg().Vouches(left.super.leg())
	})
}

func chain(shape [2]uint16, seed uint64, by guard, sum *toll) *story {
	looks := rand.New(rand.NewPCG(seed, 1))
	tale := &story{chained: true, tellf: func(string, ...any) {}}
	tale.ask = func(left *disk, inside []*disk, named []uint64) ([]string, error) {
		stays, heard := by.weighs(left, inside, looks.IntN(4) == 0)
		if stays {
			return nil, errCut
		}
		if by.trusts {
			named = tale.named()
		}
		options, reason := by.ask(left, inside, named)
		if slices.Contains(options, "--add-spare") {
			if own := tale.alone(left); own != 0 {
				tale.fault = fmt.Sprintf("%v held the only copy of the writes %b", left, own)
				sum.placed += min(1, left.kind)
				sum.wronged += heard
			}
			sum.heard += heard
		}

		return options, reason
	}

	return playOn(tale, shape, seed)
}
