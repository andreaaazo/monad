<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of changes-4, 2026-12-19

- Skill: /implementa
- Commit read: `0571be4`, with the changes not yet committed: increment 1, "Colours", of
  `claude_docs/reports/designs/2026-12-19-the-two-tlp-profiles-at-their-extremes-2.md`, and the
  fixes of the reviews `2026-12-19-changes-2.md`, `-3` and `-4`, written by the three earlier
  reports of `/implementa` of 2026-12-19; what the runs of that design wrote in `claude_docs/`,
  and the lines of `/progetta` and of the checklist. Not part of this change, from other
  sessions: `hosts/vader/host.nix`, `claude_docs/topics/ci/renovate.md` and the worktree
  `../.claude/worktrees/sre-indaga-memory-benchmark`. `main` is at `0d22db9`, two commits past
  the checkout.

## Agreed

- `claude_docs/reports/reviews/2026-12-19-changes-4.md`, findings 1 to 6, with the fixes it
  chose. One review, so one run.
- Level: full. The run fixes the findings of a review at the full level, so it has that level
  ("The level of a run", `claude_docs/critique.md`). `/revisiona` attacks the diff next.
- By finding 5, "The pull request against `main`" below replaces every description, count,
  name and check of the three earlier reports of this change; only their proofs stand.
  `/consegna` takes the body of the pull request from here.

## Points

Every point is a two-way door: a test moved, and docs. A revert gives back what was there
before.

| # | Done | Files | Proof |
| --- | --- | --- | --- |
| 1 | yes: the corrections of `power.md` send increments 2, 5 and 7 to give `virtualisation = "none"` to `machine` for a real machine, and `"kvm"` for the virtual desktop | `claude_docs/code/modules/power.md` | the line names the rule of `tests.md` and the review |
| 2 | yes: the test of the harness is `tests/machine.nix`, `testWritesTheKindOfMachineInTheReport`, imported by `tests/default.nix` as `machine`; it leaves `modules/graphics/tests.nix`; its row in "Files" of `tests.md`, which says it holds a rule of the harness read through nixpkgs; `graphics.md` loses its sentence on it | `tests/machine.nix`, `tests/default.nix`, `modules/graphics/tests.nix`, `claude_docs/code/tests.md`, `claude_docs/code/modules/graphics.md` | 101/101; under M6 of the last implementation, `virtualisation` merged into `hardware`: 100/101, `❌ machine.testWritesTheKindOfMachineInTheReport`, and the same with the colours dropped on a real machine; without the new file that fault is 100/100 |
| 3 | yes: "while the driver runs" in the title of ADR 0016 and its row of the register; a row of its Risks for `root` that loads the driver again with -1; the same in `graphics.md` | ADR 0016, `claude_docs/decisions/README.md`, `claude_docs/code/modules/graphics.md` | `module_options_concat` of kmod v31, read in the review |
| 4 | yes: `tests.md` says that `test:host` assumes a workstation, and "every workstation" | `claude_docs/code/tests.md` | `roles/server.nix`; `hosts/` holds `vader` alone |
| 5 | yes: "Agreed" above, and the section below | this report | `git diff 0571be4` of each path, each new file read |
| 6 | yes: "Independent critique" below writes its line in the form; the count of the last trial is in the review | this report | `claude_docs/critique.md`, "The report" |

### The pull request against `main`

- Code:
  - `modules/graphics/amd.nix`, new: `amdgpu.abmlevel=0` whenever the slice is on; its import
    in `modules/graphics/default.nix`.
  - `modules/graphics/options.nix`: the description of `enable` ends with "The built-in panel of
    an AMD card keeps its colours faithful: ABM, which dims its backlight at their cost, stays
    off"; `docs/options.md` changes that one line, written by `task --dir .. docs`.
  - `modules/graphics/tests.nix`: `testKeepsTheColoursOfTheAmdPanelOnEveryMachine`, on 32
    machines: with and without a battery; an AMD card, an Intel card alone, an AMD card beside
    a recent NVIDIA card and beside an old one; processors of both makers; a report that says
    `none` and one that says `kvm`.
  - `tests/default.nix`: `machine` takes `virtualisation`, put at the top of the report only
    when given, and the list imports `tests/machine.nix`.
  - `tests/machine.nix`, new: `testWritesTheKindOfMachineInTheReport`, nixpkgs reads `none` as
    a real machine and `kvm` as a virtual one.
  - `core/vm-test/steps.py`: the group `DRIVER`, with the step `abm-level-of-amdgpu`, after the
    desktop; its red reads `abm-level-of-amdgpu is -1, not 0`.
- Docs of the code, each line of `main` they change named:
  - `graphics.md`: in "Files" the row of `amd.nix`, and the row of `tests.nix` rewritten with
    "the colours of an AMD panel", its one line of `main`; the parameter, why it has no
    condition, and that the 0 holds while the driver runs; its tests and the facts they do not
    vary; in "Open points", the check of the first AMD notebook.
  - `tests.md`: the count, 101 tests, its one line of `main`; the rule "A setting is held word
    for word only when it is a decision of the owner that breaks in silence" (the user
    decided); the row of `machine.nix`; how a test gives `virtualisation`; the step of
    `test:host` on the driver of AMD cards, and that `test:host` assumes a workstation; in
    "Open points", the unit test that will read the source of TLP (ADR 0017), not yet in the
    code.
  - `power.md`: the line on `TLP_DISABLE_DEFAULTS`, now naming the SATA links, USB and the NMI
    watchdog; ABM by ADR 0016, in the list of what the slice leaves and in its row of
    "Rejected"; the line on `amd_pstate=active`, set by nixpkgs on a machine that is not
    virtual; nine rows of "Rejected": `high` for an AMD card, `CPU_MAX_PERF_ON_SAV`,
    `SOUND_POWER_SAVE_ON_BAT`, the hard disks that stop, `MAX_LOST_WORK_SECS_ON_BAT` with
    `DISK_IDLE_SECS_ON_BAT`, `AHCI_RUNTIME_PM_ON_BAT`, `DEVICES_TO_DISABLE_ON_BAT*`,
    `USB_AUTOSUSPEND`, `NMI_WATCHDOG`; in "Open points", the increments 3 to 7 decided and not
    yet in the code, the corrections of the design they take, with the kind of machine of
    their fixtures, auto-cpufreq, system76-power and `powertop --auto-tune` never weighed, and
    the line on TLP 1.11, extended.
