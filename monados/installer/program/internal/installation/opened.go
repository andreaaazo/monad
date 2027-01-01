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
	arrays         = "/dev/md/"
	blockdev       = "blockdev"
	closeAction    = "close"
	dmsetup        = "dmsetup"
	integritysetup = "integritysetup"
	layerSize      = 256 << 20
	layers         = ".layers"
	leftInDoubt    = 65
	losetup        = "losetup"
	mapped         = "/dev/mapper/"
	mdadm          = "mdadm"
	newestFlag     = "--newest"
	pastTheCache   = "iflag=direct"
	lockedKind     = "crypto_LUKS"
	systemSet      = "system"
	systemArray    = arrays + systemSet
)

const foundFormat = `
The disks of this machine.
USED, %s:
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

const heldFormat = `the disks are still open. An installation leaves them so, and so does
another command while it runs: let that one end. Otherwise run reboot, and start from this USB
stick again. The files of a host that are in %s alone are lost then.`

const (
	aloneFormat   = "     its copy of the %s was last written alone, with no other disk\n"
	besideFormat  = "     its copy of the %s was last written together with another disk\n"
	dataReason    = "     its part of the data holds nothing that reads whole\n"
	noneReason    = "     no whole copy of the system reads on it\n"
	olderFormat   = "     its copy of the %s is older: the server went on without it\n"
	otherReason   = "     it is of a second server\n"
	spareReason   = "     its part of the system is a spare, with no copy on it yet\n"
	workReason    = "     it is of a workstation\n"
	writesText    = "opened to read and write, with nothing erased"
	writtenFormat = "     last written on 2 January 2006 at 15:04 UTC, by the clock of the server\n"
)

var (
	errApart = errors.New("the disks of this server do not tell which of them holds all the" +
		" newest files: each may hold some that another lacks. To see what one holds, turn the" +
		" machine off, unplug the others, start again, and run installer open, which writes" +
		" nothing on it. To go on, leave unplugged the ones to keep as they are")
	errNoWhole    = errors.New("no disk here holds a whole copy of the system of the server")
	errStrange    = errors.New("it names no whole copy, or a disk that it was not asked about")
	errTwoServers = errors.New(
		"the disks of two servers are here: turn the machine off, and unplug those of one",
	)
	errUnjudged = errors.New("which disks hold the newest files is not known, so none is used. To" +
		" go on with one alone, turn the machine off, unplug the others, and start again")
	errWorkstation = errors.New("the disk of a workstation is here beside one of a server: turn" +
		" the machine off, and unplug the one you do not mean")
)

//nolint:govet // The parts it is made of stand before what it points to.
type held struct {
	*mirror.Copy
	machine.Part

	disk *machine.Disk
}

func (one *held) company() string {
	if one.IsAlone() {
		return aloneFormat
	}

	return besideFormat
}

func (one *held) layer() string { return "look-" + filepath.Base(one.Device) }

func (one *held) name() string { return "part-" + filepath.Base(one.Device) }

func (one *held) set() string {
	if one.Role == systemSet {
		return systemSet
	}

	return fastSet
}

func (todo *job) lookAtDisks(ctx context.Context) error {
	if readErr := todo.readClosed(ctx); readErr != nil {
		return readErr
	}
	todo.reasons = make(map[*machine.Details]string)
	for _, one := range todo.parts(ctx) {
		memory, memoryErr := todo.makeMemory(ctx, one)
		if memoryErr != nil {
			return memoryErr
		}
		if readErr := todo.readPart(ctx, one, memory); readErr != nil {
			todo.leaveOut(ctx, one, readErr)

			continue
		}
		if one.Copy == nil {
			todo.locked = append(todo.locked, one)

			continue
		}
		todo.copies = append(todo.copies, one)
		if one.set() == systemSet {
			todo.reasons[one.disk.Details] += one.Written.Format(writtenFormat)
		}
	}

	return ctx.Err()
}

func (todo *job) readClosed(ctx context.Context) error {
	readErr := todo.readMachine(ctx)
	if readErr == nil && slices.ContainsFunc(todo.allDisks(), func(disk machine.Disk) bool {
		return disk.Open
	}) {
		return stateError(fmt.Sprintf(heldFormat, todo.paths.Working))
	}

	return readErr
}

func (todo *job) leaveOut(ctx context.Context, one *held, readErr error) {
	unread := fmt.Errorf("%s: %w", one.Device, readErr)
	todo.log.WarnContext(ctx, "no copy", slog.Any(errorKey, unread))
	if one.Copy != nil {
		todo.witnesses = append(todo.witnesses, one)
	}
	if one.set() != systemSet {
		todo.reasons[one.disk.Details] += dataReason

		return
	}
	reason := noneReason
	if errors.Is(readErr, mirror.ErrSpare) {
		reason = spareReason
	}
	todo.reasons[one.disk.Details] += reason
	if errors.Is(readErr, mirror.ErrNotWhole) {
		todo.spared = append(todo.spared, one.disk.Details)
	}
}

func (todo *job) allDisks() []machine.Disk {
	return slices.Concat(todo.facts.Disks, todo.facts.Unnamed)
}

func (todo *job) parts(ctx context.Context) []*held {
	var found []*held
	for _, disk := range todo.allDisks() {
		for _, part := range todo.partsOf(ctx, &disk) {
			found = append(found, &held{Part: part, disk: &disk})
		}
	}

	return found
}

func (todo *job) partsOf(ctx context.Context, disk *machine.Disk) []machine.Part {
	isShown := todo.action == openAction
	if isShown && len(disk.Parts) > 0 && !todo.refuseWrites(ctx, disk) {
		return nil
	}

	return slices.DeleteFunc(slices.Clone(disk.Parts), func(part machine.Part) bool {
		return part.Role != systemSet && (!isShown || part.Format == "")
	})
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

func (todo *job) readPart(ctx context.Context, one *held, memory string) error {
	size, sizeErr := todo.programs.Read(ctx, "", blockdev, "--getsz", one.Device)
	if sizeErr != nil {
		return sizeErr
	}
	_, layerErr := todo.programs.Read(
		ctx, "", dmsetup, "create", one.layer(), "--table", fmt.Sprintf(
			"0 %s snapshot %s %s N 8", strings.TrimSpace(string(size)), one.Device, memory,
		),
	)
	if layerErr != nil {
		return layerErr
	}
	todo.opened = append(todo.opened, []string{dmsetup, "remove", one.layer()})
	if one.Format == lockedKind {
		return nil
	}
	if openErr := todo.openPart(ctx, one, mapped+one.layer()); openErr != nil {
		return openErr
	}
	printed, examineErr := todo.programs.Read(ctx, "", mdadm, "--examine", mapped+one.name())
	if examineErr != nil {
		return examineErr
	}
	found, readErr := mirror.Read(string(printed))
	one.Copy = found

	return readErr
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
	used, pickErr := todo.pick(ctx, systemSet)
	if stopErr := errors.Join(pickErr, todo.sayDisks(writesText, used)); stopErr != nil {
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
		if openErr := todo.openPart(ctx, one, one.Device); openErr != nil {
			return openErr
		}
	}
	todo.used = used

	return todo.assemble(ctx, used)
}

func (todo *job) pick(ctx context.Context, set string) ([]*held, error) {
	copies := todo.copiesOf(set)
	if refusal := todo.refuse(copies); refusal != nil {
		return nil, refusal
	}
	newest, judgeErr := todo.judge(ctx, copies)
	if judgeErr != nil {
		for _, one := range copies {
			todo.explain(one, one.company())
		}
		if errors.Is(judgeErr, errApart) {
			return nil, judgeErr
		}

		return nil, errors.Join(errUnjudged, judgeErr)
	}

	return slices.DeleteFunc(copies, func(one *held) bool {
		isOlder := !slices.Contains(newest, one)
		if isOlder {
			todo.explain(one, olderFormat)
		}

		return isOlder
	}), nil
}

func (todo *job) explain(one *held, format string) {
	todo.reasons[one.disk.Details] += fmt.Sprintf(format, map[string]string{
		systemSet: systemSet, fastSet: "fast data",
	}[one.set()])
}

// judge asks the program by which a server starts, so that both follow one rule, and shows it the
// spares and the copies cut halfway too: they may know that the server went on without a whole one.
// One copy alone needs no judge: it opens even when that program fails.
func (todo *job) judge(ctx context.Context, copies []*held) ([]*held, error) {
	asked := slices.Concat(copies, todo.witnessesOf(copies[0]))
	if len(asked) == 1 {
		return copies, nil
	}
	words := []string{newestFlag}
	named := make(map[string]*held, len(asked))
	for _, one := range asked {
		file := filepath.Join(todo.paths.Log+layers, one.name()+".md")
		_, copyErr := todo.copyBlock(
			ctx, "", "if="+mapped+one.name(), "of="+file, "skip=1", pastTheCache,
		)
		if copyErr != nil {
			return nil, copyErr
		}
		todo.opened = append(todo.opened, []string{"rm", file})
		words, named[file] = append(words, file), one
	}

	printed, askErr := todo.programs.Read(ctx, "", todo.image.Arrays, words...)
	var ended interface{ ExitCode() int }
	if errors.As(askErr, &ended) && ended.ExitCode() == leftInDoubt {
		return nil, errApart
	}
	if askErr != nil {
		return nil, askErr
	}
	var newest []*held
	for file := range strings.FieldsSeq(string(printed)) {
		newest = append(newest, named[file])
	}
	if slices.Contains(newest, nil) || !slices.ContainsFunc(copies, func(one *held) bool {
		return slices.Contains(newest, one)
	}) {
		return nil, fmt.Errorf(stepFormat, todo.image.Arrays, errStrange)
	}

	return newest, nil
}

func (todo *job) witnessesOf(whole *held) []*held {
	return slices.DeleteFunc(slices.Clone(todo.witnesses), func(one *held) bool {
		return one.Mirror != whole.Mirror
	})
}

func (todo *job) copiesOf(set string) []*held {
	return slices.DeleteFunc(slices.Clone(todo.copies), func(one *held) bool {
		return one.set() != set
	})
}

func (todo *job) refuse(copies []*held) error {
	var refusal error
	for _, disk := range todo.allDisks() {
		isOfWorkstation := disk.Monados && !disk.Cloud && len(disk.Parts) == 0
		if isOfWorkstation && todo.action != openAction {
			todo.reasons[disk.Details] = workReason
			refusal = errWorkstation
		}
	}
	if len(copies) == 0 {
		return cmp.Or(refusal, errNoWhole)
	}
	for _, one := range copies {
		if one.Mirror != copies[0].Mirror {
			todo.reasons[one.disk.Details] += otherReason
			refusal = errTwoServers
		}
	}

	return refusal
}

func (todo *job) sayDisks(use string, used []*held) error {
	var here, left []string
	for _, disk := range todo.allDisks() {
		told := tell(disk.String(), &disk) + todo.reasons[disk.Details]
		if slices.ContainsFunc(used, func(one *held) bool {
			return one.disk.Details == disk.Details
		}) {
			here = append(here, told)
		} else {
			left = append(left, told)
		}
	}

	return todo.person.Say(fmt.Sprintf(
		foundFormat, use, cmp.Or(strings.Join(here, ""), "  none\n"), strings.Join(left, ""),
	))
}

func (todo *job) assemble(ctx context.Context, copies []*held, options ...string) error {
	array := arrays + copies[0].set()
	arguments := slices.Concat([]string{"--assemble", "--run"}, options, []string{array})
	for _, one := range copies {
		arguments = append(arguments, mapped+one.name())
	}
	_, runErr := todo.programs.Read(ctx, "", mdadm, arguments...)
	if runErr == nil {
		todo.opened = append(todo.opened, []string{mdadm, "--stop", quietFlag, array})
	}

	return runErr
}
