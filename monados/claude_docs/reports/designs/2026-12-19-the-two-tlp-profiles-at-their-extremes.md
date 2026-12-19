<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of the-two-tlp-profiles-at-their-extremes, 2026-12-19

- Skill: /progetta
- Commit read: `d3c1e81`, with the uncommitted changes of other sessions (the home, the
  host `vader`), which this design does not touch. It pins nixpkgs `23bf3288`.
- Request: "i due profili di TLP agli estremi: performance al massimo su tutto,
  power-saver al massimo risparmio, riaprendo le scelte che li limitano" Pero sempre
  massima affidabilita ai colori fedeli.
- It replaces the design of 2026-12-18 and answers each finding of
  `claude_docs/reports/reviews/2026-12-19-design-the-two-tlp-profiles-at-their-extremes.md`.

## Summary

On mains the processor is held at its maximum, PCI devices stay awake, and the PCIe and
SATA links save no power; on battery all of it is undone and idle devices sleep. The
graphics cards may still turn off in both, and the driver of AMD cards keeps the colours
out of reach of every program.
It lives in `modules/power/`, the one slice that writes TLP, with one new file,
`report.nix`, and in one new file of the graphics slice, `amd.nix`.
Level: full, because the change reaches the bus of the disk and of the network, which can
stop a deployment, and because it answers a review of that level.

## Goals

Terms. **Governor**: the rule of the kernel that picks the frequency of the processor.
**EPP**: the preference between speed and power given to a processor that picks its own
frequency. **Active and passive**: the two modes of the drivers `intel_pstate` and
`amd-pstate`; in the first the processor picks, in the second the kernel. **`cppc`**: the
flag of an AMD processor that takes its frequency from a register. **Runtime power
management** (runtime PM): an idle device sleeps while the system runs. **ASPM**: the PCIe
link between two devices saves power. **DIPM, partial, slumber**: a SATA disk may ask its
link to rest; partial wakes in 10 µs at most, slumber in 10 ms (`drivers/ata/Kconfig`).
**ABM**: the backlight of an AMD panel lowered at the cost of its colours. **PRF, SAV**:
TLP's `performance` and `power-saver`.

- The problem: both profiles stop short of what TLP can do, because of earlier choices, and
  the faithful colours rest on nobody turning ABM on.

| Goal | Met when |
| --- | --- |
| G1. On mains the processor holds its maximum; on battery it follows the load again | unit tests: each value word for word, each side of the gate |
| G2. On mains PCI devices stay awake and the links save no power; on battery idle devices sleep and the links rest | the same table of values; the VM test reads a device and the PCIe policy change and come back |
| G3. The NVIDIA, AMD and Intel cards can still turn off when idle (ADR 0004) | unit test of the list of drivers; the VM test reads a sound card the list leaves alone |
| G4. The colours are the same in both profiles, and no program can change that | unit test of the parameter; `test:host` loads the driver and reads it back |
| G5. No value leaves its profile unseen | each value changed, deleted or written under another key turns a test red: 81 such faults tried, none survived |

Every value this design writes has a test. What no test shows is its effect on real
hardware (ADR 0008).

Asked in this run:

| Question | Answer, 2026-12-19 |
| --- | --- |
| The SATA links on battery: `min_power_with_partial` or `med_power_with_dipm` | `min_power_with_partial`, as recommended |
| Which savings left out so far join `power-saver`: `low-power` for the firmware now, hard disks that stop on battery, sound that always sleeps on battery, or none | none, as recommended |

The request as a hypothesis:

| Part | Holds | Evidence | What the design does |
| --- | --- | --- | --- |
| "Maximum" on an Intel processor | yes | the percentage is of the highest turbo (`intel_pstate.rst:455-458`, verified) | 100 |
| "Maximum" on an AMD processor | in part | under `performance` the floor is the nominal frequency, or the minimum of the firmware when it sets one (`amd-pstate.c:633-660`, verified); the highest throttled power-limited platforms (commit `0c411b39e4f4`) | the governor, and says so |
| "Maximum on everything" | not for graphics cards | a function of a card left awake keeps the card on (`quirks.c:5715-5798`, verified), against ADR 0004 | leaves the drivers of cards alone |
| "Maximum saving" of the firmware, `low-power` | not yet | a name the machine lacks is ignored, and TLP 1.10.2 tries no other (verified) | `balanced`, until nixpkgs has TLP 1.11 (the user decided) |
| Faithful colours | yes | ABM is the only setting found, in TLP and in the drivers it writes, that trades them for power; on Linux 6.18.68 `i915` has no like feature in use, only its registers (verified) | closes it in the driver |

