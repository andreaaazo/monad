// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx // Each part of a disk is counted in one place.
package layout

import (
	"fmt"

	"github.com/andreaaazo/monad/monados/installer/program/internal/machine"
)

const (
	noRoomFormat    = "%s has no room for its part of the host file: %s are missing."
	smallCopyFormat = "The copy of the fast data of %s is too small in the host file, by %s."
)

// Check says why these disks, in its order, have no room for a written layout, or nothing.
func (plan *Layout) Check(disks []machine.Disk) string {
	for position, held := range plan.Disks {
		room, taken, least := end(disks[position].Size), plan.taken(held), plan.least(held)
		if room < taken+least {
			return fmt.Sprintf(noRoomFormat, disks[position], amount(taken+least-room))
		}
		copied := room - taken - spared
		if plan.isLone(held) && plan.PartnerSize != nil && *plan.PartnerSize < copied {
			return fmt.Sprintf(
				smallCopyFormat, disks[position], amount(copied-*plan.PartnerSize),
			)
		}
	}

	return ""
}

func (plan *Layout) isLone(held Disk) bool {
	return held.Set == fast && plan.count(fast) == 1
}

func (plan *Layout) least(held Disk) uint64 {
	switch {
	case plan.isLone(held):
		return leastData + spared
	case held.Set != none:
		return leastData
	default:
		return 1
	}
}

func (plan *Layout) taken(held Disk) uint64 {
	taken := firstPart + startPart + plan.SystemSize
	if plan.isPartner(held) && plan.PartnerSize != nil {
		taken += *plan.PartnerSize
	}

	return taken
}
