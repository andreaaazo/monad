<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Boot

- Budget: 1100 words (the user decided, 2026-12-21)

## Files

| File | What it holds |
| --- | --- |
| `options.nix` | the schema: the switch, `keys`, the assertion of persistence |
| `loader.nix` | GRUB as NixOS writes it, the entries, the hooks of the seal, the assertions |
| `seal.nix`, `seal.sh` | the seal, which signs what GRUB reads |
| `image-modules.nix` | the modules inside our GRUB, read by the seal and the VM test |
| `grub/` | `early.cfg`, inside our image; `boot.cfg`, which picks a menu; `slot.cfg` |
| `splash.nix` | Plymouth |
| `tests.nix` | nix-unit: the assertions and what GRUB needs |
| `seal-test.nix` | every cut of the seal, and `entry` |
| `vm-test/` | `test:slice`: cuts of an update |

## How it works

- `monad.boot.enable`, on in the workstation; a server may want another loader.
- GRUB, UEFI only, and Plymouth after the choice (the user decided): it covers the rest,
  the prompt for the passphrase included (trial).
- `configurationLimit = 3` (the user decided), which the Nix slice reads to never delete
  a generation of the menu (`claude_docs/code/modules/nix.md`).
- The kernels go to the ESP, since GRUB cannot read the encrypted disk: 48 MiB
  per generation for vader (measured).
- `timeout = 2`: the menu was the boot's longest wait (trial).
- `Windows`, our entry, with Secure Boot off only (`pgp.c` wants a `.sig` beside
  `bootmgfw.efi`); GRUB looks for it at each boot.
- `Firmware` opens the firmware's settings, `fwsetup`.
- Assertions refuse an unmounted ESP, and one where NixOS does not write GRUB's files
  (`mirroredBoots`); the keys need persistence on.
- `grub.enable` needs no `mkForce`: the perlless profile sets it with `mkDefault`.
- `UseSimpledrm=1`: without it Plymouth waits 8 seconds for the graphics driver, which
  the graphics slice keeps out of the initrd; the benchmark holds it.
- NixOS's themes, until monadOS's look is approved.

## The seal

- `efiSupport = false`: NixOS writes the menu, the kernels and the theme, and installs no
  GRUB (ADR 0045). `extraPrepareConfig` deletes the menu's signature before NixOS renames
  the new menu; `extraInstallCommands` runs the seal on the `boot.json` of `$1`, the
  version NixOS starts first (`install-grub.pl:19,567`).
- NixOS deletes every unlisted file of `/boot/kernels`, signatures included, before any
  hook (`install-grub.pl:671-675`): the menu's old signature would vouch for unsigned
  kernels.
- Its steps, each synced; a file is written beside and renamed, a slot signed last:
  - `files`: sbctl signs each kernel again from the store, other files of `kernels/`
    come back from it when they differ, GnuPG signs all but the menu;
  - `commit`: checks the signatures of every file `files` signs, then signs the menu;
  - `slot`: the slot of the lower serial takes the default version whole and the next
    serial, in its signed `parameters`; a slot that holds it takes only the serial;
  - `image`: our GRUB, signed, at `EFI/monados` and the removable path, rebuilt when the
    seal or a key changes;
  - `entry`: one entry `monadOS`, on the ESP's partition, when `canTouchEfiVariables`;
    `lsblk` asks blkid, since `nixos-install`, run by `test:host`, hides udev's database.
- The image holds `early.cfg`, the GnuPG key and `--disable-shim-lock`; the command line
  stays (ADR 0048). `early.cfg` runs in GRUB's core parser, which knows no comment and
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
- About 138 MiB in the closure against 13 for Limine, partly Perl
  (`claude_docs/code/core.md`).

## Tests

- `test-seal` cuts after every prefix of the steps and checks which version starts;
  also four versions in a row, a kept or missing signature, changed or swapped files,
  other seals or keys, the exit codes; and `entry`, with stand-ins of its programs.
- `test:slice` installs from a second VM beside a clone of the ESP signed by the same
  key; then, Secure Boot on and off: each cut after `sync`, the slot of the higher
  serial, an older version through the submenu (`next_entry`), and with it on, a stale
  entry. It reads the version and its source in `/proc/cmdline`, checks the menu's
  `insmod` against `image-modules.nix` (`vbe` aside), and fails on GRUB's errors,
  which the serial console shows only until `gfxterm` (`install-grub.pl:359`). The ESP's
  `mkfs` and `mount` run with udev held: untyped, always red (trial).

## Benchmark

- `task bench:boot`, about 3 minutes: Plymouth as NixOS turns it on against the slice,
  with `/boot` and `/persist` in memory.
- The prompt is there when QEMU's screen holds still for 12 seconds and a key then
  changes it; a key typed before is lost.
- The limit: over three starts each, the median of the slice is at least 2 seconds before
  the default.

## Rejected

| Option | Why not |
| --- | --- |
| Limine | the look of GRUB (the user decided, ADR 0030) |
| `grub-install`, signed after | no signed set while it signs (ADR 0045) |
| A GRUB patched for animations | not maintained since 2023 |
| lanzaboote | built on systemd-boot |
| `useOSProber` | it looks at the rebuild, not at boot |
| A password for GRUB | typed at every edit and rollback (ADR 0048) |
| `--disable-cli` | it edits NixOS's menu (ADR 0048) |
| `default = "saved"` | an old generation would start again silently |

## Open points

- `grub-reboot` with Secure Boot on: GRUB refuses the unsigned `grubenv` until the next
  rebuild signs it (inferred; a non-goal of the spec). After a signed `next_entry` GRUB
  rewrites it, and the default starts next (trial).
- The VM test never cuts within a write.
- Not tested: real hardware, a firmware that tries no next entry, NVIDIA, a real Windows.