## Non-goals

Those that give less than the request were asked, in `/revisiona` or in this run.

- **Asked, and left out (the user decided)**: a cap on the processor on battery; ASPM
  `powersupersave`; the Wi-Fi with the charger; `high` for an AMD card; USB autosuspend
  and the NMI watchdog, one key each for both profiles; `low-power` before TLP 1.11; hard
  disks that stop on battery; sound that always sleeps on battery.
- **The mode of the driver**, `CPU_DRIVER_OPMODE`: ADR 0007.
- **Values of one machine**, with no default: `CPU_SCALING_*_FREQ`, `INTEL_GPU_*_FREQ`.
- **What can lose data**: `MEM_SLEEP`, for which TLP warns of "data loss", and
  `MAX_LOST_WORK_SECS`, which keeps unsaved writes longer.
- **What is no profile, or no saving by itself**: charge thresholds, `WOL_DISABLE`,
  `BAY_*`, `DISK_IOSCHED`. `AHCI_RUNTIME_PM` suspends a SATA disk after 15 seconds, so it
  goes with the hard disks that stop (inferred).
- **What has no key in TLP**: the saving states of NVMe disks, the idle states of the
  processor, the work queues: they wait for the plan of the kernel (ADR 0005).
- **A measure of the effects**: no real hardware (ADR 0008). Each one is marked not
  measured, with the source of its effect.

## Choices

Weights: Fast and Extreme 3, Resilient 3, Essential and Minimal 2, Verifiable 2,
Reversible 2, Lightweight 1. Above every weight: the colours stay faithful, the cards can
turn off (ADR 0004), and the answers of the user. The ADRs hold the matrices of choices 1
to 3; here is what each writes, its runner-up, and what changed since the last design.

### 1. The processor (ADR 0013)

- `CPU_MIN_PERF_ON_AC = 100`, `_ON_SAV = 0`, on every machine: TLP writes them only where
  `intel_pstate` runs. 0 is clamped to the lowest of the processor, its value at the boot
  (`intel_pstate.c:1753-1754,3507`). `_ON_SAV` falls back to nothing, so it must be there.
- `CPU_SCALING_GOVERNOR_ON_AC = "performance"`, `_ON_SAV = "powersave"`, on a machine with
  no battery, or when every processor of the report lists `cppc`.
- `powersave` means two things: on an active driver the processor follows the load, on a
  passive one it holds the lowest frequency (`cpufreq_powersave.c:17`). So the gate keeps
  it from a notebook whose driver is not known to be active. A desktop never goes to
  `power-saver` by itself.
- New: on an AMD machine that is not virtual, nixpkgs starts the kernel with
  `amd_pstate=active` (`facter/amd-cpu.nix`, reproduced). It narrows finding 6: the power
  profile of the firmware no longer keeps the driver out, and one cause is left, a firmware
  with no `_CPC` table (`amd-pstate.c:2121`). The gate stays: that table is not in the
  report.
- Against **Dynamic Boost** (finding 7): on a notebook with a recent NVIDIA card the
  processor and the card share one power limit (ADR 0006), so a processor held up may take
  power from a game. Nothing breaks, since the cap of `nvidia-powerd` wins over the floor
  (`intel_pstate.c:2880-2909`). The owner asked for the maximum always, so it stays, with
  its measure in "Rollout".
- Runner-up, `CPU_SCALING_MIN_FREQ`: one mechanism for every driver and no gate. It loses:
  a value in kHz for each processor, or one above any real frequency that leans on the
  clamp of the kernel, though `cpufreq.rst:336-338` asks a minimum not above the maximum;
  and on AMD it asks for the floor the kernel avoids.
- What would prove it wrong: on a real notebook, a long build or a game slower with 100
  than with 0.

### 2. PCI devices and PCIe links (ADR 0014)

- `RUNTIME_PM_ON_AC = "on"`, `RUNTIME_PM_ON_BAT = "auto"`: `power-saver` reads `_ON_BAT`
  for this key (`05-tlp-func-pm:33`).
