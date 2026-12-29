// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,maintidx // Test names and fixtures are the specification.
package results

import (
	"errors"
	"math/big"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/andreaaazo/monad/armorer/internal/result"
)

// A word stands by itself between these. An underscore joins it to another, and so do the hyphens.
const (
	wordStart = `(^|[^\pL\pN_\x{2010}\x{2011}-])`
	wordEnd   = `($|[^\pL\pN_\x{2010}\x{2011}-])`
)

var (
	endsInFigure = regexp.MustCompile(`\d$`)
	ofNames      = regexp.MustCompile(`Inc\.( \p{Lu}|$)`)
	ofSpeeds     = regexp.MustCompile(
		wordStart + `(speed|rate|throughput|bandwidth|pace)` + wordEnd,
	)
	ofTimes = regexp.MustCompile(
		wordStart + `(time|wait|delay|latency|duration|seconds|minutes|hours)` + wordEnd,
	)
	ofUnits      = regexp.MustCompile(`in\.( \p{Lu}|$)`)
	startsAsTime = regexp.MustCompile(`^(ns|us|µs|μs|ms|s|min|h|d)([^\pL\pN]|$)`)
	startsAsWord = regexp.MustCompile(`^[\pL\pN]`)
)

// Pages reads the two sentences of a page, or wants the refusal of what has none.
func (whole *given) pages(reading *result.Reading, tally *counts) []*scan {
	facts, texts := whole.facts(), make([]*scan, 0, 2)

	for _, say := range []func() (string, error){reading.Sentence, reading.SentenceAlone} {
		sentence, err := say()
		text := whole.reads(facts, sentence)
		text.alone = len(texts) > 0
		texts = append(texts, text)

		switch {
		case whole.Kind == "answers" || whole.Kind == "trend":
			tally.add("a kind with no sentence")
			text.says(errors.Is(err, result.ErrSentence), "a sentence of %s: %v", whole.Kind, err)
		case whole.Phrase == "":
			tally.add("no phrase")
			text.says(errors.Is(err, result.ErrPhrase), "a sentence with no phrase: %v", err)
		default:
			text.says(err == nil, "refused: %v", err)
			text.page(reading, tally)
		}
	}

	return texts
}

// Page reads a sentence: its body, what its runs are, and nothing after.
func (text *scan) page(reading *result.Reading, tally *counts) {
	tally.add(text.form(reading))
	text.decimals()
	text.parts(tally)

	text.based()
	text.ends()
	text.says(!ofTimes.MatchString(text.Phrase) || lasts(text.Unit), "a time in %s", text.Unit)
	text.says(!ofSpeeds.MatchString(text.Phrase) || runs(text.Unit), "a speed in %s", text.Unit)
}

// Based reads what one run is made of, where the study says it.
func (text *scan) based() {
	if text.Basis != "" {
		text.wants(" Each " + text.Each.One + " is " + text.Basis + ".")
	}
}

// Agrees wants a difference to be what a person finds who subtracts the two values of the sentence:
// in the unit just that, and in per cent as much, rounded.
func (text *scan) agrees(said string, from, into shown) {
	value := text.reads(nil, strings.TrimLeft(said, "+−")).number()
	gap := new(big.Rat).Sub(into.Rat, from.Rat)
	gap.Abs(gap)

	if strings.HasSuffix(said, "%") {
		text.says(from.Sign() != 0, "%s of nothing", said)

		if from.Sign() != 0 {
			gap.Mul(gap.Quo(gap, from.Rat), big.NewRat(100, 1))
		}
	}

	text.says(value.Cmp(gap) == 0 || strings.HasSuffix(said, "%") && value.is(gap),
		"%s, and the two values give %s", said, gap.FloatString(4))
}

// AsksLeast reads the least of the rule.
func (text *scan) asksLeast() *big.Rat {
	value := text.number()
	text.says(text.Rule.Least != nil && value.Cmp(&text.Rule.Least.Rat) == 0, "another least")
	text.gapUnit(value)

	return value.Rat
}

