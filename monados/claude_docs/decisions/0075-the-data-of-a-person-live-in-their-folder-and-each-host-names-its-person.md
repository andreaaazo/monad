<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0075. The data of a person live in their folder, and each host names its person

- Status: Accepted
- Date: 2026-12-24
- Area: `people`, `hosts`, `contracts`, `roles`, `installer/program`
- Decided by: user; the login name and the repository by the session `manager-sessioni-claude`,
  by delegation of the user

## Context

- ADR 0069 kept the data of the person in each host. The user then asked to separate what
  identifies the person, "for example git". This ADR wins on those lines of 0069, not on
  its one repo.
- The design: `claude_docs/reports/designs/2026-12-24-the-person-apart-from-the-machine.md`.

## Drivers

1. Single source of truth (principle 9): a person is written once.
2. Strict (principle 11): a wrong value fails at evaluation.
3. Essential (principle 10).

## Options

| Option | One source | Strict | Essential |
| --- | --- | --- | --- |
| Status quo: in each host | a copy a machine | yes | nothing to add |
| `people/<name>/person.nix`, named by `user` of the host | yes | yes (reproduced) | a folder and a record |
| `host.nix` imports the person | until the installer writes the values back | yes | no schema of its own |
| The composition root joins them | yes | yes | logic the user refused there |

## Decision

- Chosen: `people/<name>/person.nix`, in `monad.people.<name>`: the contract declares the
  record, `roles/people.nix` its fields.
- Of the person: `git`, `keyboards`, then the SSH keys, with the first role that reads them.
- The folder is the login name (delegated); `user` of the host names it.
- `repository` stays in the host (delegated): it says where root's code comes from. The
  installer will show those of the person's other hosts.
- ADR 0070 stays (delegated): a layout is printed on its
  keyboard, so one list is right on each machine.
- Why it wins: driver 1.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 1 | the request | one machine a person, for good |
| An import | driver 1 | `write.nix` prints values | no program wrote `host.nix` |
| A login in each host | driver 1 | written each time | a person had two logins |
| `repository` in the person | driver 3 | who enters a server has none | each machine had one owner |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| Renamed after an install, a person gets no account: the old one keeps the uid | `installer/README.md`; a check of the password file before the switch | its unit test, with increment 4 |
| Built-in keyboards share a name | the description says not to list them | none: a hope |
| A broken file of one person stops every host | wanted (driver 2) | `flake:check`; unit tests of `contracts/person` |
| A system gets the data of another person | the role reads only `user` | unit test: three people, each named by a host |

## Confirmation

- The unit tests of `contracts/person`, and `flake:check`.

## Critique

- Strongest objection: the login name becomes one-way at the first install, and only a text
  guarded it. Accepted: the check before the switch.

## Consequences

- A fork adds `people/<name>/` and `hosts/<name>/`.

## Revisit when

- Every role has one person: `user` may move to the contract.
