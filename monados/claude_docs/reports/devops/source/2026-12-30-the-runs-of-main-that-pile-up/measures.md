<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The measures of the audit of the runs of main that pile up, 2026-12-30

Read with `gh`, read only, at `5fa58570`: 538 runs since 2026-12-26 01:23 UTC, 9,256 jobs, and the logs of 53 runs of CI and
monadOS on `main` since 2026-12-26 23:10. Each job of a slice prints the derivation of its test driver, which names what it ran.
Two halves of one test share the driver, so the key is the name and the derivation.

## Where the machine time goes

The storm: pushes from 2026-12-29 17:05 to 2026-12-30 02:05 UTC, jobs that had ended.

| Workflow | Runs | Minutes | Slices | Hosts | Benchmarks | ISO | The rest |
| --- | --- | --- | --- | --- | --- | --- | --- |
| CI on `main` | 21 | 6,066 | 5,242 | 418 | | | 406 |
| monadOS | 8 | 4,075 | 2,603 | 156 | 1,002 | 307 | 7 |
| CI on pull requests | | 682 | | | | | |

- 36 machines or more of 40 busy for 223 of 546 minutes. A job waited 1.4 minutes at the median, 10.7 at p90, 25.5 at most;
  `Gate` 1.8 and 17.1.
- 26 December, 01:00 to 23:45: 62 CI of `main`, 4,414 minutes; 26 monadOS, 8,526. Wait: 0.1, 2.0 at p90.
- Verdict: from the push to the end of the first run, on it or a later push, green or red.

| Pushes | CI | monadOS |
| --- | --- | --- |
| 26th, 61 and 57 | 13, 19 | 65, 86 |
| 27th to 29th 16:00, 16 and 14 | 35, 41 | 59, 85 |
| since the 29th 16:00, 16 and 18 of 22 | 36, 56 | 65, 84 |

## What runs twice

- 1,506 slice jobs of `main`, 14,287 minutes, on 450 pairs of a test and a derivation: one run of each, the longest, takes 4,846.
- `SINCE` in the log of each List: `ce80a7de` for the 24 pushes from 2026-12-27 00:02 to 2026-12-29 19:59, then `2d407d6a`.
- Proposal 1, replayed on the 31 CI of `main` since the 27th that had ended by 02:07: 9,035 minutes today, 5,949 against the
  nearest run over at that time, 5,424 against every job already green on `main` (option 1B).

| Push, only `armorer/` | Tests today | Minutes | Needed | Minutes |
| --- | --- | --- | --- | --- |
| `1843ca04` | 20 | 207 | 1 | 6 |
| `1078bc39` | 20 | 213 | 1 | 8 |
| `1f3d9608` | 20 | 213 | 1 | 6 |

- 40 pairs were red, 110 jobs; 32 pairs never green. Their repeats: 69 jobs, 710 minutes.
- Of the 31 CI of `main`, 7 are of pull requests of the bots, which passed the rules (`rulesets/rule-suites`), 24 of direct pushes.
  Seven of the 24 brought a new red, below. Five more changed a test already red, which stayed red.
- monadOS and CI on the same commit, 34 runs since ADR 0128: four slices red only in monadOS (`disks-halves`, `disks-mute` twice,
  `persistence`), each green on the same derivation elsewhere.

## The seven pushes

In all seven Checks, Commits, Lockfiles and Test were green: no fast check of today stops one of them, only the slices. None is a
limit of time; `disks-closed` ended at its limit because it waited for a read that never starts. Five broke a test that passed;
`511458f6` and `48b14710` brought a new test, red from its first run.

| Push | Test | Cause | Mended by |
| --- | --- | --- | --- |
| `96c1c3cc` | `boot-server` | product: a blank disk got no version | `489296a2` |
| | `disks-spares` | test: it kept notes that a restart removes | `456d6c3a` |
| | `installer-server` | product: it wanted a start on a disk still copied to | `efbb6c01` |
| | `installer-cut-start` | product: a stick just pulled has no name | `b4bebabb` |
| `f6aa52fc` | `disks-halves` | product: the fast data stay closed once an old disk is back | `755a8548` (inferred) |
| `dfdf49b9` | `installer-workstation` | test: the disk of the second start had no name | `ea99467b` |
| `7b9b5dd7` | `disks-closed` | product, older (`deba2056`), shown by the new step of `ee65ab86` | `135af8ae` |
| | `installer-cut` | chance: green before and after; the log lacks the whole sentence it waits for | `5dbed0eb` (inferred) |
| `2481a2a8` | `installer-cut-start` | test: `DISKS` is a pair of names, used as a folder | `fa617afb` |
| `511458f6` | `update-cloud` | test: a pipe that fails with its first command (inferred) | `d3570d42` |
| `48b14710` | `installer-repair` | test: it waits for a word that the screen before already says | `71113b12` |
| | `boot-parts` | chance: `text file busy` in a Go test | `644464b9` |

