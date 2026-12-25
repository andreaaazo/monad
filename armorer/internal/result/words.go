// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Checks stay linear; every error here already wraps a refusal.
package result

import (
	"cmp"
	"regexp"
	"strings"
	"unicode"
)

const (
	less = "less"
	more = "more"

	comparing = outside + `|than`
	counting  = `|half|all|every|most`
	outside   = `more|less|fewer|better|worse|faster|fastest|slower|slowest|higher|lower|` +
		`greater|twice|double|triple|win|wins|winner|beat|beats|lose|loses|loser`

	edge    = "(^|[^" + inWord + "])((?i)"
	edgeEnd = ")([^" + inWord + "]|$)"
	inWord  = "\\w\u00c0-\u00d6\u00d8-\u00f6\u00f8-\u052f\u1e00-\u1fff\u2010\u2011\u2126-\u212b-"

	spaces = " \u00a0\u1680\u2000-\u200a\u202f\u205f\u3000"
	unseen = "\u0000-\u001f\u007f-\u009f\u00ad\u0300-\u036f\u061c\u115f\u1160\u17b4\u17b5" +
		"\u180b-\u180f\u200b-\u200f\u2028-\u202e\u2060-\u206f\u2800\u3099\u309a\u3164" +
		"\ufe00-\ufe0f\ufeff\uffa0\ufff0-\ufffb\U0001bca0-\U0001bca3\U0001d159" +
		"\U0001d173-\U0001d17a\U000e0000-\U000e0fff"
	seen = "[^" + unseen + spaces + "]"
)

var (
	claimed  = regexp.MustCompile(edge + comparing + counting + edgeEnd)
	compared = regexp.MustCompile(edge + comparing + edgeEnd)
	inShares = regexp.MustCompile("%.|.%|％|" + edge + "per ?cent(age|s)?|pct" + edgeEnd)
	oneLine  = regexp.MustCompile("^" + seen + "([^" + unseen + "]*" + seen + ")?$")
)

// Forms holds the two forms of a phrase: the long one ends a sentence, the short one stands on a
// cover.
type Forms struct {
	Long  string `json:"long"`
	Short string `json:"short"`
}

// Noun is what one run is called, in the singular and in the plural.
type Noun struct {
	Many string `json:"many"`
	One  string `json:"one"`
}

type text struct {
	field string
	words string
}

func (forms *Forms) check(field string) error {
	switch {
	case forms.Long == "":
		return refuse(ErrAbsent, field+"/long", "", addIt)
	case forms.Short == "":
		return refuse(ErrAbsent, field+"/short", "", addIt)
	default:
		return nil
	}
}

func (forms *Forms) texts(field string) []text {
	return []text{
		{field: field + "/long", words: forms.Long}, {field: field + "/short", words: forms.Short},
	}
}

func (noun *Noun) check() error {
	switch {
	case noun.One == "":
		return refuse(ErrAbsent, memberEach+"/one", "", addIt)
	case noun.Many == "":
		return refuse(ErrAbsent, memberEach+"/many", "", addIt)
	default:
		return nil
	}
}

func (result *Result) checkUnit() error {
	switch {
	case inShares.MatchString(result.Unit):
		return refuse(ErrChoice, memberUnit, result.Unit,
			"write % for a share, and what it is a share of in the measure; a share per hour has "+
				"no unit yet")
	case strings.IndexFunc(result.Unit, unicode.IsDigit) == 0:
		return refuse(ErrChoice, memberUnit, result.Unit,
			"write a unit that starts with no figure, since a value stands before it")
	default:
		return nil
	}
}

func (result *Result) checkWords() error {
	err := result.Each.check()

	for index := range result.Conditions {
		err = cmp.Or(err, result.Conditions[index].check(at(memberConditions, index)))
	}

	return cmp.Or(
		err,
		result.checkUnit(),
		refuseTyped(claimed, result.told()),
		refuseTyped(compared, result.nouns()),
	)
}

func (result *Result) nouns() []text {
	nouns := []text{
		{field: memberMeasure, words: result.Measure},
		{field: memberUnit, words: result.Unit},
		{field: memberEach + "/one", words: result.Each.One},
		{field: memberEach + "/many", words: result.Each.Many},
	}

	for _, thing := range result.all() {
		nouns = append(nouns, thing.names()...)
		nouns = append(nouns, text{field: thing.field + "/missing", words: thing.Missing})
	}

	return nouns
}

func (result *Result) told() []text {
	told := make([]text, 0, 2+2*len(result.Conditions))
	told = append(told, text{field: memberPhrase, words: result.Phrase},
		text{field: memberBasis, words: result.Basis})

	for index := range result.Conditions {
		told = append(told, result.Conditions[index].texts(at(memberConditions, index))...)
	}

	return told
}

// Folded gives a text as it is compared: in small letters, with one plain space for any others.
func folded(text string) string {
	return strings.Join(strings.Fields(strings.ToLower(text)), " ")
}

func refuseTyped(words *regexp.Regexp, texts []text) error {
	for _, one := range texts {
		if found := words.FindStringSubmatch(one.words); found != nil {
			return refuse(ErrTyped, one.field, found[2],
				"say what was measured, with no word that compares or counts")
		}
	}

	return nil
}
