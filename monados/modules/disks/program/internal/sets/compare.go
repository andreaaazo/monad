// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Each step has one function, and each error names what it read.
package sets

import (
	"context"
	"errors"
	"io/fs"
	"maps"
	"os"
	"path"
	"slices"
	"syscall"
)

const (
	added   = "added"
	changed = "changed"
	removed = "removed"
	unknown = "not read"
)

// Comparer gives each name that differs between a folder and a later copy of it, and how.
type Comparer func(ctx context.Context, was, now string, found func(how, name string)) error

// Compare is the Comparer of a subvolume and a snapshot of it. It reads no content, so a lost block
// of a file stops nothing, and it names what it cannot list.
func Compare(ctx context.Context, was, now string, found func(how, name string)) error {
	before, beforeErr := os.Lstat(was)
	after, afterErr := os.Lstat(now)
	if failure := errors.Join(beforeErr, afterErr); failure != nil {
		return failure
	}
	if !Same(before, after) {
		found(changed, ".")
	}

	inside(ctx, was, now, func(how, name string) { found(how, path.Join(".", name)) })

	return ctx.Err()
}

// Same says whether nothing changed in what two subvolumes hold under one name: each write moves
// the time of its last change, as each new mode, owner or list of access does.
func Same(old, held fs.FileInfo) bool {
	was, known := old.Sys().(*syscall.Stat_t)
	now, too := held.Sys().(*syscall.Stat_t)

	return known && too && was.Ino == now.Ino && was.Ctim == now.Ctim
}

func differs(before, after map[string]fs.FileInfo, name string) string {
	old, had := before[name]
	held, has := after[name]
	switch {
	case had && old == nil, has && held == nil:
		return unknown
	case !had:
		return added
	case !has:
		return removed
	case !Same(old, held):
		return changed
	default:
		return ""
	}
}

// entries gives what a folder holds, and nothing for what is no folder. What it cannot read has no
// facts, and a folder that it cannot list holds such a one with no name.
func entries(folder string) map[string]fs.FileInfo {
	held := make(map[string]fs.FileInfo)
	if folder == "" {
		return held
	}
	listed, listErr := os.ReadDir(folder)
	if listErr != nil {
		held[""] = nil
	}
	for _, each := range listed {
		held[each.Name()], _ = each.Info() //nolint:errcheck // No facts say it.
	}

	return held
}

func folderOf(parent, name string, held fs.FileInfo) string {
	if held == nil || !held.IsDir() {
		return ""
	}

	return path.Join(parent, name)
}

// inside names what differs in two folders, and in each folder of them, until it is stopped. A
// folder
// that only one of them has is compared with none, so each file of it is named.
func inside(ctx context.Context, was, now string, found func(how, name string)) {
	before, after := entries(was), entries(now)
	all := maps.Clone(before)
	maps.Copy(all, after)
	for _, name := range slices.Sorted(maps.Keys(all)) {
		if ctx.Err() != nil {
			return
		}
		if how := differs(before, after, name); how != "" {
			found(how, name)
		}
		inside(ctx, folderOf(was, name, before[name]), folderOf(now, name, after[name]),
			func(how, inner string) { found(how, path.Join(name, inner)) })
	}
}
