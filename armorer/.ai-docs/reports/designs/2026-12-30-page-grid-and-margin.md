<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of the page grid and its margin, 2026-12-30

- Skill: /progetta
- Commit: `6ea91517`, main.
- Designs pieces 3 and 6 of `.ai-docs/reports/systems/2026-12-26-space-and-shape-rules-3.md`, "Plan"; ADR 0160, which wins on lines of ADRs 0145 and 0159.

## Summary

- **From a window of 56 rem the column of the claims takes what the proof leaves, from 20 rem to 33, and the margin grows from there to 75 rem.** The proof is always whole, and the text jumps once while a window grows, not twice.
- **One token is born, `page.claims`; one goes, `window.stack`.** Where: `tokens/`, `internal/css/`, `cmd/generate/`, `docs/web.md`, `docs/program.md`, `CHANGELOG.md`. Two increments: the grid, then the margin. The draft of both is whole and tried, in `2026-12-30-page-grid-and-margin/source/`.
- Level: **full**, by "The level of a run" of `.ai-docs/critique.md`: a published token is added, and one removed.

A *claim* is a measured result in large type. Its *proof* is the text beside it that says how it was measured. The *seam* is the half line between them, where the title and the table start too. The *measure* is the longest line that is read, 32 rem. A *part* is a piece of a page, as wide as the page less its margins.

## Goals

The problem: today, while a window grows, the text of a page that proves moves twice, by 334 px at 896 and by 246 at 1200, and what starts on the seam gets narrower both times.

| Goal | How it is told | On the draft |
| --- | --- | --- |
| The proof has its whole measure wherever a claim stands beside it | `TestThePageToCopyHoldsWithThePackageAlone`, `TestAClaimIsWholeAndNeverTallerThanItsProof`; `source/sweep.mjs` | green; 512 px at each width from 896 to 1920 |
| No proof gets narrower while a window grows, and the text jumps once | `source/sweep.mjs`, each pixel from 320 to 1920 | one jump, 348 px at 896. There the title goes from the whole page to the seam, and its box is narrower, as today |
| The margin has one form, and no step | the same tests, and `TestWriteGrowsALengthFromOneWidthToTheOther` | 18 px to 896, 34 at 1024, 55.9 at 1199, 56 at 1200 |
| It holds with text at 200% | `TestThePageToCopyIsAsWideAsAPhone` at 320 px | margin 36 px, nothing scrolls to the side |
| No context changes a length | `TestNoContextChangesALength` | green |
| A program knows how the margin grows, since a view has only its two ends | `TestAWebPageAndAProgramAreToldHowTheMarginGrows` | green |

**The request, held up to the facts.**

- **Pieces 3 and 6 are one design.** The room of the pair at 56 rem depends on the margin there: names 20, half a line 0.875 and measure 32 are 52.875 rem, and the window leaves 1.56 at each side. The signed margin has 2.68 there, and cuts the proof to 476 px.
- **"53" and "938 px" of the old design fall.** 53 is that sum rounded up: the room of a **part**, and it stays so for an article or a card. A page has it from a window of 56 rem, with a margin of 1.125. 938 px is the width where the pair fits with the signed margin. ADR 0159, later, puts the claim beside its proof from 56.
- **`window.seam` stays.** The size of a claim changes with the window, and a style sheet cannot ask the width of a part that nobody declared as a container.
- **`window.stack` had one reader,** the page to copy of `docs/web.md`, with the sentence that explains it. Its 23 rem are the width of that table, 321 px, with its two margins, 357; another table wants another number.

The questions and their answers: "To decide".

## Non-goals

- **`docs/slide.md`, a slide, a cover and A4:** ADR 0088 gives a slide and a cover no `page.*`; A4 only gains `page.claims`, 290 px, as wide as its names.
- **To read, to set and to work,** the other compositions of ADR 0145: they come with their first component.
- **A page that changes form by its own room** (`@container`): ADR 0159 names when.
- **A class for the pair in the package:** the page to copy is still the only place of its rules.

## Choices

Weights, in this order: the proof whole; no text narrower and one jump; the air of the signed design; few names.

### 1. Where the margin starts to grow

