<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of the-two-tlp-profiles-at-their-extremes, 2026-12-19

- Skill: /progetta
- Commit read: `0732893`, with the uncommitted changes of another session (the keyboard of
  `vader`, `topics/ci/renovate.md`), which this design does not touch. It pins nixpkgs
  `23bf3288`, the one of the last design.
- Request: "i due profili di TLP agli estremi: performance al massimo su tutto,
  power-saver al massimo risparmio, riaprendo le scelte che li limitano" Pero sempre
  massima affidabilita ai colori fedeli.
- It replaces the first design of the day and answers each finding of
  `claude_docs/reports/reviews/2026-12-19-design-the-two-tlp-profiles-at-their-extremes-2.md`.

## Summary

On mains the processor is held at its maximum, PCI devices stay awake and the links save no
power; on battery all of it is undone and idle devices sleep. The graphics cards may still
turn off in both, and the driver of AMD cards keeps the colours out of reach of every
program. It lives in `modules/power/`, with one new file for each topic that has a condition
or a list of its own, and in one new file of the graphics slice. New since the last design:
the SATA links of a desktop by a parameter of the kernel, in place of TLP; the whole of TLP's
settings compared on a desktop and on each kind of laptop; every increment that reaches a
machine goes back alone.
Level: full, because the change reaches the bus of the disk and of the network, which can
stop a deployment, and because it answers a review of that level.

## Goals

Terms. **Governor**: the rule of the kernel that picks the frequency of the processor.
**EPP**: the preference between speed and power given to a processor that picks its own
frequency. **Active and passive**: the two modes of the drivers `intel_pstate` and
`amd-pstate`; in the first the processor picks, in the second the kernel. **`cppc`**: the
flag of an AMD processor that takes its frequency from a register. **Runtime power
management** (runtime PM): an idle device sleeps while the system runs. **ASPM**: the PCIe
link between two devices saves power. **DevSleep**: the deepest state of a SATA disk.
**ABM**: the backlight of an AMD panel lowered at the cost of its colours. **PRF, SAV**:
TLP's `performance` and `power-saver`. **Import from derivation**: a build that the
evaluation of Nix waits for.

- The problem: both profiles stop short of what TLP can do, because of earlier choices, and
  the faithful colours rest on nobody turning ABM on.

| Goal | Met when |
| --- | --- |
| G1. On mains the processor holds its maximum; on battery it follows the load again | unit tests: the whole of the settings on a desktop and on four laptops, each side of the gate |
| G2. On mains PCI devices stay awake and the links save no power; on battery idle devices sleep and the links rest | the same comparison, and a unit test of the parameter of `ahci`; the VM test reads every `virtio` device and the PCIe policy change and come back |
| G3. The NVIDIA, AMD and Intel cards can still turn off when idle (ADR 0004) | the same comparison holds the list of drivers; the VM test reads a sound card the list leaves alone |
| G4. The colours are the same in both profiles, and no program can change that | unit test of the parameter, with an AMD card and without; `test:host` loads the driver and reads it back |
| G5. No value is lost, added or put on the wrong machine unseen | 147 faults tried, one at a time, each turned a test red: each value changed, deleted, under another suffix, or only with or without a battery; each driver taken out; each wrong gate; a key the owner refused |
| G6. An increment goes back alone | `git revert` of each of the six that reach a machine, with all the others in place: no conflict, the fast checks and the tests of both slices green |

Every value this design writes has a test. What no test shows is its effect on real
hardware (ADR 0008).

Asked in this run:

| Question | Answer, 2026-12-19 |
| --- | --- |
| How the SATA links of a machine with no battery stay at full power: the parameter of the kernel, the parameter with TLP's keys, or TLP's keys alone | the parameter, as recommended |
| Who checks that TLP knows each key: the unit tests, the build of each host, or nobody | the unit tests, as recommended |

The request as a hypothesis:

