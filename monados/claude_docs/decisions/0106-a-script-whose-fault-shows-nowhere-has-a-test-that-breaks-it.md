<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0106. A script whose fault shows nowhere has a test, and each rule of CI a fault it refuses

- Status: Accepted
- Date: 2026-12-25
- Area: `scripts`, `ci`
- Decided by: Claude, approved by user

## Context

ADR 0050 leaves without a test each script that neither asks on a terminal nor writes what no
revert brings back, "since the tasks of CI run them". CI shows a script that fails, never one
that stops refusing. The audit `claude_docs/reports/quality/2026-12-25-all.md` made a `Gate`
that cannot fail, and `../tools/maps` passed it; the work found more ways past it.
This ADR wins on that line of ADR 0050. The session that coordinates the others approved it,
delegated by the user.

## Drivers

1. Fail loud, principle 11: a red that merges is seen by nobody.
2. Verifiable, principle 4: a rule relaxed is seen before its merge.
3. Minimal, principle 10.

## Options

| Option | Fail loud | Verifiable | Minimal |
| --- | --- | --- | --- |
| Status quo | a gate that cannot fail passes (run) | none of 83 rules | nothing |
| A. The missing rules alone | the holes found are closed (run) | none | 60 lines |
| B. The rules, and a test that breaks each | as A | each of 88, dropped alone, is seen (run) | 450 lines, 15 seconds |
| C. A policy tool, as conftest | as A | its own test runner | a tool, a language |

## Decision

- Chosen: B. A script whose fault leaves every job green, as a check that no longer refuses
  or a step that does nothing, has a test in Python beside it that makes the fault.
- `../tools/maps/scripts/test_docs.py` breaks one thing at a time in a scratch copy and wants
  the message of its rule. A rule that nothing breaks fails too.
- No job may have what hides a red or makes it green on other code. An exception names the
  job, what it has and why; one that is not exact fails.
- Why it wins: only it sees a rule relaxed, and they change every few days.
- Details: `claude_docs/topics/ci.md`, "What tools/maps checks of every workflow".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | Fail loud | the audit's `faults.csv` | GitHub refused a gate that cannot fail |
| A | Verifiable | a dropped rule passes `task check` (run) | no rule changed |
| C | Minimal | 88 rules in gomplate already read these files | they outgrew gomplate |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| One condition of a long rule is relaxed, and its fault breaks another | none: a fault for each rule, not each condition | a hope |
| A `run` hides its failure in another way than `\|\|` | none | an open point |

## Confirmation

- `../tools/maps/scripts/test_docs.py`, in the job Test of CI.

## Critique

- The exceptions freed a whole job, and a shell, a checkout of `main` or a skipped Publish
  still passed (important): accepted, and refused now. The test proves only the rules
  written.

## Consequences

- `../scripts/ci/changed` and `auto-merge` owe such a test: an open point.

## Revisit when

- Nothing turned this test red by 2027-03-25: the rules alone would do.
