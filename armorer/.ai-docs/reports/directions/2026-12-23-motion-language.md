<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Routes for the motion language of Armorer, 2026-12-23

- Skill: `/direzione-esplora`
- Commit: ef08aae0e1dbaabfd9656ff49b47ea0ff1f16f5f

## Summary

- A · "The lines close on what changed." Three thin lines come from the margin and close their gaps on the edge of what is new. No word moves.
- B · "Every movement is four stills, each step half of the last." What moves stands at four places, 80 ms each, and is never seen in between.
- C · "The change comes first; a line stays to show where." The change is made in one frame; only the mark of its place takes time.
- The user chose A on 2026-12-24, with its lines at rest beside an open answer and round a dialog (ADR 0039).
- Level: normal: the routes explore and the user chooses; nothing of the motion is shipped.

## The brief

- `.ai-docs/reports/briefs/2026-12-23-motion-language.md`, signed on 2026-12-23. Proposition: in Monad's work, what moves is what changed. Idea: **The field holds, one line moves.** Its test: stop it anywhere, it still reads.
- Conventions of the category, from "Positioning" of the brief: of nine home pages, those with a moment to remember make their words wait for it (Linear, GitHub, Raycast) or never let it end (Stripe, Modal, Oxide); those that rest have no such moment (Cloudflare, Teenage Engineering). Seven of nine pages that prove are still after 5 s. In interfaces a panel fades and grows, most often in 200 to 300 ms (`.ai-docs/reports/research/2026-12-23-landscape-motion-design-systems.md`).
- What the routes leave: words that fade or wait, a panel that grows, a sign of life while nothing changes. What they keep: short durations, the setting of reduced motion of the system, a page that proves and stands still.
- Fixed in all three: the brief and its dose, the type and its route (ADRs 0030 to 0032), the colours (ADR 0018), the owner's artwork, one content and the same pages, `source/kit/pages/`.

Three words of the tables: a **still** is a picture that is held, with no change; a **curve** says how a change shares out its time; the **seam** is the line where two rows meet once what stood between them has gone.

## Territories

| | A | B | C |
| --- | --- | --- | --- |
| Lever | space: how the artwork is made | time: how a movement is cut | light: what remains after a change |
| Relation to what exists | extends it | departs from the category, where all is smooth | reframes the brief: not "how does it move" but "what is left to the eye that comes late" |
| Evidence | "Narrow gaps bring a ridge forward. Wider gaps let it recede into the dark" (Main, `596:3077`); a bar in the margin marks a changed passage in technical documents (XSL 1.1, 6.13.2, `fo:change-bar-begin`) | a smooth move of 28 px in 240 ms shows 14 pictures in between, none on a whole pixel (measured in Chromium 159 at 60 Hz by its explorer) | the brief: a reader looks at a change after it happened; how late was not measured |
| First line of its idea | the lines close on what changed | every movement is a few stills | the change comes first, its trace follows |
| Ground it excludes | no tone that carries the change, no steps, no trace | nothing in between two stills, no added line, no fade, no after-image | no travel, no steps, no lines that close in, no old words |

## Exploration

Each territory was explored apart: B and C by a subagent each, A by the lead before it read their returns. The wide sheets are sketches: some of their versions break the brief on purpose.

**A**, `A-wide-1.png` (14 versions of the lines on the chosen run) and `A-wide-still.png` (12 still figures); a third sheet, 8 timelines of the signature, holds the artwork and stays outside the repository. Version 6 grew, three lines that close on the edge of the run; with it version 7 of the signature, where the gaps close first and the light follows, and version 1 of the still figures, 15 gaps of a second each.

