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

// ErrHeld says that another program holds the file.
var ErrHeld = errors.New("another program holds it")

// Alone keeps every other program that asks for the same out until the release, or the end of
// this one. It does not wait: one that is there already is ErrHeld.
func Alone(file string) (release func() error, err error) {
	held, err := os.OpenFile(file, os.O_CREATE|os.O_RDWR, ours)
	if err != nil {
		return nil, err //nolint:wrapcheck // It names the file.
	}
	err = syscall.Flock(int(held.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
	if errors.Is(err, syscall.EWOULDBLOCK) {
		err = ErrHeld
	}
	if err != nil {
		return nil, errors.Join(err, held.Close())
	}

	return func() error { return frees(held) }, nil
}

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

	return func() error { return frees(held) }, nil
}

// frees lets the others in by a word of its own: a program that starts at this very moment has the
// file open too until it runs, and would keep them out.
func frees(held *os.File) error {
	return errors.Join(syscall.Flock(int(held.Fd()), syscall.LOCK_UN), held.Close())
}
