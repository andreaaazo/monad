// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:gosec,maintidx // As in place.go.
package place

import (
	"errors"
	"fmt"
	"os"
	"syscall"
)

const (
	hold = "the folder cannot be held: %w"
	ours = 0o600
)

// Hold waits until no other program of the folder works, then keeps the others waiting
// until the end of this one, or the release.
func Hold(file string) (release func() error, err error) {
	held, err := os.OpenFile(file, os.O_CREATE|os.O_RDWR, ours)
	if err != nil {
		return nil, fmt.Errorf(hold, err)
	}
	if err = syscall.Flock(int(held.Fd()), syscall.LOCK_EX); err != nil {
		return nil, errors.Join(fmt.Errorf(hold, err), held.Close())
	}

	return held.Close, nil
}
