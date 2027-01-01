// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Names and fixtures are the specification.
package main

import (
	"errors"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/monados/modules/disks/program/internal/sets"
)

const holder = "process 812 (monad-disks join /disk/e)"

func TestNoUpdateStartsWhileADiskEnters(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		failure      error
		holder, want string
		code         int
	}{
		{nil, "", "", 0},
		{nil, holder, "monad-disks: no update can start now: " + holder + " changes the disks, " +
			"and a restart would cut its copy. Wait for its end, which can take hours, then type " +
			"the same command again\n", 65},
		{errStep, "", "monad-disks: whether a disk is joining or being replaced is not known, " +
			"and this does not stop the update: a step failed\n", 0},
	} {
		host := &sets.Host{Disks: func() (string, error) { return test.holder, test.failure }}
		said, code := run(t.Context(), []string{"lets-update"}, host, 0)
		if said != test.want || code != test.code {
			t.Errorf("run() = %d, %q, want %d, %q", code, said, test.code, test.want)
		}
	}
}

func TestAChangeRunsWithItsTurn(t *testing.T) {
	t.Parallel()

	held := false
	host := &sets.Host{Take: func() (func() error, string, error) {
		held = true

		return func() error {
			held = false

			return errStep
		}, "", nil
	}}
	failure := alone(host, func() error {
		if !held {
			t.Error("the change runs without its turn")
		}

		return nil
	})
	if held || !errors.Is(failure, errStep) {
		t.Errorf("alone() = %v, holds the turn: %t", failure, held)
	}
}

func TestNoDiskEntersDuringAnUpdate(t *testing.T) {
	t.Parallel()

	for _, old := range []string{"", "/disk/b"} {
		joins(t, &trial{old: old, holder: holder, changed: map[string]string{boots: ""}}, 65,
			"monad-disks: no disk can enter now: "+holder+" runs. Wait for its end, then type "+
				"this command again\n", nil)
		joins(t, &trial{old: old, unheld: errStep}, 70,
			"monad-disks: find whether an update runs: a step failed\n", nil)
	}
	for _, words := range []string{"check-array md_fast", "record-scrub /persist/fast 0"} {
		if _, said, _ := attempt(t, &trial{asked: words, holder: holder}); strings.Contains(
			said, holder,
		) {
			t.Errorf("%s waits for its turn: %s", words, said)
		}
	}
}
