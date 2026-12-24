<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Crit of the space and shape foundations, 2026-12-24

- Skill: /direzione-critica
- Commit: `73101e1`, in the worktree `.claude/worktrees/space-and-shape`.
- The work: `.ai-docs/reports/systems/2026-12-24-space-and-shape-foundations.md`.
- Parts, in `2026-12-24-design-systems-space-and-shape-foundations/`: the renders of this crit; `critique.md`, the briefs and replies word for word; `source/`, the trials.

## Verdict

- **Revise.** Four blocking findings stand, all on the accessibility target: a focus nobody sees, groups under the value of ADR 0064, a dialog cut at 200%, texts nearer than ADR 0062 asks.
- The four distances, the half line between a claim and its proof, and the seam hold. What fails is their use on the pages, and an audit that said "ok" because the drawing told it what to look at.
- Level: full, a one-way door, the published names of the tokens. First crit of the work.

## First look

Written from the renders alone, before the rationale was opened again. This crit is held by the session that made the design, so the look was not blind; the two critics had an empty context.

- What it says: a figure and its reasons are hinged on one line that nobody drew. The eye goes to 38 and 405, crosses the hinge, and reads why. To whom: a technical reader who wants the conditions of a number, not its applause.
- What makes it different: names and figures lean to the right against that hinge, everything read leans to the left. Square, no shadow, one violet dot. With the text turned to bars the pairs still hold.
- What it does not say: that a gap is a line left blank. Between two paragraphs a whole line is blank; between two results, called by the same name, barely half of one. The dialog does not say that it lies over a page: the page vanished, and a frame with a form is left. On the CV the results of monados and the next project stand at one distance, so nothing says where monados ends.

## Against the references

| Medium | Judgment, by a visible element |
| --- | --- |
| A page that proves | Reaches the level: the result comes first and its conditions are at reading size. Behind `form-page-distill`, where the parts of a figure share one width; here there is no figure |
| Data | Near `type-owner-evidence`, whose hairlines between groups say more than the equal gaps of the CV |
| What covers | Behind `form-home-linear`, which leaves the page in place, and `form-cover-things`, which reads as on top at once, by a shadow this project refuses (finding 6) |
| A page of A4 | More legible than `type-nature-page`, with far less information, and behind it on alignment once printed (finding 14) |
| A slide | Reaches `type-deck-evans`; beside `type-deck-figma` its proof is easier to read, and it shows no picture of the data |
| A specification of space | **Not reached: there is none** (finding 19). `form-antd-spacing` shows its three spaces with what each one relates |

Critic A looked at 16 of the references, reduced; the lead at six of them side by side.

## Creative rubric

| Criterion | Judgment, at a place |
| --- | --- |
| Idea | Strong in `evidence-light.png`, x 180 to 1110, y 205 to 430: figure and proof are one block. "A gap is a line left blank" cannot be seen there, since one name covers two distances (finding 4) |
| Distinctiveness | Strong in Evidence at 1440 px and on the slides; ordinary in `prose.png` and in Product |
| Specificity | The claim as tall as its lines passes the swap test. The square box with an edge of 1 px does not, and its reason is written |
| Fit | Right for a technical reader: calm, exact, nothing boasts |
| Simplicity | Strong. Nothing to remove from Evidence |
| Coherence | Holds between slide, CV and Evidence; breaks in the printed tables (finding 14) and in the top bar (finding 8) |
| Craft | High on alignment and edges at rest. Low on what covers, on forced colours and on enlarged text |

## System rubric

| Row | Verdict | Proof |
| --- | --- | --- |
| Fidelity | FAIL | 8 px and five widths live outside the tokens (finding 12); the hover drawn is not the one the page has (finding 9) |
| Completeness | FAIL | Covers have no render at 200% nor with the reader's spacing (finding 3). NOT SEEN: scale factor 2 beyond the specimen of the edges |
| Generativity | FAIL | A page of settings made with the tokens needed a rule that does not exist (finding 17, `new-screen.png`) |
| Accessibility | FAIL | Findings 1 to 4. The recorded contrast of 45 pairs, the targets of 44 px and the side margins hold |
| Behaviour | FAIL | Focus (finding 1), largest text (finding 3), arrows in the menu (finding 22). Reduced motion: NOT APPLICABLE, nothing moves |
| Words | PASS on what was read | Plain labels, an error that says what happened. The rules of `/copy-scrive` were not run line by line |

