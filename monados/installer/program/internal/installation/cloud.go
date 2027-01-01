// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Each step stays explicit, and is named when it fails.
package installation

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"slices"
	"strings"

	"github.com/andreaaazo/monad/monados/installer/program/internal/machine"
	"github.com/andreaaazo/monad/monados/installer/program/internal/schema"
)

const cloudRole = "cloud"

const readyFormat = `%[1]s is ready in %[2]s, and its system is built on this PC.
No disk of the server was touched.
%[3]s`

const cloudAgainFormat = `This run touched no disk of the server: what an earlier one left there is
as it was. Once the cause is gone, run again:
  cloud %s %s %s`

const trackedFormat = `Git sees the files of the host now. Until you add them, git commit leaves
them out and git stash refuses:
  git add %s`

var (
	errNoCloud = errors.New("this version of monadOS installs no cloud server yet")
	errNoFlake = errors.New("run this in the folder that holds hosts/, people/ and flake.nix")
	errNoRole  = errors.New("this command prepares a server with the role cloud alone")
)

// Server is the cloud server that the small monadOS in its memory runs.
type Server interface {
	// Check refuses a server that is not enough for monadOS.
	Check(ctx context.Context) error
	// Give leaves the order in the memory of the server, with what the PC built for it.
	Give(ctx context.Context, order []byte, built ...string) error
	// Follow has the server do its part of the order, with the person at its terminal. It ends
	// with ErrBegun when it stops after it began to write, and with ErrLost when nobody knows.
	Follow(ctx context.Context, action string) error
	// Fill copies a system on the open disk of the server.
	Fill(ctx context.Context, system string) error
	// Leave restarts the server, from its disk.
	Leave(ctx context.Context) error
}

// InstallCloud does what PrepareCloud does, then erases the disk of the server and installs the
// host on it.
func (installation *Installation) InstallCloud(
	ctx context.Context, host, address string, server Server,
) error {
	return installation.forCloud(installAction, host, address, func(todo *job) error {
		return todo.walk(ctx, append(
			slices.Insert(
				todo.cloudFiles(), 1, step{name: checkServerStep, run: server.Check},
			),
			todo.still(step{name: sendStep, run: todo.giveTo(server)}),
			step{name: "erase the disk", run: todo.beginOn(server)},
			step{name: "take the public halves of the keys", run: todo.takeKeys},
			todo.still(step{name: fillStep, run: todo.fillOf(server)}),
			step{name: installStep, run: todo.finishOn(server)},
			step{name: sayNextStep, run: todo.sayInstalled},
			step{name: restartStep, run: server.Leave},
		))
	})
}

// PrepareCloud writes the files of a cloud server in the repository of the PC, from what the
// programs read there and what the person answers, and builds its system.
func (installation *Installation) PrepareCloud(ctx context.Context, host, address string) error {
	return installation.forCloud(prepareAction, host, address, func(todo *job) error {
		if walkErr := todo.walk(ctx, todo.cloudFiles()); walkErr != nil {
			return walkErr
		}

		return todo.person.Say(
			fmt.Sprintf(readyFormat, host, path.Join(hostsFolder, host), todo.kept),
		)
	})
}

func (installation *Installation) forCloud(
	action, host, address string, run func(todo *job) error,
) (err error) {
	if nameErr := checkName(host); nameErr != nil {
		return nameErr
	}
	repository, openErr := os.OpenRoot(installation.paths.Working)
	if openErr != nil {
		return fmt.Errorf(rootFormat, openErr)
	}
	defer func() { err = errors.Join(err, repository.Close()) }()
	if _, statErr := repository.Stat(flakeFile); statErr != nil {
		return errors.Join(errNoFlake, statErr)
	}

	there := *installation
	there.paths.Target = Target
	todo := &job{
		Installation: &there, action: action, address: address, host: host,
		repository: repository, role: cloudRole,
		state: stateError(fmt.Sprintf(cloudAgainFormat, action, host, address)),
	}
	if runErr := run(todo); runErr != nil {
		return errors.Join(runErr, todo.state, todo.kept)
	}

	return nil
}

func (todo *job) cloudFiles() []step {
	return []step{
		{name: checkHostStep, run: todo.checkCloud},
		{name: lookStep, run: todo.readPlaces},
		{name: writeReportStep, run: todo.writeReport},
		{name: completeHostStep, run: todo.completeHost},
		{name: "show the files of the host to Git", run: todo.track},
		{name: evaluateStep, run: todo.evaluate},
		todo.still(step{name: buildStep, run: todo.build}),
	}
}

// checkCloud stops until the role may be installed, before it reads anything of the server, and
// on a host of another role.
func (todo *job) checkCloud(ctx context.Context) error {
	if !todo.image.Schema.Installs(todo.role) {
		return errNoCloud
	}

	name := path.Join(hostsFolder, todo.host, hostFile)
	written, _, readErr := todo.readFile(ctx, name)
	if errors.Is(readErr, fs.ErrNotExist) {
		return nil
	}
	if readErr != nil {
		return readErr
	}
	if role := schema.Role(written); role != todo.role {
		return fmt.Errorf("%w: %s has the role %q", errNoRole, name, role)
	}

	return todo.checkHost(ctx)
}

func (todo *job) readPlaces(ctx context.Context) error {
	facts, readErr := machine.ReadPlaces(ctx, todo.programs)
	todo.facts = facts

	return readErr
}

// track names to Git the files that the host is read from, since Nix sees no other file of the
// repository, and no more: Nix copies what Git knows where every user of the PC reads it.
func (todo *job) track(ctx context.Context) error {
	host := path.Join(hostsFolder, todo.host)
	files := []string{
		path.Join(host, hostFile), path.Join(host, reportFile),
		path.Join(peopleFolder, todo.user, personFile),
	}
	_, addErr := todo.programs.Read(ctx, "", gitProgram, append(
		[]string{"-C", todo.paths.Working, addWord, "--intent-to-add", "--"}, files...,
	)...)
	if addErr == nil {
		todo.kept = stateError(fmt.Sprintf(trackedFormat, strings.Join(files, " ")))
	}

	return addErr
}
