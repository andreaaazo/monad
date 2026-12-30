// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Checks stay linear; every error here is already an *Error.
package dtcg

import (
	"maps"
	"slices"
	"strings"
)

type link struct{ file, kind, path, target string }

func (named link) mismatch(value Value) error {
	return &Error{
		Kind: TypeMismatch, File: named.file, Path: named.path,
		Detail: named.target + " is a " + value.kind(),
	}
}

func fill(merged map[string]declaredToken, named *declaredToken) error {
	for _, member := range sortedKeys(named.aliases) {
		start := link{
			file:   named.file,
			path:   joinPath(named.token.Path, member),
			target: named.aliases[member],
		}

		part, err := follow(merged, start)
		if err != nil {
			return err
		}

		if !named.token.setPart(member, part.token.Value) {
			return start.mismatch(part.token.Value)
		}
	}

	return nil
}

func follow(merged map[string]declaredToken, start link) (declaredToken, error) {
	chain := []string{start.path}
	current := start

	for {
		next, found := merged[current.target]
		if !found {
			return declaredToken{}, &Error{
				Kind: MissingTarget, File: current.file, Path: current.path, Detail: current.target,
			}
		}

		if next.token.Deprecated != "" {
			return declaredToken{}, &Error{
				Kind: Unsupported, File: current.file, Path: current.path,
				Detail: "an alias of the old name " + current.target,
			}
		}

		first := slices.Index(chain, current.target)
		chain = append(chain, current.target)

		switch {
		case first >= 0:
			return declaredToken{}, &Error{
				Kind: Cycle, File: next.file, Path: current.target,
				Detail: strings.Join(chain[first:], " -> "),
			}
		case next.token.Alias != "":
			current = link{file: next.file, path: current.target, target: next.token.Alias}
		case start.kind != "" && start.kind != next.token.Value.kind():
			return declaredToken{}, start.mismatch(next.token.Value)
		default:
			return next, nil
		}
	}
}

func resolve(merged map[string]declaredToken, path string) (Token, error) {
	token := merged[path].token
	named := merged[path]

	if token.Alias != "" {
		end, err := follow(merged, link{
			file: named.file, kind: named.kind, path: path, target: token.Alias,
		})
		if err != nil {
			return Token{}, err
		}

		named = end
	}

	err := fill(merged, &named)
	if err != nil {
		return Token{}, err
	}

	token.Value = named.token.Value

	return token.clone(), nil
}

func merge(files []*tokenFile) (map[string]declaredToken, error) {
	merged := make(map[string]declaredToken)
	groups := make(map[string]string)

	for _, file := range files {
		maps.Copy(merged, file.tokens)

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
