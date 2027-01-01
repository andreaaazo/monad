// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package halves judges a disk that was out of a mirrored array while the others ran: whether
// it may hold writes that they lack, and how it comes back when it holds none.
//
//nolint:maintidx,wrapcheck // Each rule is one explicit function, and each error says its reason.
package halves

import (
	"bytes"
	"cmp"
	"encoding/binary"
	"errors"
	"slices"
)

// Anew is the option of mdadm that brings a leg back: it writes the leg over whole, and gives it
// a number that is never one of the first two. No other one does both.
const Anew = "--add-spare"

const (
	magic   = 0xa92b4efc
	version = 1
	mirror  = 1

	atMagic    = 0
	atVersion  = 4
	atFeatures = 8
	atArray    = 16
	atLevel    = 72
	atSize     = 92
	atBitmap   = 96
	atNumber   = 160
	atIdentity = 168
	atSecond   = 192
	atCounter  = 200
	atChecksum = 216
	atCount    = 220
	atRoles    = 256

	atOwner   = 8
	atCleared = 32
	bitmap    = 0x6d746962
	beside    = 8

	block  = 4096
	erased = 512
	wide   = 4
	narrow = 2
	most   = (block - atRoles) / narrow

	mapped     = 1
	unfinished = 2
	unwritable = 8
	replacing  = 16
	resumed    = 128
	known      = mapped | unfinished | unwritable | replacing | resumed

	idle = 0xffff

	first = 2

	margin = 1

	seconds = 1<<40 - 1

	byteBits = 8
	wordBits = 32
)

var (
	// ErrApart says that a leg may hold writes of its own.
	ErrApart = errors.New("it stays out: it may hold writes that the disks in use lack")
	// ErrStranger says that no leg in use tells of the array of this one.
	ErrStranger = errors.New("it stays out: no disk in use is a whole copy of its array")
	// ErrUnsure says that no named leg is one to start from.
	ErrUnsure = errors.New("no disk named holds a whole copy that no other disk went on from")
	// ErrErased says that mdadm erased the superblock: it does so just before it writes the one of
	// a leg that enters, and when it is told to.
	ErrErased = errors.New("it stays out: its superblock was erased")
	// ErrUnread says that a superblock is not one that this package can judge.
	ErrUnread = errors.New("it stays out: its superblock is not that of a mirror, or is broken")
)

// Leg is what the superblock of a leg says: the number md gave it, and the place that each
// number held in the array at its last write. With the bitmap that follows, it also says the last
// moment when the leg was written in a whole array.
type Leg struct {
	places   []uint32
	counter  uint64
	moment   uint64
	second   uint64
	array    [16]byte
	identity Identity
	features uint32
	number   uint32
	size     uint32
	mapped   bool
}

// Identity is what mdadm draws for a leg each time that it adds it to an array.
type Identity [16]byte

// Read decodes a superblock, the 4096 bytes that md keeps 4096 bytes after the start of a leg, and
// the first 4096 bytes of the bitmap when they follow.
func Read(content []byte) (*Leg, error) {
	if len(content) != block && len(content) != block+block {
		return nil, ErrUnread
	}
	if bytes.Equal(content[:erased], make([]byte, erased)) {
		return nil, ErrErased
	}
	content, log := content[:block], content[block:]
	field := func(at int) uint32 { return binary.LittleEndian.Uint32(content[at:]) }
	if field(atCount) > most {
		return nil, ErrUnread
	}
	leg := &Leg{
		places: make([]uint32, field(atCount)), array: [16]byte(content[atArray:]),
		features: field(atFeatures), number: field(atNumber), size: field(atSize),
		counter:  binary.LittleEndian.Uint64(content[atCounter:]),
		identity: Identity(content[atIdentity:]),
		second:   binary.LittleEndian.Uint64(content[atSecond:]) & seconds,
	}
	for number := range leg.places {
		at := atRoles + narrow*number
		leg.places[number] = uint32(binary.LittleEndian.Uint16(content[at:]))
	}
	for at, want := range map[int]uint32{
		atMagic: magic, atVersion: version, atLevel: mirror,
		atChecksum: checksum(content[:atRoles+narrow*len(leg.places)]),
	} {
		if field(at) != want {
			return nil, ErrUnread
		}
	}
	if leg.features&^known != 0 || int(leg.number) >= len(leg.places) {
		return nil, ErrUnread
	}
	leg.maps(log, field(atBitmap))

	return leg, nil
}

// Choose gives the legs that may run together, of all those found: the one of the named that is
// whole and wrote last by the counter of md, the first of two alike, and those that ran with it,
// and with each other, to the end. When another leg went on from that one, it gives none.
func Choose(named, found []*Leg) ([]*Leg, error) {
	last := latest(named)
	if last == nil || slices.ContainsFunc(found, last.outlived) {
		return nil, ErrUnsure
	}
	together := []*Leg{last}
	for _, leg := range slices.SortedStableFunc(slices.Values(found), later) {
		if !slices.ContainsFunc(together, leg.apart) {
			together = append(together, leg)
		}
	}

	return together, nil
}

// Newest gives the legs that ran together to the end and wrote last, of all those found, the ones
// being copied and the spares too: these also tell which leg went on. It gives none when another
// may hold writes that these lack: one is merely old only by its own places, which say that it
// still ran with one of these when it was last written.
func Newest(found []*Leg) ([]*Leg, error) {
	together, err := Choose(found, found)
	if err != nil {
		return nil, err
	}
	for _, leg := range found {
		if slices.Contains(together, leg) {
			continue
		}
		if _, err = Return(leg, together, nil); err != nil {
			return nil, err
		}
	}

	return together, nil
}

