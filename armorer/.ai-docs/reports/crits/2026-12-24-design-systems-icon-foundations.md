<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Crit of the icon foundations, 2026-12-24

- Skill: `/direzione-critica`
- Commit: 3db2f45, in the worktree `icon-landscape`
- The work: `.ai-docs/reports/systems/2026-12-24-icon-foundations.md`
- Part: `2026-12-24-design-systems-icon-foundations/critique.md`, the briefs and the replies of the critics, word for word

## Verdict

- **Ready with fixes.** Nothing is blocking. Eight important findings stand, each with a fix; the first four fixes were tried here.
- The signs and the idea hold. The rule of CSS does not yet: it was proven on two sample pages, and breaks in common places outside them.
- Level: full, for published names and a token. First crit of the work.

## First look

Written before the report was opened again. The lead made the design, so this look is not innocent; that of critic A is.

- Lead: "A calm page of words, where a small sign tells the kind of a message before its sentence and a small drawing repeats the word of a button. Nothing shouts. Only the solid octagon stops the eye." To "people who read and compare results". Different by "the signs of the road"; "the other fourteen could be of any good product".
- Critic A: "A sober tool that speaks in words, where the sign stands in the line of the text like one more letter, and only failure is solid."

## Against the references

Set beside them at the same size (`beside-the-references.png`, outside the repository; "Sources" says where).

| Medium | Level | By what is seen |
| --- | --- | --- |
| Signs of state | good; above `icons-use-cloudscape`, level with `icons-use-primer-octicons` | information and success differ with no colour, where Cloudscape uses one circle for both. Behind `icons-use-govuk-warning`, whose sign is as heavy as its sentence: here the warning is lighter than its words |
| Icons in an interface | good | every icon has its word, where Cloudscape leaves three dots to guess in each row. The ring of success is lighter than Cloudscape's, so a column is scanned a little less easily |
| Icons on a page that proves | good; above `icons-use-nature` | no icon is left without its meaning |

In all: good, not excellent. A more specific drawing of the 14 icons would raise it, and the user chose an open set (ADR 0041).

## Creative rubric

| Criterion | Judgment, at a place |
| --- | --- |
| Idea | Holds: a sign is set like a word, with its size, ink and line. Seen in each row of the page of the runs. |
| Distinctiveness | Weak: 14 of 18 drawings are Atlassian's. The solid stop and the low board are Armorer's own. |
| Specificity | The drawings fail the swap test; the rules pass it better: a word always, solid only for failure, no box and no tint. Ordinary by choice, since the brief asked for signs people know. |
| Fit | Holds: sober, for people who read results. |
| Simplicity | Strong: one number, no token for size, no new colour. |
| Coherence | Strong with type and colour. The four signs are seen as a family apart (finding 5). |
| Craft | Good at scale 2. Behind at scale 1, in the marks of `warning` and `info` (finding 4). |

Defaults of `crit.md`: "a stock set mixed with drawn icons" is a choice of the user with its reason (ADR 0041).

## System rubric

| Row | Verdict | Proof |
| --- | --- | --- |
| Fidelity | PASS, for a design | every colour is a role, the one number is a token; all the renders the script makes came out identical |
| Completeness | FAIL | a flexible row, a message with a second block, a long first word are not designed. The states of a button were rendered here, and hold in light, dark and forced colours |
| Generativity | FAIL | findings 1 to 3, 6 and 13 |
| Accessibility | FAIL on its proofs, not on its values | contrast, 44 px and forced ink hold where measured; most of the target has no planned test (finding 8) |
| Behaviour | FAIL | the longest content (finding 3) and the width (finding 6). Keyboard: NOT SEEN, a test of the first component would show it. Reduced motion: NOT APPLICABLE |
| Words | PASS | each state is said in words, with no need of its sign |

## Findings

Who found each: L the lead, A the visual critic, B the system critic, C the blind reader. Kinds: E execution, C composition, N concept.

![The rule as signed, and with the four fixes](2026-12-24-design-systems-icon-foundations/rule-signed-and-fixed.png)

### Important

