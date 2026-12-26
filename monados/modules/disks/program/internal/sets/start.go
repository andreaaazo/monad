// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx // Each sentence of the status has one explicit condition.
package sets

import (
	"fmt"
	"io/fs"
	"maps"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	alone   = "it is for this time alone: the next start goes back to the other disks"
	byHand  = "menu"
	chosen  = "this start runs from the disk chosen in the menu: its files may not be the newest"
	copyOut = "what is written now stays on this disk: copy what you need to another machine " +
		"before you restart"
	newer      = ": its files may be newer"
	plug       = "connect each disk that is missing, then "
	identities = "dev/disk/by-partuuid"
	ranFile    = "run/monad-disks-ran"
	reasonFile = "run/monad-disks-start"
	shown      = 8
	submenu    = "the last line of the menu at the start, Files missing or old? Start from one " +
		"disk, starts from the others: to look at their files, "
	timeless = "the clock had lost the time when this server started: the disk in use may not " +
		"be the one used last"
	unheard = "whether the clock was right at this start is not known: " + whyNot
	unnoted = "it is not noted on each of its start partitions, so the next start may run from " +
		"it again: " + whyNot
	whyNot = "systemctl status 'monad-boot-align-*' says why"
)

type beginning struct {
	floor   time.Time
	ran     map[string]writes
	undated map[string]bool
	why     string
	judged  bool
	late    bool
	noted   bool
}

type writes struct {
	last  time.Time
	count uint64
}

func (begun *beginning) note(word, said string, _ bool) {
	switch seconds, parseErr := strconv.ParseInt(said, 10, 64); {
	case word == "clock" && parseErr == nil:
		begun.floor = time.Unix(seconds, 0)
	case word == "noted":
		begun.noted = true
	case word == "undated":
		begun.undated[said] = true
	default:
	}
}

func (machine *server) divided(set *declared) bool {
	return slices.ContainsFunc(slices.Concat(set.Members, set.Spares), func(held member) bool {
		return machine.aside[held.Name] != ""
	}) || slices.ContainsFunc(set.Members, func(held member) bool {
		return machine.value(machine.entry(set.Array, held.Name), role) == ""
	})
}

func (machine *server) doubt(layout *Layout, held *member, used writes) []string {
	at := slices.IndexFunc(layout.Disks, func(each disk) bool { return each.Device == held.Disk })
	left := machine.begun.ran[held.Name]
	switch {
	case at >= 0 && machine.begun.undated[layout.Disks[at].Start]:
		return []string{held.Disk + " last ran with a clock that had lost the time, so no date " +
			"says which was used last" + newer}
	case used.last.IsZero(), left.last.IsZero():
		return nil
	case left.last.After(used.last):
		return []string{held.Disk + " was written after the disk in use, if the clock was " +
			"right" + newer}
	case left.count > used.count:
		return []string{held.Disk + " was written more times than the disk in use" + newer}
	default:
		return nil
	}
}

func (machine *server) listed(layout *Layout, device string) string {
	at := slices.IndexFunc(layout.Disks, func(each disk) bool { return each.Device == device })
	names, readErr := fs.ReadDir(machine.files, identities)
	if at < 0 || !machine.found(readErr) {
		return ""
	}
	partition, _ := machine.target(layout.Disks[at].Partitions["esp"])
	for _, each := range names {
		if held, _ := machine.target(path.Join(identities, each.Name())); held == partition {
			return "; in the menu, Disk " + each.Name()[:min(shown, len(each.Name()))]
		}
	}

	return ""
}

func (machine *server) others(set *declared, left bool) []string {
	begun, short := &machine.begun, machine.short(slices.Concat(set.Members, set.Spares))
	step, picked := machine.restart(), begun.why == byHand
	switch {
	case left == short, picked && !begun.noted:
		return nil
	case short && !picked && begun.floor.IsZero():
		return nil
	case short:
		step = plug + step
	default:
	}
	if picked {
		return []string{"to go back to the other disks, " + step}
	}

	return []string{submenu + step}
}

