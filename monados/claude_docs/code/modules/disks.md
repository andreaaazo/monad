<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Disks

- Budget: 3000 words (the user decided, 2026-12-23)

## Files

| File | What it holds |
| --- | --- |
| `options.nix` | the schema: the disks, `hibernation`, `battery`, the type of a disk, and `reservedSize`, which the layout computes and the installer reads |
| `layout.nix` | `disko.devices`, and the assertions on the RAM and that the persistence slice is on |
| `report.nix` | `aes` and `memoryBytes`, from the facter report |
| `keys.nix` | where the keys of the data are |
| `shared.nix` | what both layouts share; as the two above and `system.nix`, a value, not a module |
| `readable.nix`, `readable-test.nix` | `disks/unread.md` |
| `server.nix` | the layout of `monad.disks.server`, its initrd, `mdadm.conf`, crypttab, `layout.json`, the monthly scrubs and checks |
| `system.nix` | the subvolumes of the system, with their mount points, `hardened` and `noexec` |
| `home.nix` | `@home` mounted in the initrd, always |
| `crypttab.nix` | the bulk disk in `/etc/crypttab` |
| `initrd.nix`, `cards.nix` | the Adiantum modules, loaded on demand; those of disk cards |
| `root.nix` | `/` emptied at every boot, always |
| `program/` | `monad-disks`, in Go: `status`, `join`, `replace`, `check-array`, `record-scrub`; in its tests, late changes follow `synctest.Wait` |
| `tests.nix` | the unit tests |
| `vm-test/` | `machines.nix`: the workstation, on Adiantum with AES in the report; the others: the server, on AES |

## How it works

- One layout, built from the settings of the host, not a base plus deltas, every value
  chosen by benchmark (the user decided): `docs/benchmarks/disks.md`.
- The layout mounts `@persist` at `monad.persistence.root`, of the persistence slice,
  `@home` and `@cache` below it, and `@monad` at `monad.nix.repository`, of the Nix slice.
- `root.nix` and `home.nix` find the mount points of `system.nix` in
  `config.fileSystems`, not in `disko.devices`, so both layouts carry them.
- `home.nix` sets `neededForBoot` on `@home`: impermanence creates the directories of a
  home in the initrd; without it systemd makes them readable by every account (trial).
- No option of the slice has a default (the user decided). `declared` in `options.nix`
  drops `emptyValue` and wraps `substSubModules`, or a missing list or `nullOr` would be
  read as `[ ]` or `null` in silence.
