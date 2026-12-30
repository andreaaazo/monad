// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package register writes, as a page to read, the words that a person typed of the results of a
// study: no check knows whether they are true.
//
//nolint:maintidx,wrapcheck // Checks stay linear; every error here already names its cause.
package register

import (
	"cmp"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/andreaaazo/monad/armorer/internal/result"
)

const (
	backquote        = "`"
	betweenCells     = " | "
	betweenItems     = "; "
	bothWords        = 2
	memberConditions = "conditions"
	memberThings     = "things"
	memberWords      = "words"
	ofName           = "%s: %w"
	wordPlace        = "{word}"
)

var (
	// ErrNone says that a register has nothing under one of the members that the page shows.
	ErrNone = errors.New("nothing to read")
	// ErrPair says that a measure has not two words, the one of the lower value and the other.
	ErrPair = errors.New("not two words")
	// ErrWords says that a text is not there, or holds a sign that would break the table.
	ErrWords = errors.New("no words that a row can hold")
)

type (
	// Held is a register. What the page leaves out has its name here too: a member that nobody
	// placed stops the page, and is not left out unseen.
	held struct {
		Conditions map[string]map[string][]result.Forms `json:"conditions"`
		Limits     map[string][]result.Forms            `json:"limits"`
		Words      map[string]result.Words              `json:"words"`
		Things     []result.Thing                       `json:"things"`

		Aside     jsontext.Value `json:"aside"`
		Each      jsontext.Value `json:"each"`
		Phrases   jsontext.Value `json:"phrases"`
		Rule      jsontext.Value `json:"rule"`
		Schema    jsontext.Value `json:"$schema"`
		Statistic jsontext.Value `json:"statistic"`
	}

	table struct {
		name  string
		about string
		heads []string
		rows  [][]string
	}
)

// Write gives the page of a register: the opening, then what was measured, the conditions in short
// and the names of the systems, each text once.
func Write(opening string, content []byte) ([]byte, error) {
	register := new(held)

	err := json.Unmarshal(content, register, json.RejectUnknownMembers(true))
	if err != nil {
		return nil, err
	}

	text := []byte(opening)

	for _, give := range []func() (*table, error){
		register.measured, register.conditions, register.names,
	} {
		shown, wrong := give()
		if wrong != nil {
			return nil, wrong
		}

		text = shown.write(text)
	}

	return text, nil
}

func (shown *table) filled(member string) (*table, error) {
	if len(shown.rows) == 0 {
		return nil, fmt.Errorf(ofName, member, ErrNone)
	}

	return shown, nil
}

func (shown *table) write(text []byte) []byte {
	text = append(text, "\n## "+shown.name+"\n\n"+shown.about+"\n\n"+row(shown.heads)+
		"|"+strings.Repeat(" --- |", len(shown.heads))+"\n"...)
	for _, cells := range shown.rows {
		text = append(text, row(cells)...)
	}

	return text
}

func (register *held) conditions() (*table, error) {
	places, err := register.places()
	if err != nil {
		return nil, err
	}

	shown := &table{
		name: "The conditions, in short",
		about: "Each beside its long form, with what it is said of: the tables, each after its " +
			"study, and the measures.",
		heads: []string{"In short", "Whole", "Said of"},
	}

	for _, forms := range slices.SortedFunc(maps.Keys(places), inOrder) {
		said := places[forms]
		slices.Sort(said)

		err = check(said[0], append([]string{forms.Short, forms.Long}, said...)...)
		if err != nil {
			return nil, err
		}

		shown.rows = append(shown.rows, []string{
			forms.Short, forms.Long, strings.Join(said, betweenItems),
		})
	}

	return shown, nil
}

func inOrder(one, other result.Forms) int {
	return cmp.Or(strings.Compare(one.Short, other.Short), strings.Compare(one.Long, other.Long))
}

func (register *held) measured() (*table, error) {
	shown := &table{
		name: "What was measured",
		about: "Each phrase with the word of a lower value and with that of a higher one, and as " +
			"it starts where no difference holds.",
		heads: []string{"Measure", "Lower", "Higher", "Where no difference holds"},
	}

	for _, measure := range slices.Sorted(maps.Keys(register.Words)) {
		words := register.Words[measure]
		if len(words.Direction) != bothWords {
			return nil, fmt.Errorf(ofName, measure, ErrPair)
		}

		lower := strings.ReplaceAll(words.Whole, wordPlace, words.Direction[0])
		higher := strings.ReplaceAll(words.Whole, wordPlace, words.Direction[1])

		err := check(
			measure, measure, words.Whole, words.Verb, words.Direction[0], words.Direction[1],
		)
		if err != nil {
			return nil, err
		}

		shown.rows = append(shown.rows, []string{
			measure, lower, higher, "not clear if " + words.Verb + " " + lower,
		})
	}

	return shown.filled(memberWords)
}

func (register *held) names() (*table, error) {
	shown := &table{
		name:  "The names of the systems",
		about: "Each as a canvas says it, as a page does, and as its column has it.",
		heads: []string{"On a canvas", "On a page", "In a column"},
	}

	for index := range register.Things {
		thing := &register.Things[index]

		err := check(memberThings, thing.Name)
		if err != nil {
			return nil, err
		}

		name, said := thing.Name, thing.Said
		if thing.Code {
			name, said = backquote+name+backquote, ""
		}

		cells := []string{cmp.Or(thing.Short, name), cmp.Or(said, name), name}

		err = check(thing.Name, cells...)
		if err != nil {
			return nil, err
		}

		shown.rows = append(shown.rows, cells)
	}

	return shown.filled(memberThings)
}

// Places gives each condition with what it is said of: the tables, each after its study, and the
// measures.
func (register *held) places() (map[result.Forms][]string, error) {
	places := make(map[result.Forms][]string)
	add := func(place string, forms ...result.Forms) {
		for _, one := range forms {
			places[one] = append(places[one], place)
		}
	}

	for study, tables := range register.Conditions {
		for name, forms := range tables {
			add(study+": "+name, forms...)
		}
	}

	if len(places) == 0 {
		return nil, fmt.Errorf(ofName, memberConditions, ErrNone)
	}

	for measure, forms := range register.Limits {
		add(measure, forms...)
	}

	for measure, words := range register.Words {
		if words.When != nil {
			add(measure, *words.When)
		}
	}

	return places, nil
}

func check(place string, texts ...string) error {
	for _, one := range texts {
		if strings.TrimSpace(one) == "" || strings.ContainsAny(one, "|<\r\n") {
			return fmt.Errorf("%s, %q: %w", place, one, ErrWords)
		}
	}

	return nil
}

func row(cells []string) string {
	return "| " + strings.Join(cells, betweenCells) + " |\n"
}