| Part | Holds | Evidence | What the design does |
| --- | --- | --- | --- |
| "Maximum" on an Intel processor | yes | the percentage is of the highest turbo (`intel_pstate.rst:455-458`, verified) | 100 |
| "Maximum" on an AMD processor | in part | under `performance` the floor is the nominal frequency, or the minimum of the firmware when it sets one (`amd-pstate.c:633-660`, verified); the highest throttled power-limited platforms (commit `0c411b39e4f4`) | the governor, and says so |
| "Maximum" on an AMD laptop with no `cppc` | no | on battery `powersave` would pin it, where the driver refuses the processor (`amd-pstate.c:2063-2066`, verified) | the preference and the turbo alone (the user decided) |
| "Maximum on everything" | not for graphics cards | a function of a card left awake keeps the card on (`quirks.c:5715-5798`, verified), against ADR 0004 | leaves the drivers of cards alone |
| "Maximum on everything" | not for the SATA links of a laptop | full power turns DevSleep off, and a laptop suspended on the charger may then drain its battery (commit `b1a9585cc396`, `libahci.c:873-882`; the machine inferred) | leaves them to the kernel there (the user decided) |
| "Maximum saving" of the firmware, `low-power` | not yet | a name the machine lacks is ignored, and TLP 1.10.2 tries no other (verified) | `balanced`, until nixpkgs has TLP 1.11 (the user decided) |
| "Maximum saving" for every idle device | not for the USB controllers, the sound on `snd_hda_intel` and the PCIe ports | TLP can tell a function of a card from a device of the board only by its address, which moves (ADR 0014); the kernel lets sleep by itself the USB controllers it knows as good (`xhci-pci.c:673,721`) | leaves them to their driver, as TLP's own list does for USB |
| Faithful colours | yes | ABM is the only setting found, in TLP and in the drivers it writes, that trades them for power; on Linux 6.18.68 `i915` has no like feature in use, only its registers (verified) | closes it in the driver |

## Non-goals

Each one that gives less than the request was asked, and left out by the owner:

- a cap on the processor on battery; ASPM `powersupersave`; the SATA state `min_power`, the
  deepest, "causing problems for a number of drives" (commit `7627a0edef54`); `low-power`
  before TLP 1.11;
- `MAX_LOST_WORK_SECS` and `DISK_IDLE_SECS`, which keep unsaved writes longer;
  `AHCI_RUNTIME_PM`, which suspends a SATA disk after 15 seconds; hard disks that stop;
- the Wi-Fi with the charger, and the sound: each host chooses, in both profiles;
- `high` for an AMD card; USB autosuspend and the NMI watchdog, one key each for both
  profiles.

The others take nothing from the request:

- the mode of the driver of the processor, `CPU_DRIVER_OPMODE` (ADR 0007);
- values of one machine, with no default: `CPU_SCALING_*_FREQ`, `INTEL_GPU_*_FREQ`;
- `MEM_SLEEP`, for which TLP warns of "data loss"; what is no profile: charge thresholds,
  `WOL_DISABLE`, `BAY_*`, `DISK_IOSCHED`;
- what has no key in TLP: the saving states of NVMe disks, the idle states of the processor,
  the work queues. They wait for the plan of the kernel (ADR 0005);
- a measure of the effects: no real hardware (ADR 0008). Each is marked not measured, with
  the source of its effect.

## Choices

Weights: Fast and Extreme 3, Resilient 3, Essential and Minimal 2, Verifiable 2,
Reversible 2, Lightweight 1. Above every weight: the colours stay faithful, the cards can
turn off (ADR 0004), and the answers of the owner. ADRs 0013, 0014 and 0016 hold the
drivers, the matrices and the risks of choices 1 to 4, ADR 0017 those of choice 7; here is
what each writes, its runner-up and what changed. Choices 5 and 6 are argued here.

### 1. The processor (ADR 0013)

- `CPU_MIN_PERF_ON_AC = 100`, `_ON_SAV = 0`, on every machine: TLP writes them only where
  `intel_pstate` runs. 0 is clamped to the lowest of the processor, its value at the boot
  (`intel_pstate.c:1753-1754,3507`). `_ON_SAV` falls back to nothing, so it must be there.
- `CPU_SCALING_GOVERNOR_ON_AC = "performance"`, `_ON_SAV = "powersave"`, on a machine with
  no battery; on one with a battery, only when every processor of the report lists `cppc`
  and the kernel starts the driver active.
- `powersave` means two things: on an active driver the processor follows the load, on a
  passive one it holds the lowest frequency (`cpufreq_powersave.c:17`). Each half of the
  gate stops what the other does not see. `cppc` alone lets a laptop started `passive`
  through. The mode alone lets Zen and Zen+ through: nixpkgs gives `amd_pstate=active` to
  every AMD machine that is not virtual (`facter/amd-cpu.nix`), and the driver refuses them.
- The mode is the last `amd_pstate=` of `boot.kernelParams`: the kernel calls the parser
  once for each, and the last valid one stays (`amd-pstate.c:1498-1515,2202-2224`). With
  none, the kernel may keep its driver out by the power profile of the firmware
  (`2139-2150`), so no parameter means no governor. The gate does not see what a person types
  in the boot menu, nor the spelling `amd-pstate=`, which the kernel takes too
  (`kernel/params.c:79-95`) and nothing here writes.
- Still not seen: a firmware with no `_CPC` table, another driver registered first, a failure
  as it registers (`amd-pstate.c:2121-2128,2173-2182`). So `scaling_driver` is the first
  check of "Rollout", and the governor is the last increment.
