// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,maintidx,wrapcheck // As in history_test.go.
package history_test

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/history"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/place"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/trial"
)

// TestOnlyWhoHoldsTheFolderClearsIt is a look at work while a device gives something, and the round
// of
// the servers begins: what it made has no name until its end, and stays. Once it ended that goes.
func TestOnlyWhoHoldsTheFolderClearsIt(t *testing.T) {
	t.Parallel()

	device, kept, passing := full(t)
	release, err := place.Alone(filepath.Join(device.State, history.Held))
	if err != nil {
		t.Fatal(err)
	}
	for who, asks := range map[string]func(context.Context) error{
		"a device": func(ctx context.Context) error { return gives(ctx, kept) },
		"a round":  kept.Takes,
	} {
		asked := asks(t.Context())
		if has, hasErr := kept.Has(t.Context(), passing); !errors.Is(asked, history.ErrFull) ||
			!has || hasErr != nil {
			t.Errorf("%s is told %v, and it is there: %v, %v", who, asked, has, hasErr)
		}
	}
	err = errors.Join(release(), kept.Takes(t.Context()))
	if has, hasErr := kept.Has(t.Context(), passing); err != nil || has || hasErr != nil {
		t.Errorf("once it ended it is there: %v, %v, %v", has, err, hasErr)
	}
}

// TestNothingGoesWhileADeviceGives is a look while a visit works: it may name what was here already
// with no name. The next visit, which asks before it begins, finds the room made.
func TestNothingGoesWhileADeviceGives(t *testing.T) {
	t.Parallel()

	device, kept, passing := full(t)
	release, err := place.Alone(filepath.Join(device.State, "history", "taking"))
	if err != nil {
		t.Fatal(err)
	}
	asked := kept.Full(t.Context())
	has, err := kept.Has(t.Context(), passing)
	if err = errors.Join(err, release()); !errors.Is(asked, history.ErrFull) || !has || err != nil {
		t.Errorf("a look is told %v, and it is there: %v, %v", asked, has, err)
	}
	asked = gives(t.Context(), kept)
	has, err = kept.Has(t.Context(), passing)
	if errors.Is(asked, history.ErrFull) || has || err != nil {
		t.Errorf("the next visit is told %v, and it is there: %v, %v", asked, has, err)
	}
}

// TestTheHalfOfAVisitTakesNoRoom is what came of a large one that was cut in the middle: the next
// one
// takes it away before it asks for room.
func TestTheHalfOfAVisitTakesNoRoom(t *testing.T) {
	t.Parallel()

	device, kept := begin(t)
	sign(t, kept, "one")
	half := filepath.Join(device.State, "history", "objects", "pack", "tmp_pack_half")
	trial.Fill(t, filepath.Dir(half), map[string]string{filepath.Base(half): ""})
	if err := os.Truncate(half, 1<<30); err != nil {
		t.Fatal(err)
	}
	asked := gives(t.Context(), kept)
	if _, err := os.Stat(
		half,
	); errors.Is(asked, history.ErrFull) ||
		!errors.Is(err, fs.ErrNotExist) {
		t.Errorf("the next visit is told %v, and of the half: %v", asked, err)
	}
}

// full is a history that takes no more, hours later, for an object that nothing names.
func full(t *testing.T) (device *trial.Device, kept *history.History, passing string) {
	t.Helper()

	device, kept = begin(t)
	sign(t, kept, "one")
	device.Write("film", "half of it\n")
	here(t, kept)
	passing = device.Git("hash-object", "film")
	swells(t, device, passing)
	device.Rests()

	return device, kept, passing
}

// gives is a visit to a device that does not answer.
func gives(ctx context.Context, kept *history.History) error {
	return kept.Take(ctx, "lap", "x", "false")
}
