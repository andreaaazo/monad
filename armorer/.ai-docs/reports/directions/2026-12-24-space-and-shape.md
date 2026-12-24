<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Routes for space and shape of Armorer, 2026-12-24

- Skill: `/direzione-esplora`
- Commit: c954c74f09bac3fc6b6b0dcf29b380676049677a

## Summary

- A · "A gap is a line left blank." Half a line ties, one says the next, two say another thing, four another subject.
- B · "Near or far, and nothing between." Two distances, six times apart, and a drawn line where the far one has no room.
- C · "The gap narrows where it matters." The tightest place on a page is the one to read first.
- The user chose A on 2026-12-24 (ADR 0082).
- Level: normal: the routes explore and the user chooses; nothing of the space or the shape is shipped.

## The brief

- `.ai-docs/reports/briefs/2026-12-23-space-and-shape.md`, signed on 2026-12-23. Proposition: in Monad's work you see what belongs together before you read it. Idea: **The gap draws the form** (ADR 0080). Around a group there is at least twice its widest inner gap, or a drawn line (ADR 0081).
- Conventions of the category, from the landscape and the table of "Positioning" of the brief: a scale of steps of 4 or 8 px, a frame or a card around each group, a radius by habit, a soft shadow under what covers.
- Fixed in all three: the colour (ADRs 0007 and 0018), the type and its rule, "a claim is as tall as the lines that prove it, and stands beside them" (ADR 0032), the targets and paragraphs of ADR 0079, no shadow, one density, the owner's artwork, and the same words.
- What each route decides: its unit and its distances, its lines of alignment, how a claim is tied to its lines, its rule of the corner, its rule of the edge, and how what covers is told from what it covers.
- The first case of all three is the fault of the signed pages: two claims nearer to each other (27 px) than to the lines that prove them (47).

Four words of this report: a **claim** is the large figure or word that states a result; its **lines** are the text that proves it; a **line of alignment** is an edge that several things share; **what covers** is a menu or a dialog over the page.

## Territories

| | A | B | C |
| --- | --- | --- | --- |
| Lever | a truth of how it is made | a truth of the people who read it | the owner's own words on the artwork |
| Relation to what exists | extends the signed type route | departs from it | reframes the brief: a gap says what belongs together, and also what comes first |
| Evidence | the signed type counts in lines: a claim is 2, 3 or 4 of them (ADR 0032) | whoever checks a claim asks of each piece whether it goes with this or not; assumed, as the insight of the brief. In the owner's reference `617:1318`, 22 to 31 px part the things of a group and 257 part two groups | "Narrow gaps bring a ridge forward. Wider gaps let it recede into the dark" (`596:3077`) |
| First line of its idea | a gap is a line left blank | near or far, and nothing between | the gap narrows where it matters |
| Ground it excludes | two distances only, a gap that ranks | a scale of steps, the line as unit, a central line | the line as unit, two distances, a central line |

The evidence of C is the written rule and not a measure: in the pixels of the two wallpapers the lines are only a little closer where they are brighter (`source/C/measure-artwork.py`: median interval 16 px in the brightest fifth of the columns against 19 in the darkest, rank correlation −0.16, in the monogram; 18 against 20, −0.07, in the open field).

## Exploration

Each territory was explored apart: A and B by a subagent each, C by the lead before it read their returns. After the critique whoever explored a route corrected it. The wide sheets are sketches at half size, not audited. The two claims come first, then the parts.

**A**, `A-wide-1.png` (15 versions) and `A-wide-2.png` (19). Version 2 grew: the claim half a line from its lines, one blank line before the next claim.

| Fell | Why |
| --- | --- |
| 1, 13 · letters to letters; a word space beside | the claims nearly touch; the letters crowd |
| 3, 4, 12 · one line beside; two or four between | every outer level doubles again; the pair falls apart |
| 5, 6 · a drawn line | it repeats or repairs what distance should say |
| 7 · the lines first | the proof is read before its claim |
| 8, 10 · the claim over its lines | no equal height; kept for the phone |
| 9, 14 · crossed sides; the claim at the margin | the central line breaks; 15 s stands far from its lines |
| 11, 15 · a claim of three lines; the node in the blank line | shorter than its proof; it belongs to neither |
| On the second sheet: corners of 2 px, of half a line, a pill | no reason; the look of every other product; no line of text ends so |
| Rows with nothing drawn; what covers with a bare edge | they do not look pressable; the edge touches the words it cuts |
| A band of half a line around what covers | kept at first, and fell with the critique: it cut "7.34 s" into "7.". Version 19 took its place: a group is whole or blank |

**B**, `B-wide-1.png` (15 versions) and a second sheet of 24, outside the repository since it holds the artwork. Version 3 grew: 16 and 96, the claim after its lines. Its place at the right edge fell with the critique, for the one of version 12.

| Fell | Why |
| --- | --- |
| 1 · the signed page | the two claims go together |
| 2, 4 · near of 8, or of 40 | the text runs into the 7; text and figures become two columns |
| 5, 6 · far of 48, or of 192 | still one block; two posters, and the comparison is lost |
| 7, 8, 9 · claims at the left, or ended on the right edge | a third distance after 15 s; lines that start in two places |
| 10, 11 · side by side; one pair at each side | seven lines for a claim of four; place says too much |
| 13, 14 · pairs at the foot; a line for a far | the best poster, with the proof last: its form is on the slide; kept for paper and tables |
| On the second sheet: 2 px for every corner, all round | it says nothing; a field looks like a button |
| A band of 96 around a dialog; a menu with an edge alone | the page is lost; cut words touch the edge |
| Two streams, the opening beside the claims; margins of 16 | kept at first, and fell with the critique: the opening stood level with 15 s, and the margin looked like a fault |

**C**, `C-wide-1.png` (12 versions) and `C-wide-2.png` (12). Version 1 grew, the two results on one band across the page, and with it version 5, claims that start together with their lines right after each.

| Fell | Why |
| --- | --- |
| 3 · an even page | nothing comes forward |
| 4 · a stack hung on a central line | the ground of A |
| 6, 9 · claims over their lines, claims that meet in the middle | not beside, against the signed type; the claims tie to each other, and the lines are set to the right |
| 7, 8, 11, 12 · the band low, or before the title; distances that only grow, or only shrink, down the page | a hole above; a result met before one knows of what; the order of the page follows a formula, not its groups |
| 10 · a claim of three lines | right, and kept for the second result |
| On the second sheet: corners of 0 and 2 px | cut, habit |
| A menu with an edge alone; 89 around the chosen row, 18 between rows, a line under each | cut words touch the edge; a page of holes; rows with no rank; a line where distance is enough |