- Against Dynamic Boost: a processor held up may take power from a recent NVIDIA card that
  shares its limit (ADR 0006). The cap of `nvidia-powerd` wins over the floor
  (`intel_pstate.c:2880-2909`). The owner asked for the maximum, so it stays, with its
  measure in "Rollout".
- Runner-up, the mode alone: one fact in place of two, and it reaches the Zen 2 laptops whose
  driver is active without `cppc`. It loses on Resilient, by the Zen and Zen+ ones.
- What would prove it wrong: on a real laptop, a build or a game slower with 100 than with 0.

### 2. PCI devices and PCIe links (ADR 0014)

- `RUNTIME_PM_ON_AC = "on"`, `_ON_BAT = "auto"`: `power-saver` reads `_ON_BAT` for this key
  (`05-tlp-func-pm:33`).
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
  (`aspm.c:496-504`); not measured.
- New: where the firmware keeps ASPM for itself, or says the machine does not support it,
  the kernel refuses the write and every link stays as the firmware left it
  (`pci_root.c:601-618`), in both profiles. `sudo tlp-stat -e` tells it from a fault: it
  prints "(using BIOS preferences)" beside the policy (`tlp-stat.in:899-912`).
- `powersave` on battery loses to `default` on Resilient: it takes away the deeper L1
  substates a firmware turned on (`aspm.c:291-322`), and turns on links a firmware may have
  kept awake for a reason (inferred). It would save more only where the firmware left ASPM
  off, which "Rollout" shows.
- The disk is safe under `auto`: the NVMe driver never allows the sleep
  (`pci-driver.c:344-353`), and each SATA port forbids it (`libata-transport.c:303-305`;
  inferred for the controller).
- The sound of many recent laptops runs on SOF and `pci-ps` of AMD, no function of a card:
  it follows the profile, awake on mains also where the host chose `saving`.
- Runner-up, TLP's own list: upstream keeps it, but on mains a card would stay on through
  its sound function or its port.

### 3. The SATA links, only with no battery (ADR 0014)

- `boot.kernelParams = [ "ahci.mobile_lpm_policy=1" ]`, in `modules/power/sata.nix`, on a
  machine with no battery, and no key of TLP for SATA. 1 is "no power savings"
  (`libata.h:516-528`); "despite its name", the parameter "applies to all chipsets, including
  desktop" ones (`ahci.c:689-693`).
- Why not TLP any more: Linux lists also the ports a board does not have (`ahci.c:2174-2175`);
  they refuse every value, and TLP 1.10.2 then drops it for every later port, in silence
  (`15-tlp-func-disk:479-491`, reproduced). The driver sets each port by itself, and the ones
  that refuse are the ones it already holds at the maximum (`ahci.c:1844-1891`).
- A laptop keeps the choice of the kernel, which where the machine suspends to idle is already
  `min_power_with_partial`, with DevSleep. It gives up on mains the wake of a link in slumber,
  10 ms at most (`drivers/ata/Kconfig`).

  | Option | Extreme | Resilient | Essential |
  | --- | --- | --- | --- |
  | Status quo: the kernel chooses | the links rest on a desktop too | no change | no code |
  | The parameter alone | every port at full power from the start (the value reproduced, the ports read on the source); a `power-saver` by hand leaves them there | one writer; applies at the next start | one line |
  | The parameter and TLP's keys | the same, and a `power-saver` by hand reaches the ports before the first that refuses | two writers of one value | three lines |
  | TLP's keys alone, the last design | only the ports before the first that refuses | the rest stays in silence | two lines |
  | TLP's keys, with the ports to skip in `host.nix` | all | numbers of one machine, which may move | data of a machine that does not exist (principle 10) |
  | TLP 1.11.0 by an overlay | all but after an external port | a version to keep by hand | nixpkgs has it in an open pull request, #587123 |
  | `powerManagement.scsiLinkPolicy` of NixOS, a rule of udev | every port | refused beside TLP by an assertion of nixpkgs (`tlp.nix:83`) | - |

- The parameter alone (the user decided). It wins on Resilient and Essential.
- Runner-up, the parameter and TLP's keys: the only one that gives both ends on a desktop too.
  It loses because a desktop reaches `power-saver` only by hand, and each write of TLP to a
  running port wakes its error handler (`libata-sata.c:971`), so the disk pauses.
- Reproduced with the pinned kernel, driver and `kmod` in QEMU: the driver reads 1 with the
  parameter, -1 without it and with a wrong name, which leaves one line in the log.
- The source of the effect is the same 10 ms; not measured. A desktop that suspends to idle
  uses more power asleep, from the wall.

### 4. The colours (ADR 0016)

- `boot.kernelParams = [ "amdgpu.abmlevel=0" ]`, in `modules/graphics/amd.nix`, whenever the
  slice is on, with no condition on the card. At 0 the driver does not create the file that
  programs and TLP write (`amdgpu_dm.c:7589-7593`). No key of TLP for ABM.