// AsksPart reads the percent of the rule and the level that it is a part of, and gives how much
// that is.
func (text *scan) asksPart() *big.Rat {
	value, first := text.asksPercent(), levelOf(text.Statistic, text.Things[0].values())
	text.wants(" of ")

	level := text.level()
	text.unit()
	text.says(level.is(first), "a part of another level")

	return value.Mul(value, level.Quo(level.Rat, big.NewRat(100, 1)))
}

// AsksPercent reads the percent of the rule.
func (text *scan) asksPercent() *big.Rat {
	value := text.number()
	text.says(text.Rule.Percent != nil && value.Cmp(&text.Rule.Percent.Rat) == 0, "another percent")
	text.wants("%")

	return value.Rat
}

// Decimals wants those that the study asks for. Where it asks for none, they write nothing that was
// measured as none, and give the difference of two values, up to one past those of the runs. Where
// no difference is judged, of any thing, they are no more than that takes, nor fewer than the least
// number needs.
func (text *scan) decimals() {
	if text.digits == noDigits {
		text.says(len(text.numbers()) == 0, "no number was read")

		return
	}

	text.says(text.Digits == nil || text.digits == *text.Digits, "not the decimals asked for")
	text.hides(text.digits)
	text.says(text.Digits != nil || text.digits > text.places() || text.tells(text.digits),
		"two values side by side that give another difference")

	told := slices.ContainsFunc(text.facts, func(one fact) bool {
		return one.why == result.Holds || one.why == result.TooLittle
	})
	if text.Kind == "things" && text.Digits == nil && !told {
		text.says(text.digits >= text.fewest(), "%d decimals are too few", text.digits)
		text.says(text.digits <= text.places()+1, "%d decimals are too many", text.digits)
		text.says(text.digits <= text.fewest()+1 || !text.tells(text.digits-1),
			"%d decimals, and one less would do", text.digits)
	}
}

func (text *scan) compared(claim string, place int) {
	if endsInFigure.MatchString(claim) && !strings.HasSuffix(claim, text.Unit) {
		text.wants(text.Unit + " ")
	}

	text.wants(text.Phrase + ": ")

	levels := text.values(place, 0)
	into, from := levels[0], levels[1]

	text.limits()
	text.stops(" ")
	text.made()
	text.wants(" ")

	switch text.facts[place].why {
	case result.Mixed:
		text.wants("It does not hold: the " + text.Each.Many + " mix")
	case result.TooLittle:
		text.wants("It does not hold: ")
		text.missedBy(place, from, into)
	case result.Holds, result.OneRun, result.Missing:
		text.agrees(claim, from, into)
		text.wants("It holds")

		if text.alone {
			text.met(from, into)
		}
	default:
	}

	text.stops("")
}

// Count reads how many runs a level is made of.
func (text *scan) count(runs int) {
	if runs == 1 {
		text.wants("one " + text.Each.One)

		return
	}

	text.wants(strconv.Itoa(runs) + "\u00a0" + text.Each.Many)
}

// Form reads the body of a sentence by what the data asks for: what leads, what is missing, what is
// alone. It gives the name of that.
func (text *scan) form(reading *result.Reading) string {
	place := lead(text.facts)
	why := text.facts[place].why

	switch {
	case text.Kind == "outcomes":
		text.outcomes()

		return "two groups"
	case text.Kind == "pairs":
		text.pair()

		return "one pair or more"
	case place > 0 && why != result.Missing && why != result.OneRun:
		text.compared(reading.Verdicts[place-1].Claim, place)

		return "a difference"
	case slices.Contains(text.sizes(), 0):
		text.missing()

		return "nothing compared"
	case place > 0:
		text.oneRun()

		return "nothing claimed"
	default:
		text.single()

		return "one alone"
	}
}

