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
	"strconv"
	"strings"

	"github.com/andreaaazo/monad/monados/modules/boot/program/internal/running"
)

const (
	trials   = "nix/var/nix/gcroots/monad-boot/*-trial"
	serials  = "newest-"
	retiring = "--retire"
	written  = "nix/var/nix/gcroots/monad-boot/" + serials + "*"

	begins = "%s runs, but in minutes the server goes back by itself to the version before. For " +
		"it to stay, over a new connection from another machine, type:\n  nh os switch"
	comes = "%s runs, and starts once at the next restart, on trial: after that the version " +
		"before it starts. When the server can restart, type:\n  sudo systemctl reboot"
	leaves = "%[1]s runs, but the next restart starts %[2]s, once, on trial. Only for %[1]s to " +
		"stay instead, sudo monad-boot confirm %[1]s. When the server can restart, type:\n" +
		"  sudo systemctl reboot"
	spent = "%[1]s did not stay after its restart, so the last version written is from before " +
		"it. Update again first, to one that stays. Only to give %[1]s up, and keep %[2]s " +
		"alone, sudo monad-boot confirm %[2]s, then this command again."
	lone = "%s runs, but the next restart starts another version, and until then nothing writes " +
		"this one: its guard died. Update again after it. When the server can restart, type:\n" +
		"  sudo systemctl reboot"
	older = "%[1]s runs, but it is not the last version written: the next restart starts %[2]s, " +
		"if a disk took it. When %[2]s works, restart the server once it can, by sudo systemctl " +
		"reboot. When it does not, sudo monad-boot confirm %[1]s keeps this one."
	keeping = prefix + "only %s, which runs, starts from now on.\n"
	ending  = prefix + "nothing was retired: "
	starts  = "%[1]s runs on trial, but in minutes the server goes back by itself to the version " +
		"before it. For it to stay, over a new connection from another machine, type:\n" +
		"  sudo monad-boot confirm %[1]s"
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
		word, err = server.settled(version, booted)

		return word, false, err
	}

	return word, true, err
}

func (server server) gone(booted string) (string, error) {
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
			return tried, nil
		}
	}

	return "", nil
}

func (server server) passed(version string) (string, error) {
	links, err := filepath.Glob(filepath.Join(server.root, written))
	if err != nil {
		return "", fmt.Errorf("find the versions written: %w", err)
	}

	last, newest := uint64(0), version

	for _, link := range links {
		number := strings.TrimPrefix(filepath.Base(link), serials)
		serial, parseErr := strconv.ParseUint(number, 10, 64)
		target, readErr := os.Readlink(link)

		err = errors.Join(parseErr, readErr)
		if err != nil {
			return "", fmt.Errorf("read which version was written last: %w", err)
		}

		if serial > last {
			last, newest = serial, target
		}
	}

	if newest == version {
		return "", nil
	}

	return fmt.Sprintf(older, version, newest), nil
}

func (server server) retire() (text string, code int) {
	_, err := os.Lstat(filepath.Join(server.root, bootedLink))
	if errors.Is(err, os.ErrNotExist) {
		return answer(server.write(retiring))
	}

	version, err := server.current()
	if err != nil {
		return answer(err)
	}

	word, err := server.unended(version)
	if err != nil {
		return answer(err)
	}

	if word != "" {
		return ending + word + "\n", exitRefused
	}

	_, err = fmt.Fprintf(server.talk, keeping, version)

	return answer(errors.Join(err, server.write(retiring)))
}

func (server server) settled(version, booted string) (string, error) {
	word, err := server.passed(version)
	if err != nil || word != "" {
		return word, err
	}

	tried, err := server.gone(booted)
	if err != nil || tried == "" {
		return "", err
	}

	return fmt.Sprintf(went, tried, version), nil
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

func (server server) unended(version string) (string, error) {
	booted, err := server.booted()
	if err != nil {
		return "", err
	}

	tried, err := server.gone(booted)
	if err != nil {
		return "", err
	}

	word, open, err := server.next(version)
	if err != nil || open || tried == "" {
		return word, err
	}

	return fmt.Sprintf(spent, tried, version), nil
}
