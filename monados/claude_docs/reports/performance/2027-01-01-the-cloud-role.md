<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Performance audit of the cloud role, 2027-01-01

- Skill: /perf-analizza
- Commits: `465466c9`, where the day began, and `0fece583`, with its cures

## Summary

- The role had no measure. At rest it holds 31 MiB more than an equal NixOS, and 57 this morning.
- SSH always answers: the worst login under a build took 0.87 s, nobody was killed.
- An update that builds our programs downloads 79 MiB less (#640).
- Worth doing: 1. Five ideas were measured and left.

## Environment and method

- The role beside an equal NixOS (LUKS2, btrfs, SSH by key) and a minimal one, on true disks, 2 GiB and 2 processors, by monadOS
  Compare: no figure is compared across runs.
- The trial and every sample: `source/2027-01-01-the-cloud-role/`. Read four times by another session.
- Noise, the equal one against itself: memory 0.5 MiB, login and start 7%, build 11%.

## Budgets, read or proposed

- Read: the passphrase asked within 60 s, and a build that kills nobody and lets the owner in (spec, C17; `update-cloud`); size, 5%
  (`tests/sizes.json`).
- Proposed: memory at rest, 267 MiB (1).

## Baseline

Medians; too few samples for p90 and p99.

| Path | Before | After | Equal | Pairs |
| --- | --- | --- | --- | --- |
| Memory at rest, MiB | 286.5 | 260.1 | 229 | 1 |
| Processor at rest, % | 0.27 | 0.23 | 0.20 | 1 |
| Login, ms | 166 | 157 | 131-141 | 1 |
| Worst login, build, one processor shared, s | 0.87 | – | 0.45 | 1 |
| Worst login, update and busy job, s | 0.45 | 0.40 | 0.27 | 1 |
| Power to passphrase, s | 5.4 | 5.3 | 4.5 | 3 |
| Downloaded only to build, MiB | 73-220 | 73-142 | – | exact |
| Size, MiB | 759 | 678, `main` | 933 | exact |

- Not measured: a whole `nh os switch`, the first login after a start, the SFTP of `monad-folder`, a provider.

## Profiles

- The 31 MiB: resolved 9, zram's table 8, the guard 7, chronyd 7, networkd 2.
- The start: 0.8 s more before the kernel, with our signed GRUB, its cause not isolated. Then 1.9 s wait for the mounts: cause found, cure on trial, elsewhere.
- Only to build, each update takes Python, 54 MiB, for one script of NixOS.

## Scorecard

- 1 Latency, 2 Throughput, 3 Efficiency: 1, by hand.
- 4 Start: 2, held on the slice. 5 Size: 3.
- 8 Guard: 2, nothing limits the role's memory.
- 6 Data, 7 Client, 9 Production: not applicable, none yet.

## Proposals

Weights: gain 3, security, readability, characteristics 2, effort 1.

### 1. A limit of the memory at rest, in the test of the host

- `test:host`, on `lando`, reads the memory in use after three minutes, counted as `bench:server` does: red past 267 MiB, today's 260
  and the smallest program of the profile. It names the largest programs and the entry to write.

| Option | Sees 26 MiB more | Minutes |
| --- | --- | --- |
| Status quo | no | 0 |
| **In `test:host`** | yes, in NixOS too | 3 |
| `bench:cloud`, rest alone | not in both at once | 15, estimated |
| The whole trial | yes | 50, estimated |

- Runner-up, `bench:cloud`: it tells our growth from that of NixOS. It wins if updates of nixpkgs trip the limit often.
- Risk: 260 is one pair, one processor: read it six times there, keep the worst and 7.
- Proof: this morning's role is red. Two-way, S. Files: `core/vm-test/`, `claude_docs/code/tests/vm.md`.

### 2. Python, upstream

- The minimal one writes the same bytes. NixOS/nixpkgs#529425 already rewrites that script: a comment with the figure is ready.

## Next

- What is not measured, on the first real server.

## Already the best

- Builds that give way: an update 3.5 times longer beside a busy service, or never ended; a login gains nothing (one pair).
- No queues for the encryption: small writes +8 and +4%, where the rule asked 10; synced ones −8% (24 machines).
- A PC that sends what it built: a key worth `root` (ADR 0087).
- GRUB's 0.8 s and the 30 s of menu: once a restart, with a person there.
- A lighter `coreutils`: 12.6 MiB for an overlay.

## To decide

PENDING

## Independent critique

PENDING

## Sources

- Linux, systemd, Nix and nixpkgs at their pins; the pages of DigitalOcean and of GitHub's runners: 2027-01-01.
- Not verified: any provider; Intel in the cloud, only read.
