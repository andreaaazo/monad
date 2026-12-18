<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Decisions

The register of the ADRs of the project: one line for each, in the order they were
written. A line is only ever added, never changed: the status of an ADR is in its file,
and a new decision that replaces an old one says so in its own line. Read from the top,
this is the history of the project.

| ADR | Date | Area | Decision |
| --- | --- | --- | --- |
| [0001](0001-adopt-the-harness.md) | 2026-12-18 | `claude_docs` | What Claude knows of the project lives in `CLAUDE.md` and `claude_docs/`, kept by Claude alone, and the skills act as the roles of an engineering company, hold their bar, and get the critique their risk asks for |
| [0002](0002-nothing-outside-the-harness-points-to-claude-docs.md) | 2026-12-18 | `claude_docs` | Nothing outside `CLAUDE.md`, `.claude/` and `claude_docs/` names or points to `claude_docs/` or what it holds, and a change inside it is described by what changes; words only, from today |
| [0004](0004-the-nvidia-card-turns-off-when-idle-on-every-notebook.md) | 2026-12-18 | `modules/graphics` | The NVIDIA card turns off when idle on every notebook with two cards: before GA102 through the `finegrained` option of nixpkgs, with offload and no offload command; from GA102 by the driver |
| [0005](0005-the-power-profiles-stay-two-runtime-profiles.md) | 2026-12-18 | `modules/power` | The power profiles stay the two runtime profiles of TLP, with the Intel and AMD graphics cards added; a specialisation waits for a kernel per profile |
| [0006](0006-dynamic-boost-stays-on-and-the-cpu-registers-stay-closed.md) | 2026-12-18 | `modules/graphics` | Dynamic Boost stays on with a battery and a recent NVIDIA card, and the registers of the CPU stay closed |
| [0007](0007-two-tweaks-of-the-readme-are-left-out.md) | 2026-12-18 | `modules/power`, `modules/graphics` | `intel_pstate=active` and `NVreg_EnablePCIeGen3=1` of the README are left out |
| [0008](0008-the-power-plan-is-verified-in-virtual-machines-only.md) | 2026-12-18 | `modules/power`, `modules/graphics` | The plan of power management is verified by unit tests and by a VM test of the power slice in CI, with no step on real hardware |
| [0010](0010-the-backlight-of-amd-panels-keeps-its-colours-in-every-profile.md) | 2026-12-18 | `modules/power` | The backlight of AMD panels keeps its colours in every profile: TLP does not turn ABM on |
