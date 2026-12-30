// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,maintidx // Test names and fixtures are the specification.
package results

import (
	"regexp"
	"slices"
	"strings"

	"github.com/andreaaazo/monad/armorer/internal/result"
)

var oneWord = regexp.MustCompile(`^([\p{L}\p{N}\x{2010}\x{2011}-]+|(?s:.))`)

// Titled reads the title, which the data puts together: the sentence that a slide says, from the
// word of its difference to its two names, or the measure of what no slide says. Its conditions
// follow in short, and the mark of a question where the answers are a yes or a no.
func (whole *given) titled(reading *result.Reading, tally *counts) *scan {
	text := whole.reads(whole.facts(), reading.Title())

	if whole.noCanvas(text.facts, result.Slide) != nil {
		tally.add("a title of the measure")
		text.wants(whole.Measure)
		whole.closed(text, whole.Conditions, tally)

		return text
	}

	tally.add("a title of the words")

	found, start := text.facts[1], "Not clear if "+whole.Words.Verb+" "
	if found.why != result.Holds {
		tally.add("a title not clear")
		text.wants(start)
	}

	word, rest, _ := strings.Cut(text.rest, " ")
	if found.why == result.Holds {
		text.says(word != strings.ToLower(word), "no capital in %q", word)
	}

	word = strings.ToLower(word)
	text.says(slices.Contains(whole.Words.Direction, word),
		"a word that is not of the study: %q", word)
	text.says(text.isSo(word, found.way > 0), "it is not %q", word)

	text.rest = "{word} " + rest
	text.wants(whole.Words.Whole)
	text.wants(" with " + whole.Things[1].brief() + " than with " + whole.Things[0].brief())

	limits := whole.Conditions
	if whole.Words.When != nil {
		limits = slices.Concat([]givenForm{*whole.Words.When}, limits)
	}

	whole.closed(text, limits, tally)

	return text
}

// Closed reads the end of a title: its conditions, and the mark of a question.
func (whole *given) closed(text *scan, limits []givenForm, tally *counts) {
	for _, limit := range limits {
		tally.add("a title with a condition")
		text.wants(", " + limit.Short)
	}

	if whole.Kind == "answers" {
		tally.add("a title that asks")
		text.wants("?")
	}

	text.ends()
}

// IsSo says whether a word is true of values that rise, or that fall, in the unit: a time that
// rises is longer, and slower; a rate that rises is faster.
func (whole *given) isSo(word string, rises bool) bool {
	rising, falling := []string{"more", "high"}, []string{"less", "fewer", "low"}

	switch {
	case lasts(whole.Unit):
		rising = append(rising, "slower", "long")
		falling = append(falling, "faster", "short")
	case runs(whole.Unit):
		rising = append(rising, "faster", "fast")
		falling = append(falling, "slower", "slow")
	default:
		rising, falling = append(rising, "long"), append(falling, "short")
	}

	return rises && slices.Contains(rising, word) || !rises && slices.Contains(falling, word)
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

func standsFirst(text, name string) bool {
	rest, is := strings.CutPrefix(text, name)

	return is && !regexp.MustCompile(`^[\p{L}\p{N}\x{2010}\x{2011}-]`).MatchString(rest)
}
