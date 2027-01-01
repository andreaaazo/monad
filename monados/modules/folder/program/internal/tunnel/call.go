// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package tunnel finds the other devices of an owner on the networks of this one, with no
// name asked to anybody, and talks to them alone: a stranger gets no packet.
//
//nolint:maintidx,wrapcheck // Each error names what failed.
package tunnel

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
	"os"
	"slices"
	"time"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/device"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/place"
)

const (
	// Looks are the packets that a device sends for each other one when a link comes up.
	Looks = 5

	again    = 2
	alive    = 3 * time.Minute
	answer   = time.Second
	blink    = 50 * time.Millisecond
	longest  = 6 * time.Second
	readable = 0o644
)

// Kernel is what a call needs of WireGuard.
type Kernel interface {
	add(ctx context.Context, public string) error
	drop(ctx context.Context, public string) error
	knock(ctx context.Context, public string) error
	peers(ctx context.Context) (map[string]peer, error)
	turn(ctx context.Context, public, link string) error
}

// Called is what the calls found.
type Called struct {
	// Links is where each device was looked for.
	Links map[string]*Asked `json:"links"`
	// Here are the devices that the last call left within reach.
	Here []string `json:"here"`
}

// Asked is who was looked for on a link, since it came up.
type Asked struct {
	// Later is when to look for who talked as the link came up: the session is over then.
	Later map[string]time.Time `json:"later"`
	Ups   string               `json:"ups"`
	// Whom are the devices that were looked for.
	Whom []string `json:"whom"`
}

// Remember reads what the calls found. What does not read is nothing: it costs five
// packets more.
func Remember(file string) *Called {
	called := &Called{}

	content, err := os.ReadFile(file) //nolint:gosec // The file is of this program.
	if err != nil || json.Unmarshal(content, called) != nil {
		return &Called{}
	}

	return called
}

// Unasked says whether one of the devices was not yet looked for on a link that came up,
// but for those that it is too early to look for.
func (called *Called) Unasked(links []Link, publics []string) bool {
	for _, link := range links {
		asked := called.on(link)
		for _, public := range publics {
			wait := time.Until(asked.Later[public])
			if !slices.Contains(asked.Whom, public) && (wait <= 0 || wait > alive) {
				return true
			}
		}
	}

	return false
}

func (called *Called) keep(file string) error {
	content, err := json.Marshal(called)
	if err != nil {
		return err
	}

	return place.Write(file, content, readable)
}

// on is who was looked for on a link since it came up.
func (called *Called) on(link Link) *Asked {
	if asked := called.Links[link.Name]; asked != nil && asked.Ups == link.Ups {
		return asked
	}

	return &Asked{}
}

// Call looks for each device where it was not looked for yet, and where it was last heard.
// Whom it does not find is left with an address of this machine, so nothing more leaves
// for them. None is taken away and added again: the kernel would forget which packets of
// theirs are old, and answer a stranger who recorded one.
func Call(
	ctx context.Context,
	kernel Kernel,
	links []Link,
	publics []string,
	file string,
) (err error) {
	before := Remember(file)
	if keepErr := (&Called{Links: before.Links}).keep(file); keepErr != nil {
		return keepErr
	}
	known, err := settle(ctx, kernel, publics)
	if err != nil {
		return err
	}
	search := &search{
		after: &Called{Links: make(map[string]*Asked)}, found: make(map[string]bool),
		kernel: kernel, sought: make(map[string]*hunt),
	}
	for _, link := range links {
		search.begin(link, before.on(link).Whom, known, publics)
	}

	defer func() { err = errors.Join(err, search.silence(context.WithoutCancel(ctx))) }()

	if runErr := search.run(ctx); runErr != nil {
		return runErr
	}
	if known, err = kernel.peers(ctx); err != nil {
		return err
	}
	for _, public := range publics {
		if known[public].talks() || search.found[public] {
			search.after.Here = append(search.after.Here, public)
		}
	}

	return search.after.keep(file)
}

// hunt is the search of one device: when it was heard before, the link of the last packet, and of
// each still to send.
type hunt struct {
	heard time.Time
	left  time.Time
	last  string
	links []string
	sent  int64
}

// search is one call: the devices still sought, and what it found.
type search struct {
	kernel Kernel
	after  *Called
	found  map[string]bool
	sought map[string]*hunt
}

// begin says whom to look for on a link: who was not yet, and who was last heard there.
// One that talks is left alone, and is looked for later where it was not yet: it may talk
// from a network that this machine has left. So is one heard as lately whose address was lost: the
// kernel sends it no new greeting before its session is over.
func (search *search) begin(link Link, asked []string, known map[string]peer, publics []string) {
	after := &Asked{Later: make(map[string]time.Time), Ups: link.Ups}
	search.after.Links[link.Name] = after

	for _, public := range publics {
		before, one := slices.Contains(asked, public), known[public]
		switch {
		case one.fresh() && (!before || !one.talks()):
			after.Later[public] = one.heard.Add(alive)

			continue
		case one.talks():
		case !before:
			search.seek(public, link.Name, Looks, one)
		case one.link == link.Name:
			search.seek(public, link.Name, again, one)
		default:
		}
		after.Whom = append(after.Whom, public)
	}
}

