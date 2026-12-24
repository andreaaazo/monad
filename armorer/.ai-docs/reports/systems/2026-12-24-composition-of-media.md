<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# System of the composition of covers, slides, pages and brand works, 2026-12-24

- Skill: /sistema-progetta
- Commit: `61526a9`, in the worktree `.claude/worktrees/level-references`. It also read the decisions of five other worktrees, listed in "Sources".
- The route: `.ai-docs/reports/directions/2026-12-23-composition-of-media.md`, B, "The label never comes off" (ADR 0063).

## Summary

- One composition for every cover, slide and A4 page of Monad: the claim and its data at the left, a label at the right that never changes its order, and a line that ties the claim to the exact length its number names.
- It is seven tokens for each of three media, and four pieces: the result, the opening, the slide of words, the brand work. The user signed all of them on 2026-12-24.
- Level: full, since it adds published token names. No critic ran here: `/direzione-critica` reads it next.

Words used here: a *piece* is one cover, slide, A4 page or brand work. The *claim* is the large number or word; its *proof* is the lines beside it. The *shape* is the drawing of the data under the claim. The *axis* is the vertical line where every text of the label starts. The *tie* is the line that runs down the space beside the axis, from the claim to the data. A *run* is one measurement, here one garden bed. A *token* is a named value that all the code reads.

## Goals

| # | Goal | How it is seen | Result |
| --- | --- | --- | --- |
| 1 | A new piece needs content, and no new measure | 15 pieces are built from `source/pieces.json` and 21 values; the only numbers written for one piece are the cut of an artwork and the size of a wallpaper | met |
| 2 | Every claim the route could not draw has a form: a trend, a share, a sum, a result that is not clear | `slide-trend.png`, `slide-share.png`, `slide-long-dark.png`, `slide-unclear.png` | met |
| 3 | On every slide that proves, the claim, the axis and the name stay within 1 px (criterion 5 of the brief) | `check.mjs`, 23 views | met, 0 problems |
| 4 | The thick part of the tie is as long as the number says | `check.mjs` compares its height with the data | met, within 4 px, the width of its two lines |
| 5 | Every figure of the words is the one of the data | `figures.py`, 36 figures | met, 0 wrong |
| 6 | Nothing that is read is under the minimum of its medium | `audit.sh`, at the size of use | met: 18.2 px on a cover seen at 390, 24 on a slide seen at 1280, 12 pt on A4 |
| 7 | What holds the opening to the rest is seen | the artwork ends where the shape ends, and the title starts where the proof starts | met by eye, not by a reader |
| 8 | With the words under boxes, the pieces are told from three other brands (criterion 11) | a sheet of nine, outside the repository | **not proven**: to the author the pieces with data are one family, and the slide of words is not. It needs a judge who did not draw them |

Asked of the user during the run:

| Question | Answer |
| --- | --- |
| The brief wanted the foundations of type, space and data before this step, and they are not finished. Go on now, or wait? | Go on, with a boundary: only margins, columns, the tie and the order of the parts. How data is drawn stays provisional |
| Which slides are needed beside the opening and the results? | Slides of words only |

The routes of space and of data were chosen in other worktrees while this run was open. The shapes were then drawn again as the data route draws them, and the gaps counted again as the space route counts them. `route-and-now.png` shows the route at the left and the system at the right.

## Non-goals

- **How data is drawn.** The shapes are provisional: thickness, cuts, order of the runs and the place of their names belong to the data foundations. What is signed here is the place the shape has, and what it must give back.
- **A page on the web.** These measures exist only where the canvas has a fixed size. On a page the reader changes the width and the text, and the foundations of type and space answer.
- **Slides for a quote, a photograph, a table of contents or a diagram.** Nobody needs one yet (the user decided).
- **Motion between slides.** The four media are still.
- **New artwork.** The two works of the owner and the field approved with the route are enough.

## Foundations

### A. The tie is the step of the data, brought out to the claim

Two routes the user had signed said different things. In the composition a line leaves the claim and grows thick between the two measured levels. In the data language a thin line steps from one level to the other inside the drawing, and the claim stands against its text with no line. `tie-or-seam.png` shows both on the same content.

