<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0099. From 1.0.0 a changed size of a text role is a minor version

- Status: Accepted
- Date: 2026-12-24
- Area: `design`
- Decided by: user

## Context

- Its number was 0039 until 2026-12-24, when it met the default branch.
- ADR 0011 says that from 1.0.0 "a changed value with the same meaning is a patch". It was written for the colours. The type foundations wrote "minor" for a changed size and did not say that it differs; the crit found it (`.ai-docs/reports/crits/2026-12-24-design-systems-type-foundations.md`, finding 11). This ADR wins on that line of ADR 0011, for the type only.

## Drivers

1. What an update does to a page that uses the system: a colour changes in its place, a size moves lines, heights and the end of a page.
2. One rule is easier to keep than two.

## Options

| Option | The page of who updates | Rules |
| --- | --- | --- |
| Status quo: a patch for every value | a small update may move a whole page, unannounced | one |
| A minor version for the size, line height, weight, letter spacing or face of a role; a patch for a colour (chosen) | announced, with the page before and after | two |

No third option was found: a major version would treat a size as a broken name, and no name breaks.

## Decision

- Chosen (the user decided): from 1.0.0 a changed value of a type token is a minor version, named in the changelog with its page before and after. A changed colour stays a patch, as ADR 0011 says.
- Why it wins: driver 1, on which the status quo fails in silence. It loses on driver 2, accepted: the kind of the token says which rule holds.
- Details: `.ai-docs/topics/design.md`, "System".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 1 | a label of 18 px and not 16 makes one button 180 px wide and not 163: `sizes-true-colours.png` of the crit | every consumer fixed the height of its text |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A size ships as a patch | the release reads which files changed | none yet: no version is built |

## Confirmation

- None automated yet: no version of Armorer exists. The first release adds the check, a changed value under `type` with no minor version refused.

## Critique

- `.ai-docs/reports/crits/2026-12-24-design-systems-type-foundations.md`, B8: the critic found the two rules in contradiction and called the minor version the better practice.

## Consequences

- The changelog of a type change carries renders.

## Revisit when

- The first consumer finds minor versions too many, or too few.
