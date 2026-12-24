<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Routes for the composition of covers, decks, A4 pages and brand works, 2026-12-23

- Skill: `/direzione-esplora`
- Commit: 4a5eb6492668af9e13fa57e27d0fdae2bee4eb34

## Summary

- A · "One line runs through every piece: it is what you have today, and we are drawn against it." A hairline from edge to edge is the system Monad is compared with.
- B · "The label never comes off." A line runs from the violet node to the gap behind the number, and grows thick along it.
- C · "The piece is the ruler." The left edge is zero, and the longest thing measured is as wide as the piece.
- The user chose B on 2026-12-23 (ADR 0063).
- Level: normal: the routes explore and the user chooses; nothing of the composition is shipped.

## The brief

- `.ai-docs/reports/briefs/2026-12-23-composition-of-media.md`, signed on 2026-12-23. Proposition: a person who meets one piece of Monad's work knows what it claims, and how far it holds. Idea: **Every cut keeps the crest.**
- Conventions of the category, from "Positioning" of the brief: a cover names its subject and leaves its result unexplained; a deck states a finding or shows its proof, seldom both on one slide; the text of a proof is about 6 to 13 px at the size of use; none of the seven good pieces seen gives the finding, the measure and the sample with a proof at reading size.
- What the routes leave: the cover as a door, the small proof, the limits kept elsewhere. What they keep: one claim at the start corner, a shape from zero, one address.
- Fixed in all three: the signed colours (ADR 0007, ADR 0018), the four faces (ADR 0029), a claim as tall as the lines that prove it (ADR 0032), the sizes of the brief, proof or artwork and never both (ADR 0062), and the same facts.
- Every fact on the renders is invented: a controller that waters a garden by what the soil measures, against a timer (the user decided). The pieces say "Sample: invented data", but for some versions of the wide sheets and the stills of motion.

Terms. A *piece* is one cover, slide, A4 page or brand work. The *tie* is the line of route B from the node to the shape. The *axis* is the start edge of the proof. A *mass* is a solid area of one ink. *Near-full violet* is a pixel within ΔEOK 0.08 of Signal Violet. *Void* is Void Black, the ground of Brand.

## Territories

| | A | B | C |
| --- | --- | --- | --- |
| Lever | how the brand already draws: ruled in blue, written in ink, marked once (ADR 0007) | how a thing that travels alone keeps its label | the piece itself: its edge and its width |
| Relation to what exists | extends it: the hairline gets a meaning | departs from it: the claim is attached to its shape | reframes the brief: not "what goes on the piece" but "what the piece measures" |
| Truth it starts from | a number is judged only against what a person already has: reasoned, on no source | a cover, a slide and a page are met alone (the brief, assumed there); the label is an analogy, on no source | a comparison is a length against a length, from zero (a rule given to all three in `source/kit/KIT.md`) |
| Ground it excludes | no line that joins words to a shape, no shape to the edges | no line across the piece, no shape to the edges | no line, no axis, no frame, no margin around the shape |

## Exploration

A was explored by the lead, before reading the other two; B and C by a subagent each. The wide sheets are sketches, not audited; each `source/<route>/RETURN.md` says why every version fell.

**A**, `A-wide-1.png`, 15 versions of where the line stands. Version 14 grew, each bed beside its neighbour, with the high line of 15.

| Fell | Why |
| --- | --- |
| 1, 2 · a horizon | the line only parts words from shape, so any brand could own it |
| 5 · one block | hides the 12 beds |
| 7 · a line that steps down | reads as a chart of time |
| 8 · hanging differences | have no zero |
| 11, 12, 13 · standing line, broken line, claim on the right | cannot run on from slide to slide; loses the idea; leaves the start corner |

**B**, `B-wide-1.png`, 16 ways a label holds to its thing, at 390 px, and `B-wide-2.png`, 5 ways to draw a pair of beds. Version 12, tied, grew; the timer is an outline, and the controller fills it.

| Fell | Why |
| --- | --- |
| 7 · pin | the strongest rival: its line aligns, and says nothing |
| 11 · corner | version 12 without its line: it shows what the line adds |
| 4, 5, 14 · plate, title block, tag | boxes and pastiche, against "size and space over boxes" |
| 1, 13, 15 · claim second or under the thing | the claim is met after its proof, or over its lines, against ADR 0032 |
| 16 · tied to the floor | the line reaches the floor, and measures nothing |

**C**, `C-wide-1.png`, 18 versions, each on the better and on the worse result. Version 18 grew: every bed a step, longest first.

| Fell | Why |
| --- | --- |
| 1 · bars with a margin | the piece is only a background |
| 2 · masses on the floor | the runner-up: the words live apart from what they claim |
| 6 · the piece is the greater | the purest, and it misleads on the worse result |
| 9, 11 · beds in order, pair by pair | loose bars, and no place for the words |
| 17 · means alone | on the worse result the proof changes ground |

## Routes

### Palette, the same in the three

Signed roles only. Every text pair of the nine final pages of each route, by `source/compare/pairs.sh`; Lc is the APCA value, signed, by `apca-w3` 0.1.9 (`source/compare/lc.txt` adds the sizes and faces). `kit/tool.mjs audit` checks each text at its size and weight by the table of ARC Gold.

