<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0242. A copy is taken back only when a device that its stick knows signed it

- Status: Accepted
- Date: 2026-12-31
- Area: `modules/folder`, `scripts`, `installer`
- Decided by: the session `manager-monados`, by delegation of the user, the list included; the choice among copies by Claude

## Context

- With a key of its own (ADR 0239) a copy proves no author: whoever had the stick, and read the public half on a workstation, could leave a
  folder with their SSH key.
- It answers the open risk of ADR 0239.

## Drivers

1. Secure (principle 16): that day nobody is there to notice.
2. Essential (principle 10): no more to type that day.
3. Resilient: a copy opens without monad too.

## Options

| Option | Secure | Essential | Resilient |
| --- | --- | --- | --- |
| Status quo, the owner reads the `sshKeys` | a host, a lock or a person can hide more | reading | yes |
| Each copy signed, its key kept by the owner | yes | one thing more | lost with it |
| **The devices listed under the passphrase, the history in each copy** | yes, by the chain of who let in whom | the same passphrase, no date to type | `age` and `tar` still open it |
| The list written again at each device | yes | a passphrase each time | yes |

## Decision

- Chosen: the third. The list is the devices that were in then, by name, with the change that held them, as nobody let in the first PC. A
  later one is known through who let it in. `copy` writes it anew after a restore, and once a device has another key.
- The files are those of the signed change. The newest copy is the one whose history holds the others: no day is trusted.
- A stick with no list, or a copy of none of its devices, is refused.
- Why it wins: driver 1 over the status quo, 2 over a key to keep and a list written again.
- Details: `claude_docs/code/modules/folder/restore.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 1 | a planted copy was taken (trial) | the half were secret |
| A key to keep | driver 2 | the stick is all that is left that day | the owner kept paper |
| The list at each device | driver 2 | the chain is there already | devices changed weekly |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| An older copy left, or the newer taken away | the day and the device are said | Go test |
| A stolen device that was in | refused once its copy knows it; else named, by no name of its own | Go test |
| The program does not build that day | the guide opens a copy without it | Python test |

## Confirmation

- `test-monad-folder`; `folder-stick`, in CI.

## Critique

- The copies of the new PC were refused after a restore, and all of them once the first PC was sold. Both reproduced, and cured.

## Consequences

- One-way: `# device`, `# history` and `# list` in the key, `.monad-folder-history` in a copy, `lists` in `devices/stick-<uuid>.json`.
