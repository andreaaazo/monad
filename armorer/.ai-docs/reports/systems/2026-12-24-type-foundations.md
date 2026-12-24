<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# System of the type foundations, 2026-12-24

- Skill: /sistema-progetta
- Commit: `e0cf796` in the worktree `.claude/worktrees/type-foundations-landscape`. The tokens of the colours, the contrast code and the official schemas are those of `origin/main` at `681262d`.
- Answers: `.ai-docs/reports/crits/2026-12-24-design-systems-type-foundations.md`, findings 1 to 20, "ready with fixes". `.ai-docs/reports/systems/2026-12-23-type-foundations.md`, "the first round" below, stays as the photo of its day.

## Summary

- The fixes of the crit. The eleven roles, the 13 tokens, their names and their sizes are those signed on 2026-12-23.
- What changed: a claim is measured on the lines really beside it, and a proof of one line makes none; each style carries its ink; every medium keeps its figures and its trim; the cover shows its result; code, notes, lists and tables read better on a phone; the checks refuse an added word and a false value.
- 149 renders audited, 3 faults, all in one: the miss at 320 px that the user has accepted. 195 token values, 0 faults. 273 rows of contrast, 11 misses, all `label` on a sheet. 40 seeded faults, each refused. Level: full, with no new crit, since it makes the fixes of a crit "ready with fixes". The user signed it on 2026-12-24.

## Goals

Terms: a *seeded* fault is one put in on purpose, to see whether the check refuses it. *Audited* means read by `source/src/audit.js` in the browser; *seen* means looked at by eye.

### The twenty findings

| # | Fix | Seen or proved in |
| --- | --- | --- |
| 1 | a claim takes the least of its step and of the real height of its proof; on a narrow window a proof is at most 28 rem wide; a proof of one line makes no claim (ADR 0101) | audited on 149 renders, the page of short proofs among them, at six widths, at 200% and with the substitute font |
| 2 | the cover of a page with a result shows it; a title alone only for a page with none | `covers.png`, at 390 px |
| 3 | the third slide says "by cable", the line of 20 ms and its date; each value of the cover its boots | `slides.png`, `covers.png`; the table of claims below |
| 4 | each override holds the whole token, description and extensions; the check replaces the whole token | `source/src/check.py`: 195 values, 0 lost; four seeds on extensions and descriptions |
| 5 | the words of every page are compared with their source, an addition only from a list with its reason; the value and sample of each claim with its cell | `source/src/copycheck.py`, 13 pages, 20 claims, nine seeds |
| 6 | 42 px and not 28 between a claim and its proof, the node 12 px from both; 84 on a slide, 64 on a cover, 27 pt on a sheet | `before-after.png`; audited: at least 8 px on both sides |
| 7 | the width of a claim comes from the inner width of the window; the audit refuses a value on two lines | audited at 320 and 390 px, at 200% |
| 8 | one rule for the ink, by the size as seen, written in each style (ADR 0102) | `source/contrast/roles.txt`; the audit reads the drawn colour of each text |
| 9 | the kept images have true colours; 68 pixels, one for each surface of each piece, are equal to their token | `source/trials/colours.py`; the same images cut to 24 colours: 13 refused |
| 10 | prose, Product and three phone views at scale factor 2, cut at 1:1 | `text-2x.png`, `phone-2x.png`: edges clean, nothing moves |
| 11 | the version of a changed size is named with its decision, ADR 0099 | "Governance and doors" |
| 12 | the thirteen styles in the five media, with names, sizes, ink and real words; the audit knows a role by its class | `specimen.png`, `specimen-canvas.png` |
| 13 | in a list half a rem before a command and a line after it; a note hangs under itself on a wide window, and takes a line of its own on a narrow one | `contributing.png`, `phone.png`, `before-after-phone.png` |
| 14 | wide from 75 rem included, narrow under it | audited at 1199 and 1200 px |
| 15 | code breaks after `/`, `:` or a space, and inside a word only when nothing else fits | `before-after-phone.png`; the five commands copied at 1440, 390 and 320 px are as written |
| 16 | the sentence to the owner left the CV, and each measure has its date | `cv.png`; what the CV lacks is in "Limits" |
| 17 | when a table stacks, its head is read by a screen reader and not drawn, and each cell says its column in `label` | `phone.png`; the browser gives the same tables, heads and cells at 1440, 390 and 320 px |
| 18 | curly marks in prose, straight in code | the audit refuses a straight mark outside code |
| 19 | the script of the Font Weight Test is kept, and so are the seeds | `source/trials/weight.py`: the same measures; `source/src/seeds.sh`, `token_seeds.py`, `contrast/seeds.py` |
| 20 | the resolver keeps the descriptions of `theme`, `context` and the primitives | the check refuses a lost one |

