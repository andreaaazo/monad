<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# installer

- Budget: 2300 words (the user decided, 2026-12-19)

The ISO that installs every host offline (`installer/iso/`), its Go program
(`installer/program/`), the steps (`installer/README.md`; `claude_docs/code/installer/steps.md`) and its test (`installer/vm-test/`):
`claude_docs/code/installer/vm-test.md`. For a cloud server: `claude_docs/code/installer/memory.md`.

## Files of the ISO

| File | What it holds |
| --- | --- |
| `closure.nix` | what builds a system offline |
| `default.nix` | its modules |
| `hardware.nix` | drivers, firmware and md |
| `image.nix` | the image's format |
| `microsoft-kek.nix` | Microsoft's KEK 2023, from sbctl's source |
| `network.nix` | the cable, DHCP by networkd, nftables |
| `nix.nix` | Nix with flakes and no registry |
| `offline.nix` | the references, by `closure.nix` |
| `choices{,-test}.nix` | what the machines of each person chose |
| `people{,-test}.nix` | stops on a wrong person |
| `data.nix` | what of the owner's folder is in it; one with no lock is refused |
| `program.nix` | the installer, `/etc/installer.json`, what it must know, `/etc/installer.md`, the steps |
| `recovery.nix` | what opens the disks of a machine that does not start |
| `reference.nix` | the machine whose system it holds |
| `repository.nix`, `repository-test.nix` | its copy of the repo |
| `server.nix` | the same, a server with every array |
| `reference.json` | their hardware, read as the `facter.json` of a host |
| `session.nix` | `root`, logged in |
| `squashfs.nix` | the workaround for `mksquashfs` |
| `syslinux.nix`, `grub.nix` | no Perl; no i386 GRUB |
| `tests.nix` | unit tests, with `installer.json`'s names |

## The ISO

- One ISO, with the systems of two references, a workstation and a server with most of what
  a host can have, installs all (the user decided).
- Rejected by the user: an ISO that downloads the system; a second, small one. Also
  rejected: a copy per host; `image.repart`, not built on Ubuntu.
- It holds the people of its owner's folder, what their machines chose (ADR 0237), `iso-<host>` that host too, with the secrets it names (ADR 0196), and the code apart, read by
  `--override-input monad`, at its commit. The references have that commit too: the ISO cannot build another
  `nixos-version`, for lack of `installShellFiles` (trial).
- No untracked file of the code is in it, nor the folders that leave the archives (`claude_docs/code/flake.md`). Past
  64 MiB of repo no ISO builds and `test:unit` is red, naming the largest folders (ADR 0159).
- `zstd` 6: 2.4 GiB. Of 621 MiB (measured, no benchmark): 11% more to read than `xz`, 0.8 s
  of CPU to open, not 7, 1/63 to write. nixpkgs' 19 saves 5%, for 23 times the CPU.
- `reference.json` is no `builtins.toFile`: `flake:check` cannot read it unbuilt.
- The ISO holds the system of each reference, without its initrd, 104 MiB, which each host builds, its
  format script, the source of every flake input, what makes its home, and the build tools, by hand:
  `task test:iso` names only the first missing. No compiler: `claude_docs/code/modules/disks/format.md`.
- What makes its home and `system.path` is the `inputDerivation` of each, which holds
  its builder's cores: another count, another ISO (the user decided).
- `substitute = true`, or `nixos-install` rebuilds all (`nixos-install.sh`); no substituter, by
  `mkForce`: nixpkgs adds one.
- No Wi-Fi (the user decided). `root` has an empty password; no service lets the network in.
- `hardware.enableAllHardware` brings every disk's drivers. The firmware is a PC's, 403 MiB: a card
  that needs one shows its disks.
- `boot.swraid` brings md's rules, without which a server's format stops at its first array;
  `AUTO -all` starts none it finds, and bcache is off: an old set would hold its disks.
- nixos-facter reports only cards whose driver starts; NixOS drops `nouveau`.
- It starts by UEFI and BIOS (isolinux). Workarounds: `iso-image.nix` puts in the system `syslinux`, whose
  `bin/` needs Perl, refused (`syslinux.nix`; `../README.md` says until when), and i386's GRUB, uncalled
  (`grub.nix`; a unit test says until when).
- Workaround: `mksquashfs` 4.7.5 fails by chance on equal files, 1 ISO
  in 5 in CI; `squashfs.nix`, for our two images, adds its author's fixes
  (trial). Rejected: `-no-duplicates`, larger; `-mem`
  and `-processors`, rarer.
- `services.lvm` stays: without its rules `cryptsetup` waits forever (trial).

## The test of the ISO

