<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Home

- Budget: 1500 words (the user decided, 2026-12-19)

## Files

| File | What it holds |
| --- | --- |
| `options.nix` | the schema: the switch only |
| `person.nix` | home-manager for the person of the machine, its state, and the assertion that the users slice is on |
| `extras.nix` | what home-manager adds to every home, turned off |
| `git.nix` | Git, with the name and the email of the commits |
| `shell.nix` | bash, which gives the programs the variables set here |
| `tests.nix` | the unit tests: the users slice needed, the file types made once, what the home sets on and off, no home set by another slice |

## How it works

- Everything that belongs to the person is in `modules/home/` (the user decided); the
  other slices are the machine. `monad.home.enable`, turned on by the workstation, is
  its only option.
- Each topic is one more file, a NixOS module that sets
  `home-manager.users.${users.name}`. It reads the options `monad.*`, and of NixOS only
  the value it needs, never `osConfig`, which opens every option of the system.
- `person.nix` asserts the users slice, and every file waits for `cfg.enable &&
  users.enable`, so a missing users slice gives that message, not a missing name.
- home-manager is a module of NixOS and not a command of its own (the user decided): one
  build, one version in the menu of GRUB, one way back.
- `useGlobalPkgs` uses the nixpkgs of the system; `useUserPackages` puts the programs in
  `/etc/profiles/per-user`, not in a profile of the home, lost at every reboot.
- home-manager does not read what NixOS turned off: with every new program, `nh os
  switch --ask` lists the new packages before it applies them.
- `programs.man` and the manual of home-manager are off: no man page on the machines
  (2.5 MiB, 0.4 seconds of evaluation).
- `xdg.mime` is on only where the one of NixOS is off: with any desktop NixOS already
  makes the database of file types for the person too (pinned source,
  `users-groups.nix`).
- `fonts.fontconfig` is off while the home has no font (the user decided): it installs
  none. The first font turns it on, or DejaVu Sans is shown without an error (trial).
- Git is here and not in the Nix slice (the user decided): a machine starts and rebuilds
  without it, and the name and the email are the person's.
- `sudo` finds Git through the `PATH` of the person; `root` alone has none.
- The email is the one GitHub gives to hide the real one. `gitMinimal` has no manual,
  `send-email` or gitweb.
- `programs.bash.enable`: home-manager passes `home.sessionVariables` only through the
  files of a shell it manages (trial); bash is already the login shell.
- `.local/state/home-manager` is kept through `monad.persistence.users`: it says which
  links home-manager made last, or a file no longer declared stays in a persisted
  directory for good (trial).
- home-manager fills the home at every boot, before the login.
- A file already in the way makes the switch fail with exit code 4, names it, and is not
  touched; a reboot removes it, unless it is in a persisted directory.
- `home.enableNixpkgsReleaseCheck` keeps its default: with home-manager and nixpkgs of
  two releases, its warning fails the fast checks, so twice a year an update of the lock
  can wait a few days.
- Everything declared here is public, in the repo and in the store: never a secret.

## Where a program goes

- For a program the person uses, what home-manager can set is set here, also when NixOS
  declares the same program, as for Git, Firefox and zsh.
- What only NixOS can set goes in the slice of the machine that owns it: a service, the
  firewall, a group, a portal, a login shell other than bash (NixOS asserts
  `programs.<shell>.enable`).
- A program can have both halves: Hyprland is in the desktop slice, its keys here.
- Three unit tests hold this line: what the home sets, on and off, and that no other
  slice sets a home, through `home-manager.users` or `home-manager.sharedModules`.
- A topic whose condition reads something new of the machine adds its value to `fixture`
  of `tests.nix`: without it the first test stops, and names what is missing.
- A value of NixOS read with `or` does not stop that test, and hides what it guards:
  never give one a fallback (principle 11).
- One file per topic (the user decided, ADR 0012). A topic is a job of the person, named
  after it (`terminal.nix`, `editor.nix`), never after a kind (`tools.nix`, `cli.nix`,
  `packages.nix`), which would take anything.
- A program with no setting goes in the topic it serves too: with `programs.<name>` when
  home-manager has that module, with `home.packages` otherwise.
- A topic with a file that is not a module, as Lua or an image, is a folder, with
  `default.nix` as its module (the user decided, ADR 0012); every other topic stays one
  file, however long.
- The settings are in Nix, through the options of home-manager; a native file only where
  it has no module, or where the configuration is code (the user decided, ADR 0012).
- The source of a program the owner writes lives outside the home, which installs and
  sets it as any other (the user decided, ADR 0012).
- A topic keeps the state of its programs through `monad.persistence.users`, directories
  only: a program that keeps one file is pointed to a kept directory by its own option,
  as `programs.bash.historyFile`.
- A topic that depends on a choice of the machine waits for a narrower condition too, as
  the keys of Hyprland on `monad.desktop.compositor`.
- A value of another topic is read, never copied: the part of the home is then a
  function, `home-manager.users.${users.name} = { config, ... }: { … }`, where `config`
  is the home.
- What `extras.nix` turns off and a topic turns on leaves `extras.nix`: two definitions
  stop the evaluation.
- The server will use some of these programs, with settings of its own (the user decided,
  ADR 0012): a program of the terminal and one of the screen never share a topic.
- With that role, not before, a topic it uses gets its switch and the settings that
  differ in `options.nix`, and each role states them.

## When another setting is worth it

| Setting | When |
| --- | --- |
| `startAsUserService` | a home mounted at the login; the files then come 1.3 seconds after it, so a shell can start without them (trial) |
| `xdg.enable`, `home.preferXdgDirectories` | several programs that still write in the root of the home |
| `gtk`, `qt`, `dconf`, `home.pointerCursor` | the look: to decide with it |
| `fonts.fontconfig` | with the first font of the home |
| `systemd.user.sessionVariables` | a variable that a service of the person needs: those of the shell do not reach it |

## Rejected

| Option | Why not |
| --- | --- |
| The settings of the person in each slice | the slices are the machine; the person is in one place (the user decided) |
| `home-manager.minimal` | no gain in the time of the evaluation, and every module is then imported by hand |
| `home-manager.backupFileExtension` | it moves the file in the way without a word |
| Topics written as modules of home-manager, with no NixOS around | such a module cannot set `monad.persistence.users` nor read an option of a role: each would need a second way into the home |
| `osConfig` made an error, so that no topic reads it | home-manager reads it itself (`modules/misc/nix/default.nix`) |
| The topics found by folder, without the list of `default.nix` | every file there is on, so a new one would change the machines with no line that says it (principle 6) |
| `mkOutOfStoreSymlink`, to change a file without a rebuild | the file is then no longer the one of the commit |

## Open points

- The three tests of the line see only their fixtures: the home alone, and two hosts
  with opposite audio, battery, Bluetooth, bulk disk, hibernation and Wi-Fi.
- Not seen: a home set by another slice only for a keyboard layout, a kind of main disk,
  what a disk holds, a piece of hardware, or two choices those hosts do not combine.
- Nor one set by the server role, empty today: its first slice adds a server to those
  hosts.
- Not tested: real hardware, and a reboot into an older version from the menu of GRUB.
