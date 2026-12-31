// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:godoclint,maintidx // Test names and fixtures are the executable specification.
package remote

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"
)

const (
	mac     = "02:00:00:00:00:01"
	leased  = `{"local":"192.0.2.2","prefixlen":24,"scope":"global","dynamic":true}`
	made6   = `{"local":"2001:db8:2::7","prefixlen":64,"scope":"global","dynamic":true}`
	private = `{"local":"10.0.0.5","prefixlen":16,"scope":"global"}`
	static4 = `{"local":"198.51.100.7","prefixlen":32,"scope":"global"}`
	static6 = `{"local":"2001:db8:1::7","prefixlen":128,"scope":"global"}`
	both    = static4 + "," + static6
	own6    = `{"local":"fe80::ff:fe00:1","prefixlen":64,"scope":"link"}`

	way4  = `{"dst":"default","gateway":"172.31.1.1","dev":"eth0","flags":["onlink"]}`
	way6  = `{"dst":"default","gateway":"fe80::1","dev":"eth0","metric":1024}`
	fork6 = `{"dst":"default","nexthops":[{"gateway":"fe80::1","dev":"eth0"},` +
		`{"gateway":"fe80::2","dev":"eth0"}]}`
	lease4  = `{"dst":"default","gateway":"172.31.1.1","dev":"eth0","protocol":"dhcp"}`
	router6 = `{"dst":"default","gateway":"fe80::1","dev":"eth0","protocol":"ra"}`
	false4  = `{"dst":"default","gateway":"172.31.1.9","dev":"eth0","protocol":"dhcp"}`
	false6  = `{"dst":"default","gateway":"fe80::9%eth0","dev":"eth0","protocol":"ra"}`
	muted4  = `{"dst":"default","dev":"eth0","protocol":"dhcp"}`
	near    = `{"dst":"198.51.100.0/24","dev":"eth0"}`
	keptAs  = "%s: network() = %v, %v"
	muted   = `{"dst":"default","dev":"eth0"}`
	nowhere = `{"type":"unreachable","dst":"default","dev":"lo"}`

	bothFile = `[Match]
MACAddress=02:00:00:00:00:01

[Network]
DHCP=no
IPv6AcceptRA=no
Address=198.51.100.7/32
Address=2001:db8:1::7/128

[Route]
Gateway=172.31.1.1
GatewayOnLink=yes

[Route]
Gateway=fe80::1
GatewayOnLink=yes

[DHCPv4]
SendHostname=no

[DHCPv6]
SendHostname=no
`

	address4  = "Address=198.51.100.7/32\n"
	address6  = "Address=2001:db8:1::7/128\n"
	inside4   = "Address=10.0.0.5/16\n"
	gateway4  = "[Route]\nGateway=172.31.1.1\nGatewayOnLink=yes\n\n"
	gateway6  = "[Route]\nGateway=fe80::1\nGatewayOnLink=yes\n\n"
	another6  = gateway6 + "[Route]\nGateway=fe80::2\nGatewayOnLink=yes\n\n"
	nobody    = "DHCP=no\nIPv6AcceptRA=no\n"
	everybody = "DHCP=yes\nIPv6AcceptRA=yes\n"
	only4     = "DHCP=ipv4\nIPv6AcceptRA=no\n"
	only6     = "DHCP=ipv6\nIPv6AcceptRA=yes\n"
)

func TestStaticAddressesBecomeAFileOfNetworkd(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		facts, want string
	}{
		"both families": {
			onNetwork(both+","+own6, near+","+way4, way6+","+nowhere), bothFile,
		},
		"a second address, and no IPv6": {
			onNetwork(static4+","+private, way4, ""),
			but(address6, inside4, gateway6, ""),
		},
		"no IPv4":            {onNetwork(static6, "", way6), but(address4, "", gateway4, "")},
		"no way out by IPv6": {onNetwork(both, way4, ""), but(gateway6, "")},
		"two gateways":       {onNetwork(both, way4+","+way4, fork6), but(gateway6, another6)},
		"a zone that writes a line": {strings.NewReplacer(
			"::7", `::7%x\nDNS=192.0.2.9`, "::1", `::1%x\nDNS=192.0.2.9`, mac, "02-00-00-00-00-01",
		).Replace(onNetwork(both, way4, way6)), bothFile},
	} {
		becomes(t, name, test.facts, test.want)
	}
}

