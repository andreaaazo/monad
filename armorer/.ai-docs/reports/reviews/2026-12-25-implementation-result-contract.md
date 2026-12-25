<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the contract of a result, 2026-12-25

- Skill: /implementa
- Commit: `feat(armorer): add the contract of a result`, on the branch `worktree-result-contract`, over `457e62c7`. The two subagents read its first form, `908ff892`; what their findings changed is in the one commit.
- Answers: increment 1 of `.ai-docs/reports/designs/2026-12-24-result-contract-2.md`. The design, its review and the ADRs 0118 and 0119 travel with it.

Words used here: a *piece* is one of the ten pull requests of the plan. A *fault* is a small change made on purpose, to see whether a test fails. The *reader* is the program of piece 2, which refuses a broken result by name.

## Agreed

- Increment 1, "the shape of a result of things": the draft `source/1-shape.diff` of the design, applied with no fuzz over the merge with the default branch at `933f2e1e`.
- Level: full. It adds a published interface, and is one-way from 1.0.0.
- Started by the session `manager-sessioni-claude`, on the user's delegation. Its limit: at most 1,000 changed lines to read, documents, generated files and pure data apart. Its answers on the design are not reopened.
- **One question asked before writing, answered by that session on the user's delegation.** At the full level the critics are those of `/revisiona`: a run for each of ten pieces? Answer: the rule stands, and `/revisiona` is never skipped at the full level; the table sets the level of each piece, not the level of the first; pieces are prepared in pairs that are read together, 1 with 2 first, one commit each, one `/revisiona` on both, then two deliveries; piece 10 has its own.

## Points

| # | Point | Files | Proof |
| --- | --- | --- | --- |
| 1 | Done. The schema of a result of things | `results/result.schema.json` | 542 faults made from the schema itself, `source/faults.txt`: 484 seen. The 58 not seen are in "The faults, seeded by script" |
| 2 | Done. Its cases: 111 refused, 49 that only look so, 4 examples | `results/testdata/` | each new case was added for a fault that passed without it |
| 3 | Done. The tests of the draft, unchanged | `results/schema_test.go` | seen red in the design, and by the faults above |
| 4 | Added to the draft. Each word that a text refuses in each text, each character that nobody sees, a value of another type at each place, a member that no example holds, the kinds that the docs name | `results/text_test.go` | below |
| 5 | Done. The docs of the table, and two sentences for who writes a result | `README.md`, `CHANGELOG.md`, `CLAUDE.md`, `AGENTS.md`, `.ai-docs/` | the kinds they name: five faults, all red. The rest is read |

999 lines to read: 412 of schema and 587 of tests. 362 are data. The plan said 838 and 330.

**Why the draft was not enough.** With it alone, 234 of the first 526 faults passed: most of the words that compare, and nearly all the characters that nobody sees, had no case. One list of words and one of characters, tried in every text, hold them now, in 161 lines.

- `TestEachTextRefusesTheWordsThatTheDataSays` finds the texts by itself: each place that takes "zz". So a new text is tried with no line added.
- `TestSchemaRefusesAValueOfAnotherType` puts a text and a record at each place of each example.
- `TestExamplesHoldEachMemberOfTheContract` was asked by the mutation trial.
- `TestDocsNameEachKindOfAResult`: the kind taken out of `README.md`, one more there, the sentence without `kind`, another in the changelog, one more in the schema: red each time.

Doors: the shape is one-way from 1.0.0, with its plan in the design. Nothing is released, so today it is two-way. **The yes of the user on the closed rules of ADR 0118 is due before 1.0.0.**

## Mutation trial

A subagent in its own copy, with the script of the author unread. Six faults, six survived. Each was planted again here, on the corrected piece.

| # | Fault | Now |
| --- | --- | --- |
| M1 | the record of things takes `$schema` | red: `TestExamplesHoldEachMemberOfTheContract` and a new case |
| M2 | a word that compares ends at a space alone, so "faster, zz" passes | red: each word is tried in brackets too |
| M3 | `conditions` asks for one at least, against its own description | red: the new case "a result that nothing limits" |
| M4 | the helper of the tests walks only the first item of each list, so `code` is tried nowhere | red: "no example holds `code` of thing" |
| M5 | the row of `/measure` out of a table of the test | the table is gone: the places are found. A measure that refuses "all" is red |
| M6 | the reason of a case is refused by its words, not by the runs beside it | still green by itself, and the rule it stood for is held by a new case. The reader names each refusal, so piece 2 sees it |

It also saw that "than, in a name" is "Better Than Adventure", which "Better" alone refuses. The case stays, since the drafts of pieces 3 and 4 stand on its line: the list of words holds "than".

### The faults, seeded by script

`source/faults.py` lists them from the schema: each rule taken out; each number a step narrower and wider; each word, each row of characters and each edge of a pattern; each reference turned to its neighbour; each description changed; and, after the trial, one value more in each closed list, one member more in each record, one item at least in each list. 542 faults, 58 not seen:

- 35 are the words of the title and of the descriptions, which the review reads;
- 14 are a `type` beside a `not` that already refuses what is no text;
- five say twice what the record of the kind says: `kind` at the top and in it, and the `type` of the whole;
- one takes the title away;
- two are a value more in the list of `better` or of `statistic`: the reader of piece 2 holds them;
- one adds a member where it changes nothing, in the first branch of the rule.

`.ai-docs/code/results.md`, "What no test holds", names them.

## Surface

None: nothing listens, runs with a privilege, trusts a key or keeps data.

## Rollout

