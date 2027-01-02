// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Each step stays explicit, and each error names its command.
package sets

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/andreaaazo/monad/monados/modules/disks/program/internal/halves"
)

const (
	aside     = "-old"
	balancing = "balance"
	chunkKind = 2
	force     = "--force"
	goesBack  = "%s starts from the disks left: %s. What was written after, if anything, is only " +
		"on a disk that it does not start from, and lost if that one is dead"
	private   = "/run/monad-disks/"
	replacing = "device replace"
	stop      = "stop"
	soon      = ": right after a start, try again in a minute"
	systemctl = "systemctl"
	unreadLeg = "%s does not read: %w"
	through   = "subvolid=5,nosuid,nodev,noexec"
	umount    = "umount"
)

// ErrOneCopy says that the new disk has its place, and that a btrfs has no room for two
// copies of all it holds.
var ErrOneCopy = errors.New("the new disk has its place, but one copy is left of a part")

var (
	errNoCopy = errors.New("no open disk has a place in the array")
	errParted = errors.New("nothing shows that it ran to the end with the disks used, and it " +
		"may hold files that they lack")
	errNoRoom  = errors.New("the btrfs has no room for the copy")
	errUnknown = errors.New("the kernel does not name each device of the btrfs")
)

type renewal struct {
	*Host

	layout     *Layout
	machine    *server
	held       *disk
	single     error
	dead       string
	parts      []*part
	formatted  bool
	unattended bool
}

// Replace gives a blank disk that the layout declares the place of a dead one in each
// of its sets, and ends once it holds their copies. When one of them holds the disk
// already, or a replace that was cut had formatted it, it goes on; cut in the format, it formats
// it again. A btrfs with no room for two copies of all it holds is an error at the end, once its
// data are back in use. Last, it mounts the start partition of the disk.
func (host *Host) Replace(ctx context.Context, layout *Layout, dead, device string) error {
	machine := look(host.Files, host.Namer)
	if _, _, unfit := machine.owner(layout, device); unfit != nil {
		return unfit
	}
	if dead != nobody && path.Dir(dead) != path.Dir(device) {
		return refuse("%s is no name of a disk: give the one that %s takes the place of as the "+
			"host file named it, %s/NAME", dead, device, path.Dir(device))
	}
	asked := &takeover{
		Failed: time.Time{}, void: nil, Beside: nil, Drawn: "", New: device, Old: dead, Start: "",
	}
	kept := machine.takeover(layout)
	if kept != nil && errors.Is(kept.void, errNewer) {
		return refuse(forgotten, kept.void, layout.Resume.Result)
	}
	if kept != nil && kept.void == nil && kept.New == device {
		asked.Start, asked.Drawn, asked.Beside = kept.Start, kept.Drawn, kept.Beside
	}
	run, refusal := host.renewal(ctx, layout, asked)
	if refusal != nil {
		return refusal
	}

	return run.all(ctx)
}

// placed gives the open legs that an array starts from, as each has a place in it, and when each
// was last written.
func (host *Host) placed(
	ctx context.Context, machine *server, array string, members []member,
) (names, dates []string, failure error) {
	for _, each := range members {
		if machine.carrier(each) != "" {
			continue
		}
		said, readErr := host.examine(ctx, machine, each.Name, mdadm, examines)
		switch {
		case readErr != nil:
			failure = errors.Join(failure, fmt.Errorf(unreadLeg, each.Name, readErr))
		case strings.Contains(said[placing], " device "):
			names = append(names, each.Name)
			dates = append(dates, fmt.Sprintf(lastly, each.Name, said[written]))
		default:
		}
	}
	switch len(names) {
	case 0:
		failure = errors.Join(fmt.Errorf("%w: %s", errNoCopy, array), failure)
	case 1:
	default:
		var apart error
		names, dates, apart = host.mates(ctx, machine, names, dates)
		failure = errors.Join(failure, apart)
	}

	return names, dates, failure
}

