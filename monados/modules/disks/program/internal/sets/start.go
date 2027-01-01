// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx // Each sentence of the status has one explicit condition.
package sets

import (
	"errors"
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
	also  = ", and "
	anew  = "sudo systemctl restart monad-disks-return.service"
	alone = "it is for this time alone: the next start goes back to the other disks, and may " +
		"call this one newer"
	byHand   = "menu"
	keptWord = "kept"
	chosen   = "this start runs from the disk chosen in the menu: its files may not be the newest"
	copyOut  = "what is written now stays on this disk: copy what you need to another machine " +
		"before you restart"
	newer      = ": its files may be newer"
	plug       = "connect each disk that is missing, then "
	identities = "dev/disk/by-partuuid"
	looked     = " looked newer than the disk in use at an earlier start"
	ranFile    = "run/monad-disks-ran"
	reasonFile = "run/monad-disks-start"
	shown      = 8
	submenu    = "the last line of the menu at the start, Files missing or old? Start from one " +
		"disk, starts from the others: to look at their files, "
	timeless = "the clock had lost the time when this server started: the disk in use may not " +
		"be the one used last"
	unread = "what was written down of the disks that ran apart does not read, so a newer one " +
		"may not be named: run "
	unheard = "whether the clock was right at this start is not known: " + whyNot
	unkept  = "which disks ran apart could not be written down, so the next start may not say " +
		"which may hold newer files: run " + anew + "; if this line stays, sudo journalctl " +
		"--unit=monad-disks-return.service says why"
	unnoted = "it is not noted on each of its start partitions, so the next start may run from " +
		"it again: " + whyNot
	whyNot = "sudo journalctl --boot --unit='monad-boot-align-*' says why"
)

type beginning struct {
	unread  error
	apart   map[string]parting
	floor   time.Time
	ran     map[string]sighting
	undated map[string]bool
	why     string
	judged  bool
	late    bool
	lost    bool
	noted   bool
}

type parting struct {
	used, left writes
}

type sighting struct {
	writes

	disk string
}

type writes struct {
	last  time.Time
	count uint64
}

func (held writes) after(used writes) string {
	switch {
	case used.last.IsZero():
		return ""
	case held.last.After(used.last):
		return " was written after the disk in use, if the clock was right"
	case held.count > used.count:
		return " was written more times than the disk in use"
	default:
		return ""
	}
}

func (begun *beginning) hears(line string) {
	var name string
	var seconds int64
	var each sighting
	_, scanErr := fmt.Sscan(line, &name, &each.disk, &seconds, &each.count)
	if scanErr == nil {
		each.last = time.Unix(seconds, 0)
	}
	begun.ran[name] = each
}

