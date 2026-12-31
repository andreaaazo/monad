// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and fixtures are the specification.
package result

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"maps"
	"os"
	"strconv"
	"strings"
	"testing"
)

type (
	answers = map[string]jsontext.Value
	members = map[string]any
	// Row is a result in short, laid over one of the bases, and what the reading says of it.
	row struct {
		More members `json:"more"`
		Says answers `json:"says"`
		Name string  `json:"name"`
		Of   string  `json:"of"`
		Runs string  `json:"runs"`
	}
)

const refused = "refused: "

func (one *row) check(t *testing.T, got answers) {
	t.Helper()

	for field, want := range one.Says {
		same(t, one.Name+", "+field, got[field], want)
	}
}

func (one *row) content(t *testing.T, bases map[string]members) []byte {
	t.Helper()

	whole := maps.Clone(bases[one.Of])
	if whole == nil {
		t.Fatalf("%s: no base %q", one.Name, one.Of)
	}

	if one.Runs != "" {
		whole["things"] = thingsOf(strings.Split(one.Runs, "|"))
	}

	if whole["kind"] == "trend" && one.Runs != "" {
		whole["series"], whole["marks"] = whole["things"], marksOf(one.Runs)
		delete(whole, "things")
	}

	for name, value := range one.More {
		whole[name] = value
		if value == nil {
			delete(whole, name)
		}
	}

	return encoded(t, whole)
}

func TestEachWordThatDeniesHasItsWayOut(t *testing.T) {
	t.Parallel()

	for way, words := range map[string]string{
		"": "hardly, nearly, almost, half, thrice, a third, per cent, pct, instead of, " +
			"rather than",
		"singular": "times, ten-times",
		"scaffold": "twofold, Scaffold",
		"builds":   "fail to, fails to, FAILED to, stop being, stops being, stopped being",
		"a cache": "no, Not, never, nor, none, neither, nobody, nothing, nowhere, cannot, isn't, " +
			"don\u2019t",
	} {
		for word := range strings.SplitSeq(words, ", ") {
			said := reworded(word, "a cache")
			if !strings.Contains(said, way) || way == "" && said != "" {
				t.Errorf("%s: %q, want %q", word, said, way)
			}
		}
	}
}

func TestExactlyTenPercentHoldsAtEveryScale(t *testing.T) {
	t.Parallel()

	bases := basesOf(t)

	for number := 1; number <= 1000; number++ {
		one, ninth := fmt.Sprintf("%d.%02d", number/100, number%100), number*9
		nine := fmt.Sprintf("%d.%03d", ninth/1000, ninth%1000)
		held := row{Of: "wait", Runs: one + "," + one + "|" + nine + "," + nine}

		if why := judged(t, held.content(t, bases)).Verdicts[0].Why; why != Holds {
			t.Fatalf("from %s to %s: %s", one, nine, why)
		}
	}
}

func TestWhatIsNotJudgedIsNotClaimed(t *testing.T) {
	t.Parallel()

	bases := basesOf(t)

	held := row{Of: "wait", Runs: "1,1|2,2"}
	reading := judged(t, held.content(t, bases))

	for _, why := range []Why{Missing, OneRun, ""} {
		verdict := reading.Verdicts[0]
		verdict.Why = why

		said := reading.reason(&verdict, false)
		if said != "Nothing is claimed." {
			t.Errorf("%q: %s", why, said)
		}
	}
}

func TestReadingSaysWhatIsListed(t *testing.T) {
	t.Parallel()

	for _, list := range append(lists(), "drawn") {
		t.Run(list, func(t *testing.T) {
			t.Parallel()

			bases, names := basesOf(t), make(map[string]bool)

			for _, one := range rows[row](t, list+".jsonl") {
				if len(one.Says) == 0 || names[one.Name] {
					t.Fatalf("%q asks nothing, or stands twice", one.Name)
				}

				names[one.Name] = true
				one.check(t, answersOf(t, one.content(t, bases)))
			}
		})
	}
}

// MarksOf gives a mark for each value of the first series.
func marksOf(runs string) []members {
	values := strings.Split(strings.Split(runs, "|")[0], ",")
	marks := make([]members, 0, len(values))

	for index := range values {
		marks = append(marks, members{"long": strconv.Itoa(index + 1)})
	}

	return marks
}

func thingsOf(groups []string) []members {
	things := make([]members, 0, len(groups))

	for index, runs := range groups {
		thing := members{"name": []string{"one", "two", "three", "four"}[index]}
		if runs == "" {
			thing["missing"] = "it crashed"
		} else {
			thing["runs"] = jsontext.Value("[" + runs + "]")
		}

		things = append(things, thing)
	}

	return things
}

// AnswersOf gives all that a reading says, and wants the same each time that it is asked.
func answersOf(t *testing.T, content []byte) answers {
	t.Helper()

	read, err := Read(content)
	if err != nil {
		t.Fatalf("%s: %v", content, err)
	}

	reading, err := read.Judge()
	if err != nil {
		return answers{"line": encoded(t, err.Error()), "refused": encoded(t, saidOr(nil, err))}
	}

	got := make(answers)

	for range 3 {
		said := make(map[string]any)

		sayVerdicts(reading, said)
		saySentences(reading, said)
		sayPieces(reading, said)

		for field, answer := range said {
			before, now := got[field], encoded(t, answer)
			if before != nil && !bytes.Equal(before, now) {
				t.Errorf("%s: %s, and asked again: %s", field, before, now)
			}

			got[field] = now
		}
	}

	return got
}

