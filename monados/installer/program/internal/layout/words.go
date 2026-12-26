// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx // Each part of the words has one explicit function.
package layout

import (
	"fmt"
	"path"
	"slices"
	"strconv"
	"strings"

	"github.com/andreaaazo/monad/monados/installer/program/internal/machine"
)

const (
	systemAndData = "the system and the fast data"

	spareWords = `
A spare takes its place for the system by itself, in some minutes.`

	aloneWords = `
If this disk dies, everything on it is lost: keep a copy of the data elsewhere.`

	deathWords = `
If one disk dies, any of them, nothing is lost and the server goes on. After a restart
the data of that disk stay closed until you replace it.%s
If a second one dies before you replace it, these are lost:%s
Two copies are no backup: a mistake, a theft or a fire takes both. Keep one elsewhere.`
)

// Words says in plain words what each disk holds, the room for the data, and what is lost
// when a disk dies.
func (plan *Layout) Words(disks []machine.Disk) string {
	var lines []string
	for position, held := range plan.Disks {
		lines = append(lines, fmt.Sprintf(
			"Disk %d: %s, %s\n  %s",
			position+1, disks[position], path.Base(held.Device), plan.uses(held),
		))
	}
	lines = append(lines, "", "Room for the fast data, such as services: "+plan.kept(fast))
	if plan.Partner != nil {
		lines = append(lines, plan.waits())
	}
	if plan.count(large) > 0 {
		lines = append(lines, "Room for the archives: "+plan.kept(large))
	}
	lines = append(lines, plan.unused()...)

	return strings.Join(lines, "\n") + "\n" + plan.losses()
}

func (plan *Layout) kept(set string) string {
	var room uint64
	for position, held := range plan.Disks {
		if held.Set == set {
			room += plan.rooms[position] - plan.uncopied(position)
		}
	}
	if plan.isMirrored(set) {
		room /= 2
	}

	return gibibytes(room)
}

func (plan *Layout) isPartner(held Disk) bool {
	return plan.Partner != nil && held.Device == *plan.Partner
}

func (plan *Layout) isMirrored(set string) bool {
	return set == large || set == fast && plan.FastStack == btrfsStack
}

func (plan *Layout) losses() string {
	if plan.Alone {
		return aloneWords
	}

	var fastest, largest []string
	for position, held := range plan.Disks {
		number := strconv.Itoa(position + 1)
		if held.Set == fast || plan.isPartner(held) {
			fastest = append(fastest, number)
		}
		if held.Set == large {
			largest = append(largest, number)
		}
	}

	spared, lost := "", both(systemAndData, fastest)
	if len(plan.Disks) > pair {
		lost = both("the fast data", fastest)
	}
	if len(plan.Disks) > len(fastest) {
		spared = spareWords
	}
	if len(largest) > 0 {
		lost += both("the archives", largest)
	}

	return fmt.Sprintf(deathWords, spared, lost)
}

func (plan *Layout) uncopied(position int) uint64 {
	set := plan.Disks[position].Set
	if !plan.isMirrored(set) {
		return 0
	}

	own, others := plan.rooms[position], uint64(0)
	for other, held := range plan.Disks {
		if other != position && held.Set == set {
			others += plan.rooms[other]
		}
	}

	return own - min(own, others)
}

func (plan *Layout) unused() []string {
	var lines []string
	for position, held := range plan.Disks {
		rest, why := plan.uncopied(position), "no other disk has the room for its copy"
		if held.Set == none {
			rest, why = plan.rooms[position], "it waits for another disk"
		}
		if held.Set == none && plan.count(large) > 0 {
			why = "it is too little beside the archives"
		}
		if rest >= leastData {
			lines = append(lines, fmt.Sprintf(
				"Not used: %s of disk %d, as %s", gibibytes(rest), position+1, why,
			))
		}
	}

	return lines
}

func (plan *Layout) uses(held Disk) string {
	if held.Set == fast {
		return systemAndData
	}

	told := "a spare for the system"
	if plan.isPartner(held) {
		told = "a copy of the system and of the fast data"
	}
	if held.Set == large {
		told += ", and archives"
	}

	return told
}

func (plan *Layout) waits() string {
	kinds := make([]string, 0, pair)
	for _, held := range plan.Disks {
		if held.Set == fast || plan.isPartner(held) {
			kinds = append(kinds, held.Type)
		}
	}
	slices.SortFunc(kinds, bySpeed)

	told := fmt.Sprintf(
		"Its reads come from the %s; each write waits for the %s too.", kinds[1], kinds[0],
	)
	if plan.given > 0 {
		told += "\nGiven up: " + gibibytes(plan.given) +
			" of fast data, so that no write waits for a slower disk."
	}

	return told
}

func both(what string, disks []string) string {
	which := "are disks "
	if len(disks) > pair {
		which = "are two of disks "
	}
	last := len(disks) - 1

	return "\n  " + what + ", if they " + which +
		strings.Join(disks[:last], ", ") + " and " + disks[last]
}

func gibibytes(size uint64) string {
	if size < 1<<10 {
		return strconv.FormatUint(size, 10) + " MiB"
	}

	return strconv.FormatUint(size>>10, 10) + " GiB"
}
