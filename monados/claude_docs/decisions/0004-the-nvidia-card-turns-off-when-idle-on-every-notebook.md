<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0004. The NVIDIA card turns off when idle on every notebook with two cards: before GA102 through the `finegrained` option of nixpkgs, with offload and no offload command; from GA102 by the driver

- Status: Accepted
- Date: 2026-12-18
- Area: `modules/graphics`
- Decided by: user

## Context

- The README asks "Power Management Disabled ... to prevent GPU wake-up latency"; the
  owner asked to turn the discrete card off. Analysis:
  `claude_docs/reports/plans/2026-12-18-power-management.md`.
- RTD3 (PCI-Express Runtime D3) is the driver cutting the power of an idle card. Driver
  620.85.02, the pinned one, defaults to fine-grained RTD3 on a notebook whose chip is
  GA102 or newer, and to none on older chips and on every desktop
  (`src/nvidia/arch/nvalloc/unix/src/dynamic-power.c:780-796` of
  `NVIDIA/open-gpu-kernel-modules` at 620.85.02; README of the driver, chapter 21).
- In device IDs that line falls at `0x2200`: in `pci.ids` of hwdata 0.413, the pinned one,
  every NVIDIA graphics chip below it is Turing or GA100, a card for data centres, which
  the default leaves off too; every one from it is GA102 or newer (verified with `awk` on
  `share/hwdata/pci.ids`; `supportedchips.html` of 620.85.02 agrees: `0x21D1`, a GTX 1660
  Ti, comes last before `0x2203`, an RTX 3090 Ti). The graphics slice already holds the
  floor of Turing, `0x1E02` (`modules/graphics/report.nix:13`).
- `hardware.nvidia.powerManagement.finegrained` of nixpkgs, which it calls
  "experimental" (`nixos/modules/hardware/video/nvidia.nix:171-174` of the pinned
  nixpkgs), sets `NVreg_DynamicPowerManagement=0x02` and the four udev rules of chapter
  21 that bind and unbind the card, and keeps the three that remove its audio, USB and
  UCSI functions for kernels older than 5.5 only (`nvidia.nix:890,913-932`); on Linux 6.18
  the audio rule would drop the sound over HDMI and DP (chapter 21). It asserts
  `prime.offload.enable` (`nvidia.nix:639`), which asserts the bus IDs of the NVIDIA card
  and of one Intel or one AMD card, never both (`nvidia.nix:597,606-609`).
- Offload writes sections of the X server (`nvidia.nix:703-750`), inert here: the X server
  is off (`services.xserver.enable` evaluates to `false` for vader). It also sets
  `modeset` and `fbdev` of `nvidia-drm` (`nvidia.nix:876-880`), which `modesetting.enable`
  already sets from driver 535 (`nvidia.nix:210`). The command `nvidia-offload` comes only
  with `enableOffloadCmd`, off by default (`nvidia.nix:299-306,786-795`).
- Two premises put to the owner were false and corrected: that offload breaks the choice
  "the system chooses the card", and that device IDs cannot draw the line of GA102. Each
  time the owner chose again.

## Drivers

1. Optimized, Lightweight: the card uses power only when a program uses it (design
   characteristics).
2. The native mechanism of the framework first (principle 8).
3. One source for each fact (principle 9).
4. Nothing without a present use (principle 10).
5. A source for a power setting (principle 18).

Constraints: the system chooses the card, with no command to choose (the user decided,
`claude_docs/code/modules/graphics.md`); the card turns off on every notebook with two
cards, set by monadOS only where the driver leaves it on (the user decided, 2026-12-18).

## Options

| Option | Card off | Native | One source | Present use | Source |
| --- | --- | --- | --- | --- | --- |
| Status quo: the driver default | notebooks from GA102 on only | yes | yes | yes | chapter 21 |
| `finegrained` with offload, no command, on a notebook with two cards and an NVIDIA card below `0x2200` | every notebook with two cards whose platform supports RTD3 | the option of nixpkgs, "experimental" | nixpkgs for the parameter and the rules; the line `0x2200` copies the line of the driver | the bus IDs feed only an assertion, and the X sections stay inert (reproduced by an evaluation) | chapter 21 |
| The same on every notebook with two cards, GA102 on included | the same | the same | nixpkgs | on GA102 or newer it repeats the default, with offload and bus IDs that reach nothing | chapter 21 |
| `0x02` in `hardware.nvidia.moduleParams` and the four rules, written by us, below `0x2200` | the same | NixOS options, the body of `finegrained` copied | a copy that does not follow nixpkgs | yes | chapter 21 |
| `0x00`, the intent of the README | never | yes | yes | none | no source of the latency it saves |
| `0x01`, coarse-grained | only with no program on the driver; Aquamarine 0.16.0 opens every GPU with KMS (`src/backend/drm/DRM.cpp:122-200`), so likely never (inferred) | yes | yes | none | none |

