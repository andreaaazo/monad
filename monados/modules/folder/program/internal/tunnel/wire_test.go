// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,gosec,maintidx,testpackage // The programs are stand-ins, their words fixtures.
package tunnel

import (
	"context"
	"maps"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/trial"
)

const (
	address = "fd6d:6f6e:6164:0:a19a:414:8d8e:e0d9"
	dump    = "cHJpdmF0ZQ==	" + bed + "	51820	off\n" +
		lap + "	(none)	[fe80::15:1aff:fe70:ab1b%eth0]:51820	fd6d::1/128" +
		"	1798748558	236	356	off\n" +
		bed + "	(none)	[ff02::1%eth0]:51820	fd6d::2/128	0	0	148	off\n" +
		"bmV3	(none)	(none)	fd6d::3/128	0	0	0	off\n"
)

// TestEachKeyHasItsAddress is the address by which every device finds the same one.
func TestEachKeyHasItsAddress(t *testing.T) {
	t.Parallel()

	for public, want := range map[string]string{
		bed: "fd6d:6f6e:6164:0:9563:d123:7fba:f0bb", lap: address,
	} {
		if found := wire().Address(public).String(); found != want {
			t.Errorf("%s is at %s, not at %s", public, found, want)
		}
	}
}

// TestTellsTheKernel is each word that ip and wg get.
//
//nolint:paralleltest // It sets PATH.
func TestTellsTheKernel(t *testing.T) {
	said := stand(t, "case \"$1\" in pubkey) read -r key; echo \"$key\" ;; esac")
	one, folder := wire(), t.TempDir()
	key := filepath.Join(folder, "key")
	trial.Fill(t, folder, map[string]string{"key": lap + "\n"})
	for _, err := range []error{
		one.Make(t.Context(), folder, key), one.add(t.Context(), lap),
		one.turn(t.Context(), lap, "eth0"), one.knock(t.Context(), lap),
		one.turn(t.Context(), lap, ""), one.drop(t.Context(), lap),
	} {
		if err != nil {
			t.Fatal(err)
		}
	}
	want := "wg pubkey\n" +
		"ip link add name monad-folder type wireguard\n" +
		"ip address flush dev monad-folder\n" +
		"ip address add " + address + "/64 dev monad-folder\n" +
		"ip link set dev monad-folder up\n" +
		"wg set monad-folder listen-port 51820 private-key " + key + "\n" +
		"wg set monad-folder peer " + lap + " allowed-ips " + address + "/128\n" +
		"wg set monad-folder peer " + lap + " endpoint [ff02::1%eth0]:51820\n" +
		"wg set monad-folder peer " + lap + " persistent-keepalive 25\n" +
		"wg set monad-folder peer " + lap + " persistent-keepalive 0\n" +
		"wg set monad-folder peer " + lap + " endpoint [::1]:9\n" +
		"wg set monad-folder peer " + lap + " remove\n"
	if words := said(); words != want {
		t.Fatalf("it says\n%s\nand not\n%s", words, want)
	}
}

// TestMakesTheTunnelOnceAndWhole is one that is there, then one that the kernel refuses.
//
//nolint:paralleltest // It sets PATH.
func TestMakesTheTunnelOnceAndWhole(t *testing.T) {
	said := stand(t, "[ \"$*\" != 'link set dev monad-folder up' ] || exit 1")
	one, folder := wire(), t.TempDir()
	key := filepath.Join(folder, "key")
	trial.Fill(t, folder, map[string]string{"key": lap, "sys/class/net/eth0/type": ""})
	if err := one.Make(t.Context(), folder, key); err == nil ||
		!strings.HasSuffix(said(), "\nip link delete dev monad-folder\n") {
		t.Fatalf("half a tunnel stays: %v, after\n%s", err, said())
	}
	trial.Fill(t, folder, map[string]string{"sys/class/net/monad-folder/type": ""})
	const asks = "wg pubkey\nwg show monad-folder public-key\n"
	whole := asks + "ip address flush dev monad-folder\n" +
		"ip address add " + address + "/64 dev monad-folder\n" +
		"ip link set dev monad-folder up\n" +
		"wg set monad-folder listen-port 51820 private-key " + key + "\n"
	for now, want := range map[string]string{lap: asks, bed: whole, "(none)": whole} {
		said = stand(t, "case \"$1\" in pubkey) read -r key; echo \"$key\" ;; show) echo '"+now+
			"' ;; esac")
		if err := one.Make(t.Context(), folder, key); err != nil || said() != want {
			t.Fatalf("with the key %s there it tells\n%s\nand not\n%s: %v", now, said(), want, err)
		}
	}
}

// TestAStopLeavesNoHalfTunnel is a machine that turns off as the tunnel is made.
//
//nolint:paralleltest // It sets PATH.
func TestAStopLeavesNoHalfTunnel(t *testing.T) {
	said := stand(t, "[ \"$*\" != 'link set dev monad-folder up' ] || while :; do :; done")
	folder := t.TempDir()
	trial.Fill(t, folder, map[string]string{"key": lap})
	ctx, stop := context.WithTimeout(t.Context(), time.Second)
	defer stop()

	if err := wire().Make(ctx, folder, filepath.Join(folder, "key")); err == nil ||
		!strings.HasSuffix(said(), "\nip link delete dev monad-folder\n") {
		t.Fatalf("half a tunnel stays: %v, after\n%s", err, said())
	}
}

// TestReadsWhoTheKernelHears is where each device last answered from.
//
//nolint:paralleltest // It sets PATH.
func TestReadsWhoTheKernelHears(t *testing.T) {
	stand(t, "printf %s '"+dump+"'")
	known, err := wire().peers(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]peer{
		"bmV3": {}, bed: {sent: 148},
		lap: {
			at: "fe80::15:1aff:fe70:ab1b", heard: time.Unix(1798748558, 0), link: "eth0",
			sent: 356,
		},
	}
	if !maps.Equal(known, want) {
		t.Fatalf("it reads %+v", known)
	}
}

// TestSaysWhatTheKernelRefuses is a tunnel that cannot be.
//
//nolint:paralleltest // It sets PATH.
func TestSaysWhatTheKernelRefuses(t *testing.T) {
	stand(t, "echo 'Unable to access interface: No such device' >&2; exit 1")
	folder := t.TempDir()
	err := Call(t.Context(), wire(), nil, []string{lap}, filepath.Join(folder, "called"))
	if err == nil || !strings.Contains(err.Error(), "No such device") {
		t.Fatalf("it says %v", err)
	}
	if err = wire().Make(t.Context(), folder, filepath.Join(folder, "none")); err == nil {
		t.Fatal("with no key it goes on")
	}
}

// stand puts a story in the place of ip and wg, and gives the words that they got.
func stand(t *testing.T, story string) (said func() string) {
	t.Helper()

	log := filepath.Join(t.TempDir(), "log")
	for _, name := range []string{"ip", "nft", "wg"} {
		file := trial.Stand(t, name, "../trial/testdata/stand",
			"echo \"${0##*/} $*\" >>"+log+"\n"+story+"\n")
		t.Setenv("PATH", filepath.Dir(file)+":"+os.Getenv("PATH"))
	}

	return func() string {
		content, err := os.ReadFile(log)
		if err != nil {
			t.Fatal(err)
		}

		return string(content)
	}
}

func wire() *Wire {
	return &Wire{
		Interface: "monad-folder", Network: netip.MustParsePrefix("fd6d:6f6e:6164::/64"),
		Port: 51820,
	}
}
