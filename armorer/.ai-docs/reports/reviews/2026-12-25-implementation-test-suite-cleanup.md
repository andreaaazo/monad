<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the cleanup of the test suite, 2026-12-25

- Skill: /implementa
- Commit: the default branch at `a1f75564`, which the critic read with this change over it, not committed.
- Answers: proposals 1 to 4 of `.ai-docs/reports/quality/2026-12-25-armorer.md`, read from the branch `docs/audit-the-armorer-tests`. **That report enters the default branch with its own pull request, #288, before this one.**

Words used here: a *view* is one choice of `theme`, `context`, `medium` and `motion`; there are 60. A *fault* is a small change made on purpose, to see whether a test fails. A *panic* is an error of Go that stops the whole test program, so the tests that had not ended say nothing.

## Agreed

- The four proposals in one run and one pull request, as the audit advised and the session `manager-sessioni-claude` chose, on the user's delegation.
- Proposal 4 carries the text of decision 1A of the audit word for word: accepted by that session on the same delegation, and confirmed after the audit said that its count, four texts of four, was certain by construction.
- Level: normal. "A skill or the critic, whose failure is silent", and seven tests leave.
- The session of the type writes tests at the same time, and does not touch these seven.

## Points

| # | Point | Files | Proof |
| --- | --- | --- | --- |
| 1 | Done. The selectors with a colon of the rules of `README.md` are a closed list, in any order; every link of `README.md` is followed | `tokens/sheet_test.go`, `tokens/views_test.go` | S01 to S16, S21, L01 to L13, L90 to L96 |
| 2 | Done. A choice that the schema does not name fails with `the schema does not name the choice %s` | `tokens/views_test.go` | N11 to N32: a panic before, four red tests and none after |
| 3 | Done. Seven tests leave: 248 are 241 | `tokens/tokens_test.go`, `views_test.go`, `contrast_test.go`, `constraints_test.go`, `neutral_test.go`, `schema_test.go`, `fonts/fonts_test.go` | V01 to V12, D17, E01 to E11, X02, Q16, Q35 and Q63: each still caught, and V08 is new |
| 4 | Done. The line of `/implementa` on the sentences that tell a reader what to do | `.claude/skills/implementa/SKILL.md` | compared with the text of the audit, word for word, here and by the critic |

Doors: two-way, all four.

What differs from the change that the audit tried:

- **The motion entered since.** The choices are four and the views 60. `TestTheViewsOfTheTestsAreEveryChoice` compares whole inputs, so it needs no edit for the next choice, and it now refuses a view that the tests read twice too (V08, unseen before).
- **The link to a heading of `README.md` is followed too.** The change that was tried skipped a link with a `#`, and the proposal says every link. A link to a heading of another file fails, since the test looks for a file of that name: no such link exists.
- **Added: `.ai-docs/critique.md` gives a third outcome to a survivor of a mutation trial,** one that changes words alone. Without it that file still asked for the test that the new line of `/implementa` retires (finding 3 below, decided).
- **The list of the selectors is one text,** as the one of the conditions above it, since the linter refuses a name written twice.

## Proof

`source/faults.py` seeds each fault alone in a scratch copy, on the tests as they were and as they are, with the whole suite; `source/faults.txt` is what it said.

| Faults | Before | Now |
| --- | --- | --- |
| The 78 that a test should see | 54 | 74 |
| The 5 that no test should see, H01 to H05 | none red | none red |
| Runs cut by a panic | 8 | 1 |

- None that the old tests saw is lost.
- The four that pass, before and now: a rule with no colon in its selector (S17), the ink of a placeholder and the ground of `@page` from another role (S18, S19), and three pieces of advice of `README.md` turned round (W03, from the critic). `.ai-docs/code/tokens/tests.md` names each.
- The panic that stays is of another test: `TestViewsSchemaTakesTheChoicesOfTheDocumentAlone` on a schema that gives `null` for a choice (N42). It was so before.
- The 38 faults of the Go code that one of the seven tests saw in the audit ran again on the merged suite, by the `run.py` of the audit: all 38 are caught.

`source/conditions.py` changes each condition of the new code of the tests alone, 26 changes, and looks for a fault that is then told otherwise. 23 are held. The other three:

- the count of a view of the document, `++` made `= 1`: the same, since the document never gives a view twice;
- the first check of each "takes its edges", that the file as it is passes, in `tokens/schema_test.go` and in `fonts/fonts_test.go`: without it a broken file still turns the test red, since each edge starts from that file. It is there for the message, which then speaks of the file and not of an edge.

## Surface

None: only tests, docs, one line of a skill and one of the rules of its critique.

## Rollout

