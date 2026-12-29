<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Incident disks-mute red on main, a leg that opens late stays out, 2026-12-29

- Skill: /sre-indaga
- Commit: `c200ddaa`, the red run; read at `2481a2a8`.
- Severity: SEV 2: `disks-mute` red on `main`, #460; level full: the fix touches `modules/disks/`.

## Summary

- A defect of `main` since #428: a disk that wakes 60 to 90 seconds after the start asks is left out, though the start
  still waits for it. A server of two disks then runs its system on one, or keeps its fast data closed.
- Root cause: a limit of 60 seconds inside a question of 90. Fixed here: one time, 90.

## Impact

Red in 3 of 27 runs of `main` since `ce80a7de` (#451): 52027194924, 52029570920, 52054880668; and on one pull request,
52026917256. `stable` waits.

## Way back

None needed: no server in use.

## Timeline

UTC (`gh`, git).

- 2026-12-26 17:36: `bfc65e43` (#428) puts the 60 inside the 90. 23:29: #451 makes the test look for a leg left out.
- 2026-12-27 00:04: red on the pull request; 00:14, 00:37, 04:33: on `main`. 00:34: #460 opens by itself.

## Root cause

A *leg* is the part of an array on one disk. The last start of `disks-mute` silences disk `b` for 70 seconds, then
expects both its legs in. Job 160866135364, seconds of the kernel:

- 4.4: `integrity-system-1` is open; the disk goes mute.
- 8.2: `waiting up to 90 seconds for …virtio-b`.
- 62.9: `udevadm[91]: Timed out for waiting devices being initialized`.
- 77.9: the disk answers, `integrity-fast-1` opens.
- 78.0: `integrity-fast-1 is not here…: this start leaves it out`; `/dev/md/fast` has 1 drive of 2, and never starts.

1. The question of that leg had failed 15 seconds before it opened: `udevadm wait --timeout=60` ended first, inside
   `timeout 90` (`arrays.nix`).
2. ADR 0124 chose 60 for a disk that does not appear; ADR 0133 put 90 around it and kept it.
3. Root: two limits on one wait, and no one asked what happens between them.

- **Trigger**: chance. The test silences the disk after a number of bytes: here, between its two legs.
- **Reproduced** in a VM, the disk silenced as its legs open: both out at 63.8. With the fix both open at 78.2, and the
  arrays run on two disks.
- **Refuted**: a read that failed once open; a slow runner (the leg opens as soon as the disk answers).
- **Tests**: the `udevadm` of `test-disks-arrays` answered at once, and the test asserted `--timeout=60`.
  `disks-spares` has a disk 45 seconds late, within both limits.
- **The skill**: `/progetta`; its design says "90 s, one clock; opening still 60". Proposed after "is a row of its
  Risks", waits for the user: "A limit put around a step that has one of its own: the design says what happens
  between the two, and a trial stops there."

## Detection

`disks-mute`, 7 hours after the merge. The unit test should have.

## Fix

Drivers, options, risks: ADR 0162. The search: `udevadm wait` has no limit by default, and `timeout` kills it with its
group (tried).

- **Chosen**: one limit around the whole question. It loses 30 seconds at each start with a dead disk.
- **Runner-up**: 60 while the disk is absent: it cures these reds and keeps those starts short, but a disk that appears
  late stays out.
- **Reverting** #428: a mute disk stops the server again.
- **Door**: two-way. **Replayed**: the wait goes on past 62.9, the leg opens at 77.9, both arrays start: green.
- systemd waits 90 seconds too, for an absent partition; a test, 300. With the 90, in a VM: both end at 93.7, the
  system starts on one disk at 94.4.

Actions, all in this commit:

1. `arrays.nix`: no limit inside, the number written once.
2. `arrays-test.nix`: the regression test.
3. `disks-grown` and `disks-halves`, at 766 and 718 seconds of 900, get 1200; `disks-halves` waits 90 for a device.

To decide, answered by the manager session, for the user: the 30 seconds, yes; ADR 0162, yes; the line, to the user.

The same fault is in `monad-disks-return`, by its code (`start.md`): next work.

## Regression test

`test-disks-arrays`: a `udevadm` that opens the leg after 70 seconds, if it may wait so long. Red on `2481a2a8`: "a fast
leg that opens after 70 of the 90 seconds is left out". Green with the fix.

## Lessons

- Badly: a test that asserts a flag holds its fault in place.

## Independent critique

- Level: full, because the fix touches `modules/disks/`, a critical part.
- Critic: `.claude/agents/critic.md`.
- Count A: 5 findings: 5 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 203k tokens, 6 minutes.
- Count B: 4 findings: 4 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 185k tokens, 5 minutes.
- Trials: M, six faults, 2 survived: 1 accepted, 1 rejected. Five more by the author, each red. 78k tokens, 6 minutes.

### Brief

To both: "Read first: `CLAUDE.md`, `claude_docs/principles.md`, `claude_docs/critique.md`, […] `mute.md`, […] ADRs 0124,
0133 and the new 0162. The work: the postmortem […] and the fix that ships with it […]. The request, as given: find the
cause of the red run […], 'the time of udevadm wait (60 s) inside the question of the start (90 s) in arrays.nix: cause
proven first, one time only for the whole question, report and fix in one commit'. […] Find what is wrong. Each finding
with evidence anyone can rerun. Is the cause the root, or a symptom?"

- A, the first half of the checklist: "Follow every wait of the start of a server around this one, in each state a disk
  can be in (absent, blank, open late, mute, half open), and every place that reads what this unit leaves."
- B, the second half: "Check each fact of the report, its numbers, times, runs and quotes, against its source […]. Does
  the regression test fail for the reason it names, and only then? Does each test in virtual machines […] still fit its
  limits, and does any of them expect the old times?"
- M: "make four to six faults in `arrays.nix`, one at a time, each alone. Choose them in the part that asks each leg and
  judges its answer".

### Reply A

- Given: the uncommitted diff, the postmortem, ADR 0162 and the bar. Not given: the author's VM trials, so "Reproduced in a VM" and "Replayed" cannot be rerun.
- Tools: Read, Bash, WebSearch (unused), SubagentHandback.

**Cause:** root, not symptom. Three failed jobs show `udevadm` giving up at about 63 s, then the leg opening at about 78.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | A leg that opens just before 90 s, too late to answer, now makes its whole disk mute, so its other leg, which had answered, is dropped too and the system runs on one disk; the old script kept that leg. | important | `arrays.nix:71`. Both scripts with stubs, clock divided by 10, `fast-1` opening at "89 s": old assembles `system-0 system-1`; new only `system-0`, and writes `disk-1 out`. No test or ADR risk names it. | reproduced, scaled | A test where that system leg stays in, or the ADR accepting the loss |
| 2 | "One time, no limit inside" is false for a disk that appears late: systemd's own 90 s wait for its partition starts 60 ms before the unit. Raising `seconds` would silently not help such a disk. ADR 0162 rejects `--timeout=90` for this same race. | important | Job 160866135364: "Expecting device …virtio-b-part3" at 3.081, unit at 3.143. `integritytab` (`server.nix`) sets no device timeout; no real host overrides `DefaultDeviceTimeoutSec`; `mute.md` "The limits" omits it. | times verified, effect inferred | A partition appearing after 90 s that still opens with `seconds` raised |
| 3 | The impact is overstated: no red run I read shows "runs on one, its fast data closed" together. | minor | 160866135364: `md_system` "active with 2 out of 2", fast closed. 160874268415 and 160957234381: system leg out, `/persist/fast` mounted. | verified | A red log with both |
| 4 | The count omits an earlier red with the same signature, on a pull request, so 00:14 is only the first on `main`. | minor | Job 160864715944, run 52026917256, ended 00:04:49: timeout at 63.4, `system-1` left out at 78.4. | verified | A different cause there |
| 5 | `disks-mute` still reaches the late opening only by chance, so its green proves little; the certain proof uses a stubbed `udevadm`. | minor | `mute.nix` and `muted` are unchanged. | verified | A start that always silences the disk between its legs |

Dropped: 1 minor (the report is over its 800 words).

- **Runner-up:** 60 s while the partition is absent, 90 once it exists. It cures all these reds, where the partitions were there, and spares 30 s at every start with a dead disk. It loses only on a disk that appears after 60, which no run shows.

**Right as it is**
- `udevadm wait` has no default limit; pinned coreutils 9.12 `timeout` returns 137 and leaves no child (tried).
- A leg that never opens stays missing alone, not mute.
- 90 + 15 fits the unit's 120, with 15 left; LUKS has 150.
- The trial guard does not count against the version that started.
- Test limits: `boot-halves` 620 of 900 s, `boot-server` 559, `disks-joined` 379 of 600: room for 30 s more per absent disk.
- `monad-disks-return`: four mute disks at 15 s do pass its 50.
- Two-way door; no stored data changes.

### Reply B

- Given: the uncommitted diff, the draft report, ADR 0162 and the bar. Not given: the author's VM trials ("Reproduced", "With the fix") and the five faults, so I could not check those. The brief states no verdict.
- Tools: Read, Bash, WebSearch (unused), SubagentHandback.

No blocking or important finding. The cause is the root, not a symptom.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | The shipped test, on the old script, does not fail with the sentence "Regression test" quotes: it stops at its first block with "a disk that answers with an error, or that does not open, is called mute", though none was; only the reminder is missing. | minor | Scratch copy with `arrays.nix` of `2481a2a8`, `nix-build`; the quoted sentence appears only once I move the late case first. | reproduced | A run of the shipped test on `2481a2a8` that prints the quoted line |
| 2 | "The first red" at 00:14 is not the first: a pull request that holds #451 failed the same way at 00:04, so "3 of 27" is true only of `main`, which the report does not say. | minor | Run 52026917256, job 160864715944: `udevadm` times out at 63.4, `integrity-system-1` opens at 78.3 and is left out; `git merge-base --is-ancestor ce80a7de c6079d79` succeeds. | verified | That commit lacking #451 |
| 3 | A leg that opens after 60 seconds and has not answered by 90 now takes its whole disk out, where before its other leg stayed in; ADR 0162 does not list this cost. | minor | Added case, `fast-1` late then mute: the old script starts `system` on both disks, the new one on `system-0` alone. | reproduced | A line of the ADR that accepts it |
| 4 | The report is over its 800 words. | minor | `wc -w`: 814, about 809 without the critique. | verified | A raised budget |

- Runner-up: 60 seconds while the disk is absent, else 90. It fixes all four reds, where the other leg of the disk was already open, and keeps a start with a dead disk at 63 s. It loses only on a disk that appears late, which no run has shown, and on the request for one time.

**Right as it is**
- The kernel times of job 160866135364, and the same cause in the other two jobs.
- 27 finished `disks-mute` jobs on `main` from #451 to run 52570810990, three red.
- The merge and issue times; 718 and 766 s.
- systemd v262.2: `udevadm wait` has no limit by default. coreutils v9.12: `timeout` signals its whole group.
- The late case, run alone, fails on the old script for the reason it names.
- Without `[[ -e $leg ]]` the test fails; the shipped test passes, at load 45.
- VM limits, by my count of starts with a disk absent, 30 s each: `disks-halves` about 808 s and `disks-grown` at most 856, of 1200; `disks-joined` 439 of 600; `boot-halves` 710 and `boot-server` 649, of 900.
- I found no step in either `vm-test/` that expects the old 60 or 63 s.
- `disks-closed` is red at 901 s without this change, and by its code starts with no disk absent.
- `monad-disks-return`: 15 s a mute disk, in turn, within 50, as the open point says.
- No new service, privilege, port or dependency.

### Reply M

Six faults: four caught, two survived. The unchanged copy passes, and `arrays.nix` is restored (identical to the worktree's). No run hung, and no permission was refused.

| # | Change (before → after) | Result |
| --- | --- | --- |
| M1 | `if ((status == 0)); then said[$leg]=…; elif ((status == 137))` → `said[$leg]=…` always, then `if ((status == 137))` | **survived** |
| M2 | `kill "$reminder" 2>/dev/null \|\| true` → without `\|\| true` | caught, with no message: only `builder failed with exit code 1` |
| M3 | in `remind`, `*"${disks[$leg]} "*` → `*"${disks[$leg]}"*` (space dropped) | **survived** |
| M4 | the `kill "$reminder"` line removed | caught by ShellCheck when `start` builds, before the test runs: `SC2034 (warning): reminder appears unused` |
| M5 | `kill "$reminder"` → `kill -0 "$reminder"` | `another disk, chosen in the menu: the screen does not say whether the menu was heard`. The stray line `waiting up to 90 seconds for .` comes from a reminder left running, so the failing row may depend on timing |
| M6 | `((status == 137)) && [[ -e $leg ]]` → `((status != 0)) && …` | `a disk that answers with an error, or that does not open, is called mute` |

Survivors (from reading the code, not run):

- **M1**: a leg that prints its `--examine` and then hangs on the superblock copy keeps its answer, so if no other leg holds the array, the server assembles from a disk that hangs instead of leaving it out. The `dd` stub cannot show this: `mute` hangs the leg's first read, so its output is always empty.
- **M3**: a late disk whose name is contained in that of a late disk already listed (`disk-1` after `disk-10`) is missing from the "waiting" line. Only the message is wrong, and no `by-id` name in today's `host.nix` files contains another.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1, B3 | accepted: a risk of ADR 0162, and a case of `test-disks-arrays` that holds it | ADR 0133: the disk fails, not the leg. A leg that is there and silent cannot be told from a mute disk; the return adds it back | `work:` a rule for a mute disk now meets a late one |
| A2 | accepted: `mute.md` and ADR 0162 name the limit, `disks-halves` has it | VM with `systemd.default_device_timeout_sec=90`, a disk absent: both end at 93.7, switch at 98.3; the tests of NixOS set 300 (`test-instrumentation.nix`) | `held:` `.claude/skills/progetta/SKILL.md`, "each part that shares that limit" |
| A3 | accepted: "or" | the three logs | |
| A4, B2 | accepted: Impact, Timeline | `gh run view 52026917256`: `pull_request`, red at 00:04:49 | |
| A5 | accepted, left: "Not verified" says it | the unit test reaches it each time | |
| B1 | accepted: the late case runs first | the shipped test on `2481a2a8` now prints the quoted line | |
| B4 | accepted: cut | `wc -w` | |
| M1 | accepted: a leg that says its place, then gives no answer | the fault put back: "a disk that says its place, then gives no answer, is used" | |
| M3 | rejected | the names in `hosts/` are `nvme-r2d2-first`, `nvme-r2d2-second`, `ata-vader-bulk`, `nvme-vader-main`: none holds another | |

### Rebuttal

None owed: no blocking finding, and no important one rejected.

## Sources

- `gh`, 2026-12-29: jobs 160864715944, 160866135364, 160874268415, 160957234381; run 52570810990 for the times.
- systemd v262.2, `udevadm-wait.c` 35, 235–239, 431–432; coreutils v9.12, `timeout.c` 240–250, 571–572.
- Not verified: the long tests whole, left to `main` (`disks-mute` meets a late leg only by chance); a real disk.
