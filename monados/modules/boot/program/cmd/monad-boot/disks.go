// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Each fact names itself when it does not read.
package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/andreaaazo/monad/monados/modules/boot/program/internal/running"
)

const (
	leavesOut = "%w: %s does not declare these disks, which are in use: %s. A server that " +
		"starts it leaves them out, and the data of their sets may stay unmounted. Update to a " +
		"version that declares them; take a dead one out of the server first. To write this one " +
		"all the same, as when you give them up or the newer version is broken, type sudo " +
		"monad-boot without %s, then the same command again. Otherwise, when it runs on trial, " +
		"the server goes back alone"
	unsure = prefix + "whether %s declares each disk in use is not known, and this does not " +
		"stop it: %v. Before a restart, compare its disks with those of monad-disks status.\n"
)

func (server server) declares(version string) error {
	missing, err := server.missing(version)
	if err != nil {
		_, err = fmt.Fprintf(server.talk, unsure, version, err)

		return err
	}

	given, err := running.Given(server.root)
	if err != nil {
		return fmt.Errorf("read which disks it may lack: %w", err)
	}

	if slices.ContainsFunc(missing, func(disk string) bool {
		return !slices.Contains(given, disk)
	}) {
		return fmt.Errorf(leavesOut, errRefused, version, strings.Join(missing, ", "),
			strings.Join(missing, " "))
	}

	return nil
}

func (server server) missing(version string) ([]string, error) {
	booted, err := server.booted()
	if err != nil {
		return nil, err
	}

	current, err := server.current()
	if err != nil {
		return nil, err
	}

	kept, err := server.kept()
	if err != nil {
		return nil, err
	}

	return server.lacks(version, append([]string{booted, current}, kept...))
}

func (server server) without(disks []string) error {
	err := running.Give(server.root, disks)
	if err != nil {
		return fmt.Errorf("keep which disks the next version may lack: %w", err)
	}

	return nil
}

func lacks(root string) func(version string, known []string) ([]string, error) {
	program := filepath.Join(root, bootedLink, "sw", "bin", "monad-disks")

	return func(version string, known []string) ([]string, error) {
		_, err := os.Stat(program)
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}

		text, err := ask(program, append([]string{"missing-from", version}, known...)...)

		return strings.Fields(string(text)), err
	}
}
