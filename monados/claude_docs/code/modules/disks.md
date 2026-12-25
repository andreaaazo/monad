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
| `report.nix` | what the slice reads from the facter report: `aes` and `memoryBytes` |
| `keys.nix` | where the keys of the data are |
| `shared.nix` | what both layouts share; as the two above and `system.nix`, a value, not a module |
| `server.nix` | the layout of `monad.disks.server`, its initrd, `mdadm.conf`, crypttab and `layout.json` |
| `system.nix` | the subvolumes of the system, with their mount points, `hardened` and `noexec` |
| `home.nix` | `@home` mounted in the initrd, always |
| `crypttab.nix` | the bulk disk in `/etc/crypttab` |
| `initrd.nix` | the Adiantum modules the initrd loads on demand, without AES |
| `root.nix` | `/` emptied at every boot, always |
| `program/` | `monad-disks`, in Go: `status`, `join`, `replace`; in its tests, late changes follow `synctest.Wait` |
| `tests.nix` | the unit tests |
| `vm-test/` | `machines.nix`: the workstation, with two reboots; the others: the server |

## How it works

- One layout, built from the settings of the host; every value is the user's, chosen by
  benchmark (the user decided); `docs/benchmarks/disks.md` has the last measure.
- The layout mounts `@persist` at `monad.persistence.root`, of the persistence slice,
  `@home` and `@cache` below it, and `@monad` at `monad.nix.repository`, of the Nix slice.
- `root.nix` and `home.nix` find the mount points of `system.nix` in
  `config.fileSystems`, not in `disko.devices`, so both layouts carry them.
- `home.nix` sets `neededForBoot` on `@home`: impermanence creates the directories of a
  home in the initrd; without it systemd makes them readable by every account (trial).
- `report.nix` and `keys.nix` are functions: `nofail` would hide a copy that drifts.
- No option of the slice has a default (the user decided). `declared` in `options.nix`
  drops `emptyValue` and wraps `substSubModules`, or a missing list or `nullOr` would be
  read as `[ ]` or `null` in silence.
- `type` and `battery` are settings, which the installer reads from the machine
  (`claude_docs/code/installer.md`): the pinned nixos-facter does not report them (the
  user decided).
- A check that `disko --flake` must see is a type or an `apply`, never a NixOS assertion
  (the user decided): it builds no toplevel (pinned source, `cli.nix`).
- Each kind of `holds` has a subvolume, on the bulk disk `nofail`:

  | Kind | Subvolume | Compressed | Copy-on-write |
  | --- | --- | --- | --- |
  | `ai` | `@models` | on an `ssd` only | yes |
  | `data` | `@data` | never | yes |
  | `gaming` | `@gaming` | never | yes |
  | `vms` | `@vms` | never | no |

- Work is always in `@home`, at `/persist/home`. The subvolumes of `system.nix` and
  `@swap` are compressed with `zstd:1` (benchmark).
- `compress=` holds for the whole file system, so a kind not to compress gets `btrfs
  property set … compression none` in the `postCreateHook` (`properties`), and `@vms`
  `chattr +C`.
- The bulk file system compresses only when one of its kinds does (`bulkCompress`).
- `luks`: LUKS2, `--sector-size 4096`, `--luks2-metadata-size 64k`, a recovery key
  (`enrollRecovery`). Without AES both disks use Adiantum (`--cipher
  xchacha12,aes-adiantum-plain64`) (benchmark).
- The dm-crypt queues (benchmark): an `ssd` with AES bypasses both (`bypassWorkqueues`),
  being slower than the CPU; an `nvme` with AES on a battery only the write queue
  (`--perf-no_write_workqueue`), to save CPU; an `nvme` without a battery none.
- An `hdd` has no TRIM (`allowDiscards` only on SSDs), and `autodefrag` (benchmark).
- disko formats with `--persistent` (`lib/types/luks.nix`): the header keeps these flags.
- Adiantum (`initrd.nix`): `boot.initrd.availableKernelModules` holds the names the
  kernel requests, `crypto-*`, so modprobe loads every module of the alias and the
  fastest wins (pinned source, `crypto/api.c`).
- btrfs: `-f --csum xxhash -L monad` (`-L bulk` on the bulk disk), `noatime`, metadata in
  two copies; an ESP of 4 GiB with `noexec,nosuid,nodev,nosymfollow`.
- `nosuid`, `nodev`: every subvolume but `@cache`; `noexec`: `@persist`, `@snapshots`,
  `@swap`.
- `/`, with `/tmp`, is on the disk, in `@root`, and empty at every boot (the user decided).
- `reset-root`, in the initrd, creates an empty subvolume and swaps it with `@root` (`mv
  --exchange`), so there is always a root; the old one is `@previous` until the next boot.
- It runs after `local-fs-pre.target`, so after a resume, which it would corrupt.
- Without `RemainAfterExit` it ran again, and the system stayed on `@previous`.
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
  (pinned source, `hibernate-util.c`).
- `/persist/keys/bulk.key` unlocks the bulk disk in stage 2, through `/etc/crypttab` with
  `nofail`: the boot never waits (benchmark).

## The server

