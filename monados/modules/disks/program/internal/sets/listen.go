// SPDX-FileCopyrightText: 2027 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // As in check.go.
package sets

import (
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
// disk does not read for a check, and md mends it. With a kernel that does not say them, deaf is
// why, and both copies are read all the same.
func (host *Host) listened(
	ctx context.Context, machine *server, set *declared, folder string,
) (failed map[string]int, deaf, sweepErr error) {
	ear := listens + set.Array
	deaf = host.listens(ctx, machine, ear)
	sweepErr = host.sweep(ctx, machine, folder)
	if deaf == nil {
		failed, deaf = host.hears(context.WithoutCancel(ctx), machine, set, ear)
	}
	if deaf != nil {
		host.Say(fmt.Errorf("%w, since %w", errDeaf, deaf))
	}

	return failed, deaf, sweepErr
}

// listens has the kernel write in a folder of this check alone, after one that was killed.
func (host *Host) listens(ctx context.Context, machine *server, ear string) error {
	if machine.exists(ear) {
		if _, clearErr := host.Run(ctx, "", rmdir, "/"+ear); clearErr != nil {
			return clearErr
		}
	}
	if _, makeErr := host.Run(ctx, "", "mkdir", "/"+ear); makeErr != nil {
		return makeErr
	}
	if roomErr := host.order(ctx, ear, "buffer_size_kb", little); roomErr != nil {
		return roomErr
	}

	return host.order(ctx, ear, "events/block/"+failing+"/enable", "1")
}

// hears counts what the kernel wrote of each leg, and has it write no more.
func (host *Host) hears(
	ctx context.Context, machine *server, set *declared, ear string,
) (map[string]int, error) {
	said, readErr := fs.ReadFile(host.Files, path.Join(ear, "trace"))
	_, endErr := host.Run(ctx, "", rmdir, "/"+ear)
	if heardErr := errors.Join(readErr, endErr); heardErr != nil {
		return nil, heardErr
	}
	failed, legs := make(map[string]int), machine.reaches(set)
	for line := range strings.Lines(string(said)) {
		_, event, fails := strings.Cut(line, failing+": ")
		if !fails {
			continue
		}
		asked, wordErr := parse(event)
		if wordErr != nil {
			return nil, wordErr
		}
		at := slices.IndexFunc(legs, func(leg reach) bool { return leg.holds(asked) })

		if asked.isRead && at >= 0 {
			failed[legs[at].leg]++
		}
	}

	return failed, nil
}

// reaches are the legs in use, each by the numbers of its disk and its partition.
func (machine *server) reaches(set *declared) []reach {
	var legs []reach
	for _, held := range slices.Concat(set.Members, set.Spares) {
		if !machine.serves(set.Array, held.Name) {
			continue
		}
		whole, _ := machine.target(held.Disk)
		part, _ := machine.target(held.Partition)
		from := machine.count(machine.value(path.Join(blocks, part), "start"))
		legs = append(legs, reach{
			leg:    held.on(),
			device: strings.Replace(machine.value(path.Join(blocks, whole), deviceNo), ":", ",", 1),
			from:   from,
			until:  from + machine.count(machine.value(path.Join(blocks, part), sectorsOf)),
		})
	}

	return legs
}

// holds says whether a request is for this leg, and not for another part of its disk.
func (leg *reach) holds(asked *request) bool {
	return leg.device == asked.device && leg.from <= asked.sector && asked.sector < leg.until
}

// parse reads "8,0 R () 99928 + 128 none,0,0 [-61]": the disk, what was asked of it, and the first
// sector.
func parse(event string) (*request, error) {
	const least = 4

	words := strings.Fields(event)
	if len(words) < least {
		return nil, fmt.Errorf("%w, as %q", errGibberish, event)
	}
	sector, numberErr := strconv.Atoi(words[3])

	return &request{
		device: words[0], isRead: strings.HasPrefix(words[1], "R"), sector: sector,
	}, numberErr
}
