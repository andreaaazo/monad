// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx // A lost line is judged where it is written.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"sync/atomic"
	"syscall"

	"github.com/andreaaazo/monad/monados/modules/disks/program/internal/sets"
)

const unheard = "nobody read all that it said, so it asked nothing: type the same command again " +
	"in a terminal, with no pipe"

type heard struct {
	io.Writer

	isLost atomic.Bool
}

func (said *heard) Write(text []byte) (int, error) {
	written, writeErr := said.Writer.Write(text)
	if writeErr != nil {
		said.isLost.Store(true)
	}

	return written, writeErr //nolint:wrapcheck // Each caller knows what it writes on.
}

func (said *heard) ask(terminal io.Reader) sets.Asker {
	return func(ctx context.Context, words ...string) (string, error) {
		program := prepare(ctx, terminal, said, words)
		if said.isLost.Load() {
			return "", sets.RefusalError(unheard)
		}
		program.Stderr = said.Writer
		typed, runErr := program.Output()
		if runErr != nil {
			return "", fmt.Errorf(broke, strings.Join(words, " "), runErr)
		}

		return string(typed), nil
	}
}

func isFault(writeErr error) bool {
	return writeErr != nil && !errors.Is(writeErr, syscall.EPIPE)
}

func outlivesItsReader(words []string) {
	if fits(words) && words[0] != updateName {
		signal.Notify(make(chan os.Signal, 1), syscall.SIGPIPE)
	}
}
