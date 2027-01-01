<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

> [!IMPORTANT]
> **Priority: move Renovate to its own mise locking, then delete this note.**
>
> Renovate does not install uv before `mise lock` yet, so it cannot lock the
> PyPI tools of `tools/checks`, and `.github/renovate.json` locks every module
> with its own `postUpgradeTasks` instead. The fix is
> [renovatebot/renovate#47884](https://github.com/renovatebot/renovate/pull/47884),
> with our merge of `main` in
> [gologames/renovate#3](https://github.com/gologames/renovate/pull/3).
> Check it until it is merged and released, then:
>
> 1. Wait for the Renovate workflow pull request to bring that release to
>    `renovate-image` in `.github/workflows/renovate.yml`, 7 days after it
>    ships.
> 2. In `.github/renovate.json`, remove the rule for `tools/*/mise.toml` with
>    the `postUpgradeTasks`: updates then run Renovate's own `mise lock` of the
>    tools that changed. In the same change, delete
>    `tools/maps/templates/relock.tmpl`, but what it says of
>    `monados/flake.lock`, and every mention of the relock in
>    `tools/maps/` and `CONTRIBUTING.md`.
> 3. Turn lock file maintenance back on for every manager: set the top-level
>    `lockFileMaintenance.enabled` to `true` and drop the override under `nix`,
>    so one pull request, twice a day, runs `mise lock --bump` and
>    `nix flake update`.
> 4. In `.github/workflows/renovate.yml`, leave only `monados/scripts/update` in
>    `RENOVATE_ALLOWED_COMMANDS`.
> 5. Update the descriptions of the Renovate rules that mention these steps.
> 6. Check that an update and a lock file maintenance pull request lock the
>    PyPI tools and merge on their own, then delete this note.

> [!IMPORTANT]
> **Priority: move monados to the userborn fix of impermanence, then delete
> this note.**
>
> impermanence creates the directories that survive a reboot at activation,
> in the initrd, and gives them their owner with `chown` by name. userborn
> creates the accounts later, so each `chown` fails on the first boot and on
> the screen of an installation, and
> `monados/modules/persistence/folders.nix` makes the folders first. The fix
> is
> [nix-community/impermanence#334](https://github.com/nix-community/impermanence/pull/334),
> which creates the directories in a service after userborn, with
> [nix-community/impermanence#333](https://github.com/nix-community/impermanence/pull/333),
> which sets the owner and the mode of directories that already exist.
> Check them until both are merged, then:
>
> 1. Wait for the lock file maintenance pull request to bring the merge to
>    `monados/flake.lock`, or run `task update -- impermanence` in `monados/`.
>    It is red, for a `createPersistentStorageDirs` with no text, until step
>    2 is on its branch.
> 2. Delete `monados/modules/persistence/folders.nix`, and its import in
>    `default.nix` next to it. The folders of a home stay as they are:
>    impermanence does not make them.
> 3. impermanence then sets the owner and the mode of every listed directory
>    at every boot, `root` and `0755` unless others are given: if a directory
>    needs others, such as `/var/lib/chrony`, make
>    `monad.persistence.directories` accept them.
> 4. Delete this note.

> [!IMPORTANT]
> **Priority: move monados to a filter of nixos-facter, then delete this
> note.**
>
> nixos-facter writes serial numbers, disk labels and other names of the
> machine into its report, and this repository is public. It has no option to
> leave them out, so `monados/contracts/host/redact.nix` removes them, and the
> host contract refuses a report that still has them. The maintainers would
> accept such an option
> ([nix-community/nixos-facter#255](https://github.com/nix-community/nixos-facter/issues/255)),
> and filtering is requested in
> [nix-community/nixos-facter#642](https://github.com/nix-community/nixos-facter/issues/642).
> Check them until a release has it, then:
>
> 1. Wait for the lock file maintenance pull request to bring that release to
>    `monados/flake.lock`, or run `task update -- nixpkgs` in `monados/`.
> 2. Pass the option to nixos-facter wherever monados runs it, the installer
>    included, and stop filtering its report there.
> 3. Write the report of a host with the option and run `task check`: the
>    contract must accept it. If it does not, the option leaves something out:
>    keep filtering.
> 4. Keep `redact.nix` as the check of the contract, so a report written
>    without the option never enters the repository.
> 5. Delete this note.

> [!IMPORTANT]
> **Priority: move monados back to the squashfs-tools of nixpkgs, then delete
> this note.**
>
> `mksquashfs` 4.7.5 compresses the ISO of monados and fails by chance, with
> `xz uncompress failed with error code 9`: it compares two files before one
> of them is ready. The author fixed it in
> [plougher/squashfs-tools#361](https://github.com/plougher/squashfs-tools/issues/361)
> and
> [plougher/squashfs-tools#362](https://github.com/plougher/squashfs-tools/issues/362),
> which are in no release yet, so `monados/installer/iso/squashfs.nix` adds the
> two fixes. It stops doing it by itself with 4.7.6. Check
> [the package of nixpkgs](https://github.com/NixOS/nixpkgs/blob/nixos-unstable/pkgs/by-name/sq/squashfs-tools/package.nix)
> until it has them, then:
>
> 1. Wait for the lock file maintenance pull request to bring that package to
>    `monados/flake.lock`, or run `task update -- nixpkgs` in `monados/`.
> 2. Delete `monados/installer/iso/squashfs.nix`, its import in `default.nix`
>    next to it and in `monados/installer/memory/default.nix`, and its test in
>    `tests.nix`.
> 3. Check that the ISO job of the monadOS workflow is green.
> 4. Delete this note.

> [!IMPORTANT]
> **Priority: move the ISO of monados back to the syslinux of nixpkgs, then
> delete this note.**
>
> syslinux starts the ISO on a PC with BIOS. nixpkgs also puts its programs in
> the system of the ISO, and they need Perl, which monados refuses. So
> `monados/installer/iso/syslinux.nix` keeps only the files that BIOS loads.
> Check
> [the module of the ISO](https://github.com/NixOS/nixpkgs/blob/nixos-unstable/nixos/modules/installer/cd-dvd/iso-image.nix)
> until its `environment.systemPackages` no longer holds `pkgs.syslinux`, then:
>
> 1. Wait for the lock file maintenance pull request to bring that module to
>    `monados/flake.lock`, or run `task update -- nixpkgs` in `monados/`.
> 2. Delete `monados/installer/iso/syslinux.nix`, its import in `default.nix`
>    next to it, `testKeepsOfSyslinuxOnlyWhatBiosLoads` in `tests.nix`, and what
>    `monados/installer/vm-test/node.nix` says of both.
> 3. Check that the ISO job of the monadOS workflow is green.
> 4. Delete this note.

> [!IMPORTANT]
> **Priority: move the memory benchmark of monados to a timeout of the NixOS
> test driver, then delete this note.**
>
> The NixOS test driver waits for the answer of each command with no timeout
> on the host: the timeout of a command runs inside the virtual machine, so
> when the kernel kills the shell of the driver there, the test waits for its
> global timeout, 20 minutes, and says only `timeout reached`.
> `monados/modules/memory/benchmark/measures.py` sets a timeout of 5 minutes on
> the socket of that shell, so a command with no answer fails after 5 minutes,
> and its trace names the line of the script that sent it. The report is
> [NixOS/nixpkgs#604564](https://github.com/NixOS/nixpkgs/issues/604564).
> Check it until a fix is merged, then:
>
> 1. Wait for the lock file maintenance pull request to bring the fix to
>    `monados/flake.lock`, or run `task update -- nixpkgs` in `monados/`.
> 2. Remove `bound_the_shell` and `SHELL_TIMEOUT` from `measures.py`.
> 3. Check that the Benchmark (memory) job of the monadOS workflow is green.
> 4. Delete this note.

> [!IMPORTANT]
> **Priority: turn off the idle NVIDIA card of RTX 20 and Quadro RTX
> notebooks too, then delete this note.**
>
> The NVIDIA driver can fail to wake the card of a notebook with a TU102,
> TU104 or TU106 chip, the RTX 20 and Quadro RTX ones, after it cut its
> power: it allocates a channel as if it held a lock that this path does not
> take. So `monados/modules/graphics/report.nix` leaves those on, and turns
> the idle card off only from `0x1F80`, the GTX 16, MX450, MX550 and T series.
> The report is
> [NVIDIA/open-gpu-kernel-modules#1677](https://github.com/NVIDIA/open-gpu-kernel-modules/issues/1677),
> and the proposed fix is
> [NVIDIA/open-gpu-kernel-modules#1501](https://github.com/NVIDIA/open-gpu-kernel-modules/pull/1501).
> NVIDIA rarely merges a pull request there, and may ship its own fix in a
> release. Check them until a release of the driver has one, then:
>
> 1. Wait for the lock file maintenance pull request to bring that release to
>    `monados/flake.lock`, or run `task update -- nixpkgs` in `monados/`.
> 2. Check the fix at the tag of that release: in
>    `src/nvidia/src/kernel/gpu/gr/arch/turing/kgraphics_tu102.c`,
>    `kgraphicsCreateBug4208224Channel_TU102` checks who holds the API lock
>    before it allocates, as with `rmapiLockIsOwner`.
> 3. In `report.nix`, remove `firstTu117` and the bound that reads it. In
>    `tests.nix` next to it, the first card that turns off becomes `0x1E02`,
>    and `0x1F7F` leaves the cards that stay on, whose count drops by one.
> 4. Name the RTX 20 and the Quadro RTX in the description of `battery` in
>    `options.nix`, and run `task docs`.
> 5. On the first notebook with one, after the card wakes, check that
>    `journalctl --dmesg --boot --grep=NVRM` names no `gpu_suspend.c`.
> 6. Delete this note.

> [!IMPORTANT]
> **Priority: give `io_uring` back to the QEMU of the ISO test of monados, then
> delete this note.**
>
> Since version 10.2 the main loop of QEMU waits with `io_uring`, and can sleep
> on after a read is done, from any disk that is not virtio: USB, NVMe or SATA.
> The firmware of the virtual machine then gives up on the USB stick and starts
> the disk, and the ISO job of the monadOS workflow fails by chance. So
> `monados/installer/vm-test/emulator.nix` starts QEMU through `enosys`, which
> refuses it `io_uring`, and `machines.py` next to it checks that at each start.
> The report is
> [qemu-project/qemu#4581](https://gitlab.com/qemu-project/qemu/-/work_items/4581),
> and the proposed fix is
> [this patch](https://lists.nongnu.org/archive/html/qemu-devel/2026-12/msg03171.html).
> Check them until a release of QEMU has a fix, then:
>
> 1. Wait for the lock file maintenance pull request to bring that release to
>    `monados/flake.lock`, or run `task update -- nixpkgs` in `monados/`.
> 2. Check that the tag of that release holds the commit that closes the
>    report. If it is this patch, `aio_poll` in `util/aio-posix.c` calls
>    `gsource_prepare` before it returns. One green run does not show the fix.
> 3. Delete `emulator.nix`, and give `machines.nix` and `least.nix`, which
>    read it, the path of QEMU alone. In `machines.py`, remove the functions
>    `refuse_io_uring` and `start`, and start each machine with its own
>    `start`. In `least.py`, remove what calls `refuse_io_uring`.
> 4. Check that the ISO job of the monadOS workflow is green.
> 5. Delete this note.

> [!IMPORTANT]
> **Priority: let Nix put its builds on the disk before it counts them, then
> delete this note.**
>
> Nix registers a path that it built before the files of that path are on the
> disk. A power cut during an update then leaves paths that Nix counts as valid
> and that are gone or empty, and the next update takes them as they are. The
> setting `fsync-store-paths` covers only what is copied or downloaded: so in
> 2.35.6, the version of monados, in 2.36.1 and on `master` on 2026-12-31. So
> `monados/modules/nix/leftovers.nix` makes a server delete, at the first start
> after a power cut, all that no version of the system uses. A search on
> 2026-12-31 found no issue about the builds alone. The one about every path is
> [NixOS/nix#1218](https://github.com/NixOS/nix/issues/1218), still open, and
> in [NixOS/nix#7126](https://github.com/NixOS/nix/pull/7126), which added the
> setting, a maintainer asks for the builds too. Check them until a release of
> Nix covers the builds, then:
>
> 1. Wait for the lock file maintenance pull request to bring that release to
>    `monados/flake.lock`, or run `task update -- nixpkgs` in `monados/`.
> 2. Check at the tag of that release that the builds are covered: in 2.36.1,
>    `registerOutputs` of `src/libstore/build/derivation-builder-impl.cc` calls
>    `registerValidPaths` with no `recursiveSync` before it.
> 3. On a server, time an update to a new nixpkgs as it is, then again with
>    `nix.settings.fsync-store-paths = true` in its version from before. If it
>    takes over a quarter longer, stop here: keep `leftovers.nix`, and write
>    the times in this note.
> 4. In `monados/modules/nix/`, delete `leftovers.nix`, its import in
>    `default.nix`, and the four tests in `tests.nix` whose names say leftovers
>    or a version that is not whole. In `cleanup.nix`, remove what waits for it,
>    and give the command of a server the new option. In `options.nix`, put an
>    option that turns on `fsync-store-paths` in place of `leftovers`, and set
>    it in `monados/roles/base.nix`. Take `nix-leftovers.service` out of
>    `monados/roles/tests.nix`, its rule out of `monados/tests/nodes.nix` and
>    `nodes-test.nix` next to it, and `nix.leftovers` out of
>    `monados/modules/boot/vm-test/wide.nix`.
> 5. In `monados/core/vm-test/steps.py`, remove `lose_the_data`,
>    `break_a_version`, `mend_a_version` and, from `cut_an_update`, the checks `cleanup` and
>    `counted-and-not-there`; do the same in `test_steps.py` next to it.
>    `built-again` then shows that a cut leaves no path counted and gone.
> 6. In `monados/README.md`, remove the rows "The first command that uses Nix on
>    the server says nothing for a while" and "The greeting names
>    `nix-leftovers.service`", and the section "A Version That Is Not Whole".
>    Run `task docs` in `monados/`.
> 7. Check that the VM (hosts) jobs of the CI workflow are green.
> 8. Once each server runs that version, type `sudo rm /nix/var/nix/flushed` on
>    it, then delete this note.

> [!IMPORTANT]
> **Priority: move monados back to the BlueZ of nixpkgs, then delete this
> note.**
>
> The BlueZ of nixpkgs, 5.87, lacks fixes of security flaws that its authors
> released in 5.88, so `monados/modules/bluetooth/fixes.nix` adds them, and
> each PC compiles it. It stops doing it by itself with 5.88. The update is
> [NixOS/nixpkgs#591835](https://github.com/NixOS/nixpkgs/pull/591835). Check
> it until it is merged, then:
>
> 1. Wait for the lock file maintenance pull request to bring the merge to
>    `monados/flake.lock`, or run `task update -- nixpkgs` in `monados/`. It is
>    red, for `testAddsToBluezTheFixesThatItsVersionLacks`, until step 2 or 3 is
>    on its branch.
> 2. With 5.88 some Bluetooth keyboards give no key
>    ([bluez/bluez#2814](https://github.com/bluez/bluez/issues/2814)). If that
>    is the version that comes, do not delete `fixes.nix`: put the four commits
>    that close that issue in place of its own, and `5.89` in place of `5.88`,
>    there and in `tests.nix`. Stop here until nixpkgs has 5.89.
> 3. Delete `monados/modules/bluetooth/fixes.nix`, its import in `default.nix`
>    next to it, and the two tests in `tests.nix` that name BlueZ. Take `bluez`
>    out of `workstation` in `monados/tests/sizes.json`.
> 4. Check that the VM (hosts) jobs of the CI workflow are green.
> 5. Delete this note.

<h1 align="center">
    Monad
   <br>
   <h4 align="center">
Personal Platform. This is the way.
   </h4>
</h1>

<p align="center">
  <a href="#introduction">Introduction</a>
</p>

---

## Introduction

### Purpose

Monad is a personal and centralized platform for daily-use, built to last for life. It is designed to keep every device aligned through a single deterministic source of
truth. It eliminates personal configuration drift by making each system
explicit, reviewable, reproducible, and reversible, allowing new and existing
machines to converge on the same coherent environment and behaviour. It completely avoids
vendor lock-in and most important keeping personal data totally isolated in a
dedicated ecosystem, self-hosted, separated from third-party infrastructure and
the public internet.

It features:

- Personal Nix Operating System for all types of machines
- Homelab server
- Front-end server
- iOS App for Cooking
- iOS App for Workout

### Design Characteristics

These characteristics define the decisions taken for the configuration of the platform. They are used to evaluate every decision making.

```csv
Fast,Extreme,Minimal,Up-to-date,New,Essential,Indispensable,Private,Protected,Secure,Cutting-edge,Agnostic,Modular,Bloat-free,Declarative,Reproducible,Deterministic,Immutable,Resilient,Reversible,Optimized,Lightweight,Transparent,Verifiable,Rigorous,Rational,Orthogonal
```

### Project Structure

At first glance this repo might seem over-engineered, but every abstraction is
entirely intentional, engineered for ultra-scalability. It is purposefully
architected to be a rock-solid, completely framework agnostic, and
scalable project for last for decades. It guarantees an architecture that
remains effortlessly modifiable, intuitive to use and ready for the future. It follows a modular monolith structure in vertical slices.

Every module inside the repo:

- monados
- armorer
- tools/checks
- tools/commits
- tools/maps

**Taskfile (a.k.a., Task)**:
Exposes the public command interface for developers at module and project levels.

**mise-en-place (a.k.a., Mise)**:
Installs and manages pinned versions of development tools.

**cz-git**:
Interactive prompts for developers to write consistent commit messages.

**Renovate**:
To manage dependencies versions upgrade.

## HomeLab

### Introduction

To keep data synched between machines, and reach total machine agnosticism, we
need a server to save the state. We can use some UGREEN NAS or Synology NAS but they
are "proprietary" with a lot of lock-in drawbacks:

- Expensive respect to the hardware
- Proprietary software and apps with complete lock-in (no Nextcloud, no Docker,
  no customizability)

Another solution is a TrueNAS or another Open-Source NAS software. This is
a better solution than the previous one, but still is software-dependent.

The way is to create a NixOS configuration for a custom-built HomeLab, with the
same (if even better) features than every other previous solution. It respects
persistence between machines, and makes it easier to migrate to another HomeLab
in the future. The only drawback is the configuration itself.

### Features

The HomeLab features:

- Nextcloud Backend - File sharing and media storage
- Docker - Running/Saving containers
- Syncthing - File synchronization
- Minecraft Server with a lot of mods in it.
- Obsidian Server to handle real-time synchronization (synchting?)
- Calendar
- Jenkins to run self-made CI/CD
- ForgeIO to host custom Git repos
- Bitwarden to store passwords
- Local AI to handle Obsidian autocompletion AI
- Backend server for Workout app
- PDFMathTranslate-next for STEM PDF local translation, maybe with local AI
  model Hy-MT2-7B Q8_0 or 30B model? (Ollama integration possible)

> Syncthing stores every file on all the machines, so we have the same file
> across all the machines. Be aware that big files need to go directly in the
> server

### Kernel Builder

The HomeLab builds the kernel for monadOS and serves it to the machines:

- Sources, patches, and configuration taken from CachyOS
- Compiled for the target machine, together with its NVIDIA modules
- Distributed through a private, signed binary cache
- Specialized AI to maintain the build: follows CachyOS releases, fixes broken
  builds, tests them, and opens a PR for review

## Workout App

App to log gym and swimming workouts.

### Features

It features:

- History graph of every exercise
- Every single exercise with video/foto like Hevy
- Log based on RPE, machine brand, reps, rest time
- Self hosted data on homelab
- Every machine placement (e.g. seat position)
- Machine serial number with correct calculation of weights (e.g. 2:1 ratio cable).
- Kg/lbs conversion
- Previous kg session with weight overload, and previous reps done respect to the target
- Isolation exercises respect to multiarticular exercises
- Add default weight (e.g. bar 20kg, smith machine bar 11.3kg)
- Show the difference weight from last session exercise to this session exercise
