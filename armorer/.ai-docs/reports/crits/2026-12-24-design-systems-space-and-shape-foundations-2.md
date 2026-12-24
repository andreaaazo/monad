<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Crit of the space and shape foundations, second round, 2026-12-24

- Skill: /direzione-critica
- Commit: `7d2b573`, in the worktree `.claude/worktrees/space-and-shape`.
- The work: `.ai-docs/reports/systems/2026-12-24-space-and-shape-foundations-2.md`, which answers `.ai-docs/reports/crits/2026-12-24-design-systems-space-and-shape-foundations.md`.
- Parts, in `2026-12-24-design-systems-space-and-shape-foundations-2/`: the renders of this crit; `critique.md`, the briefs and replies word for word; `source/`, the fixes as one patch, and the trials.

## Verdict

- **Ready with fixes.** Two blocking findings came out, both on the menu once it is open: a scroll erases the first action, and at 200% its last entries cannot be reached. The user chose the fix of each, so they count as important, and the crit of what is built looks at them.
- The four distances, the seam and the look of the pages hold: 15 of the 25 findings of the first crit are solved, 9 in part, 1 not. What falls short is what covers, two states, and the checks, three of which could not fail on what they claim.
- Level: full, a one-way door, the published names of the tokens. Second and last crit of this design.

## First look

Written from the renders alone, before the rationale was opened again. This crit is held by the session that made the design, so the look was not blind; the two critics had an empty context.

- What it says: a figure or a name leans on an edge nobody drew, and its text starts there; everything else is air. It is still the same work: the hinge, the empty left, the square edges, one violet dot.
- To whom: someone who reads results and wants to know what proves what; in Product, someone who compares runs and needs the next action, which is now on the screen.
- What makes it different: no box holds a group. The air is even now: two results, two paragraphs and two items stand at one distance.

What struck at once, before any reason: the menu stands on "Compare the run", and "More" looks closed; behind a dialog in forced colours the title, the largest thing on the page, stays in full ink; in the page of the distances the figure 14 sits on the edge of a field, and the image stops before the last part; the first button under the pointer only gets a little lighter; at 200% the value in error is cut at its end.

## Against the references

Only the media that the fixes touch; the rest is in the first crit.

| Medium | Judgment, by a visible element |
| --- | --- |
| A specification of space | Reaches the level: beside `form-antd-spacing` it shows real things, a wrong case and the reason. Behind it on use: no token has its name on the page, and one wrong case gives a wrong reason (findings 8 and 15) |
| What covers | The dialog is nearer to `form-home-linear`: the page stays, in grey, at 1440 px. On a phone it still erases it (finding 3). The chosen option of `form-live-radix-playground` says more of its state than "More" does with its menu open (finding 5) |
| An interface | Product reaches `space-live-cloudscape-table` in calm, and passes it in saying what each figure is of; it shows fewer rows in the same height |

## Creative rubric

| Criterion | Judgment, at a place |
| --- | --- |
| Idea | Strong, and now said by one distance: in `evidence.png`, right, a line parts the two results and the block still reads as one |
| Distinctiveness | Strong in Evidence, on the CV and on paper; ordinary in the dialog, a box with a form |
| Specificity | "Whole or blank" is a rule of this system alone, and it comes from the idea. The square box is a default with its reason written |
| Fit | Right: Main asks of Product that surfaces and controls stay quiet, and of the brand "alignment, spacing and type to show what matters first" |
| Simplicity | One white row in Product says the choice better than two did. Nothing to remove |
| Coherence | Holds from window to paper to slide. The one rule about states is broken by the first button (finding 7) |
| Craft | High on alignment, on rows and on the scale factor of 2. Low where a thing moves or grows after it opened |

## System rubric

| Row | Verdict | Proof |
| --- | --- | --- |
| Fidelity | PASS | The four renders made again from the source differ by 0 pixels: `evidence.png`, `product.png`, `menu.png`, `dialog.png` |
| Completeness | FAIL | The menu was never rendered after a scroll, and at 200% nobody looked at where it ends (findings 1 and 2); in forced colours it is not among the renders (finding 6) |
| Generativity | PASS | `settings.png` needs no new rule, and the audit says "ok" at ten widths |
| Accessibility | FAIL | Findings 1, 2 and 4. The keys, the targets of 44 px, the dialog at 200% and the reader's spacing hold |
| Behaviour | FAIL | Scroll (finding 1), largest text (finding 2). Reduced motion: NOT APPLICABLE, nothing moves |
| Words | PASS on what was read | One caption gives a false reason (finding 8). The rules of `/copy-scrive` were not run line by line |

