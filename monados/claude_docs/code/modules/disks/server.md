<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The disks of a server

Design: `claude_docs/reports/designs/2026-12-20-the-disks-of-the-server-4.md`.

## How it works

- `isDefined` of `main` or `server` picks the layout. The `apply` of `server` holds its
  refusals.
- `set` pins the data of a disk: `fast`, of one kind; `large`, two or more; `none`. A lone
  fast disk needs a `partner` of another kind, faster too: a server grows with no
  reformat.
- Disk `<n>`: `esp-<n>`, 4 GiB, `nofail`, at `/boot/esp-<n>` (`startPartitions`); `system-<n>`, `systemSize`;
  `data-<n>`, the rest, but for the last 64 MiB of a lone fast disk, so that one a few MiB
  smaller holds its copy (ADR 0130); on the partner also `partner-<n>`, `partnerSize`,
  fourth, so the numbers stay when it leaves.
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
- Reads come from the fastest kind among the fast disks and the partner: each slower leg is
  write-mostly, the fast disk beside a faster partner too, since md reads the first idle one
  (`choose_best_rdev`, `raid1.c` of Linux 6.18.68; trial). Writes wait for both. Trim and
  `autodefrag` follow the faster one too.
- A power cut can lose the last seconds of data not synced, as on plain NixOS; a
  real disk's cache is not tried.
- The system unlocks with the first 4096 bytes of the stick's partition, waiting 10 s,
  then asks for the recovery passphrase (ADR 0037). The data open in stage 2 from
  `/persist/keys/<set>.key`: on `md` by crypttab, on btrfs by `unlock-<set>-<n>`.
- `unlock-<set>-<n>` is crypttab's own unit with `Requires` for `BindsTo`: bound, a dead
  disk stops its LUKS, then the mount and the services on it (`transaction.c:1135-1222`).
  The mount names each, so a stop closes LUKS last (`disks.md`).
- One recovery passphrase is added to every LUKS by `additionalKeyFiles`: `enrollRecovery`
  unlocks with the whole stick, which LUKS refuses. The format draws it, shows it and waits,
  unless `MONAD_RECOVERY_KEPT` is set: the installer has done so before the erase.
- `integritysetup format` writes every byte, silent with `--batch-mode`: its `--progress-json`,
  through `jq`, says every 30 s how far it is. Without `--batch-mode` it would invite a Ctrl+C,
  which it takes for a success (cryptsetup 2.8.8, `integritysetup.c`).
- `readable`, the program that reads both ends of a device, is an option: the installer runs the
  one of the format.
- `mdadm.conf`: `AUTO -all` (`disks/halves.md`); `CREATE names=yes`, for `md_system` and
  `md_fast`; `PROGRAM` is `logger` by its store path, as mdmonitor uses `execl`.
- Integrity opens in the initrd from `/etc/integritytab`, `allow-discards` on an SSD, by
  `systemd-integritysetup` and its generator.
- A disk missing, `md_system` starts reduced after 60 s, or 90 when it is mute (`disks/mute.md`); the data stay unmounted (ADR
  0035): `md_fast` does not start, and btrfs does not mount reduced.
- That is not enough: md starts `md_fast` reduced after a disk that died running.
  `systemd-cryptsetup@fast` first counts its `rd<N>` links, a rebuilding member's too,
  against `raid_disks`, and fails until each slot is taken again (trial). It starts after
  `monad-disks-return`, which puts an old disk back (`disks/return.md`), the system's
  after a read (`disks/read.md`).
- On `md`, the mount of `/persist/fast` asks for that unit too (`x-systemd.requires`), not only
  for `/dev/mapper/fast`, which stays when LUKS cannot close: with the device there, systemd
  mounted past the guard (trial). So the two stop in order. A stop of LUKS, which systemd binds
  to `/dev/md/fast`, now stops the mount too, with each service that needs it: a disk that dies
  in use, a switch, `join` and `replace` do not (trial). The mount alone, stopped and started
  with a disk out, meets no guard: LUKS is still up, as when a disk dies in use (ADR 0035).

## Open points

- Only the stick of `installer-server` is USB. Slices point programs to `@models`, `@vms`.
- Disks that ran apart, three or more: `disks/halves.md`.
- For the rest of increment C:
  - `join` makes no large set of two `none`, and marks only the disk it adds: a faster
    partner that comes later, or leaves, does not change where the fast disk is read.
  - Only the initrd opens integrity: later than 60 s, a spare is out until the next start.
  - A fast disk replaces the partner before it is declared: once declared, the partner
    leaves `integritytab`, and a reboot halfway leaves the fast data unmounted.
  - On a larger disk a btrfs keeps its old size. After a reduced boot, `unlock-<set>-<n>`
    stays failed until the next.
  - mdadm refuses, once formatted, a disk smaller by less than its integrity takes.
