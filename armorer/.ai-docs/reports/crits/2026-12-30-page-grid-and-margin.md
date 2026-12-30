<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Crit of the page grid and its margin, 2026-12-30

- Skill: /direzione-critica
- Commits: `63e2c75d` and `2170e5e9`, the two increments of ADR 0160 as they were judged, against `c011b247` before them. They were `91b67b13` and `082760d5` before the work was brought in line with the default branch.
- The work: the column of the claims that takes what the proof leaves, and the margin that grows with the window, as `.ai-docs/reports/designs/2026-12-30-page-grid-and-margin.md` designed them.
- Words: a *claim* is a measured value in large type; its *proof* is the text beside it, that says how it was measured; the *seam* is the half line between the two, where the title, the proof, the table and the command start.
- Parts: `2026-12-30-page-grid-and-margin/critique.md`, the briefs, the replies and the rebuttal word for word; the renders beside it, "before" at `c011b247`, "after" as judged, "fixed" with the fixes of this run; `source/`, what drew them.

## Verdict

**Ready with fixes, and the fixes are in.** The grid does what it promised: one jump is left in Evidence, at 896 px, no proof is ever narrower than its measure, and nothing blocks. Three things that stood on the old column had been left behind by it (findings 1 to 3), and a program was not told the new rule (finding 4). On the order of the manager session each fix was made inside the two commits.

Level: full, as asked. First crit of this work.

## First look

Written at 15:20 on 2026-12-30, on the page to copy at nine widths in three contexts, before any
ADR, design or review was opened.

- What it says: here is a number, and here, on the same lines, is what it was measured on. One
  line runs down the page, and all that is read starts on it.
- To whom: a technical reader who checks. Nothing asks for the eye but the two values.
- What makes it different: the claim hangs out of the text, to the left of the line, as tall as
  its proof. No card, no rule, no colour: with the name taken away it would still be this page.

Seen at once, not yet judged:

- From 1199 to 1200 px nothing moves in Evidence. Before the change the whole page jumped.
- At 1024 px the page leans to the right: 234 px of empty ground before the first digit, 65 after
  the longest line. Before the change it leaned to the left. At 896, 1440 and 1920 px it stands.
- With values as short as these the widest column of claims is mostly empty: 355 of 583 px at
  1200.
- From 895 to 896 px the page becomes another page: the claims go from 58 px to about 98, and the
  margin does not move.
- In Product and in Brand the title goes from 32 px to 58 at 1200 px, on a page that otherwise no
  longer moves there. It is the one jump left.

One number of this look was wrong: the smaller title is 30 px, not 32.

## Against the references

- **`form-brief-oxide-rfd`, a page with one line of its own.** Names, title and text share one axis there. This page does it with a harder thing, a number as tall as its text, and it is level with it as long as each part stays on the line. In the work as judged the names left it: `names-1440-after.png`.
- **`form-page-distill`, a page that proves.** Still ahead. A figure carries the evidence there and the whole width is composed; here the left third holds ground only, unless the value is long (`page-1200-after.png`).
- **`type-atlassian-metric`, a figure alone.** Behind this page: its number needs a card to belong to its words, and here the shared first and last line do that with nothing drawn.
- **`form-page-danluu`, the plain page.** Behind it in order and in measure.
- **The signed page of 2026-12-29** (`2026-12-29-type-classes/signed-boot-1440.png`): five names and four claims end on one line. It is what showed finding 1.

Good, not yet excellent. A figure that proves, on the same seam, would raise it.

## Creative rubric

| Criterion | At a precise place |
| --- | --- |
| Idea | Strong: the claim shares the first and the last line of its proof (`page-1440-after.png`, "7.34 s") |
| Distinctiveness | The pair would be known with the name taken away. The table and the command under it are plain, and may be |
| Specificity | The size of a claim comes from the lines that prove it, which only a page of measures can want |
| Fit | Right for who checks: the condition is read with the number. In Evidence nothing else speaks |
| Simplicity | Nothing to take away. The work took away a width, `window.stack`, and a number for each context |
| Coherence | Whole in the page to copy, in the three contexts and in a section inside another. Broken where names or a wide table came in: findings 1 and 2, now fixed |
| Craft | The seam holds to the pixel from 896 to 1920 px. At 1024 the block leans right: finding 10 |

## System rubric

