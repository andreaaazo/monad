<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of the-two-tlp-profiles-at-their-extremes, 2026-12-18

- Skill: /progetta
- Commit read: `e0fc8a1`, with the uncommitted changes of other sessions (the installer,
  the home, the skills), which this design does not touch. `origin/main` is four commits
  ahead and pins the same nixpkgs, `23bf3288`.
- Request: "i due profili di TLP agli estremi: performance al massimo su tutto,
  power-saver al massimo risparmio, riaprendo le scelte che li limitano" Pero sempre
  massima affidabilita ai colori fedeli.

## Summary

In `performance` the processor is held at its maximum, PCI devices stay awake and their
links save no power; in `power-saver` all of it is undone and idle PCI devices sleep. The
graphics cards may still turn off in both, and the colours get an explicit guard. It lives
in `modules/power/`, the one slice that writes TLP, with one new file, `report.nix`.
Level: full, because the change reaches the bus of the disk and of the network, parts
that can stop a deployment; in doubt, the higher.

## Goals

Terms. Governor: the rule of the kernel that picks the frequency of the processor. EPP:
the preference between speed and power given to a processor that picks its own frequency.
HWP (Intel) and CPPC (AMD): the feature that lets it do so. Active and passive: the two
modes of the drivers `intel_pstate` and `amd-pstate`. Runtime power management (runtime
PM): an idle device sleeps while the system runs. ASPM: the PCIe link between two devices
saves power. D3cold: a device with its power cut. ABM: the backlight of an AMD panel
lowered at the cost of its colours. PRF and SAV: TLP's `performance` and `power-saver`.

- The problem: the two profiles stop short of what TLP can do, because of choices taken
  earlier, and the faithful colours rest on nobody turning ABM on.
- G1. On mains the processor holds its maximum, and on battery it follows the load again.
  Met: the unit tests of the gate and of the partners; on a machine, the checks of
  "Rollout".
- G2. On mains PCI devices stay awake and links save no power; on battery idle devices
  sleep. Met: the VM test sees a virtual device go from `on` to `auto` and back.
- G3. The NVIDIA, AMD and Intel cards can still turn off when idle (ADR 0004). Met: the
  unit test of the list, and the VM test on a sound card the list leaves alone.
- G4. The colours are the same in both profiles, even after another program turns ABM on.
  Met: the unit test of the ABM keys.

Asked, in the first round, with the answers:

| Question | Answer |
| --- | --- |
| What "ultra" means for `performance` | maximum always: the frequency held, PCI devices awake, ASPM off; the NVIDIA and AMD cards excluded |
| A cap on the Intel processor in `power-saver` | none |
| Which devices save too in `power-saver` | PCI runtime PM; not `powersupersave`, not the Wi-Fi with the charger |

The request as a hypothesis:

| Part | Holds | Evidence | What the design does |
| --- | --- | --- | --- |
| "Maximum" for an Intel processor | yes | `min_perf_pct` is a percentage of the highest turbo (`intel_pstate.rst:455-458`, verified) | 100 |
| "Maximum" for an AMD processor | in part | the kernel raises the floor to the nominal frequency only, since the highest throttled power-limited platforms (`amd-pstate.c:633-660`, commit `0c411b39e4f4`, verified) | the governor, and says so |
| The dynamic boost of Intel, promised in the first question | no | no effect once the floor is at the maximum (`intel_pstate.rst:509-510`, verified) | left out |
| "No PCI device sleeps on mains" | not whole | an awake function of a card keeps the card on (`quirks.c:5715-5798`, verified) | leaves those drivers alone |
| "Maximum saving" for the firmware, `low-power` | not yet | a name the machine lacks is refused and TLP 1.10.2 tries no other (`platform_profile.c`, `set_platform_profile`, verified) | keeps `balanced` until TLP 1.11 |
| Faithful colours | yes | ABM is the only TLP key found that touches them | writes it off |

## Non-goals

- **The kernel and the scheduler**, the user's later plan: so `NMI_WATCHDOG`,
  `DISK_IOSCHED`, and `amdgpu.abmlevel`.
