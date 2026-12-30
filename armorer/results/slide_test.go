// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,maintidx // Test names and fixtures are the specification.
package results

import (
	"errors"
	"fmt"
	"math/big"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/andreaaazo/monad/armorer/internal/result"
)

// RowsOfACover is how many rows a cover has under its claim.
const rowsOfACover = 4

var deniedByHand = regexp.MustCompile(
	`(?i)\b(no|not|never|hardly|times|rather than|a third|percent|fails? to|` +
		`stop(s|ped)? being)\b|` +
		`n['ʼ´]t\b|fold\b`,
)

// Canvases reads each form of a cover, a sheet or a slide, or wants the refusal of what has none.
func (whole *given) canvases(
	reading *result.Reading, medium result.Medium, tally *counts,
) []*scan {
	pieces, err := reading.Pieces(medium)
	all, facts := whole.reads(nil, string(medium)), whole.facts()

	if refusal := whole.noCanvas(facts, medium); refusal != nil {
		tally.add("no " + string(medium))

		if errors.Is(refusal, result.ErrCover) {
			tally.add("no cover alone")
		}

		all.says(errors.Is(err, refusal), "of what has none: %v", err)

		return []*scan{all}
	}

	tally.add("a " + string(medium))
	all.says(err == nil && len(pieces) != 0, "refused: %v", err)
	all.checked(reading, medium, pieces)
	all.says(!deniedByHand.MatchString(strings.Join(whole.phrases(), ";")),
		"a phrase that denies the word of the data, or multiplies it")

	texts, forms := []*scan{all}, make(map[string]bool)

	for index := range pieces {
		piece, read := &pieces[index], whole.slid
		form := fmt.Sprintf("%q", *piece)
		all.says(!forms[form], "one form twice")
		forms[form] = true

		if medium == result.Cover {
			read = whole.covered
		}

		texts = append(texts, read(facts, piece, tally)...)
	}

	if medium == result.Cover {
		all.says(whole.countsRuns(pieces), "a cover that leaves its runs out, and has them nowhere")
	}

	return texts
}

// MissesAsShare says whether a difference that misses a percent is told as one: it is under 100%,
// and so is the number that it rounds to, or else the percent that the rule asks.
func (whole *given) missesAsShare(found *fact) bool {
	whole100 := big.NewRat(100, 1)

	return whole.asksShare(found) && found.part != nil && whole.Unit != "%" &&
		found.part.Cmp(whole100) < 0 &&
		(rounded(found.part, 0).Cmp(whole100) < 0 || whole.Rule.Percent.Cmp(whole100) <= 0)
}

// NoCanvas gives the refusal of a result that a canvas cannot say.
func (whole *given) noCanvas(facts []fact, medium result.Medium) error {
	switch {
	case whole.Kind != "things" || len(whole.Things) != 2:
		return result.ErrTwo
	case !compares(facts[1].why):
		return result.ErrClaimless
	case whole.Words == nil:
		return result.ErrUnworded
	case medium == result.Cover && len(whole.Things[0].Runs) != len(whole.Things[1].Runs) &&
		len(whole.shorts()) == 0:
		return result.ErrCover
	default:
		return nil
	}
}

// Covered reads one form of a cover: the claim with its proof, how it was measured, and its zero.
func (whole *given) covered(facts []fact, piece *result.Piece, tally *counts) []*scan {
	head := whole.reads(facts, piece.Claim+" "+strings.Join(piece.Proof, " "))
	taken := head.cover(piece, tally)
	label := whole.reads(facts, strings.Join(piece.Label, " "))
	zero := whole.reads(nil, strings.Join(piece.Zero, "/"))

	label.says(
		slices.Contains(whole.howMeasured(head.whole), label.whole),
		"not how it was measured",
	)
	label.says(len(piece.Proof)+len(piece.Label) <= rowsOfACover, "a row too many")
	tally.told(map[string]bool{
		"a cover of two rows of levels": len(piece.Proof) == 3,
		"a cover cut in two":            len(piece.Label) == 2,
		"a cover with its runs over":    piece.Runs != "",
	})
	label.says(piece.Runs == "" || piece.Runs == whole.count() && whole.leavesRuns(piece),
		"another number of runs over the zero")

	zero.wants("0")

	if !taken && slices.ContainsFunc(whole.Things, func(one *measured) bool {
		return !allOne(one.values())
	}) {
		zero.wants(", lowest first/0")
	}

	zero.ends()

	return []*scan{head, label, zero}
}

