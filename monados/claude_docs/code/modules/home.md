<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Home

## Files

| File | What it holds |
| --- | --- |
| `options.nix` | the schema: the switch only |
| `person.nix` | home-manager for the person of the machine, its state, and the assertion that the users slice is on |
| `extras.nix` | what home-manager adds to every home, turned off |
| `git.nix` | Git, with the name and the email of the commits |
| `shell.nix` | bash, which gives the programs the variables set here |
| `tests.nix` | the unit tests: the users slice needed, the database of file types made once, what the home sets when it is on and when it is off, no home set by another slice |

## How it works

- `modules/home/`: everything that belongs to the person, in one place (the user
  decided); the other slices are the machine. One option, `monad.home.enable`, turned on
  by the workstation. The home is the same on every machine, so the host chooses nothing
  here.
- Each topic is one more file, a NixOS module that sets
  `home-manager.users.${users.name}`. It reads the options `monad.*`, and of NixOS only
  the value it needs (`system.stateVersion`, `xdg.mime.enable`), never `osConfig`, which
  opens every option of the system to the home.
- The person is the one of the users slice, so `person.nix` asserts that slice is on; the
  other files wait for it too (`cfg.enable && users.enable`), so a missing users slice
  gives that message and not an error of a missing name.
- home-manager is a module of NixOS and not a command of its own (the user decided): one
  build, one version in the menu of GRUB, one way back.
- `useGlobalPkgs`: the nixpkgs of the system, not a second one. `useUserPackages`: the
  programs are in `/etc/profiles/per-user`, part of the system; without it they go into a
  profile in the home, which is lost at every reboot.
- No manual: 2.5 MiB, and about 0.4 seconds at every evaluation. The slice added 60 MiB to
  vader, 57 of them Git, and about 0.2 seconds to the evaluation (measured).
- home-manager has options of its own, and does not read what NixOS turned off: it works
  without NixOS too. With every new program, read what comes with it: `nh os switch
  --ask` lists the new packages before it applies them.
  - `programs.man` and the manual are off: no man page on the machines.
  - `xdg.mime` is on only where the one of NixOS is off. NixOS already makes the database
    of the file types for the programs of the person too (`users-groups.nix` reuses the
    `postBuild` of the system path), and turns it on with any desktop
    (`graphical-desktop.nix`); the minimal profile turns it off without one. In a VM a new
    file type and its program were found without the one of home-manager, a copy of 7
    MiB.
  - `fonts.fontconfig` is off while the home has no font (the user decided). It installs
    none: it tells the programs where those of `home.packages` are. The first font turns
    it on again, or no program finds it and DejaVu Sans is shown without an error (seen
    in a VM).
- Git is here and not in the Nix slice (the user decided): a machine starts and rebuilds
  without it, and the name and the email are those of the person. In a VM Nix found it
  and wrote a `flake.lock`, and `sudo` found it too, because it keeps the `PATH` of the
  person; `root` alone has none. The email is the one GitHub gives to hide the real one.
  `gitMinimal` (2.56.1, pinned) has no manual, `send-email` or gitweb.
- `programs.bash.enable`: home-manager passes `home.sessionVariables` through the files
  of a shell it manages. Without one they are ignored without a word (seen in a VM). bash
  is already the login shell of NixOS.
- `.local/state/home-manager` is kept through `monad.persistence.users`: it says which
  links home-manager made last. Without it, after a reboot into another version, a file
  that is no longer declared stayed in a persisted directory for good (seen in a VM).
- home-manager fills the home at every boot, before the login, which waited for it about
  0.3 seconds in `task run`.
- `backupFileExtension` keeps its default: a file already there makes the switch fail
  with exit code 4, names it, and is not touched. A reboot removes it too, unless it is
  in a persisted directory.
- `home.enableNixpkgsReleaseCheck` keeps its default: when home-manager and nixpkgs are of
  two releases, its warning fails the fast checks, so twice a year an update of the lock
  can wait for a few days. On 2026-12-18 both pins are 27.05 (`release.json` of
  home-manager, `lib.trivial.release`).
