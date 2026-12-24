<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# System of the type foundations, 2026-12-23

- Skill: /sistema-progetta
- Commit: `d9f9a17` in the worktree `.claude/worktrees/type-foundations-landscape`, on `1f4f5f9` of the default branch. The texts of the test pages stand at `09bae16594ee`, the tokens and the contrast code at `d3f0c68`, both of `origin/main`.
- Answers: the brief `.ai-docs/reports/briefs/2026-12-23-type-foundations.md`, on the route of ADR 0032.

## Summary

- Eleven roles say what a text is. All that is read has one size, 18 px on lines of 28 (12 pt in A4), but for the paragraph where the author speaks in person, 24; titles take 24 and 30 px, 58 where Product and Brand open a wide page. Only a measured result rises: 58, 98 or 138 px, as tall as the two, three or four lines that prove it, and 58 on a phone.
- They are 13 tokens in DTCG 2025.10, named by role, with one value for each of five media: a wide window, a narrow one, a sheet, a slide, a cover. Nothing is built yet.
- Level: full, since it adds published tokens. No critic was launched here: `/direzione-critica` reads this design next. The user signed it on 2026-12-23.

## Goals

The criteria are those of the brief. "Seeded" names the fault put in on purpose, and what the check then said.

| # | Goal | Result | Seen in |
| --- | --- | --- | --- |
| 1 | No size outside a role | met: 0, on 34 renders: 22 in light and 12 in dark. Seeded: a paragraph at 17 px, refused as "outside a role" | `source/src/audit.py` |
| 2 | The benchmark of the network and `CONTRIBUTING.md` with the roles of the boot benchmark | met: one role added, `strong`, forced by the bold words of `CONTRIBUTING.md` and by the parts inside a part of the benchmark. Audited at 1440, 390 and 320 px, light and dark; in dark only the network page was looked at, at 1440 | `network-*.png`, `contributing-light.png`, `phone.png` |
| 3 | The quiet page is finished | not judged here: it asks a critic with an empty context | `contributing-light.png`, for `/direzione-critica` |
| 4 | Each claim has value, unit, what, sample, conditions, limits and method | met on the two pairs of the network, each fact with its line of the source; the method is the command named below them | `source/src/copy/network-claim.json` |
| 5 | Never bigger than the proof | met: beside its proof a claim is 0.1 to 0.5 px shorter. At 390 × 844 the first pair is whole in the first view, at 320 × 640 the first claim with its proof. Seeded: a claim at 170 px, refused | `source/src/audit.py` |
| 6 | The words come first | met: 0 characters differ but what the pages add or leave out, listed under "Limits". Seeded: "worst" changed to "best", refused | `source/src/copycheck.py` |
| 7 | Nothing lost when the reader changes the text | **missed once.** At 200%: 0 faults on 15 renders. With the reader's own spacing (lines of 1.5, letters 0.12 em, words 0.16 em, paragraphs of 2 em): one of 15. At 320 px "123 Mbit/s" breaks between figure and unit, and is 126 px tall over a proof of 121. No word is lost. Seeded: a table and a column too wide, refused | `source/jobs/audit-*.json` |
| 8 | Nothing lost without the script | met: the pages have no script. In the PDF every claim is one step, 52 px, over a proof of at least two lines | `print.png`, `cv.png` |
| 9 | Figures line up | met: ten digits of one width in each column. Seeded: proportional digits. The first form of the check passed them; it was written again, and then refused them | `source/src/audit.js` |
| 10 | Nothing without a use | met for every size. 16 px and 12 px of ADR 0031 had no page, and went to the user. On a cover `voice`, `strong`, `label` and `code` take the one size of its text, unseen | "Type" |
| 11 | What does not fit is seen | met: each case in two forms, chosen by the user | `tables.png`, `tables-wide.png`, `commands.png` |
| 12 | The first ten pages | later, by `/ricerca-analizza` | |

Goals 4, 8 and 11 were read or seen, and not proved by a check, so they have no seeded fault.

Asked of the user in this run: the six questions and the sign-off of "To decide and sign-offs".

## Non-goals

