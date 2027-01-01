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
	"log"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/command"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/device"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/history"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/notice"
)

const (
	again  = 10 * time.Minute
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

	// Way says whether this machine has a way to an address.
	Way func(ctx context.Context, address string) bool
	// Opens is the private key that opens what was sealed for this device. On a workstation it
	// is an open file, on which this program has no right: it hands it to age alone.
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
		Door: door, Largest: largest, Meet: one, Patience: minutes * time.Minute,
		Room: history.Room{Largest: largest, Memory: memory, Time: minutes * time.Minute},
	}
}

// carried is what the last round of the servers found.
type carried struct {
	At time.Time `json:"at"`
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
	// Large says that what it had to leave has no room on a server.
	Large bool `json:"large"`
}

// answer is when a server last did its part, and how the last round found it. What it lists
// counts for it alone: one that lies stops no other.
type answer struct {
	Reached time.Time `json:"reached"`
	// Strange is since when a file is there of a device that this one does not know. It may be
	// one that came in while this machine was off.
	Strange map[string]time.Time `json:"strange"`
	// Tries is how often each file did not open: a disk that was full for a moment is no reason
	// to leave it for ever.
	Tries map[string]int `json:"tries"`
	// Closed says that it knows no key of this device.
	Closed bool `json:"closed"`
	Missed bool `json:"missed"`
}

// Ask asks for a round of the servers when there is a need for one: a change that they do
// not have, a device that comes or goes, a machine that just started, or ten minutes without
// any. A machine with no way to them asks nothing.
func (carrier *Carrier) Ask(ctx context.Context) error {
	among, err := carrier.among(ctx)
	if err != nil || !slices.ContainsFunc(among.servers, func(server other) bool {
		return carrier.Way(ctx, server.Address)
	}) {
		return err
	}
	last := carrier.recall()
	_, started := os.Stat(filepath.Join(carrier.Run, since))
	if last.Tried == among.sealed() && within(last.At, again) && started == nil {
		return nil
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

	var said []notice.Notice

	last := carrier.recall()
	for _, server := range among.servers {
		text := last.Servers[server.name].text(server.name)
		if text != "" {
			said = append(said, silent(device.Place(server.name), text)...)
		}
	}
	if last.Fails != "" {
		said = append(said, notice.Notice{
			Kind: notice.Failed,
			Text: "The folder cannot be sealed, so your servers keep an older one: " + last.Fails,
		})
	}
	if len(among.servers) > 0 && among.tip != "" && len(among.opens) == 0 {
		said = append(said, notice.Notice{
			Kind: notice.Silent,
			Text: "No server gets the folder, since nobody else could open it. Copy it to a " +
				"stick once: \"Copy Your Folder to a Stick\" of monados/installer/README.md says " +
				"how.",
		})
	}
	if last.Large {
		said = append(said, notice.Notice{Kind: notice.Refused, Text: fmt.Sprintf(
			"The folder with its history is larger than %d MiB, sealed, so no server gets it: "+
				"look for a large file in it with git log --stat.", carrier.Largest/mebibyte,
		)})
	}

	return said, nil
}

// Round leaves the folder on each server, and takes what the other devices left there. One
// server or one file that fails stops no other.
func (carrier *Carrier) Round(ctx context.Context) error {
	err := done(ctx, filepath.Join(carrier.Run, wants))
	if err == nil {
		err = write(filepath.Join(carrier.Run, since), struct{}{})
	}
	if err != nil {
		return err
	}
	among, err := carrier.among(ctx)
	if err != nil || len(among.servers) == 0 {
		return err
	}
	last := carrier.recall()
	last.At, last.Tried = time.Now(), among.sealed()
	last.forget(among)
	round := &round{Carrier: carrier, among: among, last: last}
	sealErr := round.seal(ctx)
	for past, server := range among.servers {
		part, end := share(ctx, len(among.servers)-past)
		round.visit(part, &server)
		end()

		if err = errors.Join(ctx.Err(), carrier.keeps(last)); err != nil {
			return errors.Join(sealErr, err)
		}
	}

	return sealErr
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
}

// visit is one server.
func (round *round) visit(ctx context.Context, server *other) {
	if !round.Way(ctx, server.Address) {
		return
	}
	err := round.serve(ctx, server)
	if errors.Is(ctx.Err(), context.Canceled) {
		return
	}
	if err != nil {
		log.Printf(failed, server.name, err)
	}
	round.last.answer(server.name).settle(err)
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

// lists drops what is known of the files that a server no longer has.
func (answer *answer) lists(names []string) {
	maps.DeleteFunc(answer.Strange, func(name string, _ time.Time) bool {
		return !slices.Contains(names, name)
	})
	maps.DeleteFunc(answer.Tries, func(name string, _ int) bool {
		return !slices.Contains(names, name)
	})
}

// settle notes how a round found a server.
func (answer *answer) settle(err error) {
	ended, ends := errors.AsType[*command.EndError](err)
	answer.Missed = err != nil
	answer.Closed = ends && strings.Contains(ended.Said, "Permission denied (")
	if err == nil {
		answer.Reached = time.Now()
	}
}

// text is what the owner has to do about a server, or nothing.
func (answer *answer) text(name string) string {
	cure := " Turn it on. If it has another address, or another SSH key since it was installed " +
		"again, write it in " + device.Place(name) + "."

	switch {
	case answer == nil || !answer.Missed:
		return ""
	case answer.Closed:
		return name + " does not let this machine in yet, so it carries the folder for the " +
			"others alone. From a machine that it lets in, update it: \"Update a Server\" of " +
			"monados/README.md says how."
	case answer.Reached.IsZero():
		return "This machine never left the folder on " + name + "." + cure
	case time.Since(answer.Reached) > long:
		return "This machine last left the folder on " + name + " on " +
			answer.Reached.Format(time.DateOnly) + "." + cure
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

func within(when time.Time, limit time.Duration) bool {
	since := time.Since(when)

	return since >= 0 && since < limit
}
