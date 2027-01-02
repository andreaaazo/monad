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
	linePath     = "proc/cmdline"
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
	early = "%w: %w: it does within a second, or once the update that runs has ended. Then type " +
		"the same command again, over a new connection from another machine"
	breaks = "%w: with %s these units fail, and before it they did not: %s. See why with " +
		"systemctl status. If this version broke them, mend it and update again. If not, as " +
		"when a disk dies now, type systemctl reset-failed, then the same command again. " +
		"Otherwise the server goes back alone"
	forgives = prefix + "these units fail, and did before this version too, so they do not " +
		"count against it: %s. From another machine nh ends in error for them, even once the " +
		"version is written, unless you type --continue-on-activation-failure.\n"
	unstarted = "read which version started: %w"
	untried   = "%w: %s runs, not %s, so nobody has tried it. Try it, by nh os test in place " +
		"of nh os switch or by sudo %[3]s/bin/switch-to-configuration test, then type the same " +
		"command again, over a new connection from another machine"

	usage = `Usage: monad-boot confirm <version>
       monad-boot without <disk>...
       monad-boot retire
       monad-boot status [<version>]
       monad-boot restarts
       monad-boot stays
       monad-boot left-to-type
       monad-boot before

Write <version>, the store path of a system, on the disks of this server, as the one that
starts next. Each switch runs this command, from the version that started the server: type
nh os test, then nh os switch, instead.

That version, and each one written for good since it started, are written at once. Any other
one must run, with the guard of the start alive to take the server back from it. No unit may
fail with it that did not before, and the sudo that asks must be one of a connection from
another machine, opened since it runs.

It is then written on trial: the next start is of <version>, and the one after of the version
before it, whatever stops the first, a power cut too. Restart the server, then run this
command again, from a new connection and within the minutes that the guard gives: <version>
is then written for good. nh os boot --install-bootloader, which sets
NIXOS_INSTALL_BOOTLOADER=1, writes for good with none of these checks: a version that shuts
you out, or does not start, then stays.

Before all that, a version that does not declare a disk in use is refused, and the disk named,
even the version that started: once started, it would leave that disk out, and the data kept
there may stay unmounted. sudo monad-boot without <disk>... lets the next version written lack
those disks, once: for a disk given up, or when the newer version is broken. When the disks in
use cannot be read, a warning says so, and nothing is refused for them.

retire lets only the last version written start from now on: once each disk here holds it, the
ones before it leave the disks, and leave one that is out when it comes back. It is for a lost
key, which every version from before still lets in: first write one that does not. It is refused
while an update is open, after one that did not stay once restarted, and while a version older
than the last one written runs; else it keeps the one that runs: look first that it is the one
without the key. It ends with the disks that start that one alone from now on: any other disk that
was ever in this server may still start one from before. A disk left out is named, with what ends
that, and is no failure. No way back: nh os rollback fails too, once their generations are gone.

before keeps which units fail, for confirm. Each switch runs it first. While a version is on
trial it keeps nothing.

stays names the next command to type, and exits 65, while the version that runs is only tested or
on trial, while another one waits for a restart, and while a disk that is here holds another one
that was written as the last: the next restart may start it. With 0 it may still name a version
that did not stay after its restart, until another one is written; or say that the one that runs
is not the last one written, that its last write did not end, or that no disk that is here holds
it, when no disk here would start another: a new disk may then be the cure, so nothing keeps it
out. Who enters the server reads the same. status, for a person, says it of <version>, or of the
one that runs, exits 0, and says too when nothing is left to type.

left-to-type says it to a program, in one word, about the version that runs: nothing, with which
stays exits 0, restart, or command for any other one. nothing needs each last version written to
be the one that runs, and a disk that is here to hold it; or none written, and the one that
started running. Any account may ask. One that is not root reads less, and command is then what
it cannot settle, a restart too. It reads nothing in two states where root does not, as a restart
keeps the version that runs: another one waits for it, or it is the last one written, tested over
an older one.

restarts is for the unit monad-boot-restarts: a panic of a system that runs restarts the server,
three times in a row at most. It counts the starts that ended with no shutdown, by a power cut
too: a shutdown in order, or an hour of work, forgets them.

Exit status: 0 when a disk took the version, it stays, or its word was said; 64 for wrong
arguments; 65 when it is refused, or a restart may start another; 70 when a fact cannot be read;
else that of monad-boot-mirror, which writes.
`
)

