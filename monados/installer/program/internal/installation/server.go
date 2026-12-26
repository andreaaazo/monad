// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Each step stays explicit; follow names the step that failed.
package installation

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"

	"github.com/andreaaazo/monad/monados/installer/program/internal/layout"
	"github.com/andreaaazo/monad/monados/installer/program/internal/machine"
)

type server struct {
	Layout   *layout.Layout `json:"layout"`
	Identity string         `json:"identity"`
	Readable string         `json:"readable"`
	Recovery string         `json:"recovery"`
	Arrays   []string       `json:"arrays"`
}

const keyboardQuestion = `
The keyboard you type on, as us, uk, it, de, fr, es or de_CH-latin1: the password comes
next, and typed as on another keyboard it would be another password.
Answer: `

const formatText = `
Formatting the disks. Some parts are written to their last byte, which takes most of the
time: every 30 seconds a line says how far the part is.`

const nextServerFormat = `
Done. Take out the USB stick of this ISO, leave the one of the key in the server, and run:
reboot
The server then starts by itself each time, with nobody there. You enter from your own
computer, with your SSH key.
The log of this installation is kept at %s.
The files of this host are in %s.`

const wholeServerFormat = `%s is installed, and starts from its disks.
Take out the USB stick of this ISO, leave the one of the key in the server, and run: reboot`

var (
	errNoKeyboard  = errors.New("there is no keyboard with this name")
	errSmallSystem = errors.New("the system is larger than its part of the disks")
)

func (todo *job) onServer(run func(ctx context.Context) error) func(ctx context.Context) error {
	return func(ctx context.Context) error {
		if todo.plan.Server == nil {
			return nil
		}

		return run(ctx)
	}
}

func (todo *job) askKeyboard(ctx context.Context) error {
	_, askErr := todo.person.Text(ctx, keyboardQuestion, func(answer string) error {
		if !regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]*$`).MatchString(answer) {
			return errNoKeyboard
		}
		if _, loadErr := todo.programs.Read(ctx, "", keyLoader, answer); loadErr != nil {
			return errNoKeyboard
		}

		return nil
	})

	return askErr
}

func (todo *job) checkSystemRoom(size uint64) error {
	if room := todo.plan.Server.Layout.SystemSize * mebibyte; size >= room {
		return fmt.Errorf(
			"%w: %s, and %s has %s for it", errSmallSystem, machine.Amount(size),
			hostFile, machine.Amount(room),
		)
	}

	return nil
}

func (todo *job) copyHost(context.Context) error {
	host := filepath.Join(hostsFolder, todo.host)
	target := filepath.Join(todo.paths.Target, todo.plan.Repository)
	copyErr := os.CopyFS(
		filepath.Join(target, host), os.DirFS(filepath.Join(todo.paths.Working, host)),
	)
	if copyErr != nil {
		return copyErr
	}

	return todo.giveRepository(target)
}

func (todo *job) writeIdentity(ctx context.Context) error {
	key := filepath.Join(todo.paths.Target, todo.plan.Server.Identity)

	return todo.programs.Run(
		ctx, "ssh-keygen", "-q", "-t", "ed25519", "-N", "", "-C", "", "-f", key,
	)
}
