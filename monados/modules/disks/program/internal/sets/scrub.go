// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Each fact has one function, and each error names its command.
package sets

import (
	"context"
	"encoding/json"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"slices"
	"time"
)

const (
	day       = 24 * time.Hour
	flush     = "sync"
	freshness = 35
	onVolume  = "--file-system"
	repaired  = "0"
	tooOld    = ", not in the last %d days"
	unhealed  = "3"
)

// version is the one of what the program writes down, a whole number for ever. A reader of an older
// version refuses a higher one, so it goes up when a field means something else, or when what an
// older one would do with the record does harm. The new disk of a takeover keeps its name and its
// meaning for ever too: by it an older program knows which disk to leave out.
const version = 1

var (
	errCut     = errors.New("the scrub was cut before it read every block")
	errGarbled = errors.New("what was written down of it does not read")
	errNewer   = errors.New(
		"a newer monadOS wrote this down: update this server to that one again, " +
			"which knows how to go on",
	)
)

type job struct {
	Key    string `json:"key"`
	Result string `json:"result"`
	Unit   string `json:"unit"`
}

type result struct {
	Full time.Time `json:"full,omitzero"`
	Cut  time.Time `json:"cut,omitzero"`
	// Fails is how many reads each leg failed, and Deaf says that the kernel did not say them.
	Fails      map[string]int `json:"fails,omitempty"`
	Met        []string       `json:"met,omitempty"`
	Keys       int            `json:"keys,omitzero"`
	Mismatches int            `json:"mismatches,omitzero"`
	Lost       bool           `json:"lost,omitzero"`
	Deaf       bool           `json:"deaf,omitzero"`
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
		return host.cut(ctx, machine, set.Scrub, errors.Join(errCut, machine.failure))
	}

	return host.keep(ctx, set.Scrub, &result{
		Full: host.Now().UTC(), Cut: time.Time{}, Mismatches: 0, Lost: ended == unhealed, Keys: 0,
		Met: nil,
	})
}

func (host *Host) cut(
	ctx context.Context, machine *server, held job, reason error, before ...found,
) error {
	kept := machine.result(held)
	kept.Cut = host.Now().UTC()
	for _, each := range before {
		kept.add(each)
	}

	return errors.Join(reason, host.keep(ctx, held, kept))
}

func (host *Host) forget(ctx context.Context, machine *server, held job) error {
	if _, stopErr := host.Run(ctx, "", systemctl, stop, held.Unit); stopErr != nil {
		return stopErr
	}
	kept := machine.result(held)
	kept.Full, kept.Cut = time.Time{}, time.Time{}

	return errors.Join(machine.failure, host.keep(ctx, held, kept))
}

func (host *Host) keep(ctx context.Context, held job, kept any) error {
	content, encodeErr := json.Marshal(kept)
	if encodeErr != nil {
		return fmt.Errorf("encode the result: %w", encodeErr)
	}

	//nolint:govet,revive // The version comes first, and Go 1.27 embeds the fields of the record.
	content, encodeErr = json.Marshal(&struct {
		Version int            `json:"version"`
		Fields  jsontext.Value `json:",embed"`
	}{Version: version, Fields: content})
	if encodeErr != nil {
		return fmt.Errorf("encode the version: %w", encodeErr)
	}

	return host.save(ctx, held.Result, string(content))
}

// decode reads what keep wrote. One with no version is from before they had one, and means what the
// first does. One of a newer version gives the fields that are still there, for words alone, and
// errNewer: nothing goes on from it.
func decode(said []byte, kept any) error {
	head := &struct {
		Version int `json:"version"`
	}{Version: 0}
	headErr, keptErr := json.Unmarshal(said, head), json.Unmarshal(said, kept)
	switch {
	case head.Version > version:
		return errNewer
	case headErr != nil || keptErr != nil:
		return errGarbled
	default:
		return nil
	}
}

func (host *Host) save(ctx context.Context, name, content string) error {
	draft := name + ".new"
	if _, writeErr := host.Run(ctx, content, tee, draft); writeErr != nil {
		return writeErr
	}

	return host.each(ctx, [][]string{{"mv", draft, name}, {flush, onVolume, name}})
}

// add is what a check that was cut found: md wrote it again already, so the next one finds none.
func (kept *result) add(cut found) {
	kept.Met = slices.Compact(slices.Sorted(slices.Values(slices.Concat(kept.Met, cut.met))))
	kept.Fails, kept.Deaf = sum(kept.Fails, cut.fails), kept.Deaf || cut.deaf
}

func (kept *result) says(kind, unit string, now time.Time) (line, step string) {
	line = "no full " + kind + " of its disks yet"
	if !kept.Full.IsZero() {
		line = "last full " + kind + " " + kept.Full.Format(time.DateOnly)
	}
	step = ": run sudo systemctl start --no-block " + unit
	age := now.Sub(kept.Full)
	switch {
	case !kept.Cut.IsZero():
		line += ", and the one of " + kept.Cut.Format(time.DateOnly) + " was cut"
		step += ", and when it is cut again read why with sudo journalctl --unit " + unit
	case kept.Full.IsZero():
	case age < 0 || age > freshness*day:
		line += fmt.Sprintf(tooOld, freshness)
	case kept.Mismatches > 0:
		return fmt.Sprintf(
			"%s by %s, which met %d sectors that differed", line, unit, kept.Mismatches,
		), ""
	default:
		return line + " by " + unit, ""
	}

	return line, step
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

func (machine *server) complete(set *declared) bool {
	if set.Array == "" {
		return machine.present(set.Members)
	}

	return !machine.lacks(set.Members)
}

func (machine *server) lacks(members []member) bool {
	return slices.ContainsFunc(
		members,
		func(held member) bool { return machine.carrier(held) != "" },
	)
}

func (machine *server) present(members []member) bool {
	folder := machine.mountedAs(members)

	return folder != "" && len(machine.within(folder, members)) == len(members) &&
		!machine.lacks(members)
}

func (machine *server) reads(set *declared, mount string, found *Set, now time.Time) {
	whole := len(found.Faults) == 0
	if machine.result(set.Scrub).Lost {
		lost := "a full scrub met blocks that no copy repairs: restore the files that sudo " +
			"journalctl --grep=BTRFS names"
		if machine.mends(set, mount, now) {
			lost += ", then, " + fmt.Sprintf(mending, set.Scrub.Unit, mount)
		}
		found.Faults = append(found.Faults, lost)
	}
	for place, held := range []job{set.Scrub, set.Check} {
		if held.Unit == "" {
			continue
		}
		kind := []string{"scrub", checking}[place]
		line, step := machine.result(held).says(kind, held.Unit, now)
		if step != "" {
			found.Fresh = false
		}
		if whole {
			line += step
		}
		found.Reads = append(found.Reads, line)
	}
}

// result gives what the last scrub, check or try met. One of a newer version counts for what it
// still says: a block that it lost is told.
func (machine *server) result(held job) *result {
	kept := &result{}
	if errors.Is(decode([]byte(machine.value("", held.Result[1:])), kept), errGarbled) {
		return &result{}
	}

	return kept
}