### The goals of the brief

| Goal | Result | Checked on | Not checked |
| --- | --- | --- | --- |
| No text outside a role; each role as signed | met: 0 | 48 renders in light, 25 in dark | the canvases in dark: they have one appearance |
| Never bigger than the proof | **missed once**: "123 Mbit/s" at 320 px with the reader's spacing, 126 px over 121. In the 148 others 0 | light, dark, 200%, reader's spacing, substitute font | Firefox and Safari |
| Nothing lost when the reader changes the text | no word lost. In the same render "388 Mbit/s" and "123 Mbit/s" break between figure and unit | 200% and spacing, 1440, 1024, 390 and 320 px | text over 200% |
| The words come first | met: 0 words of no source | the 13 pages | the specimens, which are samples |
| Each claim has its proof | met, but for a cover, which leaves limits and method to its page (ADR 0100) | the 20 claims below | |
| Figures line up | met | every table audited | |
| Paper | met: the CV is one sheet; the PDFs hold every word but the heads of columns that are not drawn | `print.png`, `cv.png`, the PDFs of ten pages | a printed sheet; a cover, which is an image, and on A4 is cut at its right |
| The quiet page is finished | met by the crit, on the page in light at 1440 px | | |
| The first ten pages | later, by `/ricerca-analizza` | | |

### Every claim, and where its facts are said

"Proof" is the text of the claim; "beside" the same page or slide.

| Render | Claims | Sample | Conditions | Limits | Method and date |
| --- | --- | --- | --- | --- | --- |
| Network, first pair | 38 ms, 405 ms | proof | proof of the first | proof of the second | beside |
| Network, cable | 388 Mbit/s, 123 Mbit/s | proof | proof of the first | proof of the second | beside |
| Boot | 7.34 s, 15 s | proof | proof of the first | proof of the second | beside |
| Boot, where it is slower | 83 ms, 35 ms | proof | proof | beside | beside |
| Short proofs, a trial | 74 ms, 31 ms | proof | beside | beside | beside |
| Slide 1 | 7.34 s, 15 s | proof | proof of the first | proof of the second | beside |
| Slide 2 | 388 Mbit/s, 123 Mbit/s | proof | proof of the first | proof of the second | beside |
| Slide 3 | 74 ms, 31 ms | proof | proof | beside | beside |
| CV | 7.34 s, 15 s | proof | proof | beside | beside |
| Cover | 7.34 s, 15 s | proof | beside | on the page (ADR 0100) | on the page (ADR 0100) |

## Non-goals

- Those of the first round: the placing of a page, components, charts, other languages, 16 and 12 px, the faces and the colours.
- Left to the space foundations, and named by the crit: a window between 391 and 1199 px, the column of names of a wide table, the empty left of a page with no result.

## Foundations

Those of the first round stand. What this round adds:

### A claim on its real lines (ADR 0101)

- On a wide window and on a canvas the box of a claim is as tall as its proof, and the claim is never larger than that box allows. The step of the token is still chosen by the lines.
- On a narrow window the claim stands over its proof: it takes two lines at most, and the inner width divided by 4.9, the width in em of the longest value that has to stay whole.
- Two claims compared have the same number of lines, or they would have two sizes: the audit refuses it.
- Runner-up: to keep the formula on the number of the name, and cap the width of the proof. It is what the crit tried, and it holds on a narrow window; beside a short proof on a wide one it does not.

