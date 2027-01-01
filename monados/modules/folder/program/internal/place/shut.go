// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:gosec,maintidx // As in place.go.
package place

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
)

const (
	shutOut = "shut.json"
	unknown = "who was put out elsewhere: %w"
)

// Shut is who gets nothing here, by the words of other devices that wait.
type Shut struct {
	// Heard is, of each device whose word waits, the change that says it, and the one here that it
	// was read over: while both stand, so does what it says.
	Heard map[string]string `json:"heard"`
	// Outs are the devices that get nothing, by their name.
	Outs map[string]*Out `json:"outs"`
}

// Out is a device that another one put out, before this machine can take it out of its folder.
type Out struct {
	// Key is its own: who has another one under the same name is another device.
	Key string `json:"key"`
	// By is each one that says so.
	By []string `json:"by"`
	// Anew says that the other gave its name another key.
	Anew bool `json:"anew"`
}

// NewShut is nobody.
func NewShut() *Shut { return &Shut{Heard: make(map[string]string), Outs: make(map[string]*Out)} }

// Shuts reads them. What does not read stops who asks: it would pass for nobody. So does what was
// written otherwise before.
func Shuts(state string) (*Shut, error) {
	shut := &Shut{}
	content, err := os.ReadFile(filepath.Join(state, shutOut))
	if errors.Is(err, fs.ErrNotExist) {
		return NewShut(), nil
	}
	if err == nil {
		err = json.Unmarshal(content, shut)
	}
	if err == nil && !shut.isWhole() {
		err = fs.ErrInvalid
	}
	if err != nil {
		return nil, fmt.Errorf(unknown, err)
	}

	return shut, nil
}

// Forgets drops what some said.
func (shut *Shut) Forgets(whose func(by string) bool) {
	maps.DeleteFunc(shut.Heard, func(by, _ string) bool { return whose(by) })
	maps.DeleteFunc(shut.Outs, func(_ string, out *Out) bool {
		out.By = slices.DeleteFunc(out.By, whose)

		return len(out.By) == 0
	})
}

// Has says whether a device is one of them, by its name and its key.
func (shut *Shut) Has(name, key string) bool {
	if shut == nil {
		return false
	}
	out := shut.Outs[name]

	return out != nil && out.Key == key
}

// Keep writes them, or nothing when no word waits.
func (shut *Shut) Keep(state string) error {
	file := filepath.Join(state, shutOut)
	if len(shut.Heard) == 0 && len(shut.Outs) == 0 {
		err := os.Remove(file)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf(unknown, err)
		}

		return nil
	}
	content, err := json.Marshal(shut)
	if err == nil {
		err = Write(file, content, ours)
	}
	if err != nil {
		return fmt.Errorf(unknown, err)
	}

	return nil
}

// isWhole says whether a list has all its parts.
func (shut *Shut) isWhole() bool {
	return shut.Heard != nil && shut.Outs != nil &&
		!slices.ContainsFunc(slices.Collect(maps.Values(shut.Outs)), func(out *Out) bool {
			return out == nil || out.Key == ""
		})
}
