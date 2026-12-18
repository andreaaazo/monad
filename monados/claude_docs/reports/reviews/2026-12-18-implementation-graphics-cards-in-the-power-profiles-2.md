<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of graphics-cards-in-the-power-profiles, 2026-12-18

- Skill: /implementa
- Commit read: `19019f8`, with the uncommitted changes of other sessions (the installer,
  `.claude/`, other docs, ADRs 0003, 0009 and 0011, and their reports), which this change
  does not touch.

## Agreed

- `claude_docs/reports/designs/2026-12-18-graphics-cards-in-the-power-profiles.md`,
  increment 2: the Intel cards on `xe` and the AMD cards on `amdgpu` in the two TLP
  profiles, with TLP's own defaults. Increment 1, the VM test of the power slice, shipped
  in `19019f8`; this is the last increment of the design.
- Level: normal, because it is a two-way door that reaches a deployment (every machine
  with the power slice) and touches no critical part of `claude_docs/overview.md`.
- Each option verified again at its pinned source before the code: the four keys and
  their values in TLP 1.10.2 (`defaults.conf`, `func.d/45-tlp-func-gpu`, `tlp.in`,
  `tlp.conf.in`); the values in Linux 6.18.68 (`xe_guc_pc.c`, `xe_gt_freq.c`,
  `amdgpu_pm.c`, `amdgpu_smu.c`); power-profiles-daemon 0.30
  (`ppd-action-amdgpu-dpm.c`); TLP 1.11.0 (`rename.conf`). nixpkgs at `23bf3288` still
  pins TLP 1.10.2, its master too, and the only open pull request, #79, does not move
  `flake.lock`. Each holds.

## Points

| Point | Done | Files | Door | Proof |
| --- | --- | --- | --- | --- |
| The four keys: `INTEL_GPU_POWER_PROFILE_ON_AC = "base"`, `_ON_SAV = "power_saving"`, `RADEON_DPM_PERF_LEVEL_ON_AC = "auto"`, `_ON_SAV = "low"` | yes | `modules/power/profiles.nix` | two-way, through a reboot | `/etc/tlp.conf` of vader, evaluated: the four lines, and no other line changed. No test fails when they are removed: a unit test would repeat them word for word (`claude_docs/code/tests.md`), and no VM of CI has an `xe` or `amdgpu` card; written as an open point of `power.md`, as the design's "Tests" says |
| The description of `monad.power.enable` names the cards | yes | `modules/power/options.nix` | two-way | the docs check of the fast checks, green |
| The generated page | yes | `docs/options.md` | two-way | `task --dir .. docs`: one line changed, the description; `../CONTRIBUTING.md` unchanged |
| The docs of the paths | yes | `claude_docs/code/modules/power.md`, `claude_docs/code/modules.md`, `claude_docs/code/modules/graphics.md` | two-way | read against the code and the sources by the critic |

- `power.md` gets the table of the profiles, the sources of the values, what is left out
  and why, what is not measured, the rejected options of the design, and the open points
  (the values never seen on a card; a `radeon` card numbered before an `amdgpu` one; a
  revert that holds until a reboot; TLP 1.11.0). `graphics.md` says that the power slice
  alone sets the profiles of the cards; `modules.md`, what the power slice covers.
- No new ADR: the cards joining the two profiles is ADR 0005, ABM is ADR 0010, and the
  values are the design's choice 1.

## Surface

- None but the text of `/etc/tlp.conf`. Evaluated on vader, before (`19019f8`, from
  `git archive`) and after: the files of `/etc`, the systemd services, the udev packages,
  the open ports, the wrappers and the system packages are the same; `/etc/tlp.conf`
  gains the four lines. TLP already runs as `root` at the boot and on each event of
  `power_supply`, and writes in `/sys`. vader's report lists one card, `bochs`: TLP writes
  nothing there.

## Rollout

