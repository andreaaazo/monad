// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Checks stay linear; every error here already names its cause.
package css

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/andreaaazo/monad/armorer/internal/dtcg"
)

const page = ":root"

type (
	block struct {
		Query string
		Rules []rule
	}
	media map[string]map[string]values
	rule  struct {
		Within   string
		Selector string
		Values   []declaration
		Limits   []declaration
	}
	step struct {
		Medium string
		Path   string
		Length string
	}
	values map[string]string
)

func (sheet *Sheet) blocks(held, styles media) ([]block, error) {
	for _, shown := range []media{held, styles} {
		err := shown.compare(sheet.Screen, sheet.Default)
		if err != nil {
			return nil, err
		}
	}

	widths, err := sheet.takeWidths(held)
	if err != nil {
		return nil, err
	}

	beside := under(widths[sheet.Beside])
	queries := map[string]string{
		sheet.Narrow: under(widths[sheet.Width]), sheet.Paper: "@media print",
	}
	blocks := make([]block, 0, 2*len(held))

	for _, medium := range sheet.drawn() {
		rules := append(sheet.rules(held, medium), sheet.styleRules(styles, medium)...)

		var fitted []rule

		if medium == sheet.Narrow {
			fitted = slices.DeleteFunc(slices.Clone(rules), func(own rule) bool {
				return !sheet.isFitted(own.Selector)
			})
			rules = slices.DeleteFunc(rules, func(own rule) bool {
				return sheet.isFitted(own.Selector)
			})
		}

		blocks = append(blocks,
			block{Query: queries[medium], Rules: rules}, block{Query: beside, Rules: fitted})
	}

	if len(styles[sheet.Screen][sheet.Default]) > 0 {
		blocks = append(blocks, block{Rules: []rule{{
			Selector: ":is(:read-write, textarea)",
			Values:   []declaration{{Name: wrapStyle, Value: "stable"}},
		}}})
	}

	return slices.DeleteFunc(blocks, func(own block) bool { return len(own.Rules) == 0 }), nil
}

func (sheet *Sheet) drawn() []string {
	if sheet.Narrow == "" {
		return []string{sheet.Screen, sheet.Paper}
	}

	return []string{sheet.Screen, sheet.Narrow, sheet.Paper}
}

func (sheet *Sheet) grow(held media, from, until string) error {
	if sheet.Growing == "" {
		return nil
	}

	if sheet.Narrow == "" {
		return fmt.Errorf("%s has no narrow window to grow from: %w", sheet.Growing, ErrViews)
	}

	name := property(sheet.Growing)

	for _, context := range slices.Sorted(maps.Keys(held[sheet.Narrow])) {
		shown := held[sheet.Narrow][context]

		slope, err := slopeOf(
			step{sheet.Screen, sheet.Growing, held[sheet.Screen][context][name]},
			step{sheet.Narrow, sheet.Growing, shown[name]},
			step{sheet.Screen, sheet.Width, until},
			step{sheet.Screen, sheet.Beside, from},
		)
		if err != nil {
			return fmt.Errorf("%s: %s grows by %w", context, sheet.Growing, err)
		}

		shown[name] = fmt.Sprintf(
			"max(%[1]s, %[1]s + (100vw - %[2]s) * %[3]s)", shown[name], from, slope,
		)
	}

	return nil
}

func (sheet *Sheet) hold(
	permutations []dtcg.Permutation,
	read func(tokens []dtcg.Token, medium string) (values, error),
) (media, error) {
	held := make(media)

	for _, permutation := range permutations {
		medium, context := permutation.Input[sheet.Medium], permutation.Input[sheet.Context]

		shown, err := read(permutation.Tokens, medium)
		if err != nil {
			return nil, err
		}

		if held[medium] == nil {
			held[medium] = make(map[string]values)
		}

		other, found := held[medium][context]
		name := shown.first(other, func(value, before string) bool { return value != before })

		if found && name != "" {
			return nil, fmt.Errorf("on %s: %s: the %s changes %s, %w",
				medium, context, sheet.Theme, name, ErrForm)
		}

		held[medium][context] = shown
	}

	return held, nil
}

func (sheet *Sheet) readValues(tokens []dtcg.Token, _ string) (values, error) {
	shown := make(values)

	for _, token := range tokens {
		//nolint:exhaustive // The three that have a form of their own; the rest is read below.
		switch token.Value.(type) {
		case dtcg.Color, dtcg.Translucent, dtcg.Typography:
			continue
		default:
		}

		path := strings.TrimSuffix(token.Path, root)

		err := checkName(path)
		if err != nil {
			return nil, err
		}

		name := property(path)
		shown[name] = text(token.Value)

		isBound := name == property(sheet.Width) || name == property(sheet.Beside)
		if shown[name] == "" || isBound && !isWidth(token.Value) {
			return nil, fmt.Errorf("%s holds %w", path, ErrForm)
		}
	}

	return shown, nil
}

