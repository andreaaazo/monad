// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,maintidx // Test names and fixtures are the specification.
package results

import (
	"errors"
	"math/big"
	"slices"
	"strconv"
	"strings"

	"github.com/andreaaazo/monad/armorer/internal/result"
)

// Image reads the one form of an image, or wants the refusal of what compares nothing: its claim,
// its foot, and the row of each thing.
func (whole *given) image(reading *result.Reading, tally *counts) []*scan {
	pieces, err := reading.Pieces(result.Image)
	if whole.Kind != "things" || len(whole.Things) == 1 {
		tally.add("no image")

		text := whole.reads(nil, "an image")
		text.says(errors.Is(err, result.ErrImage), "of what compares nothing: %v", err)

		return []*scan{text}
	}

	if err != nil || len(pieces) != 1 || len(pieces[0].Proof) != 1 {
		return []*scan{{given: whole, fault: "no image, or other than one"}}
	}

	tally.add("an image")

	facts, piece := whole.facts(), &pieces[0]
	foot := whole.reads(facts, piece.Proof[0])
	foot.alone, foot.named = true, there(whole.sizes())
	foot.foot()

	if len(whole.Conditions) != 0 {
		foot.stops(" ")
		foot.opens(strings.TrimPrefix(whole.limited(), ", "))
	}

	foot.ends()

	rows, values := whole.rows(facts, piece.Label)
	tally.told(map[string]bool{
		"an image of its conditions": len(whole.Conditions) > 0,
		"an image with a full stop of a name": len(whole.Conditions) > 0 &&
			ofNames.MatchString(piece.Proof[0]),
		strconv.Itoa(len(whole.Things)) + " of runs that differ": strings.Contains(
			piece.Proof[0], " and of ",
		),
		"a miss that is not clear": strings.Contains(piece.Claim, ": not clear, "),
		"whose of three": len(whole.Things) > 2 &&
			strings.Contains(piece.Claim, " with "),
		"a typed name in a row": strings.Contains(strings.Join(piece.Label, ""), "`: "),
		"a row that is missing": strings.Contains(strings.Join(piece.Label, ""), ": missing"),
	})

	return append(rows, foot, whole.head(facts, piece.Claim, values))
}

// Told counts what a piece tells beside its form, so that the generator keeps on reaching it.
func (tally *counts) told(parts map[string]bool) {
	for name, is := range parts {
		if is {
			tally.add(name)
		}
	}
}

// Head reads the claim of an image: the measure, what is said of the difference, which is what one
// row less another gives, and of three things whose it is.
func (whole *given) head(facts []fact, claim string, values []shown) *scan {
	place, head := lead(facts), whole.reads(facts, claim)
	why := facts[place].why

	head.wants(whole.Measure + ": ")

	if why == result.TooLittle {
		head.wants("not clear, ")
	}

	if compares(why) && len(whole.Things) > 2 {
		said, is := strings.CutSuffix(head.rest, " with "+whole.Things[place].typed())
		head.says(is, "it does not say whose it is")
		head.rest = said
	}

	said := head.rest
	if compares(why) {
		head.short(place)
	} else {
		head.wants(whole.notCompared())
		head.ends()
	}

	if place < len(values) && (why == result.Holds || why == result.TooLittle) {
		head.agrees(strings.TrimSuffix(said, "\u00a0"+whole.Unit), values[0], values[place])
	}

	return head
}

// Typed is the name as it stands beside the value of its row.
func (one *measured) typed() string {
	if one.Code {
		return "`" + one.Name + "`"
	}

	return one.Name
}

// NotCompared writes by hand of which things an image has no result, or one run alone.
func (whole *given) notCompared() string {
	names := make(map[int][]string)
	for _, thing := range whole.Things {
		size := len(thing.values())
		names[size] = append(names[size], thing.typed())
	}

	gone, alone, one := names[0], names[1], whole.Each.One

	switch all := len(whole.Things); {
	case len(gone) == all:
		return "no result"
	case len(gone) > 0:
		return "no result with " + strings.Join(gone, " and ")
	case len(alone) == all:
		return "one " + one + "\u00a0each"
	case len(alone) == 1:
		return "only one " + one + " of " + alone[0]
	default:
		return "only one " + one + " each of " + strings.Join(alone, " and ")
	}
}

func (whole *given) limited() string {
	limits := make([]string, 1, 1+len(whole.Conditions))
	for _, condition := range whole.Conditions {
		limits = append(limits, condition.Long)
	}

	return strings.Join(limits, ", ")
}

