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

// Layout is what a host file says of the disks of a server, its sizes in MiB.
type Layout struct {
	Partner     *string `json:"partner"`
	PartnerSize *uint64 `json:"partnerSize"`
	FastStack   string  `json:"fastStack"`
	Stick       string  `json:"stick"`
	Disks       []Disk  `json:"disks"`
	rooms       []uint64
	given       uint64
	SystemSize  uint64 `json:"systemSize"`
	Alone       bool   `json:"alone"`
}

// For works out the layout of the disks that the owner chose, each of Least bytes or more.
func For(chosen []machine.Disk) *Layout {
	plan := &Layout{
		Alone: len(chosen) == 1, FastStack: btrfsStack, Stick: uuid.NewV4().String(),
		SystemSize: systemSize,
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
		plan.rooms = append(plan.rooms, end(disk)-firstPart-startPart-plan.SystemSize)
	}

	if plan.count(fast) == 1 {
		plan.FastStack = mdStack
		plan.mirror(chosen)
	}
	plan.share()

	return plan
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

func (plan *Layout) mirror(chosen []machine.Disk) {
	lone := slices.IndexFunc(plan.Disks, func(held Disk) bool { return held.Set == fast })
	var most uint64
	for other, room := range plan.rooms {
		if other != lone {
			most = max(most, room)
		}
	}
	most = min(most, plan.rooms[lone])
	near := most / tenths * nearTenths

	partner := lone
	for other, disk := range chosen {
		better := cmp.Or(
			bySpeed(disk.Type, chosen[partner].Type),
			cmp.Compare(plan.rooms[other], plan.rooms[partner]),
		)
		if other != lone && plan.rooms[other] >= near && (partner == lone || better > 0) {
			partner = other
		}
	}
	if plan.rooms[partner]+spared <= plan.rooms[lone] {
		lone, partner = partner, lone
		plan.Disks[lone].Set, plan.Disks[partner].Set = fast, none
	}

	plan.rooms[lone] -= spared
	if !plan.Alone {
		copied := plan.rooms[lone]
		plan.Partner, plan.PartnerSize = &plan.Disks[partner].Device, &copied
		plan.rooms[partner] -= copied
		plan.given = most - min(most, copied+spared)
	}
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

func end(disk machine.Disk) uint64 {
	return (disk.Size/sector - backupTable) / (mebibyte / sector)
}
