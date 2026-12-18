<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# installer

The ISO that installs every host without a network (`installer/iso/`), the Go program it
runs (`installer/program/`), and the test that installs from it (`installer/vm-test/`).
It erases disks, so it is a critical part (`claude_docs/overview.md`).

## Files of the ISO

| File | What it holds |
| --- | --- |
| `default.nix` | the list of the modules of the ISO, by hand |
| `hardware.nix` | the drivers, and the firmware of the graphics cards and of the network cable |
| `image.nix` | the format of the image |
| `network.nix` | the cable, with DHCP, and the firewall |
| `nix.nix` | Nix with flakes and no registry, and Git |
| `offline.nix` | what a host needs to be built without a network |
| `program.nix` | the installer, and what it must know of the repo, in `/etc/installer.json` |
| `recovery.nix` | what opens the disks of a machine that does not start |
| `reference.nix` | the machine whose system is in the ISO; not a module of the ISO |
| `reference.json` | its hardware, read as the `facter.json` of a host; its license in `reference.json.license` |
| `session.nix` | `root`, logged in without a password |
| `squashfs.nix` | the workaround for the program that compresses the ISO |
| `tests.nix` | its unit tests |

## The ISO

- One ISO holds the system of a reference machine whole, and installs every host, new or
  not, without a network (the user decided). It always installs the version it holds,
  even with a network, so what was tried is what is installed; after the first boot
  `nh os switch` brings the machine up to date (`claude_docs/topics/release.md`).
- Rejected: an ISO that downloads the system, as the 430 MiB one before, which needs a
  network and could give another system from another commit (the user decided); two
  ISOs, a small one with a network and one with everything, two things to build and test
  (the user decided); a copy of each host, since a new host would not install;
  `image.repart`, which does not build on Ubuntu, where the user namespaces it needs are
  blocked; `zstd`, with which the ISO does not fit under 2 GiB.
- `task iso:build` builds it and prints its path. It reads the flake through
  `git+file://`, because the ISO holds the whole repo and not only `monados/`: a file Git
  does not track is not in it.
- A file of a GitHub release must be under 2 GiB, hence `xz` with a dictionary of the
  whole block and the x86 filter, and only some firmware. The ISO of the release of
  2026-12-14 weighs 2061582336 bytes, 1966 MiB, 82 MiB under the limit (read with `gh`);
  the ISO of `9bd1732`, on 2026-12-17, 1968 MiB, 80 MiB under it (the log of its job ISO).
- `reference.nix` is a workstation with the three makers of graphics cards, both makers of
  processors, a fingerprint reader, two disks and hibernation. A real host differs from
  it in a few small files, built on the spot without a network: `test:iso` builds four
  such hosts. One reference and not two, with and without hibernation: each would bring
  its own initrd. `zram-generator` is listed for the host without a swap file.
- `reference.json` is a file of the repo and not a `builtins.toFile`: `flake:check` runs
  with `--no-build`, which writes nothing in the store, so a file made while evaluating
  cannot be read. In a string that only a build reads, `toFile` is fine.
- `offline.nix` puts in the ISO the system and the format script of the reference, every
  program it installs and every file of its initrd, by themselves, so a new program needs
  no change there; the source of every input of the flake; and the tools that a build
  needs and no system holds, listed by hand. When an update of nixpkgs needs another
  tool, `task test:iso` fails and names it.
- `substitute = true` with no substituter: `nixos-install` copies the system from the
  store of the ISO as a substituter (`--extra-substituters` in `nixos-install.sh` of the
  pinned nixpkgs), and without it built everything again (seen when it was written).
- No Wi-Fi (the user decided): the installation needs no network. The cable gets DHCP
  through networkd, behind nftables; `root` has an empty password, and no service lets
  anyone in from the network.
- `hardware.enableAllHardware` brings the drivers of every disk, and sets
  `enableRedistributableFirmware = true`, with the firmware of every device (line 174 of
  `nixos/modules/hardware/all-hardware.nix` of the pinned nixpkgs): `mkForce false` takes
  it back. The ISO has only the firmware of the AMD and Intel graphics cards and of the
  Realtek network cards: nixos-facter writes the drivers in use and the monitors they
  find, so a card whose driver does not start would be missing from `facter.json`. The
  one of NVIDIA is left out: it is large (about 100 MiB, not measured again), and NixOS
  drops `nouveau` from the report (line 19 of
  `nixos/modules/hardware/facter/graphics/default.nix`).
