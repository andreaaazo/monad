<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0060. A notebook from GA102 on suspends its NVIDIA card with S0ix

- Status: Accepted
- Date: 2026-12-23
- Area: `modules/graphics`
- Decided by: user

## Context

- Increment 3 of `claude_docs/reports/plans/2026-12-18-power-management.md`: the card off in
  suspend to idle (s2idle).
- NVIDIA's S0ix is off by default. It needs RTD3, a firmware with S0 idle, s2idle and video
  memory in self-refresh (README of 620.85.02, chapter 20); the driver does not check s2idle
  to turn it on (`dynamic-power.c:3043-3079`).
- One report measures it, on an RTX 500 Ada (`omacom/omarchy#8546`, 2026-09-23): with the
  card asleep, S0ix is reached either way; awake, 88% of the time with the parameter, and
  without it 0% on one kernel, 88% on another. A night drew 1.7 W, then 0.5 W.
- Linux 6.18.68 picks s2idle where the firmware has S0 idle
  (`drivers/acpi/x86/s2idle.c:524-528`), but on few machines, as the ROG Zephyrus M16 of
  2023, kept in S3 (`sleep.c:355-367`).

## Drivers

1. Resilient: a suspended machine comes back.
2. Optimized: a suspended card uses the least power.
3. Native (principle 8), and nothing without effect (principle 10).

Constraint: notebooks only (ADR 0004).

## Options

| Option | Resilient | Optimized | Native, with effect |
| --- | --- | --- | --- |
| Status quo | hangs that S0ix ended, on an RTX 3080 Ti and 2050 with 610.57.04 (#8546) | an awake card may keep the machine out of S0ix | yes |
| S0ix, with a battery, from `0x2200` | hangs with it, on an RTX 4060, 4070, 5070, 5070 Ti (issues 1117, 1136, 1319); black screens with 620.85.02 (1637) | S0ix reached | yes |
| S0ix on every NVIDIA card | the same | the same | none on Turing, without self-refresh (chapter 44) |
| S0ix and `mem_sleep_default=s2idle` | the same | worse on machines kept in S3 | Linux does not need it |

## Decision

- Chosen: `NVreg_EnableS0ixPowerManagement=1`, with a battery and a card from `0x2200`.
- Why it wins: driver 2. On driver 1 the reports are even: none read shows it breaking a
  suspend that worked, but after a hibernation, fixed in 615.71.09 (pull request 1199).
- Over 256 MB in use, the default, the memory stays in self-refresh.
- Details: `claude_docs/code/modules/graphics.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 2 | #8546 | S0ix broke a machine that slept well |
| Every card | driver 3 | chapter 44 | Turing got self-refresh |
| With `mem_sleep_default` | drivers 2, 3 | `s2idle.c:524-528` | Linux stopped choosing s2idle |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| Only with S0ix, a suspend that fails while saving the memory may leave the card dead until a restart (1684, open) | with too little RAM, self-refresh in s2idle, no suspend in S3 (`dynamic-power.c:2539-2600`) | none, a hope |
| A suspend hangs, as above | the previous generation | its journal |
| A new driver ignores the parameter | none | its status there |

## Confirmation

- `testLetsTheNvidiaCardOfALaptopTurnOffInSuspendFromGa102`, `testLeavesTheSuspendOf...`.

## Critique

- The status quo: no cited cure is on 620.x, only S0ix opens 1684, and one kernel did not
  need it. The user kept S0ix: driver 2 decides, and the door is two-way.

## Consequences

- monadOS measures no effect (ADR 0008).

## Revisit when

- NVIDIA turns S0ix on by default, or fixes 1684.