Options measured on the page to copy, at each pixel.

| Option | Whole proof | One jump | Air at 768 px | Names |
| --- | --- | --- | --- | --- |
| Status quo: a step of 38 px at 1200 | yes | **no** | 18 px | none |
| As signed: from 20 rem to 75 | **no:** 476 px at 896, whole from 938 | yes, 334 px | 37 px | one more, `window.least` |
| The same, then down to 18 px at 896, and up again | yes | yes, but the margin falls from 43 px to 18 (inferred from its values) | 37 px | one more |
| **From 56 rem to 75** (chosen) | yes | yes, 348 px | 18 px | none |

- **Why it wins:** on the first two drivers together, and on the names. **It loses on the third:** from 390 to 895 px there are 18 px where the signed design has 21 to 43, and at 768 it is seen. That a whole proof is worth more than that air is a judgement, to try with people, and not a thing proved.
- **Rejected:** as signed, on the first; it would win if the claim stood over its proof up to 58.5 rem, against ADR 0159. The one that falls, on the second: a margin that gets smaller while the window grows has no reason one can tell.
- **The strongest case for the runner-up:** the signed slope cuts the proof by 36 px at the most, between 896 and 937 px, and gives air to every tablet. It holds until a proof takes one line more there: then the claim is shorter than its proof, the fault ADR 0159 mended.
- **Risks:** a scroll bar of 15 px leaves the proof 511 px of 512 at 896, as today; ADR 0159 accepted it. With `overflow: scroll` on the page, `100vw` is less that bar (CSS Values 4), and the margin starts to grow 15 px later (tried, "Tests").
- **Confirmation:** `TestTextStandsInsideTheMargins`, red with a narrow margin of 1.6 rem.
- **Critique:** `PENDING`: the critics of `/revisiona`.

### 2. How the column of the claims grows

- **Drivers:** 1. title, table and pairs start on one line; 2. it follows the part, since the pair stands in parts too; 3. little to copy.

| Option | One line | Follows the part | To copy |
| --- | --- | --- | --- |
| Status quo: `--page-names`, by context and medium | yes | no | nothing more |
| **`clamp(20rem, what is left, 33rem)`, in the page** (chosen) | yes | yes | one rule |
| A track, `minmax(20rem, 33rem)`, beside one of 32 rem | **no:** the title and the table are outside the grid | yes | nothing more |
| The style sheet writes `--page-claims` by the window, as the margin | yes | no | nothing |

- **Why it wins:** it alone has the first two. It costs one property, `--claims`, that a page copies.
- **Rejected:** the track, on driver 1, tried: at 1024 px the title and the table start 110 px before the proofs, since they cannot read how wide a track is. With the proof as `minmax(0, 32rem)`, as today, it is also cut, to 318 px at 896 and 414 at 1024. It would win if each piece of a page stood in one grid. The style sheet, on driver 2: in an article of 56 rem the column would be the one of the window; it would win if a pair stood only in a whole page.
- **Risks:** a percentage has no meaning in a box that shrinks to its content. In a flex row without `flex: 1` the proof falls to 192 px, where the old fixed column kept 512: `docs/web.md` says it, and no test holds that sentence.
- **Confirmation:** `TestThePageToCopyHoldsWithThePackageAlone`, `TestAClaimIsWholeAndNeverTallerThanItsProof`.

### 3. Where the number of a table's fold lives

| Option | Each table its own | Few names | Tried |
| --- | --- | --- | --- |
| Status quo: `window.stack`, 23 rem, for all | no | no | – |
| **The number in the page, held to its table by a test** (chosen) | yes | yes | red at 22 and at 24 |
| `@container (width < 20rem)` on a box round the table | yes | yes | drawn by nobody; one element and one rule more to copy |

- **Why it wins:** a number that depends on the words of one table is no token. It costs a reader the work of finding their own: the page says how.
- **Rejected:** the container, which the `Plan` subagent chose; it would win with the first table that stands in a part narrower than its window.
- **Confirmation:** `TestTheWebPageSaysWhereItsTableFolds` works the width out from the drawn table.

### 4. Who writes the slope

