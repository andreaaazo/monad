// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and fixtures are the specification.
package results

import (
	"bytes"
	"cmp"
	"fmt"
	"maps"
	"path"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/armorer/internal/result"
)

const (
	beside    = "compared with, compared to, unlike, versus, vs"
	comparing = "more, less, fewer, better, worse, faster, fastest, slower, slowest, higher, " +
		"lower, greater, twice, double, triple, win, wins, winner, beat, beats, lose, loses, " +
		"loser, than"
	counting = "half, all, every, most"
	denying  = "no, not, never, nor, none, neither, nobody, nothing, nowhere, cannot, hardly, " +
		"barely, scarcely, rarely, seldom, almost, nearly, times, thrice, fail to, fails to, " +
		"failed to, stop being, stops being, stopped being, instead of, half, rather than"
	multiplying = "times, x, ×"
	amounts     = "a third, one third, a quarter, one quarter, a fifth, one fifth, a tenth, " +
		"one tenth, thirds, quarters, fifths, tenths, order of magnitude, orders of magnitude"
	lasting   = "time, wait, delay, latency, duration, seconds, minutes, hours"
	speeding  = "speed, rate, throughput, bandwidth, pace"
	sharing   = "percent, per cent, percents, percentage, pct, ％"
	timeSigns = "ns, us, µs, ms, s, min, h, d"
	timeWords = "nanosecond, microsecond, millisecond, second, minute, hour, day, week, month, year"
)

// Spot is a text of an example, tried with a unit.
type spot struct{ of, unit, place string }

func TestEachTextRefusesTheWordsThatTheDataSays(t *testing.T) {
	t.Parallel()

	schema := readContract(t)

	for name, want := range map[string]string{
		"ice": "/basis /conditions/0/long /conditions/0/short /each/many /each/one " +
			"/marks/0/long /marks/0/short /marks/1/long /marks/1/short /measure /phrase " +
			"/series/0/said /series/1/name /series/1/said /series/2/said /series/3/name " +
			"/series/3/said /source /unit",
		"login": "/conditions/0/long /conditions/0/short /measure " +
			"/things/0/name /things/0/said /things/0/short /things/1/name /things/2/name",
		"memory": "/basis /conditions/0/long /conditions/0/short /each/many /each/one /measure " +
			"/phrase /things/0/missing /things/0/name /things/0/said /things/0/short " +
			"/things/1/name /unit /words/difference /words/percent " +
			"/words/when/long /words/when/short /words/whole",
		"moves": "/basis /conditions/0/long /conditions/0/short /each/many /each/one /measure " +
			"/phrase /thing/name /unit",
		"pairs": "/basis /conditions/0/long /conditions/0/short /each/many /each/one /measure " +
			"/phrase /things/0/name /things/0/said /things/0/short /things/1/name /unit",
	} {
		starts := startsOf(t, name)
		if got := strings.Join(slices.Sorted(maps.Keys(starts)), " "); got != want {
			t.Errorf("the texts of the example %s are %s, want %s", name, got, want)
		}

		for place, start := range starts {
			t.Run(name+place, func(t *testing.T) {
				t.Parallel()

				spot{of: name, place: place}.tries(t, schema, start)
			})
		}
	}
}

func TestALetterBesideAWordJoinsIt(t *testing.T) {
	t.Parallel()

	const (
		joining = "zé_-\u2010\u2011ÀÖØöøԯ\u1e00\u1fff\u2126\u212b"
		parting = "¿×÷\u0530\u1dff\u2012\u2125\u212c"
	)

	schema := readContract(t)

	for _, one := range []struct {
		start, word string
		at          spot
	}{
		{"", "more", spot{of: "memory", unit: "µs", place: "/measure"}},
		{"", "all", spot{of: "memory", unit: "µs", place: "/phrase"}},
		{"", "time", spot{of: "memory", unit: "MiB/s", place: "/phrase"}},
		{"", "speed", spot{of: "memory", unit: "µs", place: "/phrase"}},
		{"", "not", spot{of: "memory", unit: "µs", place: "/phrase"}},
		{"", "x", spot{of: "memory", unit: "µs", place: "/unit"}},
		{"{word} {unit} ", "percent", spot{of: "memory", unit: "%", place: "/words/difference"}},
	} {
		texts := make(map[string]bool)
		for _, letter := range joining + parting {
			parts := strings.ContainsRune(parting, letter)
			texts[one.start+"z"+string(letter)+one.word] = parts
			texts[one.start+one.word+string(letter)+"z"] = parts
		}

		one.at.wants(t, schema, texts)
	}
}

