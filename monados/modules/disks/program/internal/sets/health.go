// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package sets reads from the kernel, with no privilege, whether each set of the
// server is whole, gives a disk to them, and keeps when their blocks were read.
//
//nolint:maintidx // Each fact is read by one explicit function.
package sets

import (
	"cmp"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

const (
	again = "; if it gives none again, take it out and put a new one in its place: " +
		"monad-disks --help says how"
	allocation = "allocation"
	asideFile  = "run/monad-disks-return/aside"
	behindFile = "run/monad-disks-behind"
	barred     = "they stay closed while one of their disks is set aside"
	blocks     = "sys/class/block"
	checking   = "check"
	copies     = "each copy of these files is kept: one was used without the other, so each may " +
		"hold files that the other lacks"
	dead       = "; if one is dead, put a new one in its place: monad-disks --help says how"
	degraded   = "degraded"
	devInfo    = "devinfo"
	errorsFile = "errors"
	deviceInfo = 0xd000941e
	deviceOf   = 2
	mending    = "as root, run systemctl start --wait %s && btrfs device stats --reset %s"
	gaveBad    = " gave blocks that did not read"
	wroteAgain = ", and md wrote them again from the other copy"
	unsaid     = "the kernel did not say which disk fails to read"
	readWhy    = ": sudo journalctl --unit %s says why"
	checkAgain = ": run sudo systemctl start --no-block %s, and this line goes once it meets no " +
		"more; if it comes back, have a new disk ready, as that one may be about to die"
	maybeGood = ", one write apart from the disks in use when this server started: a power cut " +
		"can leave a good disk so, and two disks that ran apart can be so too"
	exclusive  = "exclusive_operation"
	faulty     = "faulty"
	idle       = "idle"
	inSync     = "in_sync"
	layoutFile = "etc/monad-disks/layout.json"
	leftOut    = "out"
	stillShut  = "; if it still does not run, sudo journalctl --boot --unit=monad-arrays.service " +
		"says why"
	legs  = "/devices/"
	joint = " and "
	kept  = "nothing changes on these files: they stay closed until each of their disks is " +
		"back or replaced"
	missing = "missing"
	never   = "never mount them by hand with the option degraded: on one disk, then on the " +
		"other, it loses files of both"
	sectorsOf  = "size"
	mountPoint = 4
	deviceNo   = "dev"
	pair       = "raid1"
	partly     = "used"
	oneCopy    = " has one copy of what a missing disk did not get"
	oneApart   = "; this start found it one write apart from the disks in use, as a power cut " +
		"can leave a good disk, so it has to be copied again"
	processes  = "proc"
	raidDisks  = "raid_disks"
	role       = "state"
	silence    = ", for its disk gave no answer at the last start"
	silentFile = "monad-disks-silent"
	single     = "single"
	slaves     = "slaves"
	slot       = "slot"
	syncAction = "sync_action"
	system     = "system"
	torn       = "no copy holds some of those blocks, and a file may have lost a piece there"
	tornHow    = ": %s, then this status, which says how to find a lost file. Free space counts " +
		"too: this line can stay after a scrub that finds none"
	unmounted  = "not mounted at "
	unplaced   = "none"
	unreadable = " has unreadable blocks"
	volumes    = "sys/fs/btrfs"
)

// ErrIncomplete says that the layout holds no disk of the system.
var ErrIncomplete = errors.New("the layout names no disk of the system")

var errKernel = errors.New("read the kernel")

// Layout is what the configuration of the server declares.
type Layout struct {
	Mounts    map[string]string   `json:"mounts"`
	Apart     string              `json:"apart"`
	Notes     string              `json:"notes"`
	Sets      map[string]declared `json:"sets"`
	Look      string              `json:"look"`
	Stick     string              `json:"stick"`
	Try       job                 `json:"try"`
	Resume    job                 `json:"resume"`
	Disks     []disk              `json:"disks"`
	StickSize int                 `json:"stickSize"`
}

// Set is what is wrong with one set, nothing when it is whole, and what its last scrub and
// check read: Fresh says that each read every block, and lately. Remark is what a whole one
// still asks to look at.
type Set struct {
	Name   string
	Remark string
	Faults []string
	Reads  []string
	Fresh  bool
}

type declared struct {
	Array    string   `json:"array"`
	Metadata string   `json:"metadata"`
	Return   string   `json:"return"`
	Roll     string   `json:"roll"`
	Check    job      `json:"check"`
	Read     job      `json:"read"`
	Scrub    job      `json:"scrub"`
	Members  []member `json:"members"`
	Spares   []member `json:"spares"`
}

type disk struct {
	Partitions  partitions        `json:"partitions"`
	Open        map[string]string `json:"open"`
	Device      string            `json:"device"`
	Table       string            `json:"table"`
	Recovery    string            `json:"recovery"`
	Start       string            `json:"start"`
	drawn       string
	Format      []string `json:"format"`
	WriteMostly bool     `json:"writeMostly"`
	halfway     bool
}

// divides gives the words that draw the table of a disk, over the one of a replace that was cut.
func (held *disk) divides() []string {
	words := strings.Fields(held.Table)
	if held.halfway {
		return append([]string{"--clear"}, words...)
	}

	return words
}

func (held *disk) number(partition string) string {
	return strings.TrimPrefix(partition, held.Device+ofDisk)
}

type partitions struct {
	ESP string `json:"esp"`
}

type member struct {
	Disk      string `json:"disk"`
	Name      string `json:"name"`
	Partition string `json:"partition"`
	Unlock    string `json:"unlock"`
}

// Namer gives the name of a device of the btrfs mounted at mount, from its number, and
// the bytes that the btrfs has there, on a device that is gone too.
type Namer func(mount, device string) (name string, size int)

type judge func(entry, name string) string

type server struct {
	failure  error
	files    fs.FS
	layout   *Layout
	update   func() string
	namer    Namer
	aside    map[string]string
	opened   map[string]string
	silent   map[string]string
	asked    *draft
	reread   map[string]string
	answered map[string]*witness
	renewed  string
	behindAt []string
	vouched  []string
	begun    beginning
	judges   bool
}

// Declared reads the layout that the configuration wrote.
func Declared(files fs.FS) (*Layout, error) {
	content, readErr := fs.ReadFile(files, layoutFile)
	if readErr != nil {
		return nil, fmt.Errorf("read the layout: %w", readErr)
	}
	layout := &Layout{}
	if decodeErr := json.Unmarshal(content, layout); decodeErr != nil {
		return nil, fmt.Errorf("decode the layout: %w", decodeErr)
	}
	if len(layout.Sets[system].Members) == 0 {
		return nil, ErrIncomplete
	}

	return layout, nil
}

// Device reads what the kernel answers on a device of a btrfs, a btrfs_ioctl_dev_info_args:
// its path, empty when it is gone, and the bytes that the btrfs has there.
func Device(answer *[4096]byte) (name string, size int) {
	const total, held = 32, 3072
	size = int(binary.NativeEndian.Uint64(answer[total:])) //nolint:gosec // No disk holds 8 EiB.

	return strings.TrimRight(string(answer[held:]), "\x00"), size
}

// NameDevice is the Namer that asks the kernel, which answers any account.
func NameDevice(mount, device string) (name string, size int) {
	number, parseErr := strconv.ParseUint(device, 10, 64)
	folder, openErr := os.Open(mount) //nolint:gosec // The configuration names it.
	if parseErr != nil || openErr != nil {
		return "device " + device, 0
	}
	answer := &[4096]byte{}
	binary.NativeEndian.PutUint64(answer[:], number)
	//nolint:dogsled,gosec // Only the error counts, and the answer has the size it asks.
	_, _, failure := syscall.Syscall(
		syscall.SYS_IOCTL, folder.Fd(), deviceInfo, uintptr(unsafe.Pointer(answer)),
	)
	name, size = Device(answer)
	if folder.Close() != nil || failure != 0 || name == "" {
		return "device " + device, size
	}

	return path.Base(name), size
}

// ReadAll gives the sets, then the key stick, which opens the system at a start and holds no data.
func ReadAll(ctx context.Context, host *Host, layout *Layout) ([]Set, error) {
	found, readErr := Read(ctx, host, layout)
	stick, stickErr := readStick(host.Files, layout, host.Now())

	return append(found, stick), cmp.Or(readErr, stickErr)
}

// Read compares each declared set with what the kernel says in files, and with the results
// of its scrub and of its check.
func Read(ctx context.Context, host *Host, layout *Layout) ([]Set, error) {
	machine, first, now := look(host.Files, host.Namer), layout.Sets[system], host.Now()
	host.lays(ctx, machine, layout)
	machine.sift(layout)
	for device, start := range machine.silent {
		if start == leftOut && machine.back(device, &first) {
			delete(machine.silent, device)
		} else if machine.needs(layout, device) {
			machine.silent[device] = partly
		}
	}
	machine.recall(layout, now)
	machine.asked, machine.renewed = machine.waiting(layout), machine.replacing(layout)
	sets := make([]Set, 0, len(layout.Sets))
	for _, name := range slices.Sorted(maps.Keys(layout.Sets)) {
		set, mount := layout.Sets[name], layout.mount(name)
		found := Set{
			Name:   name,
			Faults: machine.volume(&set, mount, now),
			Reads:  nil,
			Fresh:  true,
			Remark: "",
		}
		if set.Array != "" {
			found.Faults = slices.Concat(
				machine.unanswered(&set), machine.halves(layout, name, now),
				machine.array(&set, mount, now), machine.above(name, &set, mount, now),
			)
		}
		if name == system {
			found.Faults = slices.Concat(
				machine.resumes(layout), found.Faults, machine.unstarted(layout.Disks),
			)
		}
		machine.reads(&set, mount, &found, now)
		machine.remarks(&set, &found)
		sets = append(sets, found)
	}

	return sets, machine.failure
}

func (held member) on() string {
	return held.Name + " " + held.Disk
}

func (machine *server) above(name string, set *declared, mount string, now time.Time) []string {
	folder := machine.mountedAs([]member{{Name: name, Disk: "", Partition: "", Unlock: ""}})
	if folder == "" || !machine.runs(set.Array) {
		return nil
	}
	unit := machine.scrubs(set, mount, now)
	if machine.torn(set, mount, path.Join(arrays, set.Array, "md")+"/dev-", now) != nil {
		unit = ""
	}
	var used []string
	for _, held := range slices.Concat(set.Members, set.Spares) {
		if machine.serves(set.Array, held.Name) {
			used = append(used, held.Disk)
		}
	}
	faults := machine.devices(folder, mount, unit, nil)
	for place, fault := range faults {
		faults[place] = strings.Join(used, joint) + ": " + fault
	}

	return faults
}

func (machine *server) advise(layout *Layout, device string) string {
	var others []string
	for _, name := range slices.Sorted(maps.Keys(layout.Sets)) {
		legs := slices.Concat(layout.Sets[name].Members, layout.Sets[name].Spares)
		at := slices.IndexFunc(legs, func(held member) bool { return held.Disk == device })
		if at < 0 {
			continue
		}
		if machine.aside[legs[at].Name] == "" {
			others = append(others, name)
		} else if machine.short(legs) {
			return " as it is, " + machine.connect(
				". With each of them, it may come back by itself",
			)
		}
	}
	if others != nil {
		return " in: it holds files of " + strings.Join(others, joint) + " too"
	}

	step := ", or take it out and put a new disk in its place: monad-disks --help says how"
	if machine.asked != nil {
		step = " until look --write has its answer, as fast says"
	}

	return " as it is" + step + ". Keep it: it may hold the only copy of some files"
}

func (machine *server) array(set *declared, mount string, now time.Time) []string {
	folder := path.Join(arrays, set.Array, "md")
	entries := folder + "/dev-"
	copies, spares, work := machine.copyFault, machine.spareFault, machine.work(folder, set.Array)
	if machine.value(folder, degraded) == "" {
		copies, spares = nil, nil
		if set.Return != "" && !slices.ContainsFunc(set.Members, machine.away) {
			work[0] += machine.rises(set)
		}
	}

	return slices.Concat(
		machine.stuck(set, mount), machine.progress(set, mount, now), machine.closed(mount), work,
		machine.members(machine.awaited(set.Members), entries, set.Return, copies),
		machine.members(machine.awaited(set.Spares), entries, set.Return, spares),
		machine.torn(set, mount, entries, now),
	)
}

func (machine *server) awaited(members []member) []member {
	return slices.DeleteFunc(slices.Clone(members), func(held member) bool {
		return machine.aside[held.Name] != ""
	})
}

func (machine *server) away(held member) bool {
	return machine.carrier(held) != "" || machine.silent[held.Disk] != ""
}

func (machine *server) back(device string, set *declared) bool {
	entries := path.Join(arrays, set.Array, "md") + "/dev-"

	return slices.ContainsFunc(set.Members, func(held member) bool {
		return held.Disk == device &&
			broken(machine.value(entries+machine.opened[held.Name], role)) == ""
	})
}

// called gives what the kernel says of a device in a file, as its name: nothing for one that the
// kernel removes as it is read, which fails with one of these three errors.
func (machine *server) called(device, file string) string {
	content, readErr := fs.ReadFile(machine.files, path.Join(blocks, device, file))
	for _, gone := range []error{syscall.EINVAL, syscall.ENODEV, syscall.EIO} {
		if errors.Is(readErr, gone) {
			return ""
		}
	}
	machine.found(readErr)

	return strings.TrimSpace(string(content))
}

func (machine *server) carrier(held member) string {
	if _, present := machine.target(held.Disk); !present {
		return "the disk is missing"
	}
	device, open := machine.opened[held.Name]
	if !open {
		return held.Name + shut
	}
	if !machine.rests(device, held.Partition) {
		return held.Name + " is open on a disk that went away"
	}

	return ""
}

func (machine *server) children(folder string) []fs.DirEntry {
	entries, listErr := fs.ReadDir(machine.files, folder)
	machine.remember(listErr)

	return entries
}

func (machine *server) closed(mount string) []string {
	fields := machine.mounted(mount)
	switch {
	case fields == nil:
		return []string{unmounted + mount}
	case strings.HasPrefix(fields[len(fields)-1]+",", "ro,"):
		return []string{mount + " is read-only"}
	default:
		return nil
	}
}

func (machine *server) connect(after string) string {
	step := machine.regroup(true)
	switch {
	case step == firstLook:
		return step
	case machine.asked != nil:
		return step + after
	default:
		return step + dead + after
	}
}

func (machine *server) copyFault(folder, name string) string {
	state := machine.value(folder, role)
	switch fault := broken(state); {
	case fault != "":
		return name + fault
	case machine.value(folder, slot) == unplaced:
		return name + " is a spare, not a copy"
	case !strings.Contains(state, inSync):
		return name + " is being rebuilt"
	case machine.value(folder, badBlocks) != "":
		return name + unreadable
	default:
		return ""
	}
}

func (machine *server) devices(folder, mount, unit string, members []member) []string {
	information, mend := path.Join(folder, devInfo), " had errors"
	if unit != "" {
		mend += ": " + fmt.Sprintf(mending, unit, mount)
	}
	var faults []string
	for _, entry := range machine.children(information) {
		device := path.Join(information, entry.Name())
		if machine.value(device, missing) != "0" {
			faults = append(faults, "device "+entry.Name()+" is gone")

			continue
		}
		if clean(machine.value(device, "error_stats")) {
			continue
		}
		name, _ := machine.namer(mount, entry.Name())
		place := slices.IndexFunc(members, func(held member) bool {
			return name == held.Name || name == machine.opened[held.Name]
		})
		if place < 0 {
			faults = append(faults, name+mend)
		} else if held := members[place]; machine.carrier(held) == "" {
			faults = append(faults, held.Disk+": "+held.Name+mend)
		}
	}

	return faults
}

func (machine *server) divides(legs []member) bool {
	return slices.ContainsFunc(legs, func(held member) bool {
		return machine.aside[held.Name] != ""
	})
}

// eitherWay says that a disk set aside may be a good one, that a cut left behind. It may be a half
// as well: mdadm, whose words the start wrote down, prints no number of a leg.
func (machine *server) eitherWay(held *member) string {
	if _, never := machine.begun.knew(held); never && machine.trails(held) {
		return maybeGood
	}

	return ""
}

func (machine *server) errors(array string, held member) int {
	met := machine.value(machine.entry(array, held.Name), errorsFile)
	if met == "" {
		return 0
	}

	return machine.count(met)
}

func (machine *server) exists(name string) bool {
	_, statErr := fs.Lstat(machine.files, name)

	return machine.found(statErr)
}

func (machine *server) found(readErr error) bool {
	if errors.Is(readErr, fs.ErrNotExist) {
		return false
	}
	machine.remember(readErr)

	return readErr == nil
}

func (machine *server) halves(layout *Layout, name string, now time.Time) []string {
	set := layout.Sets[name]
	var left, look, steps, used, warned []string
	for _, held := range slices.Concat(set.Members, set.Spares) {
		if last := machine.aside[held.Name]; last != "" {
			steps = append(steps, "leave "+held.Disk+machine.advise(layout, held.Disk))
			last += machine.eitherWay(&held) + machine.listed(layout, held.Disk)
			left = append(left, "set aside: "+held.Disk+", "+last)
		} else if machine.serves(set.Array, held.Name) {
			used = append(used, held.Disk)
		}
	}
	use := "in use: " + strings.Join(used, ", ")
	if name == system && machine.divided(&set) {
		warned, look = machine.warn(layout, now), machine.others(&set, left != nil)
		use += machine.reason(&set, now)
	}
	if left == nil {
		return slices.Concat(warned, look)
	}
	look = append(look, machine.offers(layout, used)...)
	told := []string{copies}
	if machine.mounted(layout.mount(name)) == nil {
		told = append(told, barred)
	}

	return slices.Concat(warned, told, steps, look, []string{use}, left)
}

func (machine *server) kinds(folder string) []string {
	var faults []string
	for _, kind := range machine.children(path.Join(folder, allocation)) {
		if kind.IsDir() && machine.exists(path.Join(folder, allocation, kind.Name(), single)) {
			faults = append(faults, "its "+kind.Name()+oneCopy)
		}
	}

	return faults
}

// lacking says whether a set of which a disk is set aside misses one too: connected, it may let the
// other back.
func (machine *server) lacking(layout *Layout) bool {
	return slices.ContainsFunc(
		slices.Collect(maps.Values(layout.Sets)),
		func(set declared) bool {
			legs := slices.Concat(set.Members, set.Spares)

			return machine.short(legs) && machine.divides(legs)
		},
	)
}

func (machine *server) legFault(entry, name string) string {
	if machine.exists(entry) {
		return ""
	}

	return name + " is not in its btrfs"
}

func (machine *server) members(
	members []member, entries, unit string, judged judge,
) []string {
	var faults []string
	for _, held := range members {
		fault := machine.closedLeg(held)
		if fault == "" && judged != nil {
			entry := entries + machine.opened[held.Name]
			fault = judged(entry, held.Name)
			if unit != "" && machine.value(entry, role) == "" {
				fault += cmp.Or(machine.reread[held.Name], machine.mend(unit, held.Disk))
			}
			fault += machine.trailed(entry, &held)
		}
		if fault != "" {
			faults = append(faults, held.Disk+": "+fault)
		}
	}

	return faults
}

func (machine *server) mend(unit, device string) string {
	step := fmt.Sprintf(
		": run sudo systemctl restart %s; if it stays out, sudo journalctl --unit=%s says why",
		unit, unit,
	)
	switch start := machine.silent[device]; {
	case machine.asked != nil && start == "", machine.undecided():
		return held
	case device == machine.renewed:
		return ofReplace
	case start == "":
		return step
	case start == leftOut && machine.asked == nil:
		return silence + step + again
	default:
		return silence + step
	}
}

func (machine *server) mends(set *declared, mount string, now time.Time) bool {
	return machine.complete(set) && machine.closed(mount) == nil &&
		machine.progress(set, mount, now) == nil
}

func (machine *server) mounted(mount string) []string {
	var last []string
	for line := range strings.Lines(machine.value("proc/self", "mountinfo")) {
		if fields := strings.Fields(line); len(fields) > mountPoint && fields[mountPoint] == mount {
			last = fields
		}
	}

	return last
}

func (machine *server) mountedAs(members []member) string {
	for _, volume := range machine.children(volumes) {
		folder := path.Join(volumes, volume.Name())
		if len(machine.within(folder, members)) > 0 {
			return folder
		}
	}

	return ""
}

func (machine *server) narrower(folder, metadata string) []string {
	var faults []string
	for _, kind := range []string{"metadata", "system"} {
		if metadata != pair && machine.exists(path.Join(folder, allocation, kind, pair)) {
			faults = append(faults, fmt.Sprintf("its %s is %s, not %s: run monad-disks "+
				"join on the last disk of the set", kind, pair, metadata))
		}
	}

	return faults
}

func (machine *server) needs(layout *Layout, device string) bool {
	for name := range layout.Sets {
		set := layout.Sets[name]
		legs := slices.Concat(set.Members, set.Spares)
		at := slices.IndexFunc(legs, func(held member) bool { return held.Disk == device })
		if at < 0 {
			continue
		}
		held, folder := legs[at], machine.mountedAs(set.Members)
		if machine.serves(set.Array, held.Name) || machine.lacks(slices.Delete(legs, at, at+1)) ||
			folder != "" && len(machine.within(folder, []member{held})) > 0 {
			return true
		}
	}

	return false
}

// offers names what keep would erase beside the disk: all that is set aside where it works. While a
// copy waits for an answer keep refuses, so nothing offers it.
func (machine *server) offers(layout *Layout, used []string) []string {
	if used == nil || machine.asked != nil || machine.lacking(layout) {
		return nil
	}
	var names []string
	for _, name := range slices.Sorted(maps.Keys(layout.Sets)) {
		set := layout.Sets[name]
		legs := slices.Concat(set.Members, set.Spares)
		if machine.divides(legs) && slices.ContainsFunc(legs, func(held member) bool {
			return held.Disk == used[0] && machine.serves(set.Array, held.Name)
		}) {
			names = append(names, name)
		}
	}

	return []string{fmt.Sprintf(keeps, strings.Join(names, joint), used[0])}
}

func (machine *server) remarks(set *declared, found *Set) {
	if set.Check.Unit == "" {
		return
	}
	last, disks := machine.result(set.Check), strings.Join(machine.spoiled(set), joint)
	said, step := disks+gaveBad+wroteAgain, fmt.Sprintf(checkAgain, set.Check.Unit)
	switch {
	case disks != "" && !last.Cut.IsZero():
		said, step = disks+gaveBad, ""
	case disks != "":
	case last.Deaf:
		said, step = unsaid, fmt.Sprintf(readWhy, set.Check.Unit)
	default:
		return
	}
	if found.Faults != nil {
		found.Faults = append(found.Faults, said)

		return
	}
	found.Remark = ", but " + said + step
}

func (machine *server) remember(readErr error) {
	if machine.failure == nil && readErr != nil {
		machine.failure = fmt.Errorf("%w: %w", errKernel, readErr)
	}
}

func (machine *server) rests(device, link string) bool {
	partition, present := machine.target(link)

	return present && machine.exists(path.Join(blocks, device, slaves, partition))
}

func (machine *server) scrubs(set *declared, mount string, now time.Time) string {
	if !machine.mends(set, mount, now) || machine.result(set.Scrub).Lost {
		return ""
	}

	return set.Scrub.Unit
}

func (machine *server) serves(array, name string) bool {
	return strings.Contains(machine.value(machine.entry(array, name), role), inSync)
}

func (machine *server) short(members []member) bool {
	return slices.ContainsFunc(members, func(held member) bool {
		_, present := machine.target(held.Disk)

		return !present
	})
}

func (machine *server) sift(layout *Layout) {
	for name := range layout.Sets {
		set := layout.Sets[name]
		for _, held := range slices.Concat(set.Members, set.Spares) {
			switch {
			case machine.aside[held.Name] == "":
			case machine.carrier(held) != "", !machine.runs(set.Array),
				machine.value(machine.entry(set.Array, held.Name), role) != "":
				delete(machine.aside, held.Name)
			default:
				delete(machine.silent, held.Disk)
			}
		}
	}
}

func (machine *server) spareFault(folder, name string) string {
	if fault := broken(machine.value(folder, role)); fault != "" {
		return name + fault
	}
	if machine.value(folder, slot) != unplaced {
		return "the spare " + name + " is in use"
	}

	return ""
}

func (machine *server) spoiled(set *declared) []string {
	if set.Check.Unit == "" {
		return nil
	}
	kept := machine.result(set.Check)
	var disks []string
	for _, held := range slices.Concat(set.Members, set.Spares) {
		if !machine.serves(set.Array, held.Name) {
			continue
		}
		if times := kept.Fails[held.on()]; times > 0 {
			disks = append(disks, fmt.Sprintf("%s (failed reads: %d)", held.Disk, times))
		} else if machine.errors(set.Array, held) > 0 || slices.Contains(kept.Met, held.on()) {
			disks = append(disks, held.Disk)
		}
	}

	return disks
}

func (machine *server) startsFrom(held *disk) bool {
	mount := machine.mounted(held.Start)
	partition, present := machine.target(held.Partitions.ESP)

	return present && len(mount) > 0 &&
		mount[deviceOf] == machine.value(path.Join(blocks, partition), deviceNo)
}

func (machine *server) stuck(set *declared, mount string) []string {
	if machine.mounted(mount) != nil || !machine.lacks(set.Members) {
		return nil
	}
	told := []string{kept}
	if machine.short(set.Members) {
		told = append(told, machine.connect(""))
	}
	if set.Array == "" {
		told = append(told, never)
	}

	return told
}

func (machine *server) target(link string) (name string, found bool) {
	target, linkErr := fs.ReadLink(machine.files, strings.TrimPrefix(link, "/"))

	return path.Base(target), machine.found(linkErr)
}

func (machine *server) torn(set *declared, mount, entries string, now time.Time) []string {
	var copies [][][2]int
	for _, each := range slices.Concat(set.Members, set.Spares) {
		entry := entries + machine.opened[each.Name]
		if strings.Contains(machine.value(entry, role), inSync) {
			copies = append(copies, machine.unread(entry))
		}
	}
	if len(copies) == 0 || machine.mounted(mount) == nil || machine.result(set.Scrub).Lost {
		return nil
	}
	lost := copies[0]
	for _, other := range copies[1:] {
		lost = shared(lost, other)
	}
	if len(lost) == 0 {
		return nil
	}

	if !machine.mends(set, mount, now) {
		return []string{torn}
	}

	return []string{torn + fmt.Sprintf(tornHow, fmt.Sprintf(mending, set.Scrub.Unit, mount))}
}

// trailed says why a good disk is copied again: the start found it one update of md apart. A leg
// that entered its array since, and left it, is out for another reason.
func (machine *server) trailed(entry string, held *member) string {
	if !machine.trails(held) {
		return ""
	}
	state := machine.value(entry, role)
	_, never := machine.begun.knew(held)
	if state == "" && never || state != "" && broken(state) == "" &&
		!strings.Contains(state, inSync) && machine.value(entry, slot) != unplaced {
		return oneApart
	}

	return ""
}

func (machine *server) trails(held *member) bool {
	return slices.Contains(machine.behindAt, held.Name+" "+held.Disk)
}

func (machine *server) unread(entry string) [][2]int {
	var ranges [][2]int
	begins := machine.value(entry, "offset")
	for line := range strings.Lines(machine.value(entry, badBlocks)) {
		var start, at, length int
		if _, scanErr := fmt.Sscan(begins+" "+line, &start, &at, &length); scanErr == nil {
			ranges = append(ranges, [2]int{at - start, at - start + length})
		}
	}

	return ranges
}

func (machine *server) unstarted(disks []disk) []string {
	var faults []string
	for place := range disks {
		held := &disks[place]
		if _, present := machine.target(held.Device); !present {
			continue
		}
		found := machine.closed(held.Start)
		if len(found) == 0 && !machine.startsFrom(held) {
			found = []string{"another disk is mounted at " + held.Start}
		}
		for _, fault := range found {
			faults = append(faults, held.Device+": "+fault)
		}
	}

	return faults
}

func (machine *server) value(folder, name string) string {
	content, readErr := fs.ReadFile(machine.files, path.Join(folder, name))
	machine.found(readErr)

	return strings.TrimSpace(string(content))
}

func (machine *server) volume(set *declared, mount string, now time.Time) []string {
	folder := machine.mountedAs(set.Members)
	if folder == "" {
		return slices.Concat(
			machine.stuck(set, mount), []string{unmounted + mount},
			machine.members(set.Members, "", "", nil),
		)
	}

	return slices.Concat(
		machine.closed(mount), machine.kinds(folder), machine.narrower(folder, set.Metadata),
		machine.devices(folder, mount, machine.scrubs(set, mount, now), set.Members),
		machine.members(set.Members, folder+legs, "", machine.legFault),
	)
}

func (machine *server) within(folder string, members []member) []member {
	var found []member
	for _, held := range members {
		device, open := machine.opened[held.Name]
		if open && machine.exists(folder+legs+device) {
			found = append(found, held)
		}
	}

	return found
}

func (machine *server) work(folder, array string) []string {
	var faults []string
	lost := machine.value(folder, degraded)
	if lost == "" {
		return []string{array + " does not run"}
	}
	if lost != "0" {
		faults = append(faults, fmt.Sprintf(
			"%s misses %s of its %s disks", array, lost, machine.value(folder, raidDisks),
		))
	}
	if action := machine.value(folder, syncAction); action != idle && action != checking {
		faults = append(faults, fmt.Sprintf(
			"%s is at work: %s (%s)", array, action, machine.value(folder, "sync_completed"),
		))
	}

	return faults
}

// broken says why a disk is out of its array. The kernel calls a sound one faulty too, until md has
// noted on it the blocks that do not read: it is then in_sync or spare as well, which one that is
// out never is (md.c, state_show, 6.18).
func broken(state string) string {
	words := strings.Split(state, ",")
	switch {
	case state == "":
		return " is not in its array"
	case slices.Contains(words, faulty) && !slices.Contains(words, inSync) &&
		!slices.Contains(words, "spare"):
		return " is faulty"
	default:
		return ""
	}
}

func clean(stats string) bool {
	return !slices.ContainsFunc(strings.Split(stats, "\n"), func(counter string) bool {
		return !strings.HasSuffix(counter, " 0")
	})
}

func look(files fs.FS, namer Namer) *server {
	machine := &server{
		files:    files,
		namer:    namer,
		aside:    make(map[string]string),
		opened:   make(map[string]string),
		silent:   make(map[string]string),
		reread:   make(map[string]string),
		answered: make(map[string]*witness),
	}
	machine.behindAt = strings.Split(machine.value("", behindFile), "\n")
	for line := range strings.Lines(machine.value("", asideFile)) {
		name, last, _ := strings.Cut(strings.TrimSpace(line), " ")
		machine.aside[name] = last
	}
	for line := range strings.Lines(machine.value("run", silentFile)) {
		device, start, _ := strings.Cut(strings.TrimSpace(line), " ")
		machine.silent[device] = start
	}
	for _, device := range machine.children(blocks) {
		if name := machine.called(device.Name(), named); name != "" {
			machine.opened[name] = device.Name()
		}
	}

	return machine
}

func shared(one, other [][2]int) [][2]int {
	var both [][2]int
	for _, here := range one {
		for _, there := range other {
			from, end := max(here[0], there[0]), min(here[1], there[1])
			if from < end {
				both = append(both, [2]int{from, end})
			}
		}
	}

	return both
}
