<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The drivers that a server leaves out

`modules/headless/drivers.nix`: a copy of the kernel's drivers without the folders of its list. What a driver that stays needs, stays, as `cec` for
a screen. 43.9 MiB less for each version kept, the indexes of the drivers among them (Linux 6.18.71, sizes of the files).

**A change of the list makes every server download the whole package again, 128 MiB**, once the cleanup took it: wait for one worth it, for a
new kernel or a new `stdenv`.

## What goes

| Folder | MiB | Why |
| --- | --- | --- |
| `drivers/{media,staging/media}`, `drivers/{net/wireless,staging/rtl8723bs}`, `net/mac80211`, `sound/soc` | 32.5 | TV and radio cards; Wi-Fi, which is off (ADR 0100); the sound chips of laptops: their firmware went before them (ADR 0172) |
| `kernel` | 4.5 | the headers of the kernel, for who compiles against it on the machine, and five tests of the kernel |
| `drivers/iio` | 3.9 | sensors of light, tilt and voltage on a board, called by its firmware: nothing on a server reads one. Lost: the charge of the battery of some Atom PCs, whose driver waits for one of these |
| `fs/{gfs2,ocfs2}` | 0.8 | file systems shared by a group of servers, by programs that no server of ours has |
| `drivers/usb/gadget` | 0.8 | the PC as the device at the end of a USB cable |
| `drivers/gpu/drm/panel` | 0.6 | bare panels of phones |

## What stays, and why

- Sound cards (`sound/hda`), Bluetooth and UVC webcams, for the power: a part with no driver is never put to sleep (`pci-driver.c`;
  `power-management.rst` of USB; Linux 6.18.71), and these put theirs (not measured). A Wi-Fi or TV card stays awake, as most did, having lost their
  firmware; an old one that needs none, as `ath9k`, no longer works.
- InfiniBand: cards of servers. For some no alias of PCI shows it, since the network driver of the card calls its second half (`auxiliary`).
- `drivers/{regulator,mfd}`: few cards call one, yet the power chips of small Atom PCs reach them through the firmware.
- KVM and vhost, 0.4: `virtualisation.nix` refuses them already. NixOS asks for KVM by name at each start (`facter/virtualisation.nix`), so without its
  file each would write an error in the journal, and no more (trial).

## How it is made

- The gain is at rest alone: at a new kernel the server downloads the whole package too, and the cut copy shares its blocks on btrfs, so it takes no
  room beside it until the cleanup (measured).
- `system.modulesTree` is an internal option of NixOS: nothing else leaves out a driver without building the kernel. By `mkForce`, it lists
  `boot.extraModulePackages` again. Its `modules.order` holds what stays, or NixOS would skip the certificates of a driver built apart
  (`kmod/aggregator.nix`).

## Its test

`test-headless-drivers`, in `test:unit`:
- what goes is in the folders that it names and in no other;
- a card or the firmware, by PCI, USB, ACPI or a virtual machine, calls a driver that is gone only in the folders where the test says so: one of the
  next kernel that lands in another is red;
- no symbol is missing (`depmod --errsyms`);
- the USB network cards, a webcam, Bluetooth and the sound cards load with all they need.
