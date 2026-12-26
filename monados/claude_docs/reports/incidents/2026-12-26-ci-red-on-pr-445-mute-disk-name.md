<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Incident CI red on #445, a mute disk that answers again has no name, 2026-12-26

- Skill: /sre-indaga
- Commit: `9636b8a8`, the red run; read at `3c8c28d0`.
- Severity: SEV 3, a pull request alone; level full: the fix touches `modules/disks/`. No server runs this code yet.

## Summary

- **A defect of `main` since #428, not a look too early.** A disk that goes mute while udev reads its leg gets no name in
  `/dev/mapper`, and once it answers the step we tell the owner, `systemctl restart monad-disks-return`, misses it. The
  server goes on with the good disk, no data lost, until a restart.
- Root cause: the program finds a leg by a name that udev gives only after it has read the disk.
- Red in 1 of 18 runs; not by #445.

## Root cause

A *leg* is the part of an array on one disk.

Job 160790823452, third start, by the clock of `monados`; 65.3 is 20:34:22 UTC:

- 65.3: `dm-3: Spawned process 'mdadm --incremental … integrity-system-1'` is stuck.
- 101.1: `systemd-udevd.service: State 'stop-sigterm' timed out. Killing`.
- 170.3: `vdc` and `dm-2` are stuck, not `dm-3`.
- 289: the disk answers; `integrity-system-1: No such file or directory`.

1. udev makes the name once all its rules have run (`udev-event.c:417`), and they read the leg
   (`64-md-raid-assembly.rules:41`). The disk went mute there.