- The placing of a page: columns, margins and the gaps between parts. The pages here needed one, and it is a proposal to the space foundations, not a decision ("What goes to the space foundations").
- Components: a table, a command and a button appear as pages need them; none is specified.
- Charts, whose text the data foundations place. They find here their size, 18 px.
- Languages other than English, a density, and a high-contrast mode: not supported.
- Sizes for a text no page has: 16 px for controls and 12 px for secondary text (the user decided).
- The faces and the colours (ADR 0018, 0028, 0029), not reopened.

## Foundations

Terms: *tracking* is the space added between letters; the *cap height* is the height of a capital; *tabular* digits have one width, *proportional* ones each its own; *Lc* is the contrast that APCA measures. An *em* is the size of the text itself, a *rem* the size the reader sets, 16 px by default.

### A. One size for all that is read

- Drivers: the proof stays at reading size (ADR 0030); one size for a role (ADR 0094); a text named by what it is, not by how large.

| Option | Proof at reading size | One size for a role | Named by what it is |
| --- | --- | --- | --- |
| Status quo: the kit of the route, sizes written page by page | yes | no: its own pages differ | no |
| One size, told apart by face, weight and place (chosen) | yes: 18 px everywhere | yes | yes: six roles share it |
| A ramp of 12, 14, 16 and 18, as most systems of the landscape | no: conditions and limits go to 12 or 14 | no | no: "small" says how large |

- Why it wins: on the first driver, wholly. It loses on rank and on width: in a list of Product the dates and the codes are as loud as the names, and the two buttons of a panel take 359 px instead of 326. The rows are as tall as with 16 and 12 px (`small.png`). Accepted by the user.
- Risk: a dense product asks for a quieter text. The floors of ADR 0031 stay, and a smaller role is added with no break; the proof is the first screen of a product.

### B. The scale, by sixes, then by lines

- 18, 24 and 30: the text, the name of a part, the name of a whole. Then the claims, from the lines of their proof: ((n − 1) × line + 0.7275 × size) / 0.7, where 0.7275 is the cap height of Inter and 0.7 that of Barlow 1.408. For 18 on 28 it gives 58.7, 98.7 and 138.7: they are cut down to 58, 98 and 138. ADR 0032 has 59, 99 and 139, which are a third of a pixel taller than the proof.
- On a wide page of Product and of Brand the title is 58 px, a step already in the scale: a task and a work open the page, and no claim stands there. In Evidence it stays at 30, under its claims.
- Runner-up: a ratio, such as 1.25 or 1.333. Rejected: it gives sizes with no reason in the route, and a second system beside the lines. It would win if claims did not exist.

### C. A claim takes the step of its proof, and the value says which step it may take

- Measured on the 168 values with a unit of the five benchmarks, in Barlow Medium: at 138 px 89 of them are wider than the field beside the text, 528 px; at 98 px 4 are; at 58 px 4 do not fit a phone of 390.
- So the length of the value sets the most lines its proof may have: up to 3.8 em, four lines; up to 5.3 em, three; up to 9 em, two. Two claims that are compared have the same number of lines.
- A proof longer than four lines keeps the step of four. Its claim is then shorter than the proof, which the rule allows.

### D. On a phone one step, 58 px

- `claim-phone.png`: at 98 px "38 ms" is stronger, but 95 of the 168 values break in two lines and their letters overlap. The status quo, the script of the route, jumps from 139 to 99 px by itself at 390.
- 58 px holds every value but four, stays the largest thing on the page, and a claim is seen with its proof and with what it is compared to. It loses strength on short values. Accepted by the user in the brief: never taller, not equal.

### E. Weights

- Barlow 500 for every name and claim. Inter 400 for text, 500 for labels, 600 for `strong`. Seen side by side: a label at 600 makes each control shout, and at 500 two buttons still fit one row; inside a paragraph 500 is not found when scanning, and 600 is.
- No other weight, no italic and no capitals from a style (ADR 0030, 0031).

### F. Tracking, by the size at which it is seen

