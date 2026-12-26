// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package main provides the program that says which version the disks of a server may take.
//
//nolint:maintidx // Each fact is read in line, and each refusal says what to type.
package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"syscall"

	"github.com/andreaaazo/monad/monados/modules/boot/program/internal/running"
)

const (
	exitRefused  = 65
	exitSoftware = 70
	exitUsage    = 64

	bootedLink   = "run/booted-system"
	confirmWords = 2
	currentLink  = "run/current-system"
	mirror       = "monad-boot-mirror"
	prefix       = "monad-boot: "

	alone = "%w: %w, so nothing would take the server back from %s. Restart the server: it " +
		"starts the last version written, with a guard. Then update it again"
	untried = "%w: %s runs, not %s, so nobody has tried it. Try it, by nh os test for the " +
		"same commit or by sudo %[3]s/bin/switch-to-configuration test, then type the same " +
		"command again"

	usage = `Usage: monad-boot confirm <version>

Write <version>, the store path of a system, on the disks of this server, as the one that
starts next. Each switch runs this command, from the version that started the server: type
nh os test, then nh os switch, instead.

That version, and each one written since it started, are written at once. Any other one is
written only while it runs, with the guard of the start alive to take the server back from
it. nh os boot --install-bootloader, which sets NIXOS_INSTALL_BOOTLOADER=1, writes with none
of these checks.

Exit status: that of monad-boot-mirror, which writes: 0 when a disk took the version; 64 for
wrong arguments; 65 when the version is refused; 70 when a fact cannot be read.
`
)

var errRefused = errors.New("nothing was written")

func main() {
	text, code := run(os.Args[1:], "/", write)

	output := os.Stderr
	if code == 0 {
		output = os.Stdout
	}

	_, err := output.WriteString(text)
	if err != nil {
		code = exitSoftware
	}

	os.Exit(code)
}

func confirm(root, version string) error {
	booted, err := os.Readlink(filepath.Join(root, bootedLink))
	if err != nil {
		return fmt.Errorf("read which version started: %w", err)
	}

	if version == booted || slices.Contains(running.Kept(root), version) {
		return nil
	}

	current, err := os.Readlink(filepath.Join(root, currentLink))
	if err != nil {
		return fmt.Errorf("read which version runs: %w", err)
	}

	if version != current {
		return fmt.Errorf(untried, errRefused, current, version)
	}

	err = running.Watched(root)
	if errors.Is(err, running.ErrAlone) {
		return fmt.Errorf(alone, errRefused, err, version)
	}

	if err != nil {
		return fmt.Errorf("see whether the guard lives: %w", err)
	}

	return nil
}

func run(words []string, root string, write func(version string) error) (text string, code int) {
	if slices.Equal(words, []string{"--help"}) {
		return usage, 0
	}

	if len(words) != confirmWords || words[0] != "confirm" {
		return usage, exitUsage
	}

	err := confirm(root, words[1])
	if err == nil {
		err = write(words[1])
	}

	if err == nil {
		return "", 0
	}

	code = exitSoftware
	if errors.Is(err, errRefused) {
		code = exitRefused
	}

	return prefix + err.Error() + ".\n", code
}

func write(version string) error {
	program, err := exec.LookPath(mirror)
	if err != nil {
		return fmt.Errorf("find what writes: %w", err)
	}

	//nolint:gosec // The version is one that runs, or that a disk holds.
	err = syscall.Exec(program, []string{mirror, version}, os.Environ())

	return fmt.Errorf("%s: %w", program, err)
}
