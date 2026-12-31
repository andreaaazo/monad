<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The choices of a server at home by BIOS, in full

The part of `claude_docs/reports/designs/2026-12-31-a-server-at-home-by-bios.md` that its limit leaves out: every
option, the runners-up, the risks, what the code needs. "Tried" is in `trials.md`, beside this file.

Weights: Resilient 5, Reversible 4, Essential 4, Agnostic 4, Native 3, Verifiable 3.

## 1. Which servers start by BIOS, and who says so

| Option | Resilient | Essential | Agnostic |
| --- | --- | --- | --- |
| Status quo: UEFI only at home | a PC with BIOS starts nothing | nothing | refuses it (ADR 0089 ends this once the cloud starts by BIOS) |
| An option of the host | a wrong answer does not start | a question the PC can answer (ADR 0178) | yes |
| The hardware report (`uefi` of nixos-facter) | disks moved to another PC do not start | parts only where used | yes |
| The PC that started, `/sys/firmware/efi` at each switch | the same: from UEFI to BIOS nothing starts | no part written where unused, 3 MB of modules everywhere | yes |
| **Every disk of every server, both** | starts on either | 3 MB, and 1007 KiB that nothing used | yes |

- Chosen: every disk, as ADR 0183 in the cloud. Both roles then want it always, so `monad.boot.server.bios` has no
  value but one: it goes away, with the parameter `bios` of `mirror.nix` and each `if` on it (principle 10).
- Runner-up: the PC that started. Its strongest case: a server by UEFI would write nothing it never reads, and a fault in
  the step could not leave out a disk of it. It loses on driver 1: H17 asks that a changed board starts, and the user, a
  server that works "in ogni caso".
- **Started by UEFI, a step `bios` that fails is named, and the seal goes on to `entry` and `slot`** (both critics): else a
  bad sector in the gap, or a GRUB too large for a half, would keep a new version from a disk whose start by UEFI is
  whole. By BIOS it stops the seal, as today: that disk would not start the version. In `step_bios` of `seal.nix`, by the
  same `uefi` that `entries.nix` reads. In the cloud too: a test of `seal-test/bios.nix` asks 70 there today.

## 2. Where the core lives

| Option | Resilient | Reversible | Essential | Native |
| --- | --- | --- | --- | --- |
| Partition 5, EF02, made by the format | yes | a new format: before the first server, or two kinds of disks for ever | `server.nix`, `legs.nix`, `layout-file.nix`, the program that joins; on 4096-byte sectors 34 to 2047 falls on partition 1 | what GRUB's manual asks |
| Partition 5 added by the switch | a table written on a disk in use, a cut in it | removes itself by hand | `sgdisk` in the mirror, and the kernel told | the same |
| **The gap, no partition** | nothing else writes there | no table changes | one check in the step | against the manual, which fears "other software" |
| A file of the ESP, by its blocks | GRUB's manual: "heavily recommended against" | yes | – | no |

- Chosen: the gap, sectors 34 to 2047, which ADR 0097 keeps free and `install_server` of `modules/boot/vm-test/steps.py`
  checks. GRUB's manual (2.14, "BIOS installation") wants a partition so that no other software writes there. On a
  disk of monadOS nothing else does: disko, `monad-disks` and `sgdisk` put partition 1 at sector 2048, and no other
  partition fits (4 MiB of alignment are not there). The step looks at each switch: a partition that is not EF02 in
  the gap stops it, and a damaged core is written again.
- Tried: a disk with four partitions and none of type EF02 starts by SeaBIOS from either half, and by UEFI.
- The cloud keeps partition 3: `systemd-repart` runs there, and may use free room. Its sectors are the same, so one
  code serves both: it writes on the whole disk, never on the node of the partition.
- Runner-up: partition 5 by the format. Its strongest case: free today, seen by every tool, one shape with the cloud. It
  loses on Reversible and Essential: it makes the format wait for this work, and the format cannot know the size of a
  sector.

## 3. Who writes the core on a disk that joined, or came back