- 0 up to 40 px, −0.01 em from 41 to 80, −0.02 em above. It never goes below the drawing of the face up to 24 px (ADR 0031). On a slide and on a cover the size is the one seen: 1920 at 1280, 1200 at 390.
- In a claim the space between figure and unit loses 0.1 em, so that the two read as one value.

### G. Enlarged text

- A claim grows with the text of the reader, up to 18.5% of the width of the page, so that its value stays whole. At 200% it is 116 px at 1440 and 72 px at 390, and still the largest thing. Kept at 58 px it is as large as the title, 60, and rises no more (`enlarged.png`). The user decided.

### H. What is wider than the view

| Case | Chosen (the user decided) | Runner-up, and why not |
| --- | --- | --- |
| A table of figures | its columns stay, with the name of the row on a line of its own; under 368 px each value stands beside its label | scroll: of five columns two are seen, and nothing says that there are more |
| A table of words | each cell under its label, the name of the row in `strong`; on a wide page the names stand left of the text and nothing is hidden | scroll: at 390 px the first column alone is seen, and at 1440 the third is hidden |
| A command | it wraps, the rest of the line two characters in; what is copied is the whole line, tried at 390 px | scroll: the end of the command is hidden, and the end is where the option is |

They lose on length: at 390 px the table of the CI jobs is a long page. A table taken apart is still a table for a screen reader: at 1440, 390 and 320 px the browser gives the same tables, rows, row headers and cells, and where a column header is hidden its label is read in the cell (`source/jobs/accessibility.json`).

### Seen

- Before and after, on the page of the route: `before-after.png`.
- Evidence: `network-light.png`, `network-dark.png`; prose, `contributing-light.png`. Product: `product-light.png`, `product-dark.png`. Brand: `brand.png`. On a phone: `phone.png`.
- Paper: `cv.png`, `print.png`. Slides: `slides.png`. Covers: `cover.png`, `cover-claim.png`.
- Not proved: forced colours. The emulation of Chromium changed the ground and left the inks, so its image says nothing; it asks a computer with a contrast theme.

## Colour

No colour changes. The 90 values of the trial are those of `armorer/tokens/` at `d3f0c68`, 0 differ. The ink of each role:

- Up to 36 px `color.text.primary`; above it, `color.text.display`, on the page only.
- `label` alone may take `color.text.secondary`, a state or the inverse: they need weight 500.

Lc is measured by the Go of Armorer (`internal/contrast`), 63 pairs, each in `source/contrast/pairs.txt`. The worst ground of each ink:

| Ink | Light | Dark | Brand | Smallest use | Needs | Verdict |
| --- | --- | --- | --- | --- | --- | --- |
| `text.primary` | 91.0, on pressed | −94.7, on raised | −94.7, on raised | 18 px at 400, body | 75 | meets |
| | | | | 16 px at 400, in A4 | 90 | meets |
| `text.secondary` | 79.6, on pressed | −76.5, on raised | −76.5, on raised | 18 px at 500 | 70 | meets |
| | | | | 16 px at 500, in A4 | 75 | meets |
| `text.display` | 85.4 | −85.8 | −86.5 | 48 px at 500 | 40, at most 90 | meets |
| `text.inverse` | −92.1, on destructive pressed | 73.8, on the same | 73.8, on the same | 18 px at 500 | 70 | meets |
| | | | | 16 px at 500, in A4 | 75 | **misses** in dark and Brand |
| `state.error` | 70.8, on pressed | −71.8, on raised | −71.8, on raised | 18 px at 500 | 70 | meets |
| | | | | 16 px at 500, in A4 | 75 | **misses** |
| `state.warning` | 72.0, on pressed | −72.7, on raised | −72.7, on raised | 18 px at 500 | 70 | meets |
| | | | | 16 px at 500, in A4 | 75 | **misses** |
| `state.success` | 71.2, on pressed | −74.1, on raised | −74.1, on raised | 18 px at 500 | 70 | meets |
| | | | | 16 px at 500, in A4 | 75 | **misses** |