// knew gives how the start found a disk, if it had it in this place: not one declared later, nor
// one that entered since, whose line is struck.
func (begun *beginning) knew(held *member) (found writes, known bool) {
	if each := begun.ran[held.Name]; each.disk == held.Disk {
		return each.writes, true
	}

	return writes{}, false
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

func (begun *beginning) reads(line string) {
	var device string
	var used, left int64
	var each parting
	_, scanErr := fmt.Sscan(line, &device, &used, &each.used.count, &left, &each.left.count)
	if scanErr == nil {
		each.used.last, each.left.last = time.Unix(used, 0), time.Unix(left, 0)
		begun.apart[device] = each
	}
}

func (machine *server) ahead(set *declared, held *member) string {
	each := machine.parted(set, held)
	said := each.left.after(machine.wrote(set))
	if said == "" && each.left.after(each.used) != "" {
		return looked
	}

	return said
}

func (machine *server) divided(set *declared) bool {
	return slices.ContainsFunc(slices.Concat(set.Members, set.Spares), func(held member) bool {
		return machine.aside[held.Name] != "" || machine.ahead(set, &held) != ""
	}) || slices.ContainsFunc(set.Members, func(held member) bool {
		return machine.out(set, &held)
	})
}

func (machine *server) doubt(layout *Layout, set *declared, held *member) []string {
	at := slices.IndexFunc(layout.Disks, func(each disk) bool { return each.Device == held.Disk })
	said := machine.ahead(set, held)
	_, known := machine.begun.knew(held)
	if known && machine.out(set, held) && at >= 0 &&
		machine.begun.undated[layout.Disks[at].Start] {
		said = " last ran with a clock that had lost the time, so no date says which was used last"
	}
	if said == "" {
		return nil
	}

	return []string{held.Disk + said + newer}
}

func (machine *server) forgets(layout *Layout) []string {
	switch {
	case !machine.begun.lost:
		return nil
	case machine.begun.unread != nil:
		return []string{unread + "sudo rm " + layout.Apart + " && " + anew}
	default:
		return []string{unkept}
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
	picked := begun.why == byHand
	switch {
	case machine.asked != nil, left == short, picked && !begun.noted:
		return nil
	case short && !picked && begun.floor.IsZero():
		return nil
	case picked:
		return []string{"to go back to the other disks, " + machine.regroup(short)}
	default:
		return []string{submenu + machine.regroup(short)}
	}
}

func (machine *server) reason(set *declared, now time.Time) string {
	last := "; when it was last written is not known"
	if used := machine.wrote(set); !used.last.IsZero() {
		last = "; last written " + used.last.In(now.Location()).Format(time.ANSIC) +
			", before this start"
	}
	const says = "sudo journalctl --boot --unit=monad-arrays.service says why"
	why, known := map[string]string{
		"alone":  "taken as the disks written after it did not start: " + says,
		byHand:   "taken by hand, in the menu",
		keptWord: "kept by monad-disks keep",
		"latest": "taken as the one written most",
		"mdadm": "taken as mdadm shows it written last, for the start could not judge the disks, " +
			"or start those it chose: " + says,
		"version": "taken for the version that the menu started",
	}[machine.begun.why]
	if !known {
		why = "why this start took it is not known: " + says
	}

	return last + "; " + why
}

func (machine *server) recall(layout *Layout, now time.Time) {
	begun := &machine.begun
	*begun = beginning{
		apart: make(map[string]parting), ran: make(map[string]sighting),
		undated: make(map[string]bool), why: machine.value("", reasonFile),
	}
	content, readErr := fs.ReadFile(machine.files, layout.Apart[1:])
	if !errors.Is(readErr, fs.ErrNotExist) {
		begun.unread = readErr
	}
	for line := range strings.Lines(string(content)) {
		begun.reads(line)
	}
	for line := range strings.Lines(machine.value("", ranFile)) {
		begun.hears(line)
	}
	if notes := strings.TrimPrefix(layout.Notes, "/"); notes != "" {
		begun.judged = machine.exists(notes)
		for line := range strings.Lines(machine.value("", notes)) {
			begun.note(strings.Cut(strings.TrimSpace(line), " "))
		}
	}
	set := layout.Sets[system]
	apart := machine.divided(&set)
	begun.late, begun.lost = apart && now.Before(begun.floor), apart && machine.loses(&set)
}

func (machine *server) loses(set *declared) bool {
	if machine.begun.unread != nil {
		return true
	}
	noted := func(held member) bool {
		_, found := machine.begun.apart[held.Disk]

		return found
	}

	return slices.ContainsFunc(set.Members, func(held member) bool {
		found, known := machine.begun.knew(&held)

		return known && found.last.IsZero() && machine.out(set, &held) && !noted(held) &&
			!machine.wrote(set).last.IsZero()
	}) || slices.ContainsFunc(slices.Concat(set.Members, set.Spares), func(held member) bool {
		return machine.ahead(set, &held) != "" && !noted(held)
	})
}

func (machine *server) out(set *declared, held *member) bool {
	return machine.value(machine.entry(set.Array, held.Name), role) == ""
}

func (machine *server) restart(own string) string {
	step := "run sudo systemctl reboot"
	if own != "" {
		step += hangs
	}

	return step + machine.until(own)
}

func (machine *server) until(own string) string {
	waits := machine.waits(own)
	if waits == nil {
		return ""
	}

	return ", but only once " + strings.Join(waits, also)
}

func (machine *server) waits(own string) []string {
	var waits []string
	silent := slices.DeleteFunc(slices.Sorted(maps.Keys(machine.silent)), func(device string) bool {
		return device == own
	})
	if machine.begun.late {
		waits = append(waits, "the clock is right")
	}
	if machine.begun.lost {
		waits = append(waits, "the disks that ran apart are written down")
	}
	if len(silent) > 0 {
		waits = append(waits, strings.Join(silent, joint)+
			" gives an answer again: until then it does not end")
	}

	return waits
}

func (machine *server) parted(set *declared, held *member) parting {
	if !machine.out(set, held) {
		return parting{}
	}
	known, noted := machine.begun.apart[held.Disk]
	if !noted {
		known.used = machine.wrote(set)
	}
	if left, _ := machine.begun.knew(held); !left.last.IsZero() {
		known.left = left
	}

	return known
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
	forgot := machine.forgets(layout)
	switch {
	case begun.why == byHand && begun.noted:
		return slices.Concat([]string{chosen, alone, copyOut}, told, forgot)
	case begun.why == byHand:
		return slices.Concat([]string{chosen, unnoted, copyOut}, told, forgot)
	}
	for _, held := range slices.Concat(set.Members, set.Spares) {
		told = append(told, machine.doubt(layout, &set, &held)...)
	}

	return append(told, forgot...)
}

func (machine *server) wrote(set *declared) writes {
	var most writes
	for _, held := range slices.Concat(set.Members, set.Spares) {
		if !machine.serves(set.Array, held.Name) {
			continue
		}
		ran, _ := machine.begun.knew(&held)
		most.count = max(most.count, ran.count)
		if ran.last.After(most.last) {
			most.last = ran.last
		}
	}

	return most
}
