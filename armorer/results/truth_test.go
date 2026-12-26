// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,maintidx // Test names and fixtures are the specification.
package results

import (
	"math/big"
	"slices"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/armorer/internal/result"
)

type (
	fact struct {
		from   *big.Rat
		level  *big.Rat
		change *big.Rat
		part   *big.Rat
		why    result.Why
		way    int
	}
	// Group is what one level stands for.
	group struct {
		name string
		runs []*big.Rat
	}
)

// FuzzEveryWordIsTrue reads each sentence of a random result, and compares it with what the data
// says.
func FuzzEveryWordIsTrue(f *testing.F) {
	added := addRandomResults(f)

	tally := newCounts()

	f.Fuzz(func(t *testing.T, content []byte) {
		t.Parallel()
		checkTexts(t, encoded(t, randomResult(content)), tally)
	})
	f.Cleanup(func() { tally.check(f, added, seen()...) })
}

// TestEveryWordIsTrueOfWhatWasFound reads again each random result that found a fault.
func TestEveryWordIsTrueOfWhatWasFound(t *testing.T) {
	t.Parallel()

	for name, whole := range foundResults(t) {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			checkTexts(t, whole, newCounts())
		})
	}
}

func checkTexts(t *testing.T, whole []byte, tally *counts) {
	t.Helper()
	t.Logf("%s", whole)
	tally.add(allTried)

	for _, texts := range textsOf(t, whole, tally, nil) {
		for _, text := range texts {
			if text.fault != "" {
				t.Error(strings.ReplaceAll(text.fault, "\u00a0", " "))
			}
		}
	}
}

func levelOf(statistic string, runs []*big.Rat) *big.Rat {
	count, sum := len(runs), new(big.Rat)

	if statistic == "mean" {
		for _, run := range runs {
			sum.Add(sum, run)
		}

		return sum.Mul(sum, big.NewRat(1, int64(count)))
	}

	ordered := slices.SortedFunc(slices.Values(runs), (*big.Rat).Cmp)

	return sum.Mul(sum.Add(ordered[(count-1)/2], ordered[count/2]), big.NewRat(1, 2))
}

func seen() []string {
	return []string{
		"refused", "answers", "outcomes", "pairs", "things", "trend",
		"digits refused", "groups refused", "most refused", "a share with a decimal",
		string(result.Holds), string(result.Mixed), string(result.TooLittle),
		string(result.OneRun), string(result.Missing),
		"a difference", "a kind with no sentence", "no phrase", "nothing claimed",
		"nothing compared", "one alone", "one pair or more", "two groups",
		"a basis", "a condition", "a least alone", "a rule not apart", "decimals asked for",
		"a typed name", "a percent of a level", "in points", "two equal levels",
		"before rounding", "before rounding, and a least", "a capital kept",
		"a full stop of a name", "a full stop of a unit", "an image with a full stop of a name",
		"a title of a trend", "no title for how it ends", "a title of another difference",
		"a title that holds", "a kind with no foot", "a foot", "no image", "an image",
		"an image of its conditions", "2 of runs that differ", "3 of runs that differ",
		"a miss that is not clear",
		"whose of three", "a typed name in a row", "a row that is missing", "a step from the first",
		"pairs all alike", "a foot of one pair", "pairs that differ", "runs beside no result",
		"runs by name",
		"no cover", "no sheet", "no slide", "a cover", "a sheet", "a slide",
		"no cover alone", "a canvas not clear", "a canvas with a share",
		"a canvas with a basis", "a canvas with a difference in the unit",
		"a canvas in points", "a canvas of one point",
		"a canvas whose unit is typed", "a canvas of a unit that starts with per",
		"a canvas of runs that differ", "a canvas of a level that is none",
		"a canvas of two equal levels", "a canvas that says what the rule asks",
		"a canvas before rounding", "a canvas of a typed name", "a canvas of a short name",
		"a canvas with a full stop of a name", "a cover of two rows of levels",
		"a cover in the words of the study", "a cover in plain words", "a cover cut in two",
	}
}

