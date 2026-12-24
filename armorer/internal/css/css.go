// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package css writes the colors of design tokens as a style sheet. The light and the dark color
// of a token meet in one value, and the color scheme of each element chooses between them.
//
//nolint:maintidx,wrapcheck // Checks stay linear; every error here already names its cause.
package css

import (
	"bytes"
	_ "embed"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"text/template"

	"github.com/andreaaazo/monad/armorer/internal/dtcg"
)

const (
	dark  = "dark"
	light = "light"
)

var (
	// ErrFollows says that a context changes both its colors and what the theme does to them.
	ErrFollows = errors.New("follows the theme with colors of its own")
	// ErrName says that a path or a context has a name the sheet cannot hold.
	ErrName = errors.New("a name of other than a to z, 0 to 9 and dots")
	// ErrScheme says that a theme is not as light or as dark as its name.
	ErrScheme = errors.New("ground and ink of the other color scheme")
	// ErrViews says that the views are not each theme in each context, with the same tokens.
	ErrViews = errors.New("uneven views")

	//go:embed sheet.css.tmpl
	source string
)

// Sheet says how the tokens become a style sheet. Layer holds its two layers. Theme and Context
// are the modifiers, and give the layers and the attributes their names. Default is the context
// that needs no attribute. Ground and Ink are the paths of the tokens that draw a section.
type Sheet struct {
	Layer   string
	Theme   string
	Context string
	Default string
	Ground  string
	Ink     string
}

type (
	declaration struct{ Name, Value string }
	section     struct {
		Context string
		Scheme  string
		Roles   []declaration
	}
	themes map[string]view
	view   map[string]dtcg.Color
)

// Write gives the style sheet of every permutation of the two modifiers. A context with colors
// of its own fixes the color scheme, and holds each color that is not the one of the default
// context.
func (sheet *Sheet) Write(permutations []dtcg.Permutation) ([]byte, error) {
	contexts, err := sheet.read(permutations)
	if err != nil {
		return nil, err
	}

	err = sheet.check(contexts)
	if err != nil {
		return nil, err
	}

	sections, err := sheet.sections(contexts)
	if err != nil {
		return nil, err
	}

	var content bytes.Buffer

	err = template.Must(template.New("sheet").Parse(source)).Execute(&content, struct {
		Layer, Theme, Context, Ground, Ink string

		Roles    []declaration
		Sections []section
	}{
		Layer: sheet.Layer, Theme: sheet.Theme, Context: sheet.Context,
		Ground: property(sheet.Ground), Ink: property(sheet.Ink),
		Roles: contexts[sheet.Default].declarations(), Sections: sections,
	})
	if err != nil {
		return nil, fmt.Errorf("fill the style sheet: %w", err)
	}

	return content.Bytes(), nil
}

func (sheet *Sheet) check(contexts map[string]themes) error {
	base, found := contexts[sheet.Default]
	if !found {
		return fmt.Errorf("no context %q: %w", sheet.Default, ErrViews)
	}

	for _, context := range slices.Sorted(maps.Keys(contexts)) {
		if !slices.Equal(slices.Sorted(maps.Keys(contexts[context])), []string{dark, light}) {
			return fmt.Errorf("%s: not one light and one dark theme: %w", context, ErrViews)
		}
	}

	for _, path := range []string{sheet.Ground, sheet.Ink} {
		if _, named := base[light][property(path)]; !named {
			return fmt.Errorf("no %s: %w", path, ErrViews)
		}
	}

	err := sheet.compare(contexts)
	if err != nil {
		return err
	}

	return sheet.checkSchemes(base)
}

func (sheet *Sheet) checkSchemes(base themes) error {
	for _, theme := range []string{light, dark} {
		if sheet.scheme(base[theme]) != theme {
			return fmt.Errorf("%s, %s: %w", sheet.Default, theme, ErrScheme)
		}
	}

	return nil
}

func (sheet *Sheet) compare(contexts map[string]themes) error {
	names := contexts[sheet.Default][light].names()

	for _, context := range slices.Sorted(maps.Keys(contexts)) {
		for _, theme := range []string{light, dark} {
			if !slices.Equal(contexts[context][theme].names(), names) {
				return fmt.Errorf(
					"%s, %s: other tokens than the rest: %w",
					context,
					theme,
					ErrViews,
				)
			}
		}
	}

	return nil
}

func (sheet *Sheet) place(input dtcg.Input) (theme, context string, err error) {
	theme, themed := input[sheet.Theme]
	context, placed := input[sheet.Context]

	if !themed || !placed || len(input) != 2 {
		return "", "", fmt.Errorf(
			"%v: not one %s and one %s: %w", input, sheet.Theme, sheet.Context, ErrViews,
		)
	}

	return theme, context, checkName(context)
}

func (sheet *Sheet) read(permutations []dtcg.Permutation) (map[string]themes, error) {
	contexts := make(map[string]themes)

	for _, permutation := range permutations {
		theme, context, err := sheet.place(permutation.Input)
		if err != nil {
			return nil, err
		}

		if contexts[context] == nil {
			contexts[context] = make(themes)
		}

		contexts[context][theme], err = readView(permutation.Tokens)
		if err != nil {
			return nil, err
		}
	}

	return contexts, nil
}

func (sheet *Sheet) scheme(shown view) string {
	if shown[property(sheet.Ground)].Lightness < shown[property(sheet.Ink)].Lightness {
		return dark
	}

	return light
}

func (sheet *Sheet) sections(contexts map[string]themes) ([]section, error) {
	base := contexts[sheet.Default].declarations()
	sections := make([]section, 0, len(contexts))

	for _, context := range slices.Sorted(maps.Keys(contexts)) {
		shown := contexts[context]

		changed := slices.DeleteFunc(shown.declarations(), func(role declaration) bool {
			return slices.Contains(base, role)
		})
		if len(changed) == 0 {
			continue
		}

		if !maps.Equal(shown[light], shown[dark]) {
			return nil, fmt.Errorf("%s %w", context, ErrFollows)
		}

		sections = append(sections, section{
			Context: context, Scheme: sheet.scheme(shown[light]), Roles: changed,
		})
	}

	return sections, nil
}

func (shown themes) declarations() []declaration {
	roles := make([]declaration, 0, len(shown[light]))

	for _, name := range shown[light].names() {
		value, other := oklch(shown[light][name]), oklch(shown[dark][name])
		if value != other {
			value = "light-dark(" + value + ", " + other + ")"
		}

		roles = append(roles, declaration{Name: name, Value: value})
	}

	return roles
}

func (shown view) names() []string {
	return slices.Sorted(maps.Keys(shown))
}

func checkName(name string) error {
	if !regexp.MustCompile(`^[a-z0-9]+(\.[a-z0-9]+)*$`).MatchString(name) {
		return fmt.Errorf("%s: %w", name, ErrName)
	}

	return nil
}

func oklch(color dtcg.Color) string {
	components := []float64{color.Lightness, color.Chroma, color.Hue}
	numbers := make([]string, 0, len(components))

	for _, component := range components {
		numbers = append(numbers, strconv.FormatFloat(component, 'f', -1, 64))
	}

	return "oklch(" + strings.Join(numbers, " ") + ")"
}

func property(path string) string {
	return "--" + strings.ReplaceAll(path, ".", "-")
}

func readView(tokens []dtcg.Token) (view, error) {
	shown := make(view)

	for _, token := range tokens {
		path := strings.TrimSuffix(token.Path, ".$root")

		err := checkName(path)
		if err != nil {
			return nil, err
		}

		shown[property(path)] = token.Color
	}

	return shown, nil
}
