<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# installer

- Budget: 2300 words (the user decided, 2026-12-19)

The ISO that installs every host without a network (`installer/iso/`), the Go program it
runs (`installer/program/`), and the test that installs from it (`installer/vm-test/`).
It erases disks, so it is a critical part (`claude_docs/overview.md`).

## Files of the ISO

| File | What it holds |
| --- | --- |
| `default.nix` | the list of the modules of the ISO, by hand |
| `hardware.nix` | the drivers and the firmware |
| `image.nix` | the format of the image |
| `network.nix` | the cable, with DHCP, and the firewall |
| `nix.nix` | Nix with flakes and no registry, and Git |
| `offline.nix` | what a host needs to be built without a network |
| `program.nix` | the installer, and what it must know of the repo, in `/etc/installer.json` |
| `recovery.nix` | what opens the disks of a machine that does not start |
| `reference.nix` | the machine whose system is in the ISO; not a module of the ISO |
| `reference.json` | its hardware, read as the `facter.json` of a host |
| `session.nix` | `root`, logged in without a password |
| `squashfs.nix` | the workaround for the program that compresses the ISO |
| `tests.nix` | its unit tests |

## The ISO

- One ISO holds the system of a reference machine whole, and installs every host, new or
  not, without a network (the user decided). It installs the version it holds; `nh os
  switch` then updates the machine (`claude_docs/topics/release.md`).
- Rejected: an ISO that downloads the system, which needs a network and could give
  another system from another commit (the user decided); two ISOs, a small one with a
  network and one with everything (the user decided).
- Rejected too: a copy of each host, since a new host would not install; `image.repart`,
  which does not build on Ubuntu; `zstd`, too large for 2 GiB.
- `task iso:build` builds it and prints its path. It reads the flake through
  `git+file://`, because the ISO holds the whole repo: an untracked file is left out.
- A file of a GitHub release must be under 2 GiB, hence `xz` with a dictionary of the
  whole block and the x86 filter, and only some firmware.
- `reference.nix` is a workstation with the three makers of graphics cards, both makers of
  processors, a fingerprint reader, two disks and hibernation, so a real host differs in
  a few small files, built without a network.
- One reference, not two with and without hibernation, each with its own initrd;
  `zram-generator` is listed for the host without a swap file.
- `reference.json` is a file of the repo and not a `builtins.toFile`: `flake:check` runs
  with `--no-build`, so a file made while evaluating cannot be read.
- `offline.nix` puts in the ISO the system and the format script of the reference, the
  source of every flake input, and the build tools no system holds, listed by hand:
  `task test:iso` names a missing one.
- `substitute = true` with no substituter: `nixos-install` copies the system from the
  store of the ISO as a substituter, and without it builds everything again (pinned
  source, `nixos-install.sh`).
- No Wi-Fi (the user decided): the installation needs no network. The cable gets DHCP
  through networkd, behind nftables; `root` has an empty password, and no service lets
  anyone in from the network.
- `hardware.enableAllHardware` brings the drivers of every disk and all the firmware,
  which `mkForce false` takes back: the ISO keeps only that of the AMD and Intel graphics
  cards and of the Realtek network cards.
- nixos-facter reports only a card whose driver starts, hence that firmware; NVIDIA's is
  large, and NixOS drops `nouveau` from the report.
- Workaround (principle 8): `system.build.image` is the ISO of NixOS rebuilt with
  `usbBootable`, under a `mkForce`: `makeUsbBootable` needs `makeBiosBootable`, whose
  Perl the perlless profile refuses (pinned source, `iso-image.nix`).
- Without it the image has no partition table, and a real firmware may not start it. A
  unit test checks it; it goes when `makeUsbBootable` works alone.
- Workaround (principle 8): `mksquashfs` 4.7.5 fails by chance on files that are the
  same, 1 ISO in 5 in CI; `squashfs.nix` adds the two fixes of its author (trial).
- It is an overlay for the ISO only, since `make-iso9660-image.nix` ignores an `override`.
  It stops by itself with 4.7.6; a unit test checks the fixes, and `../README.md` says
  when to delete it.