Design: `claude_docs/reports/designs/2026-12-20-the-disks-of-the-server-4.md`.

- `isDefined` of `main` or `server` picks the layout. The `apply` of `server` holds its
  refusals.
- `set` pins the data of a disk: `fast`, of one kind; `large`, two or more; `none`. A lone
  fast disk needs a `partner` of another kind, faster too: a server grows with no
  reformat.
- Disk `<n>`: `esp-<n>`, 4 GiB at `/boot/esp-<n>`, `nofail`; `system-<n>`, `systemSize`;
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
- disko has no dm-integrity type, so a workaround (principle 8): each member's hook
  formats and opens it, and its `device` names it.
- disko creates an array with every member active, so another: it lists the fast disks,
  and the array's `postCreateHook` joins the others, the partner first:
  - `--add-spare`, then `writemostly` in sysfs: with `--write-mostly`, mdadm 4.3 to 4.6
    writes the new member as faulty (`Manage.c:1004`; trial).
  - `--grow`, then a wait for the partner's slot: the newest spare takes it (trial).
- A second `format` loses nothing: a member with integrity's signature and no md
  superblock was cut halfway, and stops it; an array whose members hold one is assembled,
  since disko would create it over them; `mkfs.btrfs`, with no `-f`, refuses a disk in use.
- `--assume-clean`: the format wipes each member.
- The system unlocks with the first 4096 bytes of the stick's partition, waiting 10 s,
  then asks for the recovery passphrase (ADR 0037). The data open in stage 2 from
  `/persist/keys/<set>.key`: on `md` by crypttab, on btrfs by `unlock-<set>-<n>`.
- `unlock-<set>-<n>` is crypttab's own unit with `Requires` for `BindsTo`: bound, a dead
  disk stops its LUKS, then the mount and the services on it (`transaction.c:1135-1222`).
- One recovery passphrase, made and printed at install, is added to every LUKS by
  `additionalKeyFiles`: `enrollRecovery` unlocks with the whole stick, which LUKS refuses.
- `mdadm.conf`: `CREATE names=yes`, for `md_system` and `md_fast`; `PROGRAM` is `logger`
  by its store path, as mdmonitor uses `execl`.
- Integrity opens in the initrd from `/etc/integritytab`, `allow-discards` on an SSD, by
  `dm_integrity` and systemd's `systemd-integritysetup` with its generator.
- A disk missing, `md_system` starts reduced after 30 s; the data stay unmounted (ADR
  0035): `md_fast`'s timer is masked in both stages, and btrfs does not mount reduced.
- The mask is not enough: a disk that died running is faulty in the others' superblock, so
  md starts `md_fast` reduced. `systemd-cryptsetup@fast` first counts its `rd<N>`
  links, a rebuilding member's too, against `raid_disks`, and fails, until the disk comes
  back with `--re-add` or a new one takes its slot (trial).
- `monad.disks.data` gives the mount points to `RequiresMountsFor`.
- `monad-disks status` compares `/etc/monad-disks/layout.json` with the kernel, for any
  account. btrfs counts a repaired block as lost, so each error is a fault until a scrub
  and a reset, stored by the next write (trial). Exit 3 is for increment D: Go uses 2.
- `sudo monad-disks join <disk>`: a disk declared last and deployed enters its sets. The
  JSON gives its commands, from the hooks' strings and disko's LUKS settings, but
  `extraOpenArgs`, empty here.
  - Before it writes, it refuses a set not whole, at work or with disks not declared; a
    disk in use, signed or too small for md; a member open elsewhere; a passphrase that
    does not open the system.
  - On btrfs: LUKS, the passphrase, `device add`, then two balances, the data first: with
    no room it stops, the metadata untouched, until some is freed (trial).
  - A canceled balance exits 0 (`cmds/balance.c`), so `join` wants its `Done`. The kernel
    resumes one cut by the power; `join` refuses until it ends.
  - `status` sees metadata still on two disks, not data not spread.
  - Cut halfway, it leaves devices open, `integritysetup`'s temporary one too (trial).
    The next join closes them, then asks for a `wipefs`, the partitions first: under a new
    table an old superblock comes back, and udev starts its array (trial).
  - Once a set holds the disk, it goes on. A member not yet grown is removed and added
    again: a reboot changes which spare is the newest.
  - The new ESP mounts at the next boot.
- `sudo monad-disks replace <old> <new>`: a blank disk, declared in the place of a dead one
  and deployed, takes its copies, the data in use. Cut, it goes on.
  - The deploy waits 90 s for the new ESP and fails on it alone; the data stay mounted
    (trial).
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
    copy needs a tenth of the btrfs unallocated on each disk, 1 GiB at most
    (`calc_available_free_space`, v6.18.68), so the message asks for 2, and a new mount,
    which counts the new disk (trial): a restart, with the data mounted elsewhere. `Read`
    hides `list-chunks`' warnings.
  - It ends with `status`. btrfs skips a block it cannot read, and counts none
    (`scrub.c`, v6.18): it says to keep the old disk until a scrub.
- A disk put back waits for a reboot; md takes it, or needs `--re-add` when it opens first
  (trial).
