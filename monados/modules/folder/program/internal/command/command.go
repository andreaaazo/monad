// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package command runs another program with an environment of its own: nothing
// of the shell that started this one reaches it.
package command

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

// Command is a program, with the words and the environment that each call has.
type Command struct {
	Name        string
	Environment []string
	Words       []string
}

// Failure is the end of a program that failed, with what it said.
type Failure struct {
	What string
	Said string
	Code int
}

// Error is what failed, and why, as the program said it.
func (failure *Failure) Error() string {
	return fmt.Sprintf("%s: exit status %d: %s", failure.What, failure.Code, failure.Said)
}

// With is the same command with more environment.
func (command Command) With(environment ...string) Command {
	command.Environment = append(command.Environment[:len(command.Environment):len(
		command.Environment,
	)], environment...)

	return command
}

// Answers says whether the program ends well: a program that says no exits 1.
func (command Command) Answers(ctx context.Context, words ...string) (bool, error) {
	_, err := command.Output(ctx, nil, words...)
	if failure, failed := errors.AsType[*Failure](err); failed && failure.Code == 1 {
		return false, nil
	}

	return err == nil, err
}

// Output is what the program prints, given the input.
func (command Command) Output(
	ctx context.Context,
	input []byte,
	words ...string,
) ([]byte, error) {
	//nolint:gosec // The program is the pinned one, and its words are of this one.
	run := exec.CommandContext(ctx, command.Name, append(
		command.Words[:len(command.Words):len(command.Words)], words...)...)
	run.Env = command.Environment
	run.Stdin = bytes.NewReader(input)

	var said bytes.Buffer

	run.Stderr = &said

	printed, err := run.Output()
	if ended, failed := errors.AsType[*exec.ExitError](err); failed {
		return nil, &Failure{
			Code: ended.ExitCode(),
			Said: strings.TrimSpace(said.String()),
			What: command.Name + " " + strings.Join(words, " "),
		}
	}
	if err != nil {
		return nil, fmt.Errorf("%s does not start: %w", command.Name, err)
	}

	return printed, nil
}

// Text is what the program prints, on one line.
func (command Command) Text(ctx context.Context, words ...string) (string, error) {
	printed, err := command.Output(ctx, nil, words...)

	return strings.TrimSpace(string(printed)), err
}