// mates gives the legs of a closed array that may start together: md copies nothing between those
// that it starts from, so two that ran apart would be read as one.
func (host *Host) mates(
	ctx context.Context, machine *server, names, dates []string,
) (kept, when []string, failure error) {
	found := make([]*halves.Leg, 0, len(names))
	for _, name := range names {
		node, readErr := machine.node(name)
		if readErr != nil {
			return nil, nil, readErr
		}
		each, readErr := host.superblock(ctx, node)
		if readErr != nil {
			return nil, nil, fmt.Errorf(unreadLeg, name, readErr)
		}
		found = append(found, each)
	}
	together, failure := halves.Choose(found, found)
	if failure != nil {
		return nil, nil, fmt.Errorf(
			"which of %s ran together: %w",
			strings.Join(names, joint),
			failure,
		)
	}
	for at, each := range found {
		if slices.Contains(together, each) {
			kept, when = append(kept, names[at]), append(when, dates[at])
		} else {
			failure = errors.Join(failure, fmt.Errorf("%s stays out: %w", names[at], errParted))
		}
	}

	return kept, when, failure
}

// renewal gives the replace of a disk once nothing refuses it.
func (host *Host) renewal(
	ctx context.Context, layout *Layout, asked *takeover,
) (*renewal, error) {
	machine := look(host.Files, host.Namer)
	held, parts, unfit := machine.owner(layout, asked.New)
	if unfit != nil {
		return nil, unfit
	}
	held.drawn, held.halfway = asked.Drawn, asked.halfway()
	if stayed := machine.stays(layout, asked.Old, asked.New); stayed != nil {
		return nil, stayed
	}
	machine, leftErr := host.takesUp(ctx, machine, held, parts, asked)
	if leftErr != nil {
		return nil, leftErr
	}
	if unread := host.strays(ctx, machine, held, parts); unread != nil {
		return nil, unread
	}
	machine.vouched = host.vouches(ctx, layout, asked, parts)
	taken, refusal := machine.admits(parts, noReplace, machine.unfilled)
	if refusal != nil {
		return nil, refusal
	}
	host.lays(ctx, machine, layout)

	return &renewal{
		Host: host, layout: layout, machine: machine, held: held, single: nil, dead: asked.Old,
		parts: parts, formatted: asked.Start != "" || taken, unattended: false,
	}, nil
}

// takesUp readies what a replace that was cut left, and looks again. A disk that it had formatted,
// which has a start partition, is opened, as what refuses it may be on it. One cut in its format is
// closed, once each part of it shows that no set used it since: that format is done again.
func (host *Host) takesUp(
	ctx context.Context, machine *server, held *disk, parts []*part, asked *takeover,
) (*server, error) {
	var failure error
	switch {
	case held.halfway:
		if failure = host.unused(ctx, machine, held, parts); failure == nil {
			failure = host.release(ctx, held, parts)
		}
		if failure == nil {
			failure = host.free(ctx, look(host.Files, host.Namer), parts)
		}
	case asked.Start != "":
		failure = host.reopens(ctx, machine, held.Open)
	default:
		return machine, nil
	}

	return look(host.Files, host.Namer), failure
}

func (run *renewal) all(ctx context.Context) error {
	copyErr, last := run.readies(ctx), context.WithoutCancel(ctx)
	if copyErr == nil {
		copyErr = run.copy(ctx)
	}
	leaveErr := error(nil)
	if run.unattended || !errors.Is(copyErr, errNoRoom) {
		leaveErr = run.leave(last)
	}
	if copyErr == nil {
		copyErr = run.ends(last)
	}

	return errors.Join(copyErr, leaveErr, run.single)
}

func (run *renewal) begin(ctx context.Context, held *part) error {
	dead, _, goneErr := run.machine.gone(held)
	if goneErr != nil {
		return goneErr
	}
	if forgetErr := run.forget(ctx, run.machine, held.scrub); forgetErr != nil {
		return forgetErr
	}
	startErr := run.empty(ctx, held)
	if startErr == nil {
		startErr = run.precede(ctx, held, dead)
	}
	if startErr == nil {
		_, startErr = run.Run(ctx, "", btrfs, "replace", start, "-B", "-r", dead,
			mapped+held.Name, held.reached)
	}
	if errors.Is(startErr, syscall.ENOSPC) && run.unattended {
		return fmt.Errorf(noRoomAlone, startErr, errNoRoom, run.dead, run.held.Device)
	}
	if errors.Is(startErr, syscall.ENOSPC) {
		return fmt.Errorf("%w: %w: %s stays mounted until a restart, after which the replace "+
			"mounts it again; %s", startErr, errNoRoom, held.reached, makeRoom(held.reached))
	}
	if errors.Is(startErr, syscall.EINPROGRESS) {
		return fmt.Errorf("%w: run btrfs scrub cancel %s, then run the replace again",
			startErr, held.mount)
	}

	return startErr
}

