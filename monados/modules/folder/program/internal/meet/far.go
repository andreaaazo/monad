// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // As in meet.go.
package meet

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"net/netip"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/tunnel"
)

// Rare is how often a server away from home is asked with no other need, by a machine on the air.
const rare = 6 * time.Hour

// moment is what there is now to ask the servers for.
type moment struct {
	// Visits are the last one of each server since the machine started.
	visits map[string]*visit
	// Sealed is what each server should have.
	sealed string
	// Links are the cards on a network.
	links []tunnel.Link
	// OnAir says that a radio is on one, which may be a strange one.
	onAir bool
}

// visit is when a server was visited, whatever came of it.
type visit struct {
	At time.Time `json:"at"`
	// What is what it should have had.
	What string `json:"what"`
	// Links are the cards that were on a network, by which a server away is asked again once one
	// comes to another, as when the machine wakes.
	Links []tunnel.Link `json:"links"`
}

// IsFar says whether a server is away from home: whoever carries the packets there knows this
// machine again by its address, on any network.
func IsFar(address string) bool {
	at, err := netip.ParseAddr(address)

	return err == nil && !at.IsPrivate() && !at.IsLoopback() && !at.IsLinkLocalUnicast()
}

// now is what there is to ask for. A machine with no IPv6 has no cards in the list that it reads:
// it asks for the other reasons.
func (carrier *Carrier) now(among *among) (*moment, error) {
	now := &moment{onAir: tunnel.OnAir(carrier.Root), sealed: among.sealed()}
	content, err := os.ReadFile(filepath.Join(carrier.Run, since))
	if err != nil || json.Unmarshal(content, &now.visits) != nil || now.visits == nil {
		now.visits = make(map[string]*visit)
	}
	now.links, err = tunnel.Links(carrier.Root)
	if errors.Is(err, fs.ErrNotExist) {
		err = nil
	}

	return now, err
}

// begins notes the servers of a round before it visits them: one that ends the round, or a disk
// that keeps nothing of it, does not start it again at each look. Until its visit ends well, each
// has nothing of this machine, also for a round that is killed.
func (round *round) begins(servers []other) error {
	for _, server := range servers {
		round.now.visits[server.name] = &visit{
			At: time.Now(), Links: round.now.links, What: round.now.sealed,
		}
		round.last.answer(server.name).Left = ""
	}

	err := write(filepath.Join(round.Run, since), round.now.visits)
	if err != nil {
		return err
	}

	return round.keeps(round.last)
}

// dues are the servers that a round visits: each at home that has a way, and one away when it is
// due.
func (carrier *Carrier) dues(
	ctx context.Context,
	among *among,
	now *moment,
	last *carried,
) []other {
	return slices.DeleteFunc(slices.Clone(among.servers), func(server other) bool {
		return !carrier.Way(ctx, server.Address) || carrier.Far(server.Address) &&
			!carrier.due(ctx, &server, now, last.Servers[server.name])
	})
}

// due says whether a server gets a visit now: at a start, for something new at once, and else not
// within ten minutes of the last one, whatever happens. Then one that did not get all, and one at
// home, as it costs nothing and only who is there sees it. On the air one away for a reason alone,
// as each visit tells a strange network whose machine this is: a cable is the one of home. Each has
// its own turn: one may be out of reach while another is not.
func (carrier *Carrier) due(
	ctx context.Context,
	server *other,
	now *moment,
	found *answer,
) bool {
	if !carrier.Way(ctx, server.Address) {
		return false
	}
	was := now.visits[server.name]
	if was == nil || was.What != now.sealed {
		return true
	}
	if within(was.At, again) {
		return false
	}

	return !found.hasAll(now.sealed) || !carrier.Far(server.Address) || !now.onAir ||
		now.joined(was.Links) || !within(was.At, rare)
}

// joined says whether a card came to a network since a visit: Ups holds its number too.
func (now *moment) joined(before []tunnel.Link) bool {
	return slices.ContainsFunc(now.links, func(link tunnel.Link) bool {
		return !slices.ContainsFunc(before, func(was tunnel.Link) bool {
			return was.Ups == link.Ups
		})
	})
}
