// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // As in restore.go.
package restore

import (
	"bytes"
	"context"
	"maps"
	"slices"
	"strings"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/device"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/meet"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/notice"
)

// carried is what the servers gave until now.
type carried struct {
	// Ones are the changes, by the device that left each.
	ones map[string]*copied
	// Lines are what the owner has to know, by the server or the device.
	lines map[string]string
	// Asked is each change by whose devices the servers were asked.
	asked []string
}

// servers asks the servers that a copy names for what its devices left there, sealed for the
// stick too: the PC that restores knows no other way to them. Each one counts by the same
// rule as a copy of the stick. A server that gives nothing only adds a line.
func (taking *taking) servers(ctx context.Context, from *copied, found *carried) error {
	carrier := meet.NewCarrier(&meet.Meet{
		Agent: taking.Agent, History: taking.kept, State: taking.drafts,
	}, taking.Door)
	carrier.Opens = bytes.NewReader(taking.identity)
	gave, missed, err := carrier.Gather(ctx, from.change)
	if err != nil {
		return err
	}
	for server, why := range missed {
		found.lines[server] = "The server " + notice.Shown(server) +
			" may have a newer one, which it did not give: " + notice.Shown(why) + "."
	}
	for name, change := range gave {
		one := &copied{
			change: change, left: true, name: "what " + notice.Shown(name) + " left on a server",
		}
		if failed := taking.counts(ctx, one); failed != nil {
			found.lines[name] = "Not taken: " + one.name + ": " +
				notice.Shown(failed.Error()) + "."

			continue
		}
		delete(found.lines, name)
		found.ones[name] = one
	}
	found.asked = append(found.asked, from.change)

	return nil
}

// newer is a copy that no other one holds, whose devices no server was asked for yet: one that
// a server gave may name a device, or a server, that the stick never knew.
func (taking *taking) newer(ctx context.Context, ones []*copied, asked []string) (*copied, error) {
	for _, one := range ones {
		held, err := taking.held(ctx, one, ones)
		if err == nil && !held {
			held, err = taking.told(ctx, one, asked)
		}
		if err != nil || !held {
			return one, err
		}
	}

	return nil, nil //nolint:nilnil // None is left to ask by.
}

// held says whether the history of another copy goes on from this one.
func (taking *taking) held(ctx context.Context, one *copied, ones []*copied) (bool, error) {
	for _, other := range ones {
		if other.change == one.change {
			continue
		}
		if held, err := taking.kept.Follows(ctx, other.change, one.change); err != nil || held {
			return held, err
		}
	}

	return false, nil
}

// told says whether the servers were asked by the same devices.
func (taking *taking) told(ctx context.Context, one *copied, asked []string) (bool, error) {
	for _, before := range asked {
		files, err := taking.kept.Changed(ctx, before, one.change)
		if err != nil {
			return false, err
		}
		if !slices.ContainsFunc(files, func(file string) bool {
			return strings.HasPrefix(file, device.Folder)
		}) {
			return true, nil
		}
	}

	return false, nil
}

// latest is the copy whose history holds the ones of all the others, and whether there is one.
func (taking *taking) latest(ctx context.Context, ones []*copied) (*copied, bool, error) {
	for _, one := range ones {
		last, err := taking.last(ctx, one, ones)
		if err != nil || last {
			return one, last, err
		}
	}

	return ones[len(ones)-1], false, nil
}

// more is the copies with those of the servers.
func (taking *taking) more(ctx context.Context, ones []*copied) ([]*copied, error) {
	found := &carried{lines: make(map[string]string), ones: make(map[string]*copied)}
	if err := taking.asks(ctx, ones, found); err != nil {
		return nil, err
	}
	for _, about := range slices.Sorted(maps.Keys(found.lines)) {
		taking.said = append(taking.said, found.lines[about])
	}

	return found.beside(ones), nil
}

// changedBy is only those that a device changed last, when the owner names one.
func (taking *taking) changedBy(ones []*copied) []*copied {
	return slices.DeleteFunc(ones, func(one *copied) bool {
		return taking.Of != "" && one.by != taking.Of
	})
}

// asks goes on while a newer copy names what no server was asked for.
func (taking *taking) asks(ctx context.Context, stick []*copied, found *carried) error {
	for {
		from, err := taking.newer(ctx, found.beside(stick), found.asked)
		if err != nil || from == nil {
			return err
		}
		if failed := taking.servers(ctx, from, found); failed != nil {
			return failed
		}
	}
}

// beside is the copies of the stick with those of the servers.
func (carried *carried) beside(stick []*copied) []*copied {
	ones := slices.Clone(stick)
	for _, name := range slices.Sorted(maps.Keys(carried.ones)) {
		ones = append(ones, carried.ones[name])
	}

	return ones
}
