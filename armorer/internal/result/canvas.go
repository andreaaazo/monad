// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Checks stay linear; every error here already wraps a refusal.
package result

import (
	"errors"
	"slices"
	"strconv"
	"strings"
)

// The refusals of a piece that a result cannot fill, or that says other words than its result.
var (
	ErrImage  = errors.New("result: nothing that an image compares")
	ErrMedium = errors.New("result: no medium of a piece")
	ErrPiece  = errors.New("result: a piece of other words")
)

// Medium is where a piece is met alone.
type Medium string

// The media of a piece: the cover of a link, the image of a README, a page, a sheet of A4 and a
// slide.
const (
	Cover Medium = "cover"
	Image Medium = "image"
	Page  Medium = "page"
	Sheet Medium = "sheet"
	Slide Medium = "slide"
)

// Piece is all the words of one piece: its claim, what proves it, what stands beside it, and what
// stands at the zero. The label of an image has the name of each thing with its value, and that of
// a canvas says how the result was measured. At the zero a page has its whole foot, and a canvas
// one or two forms of a few words, the first where there is room. A cover whose label leaves out
// how many runs there are may say it over the zero.
type Piece struct {
	Claim string
	Proof []string
	Label []string
	Runs  string
	Zero  []string
}

// Check wants a piece to be one of the forms that its result has on a medium, word for word, and
// refuses it by the words that it leaves out of the form it is closest to, and by those it adds.
func (reading *Reading) Check(medium Medium, piece *Piece) error {
	forms, err := reading.Pieces(medium)
	if err != nil {
		return err
	}

	lost, added := forms[0].lost(piece), piece.lost(&forms[0])

	for index := range forms {
		if forms[index].equals(piece) {
			return nil
		}

		out, over := forms[index].lost(piece), piece.lost(&forms[index])
		if len(out)+len(over) < len(lost)+len(added) {
			lost, added = out, over
		}
	}

	instead := "write one of its forms to the letter, spaces too"
	if len(lost) != 0 {
		instead += "; it leaves out " + quoted(lost)
	}

	if len(added) != 0 {
		instead += "; it adds " + quoted(added)
	}

	return reading.Result.named(&RefusalError{
		Cause: ErrPiece, Field: "the " + string(medium), Found: piece.Claim, Instead: instead,
	})
}

// Pieces gives the words of a piece, in each form that it may take, the fullest first. A page has
// its sentence above a foot, or alone.
func (reading *Reading) Pieces(medium Medium) ([]Piece, error) {
	switch medium {
	case Cover, Sheet, Slide:
		return reading.canvases(medium)
	case Image:
		return reading.image()
	case Page:
		return reading.pages()
	default:
		return nil, about(ErrMedium, string(medium))
	}
}

func (reading *Reading) canvases(medium Medium) ([]Piece, error) {
	said, err := reading.speak()
	if err != nil {
		return nil, err
	}

	if medium == Cover {
		return said.covers()
	}

	pieces := said.slides()
	if medium == Sheet {
		for index := range pieces {
			pieces[index].Label = headed(pieces[index].Label)
		}
	}

	return pieces, nil
}

func (reading *Reading) checkImage() error {
	result := reading.Result

	switch {
	case result.Kind != Things:
		return refuse(ErrImage, memberKind, string(result.Kind),
			"only things have one: outcomes and pairs have a page, a yes or a no is a row of a "+
				"table, and a trend has none yet")
	case len(reading.Groups) == 1:
		return refuse(ErrImage, string(Things), "",
			"add the thing that this one is compared with, or write a page, which has a sentence")
	default:
		return nil
	}
}

