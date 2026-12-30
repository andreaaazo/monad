// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,gosec,govet,maintidx,varnamelen // A seed must replay its story.
package halves_test

import (
	"cmp"
	"encoding/binary"
	"fmt"
	"math/bits"
	"math/rand/v2"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/monados/modules/disks/program/internal/halves"
)

const (
	idle, guided, copied, whole, dead = 0, 1, 2, 3, 4
	listed                            = 128
	stories                           = 20000
)

type (
	bitmap struct{ cleared, marks uint64 }
	disk   struct {
		seat

		data, holes  uint64
		here, intact bool
		cut, broken  bool
		log          bitmap
		name         string
		next         int
		super        super
	}
	rule func(left *disk, inside []*disk) ([]string, error)
	seat struct {
		kind          int
		number, place uint16
		offset        uint64
	}
	story struct {
		ask                     rule
		chained, marred         bool
		back, left              int
		dice                    *rand.Rand
		disks, graves, legs     []*disk
		confirmed, events, turn uint64
		fault                   string
		log                     bitmap
		places                  uint16
		tellf                   func(format string, words ...any)
	}
	super struct {
		marks        bool
		events, turn uint64
		places       uint16
		roles        [listed]uint16
		seat         seat
	}
)

func (d *disk) String() string { return fmt.Sprintf("%s (number %d)", d.name, d.number) }

func (s *story) add(blank *disk) {
	blank.seat, blank.next, blank.cut = seat{number: s.places}, copied, false
	for s.taken(blank.number) {
		blank.number++
	}
	s.tellf("%v is wiped and joins as a spare", blank)
	blank.super = super{places: s.places, roles: s.source().super.roles, seat: blank.seat}
	blank.intact, blank.super.roles[blank.number] = false, 0
	s.settle(blank)
}

func (s *story) assemble(first *disk) {
	s.events, s.legs, s.log, s.places = first.super.events, nil, first.log, first.super.places
	for _, each := range s.disks {
		same := each.super.turn == first.super.turn
		alike := each.super.events == first.super.events && each.super.roles == first.super.roles
		each.here = each.here && (same || !alike || each.kind == idle)
		if each.here && same && each.kind != idle {
			s.legs = append(s.legs, each)
		}
	}
	s.tellf("%v start", s.legs)
}

func (s *story) die() {
	victim := s.legs[s.dice.IntN(len(s.legs))]
	if victim.kind == dead || victim == s.source() {
		return
	}
	s.tellf("%v dies", victim)
	victim.here, victim.kind, victim.place = false, dead, ^uint16(0)
	s.update()
	s.legs = s.having(idle, whole+s.dice.IntN(2))
	s.settle()
	if len(s.legs) > 0 && s.toss(2) {
		blank := &disk{here: true, name: victim.name + "'"}
		s.graves, s.disks[slices.Index(s.disks, victim)] = append(s.graves, victim), blank
		s.add(blank)
	}
}

func (s *story) fill() {
	for place := range s.places {
		held := slices.ContainsFunc(s.legs, func(each *disk) bool { return each.place == place+1 })
		if spares := s.having(idle, idle); len(spares) > 0 && !held {
			each := spares[map[bool]int{true: len(spares) - 1}[s.chained]]
			each.kind, each.offset, each.place = each.next, 0, place+1
			s.tellf("%v takes a place of %d, copied whole: %t", each, s.places, each.next == copied)
			s.update()
		}
	}
}

func (s *story) finish() {
	copying := s.having(guided, copied)
	if len(copying) == 0 {
		return
	}
	mask := []uint64{s.log.marks, ^uint64(0)}[min(1, len(s.having(copied, copied)))]
	held, holes := s.union()
	for _, each := range copying {
		s.tellf("the copy ends on %v", each)
		each.data, each.offset = each.data&^mask|held&mask, ^uint64(0)
		each.holes = each.holes&^mask | holes&^held&mask
	}
	short := s.short() - len(copying)
	s.update()
	for _, each := range s.having(idle, copied) {
		each.next = []int{copied, each.next}[min(1, short)]
		each.kind, each.offset = []int{idle, whole, whole}[each.kind], 0
	}
	s.settle()
}

func (s *story) grow() {
	if s.places < 3 && s.short() == 0 && len(s.having(idle, idle)) > 0 {
		s.places++
		s.tellf("the array grows to %d places", s.places)
		s.settle()
	}
}

func (s *story) having(low, top int) []*disk {
	return slices.DeleteFunc(slices.Clone(s.legs), func(each *disk) bool {
		return each.kind < low || each.kind > top
	})
}

