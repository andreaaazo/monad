<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0163. Three styles leave no word alone on a last line, and what a reader writes stays where it is

- Status: Accepted
- Date: 2026-12-30
- Area: `design`
- Decided by: the manager session, on the user's delegation of 2026-12-30. The word is final only with 1.0.0, which the user signs

## Context

- The signed pages of the type leave no word alone on the last line of a paragraph. No token said so: each page copied a rule from `docs/web.md`, and a program that reads no CSS was told nothing.
- `wrap` took `balance` alone, in two closed schemas. From 1.0.0 a word more is a major version (ADR 0135).
- The design, its measures and its draft: `.ai-docs/reports/designs/2026-12-30-how-a-paragraph-breaks.md`.

## Drivers

1. What people see does not change (principles 17 and 19).
2. Nothing copied by hand (principle 9).
3. A fault is loud (principle 11).
4. The least to keep (principle 10).

## Options

Blocks that move in seven signed pages made again with the classes, of 16,504, against the copied rule:

| Option | Moved | Nothing copied | A program is told |
| --- | --- | --- | --- |
| Status quo: the rule in each page | 0, and 809 for who forgets it | no | no |
| **`pretty` in body, proof and voice** (chosen) | 26 | yes | yes |
| In label too, or in label and data | 322, or 315 | yes | yes |
| No member means `pretty` | 26 or more | yes | by an absence |
| A constant of the generator | 26 | on the web alone | no |

## Decision

- Chosen:
  - **`wrap` takes `balance` or `pretty`,** and `type.body`, `type.proof` and `type.voice` say `pretty` in every medium. The sheet writes `text-wrap-style: pretty` in their classes. The words of the schema promise what is seen, "where a program can", and not a keyword of CSS.
  - **`:read-write { text-wrap-style: stable; }` ends the layer of the styles.** A field inherits the break of the text around it, and with `pretty` the words already written change line under the cursor: 8 letters of 144, and none with the rule. Without it Armorer would be worse for who writes than before; and a sentence in the guide would be again a rule that each page copies. It is the first rule of the sheet that asks for no class: it says one property, and it comes only with the styles.
  - `docs/web.md` loses its rule.
- Why it wins: on drivers 2 and 3. It loses 26 blocks on the first, all outside the three styles, in pages that nobody has made again: captions, one text marked as data, and a date at 320 px.
- Details: `.ai-docs/code/internal/css.md`, once built.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | drivers 2 and 3 | 809 blocks move with no error | never |
| Label, and data | driver 1 | names of rows, signed with the plain break | the user wants them held too |
| No member means `pretty` | driver 3 | an absence changes meaning, and the plain break would need a word after 1.0.0 | every style wanted it |
| A constant of the generator | driver 3 | the views would not hold it | no program read the views |
| A rule on elements | driver 3 | a `<div>` is left out, and a program | pages wore no class |
| `avoid-short-last-line` | driver 1 | in no browser, 2026-12-30 | Chrome and Safari had it |
| A sentence on fields in the guide | driver 2 | a rule to copy | the sheet could name no field |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A proof gains a line, and its claim is wrong | the pinned Chrome never adds one | its source, and 3,537 boxes; in Safari a hope |
| Firefox, and Safari before 26, do not know the word | each line is filled, as before | the page drawn with an unknown word |
| A class of the three inside a title, there, is balanced | none | a limit |

## Confirmation

- `TestTokensAreTheSignedOnes`, `TestViewsHoldTheSignedColorsAndStylesAlone`, `TestExtensionsSchemaRefusesEachFault`, `TestViewsSchemaRefusesEachFaultOfAStyle`, `TestWriteGivesEachStyleAClass`, `TestThePageToCopyHoldsWithThePackageAlone`, `TestThePageOfAProgramGivesTheValuesOfEachMember`: 32 faults seeded on the draft, none passed.
- That the last line is seen with two words: none, the tests read the value and not the lines.

## Critique

`PENDING`: the critics of the full level read this ADR with the design and the code, in the run that builds it.

## Consequences

- A `<pre>` in a page whose `<body>` wears `.type-body` breaks a long command so too: never a line more, and what is copied is the same.
- The labels of `docs/slide.html` and `docs/cover.html` have their own CSS, which does not say it: the same pixels today.

## Revisit when

- A browser ships `avoid-short-last-line`, which says exactly this.
- Safari is seen to add a line to a proof.
- Figma, or another program, draws these styles and cannot hold the word.