// Slid reads one form of a slide, or of a sheet, which has headings: the claim with its proof, how
// it was measured, on what, and its zero.
func (whole *given) slid(facts []fact, piece *result.Piece, tally *counts) []*scan {
	label := piece.Label
	if label[0] == "How it was measured" {
		label = slices.DeleteFunc(slices.Clone(label), func(row string) bool {
			return row == "How it was measured" || row == "The conditions"
		})
	}

	head := whole.reads(facts, piece.Claim+" "+strings.Join(piece.Proof, " "))
	taken := head.slide(piece, tally)
	how, zero := whole.reads(facts, strings.Join(label, " ")), whole.reads(
		nil,
		strings.Join(piece.Zero, "/"),
	)
	how.named = head.named

	if taken {
		zero.wants(whole.Unit)
	} else {
		zero.wants("0")
		zero.unit()
	}

	wish := whole.Better + " is better"
	isBeside := how.how() && whole.Better != ""

	if whole.Better != "" && !isBeside {
		zero.wants(", " + wish)
	}

	zero.ends()

	return []*scan{head, how, zero}
}

// CountsRuns wants as many covers with their runs over the zero as with their runs nowhere, and
// none of either where the two things have not as many.
func (whole *given) countsRuns(pieces []result.Piece) bool {
	nowhere, over := 0, 0

	for index := range pieces {
		switch piece := &pieces[index]; {
		case piece.Runs != "":
			over++
		case whole.leavesRuns(piece):
			nowhere++
		default:
		}
	}

	return over == nowhere
}

// LeavesRuns says whether the label of a cover leaves out a number of runs that both things have.
func (whole *given) leavesRuns(piece *result.Piece) bool {
	return len(whole.Things[0].Runs) == len(whole.Things[1].Runs) &&
		!strings.Contains(strings.Join(piece.Label, " "), whole.count())
}

func (whole *given) count() string {
	return strconv.Itoa(len(whole.Things[0].Runs)) + " " + whole.Each.Many
}

// HowMeasured gives by hand each row that a cover may have: how many runs, where both have as many,
// with their statistic or without, and each condition. A unit that starts with per stands first,
// but where the claim said it, past the names that hold it.
func (whole *given) howMeasured(claim string) []string {
	count, rows := whole.count(), make([]string, 0, 3)
	counts := []string{whole.Statistic + " of " + count, count, ""}
	inNames := strings.Count(whole.Things[0].brief()+"/"+whole.Things[1].brief(), whole.Unit)

	if len(whole.Things[0].Runs) != len(whole.Things[1].Runs) {
		counts = counts[2:]
	}

	for _, count := range counts {
		items := slices.Concat([]string{count}, whole.shorts())
		if count == "" {
			items = items[1:]
		}

		if len(items) == 0 {
			continue
		}

		if strings.HasPrefix(whole.Unit, "per ") && strings.Count(claim, whole.Unit) == inNames {
			items = slices.Concat([]string{whole.Unit}, items)
		}

		rows = append(rows, whole.opened(strings.Join(items, ", ")))
	}

	return rows
}

func (whole *given) shorts() []string {
	shorts := make([]string, 0, 1+len(whole.Conditions))
	if whole.Words.When != nil {
		shorts = append(shorts, whole.Words.When.Short)
	}

	for _, condition := range whole.Conditions {
		shorts = append(shorts, condition.Short)
	}

	return shorts
}

// Brief is the name of a thing on a canvas.
func (one *measured) brief() string {
	if one.Short != "" {
		return one.Short
	}

	return one.typed()
}

// Asked reads how much the rule asks of the first value, as a percent alone where the miss is told
// as a share, and says whether two values, as they are written, are as far apart.
func (text *scan) asked(from, into shown) bool {
	found := &text.facts[1]
	gap := new(big.Rat).Sub(into.Rat, from.Rat)
	gap.Abs(gap)

	isPercent := text.missesAsShare(found)
	if found.why == result.Holds {
		isPercent = found.part != nil && text.Unit != "%"
	}

	switch {
	case !text.asksShare(found):
		return gap.Cmp(text.asksLeast()) >= 0
	case !isPercent:
		return gap.Cmp(text.asksPart()) >= 0
	default:
		asked := text.asksPercent()

		return gap.Mul(gap, big.NewRat(100, 1)).Cmp(asked.Mul(asked, from.Rat)) >= 0
	}
}