| Fell | Why |
| --- | --- |
| 1, 2, 12 · rules above and below | they touch or cross the words of the neighbours |
| 3, 4 · contours round the run | the same; kept for the dialog alone, which has empty ground round it |
| 5 · one line | the coloured left border of any product |
| 7 · more lines | too dense: a barcode |
| 8 · both margins | twice the noise for one change |
| 9, 10 · a bar that travels between runs | it passes beside runs that nobody chose |
| 11 · lines across the list | they cross words |
| 13 · a fan | decoration |
| 14 · on the node alone | a ripple |
| Signature 1 · 3, 4, 6, 8 · 5 | all happens too early · waves, one after the other · it splits the letters |

**B**, `B-wide-1.png` and `B-wide-2.png`; a third sheet, of the signature and the still media, holds the artwork and stays outside. 33 versions; 6, 15, 18, 19, 25, 29 and 33 were kept.

| Fell | Why |
| --- | --- |
| 1, 2 · smooth; smooth on a slow machine | the two controls: what the category does, and what a low frame rate looks like |
| 3, 4 · one still, two stills | it does not say where it came from; one gap has no neighbour to be shorter than |
| 5 · four stills, even gaps | it walks in and stops dead: nothing says it arrives |
| 7, 8 · held 40 ms; held longer and longer | too short to be a picture; it rests longest 4 px off, like a mistake |
| 9 · eight stills | smooth again, and worse |
| 10, 11 · from below; four sizes | it cuts across the lines of text; words at nobody's size |
| 12, 13 · the node stops on its way | it says that runs nobody chose were chosen |
| 14, 16, 17 · all cut; the run steps aside first; the whole height closes | which row moved is a guess; two stories, over 300 ms; over 28 px |
| 20, 21 · the veil in stills; the veil last | the whole page changes three times; two texts stand against each other |

After the critique the runs that are pushed go their whole way after all (finding 4): the brief allows it for what is there before and after.

**C**, `C-wide-1.png` (Product), `C-wide-2.png` (Evidence) and `C-wide-3.png` (the mark of what closed, the curve, the dialog); a fourth sheet, 11 signatures, holds the artwork and stays outside. Version 17 grew: upright for what came, level for what closed.

| Fell | Why |
| --- | --- |
| 1, 2, 3 · the place filled, outlined, the old fill kept | the highlight of any page; the focus of the keyboard; rows that did not change look chosen |
| 4, 14, 16 · the old rules kept, ruled, dashed | they strike through words |
| 5, 7, 12 · dashes, brackets, ring and line | too many marks for one change |
| 9, 10, 11 · a line round a row, the ring of the node | not seen, or it repeats the fill |
| 13, 15 · the rest dimmed, the name underlined | the whole view changes; it reads as a link |
| 6, 8 · the margin bar, the seam at 1 px | half kept: joined in 17, at the weight of the plus sign |

## Routes

### Palette, the same in the three

The colours are the signed foundations (ADR 0018); no route adds one. Every pair a route puts on a new ground, by `source/compare/pairs.mjs`; Lc is the APCA value, signed, by `apca-w3` 0.1.9. The words of the pages keep the pairs already measured in `.ai-docs/reports/directions/2026-12-23-type-language.md`.