Drivers, in order: a piece met alone says what its number measures (the proposition of the brief); the limits and the source keep their place (principle "the whole claim or none"); the difference is seen at once; one mark has one meaning.

| Option | The number is tied to what it measures | Limits, source and name have a place | The difference is seen | One mark, one meaning |
| --- | --- | --- | --- | --- |
| Status quo: a thick tie over columns | yes | yes | yes | no: the data language has no columns, and draws the same length as a step |
| **The step on the axis (chosen)** | yes: one line goes from the claim to the length | yes | yes, at the end of the drawing, away from the runs | yes: the step, moved |
| The step in the drawing | no: the reader finds it alone | no: the drawing takes the whole width, and only the source is left, over the margin | best: the drawing is 65% wider and the line steps where the groups meet | yes |

- **Why it wins**: on the first two drivers, and they are the reason of the route. It loses on the third: the runs are 1064 px wide and not 1752. Accepted.
- **Rejected**: the step in the drawing stays the form of a chart on a page of the web, where the text around it has room and the label does not exist. It would win here if the claim and its limits lived somewhere else.
- **Risk**: two forms of one idea, one for canvases and one for pages. Mitigation: the drawing gives its levels and its verdict as data, and what carries it draws the step. Until the data foundations take that contract, a hope.
- **Confirmation**: `check.mjs`, "tie": thick and node go together, and the height is the measure.

The rule of the tie, for every claim:

| The number names | The thick part goes | Seen |
| --- | --- | --- |
| a difference between two things | from one level to the other | `slide-water.png`, `slide-dry-dark.png` |
| a change between two moments | from the level of the first day to the level of the second | `slide-trend.png` |
| a part of a whole | from zero to the part; the line of the whole reaches the axis too | `slide-share.png` |
| a sum against a sum | from one level to the other, one run each | `slide-long-dark.png` |
| nothing that holds | nowhere: the tie is thin, reaches both levels, and there is no node | `slide-unclear.png` |

A number compared with nothing is no claim: it goes in the text.

### B. A gap is counted in blank lines; a margin is not

- Between two groups of the label, and between the claim and its shape, one line of the medium stays blank: 56 px on a slide, 25 on A4. On a cover half a line, 35 px. Between the two findings of an A4 page, four lines, 100 px, "another subject" (ADR 0036 of the space language).
- As seen, from the foot of a line to the top of the capitals below, that is 86, 38 and 64 px.
- The cover breaks the word of that rule: its groups are "the next thing", which asks for one line, and it has half. With a whole line the four groups need 600 px, and the cover has 518. The alternatives were to drop the limits or the source, and the brief forbids both.
- The margins, 84, 56 and 50 px, are not on that scale: 1.5, 0.8 and 2 lines. Nothing stands on the other side of an edge, so the gap says nothing. They come from what must fit. On a slide "Not clear" is 1022 px wide and the longest line of a label 594; with the scale's 112 px of margin the claim has 1008 and does not fit, and 56 leaves the text 3% from the edge of a projector.

### C. One claim size for two findings on a page

Two signed rules met on the A4 page: "one thing rises in a view" (ADR 0030), and "a win, a loss and not clear have one size" (the data brief). Options: one size for both; the first larger; one finding a page. The user chose one size. What still rises alone is the violet node, on the first; the second has its step and no node, since a view has one. The worse result is never drawn smaller. `sheet-garden.png`.

### D. The slide of words

Three layouts, in `words-trials.png`: rows with a rule between them; names that end at the axis, as the space route sets a page; and names over their text, on the axis (chosen, below left). The rows look like a table of data. Names at the axis leave the title alone at the far left and make a third edge. The chosen one has the two edges of every other slide, the corner of the claim and the axis.

**It is the weakest piece.** It is orderly and quiet, and alone, with its words covered, nothing says Monad. A voice line in Literata at 48 px was tried for the slide of a decision and dropped: it is as tall as the names beside it, so nothing leads.

### E. The opening and the brand works

