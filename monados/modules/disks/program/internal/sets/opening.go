// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Each step has one function, and each error names its command.
package sets

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"path"
	"slices"
	"strings"
	"syscall"
)

const (
	retry      = ". To try again: sudo systemctl start --no-block %s"
	behind     = "--no-block"
	closing    = 20
	cryptsetup = "cryptsetup"
	looping    = "losetup"
	origin     = "read-fast"
	ownerOnly  = 0o600
	noPlace    = " gave no place to a disk in %v, so its data stay closed: cat /proc/mdstat says " +
		"what it does"
	replayed = "read-fast-copy"
	room     = 1 << 30
	showing  = "/run/monad-disks-read"
	undo     = "remove"
	unlock   = "open"
	unnamed  = 0x400000
	unopened = "%s does not open, so it was not read: %w. Not added again, and left as on the " +
		"day it went out: %s, which may be the only one that still has what it held" + connected +
		retry
	skipped = "%s was not read, so nothing comes back to it: %w" + retry
	written = "read-fast-new"
)

var (
	errFull = errors.New("the copy of what its opening changes, in 1 GiB of the system, filled " +
		"up or was not written")
	errLeft = errors.New("its data were unmounted meanwhile")
	errRoom = errors.New("too little room in the system")
)

// Hider makes a file with no name in a folder with room for all of it, and gives a path to it,
// which holds until it is let go.
type Hider func(folder string, size int) (file string, letGo func() error, failure error)

// Hide is the Hider of the kernel. The file is gone once nothing holds it, after a power cut too.
func Hide(folder string, size int) (file string, letGo func() error, failure error) {
	volume := &syscall.Statfs_t{}
	if statErr := syscall.Statfs(folder, volume); statErr != nil {
		return "", nil, fmt.Errorf("measure %s: %w", folder, statErr)
	}
	//nolint:gosec // No volume holds 8 EiB.
	if free := int(volume.Bavail) * int(volume.Bsize); free < size {
		return "", nil, fmt.Errorf("%w: %s has %d MiB free of the %d that this needs, so free %d "+
			"there", errRoom, folder, free/mebibyte, size/mebibyte, (size-free)/mebibyte+1)
	}
	held, openErr := os.OpenFile( //nolint:gosec // The configuration names the folder.
		folder, os.O_RDWR|syscall.O_DIRECTORY|unnamed, ownerOnly,
	)
	if openErr != nil {
		return "", nil, fmt.Errorf("the system takes no writes, and sudo journalctl --boot "+
			"--grep=BTRFS may say why: %w", openErr)
	}
	if growErr := held.Truncate(int64(size)); growErr != nil {
		return "", nil, errors.Join(growErr, held.Close())
	}

	return fmt.Sprintf("/proc/%d/fd/%d", os.Getpid(), held.Fd()), held.Close, nil
}

// starts waits until each place of the closed data has a disk, as md gives one only after its
// other work, and starts what waited for those data.
func (host *Host) starts(ctx context.Context, layout *Layout, moves chan<- string) error {
	machine := look(host.Files, host.Namer)
	for _, name := range slices.Sorted(maps.Keys(layout.Sets)) {
		set := layout.Sets[name]
		if set.Read.Key == "" || !machine.runs(set.Array) ||
			machine.mounted(layout.Mounts[name]) != nil {
			continue
		}
		places := machine.count(machine.value(path.Join(arrays, set.Array, "md"), raidDisks))
		if machine.many(&set, machine.sound) < places {
			continue
		}
		moves <- set.Array + noPlace
		waitErr := machine.awaits(ctx, set.Array, func() bool {
			return machine.many(&set, machine.placed) >= places
		})
		if waitErr != nil {
			return waitErr
		}
		if wakeErr := host.wakes(ctx); wakeErr != nil {
			return wakeErr
		}
	}

	return machine.failure
}

// wakes starts what waited for the closed data, once nothing that a killed read left open holds
// them.
func (host *Host) wakes(ctx context.Context) error {
	if clearErr := host.clears(ctx); clearErr != nil {
		return clearErr
	}
	_, startErr := host.Run(ctx, "", systemctl, start, behind, "default.target")

	return startErr
}