- `RUNTIME_PM_DRIVER_DENYLIST`, the drivers TLP leaves alone. `TLP_DISABLE_DEFAULTS` drops
  TLP's own list, so it is written whole:

  | Drivers | Why |
  | --- | --- |
  | `amdgpu`, `i915`, `nouveau`, `nvidia`, `radeon`, `xe` | the card |
  | `snd_hda_intel`, `xhci_hcd`, `nvidia-gpu`, `i2c-designware-pci` | its sound, USB and USB-C functions, which the kernel links to it |
  | `pcieport` | the port above it: held awake, the card should not lose its power (inferred) |
  | `mei_me` | TLP's own default |

- `PCIE_ASPM_ON_AC = "performance"`, `_ON_SAV = "default"`, the state of the firmware. The
  source of the effect on mains is the time a link takes to wake, up to 64 µs or more
  (`aspm.c:496-504`); it is not measured. TLP recommends `default` there too
  (`tlp.conf.in:447`): the owner, told, kept it off.
- `powersave` on battery, weighed from both sides (finding 9). For it: where the firmware
  left ASPM off, `default` saves nothing and `powersave` does. Against it: it asks for L0s
  and L1 alone (`aspm.c:291-322`), so it takes away the deeper L1 substates a firmware
  turned on, and it turns on links a firmware may have kept awake for a reason (inferred).
  `default` wins on Resilient; "Rollout" shows which case a notebook is.
- The sound of many recent notebooks runs on other drivers, SOF and `pci-ps` of AMD, which
  are no function of a card. They follow the profile: awake on mains also where the host
  chose `saving` (finding 10).
- The disk is safe under `auto`: the NVMe driver never allows the sleep
  (`pci-driver.c:344-353`), and each SATA port forbids it, so its controller stays awake
  (`libata-transport.c:303-305`; inferred for the controller).
- Runner-up, TLP's own list: upstream keeps it, but on mains a card would stay on through
  its sound function or its port.

### 3. The colours (ADR 0016)

- `boot.kernelParams = [ "amdgpu.abmlevel=0" ]`, in `modules/graphics/amd.nix`, whenever the
  slice is on. At 0 the driver does not create the file that programs and TLP write
  (`amdgpu_dm.c:7589-7593`). No key of TLP for ABM.
- Reproduced in QEMU with the pinned kernel, driver and `kmod`: the loaded `amdgpu` holds 0
  with the parameter and -1 without. A wrong name is ignored with one line in the log, so a
  rename would be silent: a test loads the driver.
- Where it is written, the new choice:

  | Option | Resilient | Verifiable | Essential |
  | --- | --- | --- | --- |
  | Status quo, nothing | a program can turn ABM on (verified) | nothing to test | no code |
  | `boot.kernelParams`, always | the driver gets it wherever it loads (reproduced) | an exact entry of a list | one line |
  | The same, only with an AMD card in the report | a report out of date loses the colours without a word | the same | one condition more |
  | `boot.extraModprobeConfig` | the same as the first | free text, found by a part of a string | one line |

  It wins on Resilient and Verifiable, and nixpkgs writes its own `amdgpu` options there
  (`services/hardware/amdgpu.nix:49`). It loses a little tidiness: a machine with no AMD
  card carries a parameter the kernel ignores.

### 4. The SATA links (ADR 0014)

| Option for the battery | Extreme | Resilient | Essential |
| --- | --- | --- | --- |
| Nothing, the status quo | no: the maximum of the mains would stay (verified) | - | - |
| `med_power_with_dipm`, which TLP recommends | less than the kernel by itself where the machine suspends to idle (`ahci.c:1881-1886`, verified) | the default of the pinned kernel elsewhere | one value |
| `min_power_with_partial` | the deeper, with partial and slumber | the kernel's own choice on those machines; its commit `7627a0edef54` calls both "a more stable baseline" | one value |
| `min_power` | deeper still, on disks that have DevSleep | the kernel picks it by itself only where the controller has no partial | one value |

- `max_performance` on mains and `min_power_with_partial` on battery (the user decided).
- The source of the effect on mains: a link in slumber wakes in up to 10 ms
  (`drivers/ata/Kconfig:118-152`). Not measured. The default of the kernel already lets it
  rest on mains, so this is a real change, on machines with a SATA disk.
