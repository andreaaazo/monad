// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:gosec,maintidx,wrapcheck // The programs are the pinned ones, and name themselves.
package tunnel

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"net/netip"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/command"
)

const (
	adds      = "add"
	allowed   = "allowed-ips"
	behind    = "dev"
	card      = "link"
	endpoint  = "endpoint"
	everyone  = "[ff02::1%%%s]:%d"
	keepalive = "persistent-keepalive"
	nowhere   = "[::1]:9"
	remove    = "remove"
	sets      = "set"
	who       = "peer"
)

// Wire is the interface of WireGuard that the devices of an owner meet through.
type Wire struct {
	// Interface is its name.
	Interface string `json:"interface"`
	// Network holds the address of each device.
	Network netip.Prefix `json:"network"`
	// Port is where it listens.
	Port int `json:"port"`
}

// peer is what the kernel knows of another device.
type peer struct {
	heard time.Time
	link  string
	sent  int64
}

// Up says whether the interface of that name is there. The root is the one of the system.
func Up(root, name string) bool { return there(filepath.Join(root, cards), name) }

// Address is the one of the device with that key: it says who it is, and no other can
// have it.
func (wire *Wire) Address(public string) netip.Addr {
	address := wire.Network.Addr().As16()
	sum := sha256.Sum256([]byte(public))
	copy(address[8:], sum[:8])

	return netip.AddrFrom16(address)
}

// Make makes the interface, unless it is there, with the key in the file and nobody to talk
// to. Half made, it goes away. The root is the one of the system.
func (wire *Wire) Make(ctx context.Context, root, file string) error {
	if Up(root, wire.Interface) {
		return nil
	}
	private, err := os.ReadFile(file)
	if err != nil {
		return fmt.Errorf("the key of the tunnel: %w", err)
	}
	public, err := run("wg").Output(ctx, private, "pubkey")
	if err != nil {
		return err
	}
	own := wire.Address(strings.TrimSpace(string(public)))
	address := netip.PrefixFrom(own, wire.Network.Bits()).String()
	for _, words := range [][]string{
		{"ip", card, adds, "name", wire.Interface, kind, "wireguard"},
		{"wg", sets, wire.Interface, "listen-port", strconv.Itoa(wire.Port), "private-key", file},
		{"ip", "address", adds, address, behind, wire.Interface},
		{"ip", card, sets, behind, wire.Interface, "up"},
	} {
		if _, err = run(words[0]).Text(ctx, words[1:]...); err != nil {
			undo := context.WithoutCancel(ctx)
			_, undone := run("ip").Text(undo, card, "delete", behind, wire.Interface)

			return errors.Join(err, undone)
		}
	}

	return nil
}

// add lets the device with that key be heard, wherever it calls from.
func (wire *Wire) add(ctx context.Context, public string) error {
	return wire.set(ctx, public, allowed, wire.Address(public).String()+"/128")
}

func (wire *Wire) drop(ctx context.Context, public string) error {
	return wire.set(ctx, public, remove)
}

// knock makes the kernel look for the device: it does as it learns of a peer to keep
// alive, and then repeats by itself.
func (wire *Wire) knock(ctx context.Context, public string) error {
	return errors.Join(
		wire.set(ctx, public, keepalive, "25"), wire.set(ctx, public, keepalive, "0"),
	)
}

// peers is what the kernel knows of each device, by its key.
func (wire *Wire) peers(ctx context.Context) (map[string]peer, error) {
	listed, err := run("wg").Text(ctx, "show", wire.Interface, "dump")
	if err != nil {
		return nil, err
	}

	const fields = 8

	known := make(map[string]peer)
	for line := range strings.Lines(listed) {
		words := strings.Split(strings.TrimSpace(line), "\t")
		if len(words) == fields {
			known[words[0]] = listedAs(words)
		}
	}

	return known, nil
}

// set tells the kernel something of the device with that key.
func (wire *Wire) set(ctx context.Context, public string, words ...string) error {
	_, err := run("wg").Text(ctx, append([]string{sets, wire.Interface, who, public}, words...)...)

	return err
}

// turn sends what comes next to all the machines of the link: only the device with that
// key can read it, and its answer says where it is. With no link, it goes to an address of
// this machine, where nobody is.
func (wire *Wire) turn(ctx context.Context, public, link string) error {
	address := nowhere
	if link != "" {
		address = fmt.Sprintf(everyone, link, wire.Port)
	}

	return wire.set(ctx, public, endpoint, address)
}

// listedAs is what the words of a line of wg say of a device.
func listedAs(words []string) peer {
	const (
		from  = 2
		since = 4
		sent  = 6
	)

	one := peer{}
	seconds, numberErr := strconv.ParseInt(words[since], 10, 64)
	if numberErr == nil && seconds > 0 {
		one.heard = time.Unix(seconds, 0)
	}
	if bytes, bytesErr := strconv.ParseInt(words[sent], 10, 64); bytesErr == nil {
		one.sent = bytes
	}
	address, addressErr := netip.ParseAddrPort(words[from])
	if addressErr == nil && !address.Addr().IsMulticast() {
		one.link = address.Addr().Zone()
	}

	return one
}

func run(name string) *command.Command {
	return &command.Command{Environment: []string{"LC_ALL=C"}, Name: name}
}
