<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Route C: the piece is the ruler

**The idea in one line.** The piece is the ruler: its left edge is zero, the longest thing measured is as wide as the piece, and everything else stops where it stops.

A piece says its own scale in one sentence, in place of an axis: "This slide is 502 litres wide."

## The chain

- Fact: a comparison is a length against a length, from zero (signed in the data brief). A piece already has both: a width, and an edge where everything starts.
- Reading: a chart placed on a piece needs an axis, a frame and a margin to say again what the piece already says.
- Form: the two things compared take one half of the piece each, from the left edge, with no margin. Each is one solid mass, cut only by its values: twelve steps, one for each bed, longest first. The claim is cut out of the mass it speaks of; the proof stands past the cut; the node stands on the mean, on the cut.
- The alternative it beat: version 2 of the wide sheet, words on the ground above and two masses on the floor. It is clean, and it is a bar chart made large: covered, the name could be anyone's.
- The comparison that decided: versions 17 and 18 side by side, win and loss. With means only (17) the greater fills its half, so on the loss the proof changes ground and the last lines fall on a mass. With every bed (18) the claim is always on the mass and the proof always on paper, in both results.

## The deciding choice, with its numbers

| | Cover | Slide | A4, first finding |
| --- | --- | --- | --- |
| Width of the piece | 478 litres, the mean of the timer | 502 litres, or 20 days: the longest bed | 502 litres; second finding, 20 days |
| Height of a mass | 315 px: half | 540 px: half, 12 beds of 45 px | 240 px, 12 beds of 20 px; second finding 120 px, beds of 10 px |
| Order | controller above, timer below, joined | the same | the same |
| Claim starts at | 56, 53 px | 96, 90 px | 40, 64 px |
| Proof starts at | 810 px (67.5% of the width) | 1296 px (67.5%) | 536 px (67.5%) |
| Node | the mean, 762 px | 1161 px, then 920 px: the mean, where the steps cross it | 480 px |

Between slides 2 and 3 the claim stays at 89.3, 90, the proof at 1296, 90 and the name at 1296, 982: 0 px of difference (`audit.txt`).

The cover holds the two means, the slide holds the 24 beds, the page holds both findings, bed by bed, and the method. A small piece holds fewer things, not smaller ones.

## The wide sheet: why each fell

1. Bars with a margin: a plain bar chart; the piece is only a background.
2. Masses joined on the floor: the runner-up. Strong, but the words live apart from what they claim.
3. The same, hung from the top: the shape is read before the claim.
4. Words between the masses: the two lengths are too far apart to compare.
5. Two halves of means, four lines: on the loss the proof goes from paper to mass.
6. The piece is the greater, the lesser lies on it: the purest, and it misleads. "4.3 days" sits on the part of the timer, and reads as its value.
7. The claim in the stretch it names: the best thought, but "4.3 days" fits there only with the proof at the minimum size and the start corner moved.
8. All on the greater: the claim about the controller stands on the mass of the timer.
9. Beds in garden order: true, but the loss breaks into loose bars and the words have no safe ground.
10. Beds sorted, words above: gave the slope of the cut to 18, and keeps the fault of 2.
11. Pair by pair: the only one that shows the pairs; no room for words, and it looks like stripes.
12. One mass only: half the comparison has no shape; the reader must be told.
13. Beds as notches on the means: noise at 1280, and beds over the mean fall off the piece.
14. Masses first, claim of four lines: the claim is large, but the proof column is thin and the shape a header.
15. Beds above and below: the faults of 4 and 9.
16. Beds sorted towards the join: a wedge that looks like one object, not two things.
17. Two halves of means, proof past the cut: kept for the cover, where there is room for two values only. On the loss its last lines lie dark on the mass.
18. Chosen for slides and page.

## Type, by medium

| | Claim | Proof and all other words | Title |
| --- | --- | --- | --- |
| Cover, 1200 | 298 px, 3 lines | 56 on 84 px: 18.2 px at 390 | none |
| Slide, 1920 | 192 px, 3 lines | 36 on 54 px: 24 px at 1280 | 54 px on the opening |
| A4 | 119 px, 4 lines; 51 px, 2 lines | 16 on 24 px (12 pt) | 24 px |
| Brand work, 2048 | none | none | the name, 54 px |

No text is at the 27 px floor of the slides: all is at the aim, 36.

## Spaces, shape, node

