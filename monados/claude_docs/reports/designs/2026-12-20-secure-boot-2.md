<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of Secure Boot, 2026-12-20

- Budget: 1600 words (the user decided, 2026-12-20)
- Skill: /progetta
- Commit: a2a46b1, with `claude_docs/reports/reviews/2026-12-20-design-secure-boot.md`

## Summary

- GRUB stays, with its theme: under Secure Boot the firmware checks GRUB and the kernels
  against a key of the machine, GRUB checks every file it reads against a GPG key, and
  Windows is chosen from the firmware's menu.
- The installer makes both keys in `${monad.persistence.root}/keys/sbctl`, and enrolls in
  Setup Mode beside every key the PC trusts; a written step takes ours out.
- In `modules/boot/`, `installer/`, `installer/vm-test/`, `core/vm.nix` and the steps of
  the release. Level: full: the keys of the firmware are a one-way door.

Setup Mode: a firmware with no platform key (PK), which enforces nothing. Lockdown: the
mode GRUB enters under Secure Boot, where it loads a kernel, a font or another program
only once a verifier approves it (GRUB 2.14, `kern/lockdown.c`).

## Goals

The spec's requirements but R8 and R11:

| Requirement | Test, level | Where |
| --- | --- | --- |
| R1, R2, R12, R13, R15 | `test:iso` on OVMF with Secure Boot, VM | CI |
| R5, R6 | Go unit tests of the plan of enrollment | the PC |
| R6, R9, R14 | `test:host`, on an OVMF with no Secure Boot | CI |
| R3, R4, R7, R10 | by hand, by the steps of the release | the ASUS |

- R10 stays out of the VM test, which does not drive the firmware's boot menu.
- Asked on 2026-12-20: the loader, "GRUB, Windows from the firmware" (ADR 0030); R15,
  "you know": choice 4.
- The review's findings: 1 and 2, choice 2; 3, 5, 6 and 15, choice 3; 4, choices 3 and
  4; 7, 8, 9 and 13, Tests; 11, Plan 1. Gone with GRUB (ADR 0030): 10, no Windows entry
  under Secure Boot; 12, the benchmark starts no loader; 14, `fwsetup` stays, since
  `efifwsetup.c` names no lockdown.

## Non-goals

- R8 under Secure Boot: GRUB would need our GPG signature on Windows' loader
  (`kern/lockdown.c`, the trial of `boot.md`), and the user put the theme first (ADR
  0030); with Secure Boot off the entry stays.
- R11 (ADR 0025); kernel lockdown, TPM, a firmware password: `/security-analizza`.
- The maker's PK put back from `PKDefault`: a PK is written only with a key, even in Setup
  Mode (efitools 1.9.2, `efi-updatevar.c`).

## Choices

Weights: Secure 3, Resilient 3, Essential 2, Agnostic 2, Reversible 2; ADR 0030 is a
constraint. The critique of each: PENDING, by `/revisiona`.

### 1. GRUB, signed by the machine, checked by GPG under lockdown

- `extraGrubInstallArgs`: `--pubkey=${root}/keys/sbctl/grub.pub`, `--disable-shim-lock`,
  `--modules=pgp gcry_rsa gcry_sha512`, passed to `grub-install` (`install-grub.pl`;
  `util/grub-install-common.c`); reproduced with `grub-mkimage`.
- A key in the image turns `check_signatures` to `enforce` (`commands/pgp.c`); the first
  lines of `grub.cfg` set it back to `no` when `$lockdown` is not `y`, so with Secure Boot
  off GRUB runs as today, Windows' entry included.
- `extraInstallCommands`: sbctl signs GRUB's image and each kernel on the ESP; GPG signs
  every file GRUB reads there, `grub.cfg`, modules, fonts, the theme, kernels and initrds;
  reproduced, "Good signature".
- Rejected: Limine and a borrowed shim (ADR 0030); `grub-mkstandalone` outside the
  module, the trial of `boot.md`, which leaves NixOS' installer.
