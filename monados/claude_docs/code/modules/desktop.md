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
| `portal.nix` | the portal without what it never uses, the GTK one without its wallpapers |
| `tests.nix` | its unit tests |
| `vm-test/` | a file chosen in a window, the screen shared |

## How it works

- `modules/desktop/`: the window manager, from the workstation setting `desktop`
  (`monad.desktop.compositor`). The user wants a second one to choose, not there yet: a value of
  the type and a file with its name.
- The slice holds only what the system must do (the user decided). What belongs to the
  person goes to the home slice (`claude_docs/code/modules/home.md`). The keys and the look
  are still those of the example of Hyprland: `SUPER+Q` opens kitty, `SUPER+M` exits.
- The login of the first console is the desktop, which the home runs and the slice asserts, and ends
  with it (ADR 0173). Started by a login manager, it would assert that instead.
- `programs.hyprland` is the module of NixOS, with Hyprland 0.57.2. It brings two portals: Hyprland's, to share the screen, and the GTK one, to choose a file.
- `portal.nix` leaves the wallpapers out of the GTK portal, and with them gnome-desktop, GTK 4 and
  a voice, 175 MiB (measured): no program sets the wallpaper through it. The machine compiles it when
  its inputs change, in 11 s, with 353 MiB of tools until the cleanup, 82 to download, not 63
  (measured). It sets the whole list, by `mkForce`: a unit test fails when NixOS brings another.
- It copies the portal itself without flatpak, ostree, geoclue and umockdev, which only a variable of its
  wrapper names, none of its programs: ModemManager, GnuPG and a second systemd go too, 139 MiB
  at rest, none of download (measured). A copy, with `lighter` (ADR 0261), by an overlay: NixOS has no option for
  this package. The GTK portal stays on the whole one, so it compiles no more often.
- When that portal no longer takes or builds with gnome-desktop, the evaluation stops, naming the
  file; a flag Meson no longer knows stops the build, `Unknown option` (trial).
- `extras.nix` took vader from 4034 MiB to 3112, against 2514 without a desktop
  (measured):
  - the fonts of NixOS (`fonts/packages.nix`). The person sees the font of the
    home alone (ADR 0064); DejaVu Sans, inside fontconfig, stays the last resort of `root`;
  - the speech synthesis (`speechd`);
  - Xwayland, the X server for old programs. Without the program Hyprland does not start
    one (`XWayland.cpp` of 0.57.2);
  - the start at login of each program in `/etc/xdg/autostart`.
- The VM test of a host checks Hyprland with a monitor, both portals, nothing of what is left out, one
  GRUB (`claude_docs/code/tests/vm.md`).

## When the desktop no longer starts

1. The first console asks for a login again, each time: `Ctrl+Alt+F2`, and a login on the second
   gives a shell.
2. `Hyprland` says there why it falls. `nh os rollback` goes back to the version before; then
   `exit`, `Ctrl+Alt+F1`, and a login (trial).
3. When no console answers, restart: within 2 seconds choose an older version in the menu of GRUB,
   under "All configurations". Then `nh os rollback`, or the next restart starts the broken one.

## When another setting is worth it

| Setting | When |
| --- | --- |
| `programs.hyprland.withUWSM` | to limit the memory or the CPU of each program |
| `programs.xwayland.enable = true` | a current program that still needs X11, such as Steam |

## Rejected

| Option | Why not |
| --- | --- |
| One slice for each window manager | two could be on at once; the type of `monad.desktop.compositor` allows one |
| Hyprland built without X11 (`programs.hyprland.xwayland.enable = false`) | another build, compiled at every update; without the Xwayland program it starts none anyway |
| Hyprland from its own flake | the development version, with its own lock and cache |
| Only the package of Hyprland, without the module of NixOS | no portals, so no shared screen |

## Open points

- Not tested: real hardware, NVIDIA, more monitors; the window that picks a shared screen.
- A shared screen that stands still sends no frame until something moves (its `Screencopy.cpp`).
- There is no lock of the screen (the user decided, ADR 0177).
- A role with this slice and without the audio one still gets PipeWire, with ALSA:
  `graphical-desktop.nix` turns it on with any desktop. It stays: the screen is shared through it.