| Option | Value in the data | A page by itself |
| --- | --- | --- |
| **The style sheet writer, from the four values** (chosen) | yes | yes |
| The page to copy | yes | no: who has a page of theirs keeps the step |
| A formula in the token | no form for it in the Design Tokens format 2025.10 | yes |

- `internal/css` gets a field, `Growing`, the path of the length that grows, and writes `max(1.125rem, 1.125rem + (100vw - 56rem) * (3.5 - 1.125) / (75 - 56))`. The numbers stay as the tokens have them, so that one can read where each comes from; the factor would be 0.125. A length not in rem is refused by name.
- **Confirmation:** `TestWriteGrowsALengthFromOneWidthToTheOther`, `TestWriteRefusesALengthThatCannotGrow`.

### What the old form got right and the new one does not

Both were drawn, misuses included.

- `.result` in a flex row with no `flex: 1`, or in an inline block: choice 2.
- **Between 896 and 1199 px what starts on the seam and is wider than the measure has less room:** a title, a wide table, a long command. 512 px at 1024, for 654. The title of the page to copy has two lines there, as before.
- In Product the claims take 33 rem from 1200 px, for 20: the same loss, there.
- Less air from 390 to 895 px **than the signed design**, not than today: choice 1.

## Conflicts

- **A whole proof against air:** the proof wins (choice 1).
- **Few names against numbers in the data:** few names win for the fold, where the number belongs to one table. The margin keeps its four values in the data.

## Pre-mortem

1. **"On a tablet it looks cramped."** It may be so, and nobody was asked. ADR 0160 says when to come back; the margin is one number and one width to change.
2. **"I took `--page-names` for my claims, and they shrank."** It holds: the changelog says which rule to take again.
3. **"I put a pair in a row, and the proof is a thin strip."** It holds: `docs/web.md` has a line on `flex: 1`.

## Doors and blast radius

- Every choice is a two-way door until 1.0.0 (ADR 0011); then `page.claims` is a name for ever, and `window.stack` cannot be missed. No user, no deployment.
- If it is wrong a page looks wrong, and `task test:unit` tells most of it.

## Surface

None: nothing listens, runs or keeps data.

## Data and code

None: the values are in `tokens/`; the generator names the paths, as today.

## Tests

All are unit tests, in `task test:unit`; nothing runs only in CI.

| Test | What it holds |
| --- | --- |
| `TestTextStandsInsideTheMargins`, follows | names, half a line, measure and two margins fit in 56 rem, in 75 and on A4 |
| `TestTheColumnOfTheClaimsHoldsTheOneOfTheNames`, new | `page.claims` is never under `page.names` |
| `TestNoContextChangesALength`, new | the tokens and the sentence of `docs/web.md` |
| `TestThePageToCopyHoldsWithThePackageAlone`, `TestAClaimIsWholeAndNeverTallerThanItsProof`, follow | the columns and the margin as drawn, two widths more |
| `TestThePageToCopyIsAsWideAsAPhone`, follows | the margin at 320 px, 18 and, at 200%, 36 |
| `TestTheWebPageSaysWhereItsTableFolds`, new | 23 rem, by the width of the table |
| `TestWriteGrowsALengthFromOneWidthToTheOther`, `TestWriteRefusesALengthThatCannotGrow`, new | the slope, and each refusal |
| `TestAWebPageAndAProgramAreToldHowTheMarginGrows`, new | the numbers of the two sentences |
| `TestTheWebPageSaysHowMuchRoomAPairWants`, `TestTheWebPageSaysHowWideAValueMayBe`, follow | 53, 66, and the table of values by the width of the column |

**The sweep,** `source/sweep.mjs`, the page to copy at each pixel, in px:

| Window | Today: column, proof, margin | Signed margin | Chosen |
| --- | --- | --- | --- |
| 768 | over the proof, 448, 18 | 448, 37.3 | 448, 18 |
| 895 | over, 448, 18 | 448, 42.8 | 448, 18 |
| 896 | 320, 512, 18 | 320, **476**, 42.9 | 334, 512, 18 |
| 938 | 320, 512, 18 | 323, 512, 44.7 | 366, 512, 23.3 |
| 1024 | 320, 512, 18 | 401, 512, 48.4 | 430, 512, 34 |
| 1155 | 320, 512, 18 | 521, 512, 54.1 | 528, 512, 50.4 |
| 1199 | 320, 512, 18 | 528, 512, 56 | 528, 512, 55.9 |
| 1200 | 528, 512, 56 | the same | the same |
| Jumps | 334 at 896, 246 at 1200 | 334 at 896 | 348 at 896 |

