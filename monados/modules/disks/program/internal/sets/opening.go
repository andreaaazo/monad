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
	booted     = "default.target"
	retry      = ". To try again: %s"
	behind     = "--no-block"
	closing    = 20
	cryptsetup = "cryptsetup"
	deferred   = "--deferred"
	looping    = "losetup"
	fresh      = "-new"
	ownerOnly  = 0o600
	noLocks    = "--disable-locks"
	noPlace    = " gave no place to a disk in %v, so its data stay closed: cat /proc/mdstat says " +
		"what it does"
	opening  = "read-fast"
	replayed = "-copy"
	room     = 1 << 30
	showing  = "/run/monad-disks-read"
	undo     = "remove"
	unlock   = "open"
	sizeOf   = "measure %s: %w"
	unnamed  = 0x400000
	unopened = "%s does not open, so it was not read: %w. Not added again, and left as on the " +
		"day it went out: %s, which may be the only one that still has what it held" + connected +
		". sudo monad-disks look %s shows it" + retry
	skipped = "%s was not read, so nothing comes back to it: %w" + retry
)

var (
	errFull = errors.New("the copy of what its opening changes filled up or was not written")
	errLeft = errors.New("its data were unmounted meanwhile")
	errRoom = errors.New("too little room in the system")
)

// Hider makes a file with no name in a folder with room for all of it, and gives a path to it,
// which holds until it is let go.
type Hider func(folder string, size int) (file string, letGo func() error, failure error)

type volume struct {
	name   string
	from   string
	open   string
	store  string
	shown  string
	key    []string
	room   int
	asks   bool
	writes bool
}

