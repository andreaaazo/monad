// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Each step stays explicit; follow names the step that failed.
package installation

import (
	"context"
	"encoding/pem"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"

	"github.com/andreaaazo/monad/monados/installer/program/internal/firmware"
)

const (
	cryptsetup = "cryptsetup"
	noDiscard  = ",nodiscard"
	recursive  = "--recursive"
	unmount    = "umount"
	profiles   = "nix/var/nix/profiles"
)

const openFormat = `
The disk of %s now asks for its passphrase%s.
This USB stick types as a %q keyboard: if a right passphrase is refused, load the layout
of yours, as "loadkeys it" does, and start again.`

const (
	stillOpenFormat = "the disk is still open: restart this machine before anything else: %w"
	leftOpenFormat  = "the disk of the server is still open, and its restart closes it: %w"
)

const heldText = `
The firmware already holds the keys of this machine. If its settings show Secure Boot off,
turn it on.`

var (
	errNoSecureBoot = errors.New("this PC has no Secure Boot")
	errNotPEM       = errors.New("it is not a certificate")
	errNoSystem     = errors.New("no disk of this PC holds a monadOS")
	errOtherHost    = errors.New("the disk here is of another host")
	errUnchanged    = errors.New("stopped, and the firmware was not changed")
)

func (todo *job) findSystem(ctx context.Context) error {
	if len(todo.reasons) > 0 {
		return nil
	}

	var disks, partitions []string
	for position := range todo.facts.Partitions {
		found := &todo.facts.Partitions[position]
		if found.Label == todo.image.Installed.Label {
			disks = append(disks, fmt.Sprintf("%s, %s", found.Disk, found.Disk.Link()))
			partitions = append(partitions, found.Path)
		}
	}
	if len(disks) == 0 {
		return errNoSystem
	}

	chosen := 0
	if len(disks) > 1 {
		var askErr error
		chosen, askErr = todo.person.Choose(ctx, "\nThe disk of "+todo.host+":\n", disks)
		if askErr != nil {
			return askErr
		}
	}
	todo.disk, todo.partition = disks[chosen], partitions[chosen]

	return nil
}

func (todo *job) openDisk(ctx context.Context) error {
	device, named, discards := todo.partition, ": "+todo.disk, ""
	if len(todo.reasons) > 0 {
		if systemErr := todo.openSystem(ctx); systemErr != nil {
			return systemErr
		}
		if sayErr := todo.person.Say(paperText); sayErr != nil {
			return sayErr
		}
		device, named, discards = systemArray, "", noDiscard
	}
	sayErr := todo.person.Say(fmt.Sprintf(openFormat, todo.host, named, todo.image.KeyMap))
	if sayErr != nil {
		return sayErr
	}

	disk := todo.image.Installed
	openErr := todo.programs.Talk(ctx, cryptsetup, openAction, device, disk.Name)
	if openErr != nil {
		return openErr
	}
	todo.opened = append(todo.opened, []string{cryptsetup, closeAction, disk.Name})

	return todo.mountInstalled(ctx, discards)
}

func (todo *job) mountInstalled(ctx context.Context, discards string) error {
	for _, mount := range todo.image.Installed.Mounts {
		target := filepath.Join(todo.paths.Target, mount.Path)
		mountErr := todo.mount(ctx, mount.Options+discards, mount.Device, target)
		if mountErr != nil {
			return mountErr
		}
	}

	return nil
}

func (todo *job) mount(ctx context.Context, options, device, target string) error {
	_, mountErr := todo.programs.Read(
		ctx, "", "mount", "--mkdir", "--options", options, device, target,
	)
	if mountErr == nil {
		todo.opened = append(todo.opened, []string{unmount, target})
	}

	return mountErr
}

func (todo *job) closeDisk(ctx context.Context) error { return todo.closeFrom(ctx, 0) }

func (todo *job) closeFrom(ctx context.Context, first int) error {
	uncut := context.WithoutCancel(ctx)
	var failure error
	for _, closing := range slices.Backward(todo.opened[first:]) {
		_, closeErr := todo.programs.Read(uncut, "", closing[0], closing[1:]...)
		failure = errors.Join(failure, closeErr)
	}
	todo.opened = todo.opened[:first]

	if failure == nil {
		return nil
	}
	if todo.plan != nil && todo.plan.Locked != nil {
		return fmt.Errorf(leftOpenFormat, failure)
	}

	return fmt.Errorf(stillOpenFormat, failure)
}

func (todo *job) checkDisk(context.Context) error {
	system, systemErr := todo.lastVersion()
	if systemErr != nil {
		system, systemErr = todo.readProfile()
	}
	if systemErr != nil {
		return systemErr
	}

	name := `-nixos-system-` + regexp.QuoteMeta(todo.host) + `-\d{2}\.\d{2}\b`
	if !regexp.MustCompile(name).MatchString(system) {
		return fmt.Errorf("%w: it holds %s, not %s", errOtherHost, filepath.Base(system), todo.host)
	}

	return nil
}

// readProfile is the store path of the system that the open disk got last: on a server it may have
// been tried and given up.
func (todo *job) readProfile() (string, error) {
	folder := filepath.Join(todo.paths.Target, profiles)
	current, currentErr := os.Readlink(filepath.Join(folder, "system"))
	if currentErr != nil {
		return "", currentErr
	}

	return os.Readlink(filepath.Join(folder, current))
}

func (todo *job) checkAgain(context.Context) error {
	own, ownErr := todo.readOwn()
	if ownErr != nil {
		return ownErr
	}
	found, readErr := firmware.Read(todo.paths.System, own)
	if readErr != nil {
		return readErr
	}

	switch {
	case found.State == firmware.Absent:
		return errNoSecureBoot
	case found.State == firmware.Enrolled:
		return todo.person.Say(heldText)
	case found.State == firmware.Ready && !found.Former:
		return todo.planKeys(found)
	default:
		return errors.Join(todo.person.Say(todo.stepsFor(found)), errUnchanged)
	}
}

func (todo *job) readOwn() (map[string][]byte, error) {
	own := make(map[string][]byte)
	for _, name := range []string{firmware.Allowed, firmware.KEK} {
		file := filepath.Join(
			todo.paths.Target, *todo.plan.Keys, keysFolder, name, name+".pem",
		)
		//nolint:gosec // The path is the one the ISO gives.
		content, readErr := os.ReadFile(file)
		if readErr != nil {
			return nil, readErr
		}
		block, _ := pem.Decode(content)
		if block == nil {
			return nil, fmt.Errorf(readFormat, file, errNotPEM)
		}
		own[name] = block.Bytes
	}

	return own, nil
}
