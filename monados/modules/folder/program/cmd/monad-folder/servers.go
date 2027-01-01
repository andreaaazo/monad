// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:gosec,maintidx,wrapcheck // As in putout.go.
package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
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
	hears io.Reader
	// Room is a folder of this round alone.
	room string
}

// then says what is left to do on a server that took the version: until it is confirmed, the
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
		"Within ten minutes of its return enter again, and do what the greeting says.\n"
}

// retires is how the versions of before leave a server, which let in who went out: by hand, as there
// is no way back.
func retires() string {
	return "  sudo monad-boot retire\n  sudo nix-env --profile " + keepsNow +
		" --delete-generations old\n"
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
	room, err := os.MkdirTemp("", "servers-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(room) //nolint:errcheck // It holds public keys alone.

	one, left := &round{given: given, hears: bufio.NewReader(os.Stdin), room: room}, make([]string, 0, len(servers))
	turns := make([]*turn, 0, len(servers))
	for _, server := range servers {
		turns = append(turns, one.turn(ctx, server))
	}
	slices.SortStableFunc(turns, func(first, second *turn) int { return first.rank() - second.rank() })
	for _, turn := range turns {
		if turn.why == nil {
			turn.why = one.updates(ctx, turn)
		}
		if ctx.Err() != nil {
			turn.why = errors.New("you stopped it") //nolint:err113 // The words are for the owner.
		}
		if turn.why != nil {
			left = append(left, "  "+turn.server.Name+": "+turn.why.Error()+"\n")
		}
	}
	if len(left) == 0 {
		return nil
	}

	return errors.Join(tell("\nNot updated:\n"+strings.Join(left, "")), errLeft)
}

// turn is a server in the round: how ssh takes it, and whether it has its version already.
type turn struct {
	server *server
	// Why is why it is left as it is, or nothing.
	why  error
	ssh  []string
	kept bool
}

// rank puts first the ones that have their version: a restart began the only trial of one that waited
// for it, and the minutes of that pass.
func (turn *turn) rank() int {
	if turn.kept {
		return 0
	}

	return 1
}

// turn asks a server what it runs, and says what it has to.
func (round *round) turn(ctx context.Context, server *server) *turn {
	turn := &turn{server: server}
	if server.User == "" {
		turn.why = errors.New(byHand) //nolint:err113 // The words are for the owner.

		return turn
	}
	makes, err := round.given.judge().Builds(ctx, round.given.tree(), server.Name)
	if err == nil {
		turn.ssh, err = round.known(server)
	}
	if err == nil {
		turn.kept, err = round.keeps(ctx, server, turn.ssh, makes)
	}
	turn.why = err

	return turn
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
	runs := exec.CommandContext(ctx, "nh", "os", word, "path:"+round.given.tree(),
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

// stays waits until the version of a server is written for good, and says how the ones of before go.
// What is left to type there is said by the server itself, to root alone: it asks the password.
func (round *round) stays(ctx context.Context, turn *turn) error {
	const open = 65

	for {
		asks := exec.CommandContext(ctx, "ssh", slices.Concat(turn.ssh,
			[]string{"-t", turn.server.at(), "sudo", "monad-boot", "stays"})...)
		asks.Stdin, asks.Stdout, asks.Stderr = os.Stdin, os.Stdout, os.Stderr
		err := asks.Run()
		ended, isEnded := errors.AsType[*exec.ExitError](err)
		switch {
		case err == nil:
			return tell("\n" + turn.server.Name + " keeps the version for good. The one before " +
				"still lets in who went out. Once all of it works, take that away there:\n" +
				retires())
		case isEnded && ended.ExitCode() == open:
		case isEnded:
			//nolint:err113 // The words are for the owner.
			return errors.New("it does not say whether the version stays: enter it, and do what " +
				"its greeting says")
		default:
			return err
		}
		if err = round.waits(ctx); err != nil {
			return err
		}
	}
}

// waits is the owner who does on a server what is left, or leaves it.
func (round *round) waits(ctx context.Context) error {
	err := tell("\nType yes once its greeting has nothing left to type, or nothing to leave it: ")
	if err != nil {
		return err
	}
	word, err := typed(ctx, round.hears)
	if err == nil && word != yes {
		//nolint:err113 // The words are for the owner.
		err = errors.New("its version is not confirmed: a restart may bring back the one before")
	}

	return err
}

// updates gives a server its version, unless it has that already: it tries it, then keeps it, and is
// done once that stays.
func (round *round) updates(ctx context.Context, turn *turn) error {
	server := turn.server
	if turn.kept {
		err := tell("\n" + server.Name + " has the version of the folder already. It asks your " +
			"password there, to say whether it stays.\n")
		if err != nil {
			return err
		}

		return round.stays(ctx, turn)
	}
	err := tell("\n" + server.Name + " takes the version that your folder makes now. It asks " +
		"your password there twice: to try it, then to keep it.\n")
	for _, word := range []string{"test", "switch"} {
		if err == nil {
			err = round.nh(ctx, server, turn.ssh, word)
		}
	}
	if err == nil {
		err = tell(server.then())
	}
	if err == nil {
		err = round.waits(ctx)
	}
	if err != nil {
		return err
	}

	return round.stays(ctx, turn)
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
