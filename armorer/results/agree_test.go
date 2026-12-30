// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and fixtures are the specification.
package results

import (
	"bytes"
	"cmp"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/andreaaazo/monad/armorer/internal/result"
)

type agreement struct {
	schema contractSchema
	apart  map[string]*regexp.Regexp
	used   *sync.Map
	names  []error
}

func (held *agreement) breaks(t *testing.T, name string, content []byte) {
	t.Helper()

	fresh := func() members {
		whole := make(members)

		err := json.Unmarshal(content, &whole)
		if err != nil {
			t.Fatal(err)
		}

		return whole
	}

	places := placesOf("", fresh())
	if len(places) == 0 {
		t.Fatal("no member to break")
	}

	for _, place := range places {
		t.Run(place, func(t *testing.T) {
			t.Parallel()

			for value, broken := range brokenValues() {
				whole := edited(t, fresh(), strings.Split(place, "/")[1:], broken)
				held.check(t, name+place+" "+value, encoded(t, whole))
			}
		})
	}
}

func (held *agreement) check(t *testing.T, name string, content []byte) {
	t.Helper()

	bySchema := held.schema.refuses(content)
	_, byReader := result.Read(content)

	if byReader != nil && !slices.ContainsFunc(held.names, func(refusal error) bool {
		return errors.Is(byReader, refusal)
	}) {
		t.Errorf("%s: refused by no name: %v", name, byReader)
	}

	if (bySchema == nil) == (byReader == nil) {
		return
	}

	for rule, pattern := range held.apart {
		if byReader != nil && pattern.MatchString(name) {
			held.used.Store(rule, true)

			return
		}
	}

	t.Errorf("only one refuses %s: the schema says %v, the reader %v", name, bySchema, byReader)
}

func TestReaderRefusesByName(t *testing.T) {
	t.Parallel()

	used, names := make(map[string]bool), refusalNames()

	for _, one := range edits(t, "refused") {
		used[one.Want] = true

		one.refused(t, names)
	}

	for name := range names {
		if !used[name] {
			t.Errorf("no case is refused as %q", name)
		}
	}
}

// Refused wants the refusal that the case names, and no other.
func (one *edit) refused(t *testing.T, names map[string]error) {
	t.Helper()

	content := one.content(t)
	_, err := result.Read(content)

	said, is := errors.AsType[*result.RefusalError](err)
	if !is {
		t.Errorf("%s: %v", one.Name, err)

		return
	}

	for name, refusal := range names {
		if errors.Is(err, refusal) != (name == one.Want) {
			t.Errorf("%s: %v, want it refused as %q alone", one.Name, err, one.Want)
		}
	}

	if field := cmp.Or(one.Field, one.At); said.Field != field || said.Instead == "" ||
		!strings.Contains(said.Instead, one.Says) {
		t.Errorf("%s: the refusal names %q and says %q, want %q and %q",
			one.Name, said.Field, said.Instead, field, one.Says)
	}

	if one.Want != "empty" && !one.wrote(string(content), said.Found) {
		t.Errorf("%s: nobody wrote %q there", one.Name, said.Found)
	}

	one.quoted(t, said)
}

func (one *edit) counts(found string) bool {
	var list []any

	err := json.Unmarshal(one.To, &list)

	return found == string(one.To) || err == nil && found == strconv.Itoa(len(list))
}

// Quoted wants each word of the list that the case wrote in a refusal of the words.
func (one *edit) quoted(t *testing.T, said *result.RefusalError) {
	t.Helper()

	list, parts := make([]string, 0), strings.Split(said.Found, ", ")

	err := json.Unmarshal(one.To, &list)
	if err != nil || said.Field != "/words/direction" {
		return
	}

	for _, word := range list {
		if !slices.Contains(parts, word) {
			t.Errorf("%s: the refusal quotes %q, and not %q", one.Name, said.Found, word)
		}
	}
}

// Wrote says whether what a refusal found is what the case wrote: at its place, or anywhere in the
// result when the refusal names another. A count is how many the case wrote, or the number that it
// wrote. A comma parts what a refusal found in two lists.
func (one *edit) wrote(content, found string) bool {
	switch {
	case one.Field != "":
	case one.Want == "count":
		return one.counts(found)
	default:
		content = string(one.To)
	}

	for part := range strings.SplitSeq(found, ", ") {
		if !strings.Contains(content, part) || one.Want == "typed" && part == "" ||
			one.Want != "read" && part != strings.TrimSpace(part) {
			return false
		}
	}

	return true
}

