// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // As in meet.go.
package meet

import (
	"context"
	"errors"
	"fmt"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/history"
)

var (
	errShut = errors.New("does not open")
	errSlow = errors.New("it took too long")
)

// Gather takes into the history what the devices of a state of the folder left on its
// servers, and says the last change that each one gave, and why a server did not do its part.
// It leaves nothing there, and takes nothing away. Asked again, it takes only what is new.
func (carrier *Carrier) Gather(
	ctx context.Context,
	state string,
) (gave, missed map[string]string, err error) {
	among := &among{marks: make(map[string]string), signs: make(map[string]string)}
	if readErr := carrier.read(ctx, state, nil, among); readErr != nil {
		return nil, nil, readErr
	}
	gave, missed = make(map[string]string), make(map[string]string)
	round := &round{Carrier: carrier, among: among, last: carrier.recall()}
	for _, server := range among.servers {
		if why := round.gather(ctx, &server); why != nil {
			missed[server.name] = brief(why)
		}
	}
	for name := range among.signs {
		change, givenErr := carrier.History.Given(ctx, history.Met+name)
		if givenErr != nil {
			return nil, nil, givenErr
		}
		if change != "" {
			gave[name] = change
		}
	}

	return gave, missed, carrier.keeps(round.last)
}

// gather is one server, within its time.
func (round *round) gather(ctx context.Context, server *other) error {
	part, end := context.WithTimeout(ctx, round.Patience)
	defer end()

	why := round.each(part, server)
	if why != nil && part.Err() != nil {
		return errSlow
	}

	return why
}

// each is all that a server has of the devices, and the first reason why one is missing.
func (round *round) each(ctx context.Context, server *other) error {
	names, err := round.list(ctx, server)
	come, _ := round.sort(round.last.answer(server.name), names)
	for _, file := range come {
		failed := round.take(ctx, server, &file)
		if _, opened := round.last.Done[file.name]; failed == nil && !opened {
			failed = fmt.Errorf("what %s left there %w", file.owner, errShut)
			if fault := round.lacks(ctx); fault != nil {
				failed = fmt.Errorf("%w, since %w", failed, fault)
			}
		}
		if err == nil {
			err = failed
		}
	}

	return err
}
