// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // As in arrival.go.
package arrival

import (
	"context"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/history"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/place"
)

// Alone brings the folder from one state to another when it has no history that could say
// so. On a ClashError the owner wrote the same lines meanwhile: it is as they left it.
func (arrival *Arrival) Alone(ctx context.Context, was, gets string) error {
	ctx = context.WithoutCancel(ctx)

	clash, err := arrival.land(ctx, was, gets)
	if err != nil {
		return err
	}
	if len(clash) == 0 {
		return place.Settle(arrival.Folder)
	}
	if _, err = arrival.land(ctx, gets, was); err != nil {
		return err
	}

	return &history.ClashError{Files: clash}
}