| Row | Judgement | Proof |
| --- | --- | --- |
| Fidelity | PASS | the numbers of ADR 0160 measured again: column 334 px at 896, 430 at 1024, 528 from 1155; margin 18 px to 896, 34 at 1024, 55.9 at 1199, 56 at 1200; one jump of 348 px, at 896 (`page-896-after.png`) |
| Completeness | PASS | nine widths in three contexts, dark, forced colours, paper, text at 200%, a scroll bar always there: drawn. 27 pages of the fixed work are the same as the judged ones, 0 pixels apart |
| Generativity | FAIL as judged, PASS as fixed | findings 1 to 4: names, a wide table, a box as wide as its content, a program |
| Accessibility | PASS, but NOT SEEN with people | no sideways scroll on the page to copy from 320 px, nothing lost at 200%; the tree of accessibility of a wide table is the same with its new box and without |
| Behaviour | FAIL as judged, PASS as fixed | finding 3; finding 6 is now said |
| Words | FAIL as judged, PASS as fixed | findings 1, 4, 6, 7 and 9 |

## Findings

The gravest first. "Fixed" means inside the two commits, in this run.

1. **Important, composition. The names left the line of the claims.**
   - Where: `names-1440-after.png`, "What was measured". At 1440 px the names end at 376 px and the claims at 584; before the work both ended at 584 (`names-1440-before.png`). At 1024 px it is 354 and 464.
   - Evidence: ADR 0145, "names and claims end on" the seam. The work gave the claims a token of their own, and no word of `docs/web.md` or of the tokens said that names beside claims follow them.
   - Fix, made: `docs/web.md` gives such names the columns of `.result`; the two tokens say it. Seen in `names-1440-fixed.png`, and held by `TestNamesBesideTheClaimsEndOnTheirLine`.
   - Cost to the character: none, the line gets stronger. Found by the author, before the replies, and by A.
2. **Important, composition. A wide table left its heading behind, and without a rule by hand the page scrolled sideways.**
   - Where: `table-1024-after.png`, "Each disk, in one pass": the heading at 478 px, the table at 34, so that it seems to name the fourth column. With no rule the page scrolled at each width from 896 to 1284 px; before the work it did in 59 of the 98 widths tried.
   - The rule by hand, `margin-inline-start: 0`, also moved the table at 1440 px, where it fits.
   - Fix, chosen by the manager session (below) and made: a box, `.wide-table`, for the two. They stand on the line where they fit and at the margin where they do not, with no width to find: `table-1024-fixed.png`, `table-1440-fixed.png`. A table that fits stands where it did, to the pixel, at eight widths. Held by `TestAWideTableStandsWhereItFitsByTheRuleOfTheWebPage`.
   - Cost to the character: a second start in one band of widths. Found by A; the author had measured the scroll and not seen the heading.
   - **To decide, answered:** A, a box that finds it by itself (recommended), or B, a sentence more on the rule by hand? **A**, by the manager session on the user's delegation, 2026-12-30: with no difference where the table fits, the heading tied to the table for who listens, and one sentence that a phone still scrolls. All three are in.
3. **Important, execution. In a box as wide as its content the proof fell from 512 px to 192, in silence.**
   - Where: `box-1200-after.png`: seven lines beside "7.34 s", and three before (`box-1200-before.png`). The same in a flex row and column, a grid with `justify-items: start`, an inline block, `fit-content` and a float. `docs/web.md` spoke of the flex row alone.
   - Cause: the column holds a `100%`, which such a box counts as nothing, and `.value` has no width of its own under `container-type: size`.
   - Fix, made: `.value` never goes under `--page-names`. The proof keeps 512 px in all of them (`box-1200-fixed.png`); the claims get their least there, and the page says how to give them all their column. The fix proposed, `inline-size: 100%`, left out the last three. Held by `TestAPairKeepsItsProofInABoxAsWideAsWhatItHolds`.
   - Cost to the character: none. Found by B.
4. **Important, execution. A program that reads no CSS was told how the margin grows, and not how the column does.** A column of 33 rem does not fit at 56: it asks for 65.875 rem and has 53.75. Fix, made: the rule in `docs/program.md`, whose names a test reads. Seen by reading. Found by B; the author wrote it down after the reply.
5. **Important, inherited. With the text at 200% two claims compared are not of one height.**
   - Where: `text-200-1920-after.png`: "15 s" beside two lines, "7.34 s" beside three. The same before the work, at each of 152 widths from 1792 to 3000 px. `docs/type.md`: "two systems compared are two claims of one height".
   - Found by A. **To decide, answered:** A, an open point of `.ai-docs/topics/design/type.md` and out of this work (recommended), or B, longer words here with a test? **A**, by the manager session on the user's delegation, 2026-12-30, with the width, the 200% and what closes it. It is there.
