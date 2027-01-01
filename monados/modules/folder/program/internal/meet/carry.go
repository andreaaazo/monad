// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // As in meet.go.
package meet

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/command"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/device"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/history"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/notice"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/tunnel"
)

const (
	again  = 10 * time.Minute
	broken = " Its disk may be failing: enter it, and read its first lines. If they say nothing, " +
		"someone may be in with the key of a device that you lost: put each of those out, with: " +
		"sudo monad-folder put-out <its name>"
	day    = 24 * time.Hour
	rounds = "carried.json"
	// Since is there once a round began after the start of the machine, which empties its folder.
	since = "carried"
	wants = "carry.json"
)

// Carrier is this device and the servers of its owner: it leaves the folder on each, sealed
// for the devices alone, and takes what the others left. No server reads any of it.
type Carrier struct {
	*Meet

	// Free is how many bytes the disk of a folder has left.
	Free func(folder string) (int64, error)
	// Far says whether an address is away from home.
	Far func(address string) bool
	// Way says whether this machine has a way to an address.
	Way func(ctx context.Context, address string) bool
	// Opens is the private key that opens what was sealed for this device. On a workstation it
	// is an open file, on which this program has no right: it hands it to the programs of age
	// alone.
	Opens io.ReadSeeker
	// Door is how every device enters a server.
	Door Door
	// Room is what a file of another device may use before anybody knows who made it.
	Room history.Room
	// Patience is how long one server is asked for what a restore needs.
	Patience time.Duration
	// Largest is the size of the largest file, in bytes.
	Largest int64
}

// Door is the account and the port by which who has a key enters a server.
type Door struct {
	Account string `json:"account"`
	Port    int    `json:"port"`
}

// NewCarrier is a device that enters its servers by a door, and gives what comes from them
// little room.
func NewCarrier(one *Meet, door Door) *Carrier {
	const largest, memory, minutes = 256 << 20, 512 << 20, 2

	return &Carrier{
		Door:     door,
		Far:      IsFar,
		Free:     free,
		Largest:  largest,
		Meet:     one,
		Patience: minutes * time.Minute,
		Room:     history.Room{Largest: largest, Memory: memory, Time: minutes * time.Minute},
	}
}

// carried is what the last round of the servers found.
type carried struct {
	// Sealed is when this device sealed its file, What of the folder for whom, and Name the
	// file.
	Sealed time.Time `json:"sealed"`
	// Done is when this device took each file that opened, from any server.
	Done map[string]time.Time `json:"done"`
	// Heard is when each other device sealed the last file that this one took.
	Heard   map[string]time.Time `json:"heard"`
	Servers map[string]*answer   `json:"servers"`
	// Fails is why this device could seal nothing.
	Fails string `json:"fails"`
	Name  string `json:"name"`
	What  string `json:"what"`
	// Tried is what the last round had to leave.
	Tried string `json:"tried"`
	// Stuck is why this machine takes nothing, whatever the others left, since a file did not
	// open.
	Stuck string `json:"stuck"`
	// Large says that what it had to leave has no room on a server.
	Large bool `json:"large"`
}

// answer is when a server last did its part, and how the last round found it. What it lists
// counts for it alone: one that lies stops no other.
type answer struct {
	Reached time.Time `json:"reached"`
	Counted time.Time `json:"counted"`
	Lost    time.Time `json:"lost"`
	Again   time.Time `json:"again"`
	// Strange is since when a file is there of a device that this one does not know. It may be
	// one that came in while this machine was off.
	Strange map[string]time.Time `json:"strange"`
	// Spoiled is each file that did not come whole, until it does.
	Spoiled map[string]*spoil `json:"spoiled"`
	// Tries is how often each file did not open since Counted, for a day: what looks like its
	// fault may be one of this machine, so none is left for ever.
	Tries map[string]int `json:"tries"`
	// Left is what it has of this device, once a visit ended well: what else there was to leave or
	// to take waits for the next.
	Left string `json:"left"`
	// Kept is the file that it took from this device, and Losses how often it had such a one no
	// more at a later round, since Lost: each less than a day after the one before, Again the last.
	Kept   string `json:"kept"`
	Losses int    `json:"losses"`
	// Early is how often since Counted another device may have had it visited again soon.
	Early int `json:"early"`
	// Closed says that it knows no key of this device.
	Closed bool `json:"closed"`
	Missed bool `json:"missed"`
	// Refused says that it lets this device in, and does not write its file.
	Refused bool `json:"refused"`
}

// spoil is how often a file did not come whole from a server, and since when.
type spoil struct {
	Since time.Time `json:"since"`
	Times int       `json:"times"`
}

