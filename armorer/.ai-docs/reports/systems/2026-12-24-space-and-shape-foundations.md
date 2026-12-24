<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# System of the space and shape foundations, 2026-12-24

- Skill: /sistema-progetta
- Commit: `0339668ccd673375c5737e36e4b1d9a6e2c5d41c`, in the worktree `.claude/worktrees/space-and-shape`.
- Answers: `.ai-docs/reports/directions/2026-12-24-space-and-shape.md`, route A, "A gap is a line left blank" (ADR 0065). It starts from the type foundations signed on `worktree-type-foundations-landscape` at `e0cf796`, not merged yet.

## Summary

- Four distances, counted in blank lines of the text: half a line within one thing, one to the next, two to another group, four to another part. In a window they are 14, 28, 56 and 112 px. One seam per page: names and claims end on it, and what is read starts on it.
- Edges are square, of 1 px, or 2 px when they act, dashed when they do not answer. There is no radius, shadow or density token. What covers the page stands on the page's own ground, with blank space around it.
- Signed by the user on 2026-12-24. One render of 33 fails the audit: on the cover the title is as near to the results as the results are to each other. Level: full, since it adds published tokens; no critic ran in this run.

## Goals

| Goal | How it is met |
| --- | --- |
| Groups hold, criterion 1 of the brief | audit in the browser of 33 renders: 32 pass, `cover` fails (`source/trials/audit.txt`) |
| Groups are seen before they are read, criterion 2 | `groups-as-bars.png` replaces the text by bars; its judgement waits for a critic with an empty context |
| Few lines of alignment, criterion 4 | in one view: Evidence 1 to 4, Brand 1 to 3, CV 2, slide and cover 3. Product has up to 7 and the specimen of the edges 8, where the brief sets no number |
| One density, criterion 5 | every declared margin, padding and gap is one of the set, by the same audit |
| A reason in every shape, criterion 6 | the table "Shape" below; shadows: 0 |
| What covers is told in light, dark and forced colours, criterion 7 | `menu-*.png`, `dialog-*.png`, `covers-phone.png`, `covers-forced.png` |
| The unit earns its place, criterion 8 | `choice-unit.png`, and the answer in "The unit" |
| It holds in each medium, criterion 9 | windows from 320 to 2560 px, A4, slide, cover; paper itself is not verified |
| The accessibility target holds, criterion 10 | text at 200% and window edges, 25 renders, 0 failed; the reader's own spacing, 9 renders, 0 failed; 45 pairs of colours, 0 failed |

Asked before the design: Figma was not connected, and the user chose to use the reading of Main of 2026-12-23, so **the file was not read again in this run**. The scope is space and shape only, on the signed type; the 13 fixes of the type crit stay in their own work (the user decided on both).

## Non-goals

- **Type, colours and icons.** They are signed or have their own work. No colour role is added.
- **Components.** The buttons, fields, menu and dialog shown here are specimens that prove the foundations. None is specified or signed.
- **The composition of slides and covers.** `worktree-level-references` designs it. Here they get the distances, not the places.
- **Charts, motion, a second density, other languages, a high-contrast mode, the monados shell.** Outside the brief, or decided already.

## Foundations

Terms: a *line* is the line height of the text that is read in a medium. The *seam* is a gap of half a line that runs down the page. A *claim* is a large figure, and its *proof* is the text that explains it. A *cover*, in "what covers", is a menu or a dialog over the page. The *ground* is the colour behind something.

### The unit

The drivers, in order: one rule in every medium; the reader's text size is followed; few names.

| Option | One rule in five media | Follows the reader's text | Names |
| --- | --- | --- | --- |
| No scale, the status quo | no: each page chooses | no | none |
| **Blank lines of the medium** (chosen) | yes: ½, 1, 2 and 4 lines everywhere | yes, in rem | 4 |
| A step of 4 px | no: 16 px is near half a line in a window, but only 0.29 of a line on a slide | only if written in rem | 8 or more |

`choice-unit.png` shows both on the same content. **In a window the line shows almost nothing that a step of 4 px does not**: 14 against 16 px is not seen at the size of use. What it adds is off the screen. Four names hold in five media, and a new medium needs only the line of its text. The strongest case for the step of 4: every tool and every developer knows it. It would win if Armorer served windows only.

### The four distances

| Token | Lines | Window | A4 | Slide | Cover | Says |
| --- | --- | --- | --- | --- | --- | --- |
| `space.within` | ½ | 14 | 12.5 | 28 | 35 | the parts of one thing: claim and proof, label and field, mark and word, the two sides of the seam |
| `space.next` | 1 | 28 | 25 | 56 | 70 | the next of the same kind: paragraphs, two results compared, choices, fields |
| `space.group` | 2 | 56 | 50 | 112 | 140 | another group: the results, then the table |
| `space.part` | 4 | 112 | 100 | 224 | 280 | another part of the page, with its own heading |