- It takes effect at the merge: the tests for who changes `armorer/`, the line at the next `/implementa`.
- After it, from `armorer/`: `task test:unit`, green here.
- The signal to go back: `TestReadmeRulesHoldUnderTheseConditionsAlone` or `TestReadmeLinksToWhatIsThere` red on a change of `README.md` that is right, and that no edit of the list explains.

**For the works that come after:** a rule of `README.md` with a new state adds its selector to the list of `TestReadmeRulesHoldUnderTheseConditionsAlone`. A new choice of the document adds a member to `view` and to `input()`, and no longer to a test of the views.

## Checks

- The fast checks and the unit tests, the browser test among them: green on the final tree. The first runs of the fast checks were red, on the format of the script, on five lines that the Go linter refused, and on a compiled file that Python had left beside the script: mended.
- Only CI shows: the tests of every module of the repository together.

## Verified

- The names of the seven tests stand in no file outside the reports.
- The scratch copies and their Go cache are deleted.
- Nothing seen changes, so there is no render. No token, generated file or word of `README.md` changes, so the changelog has no line.
- Tools: Go 1.27.5 and Chrome Headless Shell by the scripts of the project, ruff 0.17.8, golangci-lint 2.16.0, Python 3 and git, from the machine.

Not verified:

- That a review reads the words that no test holds: a hope, as the audit says.

## Way back

`git revert` of the commit, alone.

## Independent critique

- Level: normal, because a line of a skill changes, and its failure is silent.
- Critic: `.claude/agents/critic.md`
- Count: 9 findings: 8 accepted, 0 rejected, 1 to decide, answered; 0 withdrawn after the rebuttal. Cost: 155,291 tokens, 6.5 minutes.
- The brief and the reply, word for word: `.ai-docs/reports/reviews/2026-12-25-implementation-test-suite-cleanup/critique.md`.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted, fixed: `tests.md` names six tests and what puts them on the list, a whole sentence compared | the tests of the module read for each comparison of words; W01 and W02 turn round a sentence of the two that were missing, and each is told by that test alone | `held:` `.ai-docs/README.md`, "Reports": each fact of a report is verified again before it is used. "Four" came from the audit |
| 2 | Accepted, fixed: `views.md` says that these copies are from before and no pattern, and sends to the rule | read again beside `tests.md` | `held:` `CLAUDE.md`, "Where to look", 2: search each file that names what changes |
| 3 | To decide, answered: below | `.ai-docs/critique.md`, "Subagents" | |
| 4 | Accepted, fixed: an entry of "What no test holds" names the advice of "Colours in a web page" and of the lists beside the rules | W03, the three edits of the critic: no test red, before and now | |
| 5 | Accepted, fixed in the doc: it says "every inline link", which forms the test refuses and which it does not see | the inputs of the critic; `README.md` has none of these forms today, so no code is added for them | |
| 6 | Accepted, fixed: two messages, `%s is read by no test` and `%s is read more times than the document gives it` | V05 and V08, and four changes of the two conditions | |
| 7 | Accepted, left as it is: a schema with `null` for a choice was not agreed, and nothing writes one | N42, the same before and now | |
| 8 | Accepted in part: the constant is `selectors`. The test keeps the name that the proposal gives, and its message says "draw" for a selector and "hold under" for a condition | `tokens/sheet_test.go` | |
| 9 | Accepted, fixed: the header of the script names the folder and the branch that holds it | read again | |

### To decide

**A survivor made of words alone** (finding 3). `.ai-docs/critique.md` gave a survivor of a mutation trial two outcomes, a test that kills it or a job that sees it. For a changed sentence the first is a test that copies the text. Options: A, add the outcome in this change; B, in a work of its own; C, leave it as a risk. Recommended and **decided: A, word for word,** by the session `manager-sessioni-claude` on the user's delegation, as the completion of decision 1A. It is a line of the rules of the skills; the door is two-way. After "or rejected with the job that sees it":

> ; one that changes words alone is accepted once the doc of its path names those words among what no test holds.

No case of `.ai-docs/evals/` goes with it: that folder holds cases for `/revisiona` and `/direzione-critica` alone.

**The audit says that four tests copy a text, and they are six.** The same session decided that the audit is corrected before it enters the default branch, in its pull request, naming this work as the one that found it.

## Sources

Read on 2026-12-25:

- The audit, its `source/` and its critique, at `2d913173`; `CLAUDE.md`, `.ai-docs/principles.md`, the checklist, `.ai-docs/critique.md`, `.ai-docs/skills.md`, `.ai-docs/skills/learning.md`, ADRs 0001, 0039 and 0117.
- `README.md`, the tests of `tokens/` and `fonts/`, and the doc of each path, at `a1f75564`.
