<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of Secure Boot, 2026-12-20

- Budget: 1500 words (the user decided, 2026-12-20)
- Skill: /progetta
- Commit: a2a46b1, with `claude_docs/reports/reviews/2026-12-20-design-secure-boot-2.md`

## Summary

- NixOS keeps writing GRUB's menu, kernels and theme, and installs no GRUB; monadOS
  installs one signed image of GRUB, whose config reads the menu only when its signature
  holds, and else one of two fallback slots signed whole.
- Each update removes the menu's signature first, signs every file, commits by signing
  the menu last, then renews the older slot: at every moment a signed set starts.
- In `modules/boot/`, `installer/`, the tests and the steps of the release. Level: full:
  the keys of the firmware are a one-way door.

Lockdown: GRUB's mode under Secure Boot, where only verified files load
(`kern/lockdown.c`). A slot: a folder that holds one version whole, signed.

## Goals

The spec's requirements but R8 under Secure Boot and R11 (ADRs 0025, 0030), and the
owner's answer of 2026-12-20: GRUB and its theme kept, native first, else one image of
ours; VM tests that cut an update, Secure Boot on and off.

| Requirement | Test, level | Where |
| --- | --- | --- |
| Each cut leaves a set | unit: every prefix of the steps on a fake ESP | `test:unit` |
| R2, R6, R9, R14, the cuts | VM test of the boot slice, Secure Boot on and off | CI |
| R1, R10, R12, R13, R15 | `test:iso` on OVMF with Secure Boot | CI |
| R5, the reinstall | Go unit tests of the plan | the PC |
| R3, R4, R7 | by hand, by the steps of the release | the ASUS |

- Wholly native is impossible: GRUB reads each signature beside its file (`pgp.c:831`),
  `install-grub.pl` deletes them before any later hook (`:667-675`), and `grub-install`
  takes no early config of ours.
- The review's findings: 1, 5, 9 and 14, choices 1 and 2; 2, 6, 7 and 13, choice 4; 3,
  choice 3; 4, `--disable-cli`, which also locks the editor (`auth.c`); 8, 10 and 12,
  Tests; 11, Conflicts; 15, `fswrapper.go`.

## Non-goals

- The rest as the second design (ADRs 0025, 0030).

## Choices

Weights: Resilient 3, Secure 3, Essential 2, Agnostic 2, Reversible 2; ADR 0030 and the
owner's answer are constraints.

### 1. NixOS writes the menu; monadOS writes GRUB

- `efiSupport = false`, `device = "nodev"`: `install-grub.pl` writes `grub.cfg`, the
  kernels (each by a rename, `copyToKernelsDir`) and the theme, and runs no
  `grub-install` (`:757-760`); the menu tests `${grub_platform}` itself (`:338`).
- The image, at `/EFI/monados/grubx64.efi` and at the removable path: `grub-mkimage -c
  early.cfg --pubkey grub.pub --disable-shim-lock --disable-cli`, the modules the menu
  loads inside; built when GRUB, `early.cfg` or the key change, signed as `.new`, synced,
  renamed; the removable copy after.
- `early.cfg`, read by GRUB's core parser, which runs no `if` (reproduced): `configfile`
  our `boot.cfg`, then slot a, slot b, then `exit` to the firmware's next entry.
- `boot.cfg`, a constant of the slice, signed: unless `$lockdown` is `y`,
  `check_signatures=no`, so Secure Boot off runs as today, Windows' entry included; then
  NixOS's menu, else the slots.
- Reproduced in QEMU 10.2.1 on OVMFFull, our keys enrolled: a signed menu starts; a
  changed or unsigned one falls to the slot; Secure Boot off, the menu; `--disable-cli`
  too.
- Rejected: `grub-install` (review, finding 1); option 2, one image with the menu inside,
  which NixOS would no longer write; the early config choosing by `[ -s ]`, which the core
  parser does not run (reproduced).
- Risk: the image's two copies assume the firmware tries the next entry (inferred).

### 2. The seal, around `install-grub.pl`

1. `extraPrepareConfig`, before the rename (`:618`): delete `grub/grub.cfg.sig`, so a
   menu left equal by a rebuild cannot vouch for kernels whose signatures go (`:671`).
2. `extraInstallCommands` (`set -e`): sbctl signs each new kernel into a copy, renamed
   over it; GnuPG signs every file GRUB reads; `syncfs`.
3. `grub.cfg.sig`, by a copy, synced and renamed: the commit.
4. The older slot: its `grub.cfg.sig` removed first; the default version's kernel,
   initrd, theme and font, a constant menu, and its parameters from bootspec in an env
   file GRUB loads checked (`load_env --file`, reproduced: unsigned, it is refused); the
   menu stops on empty parameters; its `grub.cfg.sig` last.
5. The image, when it changed; `gpgconf --kill gpg-agent` (reproduced).

- `extraPrepareConfig`'s exit is ignored (`:619`): a VM cut covers step 1.
- Rejected: copying NixOS's menu into a slot, its paths patched (principle 12); one
  slot, renamed in two steps, briefly none.
