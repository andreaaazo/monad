<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Incident monadOS red on main, a test unplugs a disk QEMU cannot, 2026-12-22

- Budget: 1500 words (the user decided, 2026-12-22)
- Skill: /sre-indaga
- Commit: `06ddb70`, `main` on 2026-12-22 at 16:39 UTC.
- Severity: SEV 2: `monadOS Gate` is red on `main`, issue #179; no system was hurt.
  Level full: the fixes touch `modules/disks/` and `../.github/`.

## Summary

- A: `VM (slices)` is red since #175: `disks-server` asks QEMU to unplug a disk, QEMU
  refuses, the test drops the refusal and waits until its timeout. Two more faults wait
  behind it.
- B: the pull requests of Renovate do merge alone, but one for each run of Renovate: each
  merge leaves the others behind `main`, and only Renovate rebases them.
- No system hurt; the 30 commits after `39156db` are held from `stable`.
- A's corrections are in increment B of the server's disks, not merged; B's is chosen.

## Impact

- Systems: none. `stable` is at `39156db` (#154), release `monados-20261221.39156dbaf3ab`.
- CI: `monadOS Gate` red since 2026-12-21 04:31 UTC, first by the incident of that day; by
  A alone since 2026-12-22 01:26 UTC, six runs in a row.
- Dependencies: at 16:54 UTC #169 had waited 17 hours and #187 12, green.

## Way back

None needed: `stable` did not move, and no host has the server layout (ADR 0039).

## Timeline

UTC, 2026-12-22, from `gh run view`, `gh pr list` and issue #179.

- 00:17: #175 merged, `5a6da69`, with `disks-server`; a later merge cancels its run.
- 00:43: ISO of run 50929463946 fails by the last fault of the incident of 2026-12-21,
  which #176 had corrected at 00:27; #179 opens.
- 01:16: run 50937163004 on `33bae0d`: `disks-server: failed in 901 s`, the first by A.
- 02:02, 02:42, 03:24, 04:49, 12:44: the same in the next five completed runs.

## Root cause

### A: the unplug

1. The last step is `waiting for failure: test -e /dev/disk/by-id/virtio-b`, until the
   timeout at 900 s, in all six logs. Verified.
2. The step before, `device_del b` (`vm-test/server.py:208`), left the disk: QEMU 11.1.2
   answers `Error: Bus 'pcie.0' does not support hotplugging`. Reproduced in a small VM
   of the pinned nixpkgs.
3. The test ignores what `send_monitor_command` returns (principle 11). Verified.
4. The machine is Q35, whose disks sit on `pcie.0`: `qemu-vm.nix:1344` adds `q35,smm=on`
   when the firmware requires SMM, and its default, `OVMFFull`, always does, even with no
   EFI boot. Verified by evaluation; the logs say `Q35`.
5. The review read that condition and wrote "the machine type is `pc`"
   (`claude_docs/reports/reviews/2026-12-21-modules-disks.md`); nobody evaluated it, and
   #175 said that neither test had run whole.

Behind it, found by the session of increment B and reproduced here:

- `server.py:242-244`: `btrfs filesystem show` stops at a file mounted read-only before
  the set (`ERROR: cannot access ...: Read-only file system`), so no devid is found; the
  check at line 265 then passes for the wrong reason.
- `server.py:97-99`: `sgdisk` without `--align-end` leaves 5240799 sectors, and
  `cryptsetup` refuses: `Device size is not aligned to requested sector size`.

- Root cause: a test merged with steps that had never run, one of which drops its refusal.
  Trigger: #175.
- The skill: `/revisiona`. Proposed for "Tests" of its checklist, with its case: "A test
  that sends a command outside the machine it tests, as to the monitor of QEMU, asserts its
  answer: dropped, a refusal shows only as a timeout." Yes (the user, 2026-12-22). For the
  steps never run, `/implementa` gains its line in increment B, by an earlier yes.

### B: one merge for each run

1. #169 and #187 are green, with auto-merge on, and `BEHIND`. Verified.
2. `main-branch` wants a branch up to date (`strict_required_status_checks_policy`), so the
   first merge puts the others behind. Each of the last four runs updated three branches,
   and one merged. Verified.
3. Only Renovate rebases them, at its next run: GitHub started the hourly cron 2.3 to 9.9
   hours apart, 5.4 on average, since 2026-12-17. Verified.
4. Until #59 the end of CI started Renovate too; #59 accepted the wait.

- Root cause: nothing rebases when `main` moves, only when a clock fires.
- Merging alone, and only up to date, is right; the hours of wait are not.

## Detection

- A: Alert commented on #179 half a minute after the gate, 7 after the job. What should
  have: the answer of QEMU, at the first run of the step.
- B: the user; nothing measures how long a green pull request waits.

## Fix

### Drivers

1. The cause goes, not its sign (principle 11).
2. `main` never receives what was not tested whole.
3. The fewest parts, supported (principles 8, 10), and the owner's pull requests not
   delayed.

### Options

| Option | 1 | 2 | 3 |
| --- | --- | --- | --- |
| Status quo | no: six reds; one merge a run (verified) | yes | — |
| A1 `remove` in sysfs | yes: a refusal fails the command (reproduced) | — | one line |
| A2 a `pcie-root-port` for each disk | yes, its answer asserted (inferred) | — | a port and a bus a disk |
| B1 Renovate after every merge | yes (inferred) | yes | about 20 runs a day; the owner's open ones fall behind (inferred) |
| B2 Renovate after its own merges | yes, unless another merge comes between | yes | one condition |
| B3 no branch up to date | yes | no | a setting |
| B4 a merge queue | yes | yes | not for the repository of a user (`github/docs`) |
| B5 the homelab timer | no: still one a run | yes | no such machine yet |

### Why it wins

- A1 loses realism: the guest detaches its own disk, so no test covers an unplug from
  outside. Accepted: R2 asks what the arrays do without the disk. A2 wins once a test must
  cover the slot.
- B2 (the user decided, 2026-12-22; ADR 0053) loses to B1 when another merge comes between:
  what is left waits for the cron. On the last four runs' times it would have emptied the
  queue in three, each merge about 7 minutes after the last.

### Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A fault past the three keeps `VM (slices)` red | each step tried in pieces by its session | only the whole run in CI |
| `sender` of a merge by auto-merge is not `monad-deps[bot]` | the `actor` of that push is (run 51053342987) | the first merge of Renovate after the change |
| A merge of the owner replaces a waiting run, then is skipped | `queue: max`, as in Labels | none: a hope until seen |

### Confirmation

- The regression tests below.

### Actions

1. Deliver increment B of the server's disks, which holds the three corrections (the user
   decided, 2026-12-22; shipped alone, their red would not mix with the increment's). Close
   #179 only once `VM (slices)` is green.
2. `/devops-implementa`: B2 in `../.github/workflows/renovate.yml`: `push` on `main`, and
   in the `if` of the job, for a push, only `github.event.sender.login ==
   'monad-deps[bot]'`: zizmor refuses `github.actor` (`bot-conditions`). With it: an
   assertion of `tools/maps` on that trigger, seen to fail without it, `task docs`, and
   `claude_docs/topics/ci/renovate.md`. A two-way door.

Today, by hand: "Run workflow" of Renovate merges one of the two.

## Regression test

- A: `disks-server`, in `VM (slices)`; no unit test starts a machine. In the small VM the
  disk stays with `device_del`, and goes with `remove`, the 200 synced writes kept.
- B: the assertion of action 2. Without it `task check` passes with the trigger removed
  (tried in scratch).
- Replayed: the red runs would pass the unplug; their green is not proven.

## Lessons

- Well: the time of each test (#154) named the culprit in one line; `stable` held.
- Badly: a condition read passed for a fact.
- Luck: no server is installed.

## Independent critique

- Level: full, because the fixes touch `modules/disks/` and `../.github/`, critical parts.
- Critic: `.claude/agents/critic.md`.
- Count: 7 findings: 7 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 134991 tokens, 3 minutes.
- Trials: none by subagents: one hypothesis for each fault survived the evidence.
- The numbers of its options are those of the draft: B1 is the same; B5 was added, B2 took its place as the choice, and what the draft called B2, B3 and B4 are B3, B4 and `workflow_run`.

### Brief

You are given the draft of a postmortem of the project monados (a NixOS flake inside the monorepo `monad`). Reply in at most 400 words, in the shape your definition gives.

#### The work
The draft, whole: `/home/andreaaazo/Dev/monad/.claude/worktrees/ci-red-disks-server/monados/claude_docs/reports/incidents/2026-12-22-monados-red-on-main-disk-unplug.md`. It is a draft: its sections "Independent critique" and "Sources" are not written yet. The request of the user, translated: "look at the CI, there are some reds to fix. Also, why do the dependencies not merge by themselves? Is that right? Investigate, and let us fix these CI errors."

#### The bar, read first
- In the worktree `/home/andreaaazo/Dev/monad/.claude/worktrees/ci-red-disks-server`: `monados/CLAUDE.md`, `monados/claude_docs/principles.md`, `monados/claude_docs/sources.md`, "Reports" and "An argued choice" of `monados/claude_docs/README.md`, phases 1 to 4 and the "Report" of `monados/.claude/skills/sre-indaga/SKILL.md`, `monados/claude_docs/topics/ci.md`, `monados/claude_docs/topics/ci/renovate.md`, `monados/claude_docs/topics/ci/github.md`, and `monados/.claude/skills/revisiona/checklist.md` (the scale of gravity, "Reversibility and blast radius", "Tests").
- The code it speaks of: `monados/modules/disks/vm-test/server.py`, `server.nix`, `server-nodes.nix`, `.github/workflows/renovate.yml`, `.github/renovate.json`, `.github/settings.json`, `tools/maps/templates/`.

#### The evidence you may rerun
- The logs of the red jobs: `/home/andreaaazo/.claude/jobs/37ee8eed/tmp/logs/`; the runs, pull requests and issue #179 with `gh` (only calls that read).
- The pinned nixpkgs: `/nix/store/5q9z4gxizaxcifgzyvg7nzccqi2chxm5-source`; QEMU: `/nix/store/drkpr65sh4062qysacgkcw9kbjif76lx-qemu-for-vm-tests-11.1.2/bin/qemu-system-x86_64`.
- The trials in a small VM, sources and logs: `/home/andreaaazo/.claude/jobs/37ee8eed/tmp/trial/` (`test.nix`, `test2.nix`, `trial.log`, `trial2.log`).
- The scratch copy with the change to the Renovate workflow: `/home/andreaaazo/.claude/jobs/37ee8eed/tmp/scratch`.
- The branch of increment B: `git show worktree-server-disks-b:monados/modules/disks/vm-test/server.py`, and its report `git show worktree-server-disks-b:monados/claude_docs/reports/reviews/2026-12-22-implementation-the-disks-of-the-server.md`.

#### The question
Find what is wrong. Each finding with evidence anyone can rerun. Above all: for A and for B, is the cause named the root, or a symptom? Does each step of the chain follow from its evidence? Would each proposed fix have ended the failure, or only moved it? What does starting Renovate after every merge into `main` break, cost or open (loops, races with a CI still running, the key that job holds, the event policy, the cancelled runs of the concurrency group, a merge that changes the workflow itself)? Is an option missing, or a claim without its source?

By words: no `WebFetch`, no long test (the small VM trial of 24 seconds may be rerun from a folder of your own under `/home/andreaaazo/.claude/jobs/37ee8eed/tmp/`; nothing longer), nothing written in any working tree, nothing written on GitHub.

### Reply

Given: the draft, the bar, the logs, the trials and branch B. Not given: its "Sources". I reran no VM and tried B1 nowhere. This runs past 400 words, to keep every important finding.
Tools: Read, Bash, WebSearch, SubagentHandback.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | "B1 loses on nothing" is false: it moves the wait onto the owner's pull requests, since each merge starts a bot merge about 6 minutes later that puts any other open one `BEHIND`. | important | Replay: #161 merged 14:04:13 with #159 open; plus 5m43s (run 51052220132 to #188's merge) is 14:09:56, inside #162's life, 14:09:36 to 14:12:20. `settings.json`: strict checks, `allow_update_branch: false`. | times verified, effect inferred | a day with B1 where no owner's pull request falls behind |
| 2 | B1's cost is understated: it fires on every merge, the benchmark bot's included, and each run can rebase every open Renovate pull request and restart its CI. | important | `gh pr list`: 12 merges from 00:03 to 02:40 UTC on 2026-12-22; the last four Renovate logs each touch three branches; the scratch diff's `push` has no filter. | verified count, inferred cost | a count of runs over a busy day |
| 3 | An option is missing: Renovate on the homelab by a systemd timer, which the project's doc names as the next step once gaps pass 3 hours. | important | `claude_docs/topics/ci/renovate.md`, "Open points"; absent from the options | verified | a decision that drops it |
| 4 | Nothing holds B1: remove `push`, regenerate the map, and the checks should pass, so "Regression test" for B is a hope. | important | `tools/maps/templates/workflows.tmpl` asserts the trigger of `monados-release.yml`, none for `renovate.yml` | read, not run | an assertion that fails without `push` |
| 5 | "A1 loses on nothing" contradicts the runner-up line: sysfs `remove` is the guest detaching its own disk, so the test no longer covers an unplug from outside, and the draft never says so. | important | Draft, "Why it wins"; branch B's `pull_under_writes` | inferred | a stated requirement that a guest-side removal meets |
| 6 | The choice has no risks and no confirmation, and its matrix cells give neither evidence nor sureness; "Replayed" for B1 is arithmetic on past times, not a run. | important | `claude_docs/README.md`, "An argued choice"; the draft's "Fix" | verified | those parts added |
| 7 | The 12.1-hour gap is not the hourly cron's: it starts at 19:37 on 12-16, before that cron reached `main` at 01:07 on 12-17; since then the longest is 7.9. | minor | `gh run list -w Renovate`; `renovate.md`, "Open points" | verified | none expected |

Two minor findings left out.

- Runner-up: for B, the homelab timer fixes the late clock itself, adds no run per merge and also brings new versions on time, which B1 leaves to GitHub's cron; it costs a key on a machine at home. For A, A2 keeps the unplug outside the guest.
- Right as it is:
  - A's cause is a root, not a symptom: all six logs stop at the same wait, on Q35, and `trial.log` holds QEMU's refusal.
  - A1 ends that failure: the trial's disk goes and all 200 lines stay; the draft rightly leaves the green to CI.
  - Increment B should fit the job's 60 minutes: about 39 today, plus at most 15 for `disks-partner`.
  - B's chain holds: one merge in each of the last four runs, #169 and #187 green and `BEHIND`.
  - I found no endless loop: a run that merges nothing starts nothing.
  - Races: the group runs one Renovate at a time, a replaced waiting run is followed by a newer one, and `alert` skips cancelled runs.
  - Key and policy: `push` is in `monad-events`, `workflow_run` is not, and the environment stays `main` only.
  - A merge that changes `renovate.yml` would run it at once, not at the next cron: sooner, with no new access.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted: B1 no longer chosen; B2 added, decided by the user | `gh pr list`: #161, #162 and #159 at the times given; no merge of the owner followed three of the last four runs within 20 minutes | `held:` `claude_docs/README.md`, "An argued choice" |
| 2 | Accepted: the cost is in the matrix | `gh pr list`: 62 merges from 2026-12-18 to 2026-12-21 | `held:` the same section |
| 3 | Accepted: B5, which still merges one for each run | `hosts/` holds `vader` alone | `held:` `claude_docs/topics/ci/renovate.md`, "Open points" |
| 4 | Accepted: action 2 asks the assertion | tried in scratch: `task check` of `../tools/maps/` passes with `push` removed and the map drawn again | `held:` `claude_docs/principles.md`, principle 4 |
| 5 | Accepted: the loss is written, with R2 | R2 of `claude_docs/reports/specs/2026-12-19-the-disks-of-the-server-2.md` | `held:` `claude_docs/README.md`, "An argued choice" |
| 6 | Accepted: the risks, the evidence of each cell, "Replayed" said as it is | "Fix" above | `held:` the same section, for the third postmortem: the next rung, below |
| 7 | Accepted; since that cron the longest gap is 9.9 hours, not 7.9 | `gh run list --workflow renovate.yml`, 23 gaps | — |

- The next rung, proposed for item 7 of the "Report" of `.claude/skills/sre-indaga/SKILL.md`: "the drivers, the options in a matrix with their evidence, the choice with the driver it loses on, the case for the runner-up, the risks each with its proof, and the confirmation, then the actions". Yes (the user, 2026-12-22).

### Rebuttal

None: no finding was rejected.

## Sources

Read on 2026-12-22, the forge with `gh` 2.107.0.

- The logs of the runs named above and of the last four of Renovate; the last 40 runs of
  each; issue #179; pull requests #41, #59, #167, #169, #175, #187, #188; `stable`.
- The code at `06ddb70`; increment B at `dcc917c` and its files not committed, only read,
  and the answer of its session.
- nixpkgs `23bf3288`, by `nix flake archive --dry-run`: `qemu-vm.nix`, `qemu-common.nix`,
  the test driver; its QEMU 11.1.2, cryptsetup 2.8.8 and gptfdisk 1.0.10, run in scratch.
- `github/docs` at `6df9ab5d12`: merge queues, protected branches, what triggers a workflow.
- Renovate 44.257.9: `configuration-options.md`, `lib/modules/manager/mise/artifacts.ts`.
- The pinned actionlint, without ShellCheck, zizmor 1.33.1, offline, and `tools/maps`, in
  scratch.

Not verified:

- `disks-server` whole with the three corrections, which has run nowhere.
- `github.event.sender` of a merge by auto-merge.
- A fix of `renovate/artifacts`, red on #167 and required by no ruleset.
