<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Crit of the icon foundations, 2026-12-24: the briefs and replies of the critics

A part of `.ai-docs/reports/crits/2026-12-24-design-systems-icon-foundations.md`. It holds, word for word, what each critic was given and what it returned; only the level of the headings changed. Critics A and B were stopped once by a limit of use, before any reply, and resumed. The ADRs 0033 to 0040 of this work, named here with the numbers of that day, are now 0041 to 0048.

## Brief A

Judge a piece of design: the foundations of the icons of a design system, Armorer, for Monad. Find what is wrong. Each finding with evidence anyone can rerun. Does it do what was asked, no less and no more?

Rules: read only; nothing written in the working tree; scratch copies only in `/home/andreaaazo/.claude/jobs/6a9e6d5a/tmp/critic-v/` (make it). No WebFetch, no long test, no Figma. Never open the code, tests or data of `apca-w3` or `SAPC-APCA`, copies on this machine included: contrast is computed only by the project's Go package `armorer/internal/contrast`. Never read `assets/` of the repository.

The order matters, because three of the questions need an eye that does not know the answers. Write each answer down before you open the next group, and keep it as written.

1. Open only `01.png` and `02.png` of `/home/andreaaazo/snap/chromium/common/armorer-icon-crit/look/`: 18 icons in a mixed order, at 16, 18 and 36 px, scale 1 then scale 2. Write: what each one means, by its number from the left; which ones, if any, look drawn by another hand than the rest, and by which visible element; which are hard to read at 16 and 18 px at scale 1 (cut and enlarge the pixels with a tool of the machine).
2. Open only `03.png` and `04.png`: four signs in one grey, 18 px, scale 1 then 2, with no words. Write what each one says to you, and how sure you are, from the left.
3. Then the rest, all of the same folder, at their size of use:
   05 product page, light, 1440 wide, scale 1; 06 the same, dark; 07 its top at 1092 wide, scale 2; 08 the same page at 320 wide; 09 at 320 with text at 200%; 10 forced colours, light; 11 forced colours, dark; 12 four simulations of colour vision (deuteranopia, protanopia, tritanopia, achromatopsia); 13, 14, 15 the states of a button with an icon, light, dark, forced colours; 16 evidence page, light, 1440; 17 dark; 18 at 390; 19 at 320 with text at 200%; 20 a sheet of A4 in one ink, at 96 px an inch; 21 the same in colours, the option not chosen; 22 a slide, 1280 by 720, half of its size on a projector; 23 the line of the icon beside each typeface, three rules, scale 2; 24 a sentence in a flexible row.
   Pages 13 to 15 and 24 were made for this crit; the words and the results in every page are samples.
   Write your first look: three lines, what it says, to whom, what makes it different.
4. Then read the bar, in `/home/andreaaazo/Dev/monad/.claude/worktrees/icon-landscape/armorer/`: `CLAUDE.md`, `.ai-docs/crit.md`, `.ai-docs/craft.md`, `.ai-docs/agency.md`, principles 19 to 21 of `.ai-docs/principles.md`, the signed brief `.ai-docs/reports/briefs/2026-12-23-icons.md`, the chosen route `.ai-docs/reports/directions/2026-12-23-icons.md`, `.ai-docs/topics/design.md`. The level references are the images of icons in `~/.local/share/armorer/references/`, named by the brief: look at them, and compose the work beside them at the same size.
5. Only then the rationale of the author: `.ai-docs/reports/systems/2026-12-24-icon-foundations.md`, its folder of the same name, and ADRs 0038 to 0040 of `.ai-docs/decisions/`.

Judge by the creative rubric and the craft: idea, distinctiveness, specificity, fit, simplicity, coherence, craft; the default forms; the level reached against the references, honestly. Choices marked as decided by the user are not defects: name the better practice if there is one, and mark it "user's decision". Give each finding its gravity by "Gravity and the verdict" of `crit.md`, its kind (concept, composition, execution), its render and place, its evidence, its concrete fix, what the fix may cost the character, and how the fix will be seen. Say what gives the work its character. Steelman the strongest option not chosen.

Return, in English, in the shape your own instructions give, the most serious finding first, with your answers of steps 1 and 2 word for word as you wrote them before going on.

Then, to resume: Resume the crit of the icons from where you were stopped: the stop came from a usage limit, not from your work. The brief is unchanged, and so are the renders in `look/`. Keep every answer you had already written for steps 1 and 2 word for word; if you had not written one yet, write it now before you open anything else. Then finish the remaining steps and return the whole reply in the shape your instructions give.

## Reply A

Given: renders 01 to 24, the bar, the signed brief, the route, the level references and, last, the rationale with ADRs 0038 to 0040. Not given: any verdict on the renders, a printed page, a real scale 1 screen, Safari or Windows forced colours. The rationale states its own results ("met", "missed"); I read it only after my answers and first look were written, and did not rely on it.

Tools in this run: Read, Bash, WebSearch (not used), SubagentHandback. No WebFetch, no Figma.

