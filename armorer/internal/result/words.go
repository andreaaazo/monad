// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Checks stay linear; every error here already wraps a refusal.
package result

import (
	"cmp"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	comma = ", "
	fewer = "fewer"
	less  = "less"
	more  = "more"

	percent = "%"
	perCent = edge + `per\p{Zs}?cent(age|s)?|pct` + edgeEnd

	bothWords = 2
	nowhere   = -1

	filling   = "[]{}"
	unitPlace = "{unit}"
	wordPlace = "{word}"

	comparing = outside + `|than`
	counting  = `|half|all|every|most`
	absence   = `no|not|never|nor|none|neither|nobody|nothing|nowhere`
	amounts   = `(a|one)\p{Zs}+(third|quarter|fifth|tenth)|(third|quarter|fifth|tenth)s|` +
		`orders?\p{Zs}+of\p{Zs}+magnitude|per\p{Zs}?cent(age|s)?|pct`
	denying = amounts + `|` + absence + `|cannot|` +
		`hardly|barely|scarcely|rarely|seldom|almost|nearly|times|thrice|half|` +
		`fail(s|ed)?\p{Zs}+to|stop(s|ped)?\p{Zs}+being|instead\p{Zs}+of|rather\p{Zs}+than|[` +
		inWord + `]*n['‘’´ʼ′＇\x60]t|[` + inWord + `]*(fold|[` + hyphens +
		`](times|(third|quarter|fifth|tenth)s?))`
	beside  = `compared\p{Zs}+(?:with|to)|unlike|versus|vs`
	extreme = `best|highest|lowest|worst`
	lasting = `time|wait|delay|latency|duration|seconds|minutes|hours`
	outside = `more|less|fewer|better|worse|faster|fastest|slower|slowest|higher|lower|` +
		`greater|twice|double|triple|win|wins|winner|beat|beats|lose|loses|loser`

	speeds = `speed|rate|throughput|bandwidth|pace`

	clock = `(` + ticks + `|(nano|micro|milli)?seconds?|minutes?|hours?|days?|weeks?|months?|` +
		`years?)$`
	ticks = `ns|[µμ]s|us|ms|s|min|h|d`

	edge    = "(^|[^" + inWord + "])((?i)"
	edgeEnd = ")([^" + inWord + "]|$)"
	hyphens = "\u2010\u2011-"
	upTo    = `)([^,\[` + inWord + `](?:[^,\[]|,\p{Zs}*(?i:or|and)[^,\[` + inWord + `])*)?`
	inWord  = "\\w\u00c0-\u00d6\u00d8-\u00f6\u00f8-\u052f\u1e00-\u1fff\u2126-\u212b" + hyphens

	spaces = " \u00a0\u1680\u2000-\u200a\u202f\u205f\u3000"
	unseen = "\u0000-\u001f\u007f-\u009f\u00ad\u0300-\u036f\u061c\u115f\u1160\u17b4\u17b5" +
		"\u180b-\u180f\u200b-\u200f\u2028-\u202e\u2060-\u206f\u2800\u3099\u309a\u3164" +
		"\ufe00-\ufe0f\ufeff\uffa0\ufff0-\ufffb\U0001bca0-\U0001bca3\U0001d159" +
		"\U0001d173-\U0001d17a\U000e0000-\U000e0fff"
	seen = "[^" + unseen + spaces + "]"
	rest = `[^\[\]{}]*`
)

