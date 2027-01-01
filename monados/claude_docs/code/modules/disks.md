<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Disks

- Budget: 3000 words (the user decided, 2026-12-23)

What the layouts share, and the one of a workstation. Its parts:

- `claude_docs/code/modules/disks/server.md`: the layout of a server, and how it opens;
- `claude_docs/code/modules/disks/format.md`: how disko makes it;
- `claude_docs/code/modules/disks/clear.md`: what it closes and wipes first;
- `claude_docs/code/modules/disks/program.md`: `monad-disks`, which reads, checks and replaces its disks;
- `claude_docs/code/modules/disks/halves.md`: its disks when they did not all run together;
- `claude_docs/code/modules/disks/choice.md`: which of them a start uses then;
- `claude_docs/code/modules/disks/together.md`: what proves that two ran together to the end;
- `claude_docs/code/modules/disks/start.md`: what `monad-disks status` says of that start;
- `claude_docs/code/modules/disks/keep.md`: the command that erases what is set aside;
- `claude_docs/code/modules/disks/mute.md`: a disk that gives no answer;
- `claude_docs/code/modules/disks/status.md`: what `monad-disks status` says of a set, in which order;
- `claude_docs/code/modules/disks/names.md`: how the program reaches a leg, and one that is not open;
- `claude_docs/code/modules/disks/return.md`: which disk that was out may come back;
- `claude_docs/code/modules/disks/roll.md`: what proves it beside a number that md gives again;
- `claude_docs/code/modules/disks/read.md`: the read of the disks in use before an old one is written;
- `claude_docs/code/modules/disks/opening.md`: the same of the closed fast data;
- `claude_docs/code/modules/disks/progress.md`: how far that read is, and what a lost block asks;
- `claude_docs/code/modules/disks/look.md`: what a disk that is out holds, seen read only;
- `claude_docs/code/modules/disks/write.md`: a file of an old disk put back in the closed fast data;
- `claude_docs/code/modules/disks/unread.md`: a disk that does not read;
- `claude_docs/code/modules/disks/bad-blocks.md`: a disk of a mirror that gives bad blocks, both copies good;
- `claude_docs/code/modules/disks/turn.md`: an entering disk or an update, one at a time;
- `claude_docs/code/modules/disks/room.md`: the room that a replace needs on btrfs;
- `claude_docs/code/modules/disks/resume.md`, `records.md`: a replace that a stop cut, and a place that a spare took; the version of each record;
- `claude_docs/code/modules/disks/growth.md`: the cloud disk, enlarged;
- `claude_docs/code/modules/disks/benchmark.md`: what each column of `bench:disks-server` guarantees;
- `claude_docs/code/modules/disks/stick.md`, `close.md`, `try.md`, `pipe.md`: a new key stick; the older keys; its monthly try; an unread output;
- `claude_docs/code/modules/disks/passphrase.md`: a passphrase that somebody saw.

## Files

