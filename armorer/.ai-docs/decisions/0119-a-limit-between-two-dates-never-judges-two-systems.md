<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0119. A limit between two dates never judges two systems

- Status: Accepted
- Date: 2026-12-24
- Area: `design`
- Decided by: the session `manager-sessioni-claude`, to which the user delegated the answer that day

## Context

- The rule of a result can ask a least difference in its unit (`least`, ADR 0116). The signed trial of the foundations filled it, for the results of monados, from the member `least` of their history.
- In monados that member says when a result moved between two dates, `../monados/claude_docs/code/benchmarks.md`, "The history". The table of the disks compares its two systems without it.
- It changes one verdict of 105, and in favour of monados. A clock one hour ahead is right again in 5.14 s with monados and in 0.31 s with the default of NixOS, and no run of one comes near the other. With a least of 5 s it read "Not clear": the difference is 4.83 s.
- The analysis: `.ai-docs/reports/designs/2026-12-24-result-contract.md`.

## Drivers

1. A loss is drawn like a win, and a claim is as strong as its runs, no more and no less (ADR 0103).
2. A rule has one meaning, from principle 9.

## Options

| Option | A loss is said | One meaning |
| --- | --- | --- |
| Status quo: `least` of the history judges the systems too | no: the clock | no: a date and a system share a limit |
| Runs apart and 10% alone, for every result of monados (chosen) | yes: "4.83 s more" | yes |
| Each study sets a second least for its systems | if it is set well | yes |

## Decision

- Chosen: two systems of monados are judged by runs that lie apart and a difference of 10% at least, and by nothing else. `least` stays in the contract for a study that sets one between two things.
- Why it wins: on both drivers. The third option asks for numbers that nobody has measured.
- Details: `.ai-docs/topics/design/data/contract.md`; the two tests that confirm it are in `results/monados_test.go`: `.ai-docs/code/results.md`, "The register of monados".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | drivers 1 and 2 | 35 comparisons have a `least`; 17 have one run, 17 end the same, one changes: the clock | the study said that 5 s is what a person notices |
| A second least | principle 18: a number with no measure | none of the five studies has one | a study measured what a person notices |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A difference too small to matter holds, as 25 ms against 28 | the piece says the values, never that they matter | a hope: no such result today |
| `least` is copied again from a history | its words in the schema say that a limit between two dates is no such rule | the words of the clock, whole, in `TestPublishedResultsSayWhatIsListed` |

## Confirmation

- None in the project yet. The increment "The published results" brings `TestPublishedResultsFollowTheContract`, which counts each verdict, and `TestPublishedResultsSayWhatIsListed`.

## Critique

- `.ai-docs/reports/reviews/2026-12-24-design-result-contract.md`: both critics attacked it and found it right. The strongest finding near it: the plan did not say that this change of a signed state is written in the pull request that carries it.
- `.ai-docs/reports/designs/2026-12-24-result-contract-2.md`, "Independent critique": a critic with an empty context has no finding on this ADR, and says that the change of the signed state is stated openly.

## Consequences

- The signed state "clock" of the comparison changes from "Not clear" to a loss that holds, with its step, its node and its claim. The increment of the comparison draws it so, and says it.
