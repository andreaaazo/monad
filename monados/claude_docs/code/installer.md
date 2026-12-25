<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# installer

- Budget: 2300 words (the user decided, 2026-12-19)

The ISO that installs every host without a network (`installer/iso/`), the Go program it
runs (`installer/program/`), the test that installs from it (`installer/vm-test/`), and the
steps (`installer/README.md`). It erases disks: a critical part
(`claude_docs/overview.md`).

## Files of the ISO

| File | What it holds |
| --- | --- |
| `default.nix` | the modules of the ISO, by hand |
| `hardware.nix` | the drivers and the firmware |
| `image.nix` | the format of the image |
| `microsoft-kek.nix` | Microsoft's KEK 2023, from sbctl's source |
| `network.nix` | the cable, with DHCP by networkd, and nftables |
| `nix.nix` | Nix with flakes and no registry, and Git |
| `offline.nix` | what a host needs to be built without a network |
| `program.nix` | the installer, and what it must know, in `/etc/installer.json` |
| `recovery.nix` | what opens the disks of a machine that does not start |
| `reference.nix` | the machine whose system is in the ISO; not a module of the ISO |
| `reference.json` | its hardware, read as the `facter.json` of a host |
| `session.nix` | `root`, logged in without a password |
| `squashfs.nix` | the workaround for the program that compresses the ISO |
| `tests.nix` | its unit tests |

## The ISO

- One ISO holds the system of a reference machine, and installs every host (the user
  decided).
- Rejected by the user: an ISO that downloads the system; a second, small one. Rejected
  too: a copy of each host; `image.repart`, not built on Ubuntu; `zstd`, too large.
- `task iso:build` reads the flake through `git+file://`: no untracked file is in the ISO.
- `xz` with a dictionary of the whole block and the x86 filter, and only some firmware,
  were for a 2 GiB release (ADR 0066); a faster one is not measured.
- `reference.nix` is a workstation with most of what a host can have.
- `zram-generator` is listed for a host without swap file.
- `reference.json` is no `builtins.toFile`: `flake:check` cannot read it unbuilt.
- `offline.nix` puts in the ISO the system and the format script of the reference, the
  source of every flake input, what makes its home, built again for each person, and the
  other build tools, by hand: `task test:iso` names only the first missing.
- What makes its home is the `inputDerivation` of each check and enabled file, which holds
  the cores of its builder: another count, another ISO (the user decided).
- `substitute = true` with no substituter: without it `nixos-install` builds everything
  again (pinned source, `nixos-install.sh`).
- No Wi-Fi (the user decided). `root` has an empty password, and no service lets the
  network in.
- `hardware.enableAllHardware` brings the drivers of every disk and all the firmware,
  which `mkForce false` takes back: the ISO keeps that of AMD and Intel graphics and
  of Realtek network cards.
- nixos-facter reports only a card whose driver starts, hence that firmware; NixOS drops
  `nouveau` from the report.
- Workaround (principle 8): `system.build.image` is the ISO of NixOS rebuilt with
  `usbBootable`, under a `mkForce`: `makeUsbBootable` needs `makeBiosBootable`, whose
  Perl the perlless profile refuses (pinned source, `iso-image.nix`), until that works.
- Workaround (principle 8): `mksquashfs` 4.7.5 fails by chance on files that are the
  same, 1 ISO in 5 in CI; `squashfs.nix`, for the ISO only, adds its author's two fixes
  (trial); `../README.md` says until when.
- Rejected: `-no-duplicates`, larger; `-mem` and `-processors`, only rarer.
- `services.lvm` stays on: its package holds the rules `cryptsetup` waits for, and
  without them the format of the disks never ends (trial).

## The test of the ISO

- `task test:iso`: the real ISO, from a virtual USB stick, in a machine with 4 GiB of RAM,
  no network card, an NVMe disk and a rotating disk.
- It refuses wrong answers, stops before the erase on `no`, builds `hosts.nix`, with the
  cards its machine lacks, is interrupted while it copies the system, installs again, and
  checks the result.
- Its firmware is as shipped, without PK and KEK 2023. It checks, Secure Boot on, the
  keys, their backup, an update and an older version; the repair with it off; the way
  back, after which the firmware refuses monadOS; `installer enroll`, which undoes it.