Scratch: everything is in `/home/andreaaazo/.claude/jobs/6a9e6d5a/tmp/critic-v/`, with one slip. A Chromium run made an empty profile folder in `/tmp`, and I deleted it. The working tree was clean at my last check. I exported `armorer/internal` of `origin/main` to scratch to run `internal/contrast`, which this worktree does not hold.

#### Answers written before going on, word for word

**STEP 1**

Meanings: 1 download. 2 warning. 3 copy (or duplicate). 4 back / left. 5 done, success. 6 menu (or list). 7 delete. 8 information, but it could be a card, a ticket or a screen with an "i". 9 expand / open a list. 10 reload or retry. 11 search. 12 error, stopped, or a "clear / close" button. 13 open in a new window. 14 up. 15 close. 16 check, selected. 17 forward / right. 18 down.

Another hand: 12 first: the only solid shape, an octagon with straight cut corners among outlines. 8 second: a low landscape rectangle, shorter than all its neighbours, with a small slab "i"; no other sign has that proportion. 7 a little: the most lines in the least width, narrow and taller than the rest. The rest is one hand: same line, butt ends, slightly rounded outer corners.

Hard at scale 1: 2 at 16 and 18 (the mark inside becomes a grey smear, dot and stem hardly part); 8 at 16 and 18 (the "i" is a grey stub, the frame is read before the letter); 12 at 16 (the cross blurs and the octagon reads as a round disc; at 18 a little better); 5 at 16 (the check is a small blot). 7 is dense but reads. At scale 1 horizontal and vertical lines are two soft grey rows in some signs (shaft of 4, 17, 14; middle bar of 6) and one crisp row in others (outer bars of 6): uneven weight.

**STEP 2** (from the left)

1 information, a neutral note: fairly sure at scale 2 (80%), less at scale 1 (60%), where it could be a card, a ticket or a screen. 2 error, failed or blocked: sure (90%); a small chance of "clear / remove", since a solid disc with a cross is also that button. 3 success, done: sure (97%). 4 warning, attention: sure (97%), from the triangle, not from the mark inside. The four outlines differ without colour; the error is the heaviest, so it is seen first.

#### First look

- It says: a sober tool that speaks in words, where the sign stands in the line of the text like one more letter, and only failure is solid.
- To: people who read results and act on them, developers first, in the browser, on paper and on a slide.
- Different: the error is a filled octagon among thin outlines, and the information is a small plate, not the usual ring; the rest is a good, familiar outline set that I could not name as Monad's without the page around it.

#### Findings

| # | Finding | Gravity | Kind | Seen in | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 1 | **The signed rule breaks in a flexible row.** The icon of a wrapping sentence shrinks to about a third. The state then loses its sign on a narrow window or with large text, where it is needed most. `flex: none` alone does not repair it: the size returns, but the icon stands high, because `vertical-align` does not act on a flex item. | important | execution | 24, both halves; `source/icon.css` | See A | measured | A flex row of signed CSS where a wrapped sentence keeps an icon of 1 em, within 0.5 px of the capitals |
| 2 | **The marks in `info` and `warning` close up at scale 1.** Dot and stem run together, so "i" and "!" become a grey stub. The warning survives by its triangle. The information depends on its "i", and I was only 60% sure of it. The stroke test (1.5 px) and the likeness test (0.66) both pass, and neither sees the gap. | important | execution | 01, signs 2 and 8, at 16 and 18 px; 03, first sign | See B | measured | A person naming `info` at scale 1 as surely as at scale 2 with the signed drawing |
| 3 | **Criterion 8, "one hand", is not met by its letter.** Told nothing, I named two of Armorer's four, `error` and `info`, as another hand. The limit is one. The solid error is the meant exception of route A: user's decision. The low board is the real outlier. | important | composition | 01 and 02, signs 12 and 8 | Step 1. The brief: "a critic finds at most one of them". It tells the critic that four are foreign and I was not told, so my case is not easier. In my favour as a doubt: I also suspected `delete`, which is Atlassian's | seen | A second fresh critic, told "four of 18", who finds one or none |
| 4 | **The wrapping rule is kept for states only.** `.ai-docs/topics/icons.md` says "a wrapped sentence stays right of its sign", but a wrapped download link runs back under its icon. Whoever builds the next page has two behaviours and one rule. | minor | composition | 19, "This page as / a PDF, 1 page", against the warning on the same page | `source/build.mjs`: `icon-hang` is added only when the kind is `state` | seen | A written line that limits the rule to states |
| 5 | **The sort arrow takes the edge of a column of numbers.** The numbers align with the arrow, and the word "Times" stands 26 px inside. This is the near alignment `craft.md` warns of. | minor | composition | 16 and 17, head of the table | Dark pixels in 16: "Times" ends at x = 1344, the arrow at 1368, "2.4" at 1370 | measured | A table head whose word keeps the edge of its column |
| 6 | **ADR 0040 claims more than its evidence.** It rejects colour because a state would be "lost" in grey. It is only lighter: the four outlines and the words stay, and the same ADR says those outlines "tell the states apart with no colour". One ink is a sound choice; the reason given is not. | minor, user's decision | concept | 20 against 21; ADR 0040, "Options" and "Why it wins" | Error ink `#8A423B` on the page: Lc 76.6, well over 45, by `internal/contrast` | measured | A printed grey sheet where a reader misses a state |
| 7 | **At scale 1 the strokes are uneven at the main size.** A 16 grid drawn at 18 px falls between pixels: the outer bars of `menu` have one full row and one soft row, the middle bar two soft ones. `craft.md`: "at small sizes the strokes sit on the pixel grid". | minor, user's decision (ADR 0038: 1 em) | execution | 01, sign 6 at 18 px | Grey rows of `menu`: 76, 22 / 76, 76 / 22, 76 on a ground of 242 | measured | A real scale 1 screen where the three bars look equal |
| 8 | **Outside the icons, but on these pages:** under forced colours the chosen run loses its violet and its surface. Only a 2 px ring against a 1 px ring says "chosen". It belongs to the colour foundations; there it touches principle 21. | not graded for this work; pass it on | execution | 10 and 11, "Boot" against "Audio" | Cut at 200%: both rings are empty | seen | A visible word or mark for the choice under forced colours |

