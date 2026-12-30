<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the title of a result, from its data, 2026-12-29

- Skill: `/implementa`
- Commit: one, on the branch `worktree-title-from-the-data`, over `feat(armorer): list the words of the results that a person reads`.
- Answers: increment 2, the last, of `.ai-docs/reports/designs/2026-12-29-result-title-from-the-data.md`, "Plan".

Words used here: a *title* is the text over a result on a page. `words` is the member of a result with the parts of the sentences of a canvas, and `whole` its phrase for a slide. The *general test* is `FuzzEveryWordIsTrue`, which reads 8,000 random results at each run.

## Agreed

- Increment 2: nobody types a title; the data puts it together from what a slide says, or from the measure, and from each condition in short; `title` and `claims.most` leave the contract, with their checks (ADR 0156). Decided by the session `manager-sessioni-claude`, delegated by the user, on 2026-12-29.
- Added on 2026-12-30 by the same session, for the first finding of the critic: the measure takes its conditions too, and the title of a yes or a no is a question. The design had the measure alone.
- Level: normal, one critic: a two-way door, since nothing is published and no program asks for a title (`.ai-docs/critique.md`, "The level of a run").

## Points

| # | Point | Files | Proof |
| --- | --- | --- | --- |
| 1 | Done. `title` is out of the three kinds that had one, and `most` out of `claims`, with each rule between members that named them | `results/result.schema.json` | six cases of `refused.jsonl`: a title of each of the five kinds, and `most` |
| 2 | Done. `Title()` gives a text and refuses nothing. What only a typed title used is gone: its two texts, its 12 pairs, the words round it, the things it named, `ErrTitle`, `ErrOther` and `ErrMost` | `internal/result/`: `title.go`, `words.go`, `contract.go`, `trend.go`, `ends.go`, `judge.go` | 23 rows of `pieces.jsonl`: a fall, a rise, runs that mix, too little, two equal levels, each verb, a `when`, conditions, short and typed names, results that have their measure, with and without conditions, and a yes or a no |
| 3 | Done. The general test reads a title from the data alone | `results/title_test.go` | seven false titles that it must see, and seven faults that switch off one of its questions |
| 4 | Done. The 13 titles that the user signed stand as they were typed, each beside its result and the new one | `results/testdata/titles.jsonl` | `TestSignedTitlesHaveTheirNewOnes`, with the 13 texts written in it |
| 5 | Done. No title of the 154 published results is said twice, and each yes or no is asked, and nothing else. 51 titles are listed whole, one of each measure and of each table and each one that is a measure, read here | `results/monados_test.go`, `says.json` | `TestPublishedResultsAreToldApart`, `TestEachTableAndEachMeasureHasAListedPiece` |
| 6 | Done. `README.md` says what a title is, and has the list of words with the phrases, where it stays; the changelog, the docs of each path, ADRs 0118, 0152 and 0156 | `README.md`, `CHANGELOG.md`, `.ai-docs/` | `TestReadmeListsTheWordsThatATextRefuses` |

Door: two-way. `title` can come back as a member that a kind may have, a minor version.

**What went, in numbers:** the reader has 436 lines less, the schema 229, the tests and their data 432, `README.md` 41.

**What differs from the design, and why:**

- `titles.jsonl` has the new title beside the signed one, and the test has the 13 signed texts again: with the file alone one could be changed and no test said so.
- The cases of a trend that had `most` beside another point keep that point, without it.
- The measure takes its conditions, and a yes or a no is asked: "Agreed". Of rows 78 to 90 of the design 5 change, below.

## Rows 78 to 90

The user signs these before 1.0.0. Five new titles are not those that the design shows: each has its conditions now. The other eight stand as they are there, and `results/testdata/titles.jsonl` has the 13 of them. Rows 86, 88 and 90 have one title for three drawings of one measure, an outcome and two trends: no published result does.

