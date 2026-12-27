// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Each check of a start stays explicit, and names itself.
package installation

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/andreaaazo/monad/monados/installer/program/internal/machine"
)

const (
	grubInputs = "EFI/monados/inputs"
	signature  = ".sig"
)

var (
	errNotKept   = errors.New("the disk does not give back what was written on it")
	errOtherHash = errors.New("GRUB is not the one that was signed, in")
)

func (todo *job) readStarts(ctx context.Context) error {
	_, forgetErr := todo.programs.Read(ctx, "", "sysctl", "--write", "vm.drop_caches=3")
	if forgetErr != nil {
		return fmt.Errorf("forget what the memory holds of the disks: %w", forgetErr)
	}

	if startErr := todo.readEachStart(ctx); startErr != nil {
		return startErr
	}
	todo.state = stateError(
		fmt.Sprintf(wholeFormat, todo.host, todo.plan.Repository, revisionSetting),
	)
	if todo.plan.Server != nil {
		todo.isReadBack = true
		words := allStart
		if todo.isPartial {
			words = someStart
		}
		todo.state = stateError(
			fmt.Sprintf(wholeServerFormat, todo.host, words, todo.reach()),
		)
	}

	return nil
}

func (todo *job) writeLateStarts(ctx context.Context) error {
	if !todo.isPartial || errors.Is(ctx.Err(), context.Canceled) {
		return nil
	}
	writeErr := errors.Join(todo.installSystem(ctx), todo.keepLog(ctx))
	if writeErr != nil {
		return writeErr
	}
	todo.filled, todo.isPartial = nil, false
	if readErr := todo.readStarts(ctx); readErr != nil {
		return readErr
	}
	_, copyErr := todo.readCopies(ctx)

	return copyErr
}

func (todo *job) readEachStart(ctx context.Context) error {
	var left []error
	for position, start := range todo.plan.Starts {
		folder := filepath.Join(todo.paths.Target, start)
		startErr := checkLoaders(os.DirFS(folder))
		if startErr == nil {
			startErr = todo.checkSigned(ctx, folder)
		}
		if startErr == nil {
			todo.starting = append(todo.starting, position)

			continue
		}

		startErr = fmt.Errorf("%w, in %s: %w", errNotKept, start, startErr)
		left = append(left, startErr)
		isLeftOut := todo.isLate(position, folder) || todo.isStopped(ctx, position)
		if !isLeftOut || len(left) == len(todo.plan.Starts) {
			return startErr
		}
		todo.isPartial = true
	}

	return nil
}

func (todo *job) isLate(position int, folder string) bool {
	_, statErr := os.Stat(filepath.Join(folder, grubInputs))

	return errors.Is(statErr, fs.ErrNotExist) && position < len(todo.erased) &&
		slices.ContainsFunc(todo.filled, func(link string) bool {
			return slices.Contains(todo.erased[position].Links, link)
		})
}

func (todo *job) startsAlone(ctx context.Context) bool {
	return slices.ContainsFunc(todo.starting, func(position int) bool {
		return !todo.isStopped(ctx, position)
	})
}

func (todo *job) isStopped(ctx context.Context, position int) bool {
	return position < len(todo.erased) &&
		slices.ContainsFunc(todo.stoppedDisks(ctx), func(disk machine.Disk) bool {
			return disk.Link() == todo.erased[position].Link()
		})
}

func (todo *job) checkSigned(ctx context.Context, folder string) error {
	names := []string{
		"monados/boot.cfg", "monados/a/grub.cfg", "monados/a/initrd", "monados/a/kernel",
		"monados/a/parameters",
	}
	if todo.plan.Menu {
		names = append(names, "grub/grub.cfg")
	}
	found, listErr := listSigned(os.DirFS(folder))
	if listErr != nil {
		return fmt.Errorf("list it: %w", listErr)
	}
	for _, name := range found {
		if !slices.Contains(names, name) {
			names = append(names, name)
		}
	}

	keyring := filepath.Join(todo.paths.Target, *todo.plan.Keys, grubKey)
	for _, name := range names {
		file := filepath.Join(folder, name)
		_, verifyErr := todo.programs.Read(
			ctx, "", "gpgv", "--keyring", keyring, file+signature, file,
		)
		if verifyErr != nil {
			return fmt.Errorf("verify %s: %w", name, verifyErr)
		}
	}

	return nil
}

func listSigned(start fs.FS) ([]string, error) {
	var names []string
	listErr := fs.WalkDir(
		start, ".", func(file string, entry fs.DirEntry, walkErr error) error {
			if file == "EFI" {
				return fs.SkipDir
			}
			if walkErr == nil && !entry.IsDir() {
				names = append(names, strings.TrimSuffix(file, signature))
			}

			return walkErr
		},
	)
	if listErr != nil {
		return nil, fmt.Errorf("walk: %w", listErr)
	}

	return names, nil
}

func checkLoaders(start fs.FS) error {
	inputs, readErr := fs.ReadFile(start, grubInputs)
	if readErr != nil {
		return fmt.Errorf("read the hash of GRUB: %w", readErr)
	}
	wanted := string(inputs[bytes.LastIndexByte(inputs, '\n')+1:])

	for _, name := range []string{"EFI/BOOT/BOOTX64.EFI", "EFI/monados/grubx64.efi"} {
		loader, loaderErr := fs.ReadFile(start, name)
		if loaderErr != nil {
			return fmt.Errorf("read GRUB: %w", loaderErr)
		}
		if sum := sha256.Sum256(loader); hex.EncodeToString(sum[:]) != wanted {
			return fmt.Errorf(aboutFormat, errOtherHash, name)
		}
	}

	return nil
}
