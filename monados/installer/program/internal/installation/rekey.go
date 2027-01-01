// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Each step stays explicit; follow names the step that failed.
package installation

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"os"
	"slices"
)

const (
	batchFlag   = "--batch-mode"
	keyFileFlag = "--key-file"
	fromInput   = "-"
)

const rekeyText = `A disk of the server is out, and may still let them in. So the stick of the key
gets a new key, and that disk starts alone only with the recovery passphrase, the one of the day it
went out if you changed it since, or with a copy of the stick as it is now: destroy any copy. No
other key opens the disks in use any more.
`

const rekeyingFormat = `The new version of %[1]s is whole, with the new password of %[2]s, and the
stick of the key was being changed: if a start asks for the recovery passphrase, type it.
` + stillEnterText + `Once the cause is gone, run again:
installer repair %[1]s`

var (
	errKeyOut  = errors.New("the stick of the key is out: plug it in again")
	errTwoKeys = errors.New("two sticks have the name of the key of this server: leave the one" +
		" that stays in it, and unplug the other. The one left gets the new key, and the other" +
		" opens the disks in use no more")
)

func (todo *job) findStick(ctx context.Context) error {
	if len(todo.listAway()) == 0 || !todo.retires() {
		return nil
	}
	keys, countErr := todo.countKeys(ctx)
	if countErr != nil {
		return countErr
	}
	if keys > 1 {
		return errTwoKeys
	}
	_, readErr := todo.readStick(ctx)
	if readErr != nil {
		todo.log.WarnContext(ctx, "no stick", slog.Any(errorKey, readErr))
	}
	todo.isRekeying = readErr == nil

	return ctx.Err()
}

func (todo *job) rekey(ctx context.Context) error {
	if !todo.isRekeying {
		return nil
	}
	switch keys, countErr := todo.countKeys(ctx); {
	case countErr != nil:
		return countErr
	case keys == 0:
		return errKeyOut
	case keys > 1:
		return errTwoKeys
	default:
	}
	todo.state = stateError(fmt.Sprintf(rekeyingFormat, todo.host, todo.plan.Name))

	key, stick := draw(keySize), partitions+todo.plan.Server.Layout.Stick
	if addErr := todo.addKey(ctx, key); addErr != nil {
		return addErr
	}
	if writeErr := todo.writeStickKey(ctx, stick, key); writeErr != nil {
		return writeErr
	}

	return todo.dropKeys(ctx, string(key))
}

func (todo *job) addKey(ctx context.Context, key []byte) error {
	file := todo.paths.Log + ".key"
	if writeErr := os.WriteFile(file, key, privateFile); writeErr != nil {
		return writeErr
	}
	_, addErr := todo.programs.Read(
		ctx, todo.recovery, cryptsetup, "luksAddKey", batchFlag, keyFileFlag, fromInput,
		systemArray, file,
	)

	return errors.Join(addErr, os.Remove(file))
}

func (todo *job) dropKeys(ctx context.Context, key string) error {
	printed, dumpErr := todo.programs.Read(
		ctx, "", cryptsetup, "luksDump", "--dump-json-metadata", systemArray,
	)
	if dumpErr != nil {
		return dumpErr
	}
	var header struct {
		Slots map[string]any `json:"keyslots"`
	}
	if decodeErr := json.Unmarshal(printed, &header); decodeErr != nil {
		return fmt.Errorf(decodeFailure, decodeErr)
	}

	for _, slot := range slices.Sorted(maps.Keys(header.Slots)) {
		keeps, testErr := todo.keepsSlot(ctx, slot, key)
		if testErr != nil {
			return testErr
		}
		if keeps {
			continue
		}
		_, killErr := todo.programs.Read(
			ctx, todo.recovery, cryptsetup, "luksKillSlot", batchFlag, keyFileFlag, fromInput,
			systemArray, slot,
		)
		if killErr != nil {
			return killErr
		}
	}

	return nil
}

func (todo *job) keepsSlot(ctx context.Context, slot, key string) (bool, error) {
	for _, known := range []string{todo.recovery, key} {
		_, openErr := todo.programs.Read(
			ctx,
			known,
			cryptsetup,
			openAction,
			"--test-passphrase",
			"--key-slot",
			slot,
			keyFileFlag,
			fromInput,
			systemArray,
		)
		if openErr == nil {
			return true, nil
		}
		var left interface{ ExitCode() int }
		if !errors.As(openErr, &left) || left.ExitCode() != wrongKey {
			return false, openErr
		}
	}

	return false, nil
}
