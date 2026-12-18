<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of graphics-cards-in-the-power-profiles, 2026-12-18

- Skill: /progetta
- Commit read: `5f34b26`, with the uncommitted changes of other sessions (the installer,
  ADRs 0003 and 0009), which this design does not touch.
- Request: increment 1 of `claude_docs/reports/plans/2026-12-18-power-management.md`.

## Summary

TLP writes, in the two profiles, the power profile of Intel cards on `xe` (`base` on
mains, `power_saving` in `power-saver`) and the performance level of cards on `amdgpu`
(`auto`, `low`): TLP's own defaults, which `TLP_DISABLE_DEFAULTS = 1` skips. It lives in
`modules/power/profiles.nix`; a VM test of the power slice, with the test battery of the
kernel, joins `task test:slice`. Level: normal.

## Goals

Terms. `xe` and `i915`: the two kernel drivers of Intel cards; `amdgpu` and `radeon`, of
AMD cards. DPM: the performance level of an AMD card. ABM: the backlight of an AMD panel
lowered against its colours. SAV: TLP's `power-saver` profile; PRF, `performance`.
`test_power`: a kernel module that makes a fake charger and battery, for tests.

- The problem: the two profiles change the CPU and the firmware, not the graphics cards
  (plan, G12); and no test in CI sees the profile follow the charger (ADR 0008).
- G1. In `performance` an `xe` card is on `base` and an `amdgpu` card on `auto`; in
  `power-saver`, `power_saving` and `low`. Met: the settings are in `/etc/tlp.conf`
  (reproduced by an evaluation); on a real card `tlp-stat -g` shows them, which no VM can
  (ADR 0008).
- G2. The power slice follows the charger in CI: `performance/AC` at boot,
  `power-saver/SAV` once the charger is off, `performance/AC` again once it is on, with
  no failed unit. Met: the VM test green in the job `slices`.
- Asked: ABM in `power-saver`. The owner chose level 3, then "colori fedeli sempre": no
  ABM setting, ADR 0010.

The request as a hypothesis:

- "The graphics cards follow the two profiles": holds for `xe` and `amdgpu`. Not for
  `i915`, whose only knobs are frequencies in MHz with no default
  (`tlp.conf.in:382-397`; principles 3 and 11), nor for `radeon`, which TLP sets only
  with `RADEON_DPM_STATE` too (`func.d/45-tlp-func-gpu`, the branch `radeon`), a key that
  `tlp.conf.in` of 1.10.2 no longer documents; nor for NVIDIA (ADR 0005).
- "ABM is asked": asked; off (ADR 0010).
- "Power or graphics": power (choice 2).
- "A VM test with a battery": holds: `CONFIG_TEST_POWER=m` in the configuration of the
  pinned kernel.

## Non-goals

- The frequencies of `i915` and `xe`: absolute MHz, valid only in each card's range.
- `radeon`: its key is not documented by TLP 1.10.2 (principle 15).
- NVIDIA: its RTD3 is the same in both profiles (ADRs 0004, 0005).
- ABM: off, the kernel's default (the user decided, ADR 0010).
- `_ON_BAT` values: the profile `balanced` is used only by `tlp balanced` by hand, and
  the slice sets none for the CPU either (`profiles.nix`).
- `RUNTIME_PM_*`: it reaches every PCI device, other slices' too.
- A second VM without a battery: the unit test `testNeverSwitchesWithoutABattery` holds
  `TLP_AUTO_SWITCH = 0`.
- A measure of the effect: no benchmark of power (ADR 0008).

## Choices

Weights, from the design characteristics of `README.md`: Optimized and Lightweight (power
on battery) 3; Fast (no loss on mains) 3; Essential and Minimal (principle 10) 2;
Verifiable and Rigorous (a test in CI) 2.

### 1. The values: TLP's own defaults, on mains and in `power-saver`

| Option | Power on battery | Fast on mains | Source |
| --- | --- | --- | --- |
| Status quo: no card in the profiles | none saved | kernel defaults | rejected by ADR 0005 (verified) |
| TLP's defaults: `xe` `base`/`power_saving`, `amdgpu` `auto`/`low` | saves (TLP's defaults, not measured) | kernel defaults kept (verified) | `defaults.conf:36-41` of TLP 1.10.2; power-profiles-daemon 0.30 writes the same on AMD processors (verified) |
| `auto` in `power-saver` too, "auto is recommended" (`tlp.conf.in`) | none on AMD (inferred) | the same | the comment of TLP (verified) |
| Frequency caps of `xe` and `i915` | some (inferred) | the same | none portable (verified, `tlp.conf.in:382-397`) |