- `type` and `battery` are settings, which the installer reads from the machine
  (`claude_docs/code/installer.md`): the pinned nixos-facter does not report them (the
  user decided).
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
- `luks`: LUKS2, `--sector-size 4096`, `--luks2-metadata-size 64k`, a recovery key
  (`enrollRecovery`). Without AES both disks use Adiantum (`--cipher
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

## The server

Design: `claude_docs/reports/designs/2026-12-20-the-disks-of-the-server-4.md`.

- `isDefined` of `main` or `server` picks the layout. The `apply` of `server` holds its
  refusals.
- `set` pins the data of a disk: `fast`, of one kind; `large`, two or more; `none`. A lone
  fast disk needs a `partner` of another kind, faster too: a server grows with no
  reformat.
- Disk `<n>`: `esp-<n>`, 4 GiB, `nofail`, at `/boot/esp-<n>` (`startPartitions`); `system-<n>`, `systemSize`;
  `data-<n>`, the rest; on the partner also `partner-<n>`, `partnerSize`, fourth, so the
  numbers stay when it leaves.
- Every partition is `<device>-part<k>`, not its label (the user decided, ADR 0049).
- The system: `md_system`, RAID1 over dm-integrity on each disk (`integrity-system-<n>`,
  crc32c, the journal, 4096-byte sectors), then LUKS `system`, then btrfs with the
  subvolumes of `system.nix`. Active on the fast disks and the partner, a spare on every
  other (ADR 0041).
- The fast data, `@fast` at `/persist/fast`, by `fastStack`: `md` puts `md_fast` over
  `integrity-fast-<n>`, the partner's too, under LUKS `fast`; `btrfs`, btrfs RAID1 over
  LUKS `fast-<n>` on each `data-<n>`. A server alone is `md`: a second disk joins it.
- The large data, `@large` at `/persist/large`: btrfs RAID1 over LUKS `large-<n>`. The
  metadata of a btrfs set of three or more is `raid1c3`.
- disko makes a btrfs set on its last disk, all open, and mounts the first.
- Reads avoid a partner or a spare slower than the fast disks (write-mostly); writes wait
  for the partner.
- A power cut can lose the last seconds of data not synced, as on plain NixOS; a
  real disk's cache is not tried.
- disko has no dm-integrity type, so a workaround (principle 8): each member's hook
  formats and opens it, and its `device` names it.
- disko creates an array with every member active, so another: it lists the fast disks,
  and the array's `postCreateHook` joins the others, the partner first:
  - `--add-spare`, then `writemostly` in sysfs: with `--write-mostly`, mdadm 4.3 to 4.6
    writes the new member as faulty (`Manage.c:1004`; trial).
  - `--grow`, then a wait for the partner's slot: the newest spare takes it (trial).
- A second `format` keeps what is there, and stops on what does not read (`disks/unread.md`): a
  member with integrity's signature and no md superblock was cut halfway, and stops it too; an
  array whose members hold one is assembled, since disko would create it over them.
- `--assume-clean`: the format wipes each member.
- The system unlocks with the first 4096 bytes of the stick's partition, waiting 10 s,
  then asks for the recovery passphrase (ADR 0037). The data open in stage 2 from
  `/persist/keys/<set>.key`: on `md` by crypttab, on btrfs by `unlock-<set>-<n>`.
- `unlock-<set>-<n>` is crypttab's own unit with `Requires` for `BindsTo`: bound, a dead
  disk stops its LUKS, then the mount and the services on it (`transaction.c:1135-1222`).
- One recovery passphrase, made and printed at install, is added to every LUKS by
  `additionalKeyFiles`: `enrollRecovery` unlocks with the whole stick, which LUKS refuses.
- `mdadm.conf`: `AUTO -all`, so that `monad-arrays`, in the initrd, starts the arrays, not
  udev (`disks/halves.md`); `CREATE names=yes`, for `md_system` and `md_fast`; `PROGRAM` is
  `logger` by its store path, as mdmonitor uses `execl`.
- Integrity opens in the initrd from `/etc/integritytab`, `allow-discards` on an SSD, by
  `systemd-integritysetup` and its generator.
- A disk missing, `md_system` starts reduced after 30 s; the data stay unmounted (ADR
  0035): `md_fast` does not start, and btrfs does not mount reduced.
- That is not enough: md starts `md_fast` reduced after a disk that died running.
  `systemd-cryptsetup@fast` first counts its `rd<N>` links, a rebuilding member's too,
  against `raid_disks`, and fails until each slot is taken again (trial).
- `monad-disks status` compares `/etc/monad-disks/layout.json` with the kernel, for any
  account. btrfs counts a repaired block as lost, so each error is a fault until a scrub
  and a reset, stored by the next write (trial). Exit 3: ADR 0074.
- Each month `btrfs-scrub@` of nixpkgs reads `/` and each set, and `record-scrub` keeps the
  result: btrfs's own is root's.
  - A scrub is full when it exits 0 or 3 (a block with no good copy) with every disk in the
    btrfs: it exits 0 without one, 3 with one pulled (trial).
  - A cut one keeps the last full date; a power cut, or `btrfs` by hand, records nothing.
- A scrub reads one copy of an md mirror: each month `monad-disks-md-check@` reads both.
  `KillMode=mixed`, or a stop kills its `tee` to md (`unit.c`, 262.2; trial).
  - A check is full when `sync_max`, a number before, is `max` again, reset only at the
    end (`md.c:9916`), with two disks: a reduced mirror reads nothing.
  - Good copies differ where md dropped a TRIM, on an HDD partner (`raid1-10.c:125`).
  - 64 KiB that no copy reads whole cut every check, and no spare takes a place until a disk
    is added or a reboot (`raid1.c:2315`): the journal names the `dd` (trial).
  - `join` and `replace` refuse during one, and drop its date when they add a copy.
- `sudo monad-disks join <disk>`: a disk declared last and deployed enters its sets. The
  JSON gives its commands, from the hooks' strings and disko's LUKS settings, but
  `extraOpenArgs`, empty here.
  - Before it writes, it refuses a set not whole, at work or with disks not declared; a
    disk in use, unread, signed or too small for md; a member open elsewhere; a passphrase that
    does not open the system.
  - On btrfs: LUKS, the passphrase, `device add`, then two balances, the data first: with
    no room it stops, the metadata untouched, until some is freed (trial).
  - A canceled balance exits 0 (`cmds/balance.c`), so `join` wants its `Done`. A mount
    resumes a cut one without waiting.
  - Cut halfway, it leaves devices open, `integritysetup`'s temporary one too (trial).
    The next join closes them, then asks for a `wipefs`, the partitions first: under a new
    table an old superblock comes back (trial).
  - A member not grown is added again: a reboot changes which spare is newest.
  - Last, as `replace` does, it reloads systemd (a deploy can be cut) and mounts the new ESP.
- `sudo monad-disks replace <old> <new>`: a blank disk, declared in the place of a dead one
  and deployed, takes its copies, the data in use. Cut, it goes on.
  - The deploy waits 90 s for the new ESP (trial).
  - It refuses as `join` does; also `<old>` there or declared, a btrfs that misses a second
    disk, whose place it could take, and, unmounted, one not open.
  - md is measured by `component_size`, known once it runs: the dead disk may be the
    smallest (trial).
  - A spare that took the place gives it back.
  - It works through `/run/monad-disks/<set>`, mounted `degraded`: on a lost mount point, a
    command acts on the btrfs of the system (trial).
  - The dead LUKS is `<name>-old` until the end.
  - systemd takes a LUKS whose file system cannot be read as not ready
    (`99-systemd.rules:35`), and unmounted the data (trial): a udev rule keeps what the
    disk held. `x-systemd.device-bound=no` does nothing: btrfs names `/dev/dm-<n>`.
  - btrfs tells udev of the old disk only (`volumes.c:2282`): without `udevadm trigger` the
    mount waits for the new one.
  - No space: ADR 0059, 0072. With one writable disk, btrfs forces an empty chunk for each
    it copies (`btrfs_inc_block_group_ro`), so SYSTEM, when last, moves first. Its second
    copy needs room on each disk (`calc_available_free_space`, v6.18.68), and a new mount,
    which counts the new disk (trial): a restart, with the data mounted elsewhere.
  - btrfs counts no block that it cannot read (`scrub.c`, v6.18): keep the old disk until
    `status` exits 0.
  - First it stops the scrub of each btrfs it copies, and drops its date, synced: none read
    the new disk. The kernel refuses in one by hand (`scrub.c:3112`), its cancel named.
- A disk put back waits for a reboot, then for its owner: `disks/halves.md`, before any
  `--re-add`.
- VM tests: `server.nix`: a second format, bad blocks, replaces, SYSTEM last or alone;
  `joined.nix`: a second disk, a spare, one that does not read; `grown.nix`: a third,
  replaced, each cut; `partner.nix`: each mirror lost; `scrubbed.nix`: scrubs, checks, a
  replace; `halves.nix`. A full disk has `commit=600`: btrfs drops empty chunks within 30
  seconds (trial).

## Benchmark

- `task bench:disks`, about 30 minutes, formats each disk by `layout.nix`, without
  `enrollRecovery`. It measures:
  - space, writes and reads of the programs: `compress=zstd:1`;
  - game: no compression on `@gaming`, the sectors and the queues of LUKS;
  - written by reading: `noatime`;
  - VM image after random writes: no copy-on-write on `@vms`;
  - game save after random writes, HDD: `autodefrag`;
  - large file, read three times for the median, and CPU per GiB: the cipher, its sectors
    and queues, `xxhash`.
- The NVMe is `null_blk`, so the cipher is the limit; `qemu64` has no AES.
- `task bench:disks-server`, 30 minutes: the server. An HDD is throttled
  only while measured, and each LUKS has one quick key, on no machine (unit test):
  `mkForce` drops the recovery one, always argon2. QEMU skips flushes: synced writes alone
  choose nothing. It fails on programs not compressed, or a loss not in `LIMITS` (ADR 0113;
  three CPU rows at +64%, not its rule) or past them, naming the processor.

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

- Adiantum, the empty `/` and hibernation are tested in VMs only. systemd waits 2 minutes at
  most for the device of `HibernateLocation`; not verified: whether the LUKS prompt counts.
- Linux 7.0 drops `crypto-nhpoly1305` (`crypto/Makefile`): on that update no initrd builds, and
  CI stops it, until `initrd.nix` drops it.
- No VM boots an AES `ssd`: the benchmark opens one, a unit test holds its queues.
- In a VM the watchdog (`iTCO_wdt`) restarts within 20 seconds of a resume: check a real
  one; `task run` cannot hibernate.
- Not measured: a server on SATA SSDs, on HDDs alone, on three fast disks or without AES,
  `@models`, the swap file, the second disk's unlock, an HDD as system disk, wear,
  battery, Adiantum with the queues of AES.
- Three HDDs get about 18% more requests than plain (trial): cause unknown.
- No real disk is measured: ADR 0113 has the first server's command.
- `LIMITS` passes +65% CPU in four rows, to 233 (one NVMe: Xeon 96). Ten runs set it; a red
  is in its log only.
- No VM stick is USB. Slices point programs to `@models`, `@vms`.
- Disks that ran apart: `disks/halves.md`.
- `status` names no unmounted ESP.
- `join` names a scrub with a disk missing, and keeps its old date. No `dd` mends a
  page bad on both. A check stopped before its save is lost.
- For the rest of increment C:
  - `join` makes no large set of two `none`.
  - Only the initrd opens integrity: a later member, as an HDD, stays out until the next
    start, named by `status`.
  - A fast disk replaces the partner before it is declared: once declared, the partner
    leaves `integritytab`, and a reboot halfway leaves the fast data unmounted.
  - On a larger disk a btrfs keeps its old size. After a reduced boot, `unlock-<set>-<n>`
    stays failed until the next.
  - mdadm refuses, once formatted, a disk smaller by less than its integrity takes.
- A `partnerSize` too small stops the format after the wipe. With a system disk dead,
  `mount` from an ISO stops.
- After an ISO restart `format` stops, but `mount` puts wrong keys in
  `/persist/keys`; the passphrase opens them.
- The installer of the ISO formats no server yet (ADR 0039); it will need
  `boot.swraid`, or `mdadm --create` waits for `/dev/md/<name>`. GRUB on every ESP will
  meet the dead one at the deploy before `replace`.
