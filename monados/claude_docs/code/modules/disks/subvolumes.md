<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# A subvolume on a disk already formatted

disko makes the subvolumes of a layout once, when it formats. No slice makes one later, or takes one
away: a version that asks for a new one waits for these steps.

## One that joins

By hand, on the machine, with everything mounted, before the switch to the version that asks for it
(trial: LUKS and btrfs as the layout makes them, in a virtual machine):

```sh
sudo mount --mkdir --types btrfs --options subvolid=5 /dev/mapper/system /run/disk
sudo btrfs subvolume create /run/disk/@gaming
sudo btrfs property set /run/disk/@gaming compression none
sudo umount /run/disk
```

- The name and the disk are those of the layout: `/dev/mapper/bulk`, or a leg of a server's data, for
  what is there. The mount options come with the version.
- The third line is for a kind that the layout does not compress (`properties` of `workstation.nix`).
  For `@vms` it is `chattr +C`, in `nix shell nixpkgs#e2fsprogs`, as no machine has it: both hold for
  the files written after.
- What its folder held before stays below the mount, hidden: move it first.
- Forgotten, the mount finds no subvolume and fails (trial). One without `nofail`, as all those of the
  system, stops the next start.

## One that leaves

- The version after mounts one less, and deletes nothing: the files stay at the top of the disk, and the
  version before mounts them again (trial).
- `sudo btrfs subvolume delete /run/disk/@cache`, between the same mount and its end, gives the room
  back.
- So left `@cache`, at `/persist/cache`, and `@snapshots`, at `/.snapshots`: no slice, unit or doc wrote
  in them (ADR 0254). A door that opens both ways: on a disk formatted since, or after that delete, the
  second line above makes each again, before a version that mounts them starts.
- `/var/cache` is not that folder: it is on `/`, empty at each start, and the units that use it, those
  of the folder slice, start from nothing (`CacheDirectory`).

## Open points

- Not tried on a real disk, nor on a btrfs of two disks, where `btrfs subvolume` needs both open.
