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
	"slices"
	"strings"
	"time"
)

const (
	inSync    = "in_sync"
	spareOne  = "spare"
	copyState = "sync_action"
	degraded  = "degraded"
	copyPause = 5 * time.Second
	idle      = "idle\n"
	none      = "0\n"
	percent   = 100
)

const copyText = `
The server is installed. It is still copying one disk to the other: leave it on until this
says that the copy is whole. Until then, if one of the two disks dies, all may be lost.
To stop waiting, press Ctrl+C: once it starts, the server goes on with the copy by itself.`

const copiedText = "The copy is whole."

const stoppedText = `
You stopped waiting. Once it starts, the server goes on with the copy by itself, then lets
every disk start it. Until then, if one of the two disks dies, all may be lost.`

var (
	errHalfCopied = errors.New("one of the disks stopped: the copy is not whole")
	errLostCopy   = errors.New("the disk to copy from stopped before the copy was whole")
	errUnread     = errors.New("a part of a disk does not read or write: the disk may be broken")
)

func (todo *job) judgeCopies(ctx context.Context, failure error) {
	if !todo.isReadBack {
		return
	}

	uncut := context.WithoutCancel(ctx)
	_, copyErr := todo.readCopies(uncut)
	copyErr = errors.Join(failure, copyErr)
	todo.starting = todo.findStarts(uncut)
	isHalf := errors.Is(copyErr, errHalfCopied)
	switch {
	case errors.Is(copyErr, errLostCopy), isHalf && len(todo.starting) == 0:
		todo.kept, todo.state = nil, stateError(fmt.Sprintf(lostServerFormat, todo.host))
	case len(todo.starting) == 0:
	case errors.Is(copyErr, errUnread) && !isHalf:
		todo.state = stateError(fmt.Sprintf(unreadServerFormat, todo.host))
	case !todo.startsHere():
		todo.settle(fmt.Sprintf(barredFormat, todo.host, todo.reach()))
	case isHalf:
		todo.settle(fmt.Sprintf(halfServerFormat, todo.host, todo.reach()))
	default:
		todo.settle(fmt.Sprintf(wholeServerFormat, todo.host, todo.fromWhich(), todo.reach()))
	}
}

func (todo *job) fromWhich() string {
	if len(todo.starting) < len(todo.plan.Starts) {
		return someStart
	}

	return allStart
}

func (todo *job) settle(state string) {
	todo.state, todo.isSettled = stateError(state), true
}

func (todo *job) findFilled(ctx context.Context) error {
	link, linkErr := fs.ReadLink(todo.paths.System, strings.TrimPrefix(systemArray, "/"))
	if linkErr != nil {
		return linkErr
	}
	for _, member := range todo.spares(ctx, path.Base(link)) {
		todo.filled = append(todo.filled, todo.linkOf(ctx, path.Dir(member)))
	}

	return nil
}

func (todo *job) waitForCopies(ctx context.Context) error {
	progress, readErr := todo.readCopies(ctx)
	if readErr != nil || progress == "" {
		return readErr
	}

	sayErr := todo.person.Say(todo.copying() + "\n" + progress)
	for sayErr == nil {
		next, waitErr := todo.nextCopies(ctx, progress)
		switch {
		case errors.Is(waitErr, context.Canceled):
			if _, lastErr := todo.readCopies(ctx); lastErr != nil {
				return lastErr
			}

			return todo.stopWaiting()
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

		progress, readErr := todo.readCopies(ctx)
		if readErr != nil || progress != told {
			return progress, readErr
		}
	}
}

func (todo *job) readCopies(ctx context.Context) (string, error) {
	var (
		copies   []string
		failures []error
	)
	for _, array := range todo.plan.Server.Arrays {
		share, readErr := todo.readCopy(ctx, array)
		if readErr != nil {
			failures = append(failures, fmt.Errorf(stepFormat, path.Base(array), readErr))
		}
		if share != "" {
			copies = append(copies, path.Base(array)+" "+share)
		}
	}

	failure := errors.Join(failures...)
	switch {
	case len(copies) > 0 && !errors.Is(failure, errLostCopy):
		return strings.Join(copies, ", "), nil
	case failure == nil && len(todo.stoppedDisks(ctx)) > 0:
		return "", errHalfCopied
	default:
		return "", failure
	}
}

func (todo *job) reads(ctx context.Context, array string) bool {
	_, readErr := todo.programs.Read(
		context.WithoutCancel(ctx), "", todo.plan.Readable, "/dev/"+array,
	)

	return readErr == nil || todo.lacksMedium(ctx) && !todo.isLeft(ctx, array)
}

func (todo *job) isLeft(ctx context.Context, array string) bool {
	return todo.readNow(ctx, path.Join(blockDevices, array, "md", copyState)) == idle &&
		len(todo.spares(ctx, array)) > 0
}

func (todo *job) spares(ctx context.Context, array string) []string {
	folder := path.Join(blockDevices, array, "md")
	members, listErr := fs.Glob(todo.paths.System, path.Join(folder, "dev-*/state"))
	if listErr != nil || todo.readNow(ctx, path.Join(folder, degraded)) == none {
		return nil
	}

	return slices.DeleteFunc(members, func(member string) bool {
		return !strings.Contains(todo.readNow(ctx, member), spareOne)
	})
}

func (todo *job) readCopy(ctx context.Context, array string) (string, error) {
	link, linkErr := fs.ReadLink(todo.paths.System, strings.TrimPrefix(array, "/"))
	if linkErr != nil {
		return "", linkErr
	}

	folder := path.Join(blockDevices, path.Base(link), "md")
	action, actionErr := fs.ReadFile(todo.paths.System, path.Join(folder, copyState))
	missing, missingErr := fs.ReadFile(todo.paths.System, path.Join(folder, degraded))
	done, doneErr := fs.ReadFile(todo.paths.System, path.Join(folder, "sync_completed"))
	if failure := errors.Join(actionErr, missingErr, doneErr); failure != nil {
		return "", failure
	}

	isIdle, isMissing := string(action) == idle, string(missing) != none
	switch {
	case isIdle && !todo.reads(ctx, path.Base(link)):
		return "", errLostCopy
	case isIdle && isMissing:
		return "", errHalfCopied
	case isMissing:
		return shareOf(string(done)), nil
	default:
		return "", todo.findUnread(folder)
	}
}

func (todo *job) findUnread(folder string) error {
	lists, listErr := fs.Glob(todo.paths.System, path.Join(folder, "dev-*/bad_blocks"))
	for _, list := range lists {
		blocks, readErr := fs.ReadFile(todo.paths.System, list)
		if readErr != nil {
			return readErr
		}
		if len(blocks) > 0 {
			return errUnread
		}
	}

	return listErr
}

func shareOf(done string) string {
	var copied, whole uint64
	if _, scanErr := fmt.Sscanf(done, "%d / %d", &copied, &whole); scanErr != nil || whole == 0 {
		return "waiting"
	}

	return fmt.Sprintf("%d%%", copied*percent/whole)
}
