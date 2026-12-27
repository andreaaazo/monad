// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Each fact names itself when it does not read.
package main

import (
	"cmp"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/andreaaazo/monad/monados/modules/boot/program/internal/running"
)

const (
	trials = "nix/var/nix/gcroots/monad-boot/*-trial"

	begins = "%s runs, but the next restart, which comes by itself in minutes, starts another " +
		"version. For it to stay, type, over a new connection from another machine:\n  nh os switch"
	comes = "%s runs, and starts once at the next restart, on trial: after that the version " +
		"before it starts. When the server can restart, type:\n  sudo systemctl reboot"
	leaves = "%[1]s runs, but the next restart starts %[2]s, once, on trial. For %[1]s to stay " +
		"instead, type:\n  sudo monad-boot confirm %[1]s"
	lone = "%s runs, but the next restart starts another version, and until then nothing writes " +
		"this one: its guard died. Update again after it. When the server can restart, type:\n" +
		"  sudo systemctl reboot"
	starts = "%[1]s runs on trial, but the next restart, which comes by itself in minutes, " +
		"starts the version before it. For it to stay, type, over a new connection from another " +
		"machine:\n  sudo monad-boot confirm %[1]s"
	went = "%s did not stay after its restart, and %s runs again. For what the guard saw, type:\n" +
		"  sudo journalctl --identifier=monad-guard"
)

func (server server) next(version string) (word string, open bool, failure error) {
	kept, err := server.keeps(version)
	if err != nil {
		return "", false, err
	}

	booted, err := server.booted()
	if err != nil {
		return "", false, err
	}

	waits, err := running.Waits(server.root)
	if err != nil {
		return "", false, fmt.Errorf("read which version waits for a restart: %w", err)
	}

	switch {
	case !kept:
		word, err = server.trial(version, booted, waits)
	case len(waits) > 0:
		word = fmt.Sprintf(leaves, version, waits[0])
	default:
		word, err = server.gone(version, booted)

		return word, false, err
	}

	return word, true, err
}

func (server server) gone(version, booted string) (string, error) {
	links, err := filepath.Glob(filepath.Join(server.root, trials))
	if err != nil {
		return "", fmt.Errorf("find the versions tried: %w", err)
	}

	for _, link := range links {
		tried, readErr := os.Readlink(link)
		if readErr != nil {
			return "", fmt.Errorf("read which version was tried: %w", readErr)
		}

		if tried != booted {
			return fmt.Sprintf(went, tried, version), nil
		}
	}

	return "", nil
}

func (server server) stays() (text string, code int) {
	version, err := server.current()
	if err != nil {
		return answer(err)
	}

	word, open, err := server.next(version)
	if err != nil || word == "" {
		return answer(err)
	}

	if open {
		code = exitRefused
	}

	return prefix + word + "\n", code
}

func (server server) status(words []string) (text string, code int) {
	version, err := server.current()
	if len(words) > 0 {
		version, err = words[0], nil
	}

	if err != nil {
		return answer(err)
	}

	word, _, err := server.next(version)
	if err != nil {
		return answer(err)
	}

	return prefix + cmp.Or(word, version+" stays: nothing is left to type.") + "\n", 0
}

func (server server) trial(version, booted string, waits []string) (string, error) {
	if slices.Contains(waits, version) {
		return fmt.Sprintf(comes, version), nil
	}

	err := unwatched(running.Watched(server.root))

	switch {
	case errors.Is(err, running.ErrAlone):
		return fmt.Sprintf(lone, version), nil
	case err != nil:
		return "", err
	case version == booted:
		return fmt.Sprintf(starts, version), nil
	default:
		return fmt.Sprintf(begins, version), nil
	}
}