- Everything declared here is public, in the repo and in the store: never a secret.
- Verified in a VM: ten switches and a reboot, the links, the variables at the login, a
  file in the way. Then the whole of vader in `task run`, with two boots: the login, the
  home of the user, Hyprland started, no failed unit.

## Where a program goes

- For a program the person uses, what home-manager can set is set here, also when NixOS
  declares the same program, as it does for Git, Firefox and zsh. What only NixOS can
  set goes in the slice of the machine that owns it, through its options: a service, the
  firewall, a group, a portal, a login shell other than bash (NixOS asserts
  `programs.<shell>.enable` for it, `users-groups.nix`). A program can have both halves:
  Hyprland is in the desktop slice, its keys here.
- Three unit tests hold this line. The home sets `home-manager`, its assertions and
  `monad.persistence.users`, and nothing else; it sets nothing when it is off, also with
  the users slice on; no slice but this one sets a home, through `home-manager.users` or
  `home-manager.sharedModules`, where only impermanence adds a module of its own. Each was
  seen to fail on faults seeded in a copy.
- A topic whose condition reads something new of the machine adds its value to `fixture`
  of `tests.nix`: without it the first test stops, and names what is missing. A value of
  NixOS read with `or` does not stop it, and hides what it guards: never give one a
  fallback (principle 11).
- One file per topic (the user decided, ADR 0012). A topic is a job of the person, and is
  named after it (`terminal.nix`, `editor.nix`), never after a kind (`tools.nix`,
  `cli.nix`, `packages.nix`), which would take anything. A program with no setting goes
  in the topic it serves too: with `programs.<name>` when home-manager has that module,
  with `home.packages` otherwise.
- A topic with a file that is not a module, as a configuration in Lua or an image, is a
  folder: `default.nix` is the module of the topic, and the file sits beside it (the user
  decided, ADR 0012). Every other topic stays one file, however long.
- The settings are in Nix, through the options of home-manager; a native file only where
  it has no module, or where the configuration is code (the user decided, ADR 0012).
- The source of a program the owner writes lives outside the home, which installs and
  sets it as any other (the user decided, ADR 0012).
- A topic keeps the state of its programs, through `monad.persistence.users`, which takes
  directories only. A program that keeps a single file is pointed to a kept directory by
  its own option, as `programs.bash.historyFile`.
- A topic waits for `cfg.enable && users.enable`, and for a narrower condition when it
  depends on a choice of the machine, as the keys of Hyprland on
  `monad.desktop.compositor`.
- A value of another topic is read, never copied: the part of the home is then a function,
  `home-manager.users.${users.name} = { config, ... }: { … }`, where `config` is the home
  (tried on vader).
- What `extras.nix` turns off and a topic turns on leaves `extras.nix`: two definitions
  stop the evaluation.
- The server will use some of these programs, with settings of its own (the user decided,
  ADR 0012). So a program of the terminal and one of the screen never share a topic. With
  that role, not before, a topic it uses gets its switch and the settings that differ in
  `options.nix`, and each role states them.

## When another setting is worth it

| Setting | When |
| --- | --- |
| `startAsUserService` | a home that is mounted at the login. In a VM the files came 1.3 seconds after the login, so a shell can start without them |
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
| Topics written as modules of home-manager, with no NixOS around | about 10 lines less for each, but such a module cannot set `monad.persistence.users` nor read an option of a role: each would need a second way into the home |
| `osConfig` made an error, so that no topic reads it | home-manager reads it itself (`modules/misc/nix/default.nix`) |
| The topics found by folder, without the list of `default.nix` | every file there is on, so a new one would change the machines with no line that says it (principle 6) |
| `mkOutOfStoreSymlink`, to change a file without a rebuild | the file is then no longer the one of the commit |

## Open points

- The three tests of the line see only the conditions of their fixtures: the home alone
  with one value of each thing it reads, and two hosts with opposite audio, battery,
  Bluetooth, bulk disk, hibernation and Wi-Fi. A home set by another slice only for a
  layout of the keyboard, a kind of main disk or what a disk holds, a piece of hardware,
  or two choices that those hosts do not combine, is not seen; nor one set by the server
  role, which is empty today: its first slice adds a server to those hosts.
- Not tested: real hardware, and a reboot into an older version from the menu of GRUB.
