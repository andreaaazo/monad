<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of the design of the page grid and its margin, 2026-12-30

- Skill: `/revisiona`, of `.ai-docs/reports/designs/2026-12-30-page-grid-and-margin.md`, with its two patches, and of ADR 0160.
- Commit: `9ef830ee`, in main as `9389b786`. Main was read again at `df30854c`: it gained changes of monados and of the slide, and nothing there ends this work.
- Asked by the session `manager-sessioni-claude`, which answers for the user on their delegation.

Words used here. *A claim*: a measured result in large type. *Its proof*: the text beside it. *The seam*: the half line between the two; what is read starts there. *The margin*: the distance from the page to the edge of the window. *Today*: main without the two patches. *The draft*: main with both.

## Verdict

- **Ready with fixes.** The grid and the slope hold: the proof is whole wherever a claim stands beside it, and the text of a page moves once. Findings 1 to 4 are important; each has its fix, written and tried, or its answer.
- The fixes are two patches in `source/`, one for each increment. `/implementa` joins them to the increment they touch.
- Level: full, by `.ai-docs/critique.md`: published tokens go and change meaning. This is the first review of the work.

## Findings

1. **A wide table lost its room, against a decision that is still in force.** Important; reproduced; the author and all three critics.
   - ADR 0145, "Decision", says "a wide table takes the whole width". The draft puts every `table` on the seam, and counts the loss as a cost; neither the design nor ADR 0160 names that line.
   - What breaks: a table of six columns, which fits today at 960 and 1024 px, makes the page 13 and 5 px too wide. One of five columns breaks its words at each width tried from 896 to 1200 px, with the room at its left empty.
   - **To decide, answered:** at the margin, as ADR 0145 says; or its names under the claims, ending on the seam, as the visual critic drew it (`names-left-of-the-seam-1024.png`); or on the seam, and ADR 0160 wins on that line too. Decided by the manager session, on the user's delegation: **at the margin.** The second is a new form of a table: an open point for its component, in `.ai-docs/topics/design/space.md`.
   - Fix: a rule in `docs/web.md`, "give it `margin-inline-start: 0`", and `TestATableOfSixColumnsFitsByTheRuleOfTheWebPage`, which draws that table at 960 and 1024 px both ways. From 896 px it then fits at each width measured, with a scroll bar too; with the text at 200%, from 1792 px, where the claims stand beside their proof.
   - Seen: `six-columns-960-today-draft-fixed.png`. The table leaves the line where the rest starts. That is its cost.
2. **The one example of "a value of your own" stopped working, with no error.** Important; reproduced; the author and critics A and B.
   - `docs/web.md` tells a product to set `--page-names: 25rem` on its context. In the draft that is only the least of the column, so nothing moves: 528 px, for the 400 of today.
   - `--page-claims`, the right name, does nothing on a section either. The page declares `--claims` on `body`, so its two ends are read there and the section inherits the result.
   - Fix: the example takes `--page-claims`; the page declares `--claims` on `body, [data-context]`. The column of the section is 400 px again. `TestAValueOfYourOwnMovesTheClaimsOfItsSection` copies the rule from the page and measures the column: the test of today read the property alone.
3. **What a title loses was told in part, and Product was not shown.** Important; reproduced; critics A and B, the visual critic on the longer title.
   - The design says that the title of the page to copy "has two lines there, as before". From 1075 to 1199 px it has one today, and two in the draft.
   - In Product it goes from two lines to three, from 1200 to 1317 px. The design says only "the same loss, there", with no render of it.
   - Seen now, in `product-1200-today-draft.png`: three whole lines, and nothing is cut. The cost stays accepted, since the proof and the claim share the room that is left.
   - Fix: the changelog says that a title may take a line more. The two facts stand here, since a report is never rewritten.
