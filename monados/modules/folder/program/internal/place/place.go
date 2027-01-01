// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package place puts a file in place whole: whoever reads it, after a power cut
// too, finds the one of before or the new one, never a half.
//
//nolint:gosec,maintidx // Each step that can fail is one line.
package place

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const unwritten = "%s cannot be written: %w"

// Draft is how the name of a file that is not whole yet begins.
const Draft = ".monad-folder-"

// Longest is how many bytes a disk takes in one name.
const Longest = 255

// Beside is where the new content of a file waits for its place: a name of its own, that every disk
// which takes the one of the file takes too.
func Beside(file string) string {
	name := Draft + filepath.Base(file)
	if len(name) > Longest {
		name = Draft + fmt.Sprintf("%x", sha256.Sum256([]byte(name)))
	}

	return filepath.Join(filepath.Dir(file), name)
}

// Fits says whether a disk takes a file of that name, and what waits beside it on its way.
func Fits(file string) bool {
	const path, number = 4095, "4294967295"

	draft := filepath.Join(filepath.Dir(file), Draft+number)

	return max(len(file), len(Beside(file)), len(draft)) <= path &&
		!slices.ContainsFunc(strings.Split(file, "/"), func(part string) bool {
			return len(part) > Longest
		})
}

// Append adds some text to the end of a file, and waits until the disk has it.
func Append(file, text string) error {
	opened, err := os.OpenFile(file, os.O_APPEND|os.O_CREATE|os.O_WRONLY, ours)
	if err != nil {
		return fmt.Errorf(unwritten, file, err)
	}
	_, err = opened.WriteString(text)
	if err == nil {
		err = opened.Sync()
	}
	if err = errors.Join(err, opened.Close()); err != nil {
		return fmt.Errorf(unwritten, file, err)
	}

	return nil
}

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
		return fmt.Errorf(unwritten, file, err)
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
