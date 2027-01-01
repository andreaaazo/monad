// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // As in restore.go.
package restore

import (
	"cmp"
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/device"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/history"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/notice"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/rights"
)

const (
	// Root on each machine runs what this file names.
	first = "flake.nix"
	// Sure is the one answer that takes what a server had.
	sure = "no"

	question = `The newest copy on the stick is %[1]s: %[2]s changed it on %[3]s.
A server has a newer one. Since then %[4]s changed the folder, in these files:
  %[5]s
May someone else have had one of these devices since %[3]s: %[4]s?
Type no only if you are sure: then the newer one is taken, with all that they wrote.
Anything else takes the copy of the stick: `

	renews = "Its flake.lock is not the one of the stick. Before anything else take the newest " +
		"release. Type here: nix --extra-experimental-features 'nix-command flakes' flake update " +
		"monad --flake path:."
	stays = "Newer changes, by %s, stay on your servers, and nothing of them is taken. To read " +
		"them later, type the command again in an empty folder, and answer no there."
)

// safest is the newest copy, which a server had, or the one of the stick. Who had a device since
// the stick was last in may have changed the folder by it, or let in another: no program can
// tell, so the person is asked, and without their word the one of the stick is taken.
func (taking *taking) safest(
	ctx context.Context,
	stick []*copied,
	newest *copied,
) (*copied, error) {
	before, last, err := taking.latest(ctx, stick)
	if err != nil {
		return nil, err
	}
	files, err := taking.kept.Changed(ctx, before.change, newest.change)
	if err != nil {
		return nil, err
	}
	who, err := taking.suspects(ctx, before, newest)
	if err != nil {
		return nil, err
	}
	answer, err := taking.answer(ctx, before, files, who)
	switch {
	case err != nil:
		return nil, err
	case strings.EqualFold(strings.TrimSpace(answer), sure):
		if slices.Contains(files, history.Lock) {
			taking.next = renews
		}

		return newest, nil
	case !last:
		return nil, taking.apart(stick)
	}
	taking.next = fmt.Sprintf(stays, who)

	return before, nil
}

// answer asks on the terminal, if there is one.
func (taking *taking) answer(
	ctx context.Context,
	before *copied,
	files []string,
	who string,
) (string, error) {
	if taking.Asks == nil {
		return "", nil
	}
	slices.SortStableFunc(files, func(one, other string) int {
		return cmp.Compare(rank(one), rank(other))
	})
	shown := make([]string, len(files))
	for place, file := range files {
		shown[place] = notice.Shown(file)
	}

	return taking.Asks(ctx, fmt.Sprintf(question, before.name, before.by, before.day, who,
		strings.Join(shown, "\n  ")))
}

// suspects is each device that signed a change after a copy, or came in after it. One that the
// list of the stick lacks has the name that it came in by, which it may have chosen itself.
func (taking *taking) suspects(ctx context.Context, before, newest *copied) (string, error) {
	signed, err := taking.kept.Signed(ctx, newest.change, "^"+before.change)
	if err != nil {
		return "", err
	}
	for _, key := range newest.keys {
		if !slices.Contains(before.keys, key) {
			signed[key]++
		}
	}
	called, err := taking.everNamed(ctx, newest.change)
	if err != nil {
		return "", err
	}
	names := make([]string, 0, len(signed))
	for key := range signed {
		name := taking.known[key]
		if name == "" {
			name = cmp.Or(called[key], "a device with the key "+key) + " (let in since)"
		}
		names = append(names, name)
	}
	slices.Sort(names)

	return strings.Join(names, ", "), nil
}

// everNamed is each name that a device ever had in the history of a change, by its key.
func (taking *taking) everNamed(ctx context.Context, change string) (map[string]string, error) {
	ever, err := taking.kept.Ever(ctx, change)
	if err != nil {
		return nil, err
	}
	files := make(map[string]string)
	for file, objects := range ever {
		if device.Name(file) == "" {
			continue
		}
		for object := range objects {
			files[object] = file
		}
	}
	delete(files, "")
	contents, err := taking.kept.Blobs(ctx, slices.Sorted(maps.Keys(files)))
	if err != nil {
		return nil, err
	}
	called := make(map[string]string)
	for object, file := range files {
		if one, unread := device.Read(file, contents[object]); unread == nil {
			called[rights.Fingerprint(one.Signs)] = notice.Shown(device.Name(file))
		}
	}

	return called, nil
}

// rank puts first the file that says what root runs.
func rank(file string) int {
	if file == first {
		return 0
	}

	return 1
}