// BasesOf gives the results that the rows lay theirs over, by name.
func basesOf(t *testing.T) map[string]members {
	t.Helper()

	content, err := os.ReadFile("testdata/bases.json")
	if err != nil {
		t.Fatal(err)
	}

	bases := make(map[string]members)

	err = json.Unmarshal(content, &bases)
	if err != nil {
		t.Fatal(err)
	}

	return bases
}

func encoded(t *testing.T, value any) []byte {
	t.Helper()

	content, err := json.Marshal(value, json.Deterministic(true))
	if err != nil {
		t.Fatal(err)
	}

	return content
}

func judged(t *testing.T, content []byte) *Reading {
	t.Helper()

	read, err := Read(content)
	if err != nil {
		t.Fatalf("%s: %v", content, err)
	}

	reading, err := read.Judge()
	if err != nil {
		t.Fatalf("%s: %v", content, err)
	}

	return reading
}

func lists() []string {
	return []string{"verdicts", "sentences", "pieces", "canvases"}
}

func rows[kind any](t *testing.T, name string) []kind {
	t.Helper()

	content, err := os.ReadFile("testdata/" + name) //nolint:gosec // The names are of this test.
	if err != nil {
		t.Fatal(err)
	}

	all := make([]kind, 0)

	for line := range bytes.Lines(content) {
		var one kind

		err = json.Unmarshal(line, &one, json.RejectUnknownMembers(true))
		if err != nil {
			t.Fatalf("%s: %s: %v", name, line, err)
		}

		all = append(all, one)
	}

	if len(all) == 0 {
		t.Fatalf("nothing in %s", name)
	}

	return all
}

func same(t *testing.T, name string, got, want jsontext.Value) {
	t.Helper()

	for _, value := range []*jsontext.Value{&got, &want} {
		err := value.Canonicalize()
		if err != nil {
			t.Errorf("%s: nothing is said, or no JSON: %v", name, err)

			return
		}
	}

	if !bytes.Equal(got, want) {
		t.Errorf("%s:\n got %s\nwant %s", name, got, want)
	}
}

func saidOr(value any, err error) any {
	if err == nil {
		return value
	}

	refusal, is := errors.AsType[*RefusalError](err)
	if is {
		return refused + strings.TrimPrefix(refusal.Cause.Error(), "result: ") + ": " +
			refusal.Field + ": " + refusal.Instead
	}

	start := strings.Index(err.Error(), "result: ") + len("result: ")

	return refused + strings.TrimSuffix(err.Error()[start:], `: "m"`)
}

func saySentences(reading *Reading, said map[string]any) {
	page, err := reading.Sentence()
	said["page"] = saidOr(page, err)

	alone, err := reading.SentenceAlone()
	said["alone"] = saidOr(alone, err)
}

func sayPieces(reading *Reading, said map[string]any) {
	said["title"] = reading.Title()

	foot, err := reading.Foot()
	said["foot"] = saidOr(foot, err)

	for _, medium := range []Medium{Cover, Sheet, Slide} {
		sayForms(reading, medium, said)
	}

	for name, medium := range map[string]Medium{"image": Image, "pages": Page, "poster": "poster"} {
		pieces, why := reading.Pieces(medium)
		forms := make([]members, 0, len(pieces))

		for _, piece := range pieces {
			form := members{"claim": piece.Claim, "proof": piece.Proof, "label": piece.Label}
			if piece.Zero != nil {
				form["zero"] = piece.Zero
			}

			if piece.Runs != "" {
				form["runs"] = piece.Runs
			}

			forms = append(forms, form)
		}

		said[name] = saidOr(forms, why)
	}
}

// SayForms gives the forms of a canvas, each on one line, and the first one alone: a bar parts the
// claim, the proof, the label, the runs over the zero where there are, and the zero, and a stroke
// their rows.
func sayForms(reading *Reading, medium Medium, said map[string]any) {
	pieces, err := reading.Pieces(medium)
	forms := make([]string, 0, len(pieces))

	for _, piece := range pieces {
		parts := []string{
			piece.Claim, strings.Join(piece.Proof, "/"), strings.Join(piece.Label, "/"),
		}
		if piece.Runs != "" {
			parts = append(parts, piece.Runs)
		}

		forms = append(forms, strings.Join(append(parts, strings.Join(piece.Zero, "/")), " | "))
	}

	said[string(medium)] = saidOr(forms, err)

	if err != nil {
		said[string(medium)+" line"] = err.Error()
	} else {
		said[string(medium)+" first"] = forms[0]
	}
}

func sayVerdicts(reading *Reading, said map[string]any) {
	levels, names := make([]string, 0, len(reading.Groups)), make([]string, 0, len(reading.Groups))
	signs := make([]string, 0, len(reading.Verdicts))
	verdicts := make([]string, 0, len(reading.Verdicts))

	for index := range reading.Groups {
		names = append(names, reading.Groups[index].Thing.Name)

		if reading.Groups[index].Level != nil {
			levels = append(levels, reading.written(&reading.Groups[index]))
		}
	}

	for index := range reading.Verdicts {
		verdict := &reading.Verdicts[index]
		signs = append(signs, verdict.Sign)
		verdicts = append(verdicts, strings.Join(
			[]string{string(verdict.Why), verdict.Claim, verdict.Short}, " | ",
		))
	}

	said["digits"], said["names"], said["signs"] = reading.digits, names, signs

	said["lead"], said["levels"], said["verdicts"] = reading.Lead, levels, verdicts
}
