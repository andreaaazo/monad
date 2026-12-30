<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of usage-rules-type, 2026-12-30

- Skill: /implementa
- Commit: `docs(armorer): give the text a page of its own`, over `da1af392`, on the branch `worktree-usage-rules-type`.
- Answers: the one increment of `.ai-docs/reports/designs/2026-12-30-usage-rules-type.md`, which is increment 3 of the plan of the usage rules.
- The critique: `.ai-docs/reports/reviews/2026-12-30-implementation-usage-rules-type/critique.md`. The scripts: `source/` beside it.

A *fault* is a small change made on purpose, to see whether a test fails: *red* says that one does, *green* that none does. T1 to T38 and X17 are the names of the rules in `.ai-docs/reports/plans/2026-12-25-usage-rules/rules.md`.

## Agreed

- What joins several styles of the text goes to a new page, `docs/type.md`, for each medium. `docs/web.md` keeps what only the web does, each description what one style is for, and `README.md` leads there. No name, value, class or generated file changes.
- Level: normal, because words change a meaning and each door is two-way. One critic.
- The session `manager-sessioni-claude` started the run and answered, on the user's delegation. The answers of the design stand. One question more, on 2026-12-30:

| Question | Options | Answer |
| --- | --- | --- |
| What does a claim take whose proof has more than four lines? No ADR says it, and there are styles for two, three and four | four or more take `type.claim.4`; the proof is cut to four; the page is silent | the first, as recommended: no name is born, and a claim is still never taller than its proof. An open point of `.ai-docs/topics/design/type.md` keeps the question for the user |

## Points

| # | Point | Files | Door | Proof |
| --- | --- | --- | --- | --- |
| 1 | Done. The patch of the design, which applied whole | the 18 files of its "Plan" | two-way until 1.0.0 | the new tests on the old text: ten red, each for its own reason. `TestTheReadmeLeadsToEachPage` and `TestAPageOnASubjectJoinsTokens` see the page only once it is there, by the faults |
| 2 | Done, and more than agreed. Four tests hold names and numbers that the design left free: the two texts at 600, the inks of 36 px, of a highlight and of an empty field, the one style that a cover alone has, the 23 rem where the table folds | `tokens/type_page_test.go`, `tokens/example_test.go` | two-way | nine changes that were green, "The faults" |
| 3 | Done. The fixes of the critic, on the text and on the tests | `docs/type.md`, `docs/results.md`, `CHANGELOG.md`, `docs/docs_test.go`, `tokens/type_page_test.go` | two-way | "Verdicts" |
| 4 | Done. The docs of the paths, and the Map | `.ai-docs/code/docs.md`, `.ai-docs/code/tokens/{tests,unheld}.md`, `.ai-docs/topics/design/type.md`, `CLAUDE.md`, `AGENTS.md` | two-way | read; the two files of the Map are the same bytes |

**Where the text is no longer the one of the design.** Each came from the critic:

| Rule | The design | Now |
| --- | --- | --- |
| Two values compared | two claims, and one with a drawing | two in a page whose text flows, with no drawing; always one on a cover, a slide or a sheet composed as one |
| The lines of a proof | all of them | on a slide, those of the first part of its label; four or more take `type.claim.4` |
| A claim with no room | drawn smaller | so in a page whose text flows; on a slide it keeps its size, and its words open the label |
| A name | seven places | eight: in a drawing it is `type.data`. In a running text it is `type.strong` only where a reader looks for it |
| 80 characters | a line | a line of running text |

No ADR: ADR 0141 holds the structure, and no choice here is dear to undo.

## The faults

- **`source/faults.py`, 38 faults, one at a time: 33 red, 5 green.** The first 32 are those of the design, written again on the text of today; the other six are of the critic and of its fixes. With no fault all is green. The green ones are a rule or a row turned round in words: "always justify", "and by how large", "one line of proof is a claim", a row of the table of names given to another place, and "on a slide it loses its size". No test holds them: `.ai-docs/code/tokens/unheld.md` says so, and a review reads them.
- **`source/mutants.py` lists from the diff each number, each name of a style or of an ink and each link of the lines that a page gained, and changes one at a time into a near one:** 91 changes, 85 red. Six are green: three names in `CHANGELOG.md`, already on the list of what nothing holds; the year of the licence; and the 320 px and the 200%, which the script leaves out, since a browser reads them. `faults.py` has both: red.
- **The first run of that script was thrown away:** its copy had no fonts, so every change was red, and it proved nothing. It now tries a copy with no change first. The second run found nine names and numbers that nothing held: they are point 2.

## Surface

None: nothing listens, runs or keeps data.

## Rollout

