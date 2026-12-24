<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Route B: time, as stills

**Every movement is four stills, each step half of the last.**

## The chain

- **Truth**: in Monad's work, what moves is what changed (the signed proposition). So each picture on the way has to be a true one.
- **Evidence**, measured in the browser at 60 Hz: a smooth move of 28 px in 240 ms (`cubic-bezier(.2,0,0,1)`) shows 14 pictures in between, none on a whole pixel. In this route there are three, each on a whole pixel and held for 5 frames.
- **Idea**: show only the pictures somebody composed.
- **Form**: one line of text, 28 px, closes by 16, 8 and 4. What moves stands at 28, 12, 4 and 0 px from its place, 80 ms each. The same 4 : 2 : 1 cuts the signature in time, and the slide, the A4 and the cover in space.

## Tokens (`route/tokens.css`)

| Token | Value | Reason |
| --- | --- | --- |
| `--duration-still` | 80 ms | How long one still is held. 40 ms was too short to be a picture; 80 ms is exactly 5 frames at 60 Hz |
| `--duration-line` | 240 ms | Three holds; the fourth still is rest |
| `--curve-arrives` | `linear()` holding 0, 4/7, 6/7, then 1 | 28 px becomes 28, 12, 4, 0: whole pixels, gaps that halve |
| `--curve-leaves` | `linear()` holding 3/7 | One still 12 px on its way, for the dialog only |

The signature's 2100 ms is in `route/motion.js`, where the kit wants it. No third curve: nothing needs "moves".

**In DTCG**: `cubicBezier` cannot hold a step. Write one `duration` (the hold, 80 ms) and one `number` for each position (4/7, 6/7, 1); the generator writes the `linear()`. The count is the number of positions, and the total is hold × count, so neither can disagree with the curve. This form is a proposal: no generator was written.

## What each act does

- **Answer opens, Evidence**: a cut. **Closes**: a cut.
- **Answer opens, Brand**: room is made at once; the answer comes along its lines from the sign, in four stills.
- **Answer closes, Brand**: gone at once; what followed closes up in four stills.
- **Choose**: node and fill are on the new run at once, and the node stays with its run; the runs that were pushed go their whole way, from the old place to the new, in the same four stills. By key: a cut.
- **Read, not found**: the words come along their lines from the side of the node, whole from the first still.
- **Dialog opens**: the veil is whole at once; the dialog comes from the side of its button in four stills.
- **Dialog closes**: the page is back at once; one still, 80 ms, 12 px towards the button. The one movement that is not four stills.
- **Remove**: gone at once; the gap closes. **Put back**: room at once; the run comes from the left.
- **Signature**, 2100 ms: the lines stand flat for 1200 ms, at 4/7 of their way for 600, at 6/7 for 300, then the artwork itself.
- **Reduced motion**: only the last still, everywhere.

## What fell

33 versions on three sheets, each with its reason. Kept: 6, 15, 18, 19, 25, 29, 33. The ones that taught most:

- **2**, smooth on a slow machine: the control for the main risk. Its holds and gaps are uneven; ours are regular and close.
- **5**, four equal gaps: does not say it arrives. **8**, longer and longer holds: rests longest 4 px off, like a mistake.
- **9**, eight stills: smooth again, and worse.
- **13**, the node stopping on each run: it says those runs were chosen. **20**, the veil in stills: the whole page changes tone three times.
- **22**, all lines of the monogram part way: weak copies of the last picture.
- **28**, hairlines on paper: they read as columns.

## Measured (`out/checks/`)

- `check`, all 12 acts, motion on: **0 faults**; durations 80 and 240, two curves; no act above 240 ms. Reduced: **0 faults**, no animation.
- An act during another is answered: `secondChoice`, `closesWhileOpening`, `opensWhileClosing` all true, nothing left over. `key`: 0 animations.
- 396 stills of random sequences of acts at 1440 and 390: no word over another, nothing off the screen, all on whole pixels.
- Reduced equals the last still, pixel by pixel, in 44 of 52 pairs. The other 8 are the Brand answers: they differ only in the artwork above, which my capture holds at its first still.
- Signature live, three runs: 1222 to 1230 ms and 576 to 597 ms for the first two stills (designed 1200 and 600; software renderer). It plays once in a visit, a scroll ends it, reduced never starts it.

**APCA** of the roles on a new ground (Lc):

| Pair | Lc |
| --- | --- |
| `text-inverse` on `surface-highlight` (sheet of slide, A4, board) | -104.7 |
| `mark-node` on `surface-highlight` | -47.9 |
| `text-primary` on `surface-page`, light (rings, edges) | 96.8 |
| `text-display` on `surface-page`, light (15 s) | 85.4 |
| `text-display` on `surface-page`, Brand (cover) | -86.5 |
| `mark-node` on `surface-page`, Brand (cover) | -48.8 |
| `border-structure` on `surface-page`, Brand (edges of the cover) | -53.0 |
| `mark-node` on `surface-page`, light / dark (node on the edge of its run, first still) | 45.1 with its ring at 96.8 / -48.1 |

## Risks

- **It may still read as a low frame rate.** The answer is a regular beat, whole pixels, gaps that close and one thing moving. Only the owner's eye can settle it.
- What is pushed goes its whole way, up to 148 px when a run is removed: the brief allows it, since it was there before and after, but a first step of 85 px is a jump.
- On a phone the dialog and the run put back have only 14 px of room, so they stand at 14, 6, 2, 0.
- The cover shows the four states of the lines of the Z. The lines between 15 and 7.34 s are no measures. Slide and A4 say so; the cover does not.
- The dark sheet of the A4 takes much toner.

## Cost as a system

Two durations, two curves and one small helper that closes gaps (it measures before and after). The generator must learn to compose the `linear()`. The 28 px should come from the line height token, or it breaks when the text is enlarged.

## Not verified

- **The feel at real speed**: I saw stills and timings, never the movement. No real phone, no 120 or 144 Hz screen (there the holds were only computed: 10, 10, 9 and 12, 12, 11 frames), no browser but Chromium.
- That 80 ms is close to film drawn "on twos" (83 ms) is craft knowledge, with no source here.
- Enlarged text was not tried.

## Faults of the kit

1. `tool.mjs`: on `read` and `fail` it seeks animations of `choose` that had already ended, so it notes words "40 px from its place". Not of the route; my strips skip them.
2. `KIT.md` says a curve is a `cubic-bezier()`, while `motion.js` also takes `linear()` and `steps()`.
3. The flat field kept traces of the letters. Fixed after the critique: the field was built again.
4. `dialog` does not pass what opened it: the route looks for `[data-ask]`.
5. `dialog` does not say when a key closed it.

## Needed

- The owner's look at real speed, on the computer and on a phone.
- No new face or image.

## Images (`out/`)

- Wide: `wide-1.png`, `wide-2.png`, `wide-3.png`
- Board: `stylescape-1920x1080.png`
- Strips, light and dark, motion on and reduced: `strips/<act>.png`, 13 acts, and `strips/signature.png`
- At rest: `pages/<page>-<theme>-<1440|390>.png`
- Still media: `cover-1200x630.png`, `cover-390.png`, `slide-1920x1080.png`, `slide-1280x720.png`, `a4.png`
