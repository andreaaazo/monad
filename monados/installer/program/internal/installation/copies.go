// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Each step stays explicit; follow names the step that failed.
package installation

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"strings"
	"time"
)

const (
	copyPause = 5 * time.Second
	percent   = 100
)

const copyText = `
The server is installed. It is still copying one disk to the other: leave it on until this
says that the copy is whole. Until then, if one of the two disks dies, all may be lost.
To stop waiting, press Ctrl+C: once it starts, the server goes on with the copy by itself.`

const copiedText = "The copy is whole."

const stoppedText = `
You stopped waiting. Once it starts, the server goes on with the copy by itself: until that
is whole, if one of the two disks dies, all may be lost.`

var errHalfCopied = errors.New(
	"the copy stopped before it was whole: one of the disks may be broken",
)

func (todo *job) waitForCopies(ctx context.Context) error {
	progress, readErr := todo.readCopies()
	if readErr != nil || progress == "" {
		return readErr
	}

	sayErr := todo.person.Say(copyText + "\n" + progress)
	for sayErr == nil {
		next, waitErr := todo.nextCopies(ctx, progress)
		switch {
		case errors.Is(waitErr, context.Canceled):
			return todo.person.Say(stoppedText)
		case waitErr != nil:
			return waitErr
		case next == "":
			return todo.person.Say(copiedText)
		}
		progress, sayErr = next, todo.person.Say(next)
	}

	return sayErr
}

func (todo *job) nextCopies(ctx context.Context, told string) (string, error) {
	for {
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-time.After(copyPause):
		}

		progress, readErr := todo.readCopies()
		if readErr != nil || progress != told {
			return progress, readErr
		}
	}
}

func (todo *job) readCopies() (string, error) {
	var copies []string
	for _, array := range todo.plan.Server.Arrays {
		share, readErr := todo.readCopy(array)
		if errors.Is(readErr, errHalfCopied) {
			todo.state = stateError(fmt.Sprintf(halfServerFormat, todo.host))
		}
		if readErr != nil {
			return "", fmt.Errorf(stepFormat, path.Base(array), readErr)
		}
		if share != "" {
			copies = append(copies, path.Base(array)+" "+share)
		}
	}

	return strings.Join(copies, ", "), nil
}

func (todo *job) readCopy(array string) (string, error) {
	link, linkErr := fs.ReadLink(todo.paths.System, strings.TrimPrefix(array, "/"))
	if linkErr != nil {
		return "", linkErr
	}

	folder := path.Join("sys/block", path.Base(link), "md")
	action, actionErr := fs.ReadFile(todo.paths.System, path.Join(folder, "sync_action"))
	missing, missingErr := fs.ReadFile(todo.paths.System, path.Join(folder, "degraded"))
	done, doneErr := fs.ReadFile(todo.paths.System, path.Join(folder, "sync_completed"))
	unread, unreadErr := todo.unreadOf(folder)
	if failure := errors.Join(actionErr, missingErr, doneErr, unreadErr); failure != nil {
		return "", failure
	}

	switch isMissing := string(missing) != "0\n"; {
	case unread, isMissing && string(action) == "idle\n":
		return "", errHalfCopied
	case isMissing:
		return shareOf(string(done)), nil
	default:
		return "", nil
	}
}

func (todo *job) unreadOf(folder string) (bool, error) {
	lists, listErr := fs.Glob(todo.paths.System, path.Join(folder, "dev-*/bad_blocks"))
	for _, list := range lists {
		blocks, readErr := fs.ReadFile(todo.paths.System, list)
		if readErr != nil || len(blocks) > 0 {
			return true, readErr
		}
	}

	return false, listErr
}

func shareOf(done string) string {
	var copied, whole uint64
	if _, scanErr := fmt.Sscanf(done, "%d / %d", &copied, &whole); scanErr != nil || whole == 0 {
		return "waiting"
	}

	return fmt.Sprintf("%d%%", copied*percent/whole)
}