The first increment alone jumps by 348 at 896 and by 38 at 1200.

**Other views, tried once:**

- text at 200%, each 4 px from 320 to 2880: one jump, at 1792; the margin is 36 px at 320 and 112 at 2400;
- a scroll bar of 15 px: the proof has 511 px at 896 and 512 from 900. At 368 px two cells of the table break, today as in the draft;
- a page whose scroll bar is always there, `overflow-y: scroll`: the margin starts to grow at 911 px, the proof is as above, and at 1200 the margin goes from 54 px to 56;
- a wide claim, "+1,234 MiB/s" and "123 Mbit/s", at 896, 960, 1024, 1088, 1155 and 1168 px in Evidence, Brand and Product: the claim is 46 px tall at 896 and 69 from 1155; the proof keeps three lines, 84 px (`wide-claim-896.png`, `wide-claim-brand-1024.png`).

**Faults planted,** one at a time, by `source/faults.py`, in the values, the page, the words, the writer and the generator: 35, and 33 were caught. With none planted, nothing is red. **Two pass,** and `/implementa` names them among what no test holds: the words of `window.seam`, and the sentence on `flex: 1`. The signed margin, planted as a fault of the writer, makes five tests red. The script leaves out the test of the links that go out of `armorer/`, which its copy has not.

```sh
mise exec -- python3 .ai-docs/reports/designs/2026-12-30-page-grid-and-margin/source/faults.py . <scratch>
node .ai-docs/reports/designs/2026-12-30-page-grid-and-margin/source/sweep.mjs <chrome> . <scratch> 896,1200
```

**The whole of each increment,** on a copy of main: each test of the module, the Go linters and the check of the generated files, green on the first alone and on both.

**The veil,** piece 5, not in main, laid over the draft: its lines go in, but for one of `CHANGELOG.md` that stands beside a line of this work; a hand puts it in. One test is red, `TestAPageOnASubjectJoinsTokens`, and it is red with the veil on main alone too: the page on colour came after it. That work mends it.

## Plan

**1. `feat(armorer): let the claims of a page take the room their proof leaves`** — `source/1-grid.diff`, then `task generate`.

| File | What it gets |
| --- | --- |
| `tokens/space.tokens.json` | `page.claims`, 33 rem; `page.names` 20, for 33; the words of the page; no `window.stack` |
| `tokens/medium/narrow.tokens.json`, `tokens/context/product.tokens.json` | they lose `page.measure` and `page.names` |
| `tokens/medium/sheet.tokens.json` | `page.claims`, 290 px |
| `cmd/generate/main.go` | `window.stack` leaves the list of what a sheet does not write |
| `docs/web.md`, `CHANGELOG.md` | `--claims` in the page, the room of a pair, the widths, the fold; how one leaves `window.stack` and the old `page.names` |
| the tests beside each | "Tests" |

Docs, in the same commit, in `.ai-docs/`: `code/cmd.md`, what is left out of the sheet; `code/tokens.md`, "`narrow` has three lengths", now one; `code/tokens/lengths.md`, the measure of 36 rem, the 66 rem and 53 in Product, `window.stack`; `code/tokens/tests.md`, the page to copy; `code/tokens/unheld.md`, the 23 rem, the words of `flex: 1`; `topics/design/type.md`, "every context has the column of Product"; `topics/design/space.md`, "The tokens", and the point on what a context changes.

**2. `feat(armorer): let the margin of a page grow with the window`** — `source/2-margin.diff`, on the first, then `task generate`.

| File | What it gets |
| --- | --- |
| `internal/css/css.go`, `internal/css/values.go` | `Growing`, and the slope |
| `cmd/generate/main.go` | `Growing: "page.margin"` |
| `tokens/space.tokens.json`, `tokens/medium/` | the words of `page.margin` |
| `docs/web.md`, `docs/program.md`, `CHANGELOG.md` | how it grows |
| the tests beside each | "Tests" |

