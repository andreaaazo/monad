<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the random results, 2026-12-25

- Skill: /implementa
- Commit: `test(armorer): try the schema and the reader on random results`, on the branch `test/try-the-schema-and-the-reader-on-random-results`, over `351ce23e` of the default branch.
- Answers: piece 6 of `.ai-docs/reports/designs/2026-12-24-result-contract-2.md`, "Plan", the first of two halves. The second is `.ai-docs/reports/reviews/2026-12-25-implementation-general-test.md`, piece 6b.

Words used here: a *result* is all that a study says of one measure, as data. The *schema*, `results/result.schema.json`, and the *reader*, `internal/result/`, both say which results are taken. A *start* is the number that a run draws its random results from. A *fault* is a change made in the code on purpose, to see whether a test falls.

## Agreed

- Piece 6: a test on random results, which stops what is false and does not repeat the rules of the code.
- Asked by the session `manager-sessioni-claude`, which decides on the user's delegation:
  - **Piece 6 is cut in two pull requests**, each green alone, with one review for both: the random results and the reader here, the verdict in 6b. The draft had 953 lines, made before the verdict of a trend; with a trend, the levels and the decimals of a share it has 1,775.
  - **This half never says that the verdict is proved.** 6b does.
  - **Random starts, on two conditions.** A red tells who meets it the start, the exact command, and that the fault may be older than their change. A fixed list stands beside, tried at each run, and each result that finds a real fault enters it with the fix. With no real fault yet, it starts from those planted on purpose.
- Before the starts became random, the rules were searched for one that wants a test the same each time. No ADR has one. Principle 11, "Deterministic", speaks of generated files, and "Reproducible" of builds. The design had chosen fixed ones, "because a red that comes and goes is worse than a fault found later". A design is a report, and no run changes it: the change is written here and in "Random results" of `.ai-docs/code/results.md`.
- Level: full. By the table it would be light, tests added and none weakened. In doubt the higher: a test with random starts reaches every pull request, and 6b answers for what a page will claim. The manager session starts one `/revisiona` for both.
- **It has 914 lines to read**, documents and data apart.

## Points

| # | Point | Files | Proof |
| --- | --- | --- | --- |
| 1 | Done. Random results of the five kinds, right and wrong | `results/random_test.go` | the test fails when a run reaches no result of one kind, or none that breaks one of the rules of the next row |
| 2 | Done. `FuzzSchemaAndReaderAgree`: the reader takes what the schema takes and no rule of its own forbids, and refuses the rest | `results/agree_test.go`, `results/given_test.go` | of the 28 wrong pairs of a title, each let into the reader alone, 26 are seen on one start, and the other two on another; of 32 words taken out of its lists, 31, and the last on another; below |
| 3 | Done. The fixed list, 20 results here | `results/testdata/found.jsonl` | each line falls on the fault it is named after: `faults.py … found` |
| 4 | Done. What a red says | `results/random_test.go` | read on a planted fault, below |
| 5 | Done. "Random results", the lines of each piece, the hole found in the tests of the reader | `.ai-docs/code/results.md`, `.ai-docs/code/internal/result.md` | read |

**What differs from the draft, and why.**

- **The two are compared both ways.** The draft asked only that the reader takes nothing that the schema refuses. The reader refused more unseen, so an honest result could be refused and no test fell. So the test has a new name.
- **The test works out by itself when the reader may refuse more.** Five rules compare one member with another, and draft-07 cannot say them: `breaks()` has them again, from `README.md`. A first form believed the name of the refusal: the trial made the reader refuse a phrase that does say its unit, and no test fell.
- **The random results reach more:** a difference that starts from none; a trend with its claims, in any order, of three values or four, and with values that are missing; a pair with a run too many, a series with a value too few, a claim of a series that is not there; a title, with each pair of words either way round; a word that compares, typed in a text; a difference close to the percent that the rule asks; a `least` as large as that percent; two means whose share ends at a half. Each came from a fault that no result showed.
- **The starts change at each run**, as agreed above.

Doors: two-way. No code that ships changes.

What a red says, on a planted fault:

```text
{"kind":"things",…}
  the schema says <nil>, it breaks the rule "", and the reader says result: …
These results change at each run: what they found may be older than this change. In armorer/, this does them again:
RESULTS_START=1 go test -run '^FuzzSchemaAndReaderAgree$' ./results
The fix adds the result that failed to testdata/found.jsonl, which each run reads.
```

## Mutation trial

The subagent's trial is in the report of 6b: it is one trial for both halves.