- New: its unit test evaluates a report with an AMD card and one with an Intel card alone, so
  a condition on the card turns it red.
- Runner-up, `boot.extraModprobeConfig`: the same effect in the place for options of a module;
  it loses on Verifiable, since it is free text.

### 5. Where each key lives

Drivers: Reversible (an increment goes back alone), then Consistent (the layout of the other
slices), then Essential.

| Option | Reversible | Consistent | Essential |
| --- | --- | --- | --- |
| Every key in `profiles.nix`, the last design | 4 of 7 stop on a conflict (reproduced) | one file holds two conditions and a list | no new file but `report.nix` |
| One file for every key of the buses, `buses.nix` | the increment that creates the file does not go back under the next ones (inferred) | a topic each | one file |
| One file for each increment | all go back | files of two lines, split by the history and not by the topic | five files |
| A file for each topic with a condition or a list of its own; the plain pairs stay in `profiles.nix` | all go back (reproduced) | as `modules/disks/` and `modules/graphics/`: `nvidia.nix`, `crypttab.nix` | three files and `report.nix` |

- The last. `profiles.nix` keeps the pairs that every machine gets, `CPU_MIN_PERF` and
  `PCIE_ASPM` with them; `governor.nix` has the gate, `pci.nix` the list, `sata.nix` the
  parameter and its condition on the battery. NixOS merges the settings; the same key with
  two values stops the evaluation, but for a list, which would join, so the test compares the
  whole list.
- It loses on Essential to one file, by three small ones; accepted, because the condition of
  a topic is then read beside its keys.
- The same care in the tests: the rows in alphabetical order, so a row of a later increment
  stands between rows that are already there, and the steps of the links follow the profile
  while those of the devices follow the charger.
- What would prove it wrong: an increment that needs the file of another.

### 6. What holds the values

Drivers: Verifiable, then Essential.

| Option | A value gone or changed | A value on the wrong machine | A key added | Cost |
| --- | --- | --- | --- | --- |
| A table of the keys that end in a profile, on one laptop: the last design | yes | no: six keys gone from every desktop, all green (reproduced) | no | 11 tests |
| Each topic tested on its own, on each machine | yes | yes | no | a test for each topic and machine |
| The whole of the settings as a literal, on a desktop and on each side of the gate | yes | yes | yes | 9 tests, the SATA links among them |
| The same, against a copy of the whole file kept beside it | yes | yes | yes | a generated file to keep in line; `tests.md` rejects saved copies |
| Each value against a literal on both machines, and a list of every name decided, shipped or not | yes | yes | yes | a list with names that hold nothing yet (principle 10) |

- The third: one literal, `everywhere`, to which `laptop`, `desktop` and `governor` add what
  is theirs. It repeats the code word for word, which the owner allows for a decision that
  breaks in silence.
- It also sees what nixpkgs adds: its module writes the governor and the frequencies of
  `powerManagement` into the same settings (`tlp.nix`), nothing today.

### 7. Who knows that TLP reads a key (ADR 0017)

A key TLP does not know is ignored without a word, and the literal repeats a mistake of the
code.

- A unit test looks for each key of a desktop, which gets every key, in TLP's pinned source: an
  import from derivation, the first of the project (the user decided). It fails on the pull
  request that updates TLP. Three runs with it and three without take 27 to 37 seconds alike;
  the source is 1.6 MiB, once, from `cache.nixos.org`.
- The rule of `claude_docs/code/core.md`, not to read `tzdata` at evaluation, is about
  `flake:check`, which builds nothing. So the pattern is for unit tests only, never a module.
- Runner-up, `system.checks` of each host, as the time zone: no new pattern, and it reads the
  file that ships. It loses because it is built only after the merge, when `main` is already
  red.
- Its limits: without the source and without a network it stops with an error, which names
  the missing build and not a wrong key; and a name TLP only mentions in a comment passes.
- It reads `rename.conf` too, so TLP 1.11.0, which renames `_ON_AC`, passes as it is.

## Conflicts

- Extreme against the cards turning off: ADR 0004 wins; twelve drivers are left alone.
- Fast against a laptop that sleeps, for the SATA links: the sleep wins. Extreme against
  Essential, for those of a desktop in a `power-saver` by hand: Essential wins.
- Fast against Lightweight, on mains: Fast wins, as the owner asked. A desktop pays the heat
  and the power all day.
- Extreme against Resilient, on battery: Resilient wins for `powersupersave`, `min_power`,
  `low-power`, ASPM `powersave` and the keys that can lose data.
- Essential against Reversible: Reversible wins, with three small files.
- Every characteristic against the colours: the colours win.

