<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0015. The four families enter the repository from the owner's installed originals, each with its version and hash, under the owner's licences

- Status: Superseded by 0019
- Date: 2026-12-20
- Area: `design`
- Decided by: user

## Context

- Reference images in CI must render the same everywhere (`.ai-docs/craft.md`, Renders: "the typefaces come from the repo"). The crit found the planned renders could not be reproduced (finding 14 of `.ai-docs/reports/crits/2026-12-20-design-systems-colour-foundations.md`). The four families are fixed by the brief. Report: `.ai-docs/reports/systems/2026-12-20-colour-foundations-2.md`.

## Drivers

1. Renders identical on every machine and in CI (principles 5 and 19).
2. Every typeface with its licence for its use (`.ai-docs/agency.md`, "What the agency never does").

## Options

| Option | Reproducible | Licence for a public repository |
| --- | --- | --- |
| Status quo: fonts outside the repository | no | nothing published |
| Inter and JetBrains Mono only (the recommendation) | for two families | SIL OFL 1.1 allows it |
| The four families, from the installed originals (chosen) | yes | OFL for two; for DIN Next W1G and Tiempos Text, the owner's statement |
| Fetched in CI, pinned by hash | yes, with the network | depends on a source that allows it |

## Decision

- Chosen (the user decided): DIN Next W1G, Tiempos, Inter and JetBrains Mono, from the files installed on the owner's machine, with their licences and the REUSE metadata. Tiempos means every installed Tiempos file: Tiempos Text (8 files, 1.006) and Test Tiempos Fine and Headline (24 files, 1.012), as the user said after the report: "ho detto che tutti i 4 font sono dentro!" DIN Next W1G counts 14 distinct files: two more installed files are byte-identical copies of Ultra Light Italic, by their SHA-256. Their versions and SHA-256 are recorded in `source/fonts-installed.json` of the report. In the user's words: "I confirm that i Have the licenses and take reponsibility for their usage", and "Licensing verification must not block local design exploration or rendering with my installed fonts".
- The better practice, named: the repository is public. Committing DIN Next W1G (Linotype) and Tiempos Text (Klim) publishes them to anyone, which commercial font licences commonly forbid. The installed Tiempos Text files read "Not Licensed for Desktop Use" in their own names, and the Test Tiempos files are Klim's trial versions. User's decision.
- The door, planned in `.ai-docs/reports/systems/2026-12-20-colour-foundations-3.md`, "Governance and doors":
  - the 53 files listed with their SHA-256: "All the fonts. Commercial included. Even if its public the people can't use it because they don't have the license. So no worries. All the fonts in the repo." (the user decided);
  - `LICENSES/OFL-1.1.txt` for Inter and JetBrains Mono, and `LICENSES/LicenseRef-DIN-Next-W1G.txt` and `LICENSES/LicenseRef-Tiempos.txt` as placeholders the owner replaces: "Write a placeholder, i'll replace it in the future." (the user decided). The better practice: principle 5 refuses placeholders in what is committed, and the REUSE check would pass while no licence is recorded;
  - the commit publishes the files, and nothing undoes that; each file's SHA-256 and the REUSE check run before the release.
- Details: `.ai-docs/topics/design.md`, "System".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | reproducible renders | finding 14 | renders left CI |
| Two families only | the four mandatory families | the brief | the type brief dropped DIN Next and Tiempos |
| Fetched in CI | no network in a build without a hash | principle 5 | a licensed source served them by hash |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A licence forbids publication in a public repository | the owner's statement, recorded; no mitigation can undo a publication | none: a risk the user accepted |
| A file differs from the recorded original | its SHA-256 checked in CI | the font hash check of increment 4 |

## Confirmation

- None yet: increment 4 adds the files and the hash check.

## Critique

- `.ai-docs/reports/crits/2026-12-20-design-systems-colour-foundations-2.md`: the strongest objection is that publishing the fonts is a one-way door with no plan, recorded two ways (finding 1, critic B, blocking). The user answered with the exact list: "All the fonts. Commercial included. Even if its public the people can't use it because they don't have the license. So no worries. All the fonts in the repo." Still owed: the steps of the door and the licence texts for REUSE.

## Consequences

- `LICENSES/OFL-1.1.txt` enters the repository; DIN Next W1G and Tiempos Text need REUSE annotations naming their licences.

## Revisit when

- A licence of one of the families changes, or the owner's licence ends.