| Text, OKLCH | On, OKLCH | Lc | Used by |
| --- | --- | --- | --- |
| `#D2D0D5` 0.861 0.007 304.2 | dark page `#121319` 0.188 0.012 277.7 | −77.9 | B, C: secondary |
| `#121319` | mass, dark `#D2D0D5` | 78.3 | C: claim and name on the mass |
| `#D2D0D5` | Void `#030306` 0.100 0.012 284.1 | −78.5 | B, C: secondary |
| `#030306` | mass, cover `#D2D0D5` | 79.2 | C: claim on the cover |
| `#41414C` 0.380 0.019 285.5 | light page `#F3F1F4` 0.961 0.004 314.8 | 85.4 | A, B, C: above 36 px, and secondary |
| `#DFDDE1` 0.900 0.006 308.4 | dark page `#121319` | −85.8 | A, B: above 36 px |
| `#F3F1F4` | mass, light `#4A4954` 0.410 0.018 289.7 | −86.0 | C: claim on the mass |
| `#DFDDE1` | Void `#030306` | −86.5 | A, B: above 36 px |
| `#FDFBFE` 0.990 0.004 314.8 | mass, light `#4A4954` | −92.5 | C: name on the mass |
| `#F0EDF1` 0.950 0.006 317.8 | dark page `#121319` | −96.0 | A, B, C: text |
| `#F0EDF1` | Void `#030306` | −96.7 | A, B, C: text |
| `#15161C` 0.202 0.012 277.8 | light page `#F3F1F4` | 96.8 | A, B, C: text |
| `#15161C` | raised `#FDFBFE` | 102.8 | A: a still of its motion |

Marks, at Lc 45 or more against what they touch: the wide bars of A, the outline of B and the shapes of C 82.3 in light, −77.9 in dark, −78.5 on Void; the solid of B 82.3, −49.1 and −49.8; the slim bars of A 61.7, −59.3 and −60.0; hairlines and the tie 56.5 in light, −52.3 in dark; the node 45.1 on the light page, −48.1 on the dark one, −48.8 on Void.

### Type, the same faces in the three

Barlow, Inter, Literata and JetBrains Mono, all under the SIL Open Font License 1.1 ("Sources"). Smallest text at the size of use, in all three: cover 18.2 px at 390, slide 24 px at 1280, A4 16 CSS px (12 pt).

### A · One line runs through every piece

- **Chain**: a person judges a number only against what they already have; so what they have today is the one thing that never moves, and what Monad made is drawn from the same zero, under it or over it.
- **Stylescape**: `A-stylescape.png`.
- **Applications**: `A-cover-390.png`, `A-slide-2.png`, `A-slide-3.png`, both `-dark`, `A-page.png`, `A-field-wide.png`, `A-field-phone.png`; the opening slide and the brand work outside.
- **Type**: claims in Barlow 500 at 158 px on the cover, 269 on the slide, 120 on A4.
- **Shape, space, icons**: 12 pairs from zero, the controller wide and the timer slim; the line at 600 of 1080 on every slide, so slides side by side join; no icon.
- **Motion** (stills only): the line is drawn first, then the beds, then the claim; with less motion asked, all at once.
- **Voice**: "The line is what you have today. We draw ourselves against it, over or under."
- **Gives**: the worse result as plain as the better one, on one line; the most air; the lowest cost.
- **Risk**: a large number over bars with a line is a common chart (finding A1): the swap test at the next crit would settle it. On an opening or a brand work the line says nothing.
- **Cost**: one line, one shape, one grid, and a rule of scale for results that grow upwards.

### B · The label never comes off (chosen)

- **Chain**: a piece is met alone, so what travels must carry its label; a label stays when it is tied, not when it is near; so the node that closes the claim (ADR 0007, ADR 0032) becomes the knot, and one line leaves it, reaches the two measured levels and grows thick between them. The thick stretch is the difference the number speaks of.
- **Stylescape**: `B-stylescape.png`.
- **Applications**: `B-cover-390.png`, `B-slide-2.png`, `B-slide-3.png`, both `-dark`, `B-page.png`, `B-field-wide.png`, `B-field-phone.png`; the opening slide and the brand work outside.
- **The rule**: two parts. The *thing* is the claim with its shape under it, at one start edge and one width. The *label* is one column on the axis: its first line is the first line of the claim, and its last line, the name, stands on the floor of the shape. Its order never changes: what and against what, how many and how far, where it comes from, whose it is. The tie runs in the middle of the gutter.

| Canvas | Cover, 1200 | Slide, 1920 | A4, 794 |
| --- | --- | --- | --- |
| Text on its line | 56 on 70 | 36 on 54 | 16 on 24 |
| Claim, Barlow 500, over its lines | 158 px, 2 lines | 269 px, 4 lines | 85 px, 3 lines; the second finding 51 px, 2 lines |
| Margin | 56 | 108 | 48 |
| Width of the thing | 304 | 972 | 308 |
| Gutter | 112 | 72 | 32 |
| Axis of the label | 472 | 1152 | 388 |

- **Shape, space, icons**: the timer is an outline and the controller fills it, so the empty part is the water saved; names and values stand on their levels; a zero line, with a flat foot for 0 days; the gutter is two texts wide, and the groups of the label one and a half lines apart; no icon.
- **Brand work and field**: the owner's artwork whole, with the name in its quiet upper left. The new field pulls its lines to one point, then parts them round an open place.
- **Motion** (stills only): all is there from the first frame but the tie, which reaches the first level in 200 ms and the second in 160 ms; with less motion asked, it is simply there.
- **Voice**: "36% less water than a timer: 304 litres a bed, not 478." "It used less water. It also let the soil go too dry on more days." "It says nothing of other soils, nor of the harvest."
- **Gives**: the number can be checked by eye on the piece; one recognisable part made only of signed elements; one form for a win and a loss; whole, alone, on the smallest piece.
- **Risk**: the cover is full, and its claim is only 2.8 times its text; the tie needs two levels, so a trend, a share or a single count has no form yet; the opening slide and the brand work have no tie; the axis is at 0.39, 0.60 and 0.49 of the width.
- **Cost**: one component with four slots and three sizes (42 lines of CSS here), the tie as part of the chart, a check that it ends on the values of the data, and a form still to design for other claims.

### C · The piece is the ruler

