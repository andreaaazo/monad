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
	addresses  = "address"
	adds       = "add"
	allowed    = "allowed-ips"
	behind     = "dev"
	card       = "link"
	deletes    = "delete"
	endpoint   = "endpoint"
	everyone   = "[ff02::1%%%s]:%d"
	keepalive  = "persistent-keepalive"
	listenPort = "listen-port"
	named      = "name"
	nft        = "nft"
	nowhere    = "[::1]:9"
	privateKey = "private-key"
	publicKey  = "public-key"
	remove     = "remove"
	sets       = "set"
	shows      = "show"
	who        = "peer"
	wireguard  = "wireguard"
	wordMuch   = "much"
	wordMute   = "mute"
	wordNobody = "nobody"
	wordOther  = "other"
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

// peer is what the kernel knows of another device: at is empty while its address is all the
// machines of the link.
type peer struct {
	heard time.Time
	at    string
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

// Make makes the interface, unless it is there with the key in the file. Half made, it goes
// away; with another key it takes this one, and keeps its number, which who listens there
// knows it by. The root is the one of the system.
func (wire *Wire) Make(ctx context.Context, root, file string) error {
	private, err := os.ReadFile(file)
	if err != nil {
		return fmt.Errorf("the key of the tunnel: %w", err)
	}
	said, err := run("wg").Output(ctx, private, "pubkey")
	if err != nil {
		return err
	}
	public := strings.TrimSpace(string(said))
	address := []string{
		"ip", addresses, adds, netip.PrefixFrom(wire.Address(public), wire.Network.Bits()).String(),
		behind, wire.Interface,
	}
	if Up(root, wire.Interface) {
		return wire.takes(ctx, file, public, address)
	}
	err = say(ctx, []string{"ip", card, adds, named, wire.Interface, kind, wireguard})
	if err != nil {
		return err
	}
	err = say(
		ctx,
		[]string{
			"wg", sets, wire.Interface, listenPort, strconv.Itoa(wire.Port), privateKey, file,
		},
		address,
		[]string{"ip", card, sets, behind, wire.Interface, "up"},
	)
	if err != nil {
		return errors.Join(err, say(context.WithoutCancel(ctx),
			[]string{"ip", card, deletes, behind, wire.Interface}))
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

// say runs each program with its words, until one fails.
func say(ctx context.Context, programs ...[]string) error {
	for _, words := range programs {
		if _, err := run(words[0]).Text(ctx, words[1:]...); err != nil {
			return err
		}
	}

	return nil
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
	listed, err := run("wg").Text(ctx, shows, wire.Interface, "dump")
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

// takes gives the interface another key, and the address of that key.
func (wire *Wire) takes(ctx context.Context, file, public string, address []string) error {
	now, err := run("wg").Text(ctx, shows, wire.Interface, publicKey)
	if err != nil || now == public {
		return err
	}

	return say(ctx, []string{"wg", sets, wire.Interface, privateKey, file},
		[]string{"ip", addresses, "flush", behind, wire.Interface}, address)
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
	if addressErr == nil {
		one.link = address.Addr().Zone()
	}
	if addressErr == nil && !address.Addr().IsMulticast() {
		one.at = address.Addr().WithZone("").String()
	}

	return one
}

func run(name string) *command.Command {
	return &command.Command{Environment: []string{"LC_ALL=C"}, Name: name}
}
