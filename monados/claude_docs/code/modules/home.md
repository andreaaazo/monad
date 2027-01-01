<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Home

- Budget: 1500 words (the user decided, 2026-12-19)

## Files

| File | What it holds |
| --- | --- |
| `options.nix` | the schema |
| `desktop.nix` | Hyprland, its start, its layouts, and the check of both |
| `person.nix` | home-manager for the person of the machine, and its state |
| `extras.nix` | what home-manager adds to every home, turned off |
| `fonts.nix` | the one font of the person |
| `git.nix` | Git, and who signs the commits |
| `shell.nix` | bash, which gives the programs the variables set here |
| `terminal.nix` | kitty |
| `tests.nix` | the unit tests |
| `vm-test/` | the layouts of three keyboards, the keys to a text console, how the login ends |

## How it works

- How the programs of the person are set is in `modules/home/`; who they are, their
  keyboards included, is in `people/` (the user decided, ADR 0075); the other slices are the
  machine. The workstation turns on `enable`, and passes `git` and `keyboards` of its person.
  `keyboards` has no empty value, so a person without the list fails.
- Each topic is one more file, a NixOS module that sets
  `home-manager.users.${users.name}`. It reads the options `monad.*`, and of NixOS only
  the value it needs, never `osConfig`, which opens every option of the system.
- `person.nix` asserts the users slice, and every file waits for `cfg.enable &&
  users.enable`: without it that message comes, not a missing name.
- home-manager is a module of NixOS, not a command (the user decided): one build,
  one way back.
- `useUserPackages` puts the programs in `/etc/profiles/per-user`: a profile of the home is
  lost at every reboot.
- home-manager ignores what NixOS turned off: `nh os switch --ask` lists what is new.
- `programs.man` and the manual of home-manager are off: no man page on the machines.
- `xdg.mime` is on only where the one of NixOS is off: with any desktop NixOS makes the
  file types of the person too (`users-groups.nix`).
- `fonts.nix` installs the one font of the person, makes it every default, also of kitty,
  and hides the DejaVu Sans of fontconfig (ADR 0064), together: kitty needs one (trial).
- Git is here, not in the Nix slice (the user decided): a machine rebuilds without it;
  `sudo` finds it through the `PATH` of the person.
- `terminal.nix` copies kitty without the compiler of its shaders, 74 MiB, which only `custom_shaders`
  needs (`kitty/shaders/slang.py`), with `lighter` (ADR 0261).
- `programs.bash.enable`: home-manager passes `home.sessionVariables` only through the
  files of a shell it manages (trial).
- `.local/state/home-manager` is kept through `monad.persistence.users`: it says which
  links home-manager made last, or a file no longer declared stays in a persisted
  directory for good (trial).
- home-manager fills the home at each boot, before login.
- A file already in the way stops the switch with exit code 4, and stays; a reboot removes it,
  unless in a persisted directory.
- `home.enableNixpkgsReleaseCheck` keeps its default: its warning fails the fast checks
  while home-manager and nixpkgs are of two releases.
- `desktop.nix` gives Hyprland the layout of the machine and, to each listed keyboard, its
  own whenever it connects (ADRs 0063 and 0070). Hyprland is the package of the desktop
  slice, and starts its systemd target itself (`Compositor.cpp` of 0.57.2).
- It loads the example configuration of Hyprland first, or no key would exit, until the
  step of the keys.
- It makes the login of tty1 the desktop, by `exec` in `.profile` (ADR 0173). A login shell inside
  the desktop starts no other: a terminal inherits `XDG_VTNR`, so it asks `tty`; what a key starts
  has tty1 too, so it asks `WAYLAND_DISPLAY`.
- It turns off the news of Hyprland: the home, emptied at each start, forgets which it showed, and they
  opened at every second login (trial).
- `vm-test/` mounts a program that falls over Hyprland: removing it stands for
  `nh os rollback` (trial).
- `home.checks` stops the build on a layout XKB lacks, for which Hyprland would use `us`
  (`IKeyboard.cpp`), and on what `Hyprland --verify-config` refuses (trial).
- An assertion refuses a name Hyprland never gives.
- Everything declared here is public, in repo and store: never a secret.

## Where a program goes

- For a program the person uses, what home-manager can set is set here, also when NixOS
  declares the same program, as for Git, Firefox and zsh.
- What only NixOS can set goes in the slice of the machine that owns it: a service, the
  firewall, a group, a portal, a login shell other than bash (NixOS asserts
  `programs.<shell>.enable`).
- A program can have both halves: Hyprland is in the desktop slice, its settings here.
- Three unit tests hold this line: what the home sets, on and off, and that no other
  slice sets a home.
- A topic whose condition reads something new of the machine adds its value to `fixture`
  of `tests.nix`: without it the first test stops, and names what is missing.
- Never read a value of NixOS with `or`: that test would not stop (principle 11).
- One file per topic (the user decided, ADR 0012). A topic is a job of the person, named
  after it (`terminal.nix`, `editor.nix`), never after a kind (`tools.nix`).
- A program with no setting joins its topic: `programs.<name>`, or `home.packages` with
  no module.
- A topic with a file that is not a module, as Lua or an image, is a folder, with
  `default.nix` as its module (the user decided, ADR 0012).
- The settings are in Nix, by the options of home-manager; a native file only where it has
  none, or for a configuration that is code (the user decided, ADR 0012).
- The source of a program the owner writes lives outside the home, which installs and
  sets it as any other (the user decided, ADR 0012).
- A topic keeps the state of its programs through `monad.persistence.users`, directories
  only: a program that keeps one file is pointed to a kept directory by its own option,
  as `programs.bash.historyFile`.
- A topic that depends on a choice of the machine waits for a narrower condition too, as
  `desktop.nix` on `monad.desktop.compositor`.
- A value of another topic is read, never copied, through the `config` of the home:
  `home-manager.users.${users.name} = { config, ... }: { … }`.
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
| `systemd.user.sessionVariables` | a variable that a service of the person needs: those of the shell do not reach it |

## Rejected

| Option | Why not |
| --- | --- |
| The settings of the person in each slice | the person is in one place (the user decided) |
| `home-manager.minimal` | no faster evaluation, and every module imported by hand |
| `home-manager.backupFileExtension` | it moves the file in the way without a word |
| Topics as modules of home-manager | such a module cannot set `monad.persistence.users` nor read an option of a role: each would need a second way into the home |
| `osConfig` made an error, so that no topic reads it | home-manager reads it itself (`modules/misc/nix/default.nix`) |
| The topics found by folder, without the list of `default.nix` | a new file would change the machines with no line that says it (principle 6) |
| `mkOutOfStoreSymlink`, to change a file without a rebuild | the file is no longer that of the commit |

## Open points

- The three tests of the line see only their fixtures: the home alone, and two hosts
  with opposite audio, battery, Bluetooth, bulk disk, hibernation, list of keyboards (empty
  or not) and Wi-Fi.
- Not seen: a home set by another slice for what those hosts do not combine.
- Nor one set by the server role, which turns no home on: the day it does adds a server to
  those hosts.
- No person lists a keyboard yet: every one has the layout of the machine.
- Not tested: real hardware, and a reboot into an older version from the menu of GRUB.
