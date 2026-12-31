// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package place puts a file in place whole: whoever reads it, after a power cut
// too, finds the one of before or the new one, never a half.
//
//nolint:maintidx // Each step that can fail is one line.
package place

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// Draft is how the name of a file that is not whole yet begins.
const Draft = ".monad-folder-"

// Write puts the content in the file.
func Write(file string, content []byte, mode fs.FileMode) error {
	draft, err := os.CreateTemp(filepath.Dir(file), Draft+"*")
	if err == nil {
		err = fill(draft, content, mode)
		if err == nil {
			err = os.Rename(draft.Name(), file)
		}
		if err != nil {
			err = errors.Join(err, os.Remove(draft.Name()))
		}
	}
	if err != nil {
		return fmt.Errorf("%s cannot be written: %w", file, err)
	}

	return nil
}

func fill(draft *os.File, content []byte, mode fs.FileMode) error {
	_, err := draft.Write(content)
	if err == nil {
		err = draft.Chmod(mode)
	}
	if err == nil {
		err = draft.Sync()
	}

	return errors.Join(err, draft.Close())
}
