<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0195. Each machine carries its own part of the owner's folder, and the whole is copied on a stick

- Status: Accepted
- Date: 2026-12-31
- Area: `modules/nix`, `flake-modules`, `installer`
- Decided by: user, relayed by the session `manager-monados`

## Context

- With the data on the PC (ADR 0194), a lost PC leaves a server nothing to be built from: by ADR 0087 it took them from GitHub.
- The user had approved the whole folder, encrypted, on each server; asked again, they chose this: "Solo i suoi file + chiavetta".
- The design: `claude_docs/reports/designs/2026-12-31-the-real-hosts-outside-the-repository.md`.

## Drivers

1. Resilient: a server updates alone.
2. Private (principle 16): a server holds only what it runs (ADR 0087).
3. Essential (principle 10).

## Options

| Option | Resilient | Private | Essential |
| --- | --- | --- | --- |
| Status quo: from GitHub | yes | needs the data public | nothing |
| **Its part, in its system; the whole on a stick** | never stale: the same recipe as from the PC (trial) | its own data | no key, no step |
| The whole, encrypted, on each server | as old as the last copy; to update alone it needs the key of all | unreadable there | a copy each |
| Both | adds machines dead since the last stick | as above | as above |

## Decision

- Chosen: `/etc/monad` of each machine holds its host, its person, `flake.nix` and `flake.lock`. On a server the person has no
  email, Git author or keyboards, which only a workstation reads. A secret file is there only when a value of that host names it.
- The whole folder goes on the stick kept away from home, beside the second SSH key: one dated file, by `age --passphrase`, with
  the passphrase of that key. It leaves in the folder the hash of what it holds, by which the folder says that it changed after.
- Why it wins: drivers 1 and 3 over the encrypted copy, driver 2 over the status quo, the reserve of ADR 0087.
- Details: `claude_docs/code/modules/nix.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 2 | ADR 0194 | the data were public |
| The whole on each server | drivers 1 and 3 | who enters a server can delete it | servers often died with the PC |
| A key file on the stick | driver 2 | who finds the stick opens all | a passphrase were forgotten |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| Every user of a server reads its part | no key in it, nor another machine | unit test: its files, whole |
| The first version lacks `key.pub`, made after the build | it evaluates without (trial), and the server prints it | `update-alone` |
| An old stick brings a lost key back | the parts win over it | `update-alone` |

## Confirmation

- A unit test: from its part, the recipe of the folder. `update-alone`, in CI.

## Critique

- The email on a server names its owner, and no program there reads it. Accepted: cut.

## Consequences

- A change of the person changes each of their machines.

## Revisit when

- A server serves people who must not read who owns it.