- **`CPU_DRIVER_OPMODE`**: ADR 0007 stands, nothing changed. **`CPU_MAX_PERF`**: no cap
  (the user decided).
- **Absolute values**, `CPU_SCALING_*_FREQ` and `INTEL_GPU_*_FREQ`: one for each machine,
  with no default.
- **What other slices own**: the Wi-Fi radio (`WIFI_PWR`, `DEVICES_TO_*`), the sound
  (`SOUND_POWER_SAVE`), USB (`USB_AUTOSUSPEND`, one key for both profiles, so it would
  slow `performance` too) and the disks (`SATA_LINKPWR`, `AHCI_RUNTIME_PM`, `DISK_*`).
- **What can lose data**: `MEM_SLEEP`, for which TLP warns of "data loss", and
  `MAX_LOST_WORK_SECS`, which keeps unsaved writes longer.
- **What is not a profile**: charge thresholds, `WOL_DISABLE`.
- **The measure of the effects**: no real hardware (ADR 0008). Each is marked not measured.

## Choices

Weights: Fast and Extreme 3, Resilient 3, Essential and Minimal 2, Verifiable 2,
Reversible 2, Lightweight 1. Constraints, above every weight: the colours stay faithful,
the cards can turn off (ADR 0004), and the answers of the user.

### 1. The processor: ADR 0013

- `CPU_MIN_PERF_ON_AC = 100` and `_ON_SAV = 0`, written by TLP only where `intel_pstate`
  runs. 0 is clamped up to the lowest the processor allows, which is the value at the boot
  (`intel_pstate.c:1777-1778,3546`, verified). `_ON_SAV` falls back to no other key.
- `CPU_SCALING_GOVERNOR_ON_AC = "performance"` and `_ON_SAV = "powersave"`, only when every
  processor of the report lists `cppc`, a flag of AMD (`cpufeatures.h:345`).
- The order holds: TLP writes the percentage before the turbo, and turning the turbo on
  lowers no floor (`intel_pstate.c:1652-1660`); it writes the governor before the EPP,
  which the kernel refuses under `performance` unless it is 0 (`amd-pstate.c:1370-1372`).
- Runner-up, the governor on every processor: one mechanism, no report, and what the owner
  had read in the question. It loses because `powersave` on a passive driver is the lowest
  frequency, in silence, on exactly the profile a notebook uses away from its desk.
- What would prove the choice wrong: on a real Intel notebook, a long build slower with
  100 than with 0. Then the Intel key goes, and the AMD one, which already stops at
  nominal, stays.

### 2. PCI devices and links: ADR 0014

- `RUNTIME_PM_ON_AC = "on"`, `RUNTIME_PM_ON_BAT = "auto"`: TLP 1.10.2 has no `_ON_SAV` for
  this key, and `power-saver` reads `_ON_BAT` (`05-tlp-func-pm:33`, verified).
- `RUNTIME_PM_DRIVER_DENYLIST`, a Nix list, which the module writes in quotes:

  | Drivers | Why they are left alone |
  | --- | --- |
  | `amdgpu`, `i915`, `nouveau`, `nvidia`, `radeon`, `xe` | the card |
  | `snd_hda_intel`, `xhci_hcd`, `nvidia-gpu`, `i2c-designware-pci` | its sound, USB and USB-C functions; the last is the USB-C of AMD Navi cards |
  | `pcieport` | the port above the card: held awake, the card should not reach D3cold (inferred) |
  | `mei_me` | TLP's own default |

- `PCIE_ASPM_ON_AC = "performance"`, `PCIE_ASPM_ON_SAV = "default"`. `default` gives back
  the state of the firmware (`aspm.c:291-322`, verified). `powersave` would be a runner-up
  that can save less: it asks for L0s and L1 alone, without the deeper L1 substates a
  firmware may have turned on.
- The disk: `auto` does not put an NVMe disk to sleep. The PCI core holds each device awake
  until its driver says it supports sleep (`pci-driver.c:344-353`), and the NVMe driver
  never does (`drivers/nvme/host/pci.c`, verified). Nor do six common Wi-Fi drivers
  (`iwlwifi`, `mt7921`, `mt7925`, `ath11k`, `ath12k`, `rtw89`), so the choice of the host
  stands. The wired `igc`, `e1000e` and `r8169` do support it.
