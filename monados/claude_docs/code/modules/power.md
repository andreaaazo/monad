<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Power

## Files

| File | What it holds |
| --- | --- |
| `options.nix` | the options |
| `profiles.nix` | TLP, with the two profiles |

## How it works

- `modules/power/`: the power profiles of the processor and of the firmware.
  There are two and no `balanced` (the user decided):

  | What | `performance` | `power-saver` |
  | --- | --- | --- |
  | preference of the CPU (EPP, or EPB on an older Intel) | `performance` | `power` |
  | turbo | on | off |
  | fans and power limits of the firmware | `performance` | `balanced` |

- `monad.power.battery`, from the workstation setting `battery`, decides who
  chooses. With a battery the profile follows the charger; without one it is
  always `performance`. The fact is needed: on a desktop, a phone charged from a
  USB-C port looks to TLP like a charger that was removed (`ucsi/psy.c` of Linux
  6.18), and the CPU would slow down. Seen in a VM.
- By hand, until the charger moves or the machine restarts:
  `sudo tlp performance` or `sudo tlp power-saver`. `sudo tlp start` goes back to
  the automatic choice, and `tlp-stat -m` shows the profile in use, without
  `sudo`. Never `tlp ac` or `tlp bat`: they hold the profile, which then no longer
  follows the charger (`tlp-func-base.in` of TLP 1.10.2).
- `TLP_DISABLE_DEFAULTS = 1`: by itself TLP also changes the Wi-Fi, the sound
  card, the disks and USB, which belong to other slices. With it, TLP applies
  only what is written here.
- `TLP_AUTO_SWITCH = 1` and not 2, its default: 2 keeps a profile chosen by hand,
  so after a `tlp balanced` the charger would no longer change it.
- The firmware gets `balanced` on battery, and not `low-power`: this is a value of
  the firmware and not a third profile. A name that a laptop does not have is
  ignored without a word, so the fans and the limits would stay on `performance`.
  The 13 laptop drivers of Linux 6.18 all have `balanced`; those of ASUS and of
  many Dell have no `low-power` (`asus-wmi.c`, `dell-pc.c`).
- The governor is not set. `powersave` is right with the drivers of the recent
  CPUs, and on the others it holds the lowest frequency; the kernel already
  chooses the right one for each.
- A value the machine does not have is skipped: a CPU without a preference still
  changes the turbo, and one without turbo its preference.
- `hardware.cpu.x86.msr.enable` is off, with `mkForce` because the module of TLP
  sets it without `mkDefault`: it opens the registers of the CPU to `root`, and
  TLP writes these values without it.
- TLP is not a daemon: it runs at the boot, when the charger moves and around a
  suspension. It adds 5 MiB.
- Verified in a VM with a battery, a CPU and a firmware made for the test: the
  profile changes 0.1 or 0.2 seconds after the charger; a CPU without a
  preference; a desktop with a phone on USB-C; no failed unit.

## Open points

- No real CPU or laptop is tested, nor how much battery `power-saver` gains.
- The module of TLP turns off `systemd-rfkill`: a Wi-Fi or a Bluetooth turned off
  with `rfkill` is not remembered after a reboot.
