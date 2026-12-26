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
	"errors"
	"fmt"
	"log"
	"os"
	"syscall"
	"time"
)

const (
	alone    = "no version goes back alone: %v"
	flush    = 10 * time.Second
	initPath = "/init"
	kmsg     = "1/root/dev/kmsg"
	name     = "monad-guard"
	private  = 0o700
	proc     = "/proc"
	procfs   = "proc"
	reboot   = syscall.Signal(34 + 5)
	spared   = "-1000"
)

func main() {
	log.SetFlags(0)
	log.SetPrefix(name + ": ")

	if os.Getpid() == 1 {
		log.Fatal(become())
	}

	limit, err := prepare()
	if err != nil {
		log.Fatalf(alone, err)
	}

	machine{
		say:     say,
		restart: func() error { return syscall.Kill(1, reboot) },
		force:   force,
		proc:    ".",
		limit:   limit,
	}.watch()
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

func prepare() (time.Duration, error) {
	err := os.MkdirAll(proc, private)
	if err != nil {
		return 0, err
	}

	flags := uintptr(syscall.MS_NODEV | syscall.MS_NOEXEC | syscall.MS_NOSUID)

	err = syscall.Mount(procfs, proc, procfs, flags, "")
	if err != nil {
		return 0, fmt.Errorf("mount %s: %w", proc, err)
	}

	err = os.Chdir(proc)
	if err != nil {
		return 0, err
	}

	err = os.WriteFile("self/oom_score_adj", []byte(spared), 0)
	if err != nil {
		return 0, err
	}

	line, err := os.ReadFile("cmdline")
	if err != nil {
		return 0, err
	}

	return minutes(string(line))
}

func say(message string) {
	journal, err := os.OpenFile(kmsg, os.O_WRONLY, 0)
	if err != nil {
		log.Print(message)

		return
	}

	_, err = fmt.Fprintf(journal, "<3>%s: %s", name, message)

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