**Evidence A, for finding 1**
- In 24 the icon is 11 px wide as the rule is, and 32 px with `flex: none`.
- With `flex: none` its middle is at y = 441.5 and that of the "N" at 450. That is 8.5 px off at a text of 36; the brief allows 0.5.
- In Chromium, with the signed CSS at 18 px in a row of 260 px, the box is 6.9 px wide instead of 18.
- With `flex: none` it is 18 px wide but 4 px higher than inside `.icon-hang`.
- Rerun: `px.py` and `t.html` in the scratch folder.

**Evidence B, for finding 2**
- At 16 px the gap of both marks has a grey of 158, beside a mark of 76. That is Lc 35.4 by `internal/contrast`, where the mark on the page has 81.6.
- At 18 px the gap is a single row of 195. Beside the end of the "!" (102) it is Lc 44.2.
- Lc 45 is the bar for an icon on its ground. I use it here only as a yardstick for the gap.
- Cause: the gap is 1 unit of 16 and starts off the pixel grid. In the SVGs, `info` has it from 6.375 to 7.375, `warning` from 9.5 to 10.5.
- Rerun: `px.py`.

#### Fixes

| # | Fix | Cost to the character | How it will be seen |
| --- | --- | --- | --- |
| 1 | Add `flex: none` to `.icon` as a guard. Write the rule that the icon and its sentence are one item of a row: `.icon-hang` holding `.icon-tie`, never the bare icon beside the text. I tried that form in a 260 px row: 18 px wide, at the height the line rule gives. | none | 24 again with three cases (bare, guarded, one item) at 100 and 200%. Add the case to the browser test of the line |
| 2 | Open the gap to 1.5 units. `info`: dot from 5 to 6.5, stem from 8 to 11. `warning`: stem from 6 to 9, dot unchanged at 10.5 to 12. | The stems lose 0.75 and 0.25 units; outlines and strokes stay. The worst pair stays 0.66, by my own rerun of the likeness with another renderer | `fix.png` in the scratch folder: signed and fixed side by side, 16 px above, 18 below. `info` gets a fully open row at both sizes; `warning` one at 16, and clearly lighter rows at 18. Add a test of the gap at scale 1 |
| 3 | Keep the solid octagon and the board. Do fix 2 first, since the small "i" is part of what looks foreign. Then ask a second fresh critic by the brief's own protocol. If `info` is still found, the user accepts the miss in writing, as for 0.877. Do not return to the ring. | A board nearer a square would look more like the set, but less like a notice | 01 again, with the new marks |
| 4 | Use `.icon-hang` for every icon placed before words that can wrap, links included; or write that the rule is for states only. | none | 19 again |
| 5 | In a right-aligned column, let the arrow hang outside the edge, or give the column a slot for it on every row, so the word ends where the numbers end. ADR 0037 puts the arrow after the word; both keep that. | none | 16, with a line drawn on the edge |
| 6 | Rewrite the reason: "one sheet with no choice to make, and in grey an error does not look lighter than the text around it". | none | in the text |
| 7 | None needed now. The better practice is a drawing for 18 px at scale 1; it costs a second set of 18 files. Record it as a known limit. | a second set would weaken "one drawing for each" | a scale 1 screen |

#### The rubric

| Criterion | Judgment |
| --- | --- |
| Idea | Clear and repeatable: a sign set like a word. It shows in 05, where icon and text share size, ink and line |
| Distinctiveness | Weak. 14 of 18 drawings are Atlassian's, and ring-and-check, triangle and search could be anyone's. Only the solid stop and the board are its own |
| Specificity | The drawings fail the swap test; the rules pass better: every icon with its word, only failure solid, no box or tint. The brief asked for the known, so this is ordinary by choice, and should be called so |
| Fit | Good for technical readers: sober, nothing decorative |
| Simplicity | Strong: one number, no size token, no new colour |
| Coherence | Strong with type and colour; one break, finding 3 |
| Craft | Good at scale 2, behind at scale 1 (findings 2 and 7) |

