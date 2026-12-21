<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0031. The installer enrolls with `--append`, adds only Microsoft's KEK 2023, and the way back removes only what it added

- Status: Superseded by 0046
- Supersedes: 0027
- Date: 2026-12-20
- Area: `installer/program`
- Decided by: user

## Context

ADR 0027 chose `sbctl enroll-keys --append --microsoft` in Setup Mode, and the factory keys
as the way back (R15). `claude_docs/reports/reviews/2026-12-20-design-secure-boot.md`
found it doubles the certificates present, stops on immutable variables, keeps no backup
and misses an emptied db (findings 3 to 6). Choices 3 and 4 of
`claude_docs/reports/designs/2026-12-20-secure-boot-2.md` answer them. The user left the
way back to the design ("lo sai tu"), then approved the whole plan on 2026-12-20. Terms:
PK, the platform key; KEK, the keys that may change db, what may start, and dbx, what
may not.

## Drivers

1. Resilient: what the PC started before still starts, Windows Update included.
2. Secure, principle 16: no trust added beyond what monadOS needs.
3. Reversible, principle 17: R15 brings the PC back.

## Options

| Option | 1. Resilient | 2. Secure | 3. Reversible |
| --- | --- | --- | --- |
| `--append`, `--custom` with KEK 2023 only where missing | every certificate kept, once | ours and one key of Microsoft | exact for db and KEK |
| `--append --microsoft` (ADR 0027) | each certificate of Microsoft twice (reproduced on the ASUS) | Microsoft's third-party CAs added | duplicates to remove |
| The factory keys as R15 | dbx back to the factory's | — | 832 bytes of dbx lost on the ASUS (verified) |

## Decision

- Chosen: before the erase, the plan of the design's choice 3, which stops on an empty db
  or dbx; after the install, KEK, db and dbx copied into
  `${monad.persistence.root}/keys/sbctl/backup`, then `sbctl enroll-keys --append [--custom]
  --ignore-immutable`.
- R15: `sbctl reset --partial db` and `--partial KEK`, with `--cert-files` naming what we
  added; the maker's PK comes back only through the firmware's "restore factory keys".
- Why it wins: it adds the least trust and keeps dbx; it costs a key file of Microsoft
  copied from sbctl's source.
- Details: `claude_docs/code/installer.md`, once increment 2 ships.

## Migration plan

1. The steps of the release: the BitLocker key at hand; in the firmware, "delete the PK"
   or "Setup Mode", never "clear all keys"; then the ISO.
2. Backup: `${monad.persistence.root}/keys/sbctl/backup`, and the factory keys.
3. Test before the release: `test:iso` on variables with a maker's KEK and no KEK 2023,
   PK deleted by `virt-fw-vars`.

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| a firmware update restores its keys | a written step enrolls ours again | `bootctl status` |
| Windows minds the owner of the KEK 2023 we add | added only where the KEK lacks it | not verified: no such PC tried |

## Confirmation

- A Go test fails when an argument of sbctl changes for a state; `test:iso` fails when a
  KEK is doubled or R15 leaves db and KEK unlike the backup.

## Critique

- `claude_docs/reports/reviews/2026-12-20-design-secure-boot-2.md`, finding 2: `sbctl
  reset` removes only entries of our owner, so R15 names our certificates and leaves
  Microsoft's KEK 2023.

## Consequences

- Whoever reads `${monad.persistence.root}/keys/sbctl` signs what the PC starts:
  `/security-analizza`.

## Revisit when

- sbctl changes how it enrolls, or a firmware refuses `--append`.
