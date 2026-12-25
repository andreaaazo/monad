// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and fixtures are the specification.
package results

import (
	"cmp"
	"fmt"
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
	counting = "half, all, every, most"
)

func TestEachTextRefusesTheWordsThatTheDataSays(t *testing.T) {
	t.Parallel()

	schema, tried := readContract(t), make([]string, 0)
	mayNotCount := regexp.MustCompile(`^/(phrase|basis|conditions/0/(long|short))$`)

	for _, place := range placesOf("", example(t, "memory")) {
		at := strings.Split(place, "/")[1:]
		if schema.refuses(encoded(t, edited(t, example(t, "memory"), at, "zz"))) != nil {
			continue
		}

		tried = append(tried, place)

		for word := range strings.SplitSeq(comparing+", "+counting, ", ") {
			refused := mayNotCount.MatchString(place) || !strings.Contains(counting, word)
			capital := strings.ToUpper(word)

			wantRefused(t, schema, place, map[string]bool{
				word:                           refused,
				"zz (" + capital + ")":         refused,
				capital[:1] + word[1:] + " zz": refused,
				"zé" + word:                    false,
				"zz-" + word:                   false,
				word + "éz":                    false,
				word + "-zz":                   false,
			})
		}
	}

	slices.Sort(tried)

	want := "/basis /conditions/0/long /conditions/0/short /each/many /each/one /measure /phrase " +
		"/things/0/missing /things/0/name /things/0/said /things/0/short /things/1/name /unit"
	if got := strings.Join(tried, " "); got != want {
		t.Errorf("the texts of the example memory are %s, want %s", got, want)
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

			wantRefused(t, schema, "/things/0/missing", map[string]bool{
				string(letter): atEnd, string(letter) + "zz": atEnd, "zz" + string(letter): atEnd,
				"z" + string(letter) + "z": inside,
			})
		}
	}
}

func TestReadmeListsTheWordsThatATextRefuses(t *testing.T) {
	t.Parallel()

	readme := strings.Join(strings.Fields(string(readFile(t, "../README.md"))), " ")
	for _, words := range []string{comparing, counting} {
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

// WantRefused puts each text at one place of a result, and wants it refused, or taken, by the
// schema and by the reader.
func wantRefused(t *testing.T, schema contractSchema, place string, texts map[string]bool) {
	t.Helper()

	for text, want := range texts {
		at := strings.Split(place, "/")[1:]
		whole := edited(t, example(t, "memory"), strings.Split("phrase", "/"), "zz")

		content := encoded(t, edited(t, whole, at, text))
		bySchema := schema.refuses(content)
		_, byReader := result.Read(content)

		if (bySchema != nil) != want || (byReader != nil) != want {
			t.Errorf("%+q in %s: the schema says %v, the reader %v, want it refused: %t",
				text, place, bySchema, byReader, want)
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