- `services.getty.helpLine` takes a `mkForce` (see "Open points").
- Workaround (principle 8): `system.build.image` is the ISO of NixOS rebuilt with
  `usbBootable`, and takes a `mkForce` because `iso-image.nix` sets it (line 986).
  `makeUsbBootable` has no effect without `makeBiosBootable` (line 997), which puts
  syslinux and Perl in the ISO (line 848), and the perlless profile refuses Perl. Without
  it the image has no partition table: QEMU starts it from USB anyway, a real firmware
  may not. A unit test checks it. It goes when `makeUsbBootable` works alone.
- Workaround (principle 8): `mksquashfs` 4.7.5, still the pinned one on 2026-12-18, fails
  by chance when it looks for files that are the same (`xz uncompress failed with error
  code 9`), which made 1 ISO in 5 red in CI. `squashfs.nix` adds the two fixes of its
  author, in no release yet.
  - Tried on 2026-12-14 on 6000 small files with many copies and 16 MiB of memory: 13
    runs of 40 failed without the fixes, none of 40 with them.
  - It is an overlay, for the ISO only: `make-iso9660-image.nix` takes a
    `squashfs-tools` and ignores an `override` of it (tried on 2026-12-14).
  - It stops by itself with 4.7.6, and `unique` drops a fix that nixpkgs adds first. A
    unit test checks that the fixes are there, and the note at the top of `../README.md`
    says when to delete it.
  - Rejected: `-no-duplicates`, which grows the ISO by up to 70 MiB, measured on the
    copies alone; `-mem` and `-processors`, which make the fault rarer only.
- `services.lvm` stays on: its package holds the rules `cryptsetup` waits for, and
  without them the format of the disks never ends (seen in a VM).

## The test of the ISO

- `installer/vm-test/` is `task test:iso`: the real ISO, from a virtual USB stick, in a
  machine with 4 GiB of RAM, no network card, an NVMe disk and a rotating disk. It
  refuses wrong answers (a layout `zz`, the zone `Europe/Zurigo`), stops before the erase
  on `no`, builds the hosts of `hosts.nix`, is interrupted while it copies the system,
  installs again on the same disks, starts the installed system and checks it: no failed
  unit, the name, the repo owned by the person, its revision, the log readable by `root`
  only, `/var/log` bound from `/persist`, the second disk mounted.
- The checks run as the person, so one that cannot read a path must fail: `bound` compares
  the two folders with `-ef`, which is false then. Two `stat` compared as text were equal
  when both failed (tried on 2026-12-18).
- `hosts.nix` exists because the machine of the test has only a virtual card: AMD,
  Intel, a laptop with Intel and NVIDIA, and an old NVIDIA without AES.
- It needs KVM, 6 GiB of RAM and about 15 GiB of disk, and takes long, so it runs in CI
  only: the ISO job, with `release:build`, took 27 minutes in monadOS run 50012205562
  of 2026-12-17 (`claude_docs/code/tests.md`).

## The program

- One program in Go, with no library but the standard one, built in the ISO (the user
  decided). It builds the system and the script of disko before it formats, then runs
  `nixos-install --system`.
- Rejected: `disko-install`, which downloads the whole system in the RAM before it
  formats; `nixos-anywhere`, which needs a second PC; Bash, with no types and no data
  structures; Python, whose types another program checks and which needs its interpreter
  (the user decided); a library of menus, since questions on one line work on every
  screen and over a serial line; `nixos-install --flake`, which builds after the format,
  so an error would come with the disks erased.

| Path | What it holds |
| --- | --- |
| `cmd/installer/` | the command, and where everything is on the ISO |
| `internal/command/` | how it runs another program, and logs it |
| `internal/installation/` | the steps, in order; `nix/` has the two expressions it gives to Nix |
| `internal/interview/` | what it asks, and what it can tell by itself |
| `internal/machine/` | the disks and the battery of the machine |
| `internal/schema/` | the questions, as read from the ISO |
| `internal/terminal/` | how it talks to the person |
| `default.nix` | the package, built with `CGO_ENABLED=0`; its build runs the Go tests |
| `schema.nix` | the questions, derived from the types of `monad.host` |
| `tests.nix` | the unit tests of `schema.nix`, and of where the plan puts the log |