func TestReaderTakesEachExampleAndNothingMore(t *testing.T) {
	t.Parallel()

	for name, whole := range examples(t) {
		_, err := result.Read(encoded(t, whole))
		if err != nil {
			t.Errorf("%s: %v", name, err)
		}

		for place, more := range withMore(t, name) {
			_, err = result.Read(more)
			if !errors.Is(err, result.ErrMember) {
				t.Errorf("%s%s, with a member more: %v", name, place, err)
			}
		}
	}
}

func TestReaderJudgesEachExample(t *testing.T) {
	t.Parallel()

	says := map[string][]result.Why{
		"card":   {result.Holds, result.Mixed},
		"clock":  {result.Holds},
		"ice":    {result.Holds, result.Holds},
		"login":  {},
		"memory": {result.Missing},
		"moves":  {},
		"pairs":  {},
		"read":   {result.Holds},
	}

	for name, whole := range examples(t) {
		read, err := result.Read(encoded(t, whole))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}

		reading, err := read.Judge()
		if err != nil {
			t.Errorf("%s: %v", name, err)

			continue
		}

		found := make([]result.Why, 0, len(reading.Verdicts))
		for _, verdict := range reading.Verdicts {
			found = append(found, verdict.Why)
		}

		if want, listed := says[name]; !listed || !slices.Equal(found, want) {
			t.Errorf("%s: %v, want %v", name, found, want)
		}
	}
}

func TestReaderTakesWhatOnlyLooksLikeARefusal(t *testing.T) {
	t.Parallel()

	for _, one := range edits(t, "taken") {
		_, err := result.Read(one.content(t))
		if err != nil {
			t.Errorf("%s: %v", one.Name, err)
		}
	}
}

func TestSignedTitlesHaveTheirNewOnes(t *testing.T) {
	t.Parallel()

	want := []string{
		`On a simulated NVMe, monados writes the programs [faster|slower]`,
		`Reads of swapped memory, measured only once`,
		`Writing a large file, neither is clearly faster`,
		`Signal Violet is as vivid as sRGB allows`,
		`Small reads of a simulated SSD come apart, by less than the rule asks`,
		`A name looked up right after another takes as long, or nearly`,
		"After a silence, the card of `fast` answers [later|at once]",
		`Without AES in the processor, monados reads a large file [faster|slower]`,
		"With `fast`, the network goes silent for one of two times",
		`Each hue is most vivid at a lightness of its own`,
		`In ten days, no change of the silence holds`,
		`Arctic sea ice [grew|shrank] most in September`,
		"The silence of `fast` falls in two, and the date does not say which",
	}
	schema, titles := readContract(t), make([]string, 0, len(want))

	for line := range bytes.Lines(readFile(t, "testdata/titles.jsonl")) {
		var one struct {
			Signed string         `json:"signed"`
			Title  string         `json:"title"`
			Result jsontext.Value `json:"result"`
		}

		err := json.Unmarshal(line, &one)
		if err = cmp.Or(err, schema.refuses(one.Result)); err != nil {
			t.Errorf("%s: %v", line, err)

			continue
		}

		if got := readingOf(t, one.Result).Title(); got != one.Title {
			t.Errorf("of %s:\n got %s\nwant %s", one.Signed, got, one.Title)
		}

		titles = append(titles, one.Signed)
	}

	if !slices.Equal(titles, want) {
		t.Errorf("the signed titles are %q, want %q", titles, want)
	}
}

func TestSchemaAndReaderAgreeOnEveryBrokenMember(t *testing.T) {
	t.Parallel()

	held := agreement{
		schema: readContract(t), used: new(sync.Map), apart: apartRules(),
		names: slices.Collect(maps.Values(refusalNames())),
	}

	for name, whole := range examples(t) {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			held.breaks(t, name, encoded(t, whole))
		})
	}

	t.Cleanup(func() {
		for rule := range held.apart {
			if _, used := held.used.Load(rule); !used {
				t.Errorf("nothing tried needs the two to differ on %q", rule)
			}
		}
	})
}

