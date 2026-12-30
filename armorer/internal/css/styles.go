// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Checks stay linear; every error here already names its cause.
package css

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"maps"
	"math"
	"regexp"
	"slices"
	"strings"

	"github.com/andreaaazo/monad/armorer/internal/dtcg"
)

const (
	around    = "inherit"
	balance   = "balance"
	fontSize  = "font-size"
	millionth = 1e6
	none      = "none"
	pretty    = "pretty"
	shrink    = "shrink per-line-all"
	usual     = "normal"
	wrapStyle = "text-wrap-style"
)

type (
	aspect struct {
		forms    map[string]string
		property string
		asked    string
	}
	aspects struct {
		Figures   string `json:"figures"`
		Ink       string `json:"ink"`
		Ligatures string `json:"ligatures"`
		Trim      string `json:"trim"`
		Wrap      string `json:"wrap"`
	}
)

func (sheet *Sheet) breakOf(path string) string {
	if path == sheet.Machine {
		return "anywhere"
	}

	return "break-word"
}

func (sheet *Sheet) fit(parts values, path, medium string) error {
	if !sheet.isFitted(class(path)) {
		return nil
	}

	if sheet.Capital <= 0 || sheet.Widest <= 0 {
		return fmt.Errorf("the capitals of %s or the width of %s is %w",
			number(sheet.Capital), number(sheet.Widest), ErrForm)
	}

	parts["text-fit"], parts["text-wrap-mode"] = shrink, "nowrap"

	tall := map[string]string{
		sheet.Screen: "100cqh - 1lh + 1cap",
		sheet.Narrow: "1lh + 1cap",
	}[medium]
	if tall != "" {
		parts[fontSize] = fmt.Sprintf("clamp(1em, (%s) / %s, %s)",
			tall, number(sheet.Capital), parts[fontSize])
	}

	return nil
}

func (sheet *Sheet) innerRules(styles values) []rule {
	classes := make([]string, 0, len(styles))

	for name := range styles {
		selector, _, _ := strings.Cut(name, " ")
		classes = append(classes, selector)
	}

	slices.Sort(classes)
	classes = slices.Compact(classes)

	rules := make([]rule, 0, len(sheet.Inner))

	for _, path := range slices.Sorted(maps.Keys(sheet.Inner)) {
		others := slices.DeleteFunc(slices.Clone(classes), func(selector string) bool {
			return selector == class(path)
		})
		own := rule{Selector: ":is(" + strings.Join(others, ", ") + ") " + class(path)}

		for _, name := range slices.Sorted(slices.Values(sheet.Inner[path])) {
			own.Values = append(own.Values, declaration{Name: name, Value: around})
		}

		rules = append(rules, own)
	}

	return rules
}

func (sheet *Sheet) readAspects(
	extensions jsontext.Value, tokens []dtcg.Token,
) (*aspects, error) {
	held := make(map[string]*aspects)

	if len(extensions) > 0 {
		err := json.Unmarshal(extensions, &held, json.RejectUnknownMembers(true))
		if err != nil {
			return nil, fmt.Errorf("%w: %w", ErrForm, err)
		}
	}

	asked := held[sheet.Extension]
	if asked == nil {
		asked = new(aspects)
	}

	if !slices.ContainsFunc(tokens, func(token dtcg.Token) bool {
		_, isColor := token.Value.(dtcg.Color)

		return isColor && strings.TrimSuffix(token.Path, root) == asked.Ink
	}) {
		return nil, fmt.Errorf("the ink %q is %w", asked.Ink, ErrForm)
	}

	return asked, nil
}

func (sheet *Sheet) readStyle(
	text *dtcg.Typography, extensions jsontext.Value, tokens []dtcg.Token,
) (values, error) {
	asked, err := sheet.readAspects(extensions, tokens)
	if err != nil {
		return nil, err
	}

	family, size, spacing := families(text.FontFamily), text.FontSize, text.LetterSpacing

	if family == "" {
		return nil, fmt.Errorf("the family %q is %w", text.FontFamily, ErrForm)
	}

	if size.Value <= 0 || text.LineHeight <= 0 || size.Unit != spacing.Unit {
		return nil, fmt.Errorf("the size %s, the spacing %s or the line %s is %w",
			length(size), length(spacing), number(text.LineHeight), ErrForm)
	}

	shown := values{
		"color":          "var(" + property(asked.Ink) + ")",
		"font-family":    family,
		fontSize:         length(size),
		"font-style":     usual,
		"font-weight":    number(float64(text.FontWeight)),
		"letter-spacing": number(math.Round(spacing.Value/size.Value*millionth)/millionth) + "em",
		"line-height":    number(text.LineHeight),
	}

	if asked.Ink == sheet.Ink {
		shown["color"] = around
	}

	for _, own := range asked.list() {
		form, isKnown := own.forms[own.asked]
		if !isKnown {
			return nil, fmt.Errorf("the %s of %q is %w", own.property, own.asked, ErrForm)
		}

		shown[own.property] = form
	}

	return shown, nil
}