// Return judges a leg that is out of its array by those that are in it, the ones being copied
// too, and by the legs that the array had once it last changed them, as those in it wrote down. It
// gives the option of mdadm that brings it back, or why it must stay as it is: then nothing may be
// written on it.
func Return(left *Leg, inside []*Leg, named []Identity) (option string, reason error) {
	whole := slices.DeleteFunc(slices.Clone(inside), func(held *Leg) bool {
		return held.array != left.array || !held.whole() || held.features&unwritable != 0
	})
	switch {
	case len(whole) == 0:
		return "", ErrStranger
	case (left.Spare() || left.cut() || left.whole()) &&
		slices.ContainsFunc(whole, left.precedes),
		left.recorded(named) && slices.ContainsFunc(whole, left.parted):
		return Anew, nil
	default:
		return "", ErrApart
	}
}

// Alongside says that the leg was last written at that second, for that many times: with a leg that
// was too, by one update of their array.
func (leg *Leg) Alongside(second int64, count uint64) bool {
	return second > 0 && leg.second == uint64(second) && leg.counter == count
}

// Forgiven gives the leg once all that its array holds was read: the blocks that it could not
// write hold nothing then.
func (leg *Leg) Forgiven() *Leg {
	forgiven := *leg
	forgiven.features &^= unwritable

	return &forgiven
}

// Identity gives what tells this leg from every other one, and from itself added again.
func (leg *Leg) Identity() Identity {
	return leg.identity
}

// Moment gives the counter of the leg at the last write of its array when it was whole, as its
// bitmap has it: none without a bitmap.
func (leg *Leg) Moment() uint64 {
	return leg.moment
}

// Spare says that the leg was a spare: it had no place in its array, and was not faulty.
func (leg *Leg) Spare() bool {
	return leg.place() == idle
}

// Vouches says that the leg, in use, held all that a spare ever did, so that no copy on the spare
// was cut: the spare lists it by a number that md gives once.
func (leg *Leg) Vouches(spare *Leg) bool {
	return spare.array == leg.array && leg.whole() && leg.features&unwritable == 0 &&
		leg.number < first && spare.Spare() && spare.precedes(leg)
}

func (leg *Leg) apart(other *Leg) bool {
	return leg.array != other.array || leg.size != other.size || leg.number == other.number ||
		!leg.lists(other) || !other.lists(leg) ||
		max(leg.counter, other.counter)-min(leg.counter, other.counter) > margin ||
		max(leg.number, other.number) >= first && !leg.ended(other)
}

func (leg *Leg) cut() bool {
	return leg.place() < leg.size && leg.features&unfinished != 0
}

// ended says that one update of md was the last of both legs: it writes one counter, one second and
// the same places in each superblock.
func (leg *Leg) ended(other *Leg) bool {
	return leg.counter == other.counter && leg.second == other.second &&
		slices.Equal(leg.places, other.places)
}

func (leg *Leg) lists(other *Leg) bool {
	return int(other.number) < len(leg.places) && other.place() < other.size &&
		leg.places[other.number] == other.place()
}

// maps takes the last whole moment from a bitmap, when it is that of the array of the leg.
func (leg *Leg) maps(log []byte, offset uint32) {
	if len(log) > 0 && leg.features&mapped != 0 && offset == beside &&
		binary.LittleEndian.Uint32(log) == bitmap && [16]byte(log[atOwner:]) == leg.array {
		leg.mapped, leg.moment = true, binary.LittleEndian.Uint64(log[atCleared:])
	}
}

func (leg *Leg) outlived(by *Leg) bool {
	return by.array == leg.array && by.whole() && by.counter >= leg.counter &&
		by.apart(leg) && leg.precedes(by)
}

// parted says that the leg went no further than the last moment that it shares with one in use: any
// number that it had given again since would have moved its counter more.
func (leg *Leg) parted(held *Leg) bool {
	return leg.mapped && held.mapped && held.size == leg.size && held.number != leg.number &&
		leg.lists(held) && leg.counter-leg.moment <= margin &&
		leg.moment <= held.moment && held.moment <= leg.counter
}

func (leg *Leg) place() uint32 {
	return leg.places[leg.number]
}

func (leg *Leg) precedes(held *Leg) bool {
	return held.size == leg.size && held.number != leg.number &&
		(held.number < first || leg.place() == idle) &&
		int(held.number) < len(leg.places) && leg.places[held.number] < leg.size
}

func (leg *Leg) recorded(named []Identity) bool {
	return leg.whole() && slices.Contains(named, leg.identity)
}

func (leg *Leg) whole() bool {
	return leg.place() < leg.size && leg.features&^(mapped|unwritable) == 0
}

func latest(named []*Leg) *Leg {
	var last *Leg
	for _, leg := range named {
		if leg.whole() && (last == nil || leg.counter > last.counter || last.outlived(leg)) {
			last = leg
		}
	}

	return last
}

func later(one, other *Leg) int {
	return cmp.Compare(other.counter, one.counter)
}

func checksum(content []byte) uint32 {
	sum := uint64(0)
	for at := 0; at < len(content); at += narrow {
		half := uint64(binary.LittleEndian.Uint16(content[at:]))
		if at < atChecksum || at >= atCount {
			sum += half << (byteBits * (at % wide))
		}
	}

	return uint32(sum) + uint32(sum>>wordBits)
}