var (
	absent       = regexp.MustCompile(`^(` + absence + `|.*n.t)$`)
	bothWays     = regexp.MustCompile(`\[([^\[|\]]+)\|([^\[|\]]+)\]`)
	byHand       = regexp.MustCompile(edge + outside + `|` + extreme + edgeEnd)
	claimed      = regexp.MustCompile(edge + comparing + counting + edgeEnd)
	compared     = regexp.MustCompile(edge + comparing + edgeEnd)
	comparedWith = regexp.MustCompile(edge + beside + upTo)
	denied       = regexp.MustCompile(edge + denying + edgeEnd)
	ending       = regexp.MustCompile(`(^|/)(basis|long|missing)$`)
	extremes     = regexp.MustCompile(edge + extreme + edgeEnd)
	figures      = regexp.MustCompile(`\p{Nd}+([.,]\p{Nd}+)*`)
	gaps         = regexp.MustCompile(`^/series/\d+/runs/\d+$`)
	inShares     = regexp.MustCompile("%.|.%|％|" + perCent)
	multiplies   = regexp.MustCompile(edge + `times|x|×|[` + inWord + `]*(fold|[` + hyphens +
		`]times)` + edgeEnd)
	ofSpeed       = regexp.MustCompile(edge + speeds + edgeEnd)
	ofTime        = regexp.MustCompile(edge + lasting + edgeEnd)
	oneLine       = regexp.MustCompile("^" + seen + "([^" + unseen + "]*" + seen + ")?$")
	rates         = regexp.MustCompile(`(/|^per | per )` + clock)
	shares        = regexp.MustCompile("%|％|" + perCent)
	severalSpaces = regexp.MustCompile(`\p{Zs}{2}`)
	signs         = regexp.MustCompile(`^(` + ticks + `)([^\p{L}\p{N}]|$)`)
	times         = regexp.MustCompile("^" + clock)
	utmost        = regexp.MustCompile(edge + "most" + edgeEnd)
	without       = regexp.MustCompile(edge + "without" + upTo + `(\[|)`)
	wordAlone     = regexp.MustCompile(`^\{word\} ` + rest + "$")
	wordThenUnit  = regexp.MustCompile(
		`^\{word\} (` + rest + `|(` + rest + ` )?\{unit\}( ` + rest + ")?)$",
	)
)

// Forms holds the two forms of a phrase: the long one ends a sentence, the short one stands on a
// cover.
type Forms struct {
	Long  string `json:"long"`
	Short string `json:"short"`
}

// Noun is what one run is called, in the singular and in the plural.
type Noun struct {
	Many string `json:"many"`
	One  string `json:"one"`
}

// Title is the title of a result, one for each way it can end.
type Title struct {
	Holds   string `json:"holds"`
	Unclear string `json:"unclear"`
}

// Words holds the parts of the sentences of a canvas.
type Words struct {
	When       *Forms   `json:"when"`
	Difference string   `json:"difference"`
	Percent    string   `json:"percent"`
	Verb       string   `json:"verb"`
	Whole      string   `json:"whole"`
	Ways       []string `json:"ways"`
	Words      []string `json:"words"`
}

type text struct {
	field string
	words string
}

func (forms *Forms) check(field string) error {
	switch {
	case forms == nil:
		return nil
	case forms.Long == "":
		return refuse(ErrAbsent, field+"/long", "", addIt)
	case forms.Short == "":
		return refuse(ErrAbsent, field+"/short", "", addIt)
	default:
		return nil
	}
}

func (forms *Forms) texts(field string) []text {
	if forms == nil {
		return nil
	}

	return []text{
		{field: field + "/long", words: forms.Long}, {field: field + "/short", words: forms.Short},
	}
}

func (noun *Noun) check() error {
	switch {
	case noun == nil:
		return nil
	case noun.One == "":
		return refuse(ErrAbsent, memberEach+"/one", "", addIt)
	case noun.Many == "":
		return refuse(ErrAbsent, memberEach+"/many", "", addIt)
	default:
		return nil
	}
}

func (noun *Noun) texts() []text {
	if noun == nil {
		return nil
	}

	return []text{
		{field: memberEach + "/one", words: noun.One},
		{field: memberEach + "/many", words: noun.Many},
	}
}

