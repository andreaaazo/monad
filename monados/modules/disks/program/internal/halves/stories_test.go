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
	forced, busy, calm                = 0, 1, 2
	idle, guided, copied, whole, dead = 0, 1, 2, 3, 4
	listed                            = 128
	stories                           = 20000
)

type (
	bitmap struct{ cleared, marks uint64 }
	disk   struct {
		seat

		data, holes, stale        uint64
		broken, cut, here, intact bool
		outdated                  bool
		log                       bitmap
		name                      string
		next, ran                 int
		roll                      roll
		before, super             super
	}
	roll struct {
		names   []uint64
		reduced bool
		shared  moment
		since   uint64
	}
	moment struct{ events, turn uint64 }
	rule   func(left *disk, inside []*disk, named []uint64) ([]string, error)
	seat   struct {
		kind             int
		number, place    uint16
		identity, offset uint64
	}
	story struct {
		ask                     rule
		chained, marred         bool
		back, left, run         int
		clock                   uint64
		clocks, dice            *rand.Rand
		disks, graves, legs     []*disk
		confirmed, events, turn uint64
		drawn                   uint64
		dirty, rolls            bool
		fault                   string
		log                     bitmap
		places                  uint16
		tellf                   func(format string, words ...any)
	}
	super struct {
		marks                 bool
		cleared, events, turn uint64
		second                uint64
		places                uint16
		roles                 [listed]uint16
		seat                  seat
	}
)

func (d *disk) String() string { return fmt.Sprintf("%s (number %d)", d.name, d.number) }

func (d *disk) takes(written *super) {
	moment := d.super.cleared
	d.intact, d.super = d.kind == whole, *written
	if d.outdated {
		d.super.cleared = moment
	}
}

func (s *story) add(blank *disk) {
	typed := s.toss(4)
	if !typed && !s.announce(blank) {
		return
	}
	s.drawn++
	blank.seat, blank.next, blank.cut = seat{number: s.places, identity: s.drawn}, copied, false
	for s.taken(blank.number) {
		blank.number++
	}
	s.tellf("%v is wiped and joins as a spare, typed by a person: %t", blank, typed)
	blank.before, blank.stale, blank.super = super{}, blank.data, s.source().super
	blank.super.marks, blank.super.seat = false, blank.seat
	blank.intact, blank.super.roles[blank.number] = false, 0
	if s.toss(32) {
		s.tellf("the power goes before md knows it")
		s.legs = nil

		return
	}
	s.dirty = s.dirty || s.short() > 0 && s.toss(2)
	s.settle(blank)
	if !typed && len(s.legs) > 0 {
		s.writeDown(roll{names: s.names()})
	}
}

func (s *story) announce(blank *disk) bool {
	before := s.source().roll
	now := before
	now.names = s.names()
	if slices.Contains(before.names, blank.identity) {
		now.names = append(now.names, blank.identity)
	}
	s.writeDown(now)
	if blank.super.places > 0 && s.toss(32) {
		s.tellf("the power goes before %v is wiped", blank)
		s.legs = nil
	}

	return len(s.legs) > 0
}

func (s *story) assemble(first *disk) {
	s.events, s.legs, s.log, s.places = first.super.events, nil, first.log, first.super.places
	s.log.cleared = first.super.cleared
	if first.outdated {
		s.tellf("md finds the bitmap of %v older than its superblock", first)
		s.log = bitmap{cleared: s.events, marks: ^uint64(0)}
	}
	s.clock, s.run = []uint64{0, s.clock + 100}[min(1, s.clocks.IntN(4))], s.run+1
	for _, each := range s.disks {
		same := each.super.turn == first.super.turn
		alike := each.super.events == first.super.events && each.super.roles == first.super.roles
		each.here = each.here && (same || !alike || each.kind == idle)
		if each.here && same && each.kind != idle {
			each.outdated, each.ran, each.super.cleared = false, s.run, s.log.cleared
			s.legs = append(s.legs, each)
		}
	}
	s.tellf("%v start", s.legs)
}