## The 25 findings of the first crit

| Status | Findings |
| --- | --- |
| Solved | 1, 2, 4, 8, 11, 12, 15, 16, 17, 18, 21, 22, 23, 24, 25 |
| Solved in part | 3: the dialog holds at 200%, the menu does not (2). 5: the lists and the planted faults exist, and three checks still cannot fail on what they claim (10 to 12), with three allowances not named (13). 6: true at 1440 px, not on a phone (3). 9: rows and entries are right, the first button is not (7). 10: all but the title (4). 13: no placeholder, the text still pairs with "Zorzi" alone (17). 14: the headings are right, a sheet is four tenths empty (9). 19: the page exists (8, 15). 20: right on the default branch it was tried on, not on today's (14) |
| Not solved | 7: the first action stays when the menu opens, and goes at the first scroll (1) |

## Findings

Who found each: L the lead, A and B the critics, with the number of their reply. "Tried" means that the fix ran here, all together, from `source/fixes.diff`. In a pair the design is on the left and the fix on the right.

### Blocking, with the fix the user chose: they count as important

1. **With the menu open, a scroll erases the first action.** Execution. `menu-scrolled.png`, left; finding 7 of the first crit.
   - Evidence: at 1440 × 900, 60 px of scroll blank "Compare the run" and "More" for good, and the menu lies over "Unit of time", whose heading is left cut above it. At 390 px and 300 px of scroll two groups the menu does not touch go blank. The blanks are counted before the browser has moved the menu. ADR 0089 says "never blanks that action".
   - Fix: count the blanks again once the menu stands. Tried: five scrolls over two widths, three times each and once more from the files of this folder: the action is never blanked, and nothing stays readable under the menu.
   - Cost to the character: none.
   - Seen: a browser test that opens the menu, scrolls up and down, and reads what is blank.
   - Who: B1.
2. **At 200% of text the menu leaves the window, and its last entries cannot be reached.** Execution. `menu-text-200.png`, first and third.
   - Evidence: at 390 × 844 the menu runs from y 648 to 1284, at 320 × 568 from 372 to 1120. The focus on "Read the script of the benchmark" is outside the window. The list `text200` says "0 failed" on both.
   - Fix: the menu opens on the side with more room, is never taller than that room and scrolls inside; when it does not fit, the page brings its row to the foot of the window. Tried, second and fourth, with real keys. Two traps on the way: Chromium 159 tries five places and no more, so a sixth and a seventh were never taken; and it puts the inner scroll back to the start at each layout when the first place tried is taller than the room. `position-try-order: most-height` answers both.
   - Cost: the menu opens over its row even where it would fit under, and there it blanks "Unit of time"; an entry can stand cut at the edge until one scrolls. At 320 × 568, with the row left in the middle of the window by a scroll, 58 px of menu are left.
   - Seen: each entry inside the window after End, at 200%, at 320, 390 and 844 px.
   - Who: B2.

### Important

3. **On a phone the dialog erases the whole page.** Composition. `dialog-phone.png`, left; `dialog.png`; finding 6.
   - Evidence: after a real tap on "Add a run" at 390 × 844 the box stands on an empty screen. `phone.png` of the design shows the title and the bar over it, at a scroll where that button is 645 px under the window. ADR 0089 says what disappears at 1440 × 900 alone. At 1440 the box ends 28 px from the settings, the distance of "the next of its kind", and one critic read it as a panel beside them. On a phone it stops 6 px short of the margin, by a width of the browser.
   - Fix: a dialog blanks the rows it touches, not the list; it is as wide as the list, 540 px and not 568; no greatest width of the browser. Tried: on a phone "Network" and "Add a run" stay, at 1440 too, and the settings are 56 px away.
   - Cost: a piece of the list stands under the box, and the error takes two lines.
   - Seen: the dialog opened by a click on its button, at 390 and 1440 px.
   - Who: A1, A7, A10.
