<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0028. The title and serif families are open again, and only fonts whose licence allows a public repository enter it

- Status: Accepted
- Supersedes: 0019
- Date: 2026-12-23
- Area: `design`
- Decided by: user

## Context

- ADR 0015, then ADR 0019, let all 53 installed files of the four families into the public repository. DIN Next W1G and Tiempos have a commercial licence, so the user changed the decision on 2026-12-23: the two families are no longer fixed, and their files do not enter the repository. No font file had entered it yet.
- This ADR also wins on two lines of the brief of the colour language, `.ai-docs/reports/briefs/2026-12-19-colour-language.md`: "the four families stay fixed" of its non-goals, and "the four fixed families" of its criterion 4.
- The candidates are researched in `.ai-docs/reports/research/2026-12-23-landscape-open-source-typefaces.md`.

The user's choices are constraints, not drivers: the two families are replaced; Inter and JetBrains Mono stay; a replacement has the SIL Open Font License 1.1 or an equivalent licence, read at its origin.

## Drivers

1. What is published cannot be called back, so its licence is certain before it is (principle 17).
2. The renders are the same on every machine, with the typefaces from the repository (`.ai-docs/craft.md`, "Renders").
3. Nothing committed is a placeholder (principle 5).

## Options

| Option | Licence certain | Same renders everywhere | No placeholder |
| --- | --- | --- | --- |
| Status quo: ADR 0019 | no: two licence texts were placeholders | yes | no |
| The two families stay fixed, their files outside the repository | yes: nothing is published | no: only on a machine that has them | yes |
| Two open families replace them (chosen) | yes: a licence text read at its origin | yes | yes |

## Decision

- Chosen (the user decided):
  - DIN Next W1G and Tiempos are no longer fixed, and none of their files enters the repository;
  - their replacements have the SIL Open Font License 1.1 or an equivalent licence, which allows a public repository, read in the repository of the font at a named commit;
  - Inter and JetBrains Mono stay;
  - Barlow for titles and Literata for serif passages go to the type brief, which confirms them on its own renders and sets their weights and sizes. The better practice, named: the research recommended DINish and Literata, since DINish is as near to DIN Next W1G, stands further from Inter, is variable and is still maintained; Barlow has had no commit since 2020. User's decision.
- Kept from ADR 0019, now for the open families: the fonts enter alone, in an increment of their own, before the renders. Before the push, on the user's machine, each file's SHA-256 is checked against its list and `reuse lint` passes; CI repeats both.
- Dropped from ADR 0019: the list of 53 files, and the placeholders `LicenseRef-DIN-Next-W1G` and `LicenseRef-Tiempos`.
- Until the type brief confirms the replacements, Main still shows DIN Next W1G and Tiempos Text. The user asked for renders beside them: such a render is made on the owner's machine and stays there, outside the repository, until the licence of each family is read and the user decides to publish it. That is Claude's reading of the two requests.
- Details: `.ai-docs/topics/design.md`, "System".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | drivers 1 and 3 | ADR 0019 records two placeholder licences, and that commercial licences commonly forbid publication | the owner held a licence that allows a public repository |
| Files outside the repository | driver 2 | CI and any other machine lack the files | no render were made in CI |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A commercial file enters by mistake | the hash list names every font file allowed | the hash check before the push; until the increment of the fonts builds it, a hope |
| A modified font keeps a name its licence reserves | Barlow and Literata reserve no name | their licences, read at `dc2940e2e04e` and `0c2761b727a1` |

## Confirmation

- None yet: no font file is in the repository. The increment of the fonts brings the hash check and `reuse lint`.

## Critique

- `.ai-docs/reports/research/2026-12-23-landscape-open-source-typefaces.md`, "Independent critique". On this ADR the critic found one fault, finding 12, accepted: a rule of Claude's stood among the user's choices, unmarked. The strongest objection to the research, finding 1, accepted: the title weights had been matched in a way that made DINish look heavier than it is; they were matched and rendered again before the user chose.

## Consequences

- Main and the system differ on two families until the owner changes Main: the file still wins on their roles, sizes and spacing, not on their names.
- The type brief starts from Barlow and Literata, and the colour pairs are qualified on them, not on DIN Next W1G and Tiempos.
- Neither project moves any more: a fault found in a font is corrected in Armorer, which both licences allow, with no name reserved.

## Revisit when

- The type brief finds that Barlow or Literata does not hold on its renders, the repository becomes private, or a licence of one of the chosen families changes.