- Opening, slide and cover: the artwork takes the column of the thing, from the left edge to its end, at the full height. The title starts on the first line of the label and the name stands on its floor. Rival: the artwork over the whole canvas, where its lines run under the title.
- A brand work is the artwork whole, with the name at the margin of a slide, in its quiet part. On a phone, no name: the clock and the icons are there.
- Their renders hold the owner's artwork, so they are outside the repository, in `~/.local/share/armorer/routes/2026-12-24-composition-of-media/renders/`: `slide-open.png`, `cover-open.png`, `brand-wide.png`, `brand-phone.png`, `open-full.png`.

## Colour

No colour is added. The marks take roles already signed, measured by APCA (`apca-w3` 0.1.9) on the page as drawn; the target for a mark is Lc 45 (ADR 0006).

| Mark | Role | Light | Dark | Brand |
| --- | --- | --- | --- | --- |
| Node | `color.mark.node` | **45.1** | -48.1 | -48.8 |
| Tie, levels, zero | `color.border.structure` | 56.5 | -52.3 | -53.0 |
| Runs, step | `color.text.primary` | 96.8 | -96.0 | -96.7 |
| Thin runs of a trend | `color.data.series.3` | 61.7 | -59.3 | -60.0 |

12 pairs, 0 under the target. The node in light passes by 0.1; its ring, in ink, carries it.

Text: the lowest is the secondary text on dark, Lc -77.9 at 24 px. In grey, as an office printer gives it, the step, the thin line and the node are still told apart: `sheet-garden-grey.png`.

## Type

No size is added; the roles are those of the type foundations (`type-foundations-landscape`, not merged yet).

| Part | Role | Slide | Cover | A4 |
| --- | --- | --- | --- | --- |
| Claim, by the lines of its proof, 2, 3 or 4 | `claim.2`, `claim.3`, `claim.4` | 117, 197, 277 | 158, two lines | 52, two lines |
| Title of the opening and of a slide of words | `title` | 60 on 72 | 92 on 100 | none |
| Name of a group, and "Monad" | `heading` | 48 on 56 | 56 on 64 | 21 on 24 |
| All the rest | `proof`, `body`, `data` | 36 on 56 | 56 on 70 | 16 on 25 |

- The ink of a claim starts on the edge of its column: the white a letter carries on its left is taken back, read from the font.
- An address is set in Inter: it is read, not typed. The route had it in the face of code.
- The crit of the type foundations (`e0cf796`) asks for changes to the ink of large text and to the gap of the node in the text. On a canvas the node is not in the text but on the tie, its centre 36, 54 and 18 px from it. The ink of the titles follows that fix when it comes.

## Space, layout, shape and elevation

| px | Slide 1920 × 1080 | Cover 1200 × 630 | A4 794 × 1123 | Where it comes from |
| --- | --- | --- | --- | --- |
| Margin | 84 | 56 | 50 | token |
| Column of the thing | 1064 | 366 | 296 | token |
| Gutter | 72 | 108 | 36 | three nodes, so the node has its own width free on each side |
| Axis, from the left | 1220 | 530 | 382 | margin, thing and gutter |
| Label | 616 | 614 | 362 | what is left |
| Node, with its ring | 24, 3 | 36, 4 | 12, 2 | tokens |
| Tie, and its thick part | 2, 8 | 3, 12 | 1, 4 | token, and four times it |
| Gap between groups | 56 | 35 | 25 | the line of the medium |

- **The column of the thing** is as wide as its content asks. On a slide the longest claim of four lines, 1022 px; the 972 px of the route did not hold it. On A4 it is what leaves the label 362 px, a line of up to 50 characters, inside the 45 to 75 of ADR 0031.
- **How long a claim may be**: on a slide 3.8 times its size with four lines of proof, 5.4 with three, 9 with two. On a cover 2.3 times: a number and its sign. The unit in words goes to the proof.
- **The label keeps one order**: what and against what; how many and how far; where it comes from; whose it is. The first line of the proof is on the first line of the claim, and the name stands on the floor of the shape.
- **Elevation**: none. No box, no shadow, no radius but the node.
- **Where it was seen**: `covers-390.png` at the size of a feed; the slides at 1920 and at 1280; `node-scale-2.png` at scale 2, with whole edges.

## Tokens