// Pieces wants a page to be its claim with each of its two sentences, which are read by themselves,
// and the first to have its foot at the zero.
func (whole *given) pieces(reading *result.Reading) *scan {
	text, claim := whole.reads(nil, "a page"), ""
	if reading.Lead >= 0 {
		claim = reading.Verdicts[reading.Lead].Claim
	}

	pieces, refusal := reading.Pieces(result.Page)
	foot, _ := reading.Foot() //nolint:errcheck // A piece with no foot is seen in what it says.
	zeros := [][]string{{foot}, nil}

	for index, say := range []func() (string, error){reading.Sentence, reading.SentenceAlone} {
		sentence, err := say()
		if err != nil {
			text.says(len(pieces) == 0 && refusal != nil, "a page with no sentence")

			continue
		}

		text.says(index < len(pieces) && pieces[index].Claim == claim &&
			slices.Equal(pieces[index].Proof, []string{sentence}) &&
			pieces[index].Label == nil && slices.Equal(pieces[index].Zero, zeros[index]),
			"other words than its claim, its sentence and its foot")
	}

	text.checked(reading, result.Page, pieces)

	return text
}

// Checked wants each form of a piece to be taken as it is, and refused with any of its texts left
// out, unless what is left is another form.
func (text *scan) checked(reading *result.Reading, medium result.Medium, pieces []result.Piece) {
	isSame := func(one, other *result.Piece) bool {
		return one.Claim == other.Claim && slices.Equal(one.Proof, other.Proof) &&
			slices.Equal(one.Label, other.Label) && one.Runs == other.Runs &&
			slices.Equal(one.Zero, other.Zero)
	}

	for index := range pieces {
		piece := pieces[index]
		err := reading.Check(medium, &piece)
		text.says(err == nil, "its own words, refused: %v", err)

		for _, less := range []result.Piece{
			{Proof: piece.Proof, Label: piece.Label, Runs: piece.Runs, Zero: piece.Zero},
			{Claim: piece.Claim, Label: piece.Label, Runs: piece.Runs, Zero: piece.Zero},
			{Claim: piece.Claim, Proof: piece.Proof, Runs: piece.Runs, Zero: piece.Zero},
			{Claim: piece.Claim, Proof: piece.Proof, Label: piece.Label, Zero: piece.Zero},
			{Claim: piece.Claim, Proof: piece.Proof, Label: piece.Label, Runs: piece.Runs},
		} {
			isForm := slices.ContainsFunc(pieces, func(one result.Piece) bool {
				return isSame(&one, &less)
			})
			text.says(errors.Is(reading.Check(medium, &less), result.ErrPiece) != isForm,
				"taken with less than its words: %v", less)
		}
	}
}

// Rows reads the name of each thing with its value, all in as many decimals, and gives the values.
func (whole *given) rows(facts []fact, labels []string) (rows []*scan, values []shown) {
	if len(labels) != len(whole.Things) {
		return []*scan{{given: whole, fault: "a thing with no row"}}, nil
	}

	digits := noDigits

	for index, label := range labels {
		row, thing := whole.reads(facts, label), whole.Things[index]
		value := shown{Rat: new(big.Rat)}

		row.wants(thing.typed() + ": ")

		if runs := thing.values(); len(runs) == 0 {
			row.wants("missing")
		} else {
			row.digits = digits
			value = row.level()
			digits = row.digits

			if whole.Unit == "%" {
				row.unit()
			}

			row.decimals()
			row.says(value.is(levelOf(whole.Statistic, runs)), "no level of it")
		}

		row.ends()

		rows, values = append(rows, row), append(values, value)
	}

	return rows, values
}

// Foots reads the foot of a page, or wants the refusal of a kind that has none.
func (whole *given) foots(reading *result.Reading, tally *counts) *scan {
	foot, err := reading.Foot()
	text := whole.reads(whole.facts(), foot)

	if whole.Kind == "answers" || whole.Kind == "trend" {
		tally.add("a kind with no foot")
		text.says(errors.Is(err, result.ErrFoot), "a foot of %s: %v", whole.Kind, err)

		return text
	}

	tally.add("a foot")
	tally.told(map[string]bool{
		"a step from the first": strings.Contains(foot, ". Each step is from "),
		"pairs all alike":       strings.Contains(foot, ": each "),
		"a foot of one pair":    strings.HasSuffix(foot, ", one pair"),
		"pairs that differ":     strings.Contains(foot, " to ") && whole.Kind == "pairs",
		"runs beside no result": slices.Contains(whole.sizes(), 0) && slices.Max(whole.sizes()) > 0,
		"runs by name": strings.Contains(foot, "s of ") &&
			strings.Contains(foot, " with "),
	})
	text.says(err == nil, "refused: %v", err)
	text.foot()
	text.ends()

	return text
}

// Foot reads the zero, which way is better, the runs and their order, and from which level a step
// starts. Of pairs it reads the differences, which have no zero of the measure.
func (text *scan) foot() {
	if text.Kind == "pairs" {
		text.footOfPairs()

		return
	}

	text.zero()

	if text.Kind == "outcomes" {
		text.wants(", ")
		text.count(len(text.Thing.Runs))
		text.wants(", lowest first")

		return
	}

	text.runsOfEach()

	if slices.ContainsFunc(text.groups(), func(one group) bool { return !allOne(one.runs) }) {
		text.wants(", lowest first")
	}

	text.step()
}

