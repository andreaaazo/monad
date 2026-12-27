// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx // Each fact is read by one explicit function.
package main

import (
	"cmp"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/andreaaazo/monad/monados/modules/boot/program/internal/running"
)

const (
	brisk    = interval / 10
	interval = time.Second
	patience = 31 * time.Minute

	locksFile   = "locks"
	rootFolder  = "1/root"
	lockFile    = rootFolder + "/run/nixos/switch-to-configuration.lock"
	runningLink = rootFolder + "/run/current-system"

	minutesWord = "monad.minutes="
)

var errMinutes = errors.New("the kernel's line holds no " + minutesWord + "<1 or more>")

type machine struct {
	say     func(message string)
	restart func() error
	force   func()
	base    string
	proc    string
	limit   time.Duration
}

func (server machine) first() string {
	for begun := time.Now(); server.base == "" || time.Since(begun) < server.limit; {
		first := server.running()
		if first != "" {
			return first
		}

		time.Sleep(interval)
	}

	return ""
}

func (server machine) goBack(why string) {
	server.say(fmt.Sprintf("%s in %s: the server restarts into the newest version on its disks.",
		why, server.limit))

	err := server.restart()
	if err != nil {
		server.say(fmt.Sprintf("systemd cannot be asked to restart: %v.", err))
	}

	time.Sleep(patience)
	server.say(fmt.Sprintf("systemd did not restart the server in %s: it restarts now.", patience))
	server.force()
}

func (server machine) greet(first string) string {
	stays := cmp.Or(server.base, first)
	message := fmt.Sprintf("the server started %s and stays on it, whatever fails. Another "+
		"version that runs for %s goes back alone, unless a switch writes it on a disk.",
		first, server.limit)
	if first != stays {
		message = fmt.Sprintf("the server started %s on trial: in %s it goes back alone to %s, "+
			"unless sudo monad-boot confirm %[1]s, over a new connection from another machine, "+
			"writes it on a disk.", first, server.limit, stays)
	}

	server.say(message)

	return stays
}

func (server machine) record(err error) {
	if err != nil {
		server.say(fmt.Sprintf("no other version can be written until the next start: %v.", err))
	}
}

func (server machine) running() string {
	version, err := os.Readlink(filepath.Join(server.proc, runningLink))
	if err != nil {
		return ""
	}

	return version
}

func (server machine) switching() bool {
	var lock syscall.Stat_t

	err := syscall.Stat(filepath.Join(server.proc, lockFile), &lock)
	if err != nil {
		return false
	}

	locks, err := os.ReadFile(filepath.Join(server.proc, locksFile))
	if err != nil {
		return false
	}

	return holds(string(locks), lock.Dev, lock.Ino)
}

func (server machine) watch() {
	first := server.first()
	if first == "" {
		server.goBack("a version on trial did not start")

		return
	}

	stays := server.greet(first)

	root := filepath.Join(server.proc, rootFolder)

	seen, err := running.Hold(root)
	server.record(err)

	defer runtime.KeepAlive(seen)

	version, why := first, ""
	written, rested, pause := time.Now(), time.Now(), interval

	for since := time.Now(); time.Since(since) < server.limit; {
		time.Sleep(pause)

		if now := server.running(); now != "" && now != version {
			version, written = now, time.Now()
		}

		allowed, unread := running.Lets(root, version)
		if version == stays || allowed {
			written = time.Now()
		}

		since, why, pause = rested, "a switch did not end", brisk
		if server.switching() {
			continue
		}

		rested, pause = time.Now(), interval
		since, why = written, reason(version, unread)

		server.record(seen.See(version))
	}

	server.goBack(why)
}

func holds(locks string, device, inode uint64) bool {
	//nolint:mnd // The two halves of a device, as the kernel packs them for stat.
	major, minor := device>>8&0xfff, device&0xff|device>>12&0xfff00

	return strings.Contains(locks, fmt.Sprintf(" %02x:%02x:%d ", major, minor, inode))
}

func minutes(line string) (time.Duration, error) {
	limit := time.Duration(0)

	for word := range strings.FieldsSeq(line) {
		value, found := strings.CutPrefix(word, minutesWord)
		if !found {
			continue
		}

		count, err := strconv.ParseUint(value, 10, 16)
		if err != nil {
			return 0, fmt.Errorf("%w: %w", errMinutes, err)
		}

		limit = time.Duration(count) * time.Minute
	}

	if limit == 0 {
		return 0, errMinutes
	}

	return limit, nil
}

func reason(version string, unread error) string {
	if unread != nil {
		return fmt.Sprintf("%s runs, and what the disks took does not read, %v,", version, unread)
	}

	return version + " runs, and no switch wrote it on a disk"
}