func TestTheServerAsksOnlyForWhatTheNetworkGave(t *testing.T) {
	t.Parallel()

	written := strings.NewReplacer(`"dev"`, `"protocol":"static","dev"`)
	elsewhere := `{"dst":"default","gateway":"192.0.2.9","dev":"eth1"},`
	for name, test := range map[string]struct {
		facts, want string
	}{
		"written by hand": {
			onNetwork(both, written.Replace(way4), written.Replace(way6)), bothFile,
		},
		"IPv4 by DHCP": {
			onNetwork(leased+","+static6, lease4, way6),
			but(address4, "", gateway4, "", nobody, only4),
		},
		"IPv4 by DHCP, with a way out by hand": {
			onNetwork(leased+","+static6, way4, way6),
			but(address4, "", gateway4, "", nobody, only4),
		},
		"IPv4 by DHCP, with a way out and no gateway": {
			onNetwork(leased+","+static6, muted4, way6),
			but(address4, "", gateway4, "", nobody, only4),
		},
		"IPv4 by DHCP and by hand, with a way out by hand": {
			onNetwork(leased+","+private, way4, ""),
			but(address4, inside4, address6, "", gateway6, "", nobody, only4),
		},
		"IPv6 by hand, and of a router": {
			onNetwork(both+","+made6, way4, way6), bothFile,
		},
		"IPv6 of a router": {
			onNetwork(static4+","+made6, way4, router6),
			but(address6, "", gateway6, "", nobody, only6),
		},
		"a router, and no address of its family": {
			onNetwork(static4+","+own6, way4, router6), but(address6, "", gateway6, ""),
		},
		"a lease with no end": {onNetwork(both, lease4, way6), but(nobody, only4)},
		"a lease with no end, beside another card": {
			onNetwork(both, elsewhere+lease4, way6), but(nobody, only4),
		},
		"a router whose address has no end": {
			onNetwork(both, way4, router6), but(nobody, only6),
		},
		"two routers": {
			onNetwork(both, way4, strings.Replace(fork6, `"dst"`, `"protocol":"ra","dst"`, 1)),
			but(nobody, only6, gateway6, another6),
		},
		"both given": {
			onNetwork(both, lease4, router6), but(nobody, everybody),
		},
		"by hand, and given by others": {
			onNetwork(both, false4+","+way4, way6+","+false6), bothFile,
		},
	} {
		becomes(t, name, test.facts, test.want)
	}
}

func TestAMachineByDHCPAsksForWhatItHad(t *testing.T) {
	t.Parallel()

	const inner = `addresses=[{"ifname":"docker0","address":"","addr_info":[` + private + `]},`
	for name, test := range map[string]struct{ facts, asks string }{
		"no IPv6 there":     {good, only4},
		"no default route":  {onNetwork(leased, near, ""), only4},
		"a card of its own": {strings.Replace(good, "addresses=[", inner, 1), only4},
		"two families":      {onNetwork(leased+","+made6, lease4, router6), everybody},
		"IPv6 alone":        {onNetwork(made6, "", router6), only6},
	} {
		becomes(t, name, test.facts, but(
			address4, "", address6, "", gateway4, "", gateway6, "", nobody, test.asks,
		))
	}
}

