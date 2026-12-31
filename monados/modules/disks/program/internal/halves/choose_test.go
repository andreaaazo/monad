// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx // The judge is one explicit function.
package halves_test

import (
	"fmt"
	"slices"

	"github.com/andreaaazo/monad/monados/modules/disks/program/internal/halves"
)

type start struct {
	disks                map[*halves.Leg]*disk
	named, found, spares []*halves.Leg
	placed               []*halves.Leg
}

func newStart(tale *story) *start {
	made := &start{disks: make(map[*halves.Leg]*disk)}
	for _, each := range slices.Concat(tale.disks, tale.graves) {
		leg, err := halves.Read(each.super.bytes()[:4096])
		if err != nil {
			panic(err)
		}
		made.disks[leg] = each
		switch {
		case each.super.seat.kind == idle:
			made.spares = append(made.spares, leg)

			continue
		case !tale.toss(4):
			made.found = append(made.found, leg)
			if tale.toss(2) {
				made.named = append(made.named, leg)
			}
		default:
		}
		made.placed = append(made.placed, leg)
	}

	return made
}

func (made *start) choose() string {
	for _, named := range [][]*halves.Leg{made.named, made.found} {
		together, err := halves.Choose(named, made.found)
		switch every := len(named) == len(made.found); {
		case err == nil:
			if fault := made.judge(made.last(named), together); fault != "" {
				return fault
			}
		case every && made.last(named) != nil:
			return "every disk is named, and none is chosen"
		default:
		}
	}

	return ""
}

func (made *start) judge(named *disk, together []*halves.Leg) string {
	first := made.last(together)
	if !slices.ContainsFunc(together, func(leg *halves.Leg) bool {
		each := made.disks[leg]

		return each.super.seat.kind == whole && each.super.events == named.super.events
	}) {
		return fmt.Sprintf("%v wrote last, and is left out", named)
	}
	for _, leg := range together {
		each := made.disks[leg]
		if each.super.events+1 < first.super.events ||
			each.super.seat.kind == whole && (each.data^first.data)&^(each.holes|first.holes) != 0 {
			return fmt.Sprintf("%v starts with %v, and has not its writes", each, first)
		}
	}

	return ""
}

func (made *start) last(named []*halves.Leg) *disk {
	var first *disk
	for _, leg := range named {
		each := made.disks[leg]
		if each.super.seat.kind == whole &&
			(first == nil || each.super.events > first.super.events) {
			first = each
		}
	}

	return first
}

func (made *start) newest() string {
	newest, err := halves.Newest(slices.Concat(made.found, made.spares))
	if err != nil {
		return ""
	}
	held, holes := uint64(0), uint64(0)
	for _, leg := range newest {
		if each := made.disks[leg]; each.super.seat.kind == whole {
			held, holes = held|each.data, holes|each.holes
		}
	}
	for _, leg := range made.found {
		own := made.disks[leg].data &^ made.disks[leg].stale &^ held
		if slices.Contains(newest, leg) {
			own &^= holes
		}
		if own != 0 {
			return fmt.Sprintf("%v is left out, and holds a write of its own", made.disks[leg])
		}
	}

	return made.judge(made.last(made.found), newest)
}

func (made *start) pair(legs ...*halves.Leg) string {
	together, err := halves.Choose(legs, legs)
	if err != nil {
		return ""
	}
	one, other := made.disks[legs[0]], made.disks[legs[1]]
	if len(together) == 1 && one.endedWith(other) {
		return fmt.Sprintf("%v and %v ran together to the end, and one is left out", one, other)
	}

	return made.judge(made.last(legs), together)
}

func (made *start) pairs() string {
	for at, one := range made.placed {
		for _, other := range made.placed[at+1:] {
			if fault := made.pair(one, other); fault != "" {
				return fault
			}
		}
	}

	return ""
}

// alike says that each of the two counts the other, by its number, at most one update apart.
func (d *disk) alike(other *disk) bool {
	one, two := &d.super, &other.super

	return one.places == two.places && one.seat.number != two.seat.number &&
		one.roles[two.seat.number] == two.seat.place &&
		two.roles[one.seat.number] == one.seat.place &&
		max(one.events, two.events)-min(one.events, two.events) <= 1
}

// endedWith says that one update was the last of both, or was cut between two whose numbers md
// gives
// once.
func (d *disk) endedWith(other *disk) bool {
	one, two := &d.super, &other.super
	apart := max(one.turn, two.turn) - min(one.turn, two.turn)

	return d.alike(other) && d.ran == other.ran &&
		(apart == 0 || apart == 1 && max(one.seat.number, two.seat.number) < 2)
}

// twins gives each two whole disks that pass for one by the numbers and the counters alone, and
// whose data differ.
func (s *story) twins() [][2]*super {
	var twins [][2]*super
	every := slices.Concat(s.disks, s.graves)
	for at, one := range every {
		for _, two := range every[at+1:] {
			if min(one.super.seat.kind, two.super.seat.kind) == whole &&
				one.alike(two) && one.data != two.data {
				twins = append(twins, [2]*super{&one.super, &two.super})
			}
		}
	}

	return twins
}
