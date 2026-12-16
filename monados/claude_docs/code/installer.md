<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# installer

## The ISO

### Files

| File | What it holds |
| --- | --- |
| `default.nix` | the index |
| `hardware.nix` | the drivers, and the firmware of the graphics cards and of the network cable |
| `image.nix` | the format of the image |
| `network.nix` | the cable, with DHCP, and the firewall |
| `nix.nix` | Nix with flakes, and Git |
| `offline.nix` | what a host needs to be built without a network |
| `program.nix` | the installer, and what it must know of the repo |
| `recovery.nix` | what opens the disk of a machine that does not start |
| `reference.nix` | the machine whose system is in the ISO; not a module of the ISO |
| `reference.json` | its hardware, read like the `facter.json` of a host |
| `session.nix` | `root`, logged in without a password |
| `squashfs.nix` | the workaround for the program that compresses the ISO |

- One ISO installs every host, new or not, without a network (the user decided).
  It always installs the version it holds, even with a network, so what was tried
  is what is installed. After the first boot `nh os switch` brings the machine up to
  date (see `claude_docs/topics/release.md`).
- `task iso:build` builds it and prints its path. It reads the flake through
  `git+file://` and not `path:`, because the ISO holds the whole repo and not
  only `monados/`. A file that Git does not track is not in it.
- It weighs 1960 MiB, against 430 without the systems. A file of a GitHub
  release must be under 2 GiB: hence `xz` and the firmware slice.
- `reference.nix` is a workstation with every card, both makers of processors,
  two disks and hibernation. Its system is in the ISO whole. A real host differs
  from it in a few small files, built on the spot: about a hundred derivations,
  in a few seconds.
- Its hardware is a file of the repo and not a `builtins.toFile`. `flake:check` runs
  with `--no-build`, which writes nothing in the store, so a file made while
  evaluating cannot be read. In a string that only a build reads, `toFile` is fine.
- Building them needs tools that are in no system. `offline.nix` lists them, and
  adds every program of the reference by itself, so a new one needs no change
  there. When an update of nixpkgs needs another tool, `task test:iso` fails and
  names it.
- One reference and not two, with and without hibernation: each has an initrd of
  51 MiB. `zram-generator` is in the list for the host without a swap file.
- `substitute = true` with no substituter: without a network Nix turns the copy
  between two stores off too, and `nixos-install` would build everything again.
- No Wi-Fi (the user decided): the installation needs no network.
- The firmware of the AMD and Intel graphics cards is there for `facter.json`:
  nixos-facter writes the drivers in use and the monitors they find (`int.c` and
  `pci.c` of its hwinfo), so a card whose driver does not start would be missing.
  The one of NVIDIA is not: it is about 100 MiB, and NixOS drops `nouveau` from
  the report (`facter/graphics/default.nix`).
- `enableRedistributableFirmware` takes a `mkForce`: `enableAllHardware`, which
  brings the drivers of every disk, sets it to `true`, with the firmware of
  every device.
- `helpLine` takes a `mkForce` too: the text of NixOS speaks of a manual that is
  not there.
- Workaround, by principle 8: `build.image` is the ISO of NixOS built with
  `usbBootable`, and takes a `mkForce` because `iso-image.nix` sets it too.
  `makeUsbBootable` has no effect unless `makeBiosBootable` is on, which brings
  `syslinux` and Perl into the ISO, and the perlless profile refuses Perl. Without
  it the image has no partition table: QEMU starts it from USB anyway, a real
  firmware may not. A test checks it. It goes when `makeUsbBootable` works alone.
- Workaround, by principle 8: `mksquashfs` 4.7.5 fails by chance when it looks for files
  that are the same (`xz uncompress failed with error code 9`), which made 1 ISO in 5 red
  in CI. `squashfs.nix` adds the two fixes of its author, which are in no release yet.
  - Tried on 6000 small files with many copies and 16 MiB of memory: 13 runs of 40 failed
    without the fixes, none of 40 with them.
  - It is an overlay: `make-iso9660-image.nix` takes a `squashfs-tools` and ignores it
    (tried), so an `override` has no effect. Only the ISO has it, not the machines.
  - It stops by itself with 4.7.6, and `unique` leaves out a fix that nixpkgs adds first,
    so an update never finds a patch that is already there. A note in the `README.md` of
    the root says when to delete it.
- `services.lvm` stays on: its package has the rules `cryptsetup` waits for, and
  without them the format of the disks never ends (seen in a VM).
- `root` has an empty password, and no service lets anyone in from the network.
- `installer/vm-test/` is its test, `task test:iso`: the real ISO, from a virtual
  USB stick, in a machine with 4 GiB of RAM and no network card. It refuses wrong
  answers, stops before the erase, builds the hosts of `hosts.nix`, is interrupted
  while it copies the system, installs again on the same two disks, and starts the
  installed system. It takes more than 10 minutes, so it runs in CI only (see
  `claude_docs/topics/release.md`).
- `hosts.nix` is there because the machine of the test has only a virtual card:
  AMD, Intel, a laptop with Intel and NVIDIA, and an old NVIDIA without AES.

## The program

- `installer/program/`: one program in Go, with no library but the standard one,
  built in the ISO (the user decided). `installer install <host>` installs a new
  host or one that is already in the repo; `installer prepare <host>` stops when
  its two files are written.

  | Path | What it holds |
  | --- | --- |
  | `cmd/installer/` | the command, and where everything is on the ISO |
  | `internal/command/` | how it runs another program |
  | `internal/installation/` | the steps, in order; `nix/` has the two expressions it gives to Nix |
  | `internal/interview/` | what it asks, and what it can tell by itself |
  | `internal/machine/` | the disks and the battery of the machine |
  | `internal/schema/` | the questions, as read from the ISO |
  | `internal/terminal/` | how it talks to the person |
  | `default.nix` | the package |
  | `schema.nix` | the questions, derived from the types of `monad.host` |

