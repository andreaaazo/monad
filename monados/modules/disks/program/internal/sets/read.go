// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Each step has one function, and each error names its command.
package sets

import (
	"cmp"
	"context"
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
	latent = "%s %w. Not added again, and left as on the day it went out: %s, which may be the " +
		"only one that still has them" + connected
	slow     = " ended in %v: a disk in use is very slow, or gives no answer"
	restarts = "sudo systemctl start --no-block "
	slowly   = 30 * time.Minute
	stretch  = 16 << 30
	measured = "monad-disks status says how much is left"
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
	since  time.Time
	mount  string
	waits  string
	again  string
	begun  string
	names  []string
	used   []string
	lost   []int
	size   int
}

// record is what a read keeps of an array: the disks that it reads, and the old ones that wait; the
// parts read whole, with their bytes and the time that they took; those that lost a block, with the
// time that the read that met it began; and whether and why it ended, unless a stop cut it. That of
// keep names the start that it read in.
type record struct {
	Began time.Time     `json:"began"`
	Moved time.Time     `json:"moved"`
	Since time.Time     `json:"since,omitzero"`
	Start string        `json:"start,omitempty"`
	Disks []string      `json:"disks"`
	Waits []string      `json:"waits"`
	Parts []int         `json:"parts"`
	Lost  []int         `json:"lost,omitempty"`
	Fault []string      `json:"fault,omitempty"`
	Read  int           `json:"read,omitzero"`
	Held  int           `json:"held,omitzero"`
	Took  time.Duration `json:"took,omitzero"`
	Ended bool          `json:"ended,omitzero"`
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
	run := host.returning(ctx, layout, read)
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
		run = host.returning(ctx, layout, read)
		stayed = run.every(ctx, layout, false)
	}
	if len(unread) > 0 {
		stayed = errStayed
	}

	shut, startErr := host.starts(ctx, layout, moves)
	failure := errors.Join(stayed, run.machine.failure, startErr)
	if failure == nil && len(shut) > 0 {
		host.Say("the data stay closed of ", strings.Join(shut, ", and of "))
	}

	return failure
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

func (kept *record) forgets(part int) {
	kept.Lost = slices.DeleteFunc(kept.Lost, func(lost int) bool { return lost == part })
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
		var stepErr error
		next := run.kept(now).next(run.lost)
		switch {
		case !slices.Equal(now, run.used):
			stepErr = run.begins(ctx, now)
		case next*stretch < run.size:
			stepErr = run.reads(ctx, next)
		case len(run.lost) > 0:
			return nil
		default:
			run.Say("each block that ", run.held.array, " holds reads")

			return nil
		}
		if stepErr != nil {
			return stepErr
		}
	}
}

func (run *reading) begins(ctx context.Context, used []string) error {
	kept, parts := run.kept(used), (run.size+stretch-1)/stretch
	line := fmt.Sprintf(announced, run.held.array, strings.Join(used, joint), run.waits,
		parts-len(kept.Parts), parts)
	if run.begun == "" {
		line += ", and " + measured
	}
	run.Say(line)
	run.used, kept.Waits, kept.Fault, kept.Ended = used, run.names, nil, false
	if run.since.IsZero() {
		run.since = run.Now().UTC()
	}
	_, readErr := run.Read(ctx, "", copying, "if=/dev/"+run.held.array, "of=/dev/null", "bs=1M",
		"count=17", direct, quietly)
	switch {
	case ctx.Err() != nil:
		return ctx.Err()
	case readErr != nil:
		return run.loses(ctx, kept, head)
	default:
		kept.forgets(head)

		return run.notes(ctx, kept)
	}
}

// ends keeps why no old disk comes back, for who asks how the sets are.
func (run *reading) ends(ctx context.Context, failure error) error {
	kept := run.kept(run.machine.inUse(run.held.array))
	kept.Waits, kept.Ended = run.names, true
	if failure != nil {
		kept.Fault = strings.Split(failure.Error(), "\n")
	}

	return run.notes(ctx, kept)
}

func (run *reading) kept(used []string) *record {
	now := run.Now()
	found := run.machine.recorded(run.held.read, used, now)
	if found == nil || (run.begun != "" && found.Start != run.begun) {
		return &record{
			Began: now.UTC(), Start: run.begun, Disks: used, Lost: slices.Clone(run.lost),
		}
	}

	return found
}

func (run *reading) left() error {
	if run.held.mount == "" || run.machine.mounted(run.mount) != nil {
		return nil
	}

	return run.not(errLeft)
}

