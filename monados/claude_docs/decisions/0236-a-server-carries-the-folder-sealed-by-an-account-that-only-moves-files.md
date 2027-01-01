<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0236. A server carries the folder sealed, by an account that only moves files

- Status: Accepted
- Date: 2026-12-31
- Area: `modules/folder`, `modules/nix`, `flake-modules`, `installer`
- Decided by: user, that servers carry it "senza poterla leggere" (19:32 UTC); its form by `manager-monados`, by delegation

## Context

- Two PCs never on together drift apart; one PC alone has only the stick.
- It wins on one line of 0085, "a host that states one is refused": the address of a server is in the owner's folder. 0085 was for the
  public repository, which holds no real machine any more (ADR 0194).
- Design: `2026-12-31-the-folder-kept-alike.md`, choice 5.

## Drivers

1. Private: a server, its provider, or who steals it reads nothing.
2. Secure (principle 16).
3. Resilient: a server that lies, deletes or dies stops nobody.
4. Essential (principle 10).

## Options

| Option | Private | Secure | Resilient | Essential |
| --- | --- | --- | --- | --- |
| Status quo | yes | yes | both PCs must be on | nothing |
| A Git repository there | it reads all | signed | yes | Git there |
| git-remote-gcrypt 1.5 | yes | not quantum-safe | "every git push effectively has `--force`" (its README) | GnuPG |
| **A sealed file for each device, by SFTP** | yes (test) | a note signed by the device | each has its own | the sshd that is there |

## Decision

- Chosen: as in bold. A bundle of Git, sealed by age with post-quantum keys for every other device and stick.
- Its device signs a note over it: whoever was in the folder can seal, and the last change may be of another device.
- A server knows the Ed25519 halves alone, with no name.
- The key of the stick opens it too: `restore` looks there (ADR 0242).
- Driver 1 over the repository, 3 over the others; it loses on 4.
- Details: `claude_docs/code/modules/folder/carry.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 3 | the user | both PCs were on |
| A Git repository | driver 1 | the user's limit | the server were trusted |
| gcrypt | driver 3 | its README | it never forced |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A server reads it | it holds no key | `folder-carry`: its disk and memory |
| A file made to harm | limits, the note | Go tests |
| A server goes or keeps back | an older file changes nothing; a silent device is said | Go tests |
| A device that went out deletes, or fills the disk | the others leave theirs again; the update of the server | Go test; the second accepted |

## Confirmation

- `test-monad-folder` and the unit tests of the slice, in `test:unit`; `folder-carry`, in `test:slice`.

## Critique

- One server that lied stopped the honest one, by the names it listed. Accepted, cured: what a server says counts for it alone.

## Consequences

- One-way: `address`, `identity` and `opens` of `devices/<name>.json`. A sealed file is made again.
- A new workstation waits for the update of each server. A provider sees when a PC is on.

## Revisit when

- OpenSSH limits what an account writes.