func TestAPhraseKnowsATimeAndARateByTheUnit(t *testing.T) {
	t.Parallel()

	schema, times := readContract(t), strings.Split(timeSigns+", μs, "+timeWords, ", ")
	for word := range strings.SplitSeq(timeWords, ", ") {
		times = append(times, word+"s")
	}

	for _, time := range times {
		for unit, nature := range map[string]string{
			time: "time", "zz/" + time: "rate", "per " + time: "rate", "zz per " + time: "rate",
			"zz" + time: "", time + "zz": "", time + "/zz": "", "zzper " + time: "",
			"per " + time + "zz": "",
		} {
			spot{of: "memory", unit: unit, place: "/phrase"}.wants(t, schema, map[string]bool{
				"in the time": nature != "time", "in the speed": nature != "rate",
			})
		}
	}
}

func TestTextRefusesEachCharacterThatNobodySees(t *testing.T) {
	t.Parallel()

	schema := readContract(t)
	unseen := []rune{
		0x00, 0x1f, 0x7f, 0x9f, 0xad, 0xad, 0x300, 0x36f, 0x61c, 0x61c, 0x115f, 0x1160,
		0x17b4, 0x17b5, 0x180b, 0x180f, 0x200b, 0x200f, 0x2028, 0x202e, 0x2060, 0x206f,
		0x2800, 0x2800, 0x3099, 0x309a, 0x3164, 0x3164, 0xfe00, 0xfe0f, 0xfeff, 0xfeff,
		0xffa0, 0xffa0, 0xfff0, 0xfffb, 0x1bca0, 0x1bca3, 0x1d159, 0x1d159, 0x1d173, 0x1d17a,
		0xe0000, 0xe0fff,
	}
	spaces := []rune{
		' ', ' ', 0xa0, 0xa0, 0x1680, 0x1680, 0x2000, 0x200a, 0x202f, 0x202f, 0x205f, 0x205f,
		0x3000, 0x3000,
	}

	for row := range slices.Chunk(slices.Concat(unseen, spaces), 2) {
		for _, letter := range []rune{max(row[0]-1, 0), row[0], row[1], row[1] + 1} {
			inside := within(unseen, letter)
			atEnd := inside || within(spaces, letter)

			spot{
				of:    "memory",
				unit:  "µs",
				place: "/things/0/missing",
			}.wants(
				t,
				schema,
				map[string]bool{
					string(letter):             atEnd,
					string(letter) + "zz":      atEnd,
					"zz" + string(letter):      atEnd,
					"z" + string(letter) + "z": inside,
				},
			)
		}
	}
}

func TestDocsListTheWordsThatATextRefuses(t *testing.T) {
	t.Parallel()

	page, last := strings.Join(strings.Fields(string(readFile(t, "../docs/results.md"))), " "), 0

	for _, list := range []struct{ where, words string }{
		{"in every text but `source` | what compares", comparing},
		{"in a condition, the basis, `phrase` and `words` | what counts", counting},
		{"in `phrase` and `words` | what denies", denying},
		{"there too | an amount, which the runs may deny", amounts},
		{"there too and in the unit, but ％ not in `phrase` | a share", sharing},
		{"there too, but of a time | a word of time", lasting},
		{"there too, but of a rate | a word of speed", speeding},
		{"in the unit | a number of times", multiplying},
		{"when it is a sign or a word of time.** The signs", timeSigns},
		{"The words, in the plural too", timeWords},
	} {
		place := strings.Index(page, list.where+": "+list.words+".")
		if place <= last {
			t.Errorf("docs/results.md does not list, whole and in its place, %s: %s",
				list.where, list.words)
		}

		last = max(place, last)
	}
}