// Gap reads a difference of a pair, whose sign is said, and gives it.
func (text *scan) gap(exact *big.Rat) shown {
	text.says(strings.HasPrefix(text.rest, "+") == (exact.Sign() > 0), "no sign of a rise")
	text.takes("+")

	value := text.level()
	text.says(value.is(exact) && value.Sign() == exact.Sign(), "another gap")

	return value
}

// GapUnit reads the unit of a difference: two shares are points apart.
func (text *scan) gapUnit(value shown) {
	if text.Unit == "%" {
		text.points(value)
	} else {
		text.unit()
	}
}

// Level reads a level, a run or a difference of a pair: all of one sentence have as many decimals.
func (text *scan) level() shown {
	value := text.number()
	if text.digits == noDigits {
		text.digits = value.digits
	}

	text.says(value.digits == text.digits, "other decimals")

	return value
}

func (text *scan) limits() {
	text.wants(text.limited())
}

// Made reads the sentence that says what the numbers before it are.
func (text *scan) made() {
	switch sizes := text.ofNamed(); {
	case slices.Max(sizes) == 1 && len(sizes) == 1:
		text.wants("One " + text.Each.One)
	case slices.Max(sizes) == 1:
		text.wants("One " + text.Each.One + "\u00a0each")
	case len(sizes) == 1:
		text.opens(text.Statistic + " of ")
		text.count(sizes[0])
	default:
		text.opens(text.Statistic + "s of ")
		text.eachOf(sizes)
	}

	text.stops("")
}

// EachOf reads how many runs some things have, one number for all where they have as many.
func (text *scan) eachOf(sizes []int) {
	text.count(sizes[0])

	if slices.Min(sizes) == slices.Max(sizes) {
		text.wants(" each")
	} else {
		text.wants(others(sizes[1:]))
	}
}

// OfNamed gives how many runs each thing has, in the order in which the words around name them. It
// is the one place where the readers take them from: a list in another order gives each thing the
// number of another.
func (text *scan) ofNamed() []int {
	sizes, named := text.sizes(), make([]int, 0, len(text.named))
	for _, place := range text.named {
		named = append(named, sizes[place])
	}

	return named
}

// Met reads the rule that a difference meets, each part of it, where no foot says it. Who subtracts
// the two values finds a percent met, or reads that it is before they are rounded, and never both.
// A least is always met by the two.
func (text *scan) met(from, into shown) {
	between, none := ": ", levelOf(text.Statistic, text.Things[0].values()).Sign() == 0
	gap := new(big.Rat).Sub(into.Rat, from.Rat)
	gap.Abs(gap)

	if text.Rule.Apart {
		text.wants(": no " + text.Each.One + " of one reaches a " + text.Each.One + " of the other")

		between = ", and "
	}

	if text.Rule.Percent != nil {
		text.wants(between + "the difference is ")

		if none || text.Unit == "%" {
			text.asksPart()
		} else {
			text.asksPercent()
		}

		text.wants(" or more")

		asked := new(big.Rat).Mul(from.Rat, &text.Rule.Percent.Rat)
		if asked.Cmp(new(big.Rat).Mul(gap, big.NewRat(100, 1))) > 0 {
			text.wants(" before rounding")
		}

		between = ", and "
	}

	if text.Rule.Least != nil {
		text.wants(between + "the difference is ")
		text.says(gap.Cmp(text.asksLeast()) >= 0, "two values under the least")
		text.wants(" or more")
	}
}

// MissedBy reads what a difference is and what the rule asks: the first is under the second.
func (text *scan) missedBy(place int, from, into shown) {
	found, start := text.facts[place], text.rest
	if found.change.Sign() == 0 {
		text.wants("the two " + text.Statistic + "s are equal")

		return
	}

	text.rest = found.sign() + text.rest
	text.difference(place)

	said, asks := strings.TrimSuffix(start, text.rest), text.asksLeast

	switch {
	case strings.HasSuffix(said, "%"):
		asks = text.asksPercent
	case text.asksShare(&found):
		asks = text.asksPart
	default:
	}

	text.agrees(said, from, into)
	text.wants(", and the rule asks ")
	text.says(text.reads(nil, said).number().Cmp(asks()) < 0, "not less than the rule asks")
}

