<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The critique of the implementation of the trend of a result, 2026-12-25

A part of `.ai-docs/reports/reviews/2026-12-25-implementation-result-trend.md`: the brief and the
reply of the mutation trial, word for word, with the home folder written `~`.

## Brief

````text
You run a mutation trial: you plant small faults in a scratch copy of a Go package and its JSON Schema, and you say which ones no test sees. You change nothing outside the scratch copy.

The scratch copy, yours alone: ~/.claude/jobs/4c8f8c6a/tmp/p6/mutant (a Go module; what matters is `internal/result`, the reader, and `results`, the schema `results/result.schema.json`, its cases in `results/testdata/*.jsonl` and its tests). The diff of the change under trial, over the commit before it, is ~/.claude/jobs/4c8f8c6a/tmp/p6/mutant.diff. Read first ~/Dev/monad/.claude/worktrees/result-contract/armorer/CLAUDE.md, for the rules of the project; then the diff whole; then the tests in `results/*_test.go`.

What the change does: a result as data had four kinds, `things`, `outcomes`, `pairs` and `answers`; now it has a fifth, `trend`: values in the order of time or of load, one to four series, each with a value for each mark or null, and claims that some series change from one end to the other. The schema and the reader refuse the same broken results; the few rules the schema cannot write are in `apartRules` of `agree_test.go` and marked `alone` in `refused.jsonl`.

What a script does already, so do not repeat it: it changes each value, line, condition and message alone, takes each member out of each list, gives each kind each member of the others, moves each limit by one, takes out each rule of a trend, and lifts each rule of the contract from each kind, in the schema and the reader together. What no test has seen there so far (the run is still going): descriptions, words of refusals, and things that repeat another rule.

Your job: 4 to 6 faults that a tired engineer could really make and that such a script would not think of. Prefer faults that take two places together so that the schema and the reader still agree: both loosened or tightened the same way, two checks made one, a condition moved to its neighbour, a check that looks at the first or the last alone, a rule of the things that a series loses or a rule of a trend that another kind gains, a refusal that names the wrong place, a null taken for a zero. For each: write it in the copy, run the tests, note which test fails or "survived", then put the files back exactly (keep a clean copy beside to compare, `diff -r` must be empty at the end).

Then read the sentences that this change adds to README.md (section "A result as data") and CHANGELOG.md, and the descriptions that it adds to the schema, against the code: name each sentence that the code does not keep, with the input that shows it, tried on the reader or on the schema.

How to run the tests, always with this ceiling and one process of tests at a time:
  cd ~/.claude/jobs/4c8f8c6a/tmp/p6/mutant
  export GOCACHE=~/.claude/jobs/4c8f8c6a/tmp/gocache GOMAXPROCS=3 GOFLAGS=-mod=mod
  systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 timeout 120 nice ~/.local/share/mise/installs/go/1.27.5/bin/go test -count=1 -timeout 60s ./results
The machine is shared: do your reading first, and before your first run of the tests wait until no other run is left, with `until ! pgrep -f 'tmp/p6/f[3]' > /dev/null; do sleep 5; done`.
They take about 5 seconds. An exit of 124 or 137 is a fault that was seen, not a run to repeat. First run them once with no fault: they must pass.

Rules: no network, no WebFetch, no git command, nothing written outside the scratch copy (temporary files beside it, in ~/.claude/jobs/4c8f8c6a/tmp/p6/trial/). Do not start other agents. Do not read `../assets/`, nor the folder .ai-docs of the project. Stop only processes that you started.

Give back, as text: for each fault, its number, the files and the exact lines changed (before and after), why someone would make it, an input that the faulty code takes or refuses wrongly, and the test that failed or "survived"; then the sentences, each with its input and what the code says; then the proof that the copy is back as it was.
````

## Reply

````text
**Result: I planted six faults and all six survived. The clean copy passes before and after, and it is back as it was.** Faults 3 and 4 change the schema and the reader together. The other four are in the reader alone. I planted exactly these six and dropped none.