- VM tests: `server.nix`: a second format, a bad block on each leg, a disk
  pulled under synced writes, the first replaced while full and written, then absent since
  the boot, SYSTEM last, then with one copy; `joined.nix`: a second disk joins one alone, cut
  once, then a spare;
  `grown.nix`: a third joins a btrfs, cut twice, then is replaced with no empty chunk, cut
  by the power; `partner.nix`: a spare rebuilding, a boot without each mirror, the fast
  disk replaced, an NVMe replacing the partner by hand. A full disk is mounted with
  `commit=600`: btrfs drops empty chunks within 30 seconds (trial).

## Benchmark

- `task bench:disks`, about 30 minutes, formats each disk with the disko script of
  `layout.nix`, without `enrollRecovery`, against disko with LUKS and btrfs and no options.
- Scenarios: a desktop and a laptop with an NVMe, a SATA SSD, an HDD as second disk, a CPU
  without AES.

  | Measure | Setting |
  | --- | --- |
  | space, writes and reads of the programs | `compress=zstd:1` |
  | game | no compression on `@gaming`, the sectors and the queues of LUKS |
  | written by reading | `noatime` |
  | VM image after random writes | no copy-on-write on `@vms` |
  | game save after random writes, on the HDD | `autodefrag` |
  | large file and CPU per GiB | the cipher, the sectors of 4096 bytes, the queues, `xxhash` |
  | random reads and writes of 4 KiB, latency | the basic measures of a disk |

- The NVMe is `null_blk` in memory, so the cipher is the limit; two udev rules name it.
  QEMU's `throttling` holds the SATA SSD and the HDD; the CPU without AES is `qemu64`.
- Each layout runs three times, in turns; a difference counts from 10%, the three runs all
  better or all worse. The limits are on what does not move.

## Rejected

| Option | Why not |
| --- | --- |
| The five earlier layouts of the user as a base plus deltas | one layout, measured (the user decided) |
| The Adiantum modules in `boot.initrd.kernelModules` | the generic `nhpoly1305` comes first, and the faster never load |
| `compress-force`; models compressed on NVMe or HDD | it recompresses games and models, with more CPU; slower (benchmark) |
| `--perf-high_priority`; single metadata | a higher latency (benchmark); the spare copy of the metadata lost |
| `zstd:3` on HDD, `zstd:-3` without AES | no less space than `zstd:1`, or more CPU (benchmark) |
| `battery` from the chassis type of the report | the chassis is a guess (the user decided) |
| A swap file as large as the RAM; `resume=` with `noresume` | no hibernation with the RAM full, worse with zswap (the user decided) |
| `/` or `/tmp` in RAM; only the home on the disk | a large file fills it; two ways to do one thing (the user decided) |
| An empty snapshot; emptying `/` at the shutdown | more to keep; a power cut skips it (the user decided) |
| `systemd.volatile`, an overlay, a partition with a random key, ZFS or bcachefs for `/` | in RAM; a fixed size; not in the kernel (the user decided) |
| The old roots for 30 days | caches and downloads pile up (the user decided) |

## Open points

- Adiantum, the empty `/` and hibernation are tested in VMs only. Through
  `HibernateLocation` systemd waits at most 2 minutes for the device; whether that time
  includes the LUKS prompt is not verified.
- In a VM the watchdog (`iTCO_wdt`) restarts the machine within 20 seconds of a resume:
  check a real one; `task run` cannot hibernate.
- Not measured: `@models`, the swap file, the second disk's unlock, an HDD as system disk,
  wear, battery.
- The slice of a program points it to `@models` or `@vms` (`OLLAMA_MODELS`,
  `HF_HOME`, the pool of libvirt).
- No VM stick is USB: unit tests hold `usb_storage`, `uas`.
- For the rest of increment C:
  - `join` makes no large set of two `none`.
  - Only the initrd opens integrity: a later member, as an HDD, stays out, named by
    `status`; once open, md takes it (trial).
  - A fast disk replaces the partner before it is declared: once declared, the partner
    leaves `integritytab`, and a reboot halfway leaves the fast data unmounted.
  - A disk back in a btrfs written without it reads whole until a scrub (trial).
  - md drops a TRIM on an HDD partner (`raid1-10.c:125`), so a `check` counts freed blocks
    as mismatches.
  - `replace` refuses a working disk.
  - After a copy md shows `idle`, `recover`, `idle` (`md.c:10445`): `replace` may say "at
    work" once (not seen).
  - On a larger disk a btrfs keeps its old size. After a reduced boot, `unlock-<set>-<n>`
    stays failed until the next.
  - mdadm refuses, once formatted, a disk smaller by less than its integrity takes.
- A `partnerSize` too small stops the format after the wipe. With a system disk dead,
  `mount` from an ISO stops.
- After a restart of the ISO `format` stops, but `mount` puts a wrong key in
  `/persist/keys`, the bulk disk's too; the passphrase opens them.
- The installer of the ISO formats no server yet (ADR 0039); it will need
  `boot.swraid`, or `mdadm --create` waits for `/dev/md/<name>`. GRUB on every ESP will
  meet the dead one at the deploy before `replace`.
- Later: TPM.
