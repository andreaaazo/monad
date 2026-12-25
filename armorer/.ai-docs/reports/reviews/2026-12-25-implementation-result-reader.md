<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the reader of a result, 2026-12-25

- Skill: /implementa
- Commit: `feat(armorer): refuse a broken result by name`, on the branch `worktree-result-contract`, over the commit of the contract. The subagent read its first form, `638edb37`; what its trial changed is in the one commit.
- Answers: increment 2 of `.ai-docs/reports/designs/2026-12-24-result-contract-2.md`.

Words used here: a *piece* is one of the ten pull requests of the plan. A *fault* is a small change made on purpose, to see whether a test fails. The *reader* is `internal/result`, which refuses a broken result by name.

## Agreed

- Increment 2, "the reader of that shape": the draft `source/2-reader.diff` of the design, applied with no fuzz over piece 1, `.ai-docs/reports/reviews/2026-12-25-implementation-result-contract.md`.
- Level: full. Alone it would be normal, since nothing outside the module can import `internal/`. It holds the published contract, and `/revisiona` reads the two together, as `manager-sessioni-claude` decided on the user's delegation: one commit each, one review on both, two deliveries.
- Same limit: at most 1,000 changed lines to read. **It has 991**: 653 of code and 338 of tests. Eight more cases are data.

## Points

| # | Point | Files | Proof |
| --- | --- | --- | --- |
| 1 | Done. The reader: `Read`, the numbers as they are written, the words, the eleven names of a refusal | `internal/result/{contract,read,refusal,words}.go` | 448 faults made from the code itself, `source/faults.txt`: 376 seen, 20 do not build, 52 not seen, named below |
| 2 | Done. The reader and the schema held to each other | `results/agree_test.go` | the draft, with two changes: a case wants its refusal and no other, and what the refusal found is what the case wrote |
| 3 | Added to the draft. What is no result at all, each value that the schema lists, the four parts of a refusal with its measure, and a number kept as it is written | `results/refusal_test.go` | below |
| 4 | Added. The words and the characters of piece 1 are tried on the reader too | `results/text_test.go` | each word and each row of characters taken out of `words.go`: red |
| 5 | Done. The docs of the table, the map, and the "Confirmation" of ADR 0118 | `.ai-docs/`, `CLAUDE.md`, `AGENTS.md` | read |

**Why the draft was not enough.** No test gave the reader a text that is not JSON: with its check of a broken text taken out, the reader never ended, and every test was green. No test read the line that a refusal prints, nor an unknown kind. A refusal under two names passed as either.

What differs from the draft, and why:

- **The comment of the package** says that it reads and refuses. The draft also said that it judges and writes, which pieces 5 and 7 bring (finding 7 of the critic of piece 1).
- **A word that compares** is refused with "say what was measured, with no word that compares or counts". The draft said that "the reading adds" the word, and no reading does yet.
- **The limits that a message gives** for a number and for the digits come from the constants. So "1e15" is written "1e+15", which a file may hold too.
- **A condition that could not happen is gone:** digits under zero. A negative number is refused before.

Doors: the names and the places of the refusals are of an internal package, so two-way. The rules are those of the schema, one-way from 1.0.0 with it.

## Mutation trial

A subagent in its own copy, with the faults of the script known, so that it looked elsewhere. Six faults, five survived. Each survivor was planted again here, on the corrected piece.

| # | Fault | Now |
| --- | --- | --- |
| M1 | a number is read through a rounded one: 0.1 is no longer one tenth | red: a new case, and `TestReaderKeepsEachNumberAsItIsWritten`. No test looked at what `Read` gives back |
| M2 | only a small `e` counts as an exponent, so `1E-400000` becomes 400,003 characters | red: the case "a zero with a capital exponent" |
| M3 | names are compared with the first thing alone | red: the case "the name of the second on the third" |
| M4 | an unknown member is refused before an absent one, so who misspells a name is told to delete it | red: the case "a member with its name misspelled" |
| M5 | a refusal shows the value of another member | red: what was found is held to what the case wrote |
| M6 | an example read once and edited at each place, in a test | caught at once, by luck. The test now fails when no place was tried |

