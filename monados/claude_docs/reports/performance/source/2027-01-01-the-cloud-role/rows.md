<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Rows of the cloud server, from monados-perf-cloud, 2027-01-01 16:40

Machine of every CI row: role `cloud` whole, 2 GiB, 2 processors, UEFI, one virtio SCSI disk of 40 GiB, the runner's Internet. The processor differs by run, so no row is compared across runs: 53146641731 EPYC 9V74, 53155857561 and 53146648635 EPYC 9V45, 53155863671 EPYC 7763, 53173814395 Xeon 6975P-C; the logs of 53173818721 and 53171790747 do not say it.
"Before" is main at 465466c9 with the trial on top (cda36b22). "After" is today's main, 0fece583, with the same trial (e13f0078): no run yet, so every "after" is open.
Reference B: NixOS of the same version, LUKS2 with the same key work, btrfs, SSH by key, nftables. It lacks: an empty root, the signed GRUB and its guard, DNS over TLS, NTS, zram, compression, xxhash, LUKS sectors of 4096, the greeting. Reference C: the same on ext4 in clear.

## Proven in CI

Rows that say "one pair" are signs until the six pairs; the start and the queues are claims.

Run 53173814395 (cloud), one pair, base 63f5ba2d (on 465466c9), head 635bd7b3 (on 0fece583, with #598, #640, #738, #752); the head red for its ruler alone. Six pairs are asked for. It replaces 53146641731, which says the same of the "before".

| Scenario | Before | After | Reference B, C | Change | Uncertainty | Residual cost | Guarantee kept | Proof |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Memory in use at rest | 286.5 MiB | 260.1 | 229; 221 | -26 MiB, -9% | one pair; within a half 1 MiB, B against itself 0.5 | +31 on B, +39 on C: resolved 9, zram's table 8, guard and restarts 7, chronyd 7, networkd 2 | NTS, DNS over TLS, compressed swap, the way back | 53173814395 |
| Processor at rest, of one core | 0.27% | 0.23% | 0.20; 0.19 | -0.04 | one pair; windows 0.21-0.24 after | +0.03 | the guard | the same |
| Switches of task a second | 125 | 77 | 53-54; 52-53 | -38% | one pair; windows 77-78 after | +24 | the guard, each 30 s at rest | the same |
| A login, warm | 166 ms | 157 | 131-141; 135-141 | none to claim | one pair, 25 each, 152-175 | +20 to 25: the greetings | who enters reads the state | the same |
| A login after 15 s of pause | 288 ms | 280 | 248-262; 244-253 | none to claim | one pair, 5 each, 265-311 | +25 to 30 | the same | the same |
| Worst login while the update downloads, alone; beside a busy job | 0.30; 0.45 s | 0.33; 0.40 | 0.19; 0.27 | none | one pair, 3 downloads each | +0.1 to 0.2 | none refused, none over 1 s, from beside the server: from 200 ms away each takes 1.6 s and more | the same |
| Memory left at the least while it downloads | 1.2 GiB | 1.2 | 1.2-1.3 | none | one pair | none | nobody killed | the same |
| Written to the disk by a download of 759 MiB | 435 MiB | 376 | 652-763; 791-878 | none to claim | one pair, 358-501 | none: 40% less than B, by the compression | - | the same |
| A login from far: 50 ms and 200 ms of round trip, before the cures (53155863671) | 0.46 and 1.64 s | open | 0.44 and 1.65 | - | one pair, 12 each | none: some 7.5 round trips, as in B; the handshake of TCP is not in it | - | 53155863671 |
| Processor of Nix for that download | 4.0 s | 3.9 | 4.1-4.4; 3.3-3.4 | none | one pair | none | - | the same |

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

Runs 53155857561 (cloud) and 53155863671 (cloud-host), one pair each, commit 35e82378, before #598; red for the download alone, which is thrown away. A build with an empty cache (`go build net/http`) beside a job that takes every processor, holds 256 MiB and syncs 50 writes a second; a login every 2 s. Reference B only. Say "one pair" beside each.

| Scenario | Before | After | Reference B | Change | Uncertainty | Residual cost | Guarantee kept | Proof |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Worst login under it, 2 processors | 0.32-0.42 s | open | 0.23-0.28 | – | one pair; 6 builds, 2 halves each run | +0.1 s: the greetings | SSH answers, none refused, none over 1 s | 53155857561, 53155863671 |
| The same, one processor | 0.41 and 0.43 s | open | 0.23, 0.24 | – | one pair | +0.2 | the same | 53155863671 |
| The same, one processor of the host shared by two (53-55% stolen) | 0.76 and 0.87 s | open | 0.45, 0.43 | – | one pair | +0.3 to 0.4 | the same | 53155863671 |
| The same, the job holds 1300 MiB | 0.42 and 0.44 s | open | 0.26, 0.26 | – | one pair | +0.2 | the same | 53155863671 |
| Memory left at the least, the job holds 1300 MiB | 78 and 83 MiB, 38-44 in zram | open | 138, 161 | – | one pair | 60-80 less | nobody killed, here and in B | 53155863671 |
| Work left to the job while it builds | 47-50%, one processor 62% | open | 49-53%, 64% | – | one pair | none beyond B | – | both |
| Time of the build beside the job | 23-27 s in one run, 35-36 in the other; one processor 110 | open | 23-27, 34-36; 107-108 | – | one pair, two models of processor: never compare across runs | within 5% of B | – | both |

No run needed, exact:

| Scenario | Before | After | Reference B, C | Change | Uncertainty | Residual cost | Guarantee kept | Proof |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Size of the system | 759 MiB | 678 on main today (`tests/sizes.json`), by #793 and others, not by this audit | 933.6; 933.2 | -81 | none, a sum | 255 less than B | - | `tests/sizes.json`; `nix path-info --closure-size` of `lando` |
| Downloaded only to build, a small move of nixpkgs | 73 MiB | 73 | not measured | 0 | model of narinfo, equal to Nix's dry run; no real update | Python 54, upstream: NixOS/nixpkgs#529425 | the server builds, no key worth root on the PC (ADR 0087) | `pair.py` A B, C D |
| The same, when nixpkgs moves whole | 220 MiB, 878 written | 142, 546 written (#640) | not measured | -79, -332 | the same | Go 48, Python 54 | the programs are equal, section by section | `pair.py` B C |

The data and scripts of the last two: ~/.claude/jobs/6a4a6bed/tmp/update-cost/. On AMD and Intel alike: no firmware and no microcode in the cloud (lando is an AMD guest; Intel read in `facter/firmware.nix`, not evaluated).

## Open, and where it comes from

- A whole `nh os switch` timed: never; the trial times a download and a build, not the initrd, the 300 small recipes, the signing and the switch.
- The first login after a start, and the SFTP of `monad-folder`: no measure.
- What an update downloads, counted again after #793.
- The six pairs of cloud and cloud-host, on base 49fef830 and head 4b037181: asked for.
- 4 GiB (cloud-four), a disk 1 ms away or held at 3000 operations (cloud-disk), at 300, and 100 Mbit (cloud-slow): asked for, never run.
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