func (text *scan) missing() {
	there, gone := make([]int, 0, awayMost), make([]int, 0, awayMost)

	for index, size := range text.sizes() {
		if size == 0 {
			gone = append(gone, index)
		} else {
			there = append(there, index)
		}
	}

	text.opens(text.Phrase)

	if len(text.Things) == 1 {
		text.limits()
		text.wants(
			": no result with " + text.Things[0].said() + ": " + text.Things[0].Missing + ".",
		)

		return
	}

	text.wants(": ")

	if len(there) == 0 {
		text.wants("no result")
	}

	text.values(there...)
	text.limits()

	if text.alone && len(there) != 0 {
		text.stops(" ")
		text.made()
	}

	for _, index := range gone {
		one := text.Things[index]
		text.stops(" No result with " + one.said() + ": " + one.Missing)
	}

	text.stops(" Nothing is compared.")
}

func (text *scan) oneRun() {
	order, alone := []int{1, 0}, text.withOneRun()
	if len(text.Things) > 2 {
		order = []int{0, 1, 2}
	}

	text.opens(text.Phrase + ": ")
	text.values(order...)
	text.limits()
	text.stops("")

	if len(alone) < len(text.Things) && (text.alone || len(text.Things) == 2) {
		text.wants(" ")
		text.made()
	}

	switch {
	case len(alone) == 1:
		text.wants(" Only one " + text.Each.One + " of " + alone[0])
	case len(alone) < len(text.Things):
		text.wants(" Only one " + text.Each.One + " each of " + strings.Join(alone, " and "))
	case text.Basis != "" && !text.alone:
		return
	default:
		text.wants(" One " + text.Each.One + " of each")
	}

	text.wants(", so nothing is claimed.")
}

// WithOneRun names each thing that was measured once.
func (whole *given) withOneRun() []string {
	alone := make([]string, 0, awayMost)

	for index, size := range whole.sizes() {
		if size == 1 {
			alone = append(alone, whole.Things[index].said())
		}
	}

	return alone
}

// IsUnit says whether a text starts with the unit of the result, or with the sign of a time.
func (whole *given) isUnit(text string) bool {
	micro := strings.NewReplacer("\u03bc", "\u00b5")
	rest, is := strings.CutPrefix(micro.Replace(text), micro.Replace(whole.Unit))

	return is && !startsAsWord.MatchString(rest) && !strings.HasPrefix(whole.Unit, "per ") ||
		startsAsTime.MatchString(text)
}

// Opens wants a text that starts a sentence, with a capital unless its first word has one, or is a
// unit.
func (text *scan) opens(part string) {
	text.wants(text.opened(part))
}

func (whole *given) opened(part string) string {
	if word := strings.Fields(part)[0]; strings.ToLower(word) != word || whole.isUnit(part) {
		return part
	}

	letters := []rune(part)

	return strings.ToUpper(string(letters[:1])) + string(letters[1:])
}

func (text *scan) outcomes() {
	text.opens(text.Phrase + " with " + text.Thing.said() + ": ")

	groups, between, last := text.groups(), "", new(big.Rat)

	for _, one := range groups {
		text.wants(between + strconv.Itoa(len(one.runs)) + " of " +
			strconv.Itoa(len(text.Thing.Runs)) + " " + text.Each.Many + ", ")

		low, high := text.span(func(exact *big.Rat) shown {
			value := text.level()
			text.says(value.is(exact), "other ends")

			return value
		}, one.runs[0], one.runs[len(one.runs)-1])
		text.unit()
		text.says(between == "" || last.Cmp(low.Rat) < 0, "two groups that touch")

		between, last = ", and ", high.Rat
	}

	text.limits()
	text.stops(" Nothing lies between.")
}

