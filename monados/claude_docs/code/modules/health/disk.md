<!--
SPDX-FileCopyrightText: 2027 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The disk of a server in the cloud, at the login

The line `disk` of `greeting.nix`: a btrfs that went read-only, or whose disk gave errors. At home `monad-disks status` says it.

## How it works

- `login.nix` gives the greeting one mount for each btrfs that `fileSystems` declares, `/` in the cloud, and none where
  `monad.disks.server` is set. A stick or a copy of the disk mounted by hand is not judged.
- Only facts of the kernel, which answer while the disk hangs: the options of the btrfs in `/proc/self/mountinfo`, and the counters in
  `/sys/fs/btrfs/<uuid>/devinfo`, found by the `dm-<n>` under `/dev/mapper/system`. With no such mount or no counter it says `not known`.
- **Errors**: btrfs counts each until a reset, and the command of the line resets only after a scrub that ends well. The scrub is by hand:
  one each month is a decision of its own. When it ends in an error, the steps are in `installer/README.md`, since a path in the journal
  starts in its subvolume.
- **Read-only**, a scrub is refused and nothing writes, `monad-boot confirm` too: so the line says to restart, before any other command.
- With no fault it says nothing.

## Tests

- `greeting-test.nix`: each answer, with a source that is a link to another name, as LUKS makes, and with `findmnt` that hangs.
- `vm-test/`: a block changed on the disk, told, its file named by the journal; then mended by the command as printed. A remount plays the
  btrfs that goes read-only. `test:host` reads the greeting of `lando`, on LUKS.

## Open points

- Counted by nothing (Linux 6.18.71): a rotten block of the trees, mended from its second copy (`disk-io.c`, `scrub.c`); a read that
  SCSI calls a medium error (`bio.c`), until a scrub.
- Not tried: a btrfs that the kernel itself closes, and the restart after it.
