// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // The files are its own or the kernel's, and errors name them.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"syscall"
	"time"
)

const (
	inARow    = 3
	restartIn = "10"
	steady    = time.Hour

	endedPath = "var/lib/monad-boot/ended"
	panicPath = "proc/sys/kernel/panic"
	private   = 0o600

	enough = prefix + "the last %d starts ended with no shutdown, each within an hour"
	stops  = ". The next panic stops this server, until it has run for an hour or is shut down " +
		"in order.\n"
	unknown = prefix + "/%s does not say how many starts ended with no shutdown: %v"
)

func (server server) ended() (int, error) {
	text, err := os.ReadFile(filepath.Join(server.root, endedPath))
	if errors.Is(err, os.ErrNotExist) {
		return 0, nil
	}

	if err != nil {
		return 0, err
	}

	return strconv.Atoi(string(text))
}

func (server server) restarts() error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM)
	defer stop()

	return server.restartsUntil(ctx, os.Stderr)
}

func (server server) restartsUntil(ctx context.Context, talk io.Writer) error {
	ended, err := server.ended()

	switch {
	case err != nil:
		_, err = fmt.Fprintf(talk, unknown+stops, endedPath, err)
	case ended < inARow:
		err = server.survives(ended + 1)
	default:
		_, err = fmt.Fprintf(talk, enough+stops, ended)
	}

	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(ctx, steady)
	defer cancel()
	<-ctx.Done()

	return server.survives(0)
}

func (server server) survives(ended int) error {
	file, err := os.OpenFile(
		filepath.Join(server.root, endedPath),
		os.O_CREATE|os.O_SYNC|os.O_TRUNC|os.O_WRONLY,
		private,
	)
	if err == nil {
		_, err = fmt.Fprint(file, ended)
		err = errors.Join(err, file.Close())
	}

	if err == nil {
		err = os.WriteFile(filepath.Join(server.root, panicPath), []byte(restartIn), 0)
	}

	if err != nil {
		return fmt.Errorf("let a panic restart this server: %w", err)
	}

	return nil
}
