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
	"time"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/judge"
)

const (
	alias       = "server"
	keepsNow    = "/nix/var/nix/profiles/system"
	runsNow     = "/run/current-system"
	sshCommand  = "ssh"
	updatesWord = "updates"

	// Shut takes from the account by which who enters leaves files on a server the folder of those,
	// ends whoever is in it, and deletes what came there since a second, or nothing for none: this
	// machine has the folder that they hold. The clock is the one of the server, which no file
	// sets.
	// The next version gives the folder back.
	shut = `place=/var/lib/%[1]s/sealed
[ -d "$place" ] || exit 0
chown root: "$place" || exit
pkill -KILL -u %[1]s || [ $? = 1 ] || exit
[ $# = 0 ] || find "$place" -type f -newerct "$1" -delete`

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
	// Since is the day from which someone else may have entered it, or none.
	Since string `json:"since,omitempty"`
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

// retires is how the versions of before leave a server, which let in who went out: by hand, as
// there is no way back.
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

	one := &round{given: given, hears: bufio.NewReader(os.Stdin), room: room}
	left := make([]string, 0, len(servers))
	for _, turn := range one.goes(ctx, servers) {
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

// goes takes the server through a pass, unless it is left already.
func (turn *turn) goes(ctx context.Context, pass func(context.Context, *turn) error) {
	if turn.why != nil {
		return
	}
	if ctx.Err() == nil {
		turn.why = pass(ctx, turn)
	}
	if ctx.Err() != nil {
		turn.why = turn.stopped()
	}
}

// root runs something on the server as root, which asks the password on the terminal.
func (turn *turn) root(ctx context.Context, words ...string) error {
	runs := exec.CommandContext(ctx, sshCommand, slices.Concat(turn.ssh,
		[]string{"-t", turn.server.at(), "sudo"}, words)...)
	runs.Stdin, runs.Stdout, runs.Stderr = os.Stdin, os.Stdout, os.Stderr

	return runs.Run()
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

// asks is before the first pass: what the server gets, and what it runs.
func (round *round) asks(ctx context.Context, turn *turn) error {
	var err error
	if turn.server.User == "" {
		return errors.New(byHand) //nolint:err113 // The words are for the owner.
	}
	turn.makes, err = round.given.judge().Builds(ctx, round.given.tree(), turn.server.Name)
	if err == nil {
		turn.ssh, err = round.known(turn.server)
	}
	if err == nil {
		turn.isKept, err = round.keeps(ctx, turn)
	}

	return err
}

// ends is for who has the version already: a restart began the only trial of a server that waited
// for it, and the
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

// goes takes each server as far as it goes: all are shut, then come the ones that have the version
// already, then the update of all the others, then one restart at a time.
func (round *round) goes(ctx context.Context, servers []*server) []*turn {
	turns := make([]*turn, 0, len(servers))
	for _, server := range servers {
		turns = append(turns, &turn{server: server})
	}
	for _, pass := range []func(context.Context, *turn) error{
		round.asks, round.shuts, round.ends, round.takes, round.settles,
	} {
		for _, turn := range turns {
			turn.goes(ctx, pass)
		}
	}

	return turns
}

// good is a server with nothing left to type. One that went back by itself says so too, of the
// version of before: only the one that it got is an end.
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

	return tell("\n" + turn.server.Name + " keeps the version for good. The one before still " +
		"lets in who went out. Once all of it works, take that away there:\n" + retires())
}

// keeps says whether a server runs a version, and has kept it: one that was only tried goes
// back by itself.
func (*round) keeps(ctx context.Context, turn *turn) (bool, error) {
	var said bytes.Buffer

	asks := exec.CommandContext(ctx, sshCommand, slices.Concat(turn.ssh,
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
func (round *round) nh(ctx context.Context, turn *turn, word string) error {
	server, at := turn.server, turn.server.at()
	if strings.Contains(server.Address, ":") {
		at = server.User + "@[" + server.Address + "]"
	}
	runs := exec.CommandContext(ctx, "nh", "os", word, "path:"+round.given.tree(),
		"--hostname", server.Name, "--build-host", at, "--target-host", at)
	runs.Env = append(os.Environ(), "NH_SSHOPTS="+strings.Join(turn.ssh, " "))
	runs.Stdin, runs.Stdout, runs.Stderr = os.Stdin, os.Stdout, os.Stderr
	err := runs.Run()
	if _, ended := errors.AsType[*exec.ExitError](err); ended {
		//nolint:err113 // The words are for the owner.
		return errors.New(
			"nh os " + word + " did not end well, as it says above: \"When Something " +
				"Goes Wrong\" of README.md says what to do",
		)
	}

	return err
}

// says asks a server whether nothing is left to type there, which it tells to root alone: it asks
// the password. One that starts does not answer yet.
func (*round) says(ctx context.Context, turn *turn) (bool, error) {
	const open, mute = 65, 255

	err := turn.root(ctx, "monad-boot", "stays")
	ended, isEnded := errors.AsType[*exec.ExitError](err)
	switch {
	case !isEnded:
		return err == nil, err
	case ended.ExitCode() == open:
		return false, nil
	case ended.ExitCode() == mute:
		return false, tell("\n" + turn.server.Name + " does not answer yet, or not as itself.\n")
	default:
		//nolint:err113 // The words are for the owner.
		return false, errors.New("it does not say whether the version stays: enter it, and do " +
			"what its greeting says")
	}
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

// shuts is before any server is updated: until its next version no device leaves files there.
func (round *round) shuts(ctx context.Context, turn *turn) error {
	if turn.isKept {
		return nil
	}
	what, words := "", []string{
		"sh", "-c", "'" + fmt.Sprintf(shut, round.given.Carry.Account) + "'", "sh",
	}
	if since := turn.server.Since; since != "" {
		day, err := time.ParseInLocation(time.DateOnly, since, time.Now().Location())
		if err != nil {
			return err
		}
		what = ", and deletes what came since " + since + ": the devices that are in leave " +
			"theirs again"
		words = append(words, "@"+strconv.FormatInt(day.Unix(), 10))
	}
	err := tell(
		"\n" + turn.server.Name + " first takes no more files from any device, until it is " +
			"updated" + what + ". It asks your password there.\n",
	)
	if err != nil {
		return err
	}
	err = turn.root(ctx, words...)
	if _, ended := errors.AsType[*exec.ExitError](err); ended {
		//nolint:err113 // The words are for the owner.
		return errors.New("it still takes files from who went out, as it says above")
	}

	return err
}

// stays waits until the version of a server is written for good, and says how the ones of before
// go.
func (round *round) stays(ctx context.Context, turn *turn) error {
	for {
		isSettled, err := round.says(ctx, turn)
		if err == nil && isSettled {
			return round.good(ctx, turn)
		}
		if err == nil {
			err = round.waits(ctx)
		}
		if err != nil {
			return err
		}
	}
}

// takes gives each other server its version before any restarts again, since until then it lets in
// who went out.
func (round *round) takes(ctx context.Context, turn *turn) error {
	if turn.isKept {
		return nil
	}
	err := tell("\n" + turn.server.Name + " takes the version that your folder makes now. It " +
		"asks your password there twice: to try it, then to keep it.\n")
	for _, word := range []string{"test", "switch"} {
		if err == nil {
			err = round.nh(ctx, turn, word)
		}
	}
	turn.isGiven = err == nil

	return err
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

// judge says which system each machine of a folder gets.
func (given *settings) judge() *judge.Judge {
	return &judge.Judge{Home: given.Cache, Kept: given.Kept, Nix: nix}
}

// tell says something on the terminal of the person.
func tell(words string) error {
	_, err := os.Stdout.WriteString(plain(words))

	return err
}
