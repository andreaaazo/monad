// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package css writes design tokens as a style sheet. The light and the dark color of a token meet
// in one value, and the color scheme of each element chooses between them. Every other value is the
// same in both, and changes with the context and the medium. A style of text is a class.
//
//nolint:maintidx,wrapcheck // Checks stay linear; every error here already names its cause.
package css

import (
	_ "embed"
	"errors"
	"fmt"
	"maps"
	"reflect"
	"regexp"
	"slices"
	"strings"

	"github.com/andreaaazo/monad/armorer/internal/dtcg"
)

const (
	dark  = "dark"
	light = "light"
	root  = ".$root"
)

var (
	// ErrFollows says that a context changes both its colors and what the theme does to them.
	ErrFollows = errors.New("follows the theme with colors of its own")
	// ErrForm says that a token holds a type the sheet cannot write, that a value other than a
	// color follows the theme, that Width, Beside, Capital or Widest is not over zero, or that a
	// Growing length and the widths it grows between are not all in one unit.
	ErrForm = errors.New("a value with no form in the sheet")
	// ErrLost says that the sheet writes nothing for the name in the place of an old one, which
	// would then leave the sheet with no word.
	ErrLost = errors.New("an old name, and the sheet holds no")
	// ErrName says that a path or a context has a name the sheet cannot hold.
	ErrName = errors.New("a name of other than a to z, 0 to 9, and single dots and dashes inside")
	// ErrOld says that a role the sheet itself draws with has an old name: a page that sets the old
	// one would no longer reach what the sheet draws.
	ErrOld = errors.New("the sheet draws with it, so no old name can stand for it")
	// ErrPaper says that paper gives a role a color of its own, changes other roles in one view, or
	// changes none.
	ErrPaper = errors.New("no form for it on paper")
	// ErrProperty says that two paths would be one custom property, and the last would win.
	ErrProperty = errors.New("two paths for one property")
	// ErrScheme says that a theme is not as light or as dark as its name.
	ErrScheme = errors.New("ground and ink of the other color scheme")
	// ErrViews says that the views are not each theme in each context, in each medium the sheet
	// draws, with the same tokens, or that no Width says where a Narrow window ends, or no Beside
	// where a Fitted style leaves its text, or no Narrow window where a Growing length starts.
	ErrViews = errors.New("uneven views")

	//go:embed sheet.css.tmpl
	source string
)

// Sheet says how the tokens become a style sheet. Layer holds its two layers. Theme and Context
// are the modifiers, and give the layers and the attributes their names. Default is the context
// that needs no attribute. Medium is the modifier whose default, Screen, is the page as it is seen,
// and Paper the page as it prints. Narrow is a window under Width, the path of a length that no
// property holds; without Narrow, Screen is every window. Ground and Ink are the paths of the
// tokens that draw a section. Extension is the key of $extensions under which a style of text says
// what the format has no member for. Inner gives, by the path of a style, the CSS properties that
// it takes from the text around it inside another style. Machine is the path of the style of what a
// machine writes, as a command: with no space to break at, it breaks at any letter. Fitted starts
// the path of each style that stands on one line, no taller than the text beside it and no wider
// than its box: Capital is the height of its capitals and Widest the width of its longest text,
// both as parts of its size. Beside is the path of a length that no property holds either: in a
// window under it a Fitted style stands over its text, with its values of a Narrow window, and from
// it beside its text, with those of Screen. Growing is the path of a length that has its value of a
// Narrow window under Beside, and grows from there to the one of Screen, at Width.
type Sheet struct {
	Inner     map[string][]string
	Extension string
	Fitted    string
	Machine   string
	Layer     string
	Theme     string
	Context   string
	Default   string
	Medium    string
	Screen    string
	Narrow    string
	Width     string
	Beside    string
	Growing   string
	Paper     string
	Ground    string
	Ink       string
	Capital   float64
	Widest    float64
}

type (
	declaration struct{ Name, Value string }
	filled      struct {
		Layer, Theme, Context, Ground, Ink, Shrink string

		Roles, Printed []declaration
		Sections       []section
		Blocks         []block
	}
	role struct {
		alias string
		color dtcg.Translucent
	}
	section struct {
		Context string
		Scheme  string
		Roles   []declaration
	}
	themes map[string]view
	view   map[string]role
)