| File | What it holds |
| --- | --- |
| `options.nix` | the schema: the disks, `hibernation`, `battery`, the type of a disk, and `reservedSize`, which the layout computes and the installer reads |
| `layout.nix` | `disko.devices`, and the assertions on the RAM and that the persistence slice is on |
| `report.nix` | `aes` and `memoryBytes`, from the facter report |
| `keys.nix` | where the keys of the data are |
| `legs.nix` | a server's disks, their partitions and legs, and the names of its units |
| `shared.nix` | what the layouts share; as the three above and `system.nix`, values, not modules |
| `virtual.nix` | the layout of the cloud: `claude_docs/code/roles/cloud.md` |
| `readable.nix`, `readable-test.nix` | `disks/unread.md` |
| `answers.nix` | `disks/mute.md` |
| `clear.nix`, `clear-test.nix` | `disks/clear.md` |
| `script.nix` | `disks/format.md`, `disks/clear.md` |
| `cancel.nix`, `cancel-test.nix` | a scrub's end, in Bash: nixpkgs' brings Python, 138 MiB |
| `server.nix` | `disks/server.md`: the layout of `monad.disks.server` |
| `layout-file.nix` | `layout.json`, what `monad-disks` reads of that layout, each key held to it by `layout_test.go`, and the program itself |
| `upkeep.nix` | the monthly scrubs, checks and tries, disks added again at a start, the read of those in use, a cut replace, the check before an update |
| `start.nix`, `arrays.nix` | `disks/server.md`: how it opens: its initrd, `mdadm.conf`, crypttab, the units that unlock |
| `system.nix` | the subvolumes of the system, with their mount points, `hardened` and `noexec` |
| `home.nix` | `@home` mounted in the initrd, always |
| `login.nix`, `greeting.nix`, `greeting-test.nix` | a server's disks, to who enters: `claude_docs/code/modules/login.md` |
| `crypttab.nix` | the bulk disk in `/etc/crypttab` |
| `missing.nix` | `disks/workstation.md` |
| `initrd.nix`, `cards.nix` | the Adiantum modules, loaded on demand; those of disk cards |
| `root.nix` | `/` emptied at every boot, always |
| `program/` | `disks/program.md` |
| `passphrase-test.nix`, `passphrase-test.exp` | `disks/passphrase.md` |
| `tests/`, `arrays-test.nix` | the unit tests, a file a topic; `hosts.nix` holds the machines they share |
| `vm-test/` | `machines.nix`: the workstation, on Adiantum with AES in the report; the others: the server, on AES |

## How it works

- One layout, built from the settings of the host, not a base plus deltas, every value
  chosen by benchmark (the user decided): `docs/benchmarks/disks.md`.
- The layout mounts `@persist` at `monad.persistence.root`,
  `@home` and `@cache` below it, and `@monad` at `monad.nix.repository`, of the Nix slice.
- `root.nix` and `home.nix` find the mount points of `system.nix` in
  `config.fileSystems`, not in `disko.devices`.
- `home.nix` sets `neededForBoot` on `@home`: nothing in the initrd reads it since ADR 0258.
- No option of the slice has a default (the user decided). `declared` in `options.nix`
  drops `emptyValue` and wraps `substSubModules`, or a missing list or `nullOr` would be
  read as `[ ]` or `null` in silence.
- NixOS rebuilds a submodule by `substSubModules`, which drops an `addCheck` on it in silence: `checked` keeps it (trial).
- `type` and `battery` are settings, which the installer reads from the machine
  (`claude_docs/code/installer.md`): the pinned nixos-facter does not report them (the
  user decided).
- A `type` that the name of the disk denies, as `hdd` under `nvme-…`, is refused, by the `apply` of `type` (ADR 0259).
- A check that `disko --flake` must see is a type or an `apply`, never a NixOS assertion
  (the user decided): it builds no toplevel (`cli.nix`).
- Each kind of `holds` has a subvolume, on the bulk disk `nofail`: `ai` `@models`,
  compressed on an `ssd` only; `data` `@data`, `gaming` `@gaming` and `vms` `@vms`, never
  compressed, the last with no copy-on-write.
- Work is always in `@home`, at `/persist/home`. The subvolumes of `system.nix` and
  `@swap` are compressed with `zstd:1` (benchmark).
- `compress=` holds for the whole file system, so a kind not to compress gets `btrfs
  property set … compression none` in the `postCreateHook` (`properties`), and `@vms`
  `chattr +C`.
- `luks`: LUKS2, `--sector-size 4096`, `--luks2-metadata-size 64k`, the passphrase of the installer
  (`claude_docs/code/installer/program/internal/installation/passphrase.md`), a recovery key (`enrollRecovery`), but on the cloud (`claude_docs/code/roles/cloud.md`). Without AES both disks use Adiantum (`--cipher
  xchacha12,aes-adiantum-plain64`).
- The dm-crypt queues: an `ssd` with AES bypasses both (`bypassWorkqueues`),
  being slower than the CPU; an `nvme` with AES on a battery only the write queue
  (`--perf-no_write_workqueue`), to save CPU; an `nvme` without a battery none.