- TLP starts after `multi-user.target` (`tlp.service`), so the drivers of the cards are
  most likely bound when it reads the list (inferred).
- Runner-up, the addresses of the report: more precise, and it would cover a function with
  no driver; it goes stale without a word when a bus is renumbered.

### 3. The colours: ADR 0015

- `AMDGPU_ABM_LEVEL_ON_AC = 0` and `_ON_SAV = 0`. No other key here touches what the panel
  shows. For Intel, `power_saving` is a profile of frequencies; only file names of
  `i915/display` were read for a panel saving feature (by `Plan`), so this is partial.

### 4. The AMD card on mains: `auto` stays (the user decided)

- Drivers: Fast; Resilient; Lightweight. Options: `auto`, the status quo; `high`, "the
  clocks are forced to the highest power state" (`amdgpu_pm.c:301-303`); `manual` with a
  table of clocks, a value for each card.
- `auto` wins on the last two: TLP recommends it, and on an APU, where card and processor
  share one power budget, `high` may slow the processor choice 1 holds up (inferred). It
  loses on Fast by the time the driver takes to raise the clocks, not measured.
- `high` would win if a measure on a real card showed that time.

### 5. The gate: a fact in `report.nix`

- `modules/disks/report.nix` and `modules/graphics/report.nix` already read the report this
  way. A setting in `host.nix` loses: the report already holds the fact (principle 9). The
  vendor alone loses: it would reach processors with a passive driver.
- A report with no processor fails the evaluation, as in the disks slice (principle 11).

## Conflicts

- Extreme against the cards turning off: ADR 0004 wins, and some drivers are left alone.
- Fast against Lightweight, on mains: Fast wins, as the owner asked. A desktop has no
  battery, so it pays the heat and the power all day.
- Extreme against Resilient, on battery: Resilient wins for `powersupersave`, `low-power`
  and the keys that can lose data.
- Every characteristic against the colours: the colours win.

## Pre-mortem

1. "On battery the laptop crawls": an AMD notebook with `cppc` but no `_CPC` table in its
   firmware falls back to `acpi-cpufreq`, and `powersave` pins it. Changed: the governor is
   gated, not given to every processor, and `scaling_driver` is the first check after the
   release. The rest is a risk of ADR 0013.
2. "The card no longer turns off on mains, and the battery is no better": a function of the
   card was awake. Changed: the list grew from TLP's five drivers to twelve, with a unit
   test, a VM test, and a check of each function.
3. "The network port was dead on battery until the cable was plugged twice": a device that
   sleeps badly. Changed: runtime PM is an increment of its own, reverted alone.

## Doors and blast radius

- Every choice is a two-way door: nothing is kept on disk. One step more than a revert:
  once a key is gone TLP writes nothing, so the last value stays until a reboot
  (`not_configured` branches, verified). Going back by GRUB reboots anyway.
- Reach: every workstation, today `vader`, a virtual machine, where most keys find no
  hardware. Start, login and data are not touched.
- If it is wrong: a slow processor on battery, a device that does not wake, a hot or noisy
  machine. What tells the owner: the checks of "Rollout". TLP's own failures are mostly
  silent, in debug only.

## Surface

- None: no port, privilege, key or kept data. TLP already runs as `root` at the same
  moments, and the registers of the processor stay closed (ADR 0006).

## Data and code

- The host already says what it must: `battery` in `host.nix`, and the flags of the
  processor in `facter.json`. The values and the list of drivers are code, the same for
  every host. No new option.

## Tests

| Test | Level | Where | Confirms | Seen to fail |
| --- | --- | --- | --- | --- |
| Every `_ON_AC` key has its `_ON_SAV` or `_ON_BAT` | unit | the PC, CI | no value of the mains stays on battery | yes: without `PCIE_ASPM_ON_SAV`, without `CPU_MIN_PERF_ON_SAV` |
| The governor with `cppc` | unit | the PC, CI | ADR 0013 | yes: condition inverted |
| No governor without it, with `hwp` | unit | the PC, CI | ADR 0013 | yes: governor on every processor |
| A report with no processor is refused | unit | the PC, CI | choice 5 | not tried |
| The ABM keys are exactly two, at 0 | unit | the PC, CI | ADR 0015 | yes: 3 on battery |
| The list holds each driver that lets a card turn off | unit | the PC, CI | ADR 0014 | yes: without `snd_hda_intel` |
| On battery a `virtio-pci` device reads `auto`, on mains `on`; an emulated sound card reads `on` throughout | virtual machine | CI only, `test:slice`, job `slices` | ADR 0014, and that TLP reads the list | not run: only its evaluation |

