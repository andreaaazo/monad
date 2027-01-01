<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The cloud role

A server on a virtual machine of any provider with a screen console (ADR 0083).

## Files

| File | What it holds |
| --- | --- |
| `roles/cloud.nix` | its setting, `disk`, and what differs from the server at home |
| `roles/base.nix` | what only the two servers share |
| `modules/disks/virtual.nix` | the layout of its one disk |
| `hosts/lando/` | the example to copy; its report follows a real one of QEMU |

## How it works

- `disk`, beside what every role has, makes the whole machine. The submodule is closed: a
  stick, a second disk or an address is refused by name.
- A service is a slice, turned on in `cloud.nix`, or in `base.nix` for both servers. It opens
  its own port; its data go in `monad.disks.data.fast`, `/persist/fast` as at home, here a
  subvolume.
- Beside the server at home it has another disk, the menu of 30 seconds, for a web console, the way back by a
  switch, answers to the whole Internet, a clock that steps while it runs (ADR 0269), no `firmware`, which NixOS
  gives to no virtual machine, and no `power.server`, which the host rules.

## What the Internet reaches

- TCP 22 alone, by key: the person, and the folder's devices by SFTP in a closed folder
  (`claude_docs/code/modules/folder/carry.md`); who fails is counted by network
  (`claude_docs/code/modules/ssh.md`).
- Also what the firewall answers to `ping`, and to DHCPv6 from the same link.
- Its static addresses are on its disk alone: `installer/memory.md`.
- Nothing before the disk is open: the initrd has no network.
- Nothing asks the provider for keys, units or a network (a test). If an update brings
  `systemd-imds`: `systemd.imds=no` in `modules/boot/server.nix`.
- The tools of its hypervisor, which tell the provider name and addresses, are off (`modules/headless.md`).

## The disk

- Named by its place, `/dev/disk/by-path/pci-…`: a number would tell the machine from the
  others, and nothing needs it. The names of systemd 262.2 (`udev-builtin-path_id.c`) for a disk
  on the PCI bus itself, SCSI, SATA and NVMe pass; an iSCSI one holds an address: refused.
- The format reads both ends of the disk first, and stops when one does not read; an install
  has erased its signatures by then (`claude_docs/code/modules/disks/unread.md`).
- Only the format reads the place. The start finds the partitions by the labels `monad-part1`
  and `monad-part2` (ADR 0085): the end `-part1` is what the boot slice asks.
- The initrd holds the drivers of both virtio disks: a provider may move the server between them.
- A start partition of 1 GiB holds the two versions; the rest is LUKS and btrfs.
  It grows: `claude_docs/code/modules/disks/growth.md`. Partition 3, for BIOS, is before both.
- One passphrase opens it, read in `/tmp/recovery` (ADR 0164): the format stops before it
  writes the table when that is not 64 of its letters.
- LUKS lets no discard through, so btrfs sends none, and the weekly `fstrim` skips it: only
  the start partition is.
- A copy of the disk shows the header of LUKS, the start files with the name of
  the host, and how much was ever written (C7).
- Its kind, `virtual`, is neither SSD nor HDD: Linux says some rotate, so btrfs is told `ssd`.

## The start

- After every restart, the provider's too, the machine answers nothing until its owner types
  the passphrase on the console, with no limit of time or of attempts (`tries=0`; ADR 0084).
- A switch changes the running system; a new kernel waits for the restart the owner chooses, at
  the console. Of ours only a fault restarts it: a version that nobody confirms goes back with no
  restart (`claude_docs/code/modules/boot/way-back.md`).
- A lost key, or a start that fails: `claude_docs/code/installer/program/internal/installation/mend.md`.

## In a virtual machine

- `core/vm.nix` gives it a disk on virtio SCSI and not the drivers of `qemu-guest.nix`,
  as at a provider.
- `test:host` starts it with 2 GiB, the least of its spec, then restarts it: wrong passphrases
  for more than the 90 seconds of systemd, with SSH silent; then the right one.
- The test of the ssh slice: the key enters from far; a scan of every port, a
  password, another key and root come from its own cable.

## Open points

- No disk of Hyper-V or Xen.
- A copy of the disk attached beside it has the same labels: the start may open either
  (inferred). Detach it first.
- No monthly scrub, though a server at home of one disk has it: a rotten block shows at
  login once read (`health/disk.md`); only the trees have two copies.
- Not tried: a provider, a start on virtio's other disk. What its owner accepts: ADR 0231.
