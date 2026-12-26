// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,maintidx // Test names and fixtures are the specification.
package results

import (
	"encoding/json/v2"
	"fmt"
	"math/big"
	"slices"
	"strings"
	"testing"
	"unicode"
)

type (
	decimal struct{ big.Rat }
	// Given is a result decoded apart from the reader, which the tests never ask what is true.
	given struct {
		slip func(text string) string

		Claims     *givenClaims `json:"claims"`
		Digits     *int         `json:"digits"`
		Each       givenEach    `json:"each"`
		Rule       *givenRule   `json:"rule"`
		Thing      *measured    `json:"thing"`
		Title      *givenTitle  `json:"title"`
		Words      *givenWords  `json:"words"`
		Basis      string       `json:"basis"`
		Better     string       `json:"better"`
		Kind       string       `json:"kind"`
		Measure    string       `json:"measure"`
		Phrase     string       `json:"phrase"`
		Statistic  string       `json:"statistic"`
		Unit       string       `json:"unit"`
		Conditions []givenForm  `json:"conditions"`
		Marks      []any        `json:"marks"`
		Series     []*measured  `json:"series"`
		Things     []*measured  `json:"things"`
	}
	givenClaims struct {
		Series []string `json:"series"`
		Ends   int      `json:"ends"`
		Most   bool     `json:"most"`
	}
	givenEach struct {
		Many string `json:"many"`
		One  string `json:"one"`
	}
	givenForm struct {
		Long  string `json:"long"`
		Short string `json:"short"`
	}
	givenRule struct {
		Least   *decimal `json:"least"`
		Percent *decimal `json:"percent"`
		Apart   bool     `json:"apart"`
	}
	givenTitle struct {
		Holds   string `json:"holds"`
		Unclear string `json:"unclear"`
	}
	givenWords struct {
		When       *givenForm `json:"when"`
		Difference string     `json:"difference"`
		Percent    string     `json:"percent"`
		Verb       string     `json:"verb"`
		Whole      string     `json:"whole"`
		Ways       []string   `json:"ways"`
		Words      []string   `json:"words"`
	}
	measured struct {
		Missing string     `json:"missing"`
		Name    string     `json:"name"`
		Said    string     `json:"said"`
		Short   string     `json:"short"`
		Runs    []*decimal `json:"runs"`
		Code    bool       `json:"code"`
	}
)

func decoded(t *testing.T, whole []byte) *given {
	t.Helper()

	held := new(given)

	err := json.Unmarshal(whole, held)
	if err != nil {
		t.Fatal(err)
	}

	return held
}

// IsLoose finds an accent apart from its letter. Those of Arabic are always so.
func isLoose(letter rune) bool {
	return unicode.In(letter, unicode.Mn) && unicode.In(letter, unicode.Inherited) &&
		(letter < 0x600 || letter > 0x6ff)
}

// LooksLike gives what is seen of a name: no filler, no mark on its own, and one space for many.
func looksLike(name string) string {
	seen := strings.Map(func(letter rune) rune {
		switch {
		case unicode.IsSpace(letter):
			return ' '
		case strings.ContainsRune("\u115f\u1160\u2800\u3164\uffa0", letter),
			unicode.In(letter, unicode.Cc, unicode.Cf, unicode.Co, unicode.Cs),
			!unicode.IsPrint(letter):
			return -1
		default:
			return unicode.ToLower(letter)
		}
	}, name)

	return strings.Join(strings.Fields(seen), " ")
}

// UnmarshalJSON reads a number with no rounding.
func (number *decimal) UnmarshalJSON(content []byte) error {
	err := number.UnmarshalText(content)
	if err != nil {
		return fmt.Errorf("no number: %w", err)
	}

	return nil
}