2. The switch to the system killed udev after 5 seconds (#428).
3. The system asks each device again with `add` (`systemd-udev-trigger.service:22`), which lvm2 ignores when the first
   event did not end (`10-dm.rules:106`).
4. Root: `monad-disks` needs that name, though `/sys` says which device each leg is.

- **Trigger**: luck. The silence falls at 24 MiB; the opening ends at 30 (measured).
- **Green runs** print no step. In a trial of `main` the names came before the silence.
- **Reproduced**, with a rule that holds udev there: 10 s after the answer, udev idle, no name; the step ends with 1,
  `cannot open /dev/mapper/integrity-system-1`.
- **Other tests**: none reads a name after a silence.
- **The skill**: `/implementa`, #428: its trial of this silence never ran the step.
  Proposed for "Write and prove": "A command that a message tells a person to run is run, in a trial, in every state
  in which that message shows." Waits for the yes of the user.

Names with the same risk:

- Covered: `integrity-system-<n>`, `integrity-fast-<n>`.
- Not covered, back at a restart: `large-<n>`, `fast-<n>` on btrfs (inferred); the partitions in `/dev/disk/by-id`, whose
  leg does not open.
- None for `system` and `fast` over md: their disks answered (inferred).

## Fix

Drivers: 1, the step works whatever udev did; 2, no wait without a limit; 3, essential.

| Option | 1 | 2 | 3 |
| --- | --- | --- | --- |
| Status quo, a wait in the test | no (trial) | | |
| Ask udev again, by `change` | yes (trial), once | reads the disk again | a wider sandbox (inferred) |
| A rule that keeps udev from reading a leg | not when udev dies otherwise | yes | a file in both systems |
| **`/dev/dm-<n>`, read in `/sys`** | yes (trial of the step) | yes, the 15 s of today | 9 lines |

- **Chosen**: the last: `look` (`health.go:545`) has it already; `dmsetup mknodes` makes a node, not udev's link.
- **It loses** on lvm2's advice, "direct use of dm-X nodes is not recommended" (`10-dm.rules:50`), as one may not be
  loaded: the program takes only a leg that rests on its partition.
- **Runner-up**: the rule keeps every name.
- **Risk**: the kernel gives `<n>` again: action 1. **Confirmation**: the tests. **Door**: two-way.
- **Replayed**: that run ends green only with action 4 too (inferred).

Actions:

1. `return.go`, `join.go`: each leg of md by `/dev/dm-<n>`. Just before a write it reads `dm/name` again, and
   stops if it changed.
2. `replace.go`: the same; seven of its tests want new fixtures.
3. A leg with no name, or not open, on btrfs too: the message says to restart first, and why.
4. `disks-mute`: a rule holds udev on `integrity-system-1` until the silence; the test reads by `/dev/dm-<n>`.

Decided by the manager session, for the user: 1 and 2, with the check.

## Regression test

- Unit: ten `TestReturn…`, red today, green with action 1 (scratch copy); one for the check and for each message.
- `disks-mute`, third start: the step fails today; with action 1 the array is whole (a trial each).

## Independent critique

- Level: full, because the fix touches `modules/disks/`, a critical part; with one critic, as the skill says.
- Critic: `.claude/agents/critic.md`.
- Count: 6 findings: 6 accepted, 0 rejected, 0 to decide; 1 withdrawn after the rebuttal, as fixed. Cost: 156477 tokens, 7 minutes.

### Brief

Find what is wrong. Each finding with evidence anyone can rerun. Is the cause named here the root cause, or a symptom?

The work, in the worktree /home/andreaaazo/Dev/monad/.claude/worktrees/the-mute-disk-that-answers-again (commit 3c8c28d0 plus uncommitted files; run your commands from its folder monados/):

- the draft of a postmortem: claude_docs/reports/incidents/2026-12-26-ci-red-on-pr-445-mute-disk-name.md (the words PENDING and DECIDED, and its section "Independent critique", are still to come);
- the fix it proposes, not applied: claude_docs/reports/incidents/source/2026-12-26-ci-red-on-pr-445-mute-disk-name/cure.patch (the tests of `replace` are known to need new fixtures);
- the doc it corrects: `git diff` (claude_docs/code/modules/disks/mute.md).

What was asked, by the session that decides for the owner: (1) first, with the lines of the log and their times: does the test look too early, or can a real server stay without that disk after it answers again? (2) compare with the green runs: how long from the return of the disk to its name, and who makes it; (3) how many times red out of how many, and do other tests wait for a name in /dev/mapper the same way; (4) a small cure. Conditions of the cure: `systemctl restart monad-disks-return.service` brings the disk back with no restart of the server, and where it cannot, the message says to restart and why, never a command that does nothing; it holds even if udev lost the event of another layer (the encryption, the fast data), and says which names run the same risk and which are covered, better if it does not depend on a name made by udev; never a wait without a limit on a mute disk, at the start or in the command; a test that fails every time without the cure. The report must be short.

The raw evidence, to read and not to change, in /home/andreaaazo/.claude/jobs/68eae4c9/tmp:

- logs/red.txt, the whole log of the red job 160790823452 with no timestamps (logs/red-445.log has them); logs/green-*.log, nine green jobs;
- vm/run-repro (main as it is), vm/run-lost-bad (main, with a udev rule in the test machine that holds udev on the leg), vm/run-lost-good (the same machine with the cure), vm/run-first and vm/run-asleep (the other starts of the test, with rule and cure): in each, script.py is what ran and log what it printed (lines with ## are the trial's); vm/run-install, where the reads of the disk are measured;
- src/: files of systemd v262.2; the lvm2 rules in /nix/store/xrhr9l3gihgy4f5571h745k54h9sm3m7-lvm2-2.03.41/lib/udev/rules.d; the mdadm rules in /nix/store/b8f6vkqzm2xx6vn7j53g0mdi05d6n7zg-mdadm-4.6/lib/udev/rules.d;
- scratch/monados: a clone with the cure applied, and its Go tests.

CI: `gh` in read only.

The bar, read whole before you judge: CLAUDE.md; claude_docs/principles.md; claude_docs/critique.md ("The level of a run", "The verdicts"); "Limits", "Reports" and "An argued choice" of claude_docs/README.md; "Role and bar", "Phase 4" and "Report" of .claude/skills/sre-indaga/SKILL.md; claude_docs/code/modules/disks/mute.md and return.md; the ADRs 0124, 0132 and 0133 in claude_docs/decisions/; the design claude_docs/reports/designs/2026-12-26-a-disk-that-gives-no-answer.md.

Limits: change nothing in the worktree or in those folders; a trial goes in a new folder of your own under /home/andreaaazo/.claude/jobs/68eae4c9/tmp/critic. Start no virtual machine and no long test, never evaluate the whole flake (nix flake check, task check, test:unit): the PC is shared. The Go tests of a copy are fine, under `systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 timeout 60` with `go test -timeout 50s`. Run git only in this worktree. No WebFetch, no raised privilege, no message to other sessions. Do not delete files.

Your reply holds 400 words at most: drop the minor findings first, never a blocking or important one. Number each finding, give its gravity (blocking, important, minor), its evidence and what would fix it.

### Reply

- Given: the draft, `cure.patch`, the doc diff, raw evidence, bar. Not given: a green `replace`, or a whole `disks-mute` with the cure. The draft changed while I read; I judge the later text (940 words).
- Tools: Read, Bash, WebSearch, SubagentHandback.
- Root or symptom: root for the failed step. The red line itself is the test's own `sha256sum` by name, which action 2 cures.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | The condition "where it cannot, say restart and why, never a command that does nothing" is unmet: `byHand` still prints `/dev/mapper/…`, which fails with no name, and a leg whose partition lost its name reads only "is not open". Fix: both messages say to restart first, and why. | blocking | `return.go:129-137`, untouched by the patch; `health.go:226-239`; the draft's "Risk" and table admit both | verified in code | a message that says it |
| 2 | "It loses on none" hides a source against the choice: lvm2 writes "direct use of dm-X nodes is not recommended", in the file the draft cites. Fix: quote it, and answer it with the `dm/name` check. | important | `10-dm.rules:47-51` | verified | the draft quoting it |
| 3 | "In the first start of the red run the names came before the silence" is unproven: that start lifts the read limit once the screen says it waits, so udev can finish afterwards. With the rule holding udev, that start still ends with the name. Fix: drop it; one trial of `main` remains. | important | `server.py`, `muted`: `limit(machine, bps_wr=1)`; `run-first/log:1255`; the rule reads 512 MiB, the silence falls at 24 | verified; order inferred | a log timing the link before the silence |
| 4 | Action 1 also changes `replace`, which fails and removes legs, with no green proof; "yes (trial)" covers the return alone. Fix: green `replace` tests before approval, or a separate action. | important | my copy of `scratch`, `go test ./cmd/monad-disks`: 7 `TestReplace…` fail before the 50 s limit, fixtures already partly changed | reproduced; cause not examined | a green run |
| 5 | The names table omits `/dev/mapper/system`, `/dev/mapper/fast` and `/dev/md/*`, though the encryption and the fast data were asked by name. Fix: a row each, with its risk. | important | draft table; `red.txt`: `Timed out waiting for device /dev/mapper/fast` | verified omission; risk untested | rows with evidence |
| 6 | The report is over its 800 words before the critique. Fix: cut. | important | `wc -w`: 940 | verified | a recount |

Minor findings dropped: 3.

- Runner-up: a udev rule that skips probing these legs removes the read that got stuck, keeps every name, `byHand` included, and follows lvm2's advice; it loses only if udev dies otherwise.
- Right as it is:
  - Not an early look: 10 s after the answer, udev settled, no name (`run-lost-bad`).
  - The chain through `10-dm.rules:106` holds.
  - UTC times match the log's clock line (111.49 = 20:35:08).
  - Frequency: I count 1 red in 19 full runs, near the 18 stated.
  - Ten `TestReturn…` are red on old code: reproduced.
  - With the cure the step exits 0, array `[UU]` (`run-lost-good`, one trial).
  - The return keeps its 15 s limit.
  - The patch applies.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted: action 3 | `return.go:130` prints the name; `health.go:232` says "is not open" and no step | work: a condition of the request |
| 2 | Accepted: "It loses" | `10-dm.rules:45-51` | held: `claude_docs/README.md`, "the one it loses on, and why accepted" |
| 3 | Accepted: dropped | `run-first/log` has no stuck worker: udev ended once reads were free; the names of `run-repro` are dated before the silence | work: a fact of this trial |
| 4 | Accepted: action 2 apart | seven `TestReplace…` red in the copy | work: a draft patch |
| 5 | Accepted: a line for `system` and `fast` | `red.txt`: `md/fast` had no array to open | held: `.claude/skills/sre-indaga/SKILL.md`, "what else the same cause reaches" |
| 6 | Accepted: cut | `wc -w` without this section: 800 | none owed |

### Rebuttal

To the critic:

All six findings are accepted; none is rejected. The draft is rewritten: claude_docs/reports/incidents/2026-12-26-ci-red-on-pr-445-mute-disk-name.md.

The fix of the blocking one, finding 1, is a new action of the report, which changes no code itself: "3. A leg with no name, or not open: the message says to restart first, and why.", with a unit test for each message under "Regression test", and the row of the partitions in the table of names now points to it.

Read it, and say in 80 words at most whether finding 1 still stands as blocking for this report, with new evidence if it does.

From the critic:

Finding 1 no longer blocks: withdrawn for this report. Action 3 covers `byHand` and the leg that is not open, with a unit test for each message. Nothing is implemented yet, so `/implementa` must prove it.

One residue, minor: the btrfs row still says "`status` tells no step", and action 3 does not clearly include it (`legFault`, `health.go`: "is not in its btrfs"). Name `large-<n>` and `fast-<n>` in action 3.

Finding 6 still stands: `wc -w` gives 953, over 800.

Its residue is in action 3, and its count was of the draft before the last cut.

## Sources

- `gh`, 18 jobs to 20:54 UTC; systemd v262.2; lvm2 2.03.41, mdadm 4.6; 2026-12-26.
- Not verified: `disks-mute` whole with the fix (CI).