**Level against the references** (composed in `side.png`, same scale):
- Signs of state: above Cloudscape, whose information and success share one ring, and level with Primer. Below GOV.UK, whose sign is as heavy as its bold sentence; here the warning is lighter than its words.
- Icons in an interface: a little above Cloudscape, since no lone three dots are left to guess.
- On a page that proves: above Nature, which leaves three envelopes unexplained.
- In all: good, not excellent.

**What was asked, no less and no more.** The brief asked for size, distance, line, the four signs, names and a rule of contribution. All are there. Nothing is added beyond them but the delivery form, which is marked as a proposal. Ten of the 18 icons are still assumed; the names are reserved, and no file enters before a page needs it, so this is not excess. What is short: the rule in a flexible row (1) and the marks at scale 1 (2).

- **Character:** the solid octagon alone among outlines, the low board instead of the usual ring, and the icon that behaves like a letter, with no box, no tint and no size of its own. All three must survive. A round information sign or a solid warning would make this any other set.

- **Runner-up: the sheet in colour (21).** Most of these PDFs may well be read on a screen, where 21 agrees with the web page and the failed row is found by two signals, shape and hue. Printed in grey it still works: the outlines differ, the words are there, and the error keeps Lc 76.6. Its price is an error that looks lighter than the text around it, on some printers. For one ink: 20 needs no choice for each document, and its solid octagon is still the first sign seen in the table. I would keep 20, but the margin is smaller than ADR 0040 says.

#### Right as it is

- The four states: all named correctly in one grey, with no words, at both scales (03, 04).
- Vocabulary: I gave all 18 their intended meaning, though with a second reading for `info` and `error`.
- `success` and `retry`, 0.80 alike by the author's measure: I did not confuse them.
- Quiet: on 05, 16, 20 and 22 the title or the number is seen first; the error is the first sign, as the brief allows.
- Colour vision: the four signs stay apart in all four simulations (12).
- Forced colours: icons keep the ink of their word in both themes and in the disabled state (10, 11, 15).
- States of the button: the icon follows its word in each (13, 14).
- Text at 200%, 320 px: no icon leaves its word (09, 19).
- Line: beside Inter the signed rule looks centred, and `middle` sits visibly low (23). Keeping icons away from Barlow and Literata is right.
- Lone icons: only Search and Close, in 44 px buttons, and both have their word at 1440 (05, 07, 08).
- Delete no longer borrows the sign of the error.
- 0.877 beside Inter 500: user's decision; I could not see the 0.003.
- Slide: signs and words hold at half size (22).

**Verdict: ready with fixes.** Nothing blocks. Findings 1 and 2 have a fix tried here; finding 3 needs a fresh eye after fix 2, or the user's written acceptance.

## Brief B

Judge a design before it is built: the foundations of the icons of a design system, Armorer, for Monad. Find what is wrong. Each finding with evidence anyone can rerun. Does it do what was asked, no less and no more?

The request, as the user gave it: `/sistema-progetta .ai-docs/reports/directions/2026-12-23-icons.md`, that is: design the foundations of the icons from the route the user chose there. The bound the user set for the whole work: only universal foundations of Armorer; the shell of monadOS and every single application stay out; the colours (ADR 0018), the typefaces (ADRs 0028, 0029) and the brief and route of the type (ADRs 0030 to 0032) are decided and not reopened.

Rules: read only; nothing written in the working tree; scratch copies only in `/home/andreaaazo/.claude/jobs/6a9e6d5a/tmp/critic-s/` (make it). No WebFetch, no long test (nothing over about a minute), no Figma. Never open the code, tests or data of `apca-w3` or `SAPC-APCA`, copies on this machine included: contrast is computed only by the project's Go package `armorer/internal/contrast`. Never read `assets/` of the repository. Start no program you do not stop.

The project is `/home/andreaaazo/Dev/monad/.claude/worktrees/icon-landscape/armorer/`; every path below is from there.

1. First the renders, in `/home/andreaaazo/snap/chromium/common/armorer-icon-crit/look/`, at their size of use: 05 to 11 a product page (light, dark, 1092 wide at scale 2, 320 wide, 320 with text at 200%, forced colours light and dark), 13 to 15 the states of a button with an icon (light, dark, forced), 16 to 19 an evidence page, 20 a sheet of A4 in one ink, 21 in colours, 22 a slide, 23 the line beside each typeface, 24 a sentence in a flexible row. 13 to 15 and 24 were made for this crit.
2. The bar: `CLAUDE.md`, `.ai-docs/principles.md`, `.ai-docs/crit.md` ("The system rubric", "Gravity and the verdict"), `.ai-docs/craft.md`, `.ai-docs/agency.md`, `.claude/skills/revisiona/checklist.md`, `README.md`, the signed brief `.ai-docs/reports/briefs/2026-12-23-icons.md`, the chosen route `.ai-docs/reports/directions/2026-12-23-icons.md`, `.ai-docs/topics/design.md`.
3. The work: `.ai-docs/reports/systems/2026-12-24-icon-foundations.md` with its folder (`source/` holds the rule `icon.css`, the drawings, the scripts, the measures), ADRs 0038 to 0040 of `.ai-docs/decisions/`, `.ai-docs/topics/icons.md`, and the diff of commit `3db2f45`.
   To run its source again: a bench with every input stands in `/home/andreaaazo/snap/chromium/common/armorer-icon-crit/` (`set/`, `fonts/`, `armorer.css`, `src/`, `out/`); copy it to a folder of your own under `/home/andreaaazo/snap/chromium/common/armorer-icon-critic-s/` if you need the browser, since the browser of this machine reads only there, and remove that copy at the end. `bash <source>/run.sh <bench> /home/andreaaazo/.claude/jobs/6a9e6d5a/tmp/venv/bin/python` takes about 35 seconds.

