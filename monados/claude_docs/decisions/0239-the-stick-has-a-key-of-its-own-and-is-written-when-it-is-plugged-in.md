<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0239. The stick has a key of its own, and is written when it is plugged in

- Status: Accepted
- Date: 2026-12-31
- Area: `scripts`, `modules/folder`, `flake-modules`
- Decided by: the session `manager-monados`, by delegation of the user; its form by Claude

## Context

- With one PC and no server the stick is the only other copy (ADR 0234). By ADR 0227 its owner types a command and
  three passphrases, after each change.
- It wins on the passphrase at each copy of 0227, and on "`age --passphrase`" of 0195.
- The design: `claude_docs/reports/designs/2026-12-31-the-folder-kept-alike.md`, choices 6 and 7.

## Drivers

1. Resilient: a new copy, that opens.
2. Private and secure (principle 16): who finds the stick reads nothing.
3. Essential (principle 10): what the owner types.

## Options

| Option | Resilient | Private and secure | Essential |
| --- | --- | --- | --- |
| Status quo | as old as the last command | yes | all, each time |
| Passphrase on the PC | yes | who has it opens each copy | nothing |
| **For the key of the stick** | yes | the PC holds the public half | the first time |
| For the key of the PC | lost with the PC | yes | nothing |

## Decision

- Chosen: the third, by itself. `machines.key.age` on the stick is a post-quantum key of age, closed by the passphrase.
  `devices/stick-<uuid>.json` holds its public half and the hash of that file.
- A copy is sealed for that key and for one of a single use, by which it is opened and compared. The hash says that the key is the one
  that its owner opened.
- It holds the last change given, and is named by it. An older copy goes only when that change follows it.
- Only FAT and exFAT, with a UUID that the folder knows.
- Why it wins: driver 1 over the command and the key of the PC, 2 over the passphrase on the PC.
- Details: `claude_docs/code/modules/folder/stick.md`, `claude_docs/code/scripts/copy.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| By hand | driver 3 | what is typed is put off | it were yearly |
| Passphrase on the PC | driver 2 | a program reads it | a chip kept it |
| The key of the PC | driver 1 | that PC is lost | there were two |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The key on the stick is not the one it seals for | the hash, before each copy | Python test |
| Pulled out meanwhile | the older copy goes last | Python test |
| A stick made to attack the kernel | a known UUID, which who held it knows | `folder-stick` |
| Who has the public half and the stick leaves a copy of their own | the owner reads the `sshKeys` of a restore | none yet: it must check who signed |

## Confirmation

- `scripts/test_copy.py`; `folder-stick`, in CI.

## Critique

- The copy took the files as they were: a machine deleted by mistake replaced the good one. Accepted, reproduced, cured.

## Consequences

- One-way: the format of the stick and of its file. A copy of before, by passphrase, opens as it did.
