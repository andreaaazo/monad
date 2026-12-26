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
	sign func(left *disk, blind bool) bool
	toll struct{ back, lost, placed, gone int }
)

var errCut = errors.New("its copy was cut")

func (s *story) giveUp() {
	copying := s.having(guided, copied)
	if len(copying) == 0 {
		return
	}
	for _, each := range copying {
		s.tellf("the source of %v fails, and md turns it back into a spare", each)
		each.seat, each.next, each.cut = seat{number: each.number}, copied, true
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
	return left.data & s.confirmed &^ s.sound(left)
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
			sum := chains(stories/4, test.sign)
			t.Logf("%+v", sum)
			if sum.lost < test.least || sum.lost > test.most || sum.placed != 0 {
				t.Errorf("%+v, want %d to %d lost, by spares", sum, test.least, test.most)
			}
		})
	}
}

func TestADiskThatHadAPlaceSavesMoreThanItsReturnCosts(t *testing.T) {
	t.Parallel()
	back, out := chains(stories/4, both), chains(stories/4, func(left *disk, blind bool) bool {
		return left.kind != idle || both(left, blind)
	})
	t.Logf("back: %+v, out: %+v", back, out)
	if back.gone >= out.gone {
		t.Errorf("%d stories end without a write, and %d with it out", back.gone, out.gone)
	}
}

func both(left *disk, blind bool) bool { return marked(left, blind) || short(left, blind) }

func chains(seeds uint64, tells sign) *toll {
	sum := &toll{}
	for _, shape := range [][2]uint16{{3, 2}, {4, 2}, {5, 2}, {4, 3}, {5, 3}} {
		for seed := range seeds {
			tale := chain(shape, seed, tells, sum)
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

func chain(shape [2]uint16, seed uint64, tells sign, sum *toll) *story {
	looks, given := rand.New(rand.NewPCG(seed, 1)), make(map[*disk]uint64)
	tale := &story{
		chained: true, dice: rand.New(rand.NewPCG(seed, seed)), tellf: func(string, ...any) {},
	}
	tale.ask = func(left *disk, inside []*disk) ([]string, error) {
		if tells(left, looks.IntN(4) == 0) {
			return nil, errCut
		}
		options, reason := consult(left, inside)
		if slices.Contains(options, "--add-spare") {
			if own := tale.alone(left) &^ given[left]; own != 0 {
				tale.fault = fmt.Sprintf("%v held the only copy of the writes %b", left, own)
				sum.placed += min(1, left.kind)
			}
			given[left] = left.data
		}

		return options, reason
	}

	return playOn(tale, shape)
}