Judge by the system rubric, row by row, PASS, FAIL, NOT SEEN with what would show it, or NOT APPLICABLE: fidelity, completeness, generativity, accessibility, behaviour, words. Then the checklist, the token (its name, type, unit, tier and door), the names as an interface, the tests planned (would each fail on the fault it names?), the plan, whether each number of the report agrees with its measure and its script, whether the documents agree with each other and with the ADRs they lean on, and every case where the rule breaks that the report does not name. Choices marked as decided by the user are not defects: name the better practice if there is one, and mark it "user's decision". Give each finding its gravity by `crit.md`, its place, its evidence, its concrete fix, and how the fix will be seen. Steelman the strongest option not chosen.

Return, in English, in the shape your own instructions give, the most serious finding first.

Then, to resume: Resume the crit of the icon foundations from where you were stopped: the stop came from a usage limit, not from your work. The brief is unchanged, and so are the renders and the bench. Finish the remaining steps and return the whole reply in the shape your instructions give. If you had made a folder of your own under `~/snap/chromium/common/`, remove it at the end, and nothing else there.

## Reply B

- First line: I was given the 24 renders, the bar, the signed brief and route, the report with its source, ADRs 0038 to 0040, the topic doc, the commit and the bench. I was not given the author's confidence or another critic's reply. No paper, Safari, Windows or Figma. I looked at renders 05 to 11 and 13 to 24 before I read the report.
- Tools: Read, Bash, WebSearch (not used), SubagentHandback.
- What I ran: `run.sh` on my own copy, 28 s. All six measures it writes and the six pictures I compared came out byte-identical. `contrast.go` gave a `pairs.txt` identical to the committed one, using the Go code of `origin/main` with the tokens of `99c55f1`. My copies are removed and the worktree is clean.

`R` = `.ai-docs/reports/systems/2026-12-24-icon-foundations.md`. `S` = its `source/`. Paths start from `/home/andreaaazo/Dev/monad/.claude/worktrees/icon-landscape/armorer/`.

