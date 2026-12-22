<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of changes 6, 2026-12-22

- Skill: /implementa
- Commit read: `08b8de8`, the worktree `tlp-governor`.

## Agreed

- `claude_docs/reports/reviews/2026-12-22-changes-6.md`, finding 1, "ready with fixes".
  Level: full, as that review.

## Points

A two-way door: tests and one line of a doc. No module changes.

| # | Done | Files | Proof |
| --- | --- | --- | --- |
| 1 | yes: a desktop with `cppc` started `disable`, `guided` or `passive` keeps the governor | `modules/power/tests.nix` | 19/19; the three faults below, 18/19 each, red by this test alone |
| M | yes: so does a desktop with two Intel processors without HWP | `tests.nix` | red with M3 and M5, 18/19 |
| doc | yes: the edge cases name both | `claude_docs/code/modules/power.md` | 1598 of 1600 words |

- The three faults of finding 1: the gate as `if report.cppc then startsActive else
  !cfg.battery`; a desktop with `cppc` only when active; a passive desktop left out.
- Two departures from the text of the review, each from the mutation trial:
  - its test built the desktop from a laptop, whose report says `laptop`: now the form is
    `desktop` (M6);
  - it tried one mode, "one mode that is not `active` kills both": now three, as for the
    laptop (M4).
- `machineWith` builds both kinds of machine, so `laptopWith` changed: eighteen more wrong
  gates, of the increment and of its trial, were run again on the final tests, all red.
- Reverted alone with this in place, increments 4, 5 and 6 have no conflict in the code, and
  the tests of `power` and `graphics` are green. 1 and 3 stop on the tests alone, as on the
  default branch.

## Mutation trial

Six faults on the test as the review wrote it, each run again on the final tests.

| # | Fault | Result |
| --- | --- | --- |
| M1 | no governor where Dynamic Boost is on | killed |
| M2 | no governor on a desktop with Intel without HWP | killed |
| M3 | the same, on a real machine only | survived; accepted, now red, 18/19 |
| M4 | no governor on a desktop started `disable` | survived; accepted, now red, 18/19 |
| M5 | no governor on a desktop with two processors | survived; accepted, now red, 18/19 |
| M6 | no governor on a desktop by form, with `cppc`, not active | survived; accepted, now red, 18/19 |

Two known faults still pass, kept:

- the last processor read in place of each: finding 4 of the review, no fix;
- every `amd_pstate=` asked to be `active`, not the last: found by the author in the review
  and left out of its report. It differs for a laptop given another mode, then `active`,
  which nothing writes; it would lose speed on mains, never crawl on battery.

## Surface

None: nothing a machine runs changes.

## Rollout

Nothing of this fix reaches a machine. For the increment, the "Rollout" of
`2026-12-22-implementation-the-two-tlp-profiles-at-their-extremes-2.md` stands, as finding 3
of the review corrects it: the signal to go back is for an AMD laptop alone.

## Checks

- In the worktree: the fast checks exit 0; the unit tests exit 0, nix-unit 177/177.
- Merged in a scratch copy with `origin/main`, `da3a630`: no conflict, 195/195.
- Only CI runs the slice, `VM (slices)`, and `vader`, `VM (hosts)`: unchanged by this fix, and
  neither reads a governor.

## Verified

Each proof above. Not verified: any real processor (ADR 0008).

## Way back

Revert the commit: only tests and a doc go back.

## Independent critique

- Level: full. No new review: the fixes of a review "ready with fixes".
- Critic: none; the mutation trial alone, a general-purpose agent.
- Trials: 6 faults: 2 killed, 4 survived; each survivor rerun, red on the final tests.
- Count M: 4 findings: 4 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 116898 tokens, 5 minutes.

### Brief

