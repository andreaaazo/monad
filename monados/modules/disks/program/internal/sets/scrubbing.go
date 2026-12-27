// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx // Each fact of the kernel is read by one explicit function.
package sets

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"syscall"
	"time"
	"unsafe"
)

const (
	scrubCall = 0xc400941b
	scrubStop = 0x941c
)

// Scrubber reads what the btrfs mounted at mount holds between two places of its first device,
// and says whether it met a block with no good copy. It ends early once ctx does.
type Scrubber func(ctx context.Context, mount string, from, until int) (damaged bool, failure error)

// Asked is what the kernel is asked, a btrfs_ioctl_scrub_args: to read the first device between
// two places, and to write nothing. A bad copy that has a good one waits for the monthly scrub.
func Asked(from, until int) *[1024]byte {
	const device, start, end, flags, readOnly = 0, 8, 16, 24, 1
	question := &[1024]byte{}
	for at, value := range map[int]int{device: 1, start: from, end: until, flags: readOnly} {
		//nolint:gosec // No place on a disk is negative.
		binary.NativeEndian.PutUint64(question[at:], uint64(value))
	}

	return question
}

// Damaged reads what the kernel answers in the same bytes: whether it met a block with no good
// copy, a super block that is wrong, or no memory to read one.
func Damaged(answer *[1024]byte) bool {
	const super, unread, lost = 104, 112, 120
	met := uint64(0)
	for _, at := range []int{super, unread, lost} {
		met |= binary.NativeEndian.Uint64(answer[at:])
	}

	return met != 0
}

// ScrubPart is the Scrubber that asks the kernel.
func ScrubPart(ctx context.Context, mount string, from, until int) (damaged bool, failure error) {
	folder, openErr := os.Open(mount) //nolint:gosec // The configuration names it.
	if openErr != nil {
		return false, fmt.Errorf("scrub: %w", openErr)
	}
	answer, ended := Asked(from, until), make(chan syscall.Errno, 1)
	go func() {
		//nolint:gosec // Only the error counts, and the answer has the size it asks.
		_, _, reason := syscall.Syscall(
			syscall.SYS_IOCTL, folder.Fd(), scrubCall, uintptr(unsafe.Pointer(answer)),
		)
		ended <- reason
	}()
	if reason := awaited(ctx, folder, ended); reason != 0 {
		failure = fmt.Errorf("scrub %s: %w", mount, reason)
	}

	return Damaged(answer), errors.Join(failure, folder.Close())
}

func awaited(ctx context.Context, folder *os.File, ended <-chan syscall.Errno) syscall.Errno {
	for {
		select {
		case reason := <-ended:
			return reason
		case <-ctx.Done():
			//nolint:errcheck // A refusal says that the scrub ended, or did not begin yet.
			_, _, _ = syscall.Syscall(syscall.SYS_IOCTL, folder.Fd(), scrubStop, 0)
			time.Sleep(pause)
		}
	}
}