4. **The margin that falls was refused for a wrong reason, and one option was missing.** Important; reproduced; critics A and B, and the author on the option.
   - The design refuses a margin that grows from 20 rem and falls to 18 px at 896, because "no margin gets smaller while a window grows". ADR 0145 says that of a text. The clause on a margin was added by this work, and nobody had drawn that form.
   - Drawn here, `margin-768-kept-falling.png` and `margin-895-896-kept-falling.png`: at 768 it has 37 px and at 895 43, for 18, and the page looks better placed. At 896 the fall is not noticed, since the whole page changes form there. At 768 it breaks the title in two lines.
   - The option that was missing grows slowly to 25 px at 896, then to 56 at 1200. It loses: 5 px more at 768, and beside a scroll bar the proof has 497 px of 512.
   - **To decide, answered:** 18 px up to 56 rem, or the margin that falls. Decided by the manager session, on the user's delegation: **18 px.** On the air of a tablet the other wins; it asks for one more public name and one more rule, and it can be added later without breaking anything. Who opens the question again starts from the two drawings.
   - All three critics call the 18 px a cost and no fault: at 390 px it is not seen, and no width changes how a result is read.
5. **More words are held by no test than the design says.** Minor; reproduced; critic B.
   - **`flex: 1`: a simple test exists.** It puts the pair in a flex row, with the advice and without, and measures the proof: whole, or not. It is `TestAPairInAFlexRowKeepsItsProofByTheRuleOfTheWebPage`, in the patch, so that sentence leaves the list of what nothing holds.
   - **The words of `window.seam`: none.** They hold no name and no number; a test could only copy them. The width itself is held already.
   - For the list in `.ai-docs/code/tokens/unheld.md`: the words of `window.seam`, `page.names`, `page.claims` and `page.margin`; in `docs/web.md` the order of the names and the claims in the table of the properties, and that a table folds where its words "no longer fit"; "its wide one" in `docs/program.md`; in `CHANGELOG.md` the two ends of the margin, "a wide claim gets smaller", and the name in the example of finding 2.
6. **The words of `page.margin` are false on paper.** Minor; verified; critics A and B. "It grows with the window" stands in the token of a sheet too, where 48 px never grows. Fix: "In a window it grows up to window.wide." Both critics asked for `window.seam` too, where it starts; a test lets a description name one other token at most, since a rule on two stands in a page, and `docs/web.md`, `docs/program.md` and the changelog have it.
7. **The writer of the style sheet says nothing when a length that grows has no narrow window.** Minor; reproduced; critic A. It wrote no slope and no error. The generator always gives both, so nothing is wrong today. Fix: it refuses by name, with `TestWriteRefusesToGrowALengthWithNoNarrowWindow`.
8. **Two docs are missing from the plan of the first increment.** Minor; verified; critic A on the first, the author on the second. `.ai-docs/code/internal/css.md` names `window.stack`; and `.ai-docs/topics/design/space.md`, "A product's own value", has the figures of the old property.
9. **A long command breaks inside an option,** `--` at the end of a line and `boots 3` on the next. Important in the reply; seen; the visual critic. Today's page does it too, and the draft more often, since from 896 to 1199 px a command has less room. It is no work of this design: an open point of `.ai-docs/topics/design/type.md`, for the component of a command, with the test that settles it.
10. **"The column is as narrow as 20 rem in a window of 56"** is not what is drawn: 334 px, 20.9 rem, and 320 only beside a scroll bar. Minor; reproduced; the author. Fix: "never narrower than 20 rem".
11. **Two proofs of the design cannot be run again as they are told.** Minor; critic A. `faults.py`, as printed, takes over two minutes: run it in parts, `1/4` to `4/4`. The text at 200% and the scroll bar had no command: `source/views.mjs` draws them, with a wide table, a section with a value of its own, and Product.
12. **ADR 0160 wins on one line of ADR 0159,** the column of 20 rem under 75, and the requester had said not to touch that ADR. Minor; verified; critic B. Its text did not change, only its `Details:` line; `window.seam` and the 56 rem stay. The manager session was told, and agrees.
13. **The design quotes the brand against itself, and not for itself.** Minor; the author. It has "generous space", and leaves out that the same file gives a page of evidence a density of 5 of 7. Nothing changes: the choice of finding 4 does not rest on it.

