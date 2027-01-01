// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:cyclop,goconst,maintidx // Names and fixtures are the specification.
package tunnel_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/trial"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/tunnel"
)

const addresses = `00000000000000000000000000000001 01 80 10 80       lo
fe800000000000000000000000000001 02 40 20 80     eth0
fd000000000000000000000000000001 02 40 00 80     eth0
fe800000000000000000000000000009 02 40 20 80     eth0
fe800000000000000000000000000002 03 40 20 c0     eth1
fe800000000000000000000000000003 04 40 20 88     eth2
fe800000000000000000000000000004 05 40 20 80     eth3
fe800000000000000000000000000005 06 40 20 80  docker0
fe800000000000000000000000000006 07 40 20 80    wwan0
fe800000000000000000000000000007 08 40 20 80    wlan0
fe800000000000000000000000000008 09 40 20 80    zlan0
`

// TestNamesTheCardsWithANetwork leaves out who has no address yet or a double one, no
// cable, no card or no neighbors, and puts the cables first.
func TestNamesTheCardsWithANetwork(t *testing.T) {
	t.Parallel()

	files := map[string]string{"proc/net/if_inet6": addresses}
	for card, holds := range map[string]string{
		"docker0": "carrier=1 type=1",
		"eth0":    "carrier=1 carrier_up_count=4 device/vendor= type=1",
		"eth1":    "carrier=1 device/vendor= type=1",
		"eth2":    "carrier=1 device/vendor= type=1",
		"eth3":    "carrier=0 device/vendor= type=1",
		"wlan0":   "carrier=1 carrier_up_count=2 device/vendor= phy80211/name=phy0 type=1",
		"wwan0":   "carrier=1 device/vendor= type=519",
		"zlan0":   "carrier=1 carrier_up_count=1 device/vendor= type=1",
	} {
		for held := range strings.FieldsSeq(holds) {
			file, content, _ := strings.Cut(held, "=")
			files["sys/class/net/"+card+"/"+file] = content + "\n"
		}
	}
	root := t.TempDir()
	trial.Fill(t, root, files)
	links, err := tunnel.Links(root)
	if err != nil {
		t.Fatal(err)
	}

	found := make([]string, 0, len(links))
	for _, link := range links {
		found = append(found, link.Name+" "+link.Ups)
	}
	if !slices.Equal(found, []string{"eth0 02.4", "zlan0 09.1", "wlan0 08.2"}) {
		t.Fatalf("it finds %s", found)
	}
	if _, err = tunnel.Links(t.TempDir()); err == nil {
		t.Fatal("with no list of addresses it says nothing")
	}
}
