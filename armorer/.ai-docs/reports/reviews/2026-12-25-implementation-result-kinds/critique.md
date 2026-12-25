<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The critique of the implementation of three more kinds of a result, 2026-12-25

A part of `.ai-docs/reports/reviews/2026-12-25-implementation-result-kinds.md`: the brief and the
reply of the mutation trial, word for word, with the home folder written `~`.

## Brief

````text
You run a mutation trial: you plant small faults in a scratch copy of a Go package and its JSON Schema, and you say which ones no test sees. You change nothing outside the scratch copy.

The scratch copy, yours alone: ~/.claude/jobs/4c8f8c6a/tmp/p4/mutant (a Go module cut down to `internal/result`, the reader, and `results`, the schema `results/result.schema.json`, its cases in `results/testdata/*.jsonl` and its tests). The diff of the change under trial, over the commit before it, is ~/.claude/jobs/4c8f8c6a/tmp/p4/mutant.diff. Read the diff whole, then the tests in `results/*_test.go`.

What the change does: a result as data had one kind, `things`; now it has three more: `outcomes` (one thing, in `thing`, whose runs fall in two groups), `pairs` (two things with as many runs each), `answers` (a yes or a no for each of one to three things). The schema and the reader refuse the same broken results; the few rules the schema cannot write are in `apartRules` of `agree_test.go` and marked `alone` in `refused.jsonl`.

What was already done, so do not repeat it: a script changed each value, line, condition and message alone, took each member out of each list, and gave each kind each member of the others, or one thing more or less, in the schema and the reader together. All those are seen, but for descriptions, words of refusals, and things that repeat another rule.

Your job: 4 to 6 faults that a tired engineer could really make and that such a script would not think of. Prefer faults that take two places together so that the schema and the reader still agree: both loosened or tightened the same way, two checks made one, a condition moved to its neighbour, a check that looks at the first thing only, a rule that holds for one kind and is lost for another (words that compare, backquotes, names that are the same, the unit, the title of an outcome, the digits, the rule on `each`), a refusal that names the wrong place. For each: write it in the copy, run the tests, note which test fails or "survived", then put the files back exactly (keep a clean copy beside to compare, `diff -r` must be empty at the end).

Then read the sentences that this change adds to README.md (section "A result as data") and CHANGELOG.md, and the descriptions that it adds to the schema, against the code: name each sentence that the code does not keep, with the input that shows it, tried on the reader or on the schema.

How to run the tests, always with this ceiling and never more than two processes of tests at once:
  cd ~/.claude/jobs/4c8f8c6a/tmp/p4/mutant
  export GOCACHE=~/.claude/jobs/4c8f8c6a/tmp/gocache GOMAXPROCS=3 GOFLAGS=-mod=mod
  systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 timeout 120 nice ~/.local/share/mise/installs/go/1.27.5/bin/go test -count=1 -timeout 60s ./results
They take about 4 seconds. An exit of 124 or 137 is a fault that was seen, not a run to repeat. First run them once with no fault: they must pass.

Rules: no network, no WebFetch, no git command, nothing written outside the scratch copy (temporary files beside it, in ~/.claude/jobs/4c8f8c6a/tmp/p4/). Do not start other agents. Do not read `../assets/`, nor the folder .ai-docs of the project. Stop only processes that you started.

Give back, as text: for each fault, its number, the files and the exact lines changed (before and after), why someone would make it, an input that the faulty code takes or refuses wrongly, and the test that failed or "survived"; then the sentences, each with its input and what the code says; then the proof that the copy is back as it was.
````

## Reply

````text
**Result: six faults planted, all six survived the tests.** A seventh, planted as a control, was seen. Four sentences are not kept by the code. The copy is back exactly as it was. The clean copy passed before the trial and again after it.

I tried every input on the clean code and on the faulty code, with the reader and the schema both. Names below: `moves` is the `outcomes` example, `login` is the `answers` example.

Why they survive:
- `TestSchemaAndReaderAgreeOnEveryBrokenMember` only asks that the two agree. A rule lost on both sides for one kind is invisible, unless a line of `refused.jsonl` names that kind.
- `TestEachTextRefusesTheWordsThatTheDataSays` runs on `memory` alone, which is of the kind `things`.
- For the three new kinds, the text rules in `refused.jsonl` are only these: backquotes, a unit that is a share (`pairs` and `moves`), one same name each for `pairs` and `login`, and one word that compares (`/thing/name` of `moves`).
- Missing for all three kinds: words of time or speed, figures, words that count, best/worst, any title with `holds`, and digits out of range.

