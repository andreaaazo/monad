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
DHCP=%s
IPv6AcceptRA=%s
%s%s
[DHCPv4]
SendHostname=no

[DHCPv6]
SendHostname=no
`

const (
	settles = 30 * time.Second

	ofDHCP   = "dhcp"
	ofRouter = "ra"

	asked   = "yes"
	unasked = "no"
)

var (
	errNoGateway = errors.New("it has a static address, and no default route with a gateway of " +
		"the same family")
	errNoCard   = errors.New("none of its network cards has an address and a default route")
	errTwoCards = errors.New("two of its network cards have an address and a default route, and " +
		"a server here has one: leave it one on the page of the provider, and run this again")
	errUnsettled = errors.New("the system in memory lacks the network card, a static address or " +
		"a gateway that its Linux had, so the machine restarts, and its Linux comes back; its " +
		"disks are untouched. If it does not, restart it from the page of the provider")
)

// card is a network card, as ip tells it, with its default routes: those of IPv4, then those of
// IPv6.
type card struct {
	Name  string `json:"ifname"`
	MAC   string `json:"address"`
	Holds []held `json:"addr_info"` //nolint:tagliatelle // It is the name that ip gives.
	ways  [2]ways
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
	Origin  string     `json:"protocol"`
	To      string     `json:"dst"`
	Card    string     `json:"dev"`
	Gateway netip.Addr `json:"gateway"`
	Hops    []route    `json:"nexthops"`
}

type routes []route

// way is a default route of a card: its gateway, and who wrote it.
type way struct {
	gateway netip.Addr
	origin  string
}

type ways []way

func (one way) isGiven() bool {
	return one.origin == ofDHCP || one.origin == ofRouter
}

// chosen returns the ways by hand, or with none all of them: beside one by hand, those that DHCP or
// a router gave may come from another machine of that network.
func (all ways) chosen() ways {
	if byHand := slices.DeleteFunc(slices.Clone(all), way.isGiven); len(byHand) != 0 {
		return byHand
	}

	return all
}

func (all ways) gateways() []netip.Addr {
	var found []netip.Addr
	for _, one := range all {
		if !slices.Contains(found, one.gateway) {
			found = append(found, one.gateway)
		}
	}

	return found
}

// network is what a server keeps of the network of its provider: one card, its static addresses,
// the gateways of their families, what it leaves out and why, and which family, IPv4 then IPv6, it
// still asks the network for.
type network struct {
	mac       string
	addresses []netip.Prefix
	gateways  []netip.Addr
	leaves    []string
	asks      [2]bool
}

func hasAll[T comparable](all, wanted []T) bool {
	return !slices.ContainsFunc(wanted, func(one T) bool { return !slices.Contains(all, one) })
}

// ways returns the default routes of a card.
func (all routes) ways(card string) ways {
	var found ways
	for _, one := range all {
		if one.To != "default" || one.Kind != "" {
			continue
		}
		for _, hop := range append(one.Hops, one) {
			if hop.Card == card {
				found = append(found, way{hop.Gateway.WithZone(""), one.Origin})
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
		cards[place].ways = [2]ways{ip4.ways(name), ip6.ways(name)}
	}

	return cards, nil
}

// network returns what the server keeps of its one card with an address and a default route. With
// no route anywhere, as some leases leave it, of its one card with an address.
func (read facts) network() (*network, error) {
	cards, readErr := read.cards()
	if readErr != nil {
		return nil, readErr
	}
	isStatic := func(one card) bool { return len(one.static(0))+len(one.static(1)) != 0 }
	cards = slices.DeleteFunc(cards, func(one card) bool {
		return !isStatic(one) && !one.isLeased(0) && !one.isLeased(1)
	})
	found := slices.DeleteFunc(slices.Clone(cards), func(one card) bool {
		return len(one.ways[0])+len(one.ways[1]) == 0
	})
	if len(found) == 0 {
		found = cards
		if slices.ContainsFunc(cards, isStatic) {
			return nil, errNoGateway
		}
	}
	switch len(found) {
	case 0:
		return nil, errNoCard
	case 1:
		return found[0].keep()
	default:
		return nil, errTwoCards
	}
}

func (one *held) isGlobal(family int) bool {
	return one.Scope == "global" && one.Address.Is4() == (family == 0)
}

func (one *held) prefix() netip.Prefix {
	return netip.PrefixFrom(one.Address, one.Length)
}

// asks tells whether the network gave a family: a lease, which only who asks for it has; an address
// of IPv6 that ends and none by hand, since a router gives one to who asks nothing; or an address
// that does not say it, with no way out by hand. A family with no address asks nobody.
func (found *card) asks(family int) bool {
	hasStatic := len(found.static(family)) != 0

	return found.isLeased(family) && (family == 0 || !hasStatic) ||
		hasStatic && slices.ContainsFunc(found.ways[family].chosen(), way.isGiven)
}

func (found *card) isLeased(family int) bool {
	return slices.ContainsFunc(found.Holds, func(one held) bool {
		return one.isGlobal(family) && one.IsDynamic
	})
}

func (found *card) keep() (*network, error) {
	mac, readErr := net.ParseMAC(found.MAC)
	if readErr != nil || len(mac) != 6 {
		return nil, errUnread
	}
	kept := &network{mac: mac.String()}
	for family := range found.ways {
		if keepErr := kept.take(found, family); keepErr != nil {
			return nil, keepErr
		}
	}

	return kept, nil
}

// static returns the addresses of a family that the Internet reaches and that DHCP did not give.
func (found *card) static(family int) []netip.Prefix {
	var static []netip.Prefix
	for _, one := range found.Holds {
		if one.isGlobal(family) && !one.IsDynamic {
			static = append(static, one.prefix())
		}
	}

	return static
}

// file is what systemd-networkd reads. It asks for the families that the network gave, and no
// other: on a network shared with others, who answers first could take the server off the Internet.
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

	dhcp := map[[2]bool]string{
		{false, false}: unasked, {true, false}: "ipv4", {false, true}: "ipv6", {true, true}: asked,
	}
	routers := map[bool]string{false: unasked, true: asked}

	return fmt.Sprintf(
		networkFormat, kept.mac, dhcp[kept.asks], routers[kept.asks[1]],
		strings.Join(addresses, ""), strings.Join(gateways, ""),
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
			hasAll(slices.Concat(found.ways[0], found.ways[1]).gateways(), kept.gateways)
	})
}

// leave names what the network gave of a family, and the server will not have, since it does not
// ask: it may be what the owner needs.
func (kept *network) leave(found *card, family int) {
	if kept.asks[family] {
		return
	}
	var left []string
	for _, one := range found.ways[family] {
		if !slices.Contains(kept.gateways, one.gateway) {
			from := map[string]string{ofDHCP: "DHCP", ofRouter: "a router"}[one.origin]
			left = append(
				left, one.gateway.String()+": "+from+" gave it, beside a gateway by hand",
			)
		}
	}
	for _, one := range found.Holds {
		if one.isGlobal(family) && one.IsDynamic {
			left = append(
				left, one.prefix().String()+": the network gave it, and the server will not ask",
			)
		}
	}
	kept.leaves = append(kept.leaves, slices.Compact(left)...)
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

// take adds a family of a card to what the server keeps.
func (kept *network) take(found *card, family int) error {
	static, all := found.static(family), found.ways[family]
	kept.asks[family] = found.asks(family)
	switch {
	case slices.ContainsFunc(static, func(one netip.Prefix) bool { return !one.IsValid() }):
		return errUnread
	case len(static) == 0:
		return nil
	case slices.ContainsFunc(all, func(one way) bool {
		return !one.gateway.IsValid() || one.gateway.Is4() != (family == 0)
	}):
		return errNoGateway
	}
	kept.addresses = append(kept.addresses, static...)
	kept.gateways = append(kept.gateways, all.chosen().gateways()...)
	kept.leave(found, family)

	return nil
}

// told gives the lines that the person compares with the page of the provider.
func (kept *network) told() []string {
	lines := make([]string, 0)
	if len(kept.addresses) == 0 {
		lines = append(lines, "static   none")
	}
	for _, address := range kept.addresses {
		lines = append(lines, "static   "+address.String())
	}
	for _, gateway := range kept.gateways {
		lines = append(lines, "gateway  "+gateway.String())
	}
	for _, one := range kept.leaves {
		lines = append(lines, "leaves   "+one)
	}
	for family, from := range []string{
		"DHCP for IPv4: its address is a lease",
		"DHCP and the routers for IPv6: they gave its address",
	} {
		if kept.asks[family] {
			lines = append(lines, "asks     "+from)
		}
	}
	if kept.asks == [2]bool{} {
		lines = append(lines, "asks     nobody: what is above stays as it is")
	}

	return lines
}