4. **In forced colours the title behind a dialog looks live.** Execution. `dialog-forced.png`, left, x 390 to 1057, y 128 to 180; finding 10.
   - Evidence: `h1` computes `rgb(0, 0, 0)`, everything around it takes the grey of the system: the ink of the title in Product and Brand is set by a stronger rule.
   - Fix: tried, right. Cost: none.
   - Seen: a check that each text behind a dialog computes the grey of the system.
   - Who: L.
5. **"More" does not say that its menu is open.** Composition. `menu.png`, left; finding 7.
   - Evidence: the menu starts on "Compare the run", 184 px to the left of "More", which is drawn as when closed. A critic with an empty context gave the menu to "Compare the run". The place is the user's decision and stands (ADR 0089).
   - Fix: while its menu is open, the button keeps `edge.active`, the form that says "acts now". Tried in light, dark and forced colours.
   - Cost: none.
   - Seen: the open menu in the three modes, at 390 and 1440 px.
   - Who: L, A2.
6. **In forced colours the menu has sides of 4 px, and the bar of the pointer shows on every entry.** Execution. `menu-forced.png`, left; brought in by the fix of finding 9.
   - Evidence: the clear 2 px each entry keeps for its bar are painted by that mode. No render of the design shows the menu there.
   - Fix: they take the ground of the system. Tried, right. Cost: none.
   - Seen: that render, 2 px on four sides at rest.
   - Who: L, A3. The lead called it minor.
7. **The first button tells hover and press by its ground alone.** Execution. `first-button.png`, rows 1 and 3; finding 9.
   - Evidence: the ground alone changes, from Lc 96.8 to 92.3 and 85.4 under its label in light, −96.0, −85.8 and −77.9 in dark. The page of the distances, the report and `.ai-docs/topics/design.md` say "never by a ground alone".
   - Fix: a line of 2 px, 2 px inside the edge, in the ink of the label. Tried, rows 2 and 4.
   - Cost: one line more, only under the pointer.
   - Seen: crops of the three states that differ by a shape, in each mode.
   - Who: L, A5, B7.
8. **The first "Not this" of the page of distances gives a wrong reason.** Execution. `not-this.png`, left; finding 19.
   - Evidence: the caption says "as near to the field of another as to its own"; "Name" stands 14 px from the other field and 28 from its own. Two distances changed, and one has a number.
   - Fix: 28 px on both sides. Tried, right: the caption is true. Cost: none.
   - Seen: the two gaps measured equal.
   - Who: A4.
9. **On paper four tenths of a sheet stay empty.** Execution. `print.png`, above, second sheet; finding 14.
   - Evidence: a rule keeps every table whole, so "Wi-Fi" jumps to the next sheet, and "Privacy" still breaks, its last two rows without a name over them. The design names the hole, not its cause.
   - Fix: tables may break, two rows at least on each side; the note after them may not. Tried, below: "Wi-Fi" starts on the second sheet, "Privacy" is whole.
   - Cost: none.
   - Seen: the same four sheets.
   - Who: A6.
10. **The check of the menu's place cannot fail on what it claims.** Execution. `source/trials/place.js` of the design.
    - Evidence: it reads the opacity of the button, while the blank is on the row that holds it. With the row made invisible on purpose it still says "first: 1" (`planted-place.json`). It never scrolls, and runs at 100% of text.
    - Fix: `checkVisibility` with opacity, as in `scroll.js`, which says "false" there; the list of findings 1 and 2.
    - Cost: none.
    - Seen: that fault caught.
    - Who: B3.
11. **The audit passes faults a reader sees at once.** Execution. `source/src/judge.py` of the design.
    - Evidence: of 17 faults planted (`planted-audit.json`), 11 are "ok": paragraphs or items two lines apart, text over text, text cut to one line, lines as wide as the page, text at 11 px, text in the ink of an edge, results in reverse order, a dialog out of the window, a dialog over groups not blanked, live buttons with a dashed edge. So "one line is one distance" has a lower limit only.
    - Fix: each relation of the lists names its token, and the measure is compared; overlap, loss in height and what lies under a cover are judged; the length of a line, the size of a text and its ink are checked, or named as not judged. Not tried.
    - Cost: none.
    - Seen: the 11 on the planted list, caught.
    - Who: B5.