- It reaches a machine with the next release: `stable` moves to a commit green in CI and
  monadOS (`claude_docs/topics/release.md`), and `nh os switch` takes it, since
  `programs.nh.flake` is `stable` (`claude_docs/code/modules/nix.md`). The unit of TLP
  restarts when `/etc/tlp.conf` changes (`restartTriggers` in
  `nixos/modules/services/hardware/tlp.nix` of the pinned nixpkgs), so the values apply at
  once, with nothing else restarted.
- Checks on a machine with an `xe` or `amdgpu` card: `tlp-stat -m` for the profile;
  `tlp-stat -g` for the values of the cards (`power_profile` and
  `power_dpm_force_performance_level`, `tlp-stat.in` and `func.d/tlp-func-stat` of
  1.10.2); on AMD, `cat /sys/class/drm/card*/device/power_dpm_force_performance_level`.
  On vader, nothing to check: it has neither card.
- The signal to roll back: a stutter on battery that `sudo tlp performance` removes. Then
  the previous version in GRUB, which restarts the machine, or the revert in the next
  release followed by a reboot: a card left on `low` or `power_saving` keeps it until the
  machine restarts.

## Checks

- The fast checks, `task --dir .. check`: "all checks passed!", run again after the fixes
  of the critique, with the uncommitted changes of the other sessions in the tree.
- The unit tests, `task --dir .. test:unit`: 96/96, the three of the power slice among
  them.
- Only CI shows the VM test of the power slice with the new keys, in the job
  `VM (slices)` of monadOS, after the merge: it shows that TLP still starts and switches
  with them, not the values on a card.

## Verified

- Verified: each key and value on TLP 1.10.2 and Linux 6.18.68, at their tags; the
  kernel defaults on mains (`xe_guc_pc.c`, `amdgpu_smu.c`); that a write to a card in
  runtime suspend resumes it (`power_profile_store`, `amdgpu_pm_get_access`); which Intel
  platforms `xe` drives by default on 6.18 (`xe_pci.c`); the rendered `/etc/tlp.conf`;
  the surface of vader.
- Not verified: the values on a real card, by the owner's choice (ADR 0008); the power
  they save, and what each wake of a sleeping discrete card costs, never measured; the VM
  test with the new keys, left to CI.

## Way back

- Revert the commit, then reboot the machines that took it: once the keys are removed TLP
  writes nothing to the cards, so a card keeps its last value until the machine restarts.
  Nothing is kept on disk.

## Independent critique

- Level: normal, because it is a two-way door that reaches a deployment.
- Critic: `.claude/agents/critic.md`, run with effort medium, as the owner asked.
- Count: 3 findings: 3 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 70643 tokens, 4 minutes.

### Brief

```text
You are the independent critic of a change written by the skill `/implementa`, in the repository at `/home/andreaaazo/Dev/monad/monados` (paths below are from there).

## The work

Increment 2 of the design `claude_docs/reports/designs/2026-12-18-graphics-cards-in-the-power-profiles.md` (its "Plan", item 2; choices 1 and 2): the Intel and AMD graphics cards in the two TLP power profiles. Increment 1, the VM test of the power slice, is already merged (`19019f8`). The change, uncommitted:

- code: `modules/power/profiles.nix` (four TLP keys), `modules/power/options.nix` (the description of `enable`);
- generated: `docs/options.md`, by `task --dir .. docs`;
- docs: `claude_docs/code/modules/power.md`, `claude_docs/code/modules.md` (one row), `claude_docs/code/modules/graphics.md` (one bullet).

Read it with `git diff -- modules/power docs/options.md claude_docs/code/modules/power.md claude_docs/code/modules.md claude_docs/code/modules/graphics.md`. Other uncommitted changes in the tree (the installer, `.claude/`, other docs, ADRs 0003, 0009 and 0011, and the reports) belong to other work: not part of this change.

## The request, as the owner gave it

`/implementa claude_docs/reports/designs/2026-12-18-graphics-cards-in-the-power-profiles.md Per l'incremento 2.`: the second increment of that design, and nothing else.

