<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0029. A new machine is enrolled after its first boot, from the owner's PC

- Status: Accepted
- Date: 2026-12-20
- Area: `modules/secrets`, `installer/program`
- Decided by: user

## Context

ADR 0028 says "The installer enrolls the machine with it before it builds the system. A
skip warns at each evaluation, is refused in CI, and fails the unit at boot." This ADR
wins on that line. The review
`claude_docs/reports/reviews/2026-12-20-design-secrets-with-sops-nix.md` found that the
copy on the ISO is older than `main`, so its rotated files cannot be merged and the PC
syncs them again anyway, and that a rerun of the installation panics sops.

## Drivers

1. Secure, principle 16: the owner key touches as few machines as it can.
2. Minimal, principle 10: one way to enroll, not two.
3. Verifiable, principle 11: a host not enrolled is refused in CI.

## Options

| Option | Secure | Minimal | Verifiable |
| --- | --- | --- | --- |
| Status quo, enrolled at installation | the owner key decrypted on the ISO | a step, a passphrase and `sops` on the ISO, then a sync on the PC | a rerun panics (sops `cmd/sops/rotate.go:63`, reproduced) |
| Enrolled after the first boot, from the PC | the owner key stays on the PC | `task secrets:sync` against `main` | a warning, fatal in CI, until it runs |

## Decision

- Chosen: the installer makes the machine key and `key.pub` only. After the first boot
  the owner sends `key.pub` with the files of the host, and runs `task secrets:sync` on
  the PC, against `main`, with the owner key.
- Why it wins: one place changes the encrypted files, the owner key never meets the ISO,
  and the installer has no step to rerun. It loses the secrets of the first boot, which
  nothing reads today.
- Details: `claude_docs/code/modules/secrets.md`, once written.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Enrolled at installation | Secure, Minimal | the ISO's copy is older than `main`; a rerun panics | a first boot had to read a secret |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A machine runs a release before it is enrolled | its host is refused in CI until it is | `task secrets:check` |
| A host runs without a secret it would read | it declares no secret of a file that lacks it, and warns (the user decided) | unit test of the declaration |

## Confirmation

- `task secrets:check`, in the fast checks: each file's recipients are the owner and its readers.

## Critique

- `claude_docs/reports/reviews/2026-12-20-design-secrets-with-sops-nix.md`: a rerun of
  the enrollment at installation panicked sops, blocking, which this decision removes.

## Consequences

- No owner key, passphrase or `sops` on the ISO.
- A new machine reads no secret until the owner enrolls it, and boots with no failed unit.

## Revisit when

- A secret must be read at the first boot.
