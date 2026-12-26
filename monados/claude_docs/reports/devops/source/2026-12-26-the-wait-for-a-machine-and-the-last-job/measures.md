<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The measures of the audit of the wait for a machine, 2026-12-26

Read with `gh`, read only: the jobs of 712 runs from 2026-12-25 00:03 to 2026-12-26 19:43 UTC, at `d4cda23f`. #443 and the
merges since 19 December were read after, on the ask of the manager session.

## The limit

- `content/actions/reference/limits.md` of github/docs `4810584f`: 20 jobs at once on Free, 40 on Pro; Support can raise it.
- Jobs with a runner, from `started_at` to `completed_at`: 40 at most, for 747 s. A second attempt lists again the jobs that
  passed in the first, with their old times: 205 copies, all with the runner and the start of the first. Counted twice they
  give 52, and gave 49 in the latest report.
- 275 jobs waited over 60 s: 203 of pull requests, 53 of CI on `main`, 18 of monadOS. 57 of them waited while fewer than 34 ran:
  that delay is GitHub's.
- `(false, …)` jobs: 5,099, median 3 s, 0.9% of the machine time.

## The wait

The cost on the last job is its end less the end it would have with every job, List included, starting 5 s after its creation.

| Window | Median | p90 | Worst | Over 60 s |
| --- | --- | --- | --- | --- |
| Last 15 with long tests | 5 s | | 369 s (run 51985785200) | 1 |
| All 62 with long tests | 5 s | 15 s | | 2 |
| All 207 | 2 s | 14 s | | 3 |

## The merges of the bots

A hit: a bot merges while the last CI of a person's pull request runs, or is green and not merged, and that pull request runs
again with no other merge between.

| Days | Merges of people | Of bots | Hits | Minutes lost | Seconds for each merge of a person |
| --- | --- | --- | --- | --- | --- |
| 19 to 24 December | 86 | 49 | 5 | 12 | 8 |
| 25 December | 69 | 11 | 8 | 60 | 52 |
| 26 December | 49 | 6 | 3 | 32 | 39 |
| 26 December, from 14:00 | 19 | 4 | 3 | 32 | 100 |

- Benchmarks: 10 hits of 44 merges, 56 minutes: #244, #255, #269, #295, #327, #345, #380, #422, #439, #444. Renovate: 6 of 22.
- The CI of a benchmark: 7.7 minutes at the median (16 runs since the 25th). From the opening of the result to the merge of the
  person: 15 to 36 minutes.
- For each of the 204 merges of people, benchmarks alone cost 16 s; 18 on the 25th, 39 on the 26th, 100 from 14:00.
- The rule of proposal 1, replayed on the 44: a person's pull request whose last CI started after the merge before, and runs
  or is green, closes 11: the 10 hits and #369.

## The simulator

- It replays every run of the window on 40 machines: the start of each run, the jobs and their `needs` are real. A
  waiting job starts by the age of its run, then in an order drawn with the correlation seen (0.49 with the matrix).
- Checked on 60 runs with their real times: the end of the last job is off by a median of -1.4 s, p10 -11, p90 5; the last job is
  the same in 58 to 60.
- For the routes, each run gets the tests of today, not those it ran, so its median is 787 s and not the 895 measured: the four cut
  by ADR 0140 in two, `disks-mute` and `disks-true-keys` beside `disks-halves`, `installer-workstation` where a server test
  runs. Each test has its median of today, times a factor drawn from 829 green jobs around the median of their test (p10
  0.85, p90 1.10). The draws are the same for each route.
- A piece keeps 75% of the test and all of the 100 s before it: 78% of the job. The four of ADR 0140 keep 68, 74, 81 and 94%.
- The driver: the installer's test loses one of the seven silences below, and an entry of 230 s builds the full machine.
- The longest first: a perfect order, which GitHub does not keep, so a bound.

## The routes

Seconds off the last job. "Last job" is the median today less the median after, "by the draw" the same for each draw alone;
"run by run" is the median of the gains of each run, and the last three columns read those gains.

The last 15 runs, 16 draws; today 787 s, p90 978:

| Route | Last job | By the draw | Run by run | Mean | p90 | Runs over 60 s |
| --- | --- | --- | --- | --- | --- | --- |
| Machines without end | 20 | 0 to 96 | 0 | 28 | 93 | 12% |
| No `(false, …)` jobs | 15 | -3 to 51 | 2 | 10 | 40 | 7% |
| The longest first | 14 | 0 to 51 | 0 | 21 | 76 | 11% |
| `main` yields to pull requests | -1 | -17 to 40 | 0 | 7 | 14 | 5% |
| `main` skips a tree a pull request tested | 14 | 0 to 91 | 0 | 19 | 46 | 9% |
| monadOS, 10 slices at once | 0 | -8 to 15 | 0 | 0 | 10 | 6% |
| No VM job for benchmarks alone | -2 | -28 to 14 | -1 | 1 | 7 | 3% |
| The installer's test not for the tests of a slice | 7 | 0 to 23 | 0 | 28 | 167 | 12% |
| `disks-mute`, `disks-halves` in two (cut) | 29 | -13 to 121 | 1 | 18 | 122 | 20% |
| The same, each piece at 60% | 32 | -10 to 123 | 2 | 27 | 125 | 23% |
| `disks-mute` alone in two | 6 | -39 to 94 | 1 | 16 | 105 | 17% |
| No NVIDIA driver in the installer's test (driver) | 8 | -14 to 61 | 18 | 28 | 78 | 36% |
| Cut and driver | 42 | -1 to 125 | 61 | 46 | 126 | 51% |
| The same, each piece at 90% | 24 | -5 to 63 | 51 | 20 | 77 | 44% |
| `disks-mute` alone in two, and driver | 34 | -18 to 104 | 59 | 45 | 101 | 50% |
| Cut, driver, and the installer's test not for the tests of a slice | 52 | -1 to 125 | 66 | 65 | 182 | 55% |
| Cut, driver, no `(false, …)` jobs | 56 | 3 to 127 | 71 | 56 | 124 | 60% |
| Cut, driver, the longest first | 62 | 38 to 130 | 77 | 94 | 181 | 73% |
| Cut, driver, `main` skips a tested tree | 68 | 36 to 156 | 78 | 96 | 179 | 74% |

