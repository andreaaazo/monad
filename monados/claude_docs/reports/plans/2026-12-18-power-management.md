<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Plan of power-management, 2026-12-18

- Skill: /staff-pianifica
- Commit read: `5f34b26`, with the uncommitted changes of another session (ADR 0003, the
  installer), which this plan does not touch.
- Area, as the owner gave it: "Operating System > Specs" of the README, power management
  only: integrated and discrete GPU (PRIME, turning the discrete one off, Dynamic Boost),
  power profiles with `battery`, profiles that tie CPU and GPU; the kernel and the
  scheduler excluded, planned later.

## Summary

Half done: the drivers follow the report and two TLP profiles follow the charger for CPU
and firmware; no graphics card is in a profile, the NVIDIA card stays on in notebooks
before GA102 and in suspend, Dynamic Boost is likely inert. First, all with `/progetta`:
1. the Intel and AMD cards in the two profiles; 2. the NVIDIA card off before GA102;
3. off in s2idle (S0ix). The owner settled the four conflicts and the verification: ADRs 0004 to 0008.

## Gap

Terms. iGPU: the graphics card built into the processor; dGPU: a discrete card. RTD3
(PCI-Express Runtime D3): the NVIDIA driver cuts the power of an idle card, the state
`D3cold`; coarse-grained when no program holds the driver, fine-grained also when its
programs leave it idle. PRIME: NVIDIA's names for a laptop with two cards; offload: the
iGPU drives the screens and a program asks for the dGPU; sync and reverse sync: one card
renders, the other only shows. Dynamic Boost: `nvidia-powerd` moves one power limit
between CPU and dGPU. S0ix: the low-power idle of the platform behind s2idle, the suspend
that keeps the kernel running. EPP: the energy-performance preference of the CPU; HWP:
hardware P-states, where the CPU picks its frequency. P-states are frequencies, C-states
idle states. MSR: the registers of the CPU, through `/dev/cpu/*/msr`. KMS: the kernel's
mode setting of a screen. DPM and ABM: the performance level and the backlight
modulation of an AMD card. TLP: the power tool of the power slice. Specialisation: a
second whole NixOS system with its entries in GRUB, the boot loader. Kconfig: the build
options of the kernel. Aquamarine: the library through which Hyprland drives the cards.

The reading of the area: the "Graphics & NVIDIA" and the CPU power lines of "Specs", and
the "Profiles" of the README, a sibling heading (`README.md:49,115`), for their CPU and
GPU part. G1 to G3 are drivers, kept as the base of the rest. `NVreg_UsePageAttributeTable`,
throughput, is out; `NVreg_EnablePCIeGen3`, link speed, is in.

| # | Spec | State | Evidence | Sure |
| --- | --- | --- | --- | --- |
| G1 | README "Base Driver" | done, NVIDIA Turing or newer; older on `nouveau` (the user decided) | `modules/graphics/nvidia.nix:12,23` | verified |
| G2 | README "Open-Source Modules" | done | `nvidia.nix:15` | verified |
| G3 | README "Intel Hardware Acceleration" | done | `modules/graphics/acceleration.nix:27` | verified |
| G4 | README "Power Management Disabled ... prevent GPU wake-up latency" | partial, intent unmet: both options false by default (`nixos/modules/hardware/video/nvidia.nix:166,171` of nixpkgs); keeping video memory needs neither with the open modules (driver README 620.85.02, chapter 20); notebooks from GA102 on have fine-grained RTD3 by default (`0x03`, chapter 21; `dynamic-power.c:780-796`) | sources | verified |
| G5 | README "`NVreg_EnablePCIeGen3=1`" | missing, without effect: Kepler Quadro, Tesla, NVS, "completely unsupported" (`kernel-open/nvidia/nv-reg.h:301-320` at 620.85.02) | source | verified; no effect inferred |
| G6 | README "`intel_pstate=active` ... C-States" | partial: the default with HWP (`intel_pstate.rst:68` of Linux 6.18.68, vader's kernel by `nix eval`); without HWP `passive` is the default, and the parameter would switch it (lines 195-199); it drives P-states (lines 14-20). AMD: `amd-pstate` active by the Kconfig default 3 (`Kconfig.x86:56-68`) | sources | verified |
| G7 | README "Profiles", three specialisations | missing, done another way: two TLP profiles at runtime, chosen by the charger with a battery (the user decided) | `modules/power/profiles.nix:16-27` | verified |
| G8 | README "Study ... maximum battery saving" | partial: `power-saver` is the nearest; no tweak named; gain never measured | `profiles.nix:23-27`; `power.md` | verified |
| G9 | owner "PRIME" | missing, by a choice of the user (the system chooses). In nixpkgs offload, sync and reverse sync write the X server (`nvidia.nix:696-780`), off here (`services.xserver.enable` is `false` for vader) | sources, `nix eval` | verified |
| G10 | owner "turning the discrete card off" | partial: by default on notebooks from GA102 on; off on older chips and on desktops (chapter 21; `dynamic-power.c:780-796`), which also asks ACPI `_PR3` and Coffee Lake or newer. An AMD dGPU turns off by default (`runpm` -1, `amdgpu_drv.c:402-409` of 6.18.68) | sources | verified |
| G11 | owner "Dynamic Boost" | partial: on with a battery and a recent NVIDIA (`nvidia.nix:14`); likely inert: in a VM it asked for MSR, closed (`modules/power/profiles.nix:11`), though chapter 22 lists only sysfs files; it may keep the card on (`graphics.md`) | code, docs | code verified; inert inferred |
| G12 | owner "power profiles with `battery`" | done for CPU and firmware; no card: TLP 1.10.2 has `INTEL_GPU_POWER_PROFILE` (`xe`), `INTEL_GPU_*_FREQ` (no default), `RADEON_DPM_PERF_LEVEL`, `AMDGPU_ABM_LEVEL` (`tlp.conf.in:373-417`), none set | `profiles.nix` | verified |
| G13 | owner "profiles that tie CPU and GPU" | missing; on some laptops the firmware platform profile, already switched (`profiles.nix:26-27`), holds GPU limits too | code; Linux `lenovo-wmi-other.rst` | inferred per laptop |
| G14 | owner, the card off in suspend | missing: `NVreg_EnableS0ixPowerManagement` off by default (chapter 20; `nv-reg.h:607-625`); it needs firmware S0 idle, s2idle selected, video memory self-refresh and RTD3 | sources | verified |

Out of the area, for the plan of the kernel or later: the CachyOS kernel, `ananicy-cpp`,
the kernel of each profile, the beta driver (`beta` 595.45.04 is older than `production`
620.85.02, `pkgs/os-specific/linux/nvidia-x11/default.nix:41-60`), `NVreg_UsePageAttributeTable`,
the microcode, direct scanout, the buttons of the status bar.

## Conflicts

Each is argued whole, drivers, options, rejected, risks and confirmation, in its ADR.

1. **The NVIDIA card: README against owner** (G4, G10). Options: the driver default
   (off only from GA102); `finegrained` of nixpkgs with offload and no offload command,
   before GA102 or on every notebook with two cards; `0x02` in `hardware.nvidia.moduleParams`
   with the four rules, by hand; `0x00`, the README's intent (never off, no source of the
   latency); `0x01` (likely never off under Hyprland, which opens every KMS card,
   `DRM.cpp:122-200` of Aquamarine 0.16.0). Recommendation, after two premises were
   corrected (offload adds no way to choose the card, A1; the line of GA102 falls at the
   device ID `0x2200`, B1): `finegrained`, with offload and no command, on notebooks with
   two cards before GA102. The owner chose it. ADR 0004.
2. **Specialisation against runtime profiles** (G7). A specialisation is a whole system,
   an entry in GRUB for every generation kept, switched by a reboot or by `root` until the
   reboot; without the kernel the README names no difference between Gaming and
   Performance; two profiles, no `balanced` (the user decided). Recommendation: the two
   TLP profiles with the cards; the three and any specialisation with the plan of the
   kernel. ADR 0005.
