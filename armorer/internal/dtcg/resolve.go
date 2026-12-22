// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx // Checks stay linear, one rule after the other.
package dtcg

import (
	"slices"
	"strings"
)

type mergedToken struct {
	file  string
	token Token
}

func follow(merged map[string]mergedToken, start string) (Color, error) {
	chain := []string{start}

	for {
		path := chain[len(chain)-1]
		current := merged[path]
		target := current.token.Alias

		if target == "" {
			return current.token.Color, nil
		}

		next, found := merged[target]
		if !found {
			return Color{}, &Error{
				Kind: MissingTarget, File: current.file, Path: path, Detail: target,
			}
		}

		first := slices.Index(chain, target)
		chain = append(chain, target)

		if first >= 0 {
			return Color{}, &Error{
				Kind: Cycle, File: next.file, Path: target,
				Detail: strings.Join(chain[first:], " -> "),
			}
		}
	}
}

func merge(files []*tokenFile) (map[string]mergedToken, error) {
	merged := make(map[string]mergedToken)
	groups := make(map[string]string)

	for _, file := range files {
		for path, token := range file.tokens {
			merged[path] = mergedToken{file: file.name, token: token}
		}

		for _, path := range file.groups {
			groups[path] = file.name
		}
	}

	for _, path := range sortedKeys(merged) {
		if file, found := groups[path]; found {
			return nil, &Error{
				Kind: TokenAndGroup, File: merged[path].file, Path: path, Detail: file,
			}
		}
	}

	return merged, nil
}
