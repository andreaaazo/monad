// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Each step that can fail is one line; save and replace name the file.
package installation

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

const (
	draftName = ".monad-folder-"
	unwritten = "%s was not written, and what was there stays: %w"
)

type draft struct {
	folder *os.Root
	like   any
	name   string
	beside string
	mode   fs.FileMode
}

func (half *draft) dress(written *os.File) error {
	before, isThere := half.like.(*syscall.Stat_t)
	if !isThere {
		return nil
	}

	return errors.Join(
		written.Chown(int(before.Uid), int(before.Gid)), written.Chmod(half.mode),
	)
}

func (half *draft) write(content []byte) error {
	if removeErr := half.folder.RemoveAll(half.beside); removeErr != nil {
		return removeErr
	}
	written, createErr := half.folder.OpenFile(
		half.beside, os.O_CREATE|os.O_EXCL|os.O_WRONLY, half.mode,
	)
	if createErr != nil {
		return createErr
	}
	_, writeErr := written.Write(content)
	keepErr := errors.Join(writeErr, half.dress(written), written.Sync(), written.Close())
	if keepErr == nil {
		keepErr = half.folder.Rename(half.beside, half.name)
	}
	if keepErr != nil {
		return errors.Join(keepErr, half.folder.Remove(half.beside))
	}

	return nil
}

func (todo *job) save(name string, content []byte) error {
	half := &draft{
		folder: todo.repository, name: name, mode: publicFile,
		beside: draftName + strings.ReplaceAll(name, "/", "-"),
	}
	before, saveErr := todo.repository.Stat(name)
	if saveErr == nil {
		half.like, half.mode = before.Sys(), before.Mode().Perm()
	}
	if saveErr == nil || errors.Is(saveErr, fs.ErrNotExist) {
		saveErr = half.write(content)
	}
	if saveErr != nil {
		return fmt.Errorf(unwritten, name, saveErr)
	}

	return nil
}

func replace(file string, content []byte, mode fs.FileMode) (err error) {
	folder, openErr := os.OpenRoot(filepath.Dir(file))
	if openErr != nil {
		return openErr
	}
	defer func() { err = errors.Join(err, folder.Close()) }()

	name := filepath.Base(file)
	half := &draft{folder: folder, name: name, beside: name + ".new", mode: mode}
	if writeErr := half.write(content); writeErr != nil {
		return fmt.Errorf(unwritten, file, writeErr)
	}

	return nil
}
