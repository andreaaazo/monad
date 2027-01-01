// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Each step stays explicit; follow names the step that failed.
package installation

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/andreaaazo/monad/monados/installer/program/internal/machine"
)

const (
	keySize    = 4096
	noneNamed  = 2
	partitions = "/dev/disk/by-partuuid/"

	stickTable = "label: gpt\nsize=1MiB, uuid=%s, name=monad-key\n"
)

const stickQuestion = `
The USB stick that will open the disks of the server at each start. It stays in the server,
and is erased whole. Not in this list: the stick of this ISO.
`

const namelessFormat = `Left out, as no name in ` + machine.Links + ` is theirs alone:
%sTwo equal sticks share one. Unplug the other or, if it is the stick of this ISO, use one of
another brand or model.
`

const againOption = "none of these: I have plugged in another one now"

const stickFormat = `The key was being written on the USB stick: what the stick held may be lost.
The disks of the server are whole. Once the cause is gone, run again: installer install %s`

var errKeyDiffers = errors.New(
	"the USB stick does not give back the key written on it: use another stick",
)

var errOtherKey = errors.New(
	"an older key of this server is plugged in, and it could start with that one: unplug it",
)

func (todo *job) chooseStick(ctx context.Context) error {
	for {
		if readErr := todo.readMachine(ctx); readErr != nil {
			return readErr
		}

		sticks, options := todo.listSticks()

		position, askErr := todo.person.Choose(
			ctx, stickQuestion+todo.tellNameless(), append(options, againOption),
		)
		if askErr != nil {
			return askErr
		}
		if position < len(sticks) {
			todo.stick = &sticks[position]

			return nil
		}
	}
}

func (todo *job) listSticks() (sticks []machine.Disk, options []string) {
	for _, disk := range todo.facts.Disks {
		isChosen := slices.ContainsFunc(todo.plan.Disks, func(link string) bool {
			return slices.Contains(disk.Links, link)
		})
		if disk.USB && !isChosen {
			sticks = append(sticks, disk)
			options = append(options, nameStick(&disk)+disk.Contents())
		}
	}

	return sticks, options
}

func (todo *job) tellNameless() string {
	var nameless []string
	for _, disk := range todo.facts.Unnamed {
		if disk.USB {
			nameless = append(nameless, "  "+nameStick(&disk)+", "+disk.Link()+"\n")
		}
	}
	if len(nameless) == 0 {
		return ""
	}

	return fmt.Sprintf(namelessFormat, strings.Join(nameless, ""))
}

func (todo *job) writeStick(ctx context.Context) error {
	todo.state = stateError(fmt.Sprintf(stickFormat, todo.host))

	stick, partition := todo.stick.Link(), todo.plan.Server.Layout.Stick
	_, tableErr := todo.programs.Read(
		ctx, fmt.Sprintf(stickTable, partition), "sfdisk", "--wipe=always",
		"--wipe-partitions=always", stick,
	)
	if tableErr != nil {
		return tableErr
	}
	if settleErr := todo.programs.Run(ctx, "udevadm", "settle"); settleErr != nil {
		return settleErr
	}

	keys, countErr := todo.countKeys(ctx)
	if countErr != nil {
		return countErr
	}
	if keys > 1 {
		return errOtherKey
	}

	return todo.writeStickKey(ctx, stick+"-part1", draw(keySize))
}

// countKeys counts the partitions with the name that a start looks for: udev links one of them.
func (todo *job) countKeys(ctx context.Context) (int, error) {
	named, nameErr := todo.programs.Read(
		ctx, "", "blkid", "--cache-file", "/dev/null", "--output=device",
		"--match-token", "PARTUUID="+todo.plan.Server.Layout.Stick,
	)
	var left interface{ ExitCode() int }
	if errors.As(nameErr, &left) && left.ExitCode() == noneNamed {
		return 0, nil
	}

	return len(strings.Fields(string(named))), nameErr
}

func (todo *job) readStick(ctx context.Context) ([]byte, error) {
	return todo.copyBlock(
		ctx, "", "if="+partitions+todo.plan.Server.Layout.Stick, pastTheCache,
	)
}

func (todo *job) copyBlock(ctx context.Context, input string, ends ...string) ([]byte, error) {
	return todo.programs.Read(
		ctx, input, "dd", append([]string{"bs=4096", "count=1", "status=none"}, ends...)...,
	)
}

func (todo *job) writeStickKey(ctx context.Context, partition string, key []byte) error {
	_, writeErr := todo.copyBlock(
		ctx, string(key), "of="+partition, "iflag=fullblock", "conv=nocreat,fsync",
	)
	if writeErr != nil {
		return writeErr
	}
	kept, readErr := todo.readStick(ctx)
	if readErr != nil {
		return readErr
	}
	if !bytes.Equal(kept, key) {
		return errKeyDiffers
	}

	return nil
}

func nameStick(stick *machine.Disk) string {
	return stick.Model + ", " + machine.Amount(stick.Size) + ", on USB"
}
