<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0134. A claim is measured between the letters of its proof, and shrinks before it is cut

- Status: Accepted
- Date: 2026-12-25
- Area: `design`
- Decided by: Claude, approved by the manager session on the user's delegation. The user confirms the limit without `text-fit` before 1.0.0

## Context

- ADR 0101 (the user decided) says that a claim, a measured result, takes the least of its step and of the real height of its proof. It holds, whole, and this ADR says how it is computed. The trial of `.ai-docs/reports/systems/2026-12-24-type-foundations.md` divided the height of the box by 0.7, as if the box were cut to its letters. ADR 0090 then decided that no text that is read is cut to its letters: the box also holds half a line of air, over and under. Beside fewer lines than its name says, a claim would pass the letters of its proof by about 7.5 px on each side.
- No signed rule covers a claim wider than its column in a wide window. The column is 528 px in Evidence and in Brand, 320 in Product. Drawn on 2026-12-25 in Chrome headless shell 159.0.8154.112, at 1200 and 1440 px: in Product "−7.66 s" at 138 px leaves the window by 9 px, which is its minus, and "123 Mbit/s" by 202; in Evidence "+896 MiB/s" by 43, which is its plus. Nothing scrolls, so nothing shows it.

## Drivers

1. A result is never false: no sign and no figure is lost (principle 11).
2. A claim is never taller than its proof (ADR 0094).
3. The signed steps stay, 58, 98 and 138 px (ADR 0096, the user decided).

## Options

| Option | Never false | Never taller | Steps stay |
| --- | --- | --- | --- |
| Status quo: one line, out of the column | no: cut by the window | yes | yes |
| It breaks on two lines | yes | no: about twice its height | yes |
| A limit by the width of the column, for all | yes | yes | no: 138 becomes 71 in Evidence, for a short value too |
| It shrinks to its column only when it does not fit, with the limit where a browser cannot (chosen) | yes | yes, for a value no wider than "+1,234 MiB/s" | yes with `text-fit`; elsewhere a step is a ceiling |

## Decision

- Chosen: a claim takes the least of three:
  - its step;
  - in a wide window, `(100cqh - 1lh + 1cap) / 0.7`: from the top of the capitals of the first line of the proof to the base of the last, over the height of a capital of Barlow. In a narrow window, two lines: `(1lh + 1cap) / 0.7`. Never under the size of the proof;
  - the width of its column, by `text-fit: shrink per-line-all`, a CSS property that makes a line smaller until it fits. Chrome has it from 150. **`per-line-all` is part of the decision:** `shrink` alone, in Chrome 159, leaves the box of some claims as tall as before the shrink, so the letters stand over the first line of the proof.
- **Without `text-fit`**, as in Firefox and Safari today, the size is at the most the width of the column over 7.4 (the manager session chose it on the user's delegation; the user has not signed it). "+1,234 MiB/s" is 7.03 em wide in Barlow, and 7.29 in its substitute, for a reader who sets more space between the letters, so on a screen it stays on one line for everybody. **There the signed sizes are ceilings:** in a wide window 138 and 98 px are drawn at 71 in Evidence and Brand, and all three steps at 43 in Product; at 320 px, 58 at 38. The signature of the user on the steps stays.
- **No value is wider than "+1,234 MiB/s", nor longer:** 12 characters, with one space, since the spacing of a reader adds to each. Whoever writes takes a larger unit or fewer digits. Without `text-fit` another value can break on two lines, over the text around it.
- `text-fit` is marked experimental. When its name or its values change, `@supports` no longer finds it, and the limit holds in place of the shrink: smaller, never cut.
- Two claims of one class may then have two sizes, if one is too long for its column. `README.md` says which value each class holds in each column, and the check of the pages, the fourth increment of the type foundations, refuses a claim that shrank to its width.
- Why it wins: it is the only one that meets the three drivers where `text-fit` is, and the first two on every screen, but for the risks below.
- Details: `.ai-docs/topics/design/type.md`; that the limit without `text-fit` is confirmed, and that the formula of a wide window holds from 56 rem: ADR 0159; the check of the pages, for the page to copy alone: `.ai-docs/code/tokens/tests.md`, `texts_test.go`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 1 | `.ai-docs/reports/designs/2026-12-25-type-styles/claims-in-product.png`, on the left | never |
| Two lines | driver 2 | tried: 235 px beside a proof of 112 | never: ADR 0094 |
| The limit for all | driver 3 | 528 / 7.4 = 71 px in Evidence, for a short value too | the user signed 71 as the largest step |
| `text-fit: shrink` alone | driver 2 | 14 of 280 claims up to 45 px too tall in the pinned Chrome, with letters on whole pixels; none with `per-line-all` | Chrome multiplied the two scales of that road |
| `text-rendering: geometricPrecision` beside it | driver 2 | 0 of 280 too, but Chrome ignores it where the letters are not smoothed | `per-line-all` left the format |
| 5.38 as the limit without `text-fit` | driver 2 | with the reader's own spacing 36 of 108 claims were taller than their proof, broken in two: "123 Mbit/s" 216 px tall beside a proof of 94 | no reader set a spacing |
| 7.1 as the limit without `text-fit` | driver 2 | with the reader's own spacing the substitute of Barlow, 7.29 em, broke on two lines, over the text around it | the substitute were no wider than Barlow |
| A limit by two lines, the height of the proof over 1.7 | driver 3 | 57 px beside four lines, 41 beside three | values were often wider than "+1,234 MiB/s" |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| Until the fourth increment nobody refuses a claim that shrank, nor a value wider or longer than "+1,234 MiB/s" | `README.md` says what each column holds, and the widest value | none: a hope until then |
| A new Chrome draws the shrink otherwise | the browser is pinned, and its update is a pull request | the browser test, with letters on whole pixels, near them and free |
| Neither Barlow nor its substitute is there | the family ends in `sans-serif`, whose capitals may be taller: about 3 px in DejaVu Sans | none: accepted |
| On paper, without `text-fit`, a reader with their own spacing prints a claim on two lines | the row grows, so nothing is covered | none: accepted, taller than its proof |
| Firefox or Safari draw it otherwise | the limit asks only for what they have by their documents | the test with `text-fit` turned off in the pinned browser; never seen in those two |
| The page forgets the box around the claim | tried: the claim then takes its step, which is the size its class names | none: the page check of the fourth increment |

## Confirmation

- The browser test of the claims: six values, among them "−7.66 s", "123 Mbit/s" and "+896 MiB/s", beside two, three and four lines, in Evidence and in Product, in five windows, with text at 100% and 200% and with the reader's own spacing, with and without `text-fit`, and with the letters on whole pixels, near them and free. None is taller than its proof, leaves the window, covers the proof or makes the page scroll. On paper, at both sizes of the text, none leaves its column.

## Critique

- `.ai-docs/reports/reviews/2026-12-25-design-type-styles.md`: ready with fixes. Its strongest finding: with `shrink` alone, and with the limit of 5.38, a claim stood over the text around it for readers that exist (findings 1 and 2). Both are corrected above.

## Consequences

- One miss that the user accepted, "123 Mbit/s" on two lines at 320 px with the reader's own spacing, is gone on a screen.

## Revisit when

- Firefox and Safari have `text-fit`: the limit goes.