12. **The check of the tokens does not hold what the round added.** Execution. `source/src/relations.py` of the design.
    - Evidence: `planted_tokens.py`: a wrong type on `space.next`, an unknown medium "slyde", `window.stack` at 5 rem, `edge.gap` at 0 and a narrow measure of 60 rem pass. `window.wide` at 80 rem says "ok" on the tokens, and only a case planted beside it fails.
    - Fix: a closed set of media, the type of each token, the signed values written as they are, as `TestTokensAreTheSignedOnes` does for the colours. Not tried.
    - Cost: none.
    - Seen: the six caught.
    - Who: B8.
13. **Three allowances of the list `spacing` are not in the report.** Execution. `judge.py` run with `reader`.
    - Evidence: a group needs once its inner gap and not twice; unknown gaps and declared values are not judged. "What it lets pass" names none, and says that each allowance is there. The reason is sound: the reader sets that spacing.
    - Fix: three lines with that reason. Cost: none.
    - Seen: the lines.
    - Who: B6.
14. **The second increment is not green on today's default branch.** Execution. "Plan" of the design; finding 20.
    - Evidence: on `origin/main` at `e3921b4` with the modifier `medium` alone, the generator stops, "not one theme and one context: uneven views", and `TestGeneratedFilesAreInLine` fails. `TestSheetHoldsTheRolesAlone`, read, refuses any property that is not a role of colour. The generator landed as `213b7f1` two minutes before the design was committed, on a base the design names, `a2e3e0d`.
    - Fix: the plan names `internal/css`, `cmd/generate` and `tokens/sheet_test.go`, and teaches the generator the medium before the tokens enter, or ships increments 2 and 3 as one.
    - Cost: none.
    - Seen: `go test ./...` on a trial of each increment, on the branch of that day.
    - Who: B4.

### Minor

15. The page of the distances names no token; the figure 14 stands on the edge of the field under it; `distances.png` and `distances-390.png` of the design stop before the four edges. The whole pages are kept here, `distances-whole.png` and `distances-390-whole.png`. Tried, seen in `not-this.png`, right: the figure outside the width of the field, and the name of the token as the first line of each text. Who: L, A9, A12, B10.
16. The design says that `space.part` is "never the space under a title", and `voice.png` has 112 px there. The page is right and the sentence is not: two paragraphs in Literata stand 56 px apart, so ADR 0081 asks 112 around them. The fix of A8, 56 px, was tried and fails the audit at ten widths. Fix: the sentence. Who: A8, with another fix.
17. On the CV the text still pairs with "Zorzi" alone. Its first line on the baseline of "Andrea", as every name beside a text, joins it to both: `cv-name.png`, right. Cost: the foot of the name no longer meets the text. Who: A11.
18. Two of the ten lists of groups, `network` and `contributing`, are made by the program that draws the page, so a paragraph it drops is missing from both. Fix: write them by hand, or say it. Who: B9.
19. At 200% the field in error hides the end of its value, where the message asks to count 12 characters: 9 or 10 of 11 show at 390 px, 7 at 320. For the component. Who: L, and both critics outside their tables.
20. A pressed entry of the menu looks as a hovered one. For the component. Who: L, A outside the table.

### Asked in this run

| Question | Recommended | Answer of the user, 2026-12-24 |
| --- | --- | --- |
| Finding 1, told its cost: count the blanks after the menu stands, or close the menu at a scroll? | count again | that (ADR 0091) |
| Finding 2, told its costs: a menu that scrolls inside its room, or its entries in the flow of the page? | scrolls inside | that (ADR 0091) |
| Finding 3, told that the phone was not said at the sign-off: does the dialog blank the rows it touches, or the whole list? | the rows | that (ADR 0091) |
| Findings 4 to 14: all of them, or the six that are seen? | all | all |
| A line in "Role and bar" of `/sistema-progetta`: "A check that never failed proves nothing: each claim the report draws from a check has a fault planted against that very claim, seen to be caught; a state no check reaches is named, never counted as passed." It would have caught findings 10, 11 and 12 | add it | added |
| A line in "What is seen" of the checklist of `/revisiona`: "What opens over a page is seen after it opened too: after a scroll, a resize and at the largest text, with every entry reached by the keyboard." It would have caught findings 1 and 2. No case of an evaluation stands beside it: the project has no component to render yet | add it | added |

