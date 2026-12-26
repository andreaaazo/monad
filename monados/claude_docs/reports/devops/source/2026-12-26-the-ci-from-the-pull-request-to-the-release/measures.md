<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The measures of the audit of the CI, 2026-12-26

Read with `gh`, read only, on the runs up to 2026-12-26 02:30 UTC, at `b660fe9f`. The downloads of mise were counted again before
the report shipped, after a third 403 (job 160417172831), and proposal 4 went first: the manager session asked both.

## Metrics

| Metric | Value | Window | Command | Latest report |
| --- | --- | --- | --- | --- |
| CI on a pull request | median 9.0 min, p90 14.5; 8 reruns | last 100 green | `gh run list -w CI -e pull_request` | 7.5, 12.6 |
| The same, by day, first attempt | 22 Dec 4.1; 23 Dec 5.3; 24 Dec 6.2; 25 Dec 7.9 | 270 green | jobs of each run | none |
| Green on its final content to merge, people | median 1 min, p90 93 | 129 merged since 23 December | GraphQL and jobs | none |
| The same, since the 25th | median 9 min, p90 101, worst 4.3 h; bots 0 | 72 merged | the same | none |
| Pull requests that waited 15 min or more once green | 32 of 72, 41.5 h in all; 29% with `main` red | since 25 December | the same | none |
| Runs of CI for each pull request | 2.6; 1.8 updates from `main` | 72 merged since 25 December | the same | none |
| Retests of a content already green | 71 finished, none red by a conflict with `main` | 250 pull requests since 19 December | the same | none |
| First red on a pull request | median 4.8 min, p90 12.1 | 23 red runs since 24 December | jobs | none |
| Last job, no slice changed | Test in 120 of 122 | since 25 December | jobs | none |
| Slowest jobs of CI, median and p90 | disks-server 757 s, 789; boot-server 651, 709; Test 420, 564; Checks 197, 239 | since 25 December | jobs | Test 399 |
| A changed slice, last one done | median 13.4 min, p90 15.3; 38 machine min | 47 runs since 24 December | jobs | none |
| monadOS | median 53 min, p90 78; 30 green, 8 red, 60 replaced | last 100 | `gh run list -w monadOS` | 42, 46 |
| Its longest jobs, median | disks 41.5 min, disks-server 37.5 (p90 71), ISO 36.8, network 28.8, hosts 5.2 | since 24 December | jobs | 40, 71, 40, 29 |
| Merge to its first verdict | median 70 min, p90 107; 3 merges a run, 6 at most | 124 merges since 24 December | jobs | 64, 100 |
| First red job of monadOS, then its issue | 22 min, then 50 | since 24 December | jobs | none |
| `main` red, monadOS | 41% of the time; 23% since the 24th | 170 h since 19 December | jobs | at most 3 h each |
| Failures on `main` | monadOS 6 of 44 runs, CI 0 of 49, the others 0 of 107 | last 200 | `gh run list -b main` | none |
| Merges a day | 24 Dec 44, 25 Dec 80; 8 in the busiest hour | two days | GraphQL | one every 14 min |
| Machine minutes a merge | 147: CI on pull requests 54, CI on `main` 13, monadOS 79 | 127 merges since 24 December | jobs | none |
| Jobs at once | 49 at most; a runner comes in 7 s, p99 72 | since 25 December | jobs | 7 s |
| Stalled `git fetch` | 4 of 9,869 checkouts, 8 to 10 min | since 22 December | logs | none |
| Downloads of mise refused with a 403 | 3 of about 2,400: 24 December 00:47, 26 December 02:16 and 02:50 UTC. Each setup with no cache downloads it, 2,246, and each of the four cached jobs that misses, about 170 (their setups over 45 s of 2,139) | since 22 December, up to 02:50 | logs | none |
| Deployment frequency (DORA) | 5, the last 2 days ago | 90 days | `gh release list` | 5 |
| Change lead time (DORA) | median 16 h, p90 40 | 58 released of 200 merges | GraphQL | 17, 40 |
| Open updates | 1, red for 17 h (#336) | today | `gh pr list` | 1 |

Not recorded: recovery time and rework (DORA).

## The reds since 24 December

Every red run of CI on a pull request, and of CI and monadOS on `main`, its cause read in its log or its incident report.

| Cause | `main` | Pull requests |
| --- | --- | --- |
| The change, or its limits | 4: 51820856693, 51859965814, 51878305782, 51882645908 | 7: 51704049554, 51738429432, 51743295742, 51745150155, 51783489665, 51797466206, 51834336542 |
| An update of nixpkgs | 0 | 6: 51763237299, 51764366803, 51817463405, 51818511049, 51819597487, 51855559189 |
| An intermittent fault of our code or tests | 6: 51480469202, 51488008871, 51500737851, 51643085732, 51662506159, 51788805971 | 5: 51645233854, 51813117597 (likely), 51824979374, 51825462206, 51878736882 |
| The processor of the runner | 2: 51833879190, 51855001133 | 0 |
| Outside: a site, or QEMU | 2: 51632409896, 51882645847 | 5: 51476193698, 51637297841, 51822910801, 51832238728, 51845862148 |

## The suspects rule, replayed

For each slice red since 24 December, the merges since that test's last green, and those that changed its derivation.

| Run | Test | Merges | Changed it | Its incident report |
| --- | --- | --- | --- | --- |
| 51480469202 | disks-server | 3 | none | intermittent |
| 51480469202 | disks-joined | 3 | none | intermittent |
| 51488008871 | disks-joined | 7 | none | intermittent |
| 51500737851 | disks-server | 1 | none | intermittent |
| 51643085732 | disks-server | 3 | none | intermittent, a defect of `monad-disks replace` |
| 51662506159 | disks-server | 4 | #257 | the same defect: a false suspect |
| 51662506159 | boot | 4 | none | intermittent |
| 51788805971 | disks-grown | 3 | none | intermittent |

## What a merge changes

- By derivation, evaluated through `path:`: a host changed in 6 of the last 59 merges; a benchmark in 13 of 59 (disks-server 10, boot 5, disks 4, audio 2, memory 2, network 2).
- By files, 142 merges since 23 December: monados 44, `../armorer/` 39, results of a benchmark 21, mixed 17, tools and CI 13,
  documents 9. Armorer, results and documents, 69, can change no test of monados: 248 of the 383 s of Test. Only 24
  changed a slice; for the others the 15 VM jobs cost 3 s each.
- monadOS with only what changed since its last green: 102 of 510 slice jobs, over 44 runs; on 7 runs with every number, 52% fewer
  minutes, 51 min long as today.

| Documents only | Wait | Test | Checks | List | Lockfiles | Commits | VM jobs | Can change nothing |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| #371 | 8.1 min | 468 s | 181 s | 100 s | 42 s | 40 s | 46 s | 70% |
| #372 | 9.6 min | 559 s | 233 s | 98 s | 44 s | 32 s | 38 s | 69% |
| #383 | 5.0 min | 281 s | 195 s | 113 s | 49 s | 32 s | 46 s | 61% |

## The open pull requests, merged in a row in a scratch clone

Ten of 13 enter with no text conflict: #363, #367, #368, #371, #372, #373, #383, #386, #387, #335. Three need their merge, with
or without strict: #347, #365, #381.

## The scorecard, whole

| # | Dimension | Level | Latest | Evidence | Verdict |
| --- | --- | --- | --- | --- | --- |
| 1 | Feedback speed | 3 | 3 | 9.0 min, from 7.5; the queue | proposals 1, 5 |
| 2 | Correctness | 2 | 3 | 11 intermittent reds, uncounted | proposal 2 |
| 3 | Local parity | 3 | 3 | each job runs a task | holds |
| 4 | Reproducibility | 3 | 2 | schemas pinned, with checksums | holds |
| 5 | Security | 3 | 3 | pins, least privilege | `monad-events` |
| 6 | Supply chain | 3 | 3 | locks, immutable release | holds |
| 7 | Governance | 3 | 3 | seven rulesets in a file | proposal 1 |
| 8 | Release | 3 | 3 | 5 in 90 days | holds |
| 9 | Operations | 1 | 1 | `nh os switch` by hand | user's decision |
| 10 | Dependencies | 3 | 3 | one red lock update | holds |
| 11 | Cost and limits | 3 | 3 | free; a job waits 7 s | holds |
| 12 | Maintainability | 3 | 2 | copies held equal | holds |
| 13 | Durability | 3 | 3 | settings in files | holds |

## The matrices of proposals 2, 4 and 5

The weights are those of the report.

| Option | Sec | Dur | Speed | Repr | Ess | DX | Cost | Effort | Sum |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| 2. Status quo | 5 | 3 | 1 | 3 | 5 | 1 | 5 | 5 | 55 |
| 2. Name by derivation | 5 | 4 | 4 | 4 | 3 | 5 | 4 | 3 | 70 |
| 2. Rerun each red by itself | 4 | 2 | 3 | 2 | 3 | 3 | 3 | 4 | 50 |
| 2. Bisect in CI | 5 | 3 | 3 | 4 | 2 | 4 | 2 | 2 | 57 |
| 4. Status quo | 5 | 3 | 3 | 2 | 5 | 2 | 5 | 5 | 61 |
| 4. `--retry-all-errors`, git's low-speed limit | 5 | 5 | 4 | 4 | 5 | 4 | 5 | 5 | 78 |
| 4. An action that retries steps | 3 | 2 | 4 | 3 | 2 | 3 | 4 | 4 | 51 |
| 5. Status quo, after #381 | 5 | 4 | 2 | 4 | 5 | 2 | 4 | 5 | 64 |
| 5. Two jobs: monados, the rest | 5 | 4 | 4 | 4 | 4 | 4 | 4 | 4 | 71 |
| 5. Skip monados when nothing of it changed | 4 | 2 | 5 | 3 | 2 | 4 | 5 | 3 | 59 |
| 5. All at once in one job | 5 | 3 | 3 | 3 | 4 | 4 | 5 | 4 | 64 |

## What became of the earlier audits

| Work | Done | Its estimates |
| --- | --- | --- |
| 19 December, labels and an AI review | labels by type, done (ADR 0021); no App reviews (ADR 0022), holds | none |
| 21 December, the time of the slices | 60 minutes, done, then replaced by a job a slice (ADR 0056); the time of each test, done | none |
| 23 December, the slices and the CI | all four, done (ADRs 0054, 0056, 0057, 0058). Not done: `/perf-analizza disks`; `monad-events` still in "evaluate" | longest slice 14 min, measured 12.5; wait 14, measured 13.4; "no slice test first red on `main`", false: 6 intermittent reds |
| 25 December, schemas, copies, scripts | silent scripts (#350) and copies (#344), done; schemas by URL done, then replaced by tools of mise (#377) | "the long run needs nothing", false: p90 from 46 to 78 min; the site of the schemas was down on 3 runs |
| The incident of #335 | documentation off in the tests, done (#360) | #335 is still red, for the build of `boot-parts` |
| ADR 0051 | two steps with the critics inside, done | "merge only the repair while `main` is red" lifted by the user on 2026-12-26 |

## Trials

- `curl` against a server of the trial: a 403 with `--retry 3` exits 22 at once; with `--retry-all-errors`, a 403 once exits 0
  after 1 s, always exits 22 after 7 s. Shipped with 6 retries: always, exits 22 after 63 s and 7 requests. `--retry-max-time`
  alone never ends a download that stands still; `--connect-timeout` and `--speed-time` do, and it is tried again.
- `git ls-remote` against a server that stops: with `GIT_HTTP_LOW_SPEED_LIMIT=1000` and `GIT_HTTP_LOW_SPEED_TIME=10` it exits
  128 after 10 s; without, it still stood at 25 s.
