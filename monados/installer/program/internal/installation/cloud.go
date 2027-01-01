// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Each step stays explicit, and is named when it fails.
package installation

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"

	"github.com/andreaaazo/monad/monados/installer/program/internal/machine"
	"github.com/andreaaazo/monad/monados/installer/program/internal/schema"
)

const cloudRole = "cloud"

const readyFormat = `%[1]s is ready in %[2]s, and its system is built on this PC.
No disk of the server was touched.`

const cloudAgainFormat = `This run touched no disk of the server: what an earlier one left there is
as it was. Once the cause is gone, run again:
  cloud %s %s %s`

const takenFormat = `%w, and is not the server at %s. Choose another name.
Only if that machine is gone, or is this one and its address changed, run first:
  rm --force %s %s`

var (
	errCode = errors.New("this is the code of monadOS, which is public: run this in the folder of" +
		" your own machines")
	errNoFlake = errors.New("run this in the folder that holds hosts/, people/ and flake.nix")
	errNoRole  = errors.New("this command prepares a server with the role cloud alone")
	errTaken   = errors.New("another machine has this name")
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

// CheckFolder refuses a folder that is not the one of an owner: with no flake.nix, or with the code
// of monadOS, where the files of a real machine would be public.
func CheckFolder(folder string) error {
	if _, flakeErr := os.Stat(filepath.Join(folder, flakeFile)); flakeErr != nil {
		return errors.Join(errNoFlake, flakeErr)
	}
	_, codeErr := os.Stat(filepath.Join(folder, redactFile))
	if codeErr == nil {
		return errCode
	}
	if !errors.Is(codeErr, fs.ErrNotExist) {
		return codeErr
	}

	return nil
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

// PrepareCloud writes the files of a cloud server in the folder of its owner, from what the
// programs read there and what the person answers, and builds its system.
func (installation *Installation) PrepareCloud(ctx context.Context, host, address string) error {
	return installation.forCloud(prepareAction, host, address, func(todo *job) error {
		if walkErr := todo.walk(ctx, todo.cloudFiles()); walkErr != nil {
			return walkErr
		}

		return todo.person.Say(
			fmt.Sprintf(readyFormat, host, path.Join(hostsFolder, host)),
		)
	})
}

func (installation *Installation) forCloud(
	action, host, address string, run func(todo *job) error,
) (err error) {
	if nameErr := checkName(host); nameErr != nil {
		return nameErr
	}
	if folderErr := CheckFolder(installation.paths.Working); folderErr != nil {
		return folderErr
	}
	repository, openErr := os.OpenRoot(installation.paths.Working)
	if openErr != nil {
		return fmt.Errorf(rootFormat, openErr)
	}
	defer func() { err = errors.Join(err, repository.Close()) }()

	there := *installation
	there.paths.Target = Target
	todo := &job{
		Installation: &there, action: action, address: address, host: host,
		repository: repository, role: cloudRole,
		state: stateError(fmt.Sprintf(cloudAgainFormat, action, host, address)),
	}
	if runErr := run(todo); runErr != nil {
		return errors.Join(runErr, todo.state)
	}

	return nil
}

func (todo *job) cloudFiles() []step {
	return []step{
		{name: checkHostStep, run: todo.checkNew},
		{name: lookStep, run: todo.readPlaces},
		{name: writeReportStep, run: todo.writeReport},
		{name: completeHostStep, run: todo.completeHost},
		{name: evaluateStep, run: todo.evaluate},
		todo.still(step{name: buildStep, run: todo.build}),
	}
}

// checkCloud stops on a host of another role, before it reads anything of the server.
func (todo *job) checkCloud(ctx context.Context) error {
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

// checkNew stops on a name that the folder gives to a machine at another address too, whose files
// this one would take the place of. Only an installed server has a key there.
func (todo *job) checkNew(ctx context.Context) error {
	if checkErr := todo.checkCloud(ctx); checkErr != nil {
		return checkErr
	}
	address, parseErr := todo.at()
	if parseErr != nil {
		return parseErr
	}

	device := path.Join(devicesFolder, todo.host+".json")
	key := path.Join(hostsFolder, todo.host, keyFile)
	content, readErr := todo.repository.ReadFile(device)
	if errors.Is(readErr, fs.ErrNotExist) {
		if _, keyErr := todo.repository.Stat(key); errors.Is(keyErr, fs.ErrNotExist) {
			return nil
		}
	} else if readErr != nil {
		return readErr
	}
	var held carrier
	if json.Unmarshal(content, &held) == nil && held.Address == address.String() {
		return nil
	}

	return fmt.Errorf(takenFormat, errTaken, address, device, key)
}

func (todo *job) readPlaces(ctx context.Context) error {
	facts, readErr := machine.ReadPlaces(ctx, todo.programs)
	todo.facts = facts

	return readErr
}