- By role, medium and theme: 210 rows, 11 miss, all `label` on a sheet (`source/contrast/roles.txt`): the inverse in dark and Brand, and each of the three states in light, dark and Brand.
- Paper has no raised ground and nothing pressed. On the page itself the three states meet 75 in light: 76.6, 77.9 and 77.0. Two still miss on a dark sheet, error and warning: −73.1 and −74.0 in dark, −73.8 and −74.7 in Brand.
- So a state word on a sheet takes `strong`, 16 px at 600, in every theme: it needs 70 and has 70.8 or more. The inverse on a pressed control has no use on a sheet.
- The thinnest margin is 0.8, `state.error` on pressed in light. A change of those colours measures them again: "Tests".

## Type

### Faces

| Face | Version | Licence | Roles |
| --- | --- | --- | --- |
| Barlow | 1.408 | OFL 1.1 | `name`, `title`, `heading`, `claim` |
| Inter | 4.1 | OFL 1.1 | `body`, `strong`, `label`, `data`, `proof` |
| Literata | 3.103 | OFL 1.1 | `voice` |
| JetBrains Mono | 2.304 | OFL 1.1 | `code` |

The files are those that the default branch approved, by their SHA-256. None is in this report.

**Font Weight Test** of ARC, due for Gold: each face against Barlow Regular, a reference of ARC, at equal size (`weight.png`, at high and at low contrast).

| Face at 400 | Height of the x | Stem | Ink |
| --- | --- | --- | --- |
| Barlow, the reference | 0.506 em | 0.071 em | 1.00 |
| Inter | 0.539, 1.07 times | 0.087, 1.22 times | 1.15 |
| Literata | 0.508, 1.00 | 0.093, 1.31 | 1.19 |
| JetBrains Mono | 0.550, 1.09 | 0.090, 1.27 | 1.03 |

None is smaller or lighter than the reference, so none needs an offset in the lookup. Against Liberation Sans, which has the widths of Arial, Inter has 0.99 of the stem and JetBrains Mono 0.87 of the ink, since each of its letters is as wide as the widest. The test asks an eye: `/direzione-critica` looks too.

### Roles

| Role | What it is | Face, weight | Figures and more |
| --- | --- | --- | --- |
| `name` | the name that opens a page of Brand or a CV | Barlow 500 | |
| `title` | the name of a whole: a page, a task, a work | Barlow 500 | lines balanced |
| `heading` | the name of a part, a group or a row | Barlow 500 | |
| `claim` | a measured result, with its unit | Barlow 500 | proportional; trimmed from capitals to base; never alone, always with a `proof` |
| `proof` | what a claim rests on | Inter 400 | trimmed as the claim |
| `body` | running text | Inter 400 | |
| `strong` | words to be found inside text; the name of a part inside a part | Inter 600 | |
| `voice` | the author in person: a quote, a thesis, an opening, a judgement; one paragraph | Literata 400 | |
| `label` | the name of a small thing: a control, a column, a state, a byline | Inter 500 | |
| `data` | figures to compare, and dates in a list | Inter 400 | tabular |
| `code` | commands, paths, and values as a machine writes them | JetBrains Mono 400 | no ligatures; inside another role it takes its size, weight and ink |

`body`, `proof` and `data` share their size and differ by what they are: they may part later with no page touched.

### Size and line, in px

| Role | Wide window | Narrow window | Sheet, A4 | Slide, 1920 × 1080 | Cover, 1200 × 630 |
| --- | --- | --- | --- | --- | --- |
| `name` | 138/140 | 48/52 | 85/88 | 276/280 | 92/100 |
| `title` | 30/36; 58/64 in Product and Brand | 30/36 | 27/32 | 60/72 | 92/100 |
| `heading` | 24/28 | 24/28 | 21/24 | 48/56 | 56/64 |
| `claim.2` | 58 | 58 | 52 | 117 | 158 |
| `claim.3` | 98 | 58 | 52 | 197 | 158 |
| `claim.4` | 138 | 58 | 52 | 277 | 158 |
| `voice` | 24/36 | 24/36 | 21/32 | 48/72 | 56/70 |
| `body`, `proof`, `strong`, `label`, `data`, `code` | 18/28 | 18/28 | 16/25 | 36/56 | 56/70 |

