// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package main provides the command that works on a cloud server from the PC of its owner.
//
//nolint:maintidx // The command line stays linear and explicit.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
	"syscall"

	"github.com/andreaaazo/monad/monados/installer/program/internal/command"
	"github.com/andreaaazo/monad/monados/installer/program/internal/installation"
	"github.com/andreaaazo/monad/monados/installer/program/internal/remote"
	"github.com/andreaaazo/monad/monados/installer/program/internal/terminal"
)

const (
	exitFailure = 1
	exitSuccess = 0
	exitUsage   = 64

	mostRead      = 1 << 20
	privateFolder = "monados-cloud"
	workingFolder = "."

	installAction = "install"
	lookAction    = "look"
	lookWords     = 2
	mendAction    = installation.MendAction
	prepareAction = "prepare"
	reachAction   = "reach"
	reachWords    = 3

	usage = `Usage: cloud look [USER@]ADDRESS
       cloud reach PERSON [USER@]ADDRESS
       cloud prepare HOST ADDRESS
       cloud install HOST ADDRESS
       cloud mend HOST ADDRESS

Works on a cloud server from the PC of its owner. Run it in the folder of your machines, the one
with hosts/, people/ and flake.nix; look runs anywhere.

  look     say what runs on the server now, and whether it can become a server of monadOS; nothing
           is written on it
  reach    do the same, then start a small monadOS in its memory, in place of its Linux, to rescue
           it; nothing is written on its disks, and a restart from the page of the provider brings
           its Linux back
  prepare  from that small monadOS read the hardware of the server, write the files of HOST in
           hosts/, asking what is missing, and build its system on this PC; nothing is written on
           the server
  install  do the same, then ask for the name of HOST, erase the disk of the server and install
           HOST on it; when it is cut short, it says what the disk holds and what to run
  mend     from that small monadOS open the disk of HOST by its passphrase, give it a new password
           and a new version, built on this PC, and let no lost key in again; nothing is erased

  HOST     the name of the server: a folder of hosts/, made by prepare and install when it is new
  PERSON   whose SSH keys enter that small monadOS, as root: a folder of people/
  USER     who enters the Linux that runs there: root if left out, or a user whose sudo asks no
           password
  ADDRESS  the IP address of the server

It asks for the SSH identity that the console of the provider shows, and enters no other machine.
Before it stops a Linux, it asks for the name of its machine. On one server only one look or reach
works at a time, and what stands still there for 2 minutes is left.
`
)

var errNoSession = errors.New(
	"XDG_RUNTIME_DIR is not set: run this in your own session, and not by sudo",
)

// screen is the terminal of the person.
type screen struct {
	stdin          io.Reader
	stdout, stderr io.Writer
}

// session says where the file with the questions of a host file is, the command that the server
// runs, and the private folder of who runs this.
type session struct {
	questions, server, private string
}

func main() {
	os.Exit(runMain())
}

func runMain() int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	return run(ctx, os.Args[1:], session{
		questions: os.Getenv("MONADOS_QUESTIONS"), server: os.Getenv("MONADOS_SERVER"),
		private: os.Getenv("XDG_RUNTIME_DIR"),
	}, &screen{stdin: os.Stdin, stdout: os.Stdout, stderr: os.Stderr})
}

func run(ctx context.Context, arguments []string, here session, person *screen) int {
	if len(arguments) == 1 && arguments[0] == "--help" {
		return report(person.stdout, usage, exitSuccess)
	}
	isLook := len(arguments) == lookWords && arguments[0] == lookAction
	isLonger := len(arguments) == reachWords &&
		slices.Contains(
			[]string{installAction, mendAction, prepareAction, reachAction}, arguments[0],
		)
	if !isLook && !isLonger {
		return report(person.stderr, usage, exitUsage)
	}

	if screenErr := checkScreen(arguments, person.stdout); screenErr != nil {
		return report(
			person.stderr, "\ncloud: "+strings.Map(remote.Plain, screenErr.Error())+"\n", exitUsage,
		)
	}

	if runErr := work(ctx, arguments, here, person); runErr != nil {
		return report(
			person.stderr, "\ncloud: "+strings.Map(remote.Plain, runErr.Error())+"\n", exitFailure,
		)
	}

	return exitSuccess
}

// checkScreen knows which commands show a secret: install the passphrase of the disk, and mend the
// one that the person types, which the terminal of the server gives back.
//
//nolint:wrapcheck // The error says all.
func checkScreen(arguments []string, output io.Writer) error {
	if arguments[0] != installAction && arguments[0] != mendAction {
		return nil
	}

	return terminal.CheckScreen("cloud "+strings.Join(arguments, " "), output)
}

//nolint:wrapcheck // Each error of the package says all.
func work(ctx context.Context, arguments []string, here session, person *screen) error {
	if here.private == "" {
		return errNoSession
	}
	programs := command.New(person.stdin, person.stdout, person.stderr, io.Discard).AtMost(mostRead)
	owner := terminal.New(person.stdin, person.stdout, nil)
	private := filepath.Join(here.private, privateFolder)
	cloud := remote.New(owner, programs, private)
	switch arguments[0] {
	case installAction, mendAction, prepareAction:
		inside, addressErr := remote.NewInside(programs, private, here.server, arguments[2])
		if addressErr != nil {
			return addressErr
		}

		return enter(ctx, arguments, here.questions, owner, inside)
	case reachAction:
		if folderErr := installation.CheckFolder(workingFolder); folderErr != nil {
			return folderErr
		}

		return cloud.Reach(ctx, arguments[1], arguments[2])
	default:
		return cloud.Look(ctx, arguments[1])
	}
}

//nolint:wrapcheck // Each error of the package says all.
func enter(
	ctx context.Context, arguments []string, questions string,
	owner *terminal.Terminal, inside *remote.Inside,
) error {
	//nolint:gosec // The package of the command gives the path.
	content, readErr := os.ReadFile(questions)
	if readErr != nil {
		return fmt.Errorf("read what a host file may say: %w", readErr)
	}
	image, decodeErr := installation.Decode(content)
	if decodeErr != nil {
		return decodeErr
	}

	cloud := installation.New(
		image, installation.Paths{Working: workingFolder},
		owner, inside, slog.New(slog.DiscardHandler),
	)
	switch arguments[0] {
	case installAction:
		return cloud.InstallCloud(ctx, arguments[1], arguments[2], inside)
	case mendAction:
		return cloud.MendCloud(ctx, arguments[1], arguments[2], inside)
	default:
		return cloud.PrepareCloud(ctx, arguments[1], arguments[2])
	}
}

func report(output io.Writer, message string, code int) int {
	if _, writeErr := io.WriteString(output, message); writeErr != nil {
		return exitFailure
	}

	return code
}
