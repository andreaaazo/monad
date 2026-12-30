// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Each fact is read by one explicit function; check names the network.
package remote

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"slices"
	"strings"
	"time"
)

const networkFormat = `[Match]
MACAddress=%s

[Network]
DHCP=yes
%s%s
[DHCPv4]
SendHostname=no

[DHCPv6]
SendHostname=no
`

const settles = 30 * time.Second

var (
	errNoGateway = errors.New("it has a static address, and no default route with a gateway of " +
		"the same family")
	errTwoCards = errors.New("two of its network cards have a static address and a default " +
		"route: only one is supported")
	errUnsettled = errors.New("the system in memory lacks a static address or a gateway that " +
		"its Linux had, so the machine restarts, and its Linux comes back; its disks are " +
		"untouched. If it does not, restart it from the page of the provider")
)

// card is a network card, as ip tells it, with the gateways of its default routes: those of IPv4,
// then those of IPv6. One that names none is not valid.
type card struct {
	Name  string `json:"ifname"`
	MAC   string `json:"address"`
	Holds []held `json:"addr_info"` //nolint:tagliatelle // It is the name that ip gives.
	ways  [2][]netip.Addr
}

type held struct {
	Address   netip.Addr `json:"local"`
	Scope     string     `json:"scope"`
	Length    int        `json:"prefixlen"`
	IsDynamic bool       `json:"dynamic"`
	IsPending bool       `json:"tentative"`
}

// route is a route, as ip tells it: one with several gateways names them in its hops, and one that
// leads nowhere has a kind.
type route struct {
	Kind    string     `json:"type"`
	To      string     `json:"dst"`
	Card    string     `json:"dev"`
	Gateway netip.Addr `json:"gateway"`
	Hops    []route    `json:"nexthops"`
}

type routes []route

// network is what a server keeps of the network of its provider: one card, its static addresses,
// and the gateways of their families.
type network struct {
	mac       string
	addresses []netip.Prefix
	gateways  []netip.Addr
}

func hasAll[T comparable](all, wanted []T) bool {
	return !slices.ContainsFunc(wanted, func(one T) bool { return !slices.Contains(all, one) })
}

func (all routes) gateways(card string) []netip.Addr {
	var found []netip.Addr
	for _, one := range all {
		if one.To != "default" || one.Kind != "" {
			continue
		}
		for _, hop := range append(one.Hops, one) {
			gateway := hop.Gateway.WithZone("")
			if hop.Card == card && !slices.Contains(found, gateway) {
				found = append(found, gateway)
			}
		}
	}

	return found
}

// cards reads the network cards. What the machine writes is parsed, never copied.
func (read facts) cards() ([]card, error) {
	var (
		cards    []card
		ip4, ip6 routes
	)
	if errors.Join(
		json.Unmarshal([]byte(read.one("addresses")), &cards),
		json.Unmarshal([]byte(read.one("routes")), &ip4),
		json.Unmarshal([]byte(read.one("routes6")), &ip6),
	) != nil {
		return nil, errUnread
	}
	for place := range cards {
		name := cards[place].Name
		cards[place].ways = [2][]netip.Addr{ip4.gateways(name), ip6.gateways(name)}
	}

	return cards, nil
}

// network returns what the server keeps, or nil when DHCP gives every address of the card with
// its default route.
func (read facts) network() (*network, error) {
	cards, readErr := read.cards()
	if readErr != nil {
		return nil, readErr
	}
	isOut := func(one card) bool { return len(one.ways[0])+len(one.ways[1]) != 0 }
	hasWay := slices.ContainsFunc(cards, isOut)
	cards = slices.DeleteFunc(cards, func(one card) bool {
		return hasWay && !isOut(one) || len(one.static(0))+len(one.static(1)) == 0
	})
	switch {
	case len(cards) == 0:
		return nil, nil //nolint:nilnil // No network to keep is an answer, not a failure.
	case !hasWay:
		return nil, errNoGateway
	case len(cards) == 1:
		return cards[0].keep()
	default:
		return nil, errTwoCards
	}
}

func (one *held) prefix() netip.Prefix {
	return netip.PrefixFrom(one.Address, one.Length)
}

func (found *card) keep() (*network, error) {
	mac, readErr := net.ParseMAC(found.MAC)
	if readErr != nil || len(mac) != 6 {
		return nil, errUnread
	}
	kept := &network{mac: mac.String()}
	for family, gateways := range found.ways {
		static := found.static(family)
		if slices.ContainsFunc(static, func(one netip.Prefix) bool { return !one.IsValid() }) {
			return nil, errUnread
		}
		if len(static) == 0 {
			continue
		}
		if slices.ContainsFunc(gateways, func(one netip.Addr) bool {
			return !one.IsValid() || one.Is4() != (family == 0)
		}) {
			return nil, errNoGateway
		}
		kept.addresses = append(kept.addresses, static...)
		kept.gateways = append(kept.gateways, gateways...)
	}

	return kept, nil
}

// static returns the addresses of a family that the Internet reaches and that DHCP did not give.
func (found *card) static(family int) []netip.Prefix {
	var static []netip.Prefix
	for _, one := range found.Holds {
		if one.Scope == "global" && !one.IsDynamic && one.Address.Is4() == (family == 0) {
			static = append(static, one.prefix())
		}
	}

	return static
}

// file is what systemd-networkd reads. It asks DHCP too, for the family that has no static
// address, and for a lease without an end, which looks like one.
func (kept *network) file() string {
	addresses := make([]string, 0, len(kept.addresses))
	gateways := make([]string, 0, len(kept.gateways))
	for _, address := range kept.addresses {
		addresses = append(addresses, "Address="+address.String()+"\n")
	}
	for _, gateway := range kept.gateways {
		gateways = append(
			gateways, "\n[Route]\nGateway="+gateway.String()+"\nGatewayOnLink=yes\n",
		)
	}

	return fmt.Sprintf(
		networkFormat, kept.mac, strings.Join(addresses, ""), strings.Join(gateways, ""),
	)
}

// isOn tells whether a machine has each address and gateway on that card, by DHCP too. One that
// another machine may have is not there yet, or never.
func (kept *network) isOn(read facts) bool {
	cards, readErr := read.cards()

	return readErr == nil && slices.ContainsFunc(cards, func(found card) bool {
		all := make([]netip.Prefix, 0, len(found.Holds))
		for _, one := range found.Holds {
			if !one.IsPending {
				all = append(all, one.prefix())
			}
		}

		return found.MAC == kept.mac && hasAll(all, kept.addresses) &&
			hasAll(slices.Concat(found.ways[0], found.ways[1]), kept.gateways)
	})
}

// settle waits until the system in memory has each static address: the PC enters by one family,
// which says nothing of the other.
func (kept *network) settle(ctx context.Context, memory *machine) error {
	waiting, stop := context.WithTimeout(ctx, settles)
	defer stop()
	for {
		found, readErr := memory.look(waiting)
		if kept.isOn(found) {
			return nil
		}
		select {
		case <-waiting.Done():
			return errors.Join(errUnsettled, readErr)
		case <-time.After(pause):
		}
	}
}

// told gives the lines that the person compares with the page of the provider.
func (kept *network) told() []string {
	if kept == nil {
		return []string{"static   none: DHCP gives its addresses"}
	}
	lines := make([]string, 0, len(kept.addresses)+len(kept.gateways))
	for _, address := range kept.addresses {
		lines = append(lines, "static   "+address.String())
	}
	for _, gateway := range kept.gateways {
		lines = append(lines, "gateway  "+gateway.String())
	}

	return lines
}