| Row | Signed | In the design | Now |
| --- | --- | --- | --- |
| 79 | "Reads of swapped memory, measured only once" | "Data that shrinks to a third, 99 reads of 100 under" | "Data that shrinks to a third, 99 reads of 100 under, VM" |
| 84 | "After a silence, the card of `fast` answers [later\|at once]" | "Wait for the card after a silence, median" | "Wait for the card after a silence, median, simulated card" |
| 86 | "With `fast`, the network goes silent for one of two times" | "Silence while moving to another access point" | "Silence while moving to another access point, simulated radio" |
| 88 | "In ten days, no change of the silence holds" | "Silence while moving to another access point" | "Silence while moving to another access point, simulated radio" |
| 90 | "The silence of `fast` falls in two, and the date does not say which" | "Silence while moving to another access point" | "Silence while moving to another access point, simulated radio" |

## The checks that are gone

Each case was read before it was taken out. By one rule: a case whose point is a typed title or `most` goes; any other stays, and loses that member alone.

| File | Cases | Gone | Changed |
| --- | --- | --- | --- |
| `refused.jsonl` | 581 | 148 | 5 lose the member; 6 are new |
| `taken.jsonl` | 163 | 53 | 8 |
| `found.jsonl` | 119 | 14 | 13 |
| `pieces.jsonl` | 162 | 67 | 3; 21 are new |
| `verdicts.jsonl` | 299 | 15 | 2 |

What a title alone held, and is held elsewhere now: which units are a time and which a rate, by `TestAPhraseKnowsATimeAndARateByTheUnit`, on a phrase; and that the general test sees a phrase that denies, by `TestAPhraseThatDeniesIsSeen`. That one was red at once: the general test took "stop being", which the contract refuses, and does not any more.

## The faults, planted by script

`source/faults.py` changes the final code one thing at a time; `source/faults.txt` is what it said. Each run has a ceiling of 4 GB and of 100 s, two at a time.

| What is changed | How many | Seen |
| --- | --- | --- |
| `Title()`, against the listed cases | 27 | all, by `TestReadingSaysWhatIsListed` |
| `Title()` again, against the general test with no listed case beside it | 27 | all, by `FuzzEveryWordIsTrue` |
| The schema, the reader, the register and the signed titles | 8 | all |
| One question of the general test on a title, switched off | 7 | all, by the false titles that it is shown |
| One part of its check of a phrase that denies, switched off | 6 | all, by `TestAPhraseThatDeniesIsSeen` |

- **Four of the first round were seen by nothing**, and two of them were harmless. "Not clear" was made lower case and then given its capital again: that code is gone. And `title` among the members of a kind is refused by the decoder all the same: the fault now takes away both refusals.
- The other two were holes. A signed title could be changed in the data: the 13 texts stand in the test too. And a word that is not of the study passed in a title: a false title shows it.
- The last 17 are for the findings of the critic.

## Surface

None: nothing listens, runs with a privilege, trusts a key or keeps data.

## Rollout

- It takes effect at the push, and changes nothing for anyone: no program calls the reader yet.
- After it, from `armorer/`: `task test:unit`; red there is the signal to go back.
- It goes to the default branch as one direct commit, with no pull request: the user ordered it on 2026-12-27 for the works that are done, as the session `manager-sessioni-claude` reports, which pushes it.

## Checks

- The tests of `internal/result`, `internal/register`, `cmd/generate` and `results`, and those of `tokens` that read `README.md`: green, on `1843ca04`. The general test, eight rounds more on the diff that the critic read: green.
- The linters and formatters of Go, JSON and Python, `./scripts/generate --check`, `cmp AGENTS.md CLAUDE.md`, `git diff --check`: green.
- `task --dir .. lint:commits`, on the whole history: green.
- Not run here: `task --dir .. check` and `task test:unit` of the whole repo. The session `manager-sessioni-claude` runs them once on this commit with those of the other works, before the push.
- What only the default branch shows, after the push: the job `Test` of "Checks", with the tests of every module together, and the general test with other random results.

## Verified

