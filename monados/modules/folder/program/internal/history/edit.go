// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // As in history.go.
package history

import (
	"context"
	"maps"
	"slices"
	"strings"
)

// With is a state where each file holds that content, or is gone when it has none.
func (history *History) With(
	ctx context.Context,
	state string,
	files map[string][]byte,
) (string, error) {
	const plain = "100644"

	entries := make([]string, 0, len(files))
	for _, file := range slices.Sorted(maps.Keys(files)) {
		if files[file] == nil {
			entries = append(entries, gone(len(state), file))

			continue
		}
		object, err := history.git.Output(ctx, files[file], hashObject, "-w", input)
		if err != nil {
			return "", err
		}
		entries = append(entries, plain+" "+strings.TrimSpace(string(object))+"\t"+file)
	}

	return history.edit(ctx, state, entries)
}