"Ice" is the trend example in `examples.json`. I tried every input below on the reader and on the schema, first on the clean code and then on the faulty code.

## The faults

**1. The series are measured against the first series, not against the marks. SURVIVED**
- `internal/result/trend.go`, `checkTrend`, one line added before the loop:
  - before: `for _, series := range result.all() {`
  - after: `marks = len(result.Series[0].Runs)`, then the same `for`
- Why someone would make it: it is the rule of the pairs ("one for each run of the first") carried to the series.
- Input: ice with `claims.series: ["March"]` and one series of 7 values, or of 9, on 8 marks.
  - The clean reader refuses it: `/series/0/runs has "7": write 8…`.
  - The faulty reader takes it. The schema takes it in both, as README.md says.
- Why no test sees it: both refused cases break `/series/3` while series 0 stays right. In the agreement test, a wrong series 0 still makes series 1 refused. `apartRules` only permits a difference, it never asks for one.

**2. A gap is allowed only at the first ten marks. SURVIVED**
- `internal/result/words.go:65`
  - before: `` gaps = regexp.MustCompile(`^/series/\d+/runs/\d+$`) ``
  - after: `` gaps = regexp.MustCompile(`^/series/\d/runs/\d$`) ``
- Why: there are four series at most, so one digit looks enough. It is, for the series only.
- Input: 12 marks and one series with null at the 11th value. The schema takes it. The faulty reader refuses `/series/0/runs/10 has "null"`.
- Why no test sees it: no list in the cases has more than 9 values.

**3. A trend loses `least`, in both places. SURVIVED**
- `trend.go`, before `return result.checkClaims()`, added:
  `if result.Rule != nil && result.Rule.Least != nil { return refuse(ErrMember, memberRule+"/"+memberLeast, "", leaveItOut) }`
- `result.schema.json:1058`, `trend/properties/rule`
  - before: `"$ref": "#/definitions/rule"`
  - after: `"allOf": [{"$ref": "#/definitions/rule"}], "description": "When a change holds, by the study. A limit between two dates is no such rule.", "not": {"required": ["least"]}`
- Why: the schema itself says of `least` (line 687) "A limit between two dates is no such rule". Someone who believes it writes this.
- Input: ice with `"rule": {"apart": true, "least": 0.5}`, or `{"apart": false, "least": 0.5}`. Clean, both take it. Faulty, both refuse it.
- **To decide:** no case says whether a trend may have a `least`. The code says yes and the description suggests no.

**4. An outcome gains the gaps of a trend, in both places. SURVIVED**
- `words.go:65`: after, `` `^/(series/\d+|thing)/runs/\d+$` ``
- `result.schema.json:560`, `outcomes/properties/thing`
  - before: `"$ref": "#/definitions/measured"`
  - after: `"$ref": "#/definitions/series"`
- Why: `series` looks like "a thing with its runs", so it gets reused.
- Input: `moves` with null as its first run. Clean, both refuse it. Faulty, both take it.
- It hides a second fault: the schema now refuses `short` in the thing of an outcome while the reader takes it. No test sees that either.
- Why no test sees it: the only null among runs that is refused is in `things` (`/things/1/runs/0`), and no taken case has `/thing/short`.

**5. A null becomes a zero. SURVIVED**
- `trend.go`, inside the loop of `checkTrend`, after the check of the length, added:
  `for index, run := range series.Runs { if !run.measured() { series.Runs[index] = new(Number) } }`
- Why: so that whoever draws never meets a nil. The slice is shared, so it changes the result that `Read` gives back.
- Input: ice as it is. December 1987 is read as nil by the clean code and as 0.00 by the faulty code.
- Why no test sees it: no test looks at the values of a trend after `Read`. `TestReaderKeepsEachNumberAsItIsWritten` reads `Things` alone.

