<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0008. The plan of power management is verified by unit tests and by a VM test of the power slice in CI, with no step on real hardware

- Status: Accepted
- Date: 2026-12-18
- Area: `modules/power`, `modules/graphics`
- Decided by: user

## Context

- The plan of power management
  (`claude_docs/reports/plans/2026-12-18-power-management.md`) puts the Intel and AMD
  cards in the profiles and turns the NVIDIA card off (ADRs 0004 and 0005). No host has a
  battery or an NVIDIA card: vader is a placeholder with the report of a VM
  (`claude_docs/code/hosts.md`).
- No VM of CI reaches the two slices today: `task test:slice`, the job `slices` of
  `.github/workflows/monados.yml`, holds only disks and persistence
  (`flake-modules/vm-tests.nix:26-28`), and `task test:host` boots vader, with one emulated
  card and no battery (`hosts/vader/host.nix:9`, its `facter.json`). A VM can have a
  battery made for the test: the power slice was seen switching with the charger in one,
  by hand (`claude_docs/code/modules/power.md`). No VM of CI holds an NVIDIA card, so none
  fires the rules of `finegrained`.
- No benchmark of power or graphics exists, since none can run in CI (the user decided,
  `claude_docs/code/benchmarks.md`).
- The owner first chose to see the area on real hardware before building what it needs,
  then ruled it out: "perche provare in hardware vero? no quello no"; asked again, the
  owner chose to build everything now, verified with unit tests and in the VMs of CI.

## Drivers

1. Every change with its test at the lowest level that catches its failure, run in CI
   (principle 4).
2. A measure, or else a source, for a power setting (principle 18).
3. The cost in CI (principle 14).

Constraints: no step on real hardware in this plan (the user decided, 2026-12-18); the
long tests run in CI only (ADR 0001).

## Options

| Option | What CI catches | Measure or source | Cost in CI |
| --- | --- | --- | --- |
| Unit tests only, the status quo of the two slices | the settings, at evaluation; a unit that fails at boot, or a switch that does not happen, is not seen | sources | none |
| Unit tests, and a VM test of the power slice with a battery in `task test:slice`; the NVIDIA card in unit tests only | adds the boot and the switch of TLP with the charger | sources | one VM more |
| Real hardware first, then only what it needs | adds what no VM shows | adds a check by hand | none |

## Decision

- Chosen: unit tests, and a VM test of the power slice with a battery in `task test:slice`,
  the job `slices` of CI, added by increment 1; the NVIDIA card is held by unit tests only, since no VM of CI holds
  one. Each effect on power is marked not measured, with its source.
- Why it wins: on driver 1, over unit tests only; on driver 2, where a source stands for
  the measure; it keeps both constraints. It loses on driver 3, one VM more, which the
  design of increment 1 weighs, and on what only a machine shows: the effects on power,
  RTD3 on a real platform, Dynamic Boost, unseen within the plan; the owner accepted it.
- Details: `claude_docs/code/modules/graphics.md`, `claude_docs/code/modules/power.md`;
  the plan, increment 1.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Unit tests only | driver 1 | `flake-modules/vm-tests.nix:26-28`: no VM reaches the power slice | no failure of TLP could show only at boot |
| Real hardware first | the first constraint | the owner's answer, 2026-12-18 | a machine existed and the owner allowed tests on it |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A setting has no effect, or the opposite one, and nothing tells | each value names its source; the open points of `graphics.md` and `power.md` stay | none: a hope |
| The VM test slows CI | the design of increment 1 weighs it (principle 14) | none yet |

## Confirmation

- The VM test of the power slice in `task test:slice`, once increment 1 adds it; until then,
  none.

## Critique

- `claude_docs/reports/plans/2026-12-18-power-management.md`, "Independent critique".
  Strongest objection, `B3`: the first version chose "the virtual machines of CI" when no
  VM of CI reaches the two slices, and named no test; accepted, the VM test is now named,
  with its job, and the NVIDIA card is said to be held by unit tests only.

## Consequences

- One VM test more in the job `slices`. The open points on real hardware in `graphics.md` and
  `power.md` stay open, for the first real machine.

## Revisit when

- A machine with a battery or an NVIDIA card runs monadOS, or a runner of CI gives a VM a
  graphics card.
