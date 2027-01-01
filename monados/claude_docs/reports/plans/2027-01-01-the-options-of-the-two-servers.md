<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Plan of the options of the two servers, 2027-01-01

- Skill: /staff-pianifica
- Commit read: `427d62cd`.
- Area: the options of optimisation of the server, the cloud and their base, by principle 19 and ADR 0178.
  The ideas left and the trials: `source/2027-01-01-the-options-of-the-two-servers/ideas.md`.

## Summary

- On a server the one question that tunes it, speed or room, passes.
- Six options say again what the data, or another option, already say: they go.
- Two settings need no question and may gain much: builds that give way to who enters, and the queues of the
  encryption. Neither is measured on a server.
- First: the data of the disks with less in them (1), before a real server holds them; then the options of Nix (2).
- Settled: one constant caps the compressed memory; `host.nix` of a server changes now.

## Gap

"Read": the machine, or the rest of the data, says it.

| Option | 1, missing | 2, useful | 3, measured | Verdict | Evidence |
| --- | --- | --- | --- | --- | --- |
| `memory.compressed` | read: `zram-generator` takes the RAM at each start | only past 32 GiB of RAM | the table, 4 MiB for each GiB; the loss, not yet | goes: a constant | `roles/base.nix`, `zram_drv.h` |
| `disks.server.alone` | read: the length of `disks` | no: any other value is refused | – | goes | `disks/options.nix`, `layout.go` |
| `partner`, `partnerSize` | no | yes | `disks-server` | one answer: both or neither | the same |
| `nix.sources` | read: who evaluates keeps them, and `nix.folder` says who | yes | 209 MiB | goes | ADR 0171 |
| `nix.tools` | no reason is written for a workstation | yes | 150 MiB on a server | goes: on no machine | `nix.md` |
| `nix.leftovers` | no: a test needs it apart | yes | – | stays, said by each role | `vm-test/wide.nix:166` |
| `nix.nixpkgs.rev` | read: `system.nixos.revision` | – | – | goes | equal on the three hosts |
| `disks.*.type` | read for NVMe, virtio, eMMC and SATA; asked for USB, SAS, RAID and a silent SATA | yes | each kind has its table | stays: the PC evaluates the server, and nixos-facter 0.4.4 does not report it | `kind.go` |
| `set`, `systemSize`, `fastStack` | worked out by the installer | yes | `disks-server` | stay: they record the format | `layout.go` |
| speed or room, asked | yes | yes | `disks-server` | stays | ADR 0138: 35 sets of three disks in 594 |
| `network.clients`, `boot.server.menu`, `wayBack` | yes | yes | – | stay: of the role | `roles/` |
| `firmware.server` | a part added later would not start | yes | 1207 MiB, then 981 | stays | `firmware.md` |
| `power.server` | the kernel reads the processor | yes | no: it waits for a real server | stays | `power/server.md` |
| `boot.server.minutes` | – | one value, 10 | – | stays, for the tests | `vm-test/cloud.nix` |

- `fastStack` cannot be worked out later: a lone server that gains a disk stays `md`, where two new ones are
  `btrfs`.
- Outside the rule, as in the spec of 2026-12-30: the disk to format, the stick, the person, their keys, the
  time zone, `stateVersion`.

## Conflicts

- **The spec of 2026-12-30** kept `alone` and `partnerSize` as records, and left the options of the slices out. What
  changed: `alone` records nothing that `disks` does not, and the mandate now names the slices.
- **The write queue.** On an NVMe with AES only a PC with a battery skips it (`modules/disks/shared.nix`). Our history,
  same disk and cipher, five results: random writes 39 to 56% more, a large file from 3% more to 34% less.
  With `xxhash`, btrfs submits a large file from one thread (`fs/btrfs/bio.c:662`), which then encrypts it alone:
  the processors should decide (inferred). 4 measures it, for a server alone.
- **The disk of the cloud gets no queue set**, where a SATA SSD skips both, slower than the processor (`disks.md`).
  5 measures it.

## Dependencies

- `memory.compressed` waits for the value and the loss that the audit of the base measures.
- 3, 4 and 5 wait for a workflow that pairs two commits on one runner: another work, not in this commit.
- 1, 4 and 5 touch the same slice: one at a time.

## Plan

1. **The disks of a server, said once.** `alone` and the pair of the partner leave `host.nix`; an old key is
   refused with what to delete; so is a name `nvme-…` with another `type`. Two-way today, one-way from the first
   real server. `/implementa`, full (`modules/disks/`).