- A window is wide from 75 rem, where a claim beside its proof fits: 1200 px, or 2400 with text at 200%. It follows the text of the reader, and not the device.
- A sheet: 16 px is 12 pt. Its text is under the 18 px of ARC Gold; the size is the user's decision (ADR 0031). A sheet and a cover hold one step of claim, that of two lines.
- A slide is the wide window twice, seen at 1280 as 24 px. A cover is made for a feed: 56 px seen at 390 are 18.2.
- The line of a sheet is 25 and not 24: only from 1.51 times the size does one line part two paragraphs as W3C measures it (below).
- Lines of running text hold 34 to 67 characters at 1440, 56 in the middle; none passes 80. At 390 px the middle is 37.
- Line height is at least 1.5 for running text of three lines or more (ADR 0095). On a cover it is 1.25, over two lines at most.

### What goes to the space foundations

- Between paragraphs, one line: 28 px where the brief of space and shape asks 26.5; 25 where it asks 23.4. `voice` would need more than its line, 38.8 over 36, so it is one paragraph.
- Between a claim and its proof: one line beside it, 28 px; one size of text above it, 18 px. Between two pairs, two lines.
- Proposed, and not decided here: names stand left of one axis and text starts on it (`layouts.png`). It continues what the claim does, and leaves the text at one edge down the page. The runner-up, the heads over the text, is quieter and is what the route drew.

## Tokens

- **Tiers.** `primitive.family.*` and `primitive.weight.*`, then the roles. No primitive for sizes, on purpose: a size with a name of its own would be used without a role. No component token.
- **Grammar.** `type.<role>[.<lines>]`: a role is a word for what the text is; the number of a claim is the lines of its proof. A name never holds a size, a face, a weight or a product (the user decided).
- **Format.** DTCG 2025.10. Each role is a `typography` token: family, size, weight, letter spacing and line height, all five required. Size is in `rem` for windows, so that it follows the reader, and in `px` for the canvases; the format has no `pt` and no `em`. So the letter spacing is written as a length, and an output gives it back in em, divided by the size.
- **What the format cannot hold** (figures, trim, ligatures, balance, the space of a claim) stands in the token, in `$extensions`, under one key. The runner-up, a file of our own beside the tokens, would part one role in two places; ADR 0023 already foresees that the reader keeps extensions whole.
- **Modes.** A third modifier of the one resolver document, `medium`: `wide`, the default, `narrow`, `sheet`, `slide`, `cover`. It comes after `context`, so that a narrow window or a sheet brings the title of Product back. Every medium but `wide` values all it changes; a sheet, a slide and a cover value all 13 roles, or a text would take a size of the screen in silence. Runner-up, a second document for the type: rejected, since `context` would be declared twice.
- **Values.** 15 combinations of context and medium, 195 values: each resolves to the drawn one, and the files take the official schemas. Seeded: a style with no weight and a size in `pt`, both refused; a slide with a line of 1.6, 18 values refused.
- **Generation.** The CSS of `worktree-token-outputs`, not merged, gains for each role its properties and one class. `narrow` follows from the width, `sheet` also from printing, `slide` and `cover` from an attribute. The size of a claim there is the least of its token, the height of its real proof and the width of the view:

```css
.type-claim-4 {
  font-size: min(var(--type-claim-4-size), (3lh + 0.7275em) / 0.7);
}
```

`lh` and `em` in a font size are those of the parent, which holds the type of the proof. So a claim stays under its proof when the reader changes the lines, with no script. The token holds the number, so a tool with no `lh` still has the right size.

An excerpt of `source/tokens/type.tokens.json`:

```json
"claim": {
  "3": {
    "$description": "A measured result beside a proof of three lines, and as tall as it.",
    "$extensions": {
      "io.github.andreaaazo.armorer": {
        "figures": "proportional",
        "trim": "cap alphabetic",
        "wordSpacing": -0.1
      }
    },
    "$value": {
      "fontFamily": "{primitive.family.barlow}",
      "fontSize": { "unit": "rem", "value": 6.125 },
      "fontWeight": "{primitive.weight.medium}",
      "letterSpacing": { "unit": "rem", "value": -0.1225 },
      "lineHeight": 1
    }
  }
}
```

