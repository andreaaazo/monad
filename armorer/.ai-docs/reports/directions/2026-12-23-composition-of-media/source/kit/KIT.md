<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Kit shared by every route of the composition

The signed brief is the contract: `~/Dev/monad/.claude/worktrees/level-references/armorer/.ai-docs/reports/briefs/2026-12-23-composition-of-media.md`. Read it whole, up to "Independent critique". Where this file and the brief differ, the brief wins.

## What is fixed in every route

- **Colour**: `colour.css`, the signed roles. Never a new colour, never a hex. `data-theme="light"` or `"dark"` on `html`; the cover, the opening slide and brand works add `data-context="brand"` and sit on Void Black. Text in `--color-text-primary` and `-secondary`, `-display` above 36 px. Hairlines in `--color-border-structure`, 1 px at the size of use, only where they carry structure. Bars and marks in `--color-data-series` (the one that matters) and `--color-data-series-1` to `-4`. The violet is **one** node in a view, a filled circle with a ring in `--color-mark-ring`: it closes a claim that has a measured proof. Never a violet text, bar, line or fill. No shadow, glow or gradient outside the artwork; no rounded card.
- **Type** (ADR 0032): a claim is as tall as the 2, 3 or 4 lines that prove it, stands **beside** them, and shares their first and last line. Its size is ((n - 1) x line + 0.727 x text) / 0.7, in Barlow 500, for n lines; `text-box: trim-both cap alphabetic` on both makes them meet. A claim is a value with its unit, or a comparison; words alone are never set larger: a title or the name of a subject takes one fixed step in Barlow 500, about 1.5 times the text. Inter carries all that is explained and measured; Literata only a quote, a thesis, an opening or a judgement (`data-voice`); JetBrains Mono only code and addresses (`code`).
- **Sizes, on the canvas**: cover 56 px at least for every word; slide 27 px at least, 36 the aim; A4 16 CSS px (12 pt) at least; brand works 27 px at least at 2048. From three lines on, line height 1.5; two lines may take 1.25. Start-aligned, never justified, no capitals for style, no text over 80 characters a line. Nothing is ever shrunk to fit: leave something out, in this order: the shape, then the method, which leaves its address.
- **Proof or artwork**, never both on one piece. Type never covers the initials or a crest, and type and layout never imitate the lines of the artwork.
- **Signed today in the briefs beside this one**, so that no route clashes with them: a comparison starts at zero; values and names are written on the shape, with no legend; where there is room every bed is drawn, not only the mean; a win and a loss have the same size, weight and place; around a group there is at least twice its widest inner gap.
- **Faces** in `fonts.css`, all SIL OFL 1.1: Barlow (`jpt/barlow` at `dc2940e2e04e`), Inter 4.1, Literata (`googlefonts/literata` at `0c2761b727a1`), JetBrains Mono 2.304. No other face, and none of the machine.
- **Artwork** in `artwork/`: `wallpaper-monogram.png` and `wallpaper-openfield.png`, the owner's, 2048 x 1152. It may be cropped or reduced, never enlarged, redrawn or recoloured. "Keep the upper left quiet. Let the folds on the right carry the light." "Let the darker intervals separate each crest." The initials are whole or absent. Mark the element that holds it with `data-art`; text over a dark, empty part of it has `data-ground="#030306"` on its container, after you looked at the pixels under it.
- **References** in `~/.local/share/armorer/references/`: `type-cover-vercel-kernel`, `type-deck-figma`, `type-deck-appleton`, `type-nature-page`, `oxide-home`, each `-2026-12-23.png`. They set the level. No form of them is copied, and none enters a render.

## Content: the same facts in every route

All of it is **invented**, by `data.mjs` (seed 20261223); its values are in `data.json`, bed by bed. Every piece that shows it says "Sample: invented data", at reading size. Order, line breaks and wording are the route's; no fact, number or limit is added or bent.