### The gap and the node

- 42 px is one line and a half. The figure and its lines are still one block, and the node is at the same distance from both (`before-after.png`).
- **Provisional.** The route of space and shape, signed on 2026-12-24 on a branch not merged, puts half a line between a claim and its proof and the node at the end of the proof. When it is merged the space foundations decide the gap and the node; the size of a claim does not depend on them.

### Seen

- Evidence: `network-light.png`, `network-dark.png`, `boot.png`; prose, `contributing.png`. Product: `product.png`. Brand: `brand.png`. On a phone: `phone.png`. Enlarged, and with the reader's spacing: `enlarged.png`.
- Paper: `cv.png`, `print.png`. Canvases: `slides.png`, `covers.png`.
- The choices of the first round are not drawn again: `layouts.png`, `claim-phone.png`, `tables.png`, `tables-wide.png`, `commands.png`, `small.png` and `weight.png` stay in its folder. Their colours lie a few units from the tokens, nine in the pixel that the crit read (finding 9).

## Colour

No colour changes. The ink of each style, over 36 px as seen `text.display`, up to 36 `text.primary`:

| Role | Wide | Narrow | Sheet | Slide, seen at 1280 | Cover, seen at 390 |
| --- | --- | --- | --- | --- | --- |
| `name` | display | display | display | display | primary, 30 px |
| `title` | primary; display in Product and Brand, 58 px | primary | primary | display, 40 px | primary, 30 px |
| `heading`, `voice` | primary | primary | primary | primary, 32 px | primary, 18 px |
| `claim` | display | display | display | display | display, 51 px |
| all that is read | primary | primary | primary | primary | primary |

- `label` also takes the secondary ink, the inverse and a state; `strong` a state.
- Contrast of the 273 rows, each ink on each ground it may meet, with the size as seen and the weight of its role (`source/contrast/roles.txt`; the 63 pairs are those of the first round, equal byte for byte):

| Ink | Worst in light | Worst in dark | Worst in Brand | Needs | Verdict |
| --- | --- | --- | --- | --- | --- |
| `text.primary` | 91.0 | −94.7 | −94.7 | 75 at 18 px, 90 for 16 px in A4 | meets |
| `text.display` | 85.4 | −85.8 | −86.5 | 40, at most 90 | meets |
| `text.secondary` | 79.6 | −76.5 | −76.5 | 70 at 18 px, 75 in A4 | meets |
| `text.inverse` | −92.1 | 73.8 | 73.8 | 70 at 18 px, 75 in A4 | **misses** in A4, dark and Brand |
| `state.error` | 70.8 | −71.8 | −71.8 | 70 at 18 px, 75 in A4 at 500 | **misses** in A4 as `label` |
| `state.warning` | 72.0 | −72.7 | −72.7 | the same | **misses** in A4 as `label` |
| `state.success` | 71.2 | −74.1 | −74.1 | the same | **misses** in A4 as `label` |

- The 11 misses are all `label` on a sheet, on grounds that paper does not have. As in the first round, a state word on a sheet takes `strong`, which meets 70 everywhere: its nine rows are now measured.
- An ink belongs to a style at its default size. A title of 30 px at 200% is 60 px in `text.primary`, Lc 96.8 on light; the title of a cover opened at 1200 px is the same. Both pass the 90 that ARC gives as the most for large text, and are accepted (ADR 0102).

## Type

Faces, licences, roles, sizes and lines are those of the first round, "Type". Two of its lines are corrected here:

- "Its value stays whole": at 200% it does, at 320 px too. With the reader's spacing at 320 px it does not.
- The substitute font: while the fonts load, or when they do not, Liberation Sans, Liberation Serif and Liberation Mono or their twins take their place, sized by `size-adjust` to the width of each face (101, 107, 116 and 100%; 102 for the bold of Inter). The lines break where they did, and a claim is up to 3% shorter than its proof.

