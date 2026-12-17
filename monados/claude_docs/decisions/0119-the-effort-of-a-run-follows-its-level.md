<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0119. The effort of a run follows its level: light `medium`, normal `high`, full `xhigh`, and `/consegna` `medium`

- Status: Accepted
- Date: 2026-12-17
- Area: `claude_docs`
- Decided by: user

## Context

- Every skill ran at `xhigh` (the user decided, 2026-12-16): seven analyses by their
  `effort: xhigh`, the others by the session. The design
  `claude_docs/reports/designs/2026-12-17-cost-and-speed-of-the-skills-2.md`, choice C3,
  and its "To decide" 1, which the user answered yes on 2026-12-17. "Lower effort also
  means fewer and terser tool calls" (`platform.claude.com/docs/en/build-with-claude/effort.md`,
  line 267), so it cuts output and
  requests, the two factors of ADRs 0116 and 0118. This ADR comes with increment 3.

## Drivers

1. Precision, from principle 11: where a machine can stop, the reasoning stays whole.
2. Saving, from the user's request and principle 10.
3. Measured, from principle 18: each report writes its effort beside its level.

## Options

| Option | Precision | Saving |
| --- | --- | --- |
| Status quo: `xhigh` everywhere | highest | none |
| `--effort` at dispatch by the level read in the request: light `medium`, normal `high`, full `xhigh`; `/consegna` `effort: medium`; no other `effort` in a skill | full keeps `xhigh`; a fault missed at `high` is traced by `${CLAUDE_EFFORT}` | output and tool calls at light and normal (inferred until `- Cost:` measures five runs) |
| Claude Sonnet 5.5 for a lane | unknown | half on every kind (`pricing.md`) |

## Decision

- Chosen: the second option. `/lead-coordina` gives each dispatch `--effort` by the level
  it reads in the request by "The level of a run" of `claude_docs/critique.md`, the
  higher when unsure, and `/consegna` and `/spiega` `medium`; the allowlist of `lead`
  takes `medium`, `high` or `xhigh` only. The seven `effort: xhigh` go, since the field
  "Overrides the session effort level" (`skills.md`); `/consegna` sets `effort: medium`,
  its gates being scripts. Each skill that sets a level writes `${CLAUDE_EFFORT}` beside
  it (`skills.md`, "Available string substitutions").
- Why it wins: it cuts where the risk is low and keeps `xhigh` where a machine can stop.
  It loses on precision at light and normal, accepted until an escape says otherwise.
- Details: `claude_docs/skills.md` ("What every skill holds"),
  `claude_docs/skills/coordinator.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | saving | 1.70M output in 13 sessions (the design, "Goals") | an escape traced to `high` |
| Claude Sonnet 5.5 | precision, unknown | untested, and caches are per model | a trial on `/consegna` after five measured runs (ADR 0117) |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A fault missed at `high` or `medium` | the report writes its effort; the first escape traced to a level sends it back to `xhigh` | "Escapes" of `claude_docs/skills.md` |
| A skill raises its level after the dispatch, its effort set lower | the coordinator takes the higher level when unsure; the report shows the two side by side | the report |
| A skill the user starts runs at the effort of that session, not of its level | `/lead-coordina` names `--effort` with each skill it names for the user to start | none: the effort beside the level in the report |
| A value the model does not take | the allowlist takes three values of `effort.md` | the rows of the allowlist table of `claude_docs/checks`: no `--effort` and `--effort max`; no row for `low`, the checks being at their 2800 lines |

## Confirmation

- `claude_docs/checks` fails when the allowlist allows a dispatch with no `--effort`, or
  with `--effort max`, or denies the dispatch of the skill with `--effort high`.

## Critique

- The critic of `claude_docs/reports/reviews/2026-12-17-implementation-cost-and-speed-of-the-skills-3.md`,
  "Independent critique", found the effort of a skill the user starts unweighed (finding 3)
  and no report bound to write its effort (finding 4), both accepted: the risk above, and
  the effort in the line `- Level:` of `claude_docs/critique.md`; and `low` untested
  (finding 8), accepted as a gap named in "Risks".

## Consequences

- A light or normal run reasons less and calls fewer tools; its report names its effort.

## Revisit when

- An escape is traced to a run below `xhigh`, or five runs of a level are measured.