// Hide is the Hider of the kernel. The file is gone once nothing holds it, after a power cut too.
func Hide(folder string, size int) (file string, letGo func() error, failure error) {
	volume := &syscall.Statfs_t{}
	if statErr := syscall.Statfs(folder, volume); statErr != nil {
		return "", nil, fmt.Errorf(sizeOf, folder, statErr)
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
// other work, and starts what waited for those data. It says why it leaves data as they are: what
// stays closed in silence waits for an owner who does not know.
func (host *Host) starts(
	ctx context.Context, layout *Layout, read map[string][]string, moves chan<- string,
) error {
	machine := look(host.Files, host.Namer)
	for _, name := range slices.Sorted(maps.Keys(layout.Sets)) {
		set := layout.Sets[name]
		if set.Read.Key == "" {
			continue
		}
		why := machine.keeps(&set, layout.Mounts[name])
		if why == "" {
			startErr := host.start(ctx, machine, &set, layout.Mounts[name], moves)
			if startErr != nil {
				return startErr
			}
		} else if read[set.Array] != nil {
			host.Say("the data of ", set.Array, " stay as they are: ", why)
		}
	}

	return machine.failure
}

func (host *Host) start(
	ctx context.Context, machine *server, set *declared, mount string, moves chan<- string,
) error {
	moves <- set.Array + noPlace
	waitErr := machine.awaits(ctx, set.Array, func() bool {
		return machine.many(set, machine.placed) >= machine.places(set)
	})
	if waitErr != nil {
		return waitErr
	}

	return host.wakes(ctx, mount)
}

// wakes mounts the closed data and starts what waited for them, once nothing that a killed read
// left open holds them. It names the mount, which local-fs.target wants: the start of a target
// tries again what it wants itself, not what another one wants that was reached before.
func (host *Host) wakes(ctx context.Context, mount string) error {
	if clearErr := host.clears(ctx); clearErr != nil {
		return clearErr
	}
	_, startErr := host.Run(ctx, "", systemctl, start, behind, mount, booted)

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

func (host *Host) filled(ctx context.Context, held *volume) error {
	said, readErr := host.Read(ctx, "", mapper, reports, held.name+replayed)
	if readErr == nil && !strings.Contains(said, "/") {
		return fmt.Errorf("%w: %d MiB in %s", errFull, held.room/mebibyte, held.store)
	}

	return readErr
}

func (host *Host) hides(ctx context.Context, held *volume) error {
	file, letGo, hideErr := host.Hide(held.store, held.room)
	if hideErr != nil {
		return hideErr
	}
	device, loopErr := host.Run(ctx, "", looping, "--find", "--show", file)
	if failure := errors.Join(loopErr, letGo()); failure != nil {
		return failure
	}
	device = strings.TrimSpace(device)
	_, keyErr := host.Run(ctx, "", cryptsetup, unlock, "--type", "plain", "--cipher",
		"aes-xts-plain64", "--key-size", "512", "--key-file", "/dev/urandom", device,
		held.name+fresh)
	_, leaveErr := host.Run(context.WithoutCancel(ctx), "", looping, "--detach", device)

	return errors.Join(keyErr, leaveErr)
}

// opens mounts, read only and for this process alone, what a btrfs holds under its LUKS. Its log
// is replayed, and so read, in a copy: what it changes goes to a file with no name, under a key
// that only the memory holds, and nothing is written on the disk of the btrfs. A LUKS that stayed
// open when its data were unmounted is read as it is, since it opens once.
func (host *Host) opens(ctx context.Context, held *volume) (made []string, failure error) {
	from, made := held.open, []string{held.name + replayed, held.name + fresh}
	if from == "" {
		if openErr := host.unlocks(ctx, held); openErr != nil {
			return made, openErr
		}
		from, made = held.name, append(made, held.name)
	}
	sectors, sizeErr := host.Read(ctx, "", "blockdev", "--getsz", mapped+from)
	if sizeErr != nil {
		return made, sizeErr
	}
	place := &part{reached: held.shown}

	return made, host.each(ctx, [][]string{
		{
			mapper, creates, held.name + replayed, table, "0 " + strings.TrimSpace(sectors) +
				" snapshot " + mapped + from + " " + mapped + held.name + fresh + " N 8",
		},
		place.mounts(held.name+replayed, "ro,nosuid,nodev,noexec"),
	})
}

func (host *Host) unlocks(ctx context.Context, held *volume) error {
	words := []string{cryptsetup, unlock, noLocks}
	if !held.writes {
		words = []string{cryptsetup, unlock, readOnly, noLocks}
	}
	names := []string{held.from, held.name}
	_, openErr := host.Run(ctx, "", slices.Concat(words, held.key, names)...)
	if openErr != nil && held.asks {
		openErr = host.Hand(ctx, slices.Concat(words, names)...)
	}

	return openErr
}

// reaches opens the closed data. Each device goes once nothing holds it, so a kill leaves none.
func (run *reading) reaches(ctx context.Context) error {
	failure := run.clears(ctx)
	if failure == nil {
		failure = run.hides(ctx, run.closed)
	}
	if failure != nil {
		return run.not(failure)
	}
	made, failure := run.opens(ctx, run.closed)
	if failure == nil {
		_, failure = run.Run(ctx, "", append([]string{mapper, undo, deferred}, made...)...)
	}
	if failure == nil {
		return nil
	}
	if fullErr := run.filled(ctx, run.closed); errors.Is(fullErr, errFull) {
		return run.not(fullErr)
	}

	return fmt.Errorf(unopened, run.held.array, failure, run.waits, run.held.Disk, run.again)
}

func (held *part) name() string {
	return strings.TrimPrefix(held.array, "md_")
}

func (machine *server) closedBy(held *part, name, place string) *volume {
	closed := &volume{
		name: name, from: "/dev/" + held.array, open: "", store: "", shown: place,
		key: []string{"--key-file=" + held.read.Key}, room: 0, asks: false, writes: false,
	}
	if machine.opened[held.name()] != "" {
		closed.open = held.name()
	}

	return closed
}

// keeps says why the data of an array are not opened now, or nothing.
func (machine *server) keeps(set *declared, mount string) string {
	if !machine.runs(set.Array) {
		return "it does not run"
	}
	if machine.mounted(mount) != nil {
		return "they are open in " + mount
	}
	if machine.many(set, machine.sound) >= machine.places(set) {
		return ""
	}
	out := make([]string, 0, len(set.Members))
	for _, each := range set.Members {
		if fault := broken(machine.value(machine.entry(set.Array, each.Name), role)); fault != "" {
			out = append(out, each.Name+fault)
		}
	}

	return strings.Join(out, ", ")
}

func (machine *server) lasting() []string {
	return slices.DeleteFunc([]string{
		opening + replayed, opening, opening + fresh,
	}, func(name string) bool {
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

func (machine *server) places(set *declared) int {
	return machine.count(machine.value(path.Join(arrays, set.Array, "md"), raidDisks))
}

func (machine *server) sound(entry string) bool {
	return broken(machine.value(entry, role)) == ""
}

func (machine *server) withheld(set *declared, mount string) bool {
	return set.Read.Key != "" && machine.runs(set.Array) && machine.mounted(mount) == nil
}
