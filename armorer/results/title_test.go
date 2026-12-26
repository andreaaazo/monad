// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,maintidx // Test names and fixtures are the specification.
package results

import (
	"errors"
	"regexp"
	"slices"
	"strings"

	"github.com/andreaaazo/monad/armorer/internal/result"
)

var (
	comparedByHand = regexp.MustCompile(`(?i)\b(more|less|fewer|better|worse|(fast|slow)e(r|st)|` +
		`higher|lower|greater|twice|double|triple|wins?|winner|beats?|loses?|loser|worst|` +
		`(b|high|low)est)\b`)
	deniedByHand = regexp.MustCompile(
		`(?i)\b(no|not|never|hardly|times|rather than|a third|percent|fails? to|` +
			`stop(s|ped) being)\b|` +
			`n['ʼ´]t\b|fold\b`,
	)
	twoWords = regexp.MustCompile(`\[[^\]]*\]`)
	oneWord  = regexp.MustCompile(`^([\p{L}\p{N}\x{2010}\x{2011}-]+|(?s:.))`)
)

// Titled reads the title for how the result ends, or wants the refusal of one that is not there, or
// that speaks of another difference.
func (whole *given) titled(reading *result.Reading, tally *counts) *scan {
	title, err := reading.Title()
	facts := whole.facts()
	place := lead(facts)
	text, holds := whole.reads(facts, title), facts[place].why == result.Holds

	refused := func(why string, refusal error) *scan {
		tally.add(why)
		text.says(errors.Is(err, refusal), "%s: %v", why, err)

		return text
	}

	switch {
	case whole.Kind == "trend":
		return refused("a title of a trend", result.ErrTitle)
	case whole.Title == nil:
		text.wants(whole.Measure)
	case holds && whole.Title.Holds == "" || !holds && whole.Title.Unclear == "":
		return refused("no title for how it ends", result.ErrTitle)
	case !holds:
		text.wants(whole.Title.Unclear)
	case whole.speaksOfAnother(place):
		text.says(whole.sendsTo(place, err), "another way out: %v", err)

		return refused("a title of another difference", result.ErrOther)
	default:
		tally.add("a title that holds")
		text.chosen(facts[place].way > 0)
	}

	text.says(err == nil, "refused: %v", err)
	text.ends()

	return text
}

// Chosen reads a title that holds: what was typed, and between it a word that is true of values
// that rise, or fall, in the unit. Nothing that was typed compares.
func (text *scan) chosen(rises bool) {
	before, after := text.typed()
	text.wants(before)

	word, is := strings.CutSuffix(text.rest, after)
	text.says(is, "another end")
	text.says(text.isSo(strings.ToLower(word), rises), "it is not %q", word)
	text.says(!comparedByHand.MatchString(before+";"+after), "a comparison typed by hand")
	text.says(!deniedByHand.MatchString(before+";"+after), "it denies its two words, or multiplies")
	text.says(!strings.Contains(before[strings.LastIndex(before, ",")+1:], "Without "),
		"without what, and it goes on to the two words")

	around := strings.ToLower(before + ";" + after)
	text.says(!ofTimes.MatchString(around) || lasts(text.Unit), "a time in %s", text.Unit)
	text.says(!ofSpeeds.MatchString(around) || runs(text.Unit), "a speed in %s", text.Unit)

	text.rest = ""
}

// IsSo says whether a word is true of values that rise, or that fall, in the unit: a time that
// rises is longer, and slower; a rate that rises is faster.
func (whole *given) isSo(word string, rises bool) bool {
	rising := []string{"more", "higher", "larger", "grew", "high"}
	falling := []string{"less", "fewer", "lower", "smaller", "shrank", "low"}

	switch {
	case lasts(whole.Unit):
		rising = append(rising, "longer", "later", "slower", "long")
		falling = append(falling, "shorter", "sooner", "at once", "faster", "short")
	case runs(whole.Unit):
		rising = append(rising, "faster", "fast")
		falling = append(falling, "slower", "slow")
	default:
		rising, falling = append(rising, "long"), append(falling, "short")
	}

	switch whole.Better {
	case "more":
		rising, falling = append(rising, "better"), append(falling, "worse")
	case "less":
		rising, falling = append(rising, "worse"), append(falling, "better")
	default:
	}

	return rises && slices.Contains(rising, word) || !rises && slices.Contains(falling, word)
}

// ComparesFirst says whether a title compares with a thing before its two words, in one of its
// clauses: what follows is then said of the other.
func (whole *given) comparesFirst(before string) bool {
	for _, clause := range clausesOf(before) {
		for _, word := range []string{" compared with ", " compared to ", " unlike ", " versus "} {
			_, beside, is := strings.Cut(" "+clause, word)
			if is && len(whole.namedIn(beside)) != 0 {
				return true
			}
		}
	}

	return false
}

// LongestFirst gives the thing whose name stands whole at the start of a text, the longest if two
// do, and how long it is: none is no thing.
func (whole *given) longestFirst(text string) (thing, size int) {
	for index, one := range slices.Concat(whole.Things, whole.Series, whole.alone()) {
		for _, name := range []string{one.Name, one.Said, one.Short} {
			if looks := looksLike(name); len(looks) > size && standsFirst(text, looks) {
				thing, size = index, len(looks)
			}
		}
	}

	return thing, size
}

// Alone gives the one thing of an outcome.
func (whole *given) alone() []*measured {
	if whole.Thing == nil {
		return nil
	}

	return []*measured{whole.Thing}
}

// NamedIn gives the things that a text names, from the left, word after word.
func (whole *given) namedIn(text string) []int {
	named := make([]int, 0, awayMost)

	for rest := looksLike(text); rest != ""; {
		thing, size := whole.longestFirst(rest)
		if size == 0 {
			rest = rest[len(oneWord.FindString(rest)):]

			continue
		}

		named, rest = append(named, thing), rest[size:]
	}

	return named
}

// SpeaksOfAnother says whether a title gives the difference to a thing that it is not of: it says
// than before its two words, or compares there with a thing, or names another, or after them any
// but the first, or that one alone.
func (whole *given) speaksOfAnother(place int) bool {
	before, after := whole.typed()
	own, first := whole.namedIn(before), whole.namedIn(after)

	return slices.Contains(strings.Fields(strings.ToLower(before)), "than") ||
		whole.comparesFirst(before) ||
		slices.ContainsFunc(own, func(thing int) bool { return thing != place }) ||
		slices.ContainsFunc(first, func(thing int) bool { return thing != 0 }) ||
		len(own) == 0 && len(first) != 0
}

// Typed gives what stands before the two words of a title, and after them.
func (whole *given) typed() (before, after string) {
	around := twoWords.Split(whole.Title.Holds, 2)

	return around[0], around[1]
}

// SendsTo says whether a refusal names the thing that a title may speak of, and the first.
func (whole *given) sendsTo(place int, refusal error) bool {
	return refusal != nil && strings.Contains(refusal.Error(),
		"name "+whole.Things[place].Name+" before the two words, and only "+whole.Things[0].Name+
			" after them")
}

func standsFirst(text, name string) bool {
	rest, is := strings.CutPrefix(text, name)

	return is && !regexp.MustCompile(`^[\p{L}\p{N}\x{2010}\x{2011}-]`).MatchString(rest)
}