## Pre-mortem

1. **"On battery the laptop crawls."** An AMD laptop passed the gate and its driver did not
   load, so `powersave` pins it. Changed: the gate reads the mode beside the flag; the
   governor is the last increment and goes back alone; `scaling_driver` is its first check.
2. **"A device was lost on battery, and the revert did not apply."** It happened on paper: four
   increments conflicted. Changed: the layout of choice 5, each revert tried.
3. **"The update of nixpkgs broke a profile on the desktop and nobody saw."** TLP dropped a
   key, or a condition moved. Changed: the whole of the settings on a desktop too, and the
   lookup on the pull request of the update.

## Doors and blast radius

- Every choice is a two-way door: nothing is kept on disk.
- The way back on a machine is the previous version in the boot menu, which keeps three
  (`modules/boot/loader.nix:27`); past the third, the revert. After a revert the machine
  restarts: once a key is gone TLP writes nothing (`not_configured` branches), so the last
  value stays until then, and the two parameters of the kernel change only at a start.
- Reach: every workstation, today `vader`, a virtual machine with no battery, where most keys
  find no hardware. Start, login and data are not touched.
- If it is wrong: a slow processor or a device that does not wake on battery, a hot or noisy
  machine, a card that stays on. What tells the owner: the checks of "Rollout". TLP's own
  failures go to its debug log only.

## Surface

None: no port, privilege, key or kept data. TLP already runs as `root` at the same moments,
and the registers of the processor stay closed (ADR 0006). The parameter of `amdgpu` takes
something away: one file that `root` could write.

## Data and code

- A host already says what it must: `battery` in `host.nix`, the flags of the processor in
  `facter.json`. No new option.
- Fixed in the code, the same for every host: the values, the list of drivers, the gates, the
  colours.

## Tests

| Test | Level | Where | Confirms | Seen to fail |
| --- | --- | --- | --- | --- |
| The parameter `amdgpu.abmlevel` is there once, at 0, with an AMD card and with an Intel one alone | unit | the PC, CI | choice 4 | yes: at 1, deleted, not imported, only with an AMD card |
| `amdgpu`, once loaded, holds 0 | virtual machine | CI after the merge, `test:host` | choice 4, and a rename in the kernel | not run; its mechanism is reproduced, -1 with a wrong name |
| The parameter of `ahci` is there once, at 1, with no battery, and not there with one | unit | the PC, CI | choice 3 | yes: at 3, deleted, not imported, on every machine, only on a laptop |
| The pinned `ahci` knows the parameter | virtual machine | CI after the merge, `test:slice` | choice 3, and a rename in the kernel | not run; its mechanism is reproduced |
| The whole of the settings on a desktop, and on a laptop with no governor | unit | the PC, CI | choices 1, 2, 6, the cards and the switch | yes: each value changed, deleted, under another suffix, and under each condition on the battery; each driver taken out; a refused key added |
| The governor of a laptop: with `cppc` and active, with one processor of two, started `passive` | unit | the PC, CI | choice 1 | yes: eight wrong gates, the first mode in place of the last, `any` in place of `all` |
| A laptop whose report lists no processor is refused | unit | the PC, CI | choice 1 | yes |
| TLP's sources know every key | unit | the PC, CI | choice 7 | yes: a wrong key written in the code and in the literal, which no other test sees |
| Every `virtio-pci` device goes `on`, `auto`, `on`; an emulated sound card stays `on` | virtual machine | CI after the merge, `test:slice` | choice 2, and that TLP reads the list | not run: evaluated only; its command is red with one wrong device and with none |
| The PCIe policy goes `[performance]`, `[default]`, `[performance]` | virtual machine | the same | choice 2 | not run; the write is reproduced: accepted on the machine `q35`, refused on the default `pc` |

- All of it is written in a scratch clone of `0732893`: 106 unit tests of 106 pass. Each of the
  seven increments, on the ones before it, passes the fast checks and the tests of both slices,
  and so does each revert of G6.
- The fixtures of the governor say that the machine is not virtual, or nixpkgs would not give
  the parameter. So if nixpkgs stops giving it, the test of the laptop with `cppc` turns red.
- The sound card tells the list apart: its driver allows no sleep on that chip, so the kernel
  leaves it `on`, where TLP without the list would write `auto`. `tlp start` returns only once
  TLP has written, so the test runs it before that check.
- No test can show a SATA link that would rest: the controller of QEMU has no saving state
  (`hw/ide/ahci.c:548-551`, 11.1.2), so it reads `max_performance` in any case. Nor any effect on a real processor, card or disk.

## Plan

Each is a pull request, green alone, in this order. The colours first, since they are the
constraint; then the tests that guard every later value; then from the least to the most
risk, the governor last. Each new `.nix` file is imported by the `default.nix` of its slice.