- Chosen: TLP's defaults. The kernel accepts them: `base` and `power_saving` for `xe`
  (`drivers/gpu/drm/xe/xe_guc_pc.c:1176-1180` of Linux 6.18.68); `auto` and `low` for
  `amdgpu`, where `low` forces the clocks to the lowest state
  (`drivers/gpu/drm/amd/pm/amdgpu_pm.c:276-299`). power-profiles-daemon 0.30, the pinned
  one, writes `low` in `power-saver` and `auto` else (`src/ppd-action-amdgpu-dpm.c:66-73`),
  but only on AMD processors, and it leaves a card set to `manual`; TLP writes every
  `amdgpu` card, a discrete one in an Intel laptop too, and overwrites `manual`.
  Both `_ON_AC` values are the kernel's defaults: written so the card goes back after
  `power-saver`.
- Loses: on Fast, on battery: `low` forces the lowest clocks, so the desktop, a video or
  a game on a discrete AMD card may stutter; accepted by the owner's two profiles,
  `power-saver` being the one that saves.
- Rejected: `auto` in `power-saver` loses on power, and would win if `low` were seen to
  stutter; the caps lose on principles 3 and 11.
- Risks: a stutter on battery: `sudo tlp performance` by hand (`power.md`); a hope, no
  card in CI. A wrong key or value is ignored without a word: TLP writes only where the
  file exists and logs only in debug (`func.d/45-tlp-func-gpu`); a hope, no card in CI.
- Confirmation: none at the unit level, a setting repeated word for word
  (`claude_docs/code/tests.md`); the VM test shows TLP runs and switches with them.
- Not measured: the power saved; source, TLP's defaults.
- Upstream: TLP 1.11.0 (2026-11-12) renames `_ON_AC` to `_ON_PRF` and `_ON_BAT` to
  `_ON_BAL`, and maps the old names of these four keys (`rename.conf:52-53,60-61` at
  1.11.0), so they keep working after the update; it also drops `RADEON_DPM_STATE`
  (`deprecated.conf`). nixpkgs is still at 1.10.2, and no code is written for a newer
  version (principle 15): when the lock brings 1.11, the new names are proposed for every
  key of the slice at once.

### 2. Where: `modules/power/profiles.nix`, for every machine

| Option | One owner of TLP | Present use | Logic |
| --- | --- | --- | --- |
| The power slice, unconditional, as its CPU values | yes | every laptop with `xe` or `amdgpu` | none |
| The graphics slice sets the TLP keys | no: two slices write the same tool | the same | it must know TLP is on |
| The power slice, only when the report lists the card | yes | the same | a condition, and its tests |

- Chosen: the power slice, with no condition: TLP writes only where the file of the card
  exists (`45-tlp-func-gpu`: `power_profile`, `power_dpm_force_performance_level`), as
  for the CPU (`power.md`, "A value the machine does not have is skipped"). The
  description of `monad.power.enable` names the cards too, which rewrites
  `docs/options.md` (the docs).
- Rejected: the graphics slice loses on principle 1 (a slice sets another's tool); the
  condition loses on principle 10, and would win if TLP failed on a missing card.
- Risk: none beyond choice 1. Confirmation: the docs check, on the description.

### 3. The battery in the VM: the kernel's `test_power`

| Option | Path tested | Source |
| --- | --- | --- |
| `test_power`, `ac_online` off and on | kernel, uevent, TLP's udev rule, `tlp auto` | `CONFIG_TEST_POWER=m` in `linux-config-6.18.68`; `test_power.c:486-489` |
| `X_SIMULATE_PS` of TLP | only `tlp`, run by hand | `tlp-func-base.in:885` |
| A battery of QEMU | | none in `hw/acpi` of QEMU 11.1.2 (inferred from the listing) |

- Chosen: `test_power`, loaded by `boot.kernelModules` in the test machine only. Writing
  `ac_online` calls `power_supply_changed` (`test_power.c:480-489`), the kernel sends a
  `change` of `power_supply`, and TLP's rule runs `tlp auto` (`tlp.rules.in:7`). Its
  `test_ac` is a `Mains` supply, which TLP reads first (`get_sys_power_supply`,
  `tlp-func-base.in:861-921`).
- Rejected: `X_SIMULATE_PS` loses on Verifiable: it skips the uevent and the rule, and
  would win if the module were not built; QEMU has none.
- Risk: the profile read before `tlp auto` ends; mitigation: `wait_until_succeeds`.
  Confirmation: the test itself.

### 4. The test: `modules/power/vm-test/`

- `machines.nix`: one node, `monados`, with `slices`, `monad.power` on with a battery,
  `test_power`, no screen, no network; `globalTimeout` of 5 minutes, as the other two.
  Its line in `flake-modules/vm-tests.nix`, `test-slice`.
- `steps.py`: wait for `tlp.service`; until `tlp-stat --mode` starts with
  `performance/AC`; write `off` to `/sys/module/test_power/parameters/ac_online`; until
  `power-saver/SAV`; write `on`; until `performance/AC`; no failed unit. The strings are
  TLP's (`pp2strx`, `tlp-func-base.in:1101-1121`; `print_saved_profile`,
  `func.d/tlp-func-stat:214-231`).
