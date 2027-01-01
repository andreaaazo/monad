<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0240. A device goes out by one command, with its machine and its keys, then each server is updated

- Status: Accepted
- Date: 2026-12-31
- Area: `modules/folder`
- Decided by: the session `manager-monados`, by delegation, the one command and the password of each server

## Context

- With a PC lost, its owner edits a file by hand, moves a folder, runs the command of the secrets, then updates each server in eight steps: until
  the last one the lost key enters.
- The design, choice 6 of `claude_docs/reports/designs/2026-12-31-the-folder-kept-alike.md`, asks one command, also for a stick and a server.

## Drivers

1. Secure (principle 16): how soon the lost device enters nowhere, and what is forgotten.
2. Essential (principle 10): what the owner types.
3. Data apart from code (principle 12).

## Options

| Option | Secure | Essential | Data |
| --- | --- | --- | --- |
| Status quo: the steps by hand | each can be left out | some fifteen commands | edited by hand |
| The device alone goes, the rest is printed | the keys stay until typed | one command and a list | as above |
| **One command: the change, the secrets, the servers** | what fails is named, and typed again it goes on | one yes, then passwords | the file is written whole, by Nix |

## Decision

- `sudo monad-folder put-out <name>` takes out `devices/<name>.json`, `hosts/<name>/` and its keys in `sshKeys`, in one signed change that the
  others get at once. A key with another name is asked.
- Then `secrets sync`. Then each server that let the device in, one at a time: `nh os test`, `nh os switch`, as
  the person, on their terminal. One that keeps the version already is left alone; one that does not answer is named.
- ssh takes a server for its own by the `identity` of the folder, with no question.
- The restart and its confirm stay to the owner: one in the cloud waits for a passphrase on its console.
- Why it wins: drivers 1 and 2; on 3 it loses the comments of `person.nix`, and says so.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| By hand | drivers 1, 2 | `installer/README.md` | it happened once |
| The rest printed | driver 1 | a list is left halfway | the servers were many |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| Nobody enters a server any more | it refuses to take the last key of a person | Go test |
| The lost device comes back | out wins | Go test, three devices |
| A server restarts into the version before | the words name the restart and `monad-boot retire` | none: a hope |

## Confirmation

- `test-monad-folder`, in `test:unit`; `folder-put-out`, in virtual machines.

## Critique

- Two critics, 9 and 8 findings, 5 blocking. The strongest: the round of the servers asked an agent that its unit does not start, so none was
  updated. Kept after their round, then cured: the screen missed files that a thief may have changed.

## Consequences

- A PC with no monadOS keeps the steps by hand.

## Revisit when

- A server confirms by itself.