C was drawn twice. Its first page and its first CV hung on a central line, the ground of A, and its corners were 8 and 16 px, the look of most systems; its Brand page and its slide had already been changed by the lead after seeing the other routes, for the same likeness to A. The critic named both faults. The second drawing has no central line, the three works of Brand are claims with their lines and no longer three columns, and the corner says how loosely a thing is held.

## Routes

Stylescapes, Brand and covers hold the owner's artwork, so they stay outside the repository, in `~/.local/share/armorer/routes/2026-12-24-space-and-shape/`, with a page, `index.html`, that shows the three side by side.

### Palette, the same in the three

The colours are the signed foundations; no route adds one. Every text pair of the final pages, collected from them by `source/compare/pairs.mjs` in Evidence, Product and the parts, light and dark, and in Brand, cover, slide and CV; Lc is the APCA value, signed, by `apca-w3` 0.1.9. `source/compare/lc.txt` adds the sizes and faces.

| Text, OKLCH | On, OKLCH | Lc | Used by |
| --- | --- | --- | --- |
| `#B5B3B9` 0.770 0.009 301.3 | dark page `#121319` 0.188 0.012 277.7 | −61.0 | A: disabled, and the page under a dialog |
| `#696772` 0.519 0.017 294.1 | light page `#F3F1F4` 0.961 0.004 314.8 | 69.8 | A: the same |
| `#EABFB9` 0.841 0.050 27.4 | raised `#1E1F26` 0.241 0.013 278.9 | −71.8 | A, B, C: error |
| `#EABFB9` | dark page `#121319` | −73.1 | A, B, C: error |
| `#8A423B` 0.470 0.100 27.2 | light page `#F3F1F4` | 76.6 | A, B, C: error |
| `#D2D0D5` 0.861 0.007 304.2 | dark page `#121319` | −77.9 | A, B, C: secondary |
| `#121319` | pressed first action `#D2D0D5` | 78.3 | A, B, C |
| `#D2D0D5` | Void `#030306` 0.100 0.012 284.1 | −78.5 | A, B, C: secondary |
| `#8A423B` | raised `#FDFBFE` 0.990 0.004 314.8 | 82.5 | A, B, C: error |
| `#41414C` 0.380 0.019 285.5 | light page `#F3F1F4` | 85.4 | A, B, C: secondary, and claims |
| `#DFDDE1` 0.900 0.006 308.4 | dark page `#121319` | −85.8 | A, B, C: claims |
| `#DFDDE1` | Void `#030306` | −86.5 | A, B, C: claims |
| `#15161C` 0.202 0.012 277.8 | under the pointer `#E9E7EB` 0.931 0.006 308.4 | 91.0 | A, B, C |
| `#F0EDF1` 0.950 0.006 317.8 | raised `#1E1F26` | −94.7 | A, B, C |
| `#121319` | first action `#F0EDF1` | 95.0 | A, B, C |
| `#F0EDF1` | dark page `#121319` | −96.0 | A, B, C: text |
| `#F0EDF1` | under the pointer `#0C0D12` 0.160 0.011 276.2 | −96.4 | A, B, C |
| `#F0EDF1` | Void `#030306` | −96.7 | A, B, C: text |
| `#15161C` | light page `#F3F1F4` | 96.8 | A, B, C: text |
| `#15161C` | raised `#FDFBFE` | 102.8 | A, B, C |
| `#FDFBFE` | first action `#15161C` | −104.7 | A, B, C |

Seven more pairs, of small labels on a ground and of the first action under the pointer, are in `lc.txt`, all between 76.5 and 101.1. Marks, at Lc 45 or more against what they touch: the violet node 45.1 on the light page, −48.1 on the dark one, −48.8 on Void; hairlines 56.5 and −52.3; edges of controls 58.9 and −49.1. The disabled ink is a signed pair of the palette (ADR 0018), under what ARC asks of text that is read; B and C write disabled words in the secondary ink instead. In B and C the page under a dialog is a veil, which the script does not see: its contrast was not measured.

### Type, the same faces in the three

Barlow, Inter, Literata and JetBrains Mono, all under the SIL Open Font License 1.1 ("Sources"), at the sizes of ADRs 0031 and 0032. A corrects the vertical metrics of Barlow in its `@font-face` (ascent 95%, descent 25%), so that its line box closes on 1.2.

### A · A gap is a line left blank (chosen)

- **Chain**: the signed type counts in lines, and a claim is 2, 3 or 4 of them; in plain text a blank line has always said "something else begins"; so a distance is a number of lines left blank, and it says something a reader already knows. The words of its lines also give its first distance: between two lines of text there are 14.9 px of white, near half a line, and that is how far a claim stands from its proof.
- **Applications**: `A-evidence-light.png`, `A-evidence-dark.png`, `A-evidence-full-light.png`, `A-evidence-phone.png`, `A-product-light.png`, `A-product-dark.png`, `A-product-phone.png`, `A-menu-*.png`, `A-dialog-*.png`, `A-cv.png`, `A-slide-1280.png`, `A-parts-light.png`; grey bars in `A-bars-evidence.png`; Brand, cover and stylescape outside.
- **Space**: half a line ties, one says the next, two another thing, four another subject. In a window 14, 28, 56, 112 px; on A4 12, 24, 48; on a slide 27, 54, 108; on a cover 32, 64. Each is twice the one before, so twice around a group (ADR 0081) is one step up the set. It measures distances, never heights: things are not put on rows, the idea ADR 0080 left out.
- **Alignment**: one seam, a gap of half a line and not a stroke. Names and claims end on it, all that is read starts on it. Two lines in Evidence (602, 616), Brand (836, 850), A4 (338, 350) and on the slide (1125, 1152); six in Product, said before it was drawn: the rings, the seam, the settings, their words, the second column of actions.
- **The claim and its lines**: 14 px apart; the next claim stands 28 away. On a phone the claim stands over its lines by the same 14.
- **Shape**: square, since a line of text ends square; round is only what is a choice, the ring and the node. An edge of 1 px on what is pressed or typed in; 2 px for the focus, an error, a control under the pointer and what covers; dashed for what is disabled. A drawn line only between rows that are pressed and between the rows of a table.
- **What covers**: a group is whole or blank. The dialog takes the place of the list and the menu the place of the smallest group, so no word is cut; the page out of reach takes the ink of what is disabled, and `GrayText` in forced colours. No shadow, no veil.
- **Icons**: the error octagon, the ring, the node; no set. The node closes the lines of a measured claim, as a mark closes a proof.
- **Motion** (described, not seen): what covers opens its blank first, then its words; nothing slides.
- **Voice**: "Read it as a comparison between two systems on one machine, not as the speed of yours."
- **Against a step of 4 px** (`A-unit.png`): at the size of use almost nothing shows, 14 looks like 16 and 28 like 32. It adds a reason to pick, four distances instead of seven, a double at each step and the same four words in every medium; it costs the values between 28 and 56.
- **Gives**: an idea seen without its explanation (critic), one unit for type and space, and one composition that holds on a page, a tool, a CV, a slide, a cover and a phone.
- **Risk**: the quietest of the three, and the closest to the sketch of the type route; the seam falls in a different place on each page (448, 616, 850), moved by the longest claim; names that end on the seam need room at the left, and under 1,216 px they stand over their text; while a menu is open, the group it blanks leaves the page for a screen reader too.
- **Cost**: one value of line for each medium, four names, a script of about 50 lines for the claims and one as long that blanks what a cover would cut, the metrics of Barlow, and a seam placed by hand on each page.