From what it did not try, by reading: the measure before a refusal is held now (taken out: red); a run of 999999999999999.99999 is refused by both sides, and a unit that starts with a figure of another script by the reader alone: both are cases now. The order of the other checks is named in the doc.

### The faults, seeded by script

It ran before the trial, and the code has not changed since. `source/faults.py` lists them from the code: each text and each number, a step each way; each comparison and each condition turned, or held at true and at false; each word of a list and each row of characters taken out; each member and each check left out. 52 not seen:

- 40 are texts: the words of the messages and of the names of the refusals, which the review reads; the name `runs`, which no code uses until piece 4; two that change nothing, a letter that no number holds and what joins two words;
- six are the room that a list is given before it is filled;
- four wait for the other kinds, with piece 4: a result with no rule, or with no `each`, and the check that a member belongs to its kind;
- two are a number of JSON that `big.Rat` does not read, which cannot happen.

`.ai-docs/code/internal/result.md`, "What no test holds", names them. Taking them out would be less code here, and would part this piece from the draft of 4, which stands on those lines.

With the reader there, the 58 faults of the schema that piece 1 does not see are 56: a value more in the list of `better` or of `statistic` is red now.

## Surface

None: nothing listens, runs with a privilege, trusts a key or keeps data. The reader takes a file that a person of the project writes; a number of a million digits is refused before it is read.

## Rollout

- It takes effect at the merge, and changes nothing for anyone: no program calls it.
- After it, from `armorer/`: `task test:unit`, green here.
- The signal to go back: that task red on the default branch.
- **The text of the pull request:** "The reader of the contract of a result: it refuses by name each part that leaves it, says where, and what to write instead. The schema and the reader are held to the same cases, and to each other on every broken member. No program calls it yet: the verdict, the sentences and the canvases come after.

  Two rows differ from what was signed. A word that compares or counts is refused, in a name and a unit too (ADR 0118); a phrase may still hold a figure, or a word of time that is not of its unit, until the next one. And a backquote in a name, or a number from 1e15 up, under 1e-12 or over 40 characters, is refused."

## Checks

- The fast checks: exit 0, with the strict lint, the formats, the licences and the generated files in line.
- The unit tests, `task test:unit`: green.
- Only CI shows: the tests of every module of the repository together.

## Verified

- The eight later drafts apply over this piece with no fuzz, one after the other. With all ten laid, three tests ask for something, and `.ai-docs/code/results.md`, "The lines of each piece", gives it to 3 and to 4.
- Tools: Go 1.27.5, golangci-lint and the formatters of `tools/checks`, Python 3, all from the machine.

Not verified: how a person takes the messages. Nobody has written a result by hand yet.

## Way back

`git revert` of the one commit. Nothing calls the reader; the schema and its tests stay whole, but for the eight cases and the lines of `text_test.go` that go with it.

## Independent critique

- Level: full, by the rule above. By the rule of that level the critics are those of `/revisiona`, which reads this piece with the one before.
- Critic: none in this run for the code. What the critic of the cut found on this piece is in the report of piece 1: findings 7 and 8, both fixed here.
- Trials: M1 to M6, above. Count M: 6 faults, 5 survived; all now caught. Cost: 113,273 tokens, 4.1 minutes.

### Brief

Whole in `2026-12-25-implementation-result-reader/critique.md`.

### Reply

Whole in the same file.

### Verdicts

The table of the trial, above, is the verdicts of M.

### Rebuttal

None.

## Sources

Read on 2026-12-25:

- The design and its `source/`; the report of piece 1 with its critique; `CLAUDE.md`, `.ai-docs/principles.md`, the checklist, `.ai-docs/critique.md`; ADR 0118.
- `go doc` of `encoding/json/v2`, `encoding/json/jsontext`, `errors` and `math/big`, of Go 1.27.5.