func TestDocsNameEachKindOfAResult(t *testing.T) {
	t.Parallel()

	quoted := regexp.MustCompile("`[a-z]+`")
	kinds := fmt.Sprint(readSchema(t, contract).Properties["kind"].Enum)

	for _, name := range []string{"../docs/results.md", "../CHANGELOG.md"} {
		_, after, _ := strings.Cut(string(readFile(t, name)), "`kind`")
		said, _, _ := strings.Cut(after, ":")

		got := strings.ReplaceAll(fmt.Sprint(quoted.FindAllString(said, -1)), "`", "")
		if got != kinds {
			t.Errorf("%s gives the kinds %s, want %s", name, got, kinds)
		}
	}

	page := strings.Join(strings.Fields(string(readFile(t, "../docs/results.md"))), " ")
	draft := path.Base(path.Dir(readSchema(t, contract).Schema))

	want := fmt.Sprintf("It is JSON Schema, %s: a result has one `kind` of %s,", draft,
		[]string{"none", "one", "two", "three", "four", "five", "six"}[strings.Count(kinds, " ")+1])
	if !strings.Contains(page, want) {
		t.Errorf("docs/results.md does not say %q", want)
	}

	limit := regexp.MustCompile(`of at most (\d+ characters)`).
		FindStringSubmatch(readSchema(t, contract).Definitions["run"].Description)
	if len(limit) == 0 || !strings.Contains(page, "that a number has more than "+limit[1]) {
		t.Errorf("docs/results.md does not give the most characters of a number, %q", limit)
	}
}

func TestDocsNameMembersThatTheContractHas(t *testing.T) {
	t.Parallel()

	schema := readSchema(t, contract)

	held := map[string]bool{"kind": true, "{unit}": true}
	for _, kind := range schema.Properties["kind"].Enum {
		held[fmt.Sprint(kind)] = true
	}

	for _, record := range schema.Definitions {
		for member := range cmp.Or(record.Items, record).Properties {
			held[member] = true
		}
	}

	page := string(readFile(t, "../docs/results.md"))
	page = page[max(0, strings.Index(page, "## Write it as data")):]

	named := regexp.MustCompile("`({?[a-z]+}?)`").FindAllStringSubmatch(page, -1)
	if len(named) == 0 {
		t.Error("docs/results.md names no member of the contract")
	}

	for _, member := range named {
		if !held[member[1]] {
			t.Errorf("docs/results.md names %s, which is no member of the contract", member[1])
		}
	}
}

func TestNoMemberMatchesAPatternBesideIt(t *testing.T) {
	t.Parallel()

	whole := make(members)
	decodeFile(t, contract, &whole)

	places := placesOf("", whole)
	for _, place := range places {
		record, isPattern := strings.CutSuffix(path.Dir(place), "/patternProperties")
		if !isPattern {
			continue
		}

		pattern := regexp.MustCompile(path.Base(place))
		for _, beside := range places {
			if path.Dir(beside) == record+"/properties" && pattern.MatchString(path.Base(beside)) {
				t.Errorf("%s stands beside the pattern %s", beside, pattern)
			}
		}
	}
}

func TestExamplesHoldEachMemberOfTheContract(t *testing.T) {
	t.Parallel()

	held := make(map[string]bool)

	for _, whole := range examples(t) {
		for _, place := range placesOf("", whole) {
			held[path.Base(place)] = true
		}
	}

	for name, record := range readSchema(t, contract).Definitions {
		for member := range cmp.Or(record.Items, record).Properties {
			if !held[member] {
				t.Errorf("no example holds %q of %s", member, name)
			}
		}
	}
}

func TestSchemaRefusesAValueOfAnotherType(t *testing.T) {
	t.Parallel()

	schema := readContract(t)

	for name, whole := range examples(t) {
		for _, place := range placesOf("", whole) {
			for _, value := range []any{"zz ", members{"zz": true}} {
				at := strings.Split(place, "/")[1:]
				if schema.refuses(encoded(t, edited(t, example(t, name), at, value))) == nil {
					t.Errorf("%s%s is taken with %q", name, place, value)
				}
			}
		}
	}
}

