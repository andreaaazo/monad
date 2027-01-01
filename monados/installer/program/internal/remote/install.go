// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Each step stays explicit; the installation names the one that fails.
package remote

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/andreaaazo/monad/monados/installer/program/internal/installation"
)

const (
	binary  = "/bin/cloud-server"
	restart = "systemd-run --quiet --on-active=2 --timer-property=AccuracySec=1s systemctl reboot"

	// How the command of the server ends once it told the person why it stopped: before the erase,
	// and after it began.
	toldWhy    = " exit status 1"
	toldErased = " exit status 3"
	toldHeld   = " exit status 4"

	// The store on the new disk, written by the command that holds the lock of the installation.
	diskStore = "&remote-program=%s%%20store&remote-store=local%%3Froot%%3D" + installation.Target
)

// Check refuses a server whose system in memory finds less than monadOS needs.
func (inside *Inside) Check(ctx context.Context) error {
	found, readErr := inside.memory.look(ctx)
	if readErr != nil {
		return explain(readErr, map[string]error{unreached: errOutside})
	}

	return found.check()
}

// Fill copies a system on the new disk of the server. What its memory holds, or else a public
// cache, the server takes from there.
func (inside *Inside) Fill(ctx context.Context, system string) error {
	return inside.copy(ctx, fmt.Sprintf(diskStore, inside.tools+binary), system)
}

// Follow has the server do its part of the installation, with the person at its terminal: what
// they type and read passes the PC, which keeps none of it.
func (inside *Inside) Follow(ctx context.Context, action string) error {
	followErr := inside.Talk(ctx, secureShell, append(
		[]string{"-t"}, inside.memory.ssh("exec "+inside.tools+binary+" "+action)...,
	)...)
	switch {
	case followErr == nil || strings.HasSuffix(followErr.Error(), toldWhy):
		return followErr
	case strings.HasSuffix(followErr.Error(), toldErased):
		return errors.Join(installation.ErrBegun, followErr)
	case strings.HasSuffix(followErr.Error(), toldHeld):
		return errors.Join(installation.ErrHeld, followErr)
	default:
		return errors.Join(installation.ErrLost, followErr)
	}
}

// Give leaves the order in the memory of the server, for root alone, and copies there what the PC
// built for it.
func (inside *Inside) Give(ctx context.Context, order []byte, built ...string) error {
	_, giveErr := inside.memory.read(
		ctx, string(order),
		"umask 077 && mkdir -p "+installation.Handover+
			" && cat >"+installation.Handover+"/"+installation.OrderFile,
	)
	if giveErr != nil {
		return giveErr
	}

	return inside.copy(ctx, "", append(built, inside.tools)...)
}

// Leave restarts the server from its disk, and forgets the identity of the system in its memory,
// which ends there. The server answers before it stops: with no answer it may go on, and its
// identity is kept.
func (inside *Inside) Leave(ctx context.Context) error {
	if _, leaveErr := inside.memory.read(ctx, "", restart); leaveErr != nil {
		return leaveErr
	}

	return os.RemoveAll(filepath.Dir(inside.memory.known))
}

// copy sends paths of the store of the PC to one of the server, compressed on their way. No
// signature is asked: the server trusts its owner, who enters as root.
func (inside *Inside) copy(ctx context.Context, store string, paths ...string) error {
	reached := inside.memory
	host := reached.address
	if strings.Contains(host, ":") {
		host = "[" + host + "]"
	}
	arguments := append(
		[]string{"NIX_SSHOPTS=" + strings.Join(reached.options(), " "), nixProgram},
		experimental()...,
	)
	arguments = append(
		arguments, "copy", "--no-check-sigs", "--substitute-on-destination",
		"--to", "ssh-ng://"+reached.user+"@"+host+"?compress=true"+store,
	)

	return inside.Talk(ctx, "env", append(arguments, paths...)...)
}
