// SPDX-FileCopyrightText: 2027 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // As in check.go.
package sets

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strconv"
	"strings"
)

const (
	rmdir   = "rmdir"
	failing = "block_rq_error"
	listens = "sys/kernel/tracing/instances/monad-disks-"
	// Little is how many KiB of what fails the kernel keeps for each processor: a thousand lines.
	little = "64"
)

var (
	errGibberish = errors.New("its words changed")
	errLost      = errors.New("it dropped lines")
	errNowhere   = errors.New("no partition is found under a leg")
	errStranger  = errors.New("a disk with a number that is none here failed a read")
	errDeaf      = errors.New("the kernel does not say which reads fail")
)

// reach is where a leg is on its disk, as the kernel says it: in sectors from the first one.
type reach struct {
	leg, device string
	from, until int
}

// request is one that a disk failed, by the number of the disk.
type request struct {
	device string
	sector int
	isRead bool
}

// listened does the sweep of a check while the kernel writes down each request that a disk fails,
// and counts the reads that each leg failed. Neither md nor dm-integrity counts a sector that a
// disk does not read for a check, and md mends it. With a kernel that does not say them all, deaf
// is why, and both copies are read all the same.
func (host *Host) listened(
	ctx context.Context, machine *server, set *declared, folder string,
) (failed map[string]int, deaf, sweepErr error) {
	ear := listens + set.Array
	deaf = host.listens(ctx, machine, ear)
	isStopped := ctx.Err() != nil
	sweepErr = host.sweep(ctx, machine, folder)
	if deaf == nil {
		failed, deaf = host.hears(context.WithoutCancel(ctx), machine, set, ear)
	}
	if deaf == nil || isStopped {
		return failed, nil, sweepErr
	}
	host.Say(fmt.Errorf("%w, since %w", errDeaf, deaf))

	return failed, deaf, sweepErr
}

// listens has the kernel write in a folder of this check alone, after one that was killed. A
// kernel that does not write leaves no folder, which is the mark of a check that was killed.
func (host *Host) listens(ctx context.Context, machine *server, ear string) error {
	if machine.exists(ear) {
		if _, clearErr := host.Run(ctx, "", rmdir, "/"+ear); clearErr != nil {
			return clearErr
		}
	}
	if _, makeErr := host.Run(ctx, "", "mkdir", "/"+ear); makeErr != nil {
		return makeErr
	}
	deaf := host.order(ctx, ear, "buffer_size_kb", little)
	if deaf == nil {
		deaf = host.order(ctx, ear, "events/block/"+failing+"/enable", "1")
	}
	if deaf == nil {
		return nil
	}
	_, endErr := host.Run(context.WithoutCancel(ctx), "", rmdir, "/"+ear)

	return errors.Join(deaf, endErr)
}

// hears counts what the kernel wrote of each leg, and has it write no more. What it did not say,
// or says of a disk that this server does not name, takes nothing from what it said.
func (host *Host) hears(
	ctx context.Context, machine *server, set *declared, ear string,
) (failed map[string]int, deaf error) {
	said, readErr := fs.ReadFile(host.Files, path.Join(ear, "trace"))
	if _, endErr := host.Run(ctx, "", rmdir, "/"+ear); endErr != nil {
		host.Say(endErr)
	}
	legs, seatErr := machine.reaches(set)
	failed, deaf = make(map[string]int), cmp.Or(readErr, seatErr, lost(string(said)))
	disks := machine.disks()
	for line := range strings.Lines(string(said)) {
		_, event, fails := strings.Cut(line, failing+": ")
		if !fails {
			continue
		}
		asked, wordErr := parse(event)
		if wordErr == nil && asked.isRead && !slices.Contains(disks, asked.device) {
			wordErr = fmt.Errorf("%w, %q", errStranger, asked.device)
		}
		deaf = cmp.Or(deaf, wordErr)
		if at := slices.IndexFunc(legs, func(leg reach) bool { return leg.holds(asked) }); at >= 0 {
			failed[legs[at].leg]++
		}
	}

	return failed, deaf
}

// lost says whether the kernel dropped lines, as for a disk that fails all that it is asked. Its
// second line says how many it has, and how many it wrote.
func lost(said string) error {
	_, counts, has := strings.Cut(said, "entries-in-buffer/entries-written: ")
	if !has {
		return nil
	}
	var here, written int
	if _, err := fmt.Sscanf(counts, "%d/%d", &here, &written); err != nil {
		return errors.Join(errGibberish, err)
	}
	if here < written {
		return fmt.Errorf("%w, %d of %d", errLost, written-here, written)
	}

	return nil
}

// disks are the numbers of every disk and partition that this server names, as the event
// writes them. One of the paths of an NVMe disk has a number that is none of them.
func (machine *server) disks() []string {
	all := machine.children(blocks)
	disks := make([]string, 0, len(all))
	for _, each := range all {
		disks = append(disks, comma(machine.value(path.Join(blocks, each.Name()), deviceNo)))
	}

	return disks
}

func comma(number string) string { return strings.Replace(number, ":", ",", 1) }

// reaches are the legs in use, each by the number of its disk and the sectors of its partition.
// The kernel says both: the unit of a check sees no name of a disk in /dev.
func (machine *server) reaches(set *declared) ([]reach, error) {
	var legs []reach
	for _, held := range slices.Concat(set.Members, set.Spares) {
		if !machine.serves(set.Array, held.Name) {
			continue
		}
		whole, part := machine.seat(held.Name)
		from, fromErr := strconv.Atoi(machine.value(path.Join(blocks, part), "start"))
		size, sizeErr := strconv.Atoi(machine.value(path.Join(blocks, part), sectorsOf))
		if whole == "" || fromErr != nil || sizeErr != nil {
			return nil, fmt.Errorf("%w, %s", errNowhere, held.Name)
		}
		device := comma(machine.value(path.Join(blocks, whole), deviceNo))
		legs = append(legs, reach{leg: held.on(), device: device, from: from, until: from + size})
	}

	return legs, nil
}

// seat is the disk and the partition under an open leg, or nothing.
func (machine *server) seat(name string) (whole, part string) {
	if device := machine.opened[name]; machine.exists(path.Join(blocks, device, slaves)) {
		for _, under := range machine.children(path.Join(blocks, device, slaves)) {
			part = under.Name()
		}
	}
	if part == "" {
		return "", ""
	}
	for _, each := range machine.children(blocks) {
		if machine.exists(path.Join(blocks, each.Name(), part, numbered)) {
			whole = each.Name()
		}
	}

	return whole, part
}

// holds says whether a request is a read of this leg, and not of another part of its disk.
func (leg *reach) holds(asked *request) bool {
	return asked.isRead && leg.device == asked.device && leg.from <= asked.sector &&
		asked.sector < leg.until
}

// parse reads "8,0 R () 99928 + 128 none,0,0 [-61]": the disk, what was asked of it, and the first
// sector.
func parse(event string) (*request, error) {
	const least = 4

	words := strings.Fields(event)
	if len(words) < least {
		return &request{}, fmt.Errorf("%w, as %q", errGibberish, event)
	}
	sector, err := strconv.Atoi(words[3])

	return &request{
		device: words[0], isRead: err == nil && strings.HasPrefix(words[1], "R"), sector: sector,
	}, err
}
