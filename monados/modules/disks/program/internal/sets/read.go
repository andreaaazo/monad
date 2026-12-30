// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Each step has one function, and each error names its command.
package sets

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"slices"
	"strings"
	"syscall"
	"time"
)

const (
	adds      = "no old disk came back in %v: one that md takes is very slow, or gives no answer"
	connected = ". What else that disk holds may be in use: leave it connected"
	announced = "reading what %s holds on %s before it adds %s again: %d of %d parts of 16 GiB " +
		"are left"
	head   = -1
	latent = "%s %w, and sudo journalctl --boot --grep='scrub.*path' names files that hold " +
		"them. Not added again, and left as on the day it went out: %s, which may be the only " +
		"one that still has them" + connected
	slow     = " ended in %v: a disk in use is very slow, or gives no answer"
	restarts = "sudo systemctl start --no-block "
	slowly   = 30 * time.Minute
	stretch  = 16 << 30
	week     = 7 * day
)

var (
	errBlocks  = errors.New("holds blocks that do not read")
	errSwapped = errors.New("a swap file is in use, and a scrub skips the blocks around it")
	errUnsized = errors.New("the kernel does not say how large the btrfs is")
)

type reading struct {
	*returning

	held   *part
	closed *volume
	moves  chan<- string
	mount  string
	waits  string
	again  string
	begun  string
	used   []string
	lost   []int
	size   int
}

type record struct {
	Began time.Time `json:"began"`
	Start string    `json:"start,omitempty"`
	Disks []string  `json:"disks"`
	Parts []int     `json:"parts"`
}

// ReadDisks tries again each disk that had a place in its array. Before the first comes back, it
// reads all that the disks in use hold, as the copy would erase, on the one that comes back, the
// last good copy of a block that no longer reads. Then it judges each again, and adds it. Data that
// stay closed meanwhile are read on their own, and it starts what waited for them. A read that was
// cut goes on from the parts that it had read.
func (host *Host) ReadDisks(ctx context.Context, layout *Layout) error {
	moves, ends := host.warns(adds)
	defer ends()
	failure := host.readThenAdd(ctx, layout, moves)
	select {
	case <-ctx.Done():
		host.Say("stopped before its end: the next start goes on with it")

		return nil
	default:
		return failure
	}
}

func (host *Host) readThenAdd(ctx context.Context, layout *Layout, moves chan<- string) error {
	if leftErr := host.leaves(ctx, layout); leftErr != nil {
		return leftErr
	}
	read, unread := make(map[string][]string), make([]string, 0)
	run := host.returning(layout, read)
	stayed := run.every(ctx, layout, false)
	for held := run.next(unread); held != nil; held = run.next(unread) {
		reading := run.reading(held, moves)
		sound := reading.whole(ctx)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if !sound {
			unread = append(unread, held.array)

			continue
		}
		moves <- adds
		read[held.array] = reading.used
		run = host.returning(layout, read)
		stayed = run.every(ctx, layout, false)
	}
	if len(unread) > 0 {
		stayed = errStayed
	}

	return errors.Join(stayed, run.machine.failure, host.starts(ctx, layout, moves))
}

func (host *Host) stopReading(ctx context.Context, layout *Layout, parts []*part) error {
	for _, held := range parts {
		if held.read.Unit == "" {
			continue
		}
		if waitErr := host.yields(ctx, layout); waitErr != nil {
			return waitErr
		}
		stops := [][]string{
			{systemctl, stop, held.read.Unit}, {remove, force, held.read.Result},
		}
		stopErr := errors.Join(host.leaves(ctx, layout), host.each(ctx, stops), host.clears(ctx))
		if stopErr != nil {
			return stopErr
		}
	}

	return nil
}

// warns says a text again each time that it stands for too long: what this does then may never
// end, as a question to a disk that gives no answer.
func (host *Host) warns(text string) (moves chan<- string, ends func()) {
	next, ended := make(chan string), make(chan struct{})
	go func() {
		defer close(ended)
		for goes := true; goes; {
			select {
			case text, goes = <-next:
			case <-time.After(slowly):
				host.Say(fmt.Sprintf(text, slowly))
			}
		}
	}()

	return next, func() {
		close(next)
		<-ended
	}
}

func (kept *record) next(lost []int) int {
	part := 0
	for slices.Contains(kept.Parts, part) || slices.Contains(lost, part) {
		part++
	}

	return part
}

func (run *reading) all(ctx context.Context) error {
	_, run.size = run.Namer(run.mount, "1")
	if run.size == 0 {
		return errUnsized
	}
	for {
		run.moves <- "no part of " + run.held.array + slow
		now := run.machine.inUse(run.held.array)
		swapped := run.machine.swapped(run.again)
		if failure := cmp.Or(run.machine.failure, swapped, run.left()); failure != nil {
			return failure
		}
		next := run.kept(now).next(run.lost)
		switch {
		case !slices.Equal(now, run.used):
			run.begins(ctx, now)
		case next*stretch < run.size:
			if partErr := run.reads(ctx, next); partErr != nil {
				return partErr
			}
		case len(run.lost) > 0:
			return nil
		default:
			run.Say("each block that ", run.held.array, " holds reads")

			return nil
		}
	}
}

