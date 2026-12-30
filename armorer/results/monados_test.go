// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and fixtures are the specification.
package results

import (
	"encoding/json/v2"
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/armorer/internal/result"
)

const (
	monados = "monados.json"
	says    = "testdata/monados/says.json"
)

type (
	entry struct {
		Results map[string]map[string]sampled `json:"results"`
	}
	sampled struct {
		Samples map[string][]any `json:"samples"`
		Better  string           `json:"better"`
		Unit    string           `json:"unit"`
	}
	condition struct {
		Long  string `json:"long"`
		Short string `json:"short"`
	}
	published struct {
		whole      members
		part       string
		measure    string
		conditions []condition
	}
	piece struct {
		medium, part, measure, said string
	}
	register struct {
		Aside      map[string]map[string][]string    `json:"aside"`
		Conditions map[string]map[string][]condition `json:"conditions"`
		Limits     map[string][]condition            `json:"limits"`
		Phrases    map[string]members                `json:"phrases"`
		Words      map[string]members                `json:"words"`
		Each       members                           `json:"each"`
		Rule       members                           `json:"rule"`
		Schema     string                            `json:"$schema"`
		Statistic  string                            `json:"statistic"`
		Things     []members                         `json:"things"`
	}
)

func TestPublishedResultsAreToldApart(t *testing.T) {
	t.Parallel()

	places := make(map[string]string)

	for _, one := range publishedResults(t) {
		for _, said := range one.told(t) {
			if other, there := places[said]; there {
				t.Errorf("%q is said of %s and of %s", said, other, one.part)
			}

			places[said] = one.part
		}
	}
}

// Told gives what must be said of no other result: its measure with its conditions, long and short,
// its phrase with the long ones, and the title that the data puts together.
func (one *published) told(t *testing.T) []string {
	t.Helper()

	long, short := make([]string, 0, awayMost), make([]string, 0, awayMost)
	for _, condition := range one.conditions {
		long, short = append(long, condition.Long), append(short, condition.Short)
	}

	told := []string{
		fmt.Sprint(one.measure, long), fmt.Sprint(one.measure, " in short ", short),
	}
	if phrase := one.whole["phrase"]; phrase != nil {
		told = append(told, fmt.Sprint(phrase, long))
	}

	title := readingOf(t, encoded(t, one.whole)).Title()
	if asks := strings.HasSuffix(title, "?"); asks != (one.whole["kind"] == "answers") {
		t.Errorf("a yes or a no is asked, and nothing else is: %q", title)
	}

	return append(told, title)
}

func TestPublishedResultsFollowTheContract(t *testing.T) {
	t.Parallel()

	schema, whys, kinds := readContract(t), make(map[string]int), make(map[string]int)

	for _, one := range publishedResults(t) {
		content := encoded(t, one.whole)

		err := schema.refuses(content)
		if err != nil {
			t.Errorf("%s, %s: %v", one.part, one.measure, err)
		}

		for _, verdict := range readingOf(t, content).Verdicts {
			whys[string(verdict.Why)]++
		}

		kinds[fmt.Sprint(one.whole["kind"])]++
	}

	counted(t, "verdicts", whys, map[string]int{
		"holds": 72, "mixed": 45, "one run": 26, "too little": 11,
	})
	counted(t, "results", kinds, map[string]int{"answers": 11, "things": 143})
}

func TestPublishedResultsSayWhatIsListed(t *testing.T) {
	t.Parallel()

	listed, all := make(map[string]string), make(map[string]int)
	decodeFile(t, says, &listed)

	for name, one := range publishedPieces(t) {
		all[one.medium]++

		if want, there := listed[name]; there && one.said != want {
			t.Errorf("%s:\n got %s\nwant %s", name, one.said, want)
		}

		delete(listed, name)
	}

	for name := range listed {
		t.Errorf("no result says %q", name)
	}

	counted(t, "pieces", all, map[string]int{
		"cover": 126, "image": 143, "page": 41, "sheet": 126, "slide": 126, "title": 154,
	})
}

func TestEachTableAndEachMeasureHasAListedPiece(t *testing.T) {
	t.Parallel()

	listed, read := make(map[string]string), make(map[string]bool)
	decodeFile(t, says, &listed)

	for name, one := range publishedPieces(t) {
		of := []string{"table " + one.part}
		if slices.Contains([]string{"cover", "page", "slide", "title"}, one.medium) {
			of = append(of, one.medium+", table "+one.part, one.medium+", "+one.measure)
		}

		for _, place := range of {
			read[place] = read[place] || listed[name] != ""
		}
	}

	for place, there := range read {
		if !there {
			t.Errorf("no piece is listed of %s", place)
		}
	}
}

func TestRegisterFollowsItsSchema(t *testing.T) {
	t.Parallel()

	held, content := contractSchema{held: resolved(t, "monados.schema.json")}, readFile(t, monados)

	err := held.refuses(content)
	if err != nil {
		t.Error(err)
	}
}

func TestRegisterRefusesWhatItDoesNotKnow(t *testing.T) {
	t.Parallel()

	var held members
	decodeFile(t, monados, &held)

	schema := contractSchema{held: resolved(t, "monados.schema.json")}

	for _, place := range recordsOf("", held) {
		held = nil
		decodeFile(t, monados, &held)

		path := strings.Split(place+"/zz", "/")[1:]
		if schema.refuses(encoded(t, edited(t, held, path, true))) == nil {
			t.Errorf("%s takes a member that is not there", place)
		}
	}
}

