// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package place puts a file in place whole: whoever reads it, after a power cut
// too, finds the one of before or the new one, never a half.
package place

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// Write puts the content in the file.
func Write(file string, content []byte, mode fs.FileMode) error {
	draft, err := os.CreateTemp(filepath.Dir(file), ".monad-folder-*")
	if err != nil {
		return fmt.Errorf("%s cannot be written: %w", file, err)
	}
	defer os.Remove(draft.Name()) //nolint:errcheck // Once in place, there is none.

	_, err = draft.Write(content)
	if err == nil {
		err = draft.Chmod(mode)
	}
	if err == nil {
		err = draft.Sync()
	}
	if closeErr := draft.Close(); err == nil {
		err = closeErr
	}
	if err == nil {
		err = os.Rename(draft.Name(), file)
	}
	if err != nil {
		return fmt.Errorf("%s cannot be written: %w", file, err)
	}

	return nil
}
