// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package main provides the program that says which version the disks of a server may take.
//
//nolint:maintidx,wrapcheck // Each fact is read in line, and each refusal says what to type.
package main

import (
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"syscall"
	"time"

	"github.com/andreaaazo/monad/monados/modules/boot/program/internal/running"
)

const (
	exitRefused  = 65
	exitSoftware = 70
	exitUsage    = 64

	bootedLink   = "run/booted-system"
	confirmWords = 2
	currentLink  = "run/current-system"
	mirror       = "monad-boot-mirror"
	prefix       = "monad-boot: "

	alone = "%w: %w, so nothing would take the server back from %s. Restart the server: it " +
		"starts the last version written, with a guard. Then update it again"
	again = "%w: no sudo of a connection opened from another machine since %s runs asks for " +
		"this, so nothing says that you can still repair the server. From there, type the same " +
		"command again over a new connection: nh os switch --target-host opens one, and in a " +
		"shell on the server log out and in first. A root shell or a tmux opened before, a " +
		"service that nobody waits for, the server itself and a tunnel that ends on it do not " +
		"count: with no other machine, nh os boot --install-bootloader writes with no check. " +
		"Otherwise the server goes back alone"
	breaks = "%w: with %s these units fail, and before it they did not: %s. See why with " +
		"systemctl status. If this version broke them, mend it and update again. If not, as " +
		"when a disk dies now, type systemctl reset-failed, then the same command again. " +
		"Otherwise the server goes back alone"
	forgives = prefix + "these units fail, and did before this version too, so they do not " +
		"count against it: %s. From another machine nh ends in error for them, even once the " +
		"version is written, unless you type --continue-on-activation-failure.\n"
	leaves  = "%w: no disk took %s, which runs, so the server may restart without it at any time"
	untried = "%w: %s runs, not %s, so nobody has tried it. Try it, by nh os test for the " +
		"same commit or by sudo %[3]s/bin/switch-to-configuration test, then type the same " +
		"command again, over a new connection from another machine"

	usage = `Usage: monad-boot confirm <version>
       monad-boot without <disk>...
       monad-boot restarts
       monad-boot stays
       monad-boot before

Write <version>, the store path of a system, on the disks of this server, as the one that
starts next. Each switch runs this command, from the version that started the server: type
nh os test, then nh os switch, instead.

That version, and each one written since it started, are written at once. Any other one must
run, with the guard of the start alive to take the server back from it. No unit may fail with
it that did not before, and the sudo that asks must be one of a connection from another
machine, opened since it runs. nh os boot --install-bootloader, which sets
NIXOS_INSTALL_BOOTLOADER=1, writes with none of these checks: a version that shuts you out
then stays.

Before all that, a version that does not declare a disk in use is refused, and the disk named,
even the version that started: once started, it would leave that disk out, and the data kept
there may stay unmounted. sudo monad-boot without <disk>... lets the next version written lack
those disks, once: for a disk given up, or when the newer version is broken. When the disks in
use cannot be read, a warning says so, and nothing is refused for them.

before keeps which units fail, for confirm. Each switch runs it first. While a version is on
trial it keeps nothing.

stays says whether the version that runs is one of the first two, which the server never
leaves alone.

restarts is for the unit monad-boot-restarts: a panic of a system that runs restarts the server,
three times in a row at most. It counts the starts that ended with no shutdown, by a power cut
too: a shutdown in order, or an hour of work, forgets them.

Exit status: 0 when a disk took the version, or it stays; 64 for wrong arguments; 65 when it
is refused, or does not stay; 70 when a fact cannot be read; else that of monad-boot-mirror,
which writes.
`
)

var (
	errRefused = errors.New("nothing was written")
	errTrial   = errors.New("on trial")
)

type server struct {
	addresses func() ([]net.Addr, error)
	faults    func() ([]string, error)
	lacks     func(version string, known []string) ([]string, error)
	sessions  func() ([]session, error)
	talk      io.Writer
	write     func(version string) error
	root      string
}

func main() {
	text, code := run(os.Args[1:], here())

	output := os.Stderr
	if code == 0 {
		output = os.Stdout
	}

	_, err := output.WriteString(text)
	if err != nil {
		code = exitSoftware
	}

	os.Exit(code)
}