func (result *Result) checkFigures() error {
	measured := []text{{words: result.Measure}, {words: result.Unit}}

	err := refuseFigures(result.phrases(), measured, "the measure")
	if err != nil {
		return err
	}

	named, where := measured, "the measure, a name or a condition"
	for index := range result.Conditions {
		named = append(named, result.Conditions[index].texts(memberConditions)...)
	}

	for _, thing := range result.all() {
		named = append(named, thing.names()...)
	}

	for index := range result.Marks {
		named = append(named, result.Marks[index].texts(memberMarks)...)
	}

	if result.Kind == Trend {
		where = "the measure, a name, a condition or a mark"
	}

	return refuseFigures(result.Title.texts(), named, where)
}

// CheckPlaces wants no place in a text that nothing fills: it would be printed as it is.
func (result *Result) checkPlaces() error {
	texts := result.told()
	if result.Title != nil {
		texts = append(texts, text{field: memberTitle + "/unclear", words: result.Title.Unclear})
	}

	for _, one := range texts {
		if strings.ContainsAny(one.words, filling) {
			return refuse(ErrPlace, one.field, one.words,
				"the data fills nothing here: write it with no bracket and no brace")
		}
	}

	return nil
}

// CheckStops wants no full stop at the end of a text that ends a sentence: it would have two.
func (result *Result) checkStops() error {
	for _, one := range append(result.told(), result.nouns()...) {
		if ending.MatchString(one.field) && strings.HasSuffix(one.words, ".") {
			return refuse(ErrStop, one.field, one.words,
				"leave out the full stop at its end: its sentence has one")
		}
	}

	return nil
}

func (result *Result) checkUnit() error {
	switch {
	case inShares.MatchString(result.Unit):
		return refuse(ErrChoice, memberUnit, result.Unit,
			"write % for a share, and what it is a share of in the measure; a share per hour has "+
				"no unit yet")
	case strings.IndexFunc(result.Unit, unicode.IsDigit) == 0:
		return refuse(ErrChoice, memberUnit, result.Unit,
			"write a unit that starts with no figure, since a value stands before it")
	case multiplies.MatchString(result.Unit):
		return refuse(ErrChoice, memberUnit, result.Unit,
			"write the size in its unit, as MiB, as a share, in %, or a product with a hyphen, "+
				`as GB-seconds: from 3 times to 6 is not "3 times more"`)
	default:
		return nil
	}
}

func (result *Result) checkWords() error {
	err := result.Each.check()

	for index := range result.Conditions {
		err = cmp.Or(err, result.Conditions[index].check(at(memberConditions, index)))
	}

	err = cmp.Or(
		err,
		result.checkUnit(),
		result.checkPlaces(),
		result.checkStops(),
		result.checkTitle(),
		result.checkMost(),
		result.checkFigures(),
		refuseTyped(claimed, result.told(), result.Words.phrases()),
		refuseTyped(compared, result.nouns()),
		result.checkPhrases(),
	)
	if err == nil && result.Words != nil {
		err = result.Words.check(result.Unit)
	}

	return cmp.Or(err, result.checkNature())
}

// CheckNature wants a word of time only of a time, and one of speed only of a rate: where the one
// falls the other rises.
func (result *Result) checkNature() error {
	texts := result.phrases()
	if result.Title != nil {
		texts = append(texts, text{field: memberTitle + "/holds", words: result.Title.Holds})
	}

	for _, one := range texts {
		for _, nature := range []struct {
			units, words *regexp.Regexp
			kind         string
		}{
			{units: times, words: ofTime, kind: "time"},
			{units: rates, words: ofSpeed, kind: "rate"},
		} {
			found := nature.words.FindStringSubmatch(one.words)
			if found == nil || nature.units.MatchString(result.Unit) {
				continue
			}

			return refuse(ErrChoice, one.field, found[2],
				"say what was measured without it: the contract knows no "+nature.kind+" in "+
					result.Unit)
		}
	}

	return nil
}

// ComparesNothing gives what to write in place of a title that compares, where nothing is compared.
func (result *Result) comparesNothing() string {
	const plain = "write unclear in its place, with no bracket: "

	switch {
	case result.Kind == Trend && result.Claims == nil:
		return "add claims, or " + plain + "a trend compares only what its claims name"
	case result.Kind != Trend && len(result.all()) == 1:
		return plain + "one thing is compared with nothing"
	default:
		return ""
	}
}