- **Chain**: a chart on a piece needs an axis, a frame and a margin to say again what the piece already says; so the piece is the scale, in one sentence: "This slide is 502 litres wide."
- **Stylescape**: `C-stylescape.png`.
- **Applications**: `C-cover-390.png`, `C-slide-2.png`, `C-slide-3.png`, both `-dark`, `C-page.png`, `C-field-wide.png`, `C-field-phone.png`; the opening slide and the brand work outside.
- **Type**: claims in Barlow 500 at 178 px on the cover, 192 on the slide, 85 and 51 on A4.
- **Shape, space, icons**: the controller a solid mass with one step for each bed, longest first; the timer a stepped outline; the claim cut out of the mass, the proof past the cut at 67.5% of the width, the node on the mean; no icon.
- **Motion** (stills only): each step slides from its litres to its days in 600 ms, and the words change by a cut.
- **Voice**: "This slide is 502 litres wide." "36% less water a bed when the soil decides."
- **Gives**: the difference is seen before a word is read, across a room; every bed is on the slide.
- **Risk**: 513 px part the claim from its proof on a slide; sorted steps break the pairs; most office printers cut the edge that is the zero; large text on a mass has no signed role.
- **Cost**: a generator that keeps each word on one ground, a second layout for lengths that leave no room, one new colour role, and a sentence of scale to translate.

## Side by side

`side-cover-390.png`, `side-slide-2.png`, `side-slide-3.png`, `side-page.png`: A, B and C, left to right, on the same facts. `before-A.png`, `before-B.png` and `before-C.png` show the cover, the two slides that prove and the page as the critic judged them.

| | A | B | C |
| --- | --- | --- | --- |
| What joins claim and shape | nothing: they share a slide | a line, from the node to the difference | the claim lies in the shape |
| Claim over text: cover, slide | 2.8, 7.5 | 2.8, 7.5 | 3.2, 5.3 |
| From the claim to its proof, slide | 103 px | 72 px, the gutter | 513 px |
| Dark ink of the A4 page | 8% | 9% | 21% |
| Near-full violet of the new field, wide and phone | 0.23%, 0.00% | 0.79%, 0.71% | 0.42%, 0.85% |
| Where it is weakest | the swap test | the cover, and claims without two levels | paper, and the claim far from its proof |

The three differ by construction on a slide and on a page. On the cover A and B come closest: a claim of the same size, with its lines beside it.

All 27 audits pass (`audit.txt` of each route: cover, three slides, two in dark, page, brand, stylescape). On slides 2 and 3 the claim, the axis of the proof, the shape and the name start at the same place in each route, with 0 px of difference; in B their whole boxes are the same. The hue of every coloured pixel of the fields is within 10° of Signal Violet.

One fact of the brief does not hold here: it measured near-full violet on the owner's Monogram at 0.93%, in a render 2000 px wide. On the original at 2048 px it is 1.08%, and 0.66% on Open field. The limit of 1% of criterion 8 is for new fields only, so no route changes.

## Recommendation

- Ship B. It answers the proposition best: finding, comparison, sample and limits hold together on every piece that proves. Its line is the only device of the three that is both the idea and the proof, and a loss takes the same form as a win.
- The lead explored A. A subagent explored B.
- Ranking: the lead B, C, A, written before the critic replied; the visual critic B, C, A, on the versions before the corrections.
- Strongest case for C: technical readers meet these pieces in a scroll or in a room, and C alone shows the difference before a word is read. "This slide is 502 litres wide" is the sentence one remembers.
- Strongest case for A: the lowest cost and the most air, and slides that join into one line, where a loss sits as plainly as a win.

## The choice

| Question | Recommendation | Answer of the user, 2026-12-23 |
| --- | --- | --- |
| Which route? | B | B · The label never comes off |
| Must the A4 page draw the worse finding too? The brief says "one shape for each finding" in a table, and "a finding, its shape and its method" in its deliverable | both | Both, drawn. The page of B was drawn again after the choice |
| Which new field is approved? | the one of B | The one of B, `B-field-wide.png` and `B-field-phone.png`. The question asked the owner to look well at the phone one, which has stacked lines with a rise in the middle |
| Proposal, a line of `/direzione-esplora`: "Each route proves its idea on its smallest piece first: an idea that the smallest piece loses is not grown." It would have caught C2 and B2 | add it | Added |
| Proposal, a line of the same skill: "Before a route grows, its pieces stand beside pieces of three other brands, with a grey box over every word: a route nobody can pick out goes back to its wide sheet." It would have caught A1, whose class came back after finding 3 of the routes of the colour | add it | Added |

What B still needs before a system is built on it, for `/sistema-progetta`:

1. A form for claims without two levels: a trend, a share, a single count.
2. The hard cases, rendered: a tiny difference, where the two names collide; long names; a claim wider than "36% less".
3. What holds the opening slide to the rest, since it has no tie.
4. A fair test with the words under boxes, beside three other brands: criterion 11 is not proven.
5. The page printed by the owner (criterion 13), and the reading order of its PDF.

## Independent critique

- Level: normal: the routes explore and the user chooses.
- Critic: `.claude/agents/critic-visivo.md`.
- Count: 23 findings: 21 accepted, 1 rejected, 1 to decide; 0 withdrawn after the rebuttal. Cost: 209,055 tokens, 4 minutes.

Brief and reply are word for word, but for the home folder, written `~`, and the level of their headings. The folders they name were the scratch copy: `critic/c.mjs` and `critic/m.py` are now `source/compare/critic-pairs.mjs` and `source/compare/critic-shares.py`.

### Brief

Three routes for the composition of covers, slides, A4 pages and brand works of Monad, a studio whose design system is called Armorer. One of them will be chosen by the owner. Find what is wrong with each. Each finding with evidence anyone can rerun. Do they do what the brief asked, no less and no more? Then rank the three.

ORDER MATTERS. Follow it.

Step 1, before you open anything else. Look at these three sheets, whose words are blurred on purpose. Each holds twelve pieces in four columns and three rows; some belong to one family, the others are pieces of other brands. For each sheet, write which cells (row, column) are one family, and what in the form tells you so, words and content aside:
- `~/snap/chromium/common/armorer-composition-routes/compare/blind/sheet-1.png`
- `~/snap/chromium/common/armorer-composition-routes/compare/blind/sheet-2.png`
- `~/snap/chromium/common/armorer-composition-routes/compare/blind/sheet-3.png`