func TestANetworkThatOneFileCannotSayIsRefused(t *testing.T) {
	t.Parallel()

	const second = `{"ifname":"eth1","address":"02:00:00:00:00:02","addr_info":[` + private + `]},`
	const listed = "addresses=["
	ways := way4 + "," + strings.Replace(way4, "eth0", "eth1", 1)
	both, alone := onNetwork(static4, ways, ""), onNetwork(static4, way4, "")
	leases := onNetwork(leased, ways, "")
	other := listed + strings.Replace(second, private, leased, 1)
	for name, test := range map[string]struct {
		want  error
		facts string
	}{
		"two cards": {
			errTwoCards, strings.Replace(both, listed, listed+second, 1),
		},
		"a static card and a lease": {
			errTwoCards, strings.Replace(both, listed, other, 1),
		},
		"two leases":        {errTwoCards, strings.Replace(leases, listed, other, 1)},
		"no address at all": {errNoCard, onNetwork(own6, way4, "")},
		"no gateway":        {errNoGateway, onNetwork(static4, muted, "")},
		"no gateway given": {
			errNoGateway, onNetwork(static4, way4+","+muted4, ""),
		},
		"no way out":                    {errNoGateway, onNetwork(static4, near, nowhere)},
		"no gateway of IPv6":            {errNoGateway, onNetwork(static6, "", muted)},
		"a gateway of the other family": {errNoGateway, onNetwork(static4, way6, "")},
		"no address": {
			errUnread, onNetwork(`{"local":"x
DNS=1","scope":"global"}`, "", ""),
		},
		"too long": {
			errUnread, onNetwork(strings.Replace(static4, "32", "33", 1), way4, ""),
		},
		"no MAC": {errUnread, strings.Replace(alone, mac, `02
DNS=192.0.2.9`, 1)},
		"a longer MAC": {errUnread, strings.Replace(alone, mac, mac+":01:02", 1)},
	} {
		found := parseFacts(test.facts)
		kept, readErr := found.network()
		if kept != nil || !errors.Is(readErr, test.want) || !errors.Is(found.check(), test.want) {
			t.Errorf("%s: network() = %v, %v, want %v", name, kept, readErr, test.want)
		}
	}
}

func TestTheSystemInMemoryMustHoldEachAddress(t *testing.T) {
	t.Parallel()

	const another = "02:00:00:00:00:02"
	all := static4 + "," + static6
	dynamic := strings.ReplaceAll(all, `"global"`, `"global","dynamic":true`)
	kept, readErr := parseFacts(onNetwork(all, way4, way6)).network()
	if readErr != nil {
		t.Fatal(readErr)
	}
	for name, test := range map[string]struct {
		facts string
		want  bool
	}{
		"the same":              {onNetwork(all, way4, way6), true},
		"one more, of a router": {onNetwork(leased+","+all, way4, fork6), true},
		"by DHCP too":           {onNetwork(dynamic, way4, way6), true},
		"IPv4 alone":            {onNetwork(static4, way4, way6), false},
		"IPv6 not there yet": {
			onNetwork(strings.Replace(all, `128,`, `128,"tentative":true,`, 1), way4, way6), false,
		},
		"no gateway there": {onNetwork(all, way4, ""), false},
		"no gateway here":  {onNetwork(all, "", way6), false},
		"another card": {
			strings.Replace(onNetwork(all, way4, way6), mac, another, 1), false,
		},
		"unread": {onNetwork(all, way4, "x"), false},
	} {
		if isOn := kept.isOn(parseFacts(test.facts)); isOn != test.want {
			t.Errorf("%s: isOn() = %t", name, isOn)
		}
	}
}

func TestReachCarriesTheStaticAddresses(t *testing.T) {
	t.Parallel()

	const (
		says6 = "\n  static   2001:db8:1::7/128"
		says  = "\n  static   198.51.100.7/32" + says6 + "\n  gateway  172.31.1.1" +
			"\n  gateway  fe80::1\n  asks     nobody: what is above stays as it is\n"
	)
	fixed := onNetwork(both, way4, way6)
	mixed := onNetwork(leased+","+static6, lease4, way6)
	for name, test := range map[string]struct {
		facts, says, handed string
		again               []string
	}{
		"at once":       {fixed, says, bothFile, []string{fixed}},
		"after a while": {fixed, says, bothFile, []string{onNetwork(static4, way4, ""), "", fixed}},
		"one family by DHCP": {
			mixed,
			says6 + "\n  gateway  fe80::1\n  asks     DHCP for IPv4: its address is a lease\n",
			but(address4, "", gateway4, "", nobody, only4),
			[]string{onNetwork(leased, lease4, ""), mixed},
		},
	} {
		trial := newSite(t)
		trial.facts, trial.again = test.facts, test.again
		reachErr := trial.reach(t)
		if reachErr != nil || trial.handed != test.handed || !slices.Contains(
			trial.calls, "cpio .extra .extra/system_credentials"+
				" .extra/system_credentials/ssh.identity.cred"+
				" .extra/system_credentials/network.network.50-provider.cred ",
		) {
			t.Errorf(told, name, reachErr, trial.calls)
		}
		if !strings.Contains(strings.Join(trial.said, "\n"), test.says) {
			t.Errorf("%s: it says %q", name, trial.said)
		}
	}
}