func (s *story) judge() {
	if s.chained {
		return
	}
	lost, torn := s.confirmed, uint64(0)
	for _, each := range slices.Concat(s.disks, s.graves) {
		if each.intact {
			lost &^= each.data
		}
	}
	for _, each := range s.having(whole, whole) {
		torn |= (each.data ^ s.source().data) &^ (each.holes | s.source().holes)
	}
	if lost|torn != 0 {
		s.fault = fmt.Sprintf("lost: write %d, torn: write %d", bits.Len64(lost), bits.Len64(torn))
	}
}

func (s *story) live() {
	acts := []func(){s.write, s.write, s.write, s.finish, s.finish, s.die, s.grow, s.update}
	if s.chained {
		acts = append(acts, s.giveUp)
	}
	for left := s.dice.IntN(len(acts)); left > 0 && len(s.legs) > 0; left-- {
		acts[s.dice.IntN(len(acts))]()
	}
	s.tellf("the system stops, in the middle of a superblock update: %t", len(s.legs) == 0)
}

func (s *story) offer(left *disk) {
	known := left.place > 0 && left.super.events >= s.log.cleared && !s.taken(left.number)
	owner := left.intact && left.data&^s.source().data != 0
	options, reason := s.ask(left, s.read())
	pick := slices.IndexFunc(options, func(each string) bool { return known || each != "--re-add" })
	s.tellf("%v, known: %t, with its own writes: %t: %v %v", left, known, owner, options, reason)
	s.back += min(1, pick+1)
	switch {
	case pick < 0:
		s.left += map[bool]int{false: 1}[owner]
	case known && options[pick] != "--add-spare":
		left.seat = seat{number: left.number}
		s.settle(left)
	default:
		s.add(left)
	}
}

func (s *story) read() []*disk {
	held, holes := s.union()
	if holes == 0 || holes&^held != 0 {
		return s.legs
	}
	forgiven := make([]*disk, 0, len(s.legs))
	for _, each := range s.legs {
		unmarked := *each
		unmarked.super.marks = false
		forgiven = append(forgiven, &unmarked)
	}

	return forgiven
}

func (s *story) settle(joined ...*disk) {
	s.legs = append(s.legs, joined...)
	s.update()
	s.fill()
}

func (s *story) short() int    { return int(s.places) - len(s.having(whole, whole)) }
func (s *story) source() *disk { return s.having(whole, whole)[0] }

func (s *story) start() {
	s.wear()
	s.dice.Shuffle(len(s.disks), reflect.Swapper(s.disks))
	for _, each := range s.disks {
		each.here, each.seat = !s.toss(3) && !each.broken, each.super.seat
		each.next = []int{copied, guided, copied, guided}[each.kind]
	}
	first := slices.IndexFunc(s.disks, func(d *disk) bool { return d.here && d.kind == whole })
	if first < 0 {
		return
	}
	s.assemble(s.disks[first])
	s.renew()
	for _, left := range s.disks {
		if left.here && len(s.legs) > 0 && !slices.Contains(s.legs, left) {
			s.offer(left)
		}
	}
	s.live()
}

func (s *story) taken(number uint16) bool {
	return slices.ContainsFunc(s.legs, func(each *disk) bool { return each.number == number })
}

func (s *story) toss(sides int) bool { return s.dice.IntN(sides) == 0 }

func (s *story) union() (held, holes uint64) {
	for _, each := range s.having(whole, whole) {
		held, holes = held|each.data, holes|each.holes
	}

	return held, holes
}

func (s *story) update() {
	cut := s.toss(32)
	s.events, s.turn = s.events+1, s.turn+1
	s.log.marks = []uint64{0, s.log.marks}[min(1, s.short())]
	written := super{events: s.events, places: s.places, turn: s.turn}
	for _, each := range s.legs {
		written.roles[each.number] = each.place
	}
	for _, each := range s.having(idle, whole) {
		each.log, written.seat = s.log, each.seat
		if !cut || s.toss(2) {
			written.marks = each.holes != 0
			each.intact, each.super = each.kind == whole, written
		}
	}
	s.judge()
	if cut || s.fault != "" {
		s.legs = nil
	}
}