- Rejected: `-no-duplicates`, which grows the ISO by up to 70 MiB; `-mem` and
  `-processors`, which only make the fault rarer.
- `services.lvm` stays on: its package holds the rules `cryptsetup` waits for, and
  without them the format of the disks never ends (trial).

## The test of the ISO

- `installer/vm-test/` is `task test:iso`: the real ISO, from a virtual USB stick, in a
  machine with 4 GiB of RAM, no network card, an NVMe disk and a rotating disk.
- It refuses wrong answers, stops before the erase on `no`, builds the hosts of
  `hosts.nix`, is interrupted while it copies the system, installs again on the same
  disks, and checks the installed system.
- Before the reboot, `root` checks the key: 0o400 in 0o700, its public half the `key.pub`
  of `monad.host.recipient`.
- The checks run as the person, so one that cannot read a path must fail: `bound` compares
  the two folders with `-ef`, since two `stat` compared as text were equal when both
  failed (trial).
- `hosts.nix` exists because the machine of the test has only a virtual card: AMD,
  Intel, a laptop with Intel and NVIDIA, and an old NVIDIA without AES.
- It needs KVM, 6 GiB of RAM and about 15 GiB of disk, so it runs in CI only, in about 27
  minutes with `release:build` (`claude_docs/code/tests.md`).

## The program

- One program in Go, with no library but the standard one, built in the ISO (the user
  decided). It builds the system and the script of disko before it formats, then runs
  `nixos-install --system`.
- Rejected: `disko-install`, which downloads the whole system in the RAM before it
  formats; `nixos-anywhere`, which needs a second PC; Bash, with no types; Python, whose
  types another program checks and which needs its interpreter (the user decided).
- Rejected too: a library of menus, since questions on one line work on every screen and
  over a serial line; `nixos-install --flake`, which builds after the format.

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
| `tests.nix` | the unit tests of `schema.nix`, and of where the plan puts the log and the key |

- `installer install <host>` installs a new host or one already in the repo;
  `installer prepare <host>` stops once its two files are written and checked. A bad
  name exits 64, as wrong arguments do; any other failure exits 1.
- The questions come from the schema: an option added to a role is asked with no change
  to the installer, and a type `schema.nix` does not know fails the evaluation of the
  ISO.

What it does, in order (`internal/installation/installation.go`):

1. It copies the repo of the ISO to `/root/monad`, renamed once whole; a second run finds
   it there. `install` then drops its `key.pub`.
2. It runs nixos-facter, filters the report with `redact.nix`, rewrites `facter.json`
   whole, and shows what changed.
3. It checks `host.nix`, and rewrites it only when something is missing or does not match
   this machine.
4. It evaluates the host, before it touches a disk. `prepare` stops here: no key,
   `key.pub` kept.
5. It builds the system and the script of disko in the RAM, then checks the room on the
   main disk (`monad.disks.reservedSize`) and every file on the USB stick
   (`nix store verify`).
6. It loads the layout of the host (`console.keyMap`) with `loadkeys`: a passphrase typed
   on the US one would be refused at the first boot.
7. It shows every disk it is about to erase, and goes on only after the word `erase`.
8. It asks for the password twice; only its hash is written, in `passwords/<name>` under
   `/persist`.
9. It runs the script of disko, which asks for the passphrase of each disk and shows its
   recovery key; checks that `/persist` is mounted, writes the password, the key and the
   boot's keys, runs `nixos-install --system`.
10. It copies the repo to `monad.nix.repository`, gives it to the person, keeps the log,
    and prints how to tie the copy to GitHub: `git fetch`, then `git reset` to
    `monad.revision`, a commit that must be on GitHub.

- The machine key (ADR 0028), at `monad.secrets.keyFile`: `keys/` 0o700 by `os.Mkdir`,
  which fails on a missing `/persist` or an existing `keys/`; `age-keygen -pq --output`,
  never overwriting; mode 0o400; `age-keygen -y` into the copy's
  `hosts/<host>/key.pub`.
