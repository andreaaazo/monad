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

type (
	block struct {
		Query string
		Rules []rule
	}
	media map[string]map[string]values
	rule  struct {
		Selector string
		Values   []declaration
	}
	values map[string]string
)

func (sheet *Sheet) blocks(held media) ([]block, error) {
	err := held.compare(sheet.Screen, sheet.Default)
	if err != nil {
		return nil, err
	}

	width, err := sheet.takeWidth(held)
	if err != nil {
		return nil, err
	}

	blocks := make([]block, 0, len(held))

	for _, medium := range sheet.drawn() {
		changed := held.changed(medium, sheet.Screen)
		if len(changed) == 0 {
			continue
		}

		if medium == sheet.Narrow && sheet.Width == "" {
			return nil, fmt.Errorf("on %s: %s is not as on %s, and no width gives it a rule: %w",
				medium, changed[0], sheet.Screen, ErrViews)
		}

		query := ""

		switch medium {
		case sheet.Narrow:
			query = "@media screen and (width < " + width + ")"
		case sheet.Paper:
			query = "@media print"
		default:
		}

		blocks = append(blocks, block{Query: query, Rules: sheet.rules(held, medium, changed)})
	}

	return blocks, nil
}

func (sheet *Sheet) drawn() []string {
	if sheet.Narrow == "" {
		return []string{sheet.Screen, sheet.Paper}
	}

	return []string{sheet.Screen, sheet.Narrow, sheet.Paper}
}

func (sheet *Sheet) hold(permutations []dtcg.Permutation) (media, error) {
	held := make(media)

	for _, permutation := range permutations {
		shown, err := sheet.readValues(permutation.Tokens)
		if err != nil {
			return nil, err
		}

		medium, context := permutation.Input[sheet.Medium], permutation.Input[sheet.Context]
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

func (sheet *Sheet) readValues(tokens []dtcg.Token) (values, error) {
	shown := make(values)

	for _, token := range tokens {
		if _, isColor := token.Value.(dtcg.Color); isColor {
			continue
		}

		path := strings.TrimSuffix(token.Path, root)

		err := checkName(path)
		if err != nil {
			return nil, err
		}

		name := property(path)
		shown[name] = text(token.Value)

		if shown[name] == "" || name == property(sheet.Width) && !isWidth(token.Value) {
			return nil, fmt.Errorf("%s holds %w", path, ErrForm)
		}
	}

	return shown, nil
}

func (sheet *Sheet) rules(held media, medium string, changed []string) []rule {
	base := held[medium][sheet.Default]
	rules := []rule{{Selector: ":root", Values: base.declarations(changed)}}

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

func (sheet *Sheet) takeWidth(held media) (string, error) {
	if sheet.Narrow == "" || sheet.Width == "" {
		return "", nil
	}

	name := property(sheet.Width)
	width := held[sheet.Screen][sheet.Default][name]

	for _, medium := range slices.Sorted(maps.Keys(held)) {
		for _, context := range slices.Sorted(maps.Keys(held[medium])) {
			shown := held[medium][context]
			if shown[name] == "" || shown[name] != width {
				return "", fmt.Errorf("on %s: %s: not one %s for %s: %w",
					medium, context, sheet.Width, sheet.Narrow, ErrViews)
			}

			delete(shown, name)
		}
	}

	return width, nil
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

func text(value dtcg.Value) string {
	//nolint:exhaustive // The rest is refused by name, and nobody makes a pointer to one.
	switch value := value.(type) {
	case dtcg.Dimension:
		return strconv.FormatFloat(value.Value, 'f', -1, 64) + string(value.Unit)
	case dtcg.StrokeStyle:
		return string(value)
	default:
		return ""
	}
}
