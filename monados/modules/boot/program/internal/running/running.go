// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package running holds what tells which versions a server may keep: which one the guard of
// its start sees, since when, and what its disks took since.
//
//nolint:gosec,maintidx,wrapcheck // The files are its own, and the kernel's errors name them.
package running

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

const (
	folder  = "run/monad-boot"
	held    = folder + "/guard"
	kept    = folder + "/kept"
	failed  = folder + "/failed"
	given   = folder + "/without"
	private = 0o700
	secret  = 0o600

	monotonic = 1
)

// ErrAlone says that no guard watches the version that runs.
var ErrAlone = errors.New("the guard of the start does not run")

// Record is the file that says the guard lives, as long as it is open, and what it sees.
type Record struct {
	file *os.File
	last string
}

// Hold makes the record of the guard of root.
func Hold(root string) (*Record, error) {
	err := os.MkdirAll(filepath.Join(root, folder), private)
	if err != nil {
		return &Record{}, err
	}

	file, err := os.OpenFile(filepath.Join(root, held), os.O_CREATE|os.O_WRONLY, secret)
	if err != nil {
		return &Record{}, err
	}

	return &Record{file: file}, syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
}

// See writes that version runs since now, unless it is the last one written.
func (record *Record) See(version string) error {
	if version == record.last {
		return nil
	}

	record.last = version
	_, err := fmt.Fprintf(record.file, "%d %s\n", Now(), version)

	return err
}

// Fail keeps the units of root that fail before another version runs.
func Fail(root string, units []string) error {
	return keep(root, failed, units)
}

// Forget drops the units that Fail kept last.
func Forget(root string) error {
	return drop(root, failed)
}

// Give keeps the disks of root that the next version written may lack.
func Give(root string, disks []string) error {
	return keep(root, given, disks)
}

// Given names the disks that Give kept last.
func Given(root string) ([]string, error) {
	return words(root, given)
}

// Spend drops the disks that Give kept last, once a version is written.
func Spend(root string) error {
	return drop(root, given)
}

// Failed names the units that Fail kept last.
func Failed(root string) ([]string, error) {
	return words(root, failed)
}

// Kept names each version that a disk took since the start.
func Kept(root string) ([]string, error) {
	return words(root, kept)
}

// Now is the time that logind stamps on a session: since the start, whatever the date says.
func Now() time.Duration {
	var now syscall.Timespec

	//nolint:dogsled // The standard library has no other way to this clock.
	_, _, failed := syscall.Syscall(syscall.SYS_CLOCK_GETTIME, monotonic,
		uintptr(unsafe.Pointer(&now)), 0)
	if failed != 0 {
		panic(failed)
	}

	return time.Duration(now.Nano())
}

// Watched gives the version that the guard of root saw last, and since when it runs. It fails
// with ErrAlone when that guard does not live.
func Watched(root string) (version string, since time.Duration, failure error) {
	file, err := os.Open(filepath.Join(root, held))
	if errors.Is(err, os.ErrNotExist) {
		return "", 0, ErrAlone
	}

	if err != nil {
		return "", 0, err
	}

	taken := syscall.Flock(int(file.Fd()), syscall.LOCK_SH|syscall.LOCK_NB)
	text, err := io.ReadAll(file)

	err = errors.Join(err, file.Close())
	if err == nil && !errors.Is(taken, syscall.EWOULDBLOCK) {
		err = ErrAlone
	}

	if err != nil {
		return "", 0, err
	}

	lines := strings.Split(strings.TrimSpace(string(text)), "\n")
	_, err = fmt.Sscanf(lines[len(lines)-1], "%d %s", (*int64)(&since), &version)

	return version, since, err
}

func drop(root, file string) error {
	err := os.Remove(filepath.Join(root, file))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}

	return err
}

func keep(root, file string, names []string) error {
	path := filepath.Join(root, file)

	err := os.MkdirAll(filepath.Dir(path), private)
	if err != nil {
		return err
	}

	err = os.WriteFile(path+".new", []byte(strings.Join(names, "\n")), secret)
	if err != nil {
		return err
	}

	return os.Rename(path+".new", path)
}

func words(root, file string) ([]string, error) {
	lines, err := os.ReadFile(filepath.Join(root, file))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}

	return strings.Fields(string(lines)), err
}
