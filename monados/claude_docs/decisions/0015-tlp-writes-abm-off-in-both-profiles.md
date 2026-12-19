<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0015. TLP writes ABM off in both profiles, so the colours of AMD panels do not rest on nobody turning it on

- Status: Superseded by 0016
- Supersedes: 0010
- Date: 2026-12-18
- Area: `modules/power`
- Decided by: user

## Context

- ADR 0010 keeps the colours faithful by setting nothing: the kernel leaves ABM, which
  dims the panel at the cost of its colours, off. It rejected writing 0 as a value with no
  present use.
- What changed: the owner now asks for "sempre massima affidabilita ai colori fedeli",
  the maximum reliability of faithful colours, while the profiles go to their extremes.
  Analysis: `claude_docs/reports/designs/2026-12-18-the-two-tlp-profiles-at-their-extremes.md`.
- The kernel warns that the file TLP writes "can have implications on color accuracy"
  (`amdgpu_dm.c`, "DOC: panel power savings", Linux 6.18.68). TLP 1.10.2 skips the write
  when the value does not change, "to prevent screen flicker" (`set_abm_level`,
  `func.d/45-tlp-func-gpu`).

## Drivers

1. Resilient: the colours come back when something else turns ABM on.
2. Verifiable: a test can hold the decision.
3. Essential (principle 10).

Constraint: the colours stay faithful in every profile (the user decided, 2026-12-18).

## Options

| Option | Colours come back | A test can hold it | Cost |
| --- | --- | --- | --- |
| Status quo: no setting (ADR 0010) | never | no | none |
| 0 in both profiles | at the boot, at each move of the charger, after a suspension (verified) | yes | two keys, and no write in normal use |
| `amdgpu.abmlevel=0` for the kernel | nothing can turn it on: the file is not created (`amdgpu_dm_should_create_sysfs`, verified) | yes | a parameter of the kernel, left for later by the owner |

## Decision

- Chosen: `AMDGPU_ABM_LEVEL_ON_AC` and `AMDGPU_ABM_LEVEL_ON_SAV` at 0.
- Why it wins: on drivers 1 and 2 over the status quo. It loses on driver 3 by two keys,
  accepted by the owner.
- Details: `claude_docs/code/modules/power.md`, once implemented; until then the design.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | drivers 1 and 2 | ADR 0010, "Risks": "a hope" | the colours needed no guarantee |
| The parameter of the kernel | the scope: the kernel is planned later (the user decided) | `amdgpu_dm_should_create_sysfs` | the plan of the kernel opens, where it is the stronger one |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A program turns ABM on between two runs of TLP | none until the next run | a hope: nothing in the repo writes the file |

## Confirmation

- A unit test: the ABM keys are exactly these two, at 0. Seen to fail in a scratch copy.

## Critique

- `claude_docs/reports/reviews/2026-12-19-design-the-two-tlp-profiles-at-their-extremes.md`.
  The strongest objection, B3: the colours stay wrong until TLP runs again, while the
  parameter of the driver leaves no window. The owner, asked again, chose the parameter:
  ADR 0016.

## Consequences

- AMD notebooks save no power through the backlight, as with ADR 0010.

## Revisit when

- The plan of the kernel opens: `amdgpu.abmlevel=0` would hold it with no window.
