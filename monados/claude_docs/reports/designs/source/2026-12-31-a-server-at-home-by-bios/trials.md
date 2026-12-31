<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The trials of a server at home by BIOS, 2026-12-31

In QEMU 10.2.2 with KVM, 512 MiB, under 40 seconds each, with GRUB 2.14, gptfdisk 1.0.10, SeaBIOS of that QEMU and OVMF
202602. The disk: 200 MiB, `sgdisk --align-end` with four partitions from sector 2048, none of type EF02; the ESP is the
first, with a menu that says the platform; the core has `--prefix='(,gpt1)/grub'` and starts at sector 1041, the second
half of the gap. On AHCI but where said.

| # | Question | Result |
| --- | --- | --- |
| 1 | Does a core in the gap start, with no partition of its own? | by SeaBIOS yes, from `hd0,gpt1`; by OVMF the same disk too |
| 2 | With a second entry, active, of type 0, at byte 462? | both |
| 3 | With the flag on the entry `ee`? | both: this OVMF is of 2026; EDK2 refused it until July 2021 (source, not tried) |
| 4 | What do the tools say of 2? | `sgdisk --verify`: "No problems found"; `sfdisk` and `blkid`: `gpt` |
| 5 | Does 2 outlive a new table? | `sgdisk --change-name` keeps the entry; `sfdisk` writes zeros; both keep the first 440 bytes |
| 6 | What does GRUB see by BIOS beside a SATA disk? | an NVMe of 512 or 4096-byte sectors: yes, SeaBIOS has a driver, as an old BIOS has not; a virtio disk of 4096: no |
| 7 | Does an NVMe of 512 start by SeaBIOS? | yes: so no test here can show that a real BIOS starts none |
| 8 | The first disk has its core and no ESP, the second is whole: does choice 5 start? | yes, `from hd1,gpt1`, with `set root=hd1,gpt1` and the same `configfile` in `early.cfg` |
| 9 | The first disk is blank, the second whole? | no start: "not a bootable disk", then the floppy, then "No bootable device" |
| 10 | The stick of the key first, the second disk whole? | no start: "Booting from Hard Disk...", then nothing. So the words at the end of the installation are needed: the stick stays, and on that day USB comes first |
| 11 | A small ISO with the modules of nixpkgs, `minimal`, `perlless` and the `syslinux` of choice 6, all three `make*Bootable` true: does it build, and start from a USB stick? | yes: 473 MiB, no path with Perl; the login by SeaBIOS after 20 s, by OVMF too |
| 12 | Does EDD name the disks there? | filled, so isolinux enters the kernel by its 16-bit start; for each disk a number and a count of sectors, no `interface`, no `host_bus`: a SATA and an NVMe disk of one size read the same |

1 to 7 ran beside other works of this machine, 8 to 12 alone, under its lock.

The module of 11, whole but for the login and the unit that reads `/sys/firmware/edd`:

```nix
{
  nixpkgs.overlays = [
    (_: prev: {
      syslinux = prev.runCommand "syslinux" { } ''
        mkdir --parents "$out/share"
        cp --recursive ${prev.syslinux}/share/syslinux "$out/share"
      '';
    })
  ];
  isoImage = {
    grubTheme = null;
    makeBiosBootable = true;
    makeEfiBootable = true;
    makeUsbBootable = true;
  };
}
```

Read, not run: with `monad.disks=` naming only a spare, or a disk that is not here, `monad-arrays` starts from the leg that
wrote last (`modules/disks/arrays.nix`, `choose`; `test-disks-arrays`, "the disk of the version is not here").