func (text *scan) footOfPairs() {
	gaps, order := text.groups()[0].runs, ""
	least, most := slices.MinFunc(gaps, (*big.Rat).Cmp), slices.MaxFunc(gaps, (*big.Rat).Cmp)

	text.wants(text.Things[1].said() + " less " + text.Things[0].said() + ": ")

	switch {
	case len(gaps) == 1:
		text.gapUnit(text.gap(least))
	case text.takes("each "):
		low := text.gap(least)
		text.gapUnit(low)
		text.says(low.is(most), "one value of two")
	default:
		low := text.gap(least)
		text.wants(" to ")

		high := text.gap(most)
		text.spanUnit()
		text.says(low.Cmp(high.Rat) != 0, "a span of one value")

		order = ", lowest first"
	}

	text.decimals()

	if len(gaps) == 1 {
		text.wants(", one pair")
	} else {
		text.wants(", " + strconv.Itoa(len(gaps)) + "\u00a0pairs")
	}

	text.better()
	text.wants(order)
}

// Step reads from which of three things each step starts, where a drawing has one.
func (text *scan) step() {
	if len(text.Things) < 3 || !slices.ContainsFunc(text.facts, func(one fact) bool {
		return one.why == result.Holds || one.why == result.TooLittle && one.way != 0
	}) {
		return
	}

	first := text.Things[0].said()
	if text.alone {
		first = text.Things[0].typed()
	}

	text.stops(" Each step is from " + first)
}

// SpanUnit reads the unit of a span of differences: from three to one, two shares are points apart.
func (text *scan) spanUnit() {
	if text.Unit == "%" {
		text.wants("\u00a0points")
	} else {
		text.unit()
	}
}

func (text *scan) better() {
	if text.Better != "" {
		text.wants(", " + text.Better + " is better")
	}
}

// RunsOfEach reads how many runs the levels are made of. Alone, an image wants the statistic and
// each number, in the order of its rows. Under a sentence, a foot wants the one number that all
// have, or of three things each number with its name: the sentence names two in another order.
func (text *scan) runsOfEach() {
	sizes := slices.DeleteFunc(text.sizes(), func(size int) bool { return size == 0 })
	if len(sizes) == 0 {
		return
	}

	same := slices.Min(sizes) == slices.Max(sizes)

	switch {
	case same:
	case text.alone:
		text.wants(", " + text.Statistic + "s of ")
		text.eachOf(text.ofNamed())

		return
	case len(sizes) > 2,
		len(text.Things) > 2 && !compares(text.facts[lead(text.facts)].why):
		text.wants(", " + text.Statistic + "s of ")
		text.byName(there(text.sizes()), (*measured).said, " "+text.Each.One,
			"\u00a0"+text.Each.Many)

		return
	default:
		return
	}

	text.wants(", ")

	if text.alone && sizes[0] > 1 {
		text.wants(text.Statistic + " of ")
	}

	text.count(sizes[0])

	if len(sizes) > 1 {
		text.wants("\u00a0each")
	}
}

// ByName reads how many runs each of some things has, with its name, and what they are called after
// the first number.
func (text *scan) byName(places []int, name func(*measured) string, one, many string) {
	sizes, last := text.sizes(), len(places)-1

	for index, place := range places {
		if index > 0 && index < last {
			text.wants(", ")
		} else if index > 0 {
			text.wants(" and ")
		}

		if sizes[place] == 1 {
			text.wants("one" + one)
		} else {
			text.wants(strconv.Itoa(sizes[place]) + many)
		}

		text.wants(" with " + name(text.Things[place]))

		one, many = "", ""
	}
}

// There gives the places of what has a result.
func there(sizes []int) []int {
	places := make([]int, 0, len(sizes))

	for place, size := range sizes {
		if size != 0 {
			places = append(places, place)
		}
	}

	return places
}

// Others writes the numbers of runs after the first, by hand.
func others(sizes []int) string {
	said := make([]string, 0, len(sizes))
	for _, size := range sizes {
		if size == 1 {
			said = append(said, "of one")
		} else {
			said = append(said, "of "+strconv.Itoa(size))
		}
	}

	if len(said) == 1 {
		return " and " + said[0]
	}

	return ", " + strings.Join(said[:len(said)-1], ", ") + " and " + said[len(said)-1]
}

func (text *scan) zero() {
	text.wants("0")
	text.unit()
	text.better()
}

func allOne(runs []*big.Rat) bool {
	return !slices.ContainsFunc(runs, func(run *big.Rat) bool { return run.Cmp(runs[0]) != 0 })
}

func compares(why result.Why) bool {
	return why == result.Holds || why == result.Mixed || why == result.TooLittle
}
