// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Each step stays explicit; the work says why it failed.
package remote

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
)

var errBusy = errors.New("another cloud look or cloud reach of this PC is at work on this " +
	"machine: go on there, or stop it by Ctrl+C and run this again")

// alone does a work on a machine while no other run of this PC does: they would share the files of
// that machine, here and in its memory. The lock ends with the program, however it ends. No such
// work writes a disk, so the way out of a machine that stands still is a restart.
func (remote *Remote) alone(address string, work func() error) (err error) {
	if folderErr := os.MkdirAll(remote.folder, folderMode); folderErr != nil {
		return fmt.Errorf("make the private folder: %w", folderErr)
	}
	name := filepath.Join(remote.folder, address+".lock")
	//nolint:gosec // The address was parsed.
	lock, openErr := os.OpenFile(name, os.O_CREATE|os.O_RDWR, knownMode)
	if openErr != nil {
		return fmt.Errorf("open the lock: %w", openErr)
	}
	defer func() { err = errors.Join(err, lock.Close()) }()

	lockErr := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
	if errors.Is(lockErr, syscall.EWOULDBLOCK) {
		return errBusy
	}
	if lockErr != nil {
		return fmt.Errorf("take the lock: %w", lockErr)
	}

	workErr := work()
	if errors.Is(workErr, errStill) {
		return errors.Join(workErr, errAgain)
	}

	return workErr
}