- **Tiers**: all seven are semantic, with one value for each canvas and no alias, since no primitive scale of space exists yet. A piece reads these and nothing else.
- **Grammar**: `layout.<part>` for the canvas, `mark.<part>` for what is drawn on it. A name says a part, never a size, a hue or a medium. `mark` is already a category of the colours; here it holds widths, and the two never share a full name.
- **Format**: DTCG 2025.10, type `dimension`, in px, each with its description. The three files pass the official schema `format.json`; with a wrong unit, or with none, it refuses them.
- **Modes**: the contexts `slide`, `cover` and `sheet` of the modifier `medium`, which the type foundations define. In `wide` and `narrow` these tokens do not exist, on purpose.
- **Computed, never written**: the gutter, the axis, the label, the thick part, the gaps. A value that follows from another is not a decision.

```json
"layout": {
  "$type": "dimension",
  "margin": {
    "$description": "The distance of everything from the edge of the canvas, artwork left out.",
    "$value": { "unit": "px", "value": 84 }
  }
}
```

The whole files are in `source/tokens/medium/`.

## Components

### The result

- **Purpose**: one finding, whole, on one cover or slide, or two on an A4 page. **Not for** a number with no comparison, or for more than two findings.
- **Anatomy**: claim, proof, tie, shape, label, name.
- **Variants**: by medium. On a slide the proof has two, three or four lines; on a cover and on A4, two. On a cover the shape shows the two values and not the names, which need more room than half a column has.
- **States**: *holds*, with node and thick part; *not clear*, with neither, and the same size. No other state: a piece is still, and nobody presses it.
- **What the shape is given**: a width, a height, the size of the text. **What it gives back**: its two levels, where each level starts, whether the result holds, and a text alternative with every value. The tie is drawn from these.
- **Content**: a proof says what was measured, against what, on how many and with what limit; it never wraps. A name in the shape fits half the column, or the page is not built.
- **For a screen reader**: in the PDF the order is claim, proof, drawing with its alternative, label, name. The claim is a heading.
- Seen: `cover-result.png`, `cover-worse.png`, `slide-water.png`, `slide-dry-dark.png`, `slide-unclear.png`, `slide-share.png`, `slide-trend.png`, `slide-trend-dark.png`, `slide-long-dark.png`, `sheet-garden.png`, `sheet-garden.pdf`.

### The opening

- **Purpose**: the first slide of a deck, or the cover of a page with no result. **Not for** a page with a result: that one shows the result (ADR 0040 of the type language).
- **Anatomy**: artwork, title, name. The title names a subject and claims nothing.
- **An exception it uses**: a cover title of four lines has a line height of 1.09, where ADR 0031 asks 1.5 from three lines on. The user allowed it for titles whose letters do not touch (ADR 0035 of the type language).

### The slide of words

- **Purpose**: a method, a decision, a list of up to three things. **Not for** a result, or for text longer than two lines a group.
- **Anatomy**: title, groups of one name and its text, name.
- Seen: `slide-method.png`, `slide-decision.png`.

### The brand work

- **Purpose**: a wallpaper, a poster. **Not for** a result: proof or artwork, never both (ADR 0062).
- **Anatomy**: artwork, name; on a phone the artwork alone.

## Patterns and guidelines

| Do | Do not | Why, in a real case |
| --- | --- | --- |
| "36% less" beside "304 litres a bed, not 478" | "36% less water" on its own | the number says nothing without what it is compared with |
| "24 beds, 60 days, 1 plot" on the cover | drop the limits to win space | it was lost when the column shrank, and put back in fewer words |
| "Not clear" as large as "36% less", with no node | a small grey "no significant difference" | a result that does not hold is a result |
| "0 days, less is better" on the zero | an arrow or a green | the direction is words; no colour says good |
| the finding against the project on the same page, at the same size | a second page for it | `sheet-garden.png` |
| "It says nothing of the harvest." | "Further research is needed" | a limit names what is not known |

A deck: the opening, then one result a slide, with a slide of words where the method or a decision needs one. The claim, the axis and the name never move.

## Governance and doors