| Pair | OKLCH | On, OKLCH | Lc | Used by |
| --- | --- | --- | --- | --- |
| line that marks, light page | `#15161C` 0.202 0.012 277.8 | `#F3F1F4` 0.961 0.004 314.8 | 96.8 | A, C; B: its edges |
| line that marks, dark page | `#F0EDF1` 0.950 0.006 317.8 | `#121319` 0.188 0.012 277.7 | −96.0 | A, C |
| line that marks, Brand | `#F0EDF1` | `#030306` 0.100 0.012 284.1 | −96.7 | A, C |
| line at rest, light page | `#7883B2` 0.619 0.072 273.9 | `#F3F1F4` | 56.5 | A; C: hairlines |
| line at rest, dark page | `#9AA3C5` 0.720 0.051 273.4 | `#121319` | −52.3 | A |
| line at rest, Brand | `#9AA3C5` | `#030306` | −53.0 | A; B, C: hairlines of the cover |
| edge of the dialog, light | `#7883B2` | `#FDFBFE` 0.990 0.004 314.8 | 62.5 | A |
| edge of the dialog, dark | `#9AA3C5` | `#1E1F26` 0.241 0.013 278.9 | −50.9 | A |
| fold of the slide and the A4 | `#4A4954` 0.410 0.018 289.7 | `#F3F1F4` | 82.3 | A |
| fold of the cover | `#9F9DA5` 0.700 0.012 297.5 | `#030306` | −49.8 | A |
| words on the dark sheet | `#FDFBFE` | `#15161C` | −104.7 | B, C |
| node on the dark sheet | `#B184FF` 0.709 0.177 298.7 | `#15161C` | −47.9 | B |
| 15 s and 7.34 s, light | `#41414C` 0.380 0.019 285.5 | `#F3F1F4` | 85.4 | A, B, C |
| 7.34 s, cover | `#DFDDE1` 0.900 0.006 308.4 | `#030306` | −86.5 | A, B, C |
| node, light page | `#B184FF` | `#F3F1F4` | 45.1 | A, B, C |
| node, dark page | `#B184FF` | `#121319` | −48.1 | A, B, C |
| node, cover | `#B184FF` | `#030306` | −48.8 | A, B, C |

Every line and mark is at Lc 45 or more at its full strength (ADR 0006). The line of C, as it goes, falls below it: at 225 and 270 ms it is at 54 and 23 in light, −31 and −8 in dark.

### Type, the same faces in the three

Barlow, Inter, Literata and JetBrains Mono, all under the SIL Open Font License 1.1 ("Sources"), in the sizes of the route of the type (ADR 0032). No route needs another face.

### A · The lines close on what changed (chosen)

- **Chain**: the artwork raises a ridge by narrowing its gaps; technical documents mark a changed passage with a bar in the margin; so a gap that narrows says "near, new", and it can say it beside the words, never through them. The lines come from the empty margin and close on the edge of what is new.
- **Stylescape**: outside the repository, `renders/A/stylescape.png`.
- **Applications**: `side-choose-light.png`, `side-choose-dark.png`, `side-fail-light.png`, `side-remove-light.png`, `side-dialog-light.png`, `side-dialog-dark.png`, `side-dialog-close-light.png`, `side-note-evidence.png`, `side-note-brand.png`, row A; `A-cover-390.png`, `A-slide-1280.png`, `A-a4.png`; at rest on a phone, `side-phone.png`. The opening is outside.
- **Tokens** (`source/A/tokens.css`):

| Token | Value | For |
| --- | --- | --- |
| `--duration-mark` | 100 ms | the lines that appear in place: Evidence and reduced motion; the veil |
| `--duration-leave` | 160 ms | the gap that closes where something left |
| `--duration-close` | 240 ms | the lines that close on what came |
| `--duration-signature` | 2600 ms | the signature alone |
| `--curve-arrive` | `cubic-bezier(.2, .7, .2, 1)` | all but the signature |
| `--curve-gather` | `cubic-bezier(.25, 0, .2, 1)` | the signature alone |

- **What each act does**: what comes is whole in its first frame, and three upright lines, 8, 17 and 28 px away, close on its left edge. What leaves is gone at once; three level lines, in the margin, close into the seam. On a list both reach the edge and are gone. Beside an open answer and round a dialog they stay, at 1, 5 and 10 px, in the colour of structure. A failure and a result mark their message alone. A choice by key is a cut.
- **Dose**: in Evidence the lines appear in place in 100 ms, with no travel; in Product they close; Brand is Product with the signature.
- **Signature**: 61 lines measured on the artwork gather over the first 70% of the time while their light grows, then the artwork takes their place.
- **Reduced motion**: beside an answer and round a dialog the lines appear in place in 100 ms; all the rest is a cut (`side-choose-reduced.png`, `side-dialog-reduced.png`).
- **Still**: 15 lines a unit apart close to 7.34; the height is the wait, to scale, and the steepest place is the fastest.
- **Shape, space, icons**: lines of 1 px; an empty margin of 28 px beside a list, 16 on a phone; the dialog has no shadow, its lines raise it; no icon beyond those of the pages.
- **Voice**: the words of the pages do not change. "Reading the run: 0 of 4 parts." "Not loaded: the file of this run was not found." "Boot is no longer in this list."
- **Gives**: one gesture in the artwork, the list, the dialog and the print; words that never move; two curves and four durations that fit DTCG 2025.10 as they are.
- **Risk**: on a phone the margin is 16 px, and the lines start 4, 8.5 and 14 px away; two contexts keep lines at rest that the signed look did not have; round a dialog, two frames may be taken for more than an edge; close parallel lines are the form most exposed to the open risk of a still field that seems to move.
- **Cost**: about 5 kB of script, three helpers: a line that passes, one that stays, a seam. The signature needs the lines of the artwork as data.

