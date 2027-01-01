<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Boot

- Budget: 1100 words (the user decided, 2026-12-21)

## Files

| File | What it holds |
| --- | --- |
| `options.nix` | the schema |
| `keys.nix` | the keys |
| `loader.nix` | GRUB as NixOS writes it, the entries, the hooks of the seal, the assertions |
| `server.nix`, `menu.nix`, `mirror.*`, `hook.nix` | `claude_docs/code/modules/boot/server.md` |
| `guard.nix`, `program/` | `claude_docs/code/modules/boot/guard.md`, `way-back.md` |
| `seal.nix`, `seal.sh` | the seal, which signs what GRUB reads |
| `image-modules.nix` | the modules inside our GRUB, read by the seal and the VM test |
| `grub/` | `early.cfg`, inside our image; `boot.cfg`, which picks a menu; `slot.cfg`; `server.cfg`: `claude_docs/code/modules/boot/turn.md` |
| `splash.nix` | Plymouth |
| `switch.nix` | the lock of a switch, root's alone |
| `tests.nix` | the unit tests |
| `seal-test.nix`, `seal-test/` | every cut of the seal, and `entry`, in eight runs |
| `vm-test/` | `test:slice`: cuts of an update |

## How it works

- GRUB by UEFI, a server's by BIOS too (`boot/bios.md`); Plymouth after the choice
  (the user decided), the prompt included (trial).
- `configurationLimit = 3` (the user decided), `monad.boot.versions` for the Nix slice
  (`claude_docs/code/modules/nix.md`).
- The kernels go to the ESP, since GRUB cannot read the encrypted disk: 48 MiB
  per generation for vader (measured).
- `timeout = 2`: the menu was the longest wait (trial).
- `Windows`, our entry, with Secure Boot off only (`pgp.c` wants a `.sig` beside
  `bootmgfw.efi`).
- Assertions refuse an unmounted ESP, and one where NixOS does not write GRUB's files
  (`mirroredBoots`); the keys need
  persistence on.
- `UseSimpledrm=1`: without it Plymouth waits 8 seconds for the graphics driver, kept
  out of the initrd; the benchmark holds it.
- NixOS's themes, until our look is approved. `font` from
  our GRUB: NixOS's adds 36 MiB.

## The seal

- `efiSupport = false`: NixOS writes the menu, the kernels and the theme, and installs no
  GRUB (ADR 0045). `extraPrepareConfig` puts the store on the disk (ADR 0130) and deletes
  the menu's signature, before NixOS renames the new menu; `extraInstallCommands` runs the
  seal on the `boot.json` of `$1`, the version NixOS starts first
  (`install-grub.pl:19,567,618`).
- NixOS deletes every unlisted file of `/boot/kernels`, signatures too, before any hook
  (`install-grub.pl:671-675`).
- Its steps, each synced; a file is written beside and renamed, a slot signed last:
  - `files`: syncs the store again, since Perl ignores the hook's failure; sbctl signs
    each kernel again from it, other files of `kernels/` come back from it when they
    differ, GnuPG signs all but the menu;
  - `commit`: checks the signatures of every file `files` signs, then signs the menu;
  - `slot`: a damaged slot, else the one of the lower serial, takes the default version
    whole and the next serial, in its signed `parameters`, a block of GRUB made first: past 1024
    bytes the slot stays; one that holds it whole takes only the serial;
  - `image`: our GRUB, signed, at `EFI/monados` and the removable path, built each time,
    since equal inputs give equal bytes (trial), and written only when it, `boot.cfg` or
    a key changed, or a copy differs from the hash that ends `EFI/monados/inputs`, as the
    installer checks;
  - `entry`: one entry `monadOS`, on the ESP's partition, when `canTouchEfiVariables`;
    `lsblk` asks blkid, since `nixos-install` hides udev's database.
- `commit`, `slot` and `image` read back from the disk, the cached pages dropped
  (`dd iflag=nocache`): kernels before the menu is signed, GRUB before it replaces
  the old one; a menu or slot that reads wrong loses its signature: another set starts, the
  switch fails.
- The image holds `early.cfg`, the GnuPG key, `--disable-shim-lock` and the command line
  (ADR 0048). `early.cfg` runs in GRUB's core parser, which knows no comment and
  no `if`, on the disk GRUB started from (`kern/main.c:119-223`): it reads
  `monados/boot.cfg`, else a slot, else `exit` to the firmware's next entry.
- `boot.cfg` turns the signatures off when `$lockdown` is not `y`, then reads the menu,
  else the slot of the higher serial, then the other.
- A slot keeps its folder in `$slot`, since GRUB restores `config_directory` before an
  entry runs (`normal/main.c:189-196`); its timeout comes in `parameters`.
- The keys, under `monad.boot.keys`, root only: sbctl's, and GnuPG's RSA 4096 without a
  passphrase, since GRUB reads no ed25519. The installer makes and enrolls them;
  the seal stops GnuPG when it ends. `/etc/sbctl/sbctl.conf` gives them to the person's
  `sbctl`, for `installer/README.md`.
- The slice refuses `boot.initrd.secrets`: a slot starts bootspec's initrd alone.

## Why GRUB

- Its look (the user decided): `theme.txt` places every element, one icon per entry, any
  font, transparent images (trial); it animates only the countdown, so Plymouth does.

## Tests

- `test-seal` cuts after every step and before every rename, and checks which version
  starts; each file synced before its rename; damaged files, a wrong byte, other seals or keys,
  the exit codes; `entry`, with stand-ins. In memory, since each step syncs.
- `test:slice` installs from a second VM beside a clone of the ESP signed by the same
  key; then, Secure Boot on and off: each cut after `sync`, the slot of the higher
  serial, an older version through the submenu (`next_entry`), and on, a stale entry. It
  checks the menu's `insmod` against `image-modules.nix` (`vbe` aside), and
  fails on GRUB's errors.

## Benchmark

- `task bench:boot`: Plymouth as NixOS turns it on against the slice.
- The prompt: the screen still for 12 seconds, then changed by a key.
- The limit, over three starts: a median at least 6 seconds before the default's.

## Rejected

| Option | Why not |
| --- | --- |
| Limine | the look of GRUB (the user decided, ADR 0030), at 138 MiB against 13 |
| `grub-install`, signed after | no signed set while it signs (ADR 0045) |
| A GRUB patched for animations | not maintained since 2023 |
| lanzaboote | built on systemd-boot |
| `useOSProber` | it looks at the rebuild, not at boot |
| A password for GRUB | typed at every edit and rollback (ADR 0048) |
| `--disable-cli` | it edits NixOS's menu (ADR 0048) |
| `default = "saved"` | starts an old generation silently |

## Open points

- `grub-reboot` with Secure Boot on: GRUB refuses the unsigned `grubenv` until the next
  rebuild (inferred, a non-goal). After a signed `next_entry` the default starts next
  (trial).
- While the menu is unsigned, a damaged newest slot starts nothing (trial). A cut between
  the renames of `boot.cfg` and its signature starts slot `a`, maybe the older.
- Not tested: real hardware, firmware with no next entry, NVIDIA, Windows.