func (run *renewal) copy(ctx context.Context) error {
	if reachErr := run.reach(ctx); reachErr != nil {
		return reachErr
	}
	run.machine = look(run.Files, run.Namer)
	if seatErr := run.every(ctx, run.seat, run.settle); seatErr != nil {
		return seatErr
	}
	restErr := run.rest(ctx)
	if run.machine.failure != nil {
		return errors.Join(restErr, run.machine.failure)
	}

	return errors.Join(restErr, run.every(ctx, run.fill))
}

func (run *renewal) empty(ctx context.Context, held *part) error {
	return run.balance(ctx, held.reached, []string{"-dusage=0", "-musage=0"})
}

// ends gives the data back, and forgets the replace unless a part has one copy: only a person who
// is
// told of it gets those data.
func (run *renewal) ends(ctx context.Context) error {
	if run.single == nil || !run.unattended {
		if finishErr := run.finish(ctx); finishErr != nil {
			return finishErr
		}
	}
	if mountErr := run.mount(ctx, run.held.Start); mountErr != nil || run.single != nil {
		return mountErr
	}

	return run.strikes(ctx)
}

func (run *renewal) enters(ctx context.Context, held *part) error {
	if noteErr := run.meets(ctx, run.layout, held); noteErr != nil {
		return noteErr
	}

	return run.add(ctx, run.machine, held)
}

func (run *renewal) every(ctx context.Context, steps ...func(context.Context, *part) error) error {
	for _, step := range steps {
		for _, each := range run.parts {
			if stepErr := step(ctx, each); stepErr != nil {
				return stepErr
			}
		}
	}

	return run.machine.failure
}

// evict closes what the dead disk left open. What is on the new one was closed by free.
func (run *renewal) evict(ctx context.Context, held *part) error {
	device := run.machine.opened[held.Name]
	if device == "" || run.machine.rests(device, held.Partition) {
		return nil
	}
	command := unmap(held.Name)
	if held.array == "" {
		command = []string{mapper, "rename", held.Name, held.Name + aside}
	} else if run.machine.exists(run.machine.entry(held.array, held.Name)) {
		leg, movedErr := run.machine.node(held.Name)
		if movedErr != nil {
			return movedErr
		}
		drop := []string{mdadm, "/dev/" + held.array, "--fail", leg, detach, leg}
		if _, dropErr := run.Run(ctx, "", drop...); dropErr != nil {
			return dropErr
		}
	}
	_, shutErr := run.Run(ctx, "", command...)

	return shutErr
}

func (run *renewal) fill(ctx context.Context, held *part) error {
	if held.array != "" {
		return nil
	}
	folder, resumed := run.machine.mountedAs(held.peers), []string{balancing, replacing}
	if work := run.machine.value(folder, exclusive); slices.Contains(resumed, work) {
		run.Say("replace waits for the ", work, " of ", held.mount, ", which can take hours")
	}
	for slices.Contains(resumed, run.machine.value(folder, exclusive)) {
		if waitErr := wait(ctx); waitErr != nil {
			return waitErr
		}
	}
	if run.machine.failure != nil {
		return run.machine.failure
	}
	if !run.machine.holds(held) {
		if startErr := run.begin(ctx, held); startErr != nil {
			return startErr
		}
	}

	return run.mirror(ctx, held)
}

func (run *renewal) finish(ctx context.Context) error {
	machine := look(run.Files, run.Namer)
	var commands [][]string
	for _, held := range run.parts {
		if held.array == "" {
			reread := []string{udev, "trigger", "--settle", mapped + held.Name}
			commands = append(commands, reread)
		}
		if held.mount != "" && len(machine.closed(held.mount)) > 0 {
			commands = append(commands, []string{systemctl, start, held.mount},
				[]string{systemctl, start, behind, booted})
		}
		if name := held.Name + aside; machine.opened[name] != "" {
			commands = append(commands, unmap(name))
		}
	}

	if machine.failure != nil {
		return machine.failure
	}

	return run.each(ctx, commands)
}

func (run *renewal) fits(ctx context.Context, each *part) error {
	own, measureErr := run.measure(ctx, run.machine, run.held, each)
	if measureErr != nil {
		return measureErr
	}
	_, least, goneErr := run.machine.gone(each)
	if goneErr != nil {
		return goneErr
	}
	peer := run.machine.survivor(each)
	partition, _ := run.machine.target(peer.Partition)
	mapping := run.machine.opened[peer.Name]
	own -= sector * (run.machine.size(partition) - run.machine.size(mapping))
	if run.machine.failure == nil && own < least {
		return refuse("%s is too small: %s would hold %d MiB, and the disk it replaces held %d MiB",
			run.held.Device, each.Partition, own/mebibyte, least/mebibyte)
	}

	return run.machine.failure
}