// Write gives the style sheet of every permutation of the three modifiers. A context with colors
// of its own fixes the color scheme, and holds each color that is not the one of the default
// context. A role that paper changes names there the role it takes its color from. A value that is
// no color stands on the root, and again on each section when a context changes it. A style of text
// is one class that holds all of it, but for the ink of the page: there it takes the one around it.
// An old name reads the property in its place wherever that one is written, or is a class beside
// the one in its place.
func (sheet *Sheet) Write(permutations []dtcg.Permutation) ([]byte, error) {
	inUse, old, err := takeOldNames(permutations)
	if err != nil {
		return nil, err
	}

	parts, err := sheet.assemble(inUse)
	if err != nil {
		return nil, err
	}

	content, err := parts.write()
	if err != nil {
		return nil, err
	}

	err = old.check(content)
	if err != nil {
		return nil, err
	}

	old.join(parts)

	return parts.write()
}

func (sheet *Sheet) assemble(permutations []dtcg.Permutation) (*filled, error) {
	media, err := sheet.read(permutations)
	if err != nil {
		return nil, err
	}

	held, err := sheet.hold(permutations, sheet.readValues)
	if err != nil {
		return nil, err
	}

	styles, err := sheet.hold(permutations, sheet.readStyles)
	if err != nil {
		return nil, err
	}

	styles.leaveTheInkAround()

	err = sheet.checkMedia(media)
	if err != nil {
		return nil, err
	}

	blocks, err := sheet.blocks(held, styles)
	if err != nil {
		return nil, err
	}

	contexts := media[sheet.Screen]

	sections, err := sheet.sections(contexts)
	if err != nil {
		return nil, err
	}

	printed, err := printedRoles(contexts, media[sheet.Paper])
	if err != nil {
		return nil, err
	}

	return &filled{
		Layer: sheet.Layer, Theme: sheet.Theme, Context: sheet.Context,
		Ground: property(sheet.Ground), Ink: property(sheet.Ink), Shrink: shrink,
		Roles: contexts[sheet.Default].declarations(), Printed: printed, Sections: sections,
		Blocks: blocks,
	}, nil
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

func (sheet *Sheet) checkMedia(media map[string]map[string]themes) error {
	for _, medium := range sheet.drawn() {
		err := sheet.check(media[medium])
		if err != nil {
			return fmt.Errorf("on %s: %w", medium, err)
		}
	}

	if sheet.Narrow != "" && !reflect.DeepEqual(media[sheet.Narrow], media[sheet.Screen]) {
		return fmt.Errorf("on %s: other contexts or colors than on %s: %w",
			sheet.Narrow, sheet.Screen, ErrViews)
	}

	return nil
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

func (sheet *Sheet) place(input dtcg.Input) error {
	for _, name := range []string{sheet.Theme, sheet.Context, sheet.Medium} {
		if _, given := input[name]; !given || len(input) != 3 {
			return fmt.Errorf(
				"%v: not one %s, one %s and one %s: %w",
				input, sheet.Theme, sheet.Context, sheet.Medium, ErrViews,
			)
		}
	}

	if sheet.Screen == "" || sheet.Screen == sheet.Paper {
		return fmt.Errorf("%s: its default is %q, not a screen: %w",
			sheet.Medium, sheet.Screen, ErrViews)
	}

	if medium := input[sheet.Medium]; !slices.Contains(sheet.drawn(), medium) {
		return fmt.Errorf("%s %s: none of %s: %w",
			sheet.Medium, medium, strings.Join(sheet.drawn(), ", "), ErrViews)
	}

	return checkName(input[sheet.Context])
}

func (sheet *Sheet) read(permutations []dtcg.Permutation) (map[string]map[string]themes, error) {
	media := make(map[string]map[string]themes)
	for _, medium := range sheet.drawn() {
		media[medium] = make(map[string]themes)
	}

	for _, permutation := range permutations {
		err := sheet.place(permutation.Input)
		if err != nil {
			return nil, err
		}

		theme, context := permutation.Input[sheet.Theme], permutation.Input[sheet.Context]
		contexts := media[permutation.Input[sheet.Medium]]

		if contexts[context] == nil {
			contexts[context] = make(themes)
		}

		contexts[context][theme], err = readColors(permutation.Tokens)
		if err != nil {
			return nil, err
		}
	}

	return media, nil
}

func (sheet *Sheet) scheme(shown view) string {
	if shown[property(sheet.Ground)].color.Lightness < shown[property(sheet.Ink)].color.Lightness {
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

		if !maps.EqualFunc(shown[light], shown[dark], sameColor) {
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
		value, other := oklch(shown[light][name].color), oklch(shown[dark][name].color)
		if value != other {
			value = "light-dark(" + value + ", " + other + ")"
		}

		roles = append(roles, declaration{Name: name, Value: value})
	}

	return roles
}

func (shown view) changes(screen view) ([]declaration, error) {
	names := shown.names()
	if !slices.Equal(names, screen.names()) {
		return nil, fmt.Errorf("other tokens than on screen: %w", ErrViews)
	}

	roles := make([]declaration, 0)

	for _, name := range names {
		if shown[name] == screen[name] {
			continue
		}

		origin := property(shown[name].alias)
		if _, found := shown[origin]; !found {
			return nil, fmt.Errorf("%s takes its color from no other role: %w", name, ErrPaper)
		}

		roles = append(roles, declaration{Name: name, Value: "var(" + origin + ")"})
	}

	if len(roles) == 0 {
		return nil, fmt.Errorf("no role changes: %w", ErrPaper)
	}

	return roles, nil
}

func (shown view) names() []string {
	return slices.Sorted(maps.Keys(shown))
}

func checkName(name string) error {
	if !regexp.MustCompile(`^[a-z0-9]+([.-][a-z0-9]+)*$`).MatchString(name) {
		return fmt.Errorf("%s: %w", name, ErrName)
	}

	return nil
}

func checkProperties(tokens []dtcg.Token, paths map[string]string) error {
	for _, token := range tokens {
		name, path := property(token.Path), token.Path
		if token.Deprecated != "" {
			path = token.Alias
		}

		if other, isTaken := paths[name]; isTaken && other != path {
			return fmt.Errorf("%s and %s give %s: %w", other, path, name, ErrProperty)
		}

		paths[name] = path
	}

	return nil
}

func oklch(color dtcg.Translucent) string {
	components := []float64{color.Lightness, color.Chroma, color.Hue}
	numbers := make([]string, 0, len(components))

	for _, component := range components {
		numbers = append(numbers, number(component))
	}

	shown := strings.Join(numbers, " ")
	if color.Alpha != 1 {
		shown += " / " + number(color.Alpha)
	}

	return "oklch(" + shown + ")"
}

func printedRoles(screen, paper map[string]themes) ([]declaration, error) {
	contexts := slices.Sorted(maps.Keys(paper))
	if !slices.Equal(contexts, slices.Sorted(maps.Keys(screen))) {
		return nil, fmt.Errorf("other contexts on paper than on screen: %w", ErrViews)
	}

	printed := make([][]declaration, 0, len(contexts))

	for _, context := range contexts {
		for _, theme := range []string{light, dark} {
			roles, err := paper[context][theme].changes(screen[context][theme])
			if err != nil {
				return nil, fmt.Errorf("%s, %s on paper: %w", context, theme, err)
			}

			printed = append(printed, roles)
			if !slices.Equal(roles, printed[0]) {
				return nil, fmt.Errorf("%s, %s changes other roles: %w", context, theme, ErrPaper)
			}
		}
	}

	return printed[0], nil
}

func property(path string) string {
	return "--" + strings.ReplaceAll(strings.TrimSuffix(path, root), ".", "-")
}

func readColors(tokens []dtcg.Token) (view, error) {
	shown := make(view)

	for _, token := range tokens {
		color, isColor := dtcg.WithAlpha(token.Value)
		if !isColor {
			continue
		}

		path := strings.TrimSuffix(token.Path, root)

		err := checkName(path)
		if err != nil {
			return nil, err
		}

		shown[property(path)] = role{alias: token.Alias, color: color}
	}

	return shown, nil
}

func sameColor(shown, other role) bool {
	return shown.color == other.color
}
