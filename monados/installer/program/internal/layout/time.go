// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx // The time is one sum.
package layout

import "fmt"

const (
	minute = 60
	hour   = 60 * minute
	round  = 10 * minute

	mdPace   = 195
	nvmePace = 1000
	ssdPace  = 450
	hddPace  = 130
)

func (plan *Layout) after() string {
	if plan.Partner == nil {
		return ""
	}
	slowest := uint64(mdPace)
	for _, held := range plan.Disks {
		if plan.isPartner(held) {
			slowest = min(slowest, pace(held.Type))
		}
	}

	return " Then the server fills the copy by itself,\nfor about " +
		inWords((plan.SystemSize+*plan.PartnerSize)/slowest) +
		": until it ends, a disk that dies can take data with it."
}

func (plan *Layout) time() string {
	var seconds uint64
	for position, held := range plan.Disks {
		written := plan.SystemSize
		if plan.isPartner(held) {
			written += *plan.PartnerSize
		}
		if plan.isLone(held) {
			written += plan.rooms[position]
		}
		seconds += written / pace(held.Type)
	}

	return inWords(seconds)
}

func inWords(seconds uint64) string {
	if seconds >= 2*hour {
		return fmt.Sprintf("%d hours", (seconds+hour-1)/hour)
	}

	return fmt.Sprintf("%d minutes", (seconds+round-1)/round*round/minute)
}

func pace(kind string) uint64 {
	switch kind {
	case nvme:
		return nvmePace
	case ssd:
		return ssdPace
	default:
		return hddPace
	}
}