- Risk: a slot is about 50 MiB (`boot.md`), two of the ESP's 4 GiB; the slice refuses
  `boot.initrd.secrets`, unused (`grep`), whose initrd differs from bootspec's.

### 3. The keys

`${root}/keys/sbctl` at 0700: sbctl's, made with `--config` (reproduced), and GnuPG's in
`gnupg/`, `rsa4096`, SHA-512: 2.4.9 makes ed25519 by default (reproduced), which GRUB
does not read (`pgp.c`).

### 4. The enrollment (ADR 0046)

- Before the erase, a stop: a KEK or db entry named "Database Key" or "Key Exchange Key",
  sbctl's, or owned by its custom GUID, is a former monadOS.
- KEK 2023 only beside Microsoft's KEK 2011 (principle 16).
- R15: `sbctl reset` of our entries; Microsoft's KEK 2023 stays, said. The factory keys
  only once db equals `dbDefault` (equal on the ASUS).

## Conflicts

- The look against Essential: the look wins (ADR 0030), at the cost of a workaround.
- The README's "Bootloader" holds with Secure Boot off only (ADR 0030).

## Pre-mortem

1. A module the menu loads is missing from the image: the VM test starts the theme.
2. A firmware that tries no next entry: the image changes least often; the steps name
   the removable path.
3. A write lost by the disk's cache: `syncfs` before each commit; the VM cuts with
   writeback off.

## Doors and blast radius

- Increment 1: two-way. Increment 2: one-way, as ADR 0046.

## Surface

- Two keys in `${root}/keys/sbctl`, root only; GRUB's console closed; GnuPG, sbctl and
  efibootmgr in the system; `/security-analizza`.

## Data and code

One configuration; `early.cfg` and `boot.cfg` are files of the slice.

## Tests

- Unit, a derivation `test:unit` builds: the seal run step by step on a fake ESP; after
  each prefix, `gpg --verify` and `sbverify` find a set.
- VM, the boot slice, on OVMFFull with throwaway keys (`virt-fw-vars --set-pk --add-kek
  --add-db --sb`, reproduced) and with Secure Boot off: a second version from a
  specialisation, `switch-to-configuration boot`, a `SIGKILL` at each step through
  `strace` fault injection (its syntax not verified), then `crash()`, then a start whose
  `/proc/cmdline` names the version; a rebuild with no change too.
- `test:iso` on OVMFFull, as the second design, with R10 by `bootindex` and
  `--set-false SecureBootEnable`.
- Go: the keys' arguments, each row of the plan, the stop of a former monadOS.
- Cost: about thirty starts, about 25 minutes in CI (inferred); the ISO's growth,
  measured in increment 1 against the 80 MiB left (`release.md`).

## Plan

1. The seal: `modules/boot/` (`loader.nix`, `early.cfg`, `boot.cfg`, the seal, the
   slots, its unit and VM tests), the keys made by the installer, the override of
   `core/vm.nix`; docs `boot.md`, `installer.md`, `core.md`; ADR 0045.
2. The enrollment, its stops, the steps of the release, `test:iso` with Secure Boot.

## Rollout

- Each increment in the Sunday release; no machine runs monadOS today.
- After it: `bootctl status`, `sbctl verify`; a menu started from a slot shows its name.

## To decide

1. Half native, the hybrid of choices 1 and 2. Recommendation: yes. Answer: yes (ADR
   0045).
2. Increment 2, the one-way door, with its new stops. Recommendation: yes. Answer: yes
   (ADR 0046).
3. The budget of this report. Answer: 1500 words.

## Independent design

- Same: half native; the seal; two slots; the image of ours; `rsa4096`; R15 and the
  other findings.
- Taken from it: the delete before the rename; kernels signed into a copy; `syncfs`;
  slots with a constant menu and an env file; `exit`; `strace` cuts; the prefix test.
- Kept mine: the choice in `boot.cfg`, since the core parser runs no `[ -s ]`
  (reproduced); the removable copy, which survives a firmware that forgets its entries.

## Independent critique

- Level: full, because the keys of the firmware are a one-way door in `modules/boot/` and
  `installer/`.
- Plan: `Plan`, in "Independent design". Cost: 229,448 tokens, 18 minutes.

No critic ran: the design answers a second review, and a work gets at most two (ADR
0034); the user decided its open points.

## Sources

- nixpkgs `23bf3288`, with `nix` on 2026-12-20: `install-grub.pl`, `grub.nix`,
  `bootspec.nix`; GRUB 2.14 from `grub2.src`: `commands/pgp.c`, `loader/efi/linux.c`.
- Run in scratch, 2026-12-20: `grub-mkimage` 2.14, `sbctl` 0.18, `gnupg` 2.4.9,
  `virt-firmware` 25.12, OVMFFull `OVMF-202611`, QEMU 10.2.1 with KVM.
- Not verified: `strace`'s syntax of fault injection; a firmware other than OVMF trying
  the next entry.
