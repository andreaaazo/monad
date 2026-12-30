// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx // Each fact is checked by one explicit function.
package remote

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/andreaaazo/monad/monados/installer/program/internal/layout"
)

const (
	kibibyte    = 1 << 10
	leastMemory = 1800 * kibibyte * kibibyte
	megabyte    = 1_000_000
	sector      = 512
)

var (
	errClosed = errors.New("its Linux lets no other start in its place: start the rescue system " +
		"of the provider, and run this again")
	errLittle    = errors.New("it is too small")
	errProcessor = errors.New("only a processor of the kind x86_64 is supported")
	errSealed    = errors.New(
		"it has Secure Boot on, which refuses our kernel: turn it off on the page of the provider",
	)
	errUnread = errors.New("the machine does not say")
)

// check refuses the machine for each fact it lacks, all of them at once.
func (read facts) check() error {
	refusals := []error{
		read.checkSize(
			"memory",
			kibibyte,
			leastMemory,
		),
		read.checkSize("disk", sector, layout.Least),
	}
	if found := read.one("architecture"); found != "x86_64" {
		refusals = append(refusals, fmt.Errorf("%w, and it has %q", errProcessor, found))
	}
	switch read.one(firmwareFact) + read.one("sealed") {
	case "bios", "uefi0":
	case "uefi1":
		refusals = append(refusals, errSealed)
	default:
		refusals = append(refusals, fmt.Errorf("its firmware and its Secure Boot: %w", errUnread))
	}
	if read.one("closed") != "0" || !strings.Contains(read.one("lockdown"), "[none]") {
		refusals = append(refusals, errClosed)
	}
	if _, networkErr := read.network(); networkErr != nil {
		refusals = append(refusals, fmt.Errorf("its network: %w", networkErr))
	}

	return errors.Join(refusals...)
}

// checkSize refuses a machine whose largest one, in this unit, is under the least.
func (read facts) checkSize(name string, unit, least uint64) error {
	largest := uint64(0)
	for _, found := range read[name] {
		size, readErr := strconv.ParseUint(found, 10, 64)
		if readErr != nil {
			return fmt.Errorf("its %s: %w", name, errUnread)
		}
		largest = max(largest, size*unit)
	}
	if largest < least {
		return fmt.Errorf(
			"its %s: %w: %d MB, and it needs %d", name, errLittle, largest/megabyte, least/megabyte,
		)
	}

	return nil
}
