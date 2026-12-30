// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package mirror reads what mdadm says of a copy of a mirror. Which copies may be opened together
// it never says: mdadm does not tell a copy that went on beside a spare from one merely left
// behind.
//
//nolint:maintidx // Each reading stays beside the rule that uses it.
package mirror

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

const (
	active  = "Active device "
	missing = "."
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
}

// Read decodes what mdadm --examine prints of a copy. With ErrNotWhole it still gives the mirror
// that the copy is of: what it knew of the others may tell which of them went on.
func Read(printed string) (*Copy, error) {
	told := make(map[string]string)
	for line := range strings.Lines(printed) {
		name, value, _ := strings.Cut(line, " : ")
		told[strings.TrimSpace(name)] = strings.TrimSpace(value)
	}
	if told["Device Role"] == spare {
		return &Copy{Mirror: told["Array UUID"]}, ErrSpare
	}
	state, _, isTold := strings.Cut(told["Array State"], " ")
	if _, isCut := told["Recovery Offset"]; !strings.HasPrefix(told["Device Role"], active) ||
		!isTold ||
		isCut {
		return &Copy{Mirror: told["Array UUID"]}, ErrNotWhole
	}

	written, writtenErr := time.Parse(time.ANSIC, told["Update Time"])
	if writtenErr != nil {
		return nil, fmt.Errorf("read what mdadm says: %w", writtenErr)
	}

	return &Copy{Written: written, Mirror: told["Array UUID"], State: state}, nil
}

// IsAlone says that the copy was last written with no other disk.
func (held *Copy) IsAlone() bool {
	return held.disks() == 1
}

// Lacks says that the copy worked to its end with more disks than the found ones: another may have
// gone on without it.
func (held *Copy) Lacks(found int) bool {
	return held.disks() > found
}

func (held *Copy) disks() int {
	return len(held.State) - strings.Count(held.State, missing)
}