### The faults, seeded by script

`source/faults.py` plants each fault in a copy and runs the random tests alone, with no listed case: what it sees, random results see. Each run has a ceiling of 4 GB and of 120 s, two at a time.

- **On the reader, one fault in five of all that a change of one word makes:** `source/faults.reader.txt`, **414 faults, 152 seen, 132 that do not build, 130 not seen**. The listed cases were then tried on the 130: they see 108.
- **The 108 that the listed cases alone see** are refusals of what no random result does, as a member of another type, a number of 41 characters or a series with a value too many; letters and spaces that no random text has; the names of the refusals.
- **The 22 that no test sees:** fifteen change the words of a refusal, and one which of two pairs it shows, as `.ai-docs/code/internal/result.md` says already. Five change nothing. **One is a hole:** the reader could look for the first figure of a text alone, and "99 reads of 100", where nobody measured 100, would pass. The code is right today, and no case would tell if it changed. It was there before this piece: named in "What no test holds" of `internal/result.md`, and one row of `refused.jsonl` closes it.
- **Two starts close to each other share their results,** since a start is the number of its first one: 1 and 2 have 7,999 in common. To try a fault on others, take one far away. A run draws its own among 18 billion billions.
- Those planted by hand, with their count, are in the report of 6b.

To run it again: `python3 -B -I faults.py <armorer> <an empty folder> <go> planted|verdict|reader|found [<a start>]`. On this half alone, `verdict` sees nothing: it waits for 6b.

## Surface

None: nothing listens, runs with a privilege, trusts a key or keeps data.

## Rollout

- It takes effect at the merge, and changes nothing for anyone: it is a test.
- After it, from `armorer/`: `task test:unit`.
- **A new kind of red.** A start can find a fault that was there before, in the pull request of someone else. The message says so. The code of today was read on 392,000 results of the final form, 49 rounds in 100 s, and nothing false was found.
- The signal to go back: a red of `FuzzSchemaAndReaderAgree` whose result is right, which means that the test is wrong.
- **The text of the pull request:** "Try the schema and the reader on 8,000 random results at each run: both must take a result, or both refuse it.

  The results change at each run. A red prints the command that does them again, and says that the fault may be older than the change under test. A fixed list, tried at every run, keeps the results that found a fault.

  Tests alone: they hold the code of the one before. The verdict is not read yet: the next one reads it."

## Checks

- `task check` of the whole repo: green. `task test:unit` of `armorer/`: green, 15 s, `results` 6 s and `tokens`, the slowest, 14 s, with the machine loaded.
- `golangci-lint`, ruff and biome of `tools/checks` on `armorer`: no issue.
- Only CI can show how a start of its own goes: the job of the unit tests of `armorer`, and its red prints the start.

## Verified

- The random test and the fixed list take 1.2 s, three times out of three; the whole package 5 s.
- Tools: Go 1.27.5, golangci-lint and the formatters of `tools/checks`, Python 3, all from the machine.

Not verified:

- **How often a start finds an old fault in CI.** Nobody can say before it happens.
- One run meets a given pair of words with a given sort of unit from none to fifteen times: a fault on one pair alone can pass a run and fall on the next.

## Way back

`git revert` of the one commit. 6b goes back first, since it reads the same random results.

## Independent critique

- Level: full, by the rule above. By the rule of that level the critics are those of `/revisiona`, one review for both halves.
- Critic: none in this run.
- Trial: one for both halves, in the report of 6b.

### Brief

In the report of 6b.

### Reply

In the report of 6b.

### Verdicts

In the report of 6b.

### Rebuttal

None.

### To decide

None left. The two questions sent to `manager-sessioni-claude`, on the user's delegation, with their answers:

| Question | Answer |
| --- | --- |
| Piece 6 passes a thousand lines: two pull requests, one without the levels, or one over the limit? | two, as proposed, with one review |
| Starts that change at each run, or fixed? | that change, as proposed, with the two conditions above |

## Sources

Read on 2026-12-25:

- The design of piece 6 with its draft `source/6-general-test.diff`; `.ai-docs/code/results.md` and `.ai-docs/code/internal/result.md`; `CLAUDE.md`, `.ai-docs/principles.md`, the checklist, `.ai-docs/critique.md`; ADRs 0111, 0112 and 0118.
- `testing.F`, `math/rand/v2` and `encoding/json/v2` of Go 1.27.5, in the standard library of the pinned toolchain.
- No option of a dependency joins: nothing was read for one.
