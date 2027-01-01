// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Each fact has one function, and each error names what it read.
package sets

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"strings"
	"time"
)

const (
	asksHow = "%w. When a dead disk keeps you from it, sudo monad-disks look --write %s says how " +
		"to go on, and what that loses. Until then no disk comes back"
	beside = "The changes stay in the data, as the subvolume look-fast: monad-disks --help says " +
		"how to reach it"
	elsewhere = "The disks left did not have the changes when look --write ended: unless one was " +
		"copied whole since, they are only on a disk that its array would not start from"
	byNewer  = "%w that look --write made wait for an answer: %w"
	held     = ": it comes back once look --write has its answer, as fast says"
	lastly   = "%s was last written %s"
	notKnown = "Whether the disks left have the changes is not known: %v"
	unable   = "%w that look --write made on %s wait for an answer, and %s, but none can be " +
		"given while %s does not run. Start it as monad-disks status says: nothing is lost"
	waited = "%w that look --write made on %s wait for an answer, and %s: run sudo monad-disks " +
		"look --write %s, and at its end write keep or drop. Until then no disk comes back, and " +
		"only a keep changes the data"
	without = "When a dead disk keeps you from it, a replace goes on without the answer, and " +
		"without a restart. %s. %s. Each old disk that comes back is written over. Then: sudo " +
		"rm %s, and run the replace"
)

var (
	errUnsaid = errors.New("the last look --write did not note which had them at its end")
	errUntold = errors.New("only the newer monadOS reads which had them")
	errWaits  = errors.New("the changes")
)

// draft is the record of a copy of the fast data that its owner changes: it stays until an answer
// makes the copy the data, or removes it. Its disks are the ones in use once the last look synced
// the copy, so each holds all of it; it names none while the copy may still change.
type draft struct {
	unread error
	Began  time.Time `json:"began"`
	Device string    `json:"device"`
	Disks  []string  `json:"disks"`
	Used   int       `json:"used"`
	Takes  int       `json:"takes"`
}

// waits says that a copy waits for an answer, which each old disk waits for too.
func (host *Host) waits(layout *Layout) error {
	machine := look(host.Files, host.Namer)
	if kept := machine.waiting(layout); kept != nil {
		return machine.says(layout, kept)
	}

	return machine.failure
}

// yields says that a copy waits. While its array is stopped nobody can answer, and a dead disk may
// keep it so for good: then it says how to give the answer up, after what that loses. It gives no
// such way when no disk left lets a replace go on.
func (host *Host) yields(ctx context.Context, layout *Layout) error {
	machine := look(host.Files, host.Namer)
	kept, set := machine.waiting(layout), machine.stopped(layout)
	if kept == nil || set == nil {
		return host.waits(layout)
	}
	placed, dates, failure := host.placed(ctx, machine, set.Array, set.Members)
	if len(placed) == 0 {
		return fmt.Errorf("%w. No replace goes on without it: %w", kept.says(set), failure)
	}
	back := fmt.Sprintf(goesBack, set.Array, strings.Join(dates, joint))

	return fmt.Errorf("%w. %w", kept.says(set),
		refuse(without, kept.loses(placed, failure), back, layout.Look))
}

// loses says whether a disk left holds the copy.
func (kept *draft) loses(left []string, failure error) string {
	switch {
	case errors.Is(kept.unread, errNewer):
		return fmt.Sprintf(notKnown, errUntold)
	case len(kept.Disks) == 0:
		return fmt.Sprintf(notKnown, errUnsaid)
	case slices.ContainsFunc(left, func(name string) bool {
		return slices.Contains(kept.Disks, name)
	}):
		return beside
	case failure != nil:
		return fmt.Sprintf(notKnown, failure)
	default:
		return elsewhere
	}
}

func (kept *draft) says(stopped *declared) error {
	if errors.Is(kept.unread, errNewer) {
		newer := fmt.Errorf(byNewer, errWaits, kept.unread)
		if stopped == nil {
			return fmt.Errorf("%w. Until then no disk comes back", newer)
		}

		return newer
	}
	made, takes := kept.Began.Format(time.DateOnly), "take a room that was not measured"
	if kept.Takes > 0 {
		takes = fmt.Sprintf("take %d MiB", kept.Takes)
	}
	if stopped != nil {
		return fmt.Errorf(unable, errWaits, made, takes, stopped.Array)
	}

	return fmt.Errorf(waited, errWaits, made, takes, kept.Device)
}

// holders gives the legs in use that hold all of an array: the only one, or else each that md could
// write whole.
func (machine *server) holders(array string) []string {
	if used := machine.inUse(array); len(used) == 1 {
		return used
	}

	return machine.unmarked(array)
}

func (machine *server) says(layout *Layout, kept *draft) error {
	set := machine.stopped(layout)
	if set == nil {
		return kept.says(nil)
	}

	return fmt.Errorf(asksHow, kept.says(set), kept.Device)
}

// stopped gives the data that a copy is made of, while their array does not run.
func (machine *server) stopped(layout *Layout) *declared {
	for name := range layout.Sets {
		if set := layout.Sets[name]; set.Read.Key != "" && !machine.runs(set.Array) {
			return &set
		}
	}

	return nil
}

// unanswered says under the data of a copy that it waits, first, as it holds back every other step.
func (machine *server) unanswered(set *declared) []string {
	if machine.asked == nil || set.Read.Key == "" {
		return nil
	}

	return []string{machine.says(machine.layout, machine.asked).Error()}
}

// waiting gives the record of a copy that waits for an answer. One that does not decode counts too,
// as an empty one that a power cut left.
func (machine *server) waiting(layout *Layout) *draft {
	if layout.Look == "" {
		return nil
	}
	said, readErr := fs.ReadFile(machine.files, layout.Look[1:])
	if !machine.found(readErr) {
		return nil
	}
	kept := &draft{Began: time.Time{}, Device: "", Disks: nil, Used: 0, Takes: 0, unread: nil}
	if kept.unread = decode(said, kept); errors.Is(kept.unread, errGarbled) {
		kept.Began, kept.Device, kept.Disks = time.Time{}, "", nil
	}
	kept.Device = cmp.Or(kept.Device, "<disk>")

	return kept
}