func (run *reading) loses(ctx context.Context, kept *record, part int) error {
	kept.forgets(part)
	run.lost, kept.Lost = append(run.lost, part), append(kept.Lost, part)

	return run.notes(ctx, kept)
}

// loss sends to the status for the steps, but for keep, which gives its own: a disk set aside waits
// for no read there.
func (run *reading) loss() error {
	if len(run.lost) == 0 {
		return nil
	}
	step := "monad-disks status says what to do"
	if run.begun != "" {
		step = journal(run.since, run.Now())
	}

	return fmt.Errorf(latent+". %s", run.held.array, errBlocks, run.waits, step)
}

func (run *reading) not(reason error) error {
	return fmt.Errorf(skipped, run.held.array, reason, run.again)
}

// notes keeps what became of a part, also when a stop came meanwhile.
func (run *reading) notes(ctx context.Context, kept *record) error {
	kept.Moved = run.Now().UTC()
	if len(run.lost) > 0 {
		kept.Since = run.since
	}

	return run.keep(context.WithoutCancel(ctx), run.held.read, kept)
}

func (run *reading) reads(ctx context.Context, part int) error {
	began := run.Now()
	met, readErr := run.scrubs(ctx, part)
	took := run.Now().Sub(began)
	if run.closed != nil {
		if fullErr := run.filled(context.WithoutCancel(ctx), run.closed); fullErr != nil {
			return run.not(fullErr)
		}
	}
	if errors.Is(readErr, syscall.EIO) || errors.Is(readErr, syscall.EUCLEAN) {
		run.Say(readErr)
		met.Damaged, readErr = true, nil
	}
	kept := run.kept(run.used)
	if met.Damaged {
		return errors.Join(readErr, run.loses(ctx, kept, part))
	}
	if readErr != nil || run.left() != nil ||
		!slices.Equal(run.used, run.machine.inUse(run.held.array)) {
		return readErr
	}
	kept.forgets(part)
	kept.Parts = append(kept.Parts, part)
	kept.Read, kept.Held, kept.Took = kept.Read+met.Read, met.Held, kept.Took+took

	return run.notes(ctx, kept)
}

func (run *reading) scrubs(ctx context.Context, part int) (met Met, failure error) {
	from := part * stretch
	met, failure = run.Scrub(ctx, run.mount, from, from+stretch)
	if !errors.Is(failure, syscall.EINPROGRESS) {
		return met, failure
	}
	if _, stopErr := run.Run(ctx, "", systemctl, stop, run.held.scrub.Unit); stopErr != nil {
		return Met{}, stopErr
	}
	met, failure = run.Scrub(ctx, run.mount, from, from+stretch)
	if errors.Is(failure, syscall.EINPROGRESS) {
		failure = fmt.Errorf("%w: run sudo btrfs scrub cancel %s, then %s", failure, run.mount,
			run.again)
	}

	return met, failure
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
	if ctx.Err() == nil && (failure != nil || len(run.lost) > 0) {
		failure = errors.Join(failure, run.ends(ctx, failure))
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
	disks, names := make([]string, 0, len(run.old)), make([]string, 0, len(run.old))
	for _, each := range run.old {
		if each.array == held.array {
			disks, names = append(disks, each.Name+" of "+each.Disk), append(names, each.Name)
		}
	}
	mount := cmp.Or(held.mount, "/")
	var closed *volume
	if run.machine.mounted(mount) == nil {
		mount, closed = showing, run.machine.closedBy(held, opening, showing)
		closed.store, closed.room = path.Dir(held.read.Result), room
	}

	return &reading{
		returning: run, held: held, closed: closed, moves: moves, mount: mount,
		waits: strings.Join(disks, joint), again: restarts + held.read.Unit, begun: "",
		names: names, since: time.Time{}, used: nil, lost: nil, size: 0,
	}
}

// recorded gives what the read of an array kept, unless it is of other disks. After a week no part
// counts as read any more, and how it ended still holds.
func (machine *server) recorded(held job, used []string, now time.Time) *record {
	found := &record{}
	content := machine.value("", held.Result[1:])
	if decode([]byte(content), found) != nil || !slices.Equal(found.Disks, used) ||
		now.Before(found.Began) {
		return nil
	}
	if now.Sub(found.Began) > week {
		found.Began, found.Parts, found.Read, found.Took = now.UTC(), nil, 0, 0
	}

	return found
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