### B · Every movement is four stills, each step half of the last

- **Chain**: what moves is what changed, so each picture on the way has to be a true one; a smooth move shows pictures nobody composed; so only the composed ones are shown, and one line of text, 28 px, closes by 16, 8 and 4.
- **Stylescape**: outside the repository, `renders/B/stylescape.png`.
- **Applications**: the same sheets, row B; `B-slide-1280.png`, `B-a4.png`; the cover and the opening outside.
- **Tokens** (`source/B/tokens.css`): `--duration-still` 80 ms, `--duration-line` 240 ms, `--curve-arrives` and `--curve-leaves`, written with `linear()` so that each value is held; the signature 2100 ms, in `source/B/motion.js`.
- **What each act does**: what comes stands at 28, 12, 4 and 0 px from its place; what is pushed goes its whole way, in the same four steps; the node stays with its run. Evidence, reduced motion and keys are cuts. The signature holds the lines at 0, 4/7 and 6/7 of their way, for 1200, 600 and 300 ms, then the artwork.
- **Still**: the page is 15 s wide and cut at 7.34, with edges at the same halving steps.
- **Shape, space, icons**: a dark sheet in the still media, plain edges, no added mark in the interface.
- **Voice**: as A.
- **Gives**: every picture on the way is composed, so a screenshot, a slide and a movement are one object. The reduced version is the last picture, and loses nothing.
- **Risk**: it may read as a slow machine; a run that is pushed 148 px makes a first step of 85; on a phone the dialog has 14 px of room; the page that proves has no motion at all; the A4 takes much ink.
- **Cost**: two durations, two curves and a helper that measures before and after; and a form of token of our own, since DTCG 2025.10 has no curve that holds, with the generator that reads it.

### C · The change comes first; a line stays to show where

- **Chain**: a reader looks at a change after it happened; so the change is whole in the next frame, and what takes time is the mark of its place. Its form is on the page already: the upright and the level stroke of the plus and minus signs.
- **Stylescape**: outside the repository, `renders/C/stylescape.png`.
- **Applications**: the same sheets, row C; `C-slide-1280.png`, `C-a4.png`; the cover and the opening outside.
- **Tokens** (`source/C/tokens.css`): `--duration-answer` 140 ms, `--duration-leave` 200 ms, `--duration-trace` 300 ms, `--duration-signature` 2600 ms; `--curve-leaves` `cubic-bezier(.5, 0, .75, .5)`, `--curve-arrives` `cubic-bezier(.25, .5, .5, 1)`, `--curve-gathers` `cubic-bezier(.6, 0, .3, 1)`.
- **What each act does**: an upright line, as tall as what came, 20 px off its edge; a level line where something closed. The line is ink, 2 px, 1 px in Evidence, holds and then goes. A dialog has it outside, on the side of the button that opened it. With reduced motion the same lines, 200 ms at most.
- **Signature**: the lines gather into the monogram while their old places stay lit; those go out last.
- **Still**: a mass 7.34 tall, a hairline at 15, to scale; the lines between are equal instants of the curve, and the caption says that they are no measures.
- **Shape, space, icons**: 8 to 20 px of empty margin beside each list; the sign of the page as the only form.
- **Voice**: as A.
- **Gives**: no word, row or panel ever travels, the new state is true at once, and the page returns to the signed look with nothing added.
- **Risk**: it is quiet, 0.018% of the window at a choice; upright and level are a code nobody was asked about; 300 ms may end before a late eye.
- **Cost**: the lowest: one line with two forms, opacity alone, about 6 kB with the signature.