## The bar, read each whole before you judge

`CLAUDE.md`; `README.md` (the design characteristics); `claude_docs/principles.md`; `.claude/skills/revisiona/checklist.md`; `claude_docs/sources.md`; `claude_docs/critique.md`; the ADRs in force of the area by `claude_docs/decisions/README.md` (above all 0004, 0005, 0007, 0008, 0010); the docs of the paths: `claude_docs/code/modules/power.md`, `claude_docs/code/modules/graphics.md`, `claude_docs/code/modules.md`, `claude_docs/code/tests.md`.

Pinned sources: nixpkgs at `/nix/store/5q9z4gxizaxcifgzyvg7nzccqi2chxm5-source` (rev `23bf3288d87fd6d46b0f2ef6e7050b770839f5d6`; TLP 1.10.2 in `pkgs/tools/misc/tlp/default.nix`, its module in `nixos/modules/services/hardware/tlp.nix`); TLP 1.10.2 (`linrunner/TLP`, tag `1.10.2`) and Linux v6.18.68 (`gregkh/linux`, tag `v6.18.68`), read with `gh api` at their tags; power-profiles-daemon 0.30 (`gitlab.freedesktop.org/upower/power-profiles-daemon`, tag `0.30`). Fetched copies, to verify at origin before you rely on them, are in `/tmp/claude-1000/s/070634747764/scratchpad/i2/tlp/`, `/tmp/claude-1000/s/070634747764/scratchpad/i2/linux/` and `/tmp/claude-1000/s/070634747764/scratchpad/i2/ppd/`.

## The question

Find what is wrong. Each finding with evidence anyone can rerun. First read the doc of each path, write what it says the change does, then find where the code does otherwise. Does the change do what the increment agreed, no less and no more? Does each value do on the pinned TLP and kernel what the doc says? Would the checklist of `/revisiona` find anything blocking or important?

By words: no `WebFetch`, no long test (no `task test`, no `task test:slice`, no VM run, no build of a system), nothing written in the working tree; read commands only, and short trials in a scratch copy outside it.

