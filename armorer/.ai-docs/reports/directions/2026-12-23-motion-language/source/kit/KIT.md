<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Kit shared by every route of the motion language of Armorer

The signed brief is the contract: `.ai-docs/reports/briefs/2026-12-23-motion-language.md`. Read it whole; where this file and the brief differ, the brief wins. The pages are those of the chosen route of the type (ADR 0032): their type, colour and words are fixed.

## What a route is

A folder `route/` beside `kit/`:

| File | What it holds |
| --- | --- |
| `tokens.css` | `:root { --duration-<name>: <n>ms; --curve-<role>: cubic-bezier(…) }`: at most four durations beside the signature, at most three curves (arrives, leaves, moves). Names say the role |
| `motion.js` | exports `motion`, an object with one entry per act |
| `route.css` | what the route adds to the pages at rest, if anything: only roles of `kit/colour.css` |
| `cover.html`, `slide.html`, `a4.html` | the still media, composed by the route |
| `stylescape.html` | one board of the route |
| `wide-*.html` or a script | the wide sheets |

The same pages of the kit run every route: `kit/pages/{brand,evidence,product}.html?route=<folder>&theme=light|dark&motion=reduced`. Never change a file of the kit. If one has a fault, say it in your return.

### `motion.js`

The page makes each change at once, in one frame: the state is always true, and an act never waits. The route only shows the way from the old picture to the new one.

```js
import { linger, place, play, settle, token } from "../kit/motion.js";
export const motion = {
  note: { before(about) { return seen; }, after(about, seen) {} },
  signature: { duration: 2400, first: "field", at: (share) => ({ line: (row, count, letter) => ({ lift, light, ink }), picture: 0, over: "field" }) },
};
```

`before` runs on the old picture (measure here; first call `settle` or cancel what still runs, so that a new act takes over), `after` on the new one. `about` always has `context` (`evidence`, `product`, `brand`) and `reduced`.

| Act | `about` | What the page changes |
| --- | --- | --- |
| `note` | `button`, `panel`, `opening` | the answer under a question appears or goes, and what follows is pushed |
| `choose` | `from`, `to`, `rows`, `byKey` | the violet node and the raised fill go to another row; its results close, the new one shows its wait or its results. A key must be a cut |
| `status` | `row`, `rows`, `kind` (`waiting`, `read`, `failed`), `box` | the words of the wait become results, or a failure with its action |
| `dialog` | `dialog`, `opening` | a native modal dialog opens or closes, with its veil (`::backdrop`; pass `pseudo: "::backdrop"` to `play`) |
| `remove` | `row`, `rows`, `status` | a row leaves the list, the rows below move up, a line says so |
| `restore` | `row`, `rows`, `status` | the row comes back to its place |

- `play(element, frames, { duration: "duration-x", easing: "curve-x", pseudo })`: an animation from tokens, never from a number.
- `linger(element, box)`: an inert copy of what has already left, to show it leaving; `until(animation)` takes it away at the end. A copy of a dialog needs `open` and a `position` of its own.
- The words that count a wait change as cuts: no hook.

### The signature

`kit/signature.js` draws 61 lines measured on the artwork, each from its straight place in the flat field (`lift` 0) to its place in the monogram (`lift` 1). `at(share)` is called on every frame with the share of the time, 0 to 1, and returns:

- `line(row, count, letter)`: for each line its `lift`, `light` (0 the light of the quiet field, 1 the light it has in the monogram; by default as `lift`) and `ink` (0 not drawn, 1 drawn). `row` goes from top to bottom, the A first and then the Z.
- `trace(row, count, letter)`: a second layer of the same lines, drawn first, by the same three values; added after the critique, for C.
- `over`: `"field"`, the ground with the letters taken out, or `"picture"`, the finished artwork, to draw lines on top of it. With `"picture"`, set `first: "picture"` on the signature.
- `picture`: how much of the finished artwork lies over all, 0 to 1. The thin glow of the crests is only in the artwork, so a route that draws the field needs a last stretch where `picture` goes to 1.

At the end the page shows the artwork itself, unchanged. Any act of the reader ends it; it plays once in a visit; with reduced motion it never starts. The whole must be over 5 s after the load, so `duration` stays at 3000 ms or less.

## Content

Real, from the repository. Never add a fact, a number, a person or a claim. For the still media, the words of `kit/pages/{cover,slide,cv}.html`, which show the content and the type of today: order, breaks and what stands beside what are the route's.

- **Cover**, 1200 × 630, dark (`data-theme="dark" data-context="brand"`), seen at 390 px wide: "monados asks for the disk passphrase in half the time", 7.34 s against 15 s with the NixOS default. Every word that must be read at 56 px at least.
- **Slide**, 1920 × 1080, light, seen at 1280 × 720: "The disk passphrase is on the screen in half the time"; 7.34 s with monados, 15 s with the NixOS default, median of 3 boots each, virtual machine with UEFI; `task bench:boot`; 14 December 2026; Monad. Text at 27 px at least.
- **A4**, 794 × 1123 CSS px, light: one page of the note of the benchmark: title "monados asks for the disk passphrase in half the time", both results with their conditions, the drawing that tells the change, and one paragraph on how it was measured, with words of `kit/pages/evidence.html`. Text at 16 px at least. This is a page of a report, not the CV.

