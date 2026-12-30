// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Command cloud-server installs monadOS on the cloud server where it runs, from the system in its
// memory, as the PC of its owner orders.
//
//nolint:maintidx // The command line stays linear and explicit.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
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

	logMode = 0o600

	readFormat = "read what the PC asks: %w"

	usage = "This runs on a cloud server, from its PC: cloud install HOST ADDRESS\n"
)

// screen is the terminal of the owner, on their PC.
type screen struct {
	stdin          io.Reader
	stdout, stderr io.Writer
}

func main() {
	os.Exit(runMain())
}

func runMain() int {
	ctx, stop := signal.NotifyContext(
		context.Background(), os.Interrupt, syscall.SIGHUP, syscall.SIGTERM,
	)
	defer stop()

	return run(ctx, os.Args[1:], installation.Handover, &screen{
		stdin: os.Stdin, stdout: os.Stdout, stderr: os.Stderr,
	})
}

func run(ctx context.Context, arguments []string, folder string, owner *screen) int {
	if len(arguments) != 1 ||
		arguments[0] != installation.BeginAction && arguments[0] != installation.FinishAction {
		return report(owner.stderr, usage, exitUsage)
	}

	return end(owner.stderr, execute(ctx, arguments[0], folder, owner))
}

//nolint:wrapcheck // Each error of the package says all.
func execute(ctx context.Context, action, folder string, owner *screen) (err error) {
	//nolint:gosec // The folder is a constant.
	content, readErr := os.ReadFile(filepath.Join(folder, installation.OrderFile))
	if readErr != nil {
		return fmt.Errorf(readFormat, readErr)
	}
	var order installation.Order
	if decodeErr := json.Unmarshal(content, &order); decodeErr != nil {
		return fmt.Errorf(readFormat, decodeErr)
	}

	logFile := filepath.Join(folder, "log")
	//nolint:gosec // The folder is a constant.
	journal, openErr := os.OpenFile(logFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, logMode)
	if openErr != nil {
		return fmt.Errorf("open the log: %w", openErr)
	}
	defer func() { err = errors.Join(err, journal.Close()) }()

	programs := command.New(owner.stdin, owner.stdout, owner.stderr, journal)
	installer := installation.New(
		&installation.Image{},
		installation.Paths{
			Log: logFile, System: os.DirFS("/"), Target: installation.Target, Working: folder,
		},
		terminal.New(owner.stdin, owner.stdout, programs.Echo),
		remote.PlainDisks{Programs: programs},
		slog.New(slog.NewTextHandler(journal, nil)),
	)
	if action == installation.FinishAction {
		return installer.Finish(ctx, &order)
	}

	return installer.Begin(ctx, &order)
}

// end tells the owner why the run stopped, and the PC, by its code, whether the erase had begun.
func end(output io.Writer, failure error) int {
	if failure == nil {
		return exitSuccess
	}
	code := exitFailure
	if errors.Is(failure, installation.ErrErased) {
		code = installation.ExitErased
	}

	return report(output, "\ncloud: "+strings.Map(remote.Plain, failure.Error())+"\n", code)
}

// report keeps the code of a run whose words reach nobody.
func report(output io.Writer, message string, code int) int {
	//nolint:errcheck,gosec,revive // When it fails, nobody is left to tell.
	io.WriteString(output, message)

	return code
}
