<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of the contract of a result, 2026-12-24

- Skill: /progetta
- Commit: `6e7612f1`, in the worktree `.claude/worktrees/result-contract`. The inventory was read at `a5a3c5f3`; the two merges between them touch none of its paths but the docs named in "Plan".
- Designs: increment 3 of `.ai-docs/reports/systems/2026-12-24-data-foundations-3.md`, called "the foundations" here.
- Decisions: ADRs 0118 and 0119, made in this run.

## Summary

- The signed contract becomes `results/result.schema.json`, and its one reading becomes a Go package, `internal/result/`: it refuses a broken result by name, gives each verdict, writes every sentence, and refuses a piece that says anything else. The 105 published results of monados pass through it, with their words and conditions written once.
- Two new folders, `internal/result/` for the mechanism and `results/` for the data; no file of the works in the queue changes, but for lines in shared docs.
- Four pull requests. Level: full, because it adds a published interface, a one-way door from 1.0.0.

## Goals

Terms. A *result* is all that a study says of one measure, as data. A *run* is one execution of a measurement. A *level* is what stands for a group of runs, their median or their mean. A *verdict* says whether a difference holds, by the rule of the study. The *reading* is the code that turns a result into verdicts and words. A *piece* is what is met alone: a page, a slide, an A4 sheet, a cover, the image of a README. An *entry* is one line of a history of monados, `../monados/benchmarks/results/<study>.jsonl`.

The problem: the signed contract lives in a report. Its reading is 1,469 lines of JavaScript that no check runs, its schema does not load in the validator of the project, and nothing on the default branch can refuse a false claim.

| Goal | Met when |
| --- | --- |
| G1. A result that leaves the contract is refused by name, by the schema and by the reader alike | `TestReadRefuses`, `TestAgree` |
| G2. A verdict is exact at its limits: 9.9, 10 and 10.1%; 99.4, 99.5 and 100% (ADRs 0110, 0111) | `TestVerdicts`, `TestExactlyTenPercentHoldsAtEveryScale` |
| G3. Every sentence comes from the data, and a false piece is refused (ADRs 0114, 0116) | `TestSentences`, `TestPieces`, `TestFalsePieces` |
| G4. Each published result is read, with its words and the conditions of its study (ADR 0115) | `TestPublished`, `TestRegisterFollowsItsSchema` |
| G5. The Go reading says what the signed one says | 160 results, 1,763 comparisons equal, none different; tried in this run |

The request, part by part:

| Part | Holds | What the design does |
| --- | --- | --- |
| "Waits for nothing" | yes | tried on `6e7612f1` |
| "Every published result" | in part: a page is written again at each run and keeps no runs. The runs are only in the entries, and an entry is added only when something changed: the page of the boot says 7.34 s, its entry 7.50 | a published result is one of the last entry of its study, with its date and commit |
| "Its words" | in part: 22 measures have the words of a canvas, enough for the 77 results that can go on one. None of the 38 measures with numbers has the phrase a page needs | the phrase is refused by name until `/copy-scrive` writes it, before increment 4 of the foundations |
| "Its conditions" | no, for 18: Wi-Fi and sound left out the virtual machine | added: question 2 |
| The five kinds | yes | the schema and the reader take all five; the words of a trend wait for its increment, by ADR 0112 |

The questions, with their answers, are in "To decide".

## Non-goals

- **Drawing.** No place, width or mark: increments 4 to 7 of the foundations. So there is no render and no crit.
- **The verdict and the words of a trend:** increment 7. Until then the reading refuses them by name.
- **The phrases of the pages,** and `basis`, what a value is made of when it is not a run: `/copy-scrive`.
- **Changing monados.** Its results do not get members for their rule or words: ADR 0116 calls that another work.
- **A public Go package or a program.** Nothing asks for one: `internal/` cannot be imported from outside.

## Choices

Drivers, in order of weight: 1. a piece met alone is true (ADR 0103); 2. a fault stops at the entrance and has a name (principle 11); 3. one source for each fact (principle 9); 4. essential only (principle 10); 5. the patterns that exist (principle 13). Go, and one resolver that every other language reads, are the user's (ADR 0020): a constraint.

### Choice 1: how the signed reading reaches the code

| Option | True | Essential | Pattern |
| --- | --- | --- | --- |
| Written again in Go (chosen) | exact numbers from the text of the JSON, `math/big` | about 2,040 lines of code, no new tool | as `dtcg`, `ramp` |
| The signed JavaScript, moved into the repo | floating numbers, corrected by hand: a miss within a ten-millionth of the rule prints "10.000000%, and the rule asks 10%" | a second language, its runtime, lint and tests | none |
| Status quo: in the report | no check runs it | nothing | |