**How the fixes join the increments,** from the root of the repo, in this order. The first two patches are increment 1, the other two increment 2:

```sh
git apply --directory=armorer <design>/source/1-grid.diff
git apply --directory=armorer <review>/source/1-grid-fixes.diff
git apply --directory=armorer <design>/source/2-margin.diff
git apply --directory=armorer <review>/source/2-margin-fixes.diff
```

`docs/type.md`, designed in `b104d677`, is built first. Its design, "With the other works", says what to keep in the five files that both change. The fixes touch two of those places: the sentence of finding 10 goes with the table of the classes, wherever that work puts it, and the three new tests stand in `tokens/claim_test.go`.

## Doors

None one-way. No version is published, so a name may still go (ADR 0011). The names that go or change meaning have their line in the changelog.

## Since the last review

First review of this design. The one of the work before it, `.ai-docs/reports/reviews/2026-12-30-implementation-look-of-a-claim.md`, left the proof 512 px wide from a window of 56 rem: the draft keeps it.

## Checks

No code of the repo changed: not applicable. The patches were tried on a copy of main at `df30854c`:

- each test of the module, 15 packages, and the Go linters, `tools/checks/scripts/check go armorer`: green with increment 1 and its fixes, and with both; the generated files are in line;
- 14 faults planted one at a time in the fixes: 13 turn a test red, and the last is the name in the changelog, of finding 5;
- the veil of piece 5 laid over: beyond its line of the changelog, put in by hand, one test is red, and it is red on main alone too, as the design says;
- `source/views.mjs`, in px, with six columns in the table:

| Window | Table on the seam: page too wide by | Table at the margin | Column of a section with 25 rem of its own | Lines of the title in Product |
| --- | --- | --- | --- | --- |
| 896 | 21 | 0 | 334 | 2 |
| 960 | 13 | 0 | 382 | 2 |
| 1024 | 5 | 0 | 430 | 2 |
| 1200 | 0 | 0 | 400 | 3 |
| 1440 | 0 | 0 | 400 | 2 |

With the text of the browser at 200%, that table goes past a window of 768 and of 1024 px, today as in the draft: a table that scrolls waits for its component.

## Independent critique

