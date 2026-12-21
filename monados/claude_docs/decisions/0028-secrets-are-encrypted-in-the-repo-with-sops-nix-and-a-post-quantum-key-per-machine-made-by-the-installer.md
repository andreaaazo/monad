<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0028. Secrets are encrypted in the repo with sops-nix and a post-quantum key per machine, made by the installer

- Status: Accepted
- Date: 2026-12-19
- Area: `modules/secrets`, `installer/program`
- Decided by: user

## Context

The repo is public; the keyboards need data that must not be. The design:
`claude_docs/reports/designs/2026-12-20-secrets-with-sops-nix-4.md`.

## Drivers

1. Secure, principle 16: only the owner and the owner's machines read a secret.
2. Verifiable, principle 11: a host that cannot read its secrets is refused in CI.
3. Minimal, principle 10.

The user chose sops-nix (`../README.md`), the owner key and post-quantum keys; ADR 0029
sets when a machine is enrolled.

## Options

| Option | Secure | Verifiable | Minimal |
| --- | --- | --- | --- |
| Status quo | no secret, so no keyboard list | – | nothing |
| sops-nix | each recipient wraps the data key alone (sops 3.13.3, `age/keysource.go`, verified) | the recipients sops wrote, read by Nix (reproduced) | one input; `age` on the ISO |
| agenix | as sops | an age file names no recipient (inferred) | one input |

## Decision

- Chosen: sops-nix. Each machine has a post-quantum age key, made by the installer at
  `/persist/keys/age.txt`, its public half in `hosts/<name>/key.pub`.
- The owner's key is an offline post-quantum age key, passphrase-protected (`age -p`),
  in two copies, one on the owner's PC; a machine key can re-key the files to a new one.
- The installer enrolls the machine with it before it builds the system. A skip warns
  at each evaluation, is refused in CI, and fails the unit at boot.
- Why it wins: CI sees the recipients sops wrote.
- Details: `claude_docs/code/modules/secrets.md`, once written.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | the keyboard feature | the addresses cannot be public | no secret were needed |
| The owner key on a YubiKey | the user's choice | dropped on 2026-12-19 | the user asks again |
| The owner key in clear | Secure | a lost stick opens every secret | never |
| agenix | Verifiable | no recipient to check | no check were needed |
| X25519 keys | Secure | the files are public forever | a recipient had to be short |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The owner key is lost | a second copy; re-keying from a machine | the Python test of the scripts runs the runbook |
| A machine key is lost | its recipient removed and the data key rotated | `task secrets:check` |
| A host is committed not enrolled | a warning, fatal under `abort-on-warn` | `task secrets:check` |

## Confirmation

- The unit tests of `modules/secrets/`, `test:slice` and `test:iso`.

## Critique

- `claude_docs/reports/reviews/2026-12-19-design-secrets-with-sops-nix.md`: the owner key
  had no backup and no test, blocking; the user answered with two copies, a passphrase and
  a recovery from a machine key.

## Consequences

- Recipients of 1959 characters; `age` on the ISO.

## Revisit when

- The owner key is fetched from a server, as the user proposed for later.
