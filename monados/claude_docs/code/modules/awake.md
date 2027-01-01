<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Awake

## Files

| File | What it holds |
| --- | --- |
| `options.nix` | the schema: the switch |
| `sleep.nix` | the refusal of every kind of sleep, the lid, and no command around a sleep |
| `tests.nix` | its unit test |

## How it works

- `modules/awake/`: turned on by the server roles, whose machine is of no use asleep. A slice,
  since a workstation sleeps.
- `systemd-sleep` refuses, so one setting holds for whoever asks: the lid, the sleep key, a
  program, `systemctl suspend`. With suspension and hibernation refused, their two mixed kinds
  are too (`sleep-config.c`, read).
- The key still reaches logind, which logs `Requested suspend operation not supported` and does
  nothing. A closed lid would log it again at each event of logind, about four lines at each login
  (VM), so logind ignores the lid. The VM test of the SSH slice
  (`claude_docs/code/modules/ssh.md`) presses the key and closes a lid.
- `poweroff` and `reboot` stay.
- `powerManagement.enable = false`: with it NixOS starts `post-boot` at each start, stops it at each
  stop, and runs `sleep-actions` before a sleep, for the commands that a module adds; here both are empty
  (`config/power-management.nix`, pinned source). A module that adds one is then not obeyed, and nothing
  says so. What sets the processor reads other options: the governor (`tasks/cpu-freq.nix`), powertop and
  the SATA links have their own, and facter names none.

## Rejected

| Option | Why not |
| --- | --- |
| `HandleLidSwitch` and the keys of logind alone | `systemctl suspend` and each program still work, one setting for each door |

## Open points

- A real lid and a real key: not tested.
- Firmware that sleeps by itself, with no question to the system: nothing here sees it.