Each still page tells the change from 15 s to 7.34 s without moving and without seeming to move: a stranger names what changed, its direction, and where the movement is fastest. A drawing that has a scale is true to scale: 7.34 is 48.9% of 15. It has its name and its unit in words. It is a figure of its own, in ink and hairlines, by the lever of the route.

## What is fixed in every route

- **Colour**: `kit/colour.css`. Use its roles, never a new colour, never a hex. Hairlines of 1 px in `--color-border-structure`. The violet is one node per view, beside what matters or the current choice, never a text, a fill or a line, and never lit to say that something moved. No shadow, no glow, no gradient outside the artwork. Radius 2 px on controls, none elsewhere.
- **Faces**: `kit/fonts.css`: Barlow, Inter, Literata, JetBrains Mono, all SIL OFL 1.1. No other. Barlow for titles and figures, Inter for text and interface, Literata only for an opening or a judgement, mono only for code.
- **Artwork**: `kit/artwork/wallpaper-monogram.png` and `wallpaper-openfield.png`, 2048 × 1152, the owner's. Only on Brand, on the cover and on the stylescape. Cropped and scaled, never redrawn, nothing laid over the initials, no text on lit lines.
- **References**: `kit/refs/`, each with its origin in the `.txt`. They set the level and are never copied nor placed in a render.
  - A moment of the brand: ordinary to good, `motion-home-stripe`; excellent, `motion-home-arc` (words and mark whole from the first frame; the signatures of the people who made it write themselves around, over in 3 s, then nothing moves).
  - A change in an interface: ordinary, `motion-landscape-dialog-material-web`; good, `motion-landscape-dialog-radix-themes`, `motion-panel-vaul` (whole and opaque at every frame, but it comes from a screen away and shrinks the page). Excellent is missing: it is what the routes are for.
  - A page that proves: excellent, `motion-figure-distill`. A movement in a still picture: good, `motion-owner-behaviour`; excellent, `motion-still-marey`.

## The rules of the brief that a route most easily breaks

- What moves is what changed: no pixel changes but those of the thing that changed, of its veil, and of what it pushes aside. The signature is the one exception.
- Every frame reads: words that arrive are there from the first painted frame, whole and opaque, never cut, never crossed by other words. What may fade: a veil, a border, a mark, a fill, words over empty ground.
- Evidence: the shortest step, no travel at all. Product: up to 300 ms, and what arrives or leaves travels up to 28 px; only what was there before and is there after may go farther, from its old place to its new one. Brand: as Product, and the signature. The dose changes how often, how long and how far, never the curve.
- Leaving is never slower than coming. What a key moves, the focus and typed text are cuts. No loop, no blink, no shimmer, nothing on scroll, nothing one after the other.
- Reduced motion: no change of place or size; a fade of at most 200 ms on what may fade; the rest a cut.
- No springs, no overshoot, no data that moves between two values, no icon that moves.

## Tools

From the folder that holds `kit/` and `route/`:

```sh
export PLAYWRIGHT=<the folder of playwright-core 1.66.1>
node kit/tool.mjs shot product out.png [--w 390 --h 844] [--theme dark] [--full] [--y 600]
node kit/tool.mjs shot route/cover.html cover.png --w 1200 --h 630
node kit/tool.mjs strip choose read dialog out-folder [--at 0,0.1,0.25,0.5,0.75,1] [--reduced] [--theme dark]
node kit/tool.mjs signature out-folder [--at …]
node kit/tool.mjs check [acts…] [--reduced]
node kit/tool.mjs key
```

- Acts: `note-evidence`, `note-evidence-close`, `note-brand`, `note-brand-close`, `choose`, `choose-near`, `read`, `fail`, `dialog`, `dialog-close`, `remove`, `restore`. `strip` stops every animation at the shares of its time and takes the frame.
- `check` fails words that are not whole or opaque, a motion that is too long, movement in Evidence or with reduced motion, more than four durations or three curves, a new act that does not take over. It does not see design: look at every frame.
- Two or three acts per command, so that each ends within a minute; commands on different acts may run together, three at most.

## Rules

- Work only inside your own folder. Nothing written in the working tree, nothing in `kit/`. No web, no Figma. Do not open any other folder of routes.
- Plain HTML, CSS and JavaScript. No comments but the licence header `SPDX-FileCopyrightText: 2026 Andrea Zorzi` and `SPDX-License-Identifier: AGPL-3.0-or-later`.
- No command longer than two minutes. Stop only the programs you started.