`monad-boot-align-<n>` copies there the files of a disk that holds the last version, `boot.cfg` and `grubx64.efi` among
them (`step_image`), and by UEFI that disk starts alone at once. The core is no file.

| Option | Resilient | Essential | Verifiable |
| --- | --- | --- | --- |
| The next switch | until then that disk alone does not start by BIOS: weeks | nothing | – |
| `monad-disks`, in its format | yes | the disks slice learns of GRUB (principle 1) | – |
| It builds the core of the version that runs, always | on trial, a start writes the core of a version nobody confirmed (ADR 0095; A1 of the design of the cloud) | – | yes |
| It builds it on a disk that has none whole | after a way back, an older core under the newer `boot.cfg` it just copied: never tried | a stamp | yes |
| **It copies the core of the disk it copies the files from; builds only when that one has none and its own is not whole** | the core and `boot.cfg` are always of one write | a stamp | yes |

- The source has no core when its sectors are of 4096 bytes: then the build is the only way, and a core that works
  stays as it is.
- The stamp, `EFI/monados/bios` on the ESP, as `EFI/monados/inputs` for `grubx64.efi`: the size of the core, and one hash
  of the 440 bytes and of the core, each with the number of its place set to zero (bytes 92 to 99, and 500 to 507). So
  one core has one stamp on every disk and in either half. A disk is whole when what it holds has its stamp. The
  stamp goes away before the first write, and comes back last.
- A source is taken only when it is whole. The copy then goes by the way of a switch: the other half, read back, then the
  first sector.
- The seal has `--from` there: it gives the step that ESP. When the source is the disk itself, nothing is written: a core
  that is not whole is named, and fails the unit by BIOS; the next switch writes it.
- The unit gets `DeviceAllow` `rw` on one device, the disk of its partition: `lib.removeSuffix "-part1"` of the device
  of `fileSystems`, whose end `server.nix` already asserts. The rest stays `block-* r`. Only where the server has more
  than one disk: in the cloud the partition is `/dev/disk/by-partlabel/monad-part1`, which names no disk, and systemd 262.2
  skips in silence a device that is not there (`src/core/bpf-devices.c`).
- A server of the cloud whose start was written before this has no stamp: its next switch writes one core. None is real.

## 4. The BIOS that wants an active entry

BIOS knows no GPT. The first sector of a GPT disk has a table of four entries for old programs, with one, of type `ee`,
not active. Some BIOS start only a disk with an active entry (Arch wiki, "Tricking old BIOS into booting from GPT": before
2010; Rod Smith, "Legacy BIOS Issues with GPT": some boards, also with UEFI in its BIOS mode).

| Option | Old BIOS | UEFI after a move | Evidence |
| --- | --- | --- | --- |
| Nothing | installed, and does not start | yes | the two pages |
| The flag on the entry `ee`, as `pmbr_boot` of parted; Anaconda sets it only without UEFI | yes | no, on a firmware made before July 2021 | `Gpt.c` of EDK2 asked `BootIndicator == 0x00` until `b3db0cb1f8`; blivet, `disklabel.py` |
| **A second entry, active, of type 0, one sector** | yes (the wiki) | yes: EDK2 looks for one good entry of four | tried by OVMF and SeaBIOS |

- Only with no `/sys/firmware/efi`: the UEFI specification wants the other entries zero, so a server by UEFI keeps them.
- 16 bytes at 462: `80`, eleven `00`, `01 00 00 00`. `sgdisk` 1.0.10 keeps them and finds no problem; `sfdisk` puts
  zeros when it writes a table (tried): the next switch puts them back.
- Runner-up: nothing. Its case: no BIOS here shows the need, and SeaBIOS never will. It loses since the failure comes after
  the erase, and the bytes cost nothing.

## 5. A first disk that gives no menu

BIOS starts one hard disk, the first of its list, `80h`: SeaBIOS goes from it to the next kind of device, never to the
second disk (`boot.c`, `do_boot`, rel-1.17.0). A disk that is dead or out leaves its place to the next. One that still gives
its first sector and its core, and no ESP, stops the start, where UEFI would try the next entry.