## Side by side

A, B and C, from top to bottom, on the same page and content; each column is the page held at a time. `side-*.png` show the corrected routes, `before-*.png` what the critic judged. The signature, the covers of B and C and the stylescapes hold the owner's artwork and are outside, in `renders/compare/`.

| | A | B | C |
| --- | --- | --- | --- |
| What moves | lines without words | the thing itself, in steps | nothing; a mark fades |
| What a late eye finds | the lines at rest, on an answer and a dialog | nothing | nothing after 300 ms |
| Evidence against Product, in a frame | in place against closing | cut against four stills | 1 px against 2 px |
| Pixels that differ from the first frame to the last, at a choice, 1440 × 900 | 0.027% | 11.2% | 0.018% |
| Durations, curves beside the signature | 3, 1 | 2, 2 | 3, 2 |
| Fits DTCG 2025.10 as it is | yes | no | yes |
| Where it is weakest | a phone, where the margin is narrow | the page that proves, and the risk of a slow machine | a reader who looks late |

- `side-choose-light.png` tells the three apart in one frame: at 0 ms A has three lines beside the new run, B a gap still open above it, C one line.
- At rest the list and the page that proves are the same in the three, pixel by pixel, in light and dark, at 1440 and 390 px (`side-phone.png`): the signed look holds until an answer or a dialog opens.
- The last frame of the signature is the same in the three, and it is the artwork.

Measured on the corrected routes: `check`, 12 acts, 0 faults with motion and with reduced motion (`source/*/check*.txt`); a choice by key starts no animation; a new act takes over the one before; 396 stills of random acts for each route, at 1440 and 390 px, with no word over another and nothing out of the screen.

## Recommendation

- Ship A. Its one gesture is the artwork's own, and it is the same in the interface, the dialog and the print; it keeps every word still, and it is the only one that would be known as Monad with the name covered.
- The lead explored A. This is a reason to weigh the recommendation with care.
- Ranking: the lead A, C, B; the visual critic A, C, B, given on the versions before the corrections.
- Strongest case for C: it obeys the proposition most literally, costs the least and adds nothing at rest. If the lines at rest of A come to weigh on the page, C is the right choice.
- Strongest case for B: it is the only one that treats every picture on the way as composed; if its beat feels deliberate at real speed, it is unlike anything among the references.

## The choice

Asked on 2026-12-24, with the three routes running in a browser at real speed.

| Question | Recommendation | Answer of the user |
| --- | --- | --- |
| Which route? | A | A · The lines |
| In A, do the three lines stay at rest beside an open answer and round a dialog? It changes the signed look, not the motion alone (finding 6) | they stay: they raise a dialog in place of a shadow, and a late eye still finds the place | they stay |
| B only: a form of token of our own for a curve that holds (finding 12), and a page that proves with no motion (finding 11) | said in the option, before the choice | closed with the choice of A |

The proposal of `.ai-docs/skills/learning.md`:

| Proposal | Where | Fault it would have caught | Answer of the user |
| --- | --- | --- | --- |
| "Every mark on a scale is a measure, or the figure says beside it that it is not; the key is true at every point of the drawing." | `.ai-docs/craft.md`, "Data" | invented values, ambiguous hairlines and a key that contradicts its drawing, one in each route (findings 13, 14 and 15) | yes; written in this run |

## Independent critique