// Ask asks for a round of the servers when one of them is due: for a change that they do not have,
// a device that comes or goes, a machine that just started, or the time that passed. A machine
// with no way to them asks nothing.
func (carrier *Carrier) Ask(ctx context.Context) error {
	among, err := carrier.among(ctx)
	if err != nil || among.unread != nil || len(among.servers) == 0 {
		return err
	}
	now, err := carrier.now(among)
	last := carrier.recall()
	if err != nil || !slices.ContainsFunc(among.servers, func(server other) bool {
		return carrier.due(ctx, &server, now, last.Servers[server.name])
	}) {
		return err
	}

	return write(filepath.Join(carrier.Run, wants), struct{}{})
}

// Notices are the servers that carry nothing for this device, and why.
func (carrier *Carrier) Notices(ctx context.Context) ([]notice.Notice, error) {
	const mebibyte = 1 << 20

	among, err := carrier.among(ctx)
	if err != nil {
		return nil, err
	}

	last := carrier.recall()
	said := carrier.silent(ctx, among, last)
	if len(among.servers) == 0 {
		last.Stuck = ""
	}
	said = append(said, last.stops()...)
	if len(among.servers) > 0 && among.tip != "" && len(among.opens) == 0 && !among.holds {
		said = append(said, notice.Notice{
			Kind: notice.Silent,
			Text: "No server gets the folder, since nobody else could open it. Copy it to a " +
				"stick once: \"Copy Your Folder to a Stick\" of monados/installer/README.md says " +
				"how.",
		})
	}
	if last.Large {
		said = append(said, notice.Notice{Kind: notice.Refused, Text: fmt.Sprintf(
			"The folder with its history is larger than %d MiB, sealed, so no server gets it.",
			carrier.Largest/mebibyte,
		)})
	}

	return said, nil
}

// Round leaves the folder on each server, and takes what the other devices left there. One
// server or one file that fails stops no other.
func (carrier *Carrier) Round(ctx context.Context) error {
	err := done(ctx, filepath.Join(carrier.Run, wants))
	if err != nil {
		return err
	}
	among, err := carrier.among(ctx)
	if err == nil {
		err = among.unread
	}
	if err != nil {
		return err
	}
	now, err := carrier.now(among)
	if err != nil || len(among.servers) == 0 {
		return err
	}
	last := carrier.recall()
	dues := carrier.dues(ctx, among, now, last)
	last.forget(among)
	round := &round{Carrier: carrier, among: among, last: last, now: now}
	err = round.begins(dues)
	if err != nil {
		return err
	}
	last.Tried = now.sealed
	round.mended(ctx)
	sealErr := round.seal(ctx)
	if sealErr == nil {
		round.gives = now.sealed
	}

	return errors.Join(sealErr, round.goes(ctx, dues))
}

// astray is why no way leads to a server. One at home is looked for from its own network alone.
func (carrier *Carrier) astray(address string) string {
	if carrier.Far(address) {
		return " The network it is on does not lead to " + address + "."
	}

	return " It looks for it from the network of that server alone, which is not here."
}

// isOn says whether this machine is on some network. One with no IPv6 has no list of its cards.
func (carrier *Carrier) isOn() bool {
	links, err := tunnel.Links(carrier.Root)

	return len(links) > 0 ||
		errors.Is(err, fs.ErrNotExist) && len(tunnel.Networks(carrier.Root)) > 0
}

func (carrier *Carrier) keeps(last *carried) error {
	return write(filepath.Join(carrier.State, rounds), last)
}

// recall is what the last round found. What does not read is nothing: it costs one round
// more.
func (meet *Meet) recall() *carried {
	last := &carried{}

	content, err := os.ReadFile(filepath.Join(meet.State, rounds))
	if err != nil || json.Unmarshal(content, last) != nil {
		last = &carried{}
	}
	if last.Done == nil {
		last.Done = make(map[string]time.Time)
	}
	if last.Heard == nil {
		last.Heard = make(map[string]time.Time)
	}
	if last.Servers == nil {
		last.Servers = make(map[string]*answer)
	}

	return last
}

// round is one round of the servers.
type round struct {
	*Carrier

	among *among
	last  *carried
	now   *moment
	// Gives is what a server has once its visit ends well, or nothing when no file was made.
	gives string
	// Owed says that a file of another device did not open in this visit, whoever is to blame.
	owed bool
}

// ends notes what a visit left. What did not open, or a server that writes nothing, brings this one
// back soon a few times a day alone: another device may mean just that.
func (round *round) ends(found *answer, err error) {
	isWhole := err == nil && round.last.Stuck == ""
	if found.Refused || isWhole && round.owed {
		found.Early++
	}
	if isWhole && !round.owed {
		found.Left = round.gives
	}
}

// goes visits each, within its share of the time.
func (round *round) goes(ctx context.Context, servers []other) error {
	for past, server := range servers {
		part, end := share(ctx, len(servers)-past)
		round.visit(part, &server)
		end()

		if err := errors.Join(ctx.Err(), round.keeps(round.last)); err != nil {
			return err
		}
	}

	return nil
}