var errRefused = errors.New("nothing was written")

type server struct {
	addresses func() ([]net.Addr, error)
	faults    func() ([]string, error)
	lacks     func(version string, known []string) ([]string, error)
	sessions  func() ([]session, error)
	talk      io.Writer
	write     func(words ...string) error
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

func (server server) acts(words []string) (text string, code int) {
	switch {
	case slices.Equal(words, []string{"before"}):
		return answer(server.before())
	case slices.Equal(words, []string{"retire"}):
		return server.retire()
	case slices.Equal(words, []string{"restarts"}):
		return answer(server.restarts())
	case len(words) == confirmWords && words[0] == "confirm":
		return answer(server.confirm(words[1]))
	case len(words) >= confirmWords && words[0] == "without":
		return answer(server.without(words[1:]))
	default:
		return usage, exitUsage
	}
}

func (server server) base() (string, error) {
	booted, err := server.booted()
	if err != nil {
		return "", err
	}

	line, err := os.ReadFile(filepath.Join(server.root, linePath))
	if err != nil {
		return "", fmt.Errorf("read whether this start is a trial: %w", err)
	}

	base := running.Base(string(line))
	if base == "" {
		return booted, nil
	}

	kept, err := server.kept()
	if slices.Contains(kept, booted) {
		return booted, nil
	}

	return base, err
}

func (server server) booted() (string, error) {
	version, err := running.Started(server.root)
	if err != nil {
		return "", fmt.Errorf(unstarted, err)
	}

	return version, nil
}

func (server server) confirm(version string) error {
	err := server.declares(version)
	if err != nil {
		return err
	}

	base, err := server.over(version)
	if err != nil {
		return err
	}

	err = running.Spend(server.root)
	if err != nil {
		return fmt.Errorf("forget which disks it may lack: %w", err)
	}

	if base != "" {
		return server.write("--trial", version, base)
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
	base, err := server.base()
	if err != nil {
		return false, err
	}

	if version == base {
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

func (server server) over(version string) (string, error) {
	kept, err := server.keeps(version)
	if err != nil || kept {
		return "", err
	}

	err = server.proved(version)
	if err != nil {
		return "", err
	}

	booted, err := server.booted()
	if err != nil || version == booted {
		return "", err
	}

	return server.base()
}

func unwatched(_ string, _ time.Duration, err error) error {
	if err == nil {
		return nil
	}

	return fmt.Errorf("read what the guard saw: %w", err)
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

	if errors.Is(err, running.ErrUnseen) {
		return fmt.Errorf(early, errRefused, err)
	}

	if err != nil {
		return unwatched(seen, since, err)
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

func answer(err error) (text string, code int) {
	switch {
	case err == nil:
		return "", 0
	case errors.Is(err, errRefused):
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
	switch {
	case slices.Equal(words, []string{"--help"}):
		return usage, 0
	case slices.Equal(words, []string{"stays"}):
		return server.stays()
	case slices.Equal(words, []string{"left-to-type"}):
		return server.leftToType()
	case len(words) > 0 && len(words) <= confirmWords && words[0] == "status":
		return server.status(words[1:])
	default:
		return server.acts(words)
	}
}

func write(words ...string) error {
	program, err := exec.LookPath(mirror)
	if err != nil {
		return fmt.Errorf("find what writes: %w", err)
	}

	//nolint:gosec // The versions are ones that run, or that a disk holds.
	err = syscall.Exec(program, append([]string{mirror}, words...), os.Environ())

	return fmt.Errorf("%s: %w", program, err)
}