- All of it was written in a scratch clone: the 9 unit tests of the slice passed, the six
  faults above each failed their test, and `scripts/flake/check` passed in 23 s. TLP's own
  reader, run there on the final file of a processor with `cppc`, kept each new value,
  those equal to its defaults too.
- The emulated sound card tells the list apart because its driver does not support sleep
  on that chip, so the kernel leaves it `on`, where TLP without the list would write
  `auto`. TLP names the profile before it applies it, so the test runs `tlp start` before
  that negative check.
- Two unit tests hold a value word for word, which `claude_docs/code/tests.md` excludes.
  They guard a decision of the owner that breaks in silence, like the existing test of the
  registers: increment 1 writes that exception there.
- Not testable here: the values on a processor, a card or a link. In the virtual machine
  ASPM is refused, since it has no PCIe (`pci_root.c`, inferred).

## Plan

Each is a pull request, green and reverted alone.

1. **Colours.** `profiles.nix`: the two ABM keys. `tests.nix`: their test. Docs:
   `power.md`, the exception in `tests.md`. ADR 0015.
2. **Processor.** `report.nix`, new: `cppc`. `profiles.nix`: the percentage, and the gated
   governor. `tests.nix`: the gate, the refusal, the partners. `vm-test/machines.nix`: a
   report with a processor, which the slice now reads. Docs: `power.md`. ADR 0013.
3. **PCI devices.** `profiles.nix`: the two runtime PM keys and the list. `tests.nix`: the
   list. `vm-test/`: the sound card of QEMU (`intel-hda`, `hda-duplex`) and the new steps.
   `options.nix`: the description names the PCI devices, then the docs of "Commands" for
   `docs/options.md`. Docs: `power.md`, `modules.md`. ADR 0014.
4. **PCIe links.** `profiles.nix`: the two ASPM keys. Docs: `power.md`. ADR 0014.

Order: the colours first, since they are the constraint; then by value. 3 and 4 do not
need 2, but for the test of the partners.

Later, with the update of nixpkgs to TLP 1.11.0 (2026-11-12): `PLATFORM_PROFILE_ON_SAV`
takes a list, which lets `low-power` back in. Two traps: its loop has no `break`, so the
last supported name wins, not the first as its comment says; and `_ON_AC` becomes
`_ON_PRF`, so the test of the partners would look for a suffix that no key has and pass on
nothing. Both go to the open points of `power.md` in increment 2.

## Rollout

- Each increment reaches a machine with the next release, by `nh os switch` from `stable`.
  TLP restarts when `/etc/tlp.conf` changes (`tlp.nix:156`), so it applies at once.
- Checks, read only, in both profiles:

  | What | Command | `performance` | `power-saver` |
  | --- | --- | --- | --- |
  | the profile | `tlp-stat -m` | `performance/AC` | `power-saver/SAV` |
  | Intel | `cat /sys/devices/system/cpu/intel_pstate/min_perf_pct` | 100 | the lowest of the processor |
  | AMD, the driver first | `cat /sys/devices/system/cpu/cpu0/cpufreq/scaling_{driver,governor}` | `amd-pstate-epp`, `performance` | `amd-pstate-epp`, `powersave` |
  | PCI devices | `tlp-stat -e` | `on`, but for the list | `auto`, but for the list |
  | links | `cat /sys/module/pcie_aspm/parameters/policy` | `[performance]` | `[default]` |
  | the NVIDIA card, idle | `cat /sys/bus/pci/drivers/nvidia/0000:*/power/runtime_status` | `suspended` | `suspended` |
  | colours, AMD panel | `cat /sys/class/drm/card*-eDP-*/amdgpu/panel_power_savings` | 0 | 0 |

