// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Each step stays explicit, and each error names its command.
package sets

import (
	"context"
	"errors"
	"fmt"
	"path"
	"slices"
	"strconv"
	"strings"
)

const (
	once       = "count=1"
	onUSB      = "/dev/disk/by-id/usb-"
	partuuid   = "/dev/disk/by-partuuid/"
	stickTable = "label: gpt\nsize=1MiB, uuid=%s, name=monad-key\n"
	udev       = "udevadm"
	unmade     = "%w\nthe disks lost nothing, and what opened them still does, but what %s held " +
		"may be lost, and it may not start this server: until this ends well, a start with no " +
		"other key stick asks for the recovery passphrase. Run this again, with another stick if " +
		"it stops here again"
)

var errOther = errors.New("the stick does not give back the key written on it")

// MakeStick writes a new key on a USB stick, once the person proved the recovery passphrase and
// read what the stick holds, and lets it open the system beside every key that opens it already.
// A stick that opens it is left as it is.
func (host *Host) MakeStick(ctx context.Context, layout *Layout, device string) error {
	if unseen := host.faces(ctx, "stick asks before it erases"); unseen != nil {
		return unseen
	}
	machine := look(host.Files, host.Namer)
	isKey, unfit := host.fitsStick(ctx, machine, layout, device)
	if unfit != nil {
		return unfit
	}
	for _, out := range machine.outside(layout) {
		host.Say(
			out,
			" is out of the system in use, and does not learn a new key: started from it, the "+
				"server then asks for the recovery passphrase, also when this stick opens it now",
		)
	}
	if isKey {
		if host.tries(ctx, layout, "", layout.key()...) == nil {
			host.Say("nothing was written: this stick opens the system already")

			return nil
		}
		host.Say("the key on this stick does not open the system")
	}
	typed, unproved := host.proves(ctx, layout)
	if unproved != nil {
		return unproved
	}
	if refusal := host.discloses(ctx, device); refusal != nil {
		return refusal
	}
	if failure := host.writes(context.WithoutCancel(ctx), layout, device, typed); failure != nil {
		return fmt.Errorf(unmade, failure, device)
	}

	return nil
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
		{"", []string{udev, "settle"}},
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
	_, addErr := host.Run(ctx, typed, cryptsetup, "luksAddKey", "--batch-mode", piped,
		"--new-keyfile="+partuuid+layout.Stick, "--new-keyfile-size="+size,
		"/dev/"+layout.Sets[system].Array)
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
		said := machine.value(path.Join(blocks, device.Name()), "uevent")
		if slices.Contains(strings.Split(said, "\n"), "PARTUUID="+stick) {
			found = append(found, device.Name())
		}
	}

	return found
}

// outside gives each disk whose copy of the system md does not write.
func (machine *server) outside(layout *Layout) []string {
	var out []string
	for place := range layout.Disks {
		for _, held := range layout.parts(&layout.Disks[place]) {
			entry := machine.entry(held.array, held.Name)
			if held.array == layout.Sets[system].Array && broken(machine.value(entry, role)) != "" {
				out = append(out, held.Disk)
			}
		}
	}

	return out
}
