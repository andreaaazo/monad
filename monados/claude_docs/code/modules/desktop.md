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
| `portal.nix` | the GTK portal, without its wallpapers |
| `tests.nix` | its unit tests |

## How it works

- `modules/desktop/`: the window manager, from the workstation setting `desktop`
  (`monad.desktop.compositor`). The user wants to choose between Hyprland and a second
  one, not there yet (niri was proposed). A new one is a value of the type and a file
  with its name.
- One slice and not one for each window manager: the type allows one at a time, and two
  slices could both be on.
- The slice holds only what the system must do (the user decided). What belongs to the
  person goes to the home slice (`claude_docs/code/modules/home.md`), one step at a time:
  the layouts of the keyboards, the terminal and the font are there; the keys and the look
  are still those of the example configuration of Hyprland, which the home loads:
  `SUPER+Q` opens kitty, `SUPER+M` exits.
- It starts from the console, after the login, with `start-hyprland`: the way of its
  wiki, with a restart after a crash and the systemd targets of the session.
- `programs.hyprland` is the module of NixOS, with the Hyprland of nixpkgs (0.57.2,
  pinned): the module is the supported way, and nixpkgs has the last release. It brings
  two portals: Hyprland's, to share the screen, and the GTK one, to choose a file.
- `portal.nix` leaves the wallpapers out of the GTK portal, and with them gnome-desktop, GTK 4 and
  a voice, 175 MiB (measured): no program sets the wallpaper through it. No cache has this build:
  when its inputs change the machine compiles it, in 11 s, with 353 MiB of tools until the
  cleanup, 82 to download, not 63 (measured). It sets the whole list, by `mkForce`: a slice's
  test refuses an overlay. A unit test fails when NixOS brings another portal.
- When that portal no longer takes or builds with gnome-desktop, the evaluation stops, naming the
  file; a flag Meson no longer knows stops the build, `Unknown option` (trial).
- `extras.nix` took vader from 4034 MiB to 3112, against 2514 without a desktop
  (measured):
  - the 8 font packages of NixOS (`fonts/packages.nix`). The person sees the font of the
    home alone (ADR 0064); DejaVu Sans, inside fontconfig, stays the last resort of `root`;
  - the speech synthesis (`speechd`);
  - Xwayland, the X server for old programs. Without the program Hyprland does not start
    one (`XWayland.cpp` of 0.57.2);
  - the start at login of each program in `/etc/xdg/autostart`: what starts is said here,
    not by a package.
  Each is a `mkDefault` of NixOS: a plain value turns it off.
- Verified in a VM: login, Hyprland, exit to the console, no failed unit, none of the
  programs above. It draws without 3D, which its wiki wants.
- The unit tests read the portals and what `extras.nix` turns off. The VM test of a host
  checks Hyprland with a monitor, no gnome-desktop, one GRUB (`claude_docs/code/tests/vm.md`).

## When another setting is worth it

| Setting | When |
| --- | --- |
| `programs.hyprland.withUWSM` | to limit the memory or the CPU of each program. Its wiki calls it for advanced users, with quirks of its own |
| `programs.xwayland.enable = true` | a current program that still needs X11, such as Steam: to look at again with the games |

## Rejected

| Option | Why not |
| --- | --- |
| One slice for each window manager | two could be on at once; the type of `monad.desktop.compositor` allows one |
| Hyprland built without X11 (`programs.hyprland.xwayland.enable = false`) | another build, not in the cache of NixOS: it would be compiled at every update. Without the Xwayland program it does not start one anyway |
| Hyprland from its own flake | the development version, with a lock and a cache of its own |
| Only the package of Hyprland, without the module of NixOS | no portals, so no shared screen |

## Open points

- Not tested: real hardware, NVIDIA, more monitors, sharing the screen.
- There is no lock screen yet: a machine left alone stays open. `start-hyprland` starts a killed
  Hyprland again, closed if it was, but without the settings of the person; killed too, it leaves the
  shell of its login open (trial). ADR 0173 decides what replaces it; the code is still to write.
- A role with this slice and without the audio one still gets PipeWire, with ALSA:
  `graphical-desktop.nix` turns it on with any desktop. It stays: the portal of Hyprland
  shares the screen through it.