Values in px; in a window the tokens are in rem. Each step is twice the one before, so a group built with one step and parted by the next meets ADR 0064 by construction. A distance is never the height of a thing.

### Claim and proof: 14 px

| Gap | Audit | Seen in `choice-gap.png` |
| --- | --- | --- |
| **14 px, node at the end of the proof** (the user decided) | passes | the figure reads as the start of its sentence |
| 28 px | fails: 28 inside a result, 28 to the next, on 4 groups | more air; the pair and its neighbour are equally near |
| 42 px, node in the gap | fails: 42 inside, 28 to the next, on 4 groups; two gaps are off the set | the node parts the figure from its proof |

The 42 px come from finding 6 of the crit of the type, which feared that the node reads as a bullet of the proof. That case is real: at the end of the proof the node is quieter. It would win if the distances around it grew too, which changes the whole scale.

### The seam

- It stands from 56 rem (896 px), the first width where the names (20 rem), the gap, the measure (32 rem) and two margins fit. Under it there is one column, and names stand over their text (`evidence-windows.png`).
- From 75 rem (1200 px) the names take 33 rem in Evidence and Brand, which holds a claim of 138 px. In Product they keep 20 rem.
- Over 90 rem (1440 px) the page is centred. Hung to the left it passes the same audit, but leaves the right half of a 1920 px window empty (`choice-widest.png`).
- Tables, figures and code may pass the measure, up to the margin. A table wider than the window scrolls in its own box, which takes the focus.
- Its cost: on one site it falls at 598 px in Evidence and at 390 px in Product, in a window of 1440 px.

### The rows of a table: 57 px

A row keeps `space.within` above and below its text. Rows of 43 px, with 7 px, save 140 px on ten rows, but 7 is outside the set and the audit refuses it (`choice-rows.png`). It would win for a tool that is read by scanning hundreds of rows: a second density, which the brief leaves out until a product asks for it.

### What covers

| Option | Told in forced colours | Text on its ground | New roles |
| --- | --- | --- | --- |
| Nothing defined, the status quo | no | not set | none |
| **The ground of the page, a 2 px edge, blank around it** (the user decided) | yes, by the edge | allowed | none |
| The raised ground | yes, by the edge | refused: the signed role is "never under body text" | none, but a signed meaning changes |
| No blank around it | yes | allowed, but cut words show at its edge | none |

`choice-cover.png` shows the last three; the audit passes all of them, since it does not judge what a cover cuts. The strongest case for the raised ground is that it lifts a little more in light.

- Groups that would be cut go blank whole: the smallest groups within half a line of a menu, the outer ones within one line of a dialog.
- They go blank by opacity, so a screen reader still finds them under a menu: the accessibility tree holds them. Under a dialog the page leaves the tree, as `showModal` does by itself.
- Behind a dialog the text takes `color.text.disabled` and the edges are dashed. The meaning of that role becomes "does not answer now" (the user decided).
- With no script, the cover keeps its edge and ground, and words may be cut.
- The menu stays inside the window at five widths and three scroll positions, down to 320 px. Resized while open, it blanks the right groups at five sizes, 0 wrong.

## Colour

No role and no value changes. The pairs that space and shape use, measured by Armorer's own Go (`internal/contrast`); the whole list is in `source/trials/contrast.txt`, 45 pairs, 0 failed.

| Pair | Light | Dark | Brand | Needs |
| --- | --- | --- | --- | --- |
| `border.control` on `surface.page` | 58.9 | −49.1 | −49.8 | 45 |
| `border.control` on `surface.raised` | 64.8 | −47.8 | −47.8 | 45 |
| `border.control.hover` on `surface.page` | 96.8 | −96.0 | −96.7 | 45 |
| `border.control.pressed` on `surface.pressed` | 91.0 | −96.4 | −96.4 | 45 |
| `focus.ring` on `surface.page` | 96.8 | −96.0 | −96.7 | 45 |
| `state.error` on `surface.page`, message at 500 | 76.6 | −73.1 | −73.8 | 70 |
| `text.primary` on `surface.page` | 96.8 | −96.0 | −96.7 | 75 |
| `text.disabled` on `surface.page`, behind a dialog | 69.8 | −61.0 | −61.7 | 55 |

The last row passes as text that is no content, which is what a page that does not answer is. **As text to be read it would miss the 75 it needs, in every theme.** Whoever must read the page while deciding needs a cover that is not a dialog.

## Space, layout, shape and elevation