func TestRegisterHasTheWordsOfEachResultAndNoMore(t *testing.T) {
	t.Parallel()

	held, measures := readRegister(t), make(map[string]bool)

	for _, one := range publishedResults(t) {
		measures[one.measure] = true

		things, _ := one.whole["things"].([]members) //nolint:errcheck,revive // It is made here.
		runs, _ := things[0]["runs"].([]any)         //nolint:errcheck,revive // It is made here.

		if held.Words[one.measure] == nil && len(things) == 2 && len(runs) > 1 {
			t.Errorf("%s, %s: no words", one.part, one.measure)
		}
	}

	for _, name := range slices.Concat(
		slices.Collect(maps.Keys(held.Words)),
		slices.Collect(maps.Keys(held.Phrases)),
		slices.Collect(maps.Keys(held.Limits)),
	) {
		if !measures[name] {
			t.Errorf("%s: words of no result", name)
		}
	}
}

func counted(t *testing.T, what string, got, want map[string]int) {
	t.Helper()

	if !maps.Equal(got, want) {
		t.Errorf("%s: %v, want %v", what, got, want)
	}
}

// FirstForms gives the first form of a result on each medium, and its title, and wants the check of
// a piece to take every form.
func firstForms(t *testing.T, reading *result.Reading) map[string]string {
	t.Helper()

	first := make(map[string]string)

	for _, medium := range []result.Medium{
		result.Image, result.Page, result.Slide, result.Sheet, result.Cover,
	} {
		pieces, err := reading.Pieces(medium)
		if err != nil {
			continue
		}

		for index := range pieces {
			err = reading.Check(medium, &pieces[index])
			if err != nil {
				t.Errorf("%s: %v", medium, err)
			}
		}

		words := slices.Concat([]string{pieces[0].Claim}, pieces[0].Proof, pieces[0].Label)
		first[string(medium)] = strings.ReplaceAll(strings.Join(words, " | "), "\u00a0", " ")
	}

	first["title"] = reading.Title()

	return first
}

func readingOf(t *testing.T, content []byte) *result.Reading {
	t.Helper()

	read, err := result.Read(content)
	if err != nil {
		t.Fatal(err)
	}

	reading, err := read.Judge()
	if err != nil {
		t.Fatal(err)
	}

	return reading
}

// PublishedPieces gives the first form of each piece of each result, by its medium, its table and
// its measure.
func publishedPieces(t *testing.T) map[string]piece {
	t.Helper()

	all := make(map[string]piece)

	for _, one := range publishedResults(t) {
		for medium, said := range firstForms(t, readingOf(t, encoded(t, one.whole))) {
			name := medium + ", " + one.part + ", " + one.measure
			all[name] = piece{medium, one.part, one.measure, said}
		}
	}

	return all
}

// PublishedResults lays the register over the newest entry of each study of monados.
func publishedResults(t *testing.T) []published {
	t.Helper()

	held := readRegister(t)
	all := make([]published, 0, len(held.Words)*len(held.Conditions))

	for study, parts := range held.Conditions {
		var one entry

		err := json.Unmarshal(readFile(t, "testdata/monados/"+study+".jsonl"), &one)
		if err != nil {
			t.Fatalf("%s: %v", study, err)
		}

		for part, measures := range one.Results {
			all = append(
				all,
				held.table(t, held.Aside[study][part], measures, part, parts[part])...,
			)
		}
	}

	return all
}

func readRegister(t *testing.T) *register {
	t.Helper()

	held := new(register)
	decodeFile(t, monados, held)

	return held
}

func (held *register) result(t *testing.T, name string, measure *sampled) members {
	t.Helper()

	things := held.sampledThings(measure.Samples)
	if len(things) != len(measure.Samples) {
		t.Fatalf("%s: a system that the register does not name", name)
	}

	whole := members{
		"kind": "things", "measure": name, "better": measure.Better, "things": things,
	}

	if measure.Unit == "" {
		whole["kind"] = "answers"

		return whole
	}

	whole["unit"], whole["each"] = measure.Unit, held.Each
	whole["rule"], whole["statistic"] = held.Rule, held.Statistic
	maps.Copy(whole, held.Phrases[name])

	if words := held.Words[name]; words != nil && len(things) == 2 {
		whole["words"] = words
	}

	return whole
}

func (held *register) sampledThings(samples map[string][]any) []members {
	things := make([]members, 0, len(samples))

	for _, system := range held.Things {
		column := fmt.Sprint(system["name"])
		if system["code"] != nil {
			column = "`" + column + "`"
		}

		runs, there := samples[column]
		if !there {
			continue
		}

		thing := maps.Clone(system)
		if _, answered := runs[0].(bool); answered {
			thing["answer"] = !slices.Contains(runs, any(false))
		} else {
			thing["runs"] = runs
		}

		things = append(things, thing)
	}

	return things
}

func (held *register) table(
	t *testing.T, aside []string, measures map[string]sampled, part string, conditions []condition,
) []published {
	t.Helper()

	if conditions == nil {
		t.Fatalf("%s: no conditions", part)
	}

	all := make([]published, 0, len(measures))

	for name, measure := range measures {
		for _, system := range aside {
			if measure.Samples[system] == nil {
				t.Fatalf("%s, %s: nothing of %s to leave out", part, name, system)
			}

			delete(measure.Samples, system)
		}

		whole := held.result(t, name, &measure)
		limits := slices.Concat(held.Limits[name], conditions)
		whole["conditions"] = limits
		all = append(all, published{whole, part, name, limits})
	}

	return all
}
