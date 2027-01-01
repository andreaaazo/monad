// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx // The rest is one step.
package main

import (
	"os"
	"syscall"
	"time"
)

const heard = 4096

// bell rings when a file of its folder that was open to be written is closed, as a switch closes
// the lock of NixOS when it ends. It only ends a rest of the guard, whose look judges.
type bell struct {
	calls  *os.File
	folder string
	watch  int
}

func hang(folder string) *bell {
	//nolint:errcheck // With no watch each rest lasts its whole pause.
	watch, _ := syscall.InotifyInit1(syscall.IN_CLOEXEC | syscall.IN_NONBLOCK)

	return &bell{os.NewFile(uintptr(watch), "inotify"), folder, watch}
}

// rest asks for the folder each time: it may be there only now, or be another one.
func (bell *bell) rest(pause time.Duration) {
	ends := time.Now().Add(pause)

	_, err := syscall.InotifyAddWatch(bell.watch, bell.folder, syscall.IN_CLOSE_WRITE)
	if err == nil {
		err = bell.calls.SetReadDeadline(ends)
	}

	if err == nil {
		_, err = bell.calls.Read(make([]byte, heard))
	}

	if err != nil {
		time.Sleep(time.Until(ends))
	}
}