### B · Near or far, and nothing between

- **Chain**: whoever checks a claim asks one thing of each piece on the page, does it go with this or not; a question with two answers needs two distances; a third is a "maybe" the reader has to measure.
- **Applications**: the same names with `B-`; the second wide sheet, Brand, cover and stylescape outside.
- **Space**: near 16 px and far 96 in a window, 12 and 72 on A4, 32 and 192 on a slide, 52 and 312 on a cover. One thing has no gap inside, or 8 px where a ring or a mark has to pass. Where far has no room, one drawn line stands for it. The outer margin is far from 1104 px up, near under it.
- **Alignment**: two lines in Evidence (96, 655), three in Brand (96, 436, 661), five in Product, two on A4, three on the slide.
- **The claim and its lines**: the claim closes them, on the right, 16 to 35 px from the longest. On A4 the results are rows of a table with a line each.
- **Shape**: a button is round, 22 px, since it is pressed as one thing from anywhere; a box is square, since what it holds lines up with its edges. 1 px answers, 2 px covers or is refused, dashed is disabled.
- **What covers**: an edge of 2 px and its own near around it, over whole words, with their marks left in view; under a dialog the page fades to 28% and loses its first action.
- **Icons, motion**: as A; what covers appears in place with its band, nothing passes through a middle distance.
- **Voice**: "A default is rarely wrong everywhere."
- **Against a step of 4 px** (`B-unit.png`): as a unit nothing, 16 and 96 stand on it. What it adds is what it leaves out.
- **Gives**: the most recognisable with the name covered (critic), and the rule easiest to enforce, since a wrong gap is seen by anyone.
- **Risk**: no way to say "a little less related"; pages grow, Evidence is 2,796 px; the small text is met before its claim, which wins by mass and not by order; the right third of Evidence is empty; a claim's distance changes with where its lines break.
- **Cost**: low in tokens, higher in layout: widths chosen by hand for each claim, a script of about 60 lines, a few lines that hide what a dialog would cut.

### C · The gap narrows where it matters

- **Chain**: the owner's words on the artwork, "Narrow gaps bring a ridge forward"; so a gap also ranks, and the tightest place on a page is the one to read first.
- **Applications**: the same names with `C-`; Brand, cover and stylescape outside.
- **Space**: 8 px touches, 18 ties, 40 the next thing, 89 another question, 200 another subject, each √5 times the one before; 7, 16, 36, 80 on A4; 15, 35, 77, 172 on a slide; 18, 41 on a cover. The unit is the room a line leaves in the smallest target, (44 − 28) / 2.
- **Alignment**: everything starts at the left, and the lines of each claim follow it at 8 px wherever it ends, as the lines of the artwork follow the initials. Four lines in each view of Evidence (64, 653 and where the lines of the two claims start), seven in Product, five on A4.
- **The claim and its lines**: 8 px. Compared claims stand on one band across the page, 32 to 44 from the longest line of the first.
- **Shape**: a corner is as round as the distance between the edge and what it holds, so the looser the hold the rounder: 8 on a menu, 18 on a button or a field, 40 on a dialog. An edge of 1 px, 2 for focus, error and what is held down; no line between rows.
- **What covers**: it clears its own gap, 18 px for a menu, 40 for a dialog, 8 on a phone; under a dialog the page recedes to 40%.
- **Icons, motion**: as A; what covers clears its gap, then appears.
- **Voice**: "7.34 s with monados, from the power on to the passphrase of the disk on the screen."
- **Against a step of 4 px** (`C-unit.png`): 8, 16, 40 and 88 would look the same. It adds the ratio and the meaning of each step; 32, the usual step, fails the paragraph of Literata.
- **Gives**: the comparison on one line, the tightest tie between claim and proof, the strongest Brand page and claims in the list that rise the most.
- **Risk**: the idea is not seen without its explanation (critic, before it was drawn again), and its evidence in the artwork is weak; on the band the second figure stands 33 px from the text of the first; its dialog still cuts words of a page that recedes; the ground of that page has no role yet.
- **Cost**: five values for each medium, a script of about 70 lines that sizes the claims and hangs them by their ink, and a role for the page that recedes.

## Side by side

A, B and C, left to right, on the same content, reduced: `side-evidence.png` (with its grey bars), `side-evidence-dark.png`, `side-evidence-full.png`, `side-phone.png`, `side-product.png`, `side-covers.png`, `side-forced.png`, `side-cv.png`, `side-slide.png`. The `before-*.png` sheets show what the critic judged, before the corrections.

| | A | B | C |
| --- | --- | --- | --- |
| Where a page hangs | on a seam near its middle | on the left, claims at the centre | on the left, claims at the left |
| From a claim to its lines, to the next claim | 14, 28 | 16, 96 | 8, 32 to 44 |
| Distances in the set, in a window | 4 | 2, and none | 5 |
| Lines of alignment in Evidence, in one view | 2 | 2 | 4 |
| Height of Evidence at 1440 | 2,428 | 2,796 | 2,632 |
| Corners | square | 22 or square | 8, 18, 40 |
| What a dialog does to the words under it | hides whole groups | hides whole words, keeps their marks | cuts them, and the page recedes |
| Runs of the check, with no problem at all | 6 of 17 | 13 of 17 | 7 of 17 |
| Where it is weakest | recognition | reading order, long pages | the idea without words |

What the check still reports in each route is explained in its `ROUTE.md`, sections on the check or on failures: in A mostly the signed disabled ink, 44 of 52 lines; in B and C gaps the tool reads across the artwork, a drawn line or two columns of unequal length. Every listed group holds twice its inner gap, but for the two readings of B under an open dialog on a phone, where the tool takes the hidden runs for a hole. On a phone the three come closer: in all of them the claim stands over its lines.

## Recommendation