**Verdict by `crit.md`: ready with fixes.** Nothing is blocking. Findings 1 to 7 are important, and each has a fix.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **The icon collapses in a flexible row.** `.icon` sets a width but does not forbid shrinking. An SVG placed directly beside a long sentence in a flex row drops from 18 px to 9.66 px wide. Its stroke is then about 0.9 px, under the 1.25 px floor of ADR 0036. That is the commonest way to build a message. The report never names the case. **Fix:** add `flex: none` to `.icon`. **Seen by:** render 24 again, and a browser test that the box is 1 em in a narrow flex row. | important, execution | `S/icon.css`, `.icon`; render 24, top half. My 220 px flex row at 18 px gave an icon box of `[9.66, 18]`; at 200% text, `[10.31, 36]`. With `flex: none`: `[18, 18]`. | reproduced | An 18 px box in that row with the rule unchanged |
| 2 | **`.icon-hang` breaks any message that holds a list or a second block.** `text-indent` is inherited, so each block inside starts 1.44 em to the left. "Not loaded:" followed by a list prints the first line of each item over its own bullet, under the sign. The report promises "A sentence that wraps stays right of its sign" and names no limit. **Fix:** reset it on children, `.icon-hang > * { text-indent: 0 }`. I tried this and the list hangs correctly. **Seen by:** a render of a message with a list and one with two paragraphs. | important, execution | `S/icon.css`, `.icon-hang`. Trial: `<div class="state icon-hang">` with the tied "Not loaded:" and `<ul><li>the file was not found…`. | reproduced | The same markup with the item right of its bullet |
| 3 | **The tie makes a long first word overflow.** `.icon-tie` is `nowrap`, so `overflow-wrap` cannot act on the tied word. In a 288 px column "/nix/store/8xk2-monados-initrd/bin/init is missing." runs 70 px past the edge at 100% text and about 390 px at 200%. Untied, the same text wraps. Paths and identifiers are normal first words in Monad's errors, and ADR 0031 asks 320 px with nothing lost. Also, the tie works only if the author splits the first or last word into its own span. The report's own `forms.mjs` ties the whole phrase; a sentence tied that way overflowed by 209 px. **Fix:** add `.icon-tie > .w { white-space: normal }`. It stopped the overflow, and on the product page at 320 px, with text at 100% and 200%, no icon left its word. State the markup contract, or generate it. **Seen by:** a render at 320 px and 200% with a path as first word. | important, execution | `S/icon.css`, `.icon-tie`; `S/build.mjs`, `icon()`; `S/forms.mjs`, `part`. Right edge 373.9 against a box ending at 304; untied, 304. | reproduced | The path staying inside the box with the rule unchanged |
| 4 | **Search and Close lose their word where it fits, and the report says otherwise.** ADR 0034 allows a lone icon "only where the word does not fit". The page hides the word under a fixed 78rem (1248 px). At 1248 px the message row still has 909 px free, at 1092 (render 07) most of the row is empty, and at 320 (render 08) Close stands alone on a line of its own. R:25 says "only … on a phone". Its own measure shows both alone at 1440 px with text at 200%, where criterion 1 asks for the word. No rule says when the word goes. **Fix:** write the rule (the word leaves only when its own row cannot hold it), put it in the system and not in the page, and correct R:25. **Seen by:** renders at 1092, and at 1440 with 200% text, with both words present. | important, composition | Renders 07 and 08; `S/page.css`, last line; `S/pages/product.html`, `@container page (max-width: 78rem)`; `S/measures/checks.txt`: `product-1440-200 … alone: Search 88x88, Close 88x88`. Probe: 1300 px word shown, 1248 px hidden. | reproduced | A signed line that allows a lone icon under 1248 px whatever the room |
| 5 | **The planned line test can pass on the options the design rejects.** The row says 16, 18 and 36 px, at most 0.5 px, and does not say that the text must stand at several positions on the page. At position 0, "not rounded" and "-0.125em" both pass every size. They fail only at offsets of 0.25, 0.5 or 0.75 px. The rounding, the core of ADR 0038, could be deleted with the test green. **Fix:** the test runs the four offsets, and names "not rounded" as the case that must fail. **Seen by:** the test red with `round()` removed. | important, execution | R:229. `S/measures/middle.txt`, scale 1: "cap alone" at offset 0 gives -0.38, 0.01, 0.00; at 0.25 it gives +0.62; at 0.5, Inter 36 gives -1.00. | verified | A plan line that names the offsets |
| 6 | **The tests drop a promise of ADR 0037 and leave most of the accessibility target with no proof.** ADR 0037 asks a test that no pair is over 0.75 and that only the error is solid. The plan replaces it with a hash, which turns green as soon as someone updates the hash, measured or not. No test covers: the name of a lone Search or Close, `aria-hidden`, the 44 px control, forced colours, 200% text, or the tie. Principle 21 asks for each requirement its proof at the lowest level that shows it. The ink check behind criterion 6 only compares the inherited `color` of the `<svg>`, so an icon with a black fill would pass. **Fix:** add the likeness test at 16, 18 and 20 px with 0.75 as a literal; a unit test that every paint is `currentcolor` or `none`; and one browser test for name, hidden, size, forced ink and tie. **Seen by:** each one red on its seeded fault. | important, execution | `.ai-docs/decisions/0037-…md:67`; R:222 to 232; `S/inks.js`, `getComputedStyle(svg).color`; `.ai-docs/principles.md`, 21 | verified | Those tests in the plan |
| 7 | **Increment 1 cannot start on its written trigger.** The trigger is only "the first page with a state". Its line test needs Inter, and its rules need `--icon-gap` from the generated CSS. The report says neither work is merged. R:218 claims "each increment names what it waits for", and this one names neither. It also ships states before increment 3, so until then a sheet has coloured states, against ADR 0040. **Fix:** add the fonts, the generated CSS and a browser task in CI to the trigger; say that no sheet uses a state before increment 3. **Seen by:** the plan read again. | important, execution | R:218, R:238, and R "Sources", "None is merged". "The long tests" is "none" in `CLAUDE.md`, "Commands". | verified | Fonts and CSS merged, or a line in the increment |
| 8 | **The forced colours rule contradicts a live doc and cites the wrong source.** R:140, ADR 0038:17 and the register say ADR 0036 gives every icon `CanvasText`. ADR 0036 has no such line. It is in the icons brief (line 151) and in `topics/colour.md:85`, which still says it. Whoever builds from the colour doc gives link icons the wrong ink. **Fix:** cite the brief and the colour foundations; change `colour.md:85` to "icons the ink of their word". **Seen by:** `grep -rn CanvasText .ai-docs`. | minor, execution | That grep: no hit in `0036-…md`; hits at `topics/colour.md:85` and `briefs/2026-12-23-icons.md:151`. | verified | The line in ADR 0036 |
| 9 | **Criterion 9 is "met" on less than it asks.** It asks light and dark, at 320, 390 and 1440 px, at scale 1 and 2. The width checks ran in light only, and the pages only at scale 1, which the report admits only at its end. The forced colours check ran only on Product, which has no icon in a link, so the "or of a link" claim has no kept measure. I ran it on Evidence and it holds: icon and word both `rgb(0, 0, 159)`. "104 pairs" are 52 different ones, since Evidence and Product give the same values. **Fix:** write "met at scale 1, in light" or run the rest; add Evidence to the forced jobs; say 52. | minor, execution | R:33; `S/jobs.mjs`, the `wide-` and `forced-` jobs; `cut -d'\|' -f2,4,5 pairs.txt \| sort -u \| wc -l` gives 52 | reproduced | Kept output for dark and scale 2 |
| 10 | **`icon.gap` is under-specified as a token.** The report gives no tier. The type `number` carries no unit, so the ems live only in prose. ADR 0009's grammar covers only `color.*` and primitives, and `design.md` gained no line for `icon.*`. 0.4444 is a rounded 4/9 with its origin unwritten. A `number` is still the right type, since `dimension` has no em. **Fix:** say that it is semantic, extend the grammar with `icon.<property>`, and write "8 px beside a text of 18" as its origin. **Seen by:** the grammar test accepting `icon.gap`. | minor, execution | R, "Tokens"; `.ai-docs/decisions/0009-…md`, "Decision"; `.ai-docs/topics/design.md`, "Grammar of names" | verified | A grammar line that covers it |
| 11 | **The four CSS rules are not enough for the report's own pages.** `page.css` adds an override for a state in a cell (`td .state.icon-hang { display: inline-block; text-align: start }`) and one that hides the word (`.short .w`). A new table would need the first again: a gap in generativity. **Fix:** make the cell case part of the rule. **Seen by:** the pages built with `icon.css` alone. | minor, composition | `S/page.css`, `td .state.icon-hang` and the last line | verified | The cell rendering the same without the override |
| 12 | **ADR 0040 does not say what happens to a web page that is printed.** It covers "a sheet of A4, printed or as a PDF". Printed from the browser, Product keeps the coloured error, so the loss in grey that the ADR cites stays there. **Fix:** name it in or out of scope. **Seen by:** a print render of Evidence. | minor, concept | Under `media: print` the error computes to `oklch(0.47 0.1 27)` and the text to `oklch(0.2 …)` | reproduced | A line that covers it |
| 13 | **"The schema refuses a name twice" does not answer its risk.** The risk in ADR 0039 is two teams naming one meaning twice, as `delete` and `remove`. No schema sees that. A repeated key is caught by a strict parser, not by a schema. **Fix:** write "none: whoever signs judges it". | minor, words | `.ai-docs/decisions/0039-…md:51` | inferred | A check that finds synonyms |

