<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Power

## Files

| File | What it holds |
| --- | --- |
| `options.nix` | the schema |
| `profiles.nix` | TLP, with the two profiles |
| `tests.nix` | the unit tests: the switch with and without a battery, the registers of the CPU closed |
| `vm-test/` | the test in a virtual machine: the profile follows a test charger, in `test:slice` |

## How it works

- `modules/power/`: the power profiles of the processor and of the firmware, through TLP
  (1.10.2, pinned), turned on by the workstation, which passes its setting `battery`.
  Two profiles and no `balanced` (the user decided):

  | What | `performance` | `power-saver` |
  | --- | --- | --- |
  | preference of the CPU (EPP, or EPB on an older Intel) | `performance` | `power` |
  | turbo | on | off |
  | fans and power limits of the firmware | `performance` | `balanced` |

- `battery` decides who chooses (the user decided). With a battery the profile follows
  the charger; without one it is always `performance`. The fact is needed: on a desktop,
  a phone charged from a USB-C port looks to TLP like a charger that was removed
  (`ucsi/psy.c` of Linux 6.18), and the CPU would slow down. Seen in a VM.
- By hand, until the charger moves or the machine restarts: `sudo tlp performance` or
  `sudo tlp power-saver`. `sudo tlp start` goes back to the automatic choice, and
  `tlp-stat -m` shows the profile in use, without `sudo`. Never `tlp ac` or `tlp bat`:
  they hold the profile, which then no longer follows the charger (`tlp-func-base.in` of
  TLP 1.10.2).
- `TLP_DISABLE_DEFAULTS = 1`: by itself TLP also changes the Wi-Fi, the sound card, the
  disks and USB, which belong to other slices. With it, TLP applies only what is written
  here.
- `TLP_AUTO_SWITCH = 1` with a battery, and not 2, its default: 2 keeps a profile chosen
  by hand, so after a `tlp balanced` the charger would no longer change it. Without a
  battery it is 0, and the profile stays the default one, `performance`.
- The firmware gets `balanced` on battery, and not `low-power`: this is a value of the
  firmware and not a third profile. A name that a laptop does not have is ignored without
  a word, so the fans and the limits would stay on `performance`. The 13 laptop drivers of
  Linux 6.18 all have `balanced`; those of ASUS and of many Dell have no `low-power`
  (`asus-wmi.c`, `dell-pc.c`).
- The governor is not set (the user decided). `powersave` is right with the drivers of the
  recent CPUs, and on the others it holds the lowest frequency; the kernel already chooses
  the right one for each. `performance` would hold the highest frequency at any load on
  Intel.
- A value the machine does not have is skipped: a CPU without a preference still changes
  the turbo, and one without turbo its preference.
- `hardware.cpu.x86.msr.enable` is off, with `mkForce` because the module of TLP sets it
  without `mkDefault` (`tlp.nix`): it opens the registers of the CPU to `root`, and TLP
  writes these values without it. A unit test holds it off.
- TLP is not a daemon: it runs at the boot, when the charger moves and around a
  suspension. It added 5 MiB (measured).
- `vm-test/` starts a machine with the slice, a battery and the test charger of the
  kernel, `test_power` (`CONFIG_TEST_POWER=m` in the configuration of the pinned kernel),
  in `task test:slice`, the job `slices` of CI (ADR 0008). `tlp-stat --mode` must say
  `performance/AC` after the boot; once `ac_online` of the module is `off`, the kernel
  sends a `change` of `power_supply`, the udev rule of TLP runs `tlp auto`
  (`tlp.rules.in` of 1.10.2), and it must say `power-saver/SAV`; `on` again,
  `performance/AC`; then the system must be running with no failed unit
  (`systemctl is-system-running --wait`). It shows the choice of TLP, which TLP writes
  before it applies the values (`PWRRUNFILE`, `tlp-func-base.in`), not the values on the
  hardware: a VM has none of it. The first step shows only that TLP started: with no
  charger seen it chooses `performance` too, its default (`tlp-func-base.in`).
- Verified in a VM with a battery, a CPU and a firmware made for the test: the profile
  changed 0.1 or 0.2 seconds after the charger; a CPU without a preference; a desktop with
  a phone on USB-C; no failed unit.

## Rejected

| Option | Why not |
| --- | --- |
| power-profiles-daemon | `balanced` cannot be removed, and the values of its profiles are written in the program (the user decided) |
| TuneD | a daemon in Python, always running; its switch for the desktop asks for `balanced` too (the user decided) |
| `low-power` for the firmware, or its name in `host.nix` | some laptops do not have it, and a wrong name gives no error (the user decided) |
| A fixed preference for the CPU, without profiles | the same value on mains and on battery (the user decided) |
| The three profiles of the README as specialisations | a whole system each, switched by a reboot, or by `root` until the reboot; without a kernel per profile the README names no difference between Gaming and Performance: they wait for the plan of the kernel (the user decided, ADR 0005) |
| Three TLP profiles, `balanced` included | the same gap of content, and two profiles were chosen (the user decided, ADR 0005). The Intel and AMD cards are chosen to join the two, not built yet (ADR 0005) |
| ABM of AMD panels, `AMDGPU_ABM_LEVEL_*` | it lowers the backlight at the cost of the colours, which stay faithful in every profile; the kernel keeps it off, so nothing is set (the user decided, ADR 0010) |
| `intel_pstate=active`, as the README asks | already the default with HWP; without HWP no source gives a benefit; it drives P-states, not C-states (the user decided, ADR 0007) |

## Open points

- No real CPU or laptop is tested, nor how much battery `power-saver` gains; the plan of power
  management has no step on real hardware (the user decided, ADR 0008).
- The module of TLP turns off `systemd-rfkill` (`tlp.nix`): a Wi-Fi or a Bluetooth turned
  off with `rfkill` is not remembered after a reboot.