func (sheet *Sheet) isFitted(selector string) bool {
	return sheet.Fitted != "" && strings.HasPrefix(selector, class(sheet.Fitted))
}

func (sheet *Sheet) limit(written []rule, medium string) {
	for index := range written {
		if sheet.isFitted(written[index].Selector) {
			written[index].Limits = sheet.limits(written[index].Values, medium)
		}
	}
}

func (sheet *Sheet) limits(parts []declaration, medium string) []declaration {
	var limits []declaration

	for _, value := range parts {
		switch {
		case value.Name == fontSize && medium != sheet.Paper:
			value.Value = "min(" + value.Value + ", 100cqi / " + number(sheet.Widest) + ")"
			limits = append(limits, value)
		case value.Name == "text-wrap-mode":
			limits = append(limits, declaration{Name: value.Name, Value: "wrap"})
		default:
		}
	}

	return limits
}

func (sheet *Sheet) readStyles(tokens []dtcg.Token, medium string) (values, error) {
	shown := make(values)

	for _, token := range tokens {
		text, isStyle := token.Value.(dtcg.Typography)
		if !isStyle {
			continue
		}

		path := strings.TrimSuffix(token.Path, root)

		err := checkName(path)
		if err != nil {
			return nil, err
		}

		parts, err := sheet.readStyle(&text, token.Extensions, tokens)
		if err == nil {
			err = sheet.fit(parts, path, medium)
		}

		if err != nil {
			return nil, fmt.Errorf("in %s: %w", path, err)
		}

		parts["overflow-wrap"] = sheet.breakOf(path)
		shown.add(class(path), parts)
	}

	return shown, nil
}

func (sheet *Sheet) styleRules(styles media, medium string) []rule {
	written := make([]rule, 0)

	for _, shared := range sheet.rules(styles, medium) {
		if shared.Selector == page {
			shared.Selector = ""
		}

		for _, value := range shared.Values {
			selector, name, _ := strings.Cut(value.Name, " ")
			last := len(written) - 1

			if last < 0 || written[last].Selector != selector ||
				written[last].Within != shared.Selector {
				written = append(written, rule{Within: shared.Selector, Selector: selector})
				last++
			}

			own := declaration{Name: name, Value: value.Value}
			written[last].Values = append(written[last].Values, own)
		}
	}

	sheet.limit(written, medium)

	if medium == sheet.Screen {
		written = append(written, sheet.innerRules(styles[medium][sheet.Default])...)
	}

	return written
}

func (asked *aspects) list() []aspect {
	return []aspect{
		{
			property: "font-variant-ligatures", asked: asked.Ligatures,
			forms: map[string]string{"": usual, none: none},
		},
		{
			property: "font-variant-numeric", asked: asked.Figures,
			forms: map[string]string{
				"": usual, "proportional": "proportional-nums", "tabular": "tabular-nums",
			},
		},
		{
			property: "text-box", asked: asked.Trim,
			forms: map[string]string{"": usual, "cap alphabetic": "trim-both cap alphabetic"},
		},
		{
			property: wrapStyle, asked: asked.Wrap,
			forms: map[string]string{"": "auto", balance: balance, pretty: pretty},
		},
	}
}

func (shown values) add(selector string, parts values) {
	for name, value := range parts {
		shown[selector+" "+name] = value
	}
}

func (held media) leaveTheInkAround() {
	views := make([]values, 0)
	for _, contexts := range held {
		views = slices.AppendSeq(views, maps.Values(contexts))
	}

	own := make(map[string]bool)

	for _, shown := range views {
		for name, value := range shown {
			own[name] = own[name] || value != around
		}
	}

	for _, shown := range views {
		maps.DeleteFunc(shown, func(name, _ string) bool { return !own[name] })
	}
}

func class(path string) string {
	return "." + strings.TrimPrefix(property(path), "--")
}

func families(names dtcg.FontFamily) string {
	plain := regexp.MustCompile(`^[A-Za-z0-9]+([ -][A-Za-z0-9]+)*$`)
	written := make([]string, 0, len(names))

	for _, name := range names {
		if !plain.MatchString(name) {
			return ""
		}

		if !slices.Contains([]string{"monospace", "sans-serif", "serif"}, name) {
			name = `"` + name + `"`
		}

		written = append(written, name)
	}

	return strings.Join(written, ", ")
}
