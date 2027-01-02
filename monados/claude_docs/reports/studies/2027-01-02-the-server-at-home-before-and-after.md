<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The server at home, before and after, 2027-01-02

- Budget: 1500 words (the manager session, by the user's delegation, 2027-01-01)
- Skill: none; the user asked for it, one table for each role.
- Commit read: `1edff82c`, against `f32a7521`.

"Equal": a NixOS with the same disks, LUKS and btrfs RAID1, but no dm-integrity, no way back, no NTS; "plain": none of them. A pair: two
runs on one machine of CI. **Bold**: worse, or past a limit.

## Proven in CI

| Scenario | Before | After | Reference | Change | Uncertainty | Residual cost | Guarantee kept | Proof |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Memory taken, eight disks | 704, 705 MiB | 248, 247 (#876) | equal 128, plain 92 | -65% | 1 pair | 156 past plain, 157 on this commit; 224 of 256 with zram full (computed) | no block half written | 53158489077, 53186447890 |
| The same, one NVMe | 280, 277 MiB | 160, 161 (#921) | equal 104 | -42% | the same | 136 past plain with zram full (computed) | the same | the same |
| The certificates of the clock | 380 MiB | 352 (#598) | plain 229 | -7% | 6 pairs, -7.6 to -7.0% | | NTS | 53133519270 |
| Wakeups a minute, at rest | 5492; 3968 | 4002 (#738); 3290 (#852) | plain 1950; 1990 | -27%; -17% | 3 pairs, 2 pairs | the guard, all that is above plain | the guard looks each second | 53153794659, 53165219853 |
| Processor at rest, of a core | 0.260% | 0.218% (#738) | plain 0.17 on AMD, 0.30 on a Xeon | -16% | 2 pairs, 0.25-0.27, 0.20-0.24 | the guard, 0.05 to 0.07 | the same | 53153804916 |
| First command after a restart | 22.0, 18.7 s | 20.2, 16.5 (#845); 11.4 on this commit | plain 11.1, 9.6; 9.9 | -1.8, -2.2 s | 2 pairs; 3.4 s of each are a delay of the test, now gone; 1 run | the first login | systemd keeps its limit once it runs | 53173572106, 53325857552 |
| Power on to the first login's end, eight disks | 26.1, 26.7 s | 25.2, 25.3, before #845 | equal 21.3, 21.1 | none claimed | 1 pair | eight disks to open, 1 s; spares, 0.55 | each leg checked | 53158489077, 53186447890 |
| A visit of the folder; its processor | 883, 989 ms | 162, 160 (#737) | not measured | -82%, -84% | 1 pair | none seen | an account of its own | 53150602790 |
| `ssh HOST true`, warm | 241, 247 ms | not touched | plain 128, 130 | none | 1 pair | the three greetings, 112 | who enters reads the state | the same |
| A small read alone, two NVMe; its 99th | 130, 214 µs | 120, 163 (#876) | equal 115, 159; plain 116, 163 | -9%, -18% | 12 runs, 0.89-0.94, 0.65-0.97 | up to 4% | each block checked | 53141334433 |
| One NVMe alone: a small read waits; a large file is read | 1 | 0.83; **0.92** (#921) | of plain 1.05; 0.88 | -17%; **-8%** | 12 pairs, 0.74-0.88, 0.86-0.96 | **one run of three read at 0.794 of plain, the limit is 0.80** | the same | 53183973736, 53218480254 |
| With a hard disk as partner: programs, a large file, written | 1 | 0.99, 1.01 (#921) | of plain 0.58, 0.42, 1 run | none | 4 runs, 0.96-1.01, 0.99-1.02 | the hard disk keeps 64 MiB of journal | the same | 53210090940, 53325857552 |
| A service beside the monthly scrub keeps | 17% of its work | all, at half of the disk's speed (#862) | not measured | | 1 pair | the scrub, twice as long | every block read each month | 53183327320 |
| A service leaks 50 MiB/s, a hard disk: nobody gets in for | 68, 103 s | **31, 40** (#913) | not measured | -54%, -61% | 2 pairs; 37, 40 in two more | **past the 20 s of ADR 0252** | the kernel ends the leak alone | 53161049657, 53194286719 |
| The same with memory kept for who enters | 34, 38 s | **22**, 18 (#956) | not measured | -36%, -54% | 2 pairs | 25 to 50 MiB at rest | the same | 53217713692 |
| The same, data that do not shrink | 49, 55 s | **24, 35** (#956) | not measured | -50%, -37% | 2 pairs | **past the 20 s** | the same | the same |
| The image that installs it | 2268 MiB | 2038 (#778, #779) | not measured | -10% | a size | firmware 400, NVIDIA 339 | installed from it, both times | 53164750986 |

## Measured with a command, or computed

| Scenario | Before | After | Reference | Change | Uncertainty | Residual cost | Guarantee kept | Proof |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Weight | 983.1 MiB | 779.3 | equal 935, plain 974, another machine | -21% | a sum | needed 580, firmware 156 of it | each step of the README runs | `nix path-info -S`, `r2d2` |
| To download when our programs alone change, AMD | 810 MiB | 122 (#793, #799) | not measured | -85% | Nix's plan, no transfer | Python 54, Go 48 | it builds what no cache has | `2027-01-01-what-the-servers-ship.md` |
| With a new kernel and firmware | 1152 MiB | 1067 | not measured | -7% | one move | firmware 660 | the same | the same |
| Free room that such an update needs | not measured | 5.0 GiB of files | not measured | | btrfs takes 1.6 less (computed) | the version before stays | the way back | `space.md` |
| Memory past plain, zram full: a hard disk as partner, two disks, eight; eight fast hard disks | 379, 806; 676 MiB | **266, 354; 676** (#921) | the limit, 256 | -30%, -56%; none | computed | 64 MiB for each hard disk in use: with 8, programs are written at 0.60 (53219529146) | files written as fast as before | ADR 0287 |
| The guard sees a switch that ended | 0.05 to 0.93 s | 0.01 (#908) | none has one | | 12 trials | 47 lines | the looks of each second stay | ADR 0285 |

## Still to measure

| Scenario | Why not here | What measures it |
| --- | --- | --- |
| Power, rest and health of the disks, a true flush, a cut under writes, a true firmware | the disks here are memory or a file, and never rest | `installer/first-servers.md`, "At Home", before any file of its owner |

## Left as it is

| What | Figure | Why |
| --- | --- | --- |
| Small reads, 32 at once | 0.72 of plain with one NVMe, 0.77 with two, 12 pairs; 0.85, 0.74 on this commit, a Xeon 8573C | each block is checked: 5 to 11 µs, as in 2026 (ADR 0274) |
| Small synced writes | 0.79, 0.61; 53183973736. **On a Xeon 8573C, two NVMe, 0.28, and 0.48 before the smaller journals: 1 pair, unexplained**; on three others 1.01; 53330662101 | the last write is there after a cut, no block half written |
| A large file written | 0.80, 0.75; on an 8573C 0.60 and 0.65, not judged; within its limits on an EPYC 7763; 53183973736, 53325857552 | each block is written twice |
| Writes at rest, all disks | 3.9 MiB a minute, plain 0.03; 53153804916 | each flush closes sections of the journals |
| A rebuild | a service keeps 23 and 25% of its work; 53146985587 | slower is longer on one copy |
| systemd's limit on mounts once it runs | ten times as quick, the first command does not move; 53188304304 | nobody waits for what it holds |
| The greetings as one program | 79 ms less; 53150602790 | its fault silences three |

## Thrown away

- Of `2027-01-01-what-both-servers-share.md`: the guard "cured"; "about 190 MiB beyond plain", 612 then with eight disks.
- "82 to 49 wakeups a second": a loaded PC. "Twice plain NixOS" for the first command: a delay of the test.
- The disks beside plain NixOS in 2026: a slow clock (ADR 0274).
