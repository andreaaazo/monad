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
	comparing = "more, less, fewer, better, worse, faster, fastest, slower, slowest, higher, " +
		"lower, greater, twice, double, triple, win, wins, winner, beat, beats, lose, loses, " +
		"loser, than"
	counting  = "half, all, every, most"
	extreme   = "best, highest, lowest, worst"
	lasting   = "time, wait, delay, latency, duration, seconds, minutes, hours"
	speeding  = "speed, rate, throughput, bandwidth, pace"
	sharing   = "percent, per cent, percents, percentage, pct, ％"
	timeSigns = "ns, us, µs, ms, s, min, h, d"
	timeWords = "nanosecond, microsecond, millisecond, second, minute, hour, day, week, month, year"
)

func TestEachTextRefusesTheWordsThatTheDataSays(t *testing.T) {
	t.Parallel()

	const inPhrases = `phrase|title/holds|words/(difference|percent|whole)`

	lists := []struct{ words, unit, refusing string }{
		{strings.TrimSuffix(comparing, ", than"), "µs", `[^t]|things|title/holds`},
		{"than", "µs", `[^t]|things`},
		{counting, "µs", `phrase|basis|conditions|words`},
		{extreme, "µs", `title`},
		{lasting, "MiB/s", inPhrases},
		{speeding, "µs", inPhrases},
		{sharing, "%", `unit|words/(difference|percent|whole)`},
		{"[, ], {, }", "µs", `phrase|basis|conditions|title|words`},
	}
	schema, starts := readContract(t), startsOf(t)

	for place, start := range starts {
		t.Run(place, func(t *testing.T) {
			t.Parallel()

			for _, list := range lists {
				refused := regexp.MustCompile(`^/(` + list.refusing + `)`).MatchString(place)

				for word := range strings.SplitSeq(list.words, ", ") {
					capital := strings.ToUpper(word)

					wantRefused(t, schema, list.unit, place, map[string]bool{
						start + word:                           refused,
						strings.TrimSpace(word + " " + start):  refused,
						start + "zz (" + capital + ")":         refused,
						start + capital[:1] + word[1:] + " zz": refused,
					})
				}
			}
		})
	}

	want := "/basis /conditions/0/long /conditions/0/short /each/many /each/one /measure /phrase " +
		"/things/0/missing /things/0/name /things/0/said /things/0/short /things/1/name " +
		"/title/holds /title/unclear /unit /words/difference /words/percent /words/when/long " +
		"/words/when/short /words/whole"
	if got := strings.Join(slices.Sorted(maps.Keys(starts)), " "); got != want {
		t.Errorf("the texts of the example memory are %s, want %s", got, want)
	}
}

// TestALetterBesideAWordJoinsIt tries, on both sides of a word of each pattern, the two ends of
// every row of the letters that join, and the characters just past them, which do not.
func TestALetterBesideAWordJoinsIt(t *testing.T) {
	t.Parallel()

	const (
		joining = "zé_-\u2010\u2011ÀÖØöøԯ\u1e00\u1fff\u2126\u212b"
		parting = "¿×÷\u0530\u1dff\u2012\u2125\u212c"
	)

	schema := readContract(t)

	for _, one := range []struct{ place, unit, start, word string }{
		{"/measure", "µs", "", "more"},
		{"/phrase", "µs", "", "all"},
		{"/phrase", "MiB/s", "", "time"},
		{"/phrase", "µs", "", "speed"},
		{"/title/holds", "µs", "[grew|shrank] ", "best"},
		{"/title/unclear", "µs", "", "best"},
		{"/words/difference", "%", "{word} {unit} ", "percent"},
	} {
		texts := make(map[string]bool)
		for _, letter := range joining + parting {
			parts := strings.ContainsRune(parting, letter)
			texts[one.start+"z"+string(letter)+one.word] = parts
			texts[one.start+one.word+string(letter)+"z"] = parts
		}

		wantRefused(t, schema, one.unit, one.place, texts)
	}
}