Return in the shape your definition gives.
```

### Reply

- What I was given: the uncommitted diff of increment 2 (`modules/power/profiles.nix`, `modules/power/options.nix`, `docs/options.md`, `claude_docs/code/modules/power.md`, `claude_docs/code/modules.md`, `claude_docs/code/modules/graphics.md`), the design it implements, and the bar. What I was not given: the author's verdict. The brief contained none, so there was nothing to ignore. I did not run the fast checks myself. The author's log `/tmp/claude-1000/s/070634747764/scratchpad/i2/check.log` ends "all checks passed!", and its settings diff (`s-before.json` against `s-after.json`) adds exactly the four keys to `/etc/tlp.conf`.
- Tools: Read, Bash, WebSearch, Yield, SubagentHandback. I used Bash with `gh api` and `curl` to read the sources at their tags, saved in `/tmp/claude-1000/s/070634747764/scratchpad/crit2/`. I wrote nothing in the working tree.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **The "Intel (`xe`)" wording does not say how few Intel cards it reaches.** On the pinned kernel, `xe` binds by default only to Lunar Lake, Battlemage and Panther Lake. Tiger Lake through Meteor Lake, and the Arc cards DG1 and DG2, stay on `i915`, which this change leaves out. So most Intel laptops sold up to 2024 get no card setting. The option description, `power.md` and the `modules.md` row all say "Intel and AMD graphics cards", and a reader with a Meteor Lake laptop would think his card is covered. Suggested fix: one clause in `power.md` naming which Intel generations use `xe` on 6.18. | minor | `drivers/gpu/drm/xe/xe_pci.c` at `v6.18.68`: `.require_force_probe = true` on `tgl_desc`:178, `rkl`:189, `adl_s`:203, `adl_p`:221, `adl_n`:237, `dg1`:253, `ats_m`:277, `dg2`:289, `mtl`:313; none on `lnl_desc`:321, `bmg_desc`:330, `ptl_desc`:345 | verified | a module parameter in the repo that forces `xe` on older platforms (`grep -rn force_probe modules core roles hosts` finds none) |
| 2 | **Every write wakes a discrete card that is in runtime suspend.** Before writing, both drivers resume the device: `amdgpu_pm_get_access` calls `pm_runtime_resume_and_get`, and the `xe` `power_profile_store` calls `xe_pm_runtime_get`. TLP writes the cards at boot, at each charger change and at each resume. On a desktop it writes `auto` and `base`, which are already the defaults. The cost is a short wake each time, then autosuspend; this is my reasoning, nothing measured it. `power.md`, under "Not measured", says nothing about it. | minor | `drivers/gpu/drm/amd/pm/amdgpu_pm.c:131-140` and the store at `:360-405`; `drivers/gpu/drm/xe/xe_gt_freq.c:241-253`; the calls in `tlp.in:41-43` at `1.10.2` | inferred (the driver code is verified; the power cost is not) | a measure on a hybrid laptop showing the card stays suspended, or a sentence in `power.md` that accepts the wake |
| 3 | **`power.md` dropped a fact the design gave.** If a user tool (CoreCtrl, LACT) sets an AMD card to `manual`, TLP overwrites it at every switch. power-profiles-daemon 0.30 leaves a `manual` card alone. The design said this, but the doc only says "TLP writes every `amdgpu` card". | minor | `func.d/45-tlp-func-gpu:281-294` at `1.10.2`: writes without reading the current level; `ppd-action-amdgpu-dpm.c:104-105` at `0.30`: "in manual mode, not changing" | verified | none: TLP does write the card unconditionally |

- Runner-up: `auto` for an AMD card in `power-saver` too, as the comment in `tlp.conf.in` 1.10.2 ("auto is recommended", lines 397-404) suggests. It cannot stutter, it leaves alone the iGPU that drives the display on an AMD APU running Hyprland, and it matches the kernel default, so a revert leaves no card stuck until a reboot. It loses only on power saved, and nothing measures that (ADR 0008), so neither side has data. The doc's Rejected row states the condition that would flip the choice ("if `low` were seen to stutter"), which is the right way to keep it open.
- Right as it is:
  - Scope: the four keys, the description, the generated page and the three docs are exactly item 2 of the Plan; no other file changed.
  - The keys match TLP 1.10.2: it reads `INTEL_GPU_POWER_PROFILE_ON_AC/_ON_SAV` and `RADEON_DPM_PERF_LEVEL_ON_AC/_ON_SAV` in `45-tlp-func-gpu:85-87,284-286`, and its defaults are the same values (`defaults.conf:36-41`).
  - The kernel accepts the values: `base` and `power_saving` (`xe_guc_pc.c:1176-1180`), `low` and `auto` (`amdgpu_pm.c:368-372`).
  - On mains the values are the kernel defaults: `pc->power_profile = SLPC_POWER_PROFILE_BASE` (`xe_guc_pc.c:1366`), `dpm_level = AMD_DPM_FORCED_LEVEL_AUTO` (`amdgpu_smu.c:1382`).
  - The `xe` profile is reapplied after a GuC restart (`xe_guc_pc.c:1291-1292`), and TLP reapplies all values on resume.
  - "Written only where the file exists" holds: `power_profile` under `tile*/gt*/freq0`, `power_dpm_force_performance_level` for `amdgpu`. A write error is logged only in debug.
  - `balanced` leaves the cards alone: `_ON_BAT` is unset, so the level is empty and the function returns.
  - A `radeon` card numbered before an `amdgpu` card stops TLP before it (`45-tlp-func-gpu:322-324`), as the doc says.
  - The claim that power-profiles-daemon 0.30 acts only on AMD processors holds (`ppd-action-amdgpu-dpm.c:150`).
  - `sudo tlp performance` holds until the charger changes: `performance` clears manual mode and the next `auto` reassigns on a change of source (`tlp-func-base.in:1280-1300,1371-1375`).
  - TLP 1.11.0 (published 2026-11-12) maps the four old names (`rename.conf:52-53,60-61`) and removes `RADEON_DPM_STATE` (`deprecated.conf:4-6`). nixpkgs pins 1.10.2 (`pkgs/tools/misc/tlp/default.nix:33`). `restartTriggers` applies the change at once (`tlp.nix:156`).
  - No test fails on revert. The checklist flags that (line 157), but `claude_docs/code/tests.md:74-76` forbids the only unit test possible, a setting repeated word for word, and no CI VM has the card. The gap is named in the design's Tests section and in `power.md`'s open points. It is argued and disclosed, not missed.
  - The design's i915 and radeon exclusions hold at 1.10.2: the only i915 keys are the frequency keys (`tlp.conf.in:381-395`), and there is no documented `RADEON_DPM_STATE` key.
  - There is still one owner of TLP: nothing outside `modules/power` writes these keys.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted: `power.md`, "Left out", names the Intel platforms `xe` drives by default on 6.18 and those that stay on `i915` | `require_force_probe` in `xe_pci.c` at v6.18.68: set on `tgl_desc` to `mtl_desc`, `dg1_desc`, `dg2_desc`, not on `lnl_desc`, `bmg_desc`, `ptl_desc` | |
| 2 | Accepted: `power.md`, "Not measured", names the wake of a discrete card in runtime suspend at each write | `amdgpu_pm_get_access` (`pm_runtime_resume_and_get`) in `amdgpu_set_power_dpm_force_performance_level`; `xe_pm_runtime_get` in `power_profile_store` of `xe_gt_freq.c`, v6.18.68 | |
| 3 | Accepted: `power.md` says that TLP overwrites a `manual` level, which power-profiles-daemon leaves alone | `set_amdgpu_profile` in `func.d/45-tlp-func-gpu` of 1.10.2 writes without reading; "in manual mode, not changing" in `ppd-action-amdgpu-dpm.c` of 0.30 | |

### Rebuttal

None: no finding was rejected.

## Sources

All read on 2026-12-18.

- nixpkgs `23bf3288`: `pkgs/tools/misc/tlp/default.nix` (TLP 1.10.2),
  `nixos/modules/services/hardware/tlp.nix`, `pkgs/by-name/po/power-profiles-daemon/package.nix`
  (0.30); nixpkgs master, `pkgs/tools/misc/tlp/default.nix` (still 1.10.2).
- TLP 1.10.2 with `gh api` at its tag: `defaults.conf`, `func.d/45-tlp-func-gpu`, `tlp.in`,
  `tlp.conf.in`, `tlp-stat.in`, `func.d/tlp-func-stat`; TLP 1.11.0: `rename.conf`, and
  the latest release, 1.11.0 of 2026-11-12.
- Linux v6.18.68 with `gh api` at its tag: `drivers/gpu/drm/xe/xe_guc_pc.c`,
  `xe_gt_freq.c`, `xe_pci.c`; `drivers/gpu/drm/amd/pm/amdgpu_pm.c`,
  `swsmu/amdgpu_smu.c`.
- power-profiles-daemon 0.30, `src/ppd-action-amdgpu-dpm.c`, from its tag on
  gitlab.freedesktop.org.
- `hosts/vader/facter.json`, the graphics card of vader.
- `task --dir .. check`, `task --dir .. test:unit`, `task --dir .. docs`, of the root
  `Taskfile.yml`; `nix eval` of vader's configuration, before and after, in a scratch
  copy; `gh pr list` and `gh pr view 79`.
