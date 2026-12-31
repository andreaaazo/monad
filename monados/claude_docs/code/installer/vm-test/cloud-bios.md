<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The slice `cloud-bios`

The machines of `claude_docs/code/installer/vm-test/cloud.md`, by BIOS: `cloud.nix` with `bios = true`, and `by_bios` in
`cloud.py`. Under test: `claude_docs/code/modules/boot/bios.md`.

- No DHCP server: cloud-init gives the provider static addresses, IPv4 with a gateway outside its network and IPv6 with one
  of the link. The PC, that gateway, sees `cloud reach` list them and say that it asks nobody, and enters the memory and
  the server by both families.
- From the system in memory on, a false network answers beside that gateway (`answer_falsely`, in a namespace of the PC): a
  DHCP server with routes narrower than the default one, and a router of high preference. The memory and the server
  hold their two addresses and no other, and its log never names the memory.
- SeaBIOS starts the provider, whose one disk is on virtio, straight on the PCI bus and with no model: the other
  way providers attach one. Its panel's disk is an IDE CD.
- The commands of `installer/README.md`, word for word: `cloud reach` says "starts by BIOS", then one installation with
  nothing cut. The server starts from its disk by BIOS; the checks of `cloud-uefi` on it follow, and that its system is
  mounted with `ssd`.
- The server runs with `graphics=off`: only then SeaBIOS copies the text screen, GRUB's menu included, to the serial
  port, where the test listens.
- After GRUB that port is silent, so nothing here times the question of the passphrase: `update-cloud` does, by UEFI.
- SeaBIOS cuts a word there by chance. GRUB calls the BIOS three times for each letter: where the cursor is, the letter,
  one place on. When the clock of the BIOS, 18 times a second, ticks before the last, two codes of the cursor come after
  that letter (`sercon.c`, 1.17.0; trial). `CUTS` of `steps.py` drops them.
- Before "Update a Server" a page of the half in use is zeroed: after the restart the server runs only if the switch wrote
  a whole core in the other half.
- That server leaves the table as the format wrote it: the size of partition 2 is a literal. Then `qemu-img` takes the disk
  from 40 to 45 GiB.
- Then the same disk on a machine with a UEFI and blank variables: it starts, runs whole, shows the same version, and has
  the space, with nothing else of the table changed. Its first header is put back as before: the cut of
  `claude_docs/code/modules/disks/growth.md`.
- By BIOS that server starts from the half-written table, by the version before, picked in the menu (C9 of the spec). The command of "Give a Server in the Cloud a Larger Disk" of
  `installer/README.md`, word for word, mends it: typed again, it finds no fault.
- Last, by BIOS again, its start files without their signatures: GRUB finds no second disk and gives up, and SeaBIOS goes
  on to the CD, never to another disk (`boot.c`). With no `pgp` in the core the menu comes instead (trial).
- Before that start, the last act of the running server: told to ask DHCP and the routers, it no longer answers by either
  family (`let_it_ask`). So the false network works, and ssh does not come back.
- Left to `cloud-uefi`: the impostor, the doors of the memory, the cut, the lost key.
- Its red: "the console never said GNU GRUB" is a disk that BIOS does not start; "does not open its disk", a core that
  finds no menu; "found", with an address of 198.51.100.1xx or `2001:db8:bad:`, a server that asks.