| What | Window from 1200 px | Narrower | A4 | Slide and cover |
| --- | --- | --- | --- | --- |
| `page.margin` | 56 px | 18 px, the size of the text (ADR 0031) | 48 px | their composition |
| `page.names` | 528 px; 320 in Product | 320 px from 896; none under it, where names stand over the text | 290 px | their composition |
| `page.measure` | 512 px | 576 px at most | 395 px | their composition |
| `page.widest` | 1440 px, margins included | | | |

Shape, each with its reason:

| Shape | Where | Reason |
| --- | --- | --- |
| square corner | every control, row and cover | the edge follows the block of text it holds; it is the default, so no token |
| round | the ring of a choice of one, and the node | round says "chosen, or can be chosen", as the node of the artwork does |
| 1 px edge | a control or a row at rest; lines between the rows of a table | distance alone would not say that it is pressed, or which figures share a row |
| 2 px edge | hovered, pressed, focused, in error, over the page | what acts now |
| dashed edge | disabled, or behind a dialog | it stays in forced colours, where a grey does not |
| ring of 2 px after a gap of 2 px | the focus | it is told from a hovered edge |
| no shadow | everywhere outside the artwork | ADR 0063 |

`edges.png` shows every state in light and dark, `edges-forced.png` in forced colours: there the hovered or pressed first button takes the highlight of the system, since its ground is lost. Hover and pressed look the same there.

Seen: `evidence-light.png`, `evidence-dark.png`, `evidence-1920.png`, `evidence-390-text-200.png`, `prose.png`, `brand.png`, `product-light.png`, `product-dark.png`, `cv.png`, `print.png`, `slide-cover.png`, `slide-network.png`.

Known and left as they are:

- At 390 px with the text at 200%, the links of the site take three rows.
- On a printed page a table may leave one row on the next sheet, under its repeated heading.

## Tokens

- **Tiers.** One: each token is a role. A primitive tier would hold the same numbers under a second name, so there is none.
- **Grammar.** `<group>.<role>`: `space`, `page`, `edge`, `target`. A name never holds a number of lines or of pixels, since a value may change.
- **Format.** DTCG 2025.10, types `dimension` and `strokeStyle`. Every file, the resolver document included, passes the official schemas in the tests of the default branch at `9813993`. **Its reader, `internal/dtcg`, refuses `dimension` by name**: the first increment.
- **Modes.** The modifier `medium` that the type proposes: `wide` by default, `narrow`, `sheet`, `slide`, `cover`. It resolves last. An override holds whole tokens. Product overrides only `page.names`.
- **Generation.** CSS properties, from `source/src/tokens.py` here and from Go once built.

```json
"within": {
  "$value": { "value": 0.875, "unit": "rem" },
  "$description": "Half a line: the parts of one thing. A claim and its proof, a label and its field, a mark and its word, an edge and the text it holds, the two sides of the seam."
}
```

The 13 tokens: `space.within`, `.next`, `.group`, `.part`; `page.margin`, `.names`, `.measure`, `.widest`; `edge.rest`, `.active`, `.gap`, `.off`; `target.least`. All are lengths but `edge.off`, a stroke style.

## Patterns and guidelines

| Rule | Do | Not |
| --- | --- | --- |
| Choose a distance by what it says | two results compared: `space.next` | `space.group` because the page looks tight |
| Remove before you tighten | fewer settings in a view | 7 px in the rows of a table |
| What is read starts on the seam | the title of the page over its text | a title centred over two columns |
| A line needs a reason | between two rows that are pressed | under a heading |
| A target may be larger than what is drawn | a link of the site, drawn 28 px high, that answers in 44 | two targets that overlap when the links wrap |
| A cover blanks whole groups | the group "Unit of time" goes blank | its last word shows beside the menu |

## Governance and doors

- **Version.** 0.x, with no consumer (ADR 0011). A new token or a changed value is a minor version, named in the changelog with the page before and after. From 1.0.0 a rename, a removal or a change of meaning is a major one.
- **One-way doors, from 1.0.0:**

| Door | Plan |
| --- | --- |
| The names `space.*`, `page.*`, `edge.*`, `target.*` | an alias marked `$deprecated` for one major version, and a test that both resolve to the same value |
| The meaning of each distance | a changed meaning is a new name |
| `color.text.disabled` also says "does not answer now" | written in its description and in the changelog; a role of its own later is an addition |

- **Contribution.** A need names its view, the distance it tried and why it fails. `/sistema-progetta` judges it and the owner signs. A value written by hand is never the answer.
- **Health**, on the first ten pages: distances outside the set; views over four lines of alignment in Evidence and Brand; covers that cut a word.

## Pre-mortem

A year later the products copy around this part. Why:

