<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The trials of the cloud server by BIOS, 2026-12-30

Each ran in QEMU 11.1.2 with KVM, under two minutes, in `<scratch>`, at the versions of `flake.lock`.

| # | Question | How | Result |
| --- | --- | --- | --- |
| 1 | Does our signed GRUB start by BIOS? | the disk of a server mended by today's code, copied; partition 3 added by `sgdisk --set-alignment=1 --new=3:34:2047`; a core of `image-modules.nix` without its three `efi` modules, with `biosdisk`; SeaBIOS, virtio block, no serial | with `--prefix=/grub` GRUB leaves at once; with `(,gpt1)/grub` SSH answers in 28 to 56 s |
| 2 | Does each half start? | the first sector set to 1041, then to 34 | both |
| 3 | Does the same disk still start by UEFI? | OVMF with fresh variables, after 2 | yes, 45 s, no failed service |
| 4 | What fails by BIOS? | `systemctl --failed` | `monad-boot-align-0.service` alone, at `efibootmgr` |
| 5 | Do the tools of `grub2_efi` make the same core? | `--directory` on the `i386-pc` modules, `cmp` | the same 290602 bytes |
| 6 | Does `sbctl` work with no firmware? | `create-keys` and `sign` with no `/sys` | yes |
| 7 | Can the first 440 bytes be written with the disk mounted? | `dd` on `/dev/vda` of the running server | yes |
| 8 | Does `ssd` bring `discard`? | remount with `ssd` | no; the mapped disk takes none |
| 9 | Does the space come in one restart? | 600 to 900 MiB, LUKS2 of 4096-byte sectors, btrfs; `systemd-repart` before the unlock | yes: 519 to 819 MiB |
| 10 | And after the start? | the same, with `systemd.repart` | the partition grows, LUKS does not: `crypt_resize() … Operation not permitted`, and the service is green |
| 11 | Does BIOS survive the new table? | the disk of 1 taken from 40 to 45 GiB by `systemd-repart`, then started | yes; table clean by `sgdisk -v`, identifiers the same |
| 12 | Does a credential configure networkd? | `network.network.50-provider`, a gateway `172.31.1.1` for a `/32` and `fe80::1` for a `/128`, a second network behind them | both families answer |
| 13 | And a link to a file, with `/etc` read-only? | `environment.etc` to `/persist/etc/systemd/network/50-provider.network` | both answer after a restart; no file: one warning; an empty file: silence |
| 14 | Does the memory system work by BIOS? | its kernel by SeaBIOS, an archive with two credentials, then kexec into itself with other ones | 9 s and 12 s; both credentials there each time |

Two faults of the trials that the code must not repeat: `sgdisk` without `--align-end` leaves a partition whose
size LUKS refuses with 4096-byte sectors (disko passes it); a list of modules is split by bash, not by zsh.

## The write of a half, as tried

`$1` the disk, `$2` `boot.img`, `$3` the core, `$4` the half. The seal writes to the device of partition 3 instead
of an offset of the disk.

```bash
le() { local n=$1 i; for ((i = 0; i < 8; i++)); do printf "\\x$(printf %02x $((n >> (8 * i) & 255)))"; done; }
at=$((34 + $4 * 1007))
cp "$3" core
le $((at + 1)) | dd of=core bs=1 seek=500 conv=notrunc
dd if=core of="$1" bs=512 seek=$at conv=notrunc,fsync
head -c 440 "$2" >boot
le "$at" | dd of=boot bs=1 seek=92 conv=notrunc
printf '\x90\x90' | dd of=boot bs=1 seek=102 conv=notrunc
dd if=boot of="$1" bs=440 count=1 conv=notrunc,fsync
```

## The disk that grows, as tried

```nix
systemd.repart.partitions."10-system".Type = "ca7d7ccb-63ed-4c53-861c-1742536059cc";
boot.initrd.systemd.repart = {
  enable = true;
  device = "/dev/disk/by-partlabel/monad-part2";
  discard = false;
};
boot.initrd.systemd.services.systemd-repart.before = [ "systemd-cryptsetup@system.service" ];
fileSystems."/".autoResize = true;
```
