// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Each step stays explicit, and each error names its command.
package sets

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
)

const (
	batch    = "--batch-mode"
	allShut  = "closed: only this stick and the recovery passphrase open the disks in use"
	counting = "%d keys open the system: this stick, the recovery passphrase, and maybe older " +
		"ones. Which those are takes some seconds for each key"
	dropping = "keys that open the system of this server beside this stick and the recovery " +
		"passphrase: %d, in slot %s of sudo cryptsetup luksDump %s. They are those of the older " +
		"sticks, which each copy of one has too, and any added by hand. Once closed they open no " +
		"disk in use any more, and there is no way back. Then only this stick and the recovery " +
		"passphrase do: have that passphrase at hand, as nothing else starts the server if this " +
		"stick does not"
	noOlder = "each of them is the one of this stick or the recovery passphrase: nothing to close"
	several = "%d keys open it, and this stick and the recovery passphrase need two: sudo " +
		"monad-disks stick with the name of this stick, one of " + onUSB + "*, says whether the " +
		"others are older ones, and closes those once you type it"
	shuts   = "close"
	staying = "\nThese do not hold the system in use, and what they may hold of it from before " +
		"still opens with the older keys, so destroy the older sticks all the same:"
	testOnly = "--test-passphrase"
	unclosed = "%w\nthis stick opens the system of this server, and so does each older key that " +
		"was not closed yet: run this again with this stick"
	untouched = "nothing was closed, as " + shuts + " was not typed: the older keys still open " +
		"the system of this server, for whoever has one and a disk of it. Run this again with " +
		"this stick to close them, or destroy the older sticks once the server restarted by itself"
	ways = 2
)

// WrongKey is the status of cryptsetup for a key that does not open.
const WrongKey = 2

var errUnsure = errors.New("which keys are the one of this stick and the recovery passphrase is " +
	"not known")

// closes leaves the stick and the recovery passphrase as the only ways into the system, once the
// person read what stops opening it and typed so: no step brings a key back.
func (host *Host) closes(ctx context.Context, layout *Layout, typed string) error {
	uncut := context.WithoutCancel(ctx)
	slots, failure := host.slots(uncut, layout)
	if failure == nil && len(slots) <= ways {
		return nil
	}
	closed := false
	if failure == nil {
		host.Say(fmt.Sprintf(counting, len(slots)))
		closed, failure = host.leavesTwo(ctx, layout, typed, slots)
	}
	if failure != nil {
		return fmt.Errorf(unclosed, failure)
	}
	if !closed {
		return nil
	}
	host.Say(allShut)

	return host.marks(uncut, layout, nil)
}

// leavesTwo closes each older key, or none: a session that ends before the answer closes none.
func (host *Host) leavesTwo(
	ctx context.Context, layout *Layout, typed string, slots []int,
) (closed bool, failure error) {
	if typed == "" {
		if typed, failure = host.proves(ctx, layout); failure != nil {
			return false, failure
		}
	}
	older, failure := host.older(ctx, layout, typed, slots)
	if failure == nil && len(older) == 0 {
		host.Say(noOlder)

		return false, nil
	}
	agreed := false
	if failure == nil {
		agreed, failure = host.asksToClose(ctx, layout, older)
	}
	if failure != nil && ctx.Err() == nil {
		return false, failure
	}
	if !agreed {
		host.Say(untouched)

		return false, nil
	}

	return true, host.kills(context.WithoutCancel(ctx), layout, typed, older)
}

// asksToClose shows which keys open no disk in use once closed, and the disks that they still open.
func (host *Host) asksToClose(
	ctx context.Context, layout *Layout, older []int,
) (agreed bool, failure error) {
	named := make([]string, 0, len(older))
	for _, slot := range older {
		named = append(named, strconv.Itoa(slot))
	}
	said := fmt.Sprintf(dropping, len(older), strings.Join(named, ", "), layout.locked())
	machine := look(host.Files, host.Namer)
	apart := machine.lagging(layout, func(state string) bool {
		return !strings.Contains(state, inSync)
	})
	if machine.failure != nil {
		return false, machine.failure
	}
	if len(apart) > 0 {
		said += staying + listed + strings.Join(apart, listed)
	}
	host.Say(said)

	return host.agrees(ctx, shuts)
}

// fitsSlot says whether a key opens a slot: any answer but yes and no is an error.
func (host *Host) fitsSlot(
	ctx context.Context, layout *Layout, slot int, given string, key ...string,
) (opens bool, failure error) {
	_, refused := host.Probe(ctx, given, slices.Concat(
		[]string{cryptsetup, unlock, testOnly, "--key-slot=" + strconv.Itoa(slot)}, key,
		[]string{layout.locked()},
	)...)
	var ended interface{ ExitCode() int }
	if errors.As(refused, &ended) && ended.ExitCode() == WrongKey {
		return false, nil
	}

	return refused == nil, refused
}

func (host *Host) kills(ctx context.Context, layout *Layout, typed string, older []int) error {
	for _, slot := range older {
		_, killErr := host.Run(ctx, typed, cryptsetup, "luksKillSlot", batch, piped,
			layout.locked(), strconv.Itoa(slot))
		if killErr != nil {
			return killErr
		}
	}

	return nil
}

// older gives the slots that neither the passphrase nor the stick opens.
func (host *Host) older(
	ctx context.Context, layout *Layout, typed string, slots []int,
) ([]int, error) {
	others, unsure := host.others(ctx, layout, slots, typed, piped)
	if unsure != nil {
		return nil, unsure
	}

	return host.others(ctx, layout, others, "", layout.key()...)
}

// others gives the slots that a key does not open, once it opened one: else its own could be there.
func (host *Host) others(
	ctx context.Context, layout *Layout, slots []int, given string, key ...string,
) ([]int, error) {
	var left []int
	for _, slot := range slots {
		opens, unsure := host.fitsSlot(ctx, layout, slot, given, key...)
		if unsure != nil {
			return nil, unsure
		}
		if !opens {
			left = append(left, slot)
		}
	}
	if len(left) == len(slots) {
		return nil, errUnsure
	}

	return left, nil
}

// slots gives the number of each key that opens the system. It takes no lock, which the unit of the
// monthly try cannot write: LUKS checks the sum of what it reads.
func (host *Host) slots(ctx context.Context, layout *Layout) ([]int, error) {
	printed, readErr := host.Read(ctx, "", cryptsetup, "luksDump", "--dump-json-metadata",
		noLocks, layout.locked())
	if readErr != nil {
		return nil, readErr
	}
	var header struct {
		Slots map[int]any `json:"keyslots"`
	}
	if decodeErr := json.Unmarshal([]byte(printed), &header); decodeErr != nil {
		return nil, fmt.Errorf("read which keys open the system: %w", decodeErr)
	}

	return slices.Sorted(maps.Keys(header.Slots)), nil
}

// locked is the array that LUKS closes, with the system in it.
func (layout *Layout) locked() string {
	return "/dev/" + layout.Sets[system].Array
}
