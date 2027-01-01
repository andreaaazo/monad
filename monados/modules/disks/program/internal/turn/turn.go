// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package turn lets one program at a time change the disks of a server, or the version that
// runs on it. The kernel takes a turn back from a program that ended, however it ended.
//
//nolint:gosec,maintidx,wrapcheck // The files are its own, and the kernel's errors name them.
package turn

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unicode"
)

const (
	disks   = "run/monad-disks/turn"
	updates = "run/nixos/switch-to-configuration.lock"

	locks   = "proc/locks"
	private = 0o700
	secret  = 0o600

	process = 4
	file    = 5

	stranger = "a process of another account"
)

// Disks names the program that changes the disks of root now, and nothing when none does. A
// lock held by another account than the owner of its file is no program of root's.
func Disks(root string) (holder string, failure error) {
	return ask(root, disks)
}

// Take gives the turn to this program until it lets it go or ends, or names the one that has it:
// another change of the disks of root, or an update. Refused, it holds nothing.
func Take(root string) (letGo func() error, holder string, failure error) {
	name := filepath.Join(root, disks)
	makeErr := os.MkdirAll(filepath.Dir(name), private)
	if makeErr != nil {
		return nil, "", makeErr
	}
	held, openErr := syscall.Open(name, syscall.O_CREAT|syscall.O_RDONLY|syscall.O_CLOEXEC, secret)
	if openErr != nil {
		return nil, "", &os.PathError{Op: "open", Path: name, Err: openErr}
	}
	holder, failure = lock(root, held, syscall.LOCK_EX)
	if holder == "" && failure == nil {
		holder, failure = ask(root, updates)
	}
	letGo = func() error { return errors.Join(free(held), syscall.Close(held)) }
	if holder != "" || failure != nil {
		return nil, holder, errors.Join(failure, letGo())
	}

	return letGo, "", nil
}

func ask(root, name string) (holder string, failure error) {
	asked, openErr := os.Open(filepath.Join(root, name))
	if errors.Is(openErr, os.ErrNotExist) {
		return "", nil
	}
	if openErr != nil {
		return "", openErr
	}
	holder, lockErr := lock(root, int(asked.Fd()), syscall.LOCK_SH)
	if holder == stranger {
		holder = ""
	}

	return holder, errors.Join(lockErr, free(int(asked.Fd())), asked.Close())
}

// free lets a lock go before its file closes, as a command about to start holds the file open too.
func free(held int) error {
	return syscall.Flock(held, syscall.LOCK_UN)
}

func lock(root string, held, kind int) (holder string, failure error) {
	lockErr := syscall.Flock(held, kind|syscall.LOCK_NB)
	if errors.Is(lockErr, syscall.EWOULDBLOCK) {
		return who(root, held), nil
	}

	return "", lockErr
}

func named(folder, number string) string {
	typed, typedErr := os.ReadFile(filepath.Join(folder, "cmdline"))
	if typedErr != nil {
		return "process " + number
	}

	program, arguments, _ := strings.Cut(string(typed), "\x00")
	program = program[strings.LastIndexByte(program, '/')+1:]
	if strings.HasPrefix(program, ".") {
		if hidden, isWrapped := strings.CutSuffix(program, "-wrapped"); isWrapped {
			program = hidden[1:]
		}
	}
	words := strings.TrimSpace(strings.Map(printed, program+" "+arguments))

	return fmt.Sprintf("process %s (%s)", number, words)
}

func printed(letter rune) rune {
	if unicode.IsPrint(letter) {
		return letter
	}

	return ' '
}

func who(root string, held int) string {
	status := syscall.Stat_t{}
	statErr := syscall.Fstat(held, &status)
	listed, listErr := os.ReadFile(filepath.Join(root, locks))
	//nolint:mnd // The two halves of a device, as the kernel packs them for stat.
	major, minor := status.Dev>>8&0xfff, status.Dev&0xff|status.Dev>>12&0xfff00
	name, strangers := fmt.Sprintf("%02x:%02x:%d", major, minor, status.Ino), false
	for line := range strings.Lines(string(listed)) {
		words := strings.Fields(line)
		if len(words) <= file || words[file] != name {
			continue
		}
		account := syscall.Stat_t{}
		folder := filepath.Join(root, "proc", words[process])
		if syscall.Stat(folder, &account) == nil && account.Uid != status.Uid {
			strangers = true

			continue
		}

		return named(folder, words[process])
	}

	if strangers {
		return stranger
	}
	if unread := errors.Join(statErr, listErr); unread != nil {
		return fmt.Sprintf("a process with no name (%v)", unread)
	}

	return "a process that /proc/locks does not name"
}
