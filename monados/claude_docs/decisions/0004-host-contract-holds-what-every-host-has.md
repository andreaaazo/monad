<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0004. The host contract holds only what every host has

- Status: Accepted
- Date: 2026-12-11
- Area: `contracts`
- Decided by: user

## Context

Every host, a server too, satisfies the contract, so a field there is a field of every
machine.

## Decision

- The contract has `name`, `facter`, `stateVersion`, `timeZone` and `role`.
- The disks, the person and the other choices of a workstation are settings of its role
  (the user decided for the disks).
- The time zone is in the contract: every machine has one, and it depends on where the
  machine is.
- Details: `claude_docs/code/contracts.md`.

## Rejected

| Option | Why not |
| --- | --- |
| `disks` in the host contract, for every role | the server has another structure; the disks are a setting of the workstation role (the user decided) |
| The time zone as a constant in `core/`, or as a setting of the workstation | it depends on where the machine is, so the host states it; and a server has one too |
| The user name in the host contract | the contract holds only what every host has; it is a setting of the role, like the disks |
