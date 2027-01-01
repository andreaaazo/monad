// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // The offer stays explicit; group names the field.
package interview

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/andreaaazo/monad/monados/installer/program/internal/schema"
)

const (
	askEach = "ask me each"

	choicesFormat = "\nother machines of %v\nThis one can have at once what another one has." +
		" Each can change later with no reinstall.\n"
	likelyFormat = "Enter alone: %s, as on another machine of the same person.\n"
	othersFormat = "Others of theirs have: %s.\n"
)

// Choice is what a machine of a person has, by the path of the question that asks it.
type Choice struct {
	Answers map[string]string `json:"answers"`
	Battery bool              `json:"battery"`
}

// Choices is what the machines of each person have, by the name of the person.
type Choices map[string][]Choice

func (interview *Interview) offer(
	ctx context.Context, host *schema.Field, answers map[string]any,
) error {
	sets := interview.fullest(host, answers)
	if len(sets) == 0 {
		return nil
	}
	if len(sets[0]) == 1 {
		interview.likely, interview.rest = sets[0], sets[1:]

		return nil
	}

	options := make([]string, 0, len(sets)+1)
	for _, set := range sets {
		options = append(options, words(set, schema.Role(answers)))
	}
	chosen, askErr := interview.person.Choose(
		ctx, fmt.Sprintf(choicesFormat, answers[userField]), append(options, askEach),
	)
	if askErr != nil {
		return askErr
	}
	if chosen < len(sets) {
		interview.given = sets[chosen]
	}

	return nil
}

func (interview *Interview) fullest(
	host *schema.Field, answers map[string]any,
) []map[string]string {
	var alike, unlike, fullest []map[string]string
	most := 1
	for _, choice := range interview.others.Chosen[fmt.Sprint(answers[userField])] {
		set := interview.lacking(host, answers, choice.Answers)
		most = max(most, len(set))
		if choice.Battery == interview.facts.Battery {
			alike = append(alike, set)
		} else {
			unlike = append(unlike, set)
		}
	}

	for _, set := range slices.Concat(alike, unlike) {
		isSame := func(other map[string]string) bool { return maps.Equal(set, other) }
		if len(set) == most && !slices.ContainsFunc(fullest, isSame) {
			fullest = append(fullest, set)
		}
	}

	return fullest
}

func (interview *Interview) lacking(
	host *schema.Field, answers map[string]any, set map[string]string,
) map[string]string {
	lacking := make(map[string]string, len(set))
	for path, value := range set {
		field := unanswered(host, answers, path)
		if field == nil {
			continue
		}
		if !interview.knows(field, path, value) {
			return nil
		}
		lacking[path] = value
	}

	return lacking
}

func (interview *Interview) knows(field *schema.Field, path, value string) bool {
	if field.Kind == schema.Choice {
		return slices.Contains(field.Values, value)
	}

	asked := &question{field: field, name: path[strings.LastIndex(path, ".")+1:], path: path}
	pattern, patternErr := patternOf(asked)

	return field.Kind == schema.Text && patternErr == nil &&
		interview.refuse(asked, pattern, value) == nil
}

// unlike says what the machines of the person have that Enter alone does not take.
func (interview *Interview) unlike(path string) string {
	var values []string
	for _, set := range interview.rest {
		if value, isKnown := set[path]; isKnown {
			values = append(values, value)
		}
	}
	if len(values) == 0 {
		return ""
	}

	return fmt.Sprintf(othersFormat, strings.Join(values, ", "))
}

func unanswered(field *schema.Field, answers map[string]any, path string) *schema.Field {
	name, rest, isInside := strings.Cut(path, ".")
	value, known := answers[name]
	inside, isGroup := value.(map[string]any)
	next := field.Fields[name]
	switch {
	case next == nil, known && (!isInside || !isGroup), !known && field.Kind == schema.Variant:
		return nil
	case isInside:
		return unanswered(next, inside, rest)
	default:
		return next
	}
}

func words(set map[string]string, role string) string {
	said := make([]string, 0, len(set))
	for _, path := range slices.Sorted(maps.Keys(set)) {
		name := strings.TrimPrefix(path, roleField+"."+role+".")
		said = append(said, name+" "+set[path])
	}

	return strings.Join(said, ", ")
}