The Font Weight Test, run again with the kept script, gives the same four rows: no face is smaller or lighter than Barlow Regular.

## Tokens

- Names, tiers and media: ADR 0097, unchanged. The files: `source/tokens/`.
- In the DTCG Resolver the last token replaces the whole of the one before. So each value for a medium or a context holds its description, its extensions and all its members.
- One member more in `$extensions`, `ink`, the name of a token of the colours (ADR 0102):

```json
"title": {
  "$description": "The name of a whole: a page, a task, a work.",
  "$extensions": {
    "io.github.andreaaazo.armorer": {
      "ink": "color.text.display",
      "wrap": "balance"
    }
  },
  "$value": {
    "fontFamily": "{primitive.family.barlow}",
    "fontSize": { "unit": "rem", "value": 3.625 },
    "fontWeight": "{primitive.weight.medium}",
    "letterSpacing": { "unit": "rem", "value": -0.03625 },
    "lineHeight": 1.1034
  }
}
```

- The descriptions of the claims say what holds everywhere: "A measured result with a proof of four lines: as tall as they are, never taller."
- The files take the official schemas, now in the default branch.
- What the style sheet writes for a claim. The box is a size container as tall as the proof, and 0.7 is the cap height of Barlow:

```css
.type-claim-4 { font-size: min(var(--type-claim-4-size), 100cqh / 0.7); }

@container page (width < 75rem) {
  .type-claim-4 {
    font-size: min(
      var(--type-claim-4-size),
      (1lh + 0.7275em) / 0.7,
      (100cqi - 2 * var(--side)) / 4.9
    );
  }
}
```

- In print Chromium 159 leaves empty a slide whose claim is a size container. A slide and a cover therefore take the step alone in print; the PDF is equal to the screen but for the edges of the letters. This fault was made and found in this round.

## Patterns and guidelines

The rules of the first round stand. Added or changed:

| Rule | Done | Not done |
| --- | --- | --- |
| A proof of one line makes no claim | "0.29 s" in the table of the clocks | "31 ms" at 58 px over "Median of 5 silences." |
| A cover shows the result, or a quiet title | 7.34 s and 15 s, each with its three boots | "in half the time" at 92 px |
| A note after a command is told from it by its place | under its own `#`, or on its own line | wrapped where a command wraps |
| Code breaks where a person would | `git@github.com:` then `andreaaazo/monad.git` | "mona" and "d.git" |
| A cell that lost its column says it | "Rule" over the rule, at 390 px | "Part" and "Rule" once, over nothing |

## Governance and doors

- **Version.** Armorer is 0.x with no consumer (ADR 0011). From 1.0.0 a changed value of a type token is a minor version, with its page before and after in the changelog, and a changed colour a patch (the user decided, ADR 0099). An `ink` that changes name is a changed value of the type.
- **One-way doors, from 1.0.0:** those of the first round, and with them the member `ink`. A member is added, never given a new meaning. The alias with `$deprecated` covers a name, and not a member: the schema of the extensions carries its own version before 1.0.0.
- Contribution and health: as in the first round.

## Pre-mortem

The three reasons of the first round stand. This round adds one: **the check of the words becomes a list of excuses.** Each addition is allowed with a reason, and a list that grows is read by nobody. Changed: an entry that no page uses is refused, and the facts of a claim are held to their source apart from the list.

## Tests

Those of the first round, with these changes:

| Test | Level | Confirms |
| --- | --- | --- |
| Each combination of context and medium, the whole token replaced, its extensions and description included | unit, `tokens/` | finding 4 |
| The ink of each style against its size as seen, and its Lc on each ground | unit, `tokens/` with `internal/contrast`, in the rules that the branch of the contrast pairs brings | ADR 0102 |
| A claim under its real proof; one line refused; a pair of one size; a value whole; the node clear on both sides; the margins of a canvas | browser, CI | ADR 0101, findings 1, 6 and 7 |
| Every page at 1199 and 1200 px | browser, CI | finding 14 |
| The words of a page against its source, and each claim against its cell | CI | finding 5 |
| A slide in PDF has its text | browser, CI | the fault of this round |