- A unit test since written would stop `boot-server`, `installer-server`, `installer-cut-start` and `installer-repair`: the
  reports of incidents of the 27th and the 30th.

## The simulator

- It replays the pushes of the storm on 40 machines, first come first served, each job with its real minutes, the real jobs of
  the pull requests beside. A test passes as it did on that derivation.
- Checked on today's rule: verdict of CI 34 and 53 against 36 and 56 seen, of monadOS 62 and 81 against 65 and 84.
- Its limits: GitHub's order is not known to be first come first served; 110 derivations of unfinished runs were unknown and
  count as changed or as the push before.

| Rule | Machine minutes | CI, median, p90, worst | Both gates on one commit |
| --- | --- | --- | --- |
| Today | 12,567 | 34, 53, 64 | 64, 82 |
| 1 | 10,970 | 28, 40, 48 | 64, 83 |
| 1 and 3 | 7,704 | 24, 29, 46 | 64, 78 |
| 1 and one CI at a time | 8,286 | 32, 45, 48 | 60, 75 |
| Today, no limit of machines | 12,106 | 23, 25, 29 | 60, 75 |

## Which job was ever red

`gh api .../actions/workflows/ci.yml/runs?status=failure`, then the jobs of each: 30 red runs of 976 before the 26th, all of pull
requests: Checks 19, VM 9, Commits 4, Lockfiles 2, Test 2. Since the 26th: on pull requests, VM 14 and Commits 1 of 111 runs; on
`main`, VM in 32 runs of 95, no other. A run cancelled with a red job is not counted.

## The options

Scores 1 to 5; weights: security, correctness (what stops a fault before `main` and `stable`), durability, speed 3;
reproducibility, essential, developer experience 2; cost, effort 1; at most 100.

| Option | Sec | Corr | Dur | Speed | Repr | Ess | DX | Cost | Effort | Sum | Evidence |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| 1. Status quo, last wholly green commit | 5 | 5 | 3 | 1 | 5 | 4 | 2 | 1 | 5 | 70 | replay: 24 pushes against one commit |
| **1A. Nearest CI over, and its reds** | 5 | 5 | 4 | 3 | 5 | 4 | 4 | 3 | 4 | 84 | replay and simulation; the prototype on real runs |
| 1B. By derivation, over every run | 5 | 4 | 3 | 4 | 5 | 2 | 3 | 4 | 2 | 74 | replay: 525 minutes fewer; a new format of the names (inferred) |
| 1C. One CI at a time, the last waiting | 5 | 4 | 3 | 2 | 5 | 5 | 2 | 5 | 5 | 76 | simulation: 14 runs of 22 |
| 2. Status quo, a push past every rule | 2 | 1 | 2 | 2 | 5 | 5 | 2 | 2 | 5 | 52 | 73 hours of red; 31 bypasses |
| 2a. The train through a pull request | 2 | 3 | 3 | 3 | 5 | 5 | 4 | 2 | 4 | 67 | nothing holds it (inferred) |
| **2b. The same, held by GitHub** | 4 | 4 | 4 | 3 | 5 | 4 | 4 | 2 | 2 | 75 | documented for protected branches; not tried on a ruleset |
| 3. Status quo, monadOS runs every slice | 5 | 5 | 4 | 1 | 5 | 2 | 3 | 1 | 5 | 71 | 2,603 of 4,075 minutes |
| **3A. No slice in monadOS** | 5 | 3 | 4 | 3 | 5 | 5 | 4 | 5 | 4 | 82 | simulation; 4 intermittent reds seen only there |
| 3B. Only those CI left out | 5 | 5 | 3 | 3 | 5 | 2 | 3 | 4 | 2 | 74 | two workflows that must agree (inferred) |
| 3C. 3A, and every slice once a week | 5 | 4 | 4 | 3 | 5 | 4 | 3 | 4 | 3 | 79 | a trigger, and a red that a green push must not close (by reading) |
| 4. Status quo, red | 5 | 3 | 3 | 3 | 5 | 4 | 1 | 4 | 5 | 71 | 31 false reds |
| **4A. The script asks GitHub** | 5 | 5 | 4 | 3 | 5 | 4 | 4 | 5 | 4 | 86 | tried by hand: #473 for its commit, none for `644464b9` |
| 4B. An `if` on the header in the YAML | 5 | 3 | 2 | 3 | 5 | 4 | 2 | 5 | 5 | 71 | a skipped label is silent (by reading) |
| 5. Status quo | 5 | 5 | 4 | 2 | 5 | 4 | 3 | 2 | 5 | 79 | 1,142 minutes |
| **5A. `armorer/**` in `paths-ignore`** | 5 | 5 | 4 | 3 | 5 | 4 | 4 | 4 | 5 | 86 | no code of monados names `armorer/` but a unit test |

- One work, one pull request, as before the 27th, is no option of 2: the user set it aside until these works end.
