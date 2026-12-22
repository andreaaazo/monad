<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Power

- Budget: 1600 words (the user decided, 2026-12-21)

## Files

| File | What it holds |
| --- | --- |
| `options.nix` | the schema |
| `pci.nix` | the PCI devices that sleep on battery, and the drivers left alone |
| `profiles.nix` | TLP, with the two profiles |
| `sata.nix` | with no battery, the SATA links at full power, by a parameter of the kernel |
| `tests.nix` | TLP on, `tlp-pd` and `powertop` off, its settings, the registers closed, the parameter of `ahci`, on ten machines (ADR 0032); each key known to TLP |
| `vm-test/` | `test:slice`: the profile, the ASPM policy and the PCI devices follow a test charger; `ahci` reads its parameter; the listed drivers exist |

## How it works

- TLP (1.10.2) sets the profiles of the processor, the firmware and the Intel and AMD
  cards; the workstation passes `battery`. Two profiles, no `balanced` (the user decided):

  | What | `performance` | `power-saver` |
  | --- | --- | --- |
  | preference of the CPU (EPP, or EPB on an older Intel) | `performance` | `power` |
  | turbo | on | off |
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
- The firmware gets `balanced` on battery, not `low-power`, which some laptops lack and TLP
  1.10 skips in silence (`asus-wmi.c`, `dell-pc.c`).
- TLP writes the floor only where `intel_pstate` runs; the kernel raises 0 to the CPU's
  lowest (`intel_pstate.c`). `sudo tlp balanced` writes no key here: the floor stays.
- Not measured: the speed the floor keeps on mains (ADR 0013). `nvidia-powerd`'s cap wins
  over it (`intel_pstate.c`, ADR 0006): where Dynamic Boost acts, a game at 100 and at 0; if 0
  is faster, the floor goes.
- The governor is not set: the kernel picks one for each driver.
- The list of `pci.nix` leaves alone the graphics cards, the sound, USB and USB-C functions
  the kernel ties to them (`quirks.c`) and the PCIe ports above: one held awake keeps the
  card on, a port by inference (ADR 0004, 0014).
- TLP knows a device by its driver, or by an address that moves. So all sound on
  `snd_hda_intel` and all USB controllers stay out too; `mei_me` is TLP's own default
  (`defaults.conf`).
- Under `auto` a device sleeps if its driver lets it or, with none, with the port above it
  (`pci-driver.c`): not an NVMe disk nor, by inference, a SATA controller, whose ports forbid
  it (`libata-transport.c`).
- `sudo tlp balanced` reads `_ON_BAT` for the devices (`05-tlp-func-pm`): they go as on
  battery.
- Not measured: what the sleep of a device saves on battery, and the wake that `on` spares
  it on mains, 10 ms from D3hot, 100 from D3cold (`drivers/pci/pci.h`).
- Where the firmware keeps ASPM, the kernel refuses the write (`pci_root.c`):
  `sudo tlp-stat -e` adds "(using BIOS preferences)" (`tlp-stat.in`). TLP writes `default`
  before a suspension, none for `balanced` (`05-tlp-func-pm`).
- With no battery, `ahci.mobile_lpm_policy=1`, "no power savings" (`libata.h`), holds each
  SATA link at full power, on any chipset (`ahci.c`). TLP gets no key for SATA, so `sudo tlp
  power-saver` leaves them; with a battery the kernel chooses (ADR 0014).
- Not measured: the wake the parameter spares a SATA link, 10 ms at most from slumber, 20
  from DevSleep (`Kconfig`). The kernel gives DevSleep where the machine suspends to idle
  (`ahci.c`): there a desktop draws more asleep.
- Not measured: the wake from L1 that `performance` spares a link, 64 µs or more, up to 3.1 ms
  with L1.2 (`aspm.c`).
- The cards join the two profiles with TLP's values (the user decided, ADR 0005), where
  their file exists (`45-tlp-func-gpu`); on mains the kernel's, so a card goes back after
  `power-saver`. TLP overwrites a `manual` level of CoreCtrl or LACT.
- Left out: `i915`, of Tiger Lake to Meteor Lake and Arc DG1, DG2 (`xe_pci.c`), whose keys
  are frequencies with no default (`tlp.conf.in`); `radeon`; NVIDIA, alike in both profiles
  (the user decided, ADR 0004); ABM (ADR 0016).
