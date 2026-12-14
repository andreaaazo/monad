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
	"syscall"

	"github.com/andreaaazo/monad/monados/installer/program/internal/command"
	"github.com/andreaaazo/monad/monados/installer/program/internal/installation"
	"github.com/andreaaazo/monad/monados/installer/program/internal/terminal"
)

const (
	exitFailure = 1
	exitSuccess = 0
	exitUsage   = 64

	installAction = "install"
	prepareAction = "prepare"

	imageFile = "/etc/installer.json"
	logFile   = "/var/log/installer.log"
	logHint   = "The log is in " + logFile + ", and is lost when the machine turns off."
	logMode   = 0o600

	argumentsKey = "arguments"
	errorKey     = "error"
	revisionKey  = "revision"

	usage = `Usage: installer prepare HOST
       installer install HOST

Installs a machine from this ISO, without a network.

  prepare  write the files of HOST in /root/monad and check them; no disk is touched
  install  do the same, then erase the disks of HOST and install it

HOST is the name of the machine. When it is new, the installer asks what it needs.
When it exists already, the installer asks only what is missing or does not match.
`
)

func main() {
	os.Exit(runMain())
}

func runMain() int {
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
	if len(arguments) != 2 ||
		!slices.Contains([]string{installAction, prepareAction}, arguments[0]) {
		return report(stderr, usage, exitUsage)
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

	programs := command.New(stdin, stdout, stderr, journal)
	person := terminal.New(stdin, stdout, func(echoCtx context.Context, visible bool) error {
		mode := "-echo"
		if visible {
			mode = "echo"
		}

		return programs.Talk(echoCtx, "stty", mode)
	})
	log := slog.New(slog.NewTextHandler(journal, nil))

	installer := installation.New(image, installation.Paths{
		Log:     logFile,
		System:  os.DirFS("/"),
		Target:  "/mnt",
		Working: "/root/monad",
	}, person, programs, log)

	action, host := installer.Install, arguments[1]
	if arguments[0] == prepareAction {
		action = installer.Prepare
	}

	log.InfoContext(
		ctx,
		"installer",
		slog.Any(argumentsKey, arguments),
		slog.String(revisionKey, image.Revision),
	)
	if actionErr := action(ctx, host); actionErr != nil {
		log.ErrorContext(ctx, "stopped", slog.Any(errorKey, actionErr))

		return fmt.Errorf("%s %s: %w\n%s", arguments[0], host, actionErr, logHint)
	}

	return nil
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
