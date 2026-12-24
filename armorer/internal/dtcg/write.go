// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Checks stay linear; the reader already gives an *Error.
package dtcg

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"reflect"
	"strings"
)

// Write returns the content of a token file, named name in a refusal, with the color of each
// token under the groups of its path. It refuses what the reader of this package refuses, and
// a token that would not read back as given: an alias, or a path given twice. The order of
// the members, the texts and the numbers are those of RFC 8785.
func Write(name, description string, tokens []Token) ([]byte, error) {
	root := map[string]any{memberDescription: description, memberSchema: formatSchema}

	for _, token := range tokens {
		color, isColor := token.Value.(Color)
		if !isColor {
			return nil, lost(name, token.Path)
		}

		groups := strings.Split(token.Path, ".")
		descend(root, groups[:1])[memberType] = typeColor

		node := descend(root, groups)
		node[memberDescription] = token.Description
		node[memberValue] = map[string]any{
			memberComponents: []float64{
				color.Lightness, color.Chroma, color.Hue,
			},
			memberSpace: spaceOKLCH,
		}
	}

	content, err := json.Marshal(root)
	if err != nil {
		return nil, &Error{Kind: InvalidValue, File: name, Err: err}
	}

	value := jsontext.Value(content)

	err = value.Canonicalize(jsontext.WithIndent("  "), jsontext.SpaceAfterColon(true))
	if err != nil {
		return nil, &Error{Kind: InvalidValue, File: name, Err: err}
	}

	value = append(value, '\n')

	err = checkHolds(name, value, tokens)
	if err != nil {
		return nil, err
	}

	return value, nil
}

func checkHolds(name string, content []byte, tokens []Token) error {
	file, err := readTokenFile(name, content)
	if err != nil {
		return err
	}

	for _, token := range tokens {
		if !reflect.DeepEqual(file.tokens[token.Path].token, token) {
			return lost(name, token.Path)
		}

		delete(file.tokens, token.Path)
	}

	return nil
}

func descend(node map[string]any, groups []string) map[string]any {
	for _, group := range groups {
		child, found := node[group].(map[string]any)
		if !found {
			child = make(map[string]any)
			node[group] = child
		}

		node = child
	}

	return node
}

func lost(name, path string) error {
	return &Error{Kind: Unsupported, File: name, Path: path, Detail: "token not read back as given"}
}
