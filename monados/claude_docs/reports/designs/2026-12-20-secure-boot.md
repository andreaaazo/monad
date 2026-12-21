<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of Secure Boot, 2026-12-20

- Budget: 1500 words (the user decided, 2026-12-20)
- Skill: /progetta
- Commit: a2a46b1, with `claude_docs/reports/specs/2026-12-19-secure-boot.md`

## Summary

- Limine replaces GRUB, signed with keys the installer makes on each machine and enrolls
  beside the firmware's own and Microsoft's, in Setup Mode; Limine checks the kernel and
  the initrd by hash.
- In `modules/boot/`, a field `windows` of the workstation role, a folder kept by
  `modules/persistence/`, `modules/nix/`, `installer/`, and the steps of the release.
- Level: full: the keys of the firmware are a one-way door, in two critical parts.

Setup Mode: a firmware with no platform key (PK), which enforces nothing and accepts any
key. sbctl: the program that makes the keys, enrolls them and signs.

## Goals

The requirements of the spec but R11:

| Requirement | Test, level | Where |
| --- | --- | --- |
| R1, R2, R12, R13, R15 | `test:iso` with Secure Boot, VM | CI |
| R5 | Go unit test of the check before the erase | the PC |
| R6 | `test:iso` as today | CI |
| R3, R4, R7-R10 | by hand, by the steps of the release | the ASUS |
| R14 | none: it yields (ADR 0024) | — |

Asked on 2026-12-20: R11, "out"; the Windows entry, "a host field the installer
derives"; machines installed today, "none".

## Non-goals

- R11, an ISO that starts under the keys of a PC as shipped: it needs a shim of another
  distribution or a key in CI (ADR 0025).
- The theme of GRUB: no design of GRUB keeps Secure Boot and Windows (choice 1).
- Kernel lockdown, TPM, a password of the firmware: not asked; `/security-analizza`.

## Choices

Weights: Secure 3, Resilient 3, Essential 2 (principles 8, 10), Agnostic 2, Reversible
2; ADR 0024 is a constraint. The critique of each: PENDING, by `/revisiona`.

### 1. The boot loader: Limine, by the native options of nixpkgs

| Option | Secure | Resilient | Essential | Windows |
| --- | --- | --- | --- | --- |
| Status quo, GRUB | off (`publish:108`) | as today | as today | yes |
| Limine | kernel, initrd, config by hash (USAGE.md) | fails loud (`command.rs`) | native, tested upstream | through the firmware's entry |
| GRUB, own keys, GPG | yes (trial) | built by hand | workaround (`boot.md`) | refused: GPG for the chainload (`lockdown.c`) |
| GRUB, borrowed shim | kernel only (`sb.c`) | others can revoke | workaround | yes; fonts refused (`sb.c`) |
| lanzaboote | yes | new input, v1.2.0 | out of nixpkgs | another disk only through a shell (`systemd-boot.nix`) |

- Why it wins: the only native option that keeps Windows; it loses the theme, last in
  ADR 0024.
- Runner-up: GRUB with a shim, as Ubuntu; it wins if R11 becomes a must.
- `enableNg`: the Python installer is deprecated (`limine.nix`) and ignores a failed sbctl
  (`limine-install.py`, `subprocess.run`); the Rust one stops (`command.rs`).
- The firmware's setup: the key S (`menu.c`, `reboot_to_fw_ui`).
- Risks: `modules/nix/cleanup.nix` asserts GRUB and reads its limit: it reads
  `limine.maxGenerations`. The ESP keeps three kernels, as with GRUB.

### 2. The keys: made by the installer, kept in `/persist`

- `sbctl create-keys --export` into a folder of the ISO, bound on `/mnt/var/lib/sbctl`
  for `nixos-install`, since `nixos-enter` binds only `/dev`, `/sys`, `/proc`
  (`nixos-enter.sh`); then copied into `/persist/var/lib/sbctl`, made by the activation
  (ADR 0011: the installer makes no folder there). `/var/lib/sbctl` joins the kept
  folders; `autoGenerateKeys` stays off.
- Rejected: `autoGenerateKeys`, which after a lost folder makes keys the firmware does not
  trust (`secure_boot.rs`, inferred); one key in CI (`claude_docs/topics/release.md`); a
  key in the repo (principle 16).
- Risk: the image builder of `core/vm.nix` and `test:host` installs the loader with no
  key (`secure_boot.rs`): their machines turn `autoGenerateKeys` on, a test override.

### 3. The enrollment: by the installer, last, in Setup Mode

- Before the erase, the installer reads `SetupMode` and `SecureBoot` in efivars: Setup
  Mode, it will enroll; keys present, it shows the steps or goes on with Secure Boot off
  on a yes (R5); no variables, as today (R6).
- After the system and the keys are in place: `sbctl enroll-keys --append --microsoft`.
  `--append` keeps the firmware's db and KEK, the maker's and Microsoft's; `--microsoft`
  adds Microsoft's KEK 2023, which Windows Update needs once our PK has replaced the
  maker's (`enroll-keys.go`; sbctl `certs/microsoft`). sbctl writes no dbx. A failure
  leaves Setup Mode and a system that starts.
- Rejected: `--microsoft --firmware-builtin`, which replaces db and KEK with a bundle and
  the firmware's defaults; `autoEnrollKeys`, which enrolls inside `nixos-install`, before
  the keys are kept.