### Kept, by the user's decision

- The menu hangs from the row of the first action, not from "More" (ADR 0089): finding 5 answers what that costs.
- A dialog at the side would leave the runs readable while one types a commit, and both critics call it the strongest option not chosen. Finding 3 gives back part of it.
- The bar at the margin leaves the seam without its first line, and in Product over nothing (ADR 0086).
- The cover fails as before, and stays with its composition.

## Character

- What must survive: the figure locked to its proof at the seam, half a line apart; the hinge that nobody drew, off the centre; names that lean right and texts that lean left; the empty left column; square edges with no box around a group; "whole or blank"; one violet node.
- It held. In `evidence.png` the true line between two results makes each pair clearer, and no ground, shadow or frame came in to do the work of a gap.
- No fix here adds one. Finding 3 keeps "whole or blank", and moves it from the list to its rows. Finding 7 adds a line only under the pointer.

## Before and after

The first round on the left of each image of the design, the second on the right.

| Change | Improved | Worsened | Character |
| --- | --- | --- | --- |
| One line, one distance: `evidence.png`, `list-items.png` | 56 px from text to text everywhere, where it was 41, 42 and 56 | the network page is 54 px longer | held, stronger |
| The bar at the margin: `evidence-1024.png` | "Work" at one x on every page | the first line leaves the seam | paid, the user's choice |
| The dialog in the place of the list: `dialog.png` | the title and the settings stay | 28 px from the settings; on a phone nothing changed (3) | held |
| The menu at the row of actions: `menu.png` | "Compare the run" stays when it opens | it hangs from a button that is not its own (5), and goes at a scroll (1) | held |
| One white row for the choice, a bar for an entry: `product.png` | the choice is one, and a form tells it | the bar shows at rest in forced colours (6) | held, stronger |
| Forced colours: `dialog-forced.png` | what is behind looks asleep, and nothing moves | nothing; the title was missed (4) | held |
| The name as one block, the results of monados together: `cv.png` | monados reads as one entry | nothing | held |
| Tables on paper: `print.png` | "Wi-Fi" stands over its table | a sheet four tenths empty (9) | held |
| A page that specifies the space: `distances.png` | there was none | nothing | held |

The fixes of this crit, all together, against the audit of the design: `wide` 64 views, 1 failed, `cover` as before; `covers` 14, `text200` 32 and `spacing` 32, 0 failed; 12 walks by keys and clicks, 0 failed; 18 places of the menu, 0 failed. `distances` fails on the four names of tokens, which its list, written before the drawing, does not hold.

## Independent critique

- Level: full, because the names of the tokens are a published interface, a one-way door.
- Critic: A, `.claude/agents/critic-visivo.md`, the creative rubric and the craft; B, `.claude/agents/critic.md`, the system, the tokens and the tests.
- Count A: 12 findings: 12 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 248,000 tokens, 5 minutes.
- Count B: 10 findings: 10 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 212,000 tokens, 6 minutes.

### Brief

In `critique.md` of the folder of this report, "Brief A" and "Brief B".

### Reply