Step 2. Look at the renders. Folder: `~/snap/chromium/common/armorer-composition-routes/`, one folder a route: `A/out/`, `B/out/`, `C/out/`. The files have the same names in each:
- `cover-390.png`: a cover at its size of use, 390 px wide, in a feed (`cover.png` is its canvas, 1200 x 630). Dark.
- `slide-1.png`, `slide-2.png`, `slide-3.png`: three slides in a row, canvas 1920 x 1080, seen at 1280: an opening, the better result, the worse one. `slides-1280.png` has the three side by side at 1280 each. `slide-2-dark.png` and `slide-3-dark.png`: the same slides in the dark theme.
- `page.png`: an A4 page at 144 dpi, light, to be printed (`../page.pdf` is the file).
- `brand.png`: a wide brand work with the owner's artwork, 2048 x 1152.
- `field-wide.png` (2048 x 1152) and `field-phone.png` (780 x 1688 at scale 2, so 390 wide in use): a new field of lines.
- `stylescape.png`: the route on one board, 1920 x 1080.
The three routes side by side, same content and size: `compare/side-*.png`.

Step 3. Write your first look for each route: three lines, what it says, to whom, what makes it different. Before you read any word of the bar or of the rationale, also write: with the words of slides 2 and 3 covered, does the shape alone say which of the two systems did better, on each slide?

Step 4. Read the bar, whole. In `~/Dev/monad/.claude/worktrees/level-references/armorer/`:
- `CLAUDE.md`
- `.ai-docs/crit.md`, `.ai-docs/craft.md`, `.ai-docs/agency.md`
- principles 19 to 21 of `.ai-docs/principles.md`
- the signed brief, `.ai-docs/reports/briefs/2026-12-23-composition-of-media.md`: judge each of its success criteria that can be judged today, for each route, by its number
- `.ai-docs/topics/design.md`, and in `.ai-docs/decisions/` the ADRs 0018, 0028 to 0032 and 0062, which are choices of the owner and not to be reopened
- the level references, images: `~/.local/share/armorer/references/` with `type-cover-vercel-kernel-2026-12-23.png`, `type-deck-figma-2026-12-23.png`, `type-deck-appleton-2026-12-23.png`, `type-nature-page-2026-12-23.png`, `oxide-home-2026-12-23.png`. They set a level; no route should copy a form of them.

Step 5. Only now the rationale: `~/snap/chromium/common/armorer-composition-routes/compare/rationale.md`, and the three files it names. The sources of the pages are in the same folders. The rules given to all three routes are in `kit/KIT.md`; the invented data are in `kit/data.json`, and every figure on a piece can be checked against them.

What to return, besides the shape of your own instructions:
- the answer to step 1, with the cells, as you wrote it before step 2;
- the findings of each route, each with its route, its render and place, its gravity by `crit.md`, its evidence, and a concrete fix;
- a table of the brief's criteria by route: met, not met, or cannot be judged today;
- whether any form is a copy or a near copy of a known work or of a level reference;
- the three routes ranked, with the reason, and the strongest case for each of the two that did not come first;
- what the first route would still need before a system is built on it.

Rules: read only; change no file of the repository nor of the route folders; compose in a scratch copy of your own under `~/snap/chromium/common/armorer-composition-routes/critic/`. No `WebFetch`. No command longer than one minute. Never raise your privileges. No commit, no push. Use they/them for any person. The content is invented on purpose and marked so: that is no finding. Artwork by the owner is given: judge how it is used, not the artwork.

### Reply

- **Given:** three blind sheets, all named renders of A, B and C, the bar, the brief, the ADRs you listed, five level references, the kit, the data, the rationale and the three `RETURN.md` files. **Not given:** a printed page, a person who has not seen the content, or signed foundations for space, data and type. No verdict or expected conclusion was in the brief.
- **Order kept:** step 1 and the first look were written before I opened any later file. I wrote the findings after reading the `RETURN.md` files. B and C list some of these weaknesses themselves, and I mark those "(author agrees)".
- **Tools:** Read, Bash, WebSearch (not used), SubagentHandback.
- **Files:** my scratch files are in `~/snap/chromium/common/armorer-composition-routes/critic/`. Running `kit/tool.mjs parts` also left a browser profile outside it, `~/snap/chromium/common/type-tool-5CEaYl`. Two more `type-tool-*` folders sit beside it; I cannot say whose they are, and I removed none. The repository is clean by `git status --short`.

**Verdict: B, then C, then A.** B is "ready with fixes". C is "revise": it has one blocking finding, cheap to fix. A is "ready with fixes", but the most interchangeable. No route's brand work reaches the excellent level.

#### Step 1, the blind sheets (written before step 2)

| Sheet | Certain family | Weak member | What in the form says so |
| --- | --- | --- | --- |
| 1 | (1,2), (2,2), (2,3), (3,3) | (1,4), by violet on black only | Heavy numeral top left, small violet dot at its baseline, text right of the dot, thin separate bars near a hairline |
| 2 | (1,2), (2,2), (2,3), (3,3) | (1,4), by its vertical split and violet | As above, plus a thin line falling from the dot into outlined and filled bars, and a right text column |
| 3 | (2,2), (2,3), (3,3) | (1,2), rectangles with no steps, dot on the edge; (1,4), a straight split only | Dark and mid-grey masses cut by a staircase edge |

**The test is weak.** The blur leaves "36%", "4.3 days" and "Monad" legible, so it is not blind to content. The family pieces also repeat the same number. To repair it, replace the words with grey boxes and give each family piece different content.

#### Step 3, first look (written before the bar)