## Patterns and guidelines

| Rule | Done | Not done |
| --- | --- | --- |
| Name what the text is; the size follows | "Where monados is slower" is the name of a part: `heading` | "Where monados is slower" as `title`, since it matters more |
| Only a value measured, with its unit, is a claim | "38 ms", with 40 packets, the line and what is simulated | "Half the time" as a claim |
| Write the proof first, then count its lines | the upload has three lines, so `claim.3` | `claim.4`, and a sentence added to reach four lines |
| Two claims compared have one height | "388 Mbit/s" and "123 Mbit/s", three lines each, the loser as tall as the winner | the slower value at 58 px |
| A value too long takes fewer lines, not smaller type | "388 Mbit/s", 4.3 em, takes three lines | the same at 138 px, over the edge of the field |
| `strong` finds, `label` names | "**Signing Key**" in a sentence; "Usual fix" over a cell | a whole paragraph in `strong` |
| `data` where digits are compared | a column of speeds, the dates of a list | a year inside a sentence |
| The author speaks in `voice`, in one paragraph | "Read it as a comparison between two systems on one machine, not as the speed of yours." | the method of a benchmark in Literata |
| A page with no result is quiet | `CONTRIBUTING.md`: nothing over 30 px | its title at 58 px, to fill the page |

## Governance and doors

- **Version.** Armorer is at 0.x with no consumer (ADR 0011). A new role is a minor version. A changed size of a role is a minor version too, named in the changelog with its page before and after, since it moves the lines of whoever uses it. From 1.0.0 a rename, a removal or a change of meaning is a major one.
- **One-way doors, from 1.0.0:**

| Door | Plan |
| --- | --- |
| The names `type.*`, and the numbers of `claim` as lines | an alias with `$deprecated` for one major version; the reader gains `$deprecated` before 1.0.0 (ADR 0023) |
| The modifier `medium` and its five words, and the attribute that chooses them | the same; a new medium is an addition, and values all 13 roles |
| The key and the members of `$extensions` | a schema of ours; a member is added, never given a new meaning |

- **Contribution.** A need names its text, the role it tried and why it fails. `/sistema-progetta` judges it, the owner signs. A second page with the same need is evidence; a taste is not.
- **Health**, on the first ten pages: sizes written by hand; words changed to fit; pages with a claim and without.

## Pre-mortem

A year later the pages fight these foundations. The likeliest reasons:

1. **The proof does not come in two, three or four lines.** Whoever writes adds words to reach a step. Changed: the value and not the taste sets the most lines, a longer proof keeps the step of four, and the check counts the lines that are there.
2. **One size makes Product too loud.** Someone writes 14 px by hand. Changed: the check refuses a size outside the roles, and the way to ask for a role is written with what it needs. It may still hold: only a real screen tells.
3. **An output with no `lh`, no container and no trim draws claims wrong**, as Qt or Figma. Changed: each claim has its number in the token, and the formula only guards it. In the browser: Chromium 159 alone was tried.

## Tests

| Test | Level | Confirms |
| --- | --- | --- |
| The official suite and schemas, for the four new types | unit, `internal/dtcg` | the format |
| Each role in each combination of context and medium, against signed values; each canvas names all 13 roles | unit, `tokens/` | "Size and line" |
| The size of a claim against the formula, from the cap heights of the two faces | unit, `tokens/` | B: no claim is taller than its lines |
| Line height of at least 1.5 for `body`, `proof`, `voice`, `data` and `code` outside a cover | unit, `tokens/` | ADR 0095 |
| The Lc of each ink on each ground against the lookup, at the size and weight of each role and medium; the state words of a sheet at 600 | unit, `tokens/` with `internal/contrast` | "Colour"; a changed colour fails here |
| The class of each role in the pinned browser: size, line, weight, tracking, digits of one width | browser, with the unit tests | the CSS |
| Claims under their proof on the network page, at 1440, 390 and 320 px, at 200% and with the reader's spacing; a claim with no proof and a size outside the roles, refused | browser, CI | the rule of the route |
| Each generated file byte for byte | the check of `task generate` | one source |

