// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Checks stay linear; every error here already wraps a refusal.
package result

import (
	"errors"
	"strings"
)

// The refusals of a piece that a result cannot fill.
var (
	ErrImage  = errors.New("result: nothing that an image compares")
	ErrMedium = errors.New("result: no medium of a piece")
)

// Medium is where a piece is met alone.
type Medium string

// The media of a piece: the image of a README, and a page.
const (
	Image Medium = "image"
	Page  Medium = "page"
)

// Piece is all the words of one piece: its claim, what proves it, and the name of each thing with
// its value where no sentence says them.
type Piece struct {
	Claim string
	Proof []string
	Label []string
}

// Pieces gives the words of a piece, in each form that it may take: a page has its sentence above a
// foot, or alone.
func (reading *Reading) Pieces(medium Medium) ([]Piece, error) {
	switch medium {
	case Image:
		return reading.image()
	case Page:
		return reading.pages()
	default:
		return nil, about(ErrMedium, string(medium))
	}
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

	pieces := make([]Piece, 0, 2)

	for _, say := range []func() (string, error){reading.Sentence, reading.SentenceAlone} {
		sentence, err := say()
		if err != nil {
			return nil, err
		}

		pieces = append(pieces, Piece{Claim: claim, Proof: []string{sentence}})
	}

	return pieces, nil
}