- The questions come from the schema: an option added to a role is asked without
  a change to the installer, with its description and its values. A type that
  `schema.nix` does not know is an error when the ISO is evaluated.
- The copy of the repo has a subvolume of its own, `@monad`, at `/persist/monad`
  (the user decided): the home stays clean, and `@persist` is `noexec`, so the
  scripts of the repo would not run there.

What it does, in order:

1. It copies the repo to `/root/monad`, where the two files can be written. A
   second run finds them there.
2. It runs nixos-facter, filters the report with `redact.nix` and rewrites
   `facter.json` whole, always. When there was one, it shows what changed, so
   a monitor that was off does not go unseen.
3. It checks `host.nix`, always, and rewrites it only when something is
   missing or does not match this machine.
4. It evaluates the host, and stops on an error before it touches a disk.
5. It builds the system and the script of disko in the RAM, before the format:
   an error then costs nothing. `prepare` stops before this step. Two more checks
   come before the erase:
   - the main disk has room for the system, `/boot` and the swap file
     (`monad.disks.reservedSize`). The size of the system is the one Nix measures,
     without the compression, so some room is left;
   - every file to install is whole on the USB stick: `nix store verify` reads them
     all again and compares their hashes.
6. It loads the layout of the keyboard of the host, `console.keyMap`, with
   `loadkeys`. The ISO has the US one: a passphrase set there with Y, Z or a
   symbol would be refused at the first boot.
7. It shows the model, the size and the name of every disk it is about to erase,
   and goes on only after the word `erase`.
8. It asks for the password of the person, twice. Only its hash is written, in
   `passwords/<name>` under `/persist`.
9. It runs the script of disko, which asks for the passphrase of each disk and
   shows its recovery key, then `nixos-install --system`.
10. It copies the repo, with the two files, to `/persist/monad`, gives it to the
    person, and prints how to tie it to GitHub: `git fetch`, `git reset` to the
    commit of the ISO, kept in `monad.revision`, then `git status` shows the two
    files. That commit must be on GitHub. No key of the user enters the ISO. It also
    says that `nh os switch` works from the first release that has the two files.

When it stops halfway, the same command starts again: `host.nix` is kept, and the
script of disko first closes what the attempt before left open.

It keeps a log in `/var/log/installer.log`, readable by `root` only: each step, each
program with its result, and its messages. A finished installation copies it to
the machine, at the same path. What the script of disko prints is not in it, because
it shows the recovery keys, nor is the password.

How it treats `host.nix`:

- No `host.nix`: it asks everything and generates the file. It asks the
  role first, then the settings of that role.
- Complete, and right for this machine: it uses it and does not touch it.
- Something missing: it asks only that, and rewrites the file whole, with the
  license it had.
- Valid but wrong for this machine, which evaluation cannot see:
  - a `/dev/disk/by-id/…` that does not exist here: it asks again;
  - the `type` of a disk, or `battery`, that does not match: it writes the
    right value, and says so. The same host can move to a machine with other
    disks, and a wrong `type` formats them with the wrong settings.
- It never asks for what it can tell by itself: `type`, `battery`, and the
  `stateVersion` of a new host, which is the release of the ISO.
- A `stateVersion` already there is kept; moving it on a reinstall is the
  user's choice.

How it reads the machine:

- The type of a disk: `TRAN` `nvme` of `lsblk` is `nvme`, another one with
  `ROTA` 1 is `hdd`, the rest is `ssd`. The stick of the ISO is not in the list.
- The battery: `type` `Battery` in `/sys/class/power_supply`, without the
  `scope` `Device` of a mouse.
- Always `/dev/disk/by-id/…`, never `/dev/sdX`: the order changes between
  boots. Take the link to the whole disk, not a `-partN`.
- Of the links of one disk, take `nvme-eui.…`, `nvme-uuid.…` or `wwn-…`: they
  name one disk only, like the others, without its model and serial, and
  `host.nix` is public. Not `nvme-nvme.…`: for a disk without an
  identifier the kernel builds that name from the serial, in hexadecimal
  (`wwid_show` in `drivers/nvme/host/sysfs.c` of Linux 6.18). When a disk has
  only names with its serial, the list says so.
- The path of the disk matters only when disko formats: the installed system
  finds its disks by partition label (`disk-main-system`).

The installer is optional, as in NixOS. Without it: write `host.nix`, run
nixos-facter through the filter, load the layout of the keyboard and write the
hash of the password by hand. Same files, same checks.

## Open points

- The check of the USB stick, the one of the room, the log and the second attempt
  have unit tests only, until that workflow runs.
- Not tested: a real machine, a real USB stick. If the screen stays black, the
  menu has "Options", then "No modesetting".
- Two machines stop at the build, before any disk is touched: a guest of
  VirtualBox, whose drivers are built from source, and the one laptop that
  nixpkgs lists for its camera (`8086:9A19`, subsystem `17AA:508B`). They need a
  network and a build by hand.
- Privacy: a disk with no `nvme-eui.…`, `nvme-uuid.…` or `wwn-…` link has only
  names with its serial, which `host.nix` would publish. The installer says so
  in the list of the disks; what to write then is not decided.