- The strongest case for the JavaScript: it is signed, and a port can differ. It loses because the difference was measured: none, on 160 results and 1,763 comparisons.
- **What the signed one takes and the new one does not:** directions outside the lists of ADR 0118, as colder and warmer; a phrase with "every" or "half"; a name with a backquote; a number of more than 40 characters, from 1e15 up, or under 1e-12. None is in the 105.

### Choice 2: who refuses a broken result

| Option | Named | One source | Essential |
| --- | --- | --- | --- |
| The reader refuses by hand; the schema runs in the tests, and one test holds the two together (chosen) | yes, a refusal for each fault | two, held | the validator stays out of the code, by ADR 0023 |
| The validator at run time | by the path in the schema, no name | one | third-party code in the resolver: ADR 0023 refuses it |
| The reader interprets the schema, as the signed trial does | by path | one | a small validator of our own |

- The strongest case for the validator: two sources drift. `TestAgree` breaks seven examples 4,646 ways: both refuse 3,476, both take 1,154, and 16 differ. All 16 are rules between two members, which a schema cannot say, as the name of a series that is not there. The test fails on any other difference.
- The schema was broken too, 189 rules one at a time: 180 are seen. The other nine it says twice, as `type` on each kind and on the whole.

### Choice 3: how a text marks a typed value

| Option | True alone | Essential |
| --- | --- | --- |
| Plain text, a typed name between backquotes, as titles already do (chosen) | yes | nothing to escape; a name may hold no backquote |
| A list of spans, each text or code | yes | a type more, and every comparison goes through it |
| HTML, as the signed trial | only on a page | escaping, and tags on a canvas |

The strongest case for the spans, the choice of `Plan`: a page needs the code apart. It comes when a second kind of mark does; today one split on a backquote gives it.

### Choice 4: where the words and the conditions live

| Option | One source | Essential | Refused by name |
| --- | --- | --- | --- |
| One table, `results/monados.json`, with its schema, joined to the entries by a test (chosen) | yes: a measure once, a condition once for its table | 515 lines | a new measure, table or column |
| The 105 results in the form of the contract | no: the words of a measure up to five times | 5,722 lines | |
| Members of the results in monados | yes | changes another project and its history | later, ADR 0116 |

### Choice 5: which entries the tests read

| Option | Stable | Sees a new measure |
| --- | --- | --- |
| A dated copy of the last entry of each study, in `results/testdata/monados/` (chosen) | yes | when somebody copies again |
| The live files of monados | no: the bot of the benchmarks opens a pull request that is red for want of words, after the merge that added the measure | at once |
| Both | the second half has the same fault | at once |

- The strongest case for the live files, the choice of `Plan`: a copy grows old in silence. It loses because the red falls on a robot that cannot write words. It would win if the check of the words ran where the measure is added, in monados.
- The copy, from the monorepo at `6e7612f1`:

| Study | Entry of | Measured on commit | Results |
| --- | --- | --- | --- |
| audio | 2026-12-14 | `c1e4c3883542` | 4 |
| boot | 2026-12-14 | `dca72a4411ff` | 1 |
| disks | 2026-12-17 | `9bd173202ea6` | 72 |
| memory | 2026-12-19 | `0d22db9926dc` | 9 |
| network | 2026-12-24 | `123ed705bd33` | 19 |

### Choice 6: the values the contract takes, and the rule for monados

ADRs 0118 and 0119 argue them. In one line each: the words of a direction come from closed lists, since swapping two free ones printed "34% faster" on a slower result; and the least difference of a history, between two dates, never judges two systems.

**This changes a signed state.** In the foundations "Clock one hour ahead" reads "Not clear". It is a loss that holds: 5.14 s with monados against 0.31 s with NixOS, no run of one near the other. A slide now says "4.83 s more time to set the clock right with monados than with NixOS". It is the only verdict of 105 that changes.

## Conflicts

- **True alone against as many covers as can be:** "fragments" is longer than the signed "pieces". Truth wins; see "Doors".
- **One source against essential:** the reader repeats the schema. The name of each refusal wins, and a test holds the two.
- **A fault seen at once against a green pipeline:** Choice 5. The pipeline wins, and the limit is written.

## Pre-mortem

Six months later this was undone. The three likeliest reasons:

1. **The reading and the schema drifted apart.** It held: a first `TestAgree` missed 20 rules taken out of the schema, among them a member too many on the result itself. Changed for it: the cases it lacked.
2. **A page said a number that monados no longer publishes.** It holds in part: the copy grows old. Changed for it: each entry keeps its date and commit, only tests read it, and the increment that first draws a published result copies again.
3. **A false word passed because everything was green.** It holds, and no check can see it: a condition or a phrase that is false passes. Changed for it: the words of a study are in one table a person can read whole, and the limit is in its doc.

