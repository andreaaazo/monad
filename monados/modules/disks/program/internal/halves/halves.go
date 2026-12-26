// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package halves judges a disk that was out of a mirrored array while the others ran: whether
// it may hold writes that they lack, and how it comes back when it holds none.
//
//nolint:maintidx // The superblock and the rule are each one explicit function.
package halves

import (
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
	atNumber   = 160
	atChecksum = 216
	atCount    = 220
	atRoles    = 256

	block  = 4096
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

	byteBits = 8
	wordBits = 32
)

var (
	// ErrApart says that a leg may hold writes of its own, and how a person can rule that out.
	ErrApart = errors.New("it stays out, as it may hold writes that the disks in use lack: " +
		"mdadm --add-spare would write over all of it. That is safe only on a server with two " +
		"disks, that never had another, when mdadm --examine of this one says Array State : AA " +
		"and mdadm --examine-badblocks of the one in use says that its list is empty. " +
		"Otherwise leave it out")
	// ErrStranger says that no leg in use tells of the array of this one.
	ErrStranger = errors.New("it stays out: no disk in use is a whole copy of its array")
	// ErrUnread says that a superblock is not one that this package can judge.
	ErrUnread = errors.New("it stays out: its superblock is not that of a mirror, or is broken")
)

// Leg is what the superblock of a leg says: the number md gave it, and the place that each
// number held in the array at its last write.
type Leg struct {
	places   []uint32
	array    [16]byte
	features uint32
	number   uint32
	size     uint32
}

// Read decodes a superblock, the 4096 bytes that md keeps 4096 bytes after the start of a leg.
func Read(content []byte) (*Leg, error) {
	if len(content) != block {
		return nil, ErrUnread
	}
	field := func(at int) uint32 { return binary.LittleEndian.Uint32(content[at:]) }
	if field(atCount) > most {
		return nil, ErrUnread
	}
	leg := &Leg{
		places: make([]uint32, field(atCount)), array: [16]byte(content[atArray:]),
		features: field(atFeatures), number: field(atNumber), size: field(atSize),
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

	return leg, nil
}

// Return judges a leg that is out of its array by those that are in it, the ones being copied
// too. It gives the option of mdadm that brings it back, or why it must stay as it is: then
// nothing may be written on it.
func Return(left *Leg, inside []*Leg) (option string, reason error) {
	whole := slices.DeleteFunc(slices.Clone(inside), func(held *Leg) bool {
		return held.array != left.array || !held.whole()
	})
	switch {
	case len(whole) == 0:
		return "", ErrStranger
	case (left.place() == idle || left.cut() || left.whole()) &&
		slices.ContainsFunc(whole, left.precedes):
		return Anew, nil
	default:
		return "", ErrApart
	}
}

func (leg *Leg) cut() bool {
	return leg.place() < leg.size && leg.features&unfinished != 0
}

func (leg *Leg) place() uint32 {
	return leg.places[leg.number]
}

func (leg *Leg) precedes(held *Leg) bool {
	return held.size == leg.size && held.number != leg.number &&
		(held.number < first || leg.place() == idle) &&
		int(held.number) < len(leg.places) && leg.places[held.number] < leg.size
}

func (leg *Leg) whole() bool {
	return leg.place() < leg.size && leg.features&^mapped == 0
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