- It takes effect at the merge, for who writes a result by hand. Nothing is deployed, and no program reads it.
- After it, from `armorer/`: `task test:unit`, green here.
- The signal to go back: that task red on the default branch.
- **The text of the pull request**, with the numbers of today: "This is the first of four that bring the contract: the shape of a result of things. Its words and its title come with the third, the other kinds with the fourth. Of its lines, 999 are the schema and its tests, and 362 are cases. Nothing reads it yet but its tests, and the refusals that its cases name are read from the next one on. The design travels with it."

## Checks

- The fast checks: exit 0, with the strict lint, the formats, the licences and the generated files in line.
- The unit tests, `task test:unit`: green. `./results` takes about a second.
- Only CI shows: the tests of every module of the repository together.

## Verified

- The nine later drafts apply over this piece and the next with no fuzz, one after the other. With all ten laid, two tests of this piece ask for what `.ai-docs/code/results.md` gives to 3 and 4: the kinds in the two files, and the words of a title. Laid so, they also showed two tries that a rule of 3 would have refused for another reason: those moved.
- Four findings of the critic on later drafts, planted again in a copy: the levels of a pair turned round pass every test in 5 and fail in 7; a panic in each branch of `count()` that is not of the pairs passes in 7; the refusal of a trend with another name passes in 10; a false `most` is taken in 4.
- Tools: Go 1.27.5, golangci-lint and the formatters of `tools/checks`, Python 3, all from the machine.

Not verified: the words of the descriptions by a person who writes a result; none has yet.

## Way back

`git revert` of the one commit. Nothing reads the schema.

## Independent critique

- Level: full, because it adds a published interface. By the rule of that level the critics of the code are those of `/revisiona`, which reads this piece with the next. The critic here read the cut in ten alone, as `manager-sessioni-claude` asked: no reader with an empty context had.
- Critic: `.claude/agents/critic.md`.
- Count: 13 findings: 13 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 197,648 tokens, 5.2 minutes.
- Trials: M1 to M6, above. Count M: 6 faults, 6 survived; 5 now caught, 1 seen from piece 2 on. Cost: 105,851 tokens, 4.1 minutes.

The answer to the question: **the cut in ten holds, and no boundary moves** but a few lines from 7 to 8. All ten drafts build, pass vet and their tests in order, and the counts of the plan are exact.

### Brief

Whole in `2026-12-25-implementation-result-contract/critique.md`.

### Reply

Whole in the same file.

### Verdicts

What a later piece must take is in `.ai-docs/code/results.md`, "The lines of each piece": the design is not written again.

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted, blocking, fixed. Two cases that this run added named the refusal `rule`, where the reader says `number` | seen before the reply too, by laying `2-reader.diff` over the piece: red. With `number`: green | `work:` no test of this piece reads `want`, and the reader was at hand in the next draft. Each case added later is laid under it |
| 2 | Accepted, important, for 5: two rows of `verdicts.jsonl` with the levels of a pair | planted again: green in 5, red in 7 | `held:` `.claude/skills/implementa/SKILL.md`, "Write and prove": "Then the other way round: change or delete alone each value, condition and message". The implementation of 5 runs it on that piece alone, so it would be seen there too |
| 3 | Accepted, important, for 4: the description of `most` says what a program does not do | planted again: four series, each first in turn, all taken | `held:` the same section: "each sentence that tells a reader what to do, in `README.md` or in a schema: change it alone and see a test fail, or name it" |
| 4 | Accepted, important, for 7 and 8: the branches of `count()` and `even()` move to their first caller | a panic in each: green in 7 | `held:` `.ai-docs/principles.md`, principle 5 |
| 5 | Accepted, important, for 3: a line of the changelog | read: the plan gives one to 1 and 4 alone | `held:` `CLAUDE.md`, the row of `CHANGELOG.md`: "every change to the tokens and to the contract of a result" |
| 6 | Accepted, important, fixed here: both files say that nothing *draws* a result yet, which stays true with the reader | read | `held:` `.claude/skills/progetta/SKILL.md`, Phase 2: each word a design makes true is searched, and "each line it makes false is in the plan" |
| 7 | Accepted, important, fixed in 2: the comment of the package says that it reads and refuses; 5 and 7 add their verb | read | `held:` the same line |
| 8 | Accepted, minor, fixed in the text of 2 | in 2 a phrase with a figure is taken by both sides | |
| 9 | Accepted, minor, fixed: the text above has the numbers of today | counted | |
| 10 | Accepted, minor. `README.md` names the figure in a phrase among what the schema does not see. The descriptions stay: they tell a person what to write, and that is already so | read. The one at the top names what the contract is for, and `kind` says what it holds today | |
| 11 | Accepted, minor, for 5, 6 and 8: named in the text of each | read | |
| 12 | Accepted, minor, for 5: one row for a trend | planted again: another name for that refusal is green in 10 | |
| 13 | Accepted, minor, for 4, 10 and each piece that brings the test of an ADR | read. The kinds after `kind` are held by a test already | |

### Rebuttal

None: no finding was rejected.

## Sources

Read on 2026-12-25:

- The design and its `source/`; its review; `CLAUDE.md`, `.ai-docs/principles.md`, the checklist, `.ai-docs/critique.md`, `.ai-docs/skills/learning.md`; ADRs 0110, 0116, 0118 and 0119.
- `tokens/` and `.ai-docs/code/tokens/tests.md`, for the validator and the tests of the docs, at `457e62c7`.
- The dialect and the validator: the sources of the design, not read again.
