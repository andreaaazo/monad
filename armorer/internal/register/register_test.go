// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:funlen,goconst,godoclint,maintidx // Test names and literals are the specification.
package register

import (
	"errors"
	"strings"
	"testing"
)

const (
	typed = `{
  "$schema": "a.json",
  "aside": {"kitchen": {"Night": ["Left out"]}},
  "conditions": {
    "kitchen": {
      "Night": [
        {"long": "with the lamp off", "short": "dark"}, {"long": "in a tent", "short": "tent"}
      ],
      "Day": [{"long": "in a tent", "short": "tent"}]
    },
    "garden": {
      "Rain": [{"long": "in a small tent", "short": "tent"}],
      "Day": [{"long": "in a tent", "short": "tent"}]
    }
  },
  "each": {"many": "tries", "one": "try"},
  "limits": {"Cups": [{"long": "of clean cups", "short": "clean"}]},
  "phrases": {"Cups": {"phrase": "in the cups"}},
  "rule": {"apart": true},
  "statistic": "median",
  "things": [
    {"name": "Old pot", "said": "the old pot", "short": "old"},
    {"code": true, "name": "kettle", "said": "never said"},
    {"name": "New pot", "said": "the new pot"},
    {"name": "Bowl"}
  ],
  "words": {
    "Tea": {
      "difference": "{word} {unit} to boil", "percent": "{word} time to boil", "verb": "there is",
      "ways": ["short", "long"], "whole": "{word} time to boil a pot", "direction": ["less", "more"]
    },
    "Cups": {
      "difference": "{word} cups", "percent": "{word} cups", "verb": "there are",
      "ways": ["low", "high"], "whole": "{word} cups on a table", "direction": ["fewer", "more"],
      "when": {"long": "after a party", "short": "party"}
    },
    "Bread": {
      "difference": "{word} {unit} to cut", "percent": "{word} to cut", "verb": "it is",
      "ways": ["slow", "fast"], "whole": "{word} to cut the bread",
      "direction": ["slower", "faster"],
      "when": {"long": "after a party", "short": "party"}
    }
  }
}`

	written = `Made by hand.

## What was measured

Each phrase with the word of a lower value and with that of a higher one, and as it starts where ` +
		`no difference holds.

| Measure | Lower | Higher | Where no difference holds |
| --- | --- | --- | --- |
| Bread | slower to cut the bread | faster to cut the bread | ` +
		`not clear if it is slower to cut the bread |
| Cups | fewer cups on a table | more cups on a table | ` +
		`not clear if there are fewer cups on a table |
| Tea | less time to boil a pot | more time to boil a pot | ` +
		`not clear if there is less time to boil a pot |

## The conditions, in short

Each beside its long form, with what it is said of: the tables, each after its study, and the ` +
		`measures.

| In short | Whole | Said of |
| --- | --- | --- |
| clean | of clean cups | Cups |
| dark | with the lamp off | kitchen: Night |
| party | after a party | Bread; Cups |
| tent | in a small tent | garden: Rain |
| tent | in a tent | garden: Day; kitchen: Day; kitchen: Night |

## The names of the systems

Each as a canvas says it, as a page does, and as its column has it.

| On a canvas | On a page | In a column |
| --- | --- | --- |
| old | the old pot | Old pot |
| ` + "`kettle` | `kettle` | `kettle`" + ` |
| New pot | the new pot | New pot |
| Bowl | Bowl | Bowl |
`
)

func TestWriteGivesTheWholePage(t *testing.T) {
	t.Parallel()

	got, err := Write("Made by hand.\n", []byte(typed))
	if err != nil {
		t.Fatal(err)
	}

	if string(got) != written {
		t.Errorf("got %s", got)
	}
}

func TestWriteAsksForNoLimitAndNoWhen(t *testing.T) {
	t.Parallel()

	const party = `,
      "when": {"long": "after a party", "short": "party"}`

	content := strings.ReplaceAll(typed, party, "")
	content = strings.Replace(
		content,
		`{"Cups": [{"long": "of clean cups", "short": "clean"}]}`,
		`{}`,
		1,
	)
	want := strings.Replace(written, "| party | after a party | Bread; Cups |\n", "", 1)
	want = strings.Replace(want, "| clean | of clean cups | Cups |\n", "", 1)

	got, err := Write("Made by hand.\n", []byte(content))
	if err != nil {
		t.Fatal(err)
	}

	if string(got) != want {
		t.Errorf("got %s", got)
	}
}