| # | Finding | Evidence | Fix, tried where said, and its cost to the character | Who |
| --- | --- | --- | --- | --- |
| 1 · E | **The rule holds only in a line of text.** As an item of a flexible row or button the icon shrinks, from 18 px to about 6 to 10, and `vertical-align` does nothing. The report does not say so. | Case 1 above. Off the capitals: centred 0.62 px at 18 and up to 1.00 at 16; on the baseline 2.00, 2.38 and 5.00 at 16, 18 and 36; the limit is 0.5 (`source/measures/crit.txt`, `line-in-a-row.png`) | `flex: none` on `.icon`, tried: the size returns, the line does not. So also a rule: an icon is never the item of a row, its sentence is. No cost | L, A1, B1 |
| 2 · E | **`.icon-hang` moves what stands inside it.** `text-indent` is inherited: a second paragraph goes under the sign, the words of a link drawn as a button leave its box, a list is printed over its bullets. | Case 2 above | `.icon-hang > * { text-indent: 0 }`, tried. No cost | L, B2 |
| 3 · E | **The tie asks for a structure it does not state.** A first word longer than its column runs out of it, as a path in a message; ADR 0031 asks 320 px with nothing lost. And when the word is text, not an element, the distance is 0. | Cases 3 and 4 above; B: 70 px past the edge at 320 px | `.icon-tie > .w { white-space: normal }`, and the margin on the icon, by the side that `icons.json` holds as `place`; both tried. `inline-flex` was tried and fails, by finding 1. Write the markup as part of the interface, or generate it. No cost | L, B3 |
| 4 · E | **"!" and "i" close up at scale 1.** Dot and stem run together. Information is the sign read with least certainty: 60% by A, 70% by C. | `marks-at-scale-1-enlarged.png`; at 16 px the gap has 38% of the ink, beside marks of 75% | A gap of 1.5 in place of 1, tried: an empty row at 16 px in both, at 18 in "i"; "!" at 18 improves in part. Likeness stays 0.66. **To decide**, below. The stems get a little shorter | L, A2, C |
| 5 · C | **"One hand" is missed.** Told that four of 18 come from another hand, C named all four of Armorer's, at 80, 75, 60 and 50%; A named two, with no hint. The brief allows one. This was with the marks already corrected. | Replies A and C. C: stroke, ends and corners "look the same as in the other fourteen"; what tells them apart is the solid octagon, the board, and their meaning | **To decide**, below: the user accepted it, so it no longer stands | A3, C |
| 6 · C | **Search and Close lose their word where it fits.** The page hides it under 1248 px, where the row is almost empty; and at 1440 px with the text at 200%. ADR 0042 allows it "only where the word does not fit", and the report says "only on a phone". | Product at 1200 px: about 860 px are free beside Close. `source/measures/checks.txt` of the design, `product-1440-200` | The word leaves only when its own row cannot hold it; the rule goes in the system, not in the page | B4 |
| 7 · E | **The planned test of the line passes on what the design rejects.** It does not say that the text stands at several positions; at the first one, "not rounded" and "by hand" pass at every size. It would not see finding 1 either. | `source/measures/middle.txt` of the design, scale 1, first column | Four positions, in a line and in a flexible button; "not rounded" is named as the case that must fail | B5, L |
| 8 · E | **The tests drop a promise and most of the target.** ADR 0045 promised a test of likeness; the plan has a hash, which goes green when it is updated. Nothing tests the name of a lone button, `aria-hidden`, 44 px, forced colours, 200% text or the tie. | ADR 0045, "Confirmation"; the table "Tests" of the design | The likeness at 16, 18 and 20 px with 0.75 as a literal; every paint of a file is `currentcolor` or `none`; one browser test for the rest | B6 |
| 9 · E | **Increment 1 cannot start on its trigger.** It needs Inter, the generated CSS and a browser in CI, none merged, and names none. It also ships states before increment 3, so a sheet would have them in colour. | "Plan" and "Sources" of the design | Name the three; no sheet carries a state before increment 3 | B7 |

### Minor

| # | Finding | Fix | Who |
| --- | --- | --- | --- |
| 10 · E | The report, ADR 0046 and the register say that ADR 0044 asks `CanvasText`. It does not: the brief and the colour foundations do. The question put to the user said the same. The choice does not depend on it. | Done here: ADR 0046, the register and `topics/colour.md`. The report, a photo of its date, keeps its text | L, B8 |
| 11 · E | The goal on the target says "met" for less than was run: widths in light only, pages at scale 1 only. "104 pairs" are 52 different ones. | Run here, and they hold: both pages in dark at scale 2 at 320 px, Product at 1440, links under forced colours. The next report says 52 | B9 |
| 12 · E | `icon.gap` has no tier, no line in the grammar of names, no origin for 0.4444. | Semantic; `icon.<property>` in the grammar; "8 px beside a text of 18" | B10 |
| 13 · C | A state in the cell of a table needs a rule that only the sample page has. | Make it part of the rule | B11 |
| 14 · N | ADR 0048 does not say what a web page does when it is printed. | **To decide**, below | B12 |
| 15 · C | A download link that wraps runs back under its icon, while a state hangs. | One rule for every icon before words that can wrap | A4 |
| 16 · C | In a column of numbers the arrow of the order takes the edge, and the word stands 26 px inside. | The arrow hangs outside the edge, or has a slot in each row | A5 |
| 17 · N | ADR 0048 says that a state is lost in grey. It is only lighter: Lc 76.6, and outline and words stay. User's decision; the reason is what is weak. | Restated in ADR 0050 | A6 |
| 18 · E | ADR 0047 answers "two teams name one meaning twice" with a schema, which cannot see a synonym. | Done here: whoever signs the name judges it | B13 |
| 19 · E | `sheet-colour-or-one-ink.png` has no source beside it. | The next report makes it from its source | L |
| 20 · E | Under forced colours the chosen run of the sample page is told by a thicker ring alone. The colour foundations fill the node with `Highlight`; the page does not. | Follow `topics/colour.md` in the sample page | A8 |

