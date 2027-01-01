// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package layout works out what each disk of a server holds, from the disks that its
// owner chose, and says what that keeps.
//
//nolint:maintidx // Each step of the rule stays explicit.
package layout

import (
	"cmp"
	"slices"
	"uuid"

	"github.com/andreaaazo/monad/monados/installer/program/internal/machine"
)

// Least is the size of the smallest disk a server takes, in bytes.
const Least = 40_000_000_000

const (
	fast  = "fast"
	large = "large"
	none  = "none"

	btrfsStack = "btrfs"
	mdStack    = "md"

	hdd  = "hdd"
	nvme = "nvme"
	ssd  = "ssd"
)

const (
	backupTable = 33
	sector      = 512
	mebibyte    = 1 << 20

	firstPart   = 1
	leastData   = 1 << 10
	leastShare  = 64
	nearTenths  = 9
	pair        = 2
	smallDisk   = 128_000_000_000
	smallSystem = 24 << 10
	spared      = 64
	startPart   = 4 << 10
	systemSize  = 64 << 10
	tenths      = 10
)

// Disk is a disk of a server, as its host file writes it.
type Disk struct {
	Device string `json:"device"`
	Set    string `json:"set"`
	Type   string `json:"type"`
}

// Partner is the disk that holds the copy of a lone fast one, and the MiB of that copy.
type Partner struct {
	Device string `json:"device"`
	Size   uint64 `json:"size"`
}

// Layout is what a host file says of the disks of a server, its sizes in MiB.
type Layout struct {
	Partner    *Partner `json:"partner"`
	FastStack  string   `json:"fastStack"`
	Stick      string   `json:"stick"`
	Disks      []Disk   `json:"disks"`
	rooms      []uint64
	given      uint64
	SystemSize uint64 `json:"systemSize"`
}

type order func(plan *Layout, left, right int) int

// Ways works out the layouts of the disks that the owner chose, each of Least bytes or
// more: the fastest one, then the roomiest, when the first gives up more than a tenth.
func Ways(chosen []machine.Disk) []*Layout {
	fastest, roomiest := work(chosen, faster), work(chosen, roomier)
	if fastest.data()*tenths < roomiest.data()*nearTenths {
		return []*Layout{fastest, roomiest}
	}

	return []*Layout{fastest}
}

func (plan *Layout) count(set string) int {
	found := 0
	for _, held := range plan.Disks {
		if held.Set == set {
			found++
		}
	}

	return found
}

func (plan *Layout) data() uint64 { return plan.kept(fast) + plan.kept(large) }

func (plan *Layout) isAlone() bool { return len(plan.Disks) == 1 }

func (plan *Layout) mirror(better order) {
	lone := slices.IndexFunc(plan.Disks, func(held Disk) bool { return held.Set == fast })
	var most uint64
	for other, room := range plan.rooms {
		if other != lone {
			most = max(most, room)
		}
	}
	most = min(most, plan.rooms[lone])
	partner := plan.partnerOf(lone, most/tenths*nearTenths, better)
	if plan.rooms[partner]+spared <= plan.rooms[lone] {
		lone, partner = partner, lone
		plan.Disks[lone].Set, plan.Disks[partner].Set = fast, none
	}

	plan.rooms[lone] -= spared
	if !plan.isAlone() {
		copied := plan.rooms[lone]
		plan.Partner = &Partner{Device: plan.Disks[partner].Device, Size: copied}
		plan.rooms[partner] -= copied
		plan.given = most - min(most, copied+spared)
	}
}

func (plan *Layout) partnerOf(lone int, near uint64, better order) int {
	partner := lone
	for other, room := range plan.rooms {
		if other != lone && room >= near && (partner == lone || better(plan, other, partner) > 0) {
			partner = other
		}
	}

	return partner
}

func (plan *Layout) share() {
	var left []int
	for position, held := range plan.Disks {
		if held.Set == none && plan.rooms[position] >= leastData {
			left = append(left, position)
		}
	}
	slices.SortFunc(left, func(one, other int) int {
		return cmp.Compare(plan.rooms[other], plan.rooms[one])
	})
	if len(left) > pair && plan.rooms[left[pair]] < plan.rooms[left[pair-1]]/leastShare {
		left = left[:pair]
	}
	if len(left) == 1 {
		return
	}
	for _, position := range left {
		plan.Disks[position].Set = large
	}
}

func bySpeed(left, right string) int {
	speeds := []string{hdd, ssd, nvme}

	return slices.Index(speeds, left) - slices.Index(speeds, right)
}

func end(size uint64) uint64 {
	return (size/sector - backupTable) / (mebibyte / sector)
}

func faster(plan *Layout, left, right int) int {
	return cmp.Or(
		bySpeed(plan.Disks[left].Type, plan.Disks[right].Type), roomier(plan, left, right),
	)
}

func roomier(plan *Layout, left, right int) int {
	return cmp.Compare(plan.rooms[left], plan.rooms[right])
}

func work(chosen []machine.Disk, better order) *Layout {
	plan := &Layout{
		FastStack: btrfsStack, Stick: uuid.NewV4().String(), SystemSize: systemSize,
	}
	quickest := slices.MaxFunc(chosen, func(left, right machine.Disk) int {
		return bySpeed(left.Type, right.Type)
	})
	for _, disk := range chosen {
		set := none
		if disk.Type == quickest.Type {
			set = fast
		}
		plan.Disks = append(plan.Disks, Disk{Device: disk.Link(), Set: set, Type: disk.Type})
		if disk.Size < smallDisk {
			plan.SystemSize = smallSystem
		}
	}
	for _, disk := range chosen {
		plan.rooms = append(plan.rooms, end(disk.Size)-firstPart-startPart-plan.SystemSize)
	}

	if plan.count(fast) == 1 {
		plan.FastStack = mdStack
		plan.mirror(better)
	}
	plan.share()

	return plan
}