// Breaks names the rule that a result breaks among those that no schema can say. README.md lists
// them, and each is worked out here again: the reader is right to refuse such a result, and no
// other that the schema takes.
func (whole *given) breaks() string {
	switch {
	case !whole.isNamed():
		return "a name that nobody can tell"
	case !whole.saysUnit():
		return "a phrase with no unit"
	case len(whole.namedIn(strings.Join(whole.phrases(), ";"))) != 0:
		return "a phrase that names a thing"
	case whole.Kind == "pairs" && len(whole.Things[0].Runs) != len(whole.Things[1].Runs):
		return "a pair with a run too many"
	case slices.ContainsFunc(whole.Series, func(one *measured) bool {
		return len(one.Runs) != len(whole.Marks)
	}):
		return "a series with a value too few"
	case !whole.hasEnds():
		return "a claim of values that are not there"
	case whole.isWithoutAThing():
		return "a title without a thing"
	default:
		return ""
	}
}

// ClausesOf gives the parts of a title between its commas and its two words, as they are seen: a
// comma before "or" and before "and" parts nothing.
func clausesOf(title string) []string {
	title = strings.NewReplacer(", or ", " or ", ", and ", " and ").Replace(looksLike(title))

	return strings.FieldsFunc(title, func(letter rune) bool {
		return letter == ',' || letter == '['
	})
}

// HasEnds says whether each series that the claims compare is there, with enough values for two
// ends that share none.
func (whole *given) hasEnds() bool {
	if whole.Claims == nil {
		return true
	}

	found := 0

	for _, one := range whole.Series {
		isClaimed := slices.Contains(whole.Claims.Series, one.Name)
		if isClaimed {
			found++
		}

		if (isClaimed || whole.Claims.Most) && len(one.values()) < 2*whole.Claims.Ends {
			return false
		}
	}

	return found == len(whole.Claims.Series)
}

// IsNamed says whether a person who looks at the names can tell each thing from the others.
func (whole *given) isNamed() bool {
	owners := make(map[string]int)

	for index, thing := range slices.Concat(whole.Things, whole.Series) {
		for _, name := range []string{thing.Name, thing.Said, thing.Short} {
			looks := looksLike(name)
			owner, taken := owners[looks]
			owners[looks] = index

			isTaken := taken && owner != index
			if name != "" && (looks == "" || isTaken || strings.ContainsFunc(name, isLoose)) {
				return false
			}
		}
	}

	return true
}

// IsWithoutAThing says whether a title says what is done without a thing of the result, in one of
// its clauses: that is said of the other one.
func (whole *given) isWithoutAThing() bool {
	if whole.Title == nil {
		return false
	}

	for _, part := range clausesOf(whole.Title.Holds) {
		_, after, is := strings.Cut(" "+part+" ", " without ")
		if is && len(whole.namedIn(after)) != 0 {
			return true
		}
	}

	return false
}

// Phrases gives each text that a sentence takes in after a difference, as it is typed around the
// places that the reading fills.
func (whole *given) phrases() []string {
	phrases := []string{whole.Phrase}
	if whole.Words != nil {
		phrases = append(phrases,
			whole.Words.Difference, whole.Words.Percent, whole.Words.Whole)
	}

	for index, phrase := range phrases {
		phrases[index] = strings.NewReplacer("{word}", "", "{unit}", "").Replace(phrase)
	}

	return phrases
}

// SaysUnit says whether the phrases say what is counted: with the place of the unit, or with the
// unit in each, as a word. Of a unit that starts with per, the last one says it.
func (whole *given) saysUnit() bool {
	if whole.Words == nil || strings.Contains(whole.Words.Difference, "{unit}") {
		return true
	}

	phrases := []string{whole.Words.Whole}
	if !strings.HasPrefix(whole.Unit, "per ") {
		phrases = append(phrases, whole.Words.Difference, whole.Words.Percent)
	}

	return !slices.ContainsFunc(phrases, func(phrase string) bool {
		return !strings.Contains(" "+phrase+" ", " "+whole.Unit+" ")
	})
}

// Values gives what was measured: a mark of a series may have none.
func (one *measured) values() []*big.Rat {
	all := make([]*big.Rat, 0, len(one.Runs))

	for _, run := range one.Runs {
		if run != nil {
			all = append(all, &run.Rat)
		}
	}

	return all
}
