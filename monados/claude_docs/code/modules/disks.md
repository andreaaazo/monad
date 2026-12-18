<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Disks

## Files

| File | What it holds |
| --- | --- |
| `options.nix` | the schema: the disks, `hibernation`, `battery`, the type of a disk, and `reservedSize`, which the layout computes and the installer reads |
| `layout.nix` | `disko.devices`, and the assertions on the RAM and that the persistence slice is on |
| `report.nix` | what the slice reads from the facter report: `aes` and `memoryBytes`. A value, not a module |
| `keys.nix` | where the key of the bulk disk is kept on the system. A value, not a module |
| `home.nix` | `@home` mounted in the initrd |
| `crypttab.nix` | the line of the bulk disk in `/etc/crypttab` |
| `initrd.nix` | the Adiantum modules the initrd loads on demand, without AES |
| `root.nix` | `/` emptied at every boot |
| `tests.nix` | the unit tests of the types, the assertions, the order of `reset-root`, the options of LUKS and btrfs by disk, the swap, the bulk disk |
| `vm-test/` | a disk formatted by the script of the layout, encrypted, with two reboots: `/` emptied, `@previous` kept for one boot, `/persist` kept |

## How it works

- One layout, built from the settings of the host (the user decided). Every value of it
  is the user's, chosen by benchmark, and never changes without the user;
  `docs/benchmarks/disks.md` has the last measure. Every percentage below is against the
  default of disko (AES with 512-byte sectors, dm-crypt queues on, crc32c, `relatime`, no
  compression, no TRIM).
- The layout needs four NixOS settings outside `disko.devices`, each in its own file with
  its own condition: `home.nix` and `root.nix` (always), `crypttab.nix` (with a bulk
  disk), `initrd.nix` (without AES).
- The layout mounts under `monad.persistence.root`, which the persistence slice owns:
  `@persist` there, `@home` and `@cache` below it. `@monad` is mounted at
  `monad.nix.repository`, which the Nix slice owns. `/persist` itself is marked
  `neededForBoot` by the persistence slice.
- `home.nix` sets `neededForBoot` on `@home`, whose mount point it reads from
  `disko.devices`. impermanence creates the persistent directories of a home in the
  initrd, under `/persist/home`; without `@home` there, it creates them on `@persist`,
  where `@home` hides them, and systemd then creates the missing sources on `@home` as
  `root:root 0755`, readable by every account (seen in a VM).
- `report.nix` (a function `{ config, lib }`) and `keys.nix` (a function `{ persist }`)
  are imported by two files each, so AES and the path of the bulk key are written once;
  nixpkgs does the same (`nat-iptables.nix`). `layout.nix` copies the key to that path and
  `crypttab.nix` reads it: two copies could drift, and `nofail` would hide the locked disk.
- Every fact is stated: no option of the slice has a default, `bulk` included (the user
  decided). A host states `bulk = null`, `holds = [ ]`, `false`. Every value goes through
  `declared` in `options.nix`, which drops `emptyValue`, as nixpkgs does for
  `nonEmptyListOf`, and wraps `substSubModules`, or the rebuilt type would lose it.
  Without it, a missing list or `nullOr` would be read as `[ ]` or `null` without a word,
  and a missing disk would fail without its path.
- `type` and `battery` are settings, which the installer reads from the machine
  (`claude_docs/code/installer.md`): the pinned nixos-facter does not report them (the
  user decided; not verified again on 2026-12-18). The size of the swap file is derived
  from the RAM, so the setting is the bool `hibernation`.
- A check that `disko --flake` must see is a type or an `apply`, never a NixOS assertion
  (the user decided): `disko --flake` builds `system.build.diskoScript`, not the
  toplevel, so it never checks assertions (`cli.nix` of the pinned disko).
  - `device` matches `/dev/disk/by-id/[^/]+` and does not end in `-partN` (`wholeDisk`);
  - `type` is `nvme`, `ssd` (SATA or USB SSD, eMMC) or `hdd`;
  - `holds` lists what the disk holds besides work, each kind at most once (`eachOnce`).
    It may be empty on the main disk; on the bulk disk it is a `nonEmptyListOf`, because
    a second disk is formatted only to hold something;
  - `monad.disks.bulk` has an `apply` that throws when its device is the one of the main
    disk: an `apply` runs on every path that reads the option.