## Doors and blast radius

| Choice | Door | Why |
| --- | --- | --- |
| The names, kinds and required fields of `result.schema.json`; its closed values; what `rule`, `least`, `statistic`, `{word}` and `{unit}` mean; its path and dialect | **one-way from 1.0.0**; until then a line in the changelog | products write results by it |
| The Go package, the table of monados, the copied entries, the backquotes | two-way | inside the module |

- **Migration plan:** no product uses Armorer. After 1.0.0 one more value in a list, a new optional field or a new kind is a minor version. A rename, a removal, a new required field or a changed meaning is a major one, and the old name stays valid, marked, for one major version (ADR 0011).
- **Backup:** none needed, no data is kept.
- **Test before the release:** `TestAgree` and `TestReadRefuses` hold each name and value. The confirmation of the user, still to come, is due before 1.0.0.
- **Blast radius:** no deployment reads it. When it is wrong, the unit tests of `armorer/` stop the pull request.
- **A cover at risk,** for increment 5 of the foundations: "39% fewer fragments", the save of a game. The four other results in fragments were already refused, for the width of "86,776". Nobody measured the new width.

## Surface

None on a system: nothing listens, runs or keeps data. The reader takes text from a file of the repository. A number of more than 40 characters, or with an exponent that would fill the memory (`1e400000`), is refused before it is computed: `TestReadRefuses`.

## Data and code

One deployment: none reads it. The rule, the statistic, the words and the conditions are data, in `results/`; the code names no study, measure or system (principle 12).

## Tests

All are unit tests, run by `task test:unit` on the machine of the user and in CI. The two packages take about a second.

- `source/faults.txt` has every fault, seeded one at a time: 86 in the code, 18 in the table and the entries, 189 in the schema, and a control with none. All the faults of the code are seen, and 16 of the 18 of the data.
- **Two pass every test, and are for the person who reviews:** a condition that is false ("on a real desktop"), and a phrase about something else.
- **No test sees** either a denial typed in a phrase ("not"), nor a page of monados that no longer says what the table says. The schema in Go and the reader differ on one thing no test tries: a space that does not break, at the edge of a text, passes the first alone.
- The limits of G2 are written as signed values, never computed by the code they check. Each refusal differs from a result that passes in one part alone. Each member was left out, and the empty, partial and doubled inputs are refused.

```sh
/usr/bin/python3 -I faults.py <armorer with the four diffs> <an empty folder> <go>
/usr/bin/python3 -I schema.py <armorer with the four diffs> <an empty folder> <go>
```

## Plan

Four pull requests, in this order; each is green on the ones before it, tried, and they are reverted from the last. The session asked to join two that stay under 1,000 lines together: none do, since the smallest pair, 2 and 4, has 1,597. `source/<n>-<name>.diff` holds each, and `git apply` takes the four from the root of the monorepo at `6e7612f1`.

**The diffs are a draft.** Their tests pass, and the JSON is in the format of the repository. The Go lint has about 600 findings on them, two thirds in the tests: `/implementa` splits the long functions, names the repeated texts, writes the tests in the style of the module, and gives the waivers that `internal/dtcg` already has. The change of files is free; the values are not.

| # | Title | Files | Tests | Lines |
| --- | --- | --- | --- | --- |
| 1 | `feat(armorer): add the contract of a result` | `results/result.schema.json`; `internal/result/contract.go`, `read.go`, `testdata/examples.json` | `TestReadRefuses`, `TestEachMemberLeftOut`, `TestAgree`, `TestEveryMemberIsDescribed` | 2,124 |
| 2 | `feat(armorer): judge the difference of a result` | `judge.go`, `claim.go`, `number.go` | `TestVerdicts`, `TestExactlyTenPercentHoldsAtEveryScale`, `TestLevels`, `TestLead`, `TestGroupsOfOutcomes` | 739 |
| 3 | `feat(armorer): write the sentences of a result` | `page.go`, `canvas.go` | `TestSentences`, `TestTitles`, `TestPieces`, `TestFalsePieces` | 1,079 |
| 4 | `feat(armorer): read the published results of monados` | `results/monados.json`, `monados.schema.json`, `testdata/monados/*.jsonl` | `TestPublished`, `TestRegisterFollowsItsSchema` | 858 |

Each JSON file has its `.license` beside it. The entries stay `.jsonl`, which the formatter of JSON leaves alone, as in monados.

The docs:

