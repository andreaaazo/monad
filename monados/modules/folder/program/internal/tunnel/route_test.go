// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx // Fixtures are the specification.
package tunnel_test

import (
	"fmt"
	"testing"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/trial"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/tunnel"
)

const (
	nowhere = "00000000000000000000000000000000"
	fourth  = `Iface	Destination	Gateway	Flags
wlan0	00000000	0101A8C0	0003	0	0	600	00000000	0	0	0
wlan0	0001A8C0	00000000	0001	0	0	600	00FFFFFF	0	0	0
wg0	0000080A	00000000	0001	0	0	0	0000FFFF	0	0	0
lo	0000090A	00000000	0201	0	0	0	0000FFFF	0	0	0
wg0	0000
wlan0	0000000A	0101A8C0	0003	0	0	600	000000FF	0	0	0
wg0	00000000	00000000	0001	0	0	0	00000080	0	0	0
wg0	00000080	00000000	0001	0	0	0	00000080	0	0	0
wg0	0000080A	00000000	0001
`
	sixth = `fd123456000000000000000000000000 40 ` + nowhere + ` 00 ` + nowhere + ` 0 1 0 1 wlan0
` + nowhere + ` 00 ` + nowhere + ` 00 ` + nowhere + ` 0 1 0 3 wlan0
fd990000000000000000000000000000 40 ` + nowhere + ` 00 ` + nowhere + ` 0 1 0 200200 lo
`
)

// TestKnowsItsNetworks is what a laptop at home has, with a tunnel of its own: the way out that
// leads anywhere is none, nor a route that leads nowhere.
func TestKnowsItsNetworks(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	if len(tunnel.Networks(root)) > 0 {
		t.Error("with no list it finds some")
	}
	trial.Fill(t, root, map[string]string{
		"proc/net/route": fourth, "proc/net/ipv6_route": sixth,
	})
	want := "[192.168.1.0/24 10.8.0.0/16 fd12:3456::/64]"
	if found := fmt.Sprint(tunnel.Networks(root)); found != want {
		t.Errorf("its networks are %s", found)
	}
}
