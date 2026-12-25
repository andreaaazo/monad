<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0099. The SSH keys of a person are Ed25519 only

- Status: Accepted
- Date: 2026-12-25
- Area: `people`, `roles`, `modules/ssh`
- Decided by: the session `manager-sessioni-claude`, which the user delegated

## Context

- ADR 0075 puts the SSH keys of a person in their folder, "with the first role that reads them":
  the server, whose schema has to say which types it takes.
- The analysis: `claude_docs/reports/designs/2026-12-25-the-base-of-both-roles.md`.

## Drivers

1. Closed, from principle 16: only a key the owner recognises enters, with no option beside it.
2. Least, from principle 10: no type that nobody holds.
3. Resilient: a lost or stolen PC neither shuts the owner out nor lets another in.

## Options

| Option | Closed | Least | Resilient |
| --- | --- | --- | --- |
| Status quo: any line that OpenSSH reads, as nixpkgs | no: options, `cert-authority`, old types pass | nothing to write | as below |
| **Ed25519 only** | one form, one length, checked at evaluation (tried) | one pattern | the key is a file: its passphrase and the encrypted disk guard it, its name takes it out |
| Ed25519 and `sk-ssh-ed25519@openssh.com`, held by a hardware key | two forms | a second pattern, and a rule on the touch and the PIN, for a key nobody owns | the key cannot be copied |
| `ssh-mldsa44-ed25519` too | two forms | clients before OpenSSH 10.6 cannot hold it (release notes) | against a quantum computer |

## Decision

- Chosen: `sshKeys` takes `ssh-ed25519` and its 68 characters, with no option and no comment.
- Why it wins: on drivers 1 and 2. It loses on 3 to a hardware key, accepted: the key opens an
  account, and the password of the person still guards `sudo`.
- Details: the design above, "The others".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Any line | 1 | `sshd(8)`, "AUTHORIZED_KEYS FILE FORMAT" | never here |
| Hardware keys too | 2 | nobody has one today | the owner gets one |
| `ssh-mldsa44-ed25519` too | 2 | OpenSSH 10.6 release notes | see "Revisit when" |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The only key is on the PC that is lost | a second key, off the PC, before the first real server | none here: a step of the installation, increment 9 of the plan |
| A private key, or a comment with the name of a computer, enters the public repo | the type refuses both | the unit tests of `ssh` |

## Confirmation

- The unit tests of `ssh`.

## Critique

- Two critics read the design, two the code: none objected to the type. Accepted: keys of 42 and 44
  characters as cases of the tests, and a pattern that refuses a line of the right length that is
  no key.

## Consequences

- One type to widen, `modules/ssh/options.nix`, the day another key is needed: no machine is
  reinstalled.

## Revisit when

- The owner gets a hardware key, or wants a key that a stolen PC cannot give away.
- OpenSSH warns about Ed25519 keys of a person, or drops them.
- Every device of the owner has OpenSSH 10.6 or later: `ssh-mldsa44-ed25519` then costs one line.
