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
| `tests.nix` | the unit tests: the users slice needed, the database of file types made once |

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
| `mkOutOfStoreSymlink`, to change a file without a rebuild | the file is then no longer the one of the commit |

## Open points

- Not tested: real hardware, and a reboot into an older version from the menu of GRUB.
