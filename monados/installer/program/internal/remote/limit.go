// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

package remote

import (
	"context"
	"errors"
	"io"
	"time"
)

// stands is how long a command may stand still on a machine that answers: when the machine does
// not, ssh ends by itself.
const stands = 2 * time.Minute

var (
	errAgain = errors.New("restart the machine from the page of the provider, and run this again")
	errStill = errors.New("the machine answers, but a command stood still there for 2 minutes")
)

// moving is an input that shows, each time it is read, that a sending goes on.
type moving struct {
	input io.Reader
	limit *time.Timer
}

func (sent *moving) Read(content []byte) (int, error) {
	sent.limit.Reset(stands)

	return sent.input.Read(content) //nolint:wrapcheck // io.EOF passes as it is.
}

// blame says of a failure that the limit caused it.
func blame(limited context.Context, failure error) error {
	if failure != nil && errors.Is(context.Cause(limited), errStill) {
		return errors.Join(errStill, failure)
	}

	return failure
}
