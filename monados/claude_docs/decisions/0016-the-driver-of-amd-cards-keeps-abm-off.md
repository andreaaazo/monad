<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0016. The driver of AMD cards keeps ABM off, so no program can turn it on while it runs

- Status: Accepted
- Supersedes: 0015
- Date: 2026-12-19
- Area: `modules/graphics`
- Decided by: user

## Context

- ABM dims an AMD panel at the cost of its colours. ADR 0015 had TLP write it off, only at
  the boot, a move of the charger and a resume; the owner asked "sempre massima affidabilita
  ai colori fedeli".
- ADR 0015 left the parameter to the plan of the kernel; it belongs to the driver, and
  chooses no kernel.
- `amdgpu` takes `abmlevel`: -1, its default, leaves ABM to programs; at 0 the driver
  creates no `panel_power_savings` (`amdgpu_drv.c`, `amdgpu_dm.c`, Linux 6.18.68), nor,
  from Linux 6.19, the property "ABM level" a compositor sets.

## Drivers

1. Resilient: no moment in which a program can change the colours.
2. Verifiable: a test holds it.
3. Essential.

Constraint: the colours stay faithful in every profile (the user decided).

## Options

| Option | A window with wrong colours | Test | Cost |
| --- | --- | --- | --- |
| Status quo (ADR 0010) | from when a program turns ABM on | no | none |
| TLP writes 0 (ADR 0015) | until TLP runs again | yes | two keys |
| `abmlevel=0` | none: no file to write | yes | one parameter, from the next boot |
| Both | none | yes | two keys TLP skips |

## Decision

- Chosen: `amdgpu.abmlevel=0` on the command line of the kernel, where nixpkgs writes its
  own `amdgpu` options, in the graphics slice, with no condition on the card; no TLP key.
- Why it wins: driver 1 over TLP, driver 3 over both; it applies only at the next boot.
- Details: `claude_docs/code/modules/graphics.md`.

## Rejected

| Option | Loses on | Would win if |
| --- | --- | --- |
| Status quo | drivers 1, 2 | the colours needed no guarantee |
| TLP writes 0 | driver 1 | the driver lost its parameter |
| `boot.extraModprobeConfig` | principle 12: free text, applied before the command line by kmod | nixpkgs gave it a structured option |
| Only with an AMD card in the report | driver 1 | the parameter harmed without the card |
| Both | driver 3 | the parameter were ignored in silence |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A kernel renames the parameter | `test:host` reads it back | CI, after the merge |
| A real panel still shows `panel_power_savings` | the check after the release | a hope (ADR 0008) |
| `root` reloads the driver with -1, since kmod puts given options last | none: the threat is a program writing the file | kmod read; not tried |

## Confirmation

- A unit test: the parameter once, at 0, with and without an AMD card, beside recent and
  old NVIDIA, with and without a battery, on both makers, real and virtual.
- `test:host`: the loaded driver holds `abmlevel` at 0.

## Critique

- `claude_docs/reports/reviews/2026-12-19-design-the-two-tlp-profiles-at-their-extremes-2.md`
  and `-3`: no test held "with no condition on the card", nor a battery; both now held.

## Consequences

- AMD notebooks save no power through the backlight; no program can offer it.

## Revisit when

- The kernel changes `abmlevel`, or gains a way to turn ABM on that the parameter does not
  close.