| Option | Resilient | Essential |
| --- | --- | --- |
| Nothing | that disk stops the server until a person pulls it | nothing |
| **After its own disk the core tries `hd1,gpt1`** | the server starts | four lines in a file of its own for the core, `bios.cfg` |
| A loop on every disk | the same, for three faults at once | `early.cfg` runs in the parser with no `for` (`kern/parser.c`) |

- `set root=hd1,gpt1`, then the same `configfile` lines, before `exit`. Every menu lists the versions of every disk, so
  one that reads is enough. Tried (trial 8).

## 6. How the ISO starts by BIOS

| Option | Native | Essential | Evidence |
| --- | --- | --- | --- |
| `makeBiosBootable` as it is | yes | – | refused: `iso-image.nix` puts `pkgs.syslinux` in the system, whose `bin/` has Perl; `perlless.nix` forbids it |
| The same, without `perlless` | yes | Perl in the ISO | `system.forbiddenDependenciesRegexes` |
| **The same, with a `syslinux` of `share/` alone, by an overlay of the ISO** | yes | six lines; the `mkForce` on `system.build.image` and `isohdpfx.bin` go | built and started from a USB stick (trial 11); `make-iso9660-image.sh` runs no program of syslinux |
| Our GRUB, `cdboot.img` and `boot_hybrid.img` | no | a second builder of the image | – |

- `isoImage.makeBiosBootable`, `makeUsbBootable` and `makeEfiBootable`, all true. The menu is isolinux's, with the same
  entries.

## 7. Which disks start the PC by BIOS, and what the installer does

| Option | Right | Verifiable | Evidence |
| --- | --- | --- | --- |
| Say nothing | installed, and does not start | – | – |
| Ask the BIOS: `edd`, `/sys/firmware/edd` | a number and a size for each disk: two equal ones, as most servers have, cannot be told apart (trial 12); six at most, the sticks among them | no real BIOS here | `edd.c`; `EDDMAXNR` |
| By the disk, as "starts" or "does not" | wrong for a card with no program for BIOS: the owner is told yes, erases, and nothing starts (both critics) | Go | `kind.go` takes such disks |
| **By the disk, as "cannot" or "may"** | yes: only the BIOS knows the second, and the words say where to look | Go, on facts read already | below |

| Disk | By BIOS | Source |
| --- | --- | --- |
| sectors of 4096 bytes | cannot | the first stage of GRUB; tried on 2026-12-25 |
| NVMe | cannot, but for a few old ones with a program of their own | Thomas-Krenn wiki, "Legacy Boot von NVME SSDs" |
| eMMC, SD (`mmc-`) | cannot | inferred: such parts are of machines with UEFI |
| any other: SATA, SAS, RAID, USB, virtio | may | the card behind it needs its own program for BIOS |

