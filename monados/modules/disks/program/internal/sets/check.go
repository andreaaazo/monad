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
	"time"
)

const (
	endless = "4611686018427387904"
	syncEnd = "sync_max"
)

var (
	errAsleep = errors.New("the array does not run")
	errUnread = errors.New("the check was cut before it read every block")
)

// CheckArray reads every block of a mirrored array on each of its disks, and keeps when it
// did, or that it was cut. It waits for what the array is doing.
func (host *Host) CheckArray(ctx context.Context, layout *Layout, array string) error {
	set := layout.mirrored(array)
	if set == nil {
		return refuse("%s is not a mirrored array of this server", array)
	}
	machine, folder := look(host.Files, host.Namer), path.Join(arrays, array, "md")
	sweepErr := host.sweep(ctx, machine, folder)
	met := machine.count(machine.value(folder, "mismatch_cnt"))
	if cutErr := cmp.Or(sweepErr, machine.failure); cutErr != nil {
		return host.cut(context.WithoutCancel(ctx), machine, set.Check, cutErr)
	}

	return host.keep(ctx, set.Check, &result{
		Full: host.Now().UTC(), Cut: time.Time{}, Mismatches: met, Lost: false,
	})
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
	if restErr := machine.rested(ctx, folder); restErr != nil {
		return restErr
	}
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