**A**
- Says: "36% less", then a row of bars under a line. A careful chart slide.
- To: someone at a review who reads from left to right.
- Different: one line at one height through the deck, but the device is quiet.

**B**
- Says: 36% is this gap, and a line leaves the violet to measure it.
- To: an engineer who wants to see where the number comes from.
- Different: the label is attached to the shape. Closest to an instrument drawing.

**C**
- Says: two big masses, one shorter. The slide itself is the chart.
- To: a room, from the back.
- Different: the silhouette is seen before the words, but the cover drops it.

**Slides 2 and 3 with the words covered**

| Route | Slide 2 | Slide 3 |
| --- | --- | --- |
| A | Bars sit below the line: less, clear | Bars cross the line and the ticks scatter: hard to read |
| B | Fill below outline: less, clear | Mostly fill above outline, but two outlines tower over it: mixed |
| C | Dark mass shorter: clearest of the three | Dark mass larger by area, but the longest step is the other system's |

No shape alone says which system did **better**. Each says only which is **greater**, which is all that criterion 1 asks. The words must say "worse". Only A's slide 3 says it in its first line; B and C say it in a later one.

#### Findings

##### Route C

| # | Finding | Gravity | Kind | Seen in | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- | --- | --- |
| C1 | **The two compared masses touch at a contrast far below the target.** The signed target is Lc 45 for a graphical object against each adjacent colour. **Fix:** a strip of page colour, about 6 px on the slide, between the masses, so each borders only the ground. | blocking (a requirement of principle 21), cheap to fix | execution | `slide-2`, `slide-3`, both themes; `page`; `cover`: the horizontal join | `node critic/c.mjs 4A4954,7B7982 D2D0D5,B2B0B6`: Lc 18.7 light, 17.5 dark and cover | measured | the owner ruling that two parts of one drawing are not adjacent objects |
| C2 | **The cover loses the idea.** The timer's full-width mass holds five facts and reads as a footer. The controller's name and value stand on the timer's mass, while its own mass says only "36%" (author agrees). With the words covered it is a numeral on a panel. **Fix:** put "Controller 304" on its own mass and "Timer 478" on the other, a smaller claim of two lines, and a cut with steps. If it does not fit, drop the shape. | important | composition | `cover-390`, lower half | seen; `cover.html` text: "Timer: 478 litres a bed. Controller: 304." in one mass | seen | a reader who names both masses with the words covered |
| C3 | **Claim and proof are pulled apart.** 875 px lie between "36%" and its proof on slide 2, against 103 in A and 72 in B. ADR 0032 asks the claim to stand beside its lines. "36%" alone also has no direction. **Fix:** write "36% less" on the mass, and move the axis of the proof nearer. | important | composition | `slide-2`, top band | `kit/tool.mjs parts`: claim ends at 421.4, proof starts at 1296 | measured | a five-second test where "less" is caught |
| C4 | **On the win, the subject is not the largest thing.** The timer's mass covers 46% of the slide and the controller's 29%, and the timer's mass also holds the limits, the source and the signature of the controller's result. The masses are seen before the claim. **Fix:** keep limits, source and name on paper on every slide. | important | composition | `slide-2`, lower half | pixel share of `#7B7982` and `#4A4954`: 0.458 and 0.291 | measured | a cold reader who names "36%" first |
| C5 | **The loss is misleading at a glance.** Sorting each group breaks the pairs, so "worse in 10 of the 12 pairs" is said, not shown. The longest step belongs to the timer, at 20 days (author agrees). **Fix:** order both groups by pair and draw the mean of each as a cut line, or state the limit of the drawing. | important | concept | `slide-3` | `data.json`: pairs 10 and 12 are 13 against 20 and 11 against 19 | seen | a reader who recovers the pairs from the shape |
| C6 | **The cover leaves the signed ground.** The brief puts the cover on Void Black. Here 21% of the pixels are near black; A has 86% and B 85%. The dark slide is 76% light. **Fix:** darker masses, or an outline for one of them. | important | composition | `cover`, `slide-2-dark` | `python3 -I critic/m.py` | measured | the owner accepting it as a new choice |
| C7 | **The page is costly on paper.** 42% of it is dark ink, against 7% in A and 12% in B. Most office printers cannot print to the edge, and that edge is the zero of the scale (author agrees). **Fix:** start the masses at the margin on A4, with a drawn zero. | important | execution | `page` | `critic/m.py` for the ink | measured; the printer part inferred | the printed page |
| C8 | **The opening slide cuts the artwork through lit lines.** The initials are whole, but the cut slices the bright folds just right of them. **Fix:** move the cut into the dark interval, or let the art run to the right edge. | minor | composition | `slide-1`, x = 1216, y 550 to 1000 | crop `critic/cut.png` | seen | |

##### Route B