// mended gives each file its tries again once this machine lacks nothing more.
func (round *round) mended(ctx context.Context) {
	if round.last.Stuck == "" {
		return
	}
	if fault := round.lacks(ctx); fault != nil {
		round.last.Stuck = fault.Error()

		return
	}
	round.last.Stuck = ""
	for _, server := range round.last.Servers {
		clear(server.Tries)
	}
}

// visit is one server. What this machine cannot write while its disk is nearly full is its fault.
func (round *round) visit(ctx context.Context, server *other) {
	round.owed = false
	err := round.serve(ctx, server)
	if errors.Is(ctx.Err(), context.Canceled) {
		return
	}
	if err != nil {
		log.Printf(failed, server.name, err)
	}
	if unkept(err) && round.low() != nil {
		round.last.Stuck = errLow.Error()

		return
	}
	found := round.last.answer(server.name)
	found.settle(err)
	round.ends(found, err)
}

// lacks is why this machine can take no file, by what it reads itself: who leaves a file may
// choose what a program says of it.
func (carrier *Carrier) lacks(ctx context.Context) error {
	if err := carrier.keyed(ctx); err != nil {
		return err
	}
	if err := carrier.History.Takes(ctx); err != nil {
		return err
	}

	return carrier.low()
}

// low is errLow once the disk has less than what the largest file may use: the file, what it
// holds, and twice as much for Git.
func (carrier *Carrier) low() error {
	const parts = 4

	for _, folder := range []string{os.TempDir(), carrier.State} {
		left, err := carrier.Free(folder)
		if err != nil {
			return err
		}
		if left < parts*carrier.Largest {
			return errLow
		}
	}

	return nil
}

// silent is each server that carries nothing for this device, or spoils what it has. That no way
// leads to one is said only of a machine that is on some network.
func (carrier *Carrier) silent(ctx context.Context, among *among, last *carried) []notice.Notice {
	var said []notice.Notice

	isOn := carrier.isOn()
	for _, server := range among.servers {
		found, astray := last.Servers[server.name], ""
		if found == nil {
			found = &answer{}
		}
		if isOn && !carrier.Way(ctx, server.Address) {
			astray = carrier.astray(server.Address)
		}
		for _, text := range found.fails(server.name, astray, among.marks) {
			said = append(said, silent(device.Place(server.name), text)...)
		}
	}

	return said
}

// answer is what is known of a server.
func (last *carried) answer(name string) *answer {
	found := last.Servers[name]
	if found == nil {
		found = &answer{}
		last.Servers[name] = found
	}
	if found.Strange == nil {
		found.Strange = make(map[string]time.Time)
	}
	if found.Tries == nil {
		found.Tries = make(map[string]int)
	}
	if found.Spoiled == nil {
		found.Spoiled = make(map[string]*spoil)
	}

	return found
}

// forget drops what is known of a server that is no longer in the folder, and of a file that
// was taken long ago: at worst it is taken again.
func (last *carried) forget(among *among) {
	maps.DeleteFunc(last.Done, func(_ string, when time.Time) bool { return !within(when, long) })
	maps.DeleteFunc(last.Servers, func(name string, _ *answer) bool {
		return !slices.ContainsFunc(among.servers, func(server other) bool {
			return server.name == name
		})
	})
}

// stops is what keeps this machine from its part.
func (last *carried) stops() []notice.Notice {
	var said []notice.Notice

	if last.Fails != "" {
		said = append(said, notice.Notice{
			Kind: notice.Failed,
			Text: "The folder cannot be sealed, so your servers keep an older one: " + last.Fails,
		})
	}
	if last.Stuck != "" {
		said = append(said, notice.Notice{
			Kind: notice.Failed,
			Text: "This machine does not take all that the others left on its servers: " +
				last.Stuck + ". Once that is mended, it goes on by itself.",
		})
	}

	return said
}

// counts begins to count again the tries of each file, once a day.
func (answer *answer) counts() {
	if !within(answer.Counted, day) {
		answer.Counted, answer.Early = time.Now(), 0
		clear(answer.Tries)
	}
}

// fails is what the owner has to do about a server, and about the files that it spoiled. Astray is
// why no way leads to it, or nothing: then it is missed after a week, whatever it said before.
func (answer *answer) fails(name, astray string, marks map[string]string) []string {
	late, spoiled := answer.late(name), answer.spoils(name, marks)
	text := answer.text(name, late)
	if astray != "" && late != "" {
		text = late + astray
	}
	if text == "" {
		return spoiled
	}

	return append([]string{text}, spoiled...)
}

