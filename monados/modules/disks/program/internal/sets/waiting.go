// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Each fact has one function, and each error names what it read.
package sets

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"time"
)

const (
	held   = ": it comes back once look --write has its answer, as fast says"
	waited = "%w that look --write made on %s wait for an answer, and %s: run sudo monad-disks " +
		"look --write %s, and at its end write keep or drop. Until then no disk comes back, and " +
		"only a keep changes the data"
)

var errWaits = errors.New("the changes")

// draft is the record of a copy of the fast data that its owner changes: it stays until an answer
// makes the copy the data, or removes it.
type draft struct {
	Began  time.Time `json:"began"`
	Device string    `json:"device"`
	Used   int       `json:"used"`
	Takes  int       `json:"takes"`
}

// waits says that a copy waits for an answer, which each old disk waits for too.
func (host *Host) waits(layout *Layout) error {
	machine := look(host.Files, host.Namer)
	if kept := machine.waiting(layout); kept != nil {
		return kept.says()
	}

	return machine.failure
}

func (kept *draft) says() error {
	takes := "take a room that was not measured"
	if kept.Takes > 0 {
		takes = fmt.Sprintf("take %d MiB", kept.Takes)
	}

	return fmt.Errorf(waited, errWaits, kept.Began.Format(time.DateOnly), takes, kept.Device)
}

// unanswered says under the data of a copy that it waits, first, as it holds back every other step.
func (machine *server) unanswered(set *declared) []string {
	if machine.asked == nil || set.Read.Key == "" {
		return nil
	}

	return []string{machine.asked.says().Error()}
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
	kept := &draft{Began: time.Time{}, Device: "", Used: 0, Takes: 0}
	if json.Unmarshal(said, kept) != nil {
		kept.Began, kept.Device = time.Time{}, "<disk>"
	}

	return kept
}
