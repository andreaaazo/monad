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
	archivesRoom  = "Room for the archives, such as photos and films: "
	servicesRoom  = "Room for the fast data, such as services: "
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

// Choices says what each of the two ways gives, and which one is recommended: the fast one,
// but when it leaves more than half of the room unused.
func Choices(ways []*Layout) []string {
	names := []string{"Fast", "More room"}
	recommended := 0
	if ways[0].isWasteful() {
		recommended = 1
	}
	names[recommended] += ", recommended"

	choices := make([]string, 0, len(ways))
	for position, way := range ways {
		choices = append(choices, names[position]+way.gives())
	}

	return choices
}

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
	lines = append(lines, "", servicesRoom+amount(plan.kept(fast)))
	if plan.Partner != nil {
		lines = append(lines, plan.waits())
	}
	if plan.count(large) > 0 {
		lines = append(lines, archivesRoom+amount(plan.kept(large)))
	}
	lines = append(lines, plan.unused()...)

	return strings.Join(lines, "\n") + "\n" + plan.end()
}

// Becomes says what a disk of a written layout becomes, by its position.
func (plan *Layout) Becomes(position int) string { return plan.uses(plan.Disks[position]) }

// Ends says what is lost when a disk of a written layout dies, and how long its format
// takes on these disks, in its order.
func (plan *Layout) Ends(disks []machine.Disk) string {
	for position, held := range plan.Disks {
		plan.rooms = append(plan.rooms, end(disks[position].Size)-plan.taken(held))
	}

	return plan.end()
}

func (plan *Layout) end() string {
	return plan.losses() + "\n\nThe format takes about " + plan.time() + "." + plan.after()
}

func (plan *Layout) gives() string {
	archives := "none"
	if plan.count(large) > 0 {
		archives = amount(plan.kept(large))
	}

	return strings.Join([]string{
		": the fast data are saved at the speed of the " + machine.Kind(plan.speeds()[0]),
		servicesRoom + amount(plan.kept(fast)), archivesRoom + archives,
		"Not used: " + amount(plan.wasted()),
	}, "\n     ")
}

func (plan *Layout) kept(set string) uint64 {
	var room uint64
	for position, held := range plan.Disks {
		if held.Set == set {
			room += plan.rooms[position] - plan.uncopied(position)
		}
	}
	if plan.isMirrored(set) {
		room /= 2
	}

	return room
}

func (plan *Layout) isPartner(held Disk) bool {
	return plan.Partner != nil && held.Device == plan.Partner.Device
}

func (plan *Layout) isWasteful() bool {
	total := plan.Partner.Size
	for _, room := range plan.rooms {
		total += room
	}

	return plan.wasted() > total/2
}

func (plan *Layout) isMirrored(set string) bool {
	return set == large || set == fast && plan.FastStack == btrfsStack
}

func (plan *Layout) losses() string {
	if plan.isAlone() {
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

func (plan *Layout) rest(position int) uint64 {
	if plan.Disks[position].Set == none {
		return plan.rooms[position]
	}

	return plan.uncopied(position)
}

func (plan *Layout) speeds() []string {
	kinds := make([]string, 0, pair)
	for _, held := range plan.Disks {
		if held.Set == fast || plan.isPartner(held) {
			kinds = append(kinds, held.Type)
		}
	}
	slices.SortFunc(kinds, bySpeed)

	return kinds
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
		rest, why := plan.rest(position), "no other disk has the room for its copy"
		if held.Set == none {
			why = "it waits for another disk"
		}
		if held.Set == none && plan.count(large) > 0 {
			why = "it is too little beside the archives"
		}
		if rest >= leastData {
			lines = append(lines, fmt.Sprintf(
				"Not used: %s of disk %d, as %s", amount(rest), position+1, why,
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
	kinds := plan.speeds()
	told := fmt.Sprintf(
		"They are read at the speed of the %s, and saved at that of the %s.",
		machine.Kind(kinds[1]), machine.Kind(kinds[0]),
	)
	if plan.given > 0 {
		told += "\nGiven up: " + amount(plan.given) +
			" of fast data, so that no save waits for a slower disk."
	}

	return told
}

func amount(size uint64) string {
	return machine.Amount(size * mebibyte)
}

func (plan *Layout) wasted() uint64 {
	var room uint64
	for position := range plan.Disks {
		room += plan.rest(position)
	}

	return room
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