func (server server) booted() (string, error) {
	version, err := os.Readlink(filepath.Join(server.root, bootedLink))
	if err != nil {
		return "", fmt.Errorf("read which version started: %w", err)
	}

	return version, nil
}

func (server server) confirm(version string) error {
	err := server.declares(version)
	if err != nil {
		return err
	}

	kept, err := server.keeps(version)
	if err == nil && !kept {
		err = server.proved(version)
	}

	if err != nil {
		return err
	}

	err = running.Spend(server.root)
	if err != nil {
		return fmt.Errorf("forget which disks it may lack: %w", err)
	}

	return server.write(version)
}

func (server server) current() (string, error) {
	version, err := os.Readlink(filepath.Join(server.root, currentLink))
	if err != nil {
		return "", fmt.Errorf("read which version runs: %w", err)
	}

	return version, nil
}

func (server server) entered(since time.Duration) (bool, error) {
	own, err := server.addresses()
	if err != nil {
		return false, fmt.Errorf("read the addresses of the server: %w", err)
	}

	found, err := server.sessions()
	if err != nil {
		return false, fmt.Errorf("find whose sudo asks: %w", err)
	}

	return slices.ContainsFunc(found, func(one session) bool { return one.proves(since, own) }), nil
}

func (server server) keeps(version string) (bool, error) {
	booted, err := server.booted()
	if err != nil {
		return false, err
	}

	if version == booted {
		return true, nil
	}

	kept, err := server.kept()

	return slices.Contains(kept, version), err
}

func (server server) kept() ([]string, error) {
	kept, err := running.Kept(server.root)
	if err != nil {
		return nil, fmt.Errorf("read which versions the disks took: %w", err)
	}

	return kept, nil
}

func (server server) proved(version string) error {
	current, err := server.current()
	if err != nil {
		return err
	}

	if version != current {
		return fmt.Errorf(untried, errRefused, current, version)
	}

	seen, since, err := running.Watched(server.root)
	if errors.Is(err, running.ErrAlone) {
		return fmt.Errorf(alone, errRefused, err, version)
	}

	if err != nil {
		return fmt.Errorf("read what the guard saw: %w", err)
	}

	err = server.sound(version)
	if err != nil {
		return err
	}

	entered, err := server.entered(since)
	if err != nil {
		return err
	}

	if seen != version || !entered {
		return fmt.Errorf(again, errRefused, version)
	}

	return nil
}

func (server server) stays() error {
	current, err := server.current()
	if err != nil {
		return err
	}

	kept, err := server.keeps(current)
	if err == nil && !kept {
		err = fmt.Errorf(leaves, errTrial, current)
	}

	return err
}

func answer(err error) (text string, code int) {
	switch {
	case err == nil:
		return "", 0
	case errors.Is(err, errRefused), errors.Is(err, errTrial):
		code = exitRefused
	default:
		code = exitSoftware
	}

	return prefix + err.Error() + ".\n", code
}

func here() server {
	return server{
		net.InterfaceAddrs,
		faults,
		lacks("/"),
		func() ([]session, error) { return asking("/proc") },
		os.Stderr,
		write,
		"/",
	}
}

func run(words []string, server server) (text string, code int) {
	var err error

	switch {
	case slices.Equal(words, []string{"--help"}):
		return usage, 0
	case slices.Equal(words, []string{"before"}):
		err = server.before()
	case slices.Equal(words, []string{"stays"}):
		err = server.stays()
	case slices.Equal(words, []string{"restarts"}):
		err = server.restarts()
	case len(words) == confirmWords && words[0] == "confirm":
		err = server.confirm(words[1])
	case len(words) >= confirmWords && words[0] == "without":
		err = server.without(words[1:])
	default:
		return usage, exitUsage
	}

	return answer(err)
}

func write(version string) error {
	program, err := exec.LookPath(mirror)
	if err != nil {
		return fmt.Errorf("find what writes: %w", err)
	}

	//nolint:gosec // The version is one that runs, or that a disk holds.
	err = syscall.Exec(program, []string{mirror, version}, os.Environ())

	return fmt.Errorf("%s: %w", program, err)
}