- Each write wakes the error handler of the port (`ata_scsi_lpm_store`,
  `libata-sata.c:971`), so the disk pauses at each move of the charger; for how long is not
  measured.

### 5. What holds the values

| Option | Catches a value gone or inverted | Catches a key TLP does not read | Cost |
| --- | --- | --- | --- |
| Each `_ON_AC` key has a partner, the last design | no (finding 1) | no (finding 2) | a few lines |
| A table of every value, with its exact suffix | yes | only when the table and the code differ | one table, which repeats the code |
| The table, and each key looked up in TLP's pinned sources | yes | yes | 4 seconds in all; nix-unit fetches TLP's source, 1.6 MiB |
| The VM alone | only PCI and PCIe | only PCI and PCIe | after the merge |

- The third. The table is what `claude_docs/code/tests.md` now allows, a decision of the
  owner that breaks in silence, and covers the values of the graphics cards already shipped
  (finding 16). The lookup is the one check that does not repeat us: it fails on the pull
  request of the bot that brings a TLP without one of our keys. It accepts the old names
  TLP translates (`rename.conf`), so 1.11.0 passes as it is (tried on its source).
- Its limit: a name that TLP only mentions in a comment passes.

### 6. The gate reads a fact, `report.nix`

- As `modules/disks/report.nix`: a value read from the report, and an evaluation that fails
  when the report lists no processor. A setting of the host loses: the report already holds
  the fact (principle 9). It is read only on a machine with a battery, so a desktop needs
  no flag.

## Conflicts

- Extreme against the cards turning off: ADR 0004 wins; twelve drivers are left alone.
- Fast against Lightweight, on mains: Fast wins, as the owner asked. A desktop has no
  battery, so it pays the heat and the power all day.
- Extreme against Resilient, on battery: Resilient wins for `powersupersave`, `low-power`,
  ASPM `powersave` and the keys that can lose data.
- Essential against Verifiable: the table repeats the code; the owner accepted it, with its
  criterion.
- Every characteristic against the colours: the colours win.

## Pre-mortem

1. **"On battery the laptop crawls."** An AMD notebook with `cppc` and no `_CPC` table falls
   back to `acpi-cpufreq`, and `powersave` pins it. Changed: the governor is the last
   increment, alone, so it goes back alone; `scaling_driver` is its first check.
2. **"The card never turns off."** A function of the card was awake. Changed: the list grew
   from TLP's five drivers to twelve, held by a unit test, a VM test and a check that reads
   `power/control` beside the state of the card.
3. **"The nixpkgs update broke a profile and nobody saw."** TLP renamed or dropped a key.
   Changed: the lookup in TLP's sources turns the pull request of the update red.

## Doors and blast radius

- Every choice is a two-way door: nothing is kept on disk.
- A revert is not enough by itself: once a key is gone TLP writes nothing
  (`not_configured` branches), so the last value stays until a restart; and `abmlevel`
  changes only at a start. Going back from the boot menu restarts anyway.
- Reach: every workstation, today `vader`, a virtual machine with no battery, where most
  keys find no hardware. Start, login and data are not touched.
- If it is wrong: a slow processor or a device that does not wake on battery, a hot or
  noisy machine, a card that stays on. What tells the owner: the checks of "Rollout". TLP's
  own failures go to its debug log only.

## Surface

None: no port, privilege, key or kept data. TLP already runs as `root` at the same moments,
and the registers of the processor stay closed (ADR 0006). The parameter of `amdgpu` takes
something away: one file that `root` could write.

## Data and code

- A host already says what it must: `battery` in `host.nix`, the flags of the processor in
  `facter.json`. No new option.
- Fixed in the code, the same for every host: the values, the list of drivers, the gate,
  the colours.

## Tests