- The subject: a controller that waters a garden by what the soil measures, against a timer.
- **Better**: 36% less water. 304 litres a bed with the controller, 478 with the timer: the mean of 12 beds each, over 60 days. All 12 pairs used less. 95% interval of the saving: 33 to 40%.
- **Worse**: the soil was too dry on 9.6 days a bed with the controller, 5.3 with the timer: 4.3 days more, of 60. Worse in 10 of the 12 pairs. 95% interval: 0.8 to 7.4 days more. Too dry: under 14% of water at the end of the day.
- **Limits**: one garden, one summer, sandy soil. It says nothing of other soils, nor of the harvest.
- **Method**: 24 beds of 2 square metres, in 12 pairs of neighbours with the same plants. A coin chose which bed of each pair got the controller. The timer gives 8 litres every morning at six. The controller measures the soil at six, and gives 11 litres when it holds under 17% of water. A meter on each bed counted the litres. From 1 June to 30 July 2026, with eight hot days from 7 to 14 July. The interval comes from 10,000 draws of the 12 pairs.
- Where the method is: `monad.example/garden`.
- Who: Monad on every piece; Andrea Zorzi too on the slides and on the A4 page.

## Pieces

Each is one HTML page, but for the fields.

1. `cover.html`: 1200 x 630, dark, seen at 390: the better result. No artwork.
2. `slide-1.html`, `slide-2.html`, `slide-3.html`: 1920 x 1080, seen at 1280. The opening, on Void Black with the artwork: it names the subject and claims nothing. The better result and the worse one, light; both must also hold with `--theme dark`. The start corner of the claim, the axis of the proof and the name do not move by 1 px between 2 and 3.
3. `page.html`, then `page.pdf`: A4, light: the better finding, its shape, its method and its limits, among them that the beds were dry more often. `@page { size: A4; margin: 0 }`, one page.
4. `brand.html`: 2048 x 1152, the owner's artwork composed by the route, with the name Monad.
5. `field-wide.png` (2048 x 1152) and `field-phone.png` (780 x 1688), a new field, made by `fields.py` with `kit/field.py`: `render()` draws the level lines of y + bend(x, y), `check()` measures it. The phone is composed again, never cropped from the wide one. No stack of level lines with peaks in the middle, which is the cover of *Unknown Pleasures*. The form comes from the route's idea.
6. `stylescape.html`: 1920 x 1080: the route in use on one board: its composition, its shape, its spaces, its claims, its faces in role, its field, one line of its voice, and two or three stills of its motion if it has one.
7. `wide-1.html` (more if needed): at least 12 small versions of the deciding choice of the route, on the same words, at one scale, numbered, side by side. Made first.

## Tools: `node kit/tool.mjs <command> <page> …`

- `shot page.html out.png --w 1920 --h 1080 [--theme dark]`: a render at scale 1. Then look at it with Read, at its size of use too: `convert cover.png -resize 390x cover-390.png`, slides `-resize 1280x`.
- `pdf page.html page.pdf`: tagged; then `pdftoppm -r 144 -png -singlefile page.pdf page`.
- `audit page.html …`: sizes, faces, contrast by APCA, lines, one thing at the largest size. Cover `--fixed --factor 0.325 --w 1200 --h 630`; slides and stylescape `--fixed --factor 0.6667 --w 1920 --h 1080`; A4 `--fixed --a4 --w 794 --h 1123`; brand `--fixed --factor 0.6667 --w 2048 --h 1152`. `data-secondary` marks text that proves nothing; `data-one` is put around a claim, or around two claims that are one comparison.
- `parts page.html --w 1920 --h 1080`: the box of each element with `data-part`. Mark `claim`, `proof`, `shape`, `method`, `sample` and `name`.
- The check sees rules, not design. A page with no failure can still be ordinary: look at every render, at its size, before you keep it.

## Rules

- Work only inside your own folder: nothing written in `kit/`, nor under `~/Dev/monad`. No web at all, no Figma. Never open a sibling folder other than `kit/`.
- Plain HTML and CSS, with one `route.css`; SVG or `div` for shapes, each with a text alternative (`role="img"` and `aria-label`). JavaScript only where a shape is drawn from `data.json`, whose values are then copied in the page. No comments but the licence header of `kit/colour.css`.
- Semantic markup: headings in order, `figure`, `table` with `th` and `scope`, `main`, `lang="en"`.
- No command longer than two minutes. Stop only the programs you started.
