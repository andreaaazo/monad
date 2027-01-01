// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package command runs the programs of the ISO, and keeps in a log what they
// print.
//
//nolint:maintidx,wrapcheck // Each way to run a program stays explicit; failure names the program.
package command

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os/exec"
	"strings"
	"syscall"
	"time"
)

const (
	failure  = "%s failed: %w"
	noRoom   = "No space left on device"
	patience = 10 * time.Second

	errorKey   = "error"
	programKey = "program"
	timeKey    = "duration"
	tailSize   = 4096
)

var errTooMuch = errors.New("it was stopped, because it printed more than it may")

// Runner runs programs on the terminal of the person.
type Runner struct {
	input   io.Reader
	output  io.Writer
	errors  io.Writer
	journal io.Writer
	log     *slog.Logger
	most    int
}

// bounded keeps what a program prints, and stops one that prints more than it may.
type bounded struct {
	refused error
	program *exec.Cmd
	kept    []byte
	most    int
}

func (printed *bounded) Write(content []byte) (int, error) {
	if printed.most > 0 && len(printed.kept)+len(content) > printed.most {
		printed.refused = errors.Join(
			fmt.Errorf("%w: %d bytes", errTooMuch, printed.most), printed.program.Process.Kill(),
		)

		return 0, printed.refused
	}
	printed.kept = append(printed.kept, content...)

	return len(content), nil
}

type tail struct {
	kept []byte
}

func (end *tail) Write(content []byte) (int, error) {
	end.kept = append(end.kept, content...)
	if extra := len(end.kept) - tailSize; extra > 0 {
		end.kept = end.kept[extra:]
	}

	return len(content), nil
}

// New returns a Runner on the given terminal, which writes its log in journal.
func New(input io.Reader, output, faults, journal io.Writer) *Runner {
	return &Runner{
		input: input, output: output, errors: faults,
		journal: journal, log: slog.New(slog.NewTextHandler(journal, nil)),
	}
}

// AtMost returns the same Runner, whose Read stops a program that prints more bytes than these.
func (runner *Runner) AtMost(most int) *Runner {
	limited := *runner
	limited.most = most

	return &limited
}

// Echo turns on and off what the terminal of the person shows while they type. With a context that
// nothing cancels, it runs again when Ctrl+C kills it: it cannot leave the reach of the terminal
// that it sets.
//
//nolint:revive // The terminal asks for the one and for the other.
func (runner *Runner) Echo(ctx context.Context, visible bool) error {
	mode := "-echo"
	if visible {
		mode = "echo"
	}

	echoErr := runner.Talk(ctx, "stty", mode)
	if ctx.Done() == nil && isInterrupted(echoErr) {
		return runner.Echo(ctx, visible)
	}

	return echoErr
}

// Read runs a program with the given input and returns what it prints. The
// person sees its messages only when it fails. With a context that nothing
// cancels, Ctrl+C does not stop it: it is out of its reach, and one that is
// killed before it gets there runs again.
func (runner *Runner) Read(
	ctx context.Context,
	input, name string,
	arguments ...string,
) ([]byte, error) {
	messages := &tail{}
	program := prepare(ctx, name, arguments)
	program.SysProcAttr = &syscall.SysProcAttr{Setpgid: ctx.Done() == nil}
	program.Stdin = strings.NewReader(input)
	program.Stderr = io.MultiWriter(runner.journal, messages)

	printed := &bounded{most: runner.most, program: program}
	program.Stdout = printed
	runErr := runner.record(ctx, program, func() error {
		endErr := program.Run()
		if printed.refused != nil {
			return printed.refused
		}

		return endErr
	})
	if ctx.Done() == nil && isInterrupted(runErr) {
		return runner.Read(ctx, input, name, arguments...)
	}
	if runErr != nil {
		return nil, fmt.Errorf(
			failure+"\n%s",
			name,
			runErr,
			strings.TrimSpace(string(messages.kept)),
		)
	}

	return printed.kept, nil
}

// Run runs a program that shows the person what it does.
func (runner *Runner) Run(ctx context.Context, name string, arguments ...string) error {
	program := prepare(ctx, name, arguments)
	program.Stdin = runner.input
	messages := &tail{}
	program.Stdout = io.MultiWriter(runner.output, runner.journal)
	program.Stderr = io.MultiWriter(runner.errors, messages, runner.journal)

	runErr := runner.record(ctx, program, program.Run)
	if runErr != nil && bytes.Contains(messages.kept, []byte(noRoom)) {
		runErr = fmt.Errorf("%w: %w", runErr, syscall.ENOSPC)
	}
	if runErr != nil {
		return fmt.Errorf(failure, name, runErr)
	}

	return nil
}

// Send runs a program that takes a large input. The person sees its messages only when it
// fails.
func (runner *Runner) Send(
	ctx context.Context, input io.Reader, name string, arguments ...string,
) error {
	messages := &tail{}
	quiet := New(input, io.Discard, messages, runner.journal)
	if runErr := quiet.Run(ctx, name, arguments...); runErr != nil {
		return fmt.Errorf("%w\n%s", runErr, strings.TrimSpace(string(messages.kept)))
	}

	return nil
}

// Talk runs a program that shows or asks for a secret: what it prints is not
// in the log.
func (runner *Runner) Talk(ctx context.Context, name string, arguments ...string) error {
	program := prepare(ctx, name, arguments)
	program.Stdin = runner.input
	program.Stdout = runner.output
	program.Stderr = runner.errors

	if runErr := runner.record(ctx, program, program.Run); runErr != nil {
		return fmt.Errorf(failure, name, runErr)
	}

	return nil
}

func (runner *Runner) record(ctx context.Context, program *exec.Cmd, run func() error) error {
	name := slog.Any(programKey, program.Args)
	runner.log.InfoContext(ctx, "start", name)
	started := time.Now()
	runErr := run()
	runner.log.InfoContext(
		ctx, "end",
		name,
		slog.Duration(timeKey, time.Since(started)),
		slog.Any(errorKey, runErr),
	)

	return runErr
}

func isInterrupted(failure error) bool {
	var ended *exec.ExitError
	if !errors.As(failure, &ended) {
		return false
	}
	status, isKnown := ended.Sys().(syscall.WaitStatus)

	return isKnown && status.Signal() == syscall.SIGINT
}

func prepare(ctx context.Context, name string, arguments []string) *exec.Cmd {
	//nolint:gosec // The names are constants and no shell reads the arguments.
	program := exec.CommandContext(ctx, name, arguments...)
	program.WaitDelay = patience

	return program
}