3. **Dynamic Boost against the closed MSR** (G11). Options: open MSR (a privilege for an
   unconfirmed need), remove it (loses the user's choice), keep it. Recommendation, after
   the owner ruled out real hardware: remove it. The owner kept it. ADR 0006.
4. **Two README tweaks without a source** (G5, G6), against principle 18: no measure, no
   source of a benefit. Recommendation: leave both out; the owner corrects the README.
   ADR 0007.

## Dependencies

- 1 needs nothing. 2 needs ADR 0004. 3 needs 2 on notebooks before GA102 (RTD3 is a
  condition of S0ix), and firmware facts the facter report does not carry (inferred).
- Dynamic Boost, on by ADR 0006, may undo 2 and 3: it may keep the card on.
- Later: the three named profiles and any specialisation need the plan of the kernel;
  the buttons of the status bar need the profiles.

## Plan

1. **The graphics cards follow the two profiles.** In `performance` and `power-saver`:
   `INTEL_GPU_POWER_PROFILE` for `xe`, `RADEON_DPM_PERF_LEVEL` for `amdgpu`;
   `AMDGPU_ABM_LEVEL` trades colour for power, so the design asks the owner. The `i915`
   frequencies are left out: absolute MHz with no default, valid only inside each card's
   range (`tlp.conf.in:382-397`; principles 3, 11). TLP sets every card of a driver,
   discrete AMD and Intel ones too (`func.d/45-tlp-func-gpu` of 1.10.2). Under
   `TLP_DISABLE_DEFAULTS=1` only what is written applies, its driver denylists included
   (`tlp-readconfs.in:38-39,207-211`). Where it lives, power or graphics, is for the design
   (principle 1). Each value names its source. It adds the VM test of the power slice
   with a battery, in `task test:slice`, the job `slices` of CI (ADR 0008). Door: two-way.
   `/progetta`, normal. Independent of 2.
2. **The NVIDIA card off on notebooks before GA102** (ADR 0004): `finegrained` with
   `prime.offload.enable` and no `enableOffloadCmd`, on a battery with exactly two cards,
   one Intel or AMD and one NVIDIA from `0x1E02` to below `0x2200`; the bus IDs from
   `sysfs_bus_id` of the report; unit tests on the reports of the slice, the cases left
   out included. Risks: a firmware without `_PR3` falls back to no RTD3 with a notice;
   Dynamic Boost or Hyprland may keep the card on (`AQ_DRM_DEVICES`, `docs/env.md:7`).
   Door: two-way. `/progetta`, normal. Independent of 1.
3. **The NVIDIA card off in s2idle** (S0ix): only where its four conditions hold. s2idle as
   the default sleep needs `mem_sleep_default=s2idle` on the kernel command line
   (chapter 20): if the design needs it, this increment joins the plan of the kernel.
   vader hibernates, which S0ix does not cover. Door: two-way. `/progetta`, normal.
   Waits for 2.
4. Later, with the plan of the kernel: the three named profiles, their kernels, any
   specialisation.

Not planned: the card held awake in `performance`, with no measure possible (no benchmark
of power or graphics, the user decided, `claude_docs/code/benchmarks.md:41`) and no
source of the wake-up latency (principle 18); a change to Dynamic Boost (ADR 0006); the
two README tweaks (ADR 0007); a step on real hardware (the owner).

Each increment is checked by unit tests; the power slice also by its VM test with a
battery, from increment 1; the NVIDIA card by unit tests only, since no VM of CI holds
one (ADR 0008). None shows an effect on power: each is marked not measured, with its
source (principle 18).

### The order, argued

- Drivers: 1. dependencies; 2. value over effort and risk; 3. present use (principle 10),
  under "every hardware" (the user decided, `graphics.md`); 4. what unit tests and the VMs
  of CI can check (principles 4, 18).

| Order | Dependencies | Value over effort | Present use | Checkable in CI |
| --- | --- | --- | --- | --- |
| 1, 2, 3 | held: 3 after 2 | 1 reaches every laptop with `xe` or `amdgpu`, enumerated values, a TLP pattern in place; 2 only notebooks with two cards before GA102 | under "every hardware" | settings and units |
| 2, 1, 3 | held | the narrower first | the same | the same |
| Real hardware first, then only what it needs | held | highest, once a machine exists | strictest | adds what CI cannot |

- Why it wins: on value over effort, by reach (every `xe` or `amdgpu` laptop against
  notebooks before GA102, inferred from chapter 21's defaults). It loses on present use against the
  third; accepted, the owner chose it.
- Rejected: 2, 1, 3 loses on value over effort; it would win on a notebook before GA102. Real
  hardware first loses on the owner's answer; it would win with a machine and tests on it
  allowed.
- Risks: no effect is seen in CI; mitigation: each value names its source; proof: none,
  a hope until a machine runs it.
- Confirmation: none, an order.
- Critique: the critic's runner-up was the third; the owner first chose it, then ruled out
  real hardware.
- Independent: 1 and 2. In sequence: 3 after 2.

## To decide

| # | Question | Recommendation | The owner's answer, 2026-12-18 |
| --- | --- | --- | --- |
| 1 | The NVIDIA card: off on Turing notebooks too, the driver default, the README's `0x00`, or nixpkgs' offload? Asked again once A1 showed offload adds no way to choose the card: how? Asked a third time once B1 showed the line of GA102 at `0x2200`: where? | first `0x02` and the udev rules without offload, on a false premise; then `finegrained`; then before GA102 only | first "Spenta anche sui Turing", then "Opzione nixpkgs finegrained", then "Solo prima di GA102": ADR 0004 |
| 2 | The profiles: the two with the cards, three specialisations now, or three TLP profiles now? | the two with the cards; the three with the plan of the kernel | "Due profili + GPU": ADR 0005 |
| 3 | Dynamic Boost against the closed MSR: decide on real hardware, open MSR, remove it? Asked again once real hardware was ruled out: remove it, open MSR, leave it? | decide on real hardware; then, without it, remove it | first "Decidi sul portatile vero", then "Lascia com'è": ADR 0006 |
| 4 | `intel_pstate=active` and `NVreg_EnablePCIeGen3=1`: out, as written, or through TLP? | out; the owner corrects the README | "Lasciale fuori": ADR 0007 |
| 5 | The order: real hardware first, or everything now? | real hardware first; then, without it, everything now verified in VMs | first "Prima l'hardware vero", then, in the owner's words, "perche provare in hardware vero? no quello no": "Sì, tutto ora in VM": ADR 0008 |

The proposal, by the lesson of `A9`: a `held:` on `CLAUDE.md` for a decision left without
its ADR, a class that `claude_docs/reports/reviews/2026-12-18-changes.md` (row 3) already
holds, so it asks the next rung; a case of `claude_docs/evals/` cannot be seeded, since
the evaluations hold only `/revisiona`. Proposed, in `.claude/skills/staff-pianifica/SKILL.md`,
"Report", after "only an unanswered one holds the work back.": "An answer that chooses
among real alternatives gets its ADR in the same turn, before the next question; the
critic of the ADRs reads it." The owner's answer: "Aggiungila"; written.

## Independent critique

- Level: normal, because the order of a plan decides what the owner builds next, and each
  increment gets its own design and level (the rule of `/staff-pianifica`).
- Critic: `.claude/agents/critic.md`.
- Count: 14 findings: 14 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 194134 tokens, 14 minutes.
- Count A: 17 findings: 17 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 210185 tokens, 16 minutes.
- Count B: 9 findings: 9 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 198586 tokens, 16 minutes.
- The first critic read the draft of the plan; A, the ADRs 0004 to 0007 and their docs;
  B, the ADR 0004 rewritten, the ADR 0008 and the docs. Three subagents, the most a run
  may launch.

### Brief

```text
You are the independent critic of a planning run of the skill `/staff-pianifica` in the repository at `/home/andreaaazo/Dev/monad/monados` (paths below are from there).

## The work

The draft of a plan, whole: `/tmp/claude-1000/s/070634747764/scratchpad/plan-draft.md` (outside the working tree). Its sections "To decide" and "Independent critique" are not written yet.

The request, as the owner gave it, in Italian: `"Operating System > Specs" del README, solo la gestione dell'energia: GPU integrata e discreta (PRIME, spegnimento della discreta, Dynamic Boost), profili di energia con battery, e profili che legano CPU e GPU. Escluso tutto ciò che riguarda kernel e scheduler, che si pianifica dopo`. In English: the "Operating System > Specs" section of the README, power management only: integrated and discrete GPU (PRIME, turning the discrete GPU off, Dynamic Boost), power profiles with `battery`, and profiles that tie CPU and GPU together; everything about the kernel and the scheduler is excluded and planned later.

## The bar, read each whole before you judge

1. `CLAUDE.md`
2. `README.md` (the design characteristics and the specs)
3. `claude_docs/principles.md`
4. `claude_docs/decisions/README.md` and the ADRs it lists
5. `.claude/skills/revisiona/checklist.md`
6. `claude_docs/sources.md`, for how a source must be read
7. The skill itself: `.claude/skills/staff-pianifica/SKILL.md`
8. The docs of the paths the area touches: `claude_docs/code/modules/graphics.md`, `claude_docs/code/modules/power.md`, `claude_docs/code/modules/desktop.md`, `claude_docs/code/hosts.md`, `claude_docs/code/modules.md`, `claude_docs/code/tests.md`, `claude_docs/code/benchmarks.md`, `claude_docs/critique.md`.

The pinned sources: nixpkgs is at `/nix/store/5q9z4gxizaxcifgzyvg7nzccqi2chxm5-source` (rev `23bf3288d87fd6d46b0f2ef6e7050b770839f5d6`, from `flake.lock`). Other sources at their forge with `gh api` at the tag the draft names; the NVIDIA driver README at `https://download.nvidia.com/XFree86/Linux-x86_64/620.85.02/README/` with `curl` (the page itself, never a summary). Copies already fetched, if you want them, are in `/tmp/claude-1000/s/070634747764/scratchpad/` (`nv/*.txt`, `tlp.conf.in`, `tlp-defaults.conf`, `intel_pstate.rst`, `amd-pstate.rst`, `nv-reg.h`, `DRM.cpp`); verify any claim you rely on at its origin.

## The question

Find what is wrong. Each finding with evidence anyone can rerun. Beside the bar: does the plan read the `README.md` and the request as they are, no less and no more (a spec of the area left out, a spec counted that is outside it, a claim of done, partial or missing that its evidence does not support, a source misread), and does its order hold (dependencies, value over effort and risk, the one-way doors, what must be measured by principle 18)? Steelman the order it did not choose.

By words: no `WebFetch`, no long test (no `task test`, no `task bench`, no VM), nothing written in the working tree of the repo; use only read commands and short trials in a scratch copy outside it.

Return in the shape your definition gives.
```

### Reply

- Given: the whole draft at `/tmp/claude-1000/s/070634747764/scratchpad/plan-draft.md` (its "To decide" and "Independent critique" sections are not written yet), the request in Italian and in English, the bar files, and the pinned sources. Not given: any verdict or confidence from the author. The brief had none, so there was nothing to ignore. I read the coordinator background only as context.
- Tools: Read, Bash, WebSearch (not used), Yield, SubagentHandback. All forge reads used `gh api` at the tag the draft names, and the NVIDIA README used `curl` at 620.85.02. The scratch copies matched their origin byte for byte. My copies and the one trial (an evaluation of a tar copy of the repo) are in `/tmp/claude-1000/s/070634747764/scratchpad/critic/`. Nothing was written in the working tree.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **Conflict 1 leaves out the options that settle it.** It weighs turning the dGPU off at runtime only through nixpkgs `finegrained` + `prime.offload` + bus IDs. It leaves out two options. (i) `NVreg_DynamicPowerManagement=0x01`, the coarse-grained mode the draft's own Terms define: the card turns off only when no program uses the driver, so it never has to wake up in the middle of a use. That meets both the README's intent and the owner's request. (ii) 0x02 or 0x01 through the native option `hardware.nvidia.moduleParams`, with `power/control=auto` set by the udev rule of chapter 21 "Automated Setup", or by TLP `RUNTIME_PM_ENABLE` with the address from the facter report. This route needs no offload, so the user's decision on offload stands (precedence rule 1). As written, option (b) and increment 2 only add X server sections and bus IDs that nothing reads, because the X server is off here. Deriving and unit-testing them breaks principle 10. | important | Pinned nixpkgs `nixos/modules/hardware/video/nvidia.nix`: `moduleParams` at 464-475. `offloadCfg.enable` is used only at 602-640 (assertions), 702-750 (`services.xserver.drivers`/`serverLayoutSection`) and 877-880 (`nvidia-drm.modeset/fbdev`). `modesetting.enable` already defaults to true from driver 535 (196-211). `grep -rn xserver --include='*.nix'` in the repo finds only `videoDrivers`, `xkb.layout` and `runXdgAutostartIfNone`. `nix eval path:<scratch copy>#nixosConfigurations.vader.config.services.xserver.enable` returns `false`. Chapter 21 (dynamicpowermanagement.html, 620.85.02) gives the 0x01 text and the udev rules. TLP 1.10.2 `tlp.conf.in` documents `RUNTIME_PM_ENABLE`. `claude_docs/code/modules/graphics.md` says on `prime.offload`: "Without it the system chooses (the user decided)". | verified (options and code); inferred (that 0x01 removes the latency the README means; no figure exists) | A source showing that RTD3 under Wayland needs nixpkgs' offload for more than its assertion. Note that chapter 21's condition for powering video memory off, "configured in PRIME render offload mode", points to chapter 34, which covers X only. Offload's X config does not meet that condition under Hyprland either. |
| 2 | **Increment 3 waits for a measure that nothing scheduled before it can produce.** Increment 3 runs "only with a measure of the wake-up latency". The draft itself says CI cannot measure it. The user decided there is no benchmark on a real computer, so power and graphics have none, and the benchmark that principle 18's first rule asks for cannot exist. The real machine is increment 5, which comes after 3 and 4. Increments 4 and 5 both claim the Dynamic Boost check on the real laptop. Increment 5 says both "before the first real machine" and "Waits for the machine". The skill that measures is `/perf-analizza`; a PRR reviews readiness. Principle 18's second rule would accept a source instead of a measure, and chapter 21 gives one in words (RTD3 entry and exit latency). So the gate is either unreachable, as a benchmark, or already met, as a source. Yet the Summary lists 3 among the first three increments. | important | Draft lines 107-111, 128-140, 158-159. `claude_docs/code/benchmarks.md`: "No benchmark needs a real computer, since CI cannot run it, so power and graphics have none (the user decided)". `claude_docs/principles.md` §18. `claude_docs/skills.md:31`. | verified | A step placed before 3 that produces the measure, or a reading of principle 18 that needs a figure even where the user decided there is no benchmark. |
| 3 | **The Dependencies give a wrong reason for 4 after 3 and miss the real coupling, between 2 and Dynamic Boost.** The draft puts 4 after 3 "since both touch the CPU frequency". Increment 3 keeps the dGPU awake or lets it sleep; it does not touch the CPU frequency. The open point the draft missed: `nvidia-powerd` may keep the card out of `D3cold`, and Dynamic Boost is already on for every battery + recent NVIDIA. Increment 2's effect cannot be confirmed while 4 is open, and "Independent: 1 and 2. In sequence: 3, 4, 5" hides this. | important | Draft lines 109 and 156. `claude_docs/code/modules/graphics.md`, Open points: "whether the card still turns off ... Some users had to turn the service off (forum of NVIDIA, driver 550)". `modules/graphics/nvidia.nix:12,14`. | verified (the docs); inferred (the effect on 620.85.02) | A source showing that `nvidia-powerd` does not hold an idle card in D0 on 620.85.02. |
| 4 | **G6 "done by default" and the Summary's "two README tweaks that do nothing on the pinned stack" are false for Intel CPUs without HWP** (Sandy Bridge to Broadwell). On those CPUs the default mode is passive, and `intel_pstate=active` switches them to "Active Mode Without HWP". The power slice supports those CPUs. Conflict 5's recommendation (b), and the "still a no-op" of its option (c), rest on a premise that holds only for CPUs with HWP. The real state is partial, and the change has an effect nobody has measured. | important | `gregkh/linux` v6.18.68, `Documentation/admin-guide/pm/intel_pstate.rst:144-150` and `195-199` ("Passive Mode: This is the default operation mode of intel_pstate for processors without ... HWP"). `claude_docs/code/modules/power.md`: "EPP, or EPB on an older Intel". | verified | A decision of the user that limits the power slice to CPUs with HWP. |
| 5 | **Increment 1 does need something, and is not "an existing pattern" that reaches every laptop with an iGPU.** On `i915`, the Intel driver before xe, TLP's only knobs are absolute MHz caps with no default. A value is valid only inside each GPU's own range, and a wrong one is reported only at runtime (principle 11). So i915 needs a per-machine value: either a new field of the host contract with no obvious default (principle 3), or a derivation from a fact the facter report does not carry. The draft itself says "its values follow the answer to conflict 3". It names no source for the effect of any value (principle 18). Only xe's `power_profile` and amdgpu's DPM and ABM levels are simple enumerations. | important | TLP 1.10.2 `tlp.conf.in:382-397` ("Default: <none>"). `func.d/45-tlp-func-gpu:137-193`: "frequency invalid or out of range (see 'tlp-stat -g')". Draft lines 104, 116-120, 147-149. | verified | A fact in the facter report that gives each Intel GPU's frequency range, or an i915 value that is valid on every GPU. |
| 6 | **The conflicts are not argued as the skill requires.** The skill asks for the shape of "An argued choice": drivers, a matrix with evidence, why the choice wins, each rejected option with the driver it loses on, risks with their tests, and a confirmation. Conflict 3 recommends (c) with no reason at all. Conflict 1 does not say what (a) and (c) lose on. No conflict has a matrix, risks or a confirmation. | important | `.claude/skills/staff-pianifica/SKILL.md`, Phase 4. `claude_docs/README.md:58-71`. Draft, Conflicts 1-5. | verified | The final report written in that shape. |
| 7 | **S0ix is missing from the gap.** Chapter 20, which the draft cites, documents `NVreg_EnableS0ixPowerManagement`, disabled by default. It is the mechanism that turns the dGPU off during s2idle suspend, it needs RTD3 support, and so it depends on increment 2. "Turning the discrete GPU off" on a battery laptop covers suspend too. Increment 5 only says "suspend and hibernation with NVIDIA". | important | powermanagement.html (620.85.02): "S0ix is disabled by default". `kernel-open/nvidia/nv-reg.h:607-625` at 620.85.02: "0: Disable S0ix based power management (default)". | verified (the knob and its default); inferred (the battery cost without it) | The owner reading the request as idle only, or a source showing that the dGPU reaches D3cold in s2idle without it. |
| 8 | **The draft reads the area differently from the request without saying so.** README "Profiles" is a sibling heading of "Specs", not under it, and its profiles are defined by their kernels, which are excluded. G6 is a "Kernel Params" line under "Kernel & CPU". G1-G3 are drivers, not power. G5 ("forces max PCIe bus speed") is kept, while `NVreg_UsePageAttributeTable`, on the same README line, is dropped as "throughput, not power". | minor | `README.md:49` (`##### Specs`), `:115` (`##### Profiles`), `:58-64`, `:77-78`. | verified | The owner confirming each reading. |
| 9 | **The draft treats the dGPU as NVIDIA only.** The graphics slice also supports AMD dGPUs and old NVIDIA cards on nouveau (the user decided: every hardware). amdgpu turns an idle dGPU off by default, and the gap should say so. TLP's GPU knobs act on every card of their driver, so increment 1 also sets discrete AMD and Intel cards, not only "the iGPU". | minor | `drivers/gpu/drm/amd/amdgpu/amdgpu_drv.c:165,402-409` at v6.18.68 ("The default is -1 (auto enable)"). TLP 1.10.2 `func.d/45-tlp-func-gpu:95,163,275,350` (loops over every `/sys/class/drm/card?`). | verified | None. |
| 10 | **G13 "missing" and increment 3's "no native knob" do not weigh the firmware platform profile, which the slice already switches.** On some laptops the firmware keeps CPU and GPU power limits per platform profile. | minor | `modules/power/profiles.nix:26-27`. `Documentation/wmi/devices/lenovo-wmi-other.rst:20-27,38-40` at v6.18.68. | inferred for any given laptop | A laptop whose platform profile leaves the GPU limits as they are. |
| 11 | **Two TLP premises do not hold under `TLP_DISABLE_DEFAULTS = 1`.** (a) The driver denylist "nvidia among them" is itself a default, and it is skipped when defaults are off. `RUNTIME_PM_ON_*` would therefore act on the NVIDIA card here too, and on amdgpu, mei_me and xhci_hcd. The conclusion, no knob for the dGPU alone, still stands. (b) G12 says the setting "leaves off" `INTEL_GPU_MIN/MAX/BOOST_FREQ`, which have no default to leave off. | minor | TLP 1.10.2 `tlp-readconfs.in:38-39,93-96,207-211`. `func.d/05-tlp-func-pm:57-61`. `tlp.conf.in:386`. | verified | None. |
| 12 | **Increment 2 is gated only on "Turing notebook".** Chapter 21 also requires ACPI `_PR0`/`_PR3` and an Intel Coffee Lake or newer chipset. On an unsupported platform the setting does nothing without a word (principle 11), and no fact of the report is named to gate it or flag it. | minor | Chapter 21, "Supported Configurations". | verified | A fact of the report that is shown to cover those conditions. |
| 13 | **Conflict 2 understates what a specialisation adds to GRUB.** It adds an entry for every generation kept, not only the current one: older generations each get a submenu. "Lost at the reboot" is not in `specialisation.nix:49-53`; it follows from `test`. | minor | Pinned nixpkgs `install-grub.pl:524-560` (`addGeneration`). | verified | None. |
| 14 | **The form breaks the skill's rules in several places.** The Summary is 8 lines, against five at most. The Summary says "every hybrid notebook" where increment 2 says "Turing notebooks". KMS, DPM, ABM, Aquamarine, Kconfig and GRUB are not defined. The Sources have no dates. The five conflicts already fill "To decide", which allows at most five, so any finding left to decide forces a merge. | minor | `awk` count of the Summary returns 8. Draft lines 33, 121, 124, 117, 172. SKILL.md, Report. | verified | None. |

- **Runner-up order: evidence first.** Increment 1 and the decisions, then the real laptop (its report, the journal of `nvidia-powerd`, `D3cold`), then Dynamic Boost (4), then 2 and 3 only for the hardware that laptop has.
  - **The case for it:**
    - No host has a battery or an NVIDIA card today. vader is a VM report with battery false (`claude_docs/code/hosts.md:78-88`).
    - The class of hardware decides whether 2-4 exist at all. An Ampere or newer laptop makes 2 moot, since the driver already does it. A desktop makes 1-4 moot, since it is always on `performance`. A chipset older than Comet Lake or Renoir, or firmware without support, makes 4 moot (chapter 22).
    - Principle 10 forbids settings with no present use, and the draft itself calls 2's value narrow.
    - Dynamic Boost is the only part already running with documented risks: it may be inert, may block `D3cold`, and may cause stutter. Settling it first protects 2's effect (finding 3).
    - 3 needs a measure that only the real machine can give (finding 2).
  - **Where it loses:** no machine exists yet, so 2-4 could stall with no end date. 2 is cheap and two-way, and would be ready if the laptop turns out to be Turing.
  - **Verdict:** for increment 2 it holds at least as well as the draft's order under principle 10. The owner should choose.
- **Right as it is:**
  - G4 and G10: the driver default 0x03 is fine-grained on Ampere or newer notebooks and off on pre-Ampere notebooks and on desktops (chapter 21). With the open modules, keeping video memory is "handled automatically" (chapter 20). Both read at origin, and the nv-reg.h defaults agree: `PreserveVideoMemoryAllocations=2` (auto), `UseKernelSuspendNotifiers=1`.
  - Conflict 1 is a real conflict between the README's intent and the request.
  - G5 reads `nv-reg.h:300-320` at 620.85.02 correctly.
  - G9: the nixpkgs assertions (`finegrained` requires offload at 639; bus IDs at 606-608) and sync and reverse sync writing the X server (700-770) are verified.
  - G11: chapter 22 lists no MSR among its requirements and says it writes `scaling_max_freq`.
  - G12: the TLP knobs and line numbers are right, and xe's `power_profile` exists in Linux 6.18.68 (`xe_gt_freq.c:230`).
  - Kernel 6.18.68 is `linux_default` in the pinned nixpkgs (`linux-kernels.nix:696`, `kernels-org.json:22-25`). The beta driver, 595.45.04, is older than production, 620.85.02. amd-pstate defaults to mode 3, and `common-config.nix` does not change it.
  - Aquamarine 0.16.0: `docs/env.md:7` and `scanGPUs` match the draft.
  - Conflict 2: `extendModules` and the runtime switch by `switch-to-configuration test` are right. `NVreg_DynamicPowerManagement` is the one knob read only when the module loads.
  - The rejection of "2 first" is consistent with its stated reason, that the compositor risk shows only on real hardware.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted | `nvidia.nix:464-475,602-640,702-750,877-880` of the pinned nixpkgs; `nix eval` of `services.xserver.enable` for vader: `false` | held: `claude_docs/principles.md`, principles 8 and 10 |
| 2 | Accepted: the measure gate left the plan | `claude_docs/code/benchmarks.md:41`; principle 18 | held: `claude_docs/code/benchmarks.md` |
| 3 | Accepted: Dynamic Boost is a coupling of 2 | `graphics.md`, "Open points"; `nvidia.nix:14` of the slice | held: `claude_docs/code/modules/graphics.md` |
| 4 | Accepted: G6 partial | `intel_pstate.rst:195-199` at v6.18.68 | held: `claude_docs/code/modules/power.md` |
| 5 | Accepted: the `i915` frequencies left out | `tlp.conf.in:382-397`; `func.d/45-tlp-func-gpu:137-193` of TLP 1.10.2 | held: `claude_docs/principles.md`, principles 3, 11 and 18 |
| 6 | Accepted: each conflict argued in its ADR | `.claude/skills/staff-pianifica/SKILL.md`, phase 4; `claude_docs/README.md`, "An argued choice" | held: `.claude/skills/staff-pianifica/SKILL.md` |
| 7 | Accepted: G14 and increment 3 | chapter 20 of 620.85.02; `nv-reg.h:607-625` | work: a knob of this driver that the docs never named |
| 8 | Accepted: the reading of the area stated | `README.md:49,115` | |
| 9 | Accepted | `amdgpu_drv.c:402-409` at v6.18.68; `func.d/45-tlp-func-gpu` | |
| 10 | Accepted | `profiles.nix:26-27` | |
| 11 | Accepted | `tlp-readconfs.in:38-39,207-211` | |
| 12 | Accepted | chapter 21, "Supported Configurations" | |
| 13 | Accepted | `install-grub.pl:524-560` | |
| 14 | Accepted | the Summary rewritten to five lines; the terms defined; the Sources dated | |

### Rebuttal

None: no finding was rejected.

### Brief A

```text
You are the independent critic of four ADRs written in a run of the skill `/staff-pianifica`, in the repository at `/home/andreaaazo/Dev/monad/monados` (paths below are from there).

## The work

Four new ADRs, uncommitted, and the doc changes that go with them:

- `claude_docs/decisions/0004-the-nvidia-card-turns-off-when-idle-on-every-notebook.md`
- `claude_docs/decisions/0005-the-power-profiles-stay-two-runtime-profiles.md`
- `claude_docs/decisions/0006-dynamic-boost-stays-on-and-the-cpu-registers-stay-closed.md`
- `claude_docs/decisions/0007-two-tweaks-of-the-readme-are-left-out.md`
- Their four lines at the end of `claude_docs/decisions/README.md` (the line of ADR 0003 and its file belong to another session: not part of this work).
- `git diff -- claude_docs/code/modules/graphics.md claude_docs/code/modules/power.md` (from `monados/`).

The ADRs name a plan report, `claude_docs/reports/plans/2026-12-18-power-management.md`, that is not written yet; its draft, before the owner's answers and before the first critic's findings were applied, is `/tmp/claude-1000/s/070634747764/scratchpad/plan-draft.md`. The first critic's findings on that draft are not given to you.

## The request, as the owner gave it

The planning area, in Italian: `"Operating System > Specs" del README, solo la gestione dell'energia: GPU integrata e discreta (PRIME, spegnimento della discreta, Dynamic Boost), profili di energia con battery, e profili che legano CPU e GPU. Escluso tutto ciò che riguarda kernel e scheduler, che si pianifica dopo`.

The owner's answers to the choices put to them, word for word as the options they picked:
1. NVIDIA discrete card: "Spenta anche sui Turing": RTD3 on every Turing or newer notebook with the module parameter and NVIDIA's udev rules, without PRIME offload, so the owner's choice "the system chooses the card" stands; the README line "no wake-up latency" falls.
2. Profiles: "Due profili + GPU": the two TLP profiles stay and take the graphics cards; the three named profiles and any specialisation come with the plan of the kernel.
3. Dynamic Boost: first "decide on the real laptop", then, once the owner ruled out any test on real hardware, "Lascia com'è": on, with the CPU registers closed, the open point kept.
4. The README tweaks `intel_pstate=active` and `NVreg_EnablePCIeGen3=1`: "Lasciale fuori": left out, the owner corrects the README.
5. Order: everything now, verified with unit tests and in the virtual machines of CI; no step on real hardware.

## The bar, read each whole before you judge

`CLAUDE.md`; `claude_docs/principles.md`; `claude_docs/README.md` (above all "An argued choice" and "When to write what"); `claude_docs/templates/adr.md`; `claude_docs/decisions/README.md` and ADRs 0001 and 0002; `.claude/skills/revisiona/checklist.md`; `claude_docs/sources.md`; `claude_docs/critique.md`; the docs `claude_docs/code/modules/graphics.md`, `claude_docs/code/modules/power.md`, `claude_docs/code/benchmarks.md`, `claude_docs/code/tests.md`; and `README.md`.

Pinned sources: nixpkgs at `/nix/store/5q9z4gxizaxcifgzyvg7nzccqi2chxm5-source` (rev `23bf3288d87fd6d46b0f2ef6e7050b770839f5d6`); others at their forge with `gh api` at the tag the ADRs name; the NVIDIA README at `https://download.nvidia.com/XFree86/Linux-x86_64/620.85.02/README/` with `curl`. Fetched copies, to verify at origin before you rely on them, are in `/tmp/claude-1000/s/070634747764/scratchpad/`.

## The question

Find what is wrong. Each finding with evidence anyone can rerun. For each ADR: does it record what the owner decided, no less and no more; is it argued as "An argued choice" asks (options, the driver each loses on, risks with their proof or called a hope, a confirmation that fails when the code leaves it); is every claim sourced and true at the pinned version; does it pass the bar of an ADR at all, or belong in the doc of its path; and do the doc changes say what the ADRs say, and nothing the code does not do today?

By words: no `WebFetch`, no long test (no `task test`, no `task bench`, no VM), nothing written in the working tree; read commands only, and short trials in a scratch copy outside it.

Return in the shape your definition gives.
```

### Reply A

- What I was given: the four uncommitted ADRs 0004 to 0007, their four lines in the register, the diff of `claude_docs/code/modules/graphics.md` and `power.md`, the plan draft at `/tmp/claude-1000/s/070634747764/scratchpad/plan-draft.md`, and the owner's answers. What I was not given: the plan report (it does not exist yet, since `claude_docs/reports/plans/` holds only `.gitkeep`), the first critic's findings, and the VM journal where `nvidia-powerd` asked for MSR. So I could not check what the ADRs say about those three. The brief told me nothing about the author's verdict or how sure the author is.
- Sources: I read nixpkgs `23bf3288` in the store. I fetched TLP 1.10.2, `gregkh/linux` v6.18.68, `NVIDIA/open-gpu-kernel-modules` 620.85.02 and `hyprwm/aquamarine` v0.16.0 myself with `gh api`, into `/tmp/claude-1000/s/070634747764/scratchpad/critic2/src/`. I fetched the NVIDIA README 620.85.02 with `curl`, into `/tmp/claude-1000/s/070634747764/scratchpad/critic2/nv/`. The one trial is `/tmp/claude-1000/s/070634747764/scratchpad/critic2/trial/eval.nix`. Nothing was written in the working tree.
- Tools: Read, Bash, WebSearch (not used), Yield, SubagentHandback.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **ADR 0004 rejects the runner-up for a reason that is false.** It rejects `finegrained` with offload as "broken" against the owner's constraint that the system chooses the card, and the owner's option was framed the same way. At the pinned nixpkgs, `prime.offload.enable` adds no way to choose the card. The `nvidia-offload` script comes only with `enableOffloadCmd`, which defaults to false. With the X server off, offload writes only X sections that nothing reads. Its `nvidia-drm` parameters are already set, because `modesetting.enable` defaults to true from driver 535. So the runner-up loses only on principle 10: dead X sections, and two bus IDs that only an assertion reads. Meanwhile the chosen path rewrites the body of `finegrained` (the parameter and the rules) to avoid its assertion, yet the ADR calls it "native options". Principle 8 asks the ADR to say so and argue it. The decision may still hold, but both its record and the question put to the owner rest on a false premise. | important | `nixos/modules/hardware/video/nvidia.nix:299-306` (`enableOffloadCmd` is an `mkEnableOption`), `:786-795` (the script exists only with it), `:209-210` (modesetting on from 535), `:703-750`, `:876-880`, `:890`, `:913-932`; `services/x11/xserver.nix:833` (`mkIf cfg.enable`). Trial in `/tmp/claude-1000/s/070634747764/scratchpad/critic2/trial`: `nix eval --impure --json` of `eval.nix` with `fine = true` (`finegrained` + `offload.enable` + bus IDs) gives `"assertionsFailed":[],"offloadCmd":false,"params":{"nvidia":{"NVreg_DynamicPowerManagement":"0x02"},"nvidia-drm":{"fbdev":1,"modeset":1}},"pm":true,"xserver":false`; with `fine = false` it gives `"offloadCmd":false,"params":{"nvidia-drm":{"fbdev":1,"modeset":1}},"pm":false` | reproduced | An evaluation where `offload.enable` without `enableOffloadCmd` adds a way to choose the card (a command, an environment variable, a session setting) while `services.xserver.enable = false` |
| 2 | **ADR 0004 sets the parameter on Turing only, which needs a boundary it never names, and it leaves out a simpler option.** Ampere and newer keep the driver default. That goes beyond the owner's option ("on every Turing or newer notebook with the module parameter and NVIDIA's udev rules"). It also needs a line between Turing and Ampere, and the ADR neither names it nor gives a source. Device IDs are not in order across that line: A100 (Ampere, 0x20B0 to 0x20FD) sits below the TU116 notebook parts GTX 1650 (0x2188) and GTX 1660 Ti Max-Q (0x2191). A naive "Ampere = at or above the first Ampere ID" rule would put TU116 notebooks with Ampere, and their card would never turn off. The option missing from the matrix: 0x02 and the rules on every notebook with the NVIDIA driver, using only the existing `hasOnlyRecentNvidia` floor. On GA102 or newer notebooks the driver default already resolves to the same fine-grained mode, and chapter 21 says runtime PM of function 0 is on by default there, so the rules change nothing. What that option would lose: it overrides any better future default on Ampere and newer. That trade-off is not argued. | important | `supportedchips.html` 620.85.02, lines 2395 (A100, 20B0), 2571 (2188), 2581 (2191); `src/nvidia/arch/nvalloc/unix/src/dynamic-power.c:780-793` @620.85.02 (any value other than 3 is honoured; the default becomes FINE when the chip is GA102 or newer on a notebook); chapter 21, "System Settings"; `modules/graphics/report.nix:39,46-47` | verified | A source showing that 0x02 behaves differently from 0x03 on GA102+ notebooks, or a boundary in the ADR that classifies 0x2182 to 0x21D1 as Turing |
| 3 | **"The udev rules of chapter 21" includes three rules that would break HDMI audio.** ADR 0004 and the graphics.md row both point to "Automated Setup", which has seven rules. The first three remove the card's audio, USB xHCI and UCSI functions. NVIDIA says they are "not required from Linux kernel 5.5 and newer", and that the audio rule "will result in audio loss when the audio function is being used to play audio over DP/HDMI". On the pinned 6.18.68 kernel, copying the section as written would silently drop HDMI/DP audio and USB-C on the card. nixpkgs keeps those three behind kernel < 5.5. The ADR should name only the four bind/unbind rules. | important | `dynamicpowermanagement.html` 620.85.02, lines 454 and 531; `nvidia.nix:914` (`versionOlder ... "5.5"`); `pkgs/os-specific/linux/kernel/kernels-org.json:22-23` (6.18.68) | inferred (nothing is built yet) | The ADR or the design naming only the bind/unbind rules |
| 4 | **ADR 0005 says "the graphics cards" join the profiles, but its evidence covers only the integrated cards.** The cited TLP lines are Intel and AMD GPU settings only. TLP's one PCI knob, `RUNTIME_PM`, leaves out the `nvidia` driver by default. The NVIDIA card has one knob (awake or RTD3), ADR 0004 fixes it in both profiles, and keeping the card awake in `performance` is exactly the 0x00 behaviour ADR 0004 rejects. So for the NVIDIA card, "present use: yes" and "every knob moves at runtime" have no mechanism behind them. The ADR must say whether the NVIDIA card is in the profiles, and how. It also never weighs Dynamic Boost, the one CPU-GPU link that exists today, although the owner's area includes "profiles that tie CPU and GPU". | important | `tlp.conf.in` @1.10.2, lines 372-417 and 474-476 (`Default: "amdgpu mei_me nouveau nvidia xhci_hcd"`); ADR 0004, Rejected row for `0x00` | verified | A TLP 1.10.2 setting that acts on the NVIDIA card alone, or the ADR saying "integrated cards only" |
| 5 | **ADR 0006 drops a risk the draft had named.** Chapter 22 says Dynamic Boost "requests the CPUFreq Governor to set the CPU frequency by updating … scaling_max_freq", and that it is active "by AC or running on battery". That makes it a second writer of CPU limits next to TLP's profiles (turbo off on battery). The draft named this conflict (conflict 4). The ADR has no risk row for it, no mitigation, and does not call it a hope. Chapter 22 also lists hardware requirements: Intel Comet Lake or newer, AMD Renoir or newer, and SBIOS support. That is a second, sourced reason the service may do nothing, and the code ignores it: it turns Dynamic Boost on for any Turing or newer card with a battery. | important | `dynamicboost.html` 620.85.02, lines 80, 85, 128; `/tmp/claude-1000/s/070634747764/scratchpad/plan-draft.md:90-95`; `modules/graphics/nvidia.nix:14` | verified (the text); the interaction is inferred | A source showing that `nvidia-powerd` writing `scaling_max_freq` and TLP's turbo/EPP settings do not interact |
| 6 | **ADR 0005's Confirmation names tests that do not exist.** It says "the unit tests of the power slice, which check the settings of each profile". The slice has three tests: `TLP_AUTO_SWITCH` with and without a battery, and the closed registers. `claude_docs/code/tests.md` forbids testing "a setting repeated word for word". Adding a `specialisation`, a third profile or `balanced` would fail no test. | important | `modules/power/tests.nix:13-26`; `claude_docs/code/tests.md:74-76` | verified | A test that fails when a specialisation or a third TLP profile is added |
| 7 | **power.md describes something the code does not do.** The new Rejected row says "The two profiles take the graphics cards", in the present tense. `profiles.nix` sets no GPU value. A doc of a path holds what the code does today. graphics.md marks its own row "chosen, not built yet"; power.md does not. The `Details:` lines of ADRs 0004 and 0005 point to docs that do not hold those details yet. | important | `claude_docs/code/modules/power.md:72`; `modules/power/profiles.nix:16-27`; `claude_docs/README.md:16,27` | verified | A GPU setting in `modules/power/` today |
| 8 | **ADR 0004 points to an open point that does not exist.** Its first risk (no ACPI `_PR0`/`_PR3`, or a chipset older than Coffee Lake) is called "an open point of graphics.md". graphics.md has no such open point. It has none for "Hyprland holds the card" either. Two risks that are only hopes are tracked nowhere. | important | `claude_docs/code/modules/graphics.md:82-95`, after the diff | verified | An open point in graphics.md that names `_PR3` or Coffee Lake |
| 9 | **The owner's answer 5 has no ADR.** The owner chose verification in VMs only, with no step on real hardware, from real alternatives (the first answer was "Prima l'hardware vero"). ADR 0006 marks it "(the user decided)" but points to a report that is not written, and a report is a photo that is never rewritten. The risks of ADRs 0004 and 0006 stay hopes because of this choice. The bar says what the user decides on a report goes to the ADRs. | important | `claude_docs/README.md:52-53,78`; ADR 0006, lines 23-24; `git status` shows no such ADR | verified | A rule of the bar that exempts the order of a plan from an ADR |
| 10 | **The owner's request is used as a driver.** ADR 0004's driver 1 is "the owner's request", and its "Card off" column judges by it. The bar says a choice of the user is a constraint, not a driver. ADR 0005 rejects the status quo for "the request", which is not one of its drivers. In its matrix the status quo and the chosen option are identical on every driver, so "wins on every driver; it loses none" proves nothing. The README's "Profiles" spec is in no driver. | minor | `claude_docs/README.md:62-63`; `claude_docs/templates/adr.md:25`; ADR 0005, lines 41-42 and 59 | verified | |
| 11 | **The `0x00` option is mislabelled, and its rejection on principle 18 is weak.** It is called "the README word for word", but the README's words (`enable` and `finegrained` false) are already the status quo: both are `mkEnableOption` with default false. 0x00 is the README's intent. Chapter 21 is a qualitative source for RTD3 latency: it says keeping video memory in self-refresh "allows the GPU to be powered off and reactivated more quickly". The sourced middle option is missing: `NVreg_DynamicPowerManagementVideoMemoryThreshold=0` (card off, video memory kept in self-refresh). graphics.md repeats the label "as the README asks". | minor | `nvidia.nix:166,171`; `README.md:73-74`; `dynamicpowermanagement.html`, line 312 and "Video Memory Utilization Threshold" | verified | |
| 12 | **"Turing notebooks, 2018 to 2019" has no source, and "GTX 16 or RTX 20" is wrong in both directions.** NVIDIA's list puts the MX450 (1F97, 1F98, 1F9C), MX550 (1F9F, 1FA0) and GTX 1650 Ti (1F95) in the Turing range, while the RTX 2050 (25A7) is Ampere. The graphics.md row "a notebook with a GTX 16 or RTX 20" carries the same error. | minor | `supportedchips.html` 620.85.02, lines 2056 and 3261 | verified for the IDs; the launch years (RTX 20 mobile in 2019, MX550 in 2022) are from memory and not verified | A source that dates every Turing notebook part to 2018-2019 |
| 13 | **ADR 0004's risk rows are loose.** "Does nothing, without a word": chapter 21 documents the "Runtime D3 status" entry in `/proc/driver/nvidia/gpus/<id>/power`, and the driver shows "Not Supported" there. Chapter 21 supports RTD3 "from Intel Coffeelake chipset series" and names no AMD platform, so AMD Turing notebooks fall outside the source, and the risk row does not cover them. The mitigation for Hyprland, `AQ_DRM_DEVICES`, is not part of the decision. The "verified" for 0x02 in the Options table holds only "with supported configurations". | minor | chapter 21 "Procfs Interface", HTML line 173; `dynamic-power.c:40-59` | verified | |
| 14 | **The new doc rows lack "(the user decided)".** The rows in graphics.md (`finegrained`, `0x00`, Gen3, the 0x02 row) and in power.md (profiles, `intel_pstate`) do not carry the mark, although ADRs 0004, 0005 and 0007 are "Decided by: user", and the edited Dynamic Boost open point does carry it. | minor | principle 14; `claude_docs/README.md:29`; the diff | verified | |
| 15 | **ADR 0006 leaves out the narrowest way to open the registers.** It describes opening them as "root reads and writes". The narrowest form, `hardware.cpu.x86.msr.settings.allow-writes = "off"` (read only), is not in the matrix. Under driver 1 that is the strongest version of the option it rejects. | minor | `nixos/modules/hardware/cpu/x86-msr.nix:70-77,98` | verified | |
| 16 | **The Critique sections are written before the critique.** They cite "Reply A" and "accepted" verdicts from a report that does not exist. The strongest objection they give is a finding on the draft, not on the ADR. The template asks for the ADR critic's strongest objection, its verdict and its evidence, or `PENDING`. | minor | `claude_docs/templates/adr.md:60-64`; `ls claude_docs/reports/plans/` | verified | |
| 17 | **Small form issues in ADR 0007 and power.md.** In ADR 0007, "since Skylake" is not in the cited file. It writes "Areas:" where the template has "Area:". Gen3 has no "Would win if". Its only Risk row describes the effect of the decision, not a risk. The power.md row also applies "a whole system each, switched by a reboot or by root" to three TLP profiles, where it is true only of specialisations. | minor | `grep -n -i skylake` on `intel_pstate.rst` @v6.18.68 finds nothing; `claude_docs/templates/adr.md:12` | verified | |

- **Runner-up (ADR 0004, `finegrained` with `prime.offload.enable` and no offload command):**
  - It is the framework's own option, the first step of principle 8.
  - nixpkgs keeps the parameter and the rules up to date and puts the harmful removal rules behind kernel < 5.5. The flake lock brings any future change by itself; a hand copy freezes.
  - The trial shows it fails no assertion, adds no command, and changes only the parameter and the rules compared with today. The system still chooses the card.
  - Its real costs: X sections that nothing reads, and two bus IDs that only an assertion reads. The IDs have to be parsed from facter's `sysfs_bus_id` (`0000:01:00.0`) into `PCI:1:0:0`. It would need the same Turing scope.
  - It loses on principle 10, not on the owner's constraint. For ADR 0006, "remove Dynamic Boost" (Claude's recommendation) gains from finding 5: chapter 22 rules out Coffee Lake Intel and pre-Renoir AMD notebooks, and the service is a second writer of CPU limits. The owner chose otherwise, and the ADR records that honestly.
- **Right as it is:**
  - The pinned driver is 620.85.02: `stable` resolves to `production`, and the branch defaults to `stable`.
  - At 620.85.02, chapter 21 is RTD3 and chapter 22 is Dynamic Boost.
  - The default of 0x03 means fine-grained on GA102 or newer notebooks and off elsewhere: `nv-reg.h:662-667`, `dynamic-power.c:788-793`.
  - `finegrained` asserts offload, and offload asserts the bus IDs: `nvidia.nix:606-609,639-640`. `moduleParams` exists at `:464-475`.
  - Setting `videoDrivers` alone leaves the X server off (the trial gives `xserver:false`).
  - Aquamarine 0.16.0 opens every GPU that has kernel modesetting (`DRM.cpp:122-200`), and `AQ_DRM_DEVICES` is at `docs/env.md:7`.
  - `intel_pstate` defaults to active with HWP and passive without it (`intel_pstate.rst:68,198` @v6.18.68), and the pinned kernel is 6.18.68.
  - `EnablePCIeGen3` is for Kepler and "completely unsupported" (`nv-reg.h:301-320`).
  - TLP is 1.10.2 and has `CPU_DRIVER_OPMODE` (lines 139-147).
  - A specialisation is built with `extendModules`, GRUB lists each one under every generation (`install-grub.pl:524-560`), and GRUB is the loader here.
  - ADR 0006 records the owner's final "Lascia com'è" and states its cost; its Confirmation tests exist (`modules/graphics/tests.nix`, `testSharesThePowerWithTheNvidiaCardOfALaptop`; `modules/power/tests.nix:23-26`).
  - ADR 0007 records "Lasciale fuori", and its Confirmation of "none" gives a valid reason.
  - All four pass the bar of an ADR: the owner took each decision from real alternatives. All four are two-way doors. The register lines are added at the end with the right areas.

### Verdicts A

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1 | Accepted; the owner, asked again, chose `finegrained` | `nvidia.nix:209-210,299-306,786-795` | held: `claude_docs/principles.md`, principle 15: a premise put to the owner from inference |
| A2 | Accepted: the ADR named no line and no source; its reading that no line exists was refuted later by `B1` | `supportedchips.html` of 620.85.02 | held: `claude_docs/principles.md`, principle 15 |
| A3 | Accepted | chapter 21, "Automated Setup"; `nvidia.nix:914` | held: `claude_docs/principles.md`, principle 15: the source qualified its own rules |
| A4 | Accepted: ADR 0005 names the Intel and AMD cards only | `tlp.conf.in:372-417,474-476` | held: `.claude/skills/staff-pianifica/SKILL.md`, "Evidence before opinion" |
| A5 | Accepted: two risks added to ADR 0006 | chapter 22 of 620.85.02 | held: `claude_docs/README.md`, "An argued choice", Risks |
| A6 | Accepted: Confirmation of ADR 0005 "none", with its reason | `modules/power/tests.nix:13-26`; `claude_docs/code/tests.md` | held: `claude_docs/templates/adr.md`, Confirmation |
| A7 | Accepted: "chosen, not built yet" | `modules/power/profiles.nix:16-27` | held: `claude_docs/README.md`, "only the facts of today" |
| A8 | Accepted: the open points written in `graphics.md` | `graphics.md`, "Open points", before the fix | held: `claude_docs/principles.md`, principle 15 |
| A9 | Accepted: ADR 0008 written | `claude_docs/README.md`, "When to write what" | held: `CLAUDE.md`, "a decision that passes the bar of an ADR gets its own, in the same turn"; the same class in `claude_docs/reports/reviews/2026-12-18-changes.md`, row 3: the next rung, proposed and written ("To decide") |
| A10 | Accepted | `claude_docs/README.md`, "An argued choice" | |
| A11 | Accepted | `nvidia.nix:166,171`; chapter 21 | |
| A12 | Accepted | `supportedchips.html` | |
| A13 | Accepted | chapter 21, "Procfs Interface" | |
| A14 | Accepted | the diff of the two docs | |
| A15 | Accepted | `x86-msr.nix:70-77,98` | |
| A16 | Accepted: each Critique written after its verdicts | `claude_docs/templates/adr.md` | |
| A17 | Accepted | `grep -i skylake` on `intel_pstate.rst` at v6.18.68: nothing | |

### Rebuttal A

None: no finding was rejected.

### Brief B

```text
You are the independent critic of two ADRs written in a run of the skill `/staff-pianifica`, in the repository at `/home/andreaaazo/Dev/monad/monados` (paths below are from there).

## The work

- `claude_docs/decisions/0004-the-nvidia-card-turns-off-when-idle-on-every-notebook.md` (rewritten after the owner changed the mechanism)
- `claude_docs/decisions/0008-the-power-plan-is-verified-in-virtual-machines-only.md` (new)
- Their lines at the end of `claude_docs/decisions/README.md` (the line of ADR 0003 and its file belong to another session: not part of this work).
- `git diff -- claude_docs/code/modules/graphics.md claude_docs/code/modules/power.md` (from `monados/`): the doc changes that go with ADRs 0004 to 0008.

ADRs 0005, 0006 and 0007 were already attacked by another critic; read them only as context. The plan report the ADRs name, `claude_docs/reports/plans/2026-12-18-power-management.md`, is not written yet: its sections "Plan" and "To decide" will be those of `/tmp/claude-1000/s/070634747764/scratchpad/report-body.md` (a draft, still to be updated to this ADR 0004).

## The request, as the owner gave it

The planning area, in Italian: `"Operating System > Specs" del README, solo la gestione dell'energia: GPU integrata e discreta (PRIME, spegnimento della discreta, Dynamic Boost), profili di energia con battery, e profili che legano CPU e GPU. Escluso tutto ciò che riguarda kernel e scheduler, che si pianifica dopo`.

The owner's answers that these two ADRs record:
- On the NVIDIA card, first: "Spenta anche sui Turing" (RTD3 on every Turing or newer notebook, then described as through the module parameter and NVIDIA's udev rules, "without PRIME offload, so the choice 'the system chooses' stands"). Then the owner was told that this premise was false: offload without the `nvidia-offload` command adds no way to choose the card, and only writes X server sections, off here; and that a Turing-only scope needs a line between Turing and Ampere that the device IDs cannot draw. Asked again "how to turn the card off, on every notebook with a recent NVIDIA card", the owner chose: "Opzione nixpkgs finegrained": the native option (finegrained + offload, no command), nixpkgs keeping the parameter and the udev rules and keeping out the rules that would drop HDMI audio, the bus IDs of both cards derived from the facter report, the X sections inert, notebooks with two cards only.
- On the order and the verification, first "Prima l'hardware vero" (see the area on real hardware first, then build only what it needs); then, in the owner's words, "perche provare in hardware vero? no quello no"; asked again, "Sì, tutto ora in VM": every increment built now, verified with unit tests and in the VMs of CI, each effect on power marked not measured with its source, no step on real hardware.

## The bar, read each whole before you judge

`CLAUDE.md`; `claude_docs/principles.md`; `claude_docs/README.md` (above all "An argued choice" and "When to write what"); `claude_docs/templates/adr.md`; `claude_docs/decisions/README.md` and ADRs 0001 and 0002; `.claude/skills/revisiona/checklist.md`; `claude_docs/sources.md`; `claude_docs/critique.md`; the docs `claude_docs/code/modules/graphics.md`, `claude_docs/code/modules/power.md`, `claude_docs/code/benchmarks.md`, `claude_docs/code/tests.md`, `claude_docs/code/hosts.md`; and `README.md`.

Pinned sources: nixpkgs at `/nix/store/5q9z4gxizaxcifgzyvg7nzccqi2chxm5-source` (rev `23bf3288d87fd6d46b0f2ef6e7050b770839f5d6`); others at their forge with `gh api` at the tag the ADRs name; the NVIDIA README at `https://download.nvidia.com/XFree86/Linux-x86_64/620.85.02/README/` with `curl`. Fetched copies, to verify at origin before you rely on them, are in `/tmp/claude-1000/s/070634747764/scratchpad/` (including `critic2/`).

## The question

Find what is wrong. Each finding with evidence anyone can rerun. For each ADR: does it record what the owner decided, no less and no more; is it argued as "An argued choice" asks; is every claim sourced and true at the pinned version (above all what `finegrained`, offload and the bus IDs do and assert with the X server off, and the derivation of the bus IDs from facter's `sysfs_bus_id`); and do the doc changes say what the ADRs say, and nothing the code does not do today?

By words: no `WebFetch`, no long test (no `task test`, no `task bench`, no VM), nothing written in the working tree; read commands only, and short trials in a scratch copy outside it.

Return in the shape your definition gives.
```

### Reply B

- **What I was given:** ADR 0004 (rewritten) and ADR 0008 (new), their lines in `claude_docs/decisions/README.md`, the diff of `claude_docs/code/modules/graphics.md` and `power.md`, the bar files, and the owner's answers as you relayed them. ADRs 0005 to 0007 and the draft plan `/tmp/claude-1000/s/070634747764/scratchpad/report-body.md` I read only as context.
- **What I was not given:** the plan report, which is not written yet, and any verdict from the author. The brief's account of how the earlier premise was corrected is history, so I judged it as context, not as a conclusion.
- **Tools:** Read, Bash, WebSearch, Yield, SubagentHandback. I used Read and Bash only; no WebSearch, no WebFetch.
- **How I read the sources:** nixpkgs at the pinned store path `5q9z4gxi…` (rev `23bf328`). `NVIDIA/open-gpu-kernel-modules` at tag `620.85.02`, `hyprwm/aquamarine` at `v0.16.0` and `nix-community/nixos-facter` at `v0.4.4`, all with `gh api`. The NVIDIA README 620.85.02 with `curl`. My copies are in `/tmp/claude-1000/s/070634747764/scratchpad/critic3/src/` and `/tmp/claude-1000/s/070634747764/scratchpad/critic3/nv/`.
- **Trials:** evaluations only, in a scratch copy at `/tmp/claude-1000/s/070634747764/scratchpad/critic3/trial/repo`. The test files are `modules/graphics/trial.nix` and `trial2.nix`, wired into that copy's `tests/default.nix`. Rerun from that folder with:
  - `nix --extra-experimental-features 'nix-command flakes' eval --json 'path:.#lib.tests.trial.chosen'`
  - the same with `.trial.noIds`
  - the same with `.trial2`

  `trial2` wrote `.drv` files to the store, as `flake:check` does. Nothing in the working tree was touched.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **ADR 0004 rejects "Turing only" on a false premise, and the owner chose "every notebook" on that premise.** The ADR says device IDs "cannot draw" a line between Turing and Ampere, because A100 (0x20B0) sits below "the TU116 notebook parts (0x2188, 0x2191)". But the line that matters is the driver's own, `chipId >= GA102`, which the ADR's Context cites itself. A100 is GA100, chip 0x170, below GA102 (0x172), so the default leaves it off just like Turing: it is on the correct side. Every NVIDIA ID in [0x1E02, 0x2200) is Turing or GA100, and every ID from 0x2200 on is GA102 or later. So one threshold reproduces the driver's line, and `graphics.md:69` itself writes that scope ("older than GA102"). Also, 0x2188 is the desktop TU116, not a notebook part. This is the second false premise in this decision; its Critique records the first. The true comparison: "Turing only" loses on driver 3 (it copies the driver's chip line as an ID threshold) and wins on driver 4. On a GA102+ notebook with a battery, 0x02 and the udev rules only repeat the default, and the chosen option's driver-4 loss does not list this. The outcome probably stands, but the row and its evidence must change, and the owner should be told. | important | `dynamic-power.c:761,788-796` and `src/common/inc/swref/published/nv_ref.h:176` at `620.85.02`. Notebook detection is chassis 9 or 10, or an ACPI battery: `kernel-open/nvidia/nv.c:6308-6317`, `src/nvidia/arch/nvalloc/unix/src/os.c:3394`. Pinned hwdata 0.413 (`pkgs/by-name/hw/hwdata/package.nix:9`), file `/nix/store/5bdj2aw0il3476cc4x6xldgazbz8r9zx-hwdata-0.413/share/hwdata/pci.ids`: 1e02-1ff9 TU10x/TU11x, 2080-20ff GA100, 2182-21c4 TU116 (2188 included), 2191-2192 TU116M, 2200-222f GA102. `supportedchips.html` of 620.85.02 agrees by name: 0x21D1 GTX 1660 Ti is the last before 0x2203 RTX 3090 Ti. Chapter 21, "System Settings". | verified (chip families taken from the pinned pci.ids names) | a device in the open driver's list below 0x2200 with a chip from GA102 on, or from 0x2200 with a chip before GA102 |
| 2 | **The docs record a decision of the user that the user did not take.** The owner confirmed that "the verification step on the real machine leaves the plan". The docs turn this into "never": `power.md:78` says "none will be (the user decided, ADR 0008)", and `graphics.md:100` says "None of these will be seen on real hardware". ADR 0004's Consequences repeat it ("none is seen on real hardware", line 110). This contradicts ADR 0008's own "Revisit when: A machine with a battery or an NVIDIA card runs monadOS" (lines 79-81). It also contradicts `graphics.md:84`, "Dynamic Boost on the first laptop with NVIDIA, not tested", in the same list. A "(the user decided)" mark binds every later session (`CLAUDE.md`, "Where to look" 3), so a future session would refuse to check the first real laptop. And an open point that "will never" be resolved is not an open point (`claude_docs/README.md`: "deleted once resolved"). | important | the `git diff` of both docs; ADR 0008:79-81; the owner's confirmed question "Il passo di verifica sulla macchina vera esce dal piano. Confermi?" | verified | an answer from the owner that rules out real-hardware checks for good, not only from this plan |
| 3 | **ADR 0008 decides verification "in the virtual machines of CI", but no CI VM reaches this code.** `test:slice` covers only disks and persistence. `test:host` boots only vader, whose report lists one bochs card (1234:1111) and whose host says `battery = false`. Neither power nor graphics has a `vm-test/`. So in CI the NVIDIA module is never on and TLP never switches, and no VM shows "the settings are written, no unit fails" (Options). The ADR names no test and no job; the checklist's "Tests" section asks a CI-only test to be "named as such, with its job". Its Context also says CI VMs have "no battery", yet `power.md:60` records a VM with a battery made for the test. So a power `test:slice` is possible for the battery half. For NVIDIA, a VM without the card fires no bind rule and only adds "no failed unit" to what the unit test already shows. | important | `ls modules/power modules/graphics` (no `vm-test`); `flake-modules/vm-tests.nix:26-28`; `claude_docs/code/tests.md:90`; `hosts/vader/host.nix:9`; graphics cards in vader's `facter.json`: `[('1234','1111')]` | verified | a VM test in `flake-modules/vm-tests.nix`, or a planned increment that adds one, booting a report with an NVIDIA card and `battery = true`, named with its CI job |
| 4 | **The Details doc contradicts ADR 0004's scope.** `graphics.md:69`, which the ADR names as its Details, says `finegrained` is worth it for "a notebook with two cards and an NVIDIA card older than GA102". ADR 0004 turns it on for every notebook with two cards and an NVIDIA card from Turing on, GA102 and later included. A design read from the doc would build the pre-GA102 scope, the very line the ADR says cannot be drawn. | important | `graphics.md:69` against ADR 0004:62-65 | verified | none: both texts are in this diff |
| 5 | **ADR 0004's constraint is wider than its decision, and one rejected option claims a void gain.** The constraint "the card turns off on every notebook the open driver supports" (lines 46-47) is wider than the decision and the owner's answer ("notebooks with two cards only"). The "Ours by hand" row says it also covers "notebooks with the NVIDIA card alone" and "would win if" one had to be covered. Chapter 21 says the GPU "will remain in an active state if it is driving a display", and a lone card in a notebook drives its panel. So that gain is void and its "would win if" can never trigger. | minor | ADR 0004:45-47,55,78; chapter 21 of 620.85.02, option 0x02 ("It is important to note that the NVIDIA GPU will remain in an active state if it is driving a display") | verified | a notebook with only the NVIDIA card that powers it down while its panel is lit |
| 6 | **"Offload writes only sections of the X server (`nvidia.nix:703-750`)" is not true to the letter.** Offload also adds `nvidia-drm.modeset=1` and `fbdev=1` (`nvidia.nix:876-880`). It has no effect here, because `modesetting.enable` defaults to true from driver 535 (`nvidia.nix:210`). | minor | `nvidia.nix:876-880`; trial `chosen`: `modprobe` contains `options nvidia-drm fbdev=1 modeset=1`, `modesetting: true` | reproduced | — |
| 7 | **ADR 0008's argument does not hold up.** "Why it wins" names drivers 1 and 2, but "Real hardware first" keeps every CI check and every source too, so it loses on no driver. Its only loss is the owner's choice. "An argued choice" makes that a constraint, yet the ADR lists only "long tests in CI" as a constraint. The status quo is missing from "Rejected". It differs from the chosen option only by the docs' "none will be", since the Consequences keep the open points open. So the matrix holds one real alternative, not two. | minor | ADR 0008:37-58; `claude_docs/README.md`, "An argued choice" | verified | — |
| 8 | **ADR 0004 overstates how sure it is and misses an existing mitigation.** The chosen option's "Card off" cell says "verified, chapter 21". Yet its Risks call "Hyprland keeps the card on" and "Dynamic Boost keeps it on" hopes, and the same Aquamarine behaviour makes `0x01` only "inferred". Chapter 21 is a source, not a result. The first risk misses the mitigation that does exist: without `_PR3` the driver falls back to "never" by itself and logs a notice, so a platform without RTD3 costs nothing over the status quo. nixpkgs calls the option "experimental power management of PRIME offload", which the ADR does not record. | minor | ADR 0004:54,87-89; `dynamic-power.c:883-905` at 620.85.02; `nvidia.nix:171-174` | verified | — |
| 9 | **The Confirmation leaves out the cases where offload breaks evaluation.** One is a notebook whose report lists the NVIDIA card alone. The other lists Intel, AMD and NVIDIA together; `nvidia.nix:597` refuses both bus IDs. Reproduced: offload without bus IDs fails with "When NVIDIA PRIME is enabled, the GPU bus IDs must be configured." A unit test that these evaluate with `finegrained` off would hold the Decision's "with an Intel or AMD iGPU". "Revisit when" also misses the event that "inert" rests on: the X server being turned on. | minor | trial `noIds`; `nvidia.nix:597,606-609`; ADR 0004:94-96,114-117 | reproduced | — |

**Runner-up: `0x02` in `hardware.nvidia.moduleParams` plus the four bind and unbind rules, written by hand** (the first draft's recommendation). This is the strongest case for it:
- It writes exactly what chapter 21's "Automated Setup" asks for on a kernel from 5.5 on, and nothing else.
- It needs no offload turned on only to pass `finegrained -> offload` (`nvidia.nix:639`). Principle 8 lists "a forced override to silence a conflict" among workarounds.
- It needs no bus IDs that reach nothing built: two different pairs give the same system derivation (trial2).
- It needs no derivation from `sysfs_bus_id` with its own tests, and no telling an APU from a discrete card in the report. Vendor 1002 is both, and `nvidia.nix:597` forbids Intel and AMD bus IDs together.
- It does not lean on an option nixpkgs calls "experimental", whose description points to the wrong chapter (22 instead of 21).
- `moduleParams` and `services.udev.extraRules` are themselves native NixOS options.

Against it: principle 9, since it copies rules that nixpkgs keeps; and the owner chose `finegrained` knowing about the inert X sections and the assertion-only bus IDs.

**Right as it is:**
- `finegrained` sets `0x02` and, on Linux 6.18, only the four bind and unbind rules. The three removal rules apply only below kernel 5.5 (`nvidia.nix:890,913-932`; reproduced).
- `finegrained` requires offload (`nvidia.nix:639`), and offload requires both bus IDs (`606-609`). Reproduced: the assertion message appears without them.
- `services.xserver.enable` is false for an Intel plus Turing notebook config with offload on (reproduced). The X sections are read only under `xserver.nix:833` (`mkIf cfg.enable`), so they are inert.
- A wrong bus ID reaches only the assertion: two different pairs give the same system derivation, `y6y1lm1b…` (reproduced).
- There is no `nvidia-offload` command without `enableOffloadCmd` (`nvidia.nix:299-306,786-795`; reproduced), and evaluation gives no warning (reproduced).
- The driver default is fine-grained only from GA102 on and only on a notebook; desktops get none (`dynamic-power.c:788-796`).
- The chapter 21 facts the ADR cites hold: Coffee Lake, no AMD platform named, the procfs "Runtime D3 status", and the audio loss caused by the removal rule.
- `sysfs_bus_id` is in the report and survives `contracts/host/redact.nix` (vader's report shows `0000:00:01.0`). In nixos-facter v0.4.4 it is `omitempty` (`pkg/hwinfo/hardware.go:465-466`). A missing one leaves the ID empty and fails the nixpkgs assertion at evaluation, which is loud.
- Aquamarine 0.16.0 is the pinned version (`package.nix:26`). Its `DRM.cpp:122-200` opens every KMS device, and `docs/env.md:7` documents `AQ_DRM_DEVICES`.
- The doc lines for ADRs 0006 and 0007 hold: chapter 22's Comet Lake and Renoir requirement, `scaling_max_freq` on mains and battery, no CPU registers listed, and "completely unsupported" at `nv-reg.h:306-320`.
- Apart from findings 2 and 4, the doc changes claim no behaviour the code lacks; each future item is marked "not built yet".
- The register lines of 0004 and 0008 match their titles.
- ADR 0004 records the owner's mechanism exactly: `finegrained` plus offload, no command, nixpkgs's rules, bus IDs from the facter report, X inert, two cards only (except the wider constraint of finding 5).

### Verdicts B

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| B1 | Accepted; the owner, asked again, chose the notebooks before GA102 | `awk` on `pci.ids` of hwdata 0.413: from `0x1E00` to below `0x2200` only TU10x, TU11x, GA100 and `0x200A`, an NPU; from `0x2200` none of them; `dynamic-power.c:788-796` | held: `claude_docs/critique.md`, "nothing a subagent returns is taken on trust": the inference of `A2` was taken |
| B2 | Accepted: "not within the plan", in both docs and ADRs 0004 and 0006 | ADR 0008, "Revisit when"; the owner's answer | held: `claude_docs/principles.md`, principle 15: a mark "(the user decided)" with no answer behind it |
| B3 | Accepted: the VM test of the power slice in increment 1; the NVIDIA card in unit tests only | `flake-modules/vm-tests.nix:26-28`; `hosts/vader/host.nix:9`; vader's card `1234:1111` | held: `.claude/skills/revisiona/checklist.md`, "A test that only CI runs ... is named as such, with its job" |
| B4 | Accepted: the owner chose the scope of the doc | `graphics.md`, the row of `finegrained` | work: the doc and the ADR were rewritten at different points of the run |
| B5 | Accepted | chapter 21, option `0x02` | |
| B6 | Accepted | `nvidia.nix:210,876-880` | |
| B7 | Accepted | ADR 0008 rewritten with its constraint | |
| B8 | Accepted | `dynamic-power.c:883-905`; `nvidia.nix:171-174` | |
| B9 | Accepted | `nvidia.nix:597,606-609` | |

### Rebuttal B

None: no finding was rejected.

## Sources

All read on 2026-12-18.

- The repository at `5f34b26`, with the files of `claude_docs/` this run changed.
- nixpkgs `23bf3288d87fd6d46b0f2ef6e7050b770839f5d6`, the store path of `flake.lock`
  (`nix flake archive`): `nixos/modules/hardware/video/nvidia.nix`, `nixos/modules/hardware/cpu/x86-msr.nix`,
  `nixos/modules/system/activation/specialisation.nix`, `install-grub.pl`, `tlp.nix`,
  `pkgs/os-specific/linux/nvidia-x11/default.nix`, `kernels-org.json`,
  `pkgs/by-name/ni/nixos-facter/package.nix` (0.4.4), hwdata 0.413 and its `pci.ids`.
- `nix eval` of vader: the kernel 6.18.68, `services.xserver.enable` `false`.
- `NVIDIA/open-gpu-kernel-modules` at 620.85.02, with `gh api`: `nv-reg.h`,
  `dynamic-power.c`; the README of the driver 620.85.02, with `curl`: chapters 20, 21, 22
  and `supportedchips.html`.
- `gregkh/linux` at v6.18.68, with `gh api`: `intel_pstate.rst`, `amd-pstate.rst`,
  `amdgpu_drv.c`, `lenovo-wmi-other.rst`, `Kconfig.x86`.
- TLP 1.10.2, with `gh api`: `tlp.conf.in`, `tlp-readconfs.in`, `defaults.conf`,
  `func.d/45-tlp-func-gpu`, `func.d/05-tlp-func-pm`.
- `hyprwm/aquamarine` at v0.16.0: `src/backend/drm/DRM.cpp`, `docs/env.md`.
- `nix-community/nixos-facter` at v0.4.4: `pkg/hwinfo/hardware.go`.

Not verified: any effect on power, none measured (no benchmark of power or graphics, the
user decided); the journal of `nvidia-powerd` asking for the registers, and the forum of
driver 550, both from `graphics.md`; whether Hyprland holds the NVIDIA card awake on a
real notebook; whether a firmware platform profile holds GPU limits, per laptop; the
launch years of the notebook parts.
