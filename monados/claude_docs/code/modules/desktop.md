<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Desktop

## Files

| File | What it holds |
| --- | --- |
| `options.nix` | the options |
| `hyprland.nix` | Hyprland, when it is the one chosen |
| `extras.nix` | what NixOS adds to every desktop, turned off |

## How it works

- `modules/desktop/`: the window manager, from the workstation setting
  `desktop` (`monad.desktop.compositor`). The user wants to choose between
  Hyprland and a second one, which is not there yet: niri was proposed. A new
  one is a value of the type and a file with its name.
- One slice and not one for each window manager: the type allows one at a time,
  and two slices could both be on.
- The slice holds only what the system must do (the user decided). What belongs
  to the person goes to the home slice (see `claude_docs/code/modules/home.md`), one step at a time: the
  settings of Hyprland, the terminal, the fonts, the look. Until then Hyprland
  writes its
  example configuration in the home, with the US layout and `SUPER+Q` for a
  terminal that is not installed. `SUPER+M` exits.
- It starts from the console, after the login, with `start-hyprland`: the way of
  its wiki, with a restart after a crash and the systemd targets of the session.
- `programs.hyprland` is the module of NixOS, with the Hyprland 0.57.2 of
  nixpkgs. It also brings the two portals: the one of Hyprland, to share the
  screen, and the GTK one, to choose a file (176 MiB).
- `extras.nix` takes vader from 4034 MiB to 3112, against 2514 without a
  desktop:
  - the 8 font packages of NixOS. One font stays, the DejaVu Sans that
    fontconfig keeps as a last resort, so the messages of Hyprland are readable;
  - the speech synthesis (`speechd`);
  - Xwayland, the X server for old programs. Without it Hyprland does not start
    one (`XWayland.cpp`);
  - the start at login of every program with a file in `/etc/xdg/autostart`:
    what starts is said here, not by a package.
- Verified by booting the VM: the login, Hyprland, the exit to the console, no
  failed unit, and none of the programs above. It draws without 3D, even if its
  wiki asks for it in a VM.

## When another setting is worth it

| Setting | When |
| --- | --- |
| `programs.hyprland.withUWSM` | to limit the memory or the CPU of each program. Its wiki calls it for advanced users, with quirks of its own |
| `programs.xwayland.enable = true` | a current program that still needs X11, such as Steam: to look at again with the games |
| `xdg.portal.extraPortals` without the GTK one | to save its 176 MiB. The module sets it without `mkDefault`, so it takes a `mkForce` |

## Open points

- Real hardware, NVIDIA, more monitors and sharing the screen are not tested.
- There is no lock screen yet: a machine left alone stays open.
- A role with this slice and without the audio one still gets PipeWire, with
  ALSA: NixOS turns it on with any desktop (`graphical-desktop.nix`). It is not
  turned off here, because the portal of Hyprland shares the screen through it.
- A configuration of Hyprland with an error is refused by
  `Hyprland --verify-config`, which works inside a build: to add with
  home-manager, whose module does not do it.