## Decision

- Chosen: `finegrained` with `prime.offload.enable` and without `enableOffloadCmd`, on a
  notebook (a battery) whose report lists exactly two graphics cards: one Intel or AMD,
  and one NVIDIA from `0x1E02` to below `0x2200`. The bus IDs come from `sysfs_bus_id` of
  the facter report, in the decimal form of `nvidia.nix:214-228`. Every other machine is
  not touched: a desktop; a notebook from GA102 on, where the driver does it; a notebook
  with the NVIDIA card alone, which drives its panel and so stays on (chapter 21); three
  cards, which offload refuses (`nvidia.nix:597`).
- Why it wins: on drivers 1, 2 and 5, and on driver 4 over the same option on every
  notebook; it keeps both constraints. It loses on driver 4 for two bus IDs read only by
  an assertion and X sections nothing reads, and on driver 3 for the line `0x2200`, a copy
  of the line of the driver; the owner accepted both.
- The threshold of video memory (chapter 21, `NVreg_DynamicPowerManagementVideoMemoryThreshold`)
  is left to the design.
- Details: `claude_docs/code/modules/graphics.md`; the plan, increment 2.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 1, on notebooks before GA102 | `dynamic-power.c:780-796` | no such notebook were supported |
| Every notebook with two cards | driver 4, on GA102 or newer | `dynamic-power.c:788-796` | the driver dropped its default from GA102 |
| Ours by hand | drivers 2 and 3 | `nvidia.nix:890,913-932` | offload stopped being inert, as with the X server on |
| `0x00` | drivers 1 and 5 | chapter 21 gives no latency | a measure showed that the wake-up hurts |
| `0x01` | driver 1, under Hyprland | `DRM.cpp:122-200` (inferred) | the open device of the compositor did not count as a program |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A platform without RTD3: ACPI `_PR3`; chapter 21 names Intel Coffee Lake or newer, and no AMD platform | the driver falls back to no RTD3 by itself and logs a notice (`dynamic-power.c:883-905`), so it costs nothing over the status quo; `/proc/driver/nvidia/gpus/<id>/power` shows "Runtime D3 status" (chapter 21) | the source; nothing in CI |
| Dynamic Boost keeps the card on (`graphics.md`, "Open points") | none (ADR 0006) | a hope |
| Hyprland keeps the card on through its open device | none in this decision; `AQ_DRM_DEVICES` (`docs/env.md:7` of Aquamarine 0.16.0) is for the design | a hope |
| A wrong bus ID | it reaches only the assertion and the inert X sections: two different pairs give the same system (reproduced by an evaluation) | the unit test of the derivation |
| A report without `sysfs_bus_id`, which nixos-facter v0.4.4 may leave out (`pkg/hwinfo/hardware.go:465-466`) | the empty ID fails the assertion of `nvidia.nix:606-609` at evaluation | the assertion |
| A chip older than GA102 with an ID from `0x2200`, or the reverse | none | `pci.ids` of hwdata 0.413 has none: a hope for the next chips |

## Confirmation

- Unit tests of the graphics slice: on a report with a battery, one Intel or AMD card and
  an NVIDIA card below `0x2200`, `finegrained` and offload are on, the offload command is
  off, and the bus IDs are those of the report; with an NVIDIA card from `0x2200`, with
  the NVIDIA card alone, with three cards, and on a desktop, `finegrained` is off and the
  system evaluates.

## Critique

- `claude_docs/reports/plans/2026-12-18-power-management.md`, "Independent critique".
  Strongest objection, `B1`: the version before rejected the scope before GA102, saying
  device IDs could not draw the line; the line of the driver falls at `0x2200` (verified
  on `pci.ids`); accepted, and the owner chose that scope. Before it, `A1`: the first
  version rejected `finegrained` for breaking "the system chooses the card", which offload
  without its command does not do (reproduced); accepted, and the owner chose it.

## Consequences

- The graphics slice derives two bus IDs from the report and turns `finegrained` on before
  GA102; no effect can be measured in CI (`claude_docs/code/benchmarks.md`: no benchmark
  of power or graphics, the user decided), and none is seen on real hardware within the
  plan (ADR 0008).
- The README line "Power Management Disabled" no longer describes the system: the owner
  corrects it.

## Revisit when

- nixpkgs no longer ties `finegrained` to offload; NVIDIA moves the default from GA102;
  the X server is turned on, and offload stops being inert; a chip falls on the wrong side
  of `0x2200`.