## Findings

Who found each: L the lead, A and B the critics, with the number of their reply. "Tried" means that the fix ran here in a scratch copy, from `source/lead/fixes.css` or as said. All pairs of images are now on the left, tried on the right.

### Blocking

1. **With a menu open, focus and pointer reach controls nobody can see.** Execution. `menu.png`, right, the blank ground above "More" and beside the menu.
   - Evidence: Shift+Tab from the menu lands on "Copy the result", "Compare the run" and "Seconds", each at opacity 0 with the menu open; a click on the blank ground, made to close the menu, chose "Seconds" in place of "Milliseconds" (`source/visual/k.json`). The groups go blank by opacity alone, which the design presents only as a gain for a screen reader.
   - Fix: no pointer events on a blanked group, and the menu closes when the focus leaves it. Tried (`source/visual/kfix.json`): every stop of the focus is visible, and the click changes nothing.
   - Cost to the character: none.
   - Seen: the same keys and the same click, as a browser test.
   - Who: A1, B6.
2. **Two signed pages miss the value of ADR 0064, and the audit says "ok".** Composition. `product-results.png` and `cv.png`, left.
   - Evidence: in Product a result is 14 px from its proof and 20 from the other result, 17 at 896 and 1024 px, where twice is 28 (`source/system/res.json`). On the CV every gap from "monados" to "Monad" is 25 px, so nothing says that four results belong to monados. Neither group was on the list the audit reads. A critic with an empty context marked Armorer and Monad as siblings of the results.
   - Fix: `space.next` between two results in Product; on the CV `space.group` between projects, the results of one being entries of one level. Tried: Product gives 30 px against 14. On the CV monados reads as one block, and the page is one line too long even with one line of its text cut.
   - Cost: a row of Product 14 px taller; two lines of words fewer on the CV. The fix of A4, half a line between the results, is not taken: it puts 12.5 px around a pair with 12.5 inside.
   - Seen: both groups on the list, judged "ok", and the bars test on the CV, which has none today.
   - Who: L, A4, B1.
3. **At 200% the dialog cuts its own words.** Execution. `dialog-text-200.png`, first two images.
   - Evidence: at 390 px the content is 326 px wide in 314, at 320 it is 326 in 244: the field and the message pass the edge. The page under it passes too at 320 px, 262 in 248. The report says "text at 200% and window edges, 25 renders, 0 failed": 9 of the 25 are at 200%, none at 320 px, and none opens a cover.
   - Fix: tracks that may shrink, half a line inside the edge on a narrow window, and the mark of an error in line with its text. Tried, last two images: at 390 px every word is inside. At 320 "characters" still breaks, held by the fixed space after "12". Shrinking tracks alone, the fix of B2, still cut the message.
   - Cost: the message loses its hanging mark on a narrow window.
   - Seen: menu and dialog in the lists at 200% and with the reader's spacing, at 320, 390 and 1440 px.
   - Who: B2.
4. **"One line" is two distances, and texts stand nearer than ADR 0062 asks.** Concept. `evidence.png` and `list-items.png`, left.
   - Evidence: from the last line of a text to the first of the next there are 56 px between two paragraphs, 41 between two results, 42 between two items of a list of up to seven lines; the value asks 54.5. The boxes of the proofs are trimmed to their letters and those of the paragraphs are not, so one token gives two gaps.
   - Asked: does the value of ADR 0062 hold for items and proofs too? Answer: **yes, for every text of more than one line** (ADR 0068).
   - Fix: a distance runs between the lines of two texts, and a trimmed box gives back its trim; `space.next` between items of more than one line. Tried: 56 px everywhere. Then the title over two results is too near, 56 px with 43 inside: with `space.part` under it the groups hold at five widths. This follows from the answer, and the question did not say it.
   - Cost: in Evidence the results start 56 px lower, and the first text after them 71. The pair is easier to part, and the block holds.
   - Seen: a check of the gap between texts, which does not exist today; no pair under its value at 390 and 1440 px.
   - Who: L, B3.