// TextsOf reads all that is written of a result, by its pieces, or what a slip makes of each text.
func textsOf(
	t *testing.T, whole []byte, tally *counts, slip func(text string) string,
) map[string][]*scan {
	t.Helper()

	read, err := result.Read(whole)
	if err != nil {
		tally.add("refused")

		return nil
	}

	held := decoded(t, whole)
	held.slip = slip

	reading, err := read.Judge()
	if err != nil {
		return map[string][]*scan{"refusal": {held.obeys(read, err, tally)}}
	}

	tally.add(held.Kind)

	if held.Kind == "outcomes" && len(held.groups()[0].runs) == 0 {
		return map[string][]*scan{"verdicts": {{given: held, fault: "it has one group"}}}
	}

	pages, foot := held.pages(reading, tally), []*scan{held.foots(reading, tally)}
	image := held.image(reading, tally)

	cover := held.canvases(reading, result.Cover, tally)
	sheet := held.canvases(reading, result.Sheet, tally)
	slide := held.canvases(reading, result.Slide, tally)

	for _, one := range slices.Concat(foot, image, cover, sheet, slide) {
		one.matches(pages[0])
	}

	return map[string][]*scan{
		"cover": cover, "sheet": sheet, "slide": slide,
		"verdicts": held.verdicts(reading, tally),
		"levels":   held.levels(read, reading, tally),
		"sentence": pages,
		"foot":     foot,
		"image":    image,
		"title":    {held.titled(reading, tally)},
		"page":     {held.pieces(reading)},
	}
}

// Ends gives the first values of a series and its last ones, as many as the claims say.
func (whole *given) ends(name string) (first, last []*big.Rat) {
	place := slices.IndexFunc(whole.Series, func(one *measured) bool { return one.Name == name })
	values := whole.Series[place].values()

	return values[:whole.Claims.Ends], values[len(values)-whole.Claims.Ends:]
}

func (whole *given) fact(first, second []*big.Rat) fact {
	if len(first) == 0 || len(second) == 0 {
		return fact{why: result.Missing}
	}

	start, level := levelOf(whole.Statistic, first), levelOf(whole.Statistic, second)
	change := new(big.Rat).Sub(level, start)
	found := fact{from: start, level: level, way: change.Sign(), change: change.Abs(change)}

	if start.Sign() != 0 {
		found.part = new(big.Rat).Quo(change, start)
		found.part.Mul(found.part, big.NewRat(100, 1))
	}

	switch {
	case len(first) == 1 || len(second) == 1:
		found.why = result.OneRun
	case whole.Rule.Apart && !apart(first, second):
		found.why = result.Mixed
	case found.reaches(whole.Rule):
		found.why = result.Holds
	default:
		found.why = result.TooLittle
	}

	return found
}

// Facts gives the difference of each thing from the first, or of each series claimed from its
// start. The first is of nothing.
func (whole *given) facts() []fact {
	facts, groups := make([]fact, 1, awayMost), whole.groups()

	if whole.Kind == "things" {
		for _, group := range groups[1:] {
			facts = append(facts, whole.fact(groups[0].runs, group.runs))
		}
	}

	if whole.Kind == "trend" {
		for ends := range slices.Chunk(groups, 2) {
			facts = append(facts, whole.fact(ends[0].runs, ends[1].runs))
		}
	}

	return facts
}