// CheckPhrases wants no phrase to turn round, or to multiply, the difference that it stands beside,
// nor to give it to a thing by its name, and wants each to go on in its sentence. A thing may be
// called as the places that the reading fills are.
func (result *Result) checkPhrases() error {
	places := strings.NewReplacer(wordPlace, "", unitPlace, "")

	for _, phrase := range result.phrases() {
		if found := denied.FindStringSubmatch(phrase.words); found != nil {
			return refuse(ErrTyped, phrase.field, found[2], "say what was measured, with no word "+
				"that denies or multiplies, and no amount"+reworded(found[2], "without a network"))
		}

		if name := result.nameIn(places.Replace(phrase.words)); name != "" {
			return refuse(ErrTyped, phrase.field, phrase.words, "say what was measured without "+
				strconv.Quote(name)+", the name of a thing, or give the thing another name: the "+
				"reading says the names")
		}

		if severalSpaces.MatchString(phrase.words) {
			return refuse(ErrEmpty, phrase.field, phrase.words, "write one space between two words")
		}

		if strings.HasSuffix(phrase.words, ".") {
			return refuse(ErrStop, phrase.field, phrase.words,
				"leave out the full stop at its end: its sentence goes on")
		}
	}

	return nil
}

func (result *Result) nouns() []text {
	nouns := append([]text{
		{field: memberMeasure, words: result.Measure}, {field: memberUnit, words: result.Unit},
	}, result.Each.texts()...)

	for _, thing := range result.all() {
		nouns = append(nouns, thing.names()...)
		nouns = append(nouns, text{field: thing.field + "/" + memberMissing, words: thing.Missing})
	}

	for index := range result.Marks {
		nouns = append(nouns, result.Marks[index].texts(at(memberMarks, index))...)
	}

	return nouns
}

func (result *Result) phrases() []text {
	return append(result.Words.phrases(), text{field: memberPhrase, words: result.Phrase})
}

func (result *Result) told() []text {
	told := []text{
		{field: memberPhrase, words: result.Phrase}, {field: memberBasis, words: result.Basis},
	}

	for index := range result.Conditions {
		told = append(told, result.Conditions[index].texts(at(memberConditions, index))...)
	}

	if result.Words == nil {
		return told
	}

	return append(told, result.Words.When.texts(memberWords+"/when")...)
}

// CheckMost keeps a word of the title for the claim that says it.
func (result *Result) checkMost() error {
	if result.Title == nil || result.Kind != Trend || result.Claims != nil && result.Claims.Most {
		return nil
	}

	word := utmost.FindStringSubmatch(result.Title.Holds)
	if word == nil {
		return nil
	}

	return refuse(ErrTyped, memberTitle+"/holds", word[2],
		leaveItOut+": it goes with claims whose most is true, where the first series changes most")
}

func (result *Result) checkTitle() error {
	title := result.Title
	if title == nil {
		return nil
	}

	last := extremes.FindStringSubmatch(title.Unclear)
	if last != nil {
		return refuse(ErrTyped, memberTitle+"/unclear", last[2], leaveItOut)
	}

	if title.Holds == "" {
		return nil
	}

	if instead := result.comparesNothing(); instead != "" {
		return refuse(ErrMember, titleHolds, title.Holds, instead)
	}

	pairs := bothWays.FindAllStringSubmatch(title.Holds, -1)
	if len(pairs) == 0 {
		return refuse(ErrPlace, titleHolds, title.Holds,
			"write the two words as [word|other], the one for the higher value first")
	}

	if len(pairs) > 1 {
		return refuse(ErrPlace, titleHolds, pairs[1][0],
			"compare once: a second comparison is another title, or a sentence in the text")
	}

	around := bothWays.ReplaceAllString(title.Holds, " ; ")

	typed := byHand.FindStringSubmatch(around)
	if typed != nil {
		return refuse(ErrTyped, titleHolds, typed[2], leaveItOut+": the two words alone compare")
	}

	if strings.ContainsAny(around, filling) {
		return refuse(ErrPlace, titleHolds, title.Holds,
			"bracket the two words alone, with no brace")
	}

	err := result.checkDenials(around)
	if err != nil {
		return err
	}

	return result.checkPair(pairs[0])
}