- **Version**: Armorer is at 0.x with no consumer (ADR 0011), so nothing here is locked yet. A new medium or a new piece is a minor version. From 1.0.0 a changed measure is a patch, by the rule in force (ADR 0011). For the sizes of the type the user chose a minor version, since they move what others laid out (ADR 0039 of that work); a measure does the same, so the question comes back before 1.0.0.
- **One-way doors, from 1.0.0**:

| Door | Plan |
| --- | --- |
| The names `layout.canvas`, `layout.margin`, `layout.thing`, `mark.node`, `mark.ring`, `mark.tie` | an alias with `$deprecated` for one major version, and a test that both give one value |
| What a shape is given, and what it gives back | a new member is an addition; none changes its meaning |
| The order of the label | a change is a new brief: the reader learns it once |

- **Contribution**: who needs a new piece names its content and the piece that fails to hold it. `/sistema-progetta` judges, the owner signs.
- **Health**, on the first ten real pieces: measures written by hand; claims cut to fit; slides of words for each slide with a result.

## Pre-mortem

A year later, people work around this system. The likeliest reasons:

1. **Real claims do not fit.** "1,530 MiB/s against 550" is no "36%". Changed: the widest claim for each number of lines is written, the check refuses what passes it, and the words move to the proof. Still open: a unit such as "MiB/s" on a cover.
2. **Most slides turn out to be words**, and the deck looks like any other. It holds, and nothing here solves it. The count of "Health" shows it, and the first real deck decides.
3. **The shape is drawn in two ways**, one here and one on the pages. Changed: this design owns the place and the step, never the drawing, and increment 3 waits for the data foundations.

## Tests

| Test | Level | Where | What it confirms |
| --- | --- | --- | --- |
| The tokens pass the official schema; margin, thing, gutter and label fill the canvas | unit | CI, `internal/dtcg` | B, and the table of measures |
| The style sheet has the properties for the three canvases, and none elsewhere | unit | CI, with the generated files | the modes |
| The geometry: axis, first line, floor, groups, margin, one node, one thing that rises, no text over a run or over another | browser | CI, from `check.mjs` | goal 3 |
| The height of the step and of every run is its value | browser | CI, from `check.mjs` | A |
| Every figure of the words comes from the data | unit | CI, from `figures.py` | goal 5 |
| A name wider than its place, or a claim wider than its column, stops the build | unit | CI | pre-mortem 1 |
| The tags of the PDF, in order, and the size of the page | integration | CI | the screen reader |
| The A4 page, printed, is read whole | by hand | **the owner** | criterion 13 |
| With the words covered, the pieces are picked out | by a judge | `/direzione-critica` | criterion 11 |

**What ran here, whole:**

- `check.mjs`: 23 views, 0 problems. 19 faults put in on purpose, 0 missed. On the first run of this version two faults were missed, since the faults no longer broke a rule once the shape had changed; they were written again.
- `figures.py`: 36 figures, 0 wrong. `pairs.mjs`: 12 pairs, 0 under Lc 45.
- The builder refuses a name too long for its place, and names on a cover.
- The text audit, 22 views, records **20 failures**, all kept in `source/audit.txt`:

| Failure | Times | What it is |
| --- | --- | --- |
| "Andrea Zorzi", gap between paragraphs 1.00 | 18 | the owner's name under "Monad": two lines of one signature, which the tool takes for two paragraphs |
| "36% less" and "4.3 days", both the largest | 1 | the A4 page, decided by the user (C) |
| Line height 1.09 in the four lines of the cover title | 1 | the exception of the type language for titles (its ADR 0035) |

- Of the rejected options: the step in the drawing runs its source, on one line, 48 px over the margin; the claim column of the route, 972 px, does not hold "Not clear" nor "36% less"; the artwork at full width puts lines under the title.

## Plan

Each is one pull request, green and reverted alone. **None starts before increments 1 to 3 of the type foundations**, which bring `dimension`, `typography` and the modifier `medium`.