- `task test:iso`: the real ISO, from a virtual USB stick, with 4 GiB of RAM,
  no network card, an NVMe and a rotating disk. By BIOS first: `claude_docs/code/installer/vm-test/bios.md`; last a
  server: `claude_docs/code/installer/vm-test/least.md`.
- It refuses wrong answers, stops before the erase on `no`, finds no compiler in its store, builds `hosts.nix`, with cards its
  machine lacks, is interrupted while copying the system, installs again, checks the result.
- Its firmware, as shipped, lacks PK and KEK 2023. It checks, Secure Boot on, the
  keys, their backup, an update and an older version; the repair with it off; the way
  back, after which the firmware refuses monadOS; `installer enroll`, which undoes it.
- Workaround: `enosys` refuses `io_uring` to its QEMU, which can sleep past
  a finished read of any disk but virtio (QEMU #4581). Each start checks it;
  `../README.md` says until when. Rejected: `uringSupport = false`: it builds QEMU.
- It never types ahead: sudo-rs and cryptsetup drop it (`claude_docs/code/tests/vm.md`).
- `installer-workstation`, in `test:slice`, before the merge: the ISO's modules, no
  image, the real program, a host with nothing to ask. Cut before GRUB, nothing starts;
  right after, the system does, folder and store whole. `copied.nix` leaves
  out the slices' tests but Go's.
- Before the reboot, `root` checks the key: 0o400 in 0o700, its public half the `key.pub`
  of `monad.host.recipient`.

## The program

- One program in Go, the standard library alone, built in the ISO (the user decided).
- Rejected: `disko-install`, filling the RAM first; `nixos-anywhere` (ADR 0163); a library of
  menus; `nixos-install --flake`, which builds after the format; Bash; Python (the user decided).

| Path | What it holds |
| --- | --- |
| `cmd/installer/` | the command, and the ISO's paths |
| `cmd/cloud/`, `cmd/cloud-server/`, `internal/remote/` | a cloud server |
| `cmd/questions/` | the interview, for `answers.py`; not on the ISO |
| `internal/command/` | how it runs and logs another program; Ctrl+C spares what nothing cancels: each close, the echo |
| `internal/firmware/` | the keys the firmware holds |
| `internal/installation/` | the steps; `nix/`, two expressions |
| `internal/interview/` | what it asks and tells |
| `internal/layout/` | what each disk of a server holds |
| `internal/machine/` | the disks and parts of the machine |
| `internal/schema/` | the questions, read from the ISO |
| `internal/terminal/` | how it talks |
| `default.nix` | the package of one `command`, and its `age`; `test-installer` tests it all |
| `cloud.nix`, `cloud-server.nix` | their packages |
| `questions.nix` | what ISO and `cloud` ask, by `schema.nix`, from the types of `monad.host` and `monad.people`; the report's filter |
| `tests.nix` | tests of `schema.nix`, the plan, `write.nix`; `typedTwice`: what Go and `boot` or `disks` both type |

- `installer install <host>` takes a new host or one in the repo; `prepare` stops once its
  files are checked; `enroll` adds the keys of an installed one to the firmware; `open` reads a server,
  `repair` writes a new version on it.
  A bad name, or wrong arguments, exit 64; other failures 1.
- `schema.nix` leaves the role `cloud` out of the ISO, by `elsewhere`.
- A new option needs its answer in `steps.py` and `answers.py`; an unknown type stops the
  evaluation; a new kind goes into `testdata/questions.json`, red until it is asked. `folders` of `questions.nix`
  goes by last name.

What it does (`internal/installation/installation.go`); for a server, also
`claude_docs/code/installer/program/internal/installation.md`.

1. It copies the ISO's folder to `/root/monad`, once; `cloud`, in the current one. It refuses a `host.nix` unreadable, with
   `placeholder` or a person with it (ADR 0079), or the role `cloud`. `install` drops the host's
   `key.pub`, never `owner.pub`.
2. It runs nixos-facter, filters the report with the `redact.nix` in `installer.json`, rewrites `facter.json`, names each field dropped and each change.
3. It completes `host.nix`, then for a workstation the `person.nix` of its `user`.
4. It evaluates the host. `prepare` stops here: no key, `key.pub` kept. `install` reads
   the keys of the firmware, then what the disks share (`installation/shared.md`).
5. It builds the system and disko's script in RAM, then checks the room on the
   main disk (`monad.disks.reservedSize`) and every file on the USB stick (`nix store
   verify`): damaged only by its words.
6. It loads the host's layout (`console.keyMap`) with `loadkeys`: a passphrase typed
   on the US one fails at first boot.
7. It asks for the password twice, and stops unless its hash is whole yescrypt;
   only that is written, `/persist/passwords/<name>`. Then a workstation's passphrase:
   `installation/passphrase.md`.
8. It reads the disks again, shows each it erases, and goes on only after `erase`.
9. It runs disko's script, which shows each disk's recovery key; checks that `/persist` is mounted, writes the password, the key and the
   boot's keys, copies the folder to `monad.nix.repository` and gives it to the person.
10. `nixos-install --system` writes the start last: cut before, nothing starts, and the
    same command begins again (ADR 0130).
11. It reads each start back, the cache dropped: every file outside `EFI/` by its
    signature, GRUB by the seal's hash: `sbctl verify` exits 0 on an unsigned file.
12. It enrolls the boot's keys, keeps the log, and says where the folder is and how to update.

- The machine key (ADR 0028), at `monad.secrets.keyFile`: `age-keygen -pq`, never
  overwriting, then 0o400; `age-keygen -y` into the copy's `hosts/<host>/key.pub`.
- It sets `keys/` to 0o700: the format makes it 0o755.
- The folder is `/persist/monad`, on its own subvolume, `@monad` (the user decided).
- An error stops it: only log and last words follow a key not enrolled.
- It says what the disks hold and what to run (`stateError`). Disko's script first closes what
  was left open.
- The log is `/var/log/installer.log` on the ISO, for `root` only, without the password, the passphrase and the recovery keys.
- A finished installation copies it to `/persist/installer.log`, 0o600, of `root`, in no folder, whose mode impermanence copies onto the root (ADR 0011).

How it treats the firmware, on a host with the boot slice (ADRs 0025, 0046, 0052, 0061, 0062):

| Before the build | What it does |
| --- | --- |
| no `SetupMode` | nothing; by BIOS, `installation/bios.md` |
| not in Setup Mode, an empty db or dbx, or a list sbctl loses | gives the steps, if any; goes on, Secure Boot off, only on a yes |
| in Setup Mode, with "Database Key" or "Key Exchange Key" | gives the steps, and stops |
| otherwise | enrolls at the end |

- To enroll: KEK, db and dbx go to a new `backup/<number>/` beside the boot's keys, then
  `sbctl enroll-keys --append --partial` adds db, KEK and PK, with Microsoft's KEK 2023
  only beside its KEK 2011. A failure leaves Setup Mode and names `installer enroll`;
  `install` alone keeps its log.
- sbctl 0.18 refuses a list but of X.509 or SHA-256, and cuts one of external keys as it
  writes it back (trial).
- `installer enroll` finds the disk by its label, asks which when two have it (ADR 0134),
  checks the host by its current system, skips its own keys already there, and closes the disk
  at every exit, or
  says to restart: `cryptsetup` opens no disk twice (trial). The ISO first clears a
  hibernation (trial).
- `enroll` cannot load the host's layout, on that disk: it says the stick's
  (`keyMap`), and names `loadkeys`.
- Outside Setup Mode, with both keys of this machine, Secure Boot works beside any list.
- The steps restore the factory keys only when a former monadOS no longer starts: they
  drop later updates of db and dbx (the user decided); or after an intruder (`repair.md`).
- A certificate Go cannot read is not ours: the ASUS's has a negative serial (trial).
- The repair and the way back are in `installer/README.md`; unit tests hold their commands
  but `loadkeys` (ADR 0067).

How it treats `host.nix`, and the person (`claude_docs/code/people.md`):

- None: it asks everything, the role first, but the two tables, keyboards (the user
  decided) and SSH keys, left empty (a test). Complete: untouched. Something
  missing: it asks only that, and rewrites the file whole, with its license.
- Valid but wrong here: a name of no disk, or of one already chosen, is asked again; a
  `type` or `battery` that does not match is written once the person agrees.
- It never asks `battery`, the `stateVersion` of a new host, the release of the ISO, or a `type`
  that Linux is sure of; one already there is kept.

Under `claude_docs/code/installer/program/internal/`: `machine.md`, its facts;
`interview.md`, what it asks; `remote.md`; `installation/`, `draft.md` each write.

Without the installer, write `host.nix`, run nixos-facter through the filter
(`claude_docs/code/hosts.md`), load the layout, write the passphrase, the hash of the password, the key
and the boot's keys, `keys/` at 0o700.

## Open points

- The ISO lacks the tools of a file inside a derivation, as a user unit, or made from another:
  `task test:iso` sees it.
- Unit tests only: a small disk, a damaged stick.
- `nixos-install` failing once the start is written: the screen says "is not installed".
- Untested: a real machine. Black screen: "Options", "No modesetting".
- Guests of VirtualBox, Hyper-V, Parallels build what it lacks, compiler first (dry run). The
  camera `8086:9A19:17AA:508B`: unfree, not evaluated.
- `nixos-install` hides an activation that fails (`nixos-enter.sh`).
- No test holds "keep the log" before "say what comes next" (the user decided).
- Ctrl+C at a passphrase kills cryptsetup before it turns the echo on again (trial).