func (run *renewal) leave(ctx context.Context) error {
	var commands [][]string
	for _, each := range run.parts {
		if len(run.machine.closed(each.reached)) == 0 {
			commands = append(commands, []string{umount, each.reached})
		}
	}

	return run.each(ctx, commands)
}

func (held *part) mounts(name, options string) []string {
	return []string{
		"mount", "--mkdir=0700", "--types", btrfs, "--options", options, mapped + name,
		held.reached,
	}
}

func (run *renewal) mirror(ctx context.Context, held *part) error {
	mirrorErr := run.spread(ctx, held)
	if !errors.Is(mirrorErr, syscall.ENOSPC) {
		return mirrorErr
	}
	fresh, mirrorErr := run.renew(ctx, held)
	if mirrorErr == nil {
		mirrorErr = run.spread(ctx, held)
	}
	if mirrorErr == nil {
		return nil
	}
	steps := "restart the server and run the replace again"
	if errors.Is(mirrorErr, syscall.ENOSPC) {
		room := makeRoom(held.mount)
		steps += "; refused again, " + room
		if fresh {
			steps = room
		}
	}
	run.single = fmt.Errorf("%w: %w of %s, which the death of a disk it had before can lose "+
		"whole: %s", mirrorErr, ErrOneCopy, held.mount, steps)

	return nil
}

func (run *renewal) precede(ctx context.Context, held *part, dead string) error {
	if alone := run.machine.writable(held) == 1; !alone || run.machine.failure != nil {
		return run.machine.failure
	}
	printed, readErr := run.Read(ctx, "", btrfs, "inspect-internal", "list-chunks", "--raw",
		held.reached)
	if readErr != nil || !trails(printed, dead) {
		return readErr
	}

	return run.balance(ctx, held.reached, []string{force, "-s"})
}

func (run *renewal) reach(ctx context.Context) error {
	var commands [][]string
	for _, each := range run.parts {
		if each.array == "" && len(run.machine.closed(each.reached)) > 0 {
			commands = append(commands,
				each.mounts(run.machine.survivor(each).Name, "degraded,"+through))
		}
	}

	return run.each(ctx, commands)
}

// readies formats the disk, or starts what a start left stopped when it is formatted already, then
// writes the replace down: just before the table of the disk, and again once it is formatted.
func (run *renewal) readies(ctx context.Context) error {
	if run.formatted {
		if wakeErr := run.wakes(ctx); wakeErr != nil {
			return wakeErr
		}

		return run.notes(ctx)
	}
	typed, readyErr := run.divide(ctx, run.machine, run.layout, run.held, func() error {
		if vacateErr := run.vacate(ctx); vacateErr != nil {
			return vacateErr
		}

		return run.begins(ctx)
	})
	if readyErr == nil {
		readyErr = run.format(ctx, run.held, typed)
	}
	if readyErr != nil {
		return readyErr
	}

	return run.notes(ctx)
}

func (run *renewal) renew(ctx context.Context, held *part) (fresh bool, mountErr error) {
	if _, leaveErr := run.Run(ctx, "", umount, held.reached); leaveErr != nil {
		return false, leaveErr
	}
	fresh = run.machine.mountedAs(held.peers) == ""
	_, mountErr = run.Run(ctx, "", held.mounts(held.Name, through)...)

	return fresh, mountErr
}

func (run *renewal) rest(ctx context.Context) error {
	for _, spare := range run.layout.spares() {
		if run.machine.carrier(spare.member) != "" ||
			!run.machine.exists(run.machine.entry(spare.array, spare.Name)) {
			continue
		}
		if addErr := run.add(ctx, run.machine, spare); addErr != nil {
			return addErr
		}
	}

	return nil
}

// rouse starts an array that a start left stopped, from the disks that have a place in it.
func (run *renewal) rouse(ctx context.Context, each *part) error {
	if each.array == "" || run.machine.runs(each.array) {
		return run.machine.failure
	}
	placed, dates, failure := run.placed(ctx, run.machine, each.array, each.peers)
	if len(placed) == 0 {
		return failure
	}
	run.Say(fmt.Sprintf(goesBack, each.array, strings.Join(dates, joint)))
	if failure != nil {
		run.Say(failure)
	}
	name := each.name()
	command := []string{mdadm, "--assemble", "--run", "--name=" + name, "/dev/md/" + name}

	return run.touch(ctx, run.machine, placed, command...)
}