- The kinds of `holds`. Each gets a subvolume at `/persist/<dir>` on the main disk and at
  `/persist/bulk/<dir>` (with `nofail`) on the bulk disk, so a kind can sit on both:

  | Kind | Subvolume | Compressed | Copy-on-write | Measured |
  | --- | --- | --- | --- | --- |
  | `ai` | `@models` | on an `ssd` only | yes | bf16 weights compressed load +22% on SATA, −25% on NVMe, −16% on HDD |
  | `data` | `@data` | never | yes | already compressed: −2…−7% of space, writes −22% when compressed on NVMe |
  | `gaming` | `@gaming` | never | yes | games compress by 2–7%; reads +22% (+32% on a second disk) uncompressed, against +10% (+8%) compressed |
  | `vms` | `@vms` | never | no | a 1 GiB image in 133191 extents with copy-on-write, 2 without |

- Work (code and documents) is always on the main disk, in `@home` at `/persist/home`:
  −63% of space, reads +17…+22%. The system subvolumes (`@root`, `@nix`, `@persist`,
  `@home`, `@monad`, `@cache`, `@snapshots`, and `@swap`) are compressed with `zstd:1`:
  the Nix store −50% of space, CPU per GiB written about −45%, for −16…−19% on large
  writes.
- `compress=` is a mount option of the whole file system, so a kind that must not be
  compressed on a compressing file system gets `btrfs property set … compression none` in
  the `postCreateHook` (`properties`), and `@vms` gets `chattr +C`. The bulk file system
  compresses only when one of its kinds does (`bulkCompress`).
- LUKS (`luks`): LUKS2, `--sector-size 4096`, `--luks2-metadata-size 64k`, a recovery key
  (`enrollRecovery`). Without AES both disks use Adiantum (`--cipher
  xchacha12,aes-adiantum-plain64`): large writes +99%, reads +50%, CPU per GiB −64%. The
  dm-crypt queues:
  - `ssd` with AES: both queues bypassed (`bypassWorkqueues`), because the disk is slower
    than the CPU: Nix store reads +118%, writes +72%;
  - `nvme` with AES on a battery: only the write queue bypassed
    (`--perf-no_write_workqueue`), to save CPU;
  - `nvme` without a battery: the queues stay on: large files at the speed of the default
    (0/+6%) instead of −19…−25%;
  - `hdd`: no TRIM (`allowDiscards` only on SSDs), and `autodefrag`: re-reads after
    random rewrites −26…−34% of time.

  disko opens the device once with `--persistent` when it formats it
  (`lib/types/luks.nix` of the pinned disko), so these flags are stored in the LUKS2
  header and hold at every boot, for the bulk disk unlocked through crypttab too.
- Adiantum in the initrd (`initrd.nix`): the modules are in
  `boot.initrd.availableKernelModules` under the names the kernel requests,
  `crypto-adiantum`, `crypto-nhpoly1305` and `crypto-xchacha12`, and none is preloaded;
  NixOS loads the LUKS ciphers the same way (`luksroot.nix`). kmod looks a name up among
  the modules before the aliases, so `nhpoly1305` would bring only the generic module,
  and `crypto-nhpoly1305` brings it with `nhpoly1305-sse2` and `nhpoly1305-avx2`. The
  kernel requests a module only when no algorithm of that name is registered
  (`crypto/api.c`), so a preloaded generic module (priority 100) would keep the SSE2
  (200) and AVX2 (300) ones out for the whole boot. On demand, modprobe loads every module
  of the alias, those the CPU lacks fail with `-ENODEV`, and the highest priority wins.
  ChaCha and Poly1305 carry their SIMD code in `libchacha` and `libpoly1305`, already
  dependencies. Verified on kernel 6.18.67 and kmod 31 by building
  `system.build.modulesClosure` of a host without AES.
- btrfs: `-f --csum xxhash -L monad` (`-L bulk` on the bulk disk), `noatime`, metadata in
  two copies (the default of `mkfs.btrfs` 7.3 on one device); an ESP of 4 GiB with
  `noexec,nosuid,nodev,nosymfollow`; `nosuid` and `nodev` on every subvolume but
  `@cache`, and `noexec` on `@persist`, `@snapshots` and `@swap`.
