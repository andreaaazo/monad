<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0159. From 56 rem a claim stands beside its proof and is as tall as it, as in a wide window

- Status: Accepted
- Date: 2026-12-30
- Area: `design`
- Decided by: the manager session, on the user's delegation of 2026-12-30 ("decidi tu i tre punti")

## Context

- A claim, a measured result in large type, stands beside its proof from 56 rem, `window.seam`, and over it under that. ADR 0096 gave it one step, 58 px, under 75 rem, `window.wide`. So from 896 to 1199 px it stood beside three lines and was 40.6 px tall for their 69.1: the one place where the rule of the route, a claim as tall as the lines that prove it (ADR 0032), could be seen and was not kept.
- The one step was there because 95 of 168 values broke on two lines at 390 px. Since ADR 0134 a claim shrinks to its column and no longer breaks.
- The crit that found it: `.ai-docs/reports/crits/2026-12-30-type-claims.md`, finding 15, and its closed points B and C.
- **This ADR wins on one line of ADR 0096,** "A window under 75 rem has one step, 58 px": it is 56 rem.

## Drivers

1. Side by side, a claim is exactly as tall as its proof (ADR 0032, the user decided; ADR 0094).
2. A claim is never taller than its proof and never cut (ADRs 0094 and 0134).
3. Few names, since each is a one-way door from 1.0.0 (principle 17).

The signed steps, 58, 98 and 138 px, are a constraint of the user (ADR 0096).

## Options

| Option | As tall side by side | Never taller, never cut | Few names |
| --- | --- | --- | --- |
| Status quo: one step under 75 rem | no: 40.6 px beside 69.1 of letters, and a jump to 68.6 at 1200 | yes | yes |
| The rules of a wide window from 56 rem, in the style sheet alone (chosen) | yes: 40.6, 68.6 and 94.8 px beside 41.1, 69.1 and 97.1 | yes: 108 pairs at 896 and at 1199 px | yes: none more |
| The same, and a medium more in the data for the widths between | yes | yes | no: a value more of `medium`, a public name, in every view |
| The claim over its proof up to 75 rem | not seen: they are never side by side there | yes | yes, but it moves the seam of ADR 0145 |

## Decision

- Chosen: from 56 rem a claim takes the size, the line and the spacing of a wide window, and its proof is 32 rem wide, as there, so that its lines are the ones that were counted. Under 56 rem it keeps the one step of 58 px, over a proof of at most 28 rem. Under 75 rem every context has the column of Product, 20 rem, so there a wide value shrinks in Evidence too: "+1,234 MiB/s" beside three lines is 44.6 px, for 40.6 before.
- The style sheet alone knows it. The writer takes a second width, `window.seam`, beside the one of a narrow window.
- **The resolved views do not change:** `narrow` gives a claim one size, 58 px, for a claim over its proof and for one beside it, since a view knows its medium and not its window. `docs/program.md` tells a program with a window from 56 rem to take the style of the claim from the wide view.
- **The limit of ADR 0134 is confirmed,** on the same delegation: without `text-fit`, as in Firefox and Safari today, a claim is at the most 71 px in the column of Evidence and Brand, and 43 in that of Product and, from 56 to 75 rem, of every context. A property that says how wide the value is, `--claim-width`, was tried and gives 98 px again. It stays out: a public name for ever, and a number written by hand that breaks the value over the text around it when it is too small.
- Why it wins: it is the only one that meets the three drivers with no name more. It costs a rule for a program, which a page gets by itself.
- Details: `.ai-docs/topics/design/type.md`, "The route"; the writer: `.ai-docs/code/internal/css.md`; that the column of a claim grows between 56 and 75 rem, which wins on that line of this ADR: ADR 0160.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 1 | `claim-1000.png` of the crit | never |
| A medium more | driver 3 | the views would be 36 for 30, with the same colours in all | a program drew most of its claims in such a window |
| Over its proof up to 75 rem | ADR 0145 | from 56 rem both fit side by side | the column of the claims were 33 rem there too |
| `--claim-width` | driver 3 | Firefox 158: 98 px with it, 71 without | those browsers were not to have `text-fit` |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The proof takes another line between the two widths, and the claim is short of it | the measure is 32 rem there too, and 53 rem hold the pair | `TestAClaimIsWholeAndNeverTallerThanItsProof` wants the width of each proof at 896, 1199 and 1200 px, by the tokens. At 896 px a scroll bar of 15 px leaves it 511 px of 512 |
| A page keeps the old rule, 28 rem under 75 | the changelog says it, and nobody has the page yet: no version is released | none: a hope |
| A program draws 58 px beside its proof | `docs/program.md` | a test holds the two numbers of that sentence, and not what a program does |

## Confirmation

- `TestAClaimIsWholeAndNeverTallerThanItsProof`, `TestThePageToCopyHoldsWithThePackageAlone`, `TestTheWebPageSaysHowMuchRoomAPairWants`, `TestAProgramIsToldWhichClaimStandsBesideItsProof`, and in `internal/css` `TestWriteGivesEachStyleAClass` and `TestWriteRefusesAWidthThatNoStyleCanStandBesideFrom`.

## Critique

- The code had the mutation trial of its implementation alone, `.ai-docs/reports/reviews/2026-12-30-implementation-look-of-a-claim.md`. The decision comes from a crit with two critics.
- `.ai-docs/reports/reviews/2026-12-30-published-names.md`, at the full level, read the names of this ADR and no more. The strongest finding, 14: `window.seam` is a word that no page of `docs/` explains.

## Consequences

- The jump at 1200 px goes away in Evidence for a value that fits 20 rem. The one at 896 px stays, where the claim goes from over its proof to beside it.

## Revisit when

- Firefox and Safari have `text-fit`: the limit goes, as ADR 0134 says.
- A part of a page changes its form by its own room (ADR 0145): the two widths become those of the part.