1. **Colours.** `modules/graphics/amd.nix`, new, and its test. `core/vm-test/steps.py`: after
   the desktop, `modprobe amdgpu` as `root`, then `abmlevel` must read 0. Docs: `graphics.md`,
   the line on ABM of `power.md`, `tests.md` (what `test:host` checks). ADR 0016.
2. **The tests of today.** `modules/power/tests.nix`: the literals `everywhere`, `laptop` and
   `desktop`, compared with the whole of the settings; the lookup in TLP's sources, on the
   desktop, which gets every key. `vm-test/machines.nix`: the machine `q35`, the one of
   `task run` (`core/vm.nix:102`), which increment 4 needs. `options.nix`: "the two power
   profiles of the machine: `performance` on mains, `power-saver` on battery", with no list of
   the parts, so no later increment nor its revert makes it false; then the docs of "Commands"
   for `docs/options.md`. No behaviour changes. Docs: `power.md`, whose open point says no test
   holds the values of the cards; `tests.md`, the lookup. ADR 0017.
3. **Intel.** `profiles.nix`: `CPU_MIN_PERF`, above `CPU_BOOST`. Its rows. Docs: `power.md`;
   after `sudo tlp balanced` by hand the floor stays as it was. ADR 0013.
4. **PCIe links.** `profiles.nix`: `PCIE_ASPM`, a group of its own after the cards. Its rows.
   `vm-test/steps.py`: the policy, after each check of the profile. Docs: `power.md`, with the
   links that stay after `tlp balanced`, and `modules.md`. ADR 0014.
5. **SATA links.** `sata.nix`, new, and its test, at the end of `tests.nix`.
   `vm-test/steps.py`: once TLP has started, `modprobe ahci`, then the file of the parameter
   must exist. Docs: `power.md`, with the links that a `power-saver` by hand leaves at full
   power on a desktop. ADR 0014.
6. **PCI devices.** `pci.nix`, new: the pair and the list. Its rows. `vm-test/machines.nix`:
   `-audiodev none,id=card`, `-device intel-hda`, `-device hda-duplex,audiodev=card`, as the
   benchmark of the sound. `steps.py`: the devices, after each move of the charger. Docs:
   `power.md`, with the devices that go to battery after `tlp balanced`, and `audio.md` for
   the sound drivers that follow the profile. ADR 0014.
7. **Governor.** `governor.nix` and `report.nix`, new; `tests.nix`: `onBareMetal`, the
   literal `governor` and four tests; `vm-test/machines.nix`: a report with a processor, which
   a machine with a battery now needs. Docs: `power.md`, with what the gate does not see, and
   the governor that stays after `tlp balanced`. ADR 0013.

The gate, as it was tried:

```nix
let
  cfg = config.monad.power;

  report = import ./report.nix { inherit config lib; };

  modes = lib.filter (lib.hasPrefix "amd_pstate=") config.boot.kernelParams;

  startsActive = lib.last ([ null ] ++ modes) == "amd_pstate=active";
in
{
  config =
    lib.mkIf (cfg.enable && (!cfg.battery || (report.cppc && startsActive)))
      {
        services.tlp.settings = {
          CPU_SCALING_GOVERNOR_ON_AC = "performance";
          CPU_SCALING_GOVERNOR_ON_SAV = "powersave";
        };
      };
}
```

The step that reads every device, and fails when one differs or none is there:

```python
def devices(machine: QemuMachine, driver: str, expected: str) -> None:
    control = f"/sys/bus/pci/drivers/{driver}/0000:*/power/control"
    machine.wait_until_succeeds(
        f'test "$(sort --unique {control})" = {expected}', timeout=SWITCH
    )
```

- The order of the steps, so that two increments never write neighbouring lines: the parameter
  of `ahci` (5), then the profile, then the links (4); and after each move of the charger the
  devices (6), then the profile, then the links (4).
- Reverted alone with all seven in place, tried: 1, 3, 4, 5, 6 and 7 go back with no conflict,
  green. 2 does not, and need not: it holds only tests, which the later ones extend, and
  changes nothing on a machine.
- The docs of `claude_docs/` were not in that trial. A revert changes the code, so the doc of
  its path is written again anyway: on a conflict there, keep the current text and correct it.
- When the lock brings TLP 1.11, a change of its own: the new names `_ON_PRF` and `_ON_BAL`
  for every key and for the literals at once, `RUNTIME_PM_ON_SAV`, and `low-power` with
  `balanced` beside it. It is an open point of `power.md`.

## Rollout

- Each increment reaches a machine with the next move of `stable` and `nh os switch`. TLP
  restarts when its file changes (`restartTriggers`, `tlp.nix`), so 3, 4, 6 and 7 apply at
  once; 1 and 5 apply at the next start of the machine. Until then the old driver runs on, as
  today. 2 reaches no machine.