- It reaches its readers with the push to the default branch: no version is published.
- After it, the owner opens `README.md` on the forge, follows "any of them, with text", and from there one link of each kind: a part of `docs/slide.md`, `docs/colour.md`, a file of `tokens/`.
- The signal to go back: a rule of the page that a signed decision or an example of the package contradicts.

## Checks

- Of the fast checks: Go on `docs/` and `tokens/` with golangci-lint 2.16.0, Python, JSON, the licences, the commit messages of the whole history, the parity of `CLAUDE.md` and `AGENTS.md`, the whitespace. All pass.
- The unit tests of every package of Armorer, in parts, each under two minutes: all pass on the final tree. The six generated files are in line, byte for byte.
- Not run here, by the word of the manager session: `task check` whole and the unit tests of the whole repository, which that session runs on what it pushes, and CI after it.

## Verified

- Each of the 38 rules and X17 has its home as `homes.psv` of the design says, but for T5, T13, T16, T19, T21 and T25, whose words changed as above. T24 stays inside, and T6 waits for the user.
- The page was read again, rule by rule, against `docs/slide.md`, `docs/slide.html`, the page to copy of `docs/web.md`, the values of a sheet and of a cover, and the signed rules of a cover and of a sheet in `.ai-docs/topics/design/composition.md`.
- The Figma file, read only, on 2026-12-30: Strategic Foundations, Visual Alignment, Color Specification. Nothing there contradicts the page.
- **Not seen:** the page as the forge draws it. Not tried: anything with people. A cover and a sheet have no page yet, and another session designs them: what the text asks of them was sent to it.
- **The grid of ADR 0160** comes after this, and mends its five conflicts by "With the other works" of the design. One line more is there for it: `TestTheWebPageSaysWhereItsTableFolds` holds the 23 rem to the page to copy, where the grid leaves them.

## Way back

Revert the commit. The rules stand again in `README.md`, in `docs/web.md` for the web alone and in three descriptions, and the tests read them there.

## Independent critique

- Level: normal, because words change a meaning, by a two-way door.
- Critic: `.claude/agents/critic.md`.
- Count: 10 findings: 10 accepted, 0 rejected, 0 to decide. Cost: 169,437 tokens, 3.1 minutes.
- The brief and the reply, word for word: `.ai-docs/reports/reviews/2026-12-30-implementation-usage-rules-type/critique.md`. Nothing was rejected, so there is no rebuttal.

### Verdicts

Each evidence was read or run again.

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted, important, fixed in both pages: two claims in a page whose text flows, with no drawing; one on a canvas | `docs/slide.md`: the drawing leaves third, and the claim stays; "The route" of the composition | `bar:` the proposal of the design |
| 2 | Accepted, important, fixed: the first part of the label, with its link. The lines over four were asked | `docs/slide.md`, "Its measures" | `bar:` the same |
| 3 | Accepted, important, fixed: only in a page whose text flows. A cover that has no room for its claim is refused, which its own page will say | `docs/slide.md`, "Where each part stands"; `.ai-docs/topics/design/composition.md`, "Open points" | `bar:` the same |
| 4 | Accepted, important, fixed: a row for a drawing, a narrower one for a running text, and a line on the address of a source | the table and the label of `docs/slide.html`; both proofs of the page to copy | `bar:` the same |
| 5 | Accepted, important, fixed in the doc: `unheld.md` says that a test reads one word of each place. The rows are not copied into the test, since words get no test of their own. The exception of a cover is held now | the rows turned round: green, twice | `held:` `.claude/skills/implementa/SKILL.md`, "name them among what no test holds in the doc of its path" |
| 6 | Accepted, minor, fixed: only the rows are read | the link under the table: green before, red now | |
| 7 | Accepted, minor, fixed | `page.measure` | |
| 8 | Accepted, minor, fixed: the sentence is gone | `type.data`: dates too | |
| 9 | Accepted, minor, fixed | `leastShort`, `leastBold` | |
| 10 | Accepted, minor, fixed | the description of before | |

**The lesson came back.** Findings 1 to 4 are the class of the proposal that the design made for `.claude/skills/revisiona/checklist.md`: a rule that a page gives for every medium is read against each, and against the examples of the other pages. The author knew the line, and read the values of each medium, not the examples. It still waits for the yes of the user; the manager session carries it. Until then `.ai-docs/code/docs.md` says it of this page.

## Sources

Read or run on 2026-12-30:

- The design and its folder; ADRs 0066, 0069, 0096, 0100, 0101, 0124, 0141, 0142, 0147, 0159, 0160; `docs/`, `tokens/`, and their docs.
- The sources outside, ARC and the UK government, as the design read them on the same day.
- Go 1.27.5, golangci-lint 2.16.0 and Chrome Headless Shell 159.0.8154.112, which the project pins.

Not verified: `task check` of the whole repository on the final tree.
