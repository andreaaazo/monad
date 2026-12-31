<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0075. A piece says the condition its result holds under

- Status: Accepted, but for the refusal of a piece without its condition (ADR 0171)
- Date: 2026-12-24
- Area: `design`
- Decided by: user

## Context

- A cover said "47 more ms to find a name", with no condition. It is true after 20 seconds of silence. Right after another name the same results give 23 ms against 22, "Not clear". Both critics found it. `.ai-docs/reports/crits/2026-12-24-design-systems-composition-of-media-2.md`, finding 1.

## Drivers

1. A piece met alone is true (ADR 0062).
2. A real result can be told on a cover.
3. The line of the sample is short.

## Options

| Option | True alone | Told | Short |
| --- | --- | --- | --- |
| Status quo: the condition left to the page | no | yes | yes |
| The condition always said (chosen) | yes | yes | the statistic or another fact leaves the cover |
| No cover for a result with a condition | yes | no | — |

## Decision

- Chosen: the condition is a member of the result, every piece says it, and the build refuses one that does not (the user decided). On a cover it comes before the name of the statistic, which the linked page gives.
- The other thing has its own name, "NixOS" or "disko", and never "default" alone.
- Why it wins: on drivers 1 and 2.
- Details: `.ai-docs/topics/design/composition.md`, "The route". The reading writes the condition in each piece, and no code refuses one typed by hand without it, which wins on that refusal: ADR 0171.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 1 | the two rows "Name looked up" of `../monados/benchmarks/results/network.jsonl` | never |
| No cover | driver 2 | the condition fits: `covers-now-and-tried.png` of the crit | conditions did not fit |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A result does not name its condition, so nothing is refused | each short piece is read beside the other results of its source | `trials/every.py` builds the 77 results; five name no condition, the start-up and the space of the programs, measured the same on every machine. A person reads the rest |
| ADR 0070 asks each piece to name its statistic | this ADR wins on a cover where both do not fit | `real-cover-next.png`: "after another name", and no statistic |

## Confirmation

- `refuse.py` in the source of the third round, `.ai-docs/reports/systems/2026-12-24-composition-of-media-3.md`: a piece without its condition is refused. It becomes a test with the result.

## Critique

- `.ai-docs/reports/crits/2026-12-24-design-systems-composition-of-media-2.md`, finding 1, the one it answers. No critic has read this decision: the crit of what is built sees it.

## Consequences

- The results need a member for the condition, which the data language must take.

## Revisit when

- A result has two conditions, and both do not fit.
