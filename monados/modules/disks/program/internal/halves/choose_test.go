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
		case !tale.toss(4):
			made.found = append(made.found, leg)
			if tale.toss(2) {
				made.named = append(made.named, leg)
			}
		default:
		}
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