| # | Finding | Gravity | Kind | Seen in | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- | --- | --- |
| B1 | **The tie does not land on "the exact distance that the number names".** On the win the number is 36%, a ratio, while the bracket spans 174 litres, a figure written nowhere. Above the first level the line is only a leader, drawn the same as the measuring part. On the loss it does work: the gap is 4.3 days. **Fix:** make the segment between the levels heavier, with end ticks, and write the difference beside it: "174 litres less". Or change the idea's words to "the gap behind the number". | important | concept | `slide-2`, x = 1116, y 296 to 650; `cover-390` | 478 − 304 = 174; the page text has no 174 | seen | a cold reader who explains the bracket |
| B2 | **The cover is crowded, and its claim rises least.** The claim is 2.8 times the text, against 5.4 in C. "Timer 478" is wedged between claim and shape. "Controller" sits in the empty part, which is the water saved, and has no value there. Six text lines stand beside a small tube (author agrees that it is full). **Fix:** make it "36% less", take the sample line into the claim's lines, move the two names to the right of their levels as on the slide, and leave more air above the tube. | important | composition | `cover-390`, left column | `B/audit.txt`: 51.41 and 18.2 px in use | measured | |
| B3 | **The loss has unexplained marks.** Four pairs have no outline because the timer had 0 dry days. Pairs 1 and 5 show two small "feet" that look like a drawing fault. The missing outlines are explained only in the text alternative (author agrees). **Fix:** draw the zero line, give a zero its own flat mark on it, and add "no outline: 0 days". | important | execution | `slide-3`, bars 1, 3, 4, 5, 9, 11 | `data.json`: timer 0 in pairs 3, 4, 9, 11, and 1 in pairs 1 and 5 | seen | |
| B4 | **The brand work is ordinary.** Half of it is empty black with a hard vertical edge and a tiny name. Beside `oxide-home`, whose subject stands in a lit space, this reads as an image placed on a slide. **Fix:** let the artwork fill the width, as in the owner's original, with the name in its quiet upper left. | important | composition | `brand` | `critic/m.py`: 70% near black, against 46% in A; name 38 px on 2048 | seen | |
| B5 | **The label column on slides is dense.** It holds ten lines at one size before the name, and only two of them are secondary. The limits read like the method. **Fix:** cut "Each column is a pair of beds" to a label on the shape, and keep the limits as their own two lines. | minor | composition | `slide-2`, `slide-3`, right column | seen | seen | |
| B6 | **The page stretches the figure to fill the paper.** The bars run about 1,100 px for a 308 px width, and the right column is empty beside their lower third. The worse finding has no shape. **Fix:** a shorter figure for the win, and the same figure for the loss under it. | minor; see "To decide" | composition | `page`, lower half | shape from y 446 to 1612 of 1684 | seen | |
| B7 | **The node reads as a full stop.** It sits on the baseline between "less" and "95%", 20 px from the text. A has the same fault. **Fix:** place it where the tie meets the first level. | minor | composition | `slide-2` | node ends at 1132, text starts at 1152 | measured | |

##### Route A

| # | Finding | Gravity | Kind | Seen in | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- | --- | --- |
| A1 | **The idea is interchangeable.** A big number over bars with a reference line is a stock business chart. Change the name and nothing breaks, so it fails the swap test. The line does not touch the claim, the node or the proof. **Fix:** make the line do work: tie the claim to its distance from the line, and place the node at that joint. | important | concept | `slide-2`; sheet 1 | first look; beside `type-deck-figma`, which has the same skeleton | seen | a reader who picks A out of anonymous charts |
| A2 | **The fixed line makes the loss hard to read.** The line stays at y = 600, so the zero jumps from 900 to 690 and the scale changes. The neighbour ticks scatter, and two float at y 345, under the proof, like stray dashes. About 230 px below the bars are empty. **Fix:** draw the zero, keep it at one height, and tie each tick to its bar with a thin stem. | important | composition | `slide-3`, x 1580 to 1849 | bar bottoms at 900 and 690; tick pixels from y = 345 | measured | |
| A3 | **Slide 3 does not say what was measured.** "4.3 days more of dry soil in 60 days: worse." is not clean English, and "dry" has no definition. B and C both give "under 14%". Both A slides drop "sandy soil", and never say "a bed" beside the means. **Fix:** "more with the soil too dry: 9.6 days a bed, not 5.3", then "Too dry: under 14% of water". | important | execution | `slide-3`, `slide-2` | text of `A/slide-2.html` and `A/slide-3.html` | seen | |
| A4 | **The other system almost disappears.** The timer is a one-pixel line and twelve small ticks, with no mass. On the cover it is only a rule that also looks like a divider under a text line. **Fix:** give the timer a shape from zero. | important | composition | `cover-390`, `slide-2` | seen | seen | |
| A5 | **One unit is written two ways.** "478 L" on the cover and page, "478 litres" on the slides. Criterion 9 asks for 0 differences. **Fix:** "litres" everywhere. | important, trivial to fix | execution | `cover`, `page`, `slide-2` | text of the pages | seen | |
| A6 | **The cover's parts are scattered.** The address sits among the values, the sample note is bottom right and the name bottom left. The order differs from the slide. **Fix:** group the source, sample and name at the foot in the slide's order. | important | composition | `cover-390`, lower half | seen | seen | |
| A7 | **The new field is the weakest of the three.** Flat stripes, one blurred band of light, and a dome of nested lines at the foot. It has the least depth beside the owner's artwork. **Fix:** a second fold, uneven spacing, and light on the folds only. | important | composition | `field-wide`, `field-phone` | `compare/side-field-wide.png` | seen | |
| A8 | **The last tick passes the right margin.** It ends at x = 1847; the margin is at 1832. **Fix:** narrow the pitch. | minor | execution | `slide-2`, `slide-3` | pixel scan of `#7B7982` | measured | |

#### The brief's criteria

| # | A | B | C |
| --- | --- | --- | --- |
| 1 Whole, alone | not met: slide 3 leaves "dry" undefined | met; the loss is mixed with the words covered | met on slides and page; on the cover the shape reads as a footer |
| 2 Nothing shrunk | met: 18.2 px, 24 px, 16 CSS px | met | met |
| 3 Nothing half claimed | not met: slide 3, as above | met | met |
| 4 One subject | met | met | cover met; slide 2 not met, the masses come first |
| 5 The same place | slides met to 0.1 px; order from cover to slide not met | met | slides met; the cover merges parts |
| 6 Proof or artwork | met | met | met |
| 7 The cut | met | met | met |
| 8 Matter of the new field | met: 0.57% wide, 0.74% phone | met: 0.87%, 0.75% | met: 0.44%, 0.87% |
| 9 One work | not met: "L" and "litres" | met | met |
| 10 The target | text contrast and sizes pass; reading order not checked | the same | not met: C1 |
| 11 One hand | not proven | the most likely to pass, not proven | slides and page strong; cover and brand weak |
| 12 The level | not met | deck closest, with both halves on one slide; cover and brand not met | slides reach the composition half; cover and brand not met |
| 13 On paper | cannot be judged | cannot be judged | cannot be judged; at risk (C7) |
| 14 Five seconds | later | later | later |