- Risks, other writers: Windows Update writes db and dbx through Microsoft's KEK; a
  firmware update may restore its keys, and Limine is refused until a written step
  enrolls ours again.

### 4. The Windows entry: a field of the host (ADR 0026)

`monad.boot.windows`, a boolean with no default, set by the role from `windows` in
`host.nix`, which the installer derives from the firmware's `Boot####` entries as it
derives `battery`. True adds an `efi_boot_entry` to "Windows Boot Manager" (CONFIG.md),
which panics when missing (`efi_boot_entry.c`).

## Conflicts

- Secure against the look: Secure wins (ADR 0024).
- Agnostic against Resilient: a firmware with no Setup Mode installs with Secure Boot off
  (R5): Resilient wins.

## Pre-mortem

1. A firmware whose only way to Setup Mode also empties the dbx: the steps name "delete
   the PK" or "Setup Mode", never "clear all keys" (lanzaboote docs).
2. The key folder lost: a rebuild stops (`secure_boot.rs`), older versions start.
3. Limine panics on a file with no hash: `test:iso` starts every version.

## Doors and blast radius

- Increments 1 and 2: two-way while Secure Boot is off.
- Increment 3: one-way, on each PC installed. Migration: the steps of the release. Backup:
  the firmware's factory keys. Test: `test:iso` restores them (R15). Radius: that PC's
  start, its cards, a BitLocker prompt; a black screen before the maker's logo tells.

## Surface

- Each machine trusts its own keys, in `/persist/var/lib/sbctl`, root only: whoever reads
  them signs what it starts; `/security-analizza`. Test: R13 in `test:iso`.
- The ISO gains sbctl, and writes the firmware's variables once.

## Data and code

One configuration for every host; `windows` is data; the keys are made on the machine.

## Tests

- Unit, on the PC: Limine's options, `windows` true and false, the kept folder, the limit
  the nix slice reads; Go: each state of the firmware, the order of the steps.
- VM, in CI: `test:iso` with OVMFFull and `OVMF_VARS.ms.fd`, the keys of a PC as shipped;
  `virt-fw-vars` deletes the PK for the written step; each start asserts `SecureBoot` on
  and `SetupMode` off.

## Plan

1. Limine with no signature: `modules/boot/`, `roles/workstation.nix`, the installer's
   `windows`, the fixtures of the hosts, `modules/nix/cleanup.nix`; docs `boot.md`,
   `nix.md`, `roles.md`, `installer.md`; an ADR: the loader is Limine.
2. Signatures: `secureBoot`, the kept folder, sbctl on the ISO and the system, the step
   "make the keys", the test override of `core/vm.nix`; docs `persistence.md`, `core.md`.
3. Enrollment: the check before the erase, "enroll the keys", the steps of
   `scripts/release/publish`, the VM test with Secure Boot.

## Rollout

- Each increment ships in the Sunday release, as a new ISO; no machine runs monadOS
  today (the user).
- After it: `bootctl status` ("Secure Boot: enabled (user)" after increment 3), `sbctl
  verify`. Signal back: no menu of Limine; the firmware's boot menu, then R15.

## To decide

1. Increment 3, the one-way door, with its plan. Recommendation: yes. Answer: yes
   (ADR 0027).
2. The budget of this report. Answer: 1500 words.
3. Proposal: in "Requirements" of `.claude/skills/pm-definisci/SKILL.md`, "a requirement
   on a part made of several kinds (keys, stores, versions) names each kind it covers";
   it would have caught R15 of the spec, which a strict reading makes refuse every
   design with keys of the owner. Answer: added.

## Independent design

- Same: Limine, the kept folder, R15 by the factory keys, the test of R12.
- Changed: the enrollment `--append` (with `--microsoft`, mine); the override of
  `core/vm.nix`.
- Kept mine: the folder made by the activation, not by the installer (ADR 0011).
- Its open point, the maker's PK replaced until R15: To decide 1.

## Independent critique

- Level: full, because the keys of the firmware are a one-way door in `modules/boot/` and
  `installer/`.

- Plan: `Plan`, in "Independent design". Cost: 179,162 tokens, 15 minutes.

No critic ran: the critics of `/revisiona` read the design.

## Sources

- nixpkgs `23bf3288`: `limine.nix`, `limine-install.py`, `limine-install-ng`,
  `nixos/tests/limine/secure-boot.nix`, `systemd-boot.nix`, `qemu-vm.nix`,
  `nixos-enter.sh`, `OVMF/package.nix`, `common-config.nix`; GRUB 2.14 from
  `grub2.src`: `kern/lockdown.c`, `kern/efi/sb.c`, `kern/efi/init.c`.
- With `gh`, 2026-12-20: Limine v12.11.3 `CONFIG.md`, `USAGE.md`, `ChangeLog`,
  `common/menu.c`, `common/protos/efi_boot_entry.c`; sbctl 0.18 `enroll-keys.go`,
  `create-keys.go`, `main.go`, `config/config.go`, `certs/microsoft`; lanzaboote v1.2.0.
- Not verified: the flag of `virt-fw-vars`; how a real firmware names Setup Mode;
  whether sbctl doubles a certificate it appends; the lockdown on the ASUS.