- disko formats with `--persistent` (`lib/types/luks.nix`): the header keeps these flags.
- Adiantum is in every initrd: a disk keeps its cipher, and the report of a new processor,
  with AES, left it closed (trial).
- `initrd.nix` holds the names the kernel requests, `crypto-*`: the whole alias loads, the
  fastest wins (`crypto/api.c`).
- `/`, with `/tmp`, is on the disk, in `@root`, and empty at every boot (the user decided).
- `reset-root`, in the initrd, creates an empty subvolume and swaps it with `@root` (`mv
  --exchange`), so there is always a root; the old one is `@previous` until the next boot.
- It runs after `local-fs-pre.target`, so after a resume, which it would corrupt.
- Without `RemainAfterExit` it ran again: `@previous` stayed the system.
- `wantedBy`, not `requiredBy`: with no space for metadata the old root starts, not the
  emergency mode, which a locked `root` cannot enter.
- One old root only (the user decided): `sudo mount --mkdir -o
  subvolid=5 /dev/mapper/system /run/disk`, then `/run/disk/@previous`.
- AES counts when every CPU of the report has it; no CPU, or one with no features, fails.
- The swap file is twice the RAM (the user decided), from `phys_mem` of the report; a sum
  of zero fails (`noMemory`).
- Hibernation: the file must hold the swap already there and the copy of the RAM, a page
  in zswap in both, or the machine stays on. disko sets no `resume=`: `systemd-sleep`
  writes the offset to the EFI variable `HibernateLocation`, which the initrd reads
  (`hibernate-util.c`).
- `/persist/keys/bulk.key` unlocks the bulk disk in stage 2, through `/etc/crypttab` with
  `nofail`: the boot never waits (benchmark).
- The mounts of the bulk disk and of each btrfs set of a server name by `x-systemd.after` the unit
  that opens each LUKS below them, so a stop closes LUKS last. systemd orders the two by
  `blockdev@.target`, which NixOS does not install (`upstreamSystemUnits`, `systemd.nix`): a power
  off or a restart with data still to write found LUKS "still in use", and its unit failed (trial).
  No damage seen: at the next start, after each, a scrub read all the data of `bulk` and of the two
  `fast` disks with no error. That target alone is not enough: the mount of a btrfs names one of
  its disks, and the LUKS of the other still failed (trial). The day nixpkgs installs it, nothing
  here changes. The option starts nothing, and a switch to it remounts, with a file open (trial).
  The cloud needs none: the initrd opens its one LUKS, and no unit closes it (read, not tried).
- A disk that answers nothing holds a stop as without the option: after `JobTimeoutSec` of
  `poweroff.target`, 30 minutes, systemd forces it, and may still wait for the disk (trial, the
  limit cut to 45 s).
- A bulk disk that reads but takes no write makes the stop 5 s longer: LUKS retries for 5 s after
  the unmount gives up, no longer meanwhile. Measured, the unmount cut to 5 s a try: 21.6 s to
  `systemd-shutdown`, 16.6 without the option, and power not off within the 120 s of the trial
  either way. Reckoned at the 90 s of a machine, three tries: about 275 s for 270. Accepted by the
  manager session, on the delegation of the user, as a two-way door.

## The tests of the server

- VM tests, some in `pieces`: `server.nix`: a second format, bad blocks, replaces, SYSTEM last or alone;
  `joined.nix`: a second disk, a spare, unread; `grown.nix`: a third, replaced, each
  cut, the version before; `partner.nix`: each mirror lost; `scrubbed.nix`: scrubs, checks, replace;
  `halves.nix`, `spares.nix`, `mute.nix`, `stick.nix`. How they fill a btrfs, and their timing: `disks/room.md`.
