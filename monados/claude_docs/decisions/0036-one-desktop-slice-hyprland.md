<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0036. One desktop slice, with the Hyprland of nixpkgs through the module of NixOS

- Status: Accepted
- Date: 2026-12-13
- Area: `modules/desktop`
- Decided by: Claude, approved by user

## Context

The user wants to choose between Hyprland and a second window manager, one at a time.

## Decision

- One slice and `monad.desktop.compositor`; a new window manager is a value of the type
  and a file with its name.
- `programs.hyprland` of NixOS with the Hyprland of nixpkgs. What NixOS adds to every
  desktop is turned off in `extras.nix`.
- Details: `claude_docs/code/modules/desktop.md`.

## Rejected

| Option | Why not |
| --- | --- |
| One slice for each window manager | two could be on at once; the type of `monad.desktop.compositor` allows one |
| Hyprland built without X11 (`programs.hyprland.xwayland.enable = false`) | another build, not in the cache of NixOS: it would be compiled at every update. Without the Xwayland program it does not start one anyway |
| Hyprland from its own flake | the development version, with a lock and a cache of its own; nixpkgs has the last release |
| Only the package of Hyprland, without the module of NixOS | no portals, so no shared screen; the module is the supported way |