- Level: full, because published tokens go and change meaning.
- Critic: `.claude/agents/critic.md`, twice, with an empty context, A with the first half of the checklist and B with the second; and `.claude/agents/critic-visivo.md`, C, since the two costs to look at are of what is seen.
- Count A: 9 findings: 9 accepted, one of them in part, 0 rejected, 0 to decide; 0 withdrawn. Cost: 174,524 tokens, 4.1 minutes.
- Count B: 8 findings: 8 accepted, one of them in part, 0 rejected, 0 to decide; 0 withdrawn. Cost: 187,924 tokens, 9.4 minutes.
- Count C: 5 findings: 5 accepted, one of them with another fix, 0 rejected, 0 to decide; 0 withdrawn. Cost: 96,066 tokens, 2.4 minutes.
- What was to decide in findings 1 and 4 was answered before the verdict, so it counts as accepted.
- Author: 1, 2, 10, 13 and the missing option of 4 were written before any reply.
- A and B had the problem first, and wrote what they would do before they opened the design; the brief named the two costs to look at, and no opinion on them. C had 14 renders with no names. For the pair of the columns it learnt which was which from a link, after its first look, and says so.
- The briefs and the replies, word for word: `.ai-docs/reports/reviews/2026-12-30-design-page-grid-and-margin/critique.md`.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1 | Accepted: finding 2; the declaration goes on `body, [data-context]`, where a value may change | rerun at 1440: 400 today, 528 and 528, 400 with both parts | `held:` `.claude/skills/revisiona/checklist.md`: "A rule that a doc gives to copy is tried as its reader copies it". It came back, and the rung is a test that reads the example |
| A2 | Accepted: finding 1 | rerun: 13 px at 960, 5 at 1024, 21 at 896; 0 at the margin | `held:` `.claude/skills/progetta/SKILL.md`: a choice that replaces a signed form "names each case the old one gets right and the new one does not" |
| A3 | Accepted: finding 3 | rerun: one line at 1079 to 1199 today, two in the draft; Product 2 and 3 at 1200 | `held:` `.claude/skills/revisiona/checklist.md`: "A change to what is seen comes with its renders, before and after" |
| A4 | Accepted, decided: finding 4 | ADR 0145, "Drivers", read; the form drawn at 768, 895 and 896 | `held:` `.claude/skills/progetta/SKILL.md`: "Each reason that rejects an option is proved, on the best form of that option" |
| A5 | Accepted: finding 8 | `.ai-docs/code/internal/css.md:219`, read | |
| A6 | Accepted: finding 6 | the three files, read | |
| A7 | Accepted: finding 7 | its new test, red without the refusal | |
| A8 | Accepted: finding 11 | 15 runs of the same tests took under two minutes here, 36 do not | |
| A9 | Accepted in part: finding 11. `sweep.mjs` does take a style of one's own, its last argument; it takes no text size and no scroll bar | the script, read | |
| B1 | Accepted: finding 2 | as A1 | as A1 |
| B2 | Accepted: finding 1 | as A2 | as A2 |
| B3 | Accepted: finding 3, drawn here | the folder of the design, listed | as A3 |
| B4 | Accepted: finding 3 | as A3 | |
| B5 | Accepted: finding 5. Its eighth case, `--claims` on `:root` for `body`, draws the same page once `[data-context]` is there | its script, rerun on the fixes | |
| B6 | Accepted in part: finding 6, with one name for two | `TestADescriptionSpeaksOfItsOwnToken`, red with two | |
| B7 | Accepted: finding 12 | the commit, read | |
| B8 | Accepted: finding 4 | 497 px beside a scroll bar, as the author had it | |
| V1 | Accepted, with the fix of ADR 0145: finding 1. Its own form is an open point | its drawings, looked at: at 1024 three heads still take two lines | as A2 |
| V2 | Accepted, older than this work: finding 9 | the renders of today, looked at | `work:` a style of today, which this design only meets more often |
| V3 | Accepted: it is a fault of today, a jump of 246 px at 1200, and the draft takes it away | the sweep of the design: one jump, at 896 | `work:` what this design mends |
| V4 | Accepted as a cost, decided: finding 4 | the renders at 768 and 895, looked at | |
| V5 | Accepted as a cost: finding 3 | the renders at 1024 and 1199, looked at | |

No line for a skill is proposed: a line that is there already covers each class above.

### Rebuttal

None: no finding was rejected.

## Sources

Read or run on 2026-12-30:

- The design, its folder and its two patches; ADRs 0011, 0145, 0147, 0159 and 0160; `tokens/`, `internal/css/`, `cmd/generate/`, `docs/web.md`, `docs/program.md` and `CHANGELOG.md`, today and with the draft; the docs of those paths; the design of `docs/type.md`, `b104d677`, "With the other works".
- CSS Values 4, Working Draft of 12 March 2024, at w3.org, "Viewport-percentage Lengths": with `overflow: scroll` on the root a viewport length loses the scroll bar, and "otherwise (…) the viewport-percentage lengths are sized assuming that scrollbars do not exist". Critic B could not find what the design says of it: it is there.
- The Figma file, read only: Strategic Foundations and Visual Alignment. "Use precise typography and generous space"; a page of evidence has a density of 5 of 7.
- Go 1.27.5, golangci-lint and Biome as `mise.toml` pins them; Chrome for Testing 159.0.8154.112; Python 3 for the faults.

Not verified: anything with people, and so whether 18 px is tight on a real tablet; a second browser; a real scroll bar of another system; that a command copied from two lines stays whole.
