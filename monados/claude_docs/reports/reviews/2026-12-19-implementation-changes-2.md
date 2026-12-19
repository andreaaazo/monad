<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of changes-2, 2026-12-19

- Skill: /implementa
- Commit read: `0571be4`, with the changes not yet committed: increment 1, "Colours", of
  `claude_docs/reports/designs/2026-12-19-the-two-tlp-profiles-at-their-extremes-2.md`, written
  by `claude_docs/reports/reviews/2026-12-19-implementation-the-two-tlp-profiles-at-their-extremes.md`,
  what the runs of that design wrote in `claude_docs/`, the line of `/progetta`, and the line of
  the checklist of `/revisiona` that the review accepted. Not part of this change, from other
  sessions: `hosts/vader/host.nix`, `claude_docs/topics/ci/renovate.md` and the worktree
  `../.claude/worktrees/sre-indaga-memory-benchmark`.

## Agreed

- `claude_docs/reports/reviews/2026-12-19-changes-2.md`, findings 1 to 6, with the fixes it
  chose. One review, so one run.
- Level: full. The run fixes the findings of a review at the full level, so it has that level
  ("The level of a run", `claude_docs/critique.md`). `/revisiona` attacks the diff next.
- Findings 2, 5 and 6 are about sentences of the earlier report, which the body of the pull
  request would repeat. A report is never rewritten: this one holds them right, for the whole
  pull request, and `/consegna` reads it.

## Points

Every point is a two-way door: text and docs. A revert gives back what was there before.

| # | Done | Files | Proof |
| --- | --- | --- | --- |
| 1 | yes: the description of `monad.graphics.enable` ends with "The built-in panel of an AMD card keeps its colours faithful: ABM, which dims its backlight at their cost, stays off", and the page is written again | `modules/graphics/options.nix`, `docs/options.md` | the docs check, `docs:check` of `monados/Taskfile.yml`, red on the page as it was (exit 201, the one line of the description), then green: `task --dir .. docs` changed that line alone, and not `../CONTRIBUTING.md` |
| 2 | yes: "Checks" below says what the step of `test:host` shows, the value the driver holds, and that it reads no unit after the load | this report | `core/vm-test/steps.py`, `main()`: no check of the failed units between `PANEL` and the reboot |
| 3 | yes: `graphics.md` says that the unit test does not vary hibernation nor `cppc`, and that `test:host` sees a condition on them only while `vader` has hibernation and no `cppc` | `claude_docs/code/modules/graphics.md` | `hosts/vader/host.nix:30`; the evaluation of `vader` under both conditions, in the earlier report: no parameter |
| 4 | yes: `tests.md` says that the step reads `abmlevel` at 0; in ADR 0016 the line of `test:host` is a bullet of its own | `claude_docs/code/tests.md`, ADR 0016 | `PANEL` reads `/sys/module/amdgpu/parameters/abmlevel` |
| 5 | yes: "Way back" below | this report | `modules/boot/loader.nix`, `configurationLimit = 3` |
| 6 | yes: "The pull request against `main`" below | this report | `git diff 0571be4` of each path |

### The pull request against `main`

- Code: `modules/graphics/amd.nix`, new, `amdgpu.abmlevel=0` whenever the slice is on; its
  import in `modules/graphics/default.nix`; in `modules/graphics/tests.nix`,
  `testKeepsTheColoursOfTheAmdPanelOnEveryMachine`, on twelve machines; in
  `core/vm-test/steps.py`, the step `PANEL`; in `modules/graphics/options.nix`, the sentence of
  the description, and its line in `docs/options.md`.
- Docs of the code: `graphics.md` gains the file, the parameter and why it has no condition,
  its tests, the facts the unit test does not vary, and a check for the first AMD notebook; it
  removes no line of `main`. `power.md` names ADR 0016 for ABM. `tests.md` names the step and
  the count of 100 tests.