- Checks, in both profiles; they change nothing. `tlp-stat -m` must first say
  `performance/AC` or `power-saver/SAV`.

  | Increment | Command | `performance` | `power-saver` |
  | --- | --- | --- | --- |
  | 1, AMD card | `cat /sys/module/amdgpu/parameters/abmlevel` | 0 | 0 |
  | 1, AMD panel | `ls -d /sys/class/drm/card*-eDP-*`, then `find /sys/class/drm/card*-eDP-*/ -maxdepth 2 -name panel_power_savings` | the first lists the panel, the second prints nothing | the same |
  | 3, Intel | `cat /sys/devices/system/cpu/intel_pstate/min_perf_pct` | 100 | the lowest of the processor |
  | 4 | `sudo tlp-stat -e`, its first lines | `[performance]` | `[default]` |
  | 4, each link | `grep . /sys/bus/pci/devices/*/link/l1_aspm` | 0 | 1 where the firmware allows it |
  | 5, no battery | `grep . /sys/class/scsi_host/host*/link_power_management_policy` | `max_performance` | the same |
  | 6 | `sudo tlp-stat -e` | `on`, but for the list | `auto`, but for the list |
  | 6, NVIDIA card, idle | `grep . /sys/bus/pci/drivers/nvidia/0000:*/power/{control,runtime_status}` | `auto`, `suspended` | the same |
  | 7, AMD, the driver first | `cat /sys/devices/system/cpu/cpu0/cpufreq/scaling_{driver,governor}` | `amd-pstate-epp`, `performance` | `amd-pstate-epp`, `powersave` |

- How to read what differs and is no fault: a file that is missing means that the machine has
  not that hardware. "(using BIOS preferences)" beside the policy means that the firmware
  keeps ASPM for itself (choice 2), `[default]` on mains without it is a fault. A SATA port at
  `keep_firmware_settings` is one the board does not have. `l1_aspm` at 0 everywhere on
  battery is the case where `powersave` would save more. For the NVIDIA card, `control` at
  `on` means that the driver did not allow the sleep, `auto` and `active` that something keeps
  it awake.
- Open, for the first laptop with Dynamic Boost: one game on mains, with 100 and with 0. If 0
  is faster, the key of Intel goes.
- The signal to go back:

  | Increment | Signal |
  | --- | --- |
  | 1 | the screen of an AMD machine stays black at the start, or `abmlevel` does not read 0 |
  | 3 | on battery `min_perf_pct` still reads 100 |
  | 4 | a PCIe device drops from the bus, or the kernel logs errors of `pcieport` |
  | 5 | the log of the kernel shows errors of `ata` |
  | 6 | a device is lost on battery, or a card stays `active` at idle |
  | 7 | on battery the driver is not `amd-pstate-epp` and the governor is `powersave` |

## To decide

| Question | Recommended | Answer, 2026-12-19 |
| --- | --- | --- |
| The SATA links of a desktop: the parameter of the kernel, both, or TLP | the parameter | as recommended (ADR 0014) |
| Who checks that TLP knows each key | the unit tests | as recommended (ADR 0017) |

No door is one-way, and nothing is left open.

## Independent design

One `Plan` subagent designed the same change without seeing this one, nor the ADRs that hold
its options. It agreed on the values, the gate, the list of drivers and the parameter of the
colours.

| Point | `Plan` | Here, before | Outcome |
| --- | --- | --- | --- |
| The SATA links of a desktop | TLP's keys, and `ahci.mobile_lpm_policy=1` for the ports TLP skips | TLP's keys, with the hole read after the release | changed: the parameter alone, which makes the keys needless; asked |
| The description of the option | no list of the parts | a list that grows with increment 4 | taken: a revert no longer makes it false |
| Who tells that the firmware keeps ASPM | `sudo tlp-stat -e` | the policy read by hand | taken, after reading how it knows |
| Each key looked up | `system.checks`, in the build of each host | a unit test | kept, asked: choice 7 |
| A rename of `abmlevel` | `modinfo` in the build of each host | the driver loaded in `test:host` | kept: the loaded driver shows that the value arrives, not only that the name exists; both run after the merge |
| What holds the values | each on both machines, and a closed list of names; the whole literal "none reverts alone" | the whole literal | kept: tried, six of six go back |
| The layout | folders `governor/` and `sata/`, each with its tests | flat files, one `tests.nix` | kept: flat files go back already, and ADR 0012 keeps a folder for a topic with a file that is no module |
| The gate reads `amd-pstate=` too | yes | no | kept: nothing writes it; the doc says it |
| The order | the governor before the links and the devices | the governor last | kept: each goes back alone, so the last is the one whose fault is worst, a processor at its lowest |
| The device that shows the list in the VM | a USB controller, its value inverted by hand | a sound card | kept: it fails without the list with no write from the test |
| ASPM in the VM | left out, the default machine refuses it | the machine `q35` | kept: the write is accepted there (reproduced) |
| The limits it named | the USB controllers on battery; the table `_CPC` | the second | the first joined the hypothesis and ADR 0014 |

