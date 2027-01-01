// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package command runs another program with an environment of its own: nothing
// of the shell that started this one reaches it.
//
//nolint:gosec,maintidx,wrapcheck // The programs are the pinned ones.
package command

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"slices"
	"strings"
	"syscall"
)

// ErrMuch says that a program printed more than anyone reads.
var ErrMuch = errors.New("it has more to say than there is room for")

// Command is a program, with the folder, the words and the environment that each call has.
type Command struct {
	// Input is what the program reads, in place of the bytes of a call. It reads an open file
	// itself, so no other program sees what that holds.
	Input       io.Reader
	Name        string
	Folder      string
	Environment []string
	Words       []string
	// Most is how many bytes of what it prints are kept, or none for all.
	Most int
	// Ends says that a program which prints more than the most ends there, with ErrMuch.
	Ends bool
	// Asks says that the program asks the person: their terminal lets only its own group read,
	// so it stays in ours, and a stop ends it alone.
	Asks bool
}

// Answers says whether the program says yes: one that says no exits 1.
func (command *Command) Answers(ctx context.Context, words ...string) (bool, error) {
	_, err := command.Output(ctx, nil, words...)
	if ended, failed := errors.AsType[*EndError](err); failed && ended.Code == 1 {
		return false, nil
	}

	return err == nil, err
}

// Output is what the program prints, given the input. A stop ends the ones that it started
// too, or it would wait for them.
func (command *Command) Output(
	ctx context.Context,
	input []byte,
	words ...string,
) ([]byte, error) {
	printed := bounded{ends: command.Ends, most: command.Most}
	err := command.runs(ctx, input, &printed, words)
	if err != nil {
		return nil, err
	}

	return printed.kept, nil
}

// Size is how many bytes the program prints, given the input. None of them are kept.
func (command *Command) Size(ctx context.Context, input []byte, words ...string) (int, error) {
	printed := bounded{most: 1}
	err := command.runs(ctx, input, &printed, words)

	return printed.size, err
}

// Text is what the program prints, without the end of its line.
func (command *Command) Text(ctx context.Context, words ...string) (string, error) {
	printed, err := command.Output(ctx, nil, words...)

	return strings.TrimSpace(string(printed)), err
}

// With is the same command with more environment.
func (command *Command) With(environment ...string) *Command {
	more := *command
	more.Environment = slices.Concat(command.Environment, environment)

	return &more
}

// runs is the program until its end, with a place for what it prints.
func (command *Command) runs(
	ctx context.Context,
	input []byte,
	printed *bounded,
	words []string,
) error {
	const enough = 64 << 10

	said := bounded{most: enough}

	run := exec.CommandContext(ctx, command.Name, slices.Concat(command.Words, words)...)
	run.Dir = command.Folder
	run.Env = command.Environment
	run.Stderr = &said
	run.Stdout = printed
	if !command.Asks {
		run.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
		run.Cancel = func() error { return stop(run.Process.Pid) }
	}
	run.Stdin = bytes.NewReader(input)
	if command.Input != nil {
		run.Stdin = command.Input
	}

	err := run.Run()
	if printed.isOver {
		return fmt.Errorf("%s: %w", command.Name, ErrMuch)
	}
	if ended, failed := errors.AsType[*exec.ExitError](err); failed {
		return &EndError{
			Code:    ended.ExitCode(),
			Printed: printed.kept,
			Said:    strings.TrimSpace(string(said.kept)),
			What:    command.Name + " " + strings.Join(words, " "),
		}
	}
	if err != nil {
		return fmt.Errorf("%s does not start: %w", command.Name, err)
	}

	return nil
}

// EndError is the end of a program that failed, with what it said and printed.
type EndError struct {
	What    string
	Said    string
	Printed []byte
	Code    int
}

// Error is what failed, and why, as the program said it.
func (ended *EndError) Error() string {
	return fmt.Sprintf("%s: exit status %d: %s", ended.What, ended.Code, ended.Said)
}

// bounded keeps the first bytes that a program writes, and lets the rest go: who answers it
// may never end.
type bounded struct {
	kept   []byte
	most   int
	size   int
	ends   bool
	isOver bool
}

// Write takes them all, as the program expects, unless it ends there.
func (bounded *bounded) Write(content []byte) (int, error) {
	some := content
	bounded.size += len(content)
	if left := bounded.most - len(bounded.kept); bounded.most > 0 && len(content) > left {
		if bounded.ends {
			bounded.isOver = true

			return 0, ErrMuch
		}
		some = content[:left]
	}
	bounded.kept = append(bounded.kept, some...)

	return len(content), nil
}

// stop ends a program and the ones that it started. One that ended by itself at that moment is no
// fault.
func stop(program int) error {
	err := syscall.Kill(-program, syscall.SIGKILL)
	if errors.Is(err, syscall.ESRCH) {
		return os.ErrProcessDone
	}

	return err
}
