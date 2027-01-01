// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package main provides the guard of a server, which brings the version before back.
//
// The kernel starts it in place of the initrd's /init. It leaves a copy of itself, which
// watches until the machine stops, then becomes /init.
//
//nolint:maintidx,wrapcheck // Each step stays linear, and the kernel's errors name the call.
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/andreaaazo/monad/monados/modules/boot/program/internal/running"
)

const (
	alone    = "no version goes back alone: %v"
	initPath = "/init"
	kmsg     = "1/root/dev/kmsg"
	name     = "monad-guard"
	nullFile = "1/root/dev/null"
	private  = 0o700
	proc     = "/proc"
	procfs   = "proc"
	reboot   = syscall.Signal(34 + 5)
	spared   = "-1000"
)

type lines struct {
	say  func(message string)
	rest string
}

func main() {
	log.SetFlags(0)
	log.SetPrefix(name + ": ")

	if os.Getpid() == 1 {
		log.Fatal(become())
	}

	line, err := prepare()
	if err != nil {
		log.Fatalf(alone, err)
	}

	server, err := told(line)
	if err != nil {
		log.Fatalf(alone, err)
	}

	server.watch()
}

func become() error {
	_, err := os.StartProcess("/"+name, []string{"@" + name}, &os.ProcAttr{
		Files: []*os.File{os.Stdin, os.Stdout, os.Stderr},
		Sys:   &syscall.SysProcAttr{Cloneflags: syscall.CLONE_NEWNS, Setsid: true},
	})
	if err != nil {
		log.Printf(alone, err)
	}

	//nolint:gosec // The words are those the kernel gives to every init.
	return syscall.Exec(initPath, append([]string{initPath}, os.Args[1:]...), os.Environ())
}

func prepare() (string, error) {
	err := os.MkdirAll(proc, private)
	if err != nil {
		return "", err
	}

	flags := uintptr(syscall.MS_NODEV | syscall.MS_NOEXEC | syscall.MS_NOSUID)

	err = syscall.Mount(procfs, proc, procfs, flags, "")
	if err != nil {
		return "", fmt.Errorf("mount %s: %w", proc, err)
	}

	err = os.Chdir(proc)
	if err != nil {
		return "", err
	}

	err = os.WriteFile("self/oom_score_adj", []byte(spared), 0)
	if err != nil {
		return "", err
	}

	line, err := os.ReadFile("cmdline")

	return string(line), err
}

func told(line string) (machine, error) {
	limit, err := minutes(line)

	return machine{
		say:     say,
		restart: func() error { return syscall.Kill(1, reboot) },
		force:   force,
		rest:    hang(filepath.Dir(lockFile)).rest,
		end:     end,
		run:     run,
		base:    running.Base(line),
		proc:    ".",
		limit:   limit,
		inPlace: goesInPlace(line),
	}, err
}

func end(process string) error {
	number, err := strconv.ParseUint(process, 10, 31)
	if err != nil {
		return err
	}

	return syscall.Kill(int(number), syscall.SIGKILL)
}

func run(version string, limit time.Duration) error {
	bounded, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()

	null, err := os.Open(nullFile)
	if err != nil {
		return err
	}

	command := inSystem(bounded, version)
	command.Stdin = null
	command.Stdout = &lines{say: say}
	command.Stderr = command.Stdout

	return errors.Join(command.Run(), null.Close())
}

func inSystem(bounded context.Context, version string) *exec.Cmd {
	//nolint:gosec // The version is one that the disks hold.
	command := exec.CommandContext(bounded, version+"/sw/bin/nsenter", "--mount=/proc/1/ns/mnt",
		version+"/bin/switch-to-configuration", "test")
	command.Dir = "/"
	command.Env = []string{"NIXOS_NO_CHECK=1", "NIXOS_NO_SYNC=1"}
	command.SysProcAttr = &syscall.SysProcAttr{Chroot: rootFolder}
	command.WaitDelay = flush

	return command
}

func (said *lines) Write(text []byte) (int, error) {
	whole := strings.SplitAfter(said.rest+string(text), "\n")
	last := len(whole) - 1
	said.rest = whole[last]

	for _, line := range whole[:last] {
		said.say(strings.TrimSpace(line))
	}

	return len(text), nil
}

func say(message string) {
	journal, err := os.OpenFile(kmsg, os.O_WRONLY, 0)
	if err != nil {
		log.Print(message)

		return
	}

	_, err = fmt.Fprintf(journal, "<3>%s: %s\n", name, message)

	err = errors.Join(err, journal.Close())
	if err != nil {
		log.Print(message)
	}
}

func force() {
	go syscall.Sync()

	time.Sleep(flush)

	err := syscall.Reboot(syscall.LINUX_REBOOT_CMD_RESTART)
	if err != nil {
		say(fmt.Sprintf("the kernel does not restart the server: %v.", err))
	}
}