- Level: normal: the routes explore and the user chooses.
- Critic: `.claude/agents/critic-visivo.md`.
- Count: 21 findings: 21 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 219,293 tokens, 4 minutes.
- The brief and the reply, word for word: `.ai-docs/reports/directions/2026-12-23-motion-language/critique.md`.

### Verdicts

Eighteen are important, three minor. The critic's scripts were run again before the corrections, and gave its numbers; then on the corrected routes (`source/compare/measure.txt`). The critic did not see the corrected versions.

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted, important | `source/B/motion.js`: the lines stand at 0, 4/7 and 6/7 of their way, then the artwork. 5.8% of the pixels differ from the first frame at 1260 ms; they were 0 at 630 ms, and still are, by its rule. | `held:` `.ai-docs/reports/briefs/2026-12-23-motion-language.md`, "the lines gather into the monogram". |
| 2 | Accepted, important | `source/C/signature.js`: the lines gather over the first 55% of the time. Left to the artwork: 101.7, 64.6 and 43.4% at 25, 50 and 75%; before, 30% at 13%. | `held:` the same line of the brief. |
| 3 | Accepted, important | `source/compare/measure.txt`: the node is 16 px under the top of its run at every still. | `held:` the same brief, "stop it anywhere, it still reads". |
| 4 | Accepted, important | `source/compare/measure.txt`: Disks goes 470, 431, 411, 401, the whole way in the same ratio. A run that grows starts nearer, where its neighbour would be covered: 436 for Disks when it is the one chosen. | `held:` the same brief, "from its old place to its new one". |
| 5 | Accepted, important | `side-fail-light.png`, row A: the lines close on the message, 48 px inside the run, and nothing stands beside the run. | `held:` the same brief, criterion 1. |
| 6 | Accepted in part, important | On a list the lines are gone at the end: at rest, A, B and C are the same page. Beside an answer and round a dialog they stay; asked in "The choice", and the user keeps them. | `held:` `.ai-docs/topics/design.md`, "marked once". |
| 7 | Accepted, important | `side-dialog-light.png`, row A: edge and lines in the colour of structure, the ring of "Keep it" in ink. The two contours are kept, since three lines are the idea. | `work:` a second mark drawn in the ink of the focus ring. |
| 8 | Accepted, important | `side-choose-light.png`, row C: a choice marks what came, and nothing else. A removal keeps the level line, full width: the short dash of `C-wide-3.png` fell because it was too small to find. | `held:` `.ai-docs/topics/design.md`, "marked once". |
| 9 | Accepted, important | `side-dialog-light.png`, row C: the line is outside, 20 px off, on the side of the button. | `held:` `.ai-docs/crit.md`, the swap test. |
| 10 | Accepted, important | `side-note-evidence.png` and `side-note-brand.png`, row C: 1 px against 2 px. | `held:` the brief of the motion, criterion 8. |
| 11 | Accepted, minor; no change | Said to the user in the option of B: "on the pages that prove nothing moves". | — |
| 12 | Accepted, important; no change | Said to the user in the option of B, before the choice. | `held:` the brief of the motion, "Mandatories", the tokens. |
| 13 | Accepted, important | `B-slide-1280.png`, `B-a4.png`: the middle rings are gone, plain edges stay, and the caption says that the lines between are not measured. The cover has no such line. | `bar:` `.ai-docs/craft.md`, "Data", in "The choice". |
| 14 | Accepted, important | `C-slide-1280.png`, `C-a4.png`: "The lines between are not measured." | `bar:` the same line. |
| 15 | Accepted, important | `A-slide-1280.png`, `A-a4.png`: "The height is the wait, to scale", and nothing is counted. | `bar:` the same line. |
| 16 | Accepted, minor | `A-slide-1280.png`, `A-a4.png`: the node after the "s". | — |
| 17 | Accepted, important, in part a weakness of the route | `source/compare/measure.txt`: at 390 px the lines start 4, 8.5 and 14 px from the edge; before, they closed by 3 to 4 px. It stays in the risks of A. | `work:` a movement that lives in the margin, on a view with little margin. |
| 18 | Accepted, important | The frame at 10% differs from the first in 3.1% of the pixels; the artwork comes in from 70%, when the drawn lines are home. Left to the artwork: 91.1, 63.4 and 47.8% at 25, 50 and 75%. | `work:` lines and picture mixed before the lines had arrived. |
| 19 | Accepted, important | `source/kit/build-field.py`: the field built again, with the light of the still parts of each line up to its joints; the last frame differs from the artwork in 0 pixels. At full size a faint joint can still be seen between the two letters. | `work:` a clean picture of the field does not exist in the artwork, and has to be made. |
| 20 | Accepted, important | The cover of B shows four states of the lines of the Z, 0, 4/7, 6/7 and home, from right to left. | `held:` `.ai-docs/crit.md`, "at the size of use". |
| 21 | Accepted, minor | `C-a4.png`: a scale of 43 px a second, from 52; the node 15 px further from the words. | — |