func (result *Result) checkPair(pair []string) error {
	turned := result.turned()
	if slices.Contains(turned, strings.Map(small, pair[1]+"|"+pair[2])) {
		return nil
	}

	return refuse(ErrChoice, titleHolds, pair[0], strconv.Quote(pair[1])+
		" would be said of a higher "+result.Measure+", and "+strconv.Quote(pair[2])+
		" of a lower: write, of "+result.Unit+", one of "+strings.Join(turned, comma))
}

// Turned gives the pairs that a title may choose from, the word of the higher value first. The unit
// says what a higher value is: a longer time, a faster rate, or no more than a higher value.
func (result *Result) turned() []string {
	pairs := []string{"more|less", "more|fewer", "higher|lower", "larger|smaller", "grew|shrank"}

	switch {
	case times.MatchString(result.Unit):
		pairs = append(pairs, "longer|shorter", "later|sooner", "later|at once", "slower|faster")
	case rates.MatchString(result.Unit):
		pairs = append(pairs, "faster|slower")
	default:
	}

	switch result.Better {
	case more:
		pairs = append(pairs, "better|worse")
	case less:
		pairs = append(pairs, "worse|better")
	default:
	}

	return pairs
}

func (title *Title) texts() []text {
	if title == nil {
		return nil
	}

	return []text{
		{field: memberTitle + "/holds", words: title.Holds},
		{field: memberTitle + "/unclear", words: title.Unclear},
	}
}

func (words *Words) check(unit string) error {
	if words.Verb == "" {
		return refuse(ErrAbsent, memberWords+"/verb", "", addIt)
	}

	err := words.When.check(memberWords + "/when")
	if err != nil {
		return err
	}

	if !slices.Contains([]string{"it is", "there are", "there is"}, words.Verb) {
		return refuse(ErrChoice, memberWords+"/verb", words.Verb,
			"write it is, there are or there is")
	}

	told := strings.Join(words.Words, "|") + " with " + strings.Join(words.Ways, "|")
	allowed := directions(unit)

	if len(words.Words) != bothWords || len(words.Ways) != bothWords ||
		!slices.Contains(allowed, told) {
		return refuse(ErrChoice, memberWords+"/"+memberWords,
			strings.Join(slices.Concat(words.Words, words.Ways), comma),
			"write, of "+unit+", one of "+strings.Join(allowed, comma))
	}

	return cmp.Or(words.checkForms(), words.checkUnit(unit))
}

func (words *Words) checkForms() error {
	for index, phrase := range words.phrases() {
		form, asks := wordAlone, "start it with {word}, once, a space and what was measured"
		if index == 0 {
			form, asks = wordThenUnit, asks+": {unit} stands in it once at most, between two spaces"
		}

		if !form.MatchString(phrase.words) {
			return refuse(ErrPlace, phrase.field, phrase.words, asks)
		}
	}

	return nil
}

// CheckShares wants the place of the unit, which the reading fills with points: a difference of two
// shares is no share.
func (words *Words) checkShares() error {
	for index, phrase := range words.phrases() {
		if index == 0 && !words.unitFilled() {
			return refuse(ErrPlace, phrase.field, phrase.words,
				"write {unit} after {word}: a difference of two shares is in points")
		}

		if found := shares.FindStringSubmatch(phrase.words); found != nil {
			return refuse(ErrTyped, phrase.field, cmp.Or(found[2], found[0]),
				"say what it is a share of, with no sign and no per cent")
		}
	}

	return nil
}

