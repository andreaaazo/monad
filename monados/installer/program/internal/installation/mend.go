// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Each step stays explicit; walk names the step that failed.
package installation

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"path"
	"slices"
	"strings"

	"github.com/andreaaazo/monad/monados/installer/program/internal/machine"
)

const unlockQuestion = `
The passphrase of the disk of this server, from your paper: 64 letters. What you type shows on
the screen until it is right.
Answer: `

const usedFormat = "\nUSED, " + writesText + ":\n%s"

const memoryKeys = "etc/ssh/authorized_keys.d/root"

var errOldMemory = errors.New("this system in memory lets in a key that person.nix does not" +
	" have. On the page of the provider start the rescue system of the server again, then run" +
	" cloud reach")

var errNotOne = errors.New("this server needs one disk with a monadOS, and one alone: on the page" +
	" of the provider, leave on it only the disk to mend")

// Unlock opens the disk of a cloud server that has a monadOS, erasing nothing, and asks what only
// the owner knows. After their yes the password is the new one, and the disk stays open for the
// system that the PC copies there, and for Mend.
func (installation *Installation) Unlock(ctx context.Context, order *Order) error {
	return installation.obey(ctx, order, func(todo *job) []step {
		return []step{
			{name: "check who enters this system in memory", run: todo.checkMemory},
			{name: "close what an earlier run left open", run: todo.closeLeft},
			{name: "find the disk to mend", run: todo.findLocked},
			{name: openDiskStep, run: todo.unlockFound},
			{name: mountServerStep, run: todo.mountServer},
			{name: checkDiskStep, run: todo.checkDisk},
			{name: readIdentityStep, run: todo.readIdentity},
			{name: "compare the key of the secrets", run: todo.compareNamed},
			{name: compareKeysStep, run: todo.compareAll},
			{name: readNetworkStep, run: todo.readNetwork},
			{name: "compare the network of the server", run: todo.compareNetwork},
			{name: askPasswordStep, run: todo.askLongPassword},
			{name: confirmRepairStep, run: todo.confirmRepair},
			{name: writePasswordStep, run: todo.writePassword},
			{name: writeNetworkStep, run: todo.writeNetwork},
		}
	})
}

// Mend installs the system that the PC copied on the disk after Unlock, reads its start back, and
// lets no version start that lets in a key now out.
func (installation *Installation) Mend(ctx context.Context, order *Order) error {
	return installation.obey(ctx, order, func(todo *job) []step {
		return []step{
			{name: checkMountedStep, run: todo.checkMounted},
			{name: "find what is open", run: todo.findOpened},
			{name: compareKeysStep, run: todo.compareAll},
			todo.still(step{name: installStep, run: todo.installSystem}),
			{name: readStartsStep, run: todo.readRepaired},
			{name: retireStep, run: todo.retire},
			{name: keepLogStep, run: todo.keepLog},
		}
	})
}

// checkMemory refuses a system in memory that is older than the change of the keys: who holds the
// lost one could enter it as root while the disk is open.
func (todo *job) checkMemory(context.Context) error {
	held, readErr := fs.ReadFile(todo.paths.System, memoryKeys)
	if readErr != nil {
		return readErr
	}
	entering := slices.Collect(maps.Values(todo.plan.Enter))
	for line := range strings.Lines(string(held)) {
		key := strings.Fields(line)
		if len(key) > 0 && !slices.Contains(entering, strings.Join(key[:min(len(key), 2)], " ")) {
			return errOldMemory
		}
	}

	return nil
}

func (todo *job) closeLeft(ctx context.Context) error {
	if findErr := todo.findOpened(ctx); findErr != nil {
		return findErr
	}

	return todo.closeDisk(ctx)
}

// findOpened takes over what another run left open, to close it at the end of this one.
func (todo *job) findOpened(context.Context) error {
	name := todo.plan.Locked.Name
	_, statErr := fs.Stat(todo.paths.System, path.Join("dev/mapper", name))
	if errors.Is(statErr, fs.ErrNotExist) {
		return nil
	}
	if statErr != nil {
		return statErr
	}
	todo.opened = append(todo.opened, []string{cryptsetup, closeAction, name})

	isMounted, readErr := todo.isMounted(todo.paths.Target)
	if isMounted {
		todo.opened = append(todo.opened, []string{unmount, recursive, todo.paths.Target})
	}

	return readErr
}

func (todo *job) findLocked(ctx context.Context) error {
	if readErr := todo.readPlaces(ctx); readErr != nil {
		return readErr
	}
	parts := make(map[string][]*machine.Partition)
	for position := range todo.facts.Partitions {
		part := &todo.facts.Partitions[position]
		parts[part.Label] = append(parts[part.Label], part)
	}
	starts, systems := parts[todo.plan.Locked.Start], parts[todo.plan.Locked.System]
	if len(starts) != 1 || len(systems) != 1 || starts[0].Disk.Link() != systems[0].Disk.Link() {
		return fmt.Errorf(
			"%w. Here %d have its start, and %d its system", errNotOne, len(starts), len(systems),
		)
	}
	used := systems[0].Disk
	todo.partition = systems[0].Path

	var left []machine.Disk
	for _, disk := range todo.allDisks() {
		if disk.Link() != used.Link() {
			left = append(left, disk)
		}
	}
	told := fmt.Sprintf(usedFormat, tellPlaces([]machine.Disk{used}))
	if len(left) > 0 {
		told += "NOT TOUCHED:\n" + tellPlaces(left)
	}

	return todo.person.Say(strings.TrimSuffix(told, "\n"))
}

func (todo *job) unlockFound(ctx context.Context) error {
	askErr := todo.unlock(
		ctx, passphrase{format: unlockQuestion},
		[][2]string{{todo.partition, todo.plan.Locked.Name}},
	)
	if askErr != nil {
		return askErr
	}

	return errors.Join(todo.shut...)
}

func (todo *job) compareAll(ctx context.Context) error {
	if readErr := todo.readKeys(ctx); readErr != nil {
		return readErr
	}

	return todo.compareKeys(ctx)
}
