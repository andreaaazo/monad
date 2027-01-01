// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"errors"
	"os"
	"os/signal"
	"syscall"
)

func isFault(writeErr error) bool {
	return writeErr != nil && !errors.Is(writeErr, syscall.EPIPE)
}

func outlivesItsReader(words []string) {
	if fits(words) && words[0] != updateName {
		signal.Notify(make(chan os.Signal, 1), syscall.SIGPIPE)
	}
}