func (s *story) counts(change int) {
	quiet := change != forced && s.short() == 0
	if quiet && change == calm && s.rolls {
		s.events, s.rolls = s.events-1, false
		s.log.cleared = min(s.log.cleared, s.events)
	} else {
		s.events, s.rolls = s.events+1, quiet
	}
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

func (s *story) enroll() {
	if len(s.legs) == 0 {
		return
	}
	now, before := roll{names: s.names()}, s.source().roll
	if s.short() > 0 {
		shared, sure := before.shared, true
		if !before.reduced {
			shared, sure = s.parting()
		}
		now.reduced, now.since = true, s.log.cleared
		if sure && s.named() != nil && (!before.reduced || before.since == now.since) {
			now.names, now.shared = before.names, shared
		}
	}
	s.writeDown(now)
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
		each.roll = s.source().roll
		each.data, each.offset = each.data&^mask|held&mask, ^uint64(0)
		each.stale = 0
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
	if s.dirty && len(s.legs) > 0 && s.toss(2) {
		s.update()
	}
	s.dirty, s.rolls = false, false
	s.tellf("the system stops, in the middle of a superblock update: %t", len(s.legs) == 0)
}

func (s *story) named() []uint64 {
	record := s.source().roll.names
	if slices.ContainsFunc(s.names(), func(name uint64) bool {
		return !slices.Contains(record, name)
	}) {
		return nil
	}

	return record
}

func (s *story) names() []uint64 {
	held := s.having(idle, whole)
	names := make([]uint64, 0, len(held))
	for _, each := range held {
		names = append(names, each.identity)
	}

	return names
}

func (s *story) offer(left *disk) {
	known := left.place > 0 && left.super.events >= s.log.cleared && !s.taken(left.number)
	owner := left.intact && left.data&^s.source().data != 0
	options, reason := s.ask(left, s.read(), s.proves(left))
	pick := slices.IndexFunc(options, func(each string) bool { return known || each != "--re-add" })
	s.tellf("%v, known: %t, with its own writes: %t: %v %v", left, known, owner, options, reason)
	s.back += min(1, pick+1)
	switch {
	case pick < 0:
		s.left += map[bool]int{false: 1}[owner]
	case known && options[pick] != "--add-spare":
		left.seat = seat{number: left.number, identity: left.identity}
		s.settle(left)
	default:
		s.add(left)
	}
}

func (s *story) parting() (shared moment, sure bool) {
	for _, each := range s.having(whole, whole) {
		ran := moment{events: each.before.events, turn: each.before.turn}
		switch {
		case s.log.cleared < ran.events:
		case ran.turn == 0, shared.turn > 0 && shared != ran:
			return moment{}, false
		default:
			shared = ran
		}
	}

	return shared, true
}

func (s *story) proves(left *disk) []uint64 {
	shared := s.source().roll.shared
	if shared.turn > 0 && !left.super.leg().Alongside(int64(shared.turn), shared.events) {
		return nil
	}

	return s.named()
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
	for _, each := range joined {
		each.ran = s.run
	}
	s.legs = append(s.legs, joined...)
	s.update()
	s.fill()
}

func (s *story) short() int    { return int(s.places) - len(s.having(whole, whole)) }
func (s *story) source() *disk { return s.having(whole, whole)[0] }

func (s *story) start() {
	s.wear()
	s.unearth()
	s.dice.Shuffle(len(s.disks), reflect.Swapper(s.disks))
	for _, each := range s.disks {
		each.here, each.seat = !s.toss(3) && !each.broken, each.super.seat
		each.before = each.super
		each.next = []int{copied, guided, copied, guided}[each.kind]
	}
	first := slices.IndexFunc(s.disks, func(d *disk) bool { return d.here && d.kind == whole })
	if first < 0 {
		return
	}
	s.assemble(s.disks[first])
	s.enroll()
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

func (s *story) unearth() {
	if len(s.graves) > 0 && s.toss(3) {
		grave, at := s.dice.IntN(len(s.graves)), s.dice.IntN(len(s.disks))
		s.tellf("%v is declared again in the place of %v", s.graves[grave], s.disks[at])
		s.graves[grave].broken = false
		s.graves[grave], s.disks[at] = s.disks[at], s.graves[grave]
	}
}

func (s *story) union() (held, holes uint64) {
	for _, each := range s.having(whole, whole) {
		held, holes = held|each.data, holes|each.holes
	}

	return held, holes
}

func (s *story) update() { s.updates(forced) }

func (s *story) updates(change int) {
	cut := s.toss(32)
	s.counts(change)
	s.clock, s.turn = s.clock+s.clocks.Uint64N(2), s.turn+1
	s.log.marks = []uint64{0, s.log.marks}[min(1, s.short())]
	written := super{
		cleared: s.log.cleared, events: s.events, places: s.places, turn: s.turn,
		second: s.clock,
	}
	for _, each := range s.legs {
		written.roles[each.number] = each.place
	}
	for _, each := range s.having(idle, whole) {
		each.log, written.seat = s.log, each.seat
		if !cut || s.toss(2) {
			written.marks = each.holes != 0
			each.outdated = cut && s.toss(10)
			each.takes(&written)
		}
	}
	s.judge()
	if cut || s.fault != "" {
		s.legs = nil
	}
}

func (s *story) write() {
	if !s.dirty {
		s.dirty = true
		s.updates(busy)
	}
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
		if s.toss(2) {
			each.super.cleared = s.log.cleared
		}
		if each.holes&block != 0 {
			continue
		}
		s.tellf("write %d lands on %v", bits.Len64(block), each)
		each.data, each.log, s.confirmed = each.data|block, s.log, s.confirmed|block
	}
	if s.toss(2) {
		s.dirty = false
		s.updates(calm)
	}
}

func (s *story) writeDown(now roll) {
	for _, each := range s.having(whole, whole) {
		each.roll = now
	}
}

func (b *super) bytes() []byte {
	content, sum := make([]byte, 8192), uint64(0)
	features := []uint64{1, 131, 3, 1}[b.seat.kind] | map[bool]uint64{true: 8}[b.marks]
	for _, field := range [][2]uint64{
		{0, 1<<32 | 0xa92b4efc},
		{8, features},
		{16, 18},
		{24, 108},
		{72, 1},
		{80, 1 << 20},
		{88, uint64(b.places) << 32},
		{96, 8},
		{128, 2048},
		{136, 1 << 20},
		{144, 8},
		{152, b.seat.offset},
		{160, uint64(b.seat.number)},
		{168, b.seat.identity},
		{192, b.second},
		{200, b.events},
		{216, listed << 32},
		{4096, 4<<32 | 0x6d746962},
		{4104, 18},
		{4112, 108},
		{4128, b.cleared},
	} {
		binary.LittleEndian.PutUint64(content[field[0]:], field[1])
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

func (b *super) leg() *halves.Leg {
	leg, err := halves.Read(b.bytes())
	if err != nil {
		panic(err)
	}

	return leg
}

func consult(left *disk, inside []*disk, named []uint64) ([]string, error) {
	legs, record := make([]*halves.Leg, 0, len(inside)), make([]halves.Identity, len(named))
	for _, each := range inside {
		legs = append(legs, each.super.leg())
	}
	for at, name := range named {
		binary.LittleEndian.PutUint64(record[at][:], name)
	}
	option, err := halves.Return(left.super.leg(), legs, record)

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
		tale.fault = cmp.Or(tale.fault, found.choose(), found.newest(), found.pairs())
		if tale.fault != "" {
			tell(shape, seed, consult, t.Logf)
			t.Fatalf("seed %d: %s", seed, tale.fault)
		}
		back, left = back+tale.back, left+tale.left
	}
	t.Logf("%d came back, %d had nothing of their own and were left out", back, left)
}

func mar(shape [2]uint16, seed uint64, ask rule, tellf func(string, ...any)) *story {
	return playOn(&story{ask: ask, marred: true, tellf: tellf}, shape, seed)
}

func play(shape [2]uint16, seed uint64, ask rule, tellf func(string, ...any)) *story {
	return playOn(&story{ask: ask, tellf: tellf}, shape, seed)
}

func playOn(tale *story, shape [2]uint16, seed uint64) *story {
	tale.dice, tale.clocks = rand.New(rand.NewPCG(seed, seed)), rand.New(rand.NewPCG(seed, 2))
	first := super{cleared: 10 * tale.dice.Uint64N(2), events: 10, places: shape[1]}
	copy(first.roles[:first.places], []uint16{1, 2, 3})
	for number := range shape[0] {
		place, name := first.roles[number], fmt.Sprintf("disk %d", number)
		first.seat = seat{
			kind: whole * min(1, int(place)), number: number, place: place,
			identity: uint64(number) + 1,
		}
		each := &disk{intact: place > 0, name: name, next: copied, seat: first.seat, super: first}
		tale.disks = append(tale.disks, each)
	}
	tale.legs, tale.places, tale.events = slices.Clone(tale.disks), first.places, first.events
	tale.drawn = uint64(shape[0])
	tale.writeDown(roll{names: tale.names()})
	tale.live()
	for left := 2 + tale.dice.IntN(15); left > 0 && tale.fault == ""; left-- {
		tale.start()
	}

	return tale
}
