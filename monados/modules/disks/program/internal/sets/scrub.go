// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Each fact has one function, and each error names its command.
package sets

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"
)

const (
	day       = 24 * time.Hour
	freshness = 35
	repaired  = "0"
	unhealed  = "3"
)

var errCut = errors.New("the scrub was cut before it read every block")

type scrub struct {
	Result string `json:"result"`
	Unit   string `json:"unit"`
}

type result struct {
	Full time.Time `json:"full,omitzero"`
	Cut  time.Time `json:"cut,omitzero"`
	Lost bool      `json:"lost,omitzero"`
}

// RecordScrub keeps when the scrub of the btrfs at mount read every block, or that it was
// cut, by the code that btrfs ended with. With a disk that went away it gives 0, or the
// code of blocks that no copy repairs while the other disk holds them all.
func (host *Host) RecordScrub(ctx context.Context, layout *Layout, mount, ended string) error {
	set := layout.mountedAt(mount)
	if set == nil {
		return refuse("%s holds no set of this server", mount)
	}
	machine := look(host.Files, host.Namer)
	read := ended == repaired || ended == unhealed
	if set.Array == "" {
		read = read && machine.present(set.Members)
	}
	if !read || machine.failure != nil {
		kept := machine.result(set.Scrub)
		kept.Cut = host.Now().UTC()

		return errors.Join(errCut, machine.failure, host.keep(ctx, set.Scrub, kept))
	}

	return host.keep(ctx, set.Scrub, &result{
		Full: host.Now().UTC(), Cut: time.Time{}, Lost: ended == unhealed,
	})
}

func (host *Host) forget(ctx context.Context, machine *server, job scrub) error {
	if _, stopErr := host.Run(ctx, "", systemctl, "stop", job.Unit); stopErr != nil {
		return stopErr
	}
	kept := machine.result(job)
	kept.Full, kept.Cut = time.Time{}, time.Time{}

	return errors.Join(machine.failure, host.keep(ctx, job, kept))
}

func (host *Host) keep(ctx context.Context, job scrub, kept *result) error {
	content, encodeErr := json.Marshal(kept)
	if encodeErr != nil {
		return fmt.Errorf("encode the result: %w", encodeErr)
	}
	draft := job.Result + ".new"
	if _, writeErr := host.Run(ctx, string(content), tee, draft); writeErr != nil {
		return writeErr
	}

	return host.each(ctx, [][]string{
		{"mv", draft, job.Result}, {"sync", "--file-system", job.Result},
	})
}

func (kept *result) says(unit string, now time.Time) (line string, fresh bool) {
	line = "no full scrub of its disks yet"
	if !kept.Full.IsZero() {
		line = "last full scrub " + kept.Full.Format(time.DateOnly)
	}
	age := now.Sub(kept.Full)
	switch {
	case !kept.Cut.IsZero():
		line += ", and the one of " + kept.Cut.Format(time.DateOnly) + " was cut"
	case kept.Full.IsZero():
	case age < 0 || age > freshness*day:
		line += fmt.Sprintf(", not in the last %d days", freshness)
	default:
		return line + " by " + unit, true
	}

	return line + ": run sudo systemctl start --no-block " + unit, false
}

func (layout *Layout) mountedAt(mount string) *declared {
	for name := range layout.Sets {
		if layout.mount(name) == mount {
			set := layout.Sets[name]

			return &set
		}
	}

	return nil
}

func (layout *Layout) mount(name string) string {
	if name == system {
		return "/"
	}

	return layout.Mounts[name]
}

func (machine *server) scrubbed(
	set *declared, now time.Time,
) (line string, lost []string, fresh bool) {
	kept, unit := machine.result(set.Scrub), set.Scrub.Unit
	if kept.Lost {
		lost = []string{"a full scrub met blocks that no copy repairs: restore the " +
			"files that sudo journalctl --grep=BTRFS names, then scrub it again with sudo " +
			"systemctl start --no-block " + unit}
	}
	line, fresh = kept.says(unit, now)

	return line, lost, fresh
}

func (machine *server) present(members []member) bool {
	folder := machine.mountedAs(members)

	return folder != "" && len(machine.within(folder, members)) == len(members) &&
		!slices.ContainsFunc(members, func(held member) bool { return machine.carrier(held) != "" })
}

func (machine *server) result(job scrub) *result {
	kept := &result{}
	if json.Unmarshal([]byte(machine.value("", job.Result[1:])), kept) != nil {
		return &result{}
	}

	return kept
}
