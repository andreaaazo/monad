// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Each error says what it stops.
package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/andreaaazo/monad/monados/modules/disks/program/internal/sets"
)

const (
	updateName = "lets-update"

	copying = prefix + "no update can start now: %s changes the disks, and a restart would cut " +
		"its copy. Wait for its end, which can take hours, then type the same command again\n"
	unsure = prefix + "whether a disk is joining or being replaced is not known, and this does " +
		"not stop the update: %v\n"
	waiting = "no disk can enter now: %s runs. Wait for its end, then type this command again"
)

// alone runs a change while nothing else changes the disks, and lets the turn go at its end.
func alone(host *sets.Host, enter func() error) error {
	letGo, holder, takeErr := host.Take()
	if takeErr != nil {
		return fmt.Errorf("find whether an update runs: %w", takeErr)
	}
	if holder != "" {
		return sets.RefusalError(fmt.Sprintf(waiting, holder))
	}

	return errors.Join(enter(), letGo())
}

func enters(ctx context.Context, host *sets.Host, enter func() error) error {
	return alone(host, func() error {
		if trialErr := stays(ctx, host); trialErr != nil {
			return trialErr
		}

		return enter()
	})
}

func update(host *sets.Host) (text string, code int) {
	holder, readErr := host.Disks()
	if readErr != nil {
		return fmt.Sprintf(unsure, readErr), exitWhole
	}
	if holder != "" {
		return fmt.Sprintf(copying, holder), exitRefused
	}

	return "", exitWhole
}
