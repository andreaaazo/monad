<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0007. `intel_pstate=active` and `NVreg_EnablePCIeGen3=1` of the README are left out

- Status: Accepted
- Date: 2026-12-18
- Area: `modules/power`, `modules/graphics`
- Decided by: user

## Context

- The README asks `intel_pstate=active` "to let Intel optimally manage C-States", and
  `NVreg_EnablePCIeGen3=1` to force "max PCIe bus speed". Analysis:
  `claude_docs/reports/plans/2026-12-18-power-management.md`.
- `intel_pstate` drives P-states, the frequencies, not C-states, the idle states;
  `active` is already its default on every Intel CPU with HWP, where the CPU picks its
  own frequency; on one without HWP the default is `passive`
  (`Documentation/admin-guide/pm/intel_pstate.rst:14-20,68,195-199` of Linux 6.18.68,
  the pinned kernel).
- `EnablePCIeGen3` exists for Kepler Quadro, Tesla and NVS cards on Sandy Bridge-E, and
  is "completely unsupported" (`kernel-open/nvidia/nv-reg.h:301-320` at 620.85.02); the
  open modules drive nothing older than Turing (`claude_docs/code/modules/graphics.md`).

## Drivers

1. A measure or a source for a setting chosen for speed or power (principle 18).
2. Nothing without a present use (principle 10).

## Options

| Option | Measure or source | Present use |
| --- | --- | --- |
| Status quo: neither set, the README corrected by the owner | nothing added | none needed |
| Both as written | no source of a benefit of `active` without HWP; none for Gen3 on Turing or newer | none with HWP; none on any card the open modules drive |
| `CPU_DRIVER_OPMODE_ON_*=active` of TLP (`tlp.conf.in:139-147` of TLP 1.10.2), Gen3 left out | the same gap | the same |

## Decision

- Chosen: the status quo; the owner corrects the two lines of the README.
- Why it wins: both alternatives add settings with no source of a benefit (principle 18,
  "is not added"). It loses nothing.
- Details: `claude_docs/code/modules/power.md`, `claude_docs/code/modules/graphics.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Both as written | drivers 1 and 2 | `intel_pstate.rst:68,195-199`; `nv-reg.h:301-320` | for `intel_pstate`, a source showed a benefit of `active` without HWP; for Gen3, the open modules drove a Kepler card |
| TLP's operation mode | drivers 1 and 2 | the same | the same |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| None: nothing is added | | |

## Confirmation

- None: nothing is added, so nothing can leave the decision but a new setting, which its
  review reads against this ADR.

## Critique

- `claude_docs/reports/plans/2026-12-18-power-management.md`, "Independent critique":
  Strongest objection, `A17`: "since Skylake" was not in the cited file, and the risk
  row described the decision; accepted, both fixed. On the draft, finding 4 showed that
  `intel_pstate=active` changes an Intel CPU without HWP; accepted.

## Consequences

- Two lines of the README no longer ask for what the system does: the owner corrects
  them.

## Revisit when

- A source shows a benefit of the active mode without HWP.