- The copy of the repo is at `/persist/monad`, on a subvolume of its own, `@monad` (the
  user decided): the home stays clean, and `@persist` is `noexec`, so the scripts of the
  repo would not run there.
- Stopped halfway, the same command starts again: `/root/monad` and `host.nix` are kept,
  and the script of disko first closes what the last attempt left open.
- The log is `/var/log/installer.log` on the ISO, readable by `root` only; it holds
  neither the password nor what the script of disko prints, the recovery keys.
- A finished installation copies it to `/persist/installer.log` on the machine, at 0o600,
  owned by `root` (the user decided, ADR 0011).
- It lies at the root of the persistence slice: impermanence copies the mode of each
  folder it persists, and of its parents, onto the root, so a `/persist/var` at 0o700
  would make `/var` 0o700 (trial; ADRs 0009 and 0011).
- "Keep the log" creates no folder, so a missing `/persist` fails the step; a machine
  installed from an earlier ISO keeps its log at `/persist/var/log/installer.log`.

How it treats `host.nix`:

- None: it asks everything, the role first. Complete and right for this machine: it does
  not touch it. Something missing: it asks only that, and rewrites the file whole, with
  its license.
- Valid but wrong for this machine, which evaluation cannot see: a `/dev/disk/by-id/…`
  missing here, or a disk already chosen, is asked again; a `type` or `battery` that does
  not match is written once the person agrees.
- It never asks what it can tell by itself: `type`, `battery`, and the `stateVersion` of
  a new host, the release of the ISO. One already there is kept: moving it is the user's
  choice.

How it reads the machine:

- The type of a disk, from `lsblk`: transport `nvme` is `nvme`, another rotating one is
  `hdd`, the rest is `ssd`. The stick of the ISO, mounted at `/iso`, is not listed.
- The battery: a `Battery` in `/sys/class/power_supply` whose `scope` is not `Device`, as
  a mouse's is.
- Always `/dev/disk/by-id/…`, the link to the whole disk: first `nvme-eui.…`,
  `nvme-uuid.…` or `wwn-…`, which tell no serial, since `host.nix` is public; never
  `nvme-nvme.…`, built from the serial (pinned source, `drivers/nvme/host/sysfs.c`).
- The path of a disk matters only when disko formats: the installed system finds its
  disks by partition label.

The installer is optional, as in NixOS: without it, write `host.nix`, run nixos-facter
through the filter (`claude_docs/code/hosts.md`), load the layout of the keyboard and
write the hash of the password, the key and the boot's keys by hand.

## Open points

- The refusals of the room on the disk and of a damaged USB stick have unit tests only:
  `test:iso` passes through both checks, never fails them.
- Not tested: a real machine, a real USB stick. If the screen stays black, the menu has
  "Options", then "No modesetting".
- Two machines stop at the build, before any disk is touched: a guest of VirtualBox,
  whose drivers are built from source, and the laptop nixpkgs lists for its camera
  (`8086:9A19:17AA:508B`). They need a network and a build by hand.
- Privacy: a disk with no `nvme-eui.…`, `nvme-uuid.…` or `wwn-…` link has only names
  with its serial, which `host.nix` would publish. The list of the disks marks it; what
  to write then is not decided.
- The `mkForce` of `services.getty.helpLine` has nothing to override on the pinned
  nixpkgs, where the minimal profile turns the documentation off: it is no longer the
  point (principle 6).
- A failure after "install the system" names its step, its error and the log, not that
  the system is installed: a person may run the installer again and erase the disks
  again. Not fixed.
- The `//nolint:gosec` of the `os.WriteFile` of `keepLog`, there for G703, hides G306 too
  (trial); `TestInstallLeavesThePasswordAndTheRepository` holds the mode of the log
  instead, expecting 0o600 as written, not `logFile`.
- No test holds "keep the log" before "say what comes next": swapped, the unit tests
  pass (trial). Not done (the user decided): today's order is right, and the harm of a
  swap is a wrong line before the error.
- The last message gives the path of the log, not that only `root` reads it: a person who
  opens it without `sudo` is refused.
