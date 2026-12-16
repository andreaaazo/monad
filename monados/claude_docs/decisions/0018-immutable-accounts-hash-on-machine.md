<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0018. Immutable accounts: one person, uid 1000, the hash of the password on the machine

- Status: Accepted
- Date: 2026-12-12
- Area: `modules/users`
- Decided by: Claude, approved by user

## Context

The accounts are declared in Nix, and the repository is public.

## Decision

- `users.mutableUsers = false`; the person has `uid = 1000`.
- userborn reads the hash from `passwords/<name>` under `/persist`, a file that is never
  in the repo; sops replaces it later.
- Details: `claude_docs/code/modules/users.md`.

## Rejected

| Option | Why not |
| --- | --- |
| `hashedPassword` in the repo | a hash in git can be cracked offline; the file stays on the machine, sops later |
| A uid chosen by userborn | fixed at 1000: the owner on the disk does not depend on `/var/lib/nixos` |
| systemd-homed | user records outside Nix, changed at runtime |
