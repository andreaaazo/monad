// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,maintidx // Test names and fixtures are the specification.
package results

import (
	"bytes"
	"encoding/binary"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
)

type (
	// Choices holds the bytes that a random result is made from. Each choice takes one, and the
	// first of a list once none is left, so that a fuzzer that changes a byte changes a choice.
	choices struct {
		bytes []byte
	}
	// Counts holds how many of the random results are of each sort.
	counts struct {
		held map[string]int
		lock sync.Mutex
	}
)

const (
	allTried       = "tried"
	awayMost       = 9
	bytesOfAResult = 96
	randomResults  = 8000
	startAgain     = "RESULTS_START"
)

// AddRandomResults takes other results at each run. A run that fails says how to do them again. It
// is said at the start too, since a fault that never ends stops the test with no word of its own.
func addRandomResults(f *testing.F) {
	f.Helper()

	start := rand.Uint64() //nolint:gosec // It names a run, and hides nothing.

	if again := os.Getenv(startAgain); again != "" {
		read, err := strconv.ParseUint(again, 10, 64)
		if err != nil {
			f.Fatal(err)
		}

		start = read
	}

	for seed := range uint64(randomResults) {
		f.Add(randomBytes(start + seed))
	}

	again := fmt.Sprintf("%s=%d go test -run '^%s$' ./results", startAgain, start, f.Name())

	_, err := fmt.Fprintln(os.Stderr, again)
	if err != nil {
		f.Fatal(err)
	}

	f.Cleanup(func() {
		if f.Failed() {
			f.Logf("These results change at each run: what they found may be older than this "+
				"change. In armorer/, with the random_test.go of this run, this does them again:"+
				"\n%s\nWhere it fails on main too, the fault is not of this change. The fix adds "+
				"the result that failed to testdata/found.jsonl, which each run reads.", again)
		}
	})
}

// FoundResults gives the results of testdata/found.jsonl: one line for each that a fault, real or
// planted, was seen on, whole, since a start gives other results as soon as this file changes.
func foundResults(t *testing.T) map[string][]byte {
	t.Helper()

	found := make(map[string][]byte)

	for line := range bytes.Lines(readFile(t, "testdata/found.jsonl")) {
		one := struct {
			Name   string         `json:"name"`
			Result jsontext.Value `json:"result"`
		}{}

		err := json.Unmarshal(line, &one)
		if err != nil {
			t.Fatal(err)
		}

		if _, twice := found[one.Name]; twice {
			t.Fatalf("%q stands twice", one.Name)
		}

		found[one.Name] = one.Result
	}

	if len(found) == 0 {
		t.Fatal("nothing was found")
	}

	return found
}

func newCounts() *counts {
	return &counts{held: make(map[string]int)}
}

func numberOf(size float64, digits int) jsontext.Value {
	return jsontext.Value(strconv.FormatFloat(size, 'f', digits, 64))
}

func randomBytes(seed uint64) []byte {
	content, key := make([]byte, bytesOfAResult), [32]byte{}
	binary.BigEndian.PutUint64(key[:], seed)
	_, _ = rand.NewChaCha8(key).Read(content) //nolint:dogsled,errcheck // It never fails.

	return content
}

func randomResult(content []byte) members {
	return (&choices{bytes: content}).result()
}

// After gives what another thing measures: from none any other, and one time in three a change that
// lies close to the share that a rule asks for.
func (from *choices) after(first, share float64) float64 {
	if first == 0 {
		return from.level()
	}

	if from.below(3) != 2 {
		return first * from.factor()
	}

	share += from.size(0, 0.04, -0.04, 0.4, -0.4, 2, -2, 0.00001, -0.00001)

	return first * (1 + from.size(1, -1)*share/100)
}

func (from *choices) answers(whole members) {
	things := make([]any, 0, awayMost)

	for _, thing := range from.names(1 + from.below(3)) {
		thing["answer"] = from.below(2) == 1
		things = append(things, thing)
	}

	whole["things"] = things
}

func (from *choices) below(most int) int {
	if len(from.bytes) == 0 {
		return 0
	}

	first := int(from.bytes[0])
	from.bytes = from.bytes[1:]

	return first % most
}

func (from *choices) conditions() []any {
	all := [][2]string{
		{"in a virtual machine", "VM"},
		{"on a simulated SATA SSD", "SATA"},
		{"with 4 GiB of memory", "4 GiB"},
		{"with no AES, in a tall wall", "no AES"},
	}
	some := make([]any, 0, len(all))

	for range from.below(3) {
		one := all[from.below(len(all))]
		some = append(some, members{"long": one[0], "short": one[1]})
	}

	if from.rarely() {
		some = append(some, members{
			"long": from.word(
				"on every desktop",
				"than NixOS",
				"in a virtual machine.",
			),
			"short": "VM",
		})
	}

	return some
}

