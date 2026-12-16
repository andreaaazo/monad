<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Keyboard

## Files

| File | What it holds |
| --- | --- |
| `options.nix` | the options |
| `layout.nix` | the layout, for the passphrase of the disk and for the login |

## How it works

- `modules/keyboard/`: the layout printed on the keys of the machine, from the
  workstation setting `keyboardLayout` (`monad.keyboard.layout`). It is a
  layout, not a keyboard: two machines can have the same one. It is a setting
  of the role and not a field of the contract, because a server is used over
  SSH, where the layout is the one of the client (the user decided).
- The name is the one of XKB (`us`, `ch`), which Hyprland uses too.
  `console.useXkbConfig` derives the keymap of the console from it, so there is
  one name and no table of ours. It does not enable the X server.
- The type checks the shape only. A layout that does not exist is refused by
  `ckbcomp` when the system is built ("Can not find file "symbols/…""), so
  `task check` does not see it, as with the time zone. With `console.keyMap`
  alone NixOS builds a system with any name, without a word (tried).
- There is no option for a variant, such as `fr` of `ch`: nobody needs one yet,
  and `ckbcomp` only warns about a variant that does not exist. Whoever adds it
  adds its check.
- Verified in a VM with UEFI: a passphrase with y, z, `-`, `?` and `ö` typed in
  Plymouth on the keys of a Swiss keyboard, then y and z at the login.

## Open points

- Plymouth shows the path of the keymap in the store under the prompt, where the
  name of the layout should be. It is up to the theme: to fix with it.
- A layout for each keyboard comes with Hyprland, which sets it by the name of
  the device (`hl.device` with `kb_layout`, in the pinned 0.57.2). The list goes
  in the workstation role, once for every machine, by name and never by
  Bluetooth address: the repo is public. Before the desktop, Linux has one
  layout for all the keyboards, and Bluetooth is not up at the passphrase.
