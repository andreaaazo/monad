// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package roles writes the colors of design tokens as a page to read: what each one is for, and
// how it looks in each view that a column names.
//
//nolint:maintidx,wrapcheck // Checks stay linear; every error here already names its cause.
package roles

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/andreaaazo/monad/armorer/internal/dtcg"
	"github.com/andreaaazo/monad/armorer/internal/oklch"
)

const (
	betweenCells = " | "
	ofName       = "%s: %w"
)

var (
	// ErrColor says that a token holds another type, which has no form in the page.
	ErrColor = errors.New("a value that is no color")
	// ErrGamut says that sRGB does not hold a color, which then has no HEX.
	ErrGamut = errors.New("color outside sRGB")
	// ErrRoles says that a column has no color for a row, or one that no row shows.
	ErrRoles = errors.New("other roles than the first column")
	// ErrView says that no permutation, or more than one, has the input of a column.
	ErrView = errors.New("not one view")
	// ErrWords says that a token does not say what it is for, or that its name or its description
	// holds a sign that would break the table.
	ErrWords = errors.New("no words that a row can hold")
)

// Column is a view that the page shows, with the word over it.
type Column struct {
	Input dtcg.Input
	Name  string
}

// Page says how the roles are written. Opening is all that stands before the first table. Columns
// holds one at least.
type Page struct {
	Opening string
	Columns []Column
}

// Write gives the page: a table for each group, named by the first two names of a path, and a row
// for each role, in the order of the tokens. Where a column describes a role in words of its own,
// they follow those of the columns before it.
func (page *Page) Write(permutations []dtcg.Permutation) ([]byte, error) {
	names := make([]string, 0, len(page.Columns))
	views := make([][]dtcg.Token, 0, len(page.Columns))

	for _, column := range page.Columns {
		tokens, err := column.choose(permutations)
		if err != nil {
			return nil, err
		}

		names, views = append(names, column.Name), append(views, tokens)

		if !slices.Equal(pathsOf(views[0]), pathsOf(tokens)) {
			return nil, fmt.Errorf(ofName, column.Name, ErrRoles)
		}
	}

	head := "| Role | What it is for | " + strings.Join(names, betweenCells) + " |\n" +
		"| --- | --- |" + strings.Repeat(" --- |", len(names)) + "\n"
	text := []byte(page.Opening)
	last := ""

	for index, path := range pathsOf(views[0]) {
		name := strings.TrimSuffix(path, ".$root")

		if group := groupOf(name); group != last {
			text = append(text, "\n## `"+group+"`\n\n"+head...)
			last = group
		}

		row, err := page.rowOf(name, index, views)
		if err != nil {
			return nil, err
		}

		text = append(text, row...)
	}

	return text, nil
}

func cellOf(exact dtcg.Translucent) (string, bool) {
	shown, held := oklch.ToRGB(exact.Color)
	cell := "`" + shown.Hex() + "`"

	if exact.Alpha != 1 {
		cell += ", alpha " + strconv.FormatFloat(exact.Alpha, 'f', -1, 64)
	}

	return cell, held
}

func (page *Page) rowOf(name string, index int, views [][]dtcg.Token) (string, error) {
	colors := make([]string, 0, len(views))
	words := make([]string, 0, len(views))

	for at, tokens := range views {
		token, place := &tokens[index], name+" in "+page.Columns[at].Name

		if strings.TrimSpace(token.Description) == "" ||
			strings.ContainsAny(token.Description, "|<\r\n") ||
			strings.ContainsAny(name, "|`\r\n") {
			return "", fmt.Errorf(ofName, place, ErrWords)
		}

		exact, isColor := dtcg.WithAlpha(token.Value)
		if !isColor {
			return "", fmt.Errorf("%s holds %w", place, ErrColor)
		}

		shown, held := cellOf(exact)
		if !held {
			return "", fmt.Errorf(ofName, place, ErrGamut)
		}

		colors = append(colors, shown)

		if !slices.Contains(words, token.Description) {
			words = append(words, token.Description)
		}
	}

	return "| `" + name + "` | " + strings.Join(words, " ") + betweenCells +
		strings.Join(colors, betweenCells) + " |\n", nil
}

func (column *Column) choose(permutations []dtcg.Permutation) ([]dtcg.Token, error) {
	found := make([][]dtcg.Token, 0, 1)

	for _, permutation := range permutations {
		if maps.Equal(permutation.Input, column.Input) {
			found = append(found, permutation.Tokens)
		}
	}

	if len(found) != 1 {
		return nil, fmt.Errorf("%s, %v: %w", column.Name, column.Input, ErrView)
	}

	return found[0], nil
}

func groupOf(name string) string {
	group, rest, _ := strings.Cut(name, ".")
	second, _, isLonger := strings.Cut(rest, ".")

	if !isLonger {
		return name
	}

	return group + "." + second
}

func pathsOf(tokens []dtcg.Token) []string {
	paths := make([]string, 0, len(tokens))
	for index := range tokens {
		paths = append(paths, tokens[index].Path)
	}

	return paths
}