- Criterion 8 is my own measure (OKLab, near-full violet within 0.08 of `#B184FF`). All hues lie between 293.9 and 301.2 degrees.
- Criterion 11 cannot be settled by these sheets (see step 1).

**No less and no more:** all three deliver every piece asked. Nothing extra needs cutting.

**To decide by the owner:** must the A4 page draw the worse finding too? The brief's table says "one shape for each finding", while its deliverable says "a finding, its shape and its method". C draws both; A and B draw one.

#### Copies

No form is a copy of a level reference or of a work I can name. The nearest relations, from memory and with no search made:

- **A:** close to `type-deck-figma` in skeleton (large number over a row of bars), and to a standard target-line chart.
- **B:** the bracket is the dimension line of a technical drawing. Outline and fill recall the tracked bars of `type-deck-figma`, but here the outline is data.
- **C:** one flat full-bleed mass carrying words recalls `type-deck-appleton` in kind, not in form. The steps are a sorted bar chart.
- **Fields:** none is the *Unknown Pleasures* plot. A's (wide and phone) and B's phone field come nearest, as stacked lines with a central rise. The owner should look at those two before approving.

#### Ranking

1. **B.** It answers the proposition best: claim, comparison, sample and limits hold together on every piece, and win and loss take one form. Its tie is the only device that is both the idea and the proof, built from signed parts. Its faults are local.
2. **C.** The strongest image and the only one seen across a room. It loses because the cover, the smallest piece and the one that decides the brief, does not carry the idea. It also leaves Void Black, separates claim from proof, and risks failing on paper.
3. **A.** Clean, cheap and correct, but ordinary. Its line does not say more than a chart's target line, and holding it still damages the slide that matters most for trust.

**Strongest case for C:** technical readers meet these pieces in a scroll or a room. C is the only route where the difference is seen before a word is read, and "This slide is 502 litres wide" is the most memorable sentence of the three. It draws both findings on the page. With C1 and C2 solved it could beat B.

**Strongest case for A:** it has the lowest cost and the most air. Slides side by side join into one line, so a loss sits on the same line as a win. Its brand work is the best of the three because the artwork keeps its width.

#### What B still needs before a system is built on it

1. B1: the tie marks the difference itself, and the number is written there.
2. B2: the cover composed again, tried at 390 px beside `type-cover-vercel-kernel`.
3. B3: a drawn zero and a mark for a zero value.
4. A form for claims without two levels: a trend, a share, a single count (author agrees). Without it, the system serves one kind of result.
5. Hard cases rendered: a tiny difference, where the two level labels collide; long names; a claim wider than "36% less".
6. B4: a new composition for the brand work and the opening. They have no tie, so nothing of the idea is left there.
7. The page printed by the owner, and its PDF reading order checked.
8. A fair blind test, with the words replaced by boxes.

- **Character that must survive the fixes:** in B, the line that starts at the violet and ends on the data, and the empty part of the tube that is the water saved. In C, the bleed to the edges and the steps. In A, the one line across the slides.

- **Right as it is:**
  - The figures agree with `data.json` in all three: 12 of 12 pairs used less, 10 of 12 were drier.
  - Claim, proof and name stay in place between slides 2 and 3 in every route (`kit/tool.mjs parts`).
  - All text reaches its minimum size. The low text contrasts of C (Lc 60.9 and 72.9) still pass the size and weight lookup.
  - The thin lines of A and B pass Lc 45: 56.5 light, 52.3 dark.
  - The owner's artwork is never enlarged, and the initials are whole wherever they appear.
  - The violet is one node on each piece that proves.
  - The three PDFs are one tagged A4 page each, with embedded fonts.
  - B's wide field is the best of the new ones: one clear crest, real depth, and dark intervals.

### Verdicts

