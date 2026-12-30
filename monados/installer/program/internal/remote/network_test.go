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
	private = `{"local":"10.0.0.5","prefixlen":16,"scope":"global"}`
	static4 = `{"local":"198.51.100.7","prefixlen":32,"scope":"global"}`
	static6 = `{"local":"2001:db8:1::7","prefixlen":128,"scope":"global"}`
	own6    = `{"local":"fe80::ff:fe00:1","prefixlen":64,"scope":"link"}`

	way4  = `{"dst":"default","gateway":"172.31.1.1","dev":"eth0","flags":["onlink"]}`
	way6  = `{"dst":"default","gateway":"fe80::1","dev":"eth0","metric":1024}`
	fork6 = `{"dst":"default","nexthops":[{"gateway":"fe80::1","dev":"eth0"},` +
		`{"gateway":"fe80::2","dev":"eth0"}]}`
	near    = `{"dst":"198.51.100.0/24","dev":"eth0"}`
	keptAs  = "%s: network() = %v, %v"
	muted   = `{"dst":"default","dev":"eth0"}`
	nowhere = `{"type":"unreachable","dst":"default","dev":"lo"}`

	bothFile = `[Match]
MACAddress=02:00:00:00:00:01

[Network]
DHCP=yes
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
)

func TestStaticAddressesBecomeAFileOfNetworkd(t *testing.T) {
	t.Parallel()

	const only6 = "Address=198.51.100.7/32\n"
	for name, test := range map[string]struct {
		facts, want string
	}{
		"both families": {
			onNetwork(static4+","+static6+","+own6, near+","+way4, way6+","+nowhere), bothFile,
		},
		"IPv4 by DHCP": {
			onNetwork(leased+","+static6, way4, way6), strings.Replace(strings.Replace(
				bothFile, only6, "", 1,
			), "[Route]\nGateway=172.31.1.1\nGatewayOnLink=yes\n\n", "", 1),
		},
		"a second address, and no IPv6": {
			onNetwork(static4+","+private, way4, ""), strings.Replace(strings.Replace(
				bothFile, "Address=2001:db8:1::7/128", "Address=10.0.0.5/16", 1,
			), "[Route]\nGateway=fe80::1\nGatewayOnLink=yes\n\n", "", 1),
		},
		"two gateways": {onNetwork(static4+","+static6, way4+","+way4, fork6), strings.Replace(
			bothFile, "[DHCPv4]", "[Route]\nGateway=fe80::2\nGatewayOnLink=yes\n\n[DHCPv4]", 1,
		)},
		"a zone that writes a line": {strings.NewReplacer(
			"::7", `::7%x\nDNS=192.0.2.9`, "::1", `::1%x\nDNS=192.0.2.9`, mac, "02-00-00-00-00-01",
		).Replace(onNetwork(static4+","+static6, way4, way6)), bothFile},
	} {
		kept, readErr := parseFacts(test.facts).network()
		if readErr != nil || kept == nil {
			t.Errorf(keptAs, name, kept, readErr)

			continue
		}
		if made := kept.file(); made != test.want {
			t.Errorf("%s: the file is\n%s\nwant\n%s", name, made, test.want)
		}
	}
}

func TestAMachineByDHCPKeepsNoAddress(t *testing.T) {
	t.Parallel()

	inside := strings.Replace(good, `[{"ifname":"lo"`,
		`[{"ifname":"docker0","address":"","addr_info":[`+private+`]},{"ifname":"lo"`, 1)
	for name, facts := range map[string]string{
		"both by DHCP": good, "a card of its own": inside,
	} {
		if kept, readErr := parseFacts(facts).network(); kept != nil || readErr != nil {
			t.Errorf(keptAs, name, kept, readErr)
		}
	}
}

func TestANetworkThatOneFileCannotSayIsRefused(t *testing.T) {
	t.Parallel()

	const second = `{"ifname":"eth1","address":"02:00:00:00:00:02","addr_info":[` + private + `]},`
	ways := way4 + "," + strings.Replace(way4, "eth0", "eth1", 1)
	both, alone := onNetwork(static4, ways, ""), onNetwork(static4, way4, "")
	for name, test := range map[string]struct {
		want  error
		facts string
	}{
		"two cards": {
			errTwoCards, strings.Replace(both, "addresses=[", "addresses=["+second, 1),
		},
		"no gateway":                    {errNoGateway, onNetwork(static4, muted, "")},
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

	both := onNetwork(static4+","+static6, way4, way6)
	for name, again := range map[string][]string{
		"at once": {both}, "after a while": {onNetwork(static4, way4, ""), "", both},
	} {
		trial := newSite(t)
		trial.facts, trial.again = both, again
		reachErr := trial.reach(t)
		if reachErr != nil || trial.handed != bothFile || !slices.Contains(
			trial.calls, "cpio .extra .extra/system_credentials"+
				" .extra/system_credentials/ssh.identity.cred"+
				" .extra/system_credentials/network.network.50-provider.cred ",
		) {
			t.Errorf(told, name, reachErr, trial.calls)
		}
		if !strings.Contains(strings.Join(trial.said, ""), "\n  static   198.51.100.7/32"+
			"\n  static   2001:db8:1::7/128\n  gateway  172.31.1.1\n  gateway  fe80::1") {
			t.Errorf("%s: it says %q", name, trial.said)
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

// onNetwork is a good machine whose card eth0 has these addresses, with these routes.
func onNetwork(addresses, routes, routes6 string) string {
	return strings.NewReplacer(
		leased, addresses, "\nroutes=[", "\nroutes=["+routes+"]\nold=[",
		"\nroutes6=[]", "\nroutes6=["+routes6+"]",
	).Replace(good)
}
