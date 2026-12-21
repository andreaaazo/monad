// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package installation prepares the files of a host and installs it, without a
// network: everything it needs is in the ISO.
//
//nolint:maintidx,wrapcheck // Each step stays explicit; work names the step that failed.
package installation

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"regexp"

	"github.com/andreaaazo/monad/monados/installer/program/internal/interview"
	"github.com/andreaaazo/monad/monados/installer/program/internal/machine"
)

const nameKey = "name"

var (
	// ErrHostName refuses the name of a host.
	ErrHostName = errors.New(
		"the name of a host has small letters, digits and dashes, and starts with a letter",
	)

	errStopped = errors.New("stopped, and no disk was touched")
)

// Installation installs the hosts of one ISO.
type Installation struct {
	image    *Image
	person   Person
	programs Programs
	log      *slog.Logger
	paths    Paths
}

// Paths says where the installer works.
type Paths struct {
	System  fs.FS
	Log     string
	Target  string
	Working string
}

// Person answers the questions.
type Person interface {
	interview.Questioner

	Secret(ctx context.Context, question string) (string, error)
}

// Programs runs the programs of the ISO.
type Programs interface {
	Read(ctx context.Context, input, name string, arguments ...string) ([]byte, error)
	Run(ctx context.Context, name string, arguments ...string) error
	Talk(ctx context.Context, name string, arguments ...string) error
}

type job struct {
	*Installation

	facts      *machine.Facts
	plan       *plan
	repository *os.Root
	format     string
	host       string
	system     string
	password   []byte
}

type step struct {
	run  func(ctx context.Context) error
	name string
}

// New returns an Installation.
func New(
	image *Image,
	paths Paths,
	person Person,
	programs Programs,
	log *slog.Logger,
) *Installation {
	return &Installation{
		image: image, log: log, paths: paths, person: person, programs: programs,
	}
}

// Install prepares a host, erases its disks and installs it.
func (installation *Installation) Install(ctx context.Context, host string) error {
	return installation.work(ctx, host, func(todo *job) []step {
		return append(
			append([]step{{name: "forget the old key of the host", run: todo.forgetKey}},
				todo.preparation()...),
			step{name: "build the system", run: todo.build},
			step{name: "check the room on the disk", run: todo.checkRoom},
			step{name: "check the USB stick", run: todo.checkStick},
			step{name: "load the keyboard layout", run: todo.loadKeys},
			step{name: "ask before erasing", run: todo.confirm},
			step{name: "ask for the password", run: todo.askPassword},
			step{name: "format the disks", run: todo.eraseDisks},
			step{name: "check the persistence root is mounted", run: todo.checkMounted},
			step{name: "write the password", run: todo.writePassword},
			step{name: "write the machine key", run: todo.writeKey},
			step{name: "make the keys of the boot", run: todo.makeBootKeys},
			step{name: "install the system", run: todo.installSystem},
			step{name: "copy the repository", run: todo.copyRepository},
			step{name: "keep the log", run: todo.keepLog},
			step{name: "say what comes next", run: todo.sayNext},
		)
	})
}

// Prepare writes the files of a host, and checks that they make a system.
func (installation *Installation) Prepare(ctx context.Context, host string) error {
	return installation.work(ctx, host, func(todo *job) []step {
		return append(todo.preparation(), step{
			name: "say where the files are",
			run: func(context.Context) error {
				return todo.person.Say(
					host + " is ready in " + todo.paths.Working +
						".\nTo install it: installer install " + host,
				)
			},
		})
	})
}

func (installation *Installation) work(
	ctx context.Context,
	host string,
	steps func(todo *job) []step,
) (err error) {
	if !regexp.MustCompile(`^[a-z]([a-z0-9-]{0,61}[a-z0-9])?$`).MatchString(host) {
		return fmt.Errorf("%w: %q", ErrHostName, host)
	}

	repository, openErr := installation.openRepository()
	if openErr != nil {
		return fmt.Errorf("open the repository: %w", openErr)
	}
	defer func() {
		err = errors.Join(err, repository.Close())
	}()

	todo := &job{Installation: installation, host: host, repository: repository}
	for _, next := range steps(todo) {
		installation.log.InfoContext(ctx, "step", slog.String(nameKey, next.name))
		if stepErr := next.run(ctx); stepErr != nil {
			return fmt.Errorf("%s: %w", next.name, stepErr)
		}
	}

	return nil
}

func (todo *job) preparation() []step {
	return []step{
		{name: "read the machine", run: todo.readMachine},
		{name: "write the hardware report", run: todo.writeReport},
		{name: "complete the host file", run: todo.completeHost},
		{name: "check the host", run: todo.evaluate},
	}
}
