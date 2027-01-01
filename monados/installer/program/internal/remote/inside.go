// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Each program is named, and explain wraps the failure of ssh.
package remote

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/andreaaazo/monad/monados/installer/program/internal/installation"
)

const (
	linksProgram = "udevadm"
	listProgram  = "lsblk"
	setsProgram  = "pvs"
	typesProgram = "partx"
	nixProgram   = "nix"
	showProgram  = "cat"
)

var (
	errOutside = errors.New("the system in memory of this session does not answer there: start " +
		"it first, with cloud reach")
	errRootAlone = errors.New("give the ADDRESS of the server, an IP address, and no user")
)

// Local runs the programs of the PC, as the installer runs those of the ISO.
type Local interface {
	Programs
	installation.Programs
}

// Inside runs the programs of the installer: those that read the hardware in the system in
// memory of a server, as its root, and the others on the PC.
type Inside struct {
	Local

	memory *machine
	tools  string
}

// NewInside returns the programs for the server at this address, which Reach entered before. The
// tools are the path, in the store of the PC, of the command that the server runs.
func NewInside(programs Local, private, tools, target string) (*Inside, error) {
	user, address, parseErr := parse(target)
	if parseErr != nil || user != administrator {
		return nil, errRootAlone
	}

	return &Inside{Local: programs, tools: tools, memory: &machine{
		programs: programs, address: address, user: administrator,
		known: filepath.Join(private, address, memoryFile),
	}}, nil
}

// Read runs a program and returns what it prints. Only the identity that Reach made for the
// server is accepted, and what the server prints is text alone.
func (inside *Inside) Read(
	ctx context.Context, input, name string, arguments ...string,
) ([]byte, error) {
	switch name {
	case showProgram, keygen, listProgram, "nixos-facter", setsProgram, linksProgram, typesProgram:
		words := append([]string{name}, arguments...)
		printed, readErr := inside.memory.read(ctx, input, "exec "+strings.Join(words, " "))
		if readErr != nil {
			return nil, explain(readErr, map[string]error{unreached: errOutside})
		}

		return plainWords(name, printed)
	case nixProgram:
		arguments = append(experimental(), arguments...)
	default:
	}

	printed, readErr := inside.Local.Read(ctx, input, name, arguments...)
	if readErr != nil {
		return nil, fmt.Errorf("on this PC: %w", readErr)
	}

	return printed, nil
}

// experimental turns on, for one command, what the Nix of the PC may leave off.
func experimental() []string {
	return []string{"--extra-experimental-features", "nix-command flakes"}
}