func (words *Words) checkUnit(unit string) error {
	phrases := words.phrases()

	switch {
	case unit == percent:
		return words.checkShares()
	case words.unitFilled():
		return nil
	case rate(unit):
		phrases = phrases[len(phrases)-1:]
	default:
	}

	alike := strings.NewReplacer("'", "x", "’", "x", "{word}", "x")

	for _, phrase := range phrases {
		if standing(
			oneMicro(alike.Replace(phrase.words)),
			oneMicro(alike.Replace(unit)),
		) == nowhere {
			return refuse(ErrPlace, phrase.field, phrase.words,
				"write {unit} after {word} in difference, or the unit in it as a word: "+unit)
		}
	}

	return nil
}

func (words *Words) phrases() []text {
	if words == nil {
		return nil
	}

	return []text{
		{field: memberWords + "/difference", words: words.Difference},
		{field: memberWords + "/" + memberPercent, words: words.Percent},
		{field: memberWords + "/whole", words: words.Whole},
	}
}

func (words *Words) unitFilled() bool {
	return strings.Contains(words.Difference, unitPlace)
}

// Directions gives the two words that a unit may be compared with, each pair with its two ways.
func directions(unit string) []string {
	pairs := []string{"less|more with low|high", "fewer|more with low|high"}
	if rates.MatchString(unit) {
		return append(pairs, "slower|faster with slow|fast")
	}

	return append(pairs, "less|more with short|long", "fewer|more with short|long")
}

// Folded gives a text as it is compared: in small letters, with one plain space for any others.
func folded(text string) string {
	return strings.Join(strings.Fields(strings.ToLower(text)), " ")
}

// OneMicro writes the two signs of micro, which look the same, as one.
func oneMicro(text string) string {
	return strings.ReplaceAll(text, "μ", "µ")
}

func joins(letter rune) bool {
	return unicode.IsLetter(letter) || unicode.IsNumber(letter) ||
		strings.ContainsRune(hyphens, letter)
}

// Small gives a letter from A to Z in small, and no other: the schema knows those alone.
func small(letter rune) rune {
	if 'A' <= letter && letter <= 'Z' {
		return letter - 'A' + 'a'
	}

	return letter
}

// Reworded says how to write an honest text without a word that denies or multiplies.
func reworded(word, example string) string {
	switch word = folded(word); {
	case strings.HasSuffix(word, "times"):
		return `. A time is said in the singular, as "response time"`
	case strings.HasSuffix(word, "fold"):
		return ". A word that only ends in fold, as scaffold, needs another in its place"
	case strings.HasPrefix(word, "fail"), strings.HasPrefix(word, "stop"):
		return `. What failed is said before its noun, as "failed builds"`
	case !absent.MatchString(word):
		return ""
	default:
		return ". What was not there is said with without, as " + strconv.Quote(example)
	}
}

func standing(text, form string) int {
	for start := 0; ; {
		found := strings.Index(text[start:], form)
		if found == nowhere {
			return nowhere
		}

		place := start + found
		before, _ := utf8.DecodeLastRuneInString(text[:place])
		after, _ := utf8.DecodeRuneInString(text[place+len(form):])

		if !joins(before) && !joins(after) {
			return place
		}

		start = place + 1
	}
}

func rate(unit string) bool {
	return strings.HasPrefix(unit, "per ")
}

func refuseFigures(texts, own []text, where string) error {
	held := make(map[string]bool)

	for _, one := range own {
		for _, figure := range figures.FindAllString(one.words, -1) {
			held[figure] = true
		}
	}

	for _, one := range texts {
		for _, figure := range figures.FindAllString(one.words, -1) {
			if !held[figure] {
				return refuse(ErrTyped, one.field, figure,
					leaveItOut+", or write it in "+where+" too")
			}
		}
	}

	return nil
}

func refuseTyped(words *regexp.Regexp, texts ...[]text) error {
	for _, one := range slices.Concat(texts...) {
		if found := words.FindStringSubmatch(one.words); found != nil {
			return refuse(ErrTyped, one.field, found[2],
				"say what was measured, with no word that compares or counts")
		}
	}

	return nil
}