- Ship A. Its idea is seen without its explanation, as the one of B is, and the critic saw no fault in its rule, only in where things stood; it takes its unit from the type already signed, so the system has one measure and not two; it hangs every page on one seam, in every medium.
- The lead explored C, and does not recommend it.
- Ranking: the lead A, C, B; the visual critic A, B, C, given on the versions before the corrections. C moved up for the lead since the two faults that put it last, the likeness to A and the look of any product, were drawn again; no one else judged that.
- Strongest case for B: the only one a client would recognise with the name covered, with groups no one can mistake and a rule anyone can enforce. If being remembered weighed more than reading in order, B.
- Strongest case for C: the only one that puts a comparison on one line, as a comparison wants, and the one that comes nearest to the artwork in Brand. If the tool and the brand page weighed more than the page that proves, C.

## The choice

| Question | Recommendation | Answer of the user |
| --- | --- | --- |
| Which route? | A | A · A gap is a line left blank (2026-12-24) |
| Proposal for `.ai-docs/craft.md`, "Shape and elevation": "What covers leaves no figure or word cut into another meaning: it covers a thing whole, or the page under it recedes." The fault it would have caught: finding 4, "7.34 s" cut into "7." | add it | yes, added in this run |

Three things were not in the question the user answered, and were told with the final reply: that the lead explored C, that the critic ranked the versions before the corrections, and that A and C were alike until C was drawn again.

The critic left no "To decide". For the foundations, open and not of this choice: a ground or an ink for the page under a dialog, which today borrows the disabled one, and the seam at widths between 390 and 1440 px.

## Independent critique

- Level: normal, because the routes explore and the user chooses.
- Critic: `.claude/agents/critic-visivo.md`.
- Count: 23 findings: 23 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 325,391 tokens, 183 minutes by the clock, with a stop of the session in the middle.

### Brief

You are given the renders of three routes, A, B and C, for the space and the shape of a design system called Armorer, before the client chooses one. The client asked for "three routes of space and shape": the scale of spaces, alignment, corners, edges, and how what covers is told from what it covers. Colours, faces, text sizes, words and artwork are fixed and the same in the three; do not judge those choices, judge what each route does with them.

Find what is wrong. Each finding with evidence anyone can rerun. Then rank the three, first to last, with one line of reason each, and give the strongest case for each route you do not put first.

Work read-only, in a scratch copy of your own under `/home/andreaaazo/.claude/jobs/f1d95a91/tmp/critic/` (create it). No WebFetch, no long test, nothing written in the working tree or in the folders of the routes. No Figma.

1. FIRST LOOK, before any other file. Folder: `/home/andreaaazo/snap/chromium/common/armorer-space-routes/`. In `A/out/`, `B/out/`, `C/out/` the same names:
- `evidence-light.png`, `evidence-dark.png` (window 1440 x 900, seen at that size), `evidence-full-light.png` (the whole page), `evidence-phone.png` (390 wide, whole page)
- `brand.png` (1440 x 900, dark only), `brand-full.png`, `brand-phone.png`
- `product-light.png`, `product-dark.png` (1440 x 900: one row under the pointer, one chosen, one focused, one that cannot load), `product-phone.png`
- `menu-light.png`, `menu-dark.png`, `menu-forced-dark.png`, `menu-forced-light.png`, `menu-phone.png`, `menu-phone-dark.png`; `dialog-*.png` with the same endings
- `cv.png` (A4; 794 x 1123 at 100%, drawn at 1.5), `slide-1280.png` (seen at 1280 x 720), `cover-390.png` (a card in a feed, seen at 390 wide), `cover.png` (1200 x 630)
- `parts-light.png`, `parts-dark.png` (the parts in their states, and the set of distances), `unit.png` (the distances of the route beside a common step of 4), `stylescape.png`
- `bars-*.png`: the same pages with each line of text as a grey bar; the groups must show with no word
- `wide-1.png`, `wide-2.png`: the sketches each route came from, not to be judged as finished
Side by side, on the same content: `compare/evidence.png`, `evidence-dark.png`, `evidence-full.png`, `phone.png`, `brand.png`, `product.png`, `covers.png`, `forced.png`, `cv.png`, `slide.png`, `cover.png`, `cover-390.png` (reduced; judge details on the single renders).
Look at every one of them, then write your first look for each route: what it says, to whom, what makes it different, and the idea of the route in your own words as a stranger would say it.

2. THEN the bar, whole, in `/home/andreaaazo/Dev/monad/.claude/worktrees/space-and-shape/armorer/`: `CLAUDE.md`, `.ai-docs/crit.md`, `.ai-docs/craft.md`, `.ai-docs/agency.md`, principles 19 to 21 of `.ai-docs/principles.md`, the signed brief `.ai-docs/reports/briefs/2026-12-23-space-and-shape.md` (its idea, its principles, "Accessibility target", its success criteria 1 to 11 and "Mandatories" are the contract), `.ai-docs/topics/design.md`, and the ADRs 0032, 0079 to 0081 in `.ai-docs/decisions/`.

3. The level references, in `/home/andreaaazo/.local/share/armorer/references/`, all ending in `-2026-12-23.png`: a page that proves: `form-page-danluu` (ordinary), `form-brief-oxide-rfd` (good), `form-page-distill` (excellent); a brand composition: `form-brief-modal`, `form-brief-rsms-inter`, `type-owner-composition`; data: `form-brief-planetscale`, `form-live-govuk-table`, `type-owner-evidence`; an interface: `form-home-github`, `type-linear-app`, `form-interface-things`; what covers: `form-live-radix-playground`, `form-home-linear`, `form-cover-things` (its shadow is not taken); A4: `type-arxiv-page`, `type-boe-page`, `type-nature-page`; a slide: `type-deck-ordinary`, `type-deck-evans`, `type-deck-figma`; a cover in a feed: `type-cover-cloudflare`, `type-cover-github`, `type-cover-vercel-kernel`. They set a level, never a form to copy. One of them shows a person: judge its layout only.

4. LAST, after your first look is written: the rationale, `compare/rationale.md`, and the `ROUTE.md` of each route. Each route also has `out/check.txt`, the output of `node kit/tool.mjs check` (type, contrast, groups, distances, lines of alignment, targets, 320 px, text at 200%); you may rerun it from the folder of the routes: `node kit/tool.mjs check <A|B|C>/<page>.html [--w 390 --h 844 --theme dark --open menu|dialog]`, `node kit/tool.mjs shot <page> <your scratch>/x.png [--w --h --full --theme dark --open menu --forced --bars --scale 2]`. It checks rules, not design, and it can be wrong. The pairs of colours with their contrast are in `compare/lc.txt`. What the tool never checked: `unit`, `stylescape`, the wide sheets.

Judge each route on: the idea seen in the form without being told; groups seen before reading, in the grey bars and with the words; hierarchy at the first glance; whether the three are truly different or two are one; whether any could be the page of any other product with the name covered; the signed values of accessibility; each state told from the others; what covers told from what it covers, in light, dark and forced colours, on a phone too; the finish at 1:1 (alignment of edges, optical margins, cut words, uneven gaps, widows). Say for each finding which route it is in, its gravity, and the concrete form of its fix.

