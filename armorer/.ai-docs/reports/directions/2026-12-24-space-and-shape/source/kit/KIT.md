<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Kit shared by every route of space and shape of Armorer

The signed brief is the contract: `~/Dev/monad/.claude/worktrees/space-and-shape/armorer/.ai-docs/reports/briefs/2026-12-23-space-and-shape.md`. Read it whole; where this file and the brief differ, the brief wins.

## What is fixed in every route

- **Idea of the brief**: the gap draws the form. A route says *how*, by its own idea.
- **Type** (signed): the faces, sizes and forms of `signed/route.css`. Text 18/28 px in a window, 16/24 on A4, 36/54 on a slide drawn at 1920 (24/36 at the size of use), 56/64 on a cover. Names and heads Barlow 500 24 px; titles 30/36; controls 18 px weight 500, or 16 at 500 or more. A claim stands **beside** the lines that prove it and is **as tall as they are** (2, 3 or 4 lines: 59, 99, 139 px in a window), by `signed/unit.js`; on a narrow window it stands over them. Its side, its distance and what lies around it are the route's.
- **Colour** (signed): `colour.css`, by its roles; never a new colour, never a hex. `data-theme="light|dark"` on `html`; Brand and cover add `data-context="brand"`. Rows of a list, rules of a table and edges of controls and of what covers: `--color-border-control`; `--color-border-structure` only for section rules, chart grids and the frame of a cover, in Evidence. What covers: `--color-surface-raised` with an edge in `--color-border-control`; its own ground is a need for later, never invented here. The violet node (`<i class="node">`, 14 px, ring of 2 px) is one per view: it closes the claim with a measured proof, or marks the current choice. Error: icon and words in `--color-state-error`.
- **Accessibility** (signed): "Accessibility target" of the brief. From a group to the nearest thing outside it, in any direction, at least twice the widest gap inside it, or a drawn line parts them; three nested levels at most; between paragraphs 2.5 × single line − line height (Inter 26.5 px at 18/28, 24.4 at 16/24; Literata 38.8 at 18/28, 35.4 at 16/24); gaps in `rem`, so they grow with the text; targets 44 × 44 that never overlap; one column at 320 px; every edge that says something is a border or an outline, seen in forced colours; focus ring 2 px in `--color-focus-ring` with a gap of 2 px, never cut, never touching a neighbour; edges at Lc 45.
- **No shadow**, no glow, no gradient outside the artwork. One density. No frame to hold a group: a frame is for what can be pressed or typed in, and for what covers. A line is drawn only where distance would say something false. Every corner, edge, ground and line has its reason, from the artwork or from the content.
- **Artwork**: `artwork/wallpaper-monogram.png`, `artwork/wallpaper-openfield.png`, 2048 × 1152, the owner's. Only in Brand, the cover and the stylescape, in an element with `data-art`. Cropped or scaled, never redrawn; nothing frames it, no layout imitates its lines, no text covers the initials or a crest. Text over it sits on the dark, in a container with `data-ground="#030306"`, after you looked at the pixels under it.
- **References**: `refs/`, images of level and intent of unknown licence. Never copied, never placed in a render. `cp-composition.png` (Still Curve) and `cp-performance-evidence.png` set the level.

What the signed type route drew of space and shape binds no route: the line at 632, the claim on its left, corners of 2 px, hairlines under every row, its gaps. It also had faults to correct: 18 px between paragraphs, filter targets of 36 px, links of 21 px, and two claims nearer to each other (28 px) than to their own lines (40).

## The first case each route solves

Two claims, "7.34 s" and "15 s", each with its lines. The eye must tie each claim to its own lines before it ties the two claims together.

## What a route decides, and writes in `ROUTE.md`

1. Its idea in one line, and the chain from the brief to it.
2. Its unit, and its set of distances: how many, their values in each medium (window, A4, slide, cover), and what each one says.
3. Its lines of alignment in each medium: how many, where, what hangs on each. At most four in Brand and Evidence; in Product and on A4 the route writes its number **before** it draws, and why.
4. How a claim is tied to its lines.
5. Its rule of the corner, with its source.
6. Its rule of the edge: weight, where, why. How what covers is edged.
7. What it does when a view is full, with one density.
8. The groups of each page, listed **before** the page is drawn.

## Content: the same words in every route

The words of `signed/*.html`, all of them and no other. Order, line breaks and what stands beside what are the route's. Never add, drop or change a fact, a number, a person or a claim. The pages:

1. `evidence.html`: a page that proves. Window 1440 × 900 and 390 × 844, light and dark.
2. `brand.html`: an opening, dark, 1440 and 390.
3. `product.html`: the list with its settings, with one row hovered, one chosen, one focused, one that cannot load; light and dark, 1440 and 390. Two words are added to the signed ones, in the actions: a button "More", which opens the menu, and a button "Add a run", which opens the dialog. Each opener carries `data-opens="menu"` or `data-opens="dialog"`.
   - The menu, a real popover (`<div popover data-cover="menu" role="menu">`), four entries: Copy the commit; Copy the command; Open the entry of 14 December 2026; Read the script of the benchmark. One is hovered, one focused.
   - The dialog, a real `<dialog data-cover="dialog">`: title "Add a run"; a field "Commit" that holds `dca72a4411f`; its error "No run has this commit. A commit here has 12 characters."; a field "Name" that holds "Boot, second entry"; actions "Add the run" (primary) and "Cancel".
   - The tool opens them with `showPopover()` and `showModal()`. CSS anchor positioning works in this Chromium. The page under them stays full.
4. `cv.html`: one page of A4, light, from `@page { size: A4; margin: 0 }`.
5. `slide.html`: light, 1920 × 1080, seen at 1280.
6. `cover.html`: dark, 1200 × 630, seen at 390.
7. `parts.html`: the shapes of the route in their states, 1440 wide, light and dark: buttons (primary and secondary: rest, hover, pressed, focus, disabled), a field (rest, focus, error, disabled), a radio and a tick (off, on, focus, disabled), a row of the list (rest, hover, chosen, focus, not loaded), the menu, the dialog, a table, a line of code, a highlight; then the set of distances, drawn at 1:1 with what each one says.
8. `unit.html`: the same piece of content twice, on the route's distances and on a step of 4 px (4, 8, 12, 16, 24, 32, 48), so one sees what the unit of the route adds. If nothing, the page says so.
9. `stylescape.html`: 1920 × 1080, one board of the route in use: type, spaces, shape, image, a claim with its proof, a piece of list, a control, a line of its voice.
10. `wide-1.html`, `wide-2.html`: at least 12 small versions of the deciding choice of the route, numbered, on the same words, at one scale, side by side. The claims and their lines first.

## Markup the tool reads

- `data-group="name"`: a group, that is, what answers one question; nested up to three levels.
- `data-cover="menu|dialog"`: what covers.
- `data-box`: a drawn thing that is not a control (a mark, a drawn ring).
- `data-why="reason"` on an element that draws a line, or on its parent; `data-shape-why="reason"` on one that has its own ground.
- `data-set="7 14 28"` on `html`: the distances of the route in that medium, in px. The tool lists every vertical gap that is none of them.
- `data-ui` on the words of controls; `data-secondary` on words that prove nothing; `data-voice="opening|judgement|quote|thesis"` where Literata speaks; `data-one` around what rises.

## Tools, from the folder that holds `kit/`

- `node kit/tool.mjs set A [page …] [--shots|--checks]`: every render of the folder `A` in `A/out/`, and every check, in `A/out/check.txt`. Name the pages to do only some.
- `node kit/tool.mjs shot page.html out.png [--w 1440 --h 900 --full --theme dark --open menu --forced --bars --y 600 --zoomtext 200 --scale 2]`: one render. `--bars` replaces each line of text with a grey bar: the groups must show with no word.
- `node kit/tool.mjs check page.html [same options]`: type, contrast, groups, distances, lines of alignment, targets, frames, shadows, 320 px, text at 200%, the spacing of the reader.
- The box of a text is that of its lines; of a figure or a control, its drawn edge. The gap of a claim is measured from its letters.
- The check sees rules, not design. A page with no failure can be ordinary, and a failure can be the tool's: look at every render, at its size, before you keep it, and say which failure is the tool's and why.

## Rules

- Work only in your own folder. Nothing is written under `~/Dev/monad`, nor in `kit/`. Do not open a sibling folder but `kit/`. No web at all, no Figma.
- Plain HTML and CSS, JavaScript only where a state needs it. No comments but the licence header. Semantic markup: headings in order, `table` with `th` and `scope`, real `button`, `input`, `label`, `dialog`, `main`, `nav`, `lang="en"`.
- No command longer than two minutes; independent ones at once. Stop only the programs you started.