func (machine *server) reason(set *declared, now time.Time) string {
	last := "; when it was last written is not known"
	if used := machine.wrote(set); !used.last.IsZero() {
		last = "; last written " + used.last.In(now.Location()).Format(time.ANSIC) +
			", before this start"
	}
	const says = "sudo journalctl --boot --unit=monad-arrays.service says why"
	why, known := map[string]string{
		byHand:    "taken by hand, in the menu",
		"latest":  "taken as the one written most",
		"mdadm":   "taken by mdadm, for the start could not judge the disks: " + says,
		"version": "taken for the version that the menu started",
	}[machine.begun.why]
	if !known {
		why = "why this start took it is not known: " + says
	}

	return last + "; " + why
}

func (machine *server) recall(layout *Layout, now time.Time) beginning {
	begun := beginning{
		ran: make(map[string]writes), undated: make(map[string]bool),
		why: machine.value("", reasonFile),
	}
	for line := range strings.Lines(machine.value("", ranFile)) {
		var name string
		var seconds int64
		var count uint64
		if _, scanErr := fmt.Sscan(line, &name, &seconds, &count); scanErr == nil {
			begun.ran[name] = writes{last: time.Unix(seconds, 0), count: count}
		}
	}
	if notes := strings.TrimPrefix(layout.Notes, "/"); notes != "" {
		begun.judged = machine.exists(notes)
		for line := range strings.Lines(machine.value("", notes)) {
			begun.note(strings.Cut(strings.TrimSpace(line), " "))
		}
	}
	set := layout.Sets[system]
	begun.late = now.Before(begun.floor) && machine.divided(&set)

	return begun
}

func (machine *server) restart() string {
	var waits []string
	if machine.begun.late {
		waits = append(waits, "the clock is right")
	}
	if len(machine.silent) > 0 {
		waits = append(waits, strings.Join(slices.Sorted(maps.Keys(machine.silent)), joint)+
			" gives an answer again: until then it does not end")
	}
	step := "run sudo systemctl reboot"
	if waits != nil {
		step += ", but only once " + strings.Join(waits, ", and ")
	}

	return step
}

func (machine *server) timed(layout *Layout, now time.Time) []string {
	begun := &machine.begun
	switch {
	case begun.late:
		return []string{timeless, fmt.Sprintf(
			"it still says %s: if that is wrong, run sudo date --set 'YYYY-MM-DD HH:MM' && sudo "+
				"hwclock --systohc --utc --noadjfile, with the time of now in it",
			now.Format(time.ANSIC),
		)}
	case !begun.floor.IsZero():
		return []string{timeless}
	case layout.Notes != "" && !begun.judged:
		return []string{unheard}
	default:
		return nil
	}
}

func (machine *server) warn(layout *Layout, now time.Time) []string {
	set, begun, told := layout.Sets[system], &machine.begun, machine.timed(layout, now)
	switch {
	case begun.why == byHand && begun.noted:
		return append([]string{chosen, alone, copyOut}, told...)
	case begun.why == byHand:
		return append([]string{chosen, unnoted, copyOut}, told...)
	}
	used := machine.wrote(&set)
	for _, held := range slices.Concat(set.Members, set.Spares) {
		if machine.aside[held.Name] != "" {
			told = append(told, machine.doubt(layout, &held, used)...)
		}
	}

	return told
}

func (machine *server) wrote(set *declared) writes {
	var most writes
	for _, held := range slices.Concat(set.Members, set.Spares) {
		if !machine.serves(set.Array, held.Name) {
			continue
		}
		ran := machine.begun.ran[held.Name]
		most.count = max(most.count, ran.count)
		if ran.last.After(most.last) {
			most.last = ran.last
		}
	}

	return most
}