func TestWriteRefusesWhatThePageCannotSay(t *testing.T) {
	t.Parallel()

	for _, testCase := range []struct {
		want error
		name string
		old  string
		new  string
		says string
	}{
		{
			name: "no phrase", want: ErrNone, says: "words: nothing to read",
			old: between(`"words": {`+"\n", ""), new: `"words": {}}`,
		},
		{
			name: "no condition", want: ErrNone, says: "conditions: nothing to read",
			old: between(`"conditions": {`, `"each"`), new: `"conditions": {"kitchen": {}}, `,
		},
		{
			name: "no system", want: ErrNone, says: "things: nothing to read",
			old: between(`"things": [`, `"words": {`+"\n"), new: `"things": [], `,
		},
		{
			name: "one word", want: ErrPair, says: "Cups: not two words",
			old: `["fewer", "more"]`, new: `["fewer"]`,
		},
		{
			name: "three words", want: ErrPair, says: "Tea: not two words",
			old: `["less", "more"]`, new: `["less", "more", "most"]`,
		},
		{
			name: "no word for a lower value", want: ErrWords,
			says: `Cups, "": no words that a row can hold`,
			old:  `["fewer", "more"]`, new: `["", "more"]`,
		},
		{
			name: "no word for a higher value", want: ErrWords,
			says: `Cups, " ": no words that a row can hold`,
			old:  `["fewer", "more"]`, new: `["fewer", " "]`,
		},
		{
			name: "no verb", want: ErrWords, says: `Bread, "": no words that a row can hold`,
			old: `"it is"`, new: `""`,
		},
		{
			name: "no whole", want: ErrWords, says: `Tea, "": no words that a row can hold`,
			old: `"whole": "{word} time to boil a pot", `, new: ``,
		},
		{
			name: "a measure that breaks the table", want: ErrWords,
			says: `Tea | Cake, "Tea | Cake": no words that a row can hold`,
			old:  `"Tea": {`, new: `"Tea | Cake": {`,
		},
		{
			name: "a condition with no short form", want: ErrWords,
			says: `kitchen: Night, "": no words that a row can hold`,
			old:  `, "short": "dark"`, new: ``,
		},
		{
			name: "a condition with no long form", want: ErrWords,
			says: `Cups, "": no words that a row can hold`,
			old:  `"long": "of clean cups", `, new: ``,
		},
		{
			name: "a table that breaks the table", want: ErrWords,
			says: `garden: Ra<in, "garden: Ra<in": no words that a row can hold`,
			old:  `"Rain"`, new: `"Ra<in"`,
		},
		{
			name: "a system with no name", want: ErrWords,
			says: `things, "": no words that a row can hold`,
			old:  `{"name": "Bowl"}`, new: `{"short": "bowl"}`,
		},
		{
			name: "a system whose short name breaks the table", want: ErrWords,
			says: `Old pot, "o|d": no words that a row can hold`,
			old:  `"short": "old"`, new: `"short": "o|d"`,
		},
		{
			name: "a system whose name on a page breaks the table", want: ErrWords,
			says: `New pot, "the new\npot": no words that a row can hold`,
			old:  `"the new pot"`, new: `"the new\npot"`,
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if strings.Count(typed, testCase.old) != 1 {
				t.Fatalf("%q does not stand once in the register", testCase.old)
			}

			content := strings.Replace(typed, testCase.old, testCase.new, 1)

			got, err := Write("", []byte(content))
			if got != nil || !errors.Is(err, testCase.want) || err.Error() != testCase.says {
				t.Errorf("got %s and %v, want %s", got, err, testCase.says)
			}
		})
	}
}

func TestWriteRefusesTheSignsThatBreakItsTable(t *testing.T) {
	t.Parallel()

	for _, sign := range []string{"|", "<", `\n`, `\r`} {
		got, err := Write(
			"",
			[]byte(strings.Replace(typed, "cut the bread", "cut"+sign+"bread", 1)),
		)
		if got != nil || !errors.Is(err, ErrWords) {
			t.Errorf("got %s and %v for %s, want %v", got, err, sign, ErrWords)
		}
	}
}

func TestWriteReadsARegisterAlone(t *testing.T) {
	t.Parallel()

	for _, testCase := range []struct{ content, says string }{
		{content: "", says: "EOF"},
		{content: "{", says: "EOF"},
		{content: "[]", says: "JSON array"},
		{
			content: strings.Replace(typed, `"each"`, `"titles": {}, "each"`, 1),
			says:    `"titles"`,
		},
		{
			content: strings.Replace(typed, `"verb": "it is"`, `"verb": "it is", "title": "a"`, 1),
			says:    `"title"`,
		},
	} {
		got, err := Write("", []byte(testCase.content))
		if got != nil || err == nil || !strings.Contains(err.Error(), testCase.says) {
			t.Errorf("got %s and %v for %.40q, want %s", got, err, testCase.content, testCase.says)
		}
	}
}

// Between gives a part of the register, from its first words to those that follow it, or to the
// end.
func between(first, last string) string {
	part := typed[strings.LastIndex(typed, first):]
	if end := strings.Index(part, last); last != "" && end > 0 {
		return part[:end]
	}

	return part
}
