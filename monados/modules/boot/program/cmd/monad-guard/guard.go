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
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/andreaaazo/monad/monados/modules/boot/program/internal/running"
)

const (
	brisk    = interval / 10
	flush    = 10 * time.Second
	interval = time.Second
	patience = 31 * time.Minute
	secret   = 0o600
	seldom   = 30 * time.Second

	disksPattern = rootFolder + "/sys/block/dm-*/dm/uuid"
	encrypted    = "CRYPT-LUKS"
	locksFile    = "locks"
	rootFolder   = "1/root"
	initrdFile   = rootFolder + "/etc/initrd-release"
	lockFile     = rootFolder + "/run/nixos/switch-to-configuration.lock"
	runningLink  = rootFolder + "/run/current-system"
	writeFile    = rootFolder + "/run/monad-boot-start/lock"

	activationFailed = 2
	unitsFailed      = 4

	broken      = "the way back did not end"
	backWord    = "monad.back="
	inPlace     = "switch"
	minutesWord = "monad.minutes="
)

var errMinutes = errors.New("the kernel's line holds no " + minutesWord + "<1 or more>")

type glance struct {
	at   time.Time
	calm string
}

type machine struct {
	say     func(message string)
	restart func() error
	force   func()
	rest    func(pause time.Duration)
	end     func(process string) error
	run     func(version string, limit time.Duration) error
	base    string
	cut     string
	proc    string
	limit   time.Duration
	inPlace bool
}

func (server *machine) endSwitch() error {
	process := server.switching()
	if process == "" {
		return nil
	}

	err := server.end(process)
	if err != nil {
		return fmt.Errorf("end the switch of the process %s: %w", process, err)
	}

	for begun := time.Now(); server.switching() != "" && time.Since(begun) < flush; {
		time.Sleep(brisk)
	}

	return nil
}

func (server *machine) first() string {
	for begun := time.Now(); server.base == "" || time.Since(begun) < server.limit; {
		first := server.running()
		if first != "" {
			return first
		}

		if server.inPlace && !server.opened() {
			begun = time.Now()
		}

		time.Sleep(interval)
	}

	return ""
}

func (server *machine) goBack(seen *running.Record, why, stays string, lock *os.File) {
	root := filepath.Join(server.proc, rootFolder)

	taken, err := running.Kept(root)

	for _, version := range taken {
		if seen.Saw(version) {
			stays = version
		}
	}

	seen.Forget(stays, server.running())
	server.say(fmt.Sprintf("%s: the server goes back to %s, and does not restart.", why, stays))

	err = errors.Join(err, server.endSwitch(), running.Return(root, stays))

	//nolint:errcheck // It was only locked, and one that did not open has nothing to close.
	_ = lock.Close()

	ended := server.run(stays, server.limit)
	err = errors.Join(err, ended)
	now := server.running()
	server.cut = ""

	switch {
	case now != stays:
		server.say(fmt.Sprintf("%s still runs: %v. The server tries again in %s.",
			now, err, server.limit))
	case !whole(ended):
		server.cut = stays
		server.say(fmt.Sprintf("%s runs, but its switch did not end: %v. The server tries "+
			"again in %s.", stays, err, server.limit))
	case err != nil:
		server.say(fmt.Sprintf("%s runs again, but not all of it: %v.", stays, err))
	default:
		server.say(stays + " runs again.")
	}
}

func (server *machine) greet(first string) string {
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

func (server *machine) leaves(version, stays string) string {
	allowed, unread := running.Lets(filepath.Join(server.proc, rootFolder), version)

	switch {
	case version == server.cut:
		return broken
	case version == stays || allowed:
		return ""
	case unread != nil:
		return fmt.Sprintf("%s runs, and what the disks took does not read, %v,", version, unread)
	default:
		return version + " runs, and no switch wrote it on a disk"
	}
}

func (server *machine) lock() (lock *os.File, free bool) {
	lock, err := os.OpenFile(filepath.Join(server.proc, writeFile), os.O_CREATE|os.O_RDONLY, secret)
	if err != nil {
		return nil, true
	}

	err = syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)

	return lock, !errors.Is(err, syscall.EWOULDBLOCK)
}