- `/` is on the disk, in `@root`, and empty at every boot (the user decided). Before it
  was in RAM: a file of 3 GB in the home filled its 2 GB, then nobody could write
  anything, and after a power cut a draft was lost. A unit test holds no `tmpfs`.
  - `reset-root` runs in the initrd. It creates an empty subvolume and swaps it with
    `@root`; the old one stays as `@previous` until the next boot. It took about 0.04
    seconds, also with 100000 files in the old one.
  - NixOS has no option for it. It is the way documented by impermanence, which renames
    the old root and then creates the new one; with the swap (`mv --exchange`) there is a
    root at every moment, so a failure in between never leaves the machine without one.
  - It runs after `local-fs-pre.target`, so after a resume from hibernation: before it,
    the disk would change under a system that still has it open, which can corrupt it. A
    unit test keeps the order. After 4 minutes at the passphrase `/` was still emptied.
  - `RemainAfterExit`: without it, when `sysroot.mount` required the service, it ran
    again with the root already mounted, and the system stayed on `@previous`.
  - `wantedBy` and not `requiredBy`: when btrfs has no space left even for its metadata,
    the swap fails and the machine starts with the old root. With `requiredBy` it stopped
    in the emergency mode of the initrd, which a locked `root` cannot enter.
  - `enableStrictShellChecks`: shellcheck reads the script when it is built.
  - The VM test was seen to fail with a `reset-root` that stops before the swap. Its
    machine has no GRUB and reads its programs from the host of the test: the whole
    install is tried by `task test:iso`.
  - One old root only (the user decided): a forgotten file is there at the next boot, and
    gone at the one after: `sudo mount --mkdir -o subvolid=5 /dev/mapper/system
    /run/disk`, then `/run/disk/@previous`. Of 129 configurations found on GitHub, 83 keep
    the old roots, most of them for 30 days.
  - `/tmp` is in `@root` too, so the RAM stays free (the user decided). systemd deletes
    what is there for more than 10 days, and the next boot the rest.
  - The generations do not depend on it: they are in `/nix`, and their kernels in
    `/boot`. In a VM the older of two was chosen in the menu of GRUB and started with an
    empty root.
- AES: `lib.all (cpu: lib.elem "aes" cpu.features) cpus`, with an assertion that the
  report lists a CPU. No `or` fallback: a missing field fails.
- The swap file is twice as large as the RAM (the user decided): the `phys_mem` resources
  of the report, rounded up to MiB: suspend +194%, resume +110%. The size is used only by
  the format script, never by the system, so a sum of zero is caught twice, with one
  message (`noMemory`): a NixOS assertion, so the host and the evaluation fail, and an
  `assert` in `swapSize`, for `disko --flake`. Without hibernation the RAM is never read.
- The file is also the swap of the machine when the RAM is full, and without hibernation
  there is none: the memory slice compresses in both cases. So at a hibernation it must
  hold what is already there and the copy of the RAM, and a page in zswap takes room in
  both. Without enough room the machine stays on, with its data. Tried in a VM with 2 GiB
  of RAM, one run each, on a swap partition (did it hibernate?):

  | Data in the memory | 1 × RAM, no zswap | 1 × RAM | 1.5 × RAM | 2 × RAM |
  | --- | --- | --- | --- | --- |
  | 1200 MiB | yes | yes | | |
  | 1700 MiB that do not shrink | yes | no | yes | yes |
  | 2200 MiB that do not shrink | no | no | yes | yes |
  | 2600 MiB that shrink to a third | no | | yes | yes |
  | 2600 MiB that do not shrink | | | no | yes |

- Hibernation: disko sets no `resume=` for a btrfs swap file, only `swapDevices`
  (`lib/types/btrfs.nix` of the pinned disko). systemd 262.2 does the rest: at
  hibernation `systemd-sleep` computes the physical offset of the swap file on btrfs and
  writes the EFI variable `HibernateLocation`, and the initrd reads it at boot (`sleep.c`,
  `hibernate-util.c`). So there is no `resume_offset` to record, nor `noresume`; with
  `resume=`, systemd would wait forever for a device that is missing
  (`hibernate-resume-generator.c`).
- The bulk disk is unlocked after the switch to the real root (`initrdUnlock = false`),
  from a key file on the encrypted main disk (`/persist/keys/bulk.key`, from `keys.nix`:
  made in `/tmp` by the `preCreateHook`, added as a key, copied under
  `disko.rootMountPoint` by the `postMountHook`), through `/etc/crypttab` with `nofail`:
  the boot never waits for this disk (unlock on the boot path −23%). NixOS has no typed
  option for the crypttab of stage 2, only `boot.initrd.luks.devices`, so
  `environment.etc.crypttab.text` is the way; its type is `nullOr lines`, so lines from
  other slices merge. The device in the line is the one disko computes for the partition,
  read from `disko.devices`.

## Benchmark

- `task bench:disks`, about 30 minutes. It formats each disk with the disko script built
  from `layout.nix`, so it measures the layout in use, against disko with LUKS and btrfs
  and no options. Only `enrollRecovery` is off and the passphrase comes from a file: the
  recovery key waits for a person, and does not touch the speed.
