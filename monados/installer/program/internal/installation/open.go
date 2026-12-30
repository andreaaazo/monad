// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Each step stays explicit; follow names the step that failed.
package installation

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/andreaaazo/monad/monados/installer/program/internal/machine"
)

const (
	bash       = "bash"
	btrfs      = "btrfs"
	deviceWord = "device"
	fastSet    = "fast"
	indent     = "\n  "
	wrongKey   = 2
	openState  = "Nothing was written on the disks of the server. Once the cause is gone, run" +
		" again: installer open"
)

const (
	muteReason  = "     it does not answer\n"
	readsText   = "to read only, with nothing written on them"
	stillFormat = `mdadm --action=frozen %[1]s && echo 1000000000 >/sys/class/block/"$(basename` +
		` "$(realpath %[1]s)")"/md/max_read_errors && mdadm --readwrite %[1]s`
)

const recoveryQuestion = `
The recovery passphrase of this server, from your paper: 8 groups of 8 letters. What you type
shows on the screen until it is right.
Answer: `

const shownFormat = `
Open, to read only. Until you type exit, this machine refuses to write on the disks of the
server, so nothing you do here changes them:
  %s
What is not there may be on a disk that does not read, or is not connected. To look on that one
too: type exit, turn the machine off, connect it, and run again: installer open
%s
This USB stick types as a %q keyboard: load the layout of yours, as "loadkeys it" does.
To copy files out, plug in a USB disk, and type one command at a time. If one prints an error,
do not go on to the next: the files would be copied to no disk.
  ls -l /dev/disk/by-id/usb*
     it lists the USB disks: find yours by its brand, and its name at the end, as sdc1
  mount --mkdir /dev/NAME /usb
     with that name in the place of NAME
  ls %s
     it lists the folders: add /@home, and a name, to see what one holds
  cp --recursive %[4]s/FOLDER /usb/
     with the folder you want in the place of FOLDER
  umount /usb
     once it gives the prompt back, you can take the USB disk out
When you have all you need, type exit: it closes the disks of the server.`

const (
	shutFormat = "\nNOT OPEN, so not all is here:\n%s\n"
	systemText = ": the system. The files of the people are in @home, those of the services in" +
		" @persist"
)

var (
	errNothing    = errors.New("nothing of this server opens")
	errPassphrase = errors.New(
		"it opens nothing here: compare it with your paper, and type it again",
	)
	errUnlike = errors.New("it has 8 groups of 8 letters, and never one of a m o p q s w x y z")
)

// Open shows the person what the disks of a server hold, and writes nothing on them.
func (installation *Installation) Open(ctx context.Context) (err error) {
	todo := &job{Installation: installation, action: openAction, state: openState}
	defer func() {
		err = errors.Join(err, todo.closeDisk(context.WithoutCancel(ctx)))
	}()

	return todo.follow(ctx, []step{
		{name: lookStep, run: todo.lookAtDisks},
		{name: openDisksStep, run: todo.openAll},
		{name: "show what they hold", run: todo.show},
	})
}

func (todo *job) refuseWrites(ctx context.Context, disk *machine.Disk) bool {
	_, holdErr := todo.programs.Read(ctx, "", blockdev, "--setro", disk.Link())
	if holdErr != nil {
		todo.log.WarnContext(ctx, "no answer", slog.Any(errorKey, holdErr))
		todo.reasons[disk.Details] = muteReason

		return false
	}
	todo.opened = append(todo.opened, []string{blockdev, "--setrw", disk.Link()})

	return true
}

func (todo *job) openAll(ctx context.Context) error {
	sets, pickErr := todo.pickSets(ctx)
	var used []*held
	if pickErr == nil {
		used = append(slices.Concat(sets...), todo.locked...)
	}
	if stopErr := errors.Join(pickErr, todo.sayDisks(readsText, used)); stopErr != nil {
		return stopErr
	}
	if len(used) == 0 {
		return errNoWhole
	}

	volumes := make([][2]string, 0, len(used))
	for _, copies := range sets {
		set := copies[0].set()
		if startErr := todo.assembleStill(ctx, copies); startErr != nil {
			todo.shut = append(todo.shut, fmt.Errorf(stepFormat, set, startErr))
		} else {
			volumes = append(volumes, [2]string{arrays + set, set})
		}
	}
	for _, one := range used {
		if one.Copy == nil {
			volumes = append(volumes, [2]string{mapped + one.layer(), one.name()})
		}
	}

	return todo.unlock(ctx, recoveryPaper(), volumes)
}

