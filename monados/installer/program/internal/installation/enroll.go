// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Each step stays explicit; work names the step that failed.
package installation

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"

	"github.com/andreaaazo/monad/monados/installer/program/internal/firmware"
)

const againFormat = `Start from this USB stick again, and run: installer %[1]s %[2]s`

const lockedFormat = `
The firmware of this PC is not in Setup Mode: it takes no new key, and with Secure Boot on
it would refuse monadOS. To have Secure Boot on:
  1. If Windows is on this PC, keep its BitLocker recovery key at hand.
  2. In the settings of the firmware, delete the Platform Key (PK) alone, or choose
     "Setup Mode". Never clear all the keys.
  3. ` + againFormat

const emptiedFormat = `
The firmware of this PC has lost the keys of its maker: with those of monadOS alone, its
cards or Windows may not start. To have Secure Boot on:
  1. In the settings of the firmware, restore the factory keys.
  2. Then delete the Platform Key (PK) alone. Never clear all the keys.
  3. ` + againFormat

const formerFormat = `
The firmware of this PC holds the keys of another monadOS, and only the disk of that
monadOS can take them out one by one. To have Secure Boot on:
  1. If that monadOS still starts, run there, with the network on:
       sudo nix run nixpkgs#sbctl -- reset --partial db --cert-files %[3]s/keys/db/db.pem
       sudo nix run nixpkgs#sbctl -- reset --partial KEK --cert-files %[3]s/keys/KEK/KEK.pem
     Then, in the settings of the firmware, delete the Platform Key (PK) alone.
  2. Only if it no longer starts, restore the factory keys in those settings, then delete
     the PK alone. The factory keys drop each key and each revoked program that an update
     added since, and Windows may need one of those keys.
  3. ` + againFormat

const foreignText = `
The firmware of this PC holds a kind of key that monadOS cannot keep beside its own, so it
takes none: monadOS starts with Secure Boot off only.`

const notEnrolledFormat = "%s is installed, and starts with Secure Boot off: %w"

const enrollLaterFormat = notEnrolledFormat + `
To add its keys, start from this USB stick again, and run: installer enroll %s`

const keysFolder = "keys"

const (
	enrolledText = `
The firmware now holds the keys of this machine. If its settings show Secure Boot off,
turn it on.`
	readyText = `
The firmware is in Setup Mode: at the end it takes the keys of this machine, beside its own.`
	withoutQuestion = "\nInstall with Secure Boot off?"
)

func (todo *job) checkFirmware(ctx context.Context) error {
	if todo.plan.Keys == nil {
		return nil
	}

	found, readErr := firmware.Read(todo.paths.System, nil)
	if readErr != nil {
		return readErr
	}

	switch {
	case found.State == firmware.Absent && !todo.facts.BIOS:
		return nil
	case found.State == firmware.Ready && !found.Former:
		return todo.planKeys(found)
	default:
		return todo.leaveOff(ctx, found)
	}
}

func (todo *job) leaveOff(ctx context.Context, found *firmware.Keys) error {
	if sayErr := todo.person.Say(todo.stepsFor(found)); sayErr != nil {
		return sayErr
	}
	if found.Former && (found.State == firmware.Ready || found.State == firmware.Emptied) {
		return errStopped
	}

	without, askErr := todo.person.Confirm(ctx, withoutQuestion)
	if askErr != nil {
		return askErr
	}
	if !without {
		return errStopped
	}

	return nil
}

func (todo *job) planKeys(found *firmware.Keys) error {
	if found.Microsoft {
		microsoft, readErr := os.ReadFile(todo.image.MicrosoftKEK)
		if readErr != nil {
			return fmt.Errorf("read the key of Microsoft: %w", readErr)
		}
		todo.microsoft = microsoft
	}
	todo.firmware = found

	return todo.person.Say(readyText)
}

