<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0069. The data of the person live in the host, and others fork the one repo

- Status: Superseded by 0194
- Date: 2026-12-24
- Area: `hosts`, `roles`, `modules/home`, `modules/nix`, `installer/program`
- Decided by: user

## Context

- The author and the email of Git, the keyboards and the repository a machine updates from
  were in the code, so others edited it.
- ADR 0063 set one list of keyboards for all the hosts. This ADR wins on that line.

## Drivers

1. Data apart from code (principle 12): what differs between deployments is data.
2. One build and one lock, checked as a whole (principle 1).
3. Strict (principle 11): a host that forgets a value fails.

The one repo is a constraint of the user.

## Options

| Option | Data apart from code | One build, one lock | Strict |
| --- | --- | --- | --- |
| Status quo: in the modules | no: a fork edits four files of code | yes | a forgotten value is the owner's, with no word |
| One repo, the data in the host, others fork | yes: a fork adds one folder | yes: a host moves with the modules it was tested with | yes: no default |
| Two repos: the modules, and the hosts of each person | yes | no: a second lock pins the first, and `test:host` sees no host of others | the same types |

## Decision

- Chosen: one repo, the data in `hosts/<name>/host.nix`, as settings of the workstation:
  `git.author`, `git.email`, `keyboard.byName`, `repository`.
- Not in the contract: a server has no person, and turns no slice on yet.
- Not `git.name`: `installer/program/schema.nix` skips every field called `name`.
- The installer asks for them, but for the keyboards, whose names only the desktop gives:
  the list starts empty (the user decided).
- Why it wins: driver 1 against the status quo, driver 2 against two repos.
- Details: `claude_docs/code/hosts.md`, `claude_docs/code/roles.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | drivers 1 and 3 | `git.nix`, `keyboards.nix`, `updates.nix` and `program.nix` held them | one person only, for good |
| Two repos | driver 2 | the user refused it | many used the modules, and few changed them |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A mistyped owner supplies the next system | the type checks the form only; the printed `git fetch` fails where there is no such repository | none: a hope |
| A host without its list of keyboards passes unseen | the option drops the empty value of its type | unit test of `modules/home` |
| The branch `stable` of a fork never moves | `installer/README.md` says how to move it | none: a hope |

## Confirmation

- The unit tests of `modules/home`, `modules/nix` and `installer/program`, and `test:iso`.

## Critique

- Strongest objection: with two repos an update is a new lock, with no fork to merge and no
  `stable` to move. Accepted: `test:host` would no longer try hosts and modules together.

## Consequences

- A fork gets no release: its owner moves `stable` by hand.
- A person with two machines repeats their data in each host.
- The key of the owner of the secrets stays in `modules/secrets`.

## Revisit when

- A server needs a repository of its own.
