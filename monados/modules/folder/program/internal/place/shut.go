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

// Shut are the devices that get nothing here, by their name.
type Shut map[string]*Out

// Out is a device that another one put out, before this machine can take it out of its folder.
type Out struct {
	// By is each one that says so, with the change that says it, and the one here that it was read
	// over: while both stand, so does what they say.
	By map[string]string `json:"by"`
	// Key is its own: who has another one under the same name is another device.
	Key string `json:"key"`
	// Anew says that the other gave its name another key.
	Anew bool `json:"anew"`
}

// Shuts reads them. What does not read stops who asks: it would pass for nobody. So does one with
// no key, as it was written before.
func Shuts(state string) (Shut, error) {
	shuts := make(Shut)
	content, err := os.ReadFile(filepath.Join(state, shutOut))
	if errors.Is(err, fs.ErrNotExist) {
		return shuts, nil
	}
	if err == nil {
		err = json.Unmarshal(content, &shuts)
	}
	if err == nil && (shuts == nil || slices.ContainsFunc(slices.Collect(maps.Values(shuts)),
		func(out *Out) bool { return out == nil || out.Key == "" })) {
		err = fs.ErrInvalid
	}
	if err != nil {
		return nil, fmt.Errorf(unknown, err)
	}

	return shuts, nil
}

// Has says whether a device is one of them, by its name and its key.
func (shuts Shut) Has(name, key string) bool {
	out := shuts[name]

	return out != nil && out.Key == key
}

// Keep writes them, or nothing when there is none.
func (shuts Shut) Keep(state string) error {
	file := filepath.Join(state, shutOut)
	if len(shuts) == 0 {
		err := os.Remove(file)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf(unknown, err)
		}

		return nil
	}
	content, err := json.Marshal(shuts)
	if err == nil {
		err = Write(file, content, ours)
	}
	if err != nil {
		return fmt.Errorf(unknown, err)
	}

	return nil
}