- What it proves: TLP's choice of profile, which it writes in its state file before it
  applies the settings (`tlp-func-base.in`, `PWRRUNFILE`); a setting that fails to apply
  is not seen, nor can it be without the hardware.
- Reproduced: the derivation of `test-slice` with this test evaluates in a scratch copy,
  and `steps.py` passes Ruff 0.17.6 with `tools/checks/config/python/ruff.toml`, check and
  format; not run, a long test. Both files open with the license header of the project.

```nix
{ slices, ... }: {
  name = "power";

  globalTimeout = 5 * 60;

  qemu.forceAccel = true;

  nodes.monados = {
    imports = [ slices ];

    monad.power = {
      enable = true;
      battery = true;
    };

    boot.kernelModules = [ "test_power" ];

    virtualisation = {
      graphics = false;
      restrictNetwork = true;
      vlans = [ ];
    };
  };

  testScript = ''
    ${builtins.readFile ./steps.py}
    main(monados)
  '';
}
```

```python
from typing import TYPE_CHECKING

if TYPE_CHECKING:
    from test_driver.machine import QemuMachine

CHARGER = "/sys/module/test_power/parameters/ac_online"
MAINS = "performance/AC"
BATTERY = "power-saver/SAV"


def profile(machine: QemuMachine, expected: str) -> None:
    machine.wait_until_succeeds(
        f"tlp-stat --mode | grep --quiet '^{expected}'", timeout=30
    )


def charger(machine: QemuMachine, state: str) -> None:
    machine.succeed(f"echo {state} > {CHARGER}")


def main(machine: QemuMachine) -> None:
    machine.wait_for_unit("tlp.service")
    profile(machine, MAINS)
    charger(machine, "off")
    profile(machine, BATTERY)
    charger(machine, "on")
    profile(machine, MAINS)
    machine.succeed('test -z "$(systemctl list-units --failed --no-legend)"')
```

## Conflicts