## Independent critique

- Level: full, because the change reaches the bus of the disk and of the network, which can
  stop a deployment.
- Plan: found the parameter of `ahci`, the description with no list, and `tlp-stat -e` for the
  firmware that keeps ASPM; changed choice 3 and increments 2, 4 and 5. Cost: 94336 tokens, 20
  minutes.

No critic ran: at this level the two critics of `/revisiona` read the design. ADR
0017, and the parameter of `ahci` in ADR 0014, are PENDING until then.

The findings of the last review, each with its answer:

| Finding | Where it is answered |
| --- | --- |
| 1, a value vanishes from every desktop | choice 6; G5; increment 2 |
| 2, the gate reads a stand-in | choice 1; increment 7; the passive laptop among the tests |
| 3, SATA at full power spoils the sleep of a laptop | choice 3; increment 5 |
| 4, a missing port | choice 3: the driver sets every port, so the fault of TLP no longer matters |
| 5, increments that do not go back | choice 5; G6; "Plan" |
| 6, savings left out without a question | "Non-goals" |
| 7, the comparison of the SATA states | ADR 0014; no SATA state of battery is written any more |
| 8, "with no condition on the card" | choice 4; its test |
| 9, the import from derivation | choice 7; ADR 0017 |
| 10, one cause too few | choice 1, "Still not seen" |
| 11, the firmware that keeps ASPM | choice 2; the check of increment 4 |
| 12, the check of the AMD panel | "Rollout", two commands |
| 13, docs ahead of their increment | "Plan", increments 3, 4, 6 and 7 |
| 14, no signal for 1 and 3 | "Rollout", the signals |
| 15, ADR 0013 | corrected in the review |
| 16, a step that passes with one device | the step `devices`; tried with one wrong device and with none |

## Sources

All read on 2026-12-19, at the versions of the last design, which `0732893` does not move.

- TLP 1.10.2, the pinned version, from the source nixpkgs pins: `tlp.conf.in`,
  `defaults.conf`, `rename.conf`, `tlp-func-base.in`, `tlp-readconfs.in`, `tlp.in`,
  `tlp-stat.in`, `tlp.service.in`, `func.d/05-tlp-func-pm`, `10-tlp-func-cpu`, `15-tlp-func-disk`,
  `45-tlp-func-gpu`. TLP 1.11.0 (2026-11-12): the same files, at its tag. nixpkgs `master` has
  1.10.2 today; its pull request #587123 brings 1.11.0 and is open.
- Linux 6.18.68, the pinned kernel, with `gh api` at its tag: `intel_pstate.c` and `.rst`,
  `amd-pstate.c`, `cpufreq.c`, `cpufreq_powersave.c`, `pci-driver.c`, `quirks.c`, `aspm.c`,
  `pci_root.c`, `ahci.c`, `libahci.c`, `libata-core.c`, `libata-sata.c`,
  `libata-transport.c`, `libata.h`, `drivers/ata/Kconfig`, `xhci-pci.c`, `kernel/params.c`,
  `init/main.c`, `amdgpu_dm.c`, `i915/display`; the commits
  `0c411b39e4f4`, `7627a0edef54`, `b1a9585cc396`; the configuration of the pinned kernel.
- nixpkgs `23bf3288`: `tlp.nix`, `facter/amd-cpu.nix`, `facter/virtualisation.nix`,
  `services/hardware/amdgpu.nix`, `scsi-link-power-management.nix`, `qemu-vm.nix`.
- QEMU 11.1.2, `hw/ide/ahci.c`.
- Tools: `git`, `gh`, `nix eval`, `nix-unit` 2.35.1 of the pinned nixpkgs, `task check` with
  the tools of `0732893`, and the pinned kernel, `kmod`, `ahci` and, earlier the same day,
  `amdgpu` in the QEMU 10.2.1 of the machine, some seconds each.

Not verified:

- Any effect on speed, heat or battery, and any value on real hardware.
- The steps in the virtual machines, evaluated and never run: the kernel side of three of them
  is reproduced, TLP's side is not.
- That holding `pcieport` awake keeps a card from losing its power, and whether a function of a
  card is ever without a driver when TLP runs.
- That a processor held up takes power from a card with Dynamic Boost.
- That a laptop with a SATA link at full power fails to reach its deepest sleep, and how many
  boards list a missing port before the one of a disk.
