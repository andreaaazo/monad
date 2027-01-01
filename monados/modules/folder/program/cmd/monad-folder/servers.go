// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:gosec,maintidx,wrapcheck // As in putout.go.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/judge"
)

const (
	alias       = "server"
	keepsNow    = "/nix/var/nix/profiles/system"
	runsNow     = "/run/current-system"
	updatesWord = "updates"

	byHand = "the folder has no address of it: do \"Update a Server\" of README.md"
)

var (
	errLeft = errors.New("some servers are not updated")

	identity = regexp.MustCompile(`^ssh-ed25519 [A-Za-z0-9+/]+=*$`)
)

// server is a machine that others enter: where it is and the key by which it shows that it is
// the one, by its file in the folder, and who enters it.
type server struct {
	Address  string `json:"address"`
	Identity string `json:"identity"`
	Name     string `json:"name"`
	User     string `json:"user"`
	// Cloud says that its start waits for a passphrase, on the page of its provider.
	Cloud bool `json:"cloud"`
}

// At is how ssh names it.
func (server *server) at() string { return server.User + "@" + server.Address }

// round is an update of some servers, as the person, on their terminal.
type round struct {
	given *settings
	// Room is a folder of this round alone.
	room string
}

// Then says what is left to do on a server that took the version: until it is confirmed, the
// one before may come back.
func (server *server) then() string {
	waits := ""
	if server.Cloud {
		waits = "It then waits for the passphrase of its disk, on its console, on the page of " +
			"the provider. "
	}

	return "\n" + server.Name + " runs it now. A restart may still bring the version before " +
		"back, which lets in who went out. So, once it can stop for some minutes:\n" +
		"  ssh " + server.at() + "\n  sudo systemctl reboot\n" + waits +
		"Within ten minutes of its return enter again, and do what the greeting says. Once all " +
		"of it works, take the version before away there:\n" +
		"  sudo monad-boot retire\n" +
		"  sudo nix-env --profile " + keepsNow + " --delete-generations old\n"
}

// updates gives each of these servers the version that the folder makes, one at a time, and
// goes on when one does not take it. It says what is left to do on each. Root names them, in
// one word: here neither the history nor its key is at hand.
func updates(ctx context.Context, given *settings) error {
	var servers []*server
	if len(given.names) != 1 {
		return errUsage
	}
	err := json.Unmarshal([]byte(given.names[0]), &servers)
	if err != nil {
		return fmt.Errorf("which servers: %w", err)
	}
	makes, err := given.judge().Makes(ctx, given.Folder)
	if err != nil {
		return fmt.Errorf("no server is updated: %w", err)
	}
	room, err := os.MkdirTemp("", "servers-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(room) //nolint:errcheck // It holds public keys alone.

	one, left := &round{given: given, room: room}, make([]string, 0, len(servers))
	for _, server := range servers {
		why := one.updates(ctx, server, makes[server.Name])
		if ctx.Err() != nil {
			why = errors.New("you stopped it") //nolint:err113 // The words are for the owner.
		}
		if why != nil {
			left = append(left, "  "+server.Name+": "+why.Error()+"\n")
		}
	}
	if len(left) == 0 {
		return nil
	}

	return errors.Join(tell("\nNot updated:\n"+strings.Join(left, "")), errLeft)
}

// keeps says whether a server runs a version, and has kept it: one that was only tried goes
// back by itself.
func (*round) keeps(
	ctx context.Context,
	server *server,
	ssh []string,
	makes string,
) (bool, error) {
	var said bytes.Buffer

	asks := exec.CommandContext(ctx, "ssh", slices.Concat(ssh,
		[]string{server.at(), "readlink", "--canonicalize", runsNow, keepsNow})...)
	asks.Stderr = &said
	printed, err := asks.Output()
	if _, ended := errors.AsType[*exec.ExitError](err); ended {
		lines := strings.Split(strings.TrimSpace(said.String()), "\n")

		//nolint:err113 // The words are of ssh.
		return false, errors.New("ssh says: " + plain(lines[len(lines)-1]))
	}

	return slices.Equal(strings.Fields(string(printed)), []string{makes, makes}), err
}

// known is a file by which ssh takes this server for the one of the folder, and no other,
// with no question. The words of ssh hold no space: nh gives them to Nix as they are.
func (round *round) known(server *server) ([]string, error) {
	place, err := netip.ParseAddr(server.Address)
	if err != nil || place.Zone() != "" || !identity.MatchString(server.Identity) {
		return nil, errors.New(byHand) //nolint:err113 // The words are for the owner.
	}
	file := filepath.Join(round.room, alias)
	err = os.WriteFile(file, []byte(alias+" "+server.Identity+"\n"), files)

	return []string{
		"-o",
		"ConnectTimeout=10",
		"-o",
		"GlobalKnownHostsFile=none",
		"-o",
		"HostKeyAlias=" + alias,
		"-o",
		"StrictHostKeyChecking=yes",
		"-o",
		"UpdateHostKeys=no",
		"-o",
		"UserKnownHostsFile=" + file,
	}, err
}

// nh runs a word of nh os for a server, which builds the version itself.
func (round *round) nh(ctx context.Context, server *server, ssh []string, word string) error {
	at := server.User + "@" + server.Address
	if strings.Contains(server.Address, ":") {
		at = server.User + "@[" + server.Address + "]"
	}
	runs := exec.CommandContext(ctx, "nh", "os", word, "path:"+round.given.Folder,
		"--hostname", server.Name, "--build-host", at, "--target-host", at)
	runs.Env = append(os.Environ(), "NH_SSHOPTS="+strings.Join(ssh, " "))
	runs.Stdin, runs.Stdout, runs.Stderr = os.Stdin, os.Stdout, os.Stderr
	err := runs.Run()
	if _, ended := errors.AsType[*exec.ExitError](err); ended {
		//nolint:err113 // The words are for the owner.
		return errors.New("nh os " + word + " did not end well, as it says above")
	}

	return err
}

// updates gives a server its version, unless it runs that already: it tries it, then keeps it.
func (round *round) updates(ctx context.Context, server *server, makes string) error {
	if server.User == "" || makes == "" {
		return errors.New(byHand) //nolint:err113 // The words are for the owner.
	}
	ssh, err := round.known(server)
	if err != nil {
		return err
	}
	kept, err := round.keeps(ctx, server, ssh, makes)
	if err != nil {
		return err
	}
	if kept {
		return tell(
			"\n" + server.Name + " has the version of the folder already. Enter it: until its " +
				"greeting has nothing left to type, the version before may come back, " +
				"which lets in who went out.\n",
		)
	}
	err = tell(
		"\n" + server.Name + " takes the version that the folder makes now, all that waits " +
			"there with it. It asks your password there twice: to try it, then to keep it.\n",
	)
	for _, word := range []string{"test", "switch"} {
		if err == nil {
			err = round.nh(ctx, server, ssh, word)
		}
	}
	if err != nil {
		return err
	}

	return tell(server.then())
}

// judge says which system each machine of a folder gets.
func (given *settings) judge() *judge.Judge {
	return &judge.Judge{Home: given.Cache, Kept: given.Kept, Nix: nix}
}

// tell says something on the terminal of the person.
func tell(words string) error {
	_, err := os.Stdout.WriteString(plain(words))

	return err
}