// TestReadmeListsThePairsThatATitleTakes reads the table of README.md: each of its pairs is taken
// where it stands, and nowhere else, and the reader offers the same.
func TestReadmeListsThePairsThatATitleTakes(t *testing.T) {
	t.Parallel()

	rows, row := make(map[string]string), regexp.MustCompile(`\| (any|a time|a rate) \| (.+) \|`)
	for _, cells := range row.FindAllStringSubmatch(string(readFile(t, "../README.md")), -1) {
		rows[cells[1]] = strings.ReplaceAll(cells[2], " and ", "|")
	}

	const turned = "worse|better"

	all := strings.Join([]string{rows["any"], rows["a time"], rows["a rate"], turned}, ", ")
	schema := readContract(t)

	for name, unit := range map[string]string{"any": "zz", "a time": "s", "a rate": "MiB/s"} {
		tries := make(map[string]bool)
		offered := strings.Join(slices.Compact([]string{rows["any"], rows[name], turned}), ", ")

		for pair := range strings.SplitSeq(all, ", ") {
			high, low, _ := strings.Cut(pair, "|")
			for _, tried := range []string{pair, low + "|" + high} {
				tries["zz ["+tried+"]"] = !strings.Contains(offered, tried)
			}
		}

		wantRefused(t, schema, unit, "/title/holds", tries)

		_, err := result.Read(laid(t, unit, "/title/holds", "zz [so|thus]"))
		if err == nil || !strings.HasSuffix(err.Error(), ": write, of "+unit+", one of "+offered) {
			t.Errorf("%s: %v, and README.md lists %s", name, err, offered)
		}
	}
}

func TestTitleKnowsATimeAndARateByTheUnit(t *testing.T) {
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
			wantRefused(t, schema, unit, "/title/holds", map[string]bool{
				"zz [longer|shorter]": nature != "time", "zz [faster|slower]": nature != "rate",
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

			wantRefused(t, schema, "µs", "/things/0/missing", map[string]bool{
				string(letter): atEnd, string(letter) + "zz": atEnd, "zz" + string(letter): atEnd,
				"z" + string(letter) + "z": inside,
			})
		}
	}
}

func TestReadmeListsTheWordsThatATextRefuses(t *testing.T) {
	t.Parallel()

	readme := strings.Join(strings.Fields(string(readFile(t, "../README.md"))), " ")
	for _, words := range []string{
		comparing, counting, extreme, lasting, speeding, sharing, timeSigns, timeWords,
	} {
		if !strings.Contains(readme, ": "+words+".") {
			t.Errorf("README.md does not list, whole: %s", words)
		}
	}
}

func TestDocsNameEachKindOfAResult(t *testing.T) {
	t.Parallel()

	quoted := regexp.MustCompile("`[a-z]+`")
	kinds := fmt.Sprint(readSchema(t, contract).Properties["kind"].Enum)

	for _, name := range []string{"../README.md", "../CHANGELOG.md"} {
		_, after, _ := strings.Cut(string(readFile(t, name)), "`kind`")
		said, _, _ := strings.Cut(after, ":")

		got := strings.ReplaceAll(fmt.Sprint(quoted.FindAllString(said, -1)), "`", "")
		if got != kinds {
			t.Errorf("%s gives the kinds %s, want %s", name, got, kinds)
		}
	}
}

// TestNoMemberMatchesAPatternBesideIt holds what Ajv 8 asks as it comes: one record where a name
// of `properties` matches one of `patternProperties`, and it refuses the whole schema.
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

// TestSchemaRefusesAValueOfAnotherType puts at each place a text that no member takes, for the
// space at its end, and a record that none takes, for its member.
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

// Laid puts a text at one place of the example memory, whose unit is given.
func laid(t *testing.T, unit, place, text string) []byte {
	t.Helper()

	whole := edited(t, example(t, "memory"), strings.Split("phrase", "/"), "zz")
	whole = edited(t, whole, strings.Split("unit", "/"), unit)

	return encoded(t, edited(t, whole, strings.Split(place, "/")[1:], text))
}

// StartsOf gives the place of each text of the example memory, with what the text must hold before
// any word is tried in it.
func startsOf(t *testing.T) map[string]string {
	t.Helper()

	starts := make(map[string]string)

	for _, place := range placesOf("", example(t, "memory")) {
		for _, start := range []string{"{word} {unit} ", "{word} ", "[grew|shrank] ", ""} {
			_, err := result.Read(laid(t, "µs", place, start+"zz"))
			if err == nil {
				starts[place] = start
			}
		}
	}

	return starts
}

// WantRefused puts each text at one place of a result, and wants it refused, or taken, by the
// schema and by the reader.
func wantRefused(
	t *testing.T, schema contractSchema, unit, place string, texts map[string]bool,
) {
	t.Helper()

	around := laid(t, unit, place, "@")

	for text, want := range texts {
		content := bytes.Replace(around, []byte(`"@"`), encoded(t, text), 1)
		bySchema := schema.refuses(content)
		_, byReader := result.Read(content)

		if (bySchema != nil) != want || (byReader != nil) != want {
			t.Errorf("%+q in %s of %s: the schema says %v, the reader %v, want it refused: %t",
				text, place, unit, bySchema, byReader, want)
		}
	}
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
