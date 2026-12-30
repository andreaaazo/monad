// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package dtcg reads design tokens written in the 2025.10 format of the Design Tokens
// Community Group, resolves them for one combination of modifiers, and writes a file of them.
// It reads the subset Armorer writes, and refuses the rest of the format by name.
//
//nolint:maintidx,wrapcheck // Checks stay linear; every error here is already an *Error.
package dtcg

import (
	"encoding/json/jsontext"
	"io/fs"
	"os"
	"slices"
)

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
// Extensions is its own member $extensions as the file writes it, never that of the token it
// names, and nil when it has none. Deprecated is empty for a name in use. For an old name, which
// names whole the token in its place, it says which one to take.
type Token struct {
	Value       Value
	Path        string
	Description string
	Alias       string
	Deprecated  string
	Extensions  jsontext.Value
}

type modifier struct {
	contexts map[string][]*tokenFile
	name     string
	fallback string
}

// Declared returns the tokens of each file that the resolver document name names, all inside
// dir, as the file writes them, by the name of the file and then by path: a path that two files
// declare comes twice, and a token that names another, whole or in a part, has no value. It
// never opens a file of except, which the document must name too.
func Declared(dir, name string, except ...string) ([]Token, error) {
	var tokens []Token

	err := within(dir, name, func(files fs.FS) error {
		var err error

		tokens, err = declaredIn(files, name, except)

		return err
	})
	if err != nil {
		return nil, err
	}

	return tokens, nil
}

// Load reads the resolver document name and every token file it names, all inside dir.
func Load(dir, name string) (*Document, error) {
	var document *Document

	err := within(dir, name, func(files fs.FS) error {
		var err error

		document, err = loadFrom(files, name)

		return err
	})
	if err != nil {
		return nil, err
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
		token, refusal := resolve(merged, path)
		if refusal != nil {
			return nil, refusal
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
	declared, err := openDocument(files, name)
	if err != nil {
		return nil, err
	}

	return declared.open(files)
}

func within(dir, name string, read func(files fs.FS) error) error {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return &Error{Kind: Read, File: name, Err: err}
	}

	err = read(root.FS())
	closing := root.Close()

	if err != nil {
		return err
	}

	if closing != nil {
		return &Error{Kind: Read, File: name, Err: closing}
	}

	return nil
}