// CanvasParts counts what the words of a canvas tell beside their form.
func (text *scan) canvasParts(piece *result.Piece, tally *counts) {
	isUnclear, isShare := piece.Claim == notClear, strings.Contains(piece.Claim, "%")

	tally.told(map[string]bool{
		"a canvas not clear":    isUnclear,
		"a canvas with a basis": text.Basis != "",
		"a canvas with a share": isShare,
		"a canvas with a difference in the unit": !isUnclear && !isShare &&
			text.Unit != "%",
		"a canvas in points":                      strings.Contains(text.whole, " points "),
		"a canvas of one point":                   strings.Contains(text.whole, " point "),
		"a canvas whose unit is typed":            text.isTyped(),
		"a canvas of a unit that starts with per": strings.HasPrefix(text.Unit, "per "),
		"a canvas of a typed name":                strings.Contains(text.whole, "`"),
		"a canvas of a short name":                text.Things[0].Short != "",
		"a canvas of two equal levels":            strings.Contains(text.whole, "s are equal"),
		"a canvas that says what the rule asks":   strings.Contains(text.whole, ". The rule asks "),
		"a canvas before rounding":                strings.Contains(text.whole, " before rounding"),
		"a canvas of runs that differ": len(text.Things[0].Runs) !=
			len(text.Things[1].Runs),
		"a canvas with a full stop of a name": strings.Contains(text.whole, "Inc. "),
	})
}

// Cover reads the claim of a cover and its proof, and says whether a level is written as none.
func (text *scan) cover(piece *result.Piece, tally *counts) (isNone bool) {
	said, tail := text.figure(piece.Claim), ":"
	isInRow := len(piece.Proof) == 2

	if isInRow && !text.isTyped() && text.Unit != "%" {
		tail = ", " + text.Unit + ":"
	}

	words, way := text.Words, max(text.facts[1].way, 0)
	own := text.filled(words.Percent, words.Direction[way], piece.Claim) + tail

	isOwn := (said == "" || strings.HasSuffix(said, "%")) && text.takes(own)
	if isOwn {
		text.turned(words.Direction)
	} else {
		text.wants(text.filled(words.Difference, text.plain(), piece.Claim) + ":")
	}

	tally.told(map[string]bool{
		"a cover in the words of the study": isOwn, "a cover in plain words": !isOwn,
	})
	text.wants(" ")

	into := text.beside(1, len(piece.Proof))
	text.wants(", ")

	from := text.beside(0, len(piece.Proof))
	text.closes(said, from, into)
	text.canvasParts(piece, tally)

	return from.Sign() == 0 || into.Sign() == 0
}

// Beside reads a name with its level, and with its unit where each has a row of its own, under the
// one of the phrase.
func (text *scan) beside(place, rows int) shown {
	thing := text.Things[place]
	text.wants(thing.brief() + ": ")

	value := text.level()
	if text.Unit == "%" || rows == 3 && !text.isTyped() {
		text.unit()
	}

	text.says(value.is(levelOf(text.Statistic, thing.values())), "no level of %q", thing.Name)
	text.named = append(text.named, place)

	return value
}

// Closes reads the end of a piece, whose difference is the one of its two values.
func (text *scan) closes(said string, from, into shown) {
	text.ends()

	if said != "" {
		text.agrees(said, from, into)
	}

	text.decimals()
}

// Figure reads the difference that a canvas claims, with no sign, since its words say which way, or
// that nothing is clear.
func (text *scan) figure(claim string) string {
	if text.facts[1].why != result.Holds {
		text.says(claim == notClear, "it is not clear")
		text.wants(notClear + " if ")

		return ""
	}

	start := text.rest
	text.change(1)

	said := strings.TrimSuffix(start, text.rest)
	text.wants(" ")
	text.says(strings.HasPrefix(claim, said), "a claim with no figure")

	return said
}

// Filled puts by hand a word in a phrase, and the unit of the difference that is claimed.
func (whole *given) filled(phrase, word, claim string) string {
	unit := whole.Unit
	if unit == "%" {
		unit = pointsOf(claim)
	}

	return strings.Replace(strings.Replace(phrase, "{word}", word, 1), "{unit}", unit, 1)
}

