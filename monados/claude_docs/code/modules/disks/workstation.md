<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The disks of a workstation at the start

Which disks a workstation opens beside another monadOS, and what it does without one of its
own (ADR 0134). The code: `layout.nix`, `missing.nix`.

## Which disk opens

- `/boot`, the system and the data disk are opened as `<device>-part<k>`, never by label:
  every monadOS writes the same labels, and udev gives a label to the last disk it saw
  (`udev-node.c`, systemd 262.2). By label, 5 starts of 11 opened the system of the old disk
  and stopped, and 3 its `/boot` or its data, with no error (trial).
- By label still: `installer enroll`, which asks when two disks have it and names the one it
  opens; and the cloud, whose provider gives the one disk (`virtual.nix`).
- The firmware starts the ESP of its entry, by PARTUUID; with no entry, or its disk missing, the
  first disk that has `EFI/BOOT/BOOTX64.EFI`, an old one too; with Secure Boot on it refuses the
  old one, signed by other keys, and starts ours (trial). A `dd` clone has the same PARTUUID,
  and its GRUB may start (trial): unplug it.

## Without the main disk

- After 90 seconds systemd starts `emergency.service` in the initrd, where NixOS says only
  "emergency mode" (trial). `name-the-missing-disk` runs there first, and names the disk and
  `/etc/installer.md` of the USB stick: who reads it has that screen alone.
- `lib.mkAfter`: the module of plymouth empties `ExecStartPre` to leave the splash
  (`plymouth.nix`), and dropped ours (trial). It writes to `/dev/console`: a command of
  `ExecStartPre` has no terminal (`service.c`).

## Without the data disk

- The start goes on (`nofail`). After 90 seconds each mount fails, for its disk or its own fault,
  and `OnFailure` (`job.c`) starts `missing-data-disk`, which fails too, so `systemctl` shows
  it, and writes the notice that each new interactive shell prints. `users.motdFile` was
  rejected: it misses who logged in before.
- `lock-data-folders` makes each folder that is not mounted immutable, on `@persist`: a file
  saved there would go to the main disk, and disappear under the mount once the disk is back
  (the manager session, for the user). `root` is refused too; the login and the desktop work
  (trial). With the disk back, a restart mounts it, writable.
- A disk that dies while the system runs is not this case: its mount stays, and fails.

## A disk that changed name

- A USB case, or another controller, changes the name in `by-id`; the initrd has the drivers of
  USB storage for it. The steps are in `installer/README.md`, on the stick too, and a unit test
  holds them to the layout.
- `nixos-install --flake`, from the owner's folder on the disk: its lock names the code, which comes by the network.
  Rejected: `nh` inside `nixos-enter`, since it refuses `root` and, with no login shell, knows no folder.
- The notice names the page on GitHub, on `stable`: no copy of it is on the machine.

## Open points

- Not tried: a real firmware, a real USB case, the download of `nixos-install --flake`.
- The notice stays until the restart, also when the disk is mounted by hand.
- Two disks with one name in `by-id`: ADR 0109.
- Not tried on a real PC: many keys pressed before the question of the passphrase. Linux may drop a PS/2 keyboard until
  the next start (`claude_docs/code/tests/vm.md`).
