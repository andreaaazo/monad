// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:gosec,maintidx // The files are of the kernel.
package tunnel

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

const (
	cards   = "sys/class/net"
	hosts   = "proc/net/if_inet6"
	kind    = "type"
	onLink  = "20"
	radio   = "phy80211"
	unready = 0x40 | 0x08
)

// Link is a network card that others may be heard on.
type Link struct {
	// Name is the one of its interface.
	Name string `json:"name"`
	// Index is its number, which holds in each network of the system.
	Index string `json:"index"`
	// Ups changes each time that it finds a network, or that the card is put in again.
	Ups string `json:"ups"`
	air bool
}

// Links are the cards with a network, whose address others can answer; those with a cable
// first. The root is the one of the system.
func Links(root string) ([]Link, error) {
	addresses, err := os.ReadFile(filepath.Join(root, hosts))
	if err != nil {
		return nil, fmt.Errorf("the addresses of this machine: %w", err)
	}

	var links []Link

	for line := range strings.Lines(string(addresses)) {
		const fields = 6

		words := strings.Fields(line)
		if len(words) != fields || words[3] != onLink {
			continue
		}
		flags, flagsErr := strconv.ParseUint(words[4], 16, 32)
		card := filepath.Join(root, cards, words[5])
		if flagsErr != nil || flags&unready != 0 || !heard(card) ||
			slices.ContainsFunc(links, func(link Link) bool { return link.Name == words[5] }) {
			continue
		}
		links = append(links, Link{
			Name: words[5], Index: told(card, "ifindex"),
			Ups: words[1] + "." + told(card, "carrier_up_count"), air: there(card, radio),
		})
	}
	slices.SortStableFunc(links, cablesFirst)

	return links, nil
}

// OnAir says whether a radio is on a network, also on a machine with no IPv6, which Links needs.
func OnAir(root string) bool {
	found, err := os.ReadDir(filepath.Join(root, cards))

	return err == nil && slices.ContainsFunc(found, func(one os.DirEntry) bool {
		card := filepath.Join(root, cards, one.Name())

		return heard(card) && there(card, radio)
	})
}

func cablesFirst(one, other Link) int {
	switch {
	case one.air == other.air:
		return strings.Compare(one.Name, other.Name)
	case one.air:
		return 1
	default:
		return -1
	}
}

// heard says whether a card is one of Ethernet or Wi-Fi that has a network.
func heard(card string) bool {
	return there(card, "device") && told(card, kind) == "1" && told(card, "carrier") == "1"
}

func there(card, what string) bool {
	_, err := os.Stat(filepath.Join(card, what))

	return err == nil
}

func told(card, what string) string {
	content, err := os.ReadFile(filepath.Join(card, what))
	if err != nil {
		return ""
	}

	return strings.TrimSpace(string(content))
}