1. **"14 or 28? I put 20."** With four steps, someone will miss one. The audit refuses a value outside the set, and each description says what the distance means.
2. **"The seam does not fit my page."** A tool with three columns has no names and no proof. The seam is a rule for pages that are read; `page.*` stays out of canvases, and Product keeps its own width of names. A need for another is a contribution.
3. **"The menu blanks my page and breaks."** It needs each group marked in the page. Without the mark the cover still has its edge and ground. The script is under 60 lines and enters only with the first real menu.

## Tests

| Test | Level | Where | Confirms |
| --- | --- | --- | --- |
| Each distance is ½, 1, 2 or 4 lines of its medium; the seam fits its thresholds; the margin is at least the text; every token is described | unit, Go | CI and local | the scale and the seam. Tried here in Python: 5 media, 2 contexts, 6 planted faults of 6 caught |
| The files pass the official schemas | unit, Go | CI and local | the format |
| The CSS is rewritten byte for byte | unit, Go | CI and local | the generation |
| Groups, set, targets, shadows, corners, cuts, width, seam | browser | CI | ADR 0064, 0062 and this report. Tried here: 33 renders, and 11 planted faults of 11 caught |
| The menu stays in the window and blanks the right groups, resized too | browser | CI | what covers |
| Contrast of each pair | unit, Go | CI and local | the edges |
| **Print**: the CV on one page, the site on A4 | browser | CI | none exists yet: a rule of print broke the CV here, and only looking at it showed it |

Two limits of the audit. It allows 2.25 px where two boxes share a baseline. With the reader's own spacing it asks only that a group stays nearer to itself than to its neighbour, not twice.

For the owner: print the CV and an Evidence page once; open the menu and the dialog with a screen reader.

## Plan

Each increment is a pull request, green and reverted alone. The type foundations go first, since they bring the reader of `dimension` and the modifier `medium`.

1. **The reader.** `internal/dtcg` reads `dimension` and `strokeStyle`. If the type has shipped, only `strokeStyle` is left. Tests: its suite and the official schemas.
2. **The tokens.** `tokens/space.tokens.json`, `tokens/medium/`, `tokens/context/product.tokens.json`, the resolver document and the changelog, from `source/tokens/`. Tests: the relations of the first row above.
3. **The style sheet.** The properties of space in the generated CSS, with the two thresholds of the window. After the CSS of the colours.
4. **The audit in CI**, with its planted faults and the print. It fails when it has nothing to judge.

What other work must take from here:

- The type: the gap of claim and proof is 14 px with the node at the end, against finding 6 of its crit; on A4 its line of a heading is 24, where the text has 25.
- The composition of slides and covers: the title of the cover.

## To decide and sign-offs

| To decide | Recommended | Answer of the user, 2026-12-24 |
| --- | --- | --- |
| The gap between a claim and its proof | 14 px, node at the end | 14 px, node at the end |
| The names of the distances, a one-way door | by role: within, next, group, part. By number of lines they would be false once a value changes | by role |
| The ground of what covers, and the wider meaning of `text.disabled` | the ground of the page | the ground of the page |
| **Sign-off of the foundations**, the failing cover named and left to the composition | sign | signed |

After the sign-off, three faults were found and fixed with no value changed: the printed CV, the first button in forced colours, and the specimen of what is behind a dialog in forced colours.

## Independent critique

- Level: full. No critic ran in this run: the critics of `/direzione-critica` read this design. PENDING.

## Sources

- The signed brief, `.ai-docs/reports/briefs/2026-12-23-space-and-shape.md`, and the route; ADRs 0031 and 0062 to 0065.
- The type foundations and their crit, on `worktree-type-foundations-landscape` at `e0cf796`; `worktree-level-references` at `690c824`; the need of a disabled text, from `worktree-contrast-pairs` at `1c5208c`.
- Figma, Main: the reading of 2026-12-23, as the brief and the route report it.
- The Design Tokens modules 2025.10, by the official schemas stored on the default branch at `9813993`.
- The need of contrast by size and weight: ARC's table by font size of 22 May 2022, read on 2026-12-23. The colours and the formula: the default branch at `b6a0c2b`.
- Fonts, from the scratch copy of the type work, not here: Barlow 400, 500 and 600, Inter variable, Literata, JetBrains Mono.
- Content: the benchmarks of `../monados` and `../CONTRIBUTING.md`; no result is invented.
- Renders: Chromium 159.0.8154.58 without a window, by `source/src/shoot.mjs`; ImageMagick for the sheets. To run again, put the fonts in `source/fonts/`, run `python3 src/build.py`, then `node src/shoot.mjs trials/<list>.json <folder>` and `python3 src/judge.py <folder>`. The page with no script is a copy of `out/product.html` with its script disabled.

Not verified: a sheet of paper; a screen reader, for which only the accessibility tree was read; a real theme of forced colours, emulated here; other browsers; scale factor 2 beyond the specimen of the edges; the displays of the owner; Figma in this run.
