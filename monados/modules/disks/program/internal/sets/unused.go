// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Each step has one function, and each error names its command.
package sets

import (
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"
)

const (
	btrfsAt     = 64*kibibyte + 64
	btrfsMagic  = "_BHRfS_M"
	headed      = 128 * kibibyte
	ofIntegrity = "DM_integrity"
	ofLUKS      = "crypto_LUKS"

	mayHold = "%s may hold files that no other disk has: %s: %v. First do what monad-disks " +
		"status says of it, then restart. Only if status still names this replace, and nothing " +
		"on the disk counts, run %s, then try again"
	noRead   = "it does not read: %w"
	outgrown = " was used since the replace that was formatting it was written down here: no " +
		"replace formats it again"
)

var (
	errUndeclared = errors.New("no set of this server declares it")
	errUsed       = errors.New("a set wrote on it since its format was cut")
)

// unused refuses a disk that a set may have used after the format of a replace was cut, as a server
// that starts from a disk left behind then does not know. That format leaves zeros in a part of md,
// and no btrfs in its LUKS. A part that it reached, and that does not open or read, is not known to
// be free.
func (host *Host) unused(
	ctx context.Context, machine *server, owner *disk, parts []*part,
) error {
	if unread := host.reads(ctx, owner.Device); unread != nil {
		return unread
	}
	for _, partition := range machine.partitions(owner.Device) {
		if partition == owner.Partitions.ESP {
			continue
		}
		if doubt := host.vacant(ctx, owner, parts, partition); doubt != nil {
			now := look(host.Files, host.Namer)

			return refuse(mayHold, owner.Device, partition, doubt,
				now.givesUp(owner, now.openOn(machine.partitions(owner.Device)...)))
		}
	}

	return machine.failure
}

// vacant says why a partition is not known to hold nothing. It is read first: the search for a
// signature finds none where the disk does not read.
func (host *Host) vacant(
	ctx context.Context, owner *disk, parts []*part, partition string,
) error {
	if _, readErr := host.Run(ctx, "", readable, partition); readErr != nil {
		return fmt.Errorf(noRead, readErr)
	}
	kinds, searchErr := host.searches(ctx, partition)
	if searchErr != nil {
		return searchErr
	}
	open, openErr := host.reached(ctx, owner, parts, partition, kinds)
	if openErr != nil {
		return fmt.Errorf("it does not open: %w", openErr)
	}
	blank := blankOf(parts, partition, kinds)
	machine := look(host.Files, host.Namer)
	for _, name := range open {
		head, readErr := host.head(ctx, machine, name)
		if readErr != nil {
			return fmt.Errorf(noRead, readErr)
		}
		if !blank(head) {
			return errUsed
		}
	}

	return machine.failure
}

// reached names what is open on a partition, and opens one that is closed as its format does. One
// with no signature, and nothing open on it, was not reached by that format.
func (host *Host) reached(
	ctx context.Context, owner *disk, parts []*part, partition string, kinds []string,
) ([]string, error) {
	open := look(host.Files, host.Namer).openOn(partition)
	signed := slices.Contains(kinds, ofIntegrity) || slices.Contains(kinds, ofLUKS)
	if len(open) > 0 || !signed {
		return open, nil
	}
	at := slices.IndexFunc(parts, func(held *part) bool { return held.Partition == partition })
	if at < 0 {
		return nil, errUndeclared
	}
	name := parts[at].Name
	_, openErr := host.Run(ctx, "", strings.Fields(owner.Open[name])...)

	return []string{name}, openErr
}

// head gives what the first blocks of an open part hold: where md and btrfs write who they are.
func (host *Host) head(ctx context.Context, machine *server, name string) (string, error) {
	node, movedErr := machine.node(name)
	if movedErr != nil {
		return "", movedErr
	}
	head, readErr := host.answer(ctx, copying, "if="+node, fmt.Sprintf("bs=%d", headed),
		"count=1", direct, quietly)
	if readErr == nil && len(head) != headed {
		readErr = io.ErrUnexpectedEOF
	}

	return head, readErr
}

// outgrows takes away what a replace wrote down as it began to format its disk, once that disk
// shows a superblock: this server was not there when a set took it.
func (run *returning) outgrows(
	ctx context.Context, layout *Layout, heard map[string]answer,
) error {
	kept := run.machine.takeover(layout)
	used := kept != nil && kept.void == nil && kept.halfway() &&
		slices.ContainsFunc(layout.Disks, func(held disk) bool {
			return held.Device == kept.New && slices.ContainsFunc(
				layout.parts(&held),
				func(each *part) bool { return heard[each.Name].said[placing] != "" },
			)
		})
	if !used {
		return nil
	}
	run.machine.renewed = ""
	run.Say(kept.New, outgrown)
	_, dropErr := run.Run(ctx, "", remove, force, layout.Resume.Result)

	return dropErr
}

// blankOf gives what the format leaves in a partition, by what this is declared for, as an old
// signature can stay beside the new one: zeros, or a LUKS with no btrfs.
func blankOf(parts []*part, partition string, kinds []string) func(head string) bool {
	ofBtrfs := slices.ContainsFunc(parts, func(held *part) bool {
		return held.Partition == partition && held.array == ""
	})
	if ofBtrfs && slices.Contains(kinds, ofLUKS) && !slices.Contains(kinds, ofIntegrity) {
		return func(head string) bool { return !strings.HasPrefix(head[btrfsAt:], btrfsMagic) }
	}

	return func(head string) bool { return strings.Trim(head, "\x00") == "" }
}

// givesUp gives the commands that give up all that a disk holds.
func (machine *server) givesUp(owner *disk, open []string) string {
	var steps []string
	if len(open) > 0 {
		steps = append(steps, "sudo "+strings.Join(unmap(strings.Join(open, " ")), " "))
	}
	if machine.startsFrom(owner) {
		steps = append(steps, "sudo umount "+owner.Start)
	}

	return strings.Join(append(steps, machine.wipe(owner.Device)), " && ")
}

// openOn names what is open on each of these partitions.
func (machine *server) openOn(partitions ...string) []string {
	return slices.DeleteFunc(slices.Sorted(maps.Keys(machine.opened)), func(name string) bool {
		return !slices.ContainsFunc(partitions, func(partition string) bool {
			return machine.rests(machine.opened[name], partition)
		})
	})
}
