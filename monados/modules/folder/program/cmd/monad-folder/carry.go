// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // As in main.go.
package main

import (
	"context"
	"net"
	"net/netip"
	"os"
	"slices"
	"strings"
	"syscall"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/meet"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/tunnel"
)

const opens = "opens"

// carry is a round of the servers, with the key that systemd opened for this program alone.
func carry(ctx context.Context, given *settings) error {
	one, err := given.carrier(ctx)
	if err != nil {
		return err
	}
	if key := passed(opens); key != nil {
		one.Opens = key
	}

	return one.Round(ctx)
}

// carrier is this device among the servers that carry the folder.
func (given *settings) carrier(ctx context.Context) (*meet.Carrier, error) {
	one, err := given.device(ctx)
	if err != nil {
		return nil, err
	}

	return given.carries(one), nil
}

func (given *settings) carries(one *meet.Meet) *meet.Carrier {
	carrier := meet.NewCarrier(one, given.Carry)
	carrier.Way = way

	return carrier
}

// passed is a file of that name, which systemd opened before it started this program, or
// nothing when it is not there. No program that this one starts gets it.
func passed(name string) *os.File {
	const first = 3

	place := slices.Index(strings.Split(os.Getenv("LISTEN_FDNAMES"), ":"), name)
	if place < 0 {
		return nil
	}
	syscall.CloseOnExec(first + place)

	return os.NewFile(uintptr(first+place), name)
}

// way says whether this machine has a way to an address. It sends nothing there: the kernel
// only chooses the card. A server at home is looked for from its own network alone: whoever is on
// any other one would know this machine again by that.
func way(ctx context.Context, address string) bool {
	const discard = "9"

	place, err := netip.ParseAddr(address)
	if err != nil || !isNear(place, tunnel.Networks("/")) {
		return false
	}
	asks, err := (&net.Dialer{}).DialContext(ctx, "udp", net.JoinHostPort(address, discard))
	if err != nil {
		return false
	}

	return asks.Close() == nil
}

// isNear says whether an address is of one of the networks of this machine, or of none at home.
func isNear(at netip.Addr, networks []netip.Prefix) bool {
	return !at.IsPrivate() || slices.ContainsFunc(networks, func(network netip.Prefix) bool {
		return network.Contains(at)
	})
}