Return in the shape of your own instructions, with the ranking after the table. In English.

### Reply

Word for word; only the level of its headings is lowered.

- **Given:** the renders of A, B and C, the comparison sheets, the bar, the level references, then the rationale, the three `ROUTE.md` and the checks. **Not given:** the author's verdict or preference, a printed A4, and renders at 320 px, at 200% text or with the reader's own spacing (I only have the tool's word for those).
  - No conclusion was suggested to me.
  - I viewed the sketches, the references and some pairs only as reduced sheets.
  - The first look was formed before I opened the bar or any rationale. It is written down here for the first time.
- **Tools:** Read, Bash, WebSearch (not used), SubagentHandback. My scratch files are in `/home/andreaaazo/.claude/jobs/f1d95a91/tmp/critic/`. In the table, `R/` stands for `/home/andreaaazo/snap/chromium/common/armorer-space-routes/`.

#### First look

**A**
- It says: "here is the number, and here is what it is worth". Everything hangs on one vertical seam, names and figures ending on its left, reading starting on its right.
- To: someone who reads reports and wants to check them.
- Different because: the seam is the same on the page, tool, CV, slide and cover. Boxes are square and the list is ruled. As a stranger would say it: *"names on the left of a line, explanations on the right, blank lines between subjects"*.

**B**
- It says: "small print first, then the answer". Words are pushed to the window's edges, figures close each row at the right, and the holes are very large.
- To: someone who likes an exhibition label or an index.
- Different because: things are either stuck together or far apart, and buttons are pills while boxes are square. As a stranger would say it: *"things touch or they are miles apart"*. It is the most recognisable of the three.

**C**
- It says: "two results, side by side, calmly". The comparison sits in one band above an ordinary single column.
- To: the reader of a good product blog or a SaaS tool.
- Different because: the text almost touches the big figure. The rest (8 px corners, dimmed dialog, three columns of works) I have seen many times. As a stranger would say it: *"a tidy page with rounded corners"*. I did not see "the tightest place is the one to read first" until I read it.

#### Findings

| # | Finding | Gravity | Kind | Seen in | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 1 | **C: in forced colours the chosen run cannot be told from the hovered one.** Boot (chosen) and Audio (under the pointer) show the same empty ring, so the user cannot see which run will be compared. The primary button also becomes identical to Cancel. **Fix:** in `forced-colors`, fill the node with `CanvasText` and `forced-color-adjust: none`, and give the first action a 2 px edge, as A and B do. | blocking | execution | `C/out/menu-forced-dark.png`, `menu-forced-light.png`, rings at x 73, y 223 and 322; `dialog-forced-*.png`, "Add the run" and "Cancel" | 30 × 30 crops at +58+208 and +58+307 differ by **0 bytes** in both themes; in A and B the same pair differs by 1,014. `grep -c forced C/route.css C/product.html` gives 0 and 0. Rendered again with `tool.mjs shot --forced`. | measured | a forced-colours render where the two rings differ |
| 2 | **B: the focus ring touches its error text and is cut in forced colours.** With no gap between field and error, the ring's lower edge sits on the error's line box. In forced colours its lower side turns from 2 px to about 1 px from "No run" rightwards. The brief says the ring "is never cut and never touches a neighbour". **Fix:** put 8 px, or B's near of 16, between field and error, and at least 6 px between label and field. This also corrects "no gap: one thing" for anything that takes a ring. | blocking | execution | `B/out/dialog-forced-light.png` and `dialog-light.png`, about x 948 to 1412, y 224 to 290 | crop 300 × 130 at +940+205, at 300%: the ring thins at x 980, and the error icon starts about 1 px under it. The cause, the text's backplate, is inferred. | seen | a 1:1 crop with the ring whole and at least 2 px clear |
| 3 | **B: the dialog does not look as if it covers anything.** It covers whole groups in the settings column, so no trace shows beneath it, and the page around stays at full strength. It reads as a form that was always there. Two full-strength primaries, "Add the run" and "Compare the run", show at once. It opens at the top right, while its button is at the bottom left, over 900 px away. Criterion 7 asks a critic to name what is on top; without the file name I would not have. **Fix:** let the page recede under a dialog, as C does, with an edge or outline that survives forced colours, and open it over the list it adds to. | important | composition | `B/out/dialog-light.png`, `-dark`, `-forced-*`; `bars-dialog.png`, middle; `dialog-phone.png`, where it looks like the next block of the page | B's CSS: `.dialog::backdrop { background: none }`, `inset: 8.75rem var(--near) auto auto`. Ground of the box against the page: APCA 0.0 in both themes, so only a 2 px edge says it. B's `ROUTE.md` lists the same risk. | seen | an empty-context reader of the light render who says "dialog over a page" |
| 4 | **A: the dialog cuts the page into false fragments, and the page stays live.** Left of it one reads "Audic", "Boo", "Disks" cut, and **"7."**, a result with its digits missing. "Compare the run" stays as strong as "Add the run". The menu leaves a stray "ds." at its right and cuts the red error to "was not fo". The band stops contact but makes debris. **Fix:** recede the page under the dialog; align the dialog's outer band to the list's left edge (420), so rows are covered whole; right-align the menu to the last button, or open it where it covers whole lines. | important | composition | `A/out/dialog-light.png`, x 420 to 532; `A/out/menu-light.png`, x 1300, y 727 and x 929, y 661 | read at 1:1; `A/ROUTE.md` section 6: "No shadow, no veil" | seen | a render where no figure or word is left partial |
| 5 | **C is the most interchangeable of the three.** The Brand page ends in a hero and three columns of features, the layout `.ai-docs/crit.md` lists as a default. The tool has 8 px corners inside a 16 px panel and a centred dialog on a dimmed page. Cover the name and it is any current product. Its corner rule is sound geometry, but it leads to the look 16 of 18 systems already have. **Fix:** put the three works under the opening's own logic, each name beside its lines at 8, on 64. Then give the corner a visible consequence, or drop it. | important | concept | `C/out/brand-full.png`, bottom; `C/out/product-light.png`; `C/out/dialog-light.png` | beside `form-home-linear` and `form-live-radix-playground`: same corners, same grouping. The count of 16 of 18 is from the brief. | seen | a stranger naming Monad, or the idea, from `C/out/product-light.png` with "Monad" covered |
| 6 | **A and C are partly one route.** On the case study both hang the claim to the left of an axis, start all reading on it, and hang the menu there. Their CVs open with the same split name and the same column. C differs by putting the pair side by side, in Brand and in its corners. `C/ROUTE.md` says it was changed "after the other routes were seen: two routes had the same opening". `.ai-docs/agency.md` asks that routes be explored apart. **Fix:** tell the client this. Then either redraw C's page and CV from its own form (claims start together, lines follow each) or present two and a half routes honestly. | important | concept | `compare/evidence-full.png`, `compare/cv.png`, A and C | central line 588 in A, 391 in C; CV axis 350 in A, 235 in C (`out/check.txt`); `C/ROUTE.md`, "What fell" | seen | grey bars of the two CVs that a stranger tells apart by idea |
| 7 | **C breaks "few lines of alignment" where it claims most freedom.** On the slide five lines fall in one view, over the limit of four, and three hold a single thing. In Brand the two proofs start at 683 and 846, and the menu at 856, a miss of 10 px. On the slide the command starts at 471 against the lines at 474, and "Monad" sits 14 px lower than the date beside it. **Fix:** hang both proofs on the longer claim's line, 846, and put the menu and slide foot on that line and a shared baseline. | important | composition | `C/out/slide-1280.png`, x 471 and 474, y 610 to 664; `C/out/brand.png`, x 846 and 856 | `C/out/check.txt`: slide lines 80, 88, 476, 706, 711, "most in one view: 5". Ink measured: command from x 471, lines from 474; date ends at y 650, "Monad" at 664. | measured | the brief's count excluding these starts |
| 8 | **B: the eye reads the proof before the claim, and sections in the wrong order.** On the case study small text comes before the figure in each row, and "What this does not say" stands left of "What was measured", though the page's own order is the reverse. The thesis is level with "15 s", as if it were its heading. **Fix:** swap the two sections, move the thesis under both claims, or give the left column to one voice only. | important | composition | `B/out/evidence-light.png`, y 333 to 720 | `grep '<h2' B/evidence.html`: "What was measured" comes first, and `evidence-phone.png` follows it. At 1440 they stand at x 513 and 16. | measured for the order, seen for the reading | a reader who reads 7.34 s, then its lines, then the thesis |
| 9 | **C: "Add a run" is grouped with the wrong things.** It stands in the settings column under the menu, about 900 px from the start of the list it adds to and right above "Compare with". The route breaks the proposition with its own distances. The open menu also hides "Compare the run", the page's main action. **Fix:** put "Add a run" at the end of the title's line inside the list's width, or 40 under the last run; open the menu so that it leaves the primary visible. | important | composition | `C/out/product-light.png`, x 1016, y 80; `C/out/menu-light.png`, x 931 to 1279, y 537 to 731 | button at x 1016, list at 64 to 808; the primary at y 687 to 731 is fully under the menu | seen | grey bars where a critic pairs that button with the list |
| 10 | **A and C split the owner's name and prove each half with unrelated text.** "Zorzi" stands beside "Experience, education and contacts are added by the owner" in A, and beside the motto in C. In A "Zorzi" is three lines tall beside two lines, which breaks ADR 0032 (a claim is as tall as its lines). **Fix:** one line, "Andrea Zorzi", as in B, or the name as one block of two lines over one text of the same height. | important | concept | `A/out/cv.png`, `C/out/cv.png`, top | A, at 1.5 scale: "Zorzi" from y 222 to 314, its text from 224 to 277 | measured | a signed exception for names |
| 11 | **A: the same choice is built in two ways in one view.** In the list the ring stands between the name and its text; in the settings it stands before the words. On a phone the list's ring moves to the front. "Try again" stands before the error it answers. Criterion 6 asks for one job, one shape. **Fix:** put the ring at the row's start (434), keep the names ending at the seam, and put "Try again" under or after its error. | important | composition | `A/out/product-light.png`, x 564 against x 1106; `product-phone.png`, left | read at 1:1; the tool counts 9 lines in this view, the route declares 6 | seen | a user who finds the ring as fast in the middle as at the start |
| 12 | **C: the list does not scan.** Dates start at five places down the rows (183, 172, 179, 206, 212), and date and commit run together with one word space. A and B keep the date on a line. **Fix:** a column for the date, 18 between date and commit. | important | composition | `C/out/product-light.png`, rows 1 to 5 | x read at 1:1 | seen | the five dates at one x |
| 13 | **C: no visible step between hover and pressed on the second button.** **Fix:** a 2 px edge when pressed, as in B. | important | execution | `C/out/parts-light.png`, second row of buttons | `C/parts.html`, line 48: same ground for `.hover` and `.press`; both edge tokens are `#15161C` in light and `#F0EDF1` in dark (`kit/colour.css`) | measured | two different values |
| 14 | **B: 16 px of margin at 1440 and on the slide looks like a fault, not a choice.** The slide's last line ends 21 px from its lower edge at 1280, and the title starts 21 px from the top. On a projector that crops, the source and date go first. On the page the content touches both sides while its middle is empty. **Fix:** far, not near, at the edge of a slide, or at least 64 px at 1920; in a wide window a margin of its own. | important | composition | `B/out/slide-1280.png`, all four edges; `B/out/evidence-light.png` | ink from (22, 21) to (1258, 699) in 1280 × 720; A's lies between (55, 79) and (1181, 636) | measured | a projection test with nothing lost |
| 15 | **C: the CV sheet is full before the CV is in it.** Its text ends 38 px from the lower edge, and the last line is one word, "tests.". The sheet itself says experience, education and contacts are still to come. **Fix:** results as rows, as in B, which leaves 133 px, or a second sheet drawn now. A leaves 83 and is tight too. | important | composition | `C/out/cv.png`, bottom | lowest ink at 1.5 scale, in 1684: C 1627, A 1559, B 1484 | measured | the same sheet with real experience and education |
| 16 | **B: the task title presses on the first run.** Under the pointer the row's ground starts just below the "p" of "compare", so the title reads as part of Audio. Title to list is near, the same as run to run. **Fix:** far, or a drawn line, between title and list. | minor | composition | `B/out/product-light.png`, x 545, y 192 to 196 | title ink ends at y 192, ground starts at 196 | measured | none needed at rest; look at the hover |
| 17 | **B: "nothing between" is not what is drawn.** The page uses 0, 8 (marks), 16 and 96, plus a line inside the 96. As words, "two distances" is false, and a builder will ask which one a new thing takes. **Fix:** say "three answers: one thing, near, far", with the line as the fourth case. | minor | concept | `B/out/parts-light.png`, "Two distances", which lists three | `B/ROUTE.md`, "The set" | seen | none |
| 18 | **B: focus is much weaker than hover in the list.** The hovered row's ground is 840 px wide; the focused row has only a 28 px ring round its radio. **Fix:** ring the whole row, as A and C do. | minor | execution | `B/out/product-light.png`, Audio against Disks | read at 1:1 | seen | a keyboard user finding it as fast |
| 19 | **A, B and C: in forced colours a menu entry under the pointer shows nothing.** Its state is a ground alone, which the brief forbids for an edge that answers. **Fix:** a 1 px outline inside the entry. | minor | execution | the three `menu-forced-*.png` | the hovered entry looks like the rest | seen | a visible edge on it |
| 20 | **C: in the menu the focus ring touches the hovered entry.** **Fix:** 4 px between entries, or the ring inset. | minor | execution | `C/out/menu-light.png`, y 590 | 300% crop at +931+530: ring and ground meet with no space | seen | at least 2 px between them |
| 21 | **C: the phone dialog clears 57 px above and 8 below**, so the row underneath looks attached to it. **Fix:** the same band on both sides. | minor | execution | `C/out/dialog-phone.png`, y 163 to 220 and 673 to 681 | read at 200%; the cause was not found | seen | equal bands |
| 22 | **A: the page looks heavy on the left and unfinished at the right.** From 1098 to 1440 nothing happens for most of its 2,548 px, and it is 700 px longer than B. It is correct, and still close to the sketch of the type route. **Fix:** let the table and the pair of claims use the right side, or move the seam so that the page's mass is centred. | minor | composition | `A/out/evidence-full-light.png` | page heights 2548, 1848, 2867 | seen | none |
| 23 | **C: a forced break leaves "the screen." alone in the middle of the first proof**, the most read lines of the page. **Fix:** remove the break, or widen the lines. | minor | execution | `C/out/evidence-light.png`, y 393 | read at 1:1 | seen | none |

#### Ranking

1. **A.** Its idea shows with no explanation, holds in all six media, and survives forced colours. Its faults (4, 10, 11) are placements, not the rule.
2. **B.** It is the most its own, and its groups are the clearest on the slide and the CV. But a dialog that does not read as one and a reading order that runs backwards touch its core.
3. **C.** It has the best tie between claim and proof, and the best dialog. But it fails a state in forced colours, scatters its alignment, and its tool could belong to anyone.

None is ready to choose as it stands. B and C each carry a blocking fault, both small to fix. Correct 1 to 4 before the client looks.

#### Character that must survive the fixes

- **A:** the seam. Names end on it, reading starts on it, and it stays when the page changes size or medium. Keep the square boxes too.
- **B:** the violent jump between near and far, and the pill against the square. Softening 96 to 48 would kill it.
- **C:** the 8 px between a figure and its lines, and the pair on one band.

#### The strongest case for each route not first

- **B:** it is the only route a client could recognise with the name covered. In its grey bars each claim takes its own lines with no doubt: the other claim is 96 px away, against 28 in A. Its rule is the easiest to enforce, because a wrong gap is visible to anyone. Its CV is the best of the three: the name whole, results in ruled rows, the most room left. If Monad values being remembered over being smooth, choose B and pay for a new dialog and a new order on the page.
- **C:** it answers the brief's own first case best. The figure is 13 px of ink from its proof, and the rival figure 147 px away. It is the only route that puts the comparison on one line, as a comparison wants. It is the only one whose dialog is on top at first glance in light, dark and forced colours. Its corner is the only one derived from the space itself. If the tool matters more than the page, C is the most usable start.

#### Right as it is

- Groups in the grey bars: in all three each claim goes with its own lines, on the page, slide and cover.
- The list in grey bars: gaps between runs are at least twice those inside, about 15 and 43 px in A, 13 and 29 in B, 16 and 53 in C.
- A's claims: 42 px of ink between the two figures, 19 from a figure to its lines. The fault of the signed type page is solved.
- Edges: the control and cover edge passes Lc 45 against each neighbour I tested. The lowest is 47.8, on the raised ground in dark; I recomputed it with the kit's APCA.
- Text contrast: the only failure is A's disabled button (69.8 in light, 61.0 in dark), a signed pair of the palette.
- No shadow and no box to group anything, in any route.
- A in forced colours: chosen, hovered, focused and unavailable stay apart, and the first action keeps a heavier edge.
- Covers at 390: all three read. B's is the best composed, with the artwork as the gap; C's title and figure are the tightest.
- The unit: A and B say on their own sheets that it adds almost nothing to a step of 4 px, and C says so in its notes. That is honest, and criterion 8 allows it.
- Against the references: A and B reach "good" for a page that proves (`form-brief-oxide-rfd`), not "excellent" (`form-page-distill`). None reaches `type-owner-composition` in Brand; B comes nearest, by its use of emptiness.

### Verdicts

Two are blocking, thirteen important, eight minor. Each route was corrected by the one who explored it, and the lead looked at each corrected render; the critic did not see the corrected versions. The sheets `before-*.png` hold what it judged.

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted, blocking | Rerun: the two crops of 30 × 30 of C differ by 0 pixels in both themes, and `forced` is found 0 times in its styles. Corrected: in forced colours the chosen mark is filled, a row or an entry under the pointer takes an edge, the first action an edge of 2 px; the crops now differ by 178 and 180 pixels (`C-menu-forced-dark.png`, `C-dialog-forced-light.png`). | held: `.ai-docs/craft.md`, "no meaning carried by a background or a shadow alone". |
| 2 | Accepted, blocking | Seen at 1:1 in B: the lower side of the ring thins under "No run has this commit". Corrected: 8 px between label, field and error, the ring reaches 4 (`B-dialog-forced-light.png`). | held: `.ai-docs/reports/briefs/2026-12-23-space-and-shape.md`, "the ring is never cut and never touches a neighbour". |
| 3 | Accepted, important | Seen: in `before-covers.png` the dialog of B reads as a panel of the page. Corrected: it opens over the list, just above its button, the page fades and loses its first action, in forced colours too (`B-dialog-light.png`, `B-dialog-phone.png`). | held: `.ai-docs/reports/briefs/2026-12-23-space-and-shape.md`, criterion 7. |
| 4 | Accepted, important | Read at 1:1 in `before-covers.png`: "Audic", "Boo", "7.", "ds.". Corrected: a group is whole or blank, and the page out of reach takes the ink of what is disabled (`A-dialog-light.png`, `A-menu-light.png`, `A-dialog-forced-light.png`). | bar: `.ai-docs/craft.md`, "Shape and elevation": "What covers leaves no figure or word cut into another meaning: it covers a thing whole, or the page under it recedes." The case: "7.34 s" cut into "7.". |
| 5 | Accepted, important | Seen: the Brand page of C ended in three columns, and its corners were 8 and 16. Corrected: the three works are claims with their lines on 64, and the corner follows the hold, 8, 18, 40 (`C-dialog-light.png`; Brand outside the repository). | held: `.ai-docs/crit.md`, "a hero and three columns of" features. |
| 6 | Accepted, important | `C/ROUTE.md` said it. Corrected by redrawing C from its own form, with no central line: A hangs on 602 and 616, C on 64 and 653 (`side-evidence.png`, `side-cv.png`). "Exploration" says it. | held: `.claude/skills/direzione-esplora/SKILL.md`, "each excluding the ground of the others". |
| 7 | Accepted, important, with another fix | Rerun: 471 against 474 on the slide, 846 against 856 in Brand, 14 px between two baselines, five lines. The lines still follow each word, since hanging both on the longer one would part "Controlled" from its proof; the menu and the command now stand on the line of the longer claim's proof, 839 and 715, and "Monad" shares the baseline of the date (`C-slide-1280.png`). | held: `.ai-docs/reports/briefs/2026-12-23-space-and-shape.md`, criterion 4. |
| 8 | Accepted, important | Rerun: at 1440 "What was measured" stood at x 513 and "What this does not say" at 16. Corrected: one stream in the order of the document, the opening alone under both claims (`B-evidence-light.png`, `B-evidence-full-light.png`). The small text stays at the left of its claim: it is the route, and its risk. | work: a second column that reversed the order of the page. |
| 9 | Accepted, important | Seen: "Add a run" stood over the settings, and the menu hid "Compare the run". Corrected: the button stands 40 px from the title of the list, and the menu over the group that opens it, first action in sight (`C-product-light.png`, `C-menu-light.png`). | held: `.ai-docs/reports/briefs/2026-12-23-space-and-shape.md`, criterion 1. |
| 10 | Accepted, important | Seen in both CVs. Corrected: the name on one line in A, one block of four lines in C, each beside one text (`A-cv.png`, `C-cv.png`). A name takes a fixed step, so in A it need not be as tall as its text (`.ai-docs/topics/design.md`, "Direction"). | work: a name cut in two to look like two claims. |
| 11 | Accepted, important | Seen: ring at x 564 in the list, 1106 in the settings. Corrected: the ring at the start everywhere, "Try again" after its error; the tool counts 6 lines and not 9 (`A-product-light.png`, `A-product-phone.png`). | held: `.ai-docs/reports/briefs/2026-12-23-space-and-shape.md`, criterion 6. |
| 12 | Accepted, important | Seen: five starts for five dates. Corrected: every date at x 214 (`C-product-light.png`). | work: a list drawn as sentences. |
| 13 | Accepted, important | Rerun: the two edge tokens hold one value in each theme. Corrected: 2 px when held down (`C-parts-light.png`). | work: two tokens of one value, told apart by nothing else. |
| 14 | Accepted, important | Rerun: ink from 19 to 1,261 of 1,280 on the slide. Corrected: 96 px in a wide window and on three sides of the slide, 129 at its foot (`B-slide-1280.png`, `B-evidence-light.png`). The 5% behind it was read in no standard. | work: a distance of the set used where the edge of the instrument decides. |
| 15 | Accepted, important | Rerun: lowest ink at 1,629 of 1,684. Corrected: at 1,591, 62 px from the edge at 100% (`C-cv.png`). Experience and education, still to come, will ask for a second sheet in every route. | work: a sheet measured without the parts still missing. |
| 16 | Accepted, minor | Seen. The title now stands far from the list (`B-product-light.png`). | |
| 17 | Accepted, minor | The parts and the notes of B now say three answers, one thing, near and far, with the line for a far (`B-parts-light.png`). | |
| 18 | Accepted, minor | The ring goes around the whole row (`B-product-light.png`). | |
| 19 | Accepted, minor | An edge of 1 px on the entry under the pointer, in the three (`side-forced.png`). | |
| 20 | Accepted, minor | 4 px between two entries of C; in A each state is drawn 4 px inside its entry (`C-menu-light.png`, `A-menu-light.png`). | |
| 21 | Accepted, minor | The cause was a margin meant for the settings, which the form of the dialog took too. Both bands are now 8 px (`C-dialog-phone.png`). | |
| 22 | Accepted, minor | The seam moved from 588 to 616, and the table, the samples and the two sentences in Literata run to the right margin (`A-evidence-full-light.png`). | |
| 23 | Accepted, minor | The break is gone, and four lines come by themselves (`C-evidence-light.png`). | |

### Rebuttal

None: every finding was accepted.

## Sources

- Typefaces, all under the SIL Open Font License 1.1: Barlow, `jpt/barlow` at commit `dc2940e2e04ef4ec96c07e23e0f02aefbddd343b`; Literata, `googlefonts/literata` at commit `0c2761b727a1b3a7cffd313c37f0f5163dfc7a63`; Inter 4.1, `rsms/inter`; JetBrains Mono 2.304, `JetBrains/JetBrainsMono`; their licence files were read at the origin for the type routes, on 2026-12-23. The font files are not here (ADR 0028); `source/kit/fonts.sha256` holds the SHA-256 of each. To render again, place them in `source/kit/fonts/`.
- Images: the two wallpapers of the monogram and of the open field (`704:10`, `707:37`), the owner's art direction, only in Brand, the covers, the stylescapes and the second wide sheet of B. These renders and their sources stay outside the repository, in `~/.local/share/armorer/routes/2026-12-24-space-and-shape/`, with what the critic judged in `before-critique/`.
- The owner's words on the artwork (`596:3077`, `707:37`) and the compositions of level (`617:1318` and the images of `729:790`), read through the Figma MCP on 2026-12-23. `606:59`, the page Typography and the type specimens of the UI Kit were not opened (ADR 0029).
- Level references found in this run, saved outside the repository in the folder of "Level references" of `.ai-docs/topics/design.md`, read on 2026-12-23: for an interface and for what covers, two images of Things for Mac, `https://culturedcode.com/things/features/`, whose shadow is not taken; for A4, a page of the Monetary Policy Report of the Bank of England, November 2026; for a slide, one of the presentation of Figma for the second quarter of 2026. None is placed in a render.
- Icons: the error octagon, the tick, the ring and the node, drawn for these pages; no icon set.
- Content: the benchmarks of `../monados`, entry of 14 December 2026, commit `dca72a4411ff`, with the words of the type routes.
- `apca-w3` 0.1.9, as ADR 0006 pins it; to run the tool again, its npm package goes in `source/kit/apca/package/`.
- Renders and checks: `source/kit/tool.mjs`, Chromium 159 without a window, scale factor 1, the CV at 1.5; sheets by `source/compare/make.mjs`. `source/<route>/check.txt` is the output of the check on the final pages, 17 runs for each route.

Not verified: any page on paper, which criterion 9 of the brief asks the owner to print once; use by keyboard and by a screen reader, for which only the states are drawn; a real theme of high contrast, since forced colours were emulated; browsers other than Chromium 159; every motion, described and not built; the renders on the displays of the owner; the corrected versions by the critic; the contrast of a page under a veil in B and C; the 5% of the edge of a slide in B. The insight of the brief, how a technical reader ties a figure to its proof, is still assumed.
