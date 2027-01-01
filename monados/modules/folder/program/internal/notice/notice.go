// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package notice holds what the folder has to say to its owner: one line for
// each thing that waits for them. A look writes them all again.
//
//nolint:gosec,maintidx // The names are of this program, and each error says them.
package notice

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"
	"unicode"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/place"
)

// Kinds of notice.
const (
	// Aside says that the folder is on another branch of Git, or on none.
	Aside Kind = "aside"
	// Behind says that the folder makes more of this machine than it keeps.
	Behind Kind = "behind"
	// Broken says that a machine does not evaluate with the change.
	Broken Kind = "broken"
	// Failed says that the look itself failed.
	Failed Kind = "failed"
	// Gone says that a machine, a person or a device is no longer there.
	Gone Kind = "gone"
	// Refused says that the folder holds what no history may hold.
	Refused Kind = "refused"
	// Unjudged says that a change needs what only the network has.
	Unjudged Kind = "unjudged"
	// Waits says that a change waits until this machine keeps it.
	Waits Kind = "waits"
)

const (
	readable = 0o644
	what     = "what the folder has to say: %w"
)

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
	content, err := os.ReadFile(file)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf(what, err)
	}

	var notices []Notice
	if err = json.Unmarshal(content, &notices); err != nil {
		return nil, fmt.Errorf("%s does not read: %w", file, err)
	}

	return notices, nil
}

// Lines is where the notices of a file are as a terminal prints them.
func Lines(file string) string {
	return strings.TrimSuffix(file, ".json") + ".txt"
}

// Write keeps what this look has to say, in place of what the last one had: once for
// the programs, once for each new terminal, which starts none to read it.
func Write(file string, notices []Notice) error {
	content, err := json.MarshalIndent(notices, "", "  ")
	if err != nil {
		return fmt.Errorf(what, err)
	}

	lines := make([]string, len(notices))
	for position, said := range notices {
		lines[position] = strings.Map(printed, said.Text) + "\n"
	}

	return errors.Join(
		place.Write(file, append(content, '\n'), readable),
		place.Write(Lines(file), []byte(strings.Join(lines, "")), readable),
	)
}

// printed takes away what a terminal would obey: a text names files, and holds what Nix
// said, that another device may have written.
func printed(letter rune) rune {
	switch {
	case unicode.IsPrint(letter):
		return letter
	case unicode.IsSpace(letter):
		return ' '
	default:
		return '?'
	}
}
