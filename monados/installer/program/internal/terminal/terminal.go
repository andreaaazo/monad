// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package terminal asks the person.
//
//nolint:maintidx,wrapcheck // Each kind of question stays explicit; ask wraps every error.
package terminal

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"unsafe"
)

const writeFailure = "write on the terminal: %w"

const noScreenFormat = `this command shows a secret, and what it writes now goes to no terminal: a
file or another program may keep it. Nothing was asked, and nothing has changed. In a terminal
type this alone, with no > and no | after it:
  %s`

var (
	errDifferent  = errors.New("the two are different")
	errEmpty      = errors.New("it cannot be empty")
	errNotANumber = errors.New("type one of the numbers")
	errNotYesOrNo = errors.New("type y or n")
)

type noScreenError string

func (command noScreenError) Error() string { return fmt.Sprintf(noScreenFormat, string(command)) }

// Echo turns on and off what the terminal shows while the person types.
type Echo func(ctx context.Context, visible bool) error

// Terminal is the terminal of the person.
type Terminal struct {
	echo   Echo
	input  *bufio.Reader
	output io.Writer
}

type line struct {
	err  error
	text string
}

// New returns a Terminal.
func New(input io.Reader, output io.Writer, echo Echo) *Terminal {
	return &Terminal{echo: echo, input: bufio.NewReader(input), output: output}
}

// CheckScreen refuses a command that shows a secret when one of the outputs where that goes is no
// terminal. It comes before all that the command does.
func CheckScreen(command string, outputs ...io.Writer) error {
	for _, output := range outputs {
		file, isFile := output.(interface{ Fd() uintptr })
		if !isFile || !isTerminal(file.Fd()) {
			return noScreenError(command)
		}
	}

	return nil
}

// Choose asks for one of the options, and returns its position.
func (terminal *Terminal) Choose(
	ctx context.Context,
	question string,
	options []string,
) (int, error) {
	chosen := 0
	askErr := terminal.ask(ctx, question+menu(options)+"Number: ", func(answer string) error {
		numbers, parseErr := parse(answer, len(options))
		if parseErr != nil || len(numbers) != 1 {
			return errNotANumber
		}
		chosen = numbers[0]

		return nil
	})

	return chosen, askErr
}

// ChooseSome asks for some of the options, at least as many as least, and
// returns their positions.
func (terminal *Terminal) ChooseSome(
	ctx context.Context,
	question string,
	options []string,
	least int,
) ([]int, error) {
	prompt := "Numbers, with a space between them: "
	if least == 0 {
		prompt = "Numbers, with a space between them, or nothing: "
	}

	var chosen []int
	askErr := terminal.ask(ctx, question+menu(options)+prompt, func(answer string) error {
		numbers, parseErr := parse(answer, len(options))
		if parseErr != nil || len(numbers) < least {
			return errNotANumber
		}
		chosen = numbers

		return nil
	})

	return chosen, askErr
}

// Confirm asks a question whose answer is yes or no.
func (terminal *Terminal) Confirm(ctx context.Context, question string) (bool, error) {
	confirmed := false
	askErr := terminal.ask(ctx, question+" [y/n]: ", func(answer string) error {
		switch strings.ToLower(answer) {
		case "y", "yes":
			confirmed = true
		case "n", "no":
			confirmed = false
		default:
			return errNotYesOrNo
		}

		return nil
	})

	return confirmed, askErr
}

// Say prints a message.
func (terminal *Terminal) Say(message string) error {
	if _, writeErr := fmt.Fprintln(terminal.output, message); writeErr != nil {
		return fmt.Errorf(writeFailure, writeErr)
	}

	return nil
}