- Type of disk, AES and battery give six sets of LUKS and mount options. The scenarios: a
  desktop and a laptop with an NVMe, a SATA SSD, an HDD as the second disk, and a CPU
  without AES (an HDD without AES is left out, as rare). Three machines of 4 cores and 8
  GiB carry them.

  | Measure | Setting |
  | --- | --- |
  | space, writes and reads of the programs | `compress=zstd:1` |
  | game | no compression on `@gaming`, the sectors and the queues of LUKS |
  | written by reading | `noatime` |
  | VM image after random writes | no copy-on-write on `@vms` |
  | game save after random writes, on the HDD | `autodefrag` |
  | large file and CPU per GiB | the cipher, the sectors of 4096 bytes, the queues, `xxhash` |
  | random reads and writes of 4 KiB, latency | the basic measures of a disk |

- The NVMe is `null_blk` in memory, so the cipher is the limit and not QEMU; two udev
  rules give it its names, since the rules of systemd skip `nullb*`. The SATA SSD and the
  HDD are held by the `throttling` of QEMU. The CPU without AES is `qemu64`, through
  `virtualisation.qemu.options`: NixOS has no option for it.
- The same layout moved up to twice from one run to the next, so each runs three times, in
  turns, and a difference counts only when it is at least 10% and the three runs of a
  layout are all better or all worse: with three against three, one measure in ten passes
  the second test by chance. The memory is touched once before the first run, which was
  slower without it. The runs are kept by machine and by script: the default layout of
  the NVMe is one script with AES and without.
- The limits are only on what does not move, each seen to fail when its setting is
  removed: space of the programs, writes by reading, fragments of the VM image and of the
  game save, CPU to read without AES.
- Not measured: the models of `@models`, whose files are not in nixpkgs, the swap file and
  the unlock of the second disk after the boot.

## Rejected

| Option | Why not |
| --- | --- |
| The five earlier layouts of the user as a base plus deltas | one layout built from the settings, with measured values (the user decided) |
| The Adiantum modules in `boot.initrd.kernelModules` | the generic `nhpoly1305` registers first, so the SSE2 and AVX2 ones never load |
| `compress-force`; models compressed on NVMe or HDD | tried by benchmark: it recompresses games and models, +40% CPU on incompressible files; slower, more CPU |
| `--perf-high_priority`; single metadata | tried by benchmark: p50 latency from 27 to 42 µs; the spare copy of the metadata lost |
| `zstd:3` on HDD, `zstd:-3` without AES | tried by benchmark: the same space or worse than `zstd:1`, more CPU or more space |
| `battery` from the chassis type of the report | the chassis is a guess (the user decided) |
| A swap file as large as the RAM; `resume=` with `noresume` | no hibernation with the RAM full, worse with zswap; systemd finds the file through `HibernateLocation` (the user decided) |
| `/` or `/tmp` in RAM; only the home on the disk | a large file fills it; two ways to do one thing (the user decided) |
| An empty snapshot; emptying `/` at the shutdown | one more thing to keep; a power cut skips it (the user decided) |
| `systemd.volatile`, an overlay, a partition with a random key, ZFS or bcachefs for `/` | in RAM; a fixed size and nothing to recover; not in the kernel (the user decided) |
| The old roots for 30 days, as in the example of impermanence | caches and downloads pile up, and they are what must go (the user decided) |

## Open points

- Adiantum is tested in a VM only, with AES taken out of the report: the passphrase opened
  the disk and `/proc/crypto` listed `adiantum(xchacha12-lib,aes-aesni,nhpoly1305-avx2)`.
- The empty `/` is tested in VMs only (NVMe, SSD and HDD as the system disk, with and
  without a second disk, hibernation and AES): the speed of `/` on an HDD is not known.
- Hibernation is not tested on hardware. Through `HibernateLocation` systemd waits at most
  2 minutes for the device; whether that time includes the LUKS prompt is not verified.
- In a VM the machine comes back from the hibernation with its memory, and the watchdog of
  the chipset (`iTCO_wdt`) restarts it within 20 seconds, even when idle. Its timer
  restarts from 4 ticks (2.4 seconds) instead of the 50 (30 seconds) set by the driver,
  which does not set them again after a hibernation (read from the register, and in the
  driver of Linux 6.18.67). A comment of the driver says that the firmware of a real
  machine stops this timer: to check on the first one, leaving it on for a minute after
  the resume. `task run` cannot hibernate, because of `-snapshot`.
- Not measured: an HDD as the system disk, the wear of the SSD, the CPU saved in hours of
  battery.
- The programs that use `@models` and `@vms` (`OLLAMA_MODELS`, `HF_HOME`, the pool of
  libvirt) are pointed there by the slice that installs them, not by disko.
- Later phases: TPM.
