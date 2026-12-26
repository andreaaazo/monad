<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Power

- Budget: 1600 words (the user decided, 2026-12-21)

## Files

| File | What it holds |
| --- | --- |
| `governor.nix` | the governor, behind its gate |
| `options.nix` | the schema |
| `pci.nix` | the PCI devices that sleep on battery, the drivers left alone |
| `profiles.nix` | TLP, with the two profiles |
| `report.nix` | whether every processor lists `cppc`; no module |
| `sata.nix` | with no battery, the SATA links at full power |
| `server.nix` | a server (`claude_docs/code/modules/power/server.md`) |
| `tests.nix` | the unit tests |
| `vm-test/` | `test:slice`, with a test charger |

## How it works

- TLP (1.10.2) sets two profiles, no `balanced` (the user decided); the workstation passes
  `battery`:

  | What | `performance` | `power-saver` |
  | --- | --- | --- |
  | preference of the CPU (EPP, or EPB on an older Intel) | `performance` | `power` |
  | turbo | on | off |
  | governor, past its gate | `performance` | `powersave` |
  | floor of an Intel CPU, % of its top turbo | 100 | 0 |
  | fans and power limits of the firmware | `performance` | `balanced` |
  | PCI devices, but those of the list | `on`, awake | `auto`, asleep when idle |
  | PCIe links (ASPM) | `performance` | `default`, the firmware's |
  | power profile of an Intel card on `xe` | `base` | `power_saving` |
  | performance level of an AMD card on `amdgpu` | `auto` | `low` |

- With a battery the profile follows the charger; without one it is always `performance`
  (the user decided), since a phone on USB-C looks to TLP like a charger removed
  (`ucsi/psy.c`, trial).
- By hand, until the charger moves: `sudo tlp performance` or `sudo tlp power-saver`;
  `sudo tlp start` goes back, `tlp-stat -m` shows it. Never `tlp ac` or `tlp bat`, which
  hold the profile (`tlp-func-base.in`).
- `TLP_DISABLE_DEFAULTS = 1`: without it TLP gives each key not written here its default
  (`defaults.conf`), ABM on in `power-saver` and `balanced` among them, and changes disks,
  devices, Wake-on-LAN, Wi-Fi, sound, SATA links, USB and the NMI watchdog.
- `TLP_AUTO_SWITCH = 1` with a battery, since 2 keeps a profile set by hand past the
  charger; 0 without one (`tlp-func-base.in`).
- On battery the firmware gets `balanced`: some laptops lack `low-power`, and TLP 1.10 skips
  it in silence (`asus-wmi.c`, `dell-pc.c`).
- TLP writes the floor only where `intel_pstate` runs; the kernel raises 0 to the CPU's
  lowest (`intel_pstate.c`).
- `powersave` follows the load on an active driver, and holds the lowest frequency on a
  passive one (`cpufreq_powersave.c`). So with a battery the governor is set only when every
  processor lists `cppc` and the last `amd_pstate=` is `active`; else the kernel picks one
  (ADR 0013). A passive desktop crawls in a `power-saver` by hand (accepted).
- nixpkgs starts a real AMD machine `active` (`facter/amd-cpu.nix`), not this slice (ADR
  0007). With no mode the firmware may keep the driver out. The gate misses a mode typed in
  the boot menu, the spelling `amd-pstate=`, a missing `_CPC` table, another driver before
  it, and a failed start (`amd-pstate.c`).
- On the active driver `performance` holds an AMD processor from its nominal frequency, or
  the minimum its firmware sets, and the kernel refuses `power`, so TLP writes the governor
  first (`amd-pstate.c`, `tlp.in`).
- Not measured: the speed the floor and the governor keep on mains. `nvidia-powerd`'s cap
  wins over both (`intel_pstate.c`, `amd-pstate.c`, ADR 0006): where Dynamic Boost acts, a
  game with and without the one that holds the CPU; if faster without, it goes.
- The list of `pci.nix` leaves alone the graphics cards, the sound, USB and USB-C functions
  the kernel ties to them (`quirks.c`) and the PCIe ports above: one held awake keeps the
  card on, a port by inference (ADR 0004, 0014).
- TLP knows a device by its driver, or by an address that moves. So the sound on
  `snd_hda_intel` and every USB controller stay out; `mei_me` is TLP's own default
  (`defaults.conf`).
- Under `auto` a device sleeps if its driver lets it or, with none, with the port above it
  (`pci-driver.c`): not an NVMe disk nor, by inference, a SATA controller, whose ports forbid
  it (`libata-transport.c`).
- `sudo tlp balanced` reads `_ON_BAT` (`05-tlp-func-pm`): the devices go as on battery; the
  floor, the governor and ASPM stay.
- Not measured: what the sleep of a device saves, and the wake that `on` spares it, 10 ms
  from D3hot, 100 from D3cold (`drivers/pci/pci.h`).