One finding is blocking, seventeen are important and five minor. Each route was corrected by the lead before the user chose; the critic did not see the corrected versions.

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| C1 | Accepted, blocking | Run again: Lc 18.7 in light and −17.5 in dark. The timer is now an outline on the ground of the piece, so no mass touches another: 82.3 in light, −77.9 in dark, −78.5 on Void. | held: `.ai-docs/topics/design.md`, "graphical objects at Lc 45 against each adjacent colour". |
| C2 | Accepted, important | `C-cover-390.png`: "Controller 304 litres" on its own mass, "Timer 478 litres" in its own outline, source and name on black under them. | `bar:` `.claude/skills/direzione-esplora/SKILL.md`, "Each route proves its idea on its smallest piece first", added on the yes of the user. No case: the evaluations measure the critics, not an exploration. |
| C3 | Accepted in part, important | The claim says "36% less", and 513 px part it from its proof, where they were 875 (782.5 to 1296). The axis stays, since the longest steps need the room: a risk of the route, which the test of five seconds would settle. | held: `.ai-docs/decisions/0032-the-type-language-makes-no-claim-bigger-than-its-proof.md`, "stands beside them". |
| C4 | Accepted, important | Run again: 0.458 and 0.291 of the slide. With the outline, limits, source and name stand on paper. | held: `.ai-docs/reports/briefs/2026-12-23-composition-of-media.md`, criterion 4. |
| C5 | Accepted, important | `source/kit/data.json`: pairs 10 and 12 are 13 against 20 and 11 against 19. The slide and the page now say "Each step is one bed, longest first". | work: a sorted shape breaks the pairs it is made of. |
| C6 | Accepted, important | `source/compare/critic-shares.py`: near black on the cover 0.21, now 0.73; the light share of the dark slide 0.76, now 0.31. | held: `.ai-docs/topics/design.md`, "covers sit on Void Black". |
| C7 | Accepted in part, important | The same script: dark ink 0.42, now 0.21. The edge stays the zero, since it is the idea: a print by the owner would settle it (criterion 13). | work: an idea of the edge meets printers that do not reach it. |
| C8 | Accepted, minor | The opening slide is as it was; an open point of a route not chosen. | — |
| B1 | Accepted, important | 478 − 304 = 174, written nowhere. The stretch between the two levels is now thick, and the idea says "the gap behind the number". | held: `.ai-docs/agency.md`, "The rationale describes what the work does". |
| B2 | Accepted, important | `B-cover-390.png`: a slimmer pair, each name on its level at its right, more air above. The cover is still the fullest piece, and its claim is 2.8 times its text. | `bar:` the same line as C2. |
| B3 | Accepted, important | `source/kit/data.json`: the timer has 0 days in pairs 3, 4, 9 and 11. `B-slide-3.png` and `B-page.png` draw the zero line, and a flat foot for 0 days. | held: `.ai-docs/reports/briefs/2026-12-23-composition-of-media.md`, criterion 1. |
| B4 | Accepted, important | The same script: near black 0.70, now 0.46. The artwork is whole at 2048 px, and the name stands in its quiet upper left. | held: `.ai-docs/reports/briefs/2026-12-23-composition-of-media.md`, criterion 12. |
| B5 | Accepted, minor | One fact a line in the label of the slides. | — |
| B6 | To decide, minor | The user chose both findings, drawn. `B-page.png` now has the win over 538 px and the loss under it, each with its lines. | — |
| B7 | Rejected, minor | ADR 0032, a choice of the user: the node "closes a claim with a measured proof". At the first level it would close nothing. | — |
| A1 | Accepted, important, kept as the risk of the route | The swap test fails as the critic says, and the lead's own ranking said so. The route was not chosen; the swap test at a next crit would settle it. | held: `.ai-docs/crit.md`, the swap test. The class was held in the routes of the colour too (finding 3), so it asks the next rung: a test before a route grows, now a line of `.claude/skills/direzione-esplora/SKILL.md`, on the yes of the user. |
| A2 | Accepted, important | `A-slide-3.png`: each timer is a slim bar from the same zero, beside its controller; no loose mark is left. The zero still moves between the two slides, since the line is what stays. | work: a fixed line moves the zero. |
| A3 | Accepted, important | `A-slide-3.png` says what was measured, for how many days a bed, and "Too dry: under 14% of water"; both slides say "sandy soil". | held: `.ai-docs/reports/briefs/2026-12-23-composition-of-media.md`, criterion 3. |
| A4 | Accepted, important | The timer has a body from zero on every piece that proves. | work: a mean drawn as a line hides what it is the mean of. |
| A5 | Accepted, important | "litres" on every piece. | held: `.ai-docs/reports/briefs/2026-12-23-composition-of-media.md`, criterion 9. |
| A6 | Accepted, important | `A-cover-390.png`: the name on the left, the address and the sample together on the right, as on the slide. | held: `.ai-docs/reports/briefs/2026-12-23-composition-of-media.md`, criterion 5. |
| A7 | Accepted, important | `A-field-wide.png`: a second fold, uneven spacing, light on the folds only; near-full violet 0.23%. It stays the weakest of the three. | held: `.ai-docs/reports/briefs/2026-12-23-composition-of-media.md`, criterion 12. |
| A8 | Accepted, minor | The last bar ends within the margin at 1832 px. | — |

The critic also says that the blind sheets were weak: the blur left "36%" and "Monad" legible, and the pieces of a family told the same number. It is right, and the fault is the lead's: criterion 11 is not proven for any route. The second line added to the skill asks grey boxes in place of the words.

### Rebuttal

None: the only rejected finding is minor.

## Sources

- Typefaces, all under the SIL Open Font License 1.1, their licence files read at the origin on 2026-12-23: Barlow, `jpt/barlow` at commit `dc2940e2e04ef4ec96c07e23e0f02aefbddd343b`; Literata, `googlefonts/literata` at commit `0c2761b727a1b3a7cffd313c37f0f5163dfc7a63`; Inter 4.1, `rsms/inter`; JetBrains Mono 2.304, `JetBrains/JetBrainsMono`. Their files are not here (ADR 0028); `source/kit/fonts.sha256` holds the SHA-256 of each. To render again, place them in `source/kit/fonts/`.
- Images: the two wallpapers of the monogram and of the open field (`704:10`, `707:37`), the owner's, only on the opening slides and the brand works. These renders, their sources, the PDFs and the sheets that hold them stay outside the repository, in `~/.local/share/armorer/routes/2026-12-23-composition-of-media/` (the user decided).
- New fields of lines: made for these routes by `source/kit/field.py` and the `fields.py` of each route. The owner approved the one of B.
- References of level, named in the brief and seen on 2026-12-23, never placed in a render: `type-cover-vercel-kernel`, `type-deck-figma`, `type-deck-appleton`, `type-nature-page`, `oxide-home`, in `~/.local/share/armorer/references/`. The blind sheets, with images of other brands, are not kept here.
- Icons: none.
- Content: invented by `source/kit/data.mjs` with a fixed seed; its values are in `source/kit/data.json`.
- `apca-w3` 0.1.9, with the table of ARC Gold, as ADR 0006 pins them; to run the tool again, its npm package goes in `source/kit/apca/package/`.
- Renders and audits: `source/kit/tool.mjs`, Chromium 159 without a window, scale factor 1 (the phone fields at 2); the A4 pages from their PDF by `pdftoppm`; the sheets by ImageMagick. The slides here are reduced to 1280 px, their size of use, and the wide fields of A and C to 1024 px.

Not verified: any piece on paper; any motion, seen only as stills; browsers other than Chromium 159; the renders on the displays of the owner; the corrected versions by the critic, nor the A4 page of B drawn after the choice; criterion 11, by a fair blind test; criterion 14, with people. The fonts enter the PDFs as Type 3, for which `pdftoppm` warns of a bad glyph box with no visible fault, and their reading order was not tried with a screen reader. The insight of the brief is still assumed.