func (server *machine) opened() bool {
	//nolint:errcheck // The pattern is a constant.
	disks, _ := filepath.Glob(filepath.Join(server.proc, disksPattern))

	return slices.ContainsFunc(disks, func(disk string) bool {
		//nolint:gosec // The kernel names the disks.
		kind, err := os.ReadFile(disk)

		return err == nil && strings.HasPrefix(string(kind), encrypted)
	})
}

func (server *machine) past(since time.Time, free bool) bool {
	passed := time.Since(since)

	return passed >= 2*server.limit || free && passed >= server.limit
}

func (server *machine) quiet(last *glance, version, leaves string) bool {
	if leaves == "" && version == last.calm && time.Since(last.at) < seldom {
		return true
	}

	*last = glance{at: time.Now()}

	if server.switching() != "" {
		return false
	}

	last.calm = version

	return true
}

func (server *machine) record(err error) {
	if err != nil {
		server.say(fmt.Sprintf("no other version can be written until the next start: %v.", err))
	}
}

func (server *machine) running() string {
	_, starting := os.Stat(filepath.Join(server.proc, initrdFile))

	version, err := os.Readlink(filepath.Join(server.proc, runningLink))
	if err != nil || starting == nil {
		return ""
	}

	return version
}

func (server *machine) startAgain(why string) {
	server.say(why + ": the server restarts into the newest version on its disks.")

	err := server.restart()
	if err != nil {
		server.say(fmt.Sprintf("systemd cannot be asked to restart: %v.", err))
	}

	time.Sleep(patience)
	server.say(fmt.Sprintf("systemd did not restart the server in %s: it restarts now.", patience))
	server.force()
}

func (server *machine) switching() string {
	var lock syscall.Stat_t

	err := syscall.Stat(filepath.Join(server.proc, lockFile), &lock)
	if err != nil {
		return ""
	}

	locks, err := os.ReadFile(filepath.Join(server.proc, locksFile))
	if err != nil {
		return ""
	}

	return holder(string(locks), lock.Dev, lock.Ino)
}

func (server *machine) wait(
	seen *running.Record, version, stays string,
) (why string, held *os.File) {
	last := glance{}
	written, rested, pause := time.Now(), time.Now(), interval

	for {
		server.rest(pause)

		lock, free := server.lock()

		if now := server.running(); now != "" && now != version {
			version, written = now, time.Now()
		}

		leaves := server.leaves(version, stays)
		if leaves == "" {
			written = time.Now()
		}

		since := rested
		why, pause = "a switch did not end", brisk

		if server.quiet(&last, version, leaves) {
			rested, pause = time.Now(), interval
			since, why = written, leaves

			server.record(seen.See(version))
		}

		if server.past(since, free) {
			return lasted(why, time.Since(since)), lock
		}

		//nolint:errcheck // It was only locked, and one that did not open has nothing to close.
		_ = lock.Close()
	}
}

func (server *machine) watch() {
	first := server.first()
	if first == "" {
		server.startAgain(lasted("a version on trial did not start", server.limit))

		return
	}

	stays := server.greet(first)

	root := filepath.Join(server.proc, rootFolder)

	seen, err := running.Hold(root)
	server.record(err)

	defer runtime.KeepAlive(seen)

	if server.switching() == "" {
		server.record(seen.See(first))
	}

	for {
		why, lock := server.wait(seen, first, stays)
		if !server.inPlace {
			server.startAgain(why)
			runtime.KeepAlive(lock)

			return
		}

		server.goBack(seen, why, stays, lock)
	}
}

func goesInPlace(line string) bool {
	back := ""

	for word := range strings.FieldsSeq(line) {
		value, found := strings.CutPrefix(word, backWord)
		if found {
			back = value
		}
	}

	return back == inPlace
}

func holder(locks string, device, inode uint64) string {
	//nolint:mnd // The two halves of a device, as the kernel packs them for stat.
	major, minor := device>>8&0xfff, device&0xff|device>>12&0xfff00
	words := strings.Fields(locks)

	file := slices.Index(words, fmt.Sprintf("%02x:%02x:%d", major, minor, inode))
	if file < 1 {
		return ""
	}

	return words[file-1]
}

func lasted(what string, passed time.Duration) string {
	return fmt.Sprintf("%s in %s", what, passed.Truncate(time.Minute))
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

func whole(ended error) bool {
	var status *exec.ExitError

	return ended == nil || errors.As(ended, &status) &&
		slices.Contains([]int{activationFailed, unitsFailed}, status.ExitCode())
}
