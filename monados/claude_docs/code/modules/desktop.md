<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Desktop

## Files

| File | What it holds |
| --- | --- |
| `options.nix` | the schema |
| `hyprland.nix` | Hyprland, when it is the one chosen |
| `extras.nix` | what NixOS adds to every desktop, turned off |

## How it works

- `modules/desktop/`: the window manager, from the workstation setting `desktop`
  (`monad.desktop.compositor`). The user wants to choose between Hyprland and a second
  one, not there yet (niri was proposed). A new one is a value of the type and a file
  with its name.
- One slice and not one for each window manager: the type allows one at a time, and two
  slices could both be on.
- The slice holds only what the system must do (the user decided). What belongs to the
  person goes to the home slice (`claude_docs/code/modules/home.md`), one step at a time:
  the settings of Hyprland, the terminal, the fonts, the look. Until then Hyprland writes
  its example configuration in the home, with the US layout and `SUPER+Q` for a terminal
  that is not installed; `SUPER+M` exits (seen in a VM).
- It starts from the console, after the login, with `start-hyprland`: the way of its
  wiki, with a restart after a crash and the systemd targets of the session.
- `programs.hyprland` is the module of NixOS, with the Hyprland of nixpkgs (0.57.2,
  pinned): the module is the supported way, and nixpkgs has the last release. It brings
  the two portals: the one of Hyprland, to share the screen, and the GTK one, to choose a
  file (176 MiB, measured).
- `extras.nix` took vader from 4034 MiB to 3112, against 2514 without a desktop
  (measured):
  - the 8 font packages of NixOS (`fonts/packages.nix`). One font stays, the DejaVu Sans
    that fontconfig keeps as a last resort, so the messages of Hyprland are readable;
  - the speech synthesis (`speechd`);
  - Xwayland, the X server for old programs. Without the program Hyprland does not start
    one (`XWayland.cpp` of 0.57.2);
  - the start at login of every program with a file in `/etc/xdg/autostart`: what starts
    is said here, not by a package.
  Each of the four is a `mkDefault` of `graphical-desktop.nix` or `wayland-session.nix`
  of NixOS, so a plain value turns it off.
- Verified by booting a VM: the login, Hyprland, the exit to the console, no failed unit,
  and none of the programs above. It draws without 3D, although its wiki asks for it in a
  VM.
- No unit test: the slice passes a value of the type to a module of NixOS, and the VM
  test of a host checks Hyprland with a monitor (`claude_docs/code/tests.md`).

## When another setting is worth it

| Setting | When |
| --- | --- |
| `programs.hyprland.withUWSM` | to limit the memory or the CPU of each program. Its wiki calls it for advanced users, with quirks of its own |
| `programs.xwayland.enable = true` | a current program that still needs X11, such as Steam: to look at again with the games |
| `xdg.portal.extraPortals` without the GTK one | to save its 176 MiB. `wayland-session.nix` sets it without `mkDefault`, so it takes a `mkForce` |

## Rejected

| Option | Why not |
| --- | --- |
| One slice for each window manager | two could be on at once; the type of `monad.desktop.compositor` allows one |
| Hyprland built without X11 (`programs.hyprland.xwayland.enable = false`) | another build, not in the cache of NixOS: it would be compiled at every update. Without the Xwayland program it does not start one anyway |
| Hyprland from its own flake | the development version, with a lock and a cache of its own |
| Only the package of Hyprland, without the module of NixOS | no portals, so no shared screen |

## Open points

- Real hardware, NVIDIA, more monitors and sharing the screen are not tested.
- There is no lock screen yet: a machine left alone stays open.
- A role with this slice and without the audio one still gets PipeWire, with ALSA:
  `graphical-desktop.nix` turns it on with any desktop. It is not turned off here,
  because the portal of Hyprland shares the screen through it.
- A configuration of Hyprland with an error is refused by `Hyprland --verify-config`,
  which works inside a build: to add with home-manager, whose module does not do it.