func (run *reading) begins(ctx context.Context, used []string) {
	parts := (run.size + stretch - 1) / stretch
	run.Say(fmt.Sprintf(announced, run.held.array, strings.Join(used, joint), run.waits,
		parts-len(run.kept(used).Parts), parts))
	run.used = used
	_, readErr := run.Read(ctx, "", copying, "if=/dev/"+run.held.array, "of=/dev/null", "bs=1M",
		"count=17", direct, quietly)
	if readErr != nil {
		run.lost = append(run.lost, head)
	}
}

func (run *reading) kept(used []string) *record {
	found, now := &record{}, run.Now().UTC()
	content := run.machine.value("", run.held.read.Result[1:])
	if json.Unmarshal([]byte(content), found) != nil || !slices.Equal(found.Disks, used) ||
		(run.begun != "" && found.Start != run.begun) ||
		now.Before(found.Began) || now.Sub(found.Began) > week {
		return &record{Began: now, Start: run.begun, Disks: used, Parts: nil}
	}

	return found
}

func (run *reading) left() error {
	if run.held.mount == "" || run.machine.mounted(run.mount) != nil {
		return nil
	}

	return run.not(errLeft)
}

func (run *reading) loss() error {
	if len(run.lost) == 0 {
		return nil
	}

	return fmt.Errorf(latent, run.held.array, errBlocks, run.waits)
}

func (run *reading) not(reason error) error {
	return fmt.Errorf(skipped, run.held.array, reason, run.again)
}

func (run *reading) reads(ctx context.Context, part int) error {
	damaged, readErr := run.scrubs(ctx, part)
	if run.closed != nil {
		if fullErr := run.filled(ctx, run.closed); fullErr != nil {
			return run.not(fullErr)
		}
	}
	if errors.Is(readErr, syscall.EIO) || errors.Is(readErr, syscall.EUCLEAN) {
		run.Say(readErr)
		damaged, readErr = true, nil
	}
	if damaged {
		run.lost = append(run.lost, part)
	}
	if readErr != nil || damaged || run.left() != nil ||
		!slices.Equal(run.used, run.machine.inUse(run.held.array)) {
		return readErr
	}
	kept := run.kept(run.used)
	kept.Parts = append(kept.Parts, part)

	return run.keep(ctx, run.held.read, kept)
}

func (run *reading) scrubs(ctx context.Context, part int) (damaged bool, failure error) {
	from := part * stretch
	damaged, failure = run.Scrub(ctx, run.mount, from, from+stretch)
	if !errors.Is(failure, syscall.EINPROGRESS) {
		return damaged, failure
	}
	if _, stopErr := run.Run(ctx, "", systemctl, stop, run.held.scrub.Unit); stopErr != nil {
		return false, stopErr
	}
	damaged, failure = run.Scrub(ctx, run.mount, from, from+stretch)
	if errors.Is(failure, syscall.EINPROGRESS) {
		failure = fmt.Errorf("%w: run sudo btrfs scrub cancel %s, then %s", failure, run.mount,
			run.again)
	}

	return damaged, failure
}

func (run *reading) whole(ctx context.Context) (sound bool) {
	var failure error
	run.moves <- "no part of " + run.held.array + slow
	if run.closed != nil {
		failure = run.reaches(ctx)
	}
	if failure == nil {
		failure = run.all(ctx)
	}
	if ctx.Err() != nil {
		failure = nil
	}
	if run.closed != nil {
		failure = errors.Join(failure, run.closes(ctx))
	}
	failure = errors.Join(run.loss(), failure)
	if failure != nil {
		run.Say(failure)
	}

	return failure == nil
}

// next gives a disk of an array that was not read yet, those of the system first.
func (run *returning) next(unread []string) *part {
	var found *part
	for _, each := range run.old {
		if !slices.Contains(unread, each.array) && (found == nil || each.mount == "") {
			found = each
		}
	}

	return found
}

func (run *returning) reading(held *part, moves chan<- string) *reading {
	disks, mount := make([]string, 0, len(run.old)), cmp.Or(held.mount, "/")
	for _, each := range run.old {
		if each.array == held.array {
			disks = append(disks, each.Name+" of "+each.Disk)
		}
	}
	var closed *volume
	if run.machine.mounted(mount) == nil {
		mount, closed = showing, run.machine.closedBy(held, opening, showing)
		closed.store, closed.room = path.Dir(held.read.Result), room
	}

	return &reading{
		returning: run, held: held, closed: closed, moves: moves, mount: mount,
		waits: strings.Join(disks, joint), again: restarts + held.read.Unit, begun: "", used: nil,
		lost: nil, size: 0,
	}
}

func (machine *server) inUse(array string) []string {
	used := make([]string, 0, len(machine.opened))
	for name := range machine.opened {
		if machine.serves(array, name) {
			used = append(used, name)
		}
	}
	slices.Sort(used)

	return used
}

func (machine *server) swapped(again string) error {
	for line := range strings.Lines(machine.value(processes, "swaps")) {
		if held := strings.Fields(line); len(held) > 1 && held[1] == "file" {
			return fmt.Errorf("%w: run sudo swapoff %s, then %s", errSwapped, held[0], again)
		}
	}

	return nil
}
