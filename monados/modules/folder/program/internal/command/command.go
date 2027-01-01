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
	"os/exec"
	"slices"
	"strings"
)

// Command is a program, with the folder, the words and the environment that each call has.
type Command struct {
	Name        string
	Folder      string
	Environment []string
	Words       []string
}

// Answers says whether the program says yes: one that says no exits 1.
func (command *Command) Answers(ctx context.Context, words ...string) (bool, error) {
	_, err := command.Output(ctx, nil, words...)
	if ended, failed := errors.AsType[*EndError](err); failed && ended.Code == 1 {
		return false, nil
	}

	return err == nil, err
}

// Output is what the program prints, given the input.
func (command *Command) Output(
	ctx context.Context,
	input []byte,
	words ...string,
) ([]byte, error) {
	var said bytes.Buffer

	run := exec.CommandContext(ctx, command.Name, slices.Concat(command.Words, words)...)
	run.Dir = command.Folder
	run.Env = command.Environment
	run.Stderr = &said
	run.Stdin = bytes.NewReader(input)

	printed, err := run.Output()
	if ended, failed := errors.AsType[*exec.ExitError](err); failed {
		return nil, &EndError{
			Code:    ended.ExitCode(),
			Printed: printed,
			Said:    strings.TrimSpace(said.String()),
			What:    command.Name + " " + strings.Join(words, " "),
		}
	}
	if err != nil {
		return nil, fmt.Errorf("%s does not start: %w", command.Name, err)
	}

	return printed, nil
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