| Test | Level | Where | Confirms | Seen to fail |
| --- | --- | --- | --- | --- |
| The parameter `amdgpu.abmlevel` is there once, at 0 | unit | the PC, CI | choice 3 | yes: at 1, and deleted |
| `amdgpu`, once loaded, holds 0 | virtual machine | CI after the merge, `test:host` | choice 3, and a rename in the kernel | not run; its mechanism is reproduced, -1 with a wrong name |
| The five `TLP_*` keys | unit | the PC, CI | the switch | yes, each |
| Every value of both profiles, with the suffix TLP reads | unit | the PC, CI | choices 1, 2, 4, and the cards | yes, each value deleted, changed, and under the other suffix |
| TLP's sources know every key | unit | the PC, CI | choice 5 | yes: `SATA_LINKPWR_ON_SAV`, written in the code and in the table |
| The governor: with `cppc`, without, with one processor of two, on a desktop | unit | the PC, CI | choice 1 | yes: five wrong gates, `any` in place of `all` |
| A report with no processor is refused | unit | the PC, CI | choice 6 | yes |
| The list of drivers | unit | the PC, CI | G3 | yes, each driver taken out |
| A `virtio-pci` device goes `on`, `auto`, `on`; an emulated sound card stays `on` | virtual machine | CI after the merge, `test:slice` | choice 2, and that TLP reads the list | not run: evaluated only |
| The PCIe policy goes `[performance]`, `[default]`, `[performance]` | virtual machine | the same | choice 2 | not run; the write is reproduced: accepted on the machine `q35`, refused on the default `pc` |

- All of it is written in a scratch clone of `e0fc8a1`, whose slices are those of `d3c1e81`:
  104 unit tests of 104 pass. Each of the seven increments, on the ones before it, passes
  the fast checks and the tests of both slices. 81 faults, one at a time, all turned a test
  red; the lookup of the keys came later, with its own fault, which no other test sees.
- TLP's own reader, run on the file that `vader` would get, kept every value.
- The sound card tells the list apart: its driver allows no sleep on that chip, so the
  kernel leaves it `on`, where TLP without the list would write `auto`. TLP names the
  profile before it applies it, so the test runs `tlp start` before that check.
- No test can show the SATA links move: the controller of QEMU has no saving state
  (`hw/ide/ahci.c:548-551`, 11.1.2). Nor any effect on a real processor, card or disk.

## Plan

Each is a pull request, green alone, in this order. The colours first, since they are the
constraint; then the tests that guard every later value; then from the least to the most
risk, the governor last.

1. **Colours.** `modules/graphics/amd.nix`, new: the parameter; `default.nix`: its import;
   `tests.nix`: its test. `core/vm-test/steps.py`: load `amdgpu` and read `abmlevel`, with
   the checks after the desktop. Docs: `graphics.md`, the line on ABM of `power.md`,
   `tests.md` (what `test:host` checks). ADR 0016.
2. **The tests of today's values.** `modules/power/tests.nix`: the five `TLP_*` keys, the
   table of both profiles, the lookup in TLP's sources. No behaviour changes. Docs:
   `power.md`, whose open point says no test holds the values of the cards.
3. **Intel.** `profiles.nix`: `CPU_MIN_PERF`. Its row of the table. Docs: `power.md`, with
   the line that after `sudo tlp balanced` by hand the floor, the governor and, with no
   `_ON_BAT`, the PCIe links stay as they were, while the PCI devices and the SATA links go
   to battery (finding 12). ADR 0013.
4. **PCIe links.** `profiles.nix`: `PCIE_ASPM`. Its row. `vm-test/`: the machine `q35` and
   the steps on the policy. `options.nix`: the description names "the buses", then the docs
   of "Commands" for `docs/options.md`. Docs: `power.md`, `modules.md`, `tests.md`.
   ADR 0014.
5. **SATA links.** `profiles.nix`: `SATA_LINKPWR`. Its row. Docs: `power.md`. ADR 0014.
6. **PCI devices.** `profiles.nix`: `RUNTIME_PM` and the list. Its row, and the test of the
   list. `vm-test/`: `intel-hda` and `hda-duplex`, and the steps on a device. Docs:
   `power.md`, and `audio.md` for the sound drivers that follow the profile. ADR 0014.
7. **Governor.** `report.nix`, new; `profiles.nix`: the gate; `tests.nix`: its five tests;
   `vm-test/machines.nix`: a report with a processor, which a machine with a battery now
   needs. Docs: `power.md`. ADR 0013.

- Reverted alone with all seven in place, tried: 1, 3 and 7 go back clean and green. 2, 4, 5
  and 6 touch lines beside those of another, so `git revert` stops on a text conflict in
  `profiles.nix`, `tests.nix` or `vm-test/`, to solve by hand. No key depends on another, so
  it is a matter of text; the last one shipped always goes back clean, and the way back on a
  machine is the previous version, which needs no revert.
