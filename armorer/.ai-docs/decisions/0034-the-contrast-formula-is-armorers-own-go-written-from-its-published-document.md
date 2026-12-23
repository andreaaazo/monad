<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0034. The contrast formula is Armorer's own Go, written from its published document, and no port of a library

- Status: Accepted
- Date: 2026-12-23
- Area: `armorer`
- Decided by: user

## Context

- ADR 0006 pins contrast by APCA at "`apca-w3` 0.1.9" and ARC Gold. ADR 0020 and the colour engine (`.ai-docs/reports/systems/2026-12-21-colour-engine.md`, increment 4) plan a port of that library, tested against it.
- The licence of the library binds what incorporates it: only a port may change the code, each release follows its latest version, and the right to a file ends when it leaves its repository (`.ai-docs/craft.md`, "Contrast").
- The formula also has a published description, one page of mathematics. The user chose it. The analysis: `.ai-docs/reports/designs/2026-12-23-contrast.md`.

## Drivers

1. The signed colours keep their signed measures: 10 on the cards of Figma, 261 pairs (ADR 0018).
2. Nothing in the repository depends on the terms or the releases of a library (principle 6).
3. Essential only (principle 10).

The choice of the formula's source, of the table's source and of what nobody opens is a constraint of the user.

## Options

| Option | Signed measures | Free of the library | Essential |
| --- | --- | --- | --- |
| Status quo: a port of `apca-w3` 0.1.9, tested against it | expected equal, not tried | no | a port and its reference values |
| Armorer's own Go, from the published document (chosen) | 271 of 271 equal at 0.1 Lc, reproduced in Go and in Python | yes | about 60 lines |
| The library itself, run by Node | the source of the signed measures | no | a second language (ADR 0020) |
| The contrast ratio of WCAG 2.2 | another measure | yes | about 20 lines |

## Decision

- Chosen (the user decided on 2026-12-23):
  - **The formula** is written in Go by Armorer. Its only source is `documentation/APCA-W3-LaTeX.md` of `Myndex/SAPC-APCA`, pinned at commit `40da6ee29cbe` in `.ai-docs/sources.md`.
  - **The contrast a text needs** comes from the table of sizes and weights of ARC's page on visual readability contrast, with the rules of its level Gold (ADR 0006). The page has two tables; the design takes "Sorted by Font Size", the only one with the "14 px row" that ADR 0031 names.
  - **Nobody opens** the code, the tests or the data of `apca-w3` or of `SAPC-APCA`, and nothing of theirs enters the repository. The Go package does not carry the name.
  - **The expected values** of the tests are those of the cards and of the signed reports, and six examples worked out from the document: four at the limit under which contrast is 0, one that compares two luminances, one that rounding would change.
  - **The formula and the rows of the table from 18 px** are published in this repository, each with its source and its date.
- Why it wins: drivers 1 and 2. It loses nothing on driver 3.
- It wins on the words "`apca-w3` 0.1.9" of ADR 0006, which stands in the rest, and on the line of ADR 0020 that tests a port against the library.
- Details: `.ai-docs/topics/design.md`, "Accessibility target"; `.ai-docs/craft.md`, "Contrast".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo, a port | driver 2 | the terms above | the author asked for the library by name, and the user agreed |
| The library, run by Node | drivers 2 and 3 | ADR 0020 | the code of Armorer left Go |
| WCAG 2.2 | the choice of the user, ADR 0006 | "WCAG 2.2 only lends some of these numbers", ADR 0031 | the user changes the target |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The document and the library differ where no signed value reaches | accepted: the document is the source | none: nobody opens the library to compare |
| A digit is copied wrong | the values of the cards and the six examples | each constant of the formula, moved by 0.1% either way, fails a test: tried in a scratch copy |
| The right to publish the formula or the table is contested. The document describes a method "for web-based content", ends with "All Rights Reserved" and forbids medical, safety, aerospace, transport and military uses; the page of the table states no licence | the source is cited, no text is copied; the user accepted it, and it is no legal opinion | none: a legal question, for the user |

## Confirmation

- The tests of `internal/contrast`; the signed table of the pairs in `tokens/`, from the second increment of the design.
- That nothing else of the library enters: the two searches of `.ai-docs/code/internal/contrast.md`, "Before each push", run by hand.

## Critique

- `.ai-docs/reports/reviews/2026-12-23-design-contrast.md`, by two critics. The strongest finding: the check drops pairs in silence when its input leaves out a theme or a context. It refutes no option; the fix is part of the second increment.

## Consequences

- No text of Armorer claims compliance with APCA: it says which document the formula comes from.
- A newer version of the document or of the table changes nothing until the user moves the pin.
- The matrix of the pairs stays in the tests; ADR 0024 lists it among the generated files, and it comes with the provenance (the user decided).

## Revisit when

- The document or the table changes; WCAG 3 names its measure of contrast; the author of the formula asks.