Docs: `code/internal/css.md`, `Growing`, that `Beside` is asked for it too, and that nothing refuses a least over the most or two equal widths there, since the tests of the tokens hold them; `code/tokens/lengths.md`, `code/tokens/tests.md`; `topics/design/space.md`, "Open points".

The patches are drafts: `/implementa` checks them on the main of its day. The second needs the first.

## Rollout

- Nothing is released. After each, `task check` and `task test:unit` are green, and the page to copy is looked at from 320 to 1440.
- To go back, revert the commit; the second first.
- **Left to main,** after the push: the checks of the whole repository.

## To decide

Asked of the session `manager-sessioni-claude`, which decided on 2026-12-30, delegated by the user.

| # | Question | Recommended | Answer |
| --- | --- | --- | --- |
| 1 | Does `window.seam` stay? | yes | yes, and the file of ADR 0159 keeps its text |
| 2 | `window.stack` has one reader, the page to copy. Where does its 23 go? | a number of that table, held by a test | the same; the changelog says how one leaves it |
| 3 | 53 rem or 56? | 56 of window; 53 stays the room of a part | 56 |
| 4 | Where does the margin start to grow? | from 56 rem | the same: a whole proof is worth more than air on a tablet, and the cost is written as it is, a judgement to try with people |
| 5 | One design or two? | one, with two increments | the same; ADR 0160 |

No one-way door is left before 1.0.0.

## Independent design

One `Plan` subagent, with the request and the files to read, and none of these choices. It agrees on one design with two increments, on the margin that grows from `window.seam` with no `window.least`, on `clamp()` in the page, on every value and on the style sheet that writes the slope, with a field of the same name. It drew nothing. It differs on:

| Its choice | Why this one stays |
| --- | --- |
| The table folds by `@container`; its runner-up is the number | choice 3; the manager session decided |
| The slope as one factor, 0.125 | the raw numbers say where they come from, and a changed token is seen in the file |
| The writer refuses a least that is not under the most, and a `Beside` that is not under `Width` | the tests of the tokens hold both already; a second refusal would say it twice |
| 1024, 1154 and 1155 px more in the tests | two widths are added, 768 px and one halfway between 896 and 1200; the sweep has the others |
| It feared that the formula of the proof in `claim_test.go` would let 476 px pass | tried: with the signed slope five tests are red, that one too |

## Independent critique

- Level: full, because a published token is added and one removed.
- Not run here: the two critics of `/revisiona` read this design, and ADR 0160 is `PENDING` until then.

## Sources

Read or run on 2026-12-30:

- The system design; ADRs 0083, 0087, 0088, 0096, 0101, 0134, 0145 and 0159; the crit `.ai-docs/reports/crits/2026-12-30-type-claims.md`; the code, the tests and the docs of each path named here.
- CSS Values 4, Working Draft of 12 March 2024, at w3.org: a viewport length does not count a scroll bar, unless `overflow` puts it there always.
- Media Queries 4, Candidate Recommendation Draft of 19 February 2026: `width` counts the scroll bar, and a relative length there takes the initial size of the text.
- CSS Grid 2, Candidate Recommendation Draft of 26 March 2025: free room is shared equally between the tracks. CSS Sizing 3, Working Draft of 4 September 2026: a percentage inside a box that shrinks to its content.
- MDN browser-compat-data, main: `clamp()` from Chrome 79, Firefox 75 and Safari 13.1; `max()` from 79, 75 and 11.1.
- Chrome Headless Shell 159.0.8154.112, which the project pins; Go 1.27.5; golangci-lint, by `tools/checks/scripts/go/check`.
- The Figma file, read only: Brand Foundations and the colour cards. No frame names a grid, a margin or a column; Strategic Foundations asks for "alignment, spacing and type to show what matters first" and for "generous space", which speaks for the option rejected in choice 1.

Not verified: a second browser; a real tablet or phone; people; a program that follows the sentence of `docs/program.md`.