- Their servers, and those of `boot` and `update`, come from `server-nodes.nix` with `quick-keys.nix`: the slot of the
  key file is pbkdf2, 1000 rounds, and the recovery one argon2id, since disko gives `luksAddKey` no argument
  (ADR 0143). They do not see how long a key file takes to open at a start, nor the memory it wants.
- `true-keys.nix` sees both, on 1 GiB of RAM, for each way a disk opens: the system, `fast` on md, `large` on
  btrfs, as `fast` there. It installs, starts and replaces a disk, every slot argon2id. `tests/nodes.nix` lists the
  tests with true keys.
- `core/true-keys.nix` refuses a weak key on every machine that is not of a slice's test or benchmark, by what
  disko runs: `_create`, the text that each of its scripts that format holds, the installer's and the one of `task run`
  too. `system.build.toplevel` holds the steps of `monad-disks`, `layout.json`, which format a disk that joins or is
  replaced with the same arguments: only the `assertions` of that file refuse it. disko's `destroy` formats nothing and
  passes: it wipes, then the format is refused. Rejected: the check on `disko.devices`, which read that
  text for any value of a machine, even its name: twice the memory, three times the CPU of the unit tests. A whole
  system, which reads it anyway, costs the same (measured).
- `tests/keys.nix` lists each file that makes a key, names a quick one or drops a module, the ISO's included.

## Benchmark

- `task bench:disks`, 30 minutes, formats each disk by `layout.nix`, without
  `enrollRecovery`. It measures:
  - space, writes and reads of the programs: `compress=zstd:1`;
  - game: no compression on `@gaming`;
  - written by reading: `noatime`;
  - VM image after random writes: no copy-on-write on `@vms`;
  - game save after random writes, HDD: `autodefrag`;
  - large file, the median of three reads, CPU per GiB: the cipher, its sectors
    and queues, `xxhash`.
- The NVMe is `null_blk`, so the cipher is the limit; `qemu64` has no AES.
- The NVMe is memory, slow the first time it is written: each disk is emptied before a format. Of 32 rows in CI, ten
  had a slow first round, and none has.
- It fails past `LIMITS`, or under `AT_LEAST`: the random writes of a laptop (worst of 76 runs, 1.35), a
  game left whole, which its space hardly tells (simulated).
- `task bench:disks-server`, 30-82 minutes: the server. An HDD is throttled
  only while measured, and each LUKS has one quick key, that of the tests:
  `mkForce` drops the recovery one, always argon2. QEMU skips flushes: synced writes alone
  choose nothing. It fails on programs not compressed, or a loss off or past its limit twice in
  three measures: that of `OWN_LIMITS` for its generation, else `LIMITS` (ADRs 0113, 0119, 0121).
- A generation is `<CPU family>-<model>` of `/proc/cpuinfo`. One not in `OWN_LIMITS` is judged
  only on that space: page and log say so, and the run is neutral (ADR 0153,
  `claude_docs/topics/release.md`). It keeps the artifact `disks-server-not-judged-<generation>`.
- A run past a limit of `LIMITS`, within that of its generation, says `judged-past-common`: it
  closes no issue, and `stable` takes it only with no red since the last run within them (ADR
  0160). One measure says so: only a loss past its own limit is measured twice more.
- At the third, the job Ask for limits opens an issue (`../scripts/ci/ask-for-limits`):
  `../CONTRIBUTING.md`, "A Processor with No Limits", says when and how to add them, and the unit
  test then prints the line of `OWN_LIMITS`, from the first three. A later run only adds its
  columns.
- A job of its own, since `alert` does not start after a skipped need; it writes with the token
  of the workflow, as `alert` does (`claude_docs/topics/ci/alerts.md`).

## Rejected

- The Adiantum modules in `boot.initrd.kernelModules`: the generic `nhpoly1305` comes
  first, and the faster never load
- `compress-force`; models compressed on NVMe or HDD: it recompresses games and models,
  with more CPU; slower (benchmark)
- `--perf-high_priority`; single metadata: a higher latency (benchmark); the spare copy
  of the metadata lost
