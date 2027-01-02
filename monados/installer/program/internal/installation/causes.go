// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx // Each sign that a machine gives of what stopped stays explicit.
package installation

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"path"
	"slices"
	"strconv"
	"strings"

	"github.com/andreaaazo/monad/monados/installer/program/internal/machine"
)

const goneText = `This one stopped answering: it was unplugged, or it broke. Check its cable:
`

const memoryText = `The memory of this machine ran out. Turn the machine off and on, and start from
this USB stick again: if the memory runs out again, the machine needs more.`

const mediumText = `The USB stick of this ISO is not plugged in any more, and nothing runs without
it. Plug it in, turn the machine off and on, and start from it again.`

const shortText = "The memory of this machine ran out."

const leftOutText = `The USB stick of this ISO is not plugged in any more. Leave it out: if the
command below does not answer, turn the machine off with its button.`

const (
	blockDevices = "sys/block"
	mountTable   = "proc/self/mountinfo"
	noRoom       = "no space left on device"
)

func (todo *job) causes(ctx context.Context, failure error) error {
	var found []error
	for _, disk := range todo.stoppedDisks(ctx) {
		found = append(found, stateError(goneText+disk.Numbered(disk.String())))
	}
	if todo.stick != nil && todo.lacks(todo.stick) {
		found = append(found, stateError(goneText+todo.stick.Numbered(nameStick(todo.stick))))
	}
	if todo.lacksMedium(ctx) {
		found = append(found, todo.cause(mediumText, leftOutText))
	}
	if todo.countKilled(ctx) > todo.killed ||
		!todo.isErasing && strings.Contains(strings.ToLower(failure.Error()), noRoom) {
		found = append(found, todo.cause(memoryText, shortText))
	}

	return errors.Join(found...)
}

func (todo *job) cause(again, settled string) stateError {
	if todo.isSettled {
		return stateError(settled)
	}

	return stateError(again)
}

func (todo *job) countKilled(ctx context.Context) uint64 {
	for line := range strings.Lines(todo.readNow(ctx, "proc/vmstat")) {
		var killed uint64
		if _, scanErr := fmt.Sscanf(line, "oom_kill %d", &killed); scanErr == nil {
			return killed
		}
	}

	return 0
}

func (todo *job) lacks(disk *machine.Disk) bool {
	_, statErr := fs.Stat(todo.paths.System, strings.TrimPrefix(disk.Link(), "/"))

	return errors.Is(statErr, fs.ErrNotExist)
}

func (todo *job) lacksMedium(ctx context.Context) bool {
	for line := range strings.Lines(todo.readNow(ctx, mountTable)) {
		if fields := strings.Fields(line); len(fields) > 4 && fields[4] == machine.Medium {
			_, statErr := fs.Lstat(todo.paths.System, path.Join("sys/dev/block", fields[2]))

			return errors.Is(statErr, fs.ErrNotExist)
		}
	}

	return false
}

func (todo *job) readNow(ctx context.Context, name string) string {
	content, readErr := fs.ReadFile(todo.paths.System, name)
	if readErr != nil {
		todo.log.ErrorContext(
			ctx,
			"read what stopped the installation",
			slog.Any(errorKey, readErr),
		)
	}

	return string(content)
}

func (todo *job) stoppedDisks(ctx context.Context) []machine.Disk {
	if todo.plan == nil {
		return nil
	}

	members := todo.stoppedMembers(ctx)
	var stopped []machine.Disk
	for _, link := range todo.plan.Disks {
		disk, isKnown := todo.facts.Find(link)
		if isKnown && (todo.lacks(&disk) || slices.Contains(members, link)) {
			stopped = append(stopped, disk)
		}
	}

	return stopped
}

func (todo *job) stoppedMembers(ctx context.Context) []string {
	members, listErr := fs.Glob(todo.paths.System, blockDevices+"/md*/md/dev-*/state")
	if !todo.isErasing || todo.plan.Server == nil || listErr != nil {
		return nil
	}

	var links []string
	for _, member := range members {
		folder := path.Dir(member)
		array := path.Base(path.Dir(path.Dir(folder)))
		state := todo.readNow(ctx, member)
		isIn := strings.Contains(state, inSync)
		if isIn && !todo.reads(ctx, array) || isOut(state) {
			links = append(links, todo.linkOf(ctx, folder))
		}
	}

	return links
}

// isOut says that md left a disk out. The kernel calls a sound one faulty too, until md has noted
// on it the blocks that do not read: it is then in_sync or spare as well (md.c, state_show, 6.18).
func isOut(state string) bool {
	return strings.Contains(state, "faulty") && !strings.Contains(state, inSync) &&
		!strings.Contains(state, spareOne)
}

func (todo *job) linkOf(ctx context.Context, member string) string {
	device := strings.TrimPrefix(path.Base(member), "dev-")
	name := strings.TrimSpace(todo.readNow(ctx, path.Join(blockDevices, device, "dm/name")))
	for position, disk := range todo.plan.Server.Layout.Disks {
		if strings.HasSuffix(name, "-"+strconv.Itoa(position)) {
			return disk.Device
		}
	}

	return ""
}
