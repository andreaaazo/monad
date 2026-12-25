<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of the design of the type tokens, 2026-12-25

- Skill: `/revisiona`, of `.ai-docs/reports/designs/2026-12-24-type-tokens.md`
- Commit: `f4de36d8`, over `dc3158de`. The default branch was read again at `e673e84e`: what it gained is of `monados/` and of the shared tools, and ends nothing here.
- Drafts: the reviewed ones, `narrow.diff` and `type.diff`, are in the folder of the design. The corrected ones, `narrow.diff`, `pairs.diff` and `styles.diff`, are in `source/` of the folder beside this report, and are the ones to build.

Words used here. *The writer*: `internal/css`, which writes the style sheet. *The refusal*: what stops the style sheet when a value differs in a narrow window, which has no rule there yet. *A view*: one choice of theme, context and medium. *Lc*: the contrast of APCA; each size and weight has a least and, over 36 px, a most. *A seeded fault* is one put in on purpose, to see which test catches it.

## Verdict

- **Ready with fixes.** No finding is blocking. Seven are important; each has its fix in the corrected drafts, and the test that proves it. The questions are answered.
- What changed most: the refusal of `narrow` moves from the generator into the writer, and the work ships in three increments, not two.
- Level: full, as the design: "a one-way door". This is the first review of the work, and it covers `narrow` and the styles.

## Findings

Gravity by the "Scale of gravity" of the checklist; where the critics differ, both are given. "Fixed" means in the corrected drafts, which no code of the project holds yet.

| Increment that carries the fix | Findings |
| --- | --- |
| 1, `narrow` | 1, 2, 8, 9, 12 |
| 2, the weights of the pairs | 4 |
| 3, the styles | 3, 5, 6, 7, 10, 11 |
| Done in this run, in the design, the ADRs and the docs | 4, 5, 8, 9, 13 |

1. **The refusal was written a second time, in the wrong place.** Important; critic A.
   - `cmd/generate/main.go` of the reviewed draft: `checkNarrow`, `valuesOn` and `errNarrow`, about 50 lines that the space had to take out again. `internal/css` already compares each medium with the screen, and refuses a colour that differs in `narrow`. The package that composes "only wires" (principle 2).
   - Fix: the writer takes `Narrow` with no `Width`, and refuses what then has no rule: 6 lines in `internal/css/values.go`. `armorer.css` keeps its bytes. The space then adds one member, `Width`, and the same comparison draws what it refused.
   - It also answers two smaller faults: the old message named one view, "in brand, dark", for a value changed in all; and with a wrong default medium the old check spoke first, of colours in a narrow window, where the writer names the default (critic A, and the author).
   - **To decide, answered:** in the writer, or in the generator with two cases more? Recommended: the writer. Decided by the manager session on the user's delegation: **the writer, and the design says what takes the place of the faults that passed.**
   - Reproduced, whole: the twelve fast checks pass, 27 faults of 27 are caught, and the signed tokens of the space, of the data and of the motion were laid over it ("Checks").
2. **The tests of the refusal saw one view alone.** Important; critic B, and the author before the replies.
   - The three cases gave the same value to every view. Five edits of nine left every test green: the two themes mixed, the contexts mixed, the dark theme alone read, one context skipped, the word `wide` in the place of the default medium. The shape is real: `type.title` differs in Product and in Brand alone.
   - Fix: `TestWriteAsksAWidthForWhatANarrowWindowChanges` takes each narrow view alone, with a length and with a colour. Two cases of `TestRunRefusesFaultsAndWritesNothing` do the same through the generator: one context alone, and one theme alone with another default. Each is caught when seeded.
3. **The contrast of the styles skipped two inks, and one misses.** Important; critic A, critic B in part, and the author.
   - `style.in` of `tokens/type_test.go` took the uses `body` and `text`, never `spot`: `color.text.disabled` and `color.text.placeholder` were not measured at the 16 px of a sheet, and nothing said so. The disabled ink holds, 59.7 for 55. The placeholder misses: 69.8 for 70 on the light page, 61.7 and 59.7 for 70 in Brand.
   - **To decide, answered:** leave the placeholder out by name, or stop the styles until `/sistema-progetta` gives it one? Recommended: leave it out. Decided by the manager session on the user's delegation: **out by name, if on a screen it holds 4.5:1 of WCAG today in each theme and context.**
   - It does. Measured by the formula of WCAG 2.2 on the bytes that a screen shows, in 30 views, on its two grounds: **4.94 on the light page**, 5.39 on the light raised surface, 7.91 to 9.92 in dark and in Brand. So it is an open point and no defect: `.ai-docs/topics/design/type.md`.
   - Fix: every use of a text is measured, and `TestEachInkOfATextHasAStyle` names the placeholder as the only one left out.
