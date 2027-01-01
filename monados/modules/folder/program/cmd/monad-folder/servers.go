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
	"strconv"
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
	errOpen = errors.New("its version is not confirmed: a restart may bring back the one before")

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
	// Room is a folder of this round alone, and count how many servers have a file there: each is
	// known by its own.
	room  string
	count int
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
	for _, pass := range []func(context.Context, *turn) error{one.ends, one.takes, one.settles} {
		for _, turn := range turns {
			if turn.why == nil && ctx.Err() == nil {
				turn.why = pass(ctx, turn)
			}
		}
	}
	for _, turn := range turns {
		if ctx.Err() != nil {
			turn.why = turn.stopped()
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

// turn is a server in the round: how ssh takes it, which version it gets, and how far it is.
type turn struct {
	server *server
	// Why is why it is left as it is, or nothing.
	why    error
	makes  string
	ssh    []string
	isDone bool
	// IsKept says that it had the version already, and isGiven that it got it in this round.
	isKept  bool
	isGiven bool
}

// stopped is why a server is left when the owner stops the round, or nothing for one that is done.
func (turn *turn) stopped() error {
	switch {
	case turn.isDone:
		return nil
	case turn.isGiven, turn.isKept:
		return errOpen
	default:
		return errors.New("you stopped it") //nolint:err113 // The words are for the owner.
	}
}

// turn asks a server what it runs, and says what it has to.
func (round *round) turn(ctx context.Context, server *server) *turn {
	turn := &turn{server: server}
	if server.User == "" {
		turn.why = errors.New(byHand) //nolint:err113 // The words are for the owner.

		return turn
	}
	turn.makes, turn.why = round.given.judge().Builds(ctx, round.given.tree(), server.Name)
	if turn.why == nil {
		turn.ssh, turn.why = round.known(server)
	}
	if turn.why == nil {
		turn.isKept, turn.why = round.keeps(ctx, turn)
	}

	return turn
}

// keeps says whether a server runs a version, and has kept it: one that was only tried goes
// back by itself.
func (*round) keeps(
	ctx context.Context,
	turn *turn,
) (bool, error) {
	var said bytes.Buffer

	asks := exec.CommandContext(ctx, "ssh", slices.Concat(turn.ssh,
		[]string{turn.server.at(), "readlink", "--canonicalize", runsNow, keepsNow})...)
	asks.Stderr = &said
	printed, err := asks.Output()
	if _, ended := errors.AsType[*exec.ExitError](err); ended {
		lines := strings.Split(strings.TrimSpace(said.String()), "\n")

		//nolint:err113 // The words are of ssh.
		return false, errors.New("ssh says: " + plain(lines[len(lines)-1]))
	}

	return slices.Equal(strings.Fields(string(printed)), []string{turn.makes, turn.makes}), err
}

// known is a file by which ssh takes this server for the one of the folder, and no other,
// with no question. The words of ssh hold no space: nh gives them to Nix as they are.
func (round *round) known(server *server) ([]string, error) {
	place, err := netip.ParseAddr(server.Address)
	if err != nil || place.Zone() != "" || !identity.MatchString(server.Identity) {
		return nil, errors.New(byHand) //nolint:err113 // The words are for the owner.
	}
	round.count++
	file := filepath.Join(round.room, strconv.Itoa(round.count))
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
	const open, mute = 65, 255

	for {
		asks := exec.CommandContext(ctx, "ssh", slices.Concat(turn.ssh,
			[]string{"-t", turn.server.at(), "sudo", "monad-boot", "stays"})...)
		asks.Stdin, asks.Stdout, asks.Stderr = os.Stdin, os.Stdout, os.Stderr
		err := asks.Run()
		ended, isEnded := errors.AsType[*exec.ExitError](err)
		switch {
		case err == nil:
			return round.good(ctx, turn)
		case isEnded && ended.ExitCode() == open:
		case isEnded && ended.ExitCode() == mute:
			if err = tell("\n" + turn.server.Name + " does not answer yet, or not as itself.\n"); err != nil {
				return err
			}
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

// good is a server with nothing left to type. One that went back by itself says so too, of the version
// of before: only the one that it got is an end.
func (round *round) good(ctx context.Context, turn *turn) error {
	isKept, err := round.keeps(ctx, turn)
	if err != nil {
		return err
	}
	if !isKept {
		//nolint:err113 // The words are for the owner.
		return errors.New("it went back to the version before, which lets in who went out")
	}
	turn.isDone = true

	return tell("\n" + turn.server.Name + " keeps the version for good. The one before still lets " +
		"in who went out. Once all of it works, take that away there:\n" + retires())
}

// waits is the owner who does on a server what is left, or leaves it.
func (round *round) waits(ctx context.Context) error {
	err := tell("\nType yes once its greeting has nothing left to type, or nothing to leave it: ")
	if err != nil {
		return err
	}
	word, err := typed(ctx, round.hears)
	if err == nil && word != yes {
		err = errOpen
	}

	return err
}

// ends is the first pass: a restart began the only trial of a server that waited for it, and the
// minutes of that pass.
func (round *round) ends(ctx context.Context, turn *turn) error {
	if !turn.isKept {
		return nil
	}
	err := tell("\n" + turn.server.Name + " has the version of the folder already. It asks your " +
		"password there, to say whether it stays.\n")
	if err != nil {
		return err
	}

	return round.stays(ctx, turn)
}

// takes is the second pass: each other server gets its version before any restarts again, since until
// then it lets in who went out.
func (round *round) takes(ctx context.Context, turn *turn) error {
	if turn.isKept {
		return nil
	}
	err := tell("\n" + turn.server.Name + " takes the version that your folder makes now. It asks " +
		"your password there twice: to try it, then to keep it.\n")
	for _, word := range []string{"test", "switch"} {
		if err == nil {
			err = round.nh(ctx, turn.server, turn.ssh, word)
		}
	}
	turn.isGiven = err == nil

	return err
}

// settles is the last pass: one server at a time restarts, and is confirmed.
func (round *round) settles(ctx context.Context, turn *turn) error {
	if turn.isKept {
		return nil
	}
	err := tell(turn.server.then())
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