- Docs of the design, by finding 11 of
  `claude_docs/reports/reviews/2026-12-19-design-the-two-tlp-profiles-at-their-extremes-3.md`:
  ADRs 0013 to 0017, the status of 0010, their lines in the register, the open points of
  `power.md` and `tests.md` for the later increments, the designs, the reviews and the reports
  of the implementation, the line of `.claude/skills/progetta/SKILL.md` and the line of
  `.claude/skills/revisiona/checklist.md`.

## Surface

- This run: none. The system of `vader` is the same derivation with the description as it
  was and as it is (`/nix/store/5zn0684wvz8b0i96xz5k8gnapzw4b4j7-nixos-system-vader-27.05.20261216.23bf328.drv`,
  with `system.configurationRevision` held at `null`).
- The pull request: one entry, `amdgpu.abmlevel=0` on the command line of the kernel of every
  machine with the graphics slice, as the earlier report shows. Need: the colours of an AMD
  panel (ADR 0016). Threat: a program of `root` that turns ABM on; at 0 the driver creates no
  file to do it. Test: the unit test, and the step of `test:host`.

## Rollout

- It reaches a machine with the next move of `stable` and `nh os switch`
  (`claude_docs/topics/release.md`). The parameter is in the new entry of the boot menu and
  applies at the next start; until then a loaded `amdgpu` keeps -1. Nothing restarts.
- Checks after the next start, read-only:
  - every machine: `grep --only-matching --fixed-strings amdgpu.abmlevel=0 /proc/cmdline`;
    on `vader` the only one, since its card is `bochs`;
  - an AMD card: `cat /sys/module/amdgpu/parameters/abmlevel` reads 0 (`amdgpu_drv.c:914`);
  - an AMD panel: `find /sys/class/drm/card*-eDP-*/ -maxdepth 2 -name panel_power_savings`
    prints nothing (`amdgpu_dm.c:7585`, `:7729-7730`).
- The signal to go back: the screen of an AMD machine stays black at the start, or
  `abmlevel` does not read 0.

## Checks

- The fast checks, `task --dir .. check`: exit 0, "all checks passed!". The unit tests,
  `task --dir .. test:unit`: exit 0; nix-unit 100/100, the 20 tests of Python, the Go tests
  "ok". Both in a clone at `0571be4` with every uncommitted file, this report among them.
- In the tree itself the evaluation stops while `modules/graphics/amd.nix` is not tracked by
  Git, since the flake reads `git+file:`; the commands of `/consegna` add it.
- Only CI shows the step of `test:host` on the whole of `vader`, in the job `VM (hosts)` of
  monadOS after the merge: the value the driver holds once `modprobe` loads it, 0. It reads no
  unit after the load, and the reboot that follows unloads the driver. Its red names
  `colours-of-the-amd-panel`, with the value it read.

## Verified

- Verified: the docs check red on the page as it was and green after the docs task; the
  system of `vader` the same with either description; each line changed against its code.
- Not verified: the description as a person reads it on the generated page, beyond the line
  of `docs/options.md`; the rest as the earlier report says (a real AMD panel, ADR 0008; the
  step on the whole host, left to CI).

## Way back

- Revert the commit: the release after it drops the parameter, from the start that follows.
  Or the previous entry of the boot menu, at the next start, while it is among the last three
  (`modules/boot/loader.nix`, `configurationLimit = 3`): it brings back the whole previous
  system, not only the parameter. Nothing is kept on disk.

## Independent critique

- Level: full, because the run fixes the findings of a review at the full level. At the full
  level the critics of `/revisiona` attack the diff: no critic ran here.
- Mutation trial: none. This run changes no value and no condition that a unit test holds:
  one sentence of a description, which the docs check holds and was seen red without its
  page, and docs. The trial of the parameter is in the earlier report.

## Sources

- The review `claude_docs/reports/reviews/2026-12-19-changes-2.md`, and the code of each path
  it names, at `0571be4` with the uncommitted changes, read on 2026-12-19.
- `monados/Taskfile.yml` and `scripts/docs`, for the docs check and the docs task.
- Linux v6.18.68: `amdgpu_drv.c`, `amdgpu_dm.c`, as the earlier report read them.
- Tools: `task` of the root, nix-unit 2.35.1 of the pinned nixpkgs, Nix of the machine.
