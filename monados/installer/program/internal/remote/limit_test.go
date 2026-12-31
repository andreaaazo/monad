// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:godoclint,maintidx,wrapcheck // Test names and fixtures are the executable specification.
package remote

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

const (
	readsAll = "sh -c 'exec sh -s'"
	sends    = "cat >/dev/shm/monados/kexec "
	twice    = 2 * time.Minute
)

// frozen is a site where a command stands still: ssh goes on until something stops it.
type frozen struct {
	*site

	still  string
	pieces int
	ends   bool
	gap    time.Duration
}

func TestACommandThatStandsStillIsLeftAfterTwoMinutes(t *testing.T) {
	t.Parallel()

	for still, isCleaned := range map[string]bool{
		"sh -c 'id -u'": false, readsAll: false, empty: true, sends: true, leave: true,
	} {
		trial := &frozen{site: newSite(t), still: still}
		lasted, reachErr := trial.reach(t, time.Hour)
		if !errors.Is(reachErr, errStill) || !errors.Is(reachErr, errAgain) ||
			errors.Is(reachErr, errDirty) || lasted != twice {
			t.Errorf("%s: it is left by %v, after %v", still, reachErr, lasted)
		}
		if strings.HasSuffix(trial.calls[len(trial.calls)-1], clean) != isCleaned {
			t.Errorf("%s: it ends by %q", still, trial.calls[len(trial.calls)-1])
		}
	}
}

// The file sent is of five bytes: the sixth piece is its end, after which ssh may still stand
// still.
func TestASendingMayBeSlowButNotStill(t *testing.T) {
	t.Parallel()

	const slow = twice - time.Second

	for name, test := range map[string]struct {
		want   error
		lasted time.Duration
		pieces int
		ends   bool
	}{
		"nothing is taken":       {errStill, twice, 0, false},
		"it stops halfway":       {errStill, 2*slow + twice, 3, false},
		"it stops after its end": {errStill, 5*slow + twice, 6, false},
		"it is slow":             {nil, 0, 6, true},
	} {
		trial := &frozen{
			site: newSite(t), still: sends, pieces: test.pieces, ends: test.ends, gap: slow,
		}
		lasted, reachErr := trial.reach(t, time.Hour)
		if !errors.Is(reachErr, test.want) || test.want != nil && lasted != test.lasted {
			t.Errorf("%s: Reach() = %v, after %v", name, reachErr, lasted)
		}
	}
}

func TestTheLimitHidesNoOtherEnd(t *testing.T) {
	t.Parallel()

	for _, still := range []string{readsAll, sends, leave} {
		trial := &frozen{site: newSite(t), still: still}
		lasted, reachErr := trial.reach(t, time.Minute)
		if reachErr == nil || errors.Is(reachErr, errStill) || lasted != time.Minute {
			t.Errorf("%s: the person stops it: %v, after %v", still, reachErr, lasted)
		}
	}

	trial := &frozen{site: newSite(t), still: enter}
	if lasted, reachErr := trial.reach(t, time.Hour); !errors.Is(reachErr, errSilent) ||
		lasted != 3*time.Minute {
		t.Errorf("a system in memory that is mute: %v, after %v", reachErr, lasted)
	}
}

func TestAServerThatIsBeingInstalledIsNotToldToRestart(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		trial := &frozen{site: newSite(t), still: "sh -c '" + restart + "'"}
		inside := &Inside{memory: &machine{programs: trial, address: address, user: administrator}}
		leaveErr := inside.Leave(t.Context())
		if !errors.Is(leaveErr, errStill) || errors.Is(leaveErr, errAgain) {
			t.Errorf("Leave() = %v", leaveErr)
		}
	})
}

func TestACommandThatEndsWellAsTheLimitComesIsNoFailure(t *testing.T) {
	t.Parallel()

	limited, stop := context.WithCancelCause(t.Context())
	stop(errStill)
	if failure := blame(limited, nil); failure != nil {
		t.Errorf("a command that ended well fails: %v", failure)
	}
}

func (trial *frozen) Read(
	ctx context.Context, input, name string, arguments ...string,
) ([]byte, error) {
	printed, readErr := trial.site.Read(ctx, input, name, arguments...)
	if name != secureShell || arguments[len(arguments)-1] != trial.still {
		return printed, readErr
	}
	<-ctx.Done()

	return nil, errors.Join(errAway, ctx.Err())
}

func (trial *frozen) Send(
	ctx context.Context, input io.Reader, name string, arguments ...string,
) error {
	if !strings.Contains(arguments[len(arguments)-1], trial.still) {
		return trial.site.Send(ctx, input, name, arguments...)
	}
	for piece := range trial.pieces {
		if piece > 0 {
			time.Sleep(trial.gap)
		}
		if _, readErr := input.Read(make([]byte, 1)); errors.Is(readErr, io.EOF) && trial.ends {
			return ctx.Err()
		}
	}
	<-ctx.Done()

	return errors.Join(errAway, ctx.Err())
}

func (trial *frozen) reach(
	t *testing.T, leaves time.Duration,
) (lasted time.Duration, failure error) {
	t.Helper()

	synctest.Test(t, func(t *testing.T) {
		ctx, stop := context.WithTimeout(t.Context(), leaves)
		defer stop()
		started := time.Now()
		failure = New(trial, trial, trial.folder).Reach(ctx, person, address)
		lasted = time.Since(started)
	})

	return lasted, failure
}

func TestARunAloneWorksOnAMachine(t *testing.T) {
	t.Parallel()

	const target = "admin@" + address

	for name, run := range map[string]func(cloud *Remote) error{
		"look":  func(cloud *Remote) error { return cloud.Look(t.Context(), target) },
		"reach": func(cloud *Remote) error { return cloud.Reach(t.Context(), person, target) },
	} {
		for held, isBusy := range map[string]bool{address: true, "192.0.2.3": false} {
			trial := newSite(t)
			trial.answers = nil
			cloud := New(trial, trial, trial.folder)
			runErr := cloud.alone(held, func() error { return run(cloud) })
			if errors.Is(runErr, errBusy) != isBusy || (len(trial.said) == 0) != isBusy {
				t.Errorf("%s beside a run on %s: %v, after %q", name, held, runErr, trial.said)
			}
		}
	}
}
