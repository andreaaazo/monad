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
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"unicode"

	"github.com/andreaaazo/monad/monados/installer/program/internal/command"
	"github.com/andreaaazo/monad/monados/installer/program/internal/remote"
	"github.com/andreaaazo/monad/monados/installer/program/internal/terminal"
)

const (
	exitFailure = 1
	exitSuccess = 0
	exitUsage   = 64

	mostRead      = 1 << 20
	privateFolder = "monados-cloud"

	lookAction  = "look"
	lookWords   = 2
	reachAction = "reach"
	reachWords  = 3

	usage = `Usage: cloud look [USER@]ADDRESS
       cloud reach PERSON [USER@]ADDRESS

Works on a cloud server from the PC of its owner. Run it in the folder monados/ of the repository.

  look   say what runs on the server now, and whether it can become a server of monadOS; nothing
         is written on it
  reach  do the same, then start a small monadOS in its memory, in place of its Linux, to rescue
         it; nothing is written on its disks, and a restart from the page of the provider brings
         its Linux back

  PERSON   whose SSH keys enter that small monadOS, as root: a folder of people/
  USER     who enters the Linux that runs there: root if left out, or a user whose sudo asks no
           password
  ADDRESS  the IP address of the server

It asks for the SSH identity that the console of the provider shows, and enters no other machine.
Before it stops a Linux, it asks for the name of its machine.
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

func main() {
	os.Exit(runMain())
}

func runMain() int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	return run(ctx, os.Args[1:], os.Getenv("XDG_RUNTIME_DIR"), &screen{
		stdin: os.Stdin, stdout: os.Stdout, stderr: os.Stderr,
	})
}

func run(ctx context.Context, arguments []string, session string, person *screen) int {
	if len(arguments) == 1 && arguments[0] == "--help" {
		return report(person.stdout, usage, exitSuccess)
	}
	isLook := len(arguments) == lookWords && arguments[0] == lookAction
	isReach := len(arguments) == reachWords && arguments[0] == reachAction
	if !isLook && !isReach {
		return report(person.stderr, usage, exitUsage)
	}

	if runErr := work(ctx, arguments, session, person); runErr != nil {
		return report(
			person.stderr, "\ncloud: "+strings.Map(plain, runErr.Error())+"\n", exitFailure,
		)
	}

	return exitSuccess
}

//nolint:wrapcheck // Each error of the package says all.
func work(ctx context.Context, arguments []string, session string, person *screen) error {
	if session == "" {
		return errNoSession
	}
	programs := command.New(person.stdin, person.stdout, person.stderr, io.Discard).AtMost(mostRead)
	owner := terminal.New(person.stdin, person.stdout, nil)
	cloud := remote.New(owner, programs, filepath.Join(session, privateFolder))
	if arguments[0] == reachAction {
		return cloud.Reach(ctx, arguments[1], arguments[2])
	}

	return cloud.Look(ctx, arguments[1])
}

// plain drops what would write on the terminal otherwise than as text: a failure holds words of
// the machine.
func plain(letter rune) rune {
	if letter == '\n' || unicode.IsPrint(letter) {
		return letter
	}

	return unicode.ReplacementChar
}

func report(output io.Writer, message string, code int) int {
	if _, writeErr := io.WriteString(output, message); writeErr != nil {
		return exitFailure
	}

	return code
}