**System rubric**

| Row | Verdict | Why |
| --- | --- | --- |
| Fidelity | PASS for a design | Every colour is a role and the one number is a token. Nothing is built. |
| Completeness | FAIL | A flex row, a message with blocks, and a long first word are not designed. The button states exist only in the crit's renders 13 to 15, where they hold. Pages at scale 2: NOT SEEN, apart from render 07; shown by the two pages at scale 2, light and dark. |
| Generativity | FAIL | Findings 1 to 4 and 11 |
| Accessibility | FAIL on its proofs, not on its values | Contrast, 44 px and forced ink hold where measured. Finding 6 on the tests; finding 3 on 320 px. |
| Behaviour | FAIL | Longest content (3) and width (4). Keyboard and focus order NOT SEEN; a component test would show them. Reduced motion NOT APPLICABLE. |
| Words | PASS | Each state is said in words. "Failed:", "Passed:" and "Not run here:" work with no sign. |

**Scope.** It does what was asked and no more. No component, shell or application is designed, and no closed decision on colour or type is reopened. One consequence reaches another work: it tells the type foundations to drop `strong` on a sheet, and leaves that as a message in increment 3.

**User's decisions, not counted as defects**
- Stroke of 0.877 beside Inter 500: the better practice is a second drawing or a larger icon in controls.
- One ink on a sheet: a PDF read on a screen loses the colour for nothing. A separate print version would keep both.
- Flat names: a good choice, with nothing better to propose.

- Runner-up: **1.125 em.** Every icon beside a word on the Product page stands beside Inter 500: states, buttons, the select. There 1.125 em gives a stroke of 0.99 of the stem, almost exact, while the chosen 1 em misses the brief's band at 0.877. Its box, 1.125, is inside the brief's 1.15. It loses only beside Inter 400, at 1.21; on the two sample pages those are the four links of Evidence. ADR 0038 also rejects it with its line "not measured", so on driver 1 the comparison is incomplete. 1 em still wins on needing no second size and on staying quiet beside a link. The user chose with the weights in view.

- Right as it is:
  - The numbers: every figure I compared in the report agrees with its measure, and the measures reproduce byte for byte.
  - Rounding to the nearest pixel: among the five ways measured, the only one within 0.5 px at 16, 18 and 36 px at all four positions, at scale 1.
  - 32 px, which ADR 0038 counts as in use at 200%: exactly 0.5000 off, so within the limit. `grow.txt` lists it as beyond only by floating-point noise.
  - The misses at 19 to 34 px and at 125% zoom are disclosed.
  - The four signs: worst pair 0.66, and they stay distinct in grey, in one ink and under forced colours in the renders.
  - The icon follows its word in rest, hover, pressed, focus and disabled, in light, dark and forced (13 to 15).
  - A lone icon stands in the middle of its button, within 1 px vertically.
  - `success` and `retry` at 0.80: disclosed, never the same task, and the brief's limit binds only the four signs.
  - The page weight: 22 icons, 7,406 bytes, as reported.
  - No icon of the set entered the repository before its licence.