| With | Doc | Becomes |
| --- | --- | --- |
| 1 | `.ai-docs/code/internal/result.md`, `.ai-docs/code/results.md` | new, from `.ai-docs/templates/module.md`; each later increment adds its part |
| 1 | `.ai-docs/overview.md` | two rows; "the data lives in `tokens/`" and in `results/` |
| 1 | `CLAUDE.md` and `AGENTS.md` | the map gets `results/` and `internal/result/`; 174 lines today, of 200 |
| 1 | `CHANGELOG.md` | its first sentence covers the contract of a result too; "Added" names the schema and its five kinds |
| 1 | `README.md` | where the schema is, for who writes a result, and its limits: three things, four series, the closed words |
| 1 | `.ai-docs/topics/design/data.md` | "The contract" points to the schema; the contract is built |
| 3, 4 | `results.md` | what no test holds, from "Tests"; when to copy the entries again |

`worktree-token-views` changes `overview.md`, `CLAUDE.md`, `AGENTS.md`, `README.md`, `CHANGELOG.md` and the register too: whoever lands second joins lines, never values.

## Rollout

- **How it reaches its users:** by the merge. No release, no deployment, no product.
- **Old and new together:** nothing reads the contract until increment 4 of the foundations.
- **The check of the owner,** in `armorer/`: `task test:unit`.
- **The signal to go back:** that check red on the default branch. The way back is a revert, from the last of the four.

## To decide

Asked together on 2026-12-24, answered by the session `manager-sessioni-claude` on the user's delegation.

| # | Question | Recommended | Answer |
| --- | --- | --- | --- |
| 1 | Does `least` of the history of monados judge two systems? | no: runs apart and 10% | no; the change of the signed state "clock" is written here and in the pull request (ADR 0119) |
| 2 | Do Wi-Fi and sound say "in a virtual machine", "VM"? | yes, 18 results; no cover is lost | yes: ADR 0115 applied to results it did not name |
| 3 | "Fragments", as the study, or "pieces", as the signed drawings? | "fragments" | "fragments"; the width of the one cover is left to increment 5 |
| 4 | **One-way door:** the contract with closed values, in draft-07 | yes | yes (ADR 0118), **with the confirmation of the user still to come before 1.0.0** |

- **Added after the answer:** `verb` is closed too, to the three the results use. Told to the session with this report; opening it again is one line.
- **A proposal for a skill, waiting for the yes of the user,** since the delegation does not cover the skills. In `.claude/skills/sistema-progetta/SKILL.md`, after "The condition a piece states is read in the doc that says how it was measured":

  > - The rule that judges a result is read where its study uses it, for that comparison alone: a limit between two dates never judges two things.

  It would have caught the fault of question 1; the line above it covers the conditions, not the rule.

## Independent design

`Plan` designed the same change on its own, and tried its own port: no difference from the signed reading up to the claim.

- **The same:** Go, `internal/result/` and `results/`, the schema in the tests with a test that holds the two, exact numbers, draft-07, four pull requests in this order.
- **What it found and I had not, now in the design:** the four false pieces that ADR 0118 closes, the misspelt place, the exponent that fills the memory, the use of `least` between dates, the members with no description.

| Where it differs | Here | Why |
| --- | --- | --- |
| Texts as spans | backquotes | Choice 3 |
| The live entries, and a frozen copy | the copy alone | Choice 5 |
| One type of error with fields | a named error for each refusal, as `internal/dtcg` | the pattern of the module |
| An adapter package for monados | the join is in the test | nothing but the test joins today |

## Independent critique

- Level: full, because it adds a published interface.
- Plan: its options and what they changed are in "Independent design".
- PENDING: the two critics of `/revisiona` read this design next, and ADRs 0118 and 0119 with it.

## Sources

Read on 2026-12-24:

- The foundations, with their source; their second crit and its false pieces; ADRs 0011, 0020, 0023, 0035 and 0103 to 0116.
- `internal/dtcg`, `internal/ramp`, `tokens/schema_test.go`, `scripts/test`, `REUSE.toml` and the scripts and lint of `../tools/checks/` at the commits of the header.
- monados: `benchmarks/history.py`, `claude_docs/code/benchmarks.md`, the `measures.py` of the disks and the network, `docs/benchmarks/`, and the histories.
- `github.com/google/jsonschema-go` 0.4.4, in the module cache; `encoding/json/v2`, `math/big` and `regexp` of Go 1.27.5; Biome 2.6.11.
- The Figma file, in the frames this work needs; the change takes no value from it.

Found on the way, and told to the session: 10 commits of the robot replaced the last entry of the network's history instead of adding one. It is followed as a work of its own; the copy here is safe, since it names its commits.

Not verified:

- **The width of any sentence.** The forms come in order, the fullest first; what fits is for the increments that draw.
- **`task check` on the draft,** which its lint would stop. The tests, the format and the lint of the JSON were run on the four diffs over `6e7612f1`.
- **The tests of the signed JavaScript,** which need the layout of its report built: its reading was run on the same results instead.
- That any reader understands "4.83 more s to set a clock" on a cover: a person has not read it.