func TestWhatTheServerAsksAndLeavesIsSaid(t *testing.T) {
	t.Parallel()

	const (
		asks4 = "asks     DHCP for IPv4: its address is a lease"
		asks6 = "asks     DHCP and the routers for IPv6: they gave its address"
		none  = "asks     nobody: what is above stays as it is"
	)
	for name, test := range map[string]struct {
		facts string
		want  []string
	}{
		"nothing": {
			onNetwork(static4+","+static6, way4+","+lease4, way6+","+router6), []string{none},
		},
		"an address of others": {
			onNetwork(static4+","+static6+","+made6, way4, way6), []string{
				"leaves   2001:db8:2::7/64: the network gave it, and the server will not ask", none,
			},
		},
		"a lease beside an address by hand": {
			onNetwork(leased+","+private, false4+","+way4, ""), []string{asks4},
		},
		"the ways of others": {
			onNetwork(static4+","+static6, false4+","+way4, way6+","+false6+","+false6), []string{
				"leaves   172.31.1.9: DHCP gave it, beside a gateway by hand",
				"leaves   fe80::9: a router gave it, beside a gateway by hand",
				none,
			},
		},
		"IPv4":      {onNetwork(leased+","+static6, lease4, way6), []string{asks4}},
		"IPv6":      {onNetwork(static4+","+made6, way4, router6), []string{asks6}},
		"both":      {onNetwork(static4+","+static6, lease4, router6), []string{asks4, asks6}},
		"no static": {good, []string{asks4}},
	} {
		kept, readErr := parseFacts(test.facts).network()
		said := slices.DeleteFunc(kept.told(), func(line string) bool {
			return strings.HasPrefix(line, "static") || strings.HasPrefix(line, "gateway")
		})
		if readErr != nil || !slices.Equal(said, test.want) {
			t.Errorf("%s: it says %q, %v, want %q", name, said, readErr, test.want)
		}
	}
}

func TestReachStopsWhenTheSystemInMemoryLacksAnAddress(t *testing.T) {
	t.Parallel()

	trial := newSite(t)
	trial.facts = onNetwork(static4+","+static6, way4, way6)
	trial.again = []string{onNetwork(static4, way4, "")}
	reachErr := trial.reach(t)
	if !errors.Is(reachErr, errUnsettled) || trial.lasted != 32*time.Second ||
		strings.Contains(strings.Join(trial.said, ""), "The system in memory runs") ||
		!strings.Contains(strings.Join(trial.calls, ""), restart) {
		t.Errorf(told, "no IPv6", reachErr, trial.lasted)
	}
}

// but is the file of both families with these changes: each text, then what takes its place.
func but(changes ...string) string {
	return strings.NewReplacer(changes...).Replace(bothFile)
}

func becomes(t *testing.T, name, facts, want string) {
	t.Helper()

	kept, readErr := parseFacts(facts).network()
	if readErr != nil || kept == nil {
		t.Errorf(keptAs, name, kept, readErr)
	} else if made := kept.file(); made != want {
		t.Errorf("%s: the file is\n%s\nwant\n%s", name, made, want)
	}
}

// onNetwork is a good machine whose card eth0 has these addresses, with these routes.
func onNetwork(addresses, routes, routes6 string) string {
	return strings.NewReplacer(
		leased, addresses, "\nroutes=[", "\nroutes=["+routes+"]\nold=[",
		"\nroutes6=[]", "\nroutes6=["+routes6+"]",
	).Replace(good)
}