// Eighths gives two things whose means of three runs stand an eighth of the first apart: their
// share ends at a half, which levels that never end give only with a decimal.
func (from *choices) eighths(named []members) {
	eighth, digits := 3+from.below(40), from.below(3)

	for index, sum := range []int{8 * eighth, []int{7, 9}[from.below(2)] * eighth} {
		runs := make([]any, 0, 3)
		for more := range 3 {
			runs = append(runs, numberOf(float64((sum+more)/3)*math.Pow10(-digits), digits))
		}

		delete(named[index], "missing")
		named[index]["runs"] = runs
	}
}

func (from *choices) factor() float64 {
	return from.size(
		0.66, 1.4, 0.9, 1.1, 0.905, 1.095, 1.115, 0.95, 1.04, 1, 0, 0.5, 1.994, 1.995, 2, 3, 100,
		0.01, 1.01, 0.875, 1.125, 1.055, 1.024,
	)
}

// Gaps takes up to two values away from a series, and now and then a mark with one.
func (from *choices) gaps(runs []any) []any {
	for range from.below(3) {
		runs[from.below(len(runs))] = nil
	}

	if from.rarely() {
		return runs[1:]
	}

	return runs
}

func (from *choices) level() float64 {
	return from.size(
		38, 395.1, 10.4, 9.95, 1.5, 0.31, 0.05, 0, 1000, 86778, 100, 0.0012, 5.14, 12, 26,
	)
}

func (from *choices) moves(whole members) {
	size, digits, count := from.level(), from.below(4), 1+from.below(5)
	named := from.names(2)
	named[0]["runs"] = from.runs(size, digits, count, awayMost)
	if from.rarely() {
		count++
	}

	named[1]["runs"] = from.runs(size*from.factor(), digits, count, awayMost)
	whole["statistic"] = from.word("median", "mean")
	whole["things"] = named
}

func (from *choices) names(count int) []members {
	all := [][3]string{
		{"NixOS default", "the NixOS default", "NixOS"},
		{"monados", "", ""},
		{"disko default", "the disko default", "disko"},
		{"fast", "", ""},
		{"disko default with LUKS2", "", "LUKS2"},
		{"Fedora 43", "", "Fedora"},
		{"R&D <new>, late", "", ""},
		{"ms", "", ""},
	}
	start, step := from.below(len(all)), 1+2*from.below(len(all)/2)
	named := make([]members, 0, count)

	for index := range count {
		named = append(named, from.thing(all[(start+index*step)%len(all)]))
	}

	if from.below(8) == 7 {
		trap := all[(start+from.below(count)*step)%len(all)][0]
		named[from.below(count)][from.word("short", "said", "name")] = from.word(
			trap,
			strings.ToUpper(trap),
			"\u200b",
			"the faster one",
			trap+" ",
			strings.ReplaceAll(trap, " ", "\u00a0"),
			strings.ReplaceAll(trap, " ", "  "),
			"\u3164",
			"\u2800",
			trap+"\u034f",
			trap+"\U000e0041",
			trap+"u\u0300",
			trap+"\u3099", trap+"\U0001bca0",
			"हिन्दी", "مَكتبة",
		)
	}

	return named
}

// Noun gives a word of what the unit measures, and now and then of what it does not.
func (from *choices) noun(unit string) string {
	if from.below(8) == 7 {
		return from.word(
			"time", "wait", "delay", "latency", "duration", "seconds", "minutes", "hours",
			"speed", "rate", "throughput", "bandwidth", "pace",
		)
	}

	switch {
	case lasts(unit):
		return "time"
	case runs(unit):
		return "speed"
	default:
		return "part"
	}
}

// Opposites gives two words, of which the contract takes few, and those in one order.
func (from *choices) opposites() []any {
	words := strings.Fields(from.word(
		"less more", "fewer more", "lower higher", "smaller larger", "shorter longer",
		"sooner later", "slower faster", "worse better", "shrank grew", "best worst",
		"fastest slowest", "highest lowest", "at_once later",
	))
	pair := []any{strings.ReplaceAll(words[0], "_", " "), words[1]}

	if from.below(2) == 1 {
		slices.Reverse(pair)
	}

	return pair
}

func (from *choices) outcomes(whole members) {
	thing := from.names(1)[0]
	low, digits, wide := from.level(), from.below(4), 1+from.below(awayMost)
	thing["runs"] = slices.Concat(
		from.runs(low, digits, 3+from.below(3), wide),
		from.runs(low*from.factor(), digits, 3+from.below(3), wide),
	)
	whole["thing"] = thing
}

func (from *choices) rarely() bool {
	return from.below(16) == 15
}