The last 30, 8 draws; today 838 s, p90 1078:

| Route | Last job | By the draw | Run by run | Mean | p90 | Runs over 60 s |
| --- | --- | --- | --- | --- | --- | --- |
| The longest first | 20 | 0 to 28 | 0 | 26 | 130 | 14% |
| `main` skips a tree a pull request tested | 16 | -1 to 16 | 0 | 19 | 37 | 8% |
| The installer's test not for the tests of a slice | 1 | 0 to 9 | 0 | 18 | 37 | 9% |
| Cut and driver | 73 | 20 to 102 | 51 | 44 | 134 | 46% |
| The same, each piece at 90% | 36 | 4 to 44 | 26 | 0 | 74 | 32% |
| Cut, driver, and the installer's test not for the tests of a slice | 73 | 20 to 102 | 54 | 54 | 166 | 49% |
| Cut, driver, `main` skips a tested tree | 94 | 77 to 109 | 75 | 92 | 186 | 65% |

Before the critique the report gave 63 s, run by run, "from 34 to 71": that range moved only the silence of the driver.

## The tests of today

Median seconds of a green job, and how many: disks-mute 768 (3), disks-halves 683 (3), boot 606 (2), update-shut-out 602 (5),
installer-workstation 595 (6), boot-server 594 (5), disks-joined 541, update-hung 516, disks-server 514, disks-grown 490,
update-running 480. List 101, Checks 285, Test 520.

- `installer-workstation` was last in 6 of its 14 runs, 111 to 381 s after the next job. In the runs with every server test
  `disks-mute` was last by 20, 85, 106, 61 and 94 s, the last two in #443.
- `disks-mute`, by the stamps of a red log (run 52002561262): install 78 s, a disk mute on writes 123, a start with it mute on
  reads 78, a start that leaves it out over 290. The hash taken in the second is compared in the fourth, so they stay in one
  piece: about 78% of the job.

## The installer's test

- In seven logs the longest silence of the build is 49, 64, 70, 75, 76, 79 and 81 s, each while `nvidia-x11` builds and what
  needs it waits.
- With `services.xserver.videoDrivers = lib.mkForce [ "modesetting" ]` in the reference, the driver of the test has 7,065
  requisites from 8,480, none NVIDIA's. The full machine would then need an entry of its own, whose program fails when the
  system is missing: `test:slice` runs `bin/nixos-test-driver` of each.
- Its source without `tests.nix` of the slices, `*-test.nix`, `vm-test/` and `benchmark/`: 198 files from 283, and
  `nixosConfigurations.trial` has the same derivation, `09py9b795qaqg55yyz9i0j5bspz7fb2b`.
- Pull requests it ran on for test files alone: #416, #425, #441.

## The branch up to date

25 pull requests like the last 15, one at a time: 5.7 hours. All at once: 1.2. Simulated with no run of `main` beside them.

## The matrices

Scores 1 to 5; weights: security, durability, speed 3; reproducibility, essential, developer experience 2; cost, effort 1; at
most 85. Speed is the gain measured above, for each option as it stands.

| Option | Sec | Dur | Speed | Repr | Ess | DX | Cost | Effort | Sum |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| 1 Status quo | 5 | 3 | 1 | 5 | 5 | 2 | 3 | 5 | 59 |
| 1 The script gives way | 5 | 4 | 3 | 5 | 4 | 4 | 4 | 4 | 70 |
| 1 A CI of 4 minutes for results: it loses less, as often | 4 | 3 | 2 | 5 | 3 | 3 | 5 | 3 | 57 |
| 1 One merge a day, by a workflow of its own | 5 | 3 | 3 | 5 | 2 | 3 | 4 | 2 | 59 |
| 2 Status quo | 5 | 4 | 2 | 5 | 5 | 2 | 3 | 5 | 65 |
| 2 No test files in the source | 5 | 4 | 3 | 5 | 4 | 4 | 5 | 5 | 72 |
| 2 The installer's test only on `main` | 5 | 2 | 4 | 5 | 5 | 2 | 5 | 5 | 67 |
| Closed: status quo | 5 | 4 | 1 | 5 | 5 | 3 | 4 | 5 | 65 |
| Closed: cut and driver | 5 | 4 | 3 | 5 | 3 | 4 | 3 | 3 | 66 |
| Closed: cut, driver, `main` skips a tested tree | 5 | 3 | 4 | 4 | 2 | 4 | 4 | 2 | 62 |