4. **One increment held a step that ships alone.** Important; critic A.
   - The weights of the pairs, `tokens/contrast.json` and `contrast_test.go`, pass with no style. In one pull request, a revert of the styles takes the stricter contrast back too. Reproduced: every fast check passes on `narrow.diff` and `pairs.diff` alone.
   - **To decide, answered:** three increments, or two with the reason written? Recommended: three. Decided by the manager session on the user's delegation: **three.** The Plan says so.
5. **"The inverse is only ever a `label`" is false.** Important for critic B, minor for critic A.
   - The text that a reader selects takes `color.text.inverse` on `color.surface.highlight`, `body` at 400 in `tokens/contrast.json`. Over 36 px it goes past the most of 90: 95.0 in dark and in Brand, 104.7 in light. Reproduced.
   - **To decide, answered:** accept it as a limit, or ask for another colour? Recommended: the limit. Decided by the manager session on the user's delegation: **a written limit, with a test of the least.**
   - Fix: ADR 0124 and the design say it. `TestTextStaysLegibleWhileItIsSelected` holds the least for each style in each view.
6. **The words of `type.label` left out an ink that a label takes.** Important for critic A, minor for critic B; also the author.
   - `color.text.disabled` says "Disabled labels", and its pair is at 500, the weight of `label`. The test compared the words with a list written by hand, with the same gap.
   - **To decide, answered:** add it, or say that it stays outside the styles? Recommended: add it. Decided by the manager session on the user's delegation: **add it; ADR 0124 says that it adds one to the list of ADR 0102, which is the user's, and why. To be confirmed by the user.**
   - Fix: the words in the four files, and the list. Finding 3's test sees the next one.
7. **The edge of `type.` was tried for the views, not for the style sheet.** Important; critic B.
   - With `sheetName: {primitivePrefix, "type"}` a group called `types.` left `armorer.css` in silence, with every test green. Reproduced.
   - Fix: the case "a group with almost the name of type in the sheet". Seeded for both files, caught in both.
8. **The promise of the refusal was wider than what it does.** Minor; critic B. A style that differs in `narrow` is not refused, since the style sheet holds no style (ADR 0120). Done: ADR 0122 and the design say "among those it holds".
9. **A recorded answer was rewritten with no trace.** Minor; critic A. The row "Second round, 2" of "To decide" now gives the first answer, the change, its date and who made it. Done.
10. **Two texts were not clear to a stranger.** Minor; critic A. "It also doses the title", of `context`, is true in a wide window alone: it now says that Product and Brand have a larger title there. "36 px as it is seen" had its scale in the changelog alone: `README.md` now gives it for a slide and for a cover.
11. **The words of `README.md` and of the changelog on the styles were free.** Minor; critic B. Four edits passed, as a claim of three lines that says four. Fix: `TestReadersOfTheStylesAreToldHowToChoose`; five such edits are caught.
12. **The plan of `narrow` missed a line of a doc.** Minor; the author. `.ai-docs/topics/design.md`, "What the project supports", lists the media of the modifier. The Plan names it now, with `.ai-docs/code/internal/css.md`.
13. **`.ai-docs/topics/design/type.md` said that `narrow` ships before a review.** Minor; the author. Done.

Right as it is, tried and not broken: `narrow` alone and first; the row of 16 px of ARC, read again at its origin; the words of the claims in the five media; the closed schema of `$extensions`; the faces and weights as primitives; 2136 pairs that hold; no surface, no dependency, no byte of `armorer.css` changed.

## Doors

| Change | Door | Its plan |
| --- | --- | --- |
| `narrow`, a value of `medium` | one-way from 1.0.0 | both names for one major version (ADR 0053) |
| The names `type.*` | one-way from 1.0.0 | an alias with `$deprecated` for one major version; the reader refuses `$deprecated` today |
| The five members of `$extensions` | one-way from 1.0.0 | the old member beside the new one, for one major version |
| The refusal in the writer, the weights of the pairs, the tests, the words | two-way | a revert |

**The user's own yes on the three is still due before 1.0.0,** and so is the one on the ink that `type.label` gains (finding 6). The manager session answered on the user's delegation.

## Since the last review

None of this design: this is the first. The two critics of `/progetta` read the first draft of `narrow`, and found that it dropped a length in silence. That holds: it is refused, now by the writer. What they had tried, and had not changed, was not tried again.

## Checks

Not applicable: no code of the project changed. The three corrected drafts apply afresh over the default branch at `e673e84e`. In copies, each of the three corrected drafts passes the twelve fast checks and the tests of Go, laid one over the other.

| Seeded | Caught | Not caught |
| --- | --- | --- |
| `narrow`, 27: the refusal, its views, the words, the schemas | 27 | none |
| the styles, 82 | 81 | `type.claim.unclear` at 157 px with its signed row changed too, as the design says |
| each member of each style, face and weight, 531 | 531 | none; 270 by the signed table alone |

The other works over the corrected drafts:

| Work | Over `narrow` | Over the three |
| --- | --- | --- |
| The space, its signed tokens | 10 tests stop, as the design says; two of the cases of the generator | 10 |
| The data, its signed tokens | 10 stop, as the design says | 10 |
| The motion, the draft of its own design | 4 meeting points in 3 files; **four cases of one test stop, where none did**: the first view they name is now of `narrow`. One word each, then green | not tried again |

`source/faults.py` seeds them, and `source/faults.txt` is its whole output.

## Independent critique

- Level: full, as the design: "a one-way door".
- Critic: `.claude/agents/critic.md`, twice, with an empty context: A with the first half of the checklist, B with the second. Both were asked to attack the correction of `narrow` first, since no reader had seen it.
- Count A: 8 findings: 4 accepted, 0 rejected, 4 to decide, answered; 0 withdrawn. Cost: 170,394 tokens, 3.6 minutes.
- Count B: 6 findings: 4 accepted, 0 rejected, 2 to decide, answered; 0 withdrawn. Cost: 161,527 tokens, 8.1 minutes.
- Author: findings 2, 3, 6 and 12, and the second message of finding 1, were written before either reply arrived.
- The briefs and the replies, word for word: `.ai-docs/reports/reviews/2026-12-25-design-type-tokens/critique.md`.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1 | To decide, answered: finding 3 | rerun: 69.8, 61.7 and 59.7 for 70; 59.7 for 55 | `held:` `.claude/skills/progetta/SKILL.md`: "each claim of what a check sees ... was tried with one case outside it". It came back, so the next rung is a test: `TestEachInkOfATextHasAStyle` |
| A2 | To decide, answered: finding 6 | the words, the pair and ADR 0102, read | as A1 |
| A3 | To decide, answered: finding 1 | rerun, then built whole | `held:` `.claude/skills/progetta/SKILL.md`: "Every place it could live in the structure of the project" |
| A4 | To decide, answered: finding 4 | rerun: green | `held:` `.claude/skills/revisiona/checklist.md`: "One change, one increment". It came back: the second line below |
| A5 | Accepted: finding 5 | the two rows of `contrast.json`, read | |
| A6 | Accepted: finding 10 | the words, read in each medium | |
| A7 | Accepted: finding 1 | the message, read; the writer's names the value and the medium | |
| A8 | Accepted: finding 9 | the diff, read | |
| B1 | To decide, answered: finding 5 | rerun: 95.0 and 104.7 | `held:` `.claude/skills/progetta/SKILL.md`: "that something is the only one, was tried with one case outside it". The next rung is a test: `TestTextStaysLegibleWhileItIsSelected` |
| B2 | Accepted: finding 2; settled by the answer on finding 1 | rerun: five of nine pass, then none | `held:` `.claude/skills/revisiona/checklist.md`, "Tests": a test "sees only the conditions its fixture meets". The next rung is a test, which takes each view alone |
| B3 | To decide, answered: findings 3 and 6 | as A1 and A2 | |
| B4 | Accepted: finding 7 | rerun: green, then caught | `held:` the same file, "Tests": "a value just past its edge". The next rung is a test: the case is in both files |
| B5 | Accepted: finding 8 | the order of the calls, read | |
| B6 | Accepted: finding 11 | rerun: four edits pass, then five of five are caught | |

**Two lines for the skills, waiting for the yes of the user.** The delegation does not cover them, and nothing in a skill changed.

1. Of the design, still open. For `.claude/skills/progetta/SKILL.md`, Phase 4, after "one that no test holds is said in the report.":

> A "yes" of an option on a driver is tried with one value of each kind that the option lets through, not only of the kind this change brings.

2. Of this review. For the same file, Phase 4, after "in the order they ship, so that `/implementa` takes one at a time.":

> Each group of files of an increment that could stand without the rest is tried alone; one that stays green is an increment of its own.

It would have caught finding 4. No case of `.ai-docs/evals/` goes with either: they are lines of `/progetta`, which has none.

### Rebuttal

None: no finding was rejected.

## Sources

- The Figma file *Personal Brand → Main*, read only, on 2026-12-24 at 23:03 UTC: Strategic Foundations, Visual Alignment and Color Specification, whole. Nothing on the type changed: they give principles, no size and no face, and the design agrees. The page Typography and the type specimens were not opened (ADR 0029).
- WCAG 2.2, "relative luminance", "contrast ratio" and success criterion 1.4.3, at `https://www.w3.org/TR/WCAG22/`, read on 2026-12-24 (UTC).
- The design with its drafts, ADRs 0122 to 0124, and the docs of the branch, at `f4de36d8`; ADRs 0053, 0102, 0117, 0120 and 0121; the principles and the checklist; the default branch at `e673e84e`.
- Tools, as pinned: Go 1.27.5 and golangci-lint, through the scripts of `tools/checks`.

Could not be verified:

- The one-way doors with a product: none reads the files.
- A person who reads the words of the styles and picks one: no test with people was made.
- Paper, and a placeholder that prints.