### Important

5. **The audit confirms less than the report and ADR 0066 say.** Execution. `source/src/judge.py` and `measure.js` of the design.
   - Evidence: it judges the groups the drawing marks on itself; its 2.25 px, said to be for boxes that share a baseline, apply to every group and count twice, so 23.5 px pass around 14; it records stray gaps, frames and lines with no reason, and never judges them; it skips the slide, the cover and the dialog in the check of declared values. Of ten faults planted by B, five pass: results 14 px apart with no mark, no focus ring, inks outside the tokens, paragraphs 14 px apart, paragraphs moved by position.
   - Fix: the list of groups of each page, written as data before the drawing; the allowance only on shared baselines; every recorded field judged or explained; the check of finding 4.
   - Cost: none.
   - Seen: those faults caught, beside the eleven of the design.
   - Who: B4.
6. **The dialog erases the page it lies over.** Composition. `dialog-place.png`, left.
   - Evidence: the title and all five runs go blank to show a box of 480 × 482 px; a form in a frame is left beside faded settings. The ground, the edge and "groups go blank whole" are the user's decisions and stand; that the title and the list would go was not said at the sign-off.
   - Fix: on a wide window it opens at the top of the group it replaces, 299 px here, so the title stays. Tried in light and dark. The present place is kept for a window too short.
   - Cost: it is no longer centred in height.
   - Seen: a reader who did not see the source says what the dialog covers.
   - Who: L, A7.
7. **The menu "More" wipes out the first action of the page.** Composition. `menu.png`: "Compare the run", "Copy the result" and "Unit of time" are gone.
   - Evidence: `data-blank` on the three at 1440 and 390 px. The report names only "Unit of time". The same class was corrected in route C, finding 9 of the critique of the routes.
   - Fix: a rule, a menu never blanks the first action of its view: it opens on another side, or its button moves. Not tried.
   - Cost: one rule of placement more.
   - Seen: the menu open at 1440 and 390 px, with the action in sight.
   - Who: A6.
8. **The top bar moves 208 px between two pages of one site.** Composition. `top-bar.png`, left: "Work" at x 598 in Evidence, 390 in Product.
   - Asked, since the sign-off did not say it: where does the bar stand? Answer: **one place on every page, the margin** (ADR 0069).
   - Fix: tried, right.
   - Cost: in Evidence the first line leaves the seam; title, figures and texts stay on it.
   - Seen: the links at one x on every page, by a check.
   - Who: L, A12.
9. **Hover is told by a ground alone, and the specimen shows another one.** Execution. `edges.png` of the design, "Menu", row 2; `product-light.png`, first row.
   - Evidence: under a real pointer the ring of a row stays 1 px, where the specimen draws 2 by a class; the ground changes by Lc 0.0 in light and dark, and in forced colours nothing changes (`source/system/act.mjs`). An entry of a menu changes its ground alone. After choosing Network the row drawn as chosen is still Boot.
   - Fix: the ring at 2 px under the pointer; a bar of 2 px at the start of an entry; the chosen row drawn from its input. The bar was tried and reads; the row was not tried under a pointer.
   - Cost: one small new form.
   - Seen: states rendered with a real pointer, forced colours too.
   - Who: L, A14, B7.
10. **In forced colours the buttons behind a dialog look live.** Execution. `forced-colours.png`, left.
    - Evidence: the text around them takes the grey of the system, their labels stay in full ink, and "More" moves up a row, since the first button loses 2 px.
    - Fix: tried, right.
    - Cost: none.
    - Seen: a render 1100 px high; the one kept stops at 900 and hides them.
    - Who: A2.
11. **In forced colours the first button at rest equals an ordinary one under the pointer.** Execution. `edges-forced.png` of the design, x 400 to 920, y 303 to 493: the three crops differ by no pixel.
    - Fix: at rest it is filled with the text colour of the system. Tried: `first-button-forced.png`, right.
    - Cost: one filled area more in that mode.
    - Seen: crops that differ.
    - Who: A3.