func FuzzSchemaAndReaderAgree(f *testing.F) {
	schema, tally := readContract(f), newCounts()

	added := addRandomResults(f)

	f.Fuzz(func(t *testing.T, content []byte) {
		t.Parallel()
		schema.agrees(t, encoded(t, randomResult(content)), tally)
	})
	f.Cleanup(func() {
		tally.check(f, added, "refused by the schema", "a name that nobody can tell",
			"a phrase with no unit", "a phrase that names a thing", "a pair with a run too many",
			"a series with a value too few", "a claim of values that are not there", "answers",
			"outcomes", "pairs", "things", "trend")
	})
}

func TestSchemaAndReaderAgreeOnWhatWasFound(t *testing.T) {
	t.Parallel()

	schema := readContract(t)

	for name, whole := range foundResults(t) {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			schema.agrees(t, whole, newCounts())
		})
	}
}

// Agrees wants the reader to take what the schema takes and no rule of its own forbids, and to
// refuse the rest.
func (schema contractSchema) agrees(t *testing.T, whole []byte, tally *counts) {
	t.Helper()
	t.Logf("%s", whole)
	tally.add(allTried)

	bySchema, broken := schema.refuses(whole), ""
	_, byReader := result.Read(whole)

	if bySchema != nil {
		tally.add("refused by the schema")
	} else {
		held := decoded(t, whole)
		broken = held.breaks()
		tally.add(cmp.Or(broken, held.Kind))
	}

	if (bySchema == nil && broken == "") != (byReader == nil) {
		t.Errorf("the schema says %v, it breaks the rule %q, and the reader says %v",
			bySchema, broken, byReader)
	}
}

func apartRules() map[string]*regexp.Regexp {
	return map[string]*regexp.Regexp{
		"a claim names a series that stands there": regexp.MustCompile(
			`^ice/claims/series (one|.+, .+)$|^ice/claims/series/\d (less|more|compared|quoted)$|` +
				`^ice/(claims/series/\d|series/[02]/name) (text|counted|joined|stopped|fits.*)$`,
		),
		"a claim is of no more values than its series have": regexp.MustCompile(
			`^ice/claims/ends (five|under huge)$`,
		),
		"a pair has as many runs of each": regexp.MustCompile(
			`^pairs/things/\d/runs five of them$`,
		),
		"a phrase holds the unit": regexp.MustCompile(`^[a-z]+/words/difference fits$`),
		"a series has a value for each mark": regexp.MustCompile(
			`^ice/series/\d/runs five of them$`,
		),
		"the measure holds each figure": regexp.MustCompile(
			`^memory/measure (text|counted|joined|quoted|stopped|fits.*)$`,
		),
	}
}

func brokenValues() map[string]any {
	number := func(text string) any { return jsontext.Value(text) }

	return map[string]any{
		"absent": nil, "null": number("null"), "empty": "", "blank": "  ", "text": "zz",
		"zero": 0, "negative": -1, "half": 0.5, "five": 5, "true": true, "false": false,
		"no list": make([]any, 0), "one": []any{"zz"}, "five of them": []any{1, 1, 1, 1, 1},
		"object": members{}, "member": members{"zz": "zz"},
		"compared": "Twice the zz", "counted": "in every zz", "quoted": "z`z",
		"edge": " {word} {unit} of it", "end": "{word} of it ",
		"fits": "{word} of it", "fits the unit": "{word} {unit} of it",
		"huge": number("1e15"), "under huge": number("999999999999999"),
		"tiny": number("9.9e-13"), "over tiny": number("1e-12"),
		"less": "less", "more": "more",
		"fewer, more": []any{"fewer", "more"}, "less, more": []any{"less", "more"},
		"unseen": "zz\u200bzz", "joined": "more-zz", "stopped": "zz.",
		"slower, faster": []any{"slower", "faster"}, "slow, fast": []any{"slow", "fast"},
		"low, high": []any{"low", "high"}, "short, long": []any{"short", "long"},
	}
}

func refusalNames() map[string]error {
	return map[string]error{
		"absent": result.ErrAbsent, "choice": result.ErrChoice, "count": result.ErrCount,
		"empty": result.ErrEmpty, "kind": result.ErrKind, "member": result.ErrMember,
		"names": result.ErrNames, "number": result.ErrNumber, "place": result.ErrPlace,
		"read": result.ErrRead, "rule": result.ErrRule, "stop": result.ErrStop,
		"typed": result.ErrTyped, "unnamed": result.ErrUnnamed,
	}
}