2. **The options of Nix.** As in the table, on ADRs 0171 and 0208, whose lines a new one replaces; no default for
   what is left. `persistence.files`, which nobody sets, goes too. Two-way. `/implementa`, full (`modules/nix/`).
3. **Builds give way to who enters.** `nix-daemon` in a slice of its own, with `CPUWeight = "idle"`. On a PC, two
   units side by side: a waiting program went from 3.5 to 0.06 ms (median); the build took 12% more beside one that
   wants a processor. Nix's own `idle` policy did not help. First SSH during an update, on the role.
   Two-way. Full.
4. **The write queue of an NVMe of a server.** First on its own layout, with 2, 4 and 8 processors;
   `write-queue` of `trials.patch`, never run, has one disk. Kept only if random writes gain 10% and no large file
   loses 10%. `monad-disks` opens a disk that joins by its own command (`layout-file.nix`): without the flag
   there too, it is lost in silence. Two-way. Full.
5. **Both queues of the disk of the cloud.** The same, on 1 and 2 processors, the disk as slow as a
   provider's. As 4.

Then `memory.compressed`, once its value is known.

Why this order: 1 is free today and asks a migration after the first server. 2 needs no measure. 3 keeps a
server reachable under load, where 4 and 5 make it faster. The strongest case for another order puts 4 first:
small synced writes are the worst loss of a server, 60% against a plain NixOS. But that row is the
system on md: its loss is the journal of dm-integrity (inferred), which the flag keeps.

## To decide

Answered by the manager session, on the user's delegation:

1. `memory.compressed` one constant, a workstation past 32 GiB too? Yes, once its loss is in figures.
2. 1 before the first real server? Yes, now, with no migration.
3. 3, 4 and 5 only on their numbers from CI? Yes; 4 only if both measures hold on the layout of a server.

## Independent critique

- Level: normal, because the order decides what is built next, and each item gets its own level.
- Critic: `.claude/agents/critic.md`.
- Count: 10 findings: 10 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 182511 tokens, 3 minutes. None was blocking, so no rebuttal.

### Brief

You are the independent critic of a plan of the monados project (a NixOS flake and its installer). Find what is wrong. Each finding with evidence anyone can rerun.

Repository: `<repo>`.

#### The work

- `<repo>/claude_docs/reports/plans/2027-01-01-the-options-of-the-two-servers.md`: the draft. "To decide" says PENDING and "Independent critique" is empty on purpose.
- `<repo>/claude_docs/reports/plans/source/2027-01-01-the-options-of-the-two-servers/ideas.md` and `trials.patch`: its tables and its trials.

#### The request (translated)

The search of new options ends. What stays: the options of optimisation, those there are and those held as candidates, judged by principle 19 and ADR 0178, from the study of 2026-12-30, for the server, the cloud and their common base: can the machine read the fact by itself (then the option goes, and it is read), does it change something real, is the gain measured on the common cases, does it need no new program. What is of the workstation alone waits: write where you stopped and what its trial said. Any figure still needed comes from CI. Deliver the list of the options that should go, stay or be read by the machine, each with its proof; and save the rest with one line for each idea left.

#### The evidence

- The raw results, in `<scratch>/trials/`: `nix/host/rows.jsonl` (builds that give way), `nix/eval/main.jsonl` (the heap of Nix; `nix/summary.py` prints it), `memory/out/*.jsonl` (`memory/show.py` prints it), `radio/out/second/log` (lines MEASURE), `screen/choice.tsv` (`screen/stats.py`, run from its folder, prints it), `harddisk/out/smoke.log` (lines RESULT).
- `<repo>/benchmarks/results/disks.jsonl` and `docs/benchmarks/{disks,disks-server,server}.md`.
- Pinned nixpkgs: `/nix/store/7xckwygydd441bm4sqg2m5s8rxhsj0zy-source`. Parts of Linux 6.18.71: `<scratch>/src/linux`. systemd 262.2: `/nix/store/cd7m9q6a5xg08vs9ppq2fxfniyplrw4j-source`.

#### The bar, read before you judge

`<repo>/CLAUDE.md` first; `claude_docs/principles.md` (10, 15, 16, 17, 18, 19); `claude_docs/decisions/0178-*.md`, `0113-*.md`, `0138-*.md` and the register `claude_docs/decisions/README.md`; `claude_docs/reports/specs/2026-12-30-the-options-worth-having.md` with its source folder; `README.md` ("It Asks Only What It Cannot Know", "Server", "Server disks", "Cloud"); `.claude/skills/revisiona/checklist.md`; `claude_docs/code/modules/{memory,nix,disks,firmware}.md`, `claude_docs/code/modules/disks/server.md`, `claude_docs/code/roles.md`; the code: `roles/*.nix`, `modules/disks/{options,shared,server,virtual}.nix`, `modules/nix/options.nix`, `modules/boot/options.nix`, `installer/program/internal/layout/layout.go`.