- The 51 titles that `says.json` lists, read here one by one: the 23 sentences against the slides of the same results, which were read against the documents of monados, and the 28 measures against their conditions and answers.
- Tools: Go 1.27.5, golangci-lint and the formatters of `tools/checks`, Python 3, all from the machine.
- The Figma file was read whole on the same day, for the work before. It has no rule on the title of a result.

Not verified:

- How a title looks on a page: nothing draws one yet. Its lines are counted in the design, `source/fit.py`.
- Rows 78 to 90 of the design wait for the yes of the user before 1.0.0.

## Way back

`git revert` of this commit: the typed title comes back with all its checks. The table of the words, the increment before, stays.

## Independent critique

- Level: normal, one critic on the whole diff: a two-way door that reaches no deployment.
- Critic: `.claude/agents/critic.md`.
- Count: 9 findings: 9 accepted, 0 rejected, 0 to decide; 0 withdrawn, since nothing was rejected. 1 blocking, 2 important, 6 minor. Cost: 225,000 tokens, 5 minutes. An earlier run on the same diff was stopped before it answered, at the usage limit of 2026-12-29.

### Brief

Whole in `2026-12-29-implementation-title-from-the-data/critique.md`, "Brief".

### Reply

Whole in the same file, "Reply".

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| C1 | Accepted, blocking, fixed. Each published title was printed again beside its answers: three stated what an answer denies. The title of a yes or a no is a question, after its conditions. ADR 0156 says what was wrong, with the three cases | `TestPublishedResultsAreToldApart` wants each yes or no asked and nothing else; two rows of `pieces.jsonl`; a false title that states one; four planted faults | work: the design called the measure a label, and tried it on the examples alone, not on the 154 results |
| C2 | Accepted, important, fixed. The test reads every title, the measures too. "RAM of the kernel tables" stood twice: with its conditions it does not | the same test, with no exception left | work: the author left the measures out of the test, and wrote in the ADR that no title is said twice |
| C3 | Accepted, important, fixed. A phrase that denies is shown to the general test in each of the four places, with 17 denials | `TestAPhraseThatDeniesIsSeen`; six planted faults. It found that "stop being" was not seen | held: the skill, "What only the old one refuses is refused again" |
| C4 | Accepted, minor, fixed: six rules, in both docs | read against `breaks()` | none |
| C5 | Accepted, minor, fixed. `README.md` and the schema say that a brace marks what the data fills; a phrase turns its word round; the bullet on titles names each kind | read | none |
| C6 | Accepted, minor, fixed: "None of the four names a thing" | read | none |
| C7 | Accepted, minor, fixed: the member and its branch are gone | the tests are green without them | none |
| C8 | Accepted, minor, fixed: the ADR gives no number of the false titles, and the doc says that the texts are held | read | none |
| C9 | Accepted, minor. It was fixed already, after the commit that the critic read | the diff | none |

The runner-up that the critic names, the typed title, says more of three things, of an outcome and of a trend. It loses on the first driver still: its closed list let false titles through.

### Rebuttal

None: no finding was rejected.

### To decide

One, asked to the session `manager-sessioni-claude` on 2026-12-30, by delegation of the user: what the title of a yes or a no is.

- A, recommended: each title ends with its conditions, and that of a yes or a no is a question.
- B: the yes or no alone. "RAM of the kernel tables" stays twice.
- C: it says the answers, "False clock on the network refused: no with NixOS, yes with monados, VM". No page has that sentence, so it asks for its own design.
- D: as it was, and the docs stop saying that the title is true.

Answer: A. C is an open point of `.ai-docs/code/results.md`, for the review before 1.0.0.

## Sources

Read on 2026-12-29, at `82d43bfc` with the increment before, and again on 2026-12-30, at `1843ca04`, which has it as `3db922f9`:

- The design with its draft, `source/1-title.diff`, which applied as it was; ADRs 0103, 0118, 0152, 0153 and 0156; `.ai-docs/principles.md`; `.claude/skills/revisiona/checklist.md`.
- `internal/result/`, `results/`, `README.md`, "A result as data".