Not a defect, user's decision: at 18 px and scale 1 the strokes fall between pixels (ADR 0046, A7). A second drawing for that size is the better practice, and costs 18 files more. Nor is the ink of the information, that of the text (ADR 0018), nor 0.877 beside Inter 500.

### To decide

| Finding | Question | Recommended | Answer of the user, 2026-12-24 |
| --- | --- | --- | --- |
| 5 | Accept that the four signs are recognised, or draw them again? | accept: stroke, ends and corners must not tell another hand; the outlines may | accepted (ADR 0049) |
| 4 | Sign the gap of 1.5 in `warning` and `info`? | yes | yes (ADR 0049) |
| 14 | Does a web page, when printed, take one ink as a sheet does? | yes | yes (ADR 0050) |
| 1 to 3 | Add a line to Phase 3 of `/sistema-progetta`: "Try each rule meant for reuse in every place a product can put it, not only in the sample pages: in a line of text and as an item of a flexible row or a grid, in a cell, around a second paragraph and a list, with a first word longer than its column; write where it does not hold." | add it | added |

## Character

It must survive the fixes:

- the solid octagon, alone among outlines;
- the low, wide board, where others draw a circle;
- the icon that behaves like a letter: no box, no tint, no size of its own;
- the sentence first, the sign second.

No fix above touches them. A round information or a solid warning would.

## Independent critique

- Level: full, because the work adds published names and a token (`.ai-docs/critique.md`, "The level of a run").
- Critic A: `.claude/agents/critic-visivo.md`, the creative rubric and the craft. Critic B: `.claude/agents/critic.md`, the system. Reader C: `.claude/agents/critic-visivo.md`, one sheet with no context, for criterion 8 of the brief. C still saw the name of the project and some titles of commits.
- Count A: 8 findings: 7 accepted, 0 rejected, 1 to decide; 0 withdrawn. Cost: 182,422 tokens, 3 minutes.
- Count B: 13 findings: 12 accepted, 0 rejected, 1 to decide; 0 withdrawn. Cost: 212,861 tokens, 4 minutes.
- Count C: no findings asked, three answers. Cost: 16,765 tokens, under a minute.
- Briefs and replies: `2026-12-24-design-systems-icon-foundations/critique.md`.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1, B1 | Accepted: finding 1 | run again in a flexible row and in two flexible buttons | `bar:` the line added to `/sistema-progetta`. No case can be seeded: the evaluations judge the two reviews only |
| A2 | Accepted: finding 4 | the pixels at 16 and 18 px, before and after | `held:` `.ai-docs/craft.md`, "Icons": "Each size has its drawing where detail would blur" |
| A3 | To decide: finding 5 | reader C, asked by the protocol of the brief | `work:` the route asked for four outlines that stand out |
| B2 | Accepted: finding 2 | run again, with a paragraph, a link and a list | `bar:` the same line |
| B3 | Accepted: finding 3 | run again at 288 px | `held:` `.claude/skills/revisiona/checklist.md`, "What is seen": "the layout holds at the smallest window, with the longest content" |
| B4 | Accepted: finding 6 | rendered at 1200 px | `held:` `.ai-docs/decisions/0042-an-icon-is-a-word-you-already-know-and-enters-only-with-a-task.md` |
| B5 | Accepted: finding 7 | `middle.txt`, first column | `held:` the checklist, "Tests": "Which test fails when the change is reverted?" It has come back before; the next step is already in `/progetta` and `/implementa`, on the user's yes, so nothing new is proposed |
| B6 | Accepted: finding 8 | ADR 0045 read against the table | `held:` `.ai-docs/principles.md`, principle 21 |
| B7 | Accepted: finding 9 | the plan read against its sources | `work:` works that wait for each other in five worktrees |
| A4 to A8, B8 to B11, B13 | Accepted, minor | seen or run again; A8 is the fault of the sample page, not of the colour foundations | — |
| B12 | To decide, minor: finding 14 | the coloured error under `media: print`, by B | — |

### Rebuttal

None: no finding was rejected.

## Sources

- The report of the design with its folder; the brief and the route of the icons; ADRs 0018, 0031 and 0041 to 0048; `topics/design.md`, `icons.md` and `colour.md`.
- Figma, *Main*: Brand Foundations and Color Specification, read on 2026-12-23 for this work, not again today.
- The level references `icons-use-cloudscape`, `icons-use-govuk-warning`, `icons-use-primer-octicons` and `icons-use-nature`, seen on 2026-12-23.
- Renders: Chromium 159.0.8154.58, by `source/shoot.mjs` of the design. `source/README.md` says how to make those of this crit again.
- Renders that show drawings of Atlassian's set stay outside the repository until its licence is in it: `~/.local/share/armorer/crits/2026-12-24-icon-foundations/`.

Not verified: a real screen of scale 1, a page printed on paper, Safari, forced colours on Windows.
