<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Rows of the cloud server, from monados-perf-cloud, 2027-01-01 16:40

Machine of every CI row: role `cloud` whole, 2 GiB, 2 processors, UEFI, one virtio SCSI disk of 40 GiB, the runner's Internet. The processor of the runner differs by run and by pair (EPYC 7763, 9V45, 9V74; Xeon 6973P-C, 6975P-C, 8573C), so a pair is compared with itself alone; the logs of 53173818721 and 53171790747 do not say it.
"Before" is main at 465466c9 with the trial on top (49fef830). "After" is main at 0fece583, with #598, #640, #738, #752 and #740, and the same trial (4b037181).
Reference B: NixOS of the same version, LUKS2 with the same key work, btrfs, SSH by key, nftables. It lacks: an empty root, the signed GRUB and its guard, DNS over TLS, NTS, zram, compression, xxhash, LUKS sectors of 4096, the greeting. Reference C: the same on ext4 in clear.

## Proven in CI

Rows with six pairs are claims; those that say "one pair" are signs.

Run 53190121447 (cloud), six pairs, green, on five models of processor. Medians of the pairs, the range in brackets.

| Scenario | Before | After | Reference B, C | Change, in how many pairs | Residual cost | Guarantee kept |
| --- | --- | --- | --- | --- | --- | --- |
| Memory in use at rest, MiB | 287.1 [287-288] | 259.4 [258-260] | 229.1, B again 229.0; 218.8 | -28, -10%: 6 of 6. B against itself 0.3% | +30 on B, +41 on C: resolved 9, zram's table 8, guard and restarts 7, chronyd 7, networkd 2 | NTS, DNS over TLS, compressed swap, the way back |
| Processor at rest, % of one core | 0.29 [0.25-0.30] | 0.23 [0.21-0.31] | 0.20, 0.19; 0.20 | -16% at the median: 5 of 6, and +24% in the one where B has +19% | +0.03 | the guard |
| Switches of task a second | 126 [117-133] | 79 [78-84] | 53; 53 | -37%: 6 of 6 | +26 | the guard, each 30 s at rest |
| A login, idle, warm, ms | 180 [162-196] | 195 [166-205] | 138, 136; 141 | SLOWER, +5% at the median: 5 of 6; B 1 of 6 | +58: the greetings | who enters reads the state |
| A login after 15 s of pause, ms | 336 | 350 | 274, 285; 275 | SLOWER, +3%: 6 of 6; B 4 of 6 | +65 | the same |
| A login under a build and a busy job, ms | 318 | 331 | 217, 217 | SLOWER, +5%: 6 of 6; B 3 of 6 | +114 | the same |
| Worst login, in any work, s | 0.61 | 0.92 | 1.06; 0.56 | no claim: the worst of a pair moves by half | - | 1584 logins of ours, none refused, none over 1 s |
| Least memory available, an update beside a busy job, MiB | 929 | 967 | 988, 987; 1075 | +5%: 6 of 6 | 20 less | nobody killed |
| The same, a build beside a busy job, MiB | 1045 | 1096 | 1117, 1105 | +5%: 6 of 6 | 9 to 21 less | the same |
| One build, alone; beside a busy job, s | 14.4; 28.9 | 14.9; 30.0 | 14.2; 29.4 | none | none | - |
| Work left to the job, beside an update; a build, % | 67; 50 | 64; 49 | 72; 51 | none to claim | some 7 beside an update, compression | - |

A login from far, one pair, 12 each (53155863671): 50 ms of round trip 0.46 s, B 0.44; 200 ms 1.64 s, B 1.65: some 7.5 round trips in both.

The time of the download is no figure: 4 to 40 s in every system, the processor idle from 11 to 94%: it waits for the host that serves it. Ours also waits for its disk, 0.8 to 1.5 s in all, and B 0.02 to 0.06: seen, not explained.

