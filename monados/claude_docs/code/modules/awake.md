<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Awake

## Files

| File | What it holds |
| --- | --- |
| `options.nix` | the schema: the switch |
| `sleep.nix` | the refusal of every kind of sleep, and the lid |
| `tests.nix` | its unit test |
| `vm-test/awake.py` | presses the key and closes a lid, in the VM test of the SSH slice (`claude_docs/code/modules/ssh.md`) |

## How it works

- `modules/awake/`: turned on by the server roles, whose machine is of no use asleep. A slice,
  since a workstation sleeps.
- `systemd-sleep` refuses, so one setting holds for whoever asks: the lid, the sleep key, a
  program, `systemctl suspend`. With suspension and hibernation refused, their two mixed kinds
  are too (`sleep-config.c`, read).
- The key still reaches logind, which logs `Requested suspend operation not supported` and does
  nothing. A closed lid would log it again at each event of logind, about four lines at each login
  (VM), so logind ignores the lid.
- `poweroff` and `reboot` stay.

## Rejected

| Option | Why not |
| --- | --- |
| `HandleLidSwitch` and the keys of logind alone | `systemctl suspend` and each program still work, one setting for each door |

## Open points

- A real lid and a real key: not tested.
- Firmware that sleeps by itself, with no question to the system: nothing here sees it.