- Decisions: ADRs 0013 to 0017, new; 0010 "Superseded by 0015" and 0015 "Superseded by 0016";
  their rows in the register.
- Bars: in `.claude/skills/progetta/SKILL.md`, the lines on a non-goal that gives less than
  the request, on the other writers of a file in the Risks of a choice, and on the test of
  each value and each fact a slice reads; in `.claude/skills/revisiona/checklist.md`, three
  lines: the description of a setting, the kind of machine a test runs on, and a rule for
  later work written into the open points (the user said yes to each).
- Reports: the designs `2026-12-18-the-two-tlp-profiles-at-their-extremes.md`,
  `2026-12-19-the-two-tlp-profiles-at-their-extremes.md` and `-2`; the reviews
  `2026-12-19-design-the-two-tlp-profiles-at-their-extremes.md`, `-2` and `-3`, and
  `2026-12-19-changes-2.md` to `-4`; the implementations
  `2026-12-19-implementation-the-two-tlp-profiles-at-their-extremes.md`,
  `2026-12-19-implementation-changes-2.md`, `-3` and this one.
- Against `main` at `0d22db9`: it changes no file of Nix since `0571be4`, so nix-unit stays at
  101 after the rebase; it rewrites the paragraph of `tests.md` that holds the count, and adds
  ADRs 0019 and 0020 after 0018 in the register. The rebase keeps the text of `main` with the
  count of 101, and 0013 to 0017 before 0018.

## Mutation trial

None. This run changes no value and no condition of the code: it moves a test, whose fault,
M6 of the last implementation, was rerun above, and docs. The trials of the parameter and of
the test of the colours are in the earlier reports.

## Surface

- This run: none. It changes only files that no module of a host reads: the tests and docs.
- The pull request: one entry, `amdgpu.abmlevel=0` on the command line of the kernel of every
  machine with the graphics slice. Need: the colours of an AMD panel (ADR 0016). Threat: a
  program of `root` that turns ABM on; at 0 the driver creates no `panel_power_savings` to do
  it, while it runs. Test: the unit test, and the step of `test:host`.

## Rollout

- It reaches a machine with the next move of `stable` and `nh os switch`
  (`claude_docs/topics/release.md`). The parameter is in the new entry of the boot menu and
  applies at the next start; until then a loaded `amdgpu` keeps -1. Nothing restarts.
- Checks after the next start, read-only:
  - every machine: `grep --only-matching --fixed-strings amdgpu.abmlevel=0 /proc/cmdline`;
  - an AMD card: `cat /sys/module/amdgpu/parameters/abmlevel` reads 0;
  - an AMD panel: `find /sys/class/drm/card*-eDP-*/ -maxdepth 2 -name panel_power_savings`
    prints nothing.
- The signal to go back: the screen of an AMD machine stays black at the start, or
  `abmlevel` does not read 0.

## Checks

- The fast checks, `task --dir .. check`: exit 0, "all checks passed!", once the formatter of
  Nix (`task --dir .. fmt`) had put the opening brace of `tests/machine.nix` on its first line.
  The unit tests, `task --dir .. test:unit`: exit 0; nix-unit 101/101, the 20 tests of Python
  "OK", the 16 Go packages "ok". Both in a clone at `0571be4` with every uncommitted file. Again with this
  report: the fast checks exit 0.
- In the tree itself the evaluation stops while `modules/graphics/amd.nix` and
  `tests/machine.nix` are not tracked by Git, since the flake reads `git+file:`; the commands
  of `/consegna` add them.
- Only CI shows the step of `test:host` on the whole of `vader`, in the job `VM (hosts)` of
  `.github/workflows/monados.yml`, after the merge: `amdgpu` loaded by `modprobe`, and
  `abmlevel` at 0. Its red reads `abm-level-of-amdgpu is -1, not 0` when the parameter is
  missing, and an empty value when the driver does not load.

## Verified

- Verified: the moved test, green, and red under the fault it guards; the fast checks and the
  unit tests.
- Not verified: a real AMD panel (ADR 0008); the reload of `amdgpu` with -1, now a risk of ADR
  0016; the step on the whole host, left to CI; the rebase on `0d22db9`, left to `/consegna`.

## Way back

- Revert the commit: the release after it drops the parameter, from the start that follows.
  Or the previous entry of the boot menu, at the next start, while it is among the last three
  (`modules/boot/loader.nix`, `configurationLimit = 3`). Nothing is kept on disk.

## Independent critique

- Level: full, because the run fixes the findings of a review at the full level. The critics
  of `/revisiona` attack the diff next.

No subagent ran: no critic at the full level, and no mutation trial, since no value or
condition of the code changed.

## Sources

All read on 2026-12-19.

- The review `claude_docs/reports/reviews/2026-12-19-changes-4.md`; the code of each path, and
  `git diff 0571be4` of the pull request; `git diff 0571be4 origin/main` for what `main` gained.
- Tools: `task` of the root, nix-unit 2.35.1 of the pinned nixpkgs, Nix of the machine.