In the same file, "Reply A" and "Reply B".

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1 | Accepted, finding 3; its fix asked | rerun with a click at 390 px: no word of the page is left | `held:` `.claude/skills/sistema-progetta/SKILL.md`, "each thing that disappears from a screen, with its render" |
| A2 | Accepted, finding 5 | seen; its fix tried in three modes | `held:` the same file, "the states its role adds" |
| A3 | Accepted, finding 6 | seen: 4 px at the sides, 2 above | `held:` `.claude/skills/revisiona/checklist.md`, "Render and verify every supported combination", the second time: the next rung is a test, the render of the menu in the audit |
| A4 | Accepted, finding 8 | measured: 14 and 28 | `work:` one caption |
| A5 | Accepted, finding 7 | rerun: the three grounds, no other form | `held:` `.ai-docs/topics/design.md`, "never told by a ground alone", the second time: the next rung is a test, the crops that differ by a shape |
| A6 | Accepted, finding 9 | rerun: the sheets with and without the rule; the note after the tables then breaks, and is kept whole | `work:` one rule of the print |
| A7 | Accepted, in finding 3, with another width | rerun: 930 and 958; 480 px is no token, the width of the list is | |
| A8 | Accepted, finding 16, with another fix | rerun: 112 px, the sentence says never; its fix fails ADR 0081 at ten widths | |
| A9 | Accepted, in finding 15 | seen; no name of a token in the page | |
| A10 | Accepted, in finding 3 | rerun: 366 against 372 | |
| A11 | Accepted, finding 17, with another fix | seen; tried on the first baseline | |
| A12 | Accepted, in finding 15 | 1328 × 3923 against 1440 × 4214 | |
| B1 | Accepted, finding 1; its fix asked | rerun: five scrolls, five wrong; with the fix none, three times | `bar:` what opens over a page, asked and added; no case can be seeded before a component exists |
| B2 | Accepted, finding 2; its fix asked | rerun with real keys at three sizes | `bar:` the same. The line on the largest text was held in the first crit already: the next rung is a test, the list of finding 2 |
| B3 | Accepted, finding 10 | planted: "first: 1" on an invisible row | `bar:` a check that never failed, asked and added; its case is `planted-place.json` |
| B4 | Accepted, finding 14 | rerun on an export of `origin/main` | `work:` the default branch moved while the design was written |
| B5 | Accepted, finding 11 | rerun: 11 of 17 "ok" | `bar:` a check that never failed; its cases are `planted-audit.json` |
| B6 | Accepted, finding 13 | read in `judge.py`, lines 7, 8, 44 and 46 | `held:` `.claude/skills/sistema-progetta/SKILL.md`, "each exempt value is named in the report with its reason" |
| B7 | Accepted, finding 7 | as A5 | `held:` as A5 |
| B8 | Accepted, finding 12, but for one of its six: `window.wide` at 80 rem prints "ok" and exits 1 | rerun: `planted_tokens.py` | `bar:` a check that never failed; its cases are `planted_tokens.py` |
| B9 | Accepted, finding 18 | read in `groups.py` | |
| B10 | Accepted, in finding 15 | seen in a crop at 1:1 | |

### Rebuttal

None owed: no finding was rejected. A calls finding 7 of the first crit solved and B does not; both are right, one looked at the menu as it opens, the other after a scroll.

## Sources

- Read whole on 2026-12-24, in this worktree at `7d2b573`: the design with its renders and `source/`; the first crit; the brief and the route; ADRs 0079 to 0090; `.ai-docs/crit.md`, `craft.md`, `critique.md`, `skills/learning.md`; the checklist of `/revisiona`.
- Figma, Main, by its MCP server, read only, on 2026-12-24: Strategic Foundations, Visual Alignment, the selected direction and the five cards of Color Specification, each seen as an image. They match `.ai-docs/topics/design.md`; nothing in them changes a finding. The design itself rests on the reading of 2026-12-23.
- `origin/main` at `e3921b4`, exported to a scratch folder, for finding 14.
- Level references, in the folder outside the repository that `.ai-docs/topics/design.md` names.
- Renders: Chromium 159.0.8154.58 without a window, by `source/src/shoot.mjs` of the design; `pdftoppm` for the print; ImageMagick for the sheets. To run again: two copies of `source/` of the design made runnable as its `README.md` says, `fixes.diff` applied to the second with `patch -p1`, the lists and scripts of this `source/` put in `trials/` of both, `before-after.json` and `before-after-long.json` rendered to `v/ba`, then `sheets.sh <first>/v/ba <second>/v/ba <out>`. Run from nothing, it gave the 12 sheets again with no pixel changed. `first-button.png` is the 12 crops of `first-button.json` side by side.

Not verified: a real theme of forced colours (emulated, where the grey of the system comes out dark red), a second browser, a touch screen, a screen reader, a sheet of paper. In 3 of 17 runs of one scroll the browser without a window had not moved the menu 700 ms later, in the design and in the fix alike; with frames being drawn (`frames.json`) it had in 8 of 8, so it is taken as a fact of the harness, to be looked at in a window. The fixes of findings 11 to 14 and 18 were not tried.