func (todo *job) stepsFor(found *firmware.Keys) string {
	switch {
	case found.State == firmware.Absent:
		return unprotectedText
	case found.State == firmware.Foreign:
		return foreignText
	case found.Former:
		return fmt.Sprintf(formerFormat, todo.action, todo.host, *todo.plan.Keys)
	case found.State == firmware.Emptied:
		return fmt.Sprintf(emptiedFormat, todo.action, todo.host)
	default:
		return fmt.Sprintf(lockedFormat, todo.action, todo.host)
	}
}

func (todo *job) enrollKeys(ctx context.Context) error {
	if todo.firmware == nil {
		return nil
	}
	addErr := todo.addKeys(ctx)
	switch {
	case addErr == nil:
		return todo.person.Say(enrolledText)
	case todo.action == enrollAction:
		return fmt.Errorf(notEnrolledFormat, todo.host, addErr)
	default:
		return fmt.Errorf(enrollLaterFormat, todo.host, addErr, todo.host)
	}
}

func (todo *job) addKeys(ctx context.Context) error {
	if keepErr := todo.keepFirmware(ctx); keepErr != nil {
		return keepErr
	}

	for _, name := range []string{firmware.Allowed, firmware.KEK, firmware.PK} {
		if todo.firmware.Held[name] {
			continue
		}
		arguments := []string{"enroll-keys", "--append", "--ignore-immutable", "--partial", name}
		if name == firmware.KEK && todo.firmware.Microsoft {
			arguments = append(arguments, "--custom")
		}
		if enrollErr := todo.sbctl(ctx, arguments...); enrollErr != nil {
			return enrollErr
		}
	}

	return nil
}

func (todo *job) keepFirmware(ctx context.Context) error {
	folder := filepath.Join(todo.paths.Target, *todo.plan.Keys)
	backup, backupErr := newBackup(filepath.Join(folder, "backup"))
	if backupErr != nil {
		return backupErr
	}
	for name, list := range todo.firmware.Lists {
		writeErr := os.WriteFile(filepath.Join(backup, name+".esl"), list, privateFile)
		if writeErr != nil {
			return writeErr
		}
	}
	if todo.firmware.Microsoft {
		if copyErr := todo.copyMicrosoft(folder); copyErr != nil {
			return copyErr
		}
	}

	return todo.programs.Run(ctx, "sync", "--file-system", folder)
}

func (todo *job) copyMicrosoft(folder string) error {
	custom := filepath.Join(folder, keysFolder, "custom", firmware.KEK)
	if folderErr := os.MkdirAll(custom, privateFolder); folderErr != nil {
		return folderErr
	}
	file := filepath.Join(custom, "microsoft-2023.der")
	if removeErr := os.RemoveAll(file); removeErr != nil {
		return removeErr
	}

	return os.WriteFile(file, todo.microsoft, privateFile)
}

func newBackup(folder string) (string, error) {
	if folderErr := os.MkdirAll(folder, privateFolder); folderErr != nil {
		return "", folderErr
	}
	for number := 1; ; number++ {
		backup := filepath.Join(folder, strconv.Itoa(number))
		if makeErr := os.Mkdir(backup, privateFolder); !errors.Is(makeErr, fs.ErrExist) {
			return backup, makeErr
		}
	}
}

func (todo *job) sbctl(ctx context.Context, arguments ...string) (err error) {
	folder := filepath.Join(todo.paths.Target, *todo.plan.Keys)
	scratch, scratchErr := os.MkdirTemp("", "monad-keys")
	if scratchErr != nil {
		return scratchErr
	}
	defer func() {
		err = errors.Join(err, os.RemoveAll(scratch))
	}()

	config := filepath.Join(scratch, "sbctl.conf")
	settings := fmt.Sprintf("keydir: %s\nguid: %s\nfiles_db: %s\nbundles_db: %s\n",
		filepath.Join(folder, keysFolder), filepath.Join(folder, "GUID"),
		filepath.Join(folder, "files.json"), filepath.Join(folder, "bundles.json"))
	if writeErr := os.WriteFile(config, []byte(settings), privateFile); writeErr != nil {
		return writeErr
	}

	return todo.programs.Run(ctx, "sbctl", append([]string{"--config", config}, arguments...)...)
}
