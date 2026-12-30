// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx // The words of a piece stay in one place.
package result

import "strings"

// Title gives the title of a result, which nobody types: what a slide says of it, or its measure
// where no slide can be written, then each condition in short. A yes or a no is asked, since its
// measure may be a statement that an answer denies.
func (reading *Reading) Title() string {
	title, limits := reading.Result.Measure, reading.Result.Conditions

	said, err := reading.speak()
	if err == nil {
		title, limits = said.sentence(), said.limits()
	}

	parts := append(make([]string, 0, 1+len(limits)), title)
	for _, limit := range limits {
		parts = append(parts, limit.Short)
	}

	title = strings.Join(parts, comma)
	if reading.Result.Kind == Answers {
		title += "?"
	}

	return title
}

func (said *spoken) sentence() string {
	sentence := said.fill(said.words.Whole, said.word) + with + said.second + " than" + with +
		said.first
	if said.verdict.Why != Holds {
		sentence = notClear + " if " + said.words.Verb + " " + sentence
	}

	return said.Result.opens(sentence)
}