// Laid puts a text at a spot, in a result whose unit is given where its kind has one.
func (here spot) laid(t *testing.T, text string) []byte {
	t.Helper()

	whole := example(t, here.of)
	if _, there := whole["unit"]; there {
		whole["phrase"], whole["unit"] = "zz", here.unit
	}

	return encoded(t, edited(t, whole, strings.Split(here.place, "/")[1:], text))
}

// Tries puts the words that the data says at each end of a text, after what the text must hold, in
// capitals and in brackets.
func (here spot) tries(t *testing.T, schema contractSchema, start string) {
	t.Helper()

	const inPhrases = `phrase|words/(difference|percent|whole)`

	beforeTimes, afterTimes, _ := strings.Cut(denying, ", times, ")

	for _, list := range []struct{ words, unit, refusing string }{
		{comparing, "µs", `[^s]|series`},
		{counting, "µs", `phrase|basis|conditions|words`},
		{beforeTimes, "µs", inPhrases},
		{strings.TrimSuffix(afterTimes, ", half, rather than"), "µs", inPhrases},
		{"times, tenfold", "µs", `unit|` + inPhrases},
		{strings.TrimPrefix(multiplying, "times, "), "µs", `unit`},
		{amounts, "µs", inPhrases},
		{"rather than", "µs", `[^s]|series`},
		{lasting, "MiB/s", inPhrases},
		{speeding, "µs", inPhrases},
		{strings.TrimSuffix(sharing, ", ％"), "%", `unit|` + inPhrases},
		{"％", "%", `unit|words/(difference|percent|whole)`},
		{"[, ], {, }", "µs", `phrase|basis|conditions|words`},
	} {
		refused := regexp.MustCompile(`^/(` + list.refusing + `)`).MatchString(here.place)

		words := strings.Split(list.words, ", ")
		if here.of != "memory" {
			words = words[:1]
		}

		there := spot{of: here.of, unit: list.unit, place: here.place}
		for _, word := range words {
			capital, isFirst := strings.ToUpper(word), strings.HasPrefix(start, "{word}")

			there.wants(t, schema, map[string]bool{
				start + word:                                            refused,
				strings.TrimSpace(word + " " + start):                   refused || isFirst,
				start + "zz (" + capital + ")":                          refused,
				start + capital[:1] + word[1:] + " zz":                  refused,
				start + strings.ReplaceAll(word, " ", "\u00a0") + " zz": refused,
			})
		}
	}
}

// Wants puts each text at a spot, and wants it refused, or taken, by the schema and by the reader.
func (here spot) wants(t *testing.T, schema contractSchema, texts map[string]bool) {
	t.Helper()

	around := here.laid(t, "@")

	for text, want := range texts {
		content := bytes.Replace(around, []byte(`"@"`), encoded(t, text), 1)
		bySchema := schema.refuses(content)
		_, byReader := result.Read(content)

		if (bySchema != nil) != want || (byReader != nil) != want {
			t.Errorf("%+q in %s of %s: the schema says %v, the reader %v, want it refused: %t",
				text, here.of+here.place, here.unit, bySchema, byReader, want)
		}
	}
}

// StartsOf gives the place of each text of an example, with what the text must hold before any word
// is tried in it.
func startsOf(t *testing.T, name string) map[string]string {
	t.Helper()

	starts := make(map[string]string)

	for _, place := range placesOf("", example(t, name)) {
		for _, start := range []string{"{word} {unit} ", "{word} ", "yy ", ""} {
			_, err := result.Read(spot{of: name, unit: "µs", place: place}.laid(t, start+"zz"))
			if err == nil {
				starts[place] = start
			}
		}
	}

	return starts
}

// Within says whether a character stands in a list of rows, each by its first and its last.
func within(rows []rune, letter rune) bool {
	for row := range slices.Chunk(rows, 2) {
		if row[0] <= letter && letter <= row[1] {
			return true
		}
	}

	return false
}
