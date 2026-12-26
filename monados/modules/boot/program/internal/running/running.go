// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package running holds what tells which versions a server may keep: whether the guard of its
// start lives, and what its disks took since.
//
//nolint:gosec,maintidx,wrapcheck // The files are its own, and the kernel's errors name them.
package running

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

const (
	folder  = "run/monad-boot"
	held    = folder + "/guard"
	kept    = folder + "/kept"
	private = 0o700
	secret  = 0o600
)

// ErrAlone says that no guard watches the version that runs.
var ErrAlone = errors.New("the guard of the start does not run")

// Hold makes the file that says the guard of root lives, as long as it is open.
func Hold(root string) (*os.File, error) {
	err := os.MkdirAll(filepath.Join(root, folder), private)
	if err != nil {
		return nil, err
	}

	file, err := os.OpenFile(filepath.Join(root, held), os.O_CREATE|os.O_RDWR, secret)
	if err != nil {
		return nil, err
	}

	return file, syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
}

// Kept names each version that a disk took since the start.
func Kept(root string) []string {
	lines, err := os.ReadFile(filepath.Join(root, kept))
	if err != nil {
		return nil
	}

	return strings.Fields(string(lines))
}

// Watched fails with ErrAlone when the guard of root does not live.
func Watched(root string) error {
	file, err := os.Open(filepath.Join(root, held))
	if errors.Is(err, os.ErrNotExist) {
		return ErrAlone
	}

	if err != nil {
		return err
	}

	taken := syscall.Flock(int(file.Fd()), syscall.LOCK_SH|syscall.LOCK_NB)
	if taken == nil {
		taken = ErrAlone
	}

	if errors.Is(taken, syscall.EWOULDBLOCK) {
		taken = nil
	}

	return errors.Join(taken, file.Close())
}
