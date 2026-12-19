<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0013. On mains the processor is held at its maximum, by a percentage on Intel and by the governor where it is safe

- Status: Accepted
- Date: 2026-12-18
- Area: `modules/power`
- Decided by: user

## Context

- The owner asked for the two TLP profiles at their extremes; today `performance` still
  lets the processor slow down at low load. Analysis:
  `claude_docs/reports/designs/2026-12-19-the-two-tlp-profiles-at-their-extremes-2.md`.
- `powersave` follows the load with an active driver, and holds the lowest frequency with a
  passive one, as Intel without HWP (`cpufreq_powersave.c`). nixpkgs starts an AMD machine
  that is not virtual with `amd_pstate=active` (`facter/amd-cpu.nix`), which Zen and Zen+
  refuse.

## Drivers

1. Fast, Extreme: the frequency held on mains.
2. Resilient: on battery no processor at its lowest frequency.
3. Essential.

Constraints: no cap in `power-saver`; the governor with no battery, or with `cppc` and the
active mode (the user decided); the mode is not set (ADR 0007).

## Options

| Option | Held on mains | Back on battery | Code |
| --- | --- | --- | --- |
| Status quo | no | clean | none |
| The governor everywhere | yes | lowest on passive drivers | two keys |
| `CPU_MIN_PERF`, Intel only | Intel | clean | two keys |
| `CPU_MIN_PERF`, and the gated governor | Intel, AMD from nominal, every desktop | clean | four keys, two facts |

## Decision

- Chosen: `CPU_MIN_PERF` 100 on mains and 0 in `power-saver`; the governor `performance`
  and `powersave` with no battery, or when every processor lists `cppc` and the last
  `amd_pstate=` is `active`.
- Why it wins: driver 1 over Intel alone, driver 2 over the governor everywhere; it loses on
  driver 3, accepted by the owner.
- Details: `claude_docs/code/modules/power.md`, once implemented.

## Rejected

| Option | Loses on | Would win if |
| --- | --- | --- |
| Status quo | driver 1 | heat mattered more |
| The governor everywhere | driver 2 | TLP could restore the kernel's governor |
| Intel alone | driver 1 | the gate proved wrong |
| `cppc` or the mode alone | driver 2 | the report told whether the driver loads |
| `CPU_SCALING_MIN_FREQ` | drivers 2, 3 | the gate proved wrong |
| `CPU_MAX_PERF` 60 in `power-saver` | the constraint | it saved energy for the same work |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A power-limited notebook throttles, or takes power from the card (ADR 0006) | one value to revert | a hope (ADR 0008) |
| An AMD notebook whose `amd-pstate` does not load stays slow on battery | `scaling_driver` checked after the release | a hope |
| `sudo tlp power-saver` on a passive desktop holds the lowest frequency | the doc says so | accepted |

## Confirmation

- `modules/power/tests.nix`: the settings word for word on two desktops and each notebook of
  the gate.

## Critique

- `claude_docs/reports/reviews/2026-12-19-design-the-two-tlp-profiles-at-their-extremes.md`
  and its `-2` and `-3`: the gate read `cppc` and left out AMD desktops; the owner widened it
  and added the mode; the tests got both desktops.

## Consequences

- A desktop holds its frequency all day: more heat at low load.

## Revisit when

- TLP can restore the kernel's governor, or the plan of the kernel sets another
  `amd_pstate=`.