// Secret asks twice for a secret, without showing it.
func (terminal *Terminal) Secret(ctx context.Context, question string) (string, error) {
	for {
		secret, readErr := terminal.hidden(ctx, question+"\nAnswer: ")
		if readErr != nil {
			return "", fmt.Errorf("ask for a secret: %w", readErr)
		}

		repeated, repeatErr := terminal.hidden(ctx, "The same again: ")
		if repeatErr != nil {
			return "", fmt.Errorf("ask for a secret again: %w", repeatErr)
		}

		refusal := compare(secret, repeated)
		if refusal == nil {
			return secret, nil
		}
		if sayErr := terminal.Say(refusal.Error()); sayErr != nil {
			return "", fmt.Errorf("refuse a secret: %w", sayErr)
		}
	}
}

// Text asks a question until the check accepts the answer.
func (terminal *Terminal) Text(
	ctx context.Context,
	question string,
	check func(answer string) error,
) (string, error) {
	accepted := ""
	askErr := terminal.ask(ctx, question, func(answer string) error {
		accepted = answer

		return check(answer)
	})

	return accepted, askErr
}

func (terminal *Terminal) ask(
	ctx context.Context,
	question string,
	check func(answer string) error,
) error {
	for {
		answer, readErr := terminal.read(ctx, question)
		if readErr != nil {
			return fmt.Errorf("ask: %w", readErr)
		}

		refusal := check(strings.TrimSpace(answer))
		if refusal == nil {
			return nil
		}
		if sayErr := terminal.Say(refusal.Error()); sayErr != nil {
			return fmt.Errorf("refuse an answer: %w", sayErr)
		}
	}
}

func (terminal *Terminal) hidden(ctx context.Context, question string) (string, error) {
	uncut := context.WithoutCancel(ctx)
	if hideErr := terminal.echo(ctx, false); hideErr != nil {
		return "", errors.Join(
			fmt.Errorf("hide what is typed: %w", hideErr), terminal.echo(uncut, true),
		)
	}

	secret, readErr := terminal.read(ctx, question)
	showErr := terminal.echo(uncut, true)

	return secret, errors.Join(readErr, showErr, terminal.Say(""))
}

func (terminal *Terminal) read(ctx context.Context, question string) (string, error) {
	if _, writeErr := fmt.Fprint(terminal.output, question); writeErr != nil {
		return "", fmt.Errorf(writeFailure, writeErr)
	}

	lines := make(chan line, 1)
	go func() {
		text, readErr := terminal.input.ReadString('\n')
		lines <- line{text: strings.TrimRight(text, "\r\n"), err: readErr}
	}()

	select {
	case <-ctx.Done():
		return "", fmt.Errorf("wait for an answer: %w", ctx.Err())
	case typed := <-lines:
		if typed.err != nil {
			return "", fmt.Errorf("read the answer: %w", typed.err)
		}

		return typed.text, nil
	}
}

func compare(secret, repeated string) error {
	switch {
	case secret == "":
		return errEmpty
	case secret != repeated:
		return errDifferent
	default:
		return nil
	}
}

func isTerminal(file uintptr) bool {
	var settings syscall.Termios
	//nolint:dogsled,gosec // Only the error counts, and the settings have room for what it writes.
	_, _, failure := syscall.Syscall(
		syscall.SYS_IOCTL, file, syscall.TCGETS, uintptr(unsafe.Pointer(&settings)),
	)

	return failure == 0
}

func menu(options []string) string {
	lines := make([]string, 0, len(options))
	for position, option := range options {
		lines = append(lines, "  "+strconv.Itoa(position+1)+") "+option+"\n")
	}

	return "\n" + strings.Join(lines, "")
}

func parse(answer string, options int) ([]int, error) {
	chosen := make([]int, 0, options)
	for word := range strings.FieldsSeq(answer) {
		number, parseErr := strconv.Atoi(word)
		if parseErr != nil || number < 1 || number > options {
			return nil, errNotANumber
		}
		if !slices.Contains(chosen, number-1) {
			chosen = append(chosen, number-1)
		}
	}
	slices.Sort(chosen)

	return chosen, nil
}
