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
	"strings"

	"github.com/andreaaazo/monad/monados/installer/program/internal/machine"
)

const cloudRole = "cloud"

const readyFormat = `%[1]s is ready in %[2]s, and its system is built on this PC.
No disk of the server was touched.
%[3]s`

const cloudAgainFormat = `No disk of the server was touched. Once the cause is gone, run again:
  cloud prepare %s %s`

const trackedFormat = `Git sees the files of the host now. Until you add them, git commit leaves
them out and git stash refuses:
  git -C .. add %s`

var (
	errNoCloud = errors.New("this version of monadOS installs no cloud server yet")
	errNoRole  = errors.New("this command prepares a server with the role cloud alone")
)

// PrepareCloud writes the files of a cloud server in the repository of the PC, from what the
// programs read there and what the person answers, and builds its system.
func (installation *Installation) PrepareCloud(
	ctx context.Context, host, address string,
) (err error) {
	if nameErr := checkName(host); nameErr != nil {
		return nameErr
	}
	repository, openErr := os.OpenRoot(installation.paths.Working)
	if openErr != nil {
		return fmt.Errorf(rootFormat, openErr)
	}
	defer func() { err = errors.Join(err, repository.Close()) }()

	todo := &job{
		Installation: installation, action: prepareAction, host: host, repository: repository,
		role: cloudRole, state: stateError(fmt.Sprintf(cloudAgainFormat, host, address)),
	}
	for _, next := range []step{
		{name: checkHostStep, run: todo.checkCloud},
		{name: lookStep, run: todo.readPlaces},
		{name: writeReportStep, run: todo.writeReport},
		{name: completeHostStep, run: todo.completeHost},
		{name: "show the files of the host to Git", run: todo.track},
		{name: evaluateStep, run: todo.evaluate},
		{name: buildStep, run: todo.build},
	} {
		if stepErr := next.run(ctx); stepErr != nil {
			return errors.Join(fmt.Errorf(stepFormat, next.name, stepErr), todo.state, todo.kept)
		}
	}

	return todo.person.Say(fmt.Sprintf(readyFormat, host, path.Join(hostsFolder, host), todo.kept))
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
	if role := settingsOf(written).role; role != todo.role {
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
