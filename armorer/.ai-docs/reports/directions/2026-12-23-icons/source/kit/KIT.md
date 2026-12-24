<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Kit shared by every route of the icons of Armorer

The signed brief is the contract: `/home/andreaaazo/Dev/monad/.claude/worktrees/icon-landscape/armorer/.ai-docs/reports/briefs/2026-12-23-icons.md`. Read it whole; where this file and the brief differ, the brief wins. Its idea holds in every route: an icon is a word you already know. A route has its own line under it.

## Fixed in every route

- The 14 common icons are Atlassian's, `icons/`, Apache-2.0, unchanged. The four signs of state, error, warning, success and information, are the ones you draw.
- The four signs: on a square of 16, a stroke of 1.5 (what is cut out of a solid sign too), flat ends, no round end; the corners of the set (outer corners rounded, inner ones sharp: look at `icons/copy.svg` and `icons/delete.svg`); four different outlines; inside, the known marks: "!" or a cross for the error, "!" for the warning, a check for the success, "i" for the information. One colour, `currentColor`: a solid sign is a path with holes, so it holds on any ground.
- No two signs more alike than 0.75, by `signs.py`.
- An icon is as large as the text beside it: 18 px beside 18 px, 16 in A4, 36 on the slide (24 at use).
- The word is always there; only search and close stand alone, on a phone. The ink of an icon is the ink of its word. No violet, no new colour, no box, badge or tint behind a sign. The violet node and the open ring at the head of a row mark the choice: no icon takes their place.
- The pages, the words, the type, the sizes and the colours of `pages/`, `type.css`, `colour.css`.
- Flat: no shadow, glow or gradient. No motion.

## What a route varies

The drawing of the four signs, in line or solid; the distance of an icon from its word, before it or after it; how a state stands in a list, a note, a table cell, a message and a hint; what happens on a phone, and on paper in one ink.

## A route is one file: `<route>/route.mjs`

It exports `signs` (four strings of SVG for a `viewBox` of `0 0 16 16`), and may export `css`, `state(kind, words, where, svg)` and `icon(name, word, where, svg)`, which return the HTML of a state or of an icon with its word. `where` is `list`, `note`, `cell`, `message`, `hint` for a state; `row`, `block`, `field`, `header`, `message`, `head`, `link`, `page` for an icon. Keep the classes `state` or `icon` on the holder, `data-where`, and `w` on the word: the checks read them. `zero/route.mjs` is an example: the drafts to beat, which fail the limit.

A page of `<route>/pages/` replaces the shared one of the same name, for a composition the shared page cannot hold: the words stay. `<route>/pages/stylescape.html` is yours to write, with the same `{{state:error:list|words}}` and `{{icon:copy:row|Copy}}`, and `{{mark:error}}` for a drawing alone.

## Commands, from the folder above `kit/`

- `node kit/wide.mjs <route>`: reads `<route>/wide.mjs`, `export const versions = { "1 name": { signs: {…} }, … }`, and writes `wide.html` and `wide.json`. A version may give `list`, its own HTML for the four lines.
- `node kit/build.mjs <route>`: writes the pages, `signs.html` (each sign large, in use, beside the 14, at 16, 18 and 20 px, softened, in grey, light and dark) and `signs.json`.
- `/home/andreaaazo/.claude/jobs/6a9e6d5a/tmp/venv/bin/python kit/signs.py <route>/signs.json` or `<route>/wide.json`: how alike the signs are, at 16, 18 and 20 px; the limit is 0.75. It also gives the ink and the box of each.
- `node kit/tool.mjs shot page.html out.png --w 1440 --h 900 [--full] [--theme dark] [--scale 2]`: an image. The wide sheet: `--w 1664 --h 900 --full`; `signs.html`: `--w 1440 --h 560`; `a4.html`: `--w 794 --h 1123`; `slide.html` and `stylescape.html`: `--w 1920 --h 1080`; a phone: `--w 390 --h 844 --full`.
- `node kit/tool.mjs icons page.html [--w 390 --h 844] [--theme dark]`: size, stroke, ink, contrast, place on the line, name, target. The slide: `--w 1920 --h 1080 --factor 0.6667`; the A4 page: `--w 794 --h 1123`.
- `node kit/tool.mjs audit page.html …`: the text. The slide `--fixed --factor 0.6667 --w 1920 --h 1080`; the A4 page `--fixed --a4 --w 794 --h 1123`. One known failure: the head of the table of `evidence.html`, hidden on a phone, reads as clipped at 320 px.
- `node kit/tool.mjs pdf a4.html out.pdf`: the page of A4.
- The checks see rules, not design: look at every image, at its size, before you keep it.

## What to deliver, in `<route>/out/`

1. `wide-1.png`, and more if useful: at least 12 versions of the deciding choice, numbered, side by side. Why each one that fell, fell.
2. `signs.png`; `product-light.png`, `product-dark.png`, `product-phone.png`; `evidence-light.png`, `evidence-dark.png`, `evidence-phone.png`; `a4.png`, `a4-grey.png` (the same in greys: `magick a4.png -colorspace Gray a4-grey.png`) and `a4.pdf`; `slide.png`. Whole pages.
3. `stylescape.png`: one board of 1920 × 1080: the four signs large with their construction, the four in use, how a state stands in a list, a note and a cell, the actions and the directions with their words, light and dark, one line of the voice. No text under 18 px.
4. `NOTES.md`: the line of the idea and its chain (the fact, the reading, the form, the alternative it beat, the comparison that decided); the rule for the place of an icon beside its word; what the route gives, its risk, its cost; the output of the checks on the final files.

## Rules

- Work only inside your own folder. Nothing written under `/home/andreaaazo/Dev/monad`, nothing in `kit/`. No web, no Figma, no subagent. Do not open any sibling folder but `kit/` and `zero/`.
- No drawing copied: not the status icons of any set, nor a reference of `refs/`, which show a level, never a form. The faces are Barlow, Inter, Literata and JetBrains Mono, under the SIL Open Font License 1.1, their licences in `fonts/`; nothing else.
- No comments in the code but the licence header `SPDX-FileCopyrightText: 2026 Andrea Zorzi` and `SPDX-License-Identifier: AGPL-3.0-or-later`.
- No command longer than two minutes; run the images side by side in the background and `wait`. Stop only the programs you started.
- Every sentence of `NOTES.md` that says what is seen rests on an image you looked at.
