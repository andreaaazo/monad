<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0030. `fast` or `saving`, chosen in `host.nix`

- Status: Accepted
- Date: 2026-12-13
- Area: `roles`
- Decided by: user

## Context

The Wi-Fi, the Bluetooth and the audio can save power or answer faster, and the choice
is the person's.

## Decision

- Each one is a setting of the workstation with two values, `fast` and `saving`, chosen
  in `host.nix`, as for the disks (the user decided).
- The processor is the exception: its profile follows the charger.
- Without the hardware the services stay idle, so there is no option for it.
- Details: `claude_docs/code/roles.md`.

## Rejected

| Option | Why not |
| --- | --- |
| An option for "has Wi-Fi" or "has Bluetooth" | without the hardware the services stay idle and do not fail |
| Taking `wifi` and `bluetooth` from `battery` | `battery` is a fact of the machine, these are a choice of the person (the user decided) |
| A third value between `fast` and `saving` | the settings of each mode are on or off: it would change nothing |
| A daemon that switches the Wi-Fi, the Bluetooth or the audio while the machine runs | the choice is made in `host.nix`, as for the disks (the user decided). The processor is the exception: its profile follows the charger (see `claude_docs/code/modules/power.md`) |
| A third profile of the audio, with a low latency | each program already asks for the latency it needs |