- When the lock brings TLP 1.11, a change of its own: the new names `_ON_PRF` and `_ON_BAL`
  for every key and for the table at once, `RUNTIME_PM_ON_SAV` and `SATA_LINKPWR_ON_SAV`,
  and `low-power` with `balanced` beside it. Its loop has no `break`, so the last name the
  machine has wins, not the first as its comment says. It is an open point of `power.md`.

## Rollout

- Each increment reaches a machine with the next move of `stable` and `nh os switch`. TLP
  restarts when its file changes (`tlp.nix:156`), so 3 to 7 apply at once; 1 applies at the
  next start of the machine. Until then the old driver runs on, with ABM as today.
- Checks, read only, in both profiles:

  | Increment | Command | `performance` | `power-saver` |
  | --- | --- | --- | --- |
  | all | `tlp-stat -m` | `performance/AC` | `power-saver/SAV` |
  | 1, AMD | `cat /sys/module/amdgpu/parameters/abmlevel` | 0 | 0 |
  | 1, AMD panel | `ls /sys/class/drm/card*-eDP-*/amdgpu/` | no `panel_power_savings` | the same |
  | 3, Intel | `cat /sys/devices/system/cpu/intel_pstate/min_perf_pct` | 100 | the lowest of the processor |
  | 4 | `cat /sys/module/pcie_aspm/parameters/policy` | `[performance]` | `[default]` |
  | 4, each link | `grep . /sys/bus/pci/devices/*/link/l1_aspm` | 0 | 1 where the firmware allows it; 0 everywhere is the case where `powersave` would save more |
  | 5, SATA | `cat /sys/class/scsi_host/host*/link_power_management_policy` | `max_performance` | `min_power_with_partial` |
  | 6 | `sudo tlp-stat -e` | `on`, but for the list | `auto`, but for the list |
  | 6, NVIDIA card, idle | `grep . /sys/bus/pci/drivers/nvidia/0000:*/power/{control,runtime_status}` | `auto`, `suspended` | the same |
  | 7, AMD, the driver first | `cat /sys/devices/system/cpu/cpu0/cpufreq/scaling_{driver,governor}` | `amd-pstate-epp`, `performance` | `amd-pstate-epp`, `powersave` |

- The NVIDIA line holds where the card can turn off (ADR 0004). `control` at `on` means the
  driver did not allow it; `auto` and `active` mean that something keeps it awake.
- Open, for the first notebook with Dynamic Boost: one game on mains, with 100 and with 0.
  If 0 is faster, the key of Intel goes.
- Roll back 7 when the driver is not `amd-pstate-epp` and the governor is `powersave`; 6
  when a device is lost on battery, or a card stays `active` at idle; 5 when the log of the
  kernel shows errors of `ata`; 4 when a PCIe device drops. How: the previous version in
  the boot menu, or the revert and a restart.

## To decide

| Question | Recommended | Answer, 2026-12-19 |
| --- | --- | --- |
| The SATA links on battery | `min_power_with_partial` | as recommended (ADR 0014) |
| Other savings in `power-saver`: `low-power` now, hard disks that stop, sound that always sleeps | none | none (`power.md`, "Rejected") |

No door is one-way, and nothing is left open.

## Independent design

One `Plan` subagent designed the same change without seeing this one.

| Point | `Plan` | Here | Outcome |
| --- | --- | --- | --- |
| nixpkgs starts bare AMD machines with `amd_pstate=active` | found | not seen | taken, and reproduced: ADR 0013 loses two causes of its risk |
| Each key looked up in TLP's sources | proposed, not run | only the table | taken: 4 seconds, and it fails on a key the table shares |
| `amdgpu` loaded in `test:host` | proposed, inferred | the unit test alone | taken, and its mechanism reproduced |
| The machine `q35` for the PCIe policy | proposed, inferred | the same | reproduced |
| The SATA port that refuses drops the value for later ports | found | not seen | taken as a risk of ADR 0014; a port refuses both values alike, so none stays at full power on battery |
| The gate also on `hwp_epp` of Intel | chosen | `cppc` or no battery | kept: with the floor at 100 the governor adds nothing on Intel |
| `schedutil` as the way back of a desktop without the flags | chosen | `powersave` | kept: on an active driver the kernel refuses `schedutil` (`cpufreq.c:674-684`) and the desktop would stay at the maximum; only a `power-saver` by hand meets either, and the owner accepted it (ADR 0013) |
| `qemu-xhci` with its value inverted before each switch | proposed | the sound card | kept: the sound card already fails without the list, with no write from the test |
| The processor in one increment | chosen | Intel and the governor apart | kept: finding 11 |
| The file of the colours, `colours.nix` | chosen | `amd.nix` | kept: beside `nvidia.nix`, by card |
| ASPM `powersave`, and notebooks without `cppc`, to the owner | asked | not asked | both already settled, by ADR 0014 and by the owner's answer in ADR 0013 |

