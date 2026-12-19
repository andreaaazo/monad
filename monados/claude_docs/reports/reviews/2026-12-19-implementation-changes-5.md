<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of changes-5, 2026-12-19

- Skill: /implementa
- Commit read: `0571be4`, with the changes not yet committed: increment 1, "Colours", of
  `claude_docs/reports/designs/2026-12-19-the-two-tlp-profiles-at-their-extremes-2.md`, and the
  fixes of the reviews `2026-12-19-changes-2.md` to `-5`, written by the four earlier reports
  of `/implementa` of 2026-12-19; what the runs of that design wrote in `claude_docs/`, and the
  lines of `/progetta` and of the checklist. Not part of this change, from other sessions:
  `hosts/vader/host.nix`, `claude_docs/topics/ci/renovate.md`, the worktree
  `../.claude/worktrees/sre-indaga-memory-benchmark` and `../armorer/`, untracked.

## Agreed

- `claude_docs/reports/reviews/2026-12-19-changes-5.md`, findings 1 to 5, with the fixes it
  chose. One review, so one run.
- Level: full. The run fixes the findings of a review at the full level, so it has that level
  ("The level of a run", `claude_docs/critique.md`). `/revisiona` attacks the diff next.
- As the last report: "The pull request against `main`" below replaces every description,
  count, name and check of the earlier reports of this change; only their proofs stand.
  `/consegna` writes the body of the pull request from it, by what changes.

## Points

Every point is a two-way door: docs, and this report. A revert gives back what was there
before.

| # | Done | Files | Proof |
| --- | --- | --- | --- |
| 1 | yes: the open point on the values of the cards says that increment 2 holds them word for word in the whole of the settings, by the rule of `tests.md`, and that until it ships no test fails when they are removed | `claude_docs/code/modules/power.md` | the rule of `tests.md`; ADR 0005, "Decided by: user"; Plan 2 of the design |
| 2 | yes: the line on `TLP_DISABLE_DEFAULTS` says that TLP gives each key not written the value of its `defaults.conf`, and names ABM on in `power-saver` and on battery, the disks, runtime power management, Wake-on-LAN, the Wi-Fi, the sound card, the SATA links, USB and the NMI watchdog | `claude_docs/code/modules/power.md` | `defaults.conf` of TLP 1.10.2, read at origin |
| 3 | yes: "Against `main`" below, as found at the start of this run, with the checks of the rebased copy | this report | the rebase trial in "Checks" |
| 4 | yes: "Way back" below says what a revert takes besides the parameter, and how to drop the parameter alone | this report | the files of the change |
| 5 | yes: "Rollout" below lists the connector before it expects no file | this report | `ls -d` fails when the glob matches nothing |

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
  - `power.md`: the line on `TLP_DISABLE_DEFAULTS`, which now says that TLP gives each key not
    written the value of its `defaults.conf`, ABM among them; ABM by ADR 0016, in the list of
    what the slice leaves and in its row of "Rejected"; the line on `amd_pstate=active`, set by
    nixpkgs on a machine that is not virtual; nine rows of "Rejected": `high` for an AMD card,
    `CPU_MAX_PERF_ON_SAV`, `SOUND_POWER_SAVE_ON_BAT`, the hard disks that stop,
    `MAX_LOST_WORK_SECS_ON_BAT` with `DISK_IDLE_SECS_ON_BAT`, `AHCI_RUNTIME_PM_ON_BAT`,
    `DEVICES_TO_DISABLE_ON_BAT*`, `USB_AUTOSUSPEND`, `NMI_WATCHDOG`; in "Open points", the
    increments 3 to 7 decided and not yet in the code, the corrections of the design they
    take, with the kind of machine of their fixtures, the values of the cards that increment 2
    holds, auto-cpufreq, system76-power and `powertop --auto-tune` never weighed, and the line
    on TLP 1.11, extended.
- Decisions: ADRs 0013 to 0017, new, 0016 keeping ABM off "while the driver runs"; 0010
  "Superseded by 0015" and 0015 "Superseded by 0016"; their rows in the register.
- Bars: in `.claude/skills/progetta/SKILL.md`, the lines on a non-goal that gives less than
  the request, on the other writers of a file in the Risks of a choice, and on the test of
  each value and each fact a slice reads; in `.claude/skills/revisiona/checklist.md`, three
  lines: the description of a setting, the kind of machine a test runs on, and a rule for
  later work written into the open points (the user said yes to each).
