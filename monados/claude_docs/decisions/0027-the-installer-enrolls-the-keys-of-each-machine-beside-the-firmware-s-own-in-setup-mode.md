<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0027. The installer enrolls the keys of each machine beside the firmware's own, in Setup Mode

- Status: Superseded by 0031
- Date: 2026-12-20
- Area: `installer/program`
- Decided by: user

## Context

Door 1 of `claude_docs/reports/specs/2026-12-19-secure-boot.md`: the user took a lasting
change in what a PC starts, if a written step undoes it (R15). Choice 3 of
`claude_docs/reports/designs/2026-12-20-secure-boot.md`; the user approved it with its
plan on 2026-12-20. Terms: PK, the platform key, which controls the KEK; the KEK may
change db, what may start, and dbx, what may not.

## Drivers

1. Resilient: what the PC started before still starts, Windows Update included.
2. Reversible, principle 17: a written step brings the PC back (R15).
3. Agnostic: any firmware with a Setup Mode.

## Options

| Option | 1. Resilient | 2. Reversible | 3. Agnostic |
| --- | --- | --- | --- |
| Status quo: no key | Secure Boot off | nothing to undo | every PC |
| `--append --microsoft` | db, KEK, dbx kept; Microsoft's KEK 2023 added (sbctl 0.18, `enroll-keys.go`, `certs/microsoft`) | the factory keys | Setup Mode |
| `--microsoft --firmware-builtin` | db and KEK replaced by a bundle and the defaults | the factory keys | Setup Mode, and the defaults |
| `autoEnrollKeys` of Limine | enrolls before the keys are kept | the factory keys | Setup Mode |
| A shim and MOK | the maker's PK kept | `mokutil --delete` | ADR 0025 rejects it |

## Decision

- Chosen: after the system and the keys are in place, `sbctl enroll-keys --append
  --microsoft`, only in Setup Mode; the maker's PK is replaced until R15.
- Why it wins: the PC keeps every certificate it had, and Windows Update keeps a KEK it
  can use; it loses the maker's PK, accepted by the user.
- Details: `claude_docs/code/installer.md`, once increment 3 ships.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| `--firmware-builtin` | Resilient | `enroll-keys.go`, "firmware-builtin" | the firmware's db lost a needed key |
| `autoEnrollKeys` | Resilient | `secure_boot.rs` | the keys were kept before `nixos-install` |

## Migration plan

1. The steps of the release: the BitLocker key at hand; the firmware's PK deleted, or
   "Setup Mode", never "clear all keys"; then the ISO.
2. Backup: the firmware's factory keys; R15 restores them.
3. Test before the release: `test:iso` with `OVMF_VARS.ms.fd`, the PK deleted by
   `virt-fw-vars`; each start reports `SecureBoot` on, `SetupMode` off; restored, Limine
   is refused.

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| a firmware update restores its keys | a written step enrolls ours again | the steps; `bootctl status` |
| a failure while enrolling | Setup Mode stays, and the system starts | Go unit test |

## Confirmation

- `test:iso` fails when a start does not report Secure Boot on and Setup Mode off.

## Critique

- `claude_docs/reports/reviews/2026-12-20-design-secure-boot.md`, finding 4: the factory
  keys drop what Windows Update added, so the installer exports the firmware's variables
  before it enrolls.

## Consequences

- Whoever reads `/persist/var/lib/sbctl` can sign what the PC starts:
  `/security-analizza`.

## Revisit when

- A firmware refuses `--append`, or sbctl changes how it enrolls.