Run 53173818721 (cloud-start), red for its last line alone: the head did not name its ruler; every start is in the logs of its six jobs. Base 63f5ba2d (on 465466c9), head 635bd7b3 (on 0fece583, with #598, #640, #738, #752). Five starts of each system in each half: 3 whole pairs, and 3 halves of the head more. It replaces 53146645367, which says the same.

| Scenario | Before | After | Reference B, C | Change | Uncertainty | Residual cost | Guarantee kept | Proof |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Power on to the passphrase, the menu left out | 5.4 s | 5.3 s | 4.5; no passphrase | none | 9 halves of 9 slower than B, by 14 to 20%; B against itself 7% at most | +0.8 s a restart, all before the kernel: from the kernel to the question both take 2.2-2.7 | our signed GRUB, where B has systemd-boot; how much of it is the check of the signature is NOT isolated | 53173818721 |
| The passphrase to an SSH that answers | 8.5 s | 8.5 s | 12.3-12.5; - | none | 9 of 9 | none. NOT a gain of the role: the key work is forced equal, and B waits for the address of dhcpcd, where ours has networkd | the argon2id key work | the same |
| Power on to the end of a command, the menu left out | 14.4 s | 14.6 s | 17.1-17.7; 15.0-15.2 | none seen | 3 pairs: -1, +6, 0%; SSH is seen in steps of 0.5 s, so less than that is not seen; the worst start took 12.1 s to SSH, one of 45 | none | - | the same |
| The menu itself | 30 s, a choice | 30 | 5 | - | - | 25 s a restart | time to pick the version before on a web console | `roles/cloud.nix` |

Run 53171790747 (cloud-tune), six pairs of one commit, 1cc16e23, green outside and each half red for the same last line: 12 machines with 2 processors, 12 with one, the disk held at 7500 operations and 300 MB a second. Both queues of dm-crypt bypassed, against as it is, in the same machine. The rule, written before: small random writes +10%, less processor, no large file -10%.

| Kind | 2 processors | 1 processor |
| --- | --- | --- |
| small random writes, a second | +8% (-8 to +20) | +4% (-1 to +6) |
| their processor for a GiB | -8% | -10% |
| large writes: speed, processor | 0, +6% | 0, +10% |
| large reads, speed | -5% | -2% |
| synced small writes, a second | -8%, and -38 to -51% in four of twelve | +1% |

Verdict: left as it is.

The first pairs under load (53155857561, 53155863671) are replaced by "Six pairs under load".


No run needed, exact:

| Scenario | Before | After | Reference B, C | Change | Uncertainty | Residual cost | Guarantee kept | Proof |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Size of the system | 759 MiB | 678 on main today (`tests/sizes.json`), by #793 and others, not by this audit | 933.6; 933.2 | -81 | none, a sum | 255 less than B | - | `tests/sizes.json`; `nix path-info --closure-size` of `lando` |
| Downloaded only to build, a small move of nixpkgs | 73 MiB | 73 | not measured | 0 | model of narinfo, equal to Nix's dry run; no real update | Python 54, upstream: NixOS/nixpkgs#529425 | the server builds, no key worth root on the PC (ADR 0087) | `pair.py` A B, C D |
| The same, when nixpkgs moves whole | 220 MiB, 878 written | 142, 546 written (#640) | not measured | -79, -332 | the same | Go 48, Python 54 | the programs are equal, section by section | `pair.py` B C |

The data and scripts of the last two: ~/.claude/jobs/6a4a6bed/tmp/update-cost/. On AMD and Intel alike: no firmware and no microcode in the cloud (lando is an AMD guest; Intel read in `facter/firmware.nix`, not evaluated).

## Six pairs under load, three at 4 GiB

53190126073 (cloud-host) and 53190130175 (cloud-four), base 49fef830, head 4b037181. Medians of the pairs; "up" and "down": in how many pairs ours moved that way. Nobody killed; of 2902 logins of ours in cloud-host none refused, 8 over 1 s.

| Measure | Ours before | Ours after | Equal, both | Pairs |
| --- | --- | --- | --- | --- |
| 4 GiB: memory in use at rest, MiB | 376.9 | 349.7 | 309; minimal 300 | 3 of 3 down, 7% |
| 4 GiB: switches of task a second | 123 | 79 | 53 | 3 of 3 down |
| 4 GiB: processor at rest, % | 0.26 | 0.25 | 0.17-0.21 | -16, +13, -13: no claim |
| A login, idle, 2 processors, ms | 175 | 181 | 136 | 5 of 6 up; over the five profiles 22 of 27, median +2.9%; equal 9 of 27 |
| A login under a build and a busy job, ms | 305 | 324 | 222, 214 | 6 of 6 up; over the five 26 of 27, median +4.9%; equal 15 of 27 |
| The worst login, 2 processors, s | 0.50 | 0.49 | 0.34 | all works |
| The worst login, two processors on one of the host, s | 1.25 | 1.35 | 0.69 | all works |
| The worst login, beside a job of 1300 MiB, s | 1.10 | 0.67 | 0.44 | all works |
| A job of 1300 MiB and an update: least memory available, MiB | 117 | 152 | 169, 176 | 5 of 6 up |
| The same: most in zram, MiB | 27.5 | 6.9 | 0 | 6 of 6 down |
| A job of 1300 MiB and a build: least memory available, MiB | 117 | 110 | 117, 134 | 3 up, 3 down: no claim |
| The same: most in zram, MiB | 71 | 37 | 0 | 6 of 6 down |
| One build beside a busy job, two processors on one of the host, s | 67.8 | 63.8 | 59, 61 | 6 of 6 down or equal |
| Work left to a busy job beside a build, % | 48-62 | 48-61 | 50-64 | no claim |

- A login got slower, by some 5% under load. Read and not isolated: the disk check that #740 added to the greeting starts two programs at each login. Told to who has the greetings.
- With the six pairs of cloud, a login under a build is slower in 32 pairs of 33.

## Slow disks and a narrow network

One pair each, one sample a cell, so signs: 53190134306 (Xeon 8573C) and 53190139078. Each cell: ours before, ours after; the equal NixOS in the base, in the head. Nobody killed, no login refused, in any.

| Scenario | Ours | Equal | Reading |
| --- | --- | --- | --- |
| 300 operations and 25 MiB a second: worst login, update beside a busy job, s | 5.2, 3.4 | 5.5, 6.4 | SSH answers, and slowly, on both |
| The same, build beside a busy job, s | 2.9, 3.1 | 2.0, 1.9 | ours later |
| The same, a build alone, s | 0.9, 1.2 | 0.7, 0.8 | - |
| The same: download of the 759 MiB, s | 32.9, 31.1 | 43.9, 40.8 | ours sooner: compressed, it writes about half |
| The same: one build, s | 24.9, 25.0 | 31.5, 29.8 | ours sooner |
| The same: work left to the job beside the update, % | 79, 78 | 88, 88 | compressing takes processor |
| 1 ms further away: worst login, update beside a busy job, s | 0.49, 0.47 | 0.26, 0.29 | - |
| 1 ms further away: one build, s | 17.7, 17.8 | 17.3, 17.1 | no difference |
| 3000 operations, 125 MiB a second: worst login, the same, s | 0.91, 1.10 | 1.07, 0.26 | one sample each, no reading |
| 100 Mbit a second: download, s | 30.3, 31.2 | 30.2, 30.2 | the network decides |
| 100 Mbit a second: work left to the job, % | 73, 73 | 79, 79 | the same cost |

- At 3000 operations the large reads gave 55 to 60 MiB a second, not the 125 of the limit, in every machine: the run is red for it. The two are alike, so they compare; the profile is slower than its name.
- The clock of ours runs 0.2 to 0.6% fast for some minutes after a start, in the head alone: it starts 1 to 1.5 s behind, and since ADR 0282 it is led back and not stepped. No figure here moves by more than that.

## Open, and where it comes from

- A whole `nh os switch` timed: never; the trial times a download and a build, not the initrd, the 300 small recipes, the signing and the switch.
- The first login after a start, and the SFTP of `monad-folder`: no measure.
- What an update downloads, counted again after #793.
- The wait for the mounts after the passphrase, 1.9 s of the 8.5: cured by #845, of monados-perf-base. One pair of 5 starts each (53178929479, EPYC 9V74): passphrase to SSH 9.06 to 7.52 s, power to the end of a command 15.28 to 13.86, without the menu; the equal NixOS 12.5 to 13.0 on both sides.

## Still to measure at a provider

- The true latency and limits of its disk, its steal, its console: a real machine, with the same trial's `load` and `fio` lines. No provider was tried.

## Left as it is

- The two queues of the encryption: above, 53171790747.
- Builds that give way: 53146648635, one pair. At weight 20 an update beside a busy service takes 3.5 times longer, at idle it does not end in 15 minutes, and a login gains nothing.
- The 0.8 s before the kernel: once for each restart, which a person attends to type 64 letters. Its cause inside GRUB is not isolated.
- Of what the system carried unused at 759 MiB, the candidates this audit built were not worth it, the best 12.6 MiB; #793 then found 67 MiB that it had not seen.
- The PC that sends what it built: it needs a signing key worth root on the server.
- The menu of 30 seconds: a web console is slow to open.

## Thrown away

- "Written at rest" and "programs at rest" of 53146641731: both depend on the uptime at which they are read, and B differs from itself by twice (monados-bench-reader).
- The first round, 53136157064 and 53136163221: no figure, the trial stood at the passphrase.

## The readings of `test:host`, `lando`, in use at rest

A machine of 4 processors and 2 GiB, 180 s after the first login, nobody in. The limit: the worst of six, and 7.
Not to be set beside the 260.1 above: that machine has 2 processors, no virtio graphics card, no sound card, and is of 0fece583. The 10 MiB are the kernel's: in reading 2 its `Slab` is 65 MiB against 55.5, and what no kind names some 6 more, while `AnonPages`, the programs', is 25 against 32, since nobody is logged in. Whether the processors or the cards ask for it is not isolated.

| # | MiB | Job | The test, of 960 s |
| --- | --- | --- | --- |
| 1 | 270.2 | 164725068771 | 724 |
| 2 | 268.8 | 164743058175 | 731 |
| 3 | 269.9 | 164753155741 | 735 |
| 4 | 269.2 | 164766295454 | 603 |
| 5 | 269.0 | 164773249273 | 590 |
| 6 | 270.1 | 164778887615 | 594 |

The six are of main before #897, #908, #909, #913 and #915. On main of a707c8d40 the job passed under 277, and did not say its figure (164805556566).

## Measures worth keeping as a benchmark of the project

| Measure | What it guards | Limit and its source | Noise, base against itself | CI minutes, memory | Could one that exists hold it |
| --- | --- | --- | --- | --- | --- |
| Memory in use at rest, on `lando` | what is left for useful work on the least machine, 2 GiB | the worst of six readings in `test:host`, and 7 MiB | 0.5 MiB inside a run; 285 to 287 and 228 to 230 over three processors | 3.3 on a job that exists, 2 GiB | `bench:server`, with an absolute limit, at no minutes: but after the merge, and on the server at home. Today it holds the gap from a plain NixOS, 124 to 127 under 136: a growth of both passes |

Not worth their minutes, and why:

- The whole trial: 46 to 58 minutes a run (estimated). It stays as `trial.patch`, for monadOS Compare.
- Processor at rest: `bench:server` holds the shared base at 1%.
- Switches of task: no budget; the pause of the guard has its unit test.
- Logins, idle or under work: no budget; the worst is 0.87 s, and a runner's own noise moves it.
- Passphrase to SSH: steps of 0.5 s, and the wait for the mounts has a test of its own since #845.
- Time of a download: it depends on who serves it. Synced writes at p99: they move in steps of two.
- Queues of dm-crypt, weights of a build: decided.
- Memory left during a build: `update-cloud` already fails when anything is killed.