The seeds, each refused:

- **The audit, 17** (`source/jobs/seeds.json`): a size, a line, a weight, a tracking, a face, an ink, no role, a claim too tall on a wide and on a narrow window, a proof of one line, a value on two lines, a pair of two sizes, a node too near, a page too wide, a line too long, digits of several widths, a sheet too full. The first said "claim 38 ms: taller than its proof, 119 over 97.09".
- **The tokens, 10**: a value changed, taken away, in points; another weight; a role missing from a medium; extensions taken away, changed, added; the description of a style and of `theme` taken away.
- **The words, 9**: a sentence added to a copied page and to a written one, a word removed, a word changed, a value changed twice, two values swapped, a sample changed, conditions taken away.
- **The contrast, 3**: a slide title in `text.primary`, a label of 14 px, `strong` at 500 on a sheet.
- **The colours of the images, 1**: three images cut to 24 colours, 13 pixels refused.

## Plan

The five increments of the first round, in their order, with what changes:

1. **The reader**, unchanged: `internal/dtcg` reads `fontFamily`, `fontWeight`, `dimension` and `typography`, and keeps `$extensions` whole. The official schemas are already in the default branch.
2. **The tokens**, from `source/tokens/` of this report: the schema of `$extensions` has `ink`, which must name a token of the colours. Tests: values, whole tokens, formula, line height, ink and contrast.
3. **The style sheet**: the two rules of a claim above, the substitute faces, the print of the canvases. The gap and the node wait for the space foundations. Test: the browser.
4. **The check of the pages**: `audit.js` and `copycheck.py` of this report, written again for CI, with their seeds.
5. **The resolved views in JSON**, with the ink of each style.

## To decide and sign-offs

| Question | Recommendation | Answer of the user, 2026-12-24 |
| --- | --- | --- |
| A proof of one line | no claim: the value stays in the text or in a table | no claim (ADR 0101) |
| Where the ink of a style is written, a one-way door from 1.0.0 | in the style, for each medium | in the style (ADR 0102) |
| **Sign-off of the corrected foundations**, with the miss at 320 px, the state words of a sheet, the provisional gap and the one browser told | sign | signed |

## Independent critique

- Level: full, as the work it fixes. No subagent ran: this run makes the fixes of a crit "ready with fixes", which asks no new crit (ADR 0016).

## Sources

- The crit and the first round, with their folders.
- `origin/main` at `681262d`: `tokens/`, `internal/contrast`, the official schemas of DTCG 2025.10; for the resolver, the copy read on 2026-12-23.
- The pages: `CONTRIBUTING.md`, `network.md` and `boot.md` at `09bae16594ee`; the first run of the network with the names at 83 and 35 ms, at `ae983a5`; the disks at `cc16bf0`; the words of the signed route, in `source/src/copy/route.md`.
- Four branches not merged, read as constraints on 2026-12-24: space and shape, contrast pairs, token outputs, level references.
- Tools: Chromium 159.0.8154.58, driven by `source/src/shoot.mjs`; Python with fontTools, jsonschema; Go 1.27.5; ImageMagick, Poppler, and OptiPNG, which packs the images with no loss. How to make each render again: `source/README.md`. The seventeen images it makes by itself were made again from that folder alone, and no pixel differs; `print.png` is joined by hand.

Limits:

- The benchmark of the network was measured again after these pages were written: their figures are those of `09bae16594ee`, and the date is on each.
- The CV has no experience, education or contacts: the owner adds them.
- One browser, on one computer, on renders. Not tried: Firefox, Safari, a screen reader, forced colours on a real theme, a printed sheet, a projector. In dark, the network page, Product and Brand were looked at, and the others audited.
- At 1024 px the audit ran on the light pages alone, at the default size, at 200%, with the spacing and with the substitute font.
- The substitute font was tried on the pages and the slides; a sheet and a cover carry their letters inside.
