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
	cutShort  = "stopped before its end: the next start goes on with it"
	patiently = "it waits, and tries again by itself each minute: "
)

// takesUp goes on with the replace that a stop of the server cut. Nobody is there to type it
// again, so a refusal waits here, where it fails no version on trial.
func takesUp(ctx context.Context, host *sets.Host, layout *sets.Layout) error {
	for told := ""; ; {
		again, failure := tries(ctx, host, layout)
		if !again {
			return failure
		}
		if said := failure.Error(); ctx.Err() == nil && said != told {
			told = said
			host.Say(patiently, told)
		}
		select {
		case <-ctx.Done():
			host.Say(cutShort)

			return nil
		case <-time.After(eachTry):
		}
	}
}

// tries says whether a failure is one to try again after. It has no turn while it waits, as an
// update may be what ends that: so it looks for one that waits for an answer before it takes one.
func tries(
	ctx context.Context, host *sets.Host, layout *sets.Layout,
) (again bool, failure error) {
	if trialErr := stays(ctx, host); trialErr != nil {
		return true, trialErr
	}
	began, refusal := false, sets.RefusalError("")
	failure = enters(ctx, host, func() error {
		began = true

		return host.Resume(ctx, layout)
	})
	again = failure != nil && (ctx.Err() != nil || !began || errors.As(failure, &refusal))

	return again, failure
}