func (sheet *Sheet) rules(held media, medium string) []rule {
	changed := held.changed(medium, sheet.Screen)
	if len(changed) == 0 {
		return nil
	}

	base := held[medium][sheet.Default]
	rules := []rule{{Selector: page, Values: base.declarations(changed)}}

	placed := slices.DeleteFunc(changed, func(name string) bool {
		return !held.isPlaced(name, sheet.Default)
	})
	if len(placed) == 0 {
		return rules
	}

	section := "[data-" + sheet.Context
	rules = append(rules, rule{Selector: section + "]", Values: base.declarations(placed)})

	for _, context := range slices.Sorted(maps.Keys(held[medium])) {
		own := slices.DeleteFunc(
			held[medium][context].declarations(placed),
			func(value declaration) bool { return base[value.Name] == value.Value },
		)
		if len(own) > 0 {
			rules = append(rules, rule{Selector: section + `="` + context + `"]`, Values: own})
		}
	}

	return rules
}

func (sheet *Sheet) takeWidth(held media, path string) (string, error) {
	if sheet.Narrow == "" {
		return "", nil
	}

	name := property(path)
	width := held[sheet.Screen][sheet.Default][name]

	for _, medium := range slices.Sorted(maps.Keys(held)) {
		for _, context := range slices.Sorted(maps.Keys(held[medium])) {
			shown := held[medium][context]
			if shown[name] == "" || shown[name] != width {
				return "", fmt.Errorf("on %s: %s: not one %q for %s: %w",
					medium, context, path, sheet.Narrow, ErrViews)
			}

			delete(shown, name)
		}
	}

	return width, nil
}

func (sheet *Sheet) takeWidths(held media) (map[string]string, error) {
	widths, names := make(map[string]string), []string{sheet.Width}
	if sheet.Fitted != "" || sheet.Growing != "" {
		names = append(names, sheet.Beside)
	}

	for _, name := range names {
		width, err := sheet.takeWidth(held, name)
		if err != nil {
			return nil, err
		}

		widths[name] = width
	}

	return widths, sheet.grow(held, widths[sheet.Beside], widths[sheet.Width])
}

func (held media) changed(medium, screen string) []string {
	names := make(map[string]bool)

	for context, shown := range held[medium] {
		for name, value := range shown {
			if medium == screen || held[screen][context][name] != value {
				names[name] = true
			}
		}
	}

	return slices.Sorted(maps.Keys(names))
}

func (held media) compare(screen, base string) error {
	for _, medium := range slices.Sorted(maps.Keys(held)) {
		for _, context := range slices.Sorted(maps.Keys(held[medium])) {
			name := held[medium][context].first(held[screen][base], func(value, other string) bool {
				return value == "" || other == ""
			})
			if name != "" {
				return fmt.Errorf("on %s: %s: %s, not in both this view and %s on %s: %w",
					medium, context, name, base, screen, ErrViews)
			}
		}
	}

	return nil
}

func (held media) isPlaced(name, base string) bool {
	for _, contexts := range held {
		for _, shown := range contexts {
			if shown[name] != contexts[base][name] {
				return true
			}
		}
	}

	return false
}

func (shown values) declarations(names []string) []declaration {
	written := make([]declaration, 0, len(names))
	for _, name := range names {
		written = append(written, declaration{Name: name, Value: shown[name]})
	}

	return written
}

func (shown values) first(other values, isFault func(value, other string) bool) string {
	both := maps.Clone(shown)
	maps.Copy(both, other)

	for _, name := range slices.Sorted(maps.Keys(both)) {
		if isFault(shown[name], other[name]) {
			return name
		}
	}

	return ""
}

func isWidth(value dtcg.Value) bool {
	length, isLength := value.(dtcg.Dimension)

	return isLength && length.Value > 0
}

func length(value dtcg.Dimension) string {
	return number(value.Value) + string(value.Unit)
}

func number(value float64) string {
	return strconv.FormatFloat(value, 'f', -1, 64)
}

func slopeOf(steps ...step) (string, error) {
	counts := make([]any, 0, len(steps))

	for _, own := range steps {
		count, isRelative := strings.CutSuffix(own.Length, string(dtcg.Rem))
		if !isRelative {
			return "", fmt.Errorf("%s on %s, %q, not in %s: %w",
				own.Path, own.Medium, own.Length, dtcg.Rem, ErrForm)
		}

		counts = append(counts, count)
	}

	return fmt.Sprintf("(%s - %s) / (%s - %s)", counts...), nil
}

func text(value dtcg.Value) string {
	//nolint:exhaustive // The rest is refused by name, and nobody makes a pointer to one.
	switch value := value.(type) {
	case dtcg.Dimension:
		return length(value)
	case dtcg.StrokeStyle:
		return string(value)
	default:
		return ""
	}
}

func under(width string) string {
	return "@media screen and (width < " + width + ")"
}
