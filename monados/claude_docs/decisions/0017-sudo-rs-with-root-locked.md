<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0017. Administration through sudo-rs, with `root` locked

- Status: Accepted
- Date: 2026-12-12
- Area: `modules/users`
- Decided by: user

## Context

One person uses the machine and administers it.

## Decision

- `root` is locked (`hashedPassword = "!"`), and recovery is through the ISO (the user
  decided).
- `sudo` is sudo-rs (the user chose sudo), for `wheel` only, with its password; `su`,
  `sg` and `newgrp` have no setuid wrapper.
- Details: `claude_docs/code/modules/users.md`.

## Rejected

| Option | Why not |
| --- | --- |
| sudo | sudo-rs is memory-safe, with the same command and rules |
| run0 with its `sudo` shim | no setuid binary, but the password goes through polkit, a daemon with a JavaScript rules engine; the user chose sudo |
| doas | not `sudo`; the user chose sudo |
| A password for `root` | `root` is locked (the user decided); recovery is through the ISO |
| A shorter `timestamp_timeout` for `sudo` (15 minutes by default) | who controls the terminal takes the password at the next prompt anyway |
| `sudo` without `SETENV` | no effect: the manual of sudo-rs says `ALL` implies it |
| `secure_path` for `sudo` | it can hide the programs installed for the user only, and who controls the shell can replace `sudo` itself |
| Locking the account after failed logins | NixOS has no complete option for `pam_faillock`, and with `root` locked it can lock the owner out |
| `security.shadow.enable = false` | nixpkgs calls it experimental, and it needs greetd; to look at again with the desktop |
| No `newuidmap` and `newgidmap` wrappers | rootless containers need them, and they carry one capability each, not setuid |

## Revisit when

- `security.shadow.enable = false`: with the desktop.