func (run *renewal) seat(ctx context.Context, held *part) error {
	if held.array == "" {
		return nil
	}
	if addErr := run.enters(ctx, held); addErr != nil || held.spare {
		return addErr
	}
	placed := func() bool {
		return run.machine.placed(run.machine.entry(held.array, held.Name))
	}
	waitErr := run.machine.awaits(ctx, held.array, func() bool {
		full := run.machine.value(path.Join(arrays, held.array, "md"), degraded) == "0"

		return full && run.machine.idle(held.array) || placed()
	})
	if waitErr != nil || placed() {
		return waitErr
	}
	used := run.machine.used(held)
	if len(used) == 0 {
		return nil
	}
	old, oldErr := run.machine.node(used[0])
	fresh, freshErr := run.machine.node(held.Name)
	if movedErr := errors.Join(oldErr, freshErr); movedErr != nil {
		return movedErr
	}
	_, swapErr := run.Run(ctx, "", mdadm, "/dev/"+held.array, "--replace", old, "--with", fresh)

	return swapErr
}

func (run *renewal) settle(ctx context.Context, held *part) error {
	if held.array == "" {
		return nil
	}
	entry := run.machine.entry(held.array, held.Name)

	return run.machine.awaits(ctx, held.array, func() bool {
		copied := strings.Contains(run.machine.value(entry, role), inSync)

		return held.spare || copied && run.machine.idle(held.array)
	})
}

func (run *renewal) spread(ctx context.Context, held *part) error {
	if emptyErr := run.empty(ctx, held); emptyErr != nil {
		return emptyErr
	}

	return run.balance(ctx, held.reached, []string{
		"-dconvert=" + pair + ",soft,profiles=single",
		"-mconvert=" + held.metadata + ",soft,profiles=single",
	})
}

func (run *renewal) vacate(ctx context.Context) error {
	if stopErr := run.stopReading(ctx, run.layout, run.parts); stopErr != nil {
		return stopErr
	}
	if reachErr := run.reach(ctx); reachErr != nil {
		return reachErr
	}
	for _, each := range run.parts {
		check := run.fits
		if each.array != "" {
			check = run.wake
		}
		if checkErr := check(ctx, each); checkErr != nil {
			return checkErr
		}
	}

	return run.every(ctx, run.evict)
}

func (run *renewal) wake(ctx context.Context, each *part) error {
	if run.machine.runs(each.array) {
		return run.machine.failure
	}
	if startErr := run.rouse(ctx, each); startErr != nil {
		return startErr
	}

	return run.room(ctx, run.machine, run.held, each)
}

func (run *renewal) wakes(ctx context.Context) error {
	if stopErr := run.stopReading(ctx, run.layout, run.parts); stopErr != nil {
		return stopErr
	}

	return run.every(ctx, run.rouse)
}

func (layout *Layout) spares() []*part {
	var spares []*part
	for place := range layout.Disks {
		for _, each := range layout.parts(&layout.Disks[place]) {
			if each.spare {
				spares = append(spares, each)
			}
		}
	}

	return spares
}

func (machine *server) dead(device string) bool {
	carriers := machine.children(path.Join(blocks, device, slaves))

	return !slices.ContainsFunc(carriers, func(carrier fs.DirEntry) bool {
		return machine.exists(path.Join(blocks, carrier.Name()))
	})
}

func (machine *server) gone(held *part) (number string, size int, refusal error) {
	for _, entry := range machine.children(path.Join(machine.mountedAs(held.peers), devInfo)) {
		bytes, lost, lostErr := machine.lost(held, entry.Name())
		if lostErr != nil {
			return "", 0, lostErr
		}
		if !lost {
			continue
		}
		if number != "" {
			return "", 0, refuse("%s misses more than one disk: put back each one that still "+
				"works, as replace needs every other disk", held.mount)
		}
		number, size = entry.Name(), bytes
	}
	if number == "" {
		return "", 0, cmp.Or(machine.failure, refuse("%s misses no disk", held.mount))
	}

	return number, size, machine.failure
}