## Brief C

A blind look, not a review: one sheet of 18 icons, twice. This brief is complete, and replaces the reading your instructions ask for: open no other file, no document of any project, no folder listing, and use no web. The answers are worth something only if you know nothing else.

Open `/home/andreaaazo/snap/chromium/common/armorer-icon-crit/blind/a.png` (scale 1; the rows are 16, 18 and 36 px) and `/home/andreaaazo/snap/chromium/common/armorer-icon-crit/blind/b.png` (the same at scale 2). You may cut and enlarge the pixels with a tool of the machine, in `/home/andreaaazo/.claude/jobs/6a9e6d5a/tmp/critic-b/`; nothing else is written anywhere.

Write each answer before you go on, and keep it as written.

1. What each icon means, by its number from the left, and how sure you are, at scale 1, in the rows of 16 and 18 px.
2. Four of the 18 come from another hand than the other fourteen. Name the ones you believe they are, at most four, each with the visible element that gives it away and how sure you are, from 0 to 100%. Name fewer if you cannot find four: a guess counts as a guess, so say so.
3. Which icon is the first you see on the sheet, and which are the hardest to read at 16 and 18 px at scale 1.

Return the three answers, in English, and the names of the tools you used. No verdict, no fix.

## Reply C

I was given two sheets, a.png and b.png, and opened nothing else. The project's name, the branch and some commit titles were in my context. They told me this is an icon project, but not which icons come from where.

Tools used: Read, Bash (ImageMagick to crop and enlarge, in the scratch folder) and SubagentHandback. I also have WebSearch, which I did not use.

**1. What each icon means (a.png, scale 1, rows of 16 and 18 px)**

I fixed these before any enlargement. The scale 1 image also shows the 36 px row, so I could not fully isolate the small rows from it. My certainty may be a little high for that reason.

| # | Meaning | Sure |
| --- | --- | --- |
| 1 | Search | 99% |
| 2 | Back, arrow left | 99% |
| 3 | Success, done (check in a circle) | 95% |
| 4 | Copy, duplicate | 95% |
| 5 | Close, dismiss | 97% |
| 6 | Information (an "i" in a landscape rectangle) | 70% |
| 7 | Open externally, new window | 97% |
| 8 | Expand, chevron down | 96% |
| 9 | Delete, trash | 99% |
| 10 | Warning | 98% |
| 11 | Forward, next, arrow right | 98% |
| 12 | Menu (or a list) | 96% |
| 13 | Up, arrow up | 97% |
| 14 | Error, failed (cross in a solid octagon) | 90% |
| 15 | Refresh, retry | 92% |
| 16 | Check, confirm, selected | 97% |
| 17 | Download | 96% |
| 18 | Down, arrow down | 95% |

**2. The four from another hand**

I wrote this after enlarging both sheets.

| # | What gives it away | Sure |
| --- | --- | --- |
| 14 | It is the only solid shape and the only one with a light mark cut out of it. It is also an octagon with straight chamfers, where the others are strokes with small round corners. | 80% |
| 6 | The "i" sits in a landscape rectangle instead of the usual circle. The dot and stem are square blocks, small in a rather empty frame. | 75% |
| 10 | The exclamation mark is two short square blocks, built like the "i" of 6. The triangle is narrow, and the mark is small and tight inside it. | 60% |
| 3 | The check is small and compact, floating in the circle. Its arms have other proportions than the free check of 16, whose long arm is longer. | 50% |

- **How much is a guess:** 14 and 6 rest on what I see. 10 rests mostly on its likeness to 6. 3 is close to a guess.
- **What influenced me:** these four also form a family by meaning (success, information, warning, error), each with its own outline. That raised my certainty for 10 and 3, and it is an inference from meaning, not a trace of drawing.
- **What does not give them away:** the stroke weight, the square stroke ends and the slightly rounded outer corners look the same as in the other fourteen.
- **Next suspect:** 9, for its dense detail and the square lid that overhangs. About 20%, a guess.

**3. First seen, and hardest to read**

- **First seen:** 14, the solid octagon, in every row. It is the only dark mass on the sheet. Of the outlined icons, 9 comes next.
- **Hardest at 16 and 18 px, scale 1, the worst first:**
  1. **6:** the "i" shrinks to a few grey pixels, so the dot and stem are hard to separate. The rectangle can pass for a card, a screen or a banknote.
  2. **10:** the exclamation mark blurs into a grey smudge in the triangle. The meaning survives only through the outline.
  3. **14:** the octagon reads almost as a circle or a rounded square, and the small cross is soft at 16 px. It still reads as an error.
  4. **3:** the check is tiny and soft at 16 px, but still legible.
- **Slightly dense but clear:** 9, where the two inner bars nearly fill the bin, and 15, where the arrowhead closes into a small dark corner.
