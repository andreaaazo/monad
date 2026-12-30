// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Sentences stay linear; every error here already wraps a refusal.
package result

import (
	"errors"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// The refusals of a canvas that a result cannot fill.
var (
	ErrClaimless = errors.New("result: nothing that a canvas claims")
	ErrCover     = errors.New("result: a cover that does not say how it was measured")
	ErrTwo       = errors.New("result: a canvas compares two things")
	ErrUnworded  = errors.New("result: no words for a canvas")
)

// MostRows is how many rows a cover has under its claim: what proves it, and how it was measured.
const mostRows = 4

// Spoken is a result as a slide, a sheet and a cover say it, with the words that the data chose:
// word and way are those of the study, and more is the one that goes with a unit.
type spoken struct {
	*Reading

	verdict *Verdict
	words   *Words
	first   string
	second  string
	number  string
	more    string
	word    string
	way     string
	asShare bool
}

func (reading *Reading) checkCanvas() error {
	result := reading.Result

	switch {
	case result.Kind != Things:
		return refuse(ErrTwo, memberKind, string(result.Kind),
			"only things have one: outcomes and pairs have a page, a yes or a no is a row of a "+
				"table, and a trend has none yet")
	case len(reading.Groups) != twoThings:
		return refuse(ErrTwo, string(Things), strconv.Itoa(len(reading.Groups)),
			"write a page of them, or a result of two")
	case !reading.judged():
		return refuse(ErrClaimless, string(Things), string(reading.Verdicts[0].Why),
			"give each thing two runs at least, or write a page, which claims nothing")
	case result.Words == nil:
		return refuse(ErrUnworded, memberWords, "", addIt)
	default:
		return nil
	}
}

// Speak chooses the words of a canvas. A difference that is told as a share, or not at all, takes
// those of the study; one in the unit takes more, less or fewer, which go with any unit.
func (reading *Reading) speak() (*spoken, error) {
	err := reading.checkCanvas()
	if err != nil {
		return nil, reading.Result.named(err)
	}

	verdict, words := &reading.Verdicts[0], reading.Result.Words
	change, digits, share := reading.figure(verdict)
	said := &spoken{
		Reading: reading, verdict: verdict, words: words, asShare: share,
		first: reading.Groups[0].Thing.brief(), second: reading.Groups[1].Thing.brief(),
		number: written(change, digits),
		more:   less, word: words.Direction[0], way: words.Ways[0],
	}

	if words.Direction[0] == fewer {
		said.more = fewer
	}

	if verdict.Sign == plus {
		said.more, said.word, said.way = more, words.Direction[1], words.Ways[1]
	}

	return said, nil
}

// Asked says how large the rule wants the difference to be, of one that misses it and of one that
// meets it.
func (said *spoken) asked() string {
	verdict, miss := said.verdict, ""

	if verdict.Why != Holds {
		return said.asks(verdict, said.miss(verdict))
	}

	if said.asShare || said.Result.Unit != percent && verdict.from.Sign() != 0 {
		miss = percent
	}

	asked := said.asks(verdict, miss)
	if verdict.byShare {
		asked += said.rounding()
	}

	return asked
}

// Bare gives a level with no unit, but for a share, which has its sign each time.
func (said *spoken) bare(group *Group) string {
	if said.Result.Unit == percent {
		return said.amount(said.written(group))
	}

	return said.written(group)
}

func (said *spoken) claim() string {
	switch {
	case said.verdict.Why != Holds:
		return notClear
	case said.asShare:
		return said.number + percent
	default:
		return said.number
	}
}

// Counted is what a cover says of how its result was measured: in its label, and how many runs
// there are over its zero, where the label leaves them out.
type counted struct {
	runs  string
	label []string
}

// Covers gives each form of a cover that has room, the fullest first: what gives way is what the
// levels are, then how many runs there are, which go over the zero, then to the page that a cover
// leads to. A unit that starts with per stands among them where what proves the claim leaves it
// out.
func (said *spoken) covers() ([]Piece, error) {
	measured := said.measured()
	pieces := make([]Piece, 0, len(measured))

	for _, one := range measured {
		pieces = append(pieces, said.coversWith(one)...)
	}

	if len(pieces) == 0 {
		return nil, said.Result.named(refuse(ErrCover, memberConditions, "",
			"add one, or as many runs of each thing: a cover has no room for two numbers of runs"))
	}

	return pieces, nil
}

// CoversWith gives the forms of a cover whose label is made of some items, after the unit where the
// proof leaves it out.
func (said *spoken) coversWith(one counted) []Piece {
	zero, pieces := said.zeros("", said.order(), ""), make([]Piece, 0)
	bare := said.cuts(one.label)
	full := said.cuts(append([]string{said.Result.Unit}, one.label...))

	for index := range full {
		for _, proof := range said.proofs() {
			labels := bare
			if said.leavesRate(proof) {
				labels = full
			}

			if index < len(labels) && len(proof)+len(labels[index]) <= mostRows {
				pieces = append(pieces, Piece{
					Claim: said.claim(), Proof: proof, Label: labels[index],
					Runs: one.runs, Zero: zero,
				})
			}
		}
	}

	return pieces
}

// Cuts gives a row whole, then cut in two after each of its items, the narrowest first.
func (said *spoken) cuts(items []string) [][]string {
	split := make([][]string, 0, len(items))

	for index := 1; index < len(items); index++ {
		split = append(split, []string{
			said.Result.opens(strings.Join(items[:index], comma)) + ",",
			strings.Join(items[index:], comma),
		})
	}

	widest := func(rows []string) int {
		return max(utf8.RuneCountInString(rows[0]), utf8.RuneCountInString(rows[1]))
	}

	slices.SortStableFunc(split, func(one, two []string) int { return widest(one) - widest(two) })

	return slices.Concat([][]string{{said.Result.opens(strings.Join(items, comma))}}, split)
}

// Each says what a line is and what a value is, and whose the runs are where they differ.
func (said *spoken) each() string {
	result, first, second := said.Result, len(said.Groups[0].Runs), len(said.Groups[1].Runs)

	runs := "the " + strconv.Itoa(first)
	if first != second {
		runs = "its " + result.Each.Many + comma + listed([]string{
			strconv.Itoa(second) + with + said.second, strconv.Itoa(first) + with + said.first,
		})
	}

	return closed("Each line is a "+result.Each.One+", from the lowest; each value is the "+
		result.Statistic+" of "+runs) + result.based()
}

// Fill puts the word of the data in a phrase, and the unit of the difference.
func (said *spoken) fill(phrase, word string) string {
	return strings.NewReplacer(wordPlace, word, unitPlace, said.unit()).Replace(phrase)
}

// LeavesRate says whether the proof of a cover leaves out a unit that starts with per, which the
// phrases may leave to the label. A name that holds the unit says it of no value.
func (said *spoken) leavesRate(proof []string) bool {
	names := strings.NewReplacer(said.first+": ", "", said.second+": ", "")
	told := proof[0] + " " + names.Replace(strings.Join(proof[1:], " "))

	return rate(said.Result.Unit) && standing(folded(told), folded(said.Result.Unit)) == nowhere
}

// Limits gives what must be true for the result to be true, first what the phrases leave out.
func (said *spoken) limits() []Forms {
	limits := make([]Forms, 0, 1+len(said.Result.Conditions))
	if said.words.When != nil {
		limits = append(limits, *said.words.When)
	}

	return append(limits, said.Result.Conditions...)
}

// Measured gives the items of a cover that say how it was measured, the fullest first: how many
// runs each thing has, where they are as many, and what must be true.
func (said *spoken) measured() []counted {
	runs, limits := len(said.Groups[0].Runs), said.limits()
	last := make([]string, 0, len(limits))

	for _, limit := range limits {
		last = append(last, limit.Short)
	}

	measured := []counted{{label: last}}

	if runs == len(said.Groups[1].Runs) {
		count := strconv.Itoa(runs) + " " + said.Result.Each.Many
		measured = []counted{
			{label: append([]string{said.Result.Statistic + " of " + count}, last...)},
			{label: append([]string{count}, last...)},
			{label: last, runs: count},
			{label: last},
		}
	}

	return slices.DeleteFunc(measured, func(one counted) bool { return len(one.label) == 0 })
}

// Proofs gives what stands under the claim of a cover: the phrase, with the unit, and each value
// with its name, on one row or on two.
func (said *spoken) proofs() [][]string {
	first, second := said.bare(&said.Groups[0]), said.bare(&said.Groups[1])
	open, tail := "", ""

	if said.verdict.Why != Holds {
		open = "if "
	}

	if said.Result.Unit != percent && said.words.unitFilled() {
		tail = comma + said.Result.Unit
	}

	row := said.second + ": " + second + comma + said.first + ": " + first
	rows := []string{
		said.second + ": " + said.value(&said.Groups[1]) + ",",
		said.first + ": " + said.value(&said.Groups[0]),
	}
	gap := open + said.fill(said.words.Difference, said.more) + ":"
	share := open + said.fill(said.words.Percent, said.word)

	own := [][]string{{share + tail + ":", row}, slices.Concat([]string{share + ":"}, rows)}
	plain := [][]string{{gap, row}, slices.Concat([]string{gap}, rows)}

	switch {
	case said.verdict.Why == Holds && !said.asShare:
		return plain
	case said.word == said.more:
		return slices.CompactFunc(
			[][]string{own[0], plain[0], own[1], plain[1]}, slices.Equal[[]string],
		)
	default:
		return slices.Concat(own, plain)
	}
}

func (said *spoken) reason() string {
	result := said.Result

	switch {
	case said.verdict.Why == Mixed:
		return "The " + result.Each.Many + " of the two mix."
	case said.verdict.change.Sign() == 0:
		return "The two " + result.Statistic + "s are equal."
	case said.verdict.Why != Holds:
		return closed("They are less than " + said.asked() + " apart")
	case *result.Rule.Apart:
		return "No " + result.Each.One + " of " + said.first + " is as " + said.way + "."
	default:
		return closed("The rule asks " + said.asked())
	}
}

// Slides gives each form of a slide, which has room for all that it says: which way is better
// stands at the zero, or gives way to it and stands beside what a line is.
func (said *spoken) slides() []Piece {
	wish, unit := said.Result.wish(), said.Result.Unit
	pieces := said.slidesWith(said.each(), said.zeros(unit, wish))

	if wish == "" {
		return pieces
	}

	return append(pieces, said.slidesWith(
		said.each()+" "+said.Result.opens(wish)+".", said.zeros(unit, ""),
	)...)
}

func (said *spoken) slidesWith(how string, zero []string) []Piece {
	told, label := said.told(), []string{how}
	pieces := make([]Piece, 0, len(told))

	if limits := said.limits(); len(limits) != 0 {
		long := make([]string, 0, len(limits))
		for _, limit := range limits {
			long = append(long, limit.Long)
		}

		label = append(label, closed(said.Result.opens(strings.Join(long, comma))))
	}

	for _, proof := range told {
		pieces = append(pieces, Piece{
			Claim: proof[0], Proof: proof[1:], Label: label, Zero: zero,
		})
	}

	return pieces
}

// Told gives the claim of a slide and the sentence that goes on from it: the claim takes the word
// that the data chose, or leaves it to the sentence, and the unit too where it has no room.
func (said *spoken) told() [][]string {
	whole := said.fill(said.words.Whole, said.word)
	first, second := said.bare(&said.Groups[0]), said.bare(&said.Groups[1])

	pair := said.value(&said.Groups[1]) + ", not " + first
	if first == second {
		pair = said.value(&said.Groups[1]) + " with both"
	}

	end := closed(with+said.second+" than with "+said.first+": "+pair) + " " + said.reason()

	if said.verdict.Why != Holds {
		return [][]string{{notClear, "if " + said.words.Verb + " " + whole + end}}
	}

	claim, unit := said.claim(), ""
	if !said.asShare && said.words.unitFilled() {
		unit = " " + said.unit()
	}

	word, rest, _ := strings.Cut(whole, " ")
	told := [][]string{{claim + unit + " " + word, rest + end}, {claim + unit, whole + end}}

	if unit != "" {
		told = append(told, []string{claim, unit[1:] + " " + whole + end})
	}

	return told
}

// Unit gives the unit of the difference as it is claimed: two shares are points apart, or one
// point.
func (said *spoken) unit() string {
	if said.verdict.Why != Holds {
		return said.Result.apart("")
	}

	return said.Result.apart(said.number)
}

// Value gives a level with its unit, but where the phrases say it.
func (said *spoken) value(group *Group) string {
	if said.words.unitFilled() {
		return said.amount(said.written(group))
	}

	return said.bare(group)
}

// Zeros gives what stands at the zero, with each of some words after it. A level that is none
// stands there itself, and leaves room for the unit alone.
func (said *spoken) zeros(unit string, asides ...string) []string {
	zero, isTaken := "0", slices.ContainsFunc(said.Groups, func(group Group) bool {
		return group.Level.Sign() == 0
	})

	switch {
	case isTaken && unit == "":
		return []string{zero}
	case isTaken:
		zero = unit
	case unit != "":
		zero = said.amount(zero)
	default:
	}

	zeros := make([]string, 0, len(asides))
	for _, aside := range asides {
		zeros = append(zeros, joined(zero, aside))
	}

	return slices.Compact(zeros)
}

// Brief gives the name of a thing as a canvas says it.
func (thing *Thing) brief() string {
	if thing.Short != "" {
		return thing.Short
	}

	return thing.typed()
}
