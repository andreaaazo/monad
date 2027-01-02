// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Each error says what it stops.
package main

import (
	"context"
	"errors"
	"time"

	"github.com/andreaaazo/monad/monados/modules/disks/program/internal/sets"
)

const (
	eachTry   = time.Minute
	lastTry   = time.Hour
	cutShort  = "stopped before its end: the next start goes on with it"
	patiently = "it waits, and tries again by itself: "
)

// vigil is a replace that waits: until when it leaves the disks alone, for how long after the next
// try, and what it said last.
type vigil struct {
	host   *sets.Host
	layout *sets.Layout
	told   string
	pause  time.Duration
	rest   time.Duration
}

// takesUp goes on with the replace that a stop of the server cut. Nobody is there to type it
// again, so a refusal waits here, where it fails no version on trial.
func takesUp(ctx context.Context, host *sets.Host, layout *sets.Layout) error {
	held := &vigil{host: host, layout: layout, told: "", pause: eachTry, rest: 0}
	for {
		again, failure := held.round(ctx)
		if !again {
			return failure
		}
		held.says(ctx, failure)
		select {
		case <-ctx.Done():
			host.Say(cutShort)

			return nil
		case <-time.After(eachTry):
			held.rest -= eachTry
		}
	}
}

// round asks each minute what the kernel says for nothing. A try that read the disks waits twice as
// long as the one before, until the kernel refuses one, as something changes then. A deployment may
// be what ends the wait, so it reads what is declared each time.
func (held *vigil) round(ctx context.Context) (again bool, failure error) {
	if declared, readErr := sets.Declared(held.host.Files); readErr == nil {
		held.layout = declared
	}
	if failure = held.host.Bars(ctx, held.layout); failure != nil {
		held.pause, held.rest = eachTry, 0

		return true, failure
	}
	if held.rest > 0 {
		return true, nil
	}
	again, read, failure := tries(ctx, held.host, held.layout)
	if read {
		held.pause, held.rest = min(2*held.pause, lastTry), held.pause
	}

	return again, failure
}

// says tells why it waits, once for each reason.
func (held *vigil) says(ctx context.Context, failure error) {
	if failure != nil && ctx.Err() == nil && failure.Error() != held.told {
		held.told = failure.Error()
		held.host.Say(patiently, held.told)
	}
}

// tries says whether a failure is one to try again after, and whether it read the disks. It has no
// turn while it waits, as an update may be what ends that: so it looks for one that waits for an
// answer before it takes one.
func tries(
	ctx context.Context, host *sets.Host, layout *sets.Layout,
) (again, read bool, failure error) {
	if trialErr := stays(ctx, host); trialErr != nil {
		return true, false, trialErr
	}
	refusal := sets.RefusalError("")
	failure = enters(ctx, host, func() error {
		read = true

		return host.Resume(ctx, layout)
	})
	again = failure != nil && (ctx.Err() != nil || !read || errors.As(failure, &refusal))

	return again, read, failure
}
