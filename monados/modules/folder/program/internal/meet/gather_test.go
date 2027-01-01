// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,maintidx // Names and fixtures are the specification.
package meet_test

import (
	"bytes"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/device"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/meet"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/trial"
)

// TestAStickOpensWhatTheServersHold is a PC that is no device, with the key of a stick and an
// SSH key that enters. It knows the servers by a state of the folder, takes what each device
// left, and changes nothing there. Of a server that is off it says so, and goes on.
func TestAStickOpensWhatTheServersHold(t *testing.T) {
	t.Parallel()

	pcs, server := served(t, desk, lap, bed)
	pcs[desk].rounds()
	pcs[lap].rounds()
	before := server.names()

	carrier, state := lost(t, pcs[bed])
	gave, missed, err := carrier.Gather(t.Context(), state)
	if err != nil || len(missed) != 1 ||
		!strings.HasPrefix(missed["bb8"], "ssh: connect to host ") {
		t.Errorf("of a server that is off it says %v: %v", missed, err)
	}
	want := map[string]string{desk: pcs[desk].gives(), lap: pcs[lap].gives()}
	if !maps.Equal(gave, want) {
		t.Errorf("it takes %v, not %v", gave, want)
	}
	if after := server.names(); !slices.Equal(after, before) {
		t.Errorf("the server held %v, and now %v", before, after)
	}
}

// TestASlowServerIsSaid is one that has no time to answer.
func TestASlowServerIsSaid(t *testing.T) {
	t.Parallel()

	pcs, _ := served(t, desk, lap, bed)
	carrier, state := lost(t, pcs[bed])
	carrier.Patience = time.Microsecond
	if _, missed, err := carrier.Gather(t.Context(), state); err != nil ||
		missed[r2d2] != "it took too long" {
		t.Errorf("it says %v: %v", missed, err)
	}
}

// TestAStickSaysWhatThisMachineLacks is a file that no machine opens, then the same on one with
// a full disk, which the file may be good for.
func TestAStickSaysWhatThisMachineLacks(t *testing.T) {
	t.Parallel()

	pcs, server := served(t, desk, lap, bed)
	pcs[lap].rounds()
	server.Write(server.names()[0], "noise")
	for left, want := range map[int64]string{
		1 << 30: "what lap left there does not open",
		1<<30 - 1: "what lap left there does not open, since the disk of this machine is " +
			"nearly full",
	} {
		carrier, state := lost(t, pcs[bed])
		carrier.Free = func(string) (int64, error) { return left, nil }
		_, missed, err := carrier.Gather(t.Context(), state)
		if err != nil || missed[r2d2] != want {
			t.Errorf("with %d bytes left it says %q: %v", left, missed[r2d2], err)
		}
	}
}

// lost is a PC that is no device, with the keys of one, and the state of a folder that names a
// server more, which is off.
func lost(t *testing.T, one *carries) (carrier *meet.Carrier, state string) {
	t.Helper()

	stranger := trial.New(t)
	off := `{ "address": "127.0.0.250", "identity": "` + stranger.Key + `", "version": 1 }`
	for _, name := range []string{r2d2, desk, lap} {
		stranger.Write(device.Place(name), one.device.Read(device.Place(name)))
	}
	stranger.Write(device.Place("bb8"), off)
	kept := stranger.History(t, "restore", "git")
	state, err := kept.Here(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	key, err := os.ReadFile(one.opens())
	if err != nil {
		t.Fatal(err)
	}
	carrier = meet.NewCarrier(&meet.Meet{
		Agent: one.device.Agent, History: kept, State: stranger.State,
	}, one.by.Door)
	carrier.Opens = bytes.NewReader(key)

	return carrier, state
}