// hasAll says whether a server has what it should, and gave all. One that another device may have
// kept from that, too often in a day, passes for one.
func (answer *answer) hasAll(sealed string) bool {
	return answer != nil && (answer.Left == sealed || answer.Early > tries)
}

// late is when this machine last left the folder on a server, once that is long ago.
func (answer *answer) late(name string) string {
	if answer.Reached.IsZero() {
		return "This machine never left the folder on " + name + "."
	}
	if time.Since(answer.Reached) > long {
		return "This machine last left the folder on " + name + " on " +
			answer.Reached.Format(time.DateOnly) + "."
	}

	return ""
}

// lists drops what is known of the files that a server no longer has, and counts how often it
// lost one that it took from this device. Another device that does not know this one yet takes it
// away too, but a day after it saw it.
func (answer *answer) lists(names []string) {
	maps.DeleteFunc(answer.Strange, func(name string, _ time.Time) bool {
		return !slices.Contains(names, name)
	})
	maps.DeleteFunc(answer.Spoiled, func(name string, _ *spoil) bool {
		return !slices.Contains(names, name)
	})
	maps.DeleteFunc(answer.Tries, func(name string, _ int) bool {
		return !slices.Contains(names, name)
	})
	if !within(answer.Again, day) {
		answer.Losses = 0
	}
	if answer.Kept == "" || slices.Contains(names, answer.Kept) {
		return
	}
	if answer.Losses == 0 {
		answer.Lost = time.Now()
	}
	answer.Again, answer.Kept = time.Now(), ""
	answer.Losses++
}

// settle notes how a round found a server.
func (answer *answer) settle(err error) {
	answer.Missed = err != nil
	answer.Closed = refuses(err)
	if err == nil {
		answer.Reached = time.Now()
	}
}

// spoils is what the owner has to do about the files that do not come whole from a server, once
// each was asked for as often as in a day: one line for each device.
func (answer *answer) spoils(name string, marks map[string]string) []string {
	since := make(map[string]time.Time)
	for file, spoil := range answer.Spoiled {
		owner := marks[leaf.FindStringSubmatch(file)[1]]
		if owner == "" || spoil.Times < tries {
			continue
		}
		if first, known := since[owner]; !known || spoil.Since.Before(first) {
			since[owner] = spoil.Since
		}
	}
	said := make([]string, 0, len(since))
	for _, owner := range slices.Sorted(maps.Keys(since)) {
		said = append(said, "What "+owner+" left on "+name+" does not come whole from there, "+
			"since "+since[owner].Format(time.DateOnly)+"."+broken)
	}

	return said
}

// refuses says whether a server knows no key of this device.
func refuses(err error) bool {
	ended, ends := errors.AsType[*command.EndError](err)

	return ends && strings.Contains(ended.Said, "Permission denied (")
}

// text is what the owner has to do about a server, or nothing. Late is when it was last reached,
// once that is long ago.
func (answer *answer) text(name, late string) string {
	switch {
	case answer.Refused:
		return name + " lets this machine in and does not write its file, so it has an older one " +
			"or none. Its disk may be full: enter it, and type: df --human-readable /persist"
	case answer.Losses > 1 && !answer.Missed:
		return name + " takes the file of this machine, and has it no more a little later, since " +
			answer.Lost.Format(time.DateOnly) + "." + broken
	case answer.Missed && answer.Closed:
		return name + " does not let this machine in yet, so it carries the folder for the " +
			"others alone. From a machine that it lets in, update it: \"Update a Server\" of " +
			"monados/README.md says how."
	case answer.Missed && late != "":
		return late + " Turn it on. If it has another address, or another SSH key since it was " +
			"installed again, write it in " + device.Place(name) + "."
	default:
		return ""
	}
}

// share is the time of one of the servers that are left: one that stands still takes none of
// the others.
func share(ctx context.Context, left int) (part context.Context, end context.CancelFunc) {
	last, ends := ctx.Deadline()
	if !ends {
		return context.WithCancel(ctx)
	}

	return context.WithTimeout(ctx, time.Until(last)/time.Duration(left))
}

// free is how many bytes of a disk are left for who has no privilege.
func free(folder string) (int64, error) {
	var left syscall.Statfs_t

	if err := syscall.Statfs(folder, &left); err != nil {
		return 0, fmt.Errorf("the disk of %s: %w", folder, err)
	}

	return int64(left.Bavail) * left.Bsize, nil //nolint:gosec // No disk has so many bytes.
}

func within(when time.Time, limit time.Duration) bool {
	since := time.Since(when)

	return since >= 0 && since < limit
}

// unkept says that this machine could not write, which alone asks for room: to list and to leave
// files asks for none, so what fails there is the server.
func unkept(err error) bool {
	_, unwritten := errors.AsType[*fs.PathError](err)

	return unwritten || errors.Is(err, errUnkept)
}