- Reports: the designs `2026-12-18-the-two-tlp-profiles-at-their-extremes.md`,
  `2026-12-19-the-two-tlp-profiles-at-their-extremes.md` and `-2`; the reviews
  `2026-12-19-design-the-two-tlp-profiles-at-their-extremes.md`, `-2` and `-3`, and
  `2026-12-19-changes-2.md` to `-5`; the implementations
  `2026-12-19-implementation-the-two-tlp-profiles-at-their-extremes.md`,
  `2026-12-19-implementation-changes-2.md` to `-4`, and this one.
- Against `main`, at `6d21e18` when this run started, six commits past `0571be4` (#128 to
  #133): no file of Nix changed, so nix-unit stays at 101; the register gained ADRs 0019 to
  0023 after 0018; `tests.md` rewrote the paragraph that holds the count, and its unit tests
  run 20 and 8 tests of Python; #133 changed `CLAUDE.md`, `.claude/skills/consegna/SKILL.md`
  and `claude_docs/skills.md`, none of them a file of this change. The rebase meets one
  conflict, in `tests.md`, kept with the text of `main` and 101 tests; the register merges by
  itself, 0013 to 0017 before 0018.

## Mutation trial

None. This run changes no value, condition or test: two lines of docs and this report.

## Surface

- This run: none.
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
  - an AMD panel: `ls -d /sys/class/drm/card*-eDP-*` prints its connector, and then
    `find /sys/class/drm/card*-eDP-*/ -maxdepth 2 -name panel_power_savings` prints nothing.
- The signal to go back: the screen of an AMD machine stays black at the start, or
  `abmlevel` does not read 0, or the panel shows `panel_power_savings`.

## Checks

- A copy at `0571be4` with the files of this change, committed, then rebased on `6d21e18`:
  the conflict of `tests.md` resolved as above. On it, the fast checks,
  `task --dir .. check`: exit 0, "all checks passed!"; the unit tests,
  `task --dir .. test:unit`: exit 0; nix-unit 101/101, the Python tests 20 "OK" and 8 "OK",
  the 16 Go packages "ok". Then the fast checks on a copy at
  `0571be4` with the files of this change and this report: exit 0.
- In the tree itself the evaluation stops while `modules/graphics/amd.nix` and
  `tests/machine.nix` are not tracked by Git, since the flake reads `git+file:`; the commands
  of `/consegna` add them, and leave `../armorer/` out.
- Only CI shows the step of `test:host` on the whole of `vader`, in the job `VM (hosts)` of
  `.github/workflows/monados.yml`, after the merge: `amdgpu` loaded by `modprobe`, and
  `abmlevel` at 0. Its red reads `abm-level-of-amdgpu is -1, not 0` when the parameter is
  missing, and an empty value when the driver does not load.

## Verified

- Verified: the two lines of `power.md` against `defaults.conf` of TLP 1.10.2, `tests.md`, ADR
  0005 and the design; the rebase on `6d21e18`, with the fast checks and the unit tests.
- Not verified: a real AMD panel (ADR 0008); the reload of `amdgpu` with -1, a risk of ADR
  0016; the step on the whole host, left to CI; `main` past `6d21e18`, which `/consegna` reads
  again.

## Way back

- Revert the commit: the release after it drops the parameter, from the start that follows.
  The revert also takes ADRs 0013 to 0015 and 0017, the open points of the later increments,
  the lines of the bars and the reports. To drop the parameter alone, a commit removes the
  import of `amd.nix` from `modules/graphics/default.nix`, with the test that holds it.
- Or the previous entry of the boot menu, at the next start, while it is among the last three
  (`modules/boot/loader.nix`, `configurationLimit = 3`). Nothing is kept on disk.

## Independent critique

- Level: full, because the run fixes the findings of a review at the full level. The critics
  of `/revisiona` attack the diff next.

No subagent ran: no critic at the full level, and no mutation trial, since no value,
condition or test changed.

## Sources

All read on 2026-12-19.

- The review `claude_docs/reports/reviews/2026-12-19-changes-5.md`; the code of each path, and
  `git diff 0571be4` of the pull request; `git diff 0571be4 origin/main` at `6d21e18`.
- TLP 1.10.2, `defaults.conf`, `linrunner/TLP` at the tag, read with `gh api`.
- Tools: `task` of the root, nix-unit 2.35.1 of the pinned nixpkgs, Nix of the machine, `git`,
  `gh`.