```text
You run a mutation trial: you make small faults in a change, and say which test sees each one. You work only in your scratch folder, `/home/andreaaazo/.claude/jobs/f2b4ee94/tmp/trial/`. Write nothing anywhere under `/home/andreaaazo/Dev/monad`, use no `WebFetch`, run no virtual machine, no long test and no build of a system, start no subagent, stop only the programs you started.

## The work

`trial/base` is a copy of the work, staged in a Git folder of its own; the project is its folder `monados/`, a NixOS flake. Read first, from `base/monados/`: `CLAUDE.md`; "Subagents" of `claude_docs/critique.md`; `claude_docs/decisions/0013-*.md` and `0032-*.md`; `claude_docs/reports/reviews/2026-12-22-changes-6.md` up to its "Independent critique"; `modules/power/governor.nix`, `modules/power/report.nix`, `modules/power/tests.nix`.

`governor.nix` gives TLP `CPU_SCALING_GOVERNOR_ON_AC = "performance"` and `CPU_SCALING_GOVERNOR_ON_SAV = "powersave"` behind a gate: with no battery, always; with a battery, only when every processor of the hardware report lists `cppc` and the last `amd_pstate=` of `boot.kernelParams` is `active`. The change under trial adds one test, `testHoldsTheGovernorOfADesktopStartedPassive`: a desktop with `cppc`, started `amd_pstate=passive`, keeps the governor.

The owner's rule for the tests (ADR 0032): representative machines, realistic hardware, edge cases that matter, never the full product of the facts.

## The trial

Four to six small faults in `governor.nix`, `report.nix` or what they read, one at a time, each in its own copy of `base`. Choose those a person could make at the next change of these files, that look harmless, and that change what a machine a deployment can have gets. At least three concern the branch with no battery: a fact that the gate reads for a laptop, or another fact of the machine (its maker, cards, form, virtual or not, number of processors, the settings of its role, the kernel parameters), asked of a desktop.

Not these, already tried and red: `governor.nix` not imported; `cppc` alone; the mode alone; the first mode in place of the last; `any` for `all`; the fallback `null` made active; desktops only; every machine; `_ON_BAT` for `_ON_SAV`; `schedutil` for `powersave`; the assertion removed; "not passive" for "active"; the active mode asked of every desktop; the gate as `if report.cppc then startsActive else !cfg.battery`; the governor withheld from a desktop started passive; the form of the report in place of `cfg.battery`; the gate without `cfg.enable`. Already known to survive, and kept: `lib.last cpus` in place of every processor; every mode active in place of the last.

Run the tests of the slice, about ten seconds, after `git -C <copy> add -A`, at most four copies at once:

    /home/andreaaazo/.claude/jobs/f2b4ee94/tmp/bin/unit <copy>

The unchanged copy gives 18/18: check it once. For a survivor, run every unit test too, about a minute: `/home/andreaaazo/.claude/jobs/f2b4ee94/tmp/bin/unit <copy> ''`.

## Return

At most 300 words. For each fault: its number, the file and the exact edit, the count of the tests, and "killed by <test>" or "survived". For each survivor: which machines get something else and whether one is a machine a deployment can have today, whether what TLP or the kernel does there changes, whether a job of CI would show it, and the smallest test that would kill it, tried on your copy. Say what you could not run. Do not judge the work.
```

### Reply

````text
Unchanged copy: 18/18. The copies are `trial/m1` to `trial/m6`. Survivors also pass every unit test, 176/176.

In `governor.nix`, `D` is `!cfg.battery`.

| # | Exact edit | Slice | Result |
| --- | --- | --- | --- |
| M1 | after `cfg.enable`: `&& !config.hardware.nvidia.dynamicBoost.enable` | 17/18 | killed by `testHoldsTheGovernorOfARecentLaptopWithAmd` |
| M2 | `D && !report.passiveIntel`; new in `report.nix`: any `GenuineIntel` without `hwp` | 17/18 | killed by `testHoldsAVirtualDesktopWithIntel` |
| M3 | M2, only if `detected.virtualisation.none.enable` | 18/18 | survived |
| M4 | `D && lib.last ([ null ] ++ modes) != "amd_pstate=disable"` | 18/18 | survived |
| M5 | `D && report.single`; new in `report.nix`: `lib.length cpus == 1` | 18/18 | survived |
| M6 | `D && !(report.desktop && report.cppc && !startsActive)`; new in `report.nix`: form is `desktop` | 18/18 | survived |

**Who loses both keys** (effects read in the sources, not run)

- M3: real Intel desktops without HWP; possible today. With `intel_pstate` the floor of 100 still holds mains; only a `power-saver` by hand changes. Without that driver, mains falls to `schedutil`.
- M5: two-socket desktops, unless all `cppc` and active; possible today. Without `intel_pstate`, mains falls to `schedutil`.
- M4: desktops started `disable`: `schedutil` on mains. Not today: nothing sets that mode.
- M6: desktops by form, with `cppc`, not active: `schedutil`. Not today. It passes because the new test's machine reports `laptop`.

**CI:** no job would show them. `vader`'s TLP settings are identical in all six; the slice's VM test has a battery and no `cppc`.

**Killing tests**, tried: 19/19 on the unchanged code, 18/19 on each survivor (`trial/z0`, `z3` to `z6`).

- M3 and M5: one new desktop, `cpus = lib.replicate 2 { features = [ "aes" ]; vendor_name = "GenuineIntel"; }`, no battery, expects `desktop`. Two `zen` do not kill M5.
- M4 and M6: the new test over `disable` and `passive`, with `system.form_factor = "desktop"`.

Not run: real hardware, virtual machines, `flake check`.
````

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| M1, M2 | Killed | rerun: 18/19, 17/19 | |
| M3 | Accepted, killed with M5 by one desktop, as proposed | rerun: 19/19 on the code, 18/19 on the fault; a real desktop can have it today | work: ADR 0013 names Intel without HWP, and only virtual desktops had it |
| M4 | Accepted, with `guided` too, as the laptop has | rerun, the same counts | held: `.claude/skills/revisiona/checklist.md`, "it runs on each value of the settings that gate what it checks" |
| M5 | Accepted, with M3 | rerun, the same counts | held: `claude_docs/critique.md`, "in every branch of the condition": the number of processors is read for a laptop |
| M6 | Accepted: the form is `desktop` | rerun, the same counts | held: `.claude/skills/revisiona/checklist.md`, "the kind of machine it is for" |

No proposal: the case for this class was asked and added in the review, the same day.

### Rebuttal

None: no finding was rejected.

## Sources

All read on 2026-12-22: the review; ADRs 0013 and 0032; `modules/power/` on `08b8de8`; `task`,
nix-unit 2.35.1.