- Not measured: the power the cards save, and what it costs that each write wakes a sleeping
  discrete card (`amdgpu_pm.c`, ADR 0008); `tlp-stat -g` shows their values. `low` may make
  a game stutter.
- `hardware.cpu.x86.msr.enable` is off by `mkForce`, over the module of TLP (`tlp.nix`): it
  opens the registers of the CPU to `root`, and TLP needs it not. A unit test holds it.
- The mode of the processor's driver is not set here (ADR 0007); nixpkgs starts an AMD
  machine that is not virtual with `amd_pstate=active` (`facter/amd-cpu.nix`).
- TLP runs at the boot, at a move of the charger and around a suspension (`tlp.rules.in`).
- The unit tests hold what the slice writes word for word on laptops and desktops, physical
  and virtual, both makers, both settings, one with `vader`'s values (the user decided, ADR
  0032); each key is in TLP's source (ADR 0017).
- The edge cases: a virtual laptop whose report has no form, and a laptop declared with no
  battery, which gets what a desktop gets.
- `vm-test/`, in `test:slice` (ADR 0008), on `q35` as `task run`: the profile, the ASPM
  policy and the `virtio-pci` devices follow the test charger, with no failed unit; a sound
  card of the list stays `on`; loaded, `ahci` reads 1.

## Rejected

| Option | Why not |
| --- | --- |
| power-profiles-daemon | `balanced` cannot be removed, and its values are in the program (the user decided) |
| TuneD | a daemon in Python, always running, whose switch asks for `balanced` too (the user decided) |
| `low-power`, or its name in `host.nix` | some laptops lack it, and a wrong name gives no error (the user decided) |
| One preference of the CPU, without profiles | the same value on mains and on battery (the user decided) |
| The three profiles of the README, as specialisations or as TLP profiles | they wait for the plan of the kernel (the user decided, ADR 0005) |
| `auto` for an AMD card in `power-saver` | it saves nothing; it would win if `low` stuttered |
| `high` for an AMD card in `performance` | the highest clocks all day, where `auto` raises them on demand (the user decided) |
| Frequency caps of Intel cards | MHz valid in one card's range, with no default and an error only at runtime |
| The keys of the cards in the graphics slice, or only with the card | two slices would write TLP, which already skips a missing file |
| ABM, `AMDGPU_ABM_LEVEL_*` | the graphics slice keeps it off (the user decided, ADR 0016) |
| `intel_pstate=active` | already the default with HWP (the user decided, ADR 0007) |
| A cap in `power-saver`; the sound, the disks, held writes, AHCI, radios, USB and the NMI watchdog on battery | each host's choice, a loss, or no measured gain (the user decided) |

## Open points

- Decided, not in the code yet: the governor on mains where ADR 0013 allows, increment 7 of
  `claude_docs/reports/designs/2026-12-19-the-two-tlp-profiles-at-their-extremes-2.md`. It
  takes findings 1 and 5 of
  `claude_docs/reports/reviews/2026-12-19-design-the-two-tlp-profiles-at-their-extremes-3.md`,
  on the machines of ADR 0032, not the design's `onBareMetal`.
- On the first discrete card, on mains: the functions beside it read `auto` in
  `power/control` (`quirks.c`), the card as before the switch. One with no driver, held
  awake, keeps it on (ADR 0014).
- No test sees NVIDIA's driver renamed, nor one split in two, as `xhci-pci-renesas` was.
- No real CPU, card or laptop is tested (the user decided, ADR 0008).
- The module of TLP turns off `systemd-rfkill` (`tlp.nix`): a radio off by `rfkill` is on
  after a reboot.
- auto-cpufreq, system76-power and `powertop --auto-tune` were never weighed against TLP.
- A `radeon` card numbered before an `amdgpu` one stops TLP before it (`45-tlp-func-gpu`).
- After a revert, a card left on `low` or `power_saving`, the PCI devices and the ASPM
  policy stay until a restart; so does the floor, at 100, or at the top without turbo once
  on battery (`intel_pstate.c`).
- TLP 1.11 maps `_ON_AC` to `_ON_PRF` and `_ON_BAT` to `_ON_BAL` (`rename.conf`), keeps
  `_ON_SAV`, and can bring back `low-power` beside `balanced` (the user decided to wait);
  the slice then moves every key at once.