func (from *choices) result() members {
	better := from.word("less", "more", "")
	whole := members{
		"measure":    from.word("Large file, read", "99 reads of 100 under", "Wait"),
		"conditions": from.conditions(), "better": better,
	}

	if better == "" {
		delete(whole, "better")
	}

	kind := from.word(
		"things", "things", "things", "things", "things", "things", "outcomes", "pairs", "trend",
		"trend", "answers",
	)
	whole["kind"] = kind

	if kind == "answers" {
		from.answers(whole)

		return whole
	}

	unit := from.unit()
	whole["unit"], whole["phrase"] = unit, "in the "+from.noun(unit)+" to read a file"
	whole["each"] = members{"one": "run", "many": from.word("runs", "runs", "runs", "results")}

	if from.rarely() {
		whole["basis"] = "the median of 3 moves"
	}

	if from.below(8) == 7 {
		whole["digits"] = from.below(5)
	}

	switch kind {
	case "outcomes":
		from.outcomes(whole)
	case "pairs":
		from.moves(whole)
	case "trend":
		from.trend(whole)
	default:
		from.things(whole, unit)
	}

	if from.below(8) == 7 {
		whole["title"] = from.title()
	}

	from.spoil(whole)

	return whole
}

// Rule asks for a difference in per cent, which it gives too, in the unit, or for both, at times as
// large as each other.
func (from *choices) rule(first float64) (rule members, share float64) {
	rule = members{"apart": from.below(4) != 3}

	if from.below(4) != 3 {
		share = from.size(10, 10, 5, 2.3, 12.5, 100, 150, 0.25)
		rule["percent"] = numberOf(share, 2)
	}

	if from.below(4) == 3 {
		rule["least"] = numberOf(from.size(5, 0.5, 0.05, 0.005, 1, first/10, first/20), 4)
	}

	return rule, share
}

func (from *choices) runs(size float64, digits, count, wide int) []any {
	runs, step := make([]any, 0, count), 0.0

	if size > 0 {
		step = math.Pow10(-digits) / size
	}

	for range count {
		away := []float64{0, step, 0.001, -0.001, 0.01, -0.01, 0.05, -0.05, 0.3}[from.below(wide)]
		runs = append(runs, numberOf(math.Abs(size*(1+away)), digits))
	}

	return runs
}

func (from *choices) size(among ...float64) float64 {
	return among[from.below(len(among))]
}

// Spoil writes, now and then, a word that compares, or leaves a member out.
func (from *choices) spoil(whole members) {
	switch from.below(16) {
	case 14:
		whole[from.word("measure", "phrase", "basis")] = "the " + from.typed() + " of a read"
	case 15:
		delete(whole, from.word("phrase", "words", "better", "basis", "rule", "each"))
	default:
	}
}

func (from *choices) thing(one [3]string) members {
	thing := members{"name": one[0]}

	for place, name := range []string{"said", "short"} {
		if one[place+1] != "" && from.below(4) != 3 {
			thing[name] = one[place+1]
		}
	}

	if from.rarely() {
		thing["code"] = true
	}

	return thing
}

func (from *choices) things(whole members, unit string) {
	named := from.names([]int{2, 2, 2, 2, 3, 3, 1}[from.below(7)])
	first, digits, count := from.level(), from.below(6), []int{3, 3, 3, 2, 4, 1, 10}[from.below(7)]
	size := first
	rule, share := from.rule(first)

	for _, thing := range named {
		many := count
		if from.rarely() {
			many = 1 + from.below(5)
		}

		if from.rarely() {
			thing["missing"] = "it stopped"
		} else {
			thing["runs"] = from.runs(size, digits, many, awayMost)
		}

		size = from.after(first, share)
	}

	whole["statistic"] = from.word("median", "median", "mean")
	whole["rule"], whole["things"] = rule, named

	if from.below(8) == 7 && len(named) > 1 {
		whole["statistic"] = "mean"
		from.eighths(named)
	}

	if from.below(4) != 0 {
		whole["words"] = from.words(unit)
	}
}

// Title chooses between two words, now and then twice, or beside a word that compares.
func (from *choices) title() members {
	pair := from.opposites()
	holds := fmt.Sprintf("this one is [%s|%s]", pair...)

	switch from.below(16) {
	case 14:
		holds += " and " + from.word("[more|less]", from.typed())
	case 15:
		return members{"unclear": "the " + from.typed() + " of two"}
	default:
	}

	return members{"holds": holds, "unclear": "they stand together"}
}