- `installer install <host>` installs a new host or one already in the repo;
  `installer prepare <host>` stops once its two files are written and checked. A name
  that is not small letters, digits and dashes, starting with a letter, exits 64, as
  wrong arguments do; any other failure exits 1.
- The questions come from the schema: an option added to a role is asked with no change
  to the installer, with its description and its values, and a time zone or a layout
  the ISO does not have is refused. A type that `schema.nix` does not know is an error
  when the ISO is evaluated.

What it does, in order (`internal/installation/installation.go`):

1. It copies the repo of the ISO to `/root/monad`, where the two files can be written, by
   a copy that is renamed once whole. A second run finds it there.
2. It runs nixos-facter, filters the report with `redact.nix` and rewrites `facter.json`
   whole, always. When there was one, it shows what changed, so a monitor that was off
   does not go unseen.
3. It checks `host.nix`, always, and rewrites it only when something is missing or does
   not match this machine.
4. It evaluates the host, and stops on an error before it touches a disk. `prepare`
   stops here.
5. It builds the system and the script of disko in the RAM, before the format, so an
   error costs nothing; then it checks that the main disk has room for the system,
   `/boot` and the swap file (`monad.disks.reservedSize`), and that every file to
   install is whole on the USB stick (`nix store verify` reads them all again).
6. It loads the layout of the keyboard of the host (`console.keyMap`) with `loadkeys`: the
   ISO has the US one, and a passphrase typed there with Y, Z or a symbol would be refused
   at the first boot.
7. It shows the model, the size and the name of every disk it is about to erase, and
   goes on only after the word `erase`.
8. It asks for the password of the person, twice; only its hash is written, in
   `passwords/<name>` under `/persist`.
9. It runs the script of disko, which asks for the passphrase of each disk and shows its
   recovery key, then `nixos-install --system`.
10. It copies the repo, with the two files, to `monad.nix.repository`, gives it to the
    person, keeps the log, and prints where the log is kept and how to tie the copy to
    GitHub: `git fetch`, then `git reset` to the commit of the ISO, kept in
    `monad.revision`. That commit must be on GitHub; no key of the user enters the ISO.

- The copy of the repo is at `/persist/monad`, on a subvolume of its own, `@monad` (the
  user decided): the home stays clean, and `@persist` is `noexec`, so the scripts of the
  repo would not run there.
- Stopped halfway, the same command starts again: `/root/monad` and `host.nix` are kept,
  and the script of disko first closes what the attempt before left open.
- The log is `/var/log/installer.log` on the ISO, readable by `root` only: each step,
  each program with its result, and its messages. What the script of disko prints is not
  in it, because it shows the recovery keys, nor is the password.
- A finished installation copies it to `/persist/installer.log` on the machine, at 0o600,
  owned by `root` (the user decided, ADR 0011).
  - It lies at the root of the persistence slice, outside every folder impermanence
    mirrors, as `/persist/passwords` and the repository do.
  - "Keep the log" creates no folder, so a missing folder of the log fails the step. The
    root exists: `/persist` is the subvolume `@persist`, which the script of disko mounts
    at "format the disks" (`modules/disks/layout.nix`).
  - It is one file, kept for good. A machine installed from an earlier ISO keeps its log
    at `/persist/var/log/installer.log`.
- Why not under `/persist/var/log`: at every activation impermanence copies the mode of
  each folder it persists, and of their parents, onto the folder of the root it mirrors
  (`chmod --reference` in `create-directories.bash`), and sets `--mode` only on a folder
  it finds missing.
  - A folder the installer created there would need the mode impermanence would give it,
    which follows the internal order of its `allDirs` and its internal `defaultPerms`
    (ADRs 0009 and 0011).
  - A `/persist/var` at 0o700 would make `/var` 0o700 after each switch (tried with that
    script on 2026-12-18).

How it treats `host.nix`:

- None: it asks everything, the role first, then the settings of that role.
- Complete and right for this machine: it uses it and does not touch it.
- Something missing: it asks only that, and rewrites the file whole, with its license.
- Valid but wrong for this machine, which evaluation cannot see: a `/dev/disk/by-id/…`
  that does not exist here, or a disk already chosen, is asked again; a disk `type` or
  `battery` that does not match is shown with the value of the machine, and written once
  the person agrees. A wrong `type` would format a disk with the wrong settings.
- It never asks what it can tell by itself: `type` and `battery` of a new host, and the
  `stateVersion` of a new host, which is the release of the ISO. A `stateVersion`
  already there is kept: moving it is the user's choice.

How it reads the machine:

- The type of a disk, from `lsblk`: transport `nvme` is `nvme`, another rotating one is
  `hdd`, the rest is `ssd`. The stick of the ISO, mounted at `/iso`, is not listed.
- The battery: a `Battery` in `/sys/class/power_supply` whose `scope` is not `Device`, as
  the one of a mouse is.
- Always `/dev/disk/by-id/…`, never `/dev/sdX`, whose order changes between boots, and
  the link to the whole disk. Of its links it takes first `nvme-eui.…`, `nvme-uuid.…` or
  `wwn-…`: they name one disk without its model and serial, and `host.nix` is public. It
  never takes `nvme-nvme.…`, which the kernel builds from the serial for a disk without
  an identifier (`wwid_show` in `drivers/nvme/host/sysfs.c` of Linux 6.18). A disk with
  only names that tell its serial is marked so in the list.
- The path of a disk matters only when disko formats: the installed system finds its
  disks by partition label.

The installer is optional, as in NixOS. Without it: write `host.nix`, run nixos-facter
through the filter (`claude_docs/code/hosts.md`), load the layout of the keyboard and
write the hash of the password by hand. Same files, same checks.

## Open points

- The refusals of the room on the disk and of a damaged USB stick have unit tests only:
  `test:iso` passes through both checks, never fails them.
- Not tested: a real machine, a real USB stick. If the screen stays black, the menu has
  "Options", then "No modesetting" (line 87 of `iso-image.nix`).
- Two machines stop at the build, before any disk is touched, on the pinned nixpkgs of
  2026-12-18: a guest of VirtualBox, whose drivers are built from source, and the laptop
  that nixpkgs lists for its camera (`8086:9A19:17AA:508B` in
  `nixos/modules/hardware/facter/camera/ipu6-devices.json`). They need a network and a
  build by hand.
- Privacy: a disk with no `nvme-eui.…`, `nvme-uuid.…` or `wwn-…` link has only names
  with its serial, which `host.nix` would publish. The list of the disks says so; what to
  write then is not decided.
- The `mkForce` of `services.getty.helpLine` has nothing to override on the pinned
  nixpkgs: `getty.nix` sets its own line only when the documentation is on, and the
  minimal profile turns it off (evaluated on 2026-12-18: the program is the only
  definition). It is no longer the point (principle 6).
- "Write the password" creates its folder with `os.MkdirAll`, so it would create a
  missing `/persist` on `@root` without a word, and the log would follow it there, lost
  at the first boot. Disko mounts `/persist` before it. Not fixed: outside the fix of the
  log.
- A failure after "install the system" names only its step, its error and where the log
  is (`cmd/installer/main.go`). It does not say that the system is installed, so a person
  may run the installer again and erase the disks again. Not fixed: outside the fix of
  the folder of the log, since it is a change to every late step of the program.
- The `//nolint:gosec` of the `os.WriteFile` of `keepLog`, there for G703, hides G306
  too (a mutant tried with golangci-lint 2.15.0 and 2.16.0 on 2026-12-18). The mode of
  the log is held by `TestInstallLeavesThePasswordAndTheRepository` instead, which
  expects 0o600 as written, not `logFile`.
- No test holds "keep the log" before "say what comes next": with the two swapped, the
  unit tests pass, and a log that failed to be written is said to be kept (tried on
  2026-12-19). `TestInstallCreatesNoFolderForTheLog` would see it if it also refused that
  line of the message. Not done (the user decided): today's order is right, and the harm
  of a swap is a wrong line before the error.
- The last message gives the path of the log, not that only `root` reads it: a person who
  opens it without `sudo` is refused.