- Where the firmware keeps ASPM, the kernel refuses the write (`pci_root.c`):
  `sudo tlp-stat -e` adds "(using BIOS preferences)" (`tlp-stat.in`). TLP writes `default`
  before a suspension.
- With no battery, `ahci.mobile_lpm_policy=1` holds each SATA link at full power (`libata.h`,
  `ahci.c`), also in a `power-saver` by hand; with a battery the kernel chooses (ADR 0014).
- Not measured: the wake the parameter spares a SATA link, 10 ms at most from slumber, 20
  from DevSleep (`Kconfig`), which the kernel gives where the machine suspends to idle
  (`ahci.c`): there a desktop draws more asleep.
- Not measured: the wake from L1 that `performance` spares a link, 64 µs or more, up to 3.1 ms
  with L1.2 (`aspm.c`).
- The cards join the two profiles with TLP's values (the user decided, ADR 0005), where
  their file exists (`45-tlp-func-gpu`); on mains the kernel's, so a card goes back after
  `power-saver`. TLP overwrites a `manual` level of CoreCtrl or LACT.
- Left out: `i915`, of Tiger Lake to Meteor Lake and Arc DG1, DG2 (`xe_pci.c`), whose keys
  are rejected below; `radeon`; NVIDIA, alike in both profiles
  (the user decided, ADR 0004).
- Not measured: the power the cards save, and the wake of a sleeping discrete card at each
  write (`amdgpu_pm.c`); `tlp-stat -g` shows their values.
- `hardware.cpu.x86.msr.enable` is off by `mkForce`, over the module of TLP (`tlp.nix`): it
  opens the registers of the CPU to `root`.
- TLP runs at boot, when the charger moves and around a suspension (`tlp.rules.in`).
- The unit tests hold what the slice writes word for word, and `tlp-pd` and `powertop` off,
  on eleven laptops and desktops, physical and virtual, both makers, both settings, one with
  `vader`'s values (the user decided, ADR 0032); each key is in TLP's source (ADR 0017).
- Edge cases: a virtual laptop without form; a laptop declared without battery; a laptop or
  desktop not started active; one with two processors; no processor, refused.
- `vm-test/` (ADR 0008), on `q35`: the profile, the ASPM policy and the `virtio-pci` devices
  follow the charger; a sound card of the list stays `on`; the listed drivers exist; `ahci`
  reads 1.

## Rejected

| Option | Why not |
| --- | --- |
| power-profiles-daemon | `balanced` cannot be removed, and its values are in the program (the user decided) |
| TuneD | a daemon in Python, always running, whose switch asks for `balanced` too (the user decided) |
| `low-power`, or its name in `host.nix` | a wrong name gives no error (the user decided) |
| One preference of the CPU | the same value on mains and on battery (the user decided) |
| The three profiles of the README, as specialisations or as TLP profiles | they wait for the plan of the kernel (the user decided, ADR 0005) |
| `auto` for an AMD card in `power-saver` | it saves nothing; it would win if `low` stuttered |
| `high` for an AMD card in `performance` | the highest clocks all day, where `auto` raises them on demand (the user decided) |
| Frequency caps of Intel cards | MHz valid in one card's range, with no default and an error only at runtime |
| The keys of the cards in the graphics slice, or only with the card | two slices would write TLP, which already skips a missing file |
| ABM, `AMDGPU_ABM_LEVEL_*` | the graphics slice keeps it off (the user decided, ADR 0016) |
| `intel_pstate=active` | already the default with HWP (the user decided, ADR 0007) |
| A cap in `power-saver`; the sound, the disks, held writes, AHCI, radios, USB and the NMI watchdog on battery | each host's choice, a loss, or no measured gain (the user decided) |

## Open points

- On the first AMD laptop past the gate, `scaling_driver` must read `amd-pstate-epp`, or it
  crawls on battery.
- On the first discrete card, on mains: the functions beside it read `auto` in
  `power/control` (`quirks.c`), the card as before the switch. One with no driver, held
  awake, keeps it on (ADR 0014).
- No test sees NVIDIA's driver renamed, nor one split in two.
- No real CPU, card or laptop is tested (the user decided, ADR 0008), and no job of CI reads
  the governor.
- The module of TLP turns off `systemd-rfkill` (`tlp.nix`): a radio off by `rfkill` is on
  after a reboot.
- auto-cpufreq, system76-power and `powertop --auto-tune` were never weighed.
- A `radeon` card numbered before an `amdgpu` one stops TLP before it (`45-tlp-func-gpu`).
- After a revert, these stay until a restart: a card on `low` or `power_saving`, the PCI
  devices, the ASPM policy, the floor, at 100 or, on battery, at the top without turbo
  (`intel_pstate.c`), and the governor, under which `power` is refused.
- TLP 1.11 maps `_ON_AC` to `_ON_PRF` and `_ON_BAT` to `_ON_BAL` (`rename.conf`), keeps
  `_ON_SAV`, and can bring back `low-power` beside `balanced` (the user decided to wait);
  the slice then moves every key at once.
