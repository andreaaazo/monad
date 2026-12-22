// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package dtcg reads design tokens written in the 2025.10 format of the Design Tokens
// Community Group, and resolves them for one combination of modifiers. It reads the subset
// Armorer writes, and refuses the rest of the format by name.
//
//nolint:maintidx,wrapcheck // Checks stay linear; every error here is already an *Error.
package dtcg

import (
	"io/fs"
	"os"
	"slices"
)

// Color is a color in OKLCH.
type Color struct {
	Lightness float64
	Chroma    float64
	Hue       float64
}

// Document is a resolver document with the token files it names.
type Document struct {
	name      string
	sets      []*tokenFile
	modifiers []modifier
}

// Input chooses one context for each modifier, by name.
type Input map[string]string

// Modifier is a choice the document offers. Default is empty when the document declares none.
type Modifier struct {
	Name     string
	Default  string
	Contexts []string
}

// Token is a resolved token. Alias is the path its value names, empty for a value of its own.
type Token struct {
	Path        string
	Description string
	Alias       string
	Color       Color
}

type modifier struct {
	contexts map[string][]*tokenFile
	name     string
	fallback string
}

// Load reads the resolver document name and every token file it names, all inside dir.
func Load(dir, name string) (*Document, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, &Error{Kind: Read, File: name, Err: err}
	}

	document, err := loadFrom(root.FS(), name)
	closing := root.Close()

	if err != nil {
		return nil, err
	}

	if closing != nil {
		return nil, &Error{Kind: Read, File: name, Err: closing}
	}

	return document, nil
}

// Modifiers returns the modifiers in the order they apply, each with its contexts sorted.
func (document *Document) Modifiers() []Modifier {
	modifiers := make([]Modifier, 0, len(document.modifiers))
	for _, declared := range document.modifiers {
		modifiers = append(modifiers, Modifier{
			Name:     declared.name,
			Default:  declared.fallback,
			Contexts: sortedKeys(declared.contexts),
		})
	}

	return modifiers
}

// Resolve merges the sets and the chosen contexts, follows the aliases, and returns the tokens
// sorted by path.
func (document *Document) Resolve(input Input) ([]Token, error) {
	files, err := document.choose(input)
	if err != nil {
		return nil, err
	}

	merged, err := merge(files)
	if err != nil {
		return nil, err
	}

	tokens := make([]Token, 0, len(merged))

	for _, path := range sortedKeys(merged) {
		token := merged[path].token

		token.Color, err = follow(merged, path)
		if err != nil {
			return nil, err
		}

		tokens = append(tokens, token)
	}

	return tokens, nil
}

func (document *Document) choose(input Input) ([]*tokenFile, error) {
	for _, name := range sortedKeys(input) {
		if !slices.ContainsFunc(document.modifiers, func(declared modifier) bool {
			return declared.name == name
		}) {
			return nil, &Error{Kind: UnknownInput, File: document.name, Path: name}
		}
	}

	files := slices.Clone(document.sets)

	for _, declared := range document.modifiers {
		context, given := input[declared.name]
		if !given {
			context = declared.fallback
		}

		chosen, found := declared.contexts[context]

		switch {
		case found:
			files = append(files, chosen...)
		case given:
			return nil, &Error{
				Kind: UnknownContext, File: document.name, Path: declared.name, Detail: context,
			}
		default:
			return nil, &Error{Kind: MissingInput, File: document.name, Path: declared.name}
		}
	}

	return files, nil
}

func loadFrom(files fs.FS, name string) (*Document, error) {
	content, err := fs.ReadFile(files, name)
	if err != nil {
		return nil, &Error{Kind: Read, File: name, Err: err}
	}

	declared, err := readDocument(name, content)
	if err != nil {
		return nil, err
	}

	return declared.open(files)
}