**6. The figures of the marks are allowed in the phrase too. SURVIVED**
- `words.go`, `checkFigures`
  - before: the loop over `result.Marks` appends to `named`, after the conditions and the names
  - after: `for index := range result.Marks { measured = append(measured, result.Marks[index].texts(memberMarks)...) }` stands just after `measured := …`, and `where` is set by `if result.Kind == Trend`
- Why: the marks look like part of what was measured, so they are added one list too early.
- Input: ice with `"phrase": "in the extent of the ice since 1984"`. The clean reader refuses it as typed. The faulty reader takes it. README.md allows a figure of a mark in a title only.
- Why no test sees it: the one refused phrase of a trend types "9", which is in no mark. For conditions such a case exists ("a phrase with the figure of a condition").

## The sentences

**The code does not keep these**

1. **README.md:467, "Two things of a trend are checked by nobody yet".** There are more than two.
   - The order of the marks: ice with its marks reversed, 1991 to 1984, is taken by both.
   - That a claimed series changes at all: September with eight values of 7 is taken by both.
   - "Twice as many" should also read "at least twice": ice has 8 values with `ends` 3.
   - The two that it names are true: `ends` 999 on 8 marks, and March claimed first with `most` true, are both taken.
2. **README.md:400 and the descriptions of `trend` and `marks`, "in the order of time or of load".** Same input, the reversed marks: nothing checks the order.
3. **Description of `source`, "may hold any word".** Every text must also pass `line`. Both refuse:
   - `Müller` with its accent as a separate character
   - a Persian word with its zero-width joiner, `می‌خواهم`
   - a source on two lines

   Words that compare or count, brackets, braces and backquotes are taken.
4. **Description of `title`, "the only one … of one thing alone".** The description of `series` calls a series "a thing with a value for each mark". But a trend of one series that claims takes `holds`: both take it, and `taken.jsonl` holds that very case. README.md:425, "A result of one thing has it alone", has the same trouble.
5. **Description of `series`, "Its names follow the rules of the names of things".** A thing may have `short`. In a series both refuse it (`/series/1/short: leave it out`). README.md does not say so.

**Older sentences that the new kind breaks**

6. **README.md:431, "after them only the first".** The title of ice, "Arctic sea ice [grew|shrank] most in September", names September after the two words, and the first series is March. The contract's own example breaks this advice. The code does not check it.
7. **Schema line 687, "A limit between two dates is no such rule".** A trend with a `least` is taken by both. See fault 3.

**No input can show these**

- Description of `claimed`, "Only these are drawn, and the node stands on the first that holds": nothing draws a result yet, as README.md says.
- Description of `said` in a series, "Left out, it is said with "for"": no code says it.

**Beside them**

- "Two marks at least" is refused by both (`/marks has "1": write 2 at least`), but no text in README.md, CHANGELOG.md or the descriptions says it.
- With `most: false`, the title of ice still says "most", and both take it. `taken.jsonl` keeps that title.

I found no fault in the other added sentences. I tried the limits of the series and of the claims, phrase, rule and statistic for a claim, no `holds` without claims, the figures in a title, and what the schema does not see. The lines added to CHANGELOG.md hold.

## Proof that the copy is back

- After each fault, `diff -r trial/clean mutant` was empty. At the end it was empty again (exit 0), before and after the last run.
- The SHA-256 over all files of the copy is the same before and after: `314dfb31c78d08f2768e6eebf62f6241a18f986a491d42c03491b81650c642f4`.
- The last run with no fault: `ok …/armorer/results 3.739s`.
- I waited for the other run to end before my first test, and ran one process of tests at a time.
- I ran no git command myself, but one `go build` of my probe asked git for a version stamp, got exit 128 and stopped. I turned the stamp off.
- My files are in `~/.claude/jobs/4c8f8c6a/tmp/p6/trial/`. `faults.py` holds the six edits, `run.py` replays them, and `inputs.py` with `probe.py` replays the inputs.
````