- Workaround (principle 8): nixpkgs has no Secure Boot for GRUB (`grub.nix`).
- Risks: a file left unsigned stops the start even with Secure Boot off; `test:iso` and
  `test:host` start each version.

### 2. The keys: at the root of the persistence slice

- The installer makes `${root}/keys/sbctl` at 0700, beside the machine's other keys
  (`modules/disks/keys.nix`, ADR 0028), then `sbctl --config <file> create-keys`
  (reproduced, keys at 0400) and a signing GPG key, exported to `grub.pub` (reproduced).
- The boot slice passes the same file to sbctl through `--config`, so the chroot of
  `nixos-install`, whose `/etc` is empty (ADR 0009), signs too; `/etc/sbctl/sbctl.conf`
  serves the owner.
- Rejected: `monad.persistence.directories` (ADR 0011); `--export` (review, finding 2).
- Test override: the images of `core/vm.nix` and `test:host` make throwaway keys first.

### 3. The enrollment: planned before the erase, done last

| State before the erase | Plan |
| --- | --- |
| no `SetupMode` | no Secure Boot, as today (R6) |
| `SetupMode` 0 | the steps, or Secure Boot off on a yes (R5) |
| db or dbx empty | stop: restore the factory keys, then delete the PK |
| KEK lacks Microsoft's KEK 2023 | add that one key with `--custom` |

- After the system and the keys: KEK, db and dbx copied into `${root}/keys/sbctl/backup` (Go,
  standard library), then `sbctl enroll-keys --append [--custom] --ignore-immutable`.
- `--append` keeps every certificate; `--custom` adds the DER files of
  `keys/custom/KEK/` (`certs.go`), here Microsoft's KEK 2023 from sbctl's source, which
  Windows Update needs; go-uefi clears the immutable flag as it writes (`attributes.go`).
  A failure leaves Setup Mode, and a system that starts.
- Rejected: db alone with the maker's PK, which needs a firmware that restores its PK
  alone (finding 15); `--microsoft`, which doubles the certificates present (reproduced on
  the ASUS) and adds third-party CAs (principle 16); `export-enrolled-keys`, refused by
  landlock and blind to dbx (reproduced); `--firmware-builtin`, which puts db back but not
  dbx.

### 4. The way back, R15 (ADR 0031)

1. From monadOS, `sbctl reset --partial db --cert-files <ours>`, then KEK with ours and
   any KEK 2023 we added: both equal the backup; dbx was never written.
2. To give the PK back: the firmware's "restore factory keys", which also restores its
   dbx: 832 bytes of revocations fewer on the ASUS (verified), until Windows Update adds
   them again (inferred).

## Conflicts

- Secure against the look: the look wins (ADR 0030); Secure keeps the firmware's check.
- Essential against the look: a workaround.

## Pre-mortem

1. A signing step misses a file: the next start stops; `test:iso` starts after a switch.
2. The key folder lost: the switch stops, older versions start.
3. A firmware with no "delete the PK": the installer stops before the erase.

## Doors and blast radius

- Increment 1: two-way while Secure Boot is off.
- Increment 2: one-way on each PC. Migration: the steps. Backup: `${root}/keys/sbctl/backup`
  and the factory keys. Test: R15 in `test:iso`. Radius: that PC's start and Windows.

## Surface

- Each machine trusts its two keys in `${root}/keys/sbctl`, root only: whoever reads them signs
  what it starts; `/security-analizza`. Test: R13 in `test:iso`.
- The system and the ISO gain sbctl and GnuPG.

## Data and code

One configuration; the keys are made on the machine.

## Tests

- Nix unit, on the PC: the arguments of `grub-install`, the lockdown guard and Windows'
  entry inside it, `--config` in the signing step.