- One axis: 67.5% of the width, on every piece that proves and on the opening slide. Left of it the thing measured, right of it the words. A brand work has its own cut, and the name stands 80 px past it, as on the opening slide.
- Outer margin of the text 5% of the width; the masses have none. Between the proof and the lines after it, one line of space.
- Shape: square corners, no rules, no axis, no frame, no gap between the two masses. Two tones: `data-series-1` for the controller, `data-series-3` for the timer, the faintest that carries text at the sizes of use in both themes.
- Node: 44 px on slide and cover, 20 px on A4. It closes the claim by standing on the measured mean, and it is the only violet.

## Artwork and field

- Opening slide and brand work: the artwork starts at the left edge, at full height, and stops at one clean cut; the words, or the name alone, have the dark stretch. It carries no measure. The cut of the brand work falls in the dark interval after a crest, so no crest is halved by it. On the opening slide the initials are whole, and the cut crosses lit lines to their right.
- New field: the lines enter level from the left edge, rise on a stepped front that leans like the cut of the slides, take the light there, and stop in the dark. One main crest, smaller ones, quiet upper left. Worst hue 4.8 degrees; near-full violet 0.42% wide, 0.85% phone. The phone has its own front and its own crests.
- `fields.py` darkens the field after `render()`, towards Void Black only, because the tool has no way to make lines end.

## Motion, described

The pieces are still. Where a deck can move, from slide 2 to slide 3 each step slides along the left edge from its litres to its days, all in 600 ms, easing out; the node rides on the mean; the words change by a cut and never move. With less motion asked, all changes by a cut. Three stills are on the stylescape. Not seen in motion.

## Voice

- "This slide is 502 litres wide."
- "36% less water a bed when the soil decides."
- "Each step is one bed; the dot marks 304, the mean."

## What it gives

- The difference is seen before a word is read, at 390 px and across a room.
- The spread of the beds is on the slide, not only the mean: the loss looks as uneven as it is.
- A win and a loss are one construction, with the same weight.
- No legend, axis or grid to design: one sentence of scale.

## Where it is weak

1. The cover is more grey than black: the masses leave Void Black about a fifth of it. It stands out, but it looks less like the artwork than a dark cover would.
2. On the cover the controller's name and value are written on the mass of the timer; the mass above carries only "36%". The signed rule asks for them on their own shape. There is no room at 56 px.
3. On the loss, the longest step belongs to the timer (20 days). With the words covered, the controller wins by area, not by its longest step.
4. The steps are sorted within each group, so "worse in 10 of the 12 pairs" is said, not shown.
5. In the win, 800 px of mass lie between "36%" and its proof. They share first and last line, but "beside" is stretched.
6. In the dark theme the masses are light, so a dark slide is mostly pale.
7. The A4 page prints with a lot of toner, and an office printer cuts the edge that should be zero. On it the loss has a smaller claim than the win, since the page is about the win. Not printed.
8. The brand work is the most ordinary piece: half artwork, half dark. It keeps the edge and the cut, nothing more.
9. It serves one kind of claim: two quantities from zero. A trend, a share or a claim with no comparison needs another construction, not designed here.

## What it would cost to build

- A generator of the two masses from the data, with the check that every word stands wholly on one ground: the words fit because these values allow it. Lengths near 25% of the width leave no room for a claim, and need a second layout.
- One new colour role: large text cut out of a mass. `text-inverse` in light gives Lc 92.5, over the cap of 90 for large text, so the claim uses `surface-page`, which is not a text role.
- A rule for the order of the steps and for the sentence of scale, and its translation.
- For decks and pages, shapes as vectors: no fonts or effects to add.

## Notes on the content

- 502 litres and 20 days are not in the text of the kit: they are the longest beds in `data.json`.
- "When the soil decides" stands for "by what the soil measures".
- The eight hot days, the draws and the end-of-day measure are on the page only.

## Files beyond the list

`build.py` writes every page but the wide sheet from `data.json`; the pages hold the values and need no script.

## Needed and not had

- A way to make the lines of a field end, in `render()`.
- A role for large text on a mass.
- A paper print of the page, and a reader who has not seen the words.

## After the critique

The text above is the return of the explorer. These parts changed, and win over it:

- The timer is a stepped outline on the ground of the piece, and no longer a second mass: no mass touches another. Limits, source and name stand on paper.
- The claim of the win is "36% less"; on a slide 513 px part it from its proof, where they were 875.
- Cover: a claim of two lines at 178 px and the controller with its value on the mass, the timer with its value in its outline, source and name on the black under them.
- Slides and page say "Each step is one bed, longest first; the dot marks the mean".
- Points 1, 2, 5 and 6 of "Where it is weak" are smaller; 3, 4, 7, 8 and 9 stand.
