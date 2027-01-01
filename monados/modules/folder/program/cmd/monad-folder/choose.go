// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // As in main.go.
package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/question"
)

const (
	chooseWord = "choose"

	glance   = 200 * time.Millisecond
	patience = 2 * time.Minute
)

// choosing is how the owner answers the question that a look left: a look does the rest, as
// it alone holds the key.
type choosing struct {
	hears    io.Reader
	says     io.Writer
	state    string
	patience time.Duration
}

func (choosing *choosing) once(ctx context.Context) error {
	asked, err := question.Open(choosing.state)
	if err != nil {
		return err
	}
	if asked == nil || asked.Kind != question.Clash {
		return choosing.tells("There is nothing to choose.")
	}
	stays, err := asked.Ask(ctx, choosing.hears, choosing.says)
	if err != nil || stays == question.Later {
		return err
	}
	now, err := question.Open(choosing.state)
	if err != nil {
		return err
	}
	if now == nil || now.ID != asked.ID {
		return choosing.tells("It changed meanwhile. If there is still something to choose, type " +
			"this again.")
	}
	if answerErr := asked.Answer(choosing.state, stays); answerErr != nil {
		return answerErr
	}

	return choosing.waits(ctx, asked)
}

// tells is a line with nothing in it that moves the cursor: another device may have named a file.
func (choosing *choosing) tells(line string) error {
	_, err := fmt.Fprintln(choosing.says, question.Plain(line))

	return err
}

// waits says what came of the answer, once a look ends with it. Who does not want to wait may
// go: the look goes on without them.
func (choosing *choosing) waits(ctx context.Context, asked *question.Question) error {
	err := choosing.tells("A look does it now. You need not wait: Ctrl+C leaves it to it.")
	if err != nil {
		return err
	}
	limited, end := context.WithTimeout(ctx, choosing.patience)
	defer end()

	for limited.Err() == nil {
		came, cameErr := asked.Came(choosing.state)
		if cameErr != nil {
			return cameErr
		}
		if came != nil {
			return choosing.tells(came.Says)
		}
		select {
		case <-limited.Done():
		case <-time.After(glance):
		}
	}
	if question.Taken(choosing.state) {
		return choosing.tells("A look is still at it. If that version cannot come, the folder " +
			"asks again.")
	}

	return choosing.tells("Your answer is kept: a look does it once the folder is still.")
}

func choose(ctx context.Context, given *settings) error {
	return (&choosing{
		hears: os.Stdin, patience: patience, says: os.Stdout, state: given.State,
	}).once(ctx)
}