- Go, on the PC: each row of the plan, with the exact arguments of sbctl; the backup.
- VM, in CI, one run on OVMFFull, `smm=on` and the secure pflash (`qemu-vm.nix`); its
  variables made by `virt-fw-vars --enroll-redhat --microsoft-kek 2011 --microsoft-db all
  --sb`, then `-d PK` (reproduced): a maker's PK and KEK, no KEK 2023. After the install:
  Secure Boot on; KEK holds Red Hat's, Microsoft's 2011 and 2023 and ours, each once; keys
  0400; a second version built on the ISO, then the older one from GRUB's menu (R2); R15:
  db and KEK equal the backup, then GRUB refused.
- Cost: no second install; one small build and four starts more, about ten minutes
  (inferred); GnuPG grows the ISO: `release:build` prints its margin.

## Plan

1. Signatures, with Secure Boot off: `modules/boot/loader.nix` (arguments, guard,
   signing step), sbctl and GnuPG, the keys made by the installer, the override of
   `core/vm.nix`; docs `boot.md`, `installer.md` (the manual path), `core.md`; ADR 0030.
2. Enrollment: the plan before the erase, the backup, "enroll the keys", the steps of
   `scripts/release/publish` (BitLocker, R10, R15), `test:iso` on OVMFFull; ADR 0031.

## Rollout

- Each increment in the Sunday release; no machine runs monadOS today.
- After it: `bootctl status`, `sbctl status`, `sbctl verify`. Signal back: no menu of
  GRUB; the firmware's boot menu, then R15.

## To decide

1. Increment 2, the one-way door, with its plan. Recommendation: yes. Answer: yes (ADR
   0031).
2. The budget of this report. Answer: 1600 words.

## Independent design

- Same: the keys at the root with `--config`, `--ignore-immutable`, the Go backup, one run
  with Secure Boot, a second version built on the ISO.
- Changed after it: `--custom` with Microsoft's KEK 2023 alone; a fixture with no KEK
  2023, so the test fails when that step is dropped.
- Kept mine: R15 by `sbctl reset` of what we added, which keeps dbx, where it chose the
  factory keys; R10 by hand, since it names no way to choose the ISO in the VM; no link of
  `/var/lib/sbctl`, which GRUB does not need.
- It designed for Limine, before the user chose GRUB.

## Independent critique

- Level: full, because the keys of the firmware are a one-way door in `modules/boot/` and
  `installer/`.
- Plan: `Plan`, in "Independent design". Cost: 238,270 tokens, 14 minutes.

No critic ran: the critics of `/revisiona` read the design.

## Sources

- nixpkgs `23bf3288`, with `nix` on 2026-12-20: `grub.nix`, `install-grub.pl`,
  `nixos-enter.sh`, `qemu-vm.nix`, `OVMF/package.nix`; run in scratch: `grub2_efi`
  (GRUB 2.14), `gnupg` 2.4.9, `sbctl` 0.18, `virt-firmware` 25.12, `OVMFFull.fd`; read:
  `efitools.src` 1.9.2.
- GRUB 2.14 from `grub2.src`: `kern/lockdown.c`, `kern/efi/sb.c`, `commands/pgp.c`,
  `commands/efi/efifwsetup.c`, `util/grub-install-common.c`.
- With `gh`, 2026-12-20: sbctl 0.18 `create-keys.go`, `enroll-keys.go`, `reset.go`,
  `export-enrolled-keys.go`, `util.go`, `certs/certs.go`, `config/config.go`, `main.go`;
  go-uefi `69fb7dba` `attributes.go`.
- The ASUS, read only, 2026-12-20: efivars PK, KEK, db, dbx and their defaults, `lsattr`,
  and `sbctl --export esl` as a user.
- Not verified: these arguments through NixOS' installer under Secure Boot (increment 1's
  VM test); `sbctl reset` and `--custom` on a firmware; whether Windows Update adds dbx
  back after the factory keys; whether Windows minds the owner GUID of the KEK 2023 we
  add.