Each has its seeded fault. For a person: whether the quiet page looks finished, and forced colours on a real contrast theme.

## Plan

The fonts come first, by the plan of the default branch. Then, each a pull request that is green and reverted alone:

1. **The reader.** `internal/dtcg` reads `fontFamily`, `fontWeight`, `dimension` and `typography`, aliases inside a composite included, and keeps `$extensions` whole. Files: `internal/dtcg/`, its expected results. Tests: the suite, the schemas.
2. **The tokens.** `tokens/type.tokens.json`, `tokens/context/product.tokens.json`, the title in `tokens/context/brand.tokens.json`, `tokens/medium/`, the resolver document, from `source/tokens/`, with a schema for `$extensions`. Tests: values, formula, line height, contrast.
3. **The style sheet.** The properties and the class of each role, the narrow view, print and the attribute of the canvases, in the generator and in `tokens/generated/`. After the CSS of the colours is merged. Tests: the browser.
4. **The check of the pages.** The audit of this report, written again for CI, on the network page: a claim with no proof and a size with no role are refused.
5. **The resolved views in JSON**, with the medium and the letter spacing in em. After the JSON of the colours.

## To decide and sign-offs

| Question | Recommendation | Answer of the user, 2026-12-23 |
| --- | --- | --- |
| With enlarged text, does a claim grow or stay? | grow: kept at 58 px it is as large as the title | it grows |
| Tables on a narrow view | all in view, no scroll to the side | all in view |
| A command wider than the view | wrap, the rest two characters in | it wraps |
| 16 px and 12 px, which no page needs | leave them out; the floors of ADR 0031 stay | out for now |
| The names, a one-way door from 1.0.0 | `type.<role>`, `claim` by lines, `medium` with five words | as proposed |
| A line for the bar of `sistema-progetta`: "A check proves a criterion only once a seeded fault made it fail: one fault for each criterion it proves, named in the report with what the check said." | add it: the check of the digits said "0 faults" on proportional ones (goal 9) | added |
| **Sign-off of the type foundations**, with the miss of goal 7 and the state words of a sheet told | sign | signed |

## Independent critique

- Level: full. `PENDING`: the critics of `/direzione-critica` read this design, as `.ai-docs/critique.md` says for the full level. The ADRs 0096, 0097 and 0098 say so too.

## Sources

Read on 2026-12-23:

- Design Tokens Format Module and Resolver Module 2025.10, `www.designtokens.org/tr/2025.10/`, Dimension 8.2, Font family 8.3, Font weight 8.4, Typography 9.8; the official schemas, by the SHA-256 of the branch `worktree-official-schemas`.
- ARC, Public Beta Draft, and its page "Visual Readability of Text Contrast", `readtech.org/ARC`: the levels, the lookup, the use cases and the Font Weight Test.
- The formula of APCA through `internal/contrast` at `d3f0c68`; no code or data of APCA was opened.
- The fonts, by their own tables: cap height, height of the x, outlines, widths.
- The briefs of space and shape (`c954c74`), of data (`b3e11fe`) and of composition (`4a5eb64`), and the CSS of the colours (`c212c34`), on branches not merged: constraints, to be read again when they are.
- `CONTRIBUTING.md`, `monados/docs/benchmarks/network.md` and `boot.md` at `09bae16594ee`.

Tools: Chromium 159.0.8154.58, driven by `source/src/shoot.mjs`; Python with fontTools and jsonschema; Go 1.27.5; ImageMagick and Poppler. How to make each render again: `source/README.md`.

Limits:

- The network page shows the newest of the entries of its history, and adds the two pairs of claims. `CONTRIBUTING.md` leaves out two diagrams, says so in their place, and shows as words five placeholders that Markdown keeps in code.
- The pages of the boot benchmark, the CV and the first slide keep the words and figures of the route, measured on 14 December; the network page has those of 23 December.
- Seen in one browser, on one computer, on renders. In dark, prose and the phone were audited and not looked at. No person was asked. Other browsers, a screen reader, a printed sheet and a projector were not tried.
- The two claims of the cover have proofs of two lines; no cover with three was tried, and the brief of composition decides what a cover holds.
