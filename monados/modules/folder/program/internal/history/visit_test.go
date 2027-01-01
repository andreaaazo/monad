// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,maintidx // As in history_test.go.
package history_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/history"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/place"
)

// TestOnlyWhoHoldsTheFolderClearsIt is a look at work while a device gives something, and the round
// of
// the servers begins: what it made has no name until its end, and stays. Once it ended that goes.
func TestOnlyWhoHoldsTheFolderClearsIt(t *testing.T) {
	t.Parallel()

	device, kept := begin(t)
	sign(t, kept, "one")
	device.Write("film", "half of it\n")
	here(t, kept)
	passing := device.Git("hash-object", "film")
	swells(t, device, passing)
	device.Rests()
	release, err := place.Alone(filepath.Join(device.State, history.Held))
	if err != nil {
		t.Fatal(err)
	}
	for who, asks := range map[string]func(ctx context.Context) error{
		"a device": func(ctx context.Context) error { return kept.Take(ctx, "lap", "x", "false") },
		"a round":  kept.Takes,
	} {
		asked := asks(t.Context())
		has, hasErr := kept.Has(t.Context(), passing)
		if !errors.Is(asked, history.ErrFull) || !has || hasErr != nil {
			t.Errorf("%s is told %v, and it is there: %v, %v", who, asked, has, hasErr)
		}
	}
	err = errors.Join(release(), kept.Takes(t.Context()))
	if has, hasErr := kept.Has(t.Context(), passing); err != nil || has || hasErr != nil {
		t.Errorf("once it ended it is there: %v, %v, %v", has, err, hasErr)
	}
}