- The NVIDIA line holds only where the card can turn off, which ADR 0004 has not built yet
  before GA102.
- Roll back when the AMD driver is not `amd-pstate-epp` and the governor is `powersave`,
  when a card stays `active` at idle, or when a device is lost on battery: the previous
  version in GRUB, or a revert followed by a reboot.

## To decide

| Question | Recommended | Answer, 2026-12-18 |
| --- | --- | --- |
| The AMD processor on mains | the governor, only with `cppc` | as recommended (ADR 0013) |
| The AMD card in `performance`: `auto` or `high` | `auto` | as recommended (choice 4) |
| ABM written 0 in both profiles, in place of ADR 0010 | yes | as recommended (ADR 0015) |

No door is one-way.

## Independent design

One `Plan` subagent designed the same change without seeing this one.

| Point | `Plan` | Here | Outcome |
| --- | --- | --- | --- |
| Intel by percentage, AMD by the governor with `cppc` | chosen | Intel the same; AMD was leaning to no governor | changed: the owner chose the governor |
| The list of drivers | twelve, from the links in `quirks.c` | seven, without the USB-C functions and the Intel and old AMD cards | changed to twelve: the links were read again and hold |
| ABM at 0 | chosen | not considered: ADR 0010 stood | changed, on the owner's answer |
| The AMD card | `high`, from the words of the request | `auto` | kept: the owner's answer, choice 4 |
| The test of the partners, and the sound card in the virtual machine | proposed | neither | taken, and tried in scratch |
| ASPM, `balanced` for the firmware, the dynamic boost left out | the same | the same | agreed |
| Five increments and five questions | `high` the fifth | four and three | the turbo off on battery and the SATA links are not asked: the first was in the question already answered, the second is a non-goal |

## Independent critique

- Level: full, because the change reaches the bus of the disk and of the network, which
  can stop a deployment.
- Plan: found the links between the functions of a card, the explicit ABM, the test of the
  partners and the sound card of the virtual machine; changed the list, the AMD processor
  and the colours.

No critic ran: at this level the two critics of `/revisiona` read the design. ADRs 0013,
0014 and 0015 are PENDING until then.

## Sources

All read on 2026-12-18.

- TLP 1.10.2, the pinned version, with `gh api` at its tag: `tlp.in`, `tlp.conf.in`,
  `defaults.conf`, `tlp-readconfs.in`, `func.d/05-tlp-func-pm`, `10-tlp-func-cpu`,
  `45-tlp-func-gpu`; from the store, `tlp.service`, its udev rules and its reader. TLP
  1.11.0: `tlp.conf.in`, `defaults.conf`, `rename.conf`, the same functions.
- Linux 6.18.68, the pinned kernel, with `gh api` at its tag: `intel_pstate.c` and `.rst`,
  `amd-pstate.c`, `cpufreq_powersave.c`, `cpufreq.rst`, `cpufeatures.h`,
  `platform_profile.c`, `pci-driver.c`, `pci.c`, `quirks.c`, `aspm.c`, `portdrv.c`,
  `pci_root.c`, `nvme/host/pci.c`, `i2c-designware-pcidrv.c`, `i2c-nvidia-gpu.c`,
  `sound/hda/controllers/intel.c`, `amdgpu_pm.c`, `amdgpu_dm.c`, `amdgpu_drv.c`; commit
  `0c411b39e4f4`; and the configuration of the pinned kernel.
- nixpkgs `23bf3288`: `tlp.nix`, `nvidia.nix`, `qemu-vm.nix`, `qemu-common.nix`; its
  default branch, still at TLP 1.10.2.
- Tools: `gh`, `nix eval`, `nix-unit` 2.35.1 of the pinned nixpkgs, the Perl reader of TLP.

Not verified:

- Any effect on speed, heat or battery, and any value on real hardware.
- That holding `pcieport` awake keeps a card from D3cold.
- That an Intel notebook throttles with the floor at the maximum, as AMD saw on its own.
- The virtual machine test, which was evaluated and never run.
- Whether a function of a card is ever without a driver when TLP runs.
