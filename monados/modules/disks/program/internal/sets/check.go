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
	"maps"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	endless   = "4611686018427387904"
	noMirror  = "%s is not a mirrored array of this server"
	syncEnd   = "sync_max"
	unmatched = 3
)

var (
	errAsleep    = errors.New("the array does not run")
	errKilled    = errors.New("the check was killed before it read every block")
	errUncounted = errors.New("dm-integrity does not say how many blocks did not match")
	errUnread    = errors.New("the check was cut before it read every block")
)

// tally is what one leg met: the blocks that md wrote again after a read, and those that
// dm-integrity refused since it opened, which md does not count when a check meets them.
type tally struct {
	entry     string
	errors    int
	unmatched int
}

// found is what a check met: the legs on which dm-integrity refused a block, and how many reads
// each one failed.
type found struct {
	fails map[string]int
	met   []string
	deaf  bool
}

// CheckArray reads every block of a mirrored array on each of its disks, and keeps when it
// did, or that it was cut. It waits for what the array is doing.
func (host *Host) CheckArray(ctx context.Context, layout *Layout, array string) error {
	set := layout.mirrored(array)
	if set == nil {
		return refuse(noMirror, array)
	}
	machine, folder := look(host.Files, host.Namer), path.Join(arrays, array, "md")
	before, checkErr := map[string]tally(nil), machine.rested(ctx, folder)
	if checkErr == nil {
		before, checkErr = host.tallies(ctx, machine, set)
	}
	var failed map[string]int
	var deaf error
	if checkErr == nil {
		failed, deaf, checkErr = host.listened(ctx, machine, set, folder)
	}
	after, countErr := before, error(nil)
	if before != nil {
		after, countErr = host.tallies(context.WithoutCancel(ctx), machine, set)
	}
	met := grown(before, after)
	differ := machine.count(machine.value(folder, "mismatch_cnt"))
	if cutErr := cmp.Or(checkErr, countErr, machine.failure); cutErr != nil {
		return host.cut(context.WithoutCancel(ctx), machine, set.Check, cutErr,
			found{met: met, fails: failed, deaf: deaf != nil})
	}
	if deaf != nil {
		failed = sum(failed, machine.result(set.Check).Fails)
	}
	done := result{
		Full:       host.Now().UTC(),
		Cut:        time.Time{},
		Met:        met,
		Fails:      failed,
		Mismatches: differ,
		Lost:       false,
		Deaf:       deaf != nil,
		Keys:       0,
	}
	if keepErr := host.keep(ctx, set.Check, &done); keepErr != nil {
		return keepErr
	}

	return host.forgive(ctx, folder, before, after)
}

// EndCheck is the end of a check that was killed. It stops md, which would go on and mend what
// nobody hears, keeps what was heard, and has the kernel write no more. One that ended by itself
// did all of it.
func (host *Host) EndCheck(ctx context.Context, layout *Layout, array string) error {
	set := layout.mirrored(array)
	if set == nil {
		return refuse(noMirror, array)
	}
	machine, folder := look(host.Files, host.Namer), path.Join(arrays, array, "md")
	if !machine.exists(listens + array) {
		return nil
	}
	var stopErr error
	if machine.value(folder, syncAction) == checking {
		stopErr = host.order(ctx, folder, syncAction, idle)
	}
	failed, deaf := host.hears(ctx, machine, set, listens+array)

	return host.cut(ctx, machine, set.Check, errors.Join(errKilled, stopErr), found{
		fails: failed, met: nil, deaf: deaf != nil,
	})
}

// forgive takes from each leg the errors that it had before a full check, and leaves those since.
func (host *Host) forgive(
	ctx context.Context, folder string, before, after map[string]tally,
) error {
	for _, leg := range slices.Sorted(maps.Keys(before)) {
		had := before[leg]
		if had.errors == 0 {
			continue
		}
		left := strconv.Itoa(max(0, after[leg].errors-had.errors))
		if orderErr := host.order(ctx, folder, had.entry, left); orderErr != nil {
			return orderErr
		}
	}

	return nil
}

func (host *Host) order(ctx context.Context, folder, name, value string) error {
	_, orderErr := host.Run(ctx, value, tee, "/"+path.Join(folder, name))

	return orderErr
}

func (host *Host) scan(ctx context.Context, machine *server, folder string) error {
	for _, order := range [][2]string{
		{"sync_min", "0"}, {syncEnd, endless}, {syncAction, checking},
	} {
		if orderErr := host.order(ctx, folder, order[0], order[1]); orderErr != nil {
			return orderErr
		}
	}

	return machine.rested(ctx, folder)
}

func (host *Host) sweep(ctx context.Context, machine *server, folder string) error {
	scanErr := host.scan(ctx, machine, folder)
	if scanErr != nil && machine.value(folder, syncAction) == checking {
		stopErr := host.order(context.WithoutCancel(ctx), folder, syncAction, idle)

		return errors.Join(scanErr, stopErr)
	}
	if scanErr == nil && !machine.swept(folder) {
		return fmt.Errorf("%w: unless a person stopped it or a disk died, each copy has a bad "+
			"block in one stretch, which sudo journalctl --dmesg names: run sudo dd if=/dev/%s "+
			"of=/dev/null bs=1M iflag=direct, which writes them again, then check it again",
			errUnread, path.Base(path.Dir(folder)))
	}

	return scanErr
}

func (host *Host) tallies(
	ctx context.Context, machine *server, set *declared,
) (map[string]tally, error) {
	legs := make(map[string]tally)
	for _, held := range slices.Concat(set.Members, set.Spares) {
		if !machine.serves(set.Array, held.Name) {
			continue
		}
		said, askErr := host.Read(ctx, "", mapper, reports, held.Name)
		if askErr != nil {
			return nil, askErr
		}
		words := strings.Fields(said)
		if len(words) <= unmatched {
			return nil, fmt.Errorf("%w in %s", errUncounted, held.Name)
		}
		entry := path.Join(path.Base(machine.entry(set.Array, held.Name)), errorsFile)
		legs[held.on()] = tally{
			entry:     entry,
			errors:    machine.errors(set.Array, held),
			unmatched: machine.count(words[unmatched]),
		}
	}

	return legs, machine.failure
}

// sum adds to how often each leg failed what came before. A check that could not hear takes back no
// name.
func sum(failed, before map[string]int) map[string]int {
	if failed == nil {
		failed = make(map[string]int)
	}
	for leg, times := range before {
		failed[leg] += times
	}

	return failed
}

// grown gives the legs of which dm-integrity refused more blocks since.
func grown(before, after map[string]tally) []string {
	var met []string
	for _, leg := range slices.Sorted(maps.Keys(before)) {
		if after[leg].unmatched > before[leg].unmatched {
			met = append(met, leg)
		}
	}

	return met
}

func (layout *Layout) mirrored(array string) *declared {
	for name := range layout.Sets {
		if set := layout.Sets[name]; set.Array == array && set.Check.Unit != "" {
			return &set
		}
	}

	return nil
}

func (machine *server) rested(ctx context.Context, folder string) error {
	for {
		switch machine.value(folder, syncAction) {
		case idle:
			return nil
		case "":
			return cmp.Or(machine.failure, errAsleep)
		}
		if waitErr := wait(ctx); waitErr != nil {
			return waitErr
		}
	}
}

func (machine *server) swept(folder string) bool {
	return machine.value(folder, syncEnd) == "max" &&
		machine.value(folder, "last_sync_action") == checking &&
		machine.value(folder, degraded) == "0" && machine.value(folder, raidDisks) != "1"
}
