<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0006. Dynamic Boost stays on with a battery and a recent NVIDIA card, and the registers of the CPU stay closed

- Status: Accepted
- Date: 2026-12-18
- Area: `modules/graphics`
- Decided by: user

## Context

- Dynamic Boost (`nvidia-powerd`) moves one power limit between the CPU and the NVIDIA
  card of a laptop; it is on with a battery and an NVIDIA card from Turing on
  (`modules/graphics/nvidia.nix:14`).
- In a VM it asked for `/dev/cpu/*/msr`, the registers of the CPU, which the power slice
  keeps closed (`modules/power/profiles.nix:11`). Chapter 22 of the README of driver
  620.85.02 lists only files of sysfs among its software requirements; among its hardware
  ones, Intel Comet Lake or AMD Renoir or newer and support in the firmware, which the
  slice does not check. It writes `scaling_max_freq` of the CPU, on mains and on battery
  (chapter 22). It may also keep the card on (`claude_docs/code/modules/graphics.md`,
  "Open points").
- No real hardware settles it within the plan of power management (ADR 0008).

## Drivers

1. The smallest privilege (principle 16).
2. No silent failure (principle 11), and committed code that works (principle 5).

Constraint: Dynamic Boost on with a battery (the user decided, `graphics.md`).

## Options

| Option | Privilege | Silent failure |
| --- | --- | --- |
| Status quo: on, registers closed | none added | may do nothing, or keep the card on, without a word (inferred from a VM journal and chapter 22) |
| Open the registers read-only where Dynamic Boost runs (`hardware.cpu.x86.msr.settings.allow-writes = "off"`, `nixos/modules/hardware/cpu/x86-msr.nix:70-77,98` of nixpkgs) | `root` reads the registers of the CPU, for a need no source confirms | removes one cause, if it is the cause |
| Open them read and write | `root` also writes them | the same |
| Remove Dynamic Boost | none added | none |

## Decision

- Chosen: the status quo, by the owner; Claude recommended removing it.
- Why it wins: it keeps the constraint and the smallest privilege. It loses on driver 2:
  it may do nothing, or keep the card on, without a word; the owner accepted it.
- Details: `claude_docs/code/modules/graphics.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Open them read-only | driver 1 | chapter 22 lists no registers | a journal on real hardware showed them read |
| Open them read and write | driver 1, further | the same | the same, with writes |
| Remove Dynamic Boost | the constraint | `graphics.md` | it kept the card on, or did nothing |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| It does nothing, for the registers or for a laptop outside its hardware requirements | none | a hope, an open point of `graphics.md` |
| It keeps the card on (ADR 0004) | none | a hope |
| It writes `scaling_max_freq` while `power-saver` turns the turbo off: two writers of the limits of the CPU on battery | none | a hope, an open point of `graphics.md` |

## Confirmation

- The unit tests of the graphics slice (Dynamic Boost with a battery) and of the power
  slice (the registers held closed).

## Critique

- `claude_docs/reports/plans/2026-12-18-power-management.md`, "Independent critique".
  Strongest objection, `A5`: the first version left out the second writer of the limits of
  the CPU and the hardware requirements of chapter 22; accepted, both are risks now.

## Consequences

- The open points of `graphics.md` on Dynamic Boost stay open.

## Revisit when

- A machine with Dynamic Boost runs monadOS, or NVIDIA documents the registers among its
  requirements.
