// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Sentences stay linear; every error here already wraps a refusal.
package result

import (
	"errors"
	"math/big"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// The refusals of a sentence.
var (
	ErrPhrase   = errors.New("result: no phrase for a sentence")
	ErrSentence = errors.New("result: a kind that no sentence is written for")
)

const (
	and       = " and "
	andThen   = ", and "
	eachOne   = noBreak + memberEach
	itHolds   = "It holds"
	onePair   = "one pair"
	stop      = ". "
	twoThings = 2
	with      = " with "
)

// Sentence gives what a page says after the claim of the verdict that leads, or by itself where
// nothing is claimed.
func (reading *Reading) Sentence() (string, error) {
	return reading.sentenceWith(false)
}

// SentenceAlone gives the sentence for a page that no foot follows: it also says the rule that
// the difference meets, and what its numbers are where nothing is judged.
func (reading *Reading) SentenceAlone() (string, error) {
	return reading.sentenceWith(true)
}

// Alone names the things with one run, for which nothing is claimed, and says whether all have one.
func (reading *Reading) alone() (said string, each bool) {
	one, names := reading.Result.Each.One, make([]string, 0, len(reading.Groups))

	for index := range reading.Groups {
		if len(reading.Groups[index].Runs) == 1 {
			names = append(names, reading.Groups[index].Thing.says())
		}
	}

	switch len(names) {
	case len(reading.Groups):
		return "One " + one + " of each", true
	case 1:
		return "Only one " + one + " of " + names[0], false
	default:
		return "Only one " + one + " each of " + strings.Join(names, and), false
	}
}

// Asks says how large the rule wants a difference that misses it: the larger of the two that it may
// ask, and a percent alone only where the miss is told as one.
func (reading *Reading) asks(verdict *Verdict, miss string) string {
	switch {
	case !verdict.byShare:
		return reading.pointed(inFull(verdict.needs))
	case strings.HasSuffix(miss, percent):
		return inFull(verdict.asks) + percent
	default:
		return reading.asksPart()
	}
}

// AsksPart says the percent of the rule with the level that it is a part of.
func (reading *Reading) asksPart() string {
	return inFull(&reading.Result.Rule.Percent.Rat) + percent + " of " +
		reading.amount(reading.written(&reading.Groups[0]))
}

// Gap writes a difference of a pair with its sign, a rise too.
func (reading *Reading) gap(number *big.Rat) string {
	if number.Sign() > 0 {
		return plus + written(number, reading.digits)
	}

	return signed(number, reading.digits)
}

// Reason says why the difference does not hold, or that it does, and alone also by which rule. Of
// what is not judged it claims nothing.
func (reading *Reading) reason(verdict *Verdict, alone bool) string {
	const fails = "It does not hold: "

	switch {
	case verdict.Why == Holds && alone:
		return itHolds + ": " + strings.Join(reading.rules(), andThen) + "."
	case verdict.Why == Holds:
		return itHolds + "."
	case verdict.Why == Mixed:
		return fails + "the " + reading.Result.Each.Many + " mix."
	case verdict.Why != TooLittle:
		return "Nothing is claimed."
	case verdict.change.Sign() == 0:
		return fails + "the two " + reading.Result.Statistic + "s are equal."
	default:
		miss := reading.miss(verdict)

		return closed(fails + miss + ", and the rule asks " + reading.asks(verdict, miss))
	}
}

// Rules gives all that the rule of the study asks. A percent says what it is a part of where the
// values are shares themselves, and where the first is none.
func (reading *Reading) rules() []string {
	rule, one, rules := reading.Result.Rule, reading.Result.Each.One, make([]string, 0)

	if *rule.Apart {
		rules = append(rules, "no "+one+" of one reaches a "+one+" of the other")
	}

	if rule.Percent != nil {
		share := inFull(&rule.Percent.Rat) + percent
		if reading.Result.Unit == percent || reading.Groups[0].Level.Sign() == 0 {
			share = reading.asksPart()
		}

		rules = append(rules, "the difference is "+share+" or more"+reading.rounding())
	}

	if rule.Least != nil {
		rules = append(rules,
			"the difference is "+reading.pointed(inFull(&rule.Least.Rat))+" or more")
	}

	return rules
}

// Rounding says that the percent of the rule is asked before the levels are rounded, where these
// give less as they are written.
func (reading *Reading) rounding() string {
	_, part := reading.shown(&reading.Verdicts[reading.Lead])
	if under(part, &reading.Result.Rule.Percent.Rat) {
		return " before rounding"
	}

	return ""
}

func (reading *Reading) sayDifference(alone bool) string {
	result, verdict := reading.Result, &reading.Verdicts[reading.Lead]
	first, second := &reading.Groups[0], &reading.Groups[reading.Lead+1]
	start := result.Phrase

	if verdict.left != "" {
		start = verdict.left + " " + start
	}

	return closed(start+": "+reading.values(second, first)+result.on()) + " " +
		result.opens(result.taken(len(second.Runs), len(first.Runs))) + stop +
		reading.reason(verdict, alone)
}

func (reading *Reading) sayMissing(alone bool) string {
	phrase := reading.Result.opens(reading.Result.Phrase)
	there, gone := make([]*Group, 0), make([]string, 0)

	for index := range reading.Groups {
		group := &reading.Groups[index]
		if len(group.Runs) != 0 {
			there = append(there, group)

			continue
		}

		gone = append(gone, " result with "+group.Thing.says()+": "+group.Thing.Missing)
	}

	if len(reading.Groups) == 1 {
		return phrase + reading.Result.on() + ": no" + gone[0] + "."
	}

	said := phrase + ": no result" + reading.Result.on()

	switch {
	case len(there) == 0:
	case alone:
		said = closed(phrase+": "+reading.values(there...)+reading.Result.on()) + " " +
			reading.Result.opens(reading.Result.made(there...))
	default:
		said = phrase + ": " + reading.values(there...) + reading.Result.on()
	}

	return closed(said) + " No" + strings.Join(gone, stop+"No") + ". Nothing is compared."
}

func (reading *Reading) sayOne() string {
	result, group := reading.Result, &reading.Groups[0]

	return closed(result.opens(result.Phrase)+": "+reading.values(group)+result.on()) + " " +
		closed(result.opens(result.made(group)))
}

// SayOneRun says what the numbers are too, where they differ and no foot says it: under two things
// a foot would say it in the order of its rows, which is not that of their names here.
func (reading *Reading) sayOneRun(alone bool) string {
	result, groups := reading.Result, make([]*Group, 0, len(reading.Groups))
	for index := range reading.Groups {
		groups = append(groups, &reading.Groups[index])
	}

	if len(groups) == twoThings {
		slices.Reverse(groups)
	}

	said := closed(result.opens(result.Phrase) + ": " + reading.values(groups...) + result.on())

	few, each := reading.alone()

	switch {
	case each && !alone && result.Basis != "":
		return said
	case !each && (alone || len(groups) == twoThings):
		said += " " + closed(result.opens(result.made(groups...)))
	default:
	}

	return said + " " + few + ", so nothing is claimed."
}

func (reading *Reading) sayOutcomes() string {
	result, parts := reading.Result, make([]string, 0, len(reading.Groups))

	for index := range reading.Groups {
		runs := reading.Groups[index].Runs
		values := span(signed(runs[0], reading.digits), signed(runs[len(runs)-1], reading.digits))
		parts = append(parts, strconv.Itoa(len(runs))+" of "+strconv.Itoa(len(result.Thing.Runs))+
			" "+result.Each.Many+comma+reading.amount(values))
	}

	return closed(result.opens(result.Phrase)+with+result.Thing.says()+": "+
		strings.Join(parts, andThen)+result.on()) + " Nothing lies between."
}

func (reading *Reading) sayPairs() string {
	result, group := reading.Result, &reading.Groups[0]
	runs := sorted(group.Runs)

	count := onePair
	if len(runs) > 1 {
		count = "the " + result.Statistic + " of " + strconv.Itoa(len(runs)) + noBreak +
			string(Pairs) + comma + span(reading.gap(runs[0]), reading.gap(runs[len(runs)-1]))
	}

	return result.opens(result.Phrase) + comma + result.Things[1].says() + " less " +
		result.Things[0].says() + ": " + reading.pointed(reading.gap(group.Level)) + comma + count +
		result.on() + "."
}

func (reading *Reading) sentenceWith(alone bool) (string, error) {
	result := reading.Result

	err := result.checkSentence()
	if err != nil {
		return "", result.named(err)
	}

	var sentence string

	switch {
	case result.Kind == Outcomes:
		sentence = reading.sayOutcomes()
	case result.Kind == Pairs:
		sentence = reading.sayPairs()
	case reading.uncompared():
		sentence = reading.sayMissing(alone)
	case reading.Lead == noVerdict:
		sentence = reading.sayOne()
	case reading.Verdicts[reading.Lead].Why == OneRun:
		sentence = reading.sayOneRun(alone)
	default:
		sentence = reading.sayDifference(alone)
	}

	return sentence + result.based(), nil
}

// Judged says whether a difference is judged, whatever comes of it: each thing has runs enough.
func (reading *Reading) judged() bool {
	return reading.Lead != noVerdict &&
		!slices.Contains([]Why{Missing, OneRun}, reading.Verdicts[reading.Lead].Why)
}

// Uncompared says whether a thing has no runs and no other difference is judged.
func (reading *Reading) uncompared() bool {
	return !reading.judged() && slices.ContainsFunc(reading.Groups, func(group Group) bool {
		return len(group.Runs) == 0
	})
}

// Values gives the level of each thing. The unit stands beside the first, and a share says its own
// each time.
func (reading *Reading) values(groups ...*Group) string {
	values := make([]string, 0, len(groups))

	for index, group := range groups {
		value := reading.written(group)
		if index == 0 || reading.Result.Unit == percent {
			value = reading.amount(value)
		}

		values = append(values, value+with+group.Thing.says())
	}

	return strings.Join(values, comma)
}

func (result *Result) based() string {
	if result.Basis == "" {
		return ""
	}

	return " Each " + result.Each.One + " is " + result.Basis + "."
}

func (result *Result) checkSentence() error {
	switch {
	case result.Kind == Answers || result.Kind == Trend:
		return refuse(ErrSentence, memberKind, string(result.Kind), "only things, outcomes and "+
			"pairs have one: leave the sentence out: a yes or a no is a row of a table, and a "+
			"trend has none yet")
	case result.Phrase == "":
		return refuse(ErrPhrase, memberPhrase, "",
			addIt+`: what was measured, as "in the load" after the claim`)
	default:
		return nil
	}
}

func (result *Result) limits() string {
	limits := make([]string, 0, len(result.Conditions))
	for _, condition := range result.Conditions {
		limits = append(limits, condition.Long)
	}

	return strings.Join(limits, comma)
}

func (result *Result) on() string {
	limits := result.limits()
	if limits == "" {
		return ""
	}

	return comma + limits
}

// Made says what the levels of some things are, in the order in which they are named.
func (result *Result) made(groups ...*Group) string {
	counts := make([]int, 0, len(groups))
	for _, group := range groups {
		counts = append(counts, len(group.Runs))
	}

	switch {
	case slices.Max(counts) == 1:
		return result.ofEach(counts)
	case len(counts) == 1:
		return result.Statistic + " of " + result.Each.counted(counts[0])
	default:
		return result.taken(counts...)
	}
}

// Opens starts a sentence with a capital, but for a first word that has one, or that is a unit:
// "mW" is not "MW", and "ms" is not "Ms". A space that does not break ends a word too.
func (result *Result) opens(text string) string {
	word := strings.Fields(text)[0]
	if strings.ContainsFunc(word, unicode.IsUpper) || result.startsInUnit(text) {
		return text
	}

	first, size := utf8.DecodeRuneInString(text)

	return string(unicode.ToUpper(first)) + text[size:]
}

// StartsInUnit says whether a text starts with the unit of the result, or with the sign of a time.
// A unit that starts with "per" starts with a word.
func (result *Result) startsInUnit(text string) bool {
	rest, is := strings.CutPrefix(oneMicro(text), oneMicro(result.Unit))
	next, _ := utf8.DecodeRuneInString(rest)

	return is && !rate(result.Unit) && !unicode.IsLetter(next) && !unicode.IsNumber(next) ||
		signs.MatchString(text)
}

// Taken says what the levels of some things are made of, in the order in which they are named.
func (result *Result) taken(counts ...int) string {
	parts := []string{result.Statistic + "s of " + result.Each.counted(counts[0])}

	if slices.Min(counts) == slices.Max(counts) {
		return parts[0] + " " + memberEach
	}

	for _, count := range counts[1:] {
		parts = append(parts, "of "+spelled(count))
	}

	return listed(parts)
}

func (noun *Noun) counted(number int) string {
	if number == 1 {
		return spelled(number) + " " + noun.One
	}

	return spelled(number) + noBreak + noun.Many
}

// Says gives the name of a thing as a sentence says it: a typed one stands in backquotes.
func (thing *Thing) says() string {
	if thing.Said != "" && !thing.Code {
		return thing.Said
	}

	return thing.typed()
}

// Typed gives the name of a thing as it stands beside its value.
func (thing *Thing) typed() string {
	if thing.Code {
		return backquote + thing.Name + backquote
	}

	return thing.Name
}

// Closed gives a sentence its full stop, which its last word may have already: "Acme Inc.", "in.".
func closed(sentence string) string {
	return strings.TrimSuffix(sentence, ".") + "."
}

// Listed joins two parts or more, the last with "and".
func listed(parts []string) string {
	last := len(parts) - 1

	return strings.Join(parts[:last], comma) + and + parts[last]
}

// Span says from which value to which, or the one that they all are.
func span(first, last string) string {
	if first == last {
		return "each " + first
	}

	return "from " + first + " to " + last
}

// Spelled gives a count: one is a word, since a figure alone reads as a value.
func spelled(number int) string {
	if number == 1 {
		return "one"
	}

	return strconv.Itoa(number)
}
