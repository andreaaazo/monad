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

- `modules/power/`: the power profiles of the processor, of the firmware and of the Intel
  and AMD graphics cards, through TLP (1.10.2, pinned), turned on by the workstation,
  which passes its setting `battery`. Two profiles and no `balanced` (the user decided):

  | What | `performance` | `power-saver` |
  | --- | --- | --- |
  | preference of the CPU (EPP, or EPB on an older Intel) | `performance` | `power` |
  | turbo | on | off |
  | fans and power limits of the firmware | `performance` | `balanced` |
  | power profile of an Intel card on `xe` | `base` | `power_saving` |
  | performance level of an AMD card on `amdgpu` (DPM) | `auto` | `low` |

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
  the turbo, and one without turbo its preference. TLP writes a card only where its file
  exists, `power_profile` of each GT of an `xe` card, `power_dpm_force_performance_level`
  of an `amdgpu` one (`func.d/45-tlp-func-gpu`), so the keys need no condition on the
  report.
- The cards join the two profiles (the user decided, ADR 0005) with TLP's own defaults
  (`defaults.conf` of 1.10.2), which `TLP_DISABLE_DEFAULTS` skips, so they are written
  here. The kernel accepts them (`xe_guc_pc_set_power_profile` in `xe_guc_pc.c`,
  `power_dpm_force_performance_level` in `amdgpu_pm.c`, Linux 6.18.68). On mains they
  are the kernel's defaults, written so a card goes back after `power-saver`.
  `power_saving` asks the firmware of an `xe` card (GuC SLPC) for its power-saving
  profile; `low` forces the clocks of an AMD card to the lowest state, so a game or a
  video on battery may stutter: `sudo tlp performance` until the charger moves.
  power-profiles-daemon 0.30 writes the same `low` and `auto`, but only on AMD
  processors (`ppd-action-amdgpu-dpm.c`); TLP writes every `amdgpu` card, a discrete one
  beside an Intel processor too, and overwrites a level that a tool such as CoreCtrl or
  LACT set to `manual`, which power-profiles-daemon leaves alone. The keys are written
  `_ON_AC` and `_ON_SAV`, as those of the CPU: `balanced`, which only `tlp balanced` by
  hand reaches, leaves the cards as they are.
- Left out: `i915`, whose only keys are frequencies in MHz, valid only in each card's
  range and with no default (`tlp.conf.in`). On Linux 6.18 `xe` drives by default only
  Lunar Lake, Battlemage and Panther Lake; Tiger Lake to Meteor Lake, and the Arc cards
  DG1 and DG2, stay on `i915` (`require_force_probe` in `xe_pci.c`), so they get no
  value. `radeon`, which TLP writes only with `RADEON_DPM_STATE` too, a key
  `tlp.conf.in` of 1.10.2 no longer documents; NVIDIA, whose RTD3 is the same in both
  profiles (ADR 0004); ABM (ADR 0010).
- Not measured: the power the cards save on battery; the source of the effect is TLP's
  defaults, and no benchmark of power exists (ADR 0008). Nor what it costs that each write
  wakes a discrete card in runtime suspend (`amdgpu_pm_get_access` in `amdgpu_pm.c`,
  `power_profile_store` in `xe_gt_freq.c`), at the boot, at each move of the charger and
  after a suspension, before it suspends again. `tlp-stat -g` shows the values on a real
  card.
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
| Three TLP profiles, `balanced` included | the same gap of content, and two profiles were chosen (the user decided, ADR 0005); the Intel and AMD cards joined the two instead |
| `auto` for an AMD card in `power-saver` too, as the comment of `tlp.conf.in` recommends | it saves nothing on AMD; it would win if `low` were seen to stutter |
| Frequency caps of Intel cards, `INTEL_GPU_MIN_FREQ_*` and the like | absolute MHz, valid only in each card's range, with no default and an error only at runtime (principles 3 and 11) |
| The keys of the cards in the graphics slice, or only when the report lists the card | two slices would write TLP (principle 1); the condition adds logic and tests for what TLP already skips (principle 10) |
| ABM of AMD panels, `AMDGPU_ABM_LEVEL_*` | it lowers the backlight at the cost of the colours, which stay faithful in every profile; the kernel keeps it off, so nothing is set (the user decided, ADR 0010) |
| `intel_pstate=active`, as the README asks | already the default with HWP; without HWP no source gives a benefit; it drives P-states, not C-states (the user decided, ADR 0007) |

## Open points

- No real CPU or laptop is tested, nor how much battery `power-saver` gains; the plan of power
  management has no step on real hardware (the user decided, ADR 0008).
- The module of TLP turns off `systemd-rfkill` (`tlp.nix`): a Wi-Fi or a Bluetooth turned
  off with `rfkill` is not remembered after a reboot.
- The values of the cards were never seen on a card, and no test fails when they are
  removed: a unit test would repeat them word for word (`claude_docs/code/tests.md`), and
  no VM of CI has an `xe` or `amdgpu` card. A wrong key or value is ignored without a word:
  TLP writes only where the file exists and logs only in debug.
- A `radeon` card numbered before an `amdgpu` one stops TLP before it: its branch returns
  when `RADEON_DPM_STATE` is not set (`set_amdgpu_profile` in `func.d/45-tlp-func-gpu`),
  so the `amdgpu` card keeps its level.
- Once the keys are removed TLP writes nothing to the cards, so after a revert a card
  left on `low` or `power_saving` stays there until the machine restarts.
- TLP 1.11.0 (2026-11-12) renames `_ON_AC` to `_ON_PRF` and maps the old names of these
  keys (`rename.conf`); `_ON_SAV` keeps its name. nixpkgs is still at 1.10.2: when the
  lock brings 1.11, the new names go to every key of the slice at once.