func (todo *job) pickSets(ctx context.Context) (sets [][]*held, failure error) {
	for _, set := range []string{systemSet, fastSet} {
		if len(todo.copiesOf(set)) == 0 {
			continue
		}
		copies, pickErr := todo.pick(ctx, set)
		if pickErr != nil {
			return nil, pickErr
		}
		sets = append(sets, copies)
	}

	return sets, nil
}

func (todo *job) assembleStill(ctx context.Context, copies []*held) error {
	if startErr := todo.assemble(ctx, copies, "--readonly"); startErr != nil {
		return startErr
	}
	_, stillErr := todo.programs.Read(
		ctx, "", bash, "-c", fmt.Sprintf(stillFormat, arrays+copies[0].set()),
	)

	return stillErr
}

func recoveryPaper() passphrase { return passphrase{format: recoveryQuestion, kept: "-"} }

func (todo *job) unlock(ctx context.Context, paper passphrase, volumes [][2]string) error {
	_, askErr := todo.person.Text(ctx, paper.format, func(typed string) error {
		bare := regexp.MustCompile(`[^a-z]+`).ReplaceAllString(strings.ToLower(typed), "")
		if len(bare) != groups*groupSize || strings.Trim(bare, letters) != "" {
			return errUnlike
		}

		written := regexp.MustCompile(`.{8}`).FindAllString(bare, groups)
		todo.recovery = strings.Join(written, paper.kept)

		return todo.try(ctx, volumes, todo.recovery)
	})

	return errors.Join(askErr, todo.person.Say(clearScreen))
}

func (todo *job) try(ctx context.Context, volumes [][2]string, passphrase string) error {
	var shut []error
	isRefused := false
	for _, one := range volumes {
		_, openErr := todo.programs.Read(
			ctx, passphrase, cryptsetup, openAction, "--key-file", "-", one[0], one[1],
		)
		if openErr == nil {
			todo.unlocked = append(todo.unlocked, one[1])
			todo.opened = append(todo.opened, []string{cryptsetup, closeAction, one[1]})

			continue
		}
		shut = append(shut, fmt.Errorf(stepFormat, one[1], openErr))
		var left interface{ ExitCode() int }
		isRefused = isRefused || errors.As(openErr, &left) && left.ExitCode() == wrongKey
	}
	if isRefused && len(todo.unlocked) == 0 {
		return errPassphrase
	}
	todo.shut = append(todo.shut, shut...)

	return nil
}

func (todo *job) show(ctx context.Context) error {
	if _, scanErr := todo.programs.Read(ctx, "", btrfs, deviceWord, "scan"); scanErr != nil {
		return scanErr
	}
	for _, name := range todo.unlocked {
		if mountErr := todo.mountShown(ctx, name); mountErr != nil {
			todo.shut = append(todo.shut, fmt.Errorf(stepFormat, name, mountErr))
		}
	}
	if len(todo.shown) == 0 {
		return errors.Join(append([]error{errNothing}, todo.shut...)...)
	}
	shut := ""
	if len(todo.shut) > 0 {
		shut = fmt.Sprintf(shutFormat, errors.Join(todo.shut...))
	}
	folders := strings.Join(todo.shown, indent)
	system := filepath.Join(todo.paths.Target, systemSet)
	sayErr := todo.person.Say(fmt.Sprintf(
		shownFormat, strings.Replace(folders, system, system+systemText, 1), shut,
		todo.image.KeyMap, todo.shown[0],
	))
	if sayErr != nil {
		return sayErr
	}

	talkErr := todo.programs.Talk(ctx, bash, "--login")
	var left interface{ ExitCode() int }
	if errors.As(talkErr, &left) && ctx.Err() == nil {
		return nil
	}

	return talkErr
}

func (todo *job) mountShown(ctx context.Context, name string) error {
	folder := name
	if name != systemSet {
		label, labelErr := todo.programs.Read(
			ctx, "", btrfs, "filesystem", "label", mapped+name,
		)
		if labelErr != nil {
			return labelErr
		}
		folder = strings.TrimSpace(string(label))
	}
	target := filepath.Join(todo.paths.Target, folder)
	if slices.Contains(todo.shown, target) {
		return nil
	}

	mountErr := todo.mount(
		ctx, "ro,nosuid,nodev,noexec,degraded,subvol=/", mapped+name, target,
	)
	if mountErr == nil {
		todo.shown = append(todo.shown, target)
	}

	return mountErr
}