// Trend gives one to four series, each a walk from its first values to its last, with some missing.
func (from *choices) trend(whole members) {
	marks := 6 + 2*from.below(4)
	series, claimed := from.names(1+from.below(4)), make([]any, 0, marks)
	digits, wide := from.below(4), 1+from.below(awayMost)
	size := from.level()
	rule, share := from.rule(size)

	for _, one := range series {
		delete(one, "short")

		one["runs"] = from.gaps(slices.Concat(
			from.runs(size, digits, marks/2, wide),
			from.runs(from.after(size, share), digits, marks/2, wide),
		))
		size = from.level()

		if len(claimed) == 0 || from.below(3) == 2 && len(claimed) < 3 {
			claimed = append(claimed, one["name"])
		}
	}

	whole["series"], whole["marks"] = series, slices.Repeat([]any{members{"full": "a day"}}, marks)

	if from.below(4) == 3 {
		return
	}

	if from.rarely() {
		claimed = append(claimed, "zz")
	}

	if from.below(2) == 1 {
		slices.Reverse(claimed)
	}

	whole["statistic"], whole["rule"] = from.word("median", "mean"), rule
	whole["claims"] = members{
		"series": claimed,
		"ends":   3 + from.below(2),
		"most":   from.below(2) == 1,
	}
}

// Typed gives a word that a person writes to compare, which no text of theirs may hold.
func (from *choices) typed() string {
	return from.word(
		"more", "less", "fewer", "better", "worse", "faster", "fastest", "slower", "slowest",
		"higher", "lower", "greater", "twice", "double", "triple", "win", "wins", "winner", "beat",
		"beats", "lose", "loses", "loser", "than", "half", "all", "every", "most", "best",
		"highest", "lowest", "worst", "time", "rate",
	)
}

func (from *choices) unit() string {
	if from.rarely() {
		return from.word("percent", "% of the CPU", "ms faster", "100 ms", "FEWER ms", "pct", "％")
	}

	return from.word(
		"ms",
		"ms",
		"s",
		"µs",
		"hours",
		"MiB/s",
		"MiB/s",
		"per second",
		"%",
		"%",
		"packets",
		"pieces",
		"Points",
	)
}

func (from *choices) ways(unit string) [2][]any {
	pairs := [][2][]any{
		{{"less", "more"}, {"low", "high"}},
		{{"fewer", "more"}, {"low", "high"}},
		{{"less", "more"}, {"short", "long"}},
		{{"slower", "faster"}, {"slow", "fast"}},
		{{"faster", "slower"}, {"fast", "slow"}},
		{{"more", "less"}, {"short", "long"}},
	}
	pair := pairs[from.below(3)]

	switch choice := from.below(8); {
	case choice == 7:
		pair[0] = from.opposites()
	case choice == 6:
		pair[from.below(2)] = pairs[from.below(len(pairs))][from.below(2)]
	case runs(unit):
		pair = pairs[[]int{0, 1, 3, 3}[from.below(4)]]
	default:
	}

	return pair
}

func (from *choices) word(among ...string) string {
	return among[from.below(len(among))]
}

func (from *choices) words(unit string) members {
	pair := from.ways(unit)
	words := members{
		"words": pair[0], "ways": pair[1], "verb": from.word("there is", "it is", "there are"),
		"difference": "{word} {unit} to read files",
		"percent":    "{word} " + from.noun(unit) + " to read files",
		"whole":      "{word} " + from.noun(unit) + " to read large files",
	}

	if strings.HasPrefix(unit, "per ") && from.below(4) != 3 {
		words["whole"] = "{word} reads of files " + unit
	}

	if from.below(3) == 2 {
		words["difference"] = "{word} " + from.word(
			unit,
			"{unit}",
			from.noun(unit),
		) + " to read files"
		words["percent"] = "{word} " + from.word(unit, from.noun(unit)) + " to read files"
		words["whole"] = "{word} " + from.word(unit, from.noun(unit)) + " to read large files"
	}

	if unit == "s" && from.below(3) == 2 {
		words["difference"], words["percent"] = "{word} s to read files", "{word} s to read files"
		words["whole"] = "{word} time to read the file" + from.word("'", "’") + "s head"
	}

	if from.below(3) == 2 {
		words["when"] = members{"long": "after random writes", "short": "random writes"}
	}

	return words
}

func (tally *counts) add(name string) {
	tally.lock.Lock()
	defer tally.lock.Unlock()

	tally.held[name]++
}

// Check wants the random results to reach each of some names. A run of one seed alone reaches few.
func (tally *counts) check(f *testing.F, names ...string) {
	f.Helper()
	f.Log(tally.held)

	if tally.held[allTried] < randomResults {
		return
	}

	for _, name := range names {
		if tally.held[name] == 0 {
			f.Errorf("no random result is %q", name)
		}
	}
}

// Lasts says whether a unit is of a time, and runs whether it is of a rate, as a person knows it:
// the test asks neither of the reading.
func lasts(unit string) bool {
	return slices.Contains([]string{"µs", "ms", "s", "hours"}, unit)
}

func runs(unit string) bool {
	return slices.Contains([]string{"MiB/s", "per second"}, unit)
}
