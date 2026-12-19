<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0010. The backlight of AMD panels keeps its colours in every profile: TLP does not turn ABM on

- Status: Superseded by 0015
- Date: 2026-12-18
- Area: `modules/power`
- Decided by: user

## Context

- ABM (Adaptive Backlight Management) lowers the backlight of the built-in panel of an
  AMD card from Vega on, and makes up for it in the colours, to save power; levels 1 to
  4, from the least to the most reduction (`drivers/gpu/drm/amd/amdgpu/amdgpu_drv.c:900-913`
  of Linux 6.18.68, the pinned kernel). TLP 1.10.2 writes it through
  `AMDGPU_ABM_LEVEL_ON_*`, and its own default is 0 on mains and 3 in `power-saver`
  (`defaults.conf:42-44`, `tlp.conf.in` "Savings are made at the expense of color
  balance"); the power slice turns TLP's defaults off (`TLP_DISABLE_DEFAULTS = 1`,
  `claude_docs/code/modules/power.md`).
- The kernel keeps ABM off unless something sets it (`amdgpu_dm.c:7687-7688`): nothing
  in monadOS does.
- Analysis: `claude_docs/reports/designs/2026-12-18-graphics-cards-in-the-power-profiles.md`.
  The owner first chose level 3 in `power-saver`, then: "colori fedeli sempre".

## Drivers

1. Optimized, Lightweight: power on battery (design characteristics).
2. Nothing without a present use (principle 10).

Constraint: the colours of the panel stay faithful in every profile (the user decided,
2026-12-18).

## Options

| Option | Power on battery | Present use | Constraint |
| --- | --- | --- | --- |
| No ABM setting: the kernel keeps it off | none saved (`amdgpu_dm.c:7687-7688`, verified) | yes | kept |
| `AMDGPU_ABM_LEVEL_ON_AC = 0` and `ON_SAV = 0` | none saved (the same) | none: it writes the default of the kernel; nothing in the repo writes `panel_power_savings` (verified with `grep`) | kept |
| Level 1 in `power-saver` | the least reduction (`amdgpu_drv.c:900-913`, verified) | yes | broken |
| Level 3 in `power-saver`, TLP's default | more (`defaults.conf:44`, verified) | yes | broken |

## Decision

- Chosen: no ABM setting; the kernel keeps it off in both profiles.
- Why it wins: it keeps the constraint, and on driver 2 over writing 0. It loses on
  driver 1: the power ABM would save on battery, never measured (no benchmark of power,
  `claude_docs/code/benchmarks.md`); the owner accepted it.
- Details: `claude_docs/code/modules/power.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Writing 0 | driver 2 | `amdgpu_dm.c:7687-7688` | something else in monadOS turned ABM on |
| Level 1 or 3 in `power-saver` | the constraint | the owner's answer | the owner traded colours for battery |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A program added later turns ABM on through `panel_power_savings` | none | a hope: nothing writes it today |

## Confirmation

- None: no setting is added, and a unit test may not check a setting that is absent word
  for word (`claude_docs/code/tests.md`); the review of a change to the power slice reads
  it against this ADR.

## Critique

- `claude_docs/reports/designs/2026-12-18-graphics-cards-in-the-power-profiles.md`,
  "Independent critique". Strongest objection, its runner-up: writing 0 in both profiles
  would enforce the colours against a program added later; rejected for now, since
  nothing writes `panel_power_savings` (`grep` of the repo), and kept as the risk above.
  Findings 4 and 8 accepted: the row in `power.md`, the evidence in "Options".

## Consequences

- AMD laptops save no power through the backlight in `power-saver`.

## Revisit when

- The owner wants more battery at the cost of the colours.