// Groups gives the runs that each level stands for, and whose they are, in the order of the
// reading.
func (whole *given) groups() []group {
	groups := make([]group, 0, awayMost)

	switch {
	case whole.Kind == "things":
		for _, thing := range whole.Things {
			groups = append(groups, group{thing.Name, thing.values()})
		}
	case whole.Kind == "outcomes":
		name, runs := whole.Thing.Name, slices.SortedFunc(
			slices.Values(whole.Thing.values()), (*big.Rat).Cmp,
		)
		place := cut(runs)
		groups = append(groups, group{name, runs[:place]}, group{name, runs[place:]})
	case whole.Kind == "pairs":
		runs, second := whole.Things[0].values(), whole.Things[1].values()
		for index, run := range runs {
			runs[index] = new(big.Rat).Sub(second[index], run)
		}

		groups = append(groups, group{whole.Things[1].Name, runs})
	case whole.Claims != nil:
		for _, name := range whole.Claims.Series {
			first, last := whole.ends(name)
			groups = append(groups, group{name, first}, group{name, last})
		}
	default:
	}

	return groups
}

// Measured wants each level to be that of its runs, and its runs those of the thing it names. A yes
// or a no has none.
func (whole *given) measured(reading *result.Reading) *scan {
	text, groups := whole.reads(nil, "the levels"), whole.groups()
	if whole.Kind != "answers" && len(groups) != len(reading.Groups) {
		text.says(false, "%d of them", len(reading.Groups))

		return text
	}

	for index, wanted := range groups {
		found := &reading.Groups[index]
		text.says(found.Thing.Name == wanted.name, "%q in place of another", found.Thing.Name)
		text.says(slices.EqualFunc(found.Runs, wanted.runs, func(one, other *big.Rat) bool {
			return one.Cmp(other) == 0
		}), "the runs of %q", wanted.name)
		text.says((found.Level == nil) == (len(wanted.runs) == 0), "none of %q", wanted.name)

		if len(wanted.runs) == 0 {
			continue
		}

		text.says(found.Level == nil || found.Level.Cmp(levelOf(whole.Statistic, wanted.runs)) == 0,
			"%s is no level of %q", found.Level, wanted.name)
	}

	text.says(whole.Claims == nil || !whole.Claims.Most || whole.leads(),
		"another series changes as much")

	return text
}

// Verdicts reads all that the reading says, each text on its own.
func (whole *given) verdicts(reading *result.Reading, tally *counts) []*scan {
	facts, texts := whole.facts(), make([]*scan, 0, len(reading.Verdicts))

	for index := range reading.Verdicts {
		verdict, found := &reading.Verdicts[index], facts[index+1]
		tally.add(string(verdict.Why))

		claim, short := whole.reads(facts, verdict.Claim), whole.reads(facts, verdict.Short)
		claim.says(verdict.Why == found.why, "%s, and it is %s", verdict.Why, found.why)
		claim.says(verdict.Sign == found.sign(), "the way is %q", verdict.Sign)
		claim.claim(index + 1)
		short.short(index + 1)

		texts = append(texts, claim, short)
	}

	first := whole.reads(facts, "")
	first.says(reading.Lead+1 == lead(facts), "the difference %d leads", reading.Lead+1)

	return append(texts, first, whole.measured(reading))
}

// Apart wants every run of one on the same side of every run of the other.
func apart(first, second []*big.Rat) bool {
	sides := make(map[int]bool)

	for _, one := range first {
		for _, other := range second {
			sides[one.Cmp(other)] = true
		}
	}

	return len(sides) == 1 && !sides[0]
}

func (found *fact) reaches(rule *givenRule) bool {
	return found.way != 0 && (rule.Least == nil || found.change.Cmp(&rule.Least.Rat) >= 0) &&
		(rule.Percent == nil || found.part == nil || found.part.Cmp(&rule.Percent.Rat) >= 0)
}

func (found *fact) sign() string {
	return map[int]string{-1: "−", 0: "", 1: "+"}[found.way]
}

func lead(facts []fact) int {
	for _, why := range []result.Why{
		result.Holds, result.Mixed, result.TooLittle, result.OneRun, result.Missing,
	} {
		found := slices.IndexFunc(facts, func(one fact) bool { return one.why == why })
		if found > 0 {
			return found
		}
	}

	return 0
}
