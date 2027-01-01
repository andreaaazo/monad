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

// takesUp goes on with the replace that a stop of the server cut. Nobody is there to type it
// again, so a refusal waits here, where it fails no version on trial. What the kernel says for
// nothing is asked each minute; a try that read the disks waits twice as long as the one before,
// until the kernel refuses one, as something changes then. A deployment may be what ends the wait,
// so it reads what is declared each time.
func takesUp(ctx context.Context, host *sets.Host, layout *sets.Layout) error {
	pause, rest, told := eachTry, time.Duration(0), ""
	for {
		if declared, readErr := sets.Declared(host.Files); readErr == nil {
			layout = declared
		}
		failure := host.Bars(layout)
		switch {
		case failure != nil:
			pause, rest = eachTry, 0
		case rest <= 0:
			again, read, tried := tries(ctx, host, layout)
			if !again {
				return tried
			}
			if failure = tried; read {
				pause, rest = min(2*pause, lastTry), pause
			}
		default:
		}
		if failure != nil && ctx.Err() == nil && failure.Error() != told {
			told = failure.Error()
			host.Say(patiently, told)
		}
		select {
		case <-ctx.Done():
			host.Say(cutShort)

			return nil
		case <-time.After(eachTry):
			rest -= eachTry
		}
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
