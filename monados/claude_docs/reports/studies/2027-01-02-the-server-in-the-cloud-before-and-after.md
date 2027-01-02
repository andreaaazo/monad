<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The server in the cloud, before and after, 2027-01-02

- Budget: 1500 words (the manager session, by the user's delegation, 2027-01-01)
- Skill: none; the user asked for it, one table for each role.
- Commit read: `6aaad128`, against `f32a7521`.

"Equal": a NixOS with LUKS2, btrfs, SSH by key and nftables, but no empty root, no signed GRUB with its guard, no DNS over TLS, no NTS, no
zram, no greeting; "plain": the same with no encryption. 2 GiB, 2 processors. A pair: two runs on one machine of CI. **Bold**: worse, or
past a limit.

## Proven in CI

| Scenario | Before | After | Reference | Change | Uncertainty | Residual cost | Guarantee kept | Proof |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Memory in use, at rest | 287 MiB | 259 (#598, #738, #752) | equal 229, plain 219 | -10% | 6 of 6 pairs, 287-288, 258-260 | 30: resolved 9, zram 8, guard 7, chronyd 7 | NTS, the way back; held by a test, 277 on its machine (#849) | 53190121447 |
| The same, 4 GiB | 377 MiB | 350 (the same) | equal 309, plain 300 | -7% | 3 of 3 pairs | 41 | the same | 53190130175 |
| Processor at rest, of a core | 0.29% | 0.23% (#738) | equal 0.20, plain 0.20 | -16% | 5 of 6 pairs | the guard, 0.05 | it looks each second | 53190121447 |
| Wakeups a minute, at rest | 5130; 3472 | 3530 (#738); 2654 (#852) | plain 1950; 1935 | -31%; -24% | 3 pairs; 2 pairs | the guard, all that is above plain | the same | 53153799828, 53165224495 |
| A login, warm | 180 ms | **195** | equal 138, plain 141 | **+5%** | 5 of 6 pairs, 162-196, 166-205 | the greetings, 58; likely the disk check of #740, not isolated | who enters reads the state | 53190121447 |
| The same, beside a build and a busy job | 318 ms | **331** | equal 217 | **+5%** | 6 of 6 pairs | 114 | nobody refused | the same |
| The worst login, two processors on one of the host | 1.25 s | 1.35 | equal 0.69 | none claimed | 6 pairs; 8 of 2902 past 1 s | the greetings | nobody refused | 53190126073 |
| The same, a disk of 300 operations a second | 5.2 s | 3.4 | equal 5.5, 6.4 | none claimed | 1 pair | | nobody refused | 53190134306 |
| Memory left at the least, an update beside a job of 1300 MiB | 117 MiB | 152 | equal 169, 176 | +30% | 5 of 6 pairs | 17 to 24 | nobody killed | 53190126073 |
| The passphrase to an SSH that answers | 9.1 s | 7.5 (#845) | equal 12.5, which waits for its address | -17% | 1 pair, 5 starts each, in steps of 0.5 s | the work of the key | the key is as slow to guess | 53178929479 |
| Power on to the passphrase, no menu | 5.4 s | 5.3 | equal 4.5 | none | 3 pairs | our signed GRUB, 0.8; of it the check, not isolated | a start that nobody changed | 53173818721 |
| Enter with disk, build and memory scarce | 1.3 s, 1.9 at worst | not touched | not measured | none | 1 pair | 4 builds in place of 8 | nothing killed | 53157113356 |
| The way back with no restart, set to a minute | 62 s, 65 under load | not touched | none has it | none | 1 pair | 2 to 5 s late | nobody shut out | the same |
| A service leaks 50 MiB/s: nobody gets in for | 8, 17 s | 8, 7 (#913) | not measured | -4%, -56% | 2 pairs; 34, 43 in one before | | within the 20 s of ADR 0252; the leak alone is ended | 53194282124, 53157113356 |
| The same, data that do not shrink | 16, 41 s | 13, 8 (#913) | not measured | -18%, -80% | 2 pairs | | the same | 53194282124 |

## Measured with a command, or by hand

| Scenario | Before | After | Reference | Change | Uncertainty | Residual cost | Guarantee kept | Proof |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Weight; units | 759.4 MiB; 167 | 604.5; 155 | equal 934, plain 933 | -20% | a sum | needed 405 | each step of the README runs | `nix path-info -S`, `lando` |
| To download when our programs alone change | 200 MiB | 122 (#640, #793, #799) | not measured | -39% | Nix's plan, no transfer | Python 54, Go 48 | it builds what no cache has | `2027-01-01-what-the-servers-ship.md` |
| With a new kernel | 491 MiB | 407 | not measured | -17% | one move | drivers 128 | the same | the same |
| Free room that such an update needs | not measured | 1.4 GiB of files | not measured | | | the version before stays | the way back | `space.md` |
| An installation moves | 751 MiB | 473 (#632, #648) | not measured | -37% | ten machines, UEFI and BIOS | the image, 342 | the cache signs, each path is checked | `2027-01-01-cloud-install.md` |
| Free memory at the least, in its copy | 612 MiB | 826 (#632), not read since | not measured | +35% | 3 starts, UEFI | | the key work has its memory | the same |
| What it holds in memory to format | 231 MiB | 60 (#712, #778) | not measured | -74% | a sum | past 70 a test is red | a wrong disk is refused | `test-installer-memory` |
| The guard sees a switch that ended | 0.05 to 0.93 s | 0.01 (#908) | none has one | | 12 trials | 47 lines | the looks of each second stay | ADR 0285 |

## Still to measure

| Scenario | Why not here | What measures it |
| --- | --- | --- |
| The disk and the network of a provider, their burst, processor given to others, a restart up to SSH, a login during an update | the limits here are those we set | `installer/first-servers.md`, "In the Cloud", on the first rented server |
| A whole `nh os switch`, timed | the trial has a download and a build, not the rest | a run of its own |

## Left as it is

| What | Figure | Why |
| --- | --- | --- |
| The two queues of the encryption | without them small writes +8%, synced ones -8%, and -38 to -51% in four of twelve; 53171790747 | short of the rule set before |
| An update that gives way to services | at low weight 3.5 times as long, at idle no end in 15 minutes; 53146648635 | a login gains nothing |
| Memory kept for who enters | with a leak 7.3 s and 7.3, 7.8 and 7.2; 53206680214 | the limit holds without it: at home alone |
| The menu of 30 seconds | 25 s a restart, where NixOS takes 5 | a web console is slow to open |
| A login from 200 ms away | 1.64 s, equal 1.65; 53155863671 | 7.5 round trips of SSH itself |
| Writes at rest | 178 to 306 KiB a minute, plain 27 to 34; 53153809778 | the same with the guard stopped |
| systemd's limit on mounts once it runs | ten times as quick, the first command does not move, tried at home; 53188304304 | nobody waits for what it holds |
| Parts of nixpkgs with no use here | 72 MiB | a cut rebuilds at each update what the cache has |

## Thrown away

- "No login over 1 s": 8 of 2902, on two processors of one host.
- "82 to 49 wakeups a second" of #738: a loaded PC. In CI 85.5 to 58.8.
- The writes and the programs at rest of 53146641731: they depend on when they are read.
