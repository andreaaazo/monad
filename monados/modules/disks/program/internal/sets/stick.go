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
	"strconv"
	"strings"
	"time"
)

const (
	once       = "count=1"
	onUSB      = "/dev/disk/by-id/usb-"
	partuuid   = "/dev/disk/by-partuuid/"
	stickTable = "label: gpt\nsize=1MiB, uuid=%s, name=monad-key\n"
	stranger   = "on %s it did not open the system: before the next restart, run sudo " +
		"monad-disks stick with its name, one of " + onUSB + "*, which tries it again, and makes " +
		"a new one of it only when it still does not. When it refuses that one, pull it out, and " +
		"name another USB stick. sudo journalctl --unit=%s says why, unless stick tried it"
	settles   = "settle"
	udev      = "udevadm"
	unplugged = "it is not plugged in, or does not read: a start asks for the recovery " +
		"passphrase on the screen of the server. Put it back, or make a new one, as " +
		"monad-disks --help says"
	unmade = "%w\nthe disks lost nothing, and what opened them still does, but what %s held " +
		"may be lost, and it may not start this server: until this ends well, a start with no " +
		"other key stick asks for the recovery passphrase. Run this again, with another stick if " +
		"it stops here again"
)

var errOther = errors.New("the stick does not give back the key written on it")

// MakeStick writes a new key on a USB stick, once the person proved the recovery passphrase and
// read what the stick holds, and lets it open the system. A stick that opens it is left as it is.
// Then it closes the older keys, once the person typed that too.
func (host *Host) MakeStick(ctx context.Context, layout *Layout, device string) error {
	if unseen := host.faces(ctx, "stick asks before it erases"); unseen != nil {
		return unseen
	}
	machine := look(host.Files, host.Namer)
	isKey, unfit := host.fitsStick(ctx, machine, layout, device)
	if unfit != nil {
		return unfit
	}
	outside := machine.lagging(layout, func(state string) bool { return broken(state) != "" })
	for _, out := range outside {
		host.Say(
			out,
			" is out of the system in use, and does not learn a new key: started from it, the "+
				"server then asks for the recovery passphrase, also when this stick opens it now",
		)
	}
	opens, typed, failure := false, "", error(nil)
	if isKey {
		opens, failure = host.opensAlready(ctx, layout)
	}
	if !opens {
		typed, failure = host.renews(ctx, layout, device)
	}
	if failure != nil {
		return failure
	}

	return host.closes(ctx, layout, typed)
}

// TryStick opens the system with the stick in the server, as a start does, and keeps whether it
// did: status has no privilege, and cannot. It changes nothing on the stick, nor on the disks.
func (host *Host) TryStick(ctx context.Context, layout *Layout) error {
	machine := &server{files: host.Files}
	if machine.keys(layout.Stick) == nil {
		return cmp.Or(machine.failure, refuse("the key stick is not plugged in"))
	}
	_, failure := host.attempts(ctx, layout, noLocks)

	return failure
}

// attempts keeps what a try says, unless the try itself was cut: that says nothing of the stick.
func (host *Host) attempts(
	ctx context.Context, layout *Layout, words ...string,
) (opens bool, failure error) {
	failure = host.tries(ctx, layout, "", slices.Concat(layout.key(), words)...)
	if failure != nil && ctx.Err() != nil {
		return false, failure
	}

	return failure == nil, host.marks(ctx, layout, failure)
}

// fitsStick refuses what is not a USB stick free to be erased, and says whether it has the name
// that a start looks for.
func (host *Host) fitsStick(
	ctx context.Context, machine *server, layout *Layout, device string,
) (isKey bool, refusal error) {
	name, present := machine.target(device)
	declared := slices.ContainsFunc(layout.Disks, func(held disk) bool {
		of, _ := machine.target(held.Device)

		return of == name
	})
	switch {
	case !strings.HasPrefix(device, onUSB):
		return false, refuse("%s is not the name of a USB stick: ls %s* shows them", device, onUSB)
	case !present:
		return false, refuse(noDisk, device)
	case machine.exists(path.Join(blocks, name, numbered)):
		return false, refuse("%s is a part of a stick: name the whole stick", device)
	case declared:
		return false, refuse("%s is a disk of this server", device)
	}
	for _, key := range machine.keys(layout.Stick) {
		if !machine.exists(path.Join(blocks, name, key)) {
			return false, refuse(
				"/dev/%s is on another key stick of this server, and a start could "+
					"take that one: pull it out, then run this again",
				key,
			)
		}
		isKey = true
	}
	if machine.failure != nil {
		return false, machine.failure
	}
	if unread := host.reads(ctx, device); unread != nil {
		return false, unread
	}

	return isKey, host.claims(device)
}

func (host *Host) discloses(ctx context.Context, device string) error {
	held, readErr := host.Read(ctx, "", "lsblk", "--properties-by=blkid",
		"--output=NAME,SIZE,FSTYPE,LABEL,PARTLABEL,MODEL", device)
	if readErr != nil {
		return refuse("nothing was erased: what %s holds is not known: %v", device, readErr)
	}
	host.Say(
		"this erases for good all that ",
		device,
		" holds. A part with no FSTYPE may hold data "+
			"too, and monad-key is the key of a server:\n",
		strings.TrimSpace(held),
	)

	return host.consents(ctx)
}

func (host *Host) opensAlready(ctx context.Context, layout *Layout) (opens bool, failure error) {
	opens, unkept := host.attempts(ctx, layout)
	if opens {
		host.Say("nothing was written: this stick opens the system already")

		return true, unkept
	}
	host.Say("the key on this stick does not open the system")

	return false, nil
}