#### The questions

1. Is a verdict of the table false: an option said to be readable that is not, or said to change nothing that changes something, or an option of optimisation of the server, the cloud or the base that the table misses?
2. Does the plan read the README and the request as they are, no less and no more, and does its order hold? Is a door wrong?
3. Does a number differ from its raw result, or is something presented as measured that was inferred, or never run?
4. Would an increment break a decision in force?

By words: no WebFetch, no long test (nothing that starts a virtual machine or a benchmark), nothing written in any working tree. At most 400 words, as your definition says; never drop a blocking or important finding.

### Reply

- Given: the draft, its `source/` folder, the raw trials, the bar and the code. Not given: any verdict of the author, any run on a server, or the "audit of the base" that the plan cites. This reply runs past 400 words so that no important finding is dropped.
- Tools: Read, Bash, WebSearch (not used), SubagentHandback. I evaluated the three hosts once in a scratch copy, since removed.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | `nix.leftovers` is not "read" from `nix.folder`: equal values on three hosts are a coincidence. `server-wide` needs `folder = false` with leftovers kept, or its start cleans the store of the PC that it mounts. | important | `modules/boot/vm-test/wide.nix:166` (`mkForce true`) and `:253` (`mountHostNixStore = true`); `tests/nodes.nix:25` refuses such a machine | verified | a design without the option where `wide.nix` passes that rule and keeps `folder = false` |
| 2 | Increment 2 undoes the switches by which ADRs 0171 and 0208, both in force, take effect, and cites neither. A unit test also keeps sources and tools apart on purpose. | important | ADR 0171, "Decision" (`monad.nix.sources = false`); ADR 0208, "Decision" (`monad.nix.leftovers = false`); `testKeepsTheSourcesApartFromTheTools` in `modules/nix/tests.nix`; no match for `0171` or `0208` in the plan | verified | a line of the plan that names both ADRs and what replaces them |
| 3 | Increment 4 would be lost in silence on a disk that joins or is replaced. `monad-disks` builds its own `cryptsetup open --persistent` from `allowDiscards` and `bypassWorkqueues` only, and never reads `extraOpenArgs`, where the write-queue flag lives. The plan names `shared.nix` alone. | important | `modules/disks/layout-file.nix`, `unlocking`; `modules/disks/shared.nix:97-99` | verified in code, not run | a `layout.json` whose open command carries the flag |
| 4 | The trial named for increment 4 does not measure "the two NVMe of a server". It has one `null_blk`, one LUKS and a plain btrfs: no md, no dm-integrity, no RAID1. | important | `trials.patch`, `write-queue/trial.nix` (`nr_devices=1`) and `trial.py` (one `mkfs.btrfs`) | verified | a version of the trial built from `modules/disks/server.nix` |
| 5 | "All is on Linux 6.18.71" is false for the one trial behind increment 3. It ran on the PC itself, by `systemd-run --user` and `taskset`, and the PC runs 7.3.11. | important | `trials.patch`, `builds/sched.py`; `uname -r` gives `7.3.11-arch1-2`; rows written 2027-01-01 04:26, uptime 23 h | verified; the kernel at that hour is inferred from the uptime | a log of that trial showing 6.18.71 |
| 6 | The row "as today, two units of one slice" is not today: by the draft's own words the daemon is in `system.slice` and SSH in `user.slice`. The plan's "went from 3.5 to 0.06 ms" therefore has no measured "before" for a server, and its text does not say so. | important | `ideas.md`, "Builds that give way"; `sched.py` puts both in `nixtrial.slice` | verified | a run of `builds/daemon.nix` with its `other` variant |
| 7 | "1 and 2 need no measure" contradicts the next sentence: 2 waits for a cap from an "audit of the base" that has no path and is not in the tree. The same cap would reach workstations past 32 GiB, with its loss "not measured", though the request leaves the workstation waiting. | important | the plan, "Dependencies" and "To decide" 1; `claude_docs/code/modules/memory.md` ("not measured") | verified | the audit's path, and its number for a workstation |
| 8 | 3, 4 and 5 need "the workflow that pairs two commits on one runner", which does not exist at this commit. The plan neither says so nor makes it an increment. | important | no match for `pair` in `.github/workflows`, `scripts` or `monados/scripts`; a local branch `worktree-bench-compare` exists, which I did not read | verified | that workflow merged, or named as a dependency with its work |
| 9 | Increment 4 takes the battery out of a workstation's choice after a measure on a server only. The flag is there to save CPU on battery, and a benchmark limit guards it on a laptop. | important | `claude_docs/code/modules/disks.md`, "The dm-crypt queues" and "Benchmark" (1.2 times) | verified | a laptop row in the measure, or the change held to servers |
| 10 | The plan reverses the study it was told to start from, without saying so. That study kept `alone` and `partnerSize` as records of the format, and set the slices' options aside because "nobody is asked". | important | `specs/source/2026-12-30-the-options-worth-having/options.md`, "The options of today" | verified | a line that names the reversal and what changed |