## Faults

**1. The rule on words of time and speed is lost for `outcomes` and `pairs` (schema and reader). SURVIVED**
- `internal/result/words.go`, first lines of `checkNature` (line 216). Before: straight to `texts := ...`. After: `if result.Kind != Things { return nil }` comes first.
- `results/result.schema.json`: the first two members of the top-level `allOf` (from line 4: the `if unit is time` and `if unit is rate` blocks, 112 lines) move unchanged into a new `allOf` of `definitions/things`.
- Why: the `%` condition already stands inside `things`, so the other conditions on the unit look misplaced at the top.
- Wrongly taken by both:
  - `pairs` with unit `MiB` and phrase `in the time to move`
  - `moves` with the same two values
  - `pairs` in `ms` with phrase `in the speed to move`
- The two also disagree now, and no test sees it. For `moves` with unit `MiB` and `title.holds` = ``With `fast`, the network is silent [longer|shorter]``, the schema takes it and the reader refuses it.

**2. The title of an outcome may no longer have `holds` (schema and reader, tightened). SURVIVED**
- `words.go`, `checkTitle`, after `if title.Holds == "" { return nil }` (line 288). Added: `if result.Kind == Outcomes { return refuse(ErrMember, field, "", leaveItOut) }`.
- Schema, `definitions/outcomes/properties/title`. Before: `{"$ref": "#/definitions/title"}`. After: `{"allOf": [{"$ref": "#/definitions/title"}], "description": "...", "not": {"required": ["holds"]}}`.
- Why: an outcome has one thing, so no difference can hold.
- Wrongly refused: `moves` with `title.holds` = ``With `fast`, the network is silent [longer|shorter]``. The clean code takes it.
- No example or case gives an outcome a `holds`, so the tests do not say which is meant. See sentence 4.

**3. The words that compare are allowed in `answers` (schema and reader). SURVIVED**
- `words.go`, first lines of `nouns` (line 244). Added: `if result.Kind == Answers { return nil }`.
- Schema:
  - `definitions/answers/properties/measure`: before, `$ref` to `measure`; after, its own text with `line` and no `judges`.
  - `definitions/answered/properties/{name,said,short}`: before, `$ref`; after, their own text with `line` and `not quoted`, without `judges`.
- Why: a yes or a no compares nothing, and "Boots in less than 10 s" is a natural question.
- Wrongly taken by both, on `login`:
  - measure `Boots in less than 10 s`
  - `/things/1/name` = `faster`
  - `/things/0/said` = `the faster one`

**4. The figures of a title forget the `thing` of an outcome (reader alone; the schema cannot see figures). SURVIVED**
- `words.go`, `checkFigures`, line 171. Before: `for _, thing := range result.all() {`. After: `for index := range result.Things {` and `thing := placed{Thing: &result.Things[index], field: at(string(Things), index)}`.
- Why: this is the one loop over things that is easy to miss when `thing` is added.
- Wrongly refused: `moves` with `thing.name` = `wifi 7` and `title.unclear` = `With wifi 7, the network goes silent for one of two times`. The refusal is at `/title/unclear`, for `7`.

**5. Two checks made one: figures are checked only where there are `words` (reader alone). SURVIVED**
- `words.go`, `checkWords`:
  - Line 203, `result.checkFigures(),`, is removed from the `cmp.Or` list.
  - In the block `if err == nil && result.Words != nil`, before: `err = result.Words.check(result.Unit)`. After: `err = cmp.Or(result.checkFigures(), result.Words.check(result.Unit))`.
- Why: it looks tidy, since three of the four phrases are in `words`. But `outcomes` and `pairs` never have `words`.
- Wrongly taken:
  - `pairs` with phrase `in 9 moves`
  - `moves` with `title.unclear` = `The network goes silent for 140 or 260 ms`
  - `card` (kind `things`, no `words`) with phrase `in 9 waits`
- So the gap touches `things` too: every refused figure stands in `read` or `memory`, and both have `words`.

**6. A name is compared only with the thing just before (reader alone). SURVIVED**
- `internal/result/read.go`, `refuseShared`, line 330. Before: `taken && owner != thing`. After: `taken && owner == thing-1`.
- Why: the usual comparison of neighbours when looking for doubles.
- Wrongly taken: `login` with `/things/2/name` = `NixOS default`, and `card` with `/things/2/name` = `nixos`. Both are names of the first thing.
- The tests try first with second, and second with third, never first with third.