- Optimized against Fast, on battery: `low` saves power and may stutter; Optimized wins
  in `power-saver`, Fast on mains (the owner's two profiles).
- Optimized against the colours: the colours win (the user decided, ADR 0010).

## Pre-mortem

1. `low` made Hyprland stutter on an AMD laptop on battery, and it was undone: the way
   out by hand is named in `power.md`, and the open point says it was never seen.
2. The VM test failed at random, reading the profile before the rule ended: it waits up
   to 30 seconds for each profile.
3. A TLP update dropped a key, ignored without a word: no test catches it. 1.11.0 still
   maps the four (choice 1, "Upstream"); the open point of `power.md` names the risk, and
   the release notes of TLP are read at each update.
4. A revert did not bring the card back on mains: it holds until a reboot, now said in
   "Doors and blast radius" and "Rollout".

## Doors and blast radius

- Every choice is a two-way door, through a reboot: once the keys are removed TLP writes
  nothing to the cards (`set_amdgpu_profile`, `set_intel_gpu_power_profile`: an unset key
  returns), so a card left on `low` or `power_saving` stays there until the machine
  restarts. Nothing is kept on disk.
- Reaches every machine with the power slice (the workstation): an `xe` or `amdgpu` card
  slower on battery. Nothing stops. It shows in `tlp-stat -g`.
- The VM test reaches only CI: the job `slices`, longer by one boot.

## Surface

- None: TLP already runs as `root` at boot and on each uevent of `power_supply`, and
  writes in `/sys`; `test_power` loads only in the test machine.

## Data and code

- No new data: a host chooses only `battery`, as today; the values are the same for every
  machine.

## Tests

| Test | Level | Where | Confirms |
| --- | --- | --- | --- |
| VM test of the power slice | virtual machine | CI only, job `slices` | choices 3 and 4, G2 |
| `flake:check` | evaluation | the PC, CI | the settings and the test evaluate |
| the docs check | static | the PC, CI | the description of choice 2 |
| the existing unit tests of the power slice | unit | the PC, CI | unchanged |

- No test fails when the values of choice 1 are reverted: a unit test would repeat them
  word for word, and no VM has the cards; written as an open point.

## Plan

1. `test(monados): follow the charger with the test battery in a virtual machine`:
   - `modules/power/vm-test/machines.nix` and `steps.py`, as choice 4;
   - `flake-modules/vm-tests.nix`: the line `power`;
   - `claude_docs/code/modules/power.md` (files, how it is verified),
     `claude_docs/code/tests.md` (`test:slice`: disks, persistence, power) and
     `claude_docs/code/flake-modules.md` (the lines of `test-slice`); the docs, for the
     maps of `../CONTRIBUTING.md`.
   - Tests: the fast checks on the PC; the VM test in CI.
2. `feat(monados): put the intel and amd graphics cards in the power profiles`:
   - `modules/power/profiles.nix`: the four keys of choice 1;
   - `modules/power/options.nix`: the description of `enable` names the cards;
   - `docs/options.md`, by the docs; `claude_docs/code/modules/power.md`: the table of
     the profiles, the sources, not measured, the open points (the values never seen on
     a card; a `radeon` card numbered before an `amdgpu` one stops TLP before it, by the
     `return` of its branch; a revert holds until a reboot). Its row for ABM is written
     already (ADR 0010).
   - Tests: the fast checks and the unit tests on the PC; the VM test of 1 in CI.

```nix
        INTEL_GPU_POWER_PROFILE_ON_AC = "base";
        INTEL_GPU_POWER_PROFILE_ON_SAV = "power_saving";
        RADEON_DPM_PERF_LEVEL_ON_AC = "auto";
        RADEON_DPM_PERF_LEVEL_ON_SAV = "low";
```

## Rollout

- Each reaches a machine with the next release, by `nh os switch` from `stable`. The
  unit of TLP restarts when `/etc/tlp.conf` changes (`restartTriggers`,
  `nixos/modules/services/hardware/tlp.nix:156` of the pinned nixpkgs), so the values
  apply at once. After a revert the values of the cards stay until a reboot ("Doors and
  blast radius").
- Checks: `tlp-stat -m`; `tlp-stat -g`; on AMD,
  `cat /sys/class/drm/card*/device/power_dpm_force_performance_level`.
- Rollback: the previous version in GRUB, which restarts the machine, or the revert in
  the next release followed by a reboot. The signal: a stutter on battery that
  `sudo tlp performance` removes.

## To decide

- None: every door is two-way, and ABM was answered (ADR 0010).


## Independent critique

- Level: normal, because the change is a two-way door that reaches a deployment (the TLP
  settings of every workstation) and the pipeline (a VM test in the job `slices`).
- Critic: `.claude/agents/critic.md`, run with effort medium, as the owner asked.
- Count: 11 findings: 11 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 150801 tokens, 9 minutes.

### Brief

```text
You are the independent critic of a design written by the skill `/progetta`, in the repository at `/home/andreaaazo/Dev/monad/monados` (paths below are from there).

## The work

- The draft of the design, whole: `/tmp/claude-1000/s/070634747764/scratchpad/d1/design-draft.md` (outside the working tree; its "Independent critique" is not written yet).
- The ADR it took: `claude_docs/decisions/0010-the-backlight-of-amd-panels-keeps-its-colours-in-every-profile.md`, and its line at the end of `claude_docs/decisions/README.md`.
- The trial it names, a scratch copy of the flake with the change applied: `/tmp/claude-1000/s/070634747764/scratchpad/d1/trial/monados` (see `modules/power/profiles.nix`, `modules/power/vm-test/machines.nix`, `modules/power/vm-test/steps.py`, `flake-modules/vm-tests.nix` there).

## The request, as the owner gave it

`/progetta claude_docs/reports/plans/2026-12-18-power-management.md 1`: increment 1 of that plan, whose text is, word for word:

"1. **The graphics cards follow the two profiles.** In `performance` and `power-saver`: `INTEL_GPU_POWER_PROFILE` for `xe`, `RADEON_DPM_PERF_LEVEL` for `amdgpu`; `AMDGPU_ABM_LEVEL` trades colour for power, so the design asks the owner. The `i915` frequencies are left out: absolute MHz with no default, valid only inside each card's range (`tlp.conf.in:382-397`; principles 3, 11). TLP sets every card of a driver, discrete AMD and Intel ones too (`func.d/45-tlp-func-gpu` of 1.10.2). Under `TLP_DISABLE_DEFAULTS=1` only what is written applies, its driver denylists included (`tlp-readconfs.in:38-39,207-211`). Where it lives, power or graphics, is for the design (principle 1). Each value names its source. It adds the VM test of the power slice with a battery, in `task test:slice`, the job `slices` of CI (ADR 0008). Door: two-way. `/progetta`, normal. Independent of 2."

The owner's answer to the one question asked (ABM in `power-saver`): first "Livello 3", then, in the owner's words, "no ho sbagliato colori fedeli sempre!".

## The bar, read each whole before you judge

`CLAUDE.md`; `README.md` (the design characteristics); `claude_docs/principles.md`; `.claude/skills/revisiona/checklist.md`; `claude_docs/README.md` (above all "An argued choice"); `claude_docs/templates/adr.md`; `claude_docs/sources.md`; `claude_docs/critique.md`; the ADRs in force of the area, by `claude_docs/decisions/README.md` (above all 0005, 0008, 0010); the skill `.claude/skills/progetta/SKILL.md` (its "Report"); the docs `claude_docs/code/modules/power.md`, `claude_docs/code/modules/graphics.md`, `claude_docs/code/tests.md`, `claude_docs/code/flake-modules.md`, `claude_docs/code/benchmarks.md`.

Pinned sources: nixpkgs at `/nix/store/5q9z4gxizaxcifgzyvg7nzccqi2chxm5-source` (rev `23bf3288d87fd6d46b0f2ef6e7050b770839f5d6`); TLP 1.10.2 (`linrunner/TLP`), Linux v6.18.68 (`gregkh/linux`) and QEMU v11.1.2 (`qemu/qemu`) with `gh api` at their tags; power-profiles-daemon 0.30 on `gitlab.freedesktop.org/upower/power-profiles-daemon` with `curl`; the configuration of the pinned kernel at `/nix/store/8dlbbl4mr8zfcwnshkq44zcq6jj2g8fz-linux-config-6.18.68`. Fetched copies, to verify at origin before you rely on them, are in `/tmp/claude-1000/s/070634747764/scratchpad/d1/tlp/` and `/tmp/claude-1000/s/070634747764/scratchpad/d1/linux/`.

## The question

Find what is wrong. Each finding with evidence anyone can rerun. Does the design do what was asked, no less and no more? Beside the bar: is every claim sourced and true at the pinned version (what TLP 1.10.2 does with these keys under `TLP_DISABLE_DEFAULTS=1`, what the kernel does with each value, how `test_power` and TLP's udev rule make the VM test switch, what `tlp-stat --mode` prints); would the VM test, as described and as in the trial, pass, and fail when it should; is any option missed; and would the checklist of `/revisiona` find anything blocking or important?

By words: no `WebFetch`, no long test (no `task test`, no `task bench`, no VM run), nothing written in the working tree; read commands only, and short trials in a scratch copy outside it.

Return in the shape your definition gives.
```

### Reply

- **What I was given:** the draft of the design, ADR 0010 with its line in the register, the trial copy, the request, and the owner's answers on ABM (the AMD panel backlight setting). **What I was not given:** the author's verdict, and nothing in the brief tells me what to conclude.
- **Tools in this run:** Read, Bash, WebSearch, Yield, SubagentHandback. Only Bash was used: `gh api` at the tags, `curl` for power-profiles-daemon, `nix eval` and the pinned `ruff` on scratch copies. I wrote nothing in the working tree and ran no VM.

**Verdict: nothing blocking in the design itself. Six important findings, five minor.** The most urgent: the trial's `steps.py` fails the fast checks as it stands (finding 1).

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **The trial's `steps.py` fails the fast checks.** Ruff reports E501 at line 16 (92 > 80) and Q003 at line 30 (avoidable escaped quote), and `ruff format` would rewrite the file. The design says "the Ruff check of steps.py, left to the fast checks", but the snippet `/implementa` will follow is red. The fix is trivial: `ruff format`, plus single quotes on line 30. If it ships as it is, the scale makes it blocking ("a check fails"). | important | I copied the file to `/tmp/claude-1000/s/070634747764/scratchpad/crit/rufftrial/monados/modules/power/vm-test/steps.py` with the repo's `ruff.toml` beside it, so its `per-file-ignores` (which silence D1 and INP001) apply. Then `$(mise which ruff) check --no-cache --config ruff.toml ...` with ruff 0.17.6 gives "Found 2 errors", and `format --check` gives "1 file would be reformatted". | reproduced | `task --dir .. check` green with the file as it is in the trial. |
| 2 | **No comparison with the latest upstream release (principle 15).** TLP 1.11.0 came out on 2026-11-12. It renames every `_ON_AC`/`_ON_BAT` key to `_ON_PRF`/`_ON_BAL`. `rename.conf` maps the four keys the design adds (lines 52-53 and 60-61), so they keep working after an update. 1.11.0 also removes `RADEON_DPM_STATE_*` completely (`deprecated.conf`), which strengthens the `radeon` non-goal. Its udev rule now filters on `ENV{POWER_SUPPLY_TYPE}=="Mains"`, and `test_ac` still matches. The design should say this and judge whether to propose the newer names when the pin moves. Today nixpkgs `nixos-unstable` and `master` are still at 1.10.2. | important (blocking by the letter of the scale, since a principle step is skipped; the code itself survives 1.11.0) | `gh api repos/linrunner/TLP/releases` shows 1.11.0 at 2026-11-12. I read `rename.conf`, `deprecated.conf`, `tlp.rules.in`, `defaults.conf` and `func.d/45-tlp-func-gpu` at `ref=1.11.0` and diffed them against 1.10.2. | verified | A section of the design that already compares with 1.11.0. |
| 3 | **The plan misses the doc of a path it changes.** `claude_docs/code/flake-modules.md:78` says the `vm-test/` lines are "today disks and persistence". Plan 1 changes `flake-modules/vm-tests.nix` but lists only `power.md` and `tests.md`. CLAUDE.md asks that the doc of each changed path is rewritten in the same change. | important | `grep -n persistence claude_docs/code/flake-modules.md` → line 78 | verified | Plan 1 naming `flake-modules.md`. |
| 4 | **ADR 0010's decision is not in the doc of its area.** The ADR says "Details: `claude_docs/code/modules/power.md`", but `power.md` has no ABM line. ADRs 0005 and 0007 each got a "Rejected" row with "(the user decided, ADR NNNN)" in the turn they were written (see `git diff claude_docs/code/modules/power.md`). Plan 2 does not name this row either. A later session reading `power.md` would not see that ABM was rejected, and could propose it again. | important | `grep -n -i abm claude_docs/code/modules/power.md` → no match; `git diff` of the same file | verified | `power.md` holding an ABM row tied to ADR 0010. |
| 5 | **"Doors" and "Rollout" claim more reversibility than there is.** They say "a revert restores the values at the next switch, and nothing is kept" and "nothing old stays, since TLP reads its file at each run". That is false for the state of the cards. Once the keys are removed, TLP writes nothing: in `set_amdgpu_profile` an unset key logs `not_configured` and does `return 0`, and `set_intel_gpu_power_profile` returns when the profile is empty. Restarting `tlp.service` after `nh os switch` writes nothing either. So a card left on `low` or `power_saving` stays there, on mains too, until a reboot. The door is still two-way, but through a reboot. The rollback signal ("a stutter that `sudo tlp performance` removes") misleads after a revert. | important | `func.d/45-tlp-func-gpu` at 1.10.2: the `not_configured` branches and `if [ -z "$profile" ]; then ... return 0` | verified | A source showing that the kernel or TLP resets `power_dpm_force_performance_level` or `power_profile` without a reboot. |
| 6 | **The power-profiles-daemon source supports less than the design claims.** The design says power-profiles-daemon 0.30 "picks the same for AMD". It does, but only on AMD processors (its probe checks `AuthenticAMD`), and it skips cards set to `manual`. TLP writes `low` on every `amdgpu` card, including a discrete one in an Intel laptop, and overwrites `manual`. The plan named discrete cards as a fact to weigh; the design weighs `low` only as "may stutter". | minor | `src/ppd-action-amdgpu-dpm.c` at tag 0.30 (curl): `ppd_utils_match_cpu_vendor ("AuthenticAMD")`, and "is in manual mode, not changing" | verified | — |
| 7 | **The VM test proves TLP's decision, not that the settings were applied.** `has_power_profile_changed` writes the state file before `apply_common_settings`, and `tlp-stat --mode` reads only that file. A failure while applying, inside the `tlp auto` that udev runs, leaves no failed unit. The test is still right; the design should say what it proves. | minor | `tlp-func-base.in` 1.10.2: `write_sysf "$_pp_next $_syspwr" $PWRRUNFILE` comes before `apply_common_settings` in `tlp.in` (the `auto)` branch) | verified | — |
| 8 | **ADR 0010 does not follow its template.** The cells of "Options" carry no evidence or confidence level, and "Critique" reads `- PENDING` without the reason that `templates/adr.md` and `claude_docs/README.md` ask for. | minor | `claude_docs/decisions/0010-...md`, the Options table and line 75 | verified | — |
| 9 | **The matrix of Choice 1 lacks the status quo and the confidence of each cell** that "An argued choice" asks for. ADR 0005 already rejects the status quo, but the row should still be there, pointing to it. | minor | the draft, Choice 1 | verified | — |
| 10 | **A wrong line is cited.** The design cites `tlp.rules.in:8`, which is blank; the rule is on line 7. | minor | `sed -n 7,8p` of `tlp.rules.in` at 1.10.2 | verified | — |
| 11 | **A `radeon` card can hide an `amdgpu` card.** With `RADEON_DPM_STATE` unset, the `radeon` branch does `return 0` out of the whole loop over cards. On a machine where a `radeon` card is numbered before an `amdgpu` one, the `amdgpu` card gets no DPM setting. This is rare and could be an open point. | minor | `set_amdgpu_profile`, the `radeon.not_configured` branch | verified on the source; the effect is inferred | — |

- **Runner-up (ABM):** set `AMDGPU_ABM_LEVEL_ON_AC = 0` and `AMDGPU_ABM_LEVEL_ON_SAV = 0`.
  - "Colori fedeli sempre" would then be enforced, not just left to nothing else touching it. Anything that later writes `panel_power_savings` (a desktop tool, power-profiles-daemon brought in by a module) would be undone at each switch.
  - TLP skips the write when the level is unchanged, so the panel does not flicker (`old_level` check in `set_abm_level`). It costs two lines.
  - The ADR's counter-argument is principle 10: nothing sets ABM today. I checked: no `abm`, `panel_power_savings` or `power-profiles-daemon` anywhere in the repo, and the kernel disables ABM at `abmlevel = -1`. So the choice holds, but the risk it names stays a hope.
- **Runner-up (Choice 1):** `auto` in `power-saver` for AMD. TLP's own `tlp.conf.in` says "auto is recommended". power-profiles-daemon limits `low` to AMD processors. And `low` on a discrete card forces its lowest clocks.
- **Right as it is** (each point I tried to break and could not):
  - **The four keys survive `TLP_DISABLE_DEFAULTS=1`.** A key set in `/etc/tlp.conf` takes the user's file as its source, so `write_runconf` does not skip it even when its value equals TLP's default (`store_name_value_source`, `tlp-readconfs.in` 1.10.2).
  - **TLP's ABM default of 3 in `power-saver` is dropped by `TLP_DISABLE_DEFAULTS=1`**, and the kernel keeps ABM off unless something sets it (`amdgpu_drv.c` at `abmlevel`, `amdgpu_dm.c:7687-7688`, v6.18.68).
  - **The kernel accepts the values.** `xe` takes `base` and `power_saving`, its default is `base` (`xe_guc_pc.c:1366`), and a write wakes the card first (`power_profile_store` calls `xe_pm_runtime_get`). `amdgpu` takes `auto` and `low`.
  - **`test_power` drives the switch as the design says.**
    - Writing "off\n" to `ac_online` is parsed: the newline is stripped, `strncasecmp` matches.
    - The write calls `power_supply_changed`. `test_ac` is the Mains supply and sorts first, so TLP stops there, and `test_usb` is never read.
    - `tlp auto` with `TLP_AUTO_SWITCH=1` picks the profile again when the power source changes.
    - `tlp-stat -m` prints `pp2strx` with no header (`quiet=1`), so `grep '^performance/AC'` holds.
    - `tlp.service` is oneshot with `RemainAfterExit`, so `wait_for_unit` works.
  - **The test fails when it should:** with no udev rule, with no switch, or with `battery = false`.
  - **The trial evaluates.**
    - vader's `/etc/tlp.conf` holds the four keys.
    - The test machine runs kernel 6.18.68 with `test_power` loaded and `TLP_AUTO_SWITCH=1`.
    - `test-slice.drv` evaluates (`nix eval` in the trial).
    - `scripts/test/slice` picks up the new entry with no other change.
  - **The other claims hold.**
    - Placing the keys in the power slice is right (one owner of TLP).
    - Adding no unit test is right: `tests.md:75` forbids repeating a setting word for word.
    - The `i915` and `radeon` non-goals are sourced.
    - `restartTriggers` is at `tlp.nix:156`.
    - power-profiles-daemon 0.30 is the pinned version.
  - **ADR 0010 matches the owner's last answer** and is marked "Decided by: user".

Paths:
- The design draft: `/tmp/claude-1000/s/070634747764/scratchpad/d1/design-draft.md`
- The trial: `/tmp/claude-1000/s/070634747764/scratchpad/d1/trial/monados/modules/power/vm-test/steps.py`
- The ruff reproduction: `/tmp/claude-1000/s/070634747764/scratchpad/crit/rufftrial/monados/modules/power/vm-test/steps.py`
- The sources fetched at origin (1.10.2, Linux v6.18.68, power-profiles-daemon 0.30): `/tmp/claude-1000/s/070634747764/scratchpad/crit/`
- The 1.11.0 sources: `/tmp/claude-1000/s/070634747764/scratchpad/crit/v111/`

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted: `steps.py` rewritten | Ruff 0.17.6 with `tools/checks/config/python/ruff.toml` on the new file: "All checks passed!", "1 file already formatted" | held: `CLAUDE.md`, "By default give snippets, verified first in a scratch copy": the Ruff check was left for later |
| 2 | Accepted: "Upstream" in choice 1 | `gh api repos/linrunner/TLP/releases`: 1.11.0 on 2026-11-12; `rename.conf:52-53,60-61` at 1.11.0 | held: `claude_docs/principles.md`, principle 15, "compare with the latest upstream release"; the `held:` on principle 15 in `claude_docs/reports/plans/2026-12-18-power-management.md` is another rule of it, a claim not verified at its pinned source, so no rung |
| 3 | Accepted: `flake-modules.md` in increment 1 | `claude_docs/code/flake-modules.md:78` | held: `CLAUDE.md`, "A change to the code rewrites the doc of its path, in the same change" |
| 4 | Accepted: the row of ABM written in `power.md` | `grep -i abm claude_docs/code/modules/power.md`: no match before | held: `claude_docs/README.md`, "(the user decided)" after a choice of the user |
| 5 | Accepted: "Doors", "Rollout" and the pre-mortem say a revert holds until a reboot | `func.d/45-tlp-func-gpu` of 1.10.2: `if [ -z "$profile" ]` and `not_configured`, each followed by `return 0` | held: `.claude/skills/revisiona/checklist.md`, "Deployment and update": what stands for a rollback |
| 6 | Accepted | `src/ppd-action-amdgpu-dpm.c` of power-profiles-daemon 0.30 | |
| 7 | Accepted: "What it proves" in choice 4 | `tlp-func-base.in` of 1.10.2, `PWRRUNFILE` | |
| 8 | Accepted: ADR 0010 fixed | the ADR | |
| 9 | Accepted | the matrix of choice 1 | |
| 10 | Accepted | `sed -n 7p tlp.rules.in` at 1.10.2: the rule | |
| 11 | Accepted: an open point of increment 2 | `set_amdgpu_profile`, branch `radeon` | |

- The runner-up for ABM, writing 0 in both profiles, is weighed in ADR 0010: it loses on
  principle 10 while nothing writes `panel_power_savings`, and the risk stays named.

### Rebuttal

None: no finding was rejected.

## Sources

All read on 2026-12-18.

- TLP 1.10.2, with `gh api`: `tlp.conf.in`, `defaults.conf`, `tlp.rules.in`,
  `tlp-func-base.in`, `tlp-stat.in`, `func.d/45-tlp-func-gpu`, `func.d/tlp-func-stat`.
- `gregkh/linux` v6.18.68, with `gh api`: `test_power.c`, `drivers/power/supply/Kconfig`,
  `xe_gt_freq.c`, `xe_guc_pc.c`, `amdgpu_drv.c`, `amdgpu_pm.c`, `amdgpu_dm.c`,
  `Documentation/gpu/amdgpu/thermal.rst`.
- The configuration of the pinned kernel, `linux-config-6.18.68`, from the cache with
  `nix-store --realise`.
- power-profiles-daemon 0.30, the version of the pinned nixpkgs, with `curl` from its
  forge: `src/ppd-action-amdgpu-dpm.c`, `src/ppd-action-amdgpu-panel-power.c`.
- nixpkgs `23bf3288`: `tlp.nix`; the version of QEMU, 11.1.2, and `hw/acpi` of QEMU
  at v11.1.2 with `gh api`.
- A trial in a scratch copy, with `nix eval`: `/etc/tlp.conf` of vader holds the four
  keys; the derivation of `test-slice` evaluates with the test.

- TLP 1.11.0, with `gh api`: its release, `rename.conf`, `deprecated.conf`.
- Ruff 0.17.6, the pinned one of `tools/checks`, on `steps.py` in a scratch copy.

Not verified: any effect on a real card; whether `low` stutters; the steps of the VM test
run, left to CI.
