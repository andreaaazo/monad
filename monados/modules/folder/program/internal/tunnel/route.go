// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:gosec,maintidx // As in link.go.
package tunnel

import (
	"encoding/binary"
	"encoding/hex"
	"math/bits"
	"net/netip"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	// Gated and refused are the flags of a route through a gateway, and of one that leads nowhere.
	gated   = 0x002
	refused = 0x200
	// Widest is the least of an address by which a network is one: none at home is larger.
	widest = 8
)

// Networks are those that a card of this machine is on, a tunnel of its own too. One behind a
// gateway is none: any network that gives an address may say that it leads there. Nor is a way out
// that leads anywhere, or to half of it. The root is the one of the system.
func Networks(root string) []netip.Prefix {
	const fourth, sixth, flags4, flags6 = "proc/net/route", "proc/net/ipv6_route", 3, 8

	return append(routes(filepath.Join(root, fourth), flags4, of4),
		routes(filepath.Join(root, sixth), flags6, of6)...)
}

// routes reads one list of the kernel. Without it there is none, as without IPv6.
func routes(
	file string,
	flags int,
	reads func(words []string) (netip.Prefix, bool),
) []netip.Prefix {
	content, err := os.ReadFile(file)
	if err != nil {
		return nil
	}

	var found []netip.Prefix

	for line := range strings.Lines(string(content)) {
		words := strings.Fields(line)
		if len(words) <= flags {
			continue
		}
		told, flagsErr := strconv.ParseUint(words[flags], 16, 32)
		network, isOne := reads(words)
		if flagsErr == nil && told&(gated|refused) == 0 && isOne && network.Bits() >= widest {
			found = append(found, network)
		}
	}

	return found
}

// of4 is a route as the kernel prints it: each number as this processor holds it.
func of4(words []string) (netip.Prefix, bool) {
	const to, mask, all = 1, 7, 8

	if len(words) < all {
		return netip.Prefix{}, false
	}
	whole, wholeErr := strconv.ParseUint(words[to], 16, 32)
	part, partErr := strconv.ParseUint(words[mask], 16, 32)
	if wholeErr != nil || partErr != nil {
		return netip.Prefix{}, false
	}
	var address [4]byte
	binary.NativeEndian.PutUint32(address[:], uint32(whole))

	return netip.PrefixFrom(netip.AddrFrom4(address), bits.OnesCount32(uint32(part))), true
}

func of6(words []string) (netip.Prefix, bool) {
	content, err := hex.DecodeString(words[0])
	address, isOne := netip.AddrFromSlice(content)
	long, longErr := strconv.ParseUint(words[1], 16, 8)

	return netip.PrefixFrom(address, int(long)), err == nil && longErr == nil && isOne
}