Minor findings left out: 3 (the candidates on the speed of the line and on databases are not carried over; `narHash` has no verdict beside `rev`; the `idle` policy made the 99th percentile worse, not equal).

- Runner-up: keep the four options of `monad.nix`. They are set by the role and asked of nobody, so removing them gains no speed, room or question; it costs two ADRs and the exception of `server-wide`. Increment 2 would then be `memory.compressed` alone, once its cap is known.
- Right as it is:
  - `alone` repeats the length of `disks`: `options.nix` refuses every other value. The ADR that required it, 0038, is superseded.
  - `partner` and `partnerSize` are already refused unless stated together.
  - `nixpkgs.rev` equals `system.nixos.revision` on all three hosts (evaluated).
  - The battery figures match `disks.jsonl`: random writes +39 to +56%, large file +3 to -34%.
  - The builds table, the heap, `vm.swappiness`, the radio, the monitors and `bfq` match their raw results.
  - `xxhash` does make btrfs submit from one thread (`disk-io.c:2037`, `bio.c:662`).
  - The cloud disk gets no queue setting, as stated.
  - Increment 1 before the first real server is the right order, and its door is right.

### Verdicts

Each evidence was rerun on 2027-01-01.

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted: `leftovers` stays, and each role says it | `wide.nix:166` and `:253`; `tests/nodes.nix`, "deletes at its start the store of the PC" | `held:` `claude_docs/sources.md`, "what it shows is inferred" |
| 2 | Accepted: increment 2 names both ADRs, and the new one that replaces their lines | `monad.nix.sources = false` in 0171, line 41; `monad.nix.leftovers = false` in 0208, line 40 | `held:` `CLAUDE.md`, "Where to look", 3 |
| 3 | Accepted: increment 4 names `layout-file.nix` | `unlocking` reads `allowDiscards` and `bypassWorkqueues` alone | `held:` `CLAUDE.md`, "Where to look", 2 |
| 4 | Accepted: the plan says that the trial has one disk, and asks the layout of the server first | `nr_devices=1`, one `mkfs.btrfs` | `work:` a trial written for the processors, named for the layout |
| 5 | Accepted: `ideas.md` says what ran on the PC and on which kernel | `uname -r`: `7.3.11-arch1-2` | `held:` `claude_docs/sources.md`, "each other difference is named" |
| 6 | Accepted: the row has its true name, and both files say that no "before" of a server exists | `sched.py`, `--slice=nixtrial.slice` | `held:` `claude_docs/sources.md`, "each other difference is named" |
| 7 | Accepted: `memory.compressed` leaves 2 and waits for its figures, a workstation's too | the two sentences of the draft | `work:` two lines of this draft |
| 8 | Accepted: "Dependencies" says that the workflow is another work, not in this commit | no such workflow in `../.github/workflows/` | `held:` `.claude/skills/staff-pianifica/SKILL.md`, "Dependencies before value" |
| 9 | Accepted: 4 is for a server alone | `disks.md`, lines 96 and 173 | `held:` `.claude/skills/staff-pianifica/SKILL.md`, "Conflicts found before a design" |
| 10 | Accepted: it is the first of the conflicts, with what changed | `options.md`, line 25 | `held:` `CLAUDE.md`, "Where to look", 3 |

The runner-up is taken in part: `leftovers` and `folder` stay.

## Sources

Read on 2027-01-01:

- nixpkgs of `flake.lock`: `zram.nix`, `nix-daemon.nix`; disko: `luks.nix`.
- Linux 6.18.71: `zram_drv.h`, `bio.c` and `disk-io.c` of btrfs, `memory.c`.
- systemd 262.2: `systemd.resource-control.xml`.
- `benchmarks/results/disks.jsonl`, `docs/benchmarks/`.

Not verified: real hardware; 3, 4 and 5 on a server.
