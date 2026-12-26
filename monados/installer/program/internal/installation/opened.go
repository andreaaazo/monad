// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Each step stays explicit; work names the step that failed.
package installation

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/andreaaazo/monad/monados/installer/program/internal/machine"
	"github.com/andreaaazo/monad/monados/installer/program/internal/mirror"
)

const (
	closeAction    = "close"
	dmsetup        = "dmsetup"
	integritysetup = "integritysetup"
	layerSize      = 256 << 20
	layers         = ".layers"
	losetup        = "losetup"
	mapped         = "/dev/mapper/"
	mdadm          = "mdadm"
	openAction     = "open"
	systemArray    = "/dev/md/system"
)

const foundFormat = `
The disks of this machine.
USED, opened to read and write, with nothing erased:
%sNOT TOUCHED:
%s  the USB stick of this ISO`

const lackingQuestion = `
Another disk of this server is not here, or does not read. If the server ever started without
the one used here, what it wrote since is on the other alone. If the other may still work,
answer no, turn the machine off, connect it, and start again.
Go on without it?`

const paperText = `
Have your paper at hand: the passphrase asked next is the recovery one of this server, 8 groups
of 8 small letters with a dash between them. Nothing shows while you type.`

const (
	noneReason    = "     no whole copy of the system reads on it\n"
	olderReason   = "     its copy of the system is older: the server went on without it\n"
	otherReason   = "     it is of a second server\n"
	workReason    = "     it is of a workstation\n"
	writtenFormat = "     last written on 2 January 2006 at 15:04 UTC, by the clock of the server\n"
)

var (
	errApart = errors.New("two disks of this server went on one without the other: each may" +
		" hold files that the other lacks. Turn the machine off, unplug the one to leave as it" +
		" is, and start again")
	errNoWhole    = errors.New("no disk here holds a whole copy of the system of the server")
	errTwoServers = errors.New(
		"the disks of two servers are here: turn the machine off, and unplug those of one",
	)
	errWorkstation = errors.New("the disk of a workstation is here beside one of a server: turn" +
		" the machine off, and unplug the one you do not mean")
)

type held struct {
	*mirror.Copy

	disk *machine.Details
}

func (one *held) layer() string { return "look-" + filepath.Base(one.disk.System) }

func (one *held) name() string { return "part-" + filepath.Base(one.disk.System) }

func (todo *job) lookAtDisks(ctx context.Context) error {
	if readErr := todo.readMachine(ctx); readErr != nil {
		return readErr
	}
	todo.reasons = make(map[*machine.Details]string)
	for _, disk := range todo.allDisks() {
		if disk.System == "" {
			continue
		}
		one := &held{disk: disk.Details}
		memory, memoryErr := todo.makeMemory(ctx, one)
		if memoryErr != nil {
			return memoryErr
		}
		if readErr := todo.readMirror(ctx, one, memory); readErr != nil {
			unread := fmt.Errorf("%s: %w", disk.System, readErr)
			todo.log.WarnContext(ctx, "no copy", slog.Any(errorKey, unread))
			todo.reasons[disk.Details] = noneReason

			continue
		}
		todo.reasons[disk.Details] = one.Written.Format(writtenFormat)
		todo.copies = append(todo.copies, one)
	}

	return ctx.Err()
}

func (todo *job) allDisks() []machine.Disk {
	return slices.Concat(todo.facts.Disks, todo.facts.Unnamed)
}

func (todo *job) makeMemory(ctx context.Context, one *held) (string, error) {
	file := filepath.Join(todo.paths.Log+layers, one.layer())
	writeErr := errors.Join(
		os.MkdirAll(filepath.Dir(file), privateFolder),
		os.WriteFile(file, nil, logFile), os.Truncate(file, layerSize),
	)
	if writeErr != nil {
		return "", writeErr
	}
	todo.opened = append(todo.opened, []string{"rm", file})

	loop, loopErr := todo.programs.Read(ctx, "", losetup, "--find", "--show", file)
	if loopErr != nil {
		return "", loopErr
	}
	memory := strings.TrimSpace(string(loop))
	todo.opened = append(todo.opened, []string{losetup, "--detach", memory})

	return memory, nil
}