- `Facts` gets whether UEFI started the ISO: `sys/firmware/efi` under `root`.
- By BIOS:
  - first of all, that some PCs with UEFI start in BIOS mode: with UEFI in the settings, choose it and start again;
  - a workstation is refused before its first question, and before the erase with a whole `host.nix`: monadOS starts it by
    UEFI alone (ADR 0086). Today `checkFirmware` (`installation/enroll.go`) goes on when there is no UEFI;
  - a server needs one disk that may start it: with none on the PC, a line of `needs.go`; with none chosen, or in a
    written `host.nix`, the disks are asked again;
  - "no Secure Boot protects this server", then a yes, as `leaveOff` asks one today;
  - the last screen names the disks that may start the server, and asks to find each in the list of the start of the
    settings: one that is not there does not start it;
  - with one alone, and others beside: if it dies the server runs on, and once off does not start again until the disk
    is replaced while it runs, or the disks are in a PC with UEFI. Said, not refused (the manager session, on the
    user's delegation).

## When BIOS shows GRUB only some disks

- The menu lists what those hold, and `monad.disks=` names only them. The start takes the leg it begins from there, and
  joins each that ran with it; with a spare alone, or a disk merely old, it takes the leg that wrote last
  (`claude_docs/code/modules/disks/choice.md`; `test-disks-arrays`, "the disk of the version is not here").
- **A visible disk that was out during an update starts the version before**, when the disks that took the new one are
  hidden: by UEFI its entry leaves the firmware (ADR 0095), and BIOS has none (both critics). The files are the newest;
  the kernel and the programs are of the version before, which the store keeps, since each slot has its root
  (`server.md`). `monad-boot-align-<n>` then brings that disk in line, and the next start is of the new version. Accepted,
  and tried in `boot-each-disk`: one start late, nobody shut out. The words of the last screen say that with one such
  disk alone the server may need a second restart after a disk was away.

## The order of the disks and the sticks

Not in our hands, so said, at the end of the installation and in `installer/README.md`:

- The stick of the key stays in the server. Its table has the signature of a first sector and no code: a BIOS that tries
  it before the disks stops there (trial 10). The disks go first in the settings, or USB off as a start.
- A blank disk put in the place of the first one, with the server off, stops the start too (trial 9). It is put in with the
  server on, or another disk is chosen first in the settings.

## What CI pays

- `boot-each-disk`: five starts more, about 5 minutes of the 60 of its job (inferred). Its machine by BIOS, in this order,
  since its disk `b` has 4096-byte sectors and SeaBIOS hides it on virtio:
  1. installed by UEFI, as today, then started by BIOS: the move from UEFI, and a disk hidden from GRUB;
  2. `a` out while the server runs, an update, `a` back, a restart: the version before, then, once in line, the new one;
  3. `b` blank, with sectors of 512 (`-set` once more, in `QEMU_OPTS`), joined by `monad-disks replace`, then alone: its
     core is a copy of that of `a`; `test-seal` holds the build;
  4. both, the ESP of `a` wiped: the core of `a` goes on to `b`.
- `installer-bios`: a fifth piece of `installer-server`, about 20 minutes of a runner after a merge, and on a pull request
  that changes it (inferred from `installer-cut`). It runs the modules of the ISO, not its image. SeaBIOS starts an NVMe
  disk too (trial 7), so the SATA disk of its pair is put first, and the NVMe one taken away for one start. Rejected: to
  turn `installer-cut` to BIOS, which would lose its proof that nothing starts by UEFI after a cut.
- `test:iso`: one start of the ISO by SeaBIOS, from its stick, to the refusal of the workstation: 2 minutes (inferred). The
  job `ISO` of monadOS runs it, after the merge alone: a red shows on `main`. No test installs from an ISO that BIOS
  started.

## Sources

- GRUB 2.14, `docs/grub.texi`, "BIOS installation", from the tag `grub-2.14` of its mirror on freedesktop.
- SeaBIOS `rel-1.17.0`: `src/boot.c`, `src/block.c`, `src/hw/blockcmd.c`, `src/hw/nvme.c`.
- EDK2, `MdeModulePkg/Universal/Disk/PartitionDxe/Gpt.c`, at `edk2-stable201808`, `202011`, `202102`, `202111`, `202311`,
  `202502`, `202602`; its commit `b3db0cb1f8` of 2021-07-05, "Ignore PMBR BootIndicator per UEFI spec".
- Linux 6.18, `block/partitions/efi.c`, `is_pmbr_valid`: a second entry of type 0 changes nothing.
- blivet, `blivet/formats/disklabel.py`, `main`: the flag "helps some BIOS systems boot", without UEFI alone.
- Arch wiki, "Partitioning", its raw text; Rod Smith, `rodsbooks.com/gdisk/bios.html`, of 2022-04-18; Thomas-Krenn wiki, "Legacy
  Boot von NVME SSDs".
- nixpkgs of `flake.lock`: `nixos/modules/installer/cd-dvd/iso-image.nix`, `nixos/lib/make-iso9660-image.{nix,sh}`,
  `nixos/modules/profiles/perlless.nix`, `pkgs/by-name/sy/syslinux/package.nix`; disko of `flake.lock`, `lib/types/gpt.nix`.
- All read on 2026-12-31 with `curl`, `gh` and the store. Not verified: the text of the UEFI specification; a real BIOS.
