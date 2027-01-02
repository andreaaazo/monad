// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx // Each fact is read by one explicit function.
package sets

import (
	"context"
	"fmt"
	"io/fs"
	"maps"
	"path"
	"slices"
	"strings"
	"sync"
	"time"
)

// StartProgram is what the configuration gives to ask whether an update of the server is open.
const StartProgram = "/etc/monad-disks/start-program"

const (
	firstLook = "first give look --write its answer, as fast says"
	hangs     = ", which may not end while its disk gives no answer"
	isOpen    = "first end the update, as a restart now may drop the version that runs: sudo " +
		"monad-boot status names the command to type"
	meanwhile = "mend, or wait for, each other fault that monad-disks status names, or copy " +
		"the data elsewhere, "
	promptly = time.Second
	shut     = " is not open"
	wordless = "first run sudo monad-boot status, and do what it says, as a restart now may drop " +
		"the version that runs: whether an update is open is not known here (%v)"
	startAgain = "restart"
	unsettle   = "first mend, or wait for, each other fault that monad-disks status names, or " +
		"copy the data elsewhere, as a restart now may close more of it"
)

// lays gives machine the layout, by which it says what opens a leg again, and the word of what
// starts the server, without which it names no restart. It asks for the word once, and only when a
// restart is the next thing to say: a word that does not come counts as an update that is open.
func (host *Host) lays(ctx context.Context, machine *server, layout *Layout) {
	machine.layout, machine.update = layout, sync.OnceValue(func() string {
		short, stops := context.WithTimeout(ctx, promptly)
		defer stops()
		said, failure := host.Left(short, "", StartProgram, "left-to-type")
		switch word := strings.TrimSpace(said); {
		case failure != nil:
			return fmt.Sprintf(wordless, failure)
		case word == "nothing":
			return ""
		case word == startAgain, word == "command":
			return isOpen
		default:
			return fmt.Sprintf(wordless, fmt.Sprintf("the answer was %q", word))
		}
	})
}

func (run *returning) shut(legs []*part) {
	if slices.ContainsFunc(legs, func(each *part) bool { return run.aside[each.Name] != "" }) {
		return
	}
	for _, each := range legs {
		early := each.array == "" && !slices.Contains(run.late, each.Disk)
		if early || slices.Contains(run.mute, each.Disk) || !run.machine.unopened(each.member) {
			continue
		}
		switch {
		case !run.machine.partitioned(each.member):
		case run.machine.undecided():
			run.Say(each.Name, shut, ": ", errAsked)
		default:
			run.Say(each.Name, shut, ": ", run.machine.restarts(each.Disk))
		}
	}
}

func (machine *server) closedLeg(held member) string {
	fault := machine.carrier(held)
	if machine.unopened(held) {
		fault += machine.reopen(held)
	}

	return fault
}

func (machine *server) copied(set *declared, held member) bool {
	if set.Array == "" {
		folder := machine.mountedAs(set.Members)

		return folder == "" ||
			machine.legFault(folder+legs+machine.opened[held.Name], held.Name) == ""
	}
	entry := machine.entry(set.Array, held.Name)
	if slices.Contains(set.Spares, held) && machine.value(entry, slot) == unplaced {
		return machine.spareFault(entry, held.Name) == ""
	}

	return machine.copyFault(entry, held.Name) == ""
}

func (machine *server) ends(own string) string {
	told, waits := machine.update(), []string(nil)
	if slices.ContainsFunc(slices.Collect(maps.Values(machine.layout.Sets)),
		func(set declared) bool { return machine.short(slices.Concat(set.Members, set.Spares)) }) {
		waits = append(waits, "each disk that is missing is connected, unless it is dead")
	}
	if !machine.settled(true) {
		waits = append(waits, "each other fault that monad-disks status names is mended or over, "+
			"or the data are copied elsewhere")
	}
	waits = append(waits, machine.waits(own)...)
	if waits != nil {
		told += ". Type any restart that it names only once " + strings.Join(waits, also)
	}
	if own != "" {
		told += ". A restart may not end while " + own + " gives no answer"
	}

	return told
}

