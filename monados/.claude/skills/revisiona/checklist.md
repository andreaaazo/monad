<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The bar of a review of monados

What a principal NixOS reviewer checks beyond the principles. `/revisiona` walks it
whole, `/progetta` designs so that it finds nothing, and the critic of each skill judges
by it. It does not repeat `monados/claude_docs/principles.md`: read that first. It holds
how NixOS fails, never a fact of this repo: the paths, slices, hosts and workflows are
in the docs of `monados/claude_docs/`. Each fact names its source as a file of the
pinned nixpkgs and the text to find in it with `grep -n`, never a line number, which
moves at each update of nixpkgs; verify it before you cite it. `NIXPKGS` is the path
that `monados/claude_docs/sources.md` gives. Verified on 2026-12-16.

## The two halves

At the full level, `/revisiona` gives each of its two critics one half of these sections,
as this table says; both get the "Scale of gravity" and
`monados/claude_docs/principles.md`. A new section takes its row here, or
`claude_docs/checks` fails.

| Section | Half |
| --- | --- |
| Reversibility and blast radius | first |
| Module system | first |
| State and impermanence | first |
| Boot and disks | first |
| Switch and update | first |
| Services | second |
| Security | second |
| Closure and cost | second |
| Tests | second |

## Reversibility and blast radius

- Name the door of each change, by principle 17: a two-way door is decided fast and
  left to the tests; a one-way door without what principle 17 asks for (its migration
  plan, its backup, its test before `stable`, the approval of the user) is blocking.
- A path taken out of the persistence is a one-way door even when the diff is one line:
  impermanence deletes it at the next boot.
- Blast radius: the hosts and the ISO it reaches, what stops if it is wrong (boot,
  unlock, login, network, desktop, data), and what would tell the owner.
- One change, one increment: a diff that holds two steps that could land apart, each
  green and reverted alone, is split into one landing each, so a reviewer holds one idea
  and a landing is undone alone (`monados/claude_docs/skills/landing.md`). A batch, the
  lanes landed since the user last shipped, goes out as one pull request whatever their
  levels, and a revert of its squash takes back the whole batch (the user decided); a
  lane that changes the files of the coordinator ships alone.

## Scale of gravity

- Blocking: it breaks the evaluation, the build or the boot of a host or of the ISO; it
  loses or exposes data (a one-way change without its plan, a secret in the store, a
  port opened without need); it breaks a principle, a design characteristic or a
  decision of the user; a check fails.
- Important: it works today, but fails on other hardware, at the next update, or
  silently: a definition that another one overrides, a test missing at the level that
  would catch it, an option not verified, a doc or a generated page out of line.
- Minor: names, order, clarity; nothing that changes what a machine does.
- Each finding says how sure it is: verified (on the source, with its path and line),
  reproduced (in a scratch copy, with the command), or inferred (by reasoning only, with
  what would verify it).
- The verdict follows from the findings, never from a feeling: "not ready" while a
  blocking finding stands, a finding is left "To decide", or an important finding is
  neither fixed nor written as an open point of its doc with its reason, by the author
  or the user, never by the review itself; "ready" otherwise, with the minor findings
  listed. A design and a change alike.

## Module system