// Image gives the words of an image that travels alone: whose the difference is, of three, and in
// its foot what the levels are and the conditions, since no sentence stands beside it.
func (reading *Reading) image() ([]Piece, error) {
	err := reading.checkImage()
	if err != nil {
		return nil, reading.Result.named(err)
	}

	verdict := &reading.Verdicts[reading.Lead]
	claim := reading.Result.Measure + ": "

	if verdict.Why == TooLittle {
		claim += "not clear, "
	}

	if reading.judged() {
		claim += verdict.Short
	} else {
		claim += reading.notCompared()
	}

	if reading.judged() && len(reading.Groups) > twoThings {
		claim += with + reading.Groups[reading.Lead+1].Thing.typed()
	}

	foot := reading.under(reading.countAlone(), reading.Groups[0].Thing.typed())
	if limits := reading.Result.limits(); limits != "" {
		foot = closed(foot) + " " + reading.Result.opens(limits)
	}

	return []Piece{{Claim: claim, Proof: []string{foot}, Label: reading.labels()}}, nil
}

// NotCompared says of which things there is no result, or else only one run, as a row names them.
func (reading *Reading) notCompared() string {
	gone, alone := make([]string, 0), make([]string, 0)

	for index := range reading.Groups {
		group := &reading.Groups[index]
		switch len(group.Runs) {
		case 0:
			gone = append(gone, group.Thing.typed())
		case 1:
			alone = append(alone, group.Thing.typed())
		default:
		}
	}

	all, one := len(reading.Groups), "one "+reading.Result.Each.One

	switch {
	case len(gone) == all:
		return "no result"
	case len(gone) != 0:
		return "no result" + with + strings.Join(gone, and)
	case len(alone) == all:
		return one + eachOne
	case len(alone) == 1:
		return "only " + one + " of " + alone[0]
	default:
		return "only " + one + " each of " + strings.Join(alone, and)
	}
}

func (reading *Reading) labels() []string {
	labels := make([]string, 0, len(reading.Groups))

	for index := range reading.Groups {
		group := &reading.Groups[index]

		value := string(Missing)
		if group.Level != nil {
			value = reading.written(group)
			if reading.Result.Unit == percent {
				value = reading.amount(value)
			}
		}

		labels = append(labels, group.Thing.typed()+": "+value)
	}

	return labels
}

func (reading *Reading) pages() ([]Piece, error) {
	claim := ""
	if reading.Lead != noVerdict {
		claim = reading.Verdicts[reading.Lead].Claim
	}

	above, err := reading.Sentence()
	if err != nil {
		return nil, err
	}

	alone, err := reading.SentenceAlone()
	if err != nil {
		return nil, err
	}

	foot, err := reading.Foot()
	if err != nil {
		return nil, err
	}

	return []Piece{
		{Claim: claim, Proof: []string{above}, Zero: []string{foot}},
		{Claim: claim, Proof: []string{alone}},
	}, nil
}

func (piece *Piece) equals(other *Piece) bool {
	return piece.Claim == other.Claim && slices.Equal(piece.Proof, other.Proof) &&
		slices.Equal(piece.Label, other.Label) && piece.Runs == other.Runs &&
		slices.Equal(piece.Zero, other.Zero)
}

// Lost gives the words of a piece that another one leaves out, in their order.
func (piece *Piece) lost(other *Piece) []string {
	there := make(map[string]int)
	for _, word := range other.words() {
		there[word]++
	}

	return slices.DeleteFunc(piece.words(), func(word string) bool {
		there[word]--

		return there[word] >= 0
	})
}

func (piece *Piece) words() []string {
	rows := slices.Concat(
		[]string{piece.Claim}, piece.Proof, piece.Label, []string{piece.Runs}, piece.Zero,
	)

	return strings.Fields(strings.Join(rows, " "))
}

func quoted(words []string) string {
	list := make([]string, 0, len(words))
	for _, word := range words {
		list = append(list, strconv.Quote(word))
	}

	return strings.Join(list, comma)
}

// Headed gives the labels of a slide as a sheet has them, each under its heading.
func headed(labels []string) []string {
	heads, rows := []string{"How it was measured", "The conditions"}, make([]string, 0, len(labels))
	for index, label := range labels {
		rows = append(rows, heads[index], label)
	}

	return rows
}
