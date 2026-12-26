// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Checks stay linear; every error here already wraps a refusal.
package result

import (
	"errors"
	"maps"
	"slices"
	"strings"
)

// The refusals of a title: the result has none for how it ends, or has one of another difference
// than the one that leads.
var (
	ErrOther = errors.New("result: a title of another difference")
	ErrTitle = errors.New("result: no title for how it ends")
)

const titleHolds = memberTitle + "/holds"

// Naming is a name of a thing, where a title says it.
type naming struct {
	name  string
	thing int
}

// Title gives the title for how the result ends, or the measure where it has none. The data chooses
// between its two words.
func (reading *Reading) Title() (string, error) {
	result := reading.Result

	err := reading.checkTitle()
	if err != nil {
		return "", result.named(err)
	}

	switch {
	case result.Title == nil:
		return result.Measure, nil
	case !reading.holds():
		return result.Title.Unclear, nil
	case reading.Verdicts[reading.Lead].Sign == plus:
		return bothWays.ReplaceAllString(result.Title.Holds, "$1"), nil
	default:
		return bothWays.ReplaceAllString(result.Title.Holds, "$2"), nil
	}
}

// CheckTitle wants a title for how the result ends, about the difference that leads.
func (reading *Reading) checkTitle() error {
	title := reading.Result.Title

	switch {
	case reading.Result.Kind == Trend:
		return refuse(ErrTitle, memberKind, string(Trend),
			"a trend has none yet: leave its title out of the page")
	case title == nil:
		return nil
	case !reading.holds() && title.Unclear == "":
		return refuse(ErrTitle, memberTitle+"/unclear", "", addIt+": "+reading.unheld())
	case !reading.holds():
		return nil
	case title.Holds == "":
		return refuse(ErrTitle, titleHolds, "", addIt+": the difference holds")
	default:
	}

	instead := "name " + reading.Groups[reading.Lead+1].Thing.Name + " before the two words, and " +
		"only " + reading.Groups[0].Thing.Name + " after them"

	if other := reading.misplaced(); other != "" {
		return refuse(ErrOther, titleHolds, other, instead)
	}

	if other := reading.comparedFirst(); other != "" {
		return refuse(ErrOther, titleHolds, other,
			instead+": what it is compared with stands there")
	}

	return nil
}

// Unheld says why the title that holds is not the one.
func (reading *Reading) unheld() string {
	if reading.judged() {
		return "the difference does not hold"
	}

	return "nothing is compared"
}

// CheckDenials wants no word that turns round, or multiplies, the two words of a title.
func (result *Result) checkDenials(around string) error {
	if word := denied.FindStringSubmatch(around); word != nil {
		return refuse(ErrTyped, titleHolds, word[2], result.renamed(word[2], leaveItOut+
			", and write what was measured and the two words alone: the data says which way and "+
			"how much"+reworded(word[2], "Without a network, ")))
	}

	return result.checkWithout()
}

// CheckWithout wants what a title does without to be no thing of the result, since it is then said
// of the other one, and to stand apart from the two words, which it would turn round.
func (result *Result) checkWithout() error {
	for _, part := range without.FindAllStringSubmatch(result.Title.Holds, -1) {
		found := strings.TrimSpace(part[2] + part[3])
		if result.nameIn(found) != "" {
			return refuse(ErrTyped, titleHolds, found, result.renamed(part[2], "say it by its "+
				"name of the thing that the difference is of: without one, it is said of the "+
				"other. What else was not there may stand after the two words, with no thing "+
				"beside it"))
		}

		if part[4] != "" {
			return refuse(ErrTyped, titleHolds, found, result.renamed(part[2], "close it with a "+
				`comma before the two words, as "Without AES in the processor, ", or write it `+
				"after them"))
		}
	}

	return nil
}

// Renamed gives what to write in place of a word that a title refuses: another name of the thing,
// where the word stands in the one that the title says.
func (result *Result) renamed(word, instead string) string {
	for _, thing := range result.all() {
		for _, name := range thing.names() {
			words := folded(name.words)
			if standing(words, folded(word)) != nowhere &&
				standing(folded(result.Title.Holds), words) != nowhere {
				return "name the thing by its said or its short, with no such word in it"
			}
		}
	}

	return instead
}

// NameIn gives the first name of a thing that a text holds, or none.
func (result *Result) nameIn(words string) string {
	for _, thing := range result.all() {
		for _, name := range thing.names() {
			if name.words != "" && standing(folded(words), folded(name.words)) != nowhere {
				return name.words
			}
		}
	}

	return ""
}

// ComparedFirst gives a thing that a title compares with before the two words: it is then the one
// that the difference is from, and what follows them is said of another.
func (reading *Reading) comparedFirst() string {
	title := reading.Result.Title.Holds
	before := title[:bothWays.FindStringIndex(title)[0]]

	for _, part := range comparedWith.FindAllStringSubmatch(before, -1) {
		if reading.Result.nameIn(part[3]) != "" {
			return strings.TrimSpace(part[2] + part[3])
		}
	}

	return ""
}

func (reading *Reading) holds() bool {
	return reading.Lead != noVerdict && reading.Verdicts[reading.Lead].Why == Holds
}

// Misplaced gives what a title says out of its place: before the two words stands only the thing
// that the difference is of, and after them only the first one, beside it. A name that those words
// part is not found, as in "disko default is [slower|faster] with LUKS2".
func (reading *Reading) misplaced() string {
	title := reading.Result.Title.Holds
	place := bothWays.FindStringIndex(title)

	if than := compared.FindStringSubmatch(title[:place[0]]); than != nil {
		return than[2]
	}

	before, after := reading.namedIn(title[:place[0]]), reading.namedIn(title[place[1]:])

	for _, one := range before {
		if one.thing != reading.Lead+1 {
			return one.name
		}
	}

	for _, one := range after {
		if one.thing != 0 || len(before) == 0 {
			return one.name
		}
	}

	return ""
}

// NamedIn gives the things that a text names, in its order. The longest name is looked for first,
// since a shorter one can stand in it.
func (reading *Reading) namedIn(text string) []naming {
	names, places := make([]naming, 0), make(map[int]naming)

	for index := range reading.Groups {
		thing := &reading.Groups[index].Thing
		for _, name := range []string{thing.Name, thing.Said, thing.Short} {
			if name != "" {
				names = append(names, naming{name: name, thing: index})
			}
		}
	}

	slices.SortStableFunc(names, func(one, other naming) int {
		return len(folded(other.name)) - len(folded(one.name))
	})

	text = folded(text)

	for _, one := range names {
		name := folded(one.name)
		for place := standing(text, name); place != nowhere; place = standing(text, name) {
			places[place] = one
			text = text[:place] + strings.Repeat(" ", len(name)) + text[place+len(name):]
		}
	}

	named := make([]naming, 0, len(places))
	for _, place := range slices.Sorted(maps.Keys(places)) {
		named = append(named, places[place])
	}

	return named
}