- A condition written with `if … then … else` on `config` where `mkIf` is needed: `if`
  forces the value at once and fails with "infinite recursion", while `mkIf` pushes the
  condition into each definition
  (`NIXPKGS/nixos/doc/manual/development/option-def.section.md`, the section "Delaying
  Conditionals"). The same holds for `imports` that depend on `config`.
- Two definitions of one option: a type that merges joins them, a `listOf` in the order
  of `mkOrder`, where `mkBefore` is 500, `mkAfter` 1500 and the default 1000 (same file,
  the section "Ordering Definitions"); a type that does not merge fails at evaluation,
  which is right;
  and a definition at a lower priority is dropped without a word. Who defines an option
  on a host:
  `nix eval --json path:.#nixosConfigurations.HOST.options.PATH.definitionsWithLocations --apply 'map (d: d.file)'`.
- A deprecated or renamed option: `config.warnings` of each host and of the ISO stays
  `[ ]` (principle 15).
- A value read from a derivation at evaluation (import from derivation): evaluation then
  builds, and CI slows down.

## State and impermanence

- What the change writes, and where: a path that is not persisted is lost at each boot,
  and one that should stay in RAM, as the logs, must not be persisted.
- The state that keeps UIDs and GIDs stable is in `/var/lib/nixos`: `uid-map` and
  `gid-map` (`NIXPKGS/nixos/modules/config/update-users-groups.pl`, `$uidMapFile` and
  `$gidMapFile`), and the password files of userborn when `/etc` is immutable
  (`NIXPKGS/nixos/modules/services/system/userborn.nix`, the option
  `passwordFilesLocation`). A change that stops persisting it gives the persisted files
  to other owners at the next boot: the doc of the persistence says where it is kept.
- A new user, group or service account gets a fixed UID or GID when its files are
  persisted.

## Boot and disks

- A change to the bootloader, the initrd, the kernel or its modules, disko or LUKS: can
  every host still boot and unlock? Only the test of the hosts in a virtual machine
  shows it, in CI before `stable` moves (`monados/claude_docs/code/tests.md`): say so.
- What a slice derives from the report of a host must hold for every host its role
  allows: one without NVIDIA, without AES, without Wi-Fi.
- A change to the bootloader acts on every generation, the old ones too, so the way
  back depends on it.

## Switch and update

No test covers the update of a running machine from one generation to the next, so this
section is read on every change that reaches a machine.

- `switch` activates the new system at once and makes it the boot default; `boot` makes
  it the default without activating it, until the next boot; `test` activates it with no
  boot entry (`NIXPKGS/pkgs/by-name/ni/nixos-rebuild-ng/nixos-rebuild.8.scd`, the entries
  `*switch*`, `*boot*` and `*test*`). A change to the kernel, the initrd or the
  bootloader takes effect only at the next boot: say whether the owner updates with
  `boot` and reboots, and what `switch` changes before that boot.
- During `switch`, each unit whose definition changed is restarted
  (`restartIfChanged`, default `true`), by a stop in the old system and a start in the
  new one (`stopIfChanged`, default `true`)
  (`NIXPKGS/nixos/lib/systemd-unit-options.nix`, the two options). A change that
  restarts the display manager, the network or D-Bus can end the session or the
  connection of the owner halfway through the switch; nixpkgs sets
  `restartIfChanged = false` on its display managers
  (`NIXPKGS/nixos/modules/services/display-managers/generic.nix`).
- `system.stateVersion` is not the release a machine runs: it keeps the data of programs
  that cannot migrate it in the format of the first install, and changing it can make
  that data unreadable (`NIXPKGS/nixos/modules/misc/version.nix`, the text "Most users
  should **never** change this value"). A change of it, or of the `stateVersion` of
  home-manager, is a one-way door.
- The way back is as deep as the generations the bootloader keeps, by its
  `configurationLimit` (`NIXPKGS/nixos/modules/system/boot/loader/grub/grub.nix` and
  `NIXPKGS/nixos/modules/system/boot/loader/systemd-boot/systemd-boot.nix`, the option
  `configurationLimit`, in systemd-boot "Maximum number of latest generations in the
  boot menu"): a
  change that lowers it, or more updates since the last one known good than it keeps,
  can leave no good generation in the boot menu.
- home-manager does not replace a file it did not write: its activation fails with
  "would be clobbered", unless `backupFileExtension` moves the file aside
  (`HOME_MANAGER/modules/files/check-link-targets.sh`, the text "would be clobbered", and
  `HOME_MANAGER/nixos/common.nix`, the option `backupFileExtension`, where
  `HOME_MANAGER` is the `storePath` of
  `nix flake prefetch --json github:nix-community/home-manager/REV` at the revision
  `flake.lock` pins). A new file of home-manager where a program already writes one
  breaks the switch.

## Services

- A new unit: does it run as root without need? Read its hardening in its
  `serviceConfig` with `nix eval` (`NoNewPrivileges`, `ProtectSystem`, `ProtectHome`,
  `PrivateTmp`, `DynamicUser`, `CapabilityBoundingSet`, `RestrictAddressFamilies`,
  `SystemCallFilter`), against `systemd.exec(5)` at the version nixpkgs packages.
- Its order: `wantedBy`, `after` and `wants`, and `network-online.target` only when it
  needs the network up.
- A port is opened in the firewall only on purpose: many modules of nixpkgs have an
  `openFirewall` option.

## Security

- Each surface the change adds answers a need and a threat, by principle 16.
- A secret never enters the Nix store: the store is readable by every user
  (`stat /nix/store` on the PC gives `drwxrwxr-t`), and a path written in Nix is
  copied into it.
- A new setuid wrapper, polkit rule, group (`wheel`, `input`, `video`) or capability:
  each widens what a program of the user can do.
- A new substituter, trusted key or trusted user of Nix: each can give root on the
  machine. The threat model belongs to `/security-analizza`: name it when a finding
  needs one.

## Closure and cost

- A setting chosen for speed, size or power names its benchmark, or is marked not
  measured with its source, by principle 18.
- A dependency that a profile forbids: `perlless` sets
  `system.forbiddenDependenciesRegexes = [ "perl" ]`
  (`NIXPKGS/nixos/modules/profiles/perlless.nix`), and only the build sees it.
- A package built from source instead of taken from the cache, by an override or a flag
  of the compiler: it costs time in CI, and the machines get no cache.
- The closure of a host grows with each package added: name what it pulls in.

## Tests

- Which test fails when the change is reverted? None means the change is not tested
  (principle 4).
- A test that only CI runs, in a virtual machine, is named as such, with its job.