func (machine *server) excused(name string, held member, missing bool) bool {
	set := machine.layout.Sets[name]
	_, present := machine.target(held.Disk)
	switch {
	case !present:
		return missing
	case machine.unopened(held):
		return true
	case set.Array == "":
		return false
	case !machine.runs(set.Array):
		return true
	case !machine.out(&set, &held):
		return false
	default:
		return machine.aside[held.Name] != "" || machine.silent[held.Disk] != "" ||
			machine.asked != nil && !machine.judges
	}
}

func (machine *server) partitioned(held member) bool {
	disk, _ := machine.target(held.Disk)
	folder, number := path.Join(blocks, disk), strings.TrimPrefix(held.Partition, held.Disk+"-part")
	if !machine.exists(folder) {
		return false
	}

	return slices.ContainsFunc(machine.children(folder), func(child fs.DirEntry) bool {
		return strings.HasPrefix(child.Name(), disk) &&
			machine.value(path.Join(folder, child.Name()), numbered) == number
	})
}

func (machine *server) regroup(short bool) string {
	settled := machine.settled(short)
	switch {
	case machine.undecided():
		return firstLook
	case machine.update() != "":
		return machine.ends("")
	case short && settled:
		return plug + machine.restart("")
	case short:
		return plug + meanwhile + "then " + machine.restart("")
	case settled:
		return machine.restart("")
	default:
		return unsettle
	}
}

func (machine *server) reopen(leg member) string {
	switch {
	case machine.setAside(leg.Disk), !machine.partitioned(leg):
		return ""
	case machine.undecided():
		return ": " + firstLook
	case machine.silent[leg.Disk] != "":
		return machine.mend(machine.layout.Sets[system].Return, leg.Disk)
	default:
		return ": " + machine.restarts(leg.Disk)
	}
}

func (machine *server) rest(name string, missing bool) bool {
	set, mount := machine.layout.Sets[name], machine.layout.mount(name)
	folder := machine.mountedAs(set.Members)
	missing = missing || machine.asked != nil && folder == ""
	if folder != "" && len(machine.devices(folder, mount, "", set.Members)) > 0 ||
		machine.mounted(mount) != nil && len(machine.closed(mount)) > 0 {
		return false
	}

	return !slices.ContainsFunc(slices.Concat(set.Members, set.Spares), func(held member) bool {
		return !machine.excused(name, held, missing) &&
			(machine.carrier(held) != "" || !machine.copied(&set, held))
	})
}

func (machine *server) restarts(own string) string {
	switch {
	case machine.update() != "":
		return machine.ends(own)
	case !machine.settled(false):
		return unsettle
	case own == "":
		return machine.restart("") + stillShut
	default:
		return machine.restart(own)
	}
}

func (machine *server) setAside(device string) bool {
	for name := range machine.layout.Sets {
		set := machine.layout.Sets[name]
		if slices.ContainsFunc(slices.Concat(set.Members, set.Spares), func(held member) bool {
			return held.Disk == device && machine.aside[held.Name] != ""
		}) {
			return true
		}
	}

	return false
}

func (machine *server) settled(missing bool) bool {
	return !slices.ContainsFunc(slices.Collect(maps.Keys(machine.layout.Sets)),
		func(name string) bool { return !machine.rest(name, missing) })
}

func (machine *server) unopened(held member) bool {
	return machine.carrier(held) == held.Name+shut
}

// undecided says that a copy of the data waits for an answer that its owner can give now: while
// their array is stopped, look --write refuses, and a restart starts it.
func (machine *server) undecided() bool {
	sets := slices.Collect(maps.Values(machine.layout.Sets))

	return machine.asked != nil && slices.ContainsFunc(sets, func(set declared) bool {
		return set.Read.Key != "" && machine.runs(set.Array)
	})
}