func (todo *job) readMirror(ctx context.Context, one *held, memory string) error {
	size, sizeErr := todo.programs.Read(ctx, "", "blockdev", "--getsz", one.disk.System)
	if sizeErr != nil {
		return sizeErr
	}
	_, layerErr := todo.programs.Read(
		ctx, "", dmsetup, "create", one.layer(), "--table", fmt.Sprintf(
			"0 %s snapshot %s %s N 8", strings.TrimSpace(string(size)), one.disk.System, memory,
		),
	)
	if layerErr != nil {
		return layerErr
	}
	todo.opened = append(todo.opened, []string{dmsetup, "remove", one.layer()})
	if openErr := todo.openPart(ctx, one, mapped+one.layer()); openErr != nil {
		return openErr
	}
	printed, examineErr := todo.programs.Read(ctx, "", mdadm, "--examine", mapped+one.name())
	found, readErr := mirror.Read(string(printed))
	one.Copy = found

	return errors.Join(examineErr, readErr)
}

func (todo *job) openPart(ctx context.Context, one *held, device string) error {
	_, openErr := todo.programs.Read(
		ctx, "", integritysetup, openAction, "--allow-discards", device, one.name(),
	)
	if openErr == nil {
		todo.opened = append(todo.opened, []string{integritysetup, closeAction, one.name()})
	}

	return openErr
}

func (todo *job) openSystem(ctx context.Context) error {
	used, pickErr := todo.pick()
	if stopErr := errors.Join(pickErr, todo.sayDisks(used)); stopErr != nil {
		return stopErr
	}
	if used[0].Lacks(len(used)) {
		isAgreed, askErr := todo.person.Confirm(ctx, lackingQuestion)
		if askErr != nil || !isAgreed {
			return errors.Join(askErr, errUnchanged)
		}
	}
	if closeErr := todo.closeDisk(ctx); closeErr != nil {
		return closeErr
	}
	for _, one := range used {
		if openErr := todo.openPart(ctx, one, one.disk.System); openErr != nil {
			return openErr
		}
	}
	if assembleErr := todo.assemble(ctx, used); assembleErr != nil {
		return assembleErr
	}

	return todo.person.Say(paperText)
}

func (todo *job) pick() ([]*held, error) {
	if refusal := todo.refuse(); refusal != nil {
		return nil, refusal
	}
	found := make([]*mirror.Copy, 0, len(todo.copies))
	for _, one := range todo.copies {
		found = append(found, one.Copy)
	}
	newest, isSure := mirror.Newest(found)
	if !isSure {
		return nil, errApart
	}

	return slices.DeleteFunc(slices.Clone(todo.copies), func(one *held) bool {
		isOlder := one.Copy != newest && !one.With(newest)
		if isOlder {
			todo.reasons[one.disk] += olderReason
		}

		return isOlder
	}), nil
}

func (todo *job) refuse() error {
	var refusal error
	for _, disk := range todo.allDisks() {
		if disk.Monados && disk.System == "" {
			todo.reasons[disk.Details] = workReason
			refusal = errWorkstation
		}
	}
	if len(todo.copies) == 0 {
		return cmp.Or(refusal, errNoWhole)
	}
	for _, one := range todo.copies {
		if one.Mirror != todo.copies[0].Mirror {
			todo.reasons[one.disk] += otherReason
			refusal = errTwoServers
		}
	}

	return refusal
}

func (todo *job) sayDisks(used []*held) error {
	var here, left []string
	for _, disk := range todo.allDisks() {
		told := tell(disk.String(), &disk) + todo.reasons[disk.Details]
		if slices.ContainsFunc(used, func(one *held) bool {
			return one.disk == disk.Details
		}) {
			here = append(here, told)
		} else {
			left = append(left, told)
		}
	}

	return todo.person.Say(fmt.Sprintf(
		foundFormat, cmp.Or(strings.Join(here, ""), "  none\n"), strings.Join(left, ""),
	))
}

func (todo *job) assemble(ctx context.Context, copies []*held) error {
	arguments := make([]string, 0, len(copies)+1)
	arguments = append(arguments, "--assemble", "--run", systemArray)
	for _, one := range copies {
		arguments = append(arguments, mapped+one.name())
	}
	_, runErr := todo.programs.Read(ctx, "", mdadm, arguments...)
	if runErr == nil {
		todo.opened = append(todo.opened, []string{mdadm, "--stop", quietFlag, systemArray})
	}

	return runErr
}