**Control (seen).** In `checkThings`, I moved the check on as many runs in a pair above the loop that checks each thing. `TestReaderRefusesByName` failed on "a reason in a pair", "an answer in a pair" and "a pair with no run".

I found no realistic refusal that names the wrong place and survives. The cases check the field, and all places come from `placed.field`.

**What would close them:**
- a text test per kind instead of on `memory` alone (faults 1 and 3)
- one outcome with `holds`, taken or refused as you decide (fault 2)
- an outcome whose title holds a figure of its name (fault 4)
- a refused figure in `pairs` or `moves`, and in `card` (fault 5)
- the third thing named as the first (fault 6)

## Sentences that the code does not keep (clean code)

1. **Two groups.**
   - README line 374: "whose runs fall in two groups with nothing between them".
   - Schema line 407: "The cut is computed: the widest empty stretch, which must be wider than each group".
   - CHANGELOG line 84: "one thing whose runs fall in two groups".
   - On `moves`, schema and reader both take runs `[1,2,3,4]`, `[5,5,5]` and `[1]`. Nothing computes a cut. The README list of what the schema does not see leaves this out, and the reader does not see it either. `taken.jsonl` even pins "an outcome of one run".
2. **`title` and `words` for all kinds.**
   - CHANGELOG line 86, right after the four kinds: "`title` and `words` hold what a slide, a sheet and a cover say of it".
   - `pairs` with `title.unclear`, `login` with `title.unclear` and `moves` with `words` are each refused as "a member that this kind does not have".
   - `title` is only for `things` and `outcomes`, and `words` only for `things`. The README does not say so either: line 392, "`title` may be left out", reads as true of every kind.
3. **"Again and again"** (README line 375, schema line 456). `pairs` with one run each, `[1]` and `[2]`, is taken by both. `taken.jsonl` pins this too, so it is a loose word, not a bug.
4. **An outcome's title that no data can choose.** The README and the `title` description say that `holds` compares two things and that the data chooses the word. An outcome has one thing and no rule, yet `moves` with `holds` = ``With `fast`, the silence [grew|shrank]`` is taken by both. The change opens this and no sentence covers it.

**Made stale by the change, though not in the diff:** the README introduction to the section (up to line 368) says a result has "its unit, every run of each thing, the conditions, and the rule". `pairs` with a `rule` is refused, `answers` with a `unit` is refused, and only `things` has a rule.

**Kept by the reader alone:**
- Schema line 487, "as many of one as of the other": `pairs` with 3 and 2 runs is taken by the schema and refused by the reader. The README says so.
- Schema line 392, "No name of a thing ... is a name of another": `login` with two things called `saving` gives the same. The README says so.
- README line 419, the list of what the schema does not see, is not whole. It also misses a unit that starts with a figure of another script (`pairs`, unit `٣ s`) and a word that compares written with the old long s (`login`, name `faſter`). Both gaps are older than this change.

**Worth a word:**
- CHANGELOG line 85, "All have their conditions": `"conditions": []` is taken for `login` and `moves`. The schema allows it, "Empty only when nothing limits it".
- "The second less the first", "in the same order" and "never a drawing" are for the writer, and nothing checks them. `pairs` with the second list turned round is taken.

**Tried and kept:**
- `answers` with no unit and no runs
- `missing` only where the kind is `things`
- `conditions` asked of a result (tried on `login`)
- the counts of things: 1 to 3, exactly 2, exactly 1

## The copy is back

- `diff -r mutant mutant.clean` was empty after each fault and at the end.
- `sha256sum -c` on all 22 files, against sums taken before the first fault, gives no difference.
- The last run on the clean copy: `ok github.com/andreaaazo/monad/armorer/results 3.949s`, exit 0.

Left beside the copy, in ~/.claude/jobs/4c8f8c6a/tmp/p4/:
- `mutant.clean/` and `mutant.sha`
- `run.sh`, `probe.sh` and `trial.sh`
- `probe/`, with the exact diff of each fault in `m1.diff` to `m7.diff` (`m7` is the control), the verdicts on each input in `m1.out` to `m7.out`, and the inputs

To replay one fault: `trial.sh m1`. It restores the copy by itself.
````