func (machine *server) lost(held *part, number string) (size int, lost bool, refusal error) {
	folder := machine.mountedAs(held.peers)
	name, size := machine.namer(held.reached, number)
	device := cmp.Or(machine.opened[name], name)
	gone := machine.value(path.Join(folder, devInfo, number), missing) == "1"
	if size == 0 || !gone && !machine.exists(path.Join(blocks, device)) {
		return 0, false, fmt.Errorf("%w: %s, %s", errUnknown, held.mount, name)
	}

	return size, gone || machine.dead(device) || !machine.exists(folder+legs+device), nil
}

func (machine *server) shut(held *part) []string {
	var faults []string
	for _, peer := range held.peers {
		fault := machine.carrier(peer)
		if _, present := machine.target(peer.Disk); present && fault != "" && peer != held.member {
			faults = append(faults, fault+soon)
		}
	}

	return faults
}

func (machine *server) size(device string) int {
	return machine.count(machine.value(path.Join(blocks, device), sectorsOf))
}

func (machine *server) stays(layout *Layout, dead, device string) error {
	if slices.ContainsFunc(layout.Disks, func(other disk) bool { return other.Device == dead }) {
		return refuse("%s is still declared: declare %s in its place, and deploy", dead, device)
	}
	if _, present := machine.target(dead); present {
		return refuse("%s is still in this server: replace takes the place of a disk that is "+
			"dead and taken out", dead)
	}

	return nil
}

func (machine *server) survivor(held *part) member {
	place := slices.IndexFunc(held.peers, func(peer member) bool {
		return peer != held.member && machine.carrier(peer) == ""
	})
	if place < 0 {
		return member{}
	}

	return held.peers[place]
}

func (machine *server) unfilled(held *part) []string {
	device := machine.opened[held.Name]
	if device != "" && !machine.rests(device, held.Partition) && !machine.dead(device) {
		return []string{held.Name + " is open on another disk, which still answers"}
	}
	switch {
	case held.array == "":
		return machine.unrenewed(held)
	case !machine.holds(held):
		return machine.unvacant(held)
	}
	if fault := broken(machine.value(machine.entry(held.array, held.Name), role)); fault != "" {
		return []string{held.Name + fault}
	}

	return nil
}

func (machine *server) unrenewed(held *part) []string {
	if machine.survivor(held) == (member{}) {
		return []string{"no other disk of " + held.mount + " is open" + soon}
	}
	folder := machine.mountedAs(held.peers)
	if folder == "" {
		return machine.shut(held)
	}
	work := machine.value(folder, exclusive)
	resumed := work == balancing || work == replacing
	if work == unplaced || resumed && machine.holds(held) {
		return nil
	}

	return []string{held.mount + " is at work: " + work}
}

func (machine *server) unvacant(held *part) []string {
	folder := path.Join(arrays, held.array, "md")
	if !machine.exists(folder) && machine.survivor(held) == (member{}) {
		return []string{held.array + " does not run, and none of its disks is open" + soon}
	}
	switch work := machine.value(folder, syncAction); work {
	case "", idle:
	case checking:
		return []string{held.array + checked + held.array}
	default:
		return []string{held.array + " is at work: " + work}
	}
	if held.spare || machine.value(folder, degraded) != "0" || len(machine.used(held)) > 0 {
		return nil
	}

	return []string{held.array + " misses no disk"}
}

func (machine *server) used(held *part) []string {
	var used []string
	for _, spare := range held.spares {
		if machine.placed(machine.entry(held.array, spare.Name)) {
			used = append(used, spare.Name)
		}
	}

	return used
}

func (machine *server) writable(held *part) int {
	folder, writable := path.Join(machine.mountedAs(held.peers), devInfo), 0
	for _, entry := range machine.children(folder) {
		if machine.value(path.Join(folder, entry.Name()), "writeable") == "1" {
			writable++
		}
	}

	return writable
}

func makeRoom(mount string) string {
	return fmt.Sprintf("with %[1]s mounted, move files away and run btrfs balance start "+
		"-dusage=90 %[1]s, until btrfs device usage %[1]s shows 2 GiB unallocated on each disk, "+
		"then run the replace again", mount)
}

func trails(printed, device string) bool {
	var kinds []string
	for line := range strings.Lines(printed) {
		if fields := strings.Fields(line); len(fields) > chunkKind && fields[0] == device {
			kind, _, _ := strings.Cut(fields[chunkKind], "/")
			kinds = append(kinds, kind)
		}
	}
	data := slices.Index(kinds, "Data")

	return data >= 0 && slices.Index(kinds, "System") > data
}

func wait(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(pause):
		return nil
	}
}