12. **Values live outside the tokens, and a description is false.** Execution. `source/src/page.css` of the design.
    - Evidence: a mark stands 8 px from its word, in an error and in a button, where `space.within`, 14, names "a mark and its word"; the audit exempts 8 by a formula of its own. The seam asks 320 + 14 + 576 + 36 = 946 px by its description and stands from 896, where the text is 526 px wide; the unit test passes since it cuts the measure to 512. The widths 23, 40, 56, 75 and 85 rem, and the 30 rem of the dialog, are in the style sheet alone; the report tells 56 and 75.
    - Fix: 14 px for an error, tried in `fixes.css`; the thresholds as data beside the tokens; the description says what the seam asks; no exception inside a test.
    - Cost: an error 6 px to the right.
    - Seen: the audit with only the tokens allowed.
    - Who: L, A13, B5, B8.
13. **The CV ties each half of a name to a different sentence, and opens on a placeholder.** Composition. `cv.png`, x 85 to 745, y 60 to 235. The form that says "this proves that" ties "Andrea" to "Experience, education and contacts are added by the owner."
    - Fix: the name as one block, beside one text; no placeholder. Not tried.
    - Cost: the name loses its lock with two texts.
    - Seen: a cold reader pairs the whole name with its text.
    - Who: A5.
14. **On paper a heading leaves its table.** Composition. `print-headings.png`: "Wi-Fi" ends on the seam, 241 px to the right of "Speed", which it heads; one row travels alone to the next sheet.
    - Fix: a heading over a full-width table starts with it at the margin; two rows at least travel together. Not tried.
    - Cost: on paper the seam holds only beside text.
    - Seen: the printed page.
    - Who: A8.
15. **From 896 to 1199 px a claim hangs on the last lines of its proof.** Composition. `claims-1024.png`, left: 41 px of figure beside 98 of proof, whose sentence starts 56 px above it.
    - Fix: where the claim is shorter than its proof, their tops align. Tried, right: the sentence reads from the figure again.
    - Cost: the last lines no longer meet there.
    - Seen: 896, 1024 and 1199 px, and A4.
    - Who: A9.
16. **At 1440 × 900 the first action of Product is under the fold.** Composition. `product-light.png` of the design: 13 px of "Compare the run" show. `README.md` asks of Product that attention goes to "the current task and the next available action".
    - Fix: the title on one line, past the measure of what is read; the action rises from 887 to 823 px and is whole. Tried by A, `source/visual/f.json`.
    - Cost: the title passes the right edge of the list.
    - Seen: a render at 900 px.
    - Who: A11.
17. **A group of choices that opens a part has no legal distance.** Concept. `new-screen.png`: 28 px between choices ask 56 to the heading, and the rules give a heading 14. The audit fails the page at both widths, and "What is kept" stands lower than "Results", the name of its own group.
    - Fix: a group that opens a part takes the heading of the part as its name. Not tried.
    - Cost: none.
    - Seen: that page judged "ok".
    - Who: B10.
18. **For Literata the description of `space.next` is wrong.** Execution. It says "two paragraphs"; one line is 28 px, and Literata asks 38.8 (ADR 0062). No render shows that face, and the report does not say it.
    - Fix: the description names the faces one line serves, and what parts two paragraphs of Literata.
    - Cost: none.
    - Seen: a page with two of them, in the check of finding 4.
    - Who: L.
19. **No image specifies the space.** Concept. The brief names a level reference for it. The names and meanings of 13 tokens are read only in a table.
    - Fix: one page, made with the system, that shows each distance between the things it relates, with a wrong case.
    - Cost: none.
    - Seen: that page beside `form-antd-spacing`.
    - Who: L.
20. **The second increment of the plan cannot be green as written.** Execution. With the token files in the default branch, two tests that accept only colours fail, and ADR 0067 changes a description in the two theme files; the plan names neither.
    - Fix: the plan names `tokens/tokens_test.go`, the public type of the reader and the two theme files, or says that the type ships them first.
    - Cost: none.
    - Seen: `go test ./tokens/` on a trial of the two increments.
    - Who: B9.

