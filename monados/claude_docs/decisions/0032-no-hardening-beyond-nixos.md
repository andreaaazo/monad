<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0032. No hardening beyond what NixOS already does

- Status: Accepted
- Date: 2026-12-13
- Area: `core`
- Decided by: Claude, approved by user

## Context

Guides list many hardenings of the kernel and the system, and each one has a cost on a
workstation.

## Decision

- No list of kernel settings from guides, no `protectKernelImage`, no
  `lockKernelModules`, no AppArmor, no USBGuard.
- Details: `claude_docs/code/core.md`.

## Rejected

| Option | Why not |
| --- | --- |
| The lists of kernel hardening found in guides | read in a VM, the kernel of NixOS already restricts `dmesg`, kernel pointers, BPF, `ptrace` and `userfaultfd`; nixpkgs removed its `hardened` profile and kernel in 26.05 |
| `security.protectKernelImage` | it turns hibernation off |
| `security.lockKernelModules` | a device plugged in after the boot finds no driver; for servers |
| AppArmor | 52 MiB, and four services of nixpkgs bring a policy |
| USBGuard | it can refuse the keyboard; for machines that strangers can reach |