func (host *Host) clears(ctx context.Context) error {
	machine := look(host.Files, host.Namer)
	for _, name := range machine.lasting() {
		if _, clearErr := host.Run(ctx, "", unmap(name)...); clearErr != nil {
			return clearErr
		}
	}

	return machine.failure
}

func (run *reading) closes(ctx context.Context) error {
	ctx = context.WithoutCancel(ctx)
	if look(run.Files, run.Namer).mounted(showing) != nil {
		if _, leaveErr := run.Run(ctx, "", umount, showing); leaveErr != nil {
			return leaveErr
		}
		for range closing {
			if len(look(run.Files, run.Namer).lasting()) == 0 || wait(ctx) != nil {
				break
			}
		}
	}

	return run.clears(ctx)
}

func (run *reading) filled(ctx context.Context) error {
	said, readErr := run.Read(ctx, "", mapper, "status", replayed)
	if readErr == nil && !strings.Contains(said, "/") {
		return errFull
	}

	return readErr
}

func (run *reading) hides(ctx context.Context) error {
	file, letGo, hideErr := run.Hide(path.Dir(run.held.read.Result), room)
	if hideErr != nil {
		return hideErr
	}
	device, loopErr := run.Run(ctx, "", looping, "--find", "--show", file)
	if failure := errors.Join(loopErr, letGo()); failure != nil {
		return failure
	}
	device = strings.TrimSpace(device)
	_, keyErr := run.Run(ctx, "", cryptsetup, unlock, "--type", "plain", "--cipher",
		"aes-xts-plain64", "--key-size", "512", "--key-file", "/dev/urandom", device, written)
	_, leaveErr := run.Run(context.WithoutCancel(ctx), "", looping, "--detach", device)

	return errors.Join(keyErr, leaveErr)
}

// opens mounts, read only and for this process alone, what the closed data hold. The log of btrfs
// is replayed, and so read, in a copy: what it changes goes to a file with no name on the disk of
// the system, under a key that only the memory holds, and nothing is written on the disk in use.
// Each device goes once nothing holds it, so a kill leaves none open. Data whose LUKS stayed open
// when they were unmounted are read through it, as it opens once.
func (run *reading) opens(ctx context.Context) error {
	from, made := run.held.name(), []string{replayed, written}
	if run.machine.opened[from] == "" {
		_, openErr := run.Run(ctx, "", cryptsetup, unlock, "--readonly", "--disable-locks",
			"--key-file="+run.held.read.Key, "/dev/"+run.held.array, origin)
		if openErr != nil {
			return openErr
		}
		from, made = origin, append(made, origin)
	}
	sectors, sizeErr := run.Read(ctx, "", "blockdev", "--getsz", mapped+from)
	if sizeErr != nil {
		return sizeErr
	}

	apart := *run.held
	apart.reached = showing

	return run.each(ctx, [][]string{
		{
			mapper, "create", replayed, "--table", "0 " + strings.TrimSpace(sectors) +
				" snapshot " + mapped + from + " " + mapped + written + " N 8",
		},
		apart.mounts(replayed, "ro,nosuid,nodev,noexec"),
		append([]string{mapper, undo, "--deferred"}, made...),
	})
}

func (run *reading) reaches(ctx context.Context) error {
	failure := run.clears(ctx)
	if failure == nil {
		failure = run.hides(ctx)
	}
	if failure != nil {
		return run.not(failure)
	}
	failure = run.opens(ctx)
	switch {
	case failure == nil:
		return nil
	case errors.Is(run.filled(ctx), errFull):
		return run.not(errFull)
	default:
		return fmt.Errorf(unopened, run.held.array, failure, run.waits, run.held.read.Unit)
	}
}

func (held *part) name() string {
	return strings.TrimPrefix(held.array, "md_")
}

func (machine *server) lasting() []string {
	return slices.DeleteFunc([]string{replayed, origin, written}, func(name string) bool {
		return machine.opened[name] == ""
	})
}

func (machine *server) many(set *declared, judged func(entry string) bool) int {
	found := 0
	for _, each := range set.Members {
		if judged(machine.entry(set.Array, each.Name)) {
			found++
		}
	}

	return found
}

func (machine *server) sound(entry string) bool {
	return broken(machine.value(entry, role)) == ""
}