## Independent critique

- Level: full, because the change reaches the bus of the disk and of the network, which can
  stop a deployment.
- Plan: found `amd_pstate=active` of nixpkgs, the lookup of the keys, the driver loaded in
  `test:host` and the limit of the SATA ports; changed the tests and the risks of ADRs 0013,
  0014 and 0016.

No critic ran: at this level the two critics of `/revisiona` read the design. ADR 0016, and
the SATA value of ADR 0014, are PENDING until then.

The findings of the last review, each with its answer:

| Finding | Where it is answered |
| --- | --- |
| 1, 2, 16 | choice 5; "Tests"; increment 2 |
| 3, 17 | choice 3; increment 1 |
| 4 | choice 4; "Non-goals" |
| 5, 15 | choice 1; the tests of the governor |
| 6, 13 | choice 1, with fewer causes than the review named; the hypothesis on AMD |
| 7 | choice 1; the measure in "Rollout" |
| 8, 9 | choice 2; the check of each link in "Rollout" |
| 10, 14 | choice 2; increment 6 for `audio.md` |
| 11 | increments 3 and 7 |
| 12 | increment 3 |
| 18 | "Plan", TLP 1.11; corrected: the table does not fail when TLP renames, the lookup does when a name is gone |
| 19 | below |
| 20 | the lines were read again, on files saved from the source |

Finding 19 stays a risk of ADR 0014: the list reaches PCI domain `0000` only
(`05-tlp-func-pm:73`). No graphics card is expected elsewhere (inferred).

## Sources

All read on 2026-12-19, unless it says otherwise.

- TLP 1.10.2, the pinned version, from the source nixpkgs pins: `tlp.conf.in`,
  `defaults.conf`, `rename.conf`, `tlp-func-base.in`, `tlp-readconfs.in`, `tlp.in`,
  `func.d/05-tlp-func-pm`, `10-tlp-func-cpu`, `15-tlp-func-disk`, `45-tlp-func-gpu`. TLP
  1.11.0 (2026-11-12): the same files, at its tag.
- Linux 6.18.68, the pinned kernel, with `gh api` at its tag: `intel_pstate.c` and `.rst`,
  `amd-pstate.c`, `cpufreq.c`, `cpufreq.rst`, `cpufreq_powersave.c`, `pci-driver.c`,
  `quirks.c`, `aspm.c`, `pci_root.c`, `ahci.c`, `libata-core.c`, `libata-sata.c`,
  `libata-transport.c`, `drivers/ata/Kconfig`, `amdgpu_drv.c`, `amdgpu_dm.c`,
  `sof-pci-dev.c`, `pci-ps.c`, `i915/display`; the commits `0c411b39e4f4`, `7627a0edef54`,
  `fee6073051c3`; and the configuration of the pinned kernel.
- nixpkgs `23bf3288`: `tlp.nix`, `facter/amd-cpu.nix`, `services/hardware/amdgpu.nix`,
  `nvidia.nix`, `scsi-link-power-management.nix`, `cpu-freq.nix`, `qemu-common.nix`.
- kmod 31, `libkmod-config.c`; QEMU 11.1.2, `hw/ide/ahci.c`.
- Trials: the pinned kernel, `kmod` and `amdgpu`, from the binary cache, in the QEMU 10.2.1
  of the machine, some seconds each; `nix-unit` 2.35.1 of the pinned nixpkgs; `task check`;
  the Perl reader of TLP.

Not verified:

- Any effect on speed, heat or battery, and any value on real hardware.
- The steps in the virtual machines, evaluated and never run: the kernel side of three of
  them is reproduced, TLP's side is not.
- That holding `pcieport` awake keeps a card from losing its power, and whether a function
  of a card is ever without a driver when TLP runs.
- That a processor held up takes power from a card with Dynamic Boost.
- How long a disk pauses when the state of its link changes.
