// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package notice holds what the folder has to say to its owner: one line for
// each thing that waits for them. A look writes them all again.
package notice

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/place"
)

// Kinds of notice.
const (
	// Aside says that the folder is on another branch of Git, or on none.
	Aside Kind = "aside"
	// Broken says that a machine does not evaluate with the change.
	Broken Kind = "broken"
	// Gone says that a machine, a person or a device is no longer there.
	Gone Kind = "gone"
	// Refused says that the folder holds what no history may hold.
	Refused Kind = "refused"
	// Waits says that a change waits until this machine keeps it.
	Waits Kind = "waits"
)

const readable = 0o644

// Kind says what a notice is about.
type Kind string

// Notice is one thing that waits for the owner.
type Notice struct {
	// Kind says what it is about.
	Kind Kind `json:"kind"`
	// Text is the line that they read: what is so, and what to type.
	Text string `json:"text"`
	// Files are the ones it is about, by their place in the folder.
	Files []string `json:"files"`
}

// Read is what the last look had to say.
func Read(file string) ([]Notice, error) {
	content, err := os.ReadFile(file) //nolint:gosec // The file is of this program.
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("what the folder has to say: %w", err)
	}

	var notices []Notice
	if err = json.Unmarshal(content, &notices); err != nil {
		return nil, fmt.Errorf("%s does not read: %w", file, err)
	}

	return notices, nil
}

// Write keeps what this look has to say, in place of what the last one had.
func Write(file string, notices []Notice) error {
	content, err := json.MarshalIndent(notices, "", "  ")
	if err != nil {
		return fmt.Errorf("what the folder has to say: %w", err)
	}

	return place.Write(file, append(content, '\n'), readable) //nolint:wrapcheck // It names the file.
}