### Minor

21. On a slide and a cover `page.*` resolves to the values of a window, with no sign that they do not hold there. Who: B11.
22. The arrows do not move in the menu, and five tables that do not scroll are stops of the keyboard. Components are out of scope: the report should say it under what is not verified. Who: B12.
23. In `brand.png` and `edges.png` the title starts at the margin, and hangs on neither side of the seam. With finding 8 it stands under the bar: look at it again then. Who: L.
24. A row of the list has 25 px over its first capital and 32 under its last line. Who: L.
25. The specimen at scale factor 2 is claimed, and its render is not kept. Who: L.

### Asked in this run

| Question | Recommended | Answer of the user, 2026-12-24 |
| --- | --- | --- |
| The value between paragraphs, for items and proofs too? | every text of more than one line | that (ADR 0068) |
| Where does the top bar stand? | one place, the margin | that (ADR 0069) |
| A line in "Role and bar" of `/sistema-progetta`: "A check it writes takes its cases from a list written before the drawing, never from marks the drawing puts on itself; each allowance and each exempt value is named in the report with its reason." It would have caught findings 2, 5 and 12 | add it | added |
| A second line there: "The question of a sign-off names each cost the report writes of what is signed, and each thing that disappears from a screen, with its render." It would have caught findings 6, 7 and 8 | add it | added |

### Kept, by the user's decision

- A ground of its own would tell a dialog from its page sooner, and a role of its own for "out of reach" would keep "disabled" apart: behind a dialog "Milliseconds", truly disabled, looks as "Entry before" does. The user chose the ground of the page and the wider meaning (ADR 0067).
- The cover whose title is too near its results was named at the sign-off and left to its composition.

## Character

- What must survive: the figure and its proof locked at the seam, half a line apart and of one height; the hinge that nobody drew, off the centre; names that lean right and texts that lean left; the empty left column; square edges with no box around a group; one violet node.
- Findings 4 and 8 touch it. In `evidence.png` the block still reads as one with a true line between the results, and the hinge holds without the bar. No fix may add a ground, a shadow or a frame to do the work of a gap.

## Independent critique

- Level: full, because the names of the tokens are a published interface, a one-way door.
- Critic: A, `.claude/agents/critic-visivo.md`, the creative rubric and the craft; B, `.claude/agents/critic.md`, the system, the tokens and the tests.
- Count A: 14 findings: 12 accepted, 1 rejected, 1 to decide; 1 withdrawn after the rebuttal. Cost: 244,000 tokens, 6 minutes.
- Count B: 12 findings: 11 accepted, 0 rejected, 1 to decide; 0 withdrawn. Cost: 266,000 tokens, 9 minutes.

### Brief

In `critique.md` of the folder of this report, "Brief A" and "Brief B".

### Reply

