// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx // Each need stays explicit.
package interview

import (
	"errors"
	"fmt"
	"strings"
)

const (
	gigabyte     = 1e9
	leastMemory  = 5 << 29
	leastThreads = 2
)

var errLacks = errors.New("this machine cannot be a server yet. It needs")

func (interview *Interview) lacks() error {
	facts := interview.facts
	disks, leftOut := interview.wide()
	processor := facts.Processor
	isKnown := processor.Maker == "GenuineIntel" || processor.Maker == "AuthenticAMD"

	var lines []string
	if !isKnown || processor.Threads < leastThreads {
		lines = append(lines, fmt.Sprintf(
			"an Intel or AMD processor with %d threads or more: this one is %s, with %d",
			leastThreads, processor.Name, processor.Threads,
		))
	}
	if facts.Memory <= leastMemory {
		lines = append(lines, fmt.Sprintf(
			"4 GB of memory or more: Linux finds %.1f GB, without what the graphics keep",
			float64(facts.Memory)/gigabyte,
		))
	}
	if len(disks) == 0 {
		lines = append(lines, "a disk of 40 GB or more: there is none"+leftOut)
	} else if interview.startsNone(disks) {
		lines = append(lines, barredNeed+tellBarred(disks)+leftOut)
	}
	if len(facts.Wired) == 0 {
		found := "there is none"
		if len(facts.WiredCards) > 0 {
			found = undriven(facts.WiredCards)
		}
		lines = append(lines, "a network card for a cable: "+found)
	}
	if len(lines) == 0 {
		return nil
	}

	return fmt.Errorf("%w:\n- %s", errLacks, strings.Join(lines, "\n- "))
}

func undriven(cards []string) string {
	return "this USB stick has no driver for PCI card " + strings.Join(cards, ", ")
}
