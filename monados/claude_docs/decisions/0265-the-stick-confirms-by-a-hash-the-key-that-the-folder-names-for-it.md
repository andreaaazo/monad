<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0265. The stick confirms, by a hash, the key that the folder names for it

- Status: Accepted
- Date: 2027-01-01
- Area: `scripts`, `modules/folder`
- Decided by: the session `manager-monados`, by delegation of the user, the hash in place of the half included

## Context

- ADR 0239 seals each copy for `opens` of `devices/stick-<uuid>.json`, and trusts it once the hash of `machines.key.age` in that same file is
  right. Each device that is in writes that file: with `opens` alone changed, the copy is for another reader, and replaces the good one.
- It wins on two lines of 0239: what the stick holds, and "The hash says that the key is the one that its owner opened".

## Drivers

1. Secure (principle 16): no copy for a reader that the owner did not confirm.
2. Private: who finds the stick learns nothing more.
3. Essential (principle 10): a later copy asks nothing.

## Options

| Option | Secure | Private | Essential |
| --- | --- | --- | --- |
| Status quo | no (reproduced) | yes | yes |
| The public half on the stick | yes | the stick alone lets leave a copy that opens | yes |
| **The hash of the public half on the stick** | yes | yes | yes |
| Each PC remembers the half that it proved | yes | yes | the passphrase on each PC |

## Decision

- Chosen: the third. `machines.key.sum` holds the SHA-256 of `opens` and a newline. `copy` writes it only from the key that the passphrase
  opened, never from the folder.
- Another hash, or none: nothing is written before the passphrase, then that hash, and `opens` in the folder, from that key. With no terminal
  it stops. It says to put out a lost device first, and accuses none.
- Why it wins: driver 1 over the status quo, 2 over the half, which no header of a copy holds, 3 over the last.
- Details: `claude_docs/code/scripts/copy.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| The public half | driver 2 | a copy by hand, `age` and `tar`, checks no author | each copy were opened by `restore` alone |
| Each PC remembers | driver 3 | a second PC asks again | the stick could not be written |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The hash is written from the folder | it comes from the opened key | Python test |
| The file is missing, cut short or unread | as another hash | Python test |
| Who has the stick and a device writes both | none: they could delete the copies too | accepted |
| A program of the folder asks the passphrase | the stop names that of the machine; by hand, as in 0227 | Python test |

## Confirmation

- `scripts/test_copy.py`; `folder-stick`, in CI, by the command that a machine holds.

## Critique

- The stop sent the owner to `git log` for who wrote the key, where the writer chooses the author (reproduced), and to a program of the
  folder. Both accepted, and cured.

## Consequences

- One-way: one file more on the stick, before the first one. A stick without it asks the passphrase once, and gets it; an
  older `copy` does not read it.