6. **Minor, execution. A value of one's own steps at 1200 px.** A `--page-margin` of 2 rem goes from 55.9 px to 32, and a `--page-measure` of 40 rem takes the column from 528 px to 434. Fix, made: `docs/web.md` says it. Found by B.
7. **Minor, words. The changelog did not say what a `--page-names` of one's own becomes.** On the new page it only raises the least. Fix, made. Found by B.
8. **Minor, execution. The refusal of a length that cannot grow named the wrong thing, and changed from run to run.** With two contexts at fault it named one or the other, 173 and 27 times of 200, and for a width in px it named the margin. Fix, made: the context in order, the path, the medium and the length; `TestWriteNamesTheFirstLengthThatCannotGrow`. Found by B.
9. **Minor, words. "From 75 rem the window is no longer narrow" said nothing that happens.** Fix, made: the margin grows no more, and the larger title starts. Found by the author, before the replies.
10. **Minor, composition, with no fix. From about 960 to 1300 px a page with short values leans right.** `page-1024-after.png`: 232 px of ground at the left, 65 at the right; before, 106 and 191. It is the price of the column that ADR 0160 chose, and a long value pays it back: "+1,234 MiB/s" is 60 px tall there, for 45. Found by the author, before the replies, and by A.
11. **Minor, execution, known. A command breaks inside an option at 1024 px,** where it had one line before: `table-1024-fixed.png`, last line. It is an open point of `.ai-docs/topics/design/type.md`, for the component of a command. Found by A; the author had seen it.

**Decisions seen again, and not counted as defects,** both by the manager session on the user's delegation:

- The title of Product takes three lines from 1200 to about 1317 px, for two (`product-1200-before.png`, `product-1200-after.png`). Crossing 1200 px it goes from 72 px tall to 198, so what is under it goes down: the one jump left there. In Brand it had three lines before.
- The margin of 18 px from 390 to 895 px, to try with people.

## Character

What must survive: the claim that hangs out of the text, as tall as its proof; the one line, figures ending on it and words starting on it; the quiet title of Evidence; the empty ground at 1440 px. No fix may fill the left side, centre the block or put a box or a rule around a pair.

## Before and after

| Seen | Before | After | Judgement |
| --- | --- | --- | --- |
| Evidence, 1199 to 1200 px | the whole page jumped by 246 px | nothing moves | better |
| The proof | 512 px from 896 | 512 px from 896 | held |
| The margin | 18 px, then 56 at 1200 | grows from 896 to 1200 | better |
| Product beside Evidence, from 1200 px | two lines, at 390 and 598 px | one | better |
| A long value at 1024 px | 45 px tall | 60 px | better |
| A short value at 1024 px | leans left by 42 px | leans right by 83 | a little worse: finding 10 |
| Names beside claims | one line | two lines apart; one again once fixed | held by the fix |
| A wide table | scrolled at 59 widths of 98 | at all; at none once fixed, from 896 px | better, by the fix |
| The title of Product at 1200 px | two lines | three | worse, accepted |
| 320 and 390 px, paper | | the same, 0 pixels apart | held |

The character held, and the fixes of this run left the page to copy as it was: 27 renders, 0 pixels apart.

## Independent critique