// Parts counts what a sentence tells beside its form, so that the generator keeps on reaching it.
func (text *scan) parts(tally *counts) {
	for name, told := range map[string]bool{
		"a basis":     strings.HasSuffix(text.Basis, " moves"),
		"a condition": len(text.Conditions) > 0,
		"a least alone": text.Kind == "things" && text.Rule.Least != nil &&
			text.Rule.Percent == nil,
		"a rule not apart":             text.Kind == "things" && !text.Rule.Apart,
		"decimals asked for":           text.Digits != nil,
		"a typed name":                 strings.Contains(text.whole, "`"),
		"a percent of a level":         strings.Contains(text.whole, "% of "),
		"in points":                    text.Unit == "%",
		"two equal levels":             strings.Contains(text.whole, "s are equal"),
		"before rounding":              strings.Contains(text.whole, " before rounding"),
		"before rounding, and a least": strings.Contains(text.whole, " before rounding, and "),
		"a capital kept":               strings.HasPrefix(text.whole, "eMMC"),
		"a full stop of a name":        ofNames.MatchString(text.whole),
		"a full stop of a unit":        ofUnits.MatchString(text.whole),
	} {
		if told {
			tally.add(name)
		}
	}
}

func (text *scan) pair() {
	gaps := text.groups()[0].runs

	text.opens(text.Phrase + ", " + text.Things[1].said() + " less " + text.Things[0].said() + ": ")
	text.gapUnit(text.gap(levelOf(text.Statistic, gaps)))

	if len(gaps) == 1 {
		text.wants(", one pair")
	} else {
		text.wants(
			", the " + text.Statistic + " of " + strconv.Itoa(len(gaps)) + "\u00a0pairs, ",
		)
		text.span(
			text.gap, slices.MinFunc(gaps, (*big.Rat).Cmp), slices.MaxFunc(gaps, (*big.Rat).Cmp),
		)
	}

	text.limits()
	text.stops("")
}

func (text *scan) single() {
	text.opens(text.Phrase + ": ")
	text.values(0)
	text.limits()
	text.stops(" ")
	text.made()
}

// Span reads the least and the largest of some values, or the one that they all are as written.
func (text *scan) span(
	read func(*big.Rat) shown, least, largest *big.Rat,
) (low, high shown) {
	if text.takes("each ") {
		low = read(least)
		text.says(low.is(largest), "one value of two")

		return low, low
	}

	text.wants("from ")

	low = read(least)
	text.wants(" to ")

	high = read(largest)
	text.says(low.Cmp(high.Rat) != 0, "a span of one value")

	return low, high
}

// Sizes gives how many runs each thing has.
func (whole *given) sizes() []int {
	sizes := make([]int, 0, awayMost)
	for _, thing := range whole.Things {
		sizes = append(sizes, len(thing.values()))
	}

	return sizes
}

func (text *scan) unit() {
	if text.Unit == "%" {
		text.wants("%")
	} else {
		text.wants("\u00a0" + text.Unit)
	}
}

// Values reads the level of each thing, in this order, with as many decimals as the others. Its
// unit stands beside the first, and a share says its own each time.
func (text *scan) values(places ...int) []shown {
	values, between := make([]shown, 0, len(places)), ""

	for _, place := range places {
		thing := text.Things[place]
		text.wants(between)

		value := text.level()
		if between == "" || text.Unit == "%" {
			text.unit()
		}

		text.wants(" with " + thing.said())
		text.says(value.is(levelOf(text.Statistic, thing.values())), "no level of %q", thing.Name)

		between, values = ", ", append(values, value)
		text.named = append(text.named, place)
	}

	return values
}

// Said gives a thing as a sentence names it.
func (one *measured) said() string {
	switch {
	case one.Code:
		return "`" + one.Name + "`"
	case one.Said != "":
		return one.Said
	default:
		return one.Name
	}
}
