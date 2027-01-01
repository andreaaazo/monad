// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:dogsled,gosec,maintidx // The kernel answers three words, and one counts.
package place

import (
	"errors"
	"fmt"
	"syscall"
	"unsafe"
)

const (
	exchange  = 2
	here      = -100
	renameat2 = 316
)

// Swap makes two files change places in one step: whoever reads either finds one of the
// two, and what was there is never written over.
func Swap(one, other string) error {
	first, firstErr := syscall.BytePtrFromString(one)
	second, secondErr := syscall.BytePtrFromString(other)
	if err := errors.Join(firstErr, secondErr); err != nil {
		return fmt.Errorf("no file has such a name: %w", err)
	}

	from := here
	_, _, failed := syscall.Syscall6(renameat2, uintptr(from), uintptr(unsafe.Pointer(first)),
		uintptr(from), uintptr(unsafe.Pointer(second)), exchange, 0)
	if failed != 0 {
		return fmt.Errorf("%s and %s do not change places: %w", one, other, failed)
	}

	return nil
}