// follow goes on with a device, by what the kernel now says of it.
func (search *search) follow(ctx context.Context, public string, one peer) error {
	hunt := search.sought[public]
	switch {
	case one.talks():
		delete(search.sought, public)
	case one.sent > hunt.sent && len(hunt.links) > 0:
		hunt.left, hunt.last, hunt.sent = time.Now(), hunt.links[0], one.sent
		hunt.links = hunt.links[1:]
		if len(hunt.links) > 0 {
			return search.move(ctx, public, hunt.links[0])
		}
	case len(hunt.links) == 0 && time.Since(hunt.left) >= answer:
		defer delete(search.sought, public)

		return search.move(ctx, public, "")
	default:
	}

	return nil
}

// move gives a device its next address, then looks whether it was heard before that: its own
// address was written over, so it gets back the link of the last packet. The kernel takes its
// address again from its next word.
func (search *search) move(ctx context.Context, public, link string) error {
	if err := search.kernel.turn(ctx, public, link); err != nil {
		return err
	}
	known, err := search.kernel.peers(ctx)
	if err != nil {
		return err
	}
	one, hunt := known[public], search.sought[public]
	if !one.fresh() || one.heard.Equal(hunt.heard) {
		return nil
	}
	search.found[public] = true
	delete(search.sought, public)
	if one.talks() {
		return nil
	}

	return search.kernel.turn(ctx, public, hunt.last)
}

// run looks for all the devices at once. The kernel repeats a packet by itself, five
// seconds after the last: only its address is changed between two.
func (search *search) run(ctx context.Context) error {
	end, err := search.start(ctx)
	if err != nil {
		return err
	}
	for len(search.sought) > 0 && time.Now().Before(end) {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(blink):
		}
		if stepErr := search.step(ctx); stepErr != nil {
			return stepErr
		}
	}

	return nil
}

// seek spreads the packets of a device on a link among those on the others.
func (search *search) seek(public, link string, looks int, one peer) {
	sought := search.sought[public]
	if sought == nil {
		sought = &hunt{heard: one.heard}
		search.sought[public] = sought
	}
	step := 1 + len(sought.links)/looks
	for look := range looks {
		sought.links = slices.Insert(sought.links, min(look*step+step-1, len(sought.links)), link)
	}
}

// silence leaves whom nobody heard with an address that no network carries.
func (search *search) silence(ctx context.Context) error {
	var err error
	for public := range search.sought {
		err = errors.Join(err, search.kernel.turn(ctx, public, ""))
	}

	return err
}

// start sends the first packet to each device, once its count is known, and says when the
// search is over.
func (search *search) start(ctx context.Context) (time.Time, error) {
	end := time.Now()
	for public, hunt := range search.sought {
		hunt.last = hunt.links[0]
		if err := search.move(ctx, public, hunt.last); err != nil {
			return end, err
		}
		if last := time.Now().Add(time.Duration(len(hunt.links)) * longest); last.After(end) {
			end = last
		}
	}
	known, err := search.kernel.peers(ctx)
	if err != nil {
		return end, err
	}
	for public, hunt := range search.sought {
		hunt.sent = known[public].sent
		if knockErr := search.kernel.knock(ctx, public); knockErr != nil {
			return end, knockErr
		}
	}

	return end, nil
}

// step reads what the kernel sent and heard since the last one.
func (search *search) step(ctx context.Context) error {
	known, err := search.kernel.peers(ctx)
	if err != nil {
		return err
	}
	for public := range maps.Clone(search.sought) {
		if followErr := search.follow(ctx, public, known[public]); followErr != nil {
			return followErr
		}
	}

	return nil
}

// talks says whether the kernel still holds a session with the device: to look for it
// anew would cut what it is taking.
func (one peer) talks() bool { return one.link != "" && one.fresh() }

// fresh says whether the device was heard as lately as a session lasts.
func (one peer) fresh() bool {
	age := time.Since(one.heard)

	return age >= 0 && age < alive
}

// settle makes the kernel know the devices of the folder and no other.
func settle(ctx context.Context, kernel Kernel, publics []string) (map[string]peer, error) {
	known, err := kernel.peers(ctx)
	if err != nil {
		return nil, err
	}
	gone := maps.Clone(known)
	for _, public := range publics {
		delete(gone, public)
		err = device.CheckMeets(public)
		if _, there := known[public]; err == nil && !there {
			err = kernel.add(ctx, public)
		}
		if err != nil {
			return nil, err
		}
	}
	for public := range gone {
		if dropErr := kernel.drop(ctx, public); dropErr != nil {
			return nil, dropErr
		}
	}

	return known, nil
}