### Rebuttal

None: no finding was rejected.

## Sources

- Personal Brand → Main, read through the Figma MCP on 2026-12-23: Visual Alignment `596:3077`, the wallpapers `704:10` and `707:37`, the motion reference `618:1356`. The page Typography and the type specimens of the UI Kit were not opened (ADR 0029).
- Images: the two wallpapers, the owner's artwork, only in the opening, the covers of B and C, the stylescapes and one wide sheet of each route. Those renders, the lines measured on the artwork and a page that runs the three routes are in `~/.local/share/armorer/routes/2026-12-23-motion-language/` (the user decided).
- W3C, "Extensible Stylesheet Language (XSL) Version 1.1", 6.13.2, `fo:change-bar-begin`, `https://www.w3.org/TR/xsl11/`, read on 2026-12-23.
- Design Tokens Community Group, Format module 2025.10, the types `duration`, `cubicBezier` and `transition`, by `.ai-docs/reports/research/2026-12-23-landscape-motion-design-systems.md`.
- References of level, never placed in a render, in `~/.local/share/armorer/references/`, seen on 2026-12-23: `motion-home-arc`, the site of Arc, words and mark whole from the first frame while the signatures of its makers write themselves in about 3 s; `motion-panel-vaul`, the drawer of Vaul, whole and opaque in every frame but from a screen away; those of `.ai-docs/topics/design/motion.md`. No excellent change in an interface was found.
- Typefaces, all under the SIL Open Font License 1.1: Barlow, Inter 4.1, Literata and JetBrains Mono 2.304, at the versions and origins of `.ai-docs/reports/directions/2026-12-23-type-language.md`. Their files are not here (ADR 0028); `source/kit/fonts.sha256` holds their SHA-256.
- Icons: the plus, the minus, the ring, the node and the error octagon of the pages of the type; no icon set.
- Content: the benchmarks of `../monados`, `task bench:boot`, 14 December 2026, commit `dca72a4411ff`, and the runs of the list with the commits they name.
- `apca-w3` 0.1.9, as ADR 0006 pins it.
- Renders and checks: `source/make.sh` with `source/kit/tool.mjs`, playwright-core 1.66.1 and Chromium 159 without a window, scale factor 1; the images here are reduced to 256 colours. To run it again, the fonts go in `source/kit/fonts/`, the artwork and its lines in `source/kit/artwork/`, the npm package of APCA in `source/kit/apca/package/`, and `PLAYWRIGHT` names the folder of playwright-core. Run again so before this report: the same images, but for at most 28 pixels of a still medium, by one level of 255, and three frames of the failure in B, whose place depends on the instant the failure arrives.

Not verified: how any route feels at real speed, which the lead and the critic saw in held frames only, and which is criterion 11, the owner's look on a computer and on a phone; whether the user watched them at real speed before the choice, on a computer or a phone; a screen above 60 Hz; browsers other than Chromium 159; forced colours; text at 200%; whether the lines of A at rest seem to move; what readers understand, since no one was asked.