- Workaround (principle 8): `enosys` refuses `io_uring` to its QEMU, which can sleep past
  a finished read of any disk but virtio (QEMU #4581). Each start checks it;
  `../README.md` says until when. Rejected: `uringSupport = false`: it builds QEMU.
- Its steps pause at a prompt with no newline (`claude_docs/code/tests.md`), and type
  nothing ahead, which sudo-rs and cryptsetup drop (trial).
- Before the reboot, `root` checks the key: 0o400 in 0o700, its public half the `key.pub`
  of `monad.host.recipient`.

## The program

- One program in Go, with no library but the standard one, built in the ISO (the user
  decided).
- Rejected: `disko-install`, which fills the RAM first; `nixos-anywhere`, which needs a
  second PC; a library of menus; `nixos-install --flake`, which builds after the format;
  Bash; Python (the user decided).

| Path | What it holds |
| --- | --- |
| `cmd/installer/` | the command, and where everything is on the ISO |
| `internal/command/` | how it runs another program, and logs it |
| `internal/firmware/` | the keys that the firmware holds |
| `internal/installation/` | the steps, in order; `nix/` has the two expressions it gives to Nix |
| `internal/interview/` | what it asks, and what it can tell by itself |
| `internal/machine/` | the disks and the battery of the machine |
| `internal/schema/` | the questions, read from the ISO |
| `internal/terminal/` | how it talks to the person |
| `default.nix` | the package, `CGO_ENABLED=0`; its build runs its tests |
| `schema.nix` | the questions, from the types of `monad.host` and `monad.people` |
| `tests.nix` | the unit tests of `schema.nix` and of the plan |

- `installer install <host>` installs a new host or one in the repo;
  `installer prepare <host>` stops once its files are written and checked;
  `installer enroll <host>` adds the keys of an installed one to the firmware. A bad
  name exits 64, as wrong arguments; other failures 1.
- A new option needs no change; an unknown type fails the ISO's evaluation; a new kind goes
  into `testdata/questions.json`, whose tests are red until it is asked. `folders` of
  `program.nix` goes by the last name (a test).

What it does, in order (`internal/installation/installation.go`):

1. It copies the repo of the ISO to `/root/monad`, once whole; a second run finds it. `install` drops the host's `key.pub`, never `owner.pub`.
2. It runs nixos-facter, filters the report with `redact.nix`, rewrites `facter.json`
   whole, names each unknown field dropped, and shows the changes.
3. It checks `host.nix`, then for a workstation the `person.nix` of its `user`, and
   rewrites each only when something is missing or does not match this machine.
4. It evaluates the host. `prepare` stops here: no key, `key.pub` kept. `install` reads
   the keys of the firmware (below).
5. It builds the system and the script of disko in the RAM, then checks the room on the
   main disk (`monad.disks.reservedSize`) and every file on the USB stick
   (`nix store verify`).
6. It loads the layout of the host (`console.keyMap`) with `loadkeys`: a passphrase typed
   on the US one fails at first boot.
7. It shows every disk it will erase, and goes on only after the word `erase`.
8. It asks for the password twice; only its hash is written, in `passwords/<name>` under
   `/persist`.
9. It runs the script of disko, which asks for the passphrase of each disk and shows its
   recovery key; checks that `/persist` is mounted, writes the password, the key and the
   boot's keys, runs `nixos-install --system`.
10. It copies the repo to `monad.nix.repository`, gives it to the person, enrolls the
    boot's keys, keeps the log, and prints how to tie the copy to the host's
    repository, at `monad.revision`, then `secrets:check`, since the owner may have no key.

- The machine key (ADR 0028), at `monad.secrets.keyFile`: `age-keygen -pq`, never
  overwriting, then 0o400; `age-keygen -y` into the copy's `hosts/<host>/key.pub`.
- It sets `keys/` to 0o700: the format makes it first, 0o755, for `bulk.key`.
- The copy of the repo is at `/persist/monad`, on a subvolume of its own, `@monad` (the
  user decided): `@persist` is `noexec`, so its scripts would not run there.
- An error stops it: only the log and the last message follow a key not enrolled. Unit
  tests fail each program and question in turn, but no write to a full disk.
- It says what the disks hold and what to run (`stateError`). Installed without the whole
  repository, it names first the way that keeps the system. The script of disko first
  closes what was left open.
- The log is `/var/log/installer.log` on the ISO, readable by `root` only; it holds
  neither the password nor what the script of disko prints, the recovery keys.
- A finished installation copies it to `/persist/installer.log`, 0o600, of `root` (the user
  decided, ADR 0011).
- It lies in no folder of its own: impermanence copies the mode of a folder and its parents
  onto the root (trial; ADRs 0009 and 0011).

How it treats the firmware, on a host with the boot slice (ADRs 0025, 0046, 0052, 0061, 0062):

| Before the build | What it does |
| --- | --- |
| no `SetupMode` | nothing |
| not in Setup Mode, an empty db or dbx, or a list sbctl loses | gives the steps, if any; goes on, Secure Boot off, only on a yes |
| in Setup Mode, with "Database Key" or "Key Exchange Key" | gives the steps, and stops |
| otherwise | enrolls at the end |

- To enroll: KEK, db and dbx go to a new `backup/<number>/` beside the boot's keys, then
  `sbctl enroll-keys --append --partial` adds db, KEK and PK, with Microsoft's KEK 2023
  only beside its KEK 2011. A failure leaves Setup Mode and names `installer enroll`;
  `install` alone keeps its log.
- sbctl 0.18 refuses a list but of X.509 or SHA-256, and cuts one of external keys as it
  writes it back (trial).
- `installer enroll` opens the disk that `/etc/installer.json` names, checks the host by the
  name of its current system, skips a key of its own already there, and closes the disk at
  every exit, or says to restart: `cryptsetup` opens no disk twice (trial). The ISO first
  clears a hibernation (trial).
- `enroll` cannot load the layout of the host, which is on that disk: it says the stick's,
  `keyMap` of `installer.json`, and names `loadkeys`.
- Not in Setup Mode, with both keys of this machine, Secure Boot works beside any list.
- The steps restore the factory keys only when a former monadOS no longer starts: they
  drop later updates of db and dbx (the user decided).
- A certificate Go cannot read is not ours: the ASUS's has a negative serial (trial).
- The repair and the way back are in `installer/README.md`; unit tests hold their
  commands but `loadkeys` (ADR 0067).

How it treats `host.nix`, and the person (`claude_docs/code/people.md`):

- None: it asks everything, the role first, but the two tables, keyboards (the user
  decided) and SSH keys, left empty (a test). Complete: untouched. Something
  missing: it asks only that, and rewrites the file whole, with its license.
- Valid but wrong for this machine, which evaluation cannot see: a `/dev/disk/by-id/…`
  missing here, or a disk already chosen, is asked again; a `type` or `battery` that does
  not match is written once the person agrees.
- It never asks what it can tell: `type`, `battery`, and the `stateVersion` of
  a new host, the release of the ISO. One already there is kept.

How it reads the machine:

- The type of a disk, from `lsblk`: transport `nvme` is `nvme`, another rotating one is
  `hdd`, the rest is `ssd`. The stick of the ISO is not listed.
- The battery: a `Battery` in `/sys/class/power_supply` whose `scope` is not `Device`.
- Always `/dev/disk/by-id/…`, the link to the whole disk: first `nvme-eui.…`,
  `nvme-uuid.…` or `wwn-…`, which tell no serial, since `host.nix` is public; never
  `nvme-nvme.…`, built from the serial (pinned source).

The installer is optional: without it, write `host.nix`, run nixos-facter
through the filter (`claude_docs/code/hosts.md`), load the layout of the keyboard and
write the hash of the password, the key and the boot's keys by hand, `keys/` at 0o700.

## Open points

- The ISO lacks the tools of a file inside a derivation, as a user unit, or made from
  another one: `task test:iso` sees it.
- The refusals of a small disk and of a damaged USB stick have unit tests only.
- Not tested: a real machine or stick. For a black screen: "Options", "No modesetting".
- Two machines stop at the build, and need a network and a build by hand: a guest of
  VirtualBox, and the laptop nixpkgs lists for its camera (`8086:9A19:17AA:508B`).
- Privacy: a disk with none of those links has only names with its serial, which `host.nix`
  would publish: the list marks it; what to write is undecided.
- The `mkForce` of `services.getty.helpLine` overrides nothing.
- `nixos-install` hides an activation that fails (pinned source, `nixos-enter.sh`).
- The `//nolint:gosec` of `keepLog`, there for G703, hides G306 too (trial);
  `TestInstallLeavesThePasswordAndTheRepository` holds the mode of the log instead.
- No test holds "keep the log" before "say what comes next" (the user decided).
- The last message does not say that only `root` reads the log.
- Ctrl+C at a passphrase kills cryptsetup before it turns the echo on again (trial).
