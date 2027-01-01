<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Keyboard

## Files

| File | What it holds |
| --- | --- |
| `options.nix` | the schema |
| `layout.nix` | the layout, for the passphrase of the disk and for the login |
| `tests.nix` | the unit tests: the console in the layout of the host, and the same at the start; a name the type refuses |

## How it works

- `modules/keyboard/`: the layout printed on the keys of the machine, from the workstation
  setting `keyboard.layout` (`monad.keyboard.layout`). It is a layout, not a keyboard: two
  machines can have the same one.
- It is a setting of the role and not a field of the contract, because a server is used
  over SSH, where the layout is the one of the client (the user decided).
- The name is the one of XKB (`us`, `ch`), which Hyprland uses too (the user decided).
  `console.useXkbConfig` derives the keymap of the console from it, so there is one name
  and no table of ours. It does not enable the X server.
- The type checks the shape only (`[a-z]{2,}`). A layout that does not exist is refused by
  `ckbcomp` when the system is built ("Can not find file "symbols/…""), so the
  evaluation does not see it, as with the time zone. With `console.keyMap` alone NixOS
  builds a system with any name, without a word (tried).
- There is no option for a variant, such as `fr` of `ch`: nobody needs one yet, and
  `ckbcomp` only warns about a variant that does not exist. Whoever adds it adds its
  check.
- It is one for all the keyboards until the desktop: Plymouth loads one keymap
  (`ply-device-manager.c` of 26.134.222) and the console has one (`keyboard.c` of Linux
  6.18). A Bluetooth keyboard is not up at the passphrase, since its pairing is on the
  encrypted disk.
- In the desktop each keyboard that the host lists has its own, by name (ADRs 0063, 0069
  and 0070, `claude_docs/code/modules/home.md`); this one is for those not listed.
- So the steps of `installer/README.md` for a secret that somebody saw use a text console: there a word is typed as at the start, but
  for a dead key, as `^` on a Swiss keyboard: the console composes it, and Plymouth drops it, as the initrd has no table of
  `Compose` (`ply-input-device.c`, 26.134.222, and `xkb_compose_table_new_from_locale`; read). So a passphrase is of letters
  with no accent, digits and spaces alone. A password is not read by Plymouth. A server, with no such slice, types on its screen as a US keyboard. Of a recovery passphrase the 16 letters are on the
  same keys in `us`, `ch`, `de`, `fr` and `it`, the hyphen is not (`ckbcomp`), and a start wants it (`cryptsetup.c`).
- A passphrase of letters but `y` and `z`, digits, space, `.`, `,` and `%` is typed on the
  same keys in `us` and `ch` (compared with `ckbcomp`).
- Verified in a VM with UEFI: a passphrase with y, z, `-`, `?` and `ö` typed in Plymouth
  on the keys of a Swiss keyboard, then y and z at the login. The VM test of a host
  compares the console with `/etc/vconsole.conf`, not with the host: a unit test, on a host in `ch`, holds the
  keymap that this file names.

## Rejected

| Option | Why not |
| --- | --- |
| A closed list of layouts | it needs a table of ours from each name to the one of the console; `console.useXkbConfig` does it for any layout (the user decided) |

## Open points

- Plymouth shows the path of the keymap in the store under the prompt, where the name of
  the layout should be. It is up to the theme: to fix with it.
