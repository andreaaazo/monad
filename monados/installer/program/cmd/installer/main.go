// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package main provides the installer of monados.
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
	"slices"
	"strings"
	"syscall"

	"github.com/andreaaazo/monad/monados/installer/program/internal/command"
	"github.com/andreaaazo/monad/monados/installer/program/internal/installation"
	"github.com/andreaaazo/monad/monados/installer/program/internal/terminal"
)

const (
	exitFailure = 1
	exitSuccess = 0
	exitUsage   = 64

	enrollAction  = "enroll"
	installAction = "install"
	openAction    = "open"
	prepareAction = "prepare"
	repairAction  = "repair"

	imageFile   = "/etc/installer.json"
	logFile     = "/var/log/installer.log"
	logHint     = "The log is in " + logFile + ", and is lost when the machine turns off."
	logMode     = 0o600
	programFile = "/proc/self/exe"

	argumentsKey = "arguments"
	errorKey     = "error"
	revisionKey  = "revision"

	usage = `Usage: installer prepare HOST
       installer install HOST
       installer enroll HOST
       installer repair HOST
       installer open

Installs a machine from this ISO, without a network.

  prepare  write the files of HOST in /root/monad and check them; no disk is touched
  install  do the same, then erase the disks of HOST and install it
  enroll   open the disk of HOST, installed already, and add the keys of its boot to the
           firmware, for Secure Boot; no disk is erased
  repair   write a new version on the disks of the server HOST, with its recovery
           passphrase: for a lost SSH key, a forgotten password or a start that fails;
           no disk is erased
  open     read the files of a server with its recovery passphrase, to copy them out;
           nothing is written on its disks

HOST is the name of the machine. When it is new, the installer asks what it needs.
When it exists already, the installer asks only what is missing or does not match.
`

	unheldText = `This program needs the whole of itself in memory. Turn the machine off and on, and
start from this USB stick again: if it says the same, start from another one, or
write this one again. In this run no disk was touched.`
)

func main() {
	os.Exit(runMain())
}

type stoppedError struct {
	cause  error
	action string
	host   string
}

func (stopped *stoppedError) Error() string {
	told := fmt.Sprintf(
		"%s: %v", strings.TrimSpace(stopped.action+" "+stopped.host), stopped.cause,
	)
	if errors.Is(stopped.cause, installation.ErrLogKept) {
		return told
	}

	return told + "\n" + logHint
}

func (stopped *stoppedError) Unwrap() error { return stopped.cause }

func outliveWhoReadsIt() { signal.Notify(make(chan os.Signal, 1), syscall.SIGPIPE) }

func runMain() int {
	outliveWhoReadsIt()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	return run(ctx, os.Args[1:], os.Stdin, os.Stdout, os.Stderr)
}

func run(
	ctx context.Context,
	arguments []string,
	stdin io.Reader,
	stdout, stderr io.Writer,
) int {
	if slices.Equal(arguments, []string{"--help"}) {
		return report(stdout, usage, exitSuccess)
	}
	if choose(arguments) == nil {
		return report(stderr, usage, exitUsage)
	}

	if arguments[0] == installAction {
		typed := "installer " + strings.Join(arguments, " ")
		if screenErr := terminal.CheckScreen(typed, stdout, stderr); screenErr != nil {
			seen := stderr
			if terminal.CheckScreen(typed, stdout) == nil {
				seen = stdout
			}

			return report(seen, "\ninstaller: "+screenErr.Error()+"\n", exitUsage)
		}
	}

	runErr := execute(ctx, arguments, stdin, stdout, stderr)
	if runErr == nil {
		return exitSuccess
	}

	return report(stderr, "\ninstaller: "+runErr.Error()+"\n", exitCode(runErr))
}

func execute(
	ctx context.Context,
	arguments []string,
	stdin io.Reader,
	stdout, stderr io.Writer,
) (err error) {
	content, readErr := os.ReadFile(imageFile)
	if readErr != nil {
		return fmt.Errorf("this program runs from the ISO of monados: %w", readErr)
	}

	image, decodeErr := installation.Decode(content)
	if decodeErr != nil {
		return fmt.Errorf("start the installer: %w", decodeErr)
	}

	journal, openErr := os.OpenFile(logFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, logMode)
	if openErr != nil {
		return fmt.Errorf("open the log: %w", openErr)
	}
	defer func() {
		err = errors.Join(err, journal.Close())
	}()

	if holdErr := hold(programFile); holdErr != nil {
		return fmt.Errorf("keep this program in memory: %w", holdErr)
	}

	programs := command.New(stdin, stdout, stderr, journal)
	person := terminal.New(stdin, stdout, programs.Echo)
	log := slog.New(slog.NewTextHandler(journal, nil))

	installer := installation.New(image, installation.Paths{
		Log:     logFile,
		System:  os.DirFS("/"),
		Target:  "/mnt",
		Working: "/root/monad",
	}, person, programs, log)

	act, host := choose(arguments), strings.Join(arguments[1:], "")

	log.InfoContext(
		ctx,
		"installer",
		slog.Any(argumentsKey, arguments),
		slog.String(revisionKey, image.Revision),
	)
	if actionErr := act(installer, ctx, host); actionErr != nil {
		log.ErrorContext(ctx, "stopped", slog.Any(errorKey, actionErr))

		return &stoppedError{action: arguments[0], cause: actionErr, host: host}
	}

	return nil
}

func hold(name string) error {
	if lockErr := lock(name); lockErr != nil {
		return fmt.Errorf("%w\n%s", lockErr, unheldText)
	}

	return nil
}

func lock(name string) (err error) {
	file, openErr := os.Open(name) //nolint:gosec // The name is a constant.
	if openErr != nil {
		return fmt.Errorf("open the program: %w", openErr)
	}
	defer func() {
		err = errors.Join(err, file.Close())
	}()

	size, readErr := io.Copy(io.Discard, file)
	if readErr != nil {
		return fmt.Errorf("read the program: %w", readErr)
	}
	pages, mapErr := syscall.Mmap(
		int(file.Fd()), 0, int(size), syscall.PROT_READ, syscall.MAP_SHARED,
	)
	if mapErr != nil {
		return fmt.Errorf("map the program: %w", mapErr)
	}
	if lockErr := syscall.Mlock(pages); lockErr != nil {
		return fmt.Errorf("lock the program: %w", lockErr)
	}

	return nil
}

func choose(arguments []string) func(*installation.Installation, context.Context, string) error {
	if slices.Equal(arguments, []string{openAction}) {
		return func(installer *installation.Installation, ctx context.Context, _ string) error {
			return installer.Open(ctx)
		}
	}
	if len(arguments) != 2 {
		return nil
	}
	switch arguments[0] {
	case enrollAction:
		return (*installation.Installation).Enroll
	case installAction:
		return (*installation.Installation).Install
	case prepareAction:
		return (*installation.Installation).Prepare
	case repairAction:
		return (*installation.Installation).Repair
	default:
		return nil
	}
}

func exitCode(failure error) int {
	if errors.Is(failure, installation.ErrHostName) {
		return exitUsage
	}

	return exitFailure
}

func report(output io.Writer, message string, code int) int {
	if _, writeErr := io.WriteString(output, message); writeErr != nil {
		return exitFailure
	}

	return code
}