func (s *story) write() {
	s.update()
	block := s.confirmed + 1
	s.log.cleared = []uint64{s.events, s.log.cleared}[min(1, s.short())]
	s.log.marks |= block
	if s.marred && s.short() < int(s.places)-1 && s.toss(4) {
		held := s.having(whole, whole)
		victim := held[s.dice.IntN(len(held))]
		s.tellf("write %d fails on %v, which marks it", bits.Len64(block), victim)
		victim.holes, victim.super.marks = victim.holes|block, true
	}
	for _, each := range s.having(guided, whole) {
		if each.holes&block != 0 {
			continue
		}
		s.tellf("write %d lands on %v", bits.Len64(block), each)
		each.data, each.log, s.confirmed = each.data|block, s.log, s.confirmed|block
	}
	s.update()
}

func (b *super) bytes() []byte {
	content, sum := make([]byte, 4096), uint64(0)
	features := []uint64{1, 131, 3, 1}[b.seat.kind] | map[bool]uint64{true: 8}[b.marks]
	for at, value := range map[int]uint64{
		0: 1<<32 | 0xa92b4efc, 8: features, 16: 18, 24: 108, 72: 1,
		88: uint64(b.places) << 32, 80: 1 << 20, 96: 8, 128: 2048, 136: 1 << 20, 144: 8,
		152: b.seat.offset, 160: uint64(b.seat.number), 200: b.events, 216: listed << 32,
	} {
		binary.LittleEndian.PutUint64(content[at:], value)
	}
	for number, place := range b.roles {
		binary.LittleEndian.PutUint16(content[256+2*number:], place-1)
	}
	for at := 0; at < 256+2*listed; at += 4 {
		sum += uint64(binary.LittleEndian.Uint32(content[at:]))
	}
	binary.LittleEndian.PutUint32(content[216:], uint32(sum)+uint32(sum>>32))

	return content
}

func TestNoStoryLosesAWrite(t *testing.T) {
	t.Parallel()
	for _, shape := range [][2]uint16{{2, 1}, {3, 1}, {2, 2}, {3, 2}, {4, 2}, {3, 3}, {4, 3}} {
		name := fmt.Sprintf("%d disks, %d places", shape[0], shape[1])
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			keepsEachWrite(t, shape, stories, play)
		})
		t.Run(name+", bad blocks", func(t *testing.T) {
			t.Parallel()
			keepsEachWrite(t, shape, stories/4, mar)
		})
	}
}

func consult(left *disk, inside []*disk) ([]string, error) {
	legs := make([]*halves.Leg, 0, len(inside)+1)
	for _, each := range append([]*disk{left}, inside...) {
		leg, err := halves.Read(each.super.bytes())
		if err != nil {
			panic(err)
		}
		legs = append(legs, leg)
	}

	option, err := halves.Return(legs[0], legs[1:])

	return strings.Fields(option), err
}

func keepsEachWrite(
	t *testing.T, shape [2]uint16, seeds uint64,
	tell func([2]uint16, uint64, rule, func(string, ...any)) *story,
) {
	t.Helper()
	var back, left int
	for seed := range seeds {
		tale := tell(shape, seed, consult, func(string, ...any) {})
		found := newStart(tale)
		tale.fault = cmp.Or(tale.fault, found.choose(), found.newest())
		if tale.fault != "" {
			tell(shape, seed, consult, t.Logf)
			t.Fatalf("seed %d: %s", seed, tale.fault)
		}
		back, left = back+tale.back, left+tale.left
	}
	t.Logf("%d came back, %d had nothing of their own and were left out", back, left)
}

func mar(shape [2]uint16, seed uint64, ask rule, tellf func(string, ...any)) *story {
	dice := rand.New(rand.NewPCG(seed, seed))

	return playOn(&story{ask: ask, marred: true, dice: dice, tellf: tellf}, shape)
}

func play(shape [2]uint16, seed uint64, ask rule, tellf func(string, ...any)) *story {
	return playOn(&story{ask: ask, dice: rand.New(rand.NewPCG(seed, seed)), tellf: tellf}, shape)
}

func playOn(tale *story, shape [2]uint16) *story {
	first := super{events: 10, places: shape[1]}
	copy(first.roles[:first.places], []uint16{1, 2, 3})
	for number := range shape[0] {
		place, name := first.roles[number], fmt.Sprintf("disk %d", number)
		first.seat = seat{kind: whole * min(1, int(place)), number: number, place: place}
		each := &disk{intact: place > 0, name: name, next: copied, seat: first.seat, super: first}
		tale.disks = append(tale.disks, each)
	}
	tale.legs, tale.places, tale.events = slices.Clone(tale.disks), first.places, first.events
	tale.live()
	for left := 2 + tale.dice.IntN(15); left > 0 && tale.fault == ""; left-- {
		tale.start()
	}

	return tale
}
