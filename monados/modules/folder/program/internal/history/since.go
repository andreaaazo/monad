// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // As in graph.go.
package history

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Runs is the last state of the folder that this machine was seen to run.
const Runs = "refs/monad/runs"

// Ran is the last state that this machine was seen to run, or none.
func (history *History) Ran(ctx context.Context) (string, error) { return history.tip(ctx, Runs) }

// Run notes the state that this machine runs.
func (history *History) Run(ctx context.Context, change string) error {
	before, err := history.Ran(ctx)
	if err != nil || before == change {
		return err
	}

	return history.move(ctx, "update "+Runs+" "+change)
}

// Since is each change that wrote each file between two states. Git makes each
// join again: who made it wrote what differs from that, and each side is of who wrote it. Of a
// join of more than two it does not, so there it is all that differs from one of them.
func (history *History) Since(
	ctx context.Context,
	before, next string,
) (map[string][]string, error) {
	wrote := make(map[string][]string)
	for _, joins := range [][]string{
		{"--diff-merges=remerge", "--max-parents=2"}, {"--diff-merges=separate", "--min-parents=3"},
	} {
		told, err := history.git.Output(ctx, nil, slices.Concat([]string{
			logs, "-z", raw, fullName, alike, "--format=%H",
		}, joins, []string{before + ".." + next})...)
		if err != nil {
			return nil, fmt.Errorf("who changed the folder: %w", err)
		}
		change, isFile := "", false
		for _, word := range split(told) {
			switch {
			case isFile:
				wrote[word], isFile = append(wrote[word], change), false
			case strings.HasPrefix(strings.TrimSpace(word), ":"):
				isFile = true
			default:
				change = strings.TrimSpace(word)
			}
		}
	}

	return wrote, nil
}