// renews makes the stick, and gives the passphrase that it proved first.
func (host *Host) renews(
	ctx context.Context, layout *Layout, device string,
) (typed string, failure error) {
	typed, unproved := host.proves(ctx, layout)
	if unproved != nil {
		return "", unproved
	}
	if refusal := host.discloses(ctx, device); refusal != nil {
		return "", refusal
	}
	ctx = context.WithoutCancel(ctx)
	if cutErr := host.cut(ctx, &server{files: host.Files}, layout.Try, nil); cutErr != nil {
		return "", fmt.Errorf("nothing was erased: %w", cutErr)
	}
	if unwritten := host.writes(ctx, layout, device, typed); unwritten != nil {
		return "", fmt.Errorf(unmade, unwritten, device)
	}

	return typed, host.marks(ctx, layout, nil)
}

// marks keeps that the stick opened the system or, after a failure, that it did not.
func (host *Host) marks(ctx context.Context, layout *Layout, failure error) error {
	if failure != nil {
		return host.cut(ctx, &server{files: host.Files}, layout.Try, failure)
	}
	slots, unkept := host.slots(ctx, layout)
	if unkept == nil {
		unkept = host.keep(ctx, layout.Try, &result{
			Full: host.Now().UTC(), Cut: time.Time{}, Mismatches: 0, Lost: false,
			Keys: len(slots), Met: nil,
		})
	}
	if unkept != nil {
		return fmt.Errorf("the stick opens the system, but monad-disks status does not know it: %w",
			unkept)
	}

	return nil
}

// writes gives the key to the system only once the stick gave it back: one that fails changes
// nothing on the disks.
func (host *Host) writes(ctx context.Context, layout *Layout, device, typed string) error {
	size := strconv.Itoa(layout.StickSize)
	copies := func(ends ...string) []string {
		return append(
			[]string{"dd", "bs=" + size, once, "iflag=fullblock", "status=none"}, ends...,
		)
	}
	key, drawErr := host.Read(ctx, "", copies("if=/dev/urandom")...)
	if drawErr != nil {
		return drawErr
	}
	for _, step := range []struct {
		given string
		words []string
	}{
		{fmt.Sprintf(stickTable, layout.Stick), []string{
			"sfdisk", "--wipe=always", "--wipe-partitions=always", device,
		}},
		{"", []string{udev, settles}},
		{key, copies("of="+device+"-part1", "conv=nocreat,fsync")},
	} {
		if _, writeErr := host.Run(ctx, step.given, step.words...); writeErr != nil {
			return writeErr
		}
	}
	kept, readErr := host.Read(ctx, "", copies("if="+partuuid+layout.Stick, "iflag=direct")...)
	if readErr != nil {
		return readErr
	}
	if kept != key {
		return errOther
	}
	_, addErr := host.Run(ctx, typed, cryptsetup, "luksAddKey", batch, piped,
		"--new-keyfile="+partuuid+layout.Stick, "--new-keyfile-size="+size,
		layout.locked())
	if addErr != nil {
		return addErr
	}

	return host.tries(ctx, layout, "", layout.key()...)
}

// key gives cryptsetup the stick as a start does.
func (layout *Layout) key() []string {
	return []string{
		"--key-file=" + partuuid + layout.Stick,
		"--keyfile-size=" + strconv.Itoa(layout.StickSize),
	}
}

// keys gives each partition with the name that a start looks for: the link of udev shows one alone.
func (machine *server) keys(stick string) []string {
	var found []string
	for _, device := range machine.children(blocks) {
		said := machine.called(device.Name(), uevent)
		if slices.Contains(strings.Split(said, "\n"), "PARTUUID="+stick) {
			found = append(found, device.Name())
		}
	}

	return found
}

// lagging gives each disk whose copy of the system is in a state that lacks what is asked.
func (machine *server) lagging(layout *Layout, lacks func(state string) bool) []string {
	var out []string
	for place := range layout.Disks {
		for _, held := range layout.parts(&layout.Disks[place]) {
			entry := machine.entry(held.array, held.Name)
			if held.array == layout.Sets[system].Array && lacks(machine.value(entry, role)) {
				out = append(out, held.Disk)
			}
		}
	}

	return out
}

func readStick(files fs.FS, layout *Layout, now time.Time) (Set, error) {
	machine := &server{files: files}
	found := Set{Name: "stick", Faults: nil, Reads: nil, Fresh: true}
	kept, unit := machine.result(layout.Try), layout.Try.Unit
	opened := "it opened the system on " + kept.Full.Format(time.DateOnly)
	again := ": run sudo systemctl start --no-block " + unit
	switch age := now.Sub(kept.Full); {
	case machine.keys(layout.Stick) == nil:
		found.Faults = []string{unplugged}
	case !kept.Cut.IsZero():
		found.Faults = []string{fmt.Sprintf(stranger, kept.Cut.Format(time.DateOnly), unit)}
	case kept.Full.IsZero():
		found.Reads, found.Fresh = []string{"no try of its key yet" + again}, false
	case age < 0 || age > freshness*day:
		late := fmt.Sprintf(tooOld, freshness)
		found.Reads, found.Fresh = []string{opened + late + again}, false
	default:
		found.Reads = []string{opened + ", and " + unit + " tries it each month"}
	}
	if found.Faults == nil && kept.Keys > ways {
		found.Reads = append(found.Reads, fmt.Sprintf(several, kept.Keys))
	}

	return found, machine.failure
}
