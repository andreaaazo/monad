<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0019. The four families are published alone, in an increment of their own, after their hashes and licences are checked on the machine of the user before the push

- Status: Superseded by 0028
- Supersedes: 0015
- Date: 2026-12-21
- Area: `design`
- Decided by: user

## Context

- ADR 0015 lets all 53 installed font files into the public repository, with placeholder licence texts for DIN Next W1G and Tiempos (the user decided). The third crit of the colour foundations found its door half planned: the checks ran in CI, after the push that publishes, and the fonts shared an increment with reversible work (finding 6 of `.ai-docs/reports/crits/2026-12-21-design-systems-colour-foundations-3.md`). This ADR keeps ADR 0015's decisions and completes the plan: `.ai-docs/reports/systems/2026-12-21-colour-foundations.md`.

## Drivers

1. A one-way door with its test before it is crossed (principle 17).
2. One change, one increment (`.claude/skills/revisiona/checklist.md`, "Reversibility and blast radius").

## Options

| Option | Test before publication | One door per increment |
| --- | --- | --- |
| Status quo: ADR 0015 | no: CI runs after the push | no: with the renders and audits |
| Checks on the user's machine before the push, the fonts alone (chosen) | yes | yes |
| A CI that runs before the public remote, such as a private mirror | yes | yes, at the cost of a second remote |

## Decision

- Chosen (the user decided):
  - the 53 files of `source/fonts-installed.json` of the third round's report, each with its SHA-256; commercial files and the Test Tiempos trial cuts included; `LICENSES/OFL-1.1.txt`, and `LicenseRef-DIN-Next-W1G` and `LicenseRef-Tiempos` as placeholders the owner replaces (as ADR 0015);
  - the fonts go in an increment of their own, the fourth of the plan, before the renders;
  - before the push, on the user's machine, each file's SHA-256 is checked against the list and `reuse lint` passes; the push happens only if both pass. CI repeats both.
- The better practice, named again as the user's decision: commercial font licences commonly forbid publication in a public repository, and a placeholder licence lets the REUSE check pass with no licence recorded (principle 5).
- Details: `.ai-docs/topics/design.md`, "System".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 1 | CI after the push | the repository were private |
| A private mirror | cost | a second remote to keep | the checks needed what only CI has |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A licence forbids the publication | none can undo it: the user's statement stands | a risk the user accepted |
| The push skips the checks | `/consegna` runs them before it brings the work, and says so | its gate |

## Confirmation

- The hash check and `reuse lint`, before the push and in CI.

## Critique

- `.ai-docs/reports/crits/2026-12-21-design-systems-colour-foundations-3.md`, finding 6, which this ADR answers; the crit's verdict, "ready with fixes", asks no new crit.

## Consequences

- The plan's increment 4 holds the fonts alone; the renders become increment 5.

## Revisit when

- A licence of one of the families changes, or the repository becomes private.