- `zstd:3` on HDD, `zstd:-3` without AES: no less space than `zstd:1`, or more CPU
  (benchmark)
- RAID5 for the large data: ADR 0113
- `battery` from the chassis type of the report: a guess (the user decided)
- A swap file as large as the RAM; `resume=` with `noresume`: no hibernation with the
  RAM full, worse with zswap (the user decided)
- `/` or `/tmp` in RAM; only the home on the disk: a large file fills it; two ways to do
  one thing (the user decided)
- An empty snapshot; emptying `/` at the shutdown: more to keep; a power cut skips it
  (the user decided)
- `systemd.volatile`, an overlay, a partition with a random key, ZFS or bcachefs for
  `/`: in RAM; a fixed size; not in the kernel (the user decided)
- The old roots for 30 days: caches and downloads pile up (the user decided)
- `mdcheck` of mdadm: it marks an array checked when cut too (4.6)
- The state btrfs keeps: text only, still `finished` when the next cannot start
  (`cmds/scrub.c`, 7.3)

## Open points

- `home.nix` and its test can go, in a change of their own: it moves a mount of every role.
- Adiantum, the empty `/` and hibernation are tested in VMs only. systemd waits 2 minutes at
  most for the device of `HibernateLocation`; not verified: whether the LUKS prompt counts.
- Linux 7.0 drops `crypto-nhpoly1305` (`crypto/Makefile`): on that update no initrd builds, and
  CI stops it, until `initrd.nix` drops it.
- No VM boots an AES `ssd`: the benchmark opens one, a unit test holds its queues.
- In a VM the watchdog (`iTCO_wdt`) restarts within 20 seconds of a resume: check a real
  one; `task run` cannot hibernate.
- Not measured: a real disk (the `fio` of ADR 0113, in `installer/README.md`, on the first server, which needs the network:
  ADR 0171), a server on SATA SSDs, on HDDs alone, on three
  fast disks or without AES, `@models`, the swap file, the second disk's unlock, an HDD as
  system disk, wear, battery, Adiantum with the queues of AES.
- Cause unknown: three HDDs get 18% more requests than plain (trial); random writes on two
  NVMe fall at times, 3450 to 2660.
- The limits pass +65% CPU in four rows, to 233 (one NVMe: Xeon 96): 37 runs tighten none.
- No task adds a run to `runs.csv`: 98 numbers each, by a throwaway script for the first issue. Next: with
  the second that asks for the limits of a generation.
- Each round writes the large file once and reads it three times; in the rounds of one run a
  format took 3.6 to 4.9 s. Three writes a round, 7 minutes more (estimated), are left out (the
  manager session decided, for the user, on 2026-12-27): a loss past its limit is already
  measured twice more. Next: a red there that those two measures do not settle.
- A run in progress while the limits of its generation merge opens their issue again: close it.
- Since `4557a01f` the Firefox that the benchmarks write takes 277 MiB of 411, not 209 of 400, on
  both processors seen: a third less, no longer half as the words of `limits.py` say.
- The third run of `6-106` is that commit, and has the lowest share in three of its five limits.
  Not known why: Firefox does not explain it all, since on one NVMe the random and the synced
  writes, which hold no program, are 8 and 7% under the first two as well; and `disks`, on one
  EPYC before and after, keeps its shares. One run cannot tell the new nixpkgs from its machine.
  Next: the next runs there; if they stay above, take those limits again without it.
- A red can still close with its loss there, at a run of a generation that loses less and stays
  within the common limits: 9% of the next runs at 1.6 times worse (ADR 0160). And a loss seen
  first past them, on a Xeon, reaches `stable` until a run of another generation is red. What
  settles both: a red whose next run closed it with no fix between, or that names a merge
  already released.
- The test machines read time from `acpi_pm` (`test-instrumentation.nix`, nixpkgs), out to QEMU at
  each read: not measured, how much of the waits and synced writes of both benchmarks it is.
- `steps.py`: a second `declare()` in one start empties its files.