1. **The tokens.** `tokens/medium/slide`, `cover` and `sheet` gain `layout` and `mark`; the reader accepts a token that exists in some contexts only, and says so by name when one asks for it elsewhere. Tests: schema, sums, the refusal.
2. **The style sheet.** The properties for the three canvases, with the computed values, and the classes of the piece, the claim, the label and the node. Tests: the browser, on empty shapes.
3. **The result.** The step and the tie, from what the shape gives back; the generator of a piece from its content. After the data foundations. Tests: geometry, step, figures, refusals.
4. **The opening, the slide of words and the brand work.** Tests: geometry; no piece with both proof and artwork.
5. **The PDF.** The tags, the order, the A4 page. Tests: the structure read back. Then the owner prints one.

## To decide and sign-offs

Asked on 2026-12-24, each with the renders. All as recommended.

| Asked | Recommended | Answer |
| --- | --- | --- |
| Where the step goes on covers, slides and A4: on the axis, or in the drawing | on the axis | on the axis (ADR 0064) |
| **Sign-off**: the measures and the seven names, a one-way door from 1.0.0 | sign | signed (ADR 0065) |
| Two findings on an A4 page: one size, or the first larger | one size | one size (ADR 0066) |
| **Sign-off**: the result | sign | signed |
| **Sign-off**: the opening | sign | signed |
| **Sign-off**: the slide of words, told as the weakest | sign | signed |
| **Sign-off**: the brand work | sign | signed |
| Skill `/sistema-progetta`, Phase 2: "Each condition that the brief sets on this step and that does not hold yet: name it, and ask the user before Phase 3." The brief asked for type, space and data first; the run of the route did not say so, and this one said it late | add | added |
| Skill `/sistema-progetta`, Phase 2: "The decisions of the area `design` in the other worktrees of the project (`git worktree list`), read again before the sign-offs." Two routes chosen elsewhere changed this design after its checks had run | add | added |

**What this design hands on:**

- To the **data foundations**: the contract of the shape; a form for *pairs*, since runs sorted from the lowest no longer show which bed stands beside which, and only the words say "all 12 pairs"; runs on a cover, which are 10 px long and at 390 px look like dots.
- To the **space foundations**: the cover's half line between groups, and the margins outside the scale. On the canvases a claim starts at the left edge and not at the seam, since its shape starts there.

## Independent critique

- Level: full. No subagent ran here: the critics of `/direzione-critica` read this design next, and ADRs 0064 to 0066 are `PENDING` until then.
- What to look at first, by the author: the slide of words with its words covered; whether a stranger reads the step as the length of the number; the runs of a cover at 390 px; whether the A4 page has one first thing.

## Sources

- The brief and the route of the composition, 2026-12-23; ADRs 0006, 0011, 0030 to 0032, 0062 and 0063.
- In other worktrees, read on 2026-12-24 and not merged: `space-and-shape` at `0339668` (its ADRs 0035 and 0036); `data-language` at `142e253` (ADR 0034, and its page of the data); `type-foundations-landscape` at `e0cf796` (the system of the type, its crit, ADRs 0035 to 0040); `icon-landscape` at `3db2f45` (ADR 0040); `token-outputs` at `9364f9b` (the style sheet of the colours).
- *Personal Brand → Main* in Figma, read on 2026-12-24 through its MCP server: Brand Foundations, Color Specification but for its old Brand Book, Visual Exploration. Its type was not opened (ADR 0029).
- The DTCG Format Module 2025.10: its official schema, `tokens/testdata/dtcg-2025.10/format.json` on the default branch.
- `apca-w3` 0.1.9. Barlow 1.408 and Inter 4.001, both under the SIL Open Font License 1.1.
- Tools: Chromium 159.0.8154.58, headless, for every render, check and PDF; Node 22.22.1; Python 3.14.4 with fontTools 4.61.1, Pillow 12.1.1 and `jsonschema`; Poppler 26.01.0 for the tags and the grey page; ImageMagick for two sheets.
- The data and the garden are invented (the user decided), and each piece says so.

Not verified:

- A printed page: whether the tinted ground, `#F3F1F4`, leaves a white border at the edge of the paper.
- A screen reader on the PDF: only its tags were read.
- A reader who did not draw the pieces. Every "seen" above is the author's.
- Real results of Monad in these pieces, and a language longer than English.
- Slides shown by a projector, or in a program for presentations: only a page and a PDF exist.
