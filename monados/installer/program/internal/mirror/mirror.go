// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package mirror tells, by what mdadm says of each copy of a mirror, which copies may be
// opened together. It writes nothing, and never says that a copy may be written over.
//
//nolint:maintidx // Each reading stays beside the rule that uses it.
package mirror

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	active  = "Active device "
	missing = "."
	near    = 1
	spare   = "spare"
)

// ErrNotWhole says that a part of a disk holds no whole copy of a mirror.
var ErrNotWhole = errors.New("it holds no whole copy")

// ErrSpare says that a part of a disk waits to take the place of one that dies.
var ErrSpare = fmt.Errorf("it is a spare: %w", ErrNotWhole)

// Copy is a whole copy of a mirror: what it knew of the others when it was last written.
type Copy struct {
	Written time.Time
	Mirror  string
	State   string
	Events  uint64
	Place   int
}

// Read decodes what mdadm --examine prints of a copy.
func Read(printed string) (*Copy, error) {
	told := make(map[string]string)
	for line := range strings.Lines(printed) {
		name, value, _ := strings.Cut(line, " : ")
		told[strings.TrimSpace(name)] = strings.TrimSpace(value)
	}
	if told["Device Role"] == spare {
		return nil, ErrSpare
	}
	place, isActive := strings.CutPrefix(told["Device Role"], active)
	state, _, isTold := strings.Cut(told["Array State"], " ")
	if _, isCut := told["Recovery Offset"]; !isActive || !isTold || isCut {
		return nil, ErrNotWhole
	}

	read := &Copy{Mirror: told["Array UUID"], State: state}
	var placeErr, eventsErr, writtenErr error
	read.Place, placeErr = strconv.Atoi(place)
	read.Events, eventsErr = strconv.ParseUint(told["Events"], 10, 64)
	read.Written, writtenErr = time.Parse(time.ANSIC, told["Update Time"])
	if readErr := errors.Join(placeErr, eventsErr, writtenErr); readErr != nil {
		return nil, fmt.Errorf("read what mdadm says: %w", readErr)
	}

	return read, nil
}

// Newest gives the copy that was written last, by the counter of md and never by the clock. It
// is sure of the found ones only, and only when each other worked with it to the end, or stopped
// before it and never worked alone: one that did may hold what this one lacks.
func Newest(found []*Copy) (newest *Copy, isSure bool) {
	newest = slices.MaxFunc(found, func(one, other *Copy) int {
		return cmp.Compare(one.Events, other.Events)
	})

	return newest, !slices.ContainsFunc(found, func(held *Copy) bool {
		return held != newest && !newest.With(held) &&
			(held.Events == newest.Events || strings.Contains(held.State, missing))
	})
}

// Lacks says that the copy worked to its end with more disks than the found ones: another may have
// gone on without it.
func (held *Copy) Lacks(found int) bool {
	return len(held.State)-strings.Count(held.State, missing) > found
}

// With says that the two copies worked together until they were last written.
func (held *Copy) With(other *Copy) bool {
	return held.counts(other) && other.counts(held) &&
		max(held.Events, other.Events)-min(held.Events, other.Events) <= near
}

func (held *Copy) counts(other *Copy) bool {
	return held.Mirror == other.Mirror && held.Place != other.Place &&
		other.Place < len(held.State) && held.State[other.Place:other.Place+1] != missing
}
