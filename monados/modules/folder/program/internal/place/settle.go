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

// syncfs is the number of the call on x86_64.
const syncfs = 306

// Settle waits until the disk holds all that the folder shows: the files that an editor
// wrote and did not sync, and their names too. Without it, a power cut takes the folder
// back to before what its history already says.
func Settle(folder string) error {
	open, err := os.Open(folder)
	if err != nil {
		return fmt.Errorf("the folder does not reach the disk: %w", err)
	}
	if _, _, failed := syscall.Syscall(syncfs, open.Fd(), 0, 0); failed != 0 {
		err = fmt.Errorf("%s does not reach the disk: %w", folder, failed)
	}

	return errors.Join(err, open.Close())
}