In the same file, "Reply A" and "Reply B".

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1 | Accepted, finding 1 | rerun: three stops at opacity 0, the choice changed by the click; with the fix, none | `held:` `.claude/skills/revisiona/checklist.md`, "Focus is visible and never hidden" |
| A2 | Accepted, finding 10 | rerun: four labels in full ink, in light in the ink of what is disabled | `held:` the same file, "Render and verify every supported combination" |
| A3 | Accepted, finding 11 | rerun: two differences, both empty; the crops looked at, not blank | `held:` the same line |
| A4 | Accepted, finding 2, with another fix | rerun: 25 px everywhere; its fix breaks the inner pairs | `bar:` a list written before the drawing, asked and added |
| A5 | Accepted, finding 13 | seen in `cv.png` | `held:` `.ai-docs/craft.md`, "no placeholder text" |
| A6 | Accepted, finding 7 | rerun: the three marks at two widths | `bar:` the costs in the question of a sign-off, asked and added |
| A7 | Accepted, finding 6 | rerun, and its fix made again in light and dark | `bar:` the same |
| A8 | Accepted, finding 14 | seen on the printed sheets | `held:` `.ai-docs/reports/briefs/2026-12-23-space-and-shape.md`, criterion 9 |
| A9 | Accepted, finding 15 | rerun: the claim at 263.5, its proof at 207 | `held:` the same file, criterion 8 |
| A10 | Rejected, then withdrawn | the signed type: in Product "no claim stands there" | |
| A11 | Accepted, finding 16 | rerun: 887 px; its trial gives 823 | `held:` `README.md`, "Design characteristics", "the next available action" |
| A12 | To decide, finding 8 | rerun: 598 and 390 | `bar:` the costs in the question of a sign-off, asked and added |
| A13 | Accepted, finding 12 | read in `measure.js`; 7.98 px in its measure | `bar:` the exempt values named, asked and added |
| A14 | Accepted, finding 9 | read in `page.css`; Lc 0.0 by `internal/contrast` | `held:` `.ai-docs/topics/design.md`, "Accessibility target", "never a ground or a shadow alone" |
| B1 | Accepted, finding 2 | rerun: 14 inside and 20 between; marked, the pair of the CV fails | `bar:` a list written before the drawing, asked and added |
| B2 | Accepted, finding 3, with another fix | rerun and seen; its fix alone still cuts the message | `held:` `.claude/skills/revisiona/checklist.md`, "Text scales to the largest size" |
| B3 | To decide, finding 4 | rerun: 14 px between items of up to 7 lines | `work:` the reach of ADR 0062, now decided |
| B4 | Accepted, finding 5 | read in `judge.py`; its two lists rerun, five of ten pass | `bar:` the allowances named, asked and added |
| B5 | Accepted, finding 12 | as A13 | `bar:` the same |
| B6 | Accepted, finding 1 | rerun at three widths | `held:` as A1 |
| B7 | Accepted, finding 9 | rerun: 1 px under the pointer, 2 in the specimen | `held:` the same file, "Its states are declared once" |
| B8 | Accepted, finding 12 | rerun: 526 px at 896; 512 read in `relations.py` | `bar:` the exempt values named, asked and added |
| B9 | Accepted, finding 20 | rerun on an export of the default branch: the two tests fail. The type may ship them first; its plan does not name them either | `work:` two files of one plan |
| B10 | Accepted, finding 17 | rerun: the page fails at both widths | `held:` `.claude/skills/sistema-progetta/SKILL.md`, "few decisions that make new screens with no new rule" |
| B11 | Accepted, finding 21 | read in its measures of the two media | |
| B12 | Accepted, finding 22 | rerun: after the arrow the focus is on "More"; 5 stops, 0 scroll | |

### Rebuttal

A10 went back to A once, with the words of the signed type. A withdrew it, and asked to strike from its reply "lost in `product-light.png`" under Idea and "A10" under Character; the reply is kept whole, so it is said here. Message and answer are in `critique.md`.

## Sources

- Read whole on 2026-12-24, in this worktree at `73101e1`: the design with its renders and `source/`; its brief and its route; ADRs 0062 to 0067; `.ai-docs/crit.md`, `craft.md`, `critique.md`, `skills/learning.md`; the checklist of `/revisiona`.
- The type foundations and their crit, on the branch `worktree-type-foundations-landscape`, not merged.
- `origin/main` at `9813993`, for the tests of the tokens; they are the same at `3d1dd03`, its head at the end of this run.
- Level references, in the folder outside the repository that `.ai-docs/topics/design.md` names.
- Renders: Chromium 159.0.8154.58 without a window, by `source/src/shoot.mjs` of the design, and by `source/visual/k.mjs` for keys and pointer; `pdftoppm` for the print; ImageMagick for the sheets. To run again, in a runnable copy of the design: `source/system/` in `mine/`, `settings.html` in `out/`, the printed page in `final/evidence-print.pdf`, `source/lead/` at the root, then `bash sheets.sh <folder>`; run from nothing, it gave the 13 images again with no pixel changed.

Not verified: Figma, whose server did not answer in this run: Main was not read again, and the reading of 2026-12-23 holds, as the user chose for this work. A sheet of paper, a screen reader, a real theme of forced colours (emulated, where the grey of the system comes out dark red), other browsers. All the fixes together were judged by the audit of the design, which reports the new bar and the new gap as faults, since it expects the old ones; the cover fails as before.