// How reads what a line and a value are, whose the runs are, and each condition. It says whether it
// has which way is better too.
func (text *scan) how() (isBetter bool) {
	text.wants("Each line is a " + text.Each.One + ", from the lowest; each value is the " +
		text.Statistic + " of ")

	if sizes := text.sizes(); sizes[0] == sizes[1] {
		text.wants("the " + strconv.Itoa(sizes[0]))
	} else {
		text.wants("its " + text.Each.Many + ", ")
		text.byName(text.named, (*measured).brief, "", "")
	}

	text.stops("")
	text.based()

	if text.Better != "" {
		isBetter = text.takes(" " + text.opened(text.Better+" is better") + ".")
	}

	longs := make([]string, 0, 1+len(text.Conditions))
	if text.Words.When != nil {
		longs = append(longs, text.Words.When.Long)
	}

	for _, condition := range text.Conditions {
		longs = append(longs, condition.Long)
	}

	if len(longs) != 0 {
		text.wants(" ")
		text.opens(strings.Join(longs, ", "))
		text.stops("")
	}

	text.ends()

	return isBetter
}

func (whole *given) isTyped() bool {
	return !strings.Contains(whole.Words.Difference, "{unit}")
}

// Plain gives the word that goes with any unit: more, less, or fewer where the study counts.
func (text *scan) plain() string {
	switch {
	case text.facts[1].way > 0:
		return "more"
	case text.Words.Direction[0] == "fewer":
		return "fewer"
	default:
		return "less"
	}
}

// Reason reads why a difference holds, or does not: what it says of the two values is true of them
// as they are written.
func (text *scan) reason(from, into shown) {
	switch found := &text.facts[1]; {
	case found.why == result.Mixed:
		text.wants("The " + text.Each.Many + " of the two mix")
	case found.change.Sign() == 0:
		text.wants("The two " + text.Statistic + "s are equal")
	case found.why == result.TooLittle:
		text.wants("They are less than ")
		text.says(!text.asked(from, into), "two values as far apart as the rule asks")
		text.wants(" apart")
	case text.Rule.Apart:
		text.wants("No " + text.Each.One + " of " + text.Things[0].brief() + " is as " +
			text.Words.Ways[max(found.way, 0)])
		text.turned(text.Words.Ways)
	default:
		text.wants("The rule asks ")

		if !text.asked(from, into) {
			text.wants(" before rounding")
		}
	}

	text.stops("")
}

// Slide reads the claim of a slide and the sentence that goes on from it, and says whether a level
// is written as none.
func (text *scan) slide(piece *result.Piece, tally *counts) (isNone bool) {
	word := text.Words.Direction[max(text.facts[1].way, 0)]
	said := text.starts(word, piece.Claim)

	text.wants(text.filled(text.Words.Whole, word, piece.Claim))
	text.turned(text.Words.Direction)
	text.wants(" with " + text.Things[1].brief() + " than with " + text.Things[0].brief() + ": ")

	text.named = []int{1, 0}
	into := text.level()

	if !text.isTyped() {
		text.unit()
	}

	from := into

	if !text.takes(" with both") {
		text.wants(", not ")

		from = text.level()
		text.says(text.Unit != "%" || text.takes("%"), "a share with no sign")
		text.says(from.Cmp(into.Rat) != 0, "one value of two")
	}

	for place, value := range []shown{from, into} {
		text.says(value.is(levelOf(text.Statistic, text.Things[place].values())),
			"no level of %q", text.Things[place].Name)
	}

	text.stops(" ")
	text.reason(from, into)
	text.closes(said, from, into)
	text.canvasParts(piece, tally)

	isNone = from.Sign() == 0 || into.Sign() == 0
	tally.told(map[string]bool{"a canvas of a level that is none": isNone})

	return isNone
}

// Starts reads the claim of a slide, which ends after its figure, its unit or its word, and gives
// the figure.
func (text *scan) starts(word, claim string) string {
	said := text.figure(claim)
	claims := []string{notClear}

	switch {
	case said == "":
		text.wants(text.Words.Verb + " ")
	case !strings.HasSuffix(said, "%") && !text.isTyped():
		unit := text.filled("{unit}", "", claim)
		text.wants(unit + " ")

		claims = []string{said, said + " " + unit, said + " " + unit + " " + word}
	default:
		claims = []string{said, said + " " + word}
	}

	text.says(slices.Contains(claims, claim), "a claim that ends elsewhere: %q", claim)

	return said
}

// Turned wants the word that the study writes for the way of the values to be true of them: a pair
// may stand the wrong way round.
func (text *scan) turned(pair []string) {
	way := text.facts[1].way
	word := pair[max(way, 0)]

	text.says(way == 0 || text.isSo(word, way > 0), "%q, and the values went the other way", word)
}