- Level: full, because the names and the meaning of the lengths of a page are a one-way door from 1.0.0.
- Critics: `.claude/agents/critic-visivo.md`, A, with the creative rubric and the craft; `.claude/agents/critic.md`, B, with the system rubric, the checklist of `/revisiona`, the tokens and the tests.
- Count A: 8 findings: 5 accepted, 2 rejected, 1 to decide, answered; 1 withdrawn after the rebuttal. Cost: 234,285 tokens, 22.3 minutes.
- Count B: 5 findings: 5 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 188,946 tokens, 12.6 minutes.
- Author: findings 1, 9 and 10 were drawn before either reply was read, and written after the one of B and before the one of A. The critics alone found 2, 3, 5, 6, 7 and 8.
- Brief, Reply: `2026-12-30-page-grid-and-margin/critique.md`.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1 | Accepted: finding 1 | drawn again: 376 and 584 px | `bar:` the first proposal below |
| A2 | Accepted: finding 2 | the render, and drawn again fixed | `bar:` the first proposal below |
| A3 | Accepted: finding 2 | run again: 98 widths, 59 before | `held:` `.claude/skills/revisiona/checklist.md`, "A limit that a design accepts … is written in the doc they read": it was written, and a rule by hand is easy to miss |
| A4 | Rejected, then withdrawn: a decision already taken | run again: 198 px, 134 before; the design review, finding 3, had the same render | |
| A5 | Accepted: finding 10, with no fix | run again: 232 and 65 px | |
| A6 | To decide, answered: finding 5 | run again: 152 widths, before and after | `held:` `docs/type.md`, "two systems compared are two claims of one height" |
| A7 | Accepted: finding 11, known | seen | |
| A8 | Rejected: a decision already taken, to try with people | ADR 0160, "What it costs" | |
| B1 | Accepted: finding 3, with a stronger fix | run again in nine boxes at two widths | `bar:` the second proposal below |
| B2 | Accepted: finding 4 | the page, read | `held:` `.claude/skills/revisiona/checklist.md`, "A limit that a design accepts, and that whoever uses the system can meet, is written in the doc they read" |
| B3 | Accepted: finding 6 | run again: 55.9 to 32 px, 528 to 434 | |
| B4 | Accepted: finding 7 | the changelog, read | |
| B5 | Accepted: finding 8 | the test, red with the order taken away | |

**Two proposals, which wait for the yes of the user in person.** The manager session finds both right and does not decide on the skills. Both go in `.claude/skills/revisiona/checklist.md`, "Design system", after "A change to a token's name, value or meaning":

> A length that changes moves what stood on it: each thing that took the old value, in the signed drawings and in the docs, is drawn before and after, beside what it was aligned with and with its heading.

It would have caught findings 1 and 2.

> A rule that counts on the width of its container (a percentage, a column that takes what is left) is drawn in a box as wide as its content too: a flex row, a flex column, `fit-content`.

It would have caught finding 3. Neither has a case of `.ai-docs/evals/`: the renders of "Commands" read "none", so none can be drawn there yet. Recommended: yes to both.

### Rebuttal

A4 went back once, with the ADR and the finding that had accepted the cost. A withdrew it: "I have nothing they did not have in front of them", and corrected itself on Brand, which had three lines before. Its judgement stays as a preference: at 1200 px the title of Product outweighs the claims, and `--page-claims: 25rem` on Product would give it two lines back, at the cost of the line it shares with Evidence.

## Sources

- ADRs 0145, 0159 and 0160; the design and the design review of 2026-12-30; the brief of 2026-12-23 on the space and the shape; the crits of the type classes and of the type claims; `.ai-docs/topics/design/space.md`, `type.md` and `composition.md`; `docs/web.md`, `docs/program.md` and `docs/type.md`; `CHANGELOG.md`; the diff of the two commits: at `2170e5e9`.
- The Figma file, read only, on 2026-12-30: Strategic Foundations, Visual Alignment and the cards of colour. No frame says anything of a grid or of a margin of a page; "Precision Before Spectacle" asks alignment and space to show what matters first, and nothing here differs from it.
- The references of level, read at their origin on 2026-12-23, looked at again on 2026-12-30: `form-page-danluu`, `form-brief-oxide-rfd`, `form-page-distill`, `type-gwern-design`. `type-atlassian-metric` and `type-owner-evidence` were looked at by A alone.
- The renders: scale 1, light and Evidence unless named, in the pinned Chrome headless shell 159.0.8154.112, driven by `source/cdp.mjs` with Node 22; side by side by ImageMagick; paper by Poppler.
- To run them again: `source/pages.py`, `named.py` and `final.py` write the pages, from `docs/web.md` beside `fonts/` and `tokens/`, in a `site/` folder of the scratch; then `node source/<name>.mjs`: `first` the nine widths, `sweep` each pixel, `boxes` finding 3, `own` finding 6, `ax` the tree of accessibility.

Not seen: Firefox and Safari; a real tablet or phone; a screen reader; a printed sheet; people. The advice of `docs/web.md` on names was drawn from 896 px up and at 390, and its test draws 1200 px alone.
