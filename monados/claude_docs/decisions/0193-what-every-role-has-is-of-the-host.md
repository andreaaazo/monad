<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0193. What every role has is of the host

- Status: Accepted
- Date: 2026-12-31
- Area: `roles`, `hosts`, `installer/program`
- Decided by: user

## Context

- Each role declared `user` and `repository`, and turned on the same eight slices.
- This ADR wins on one line each of 0069 ("as settings of the workstation"), of 0117 ("the
  role turns every slice of a server on") and of 0075 ("every role has one person: `user` may
  move to the contract"): they have one now, and both fields move, but not to the contract.
- The user asked for a rule, not for these two fields alone.

## Drivers

1. Single source of truth (principle 9): one declaration, one place that turns a slice on.
2. Dependencies towards the schema (principle 2): the contract reads no slice.
3. Essential (principle 10).

## Options

| Option | One source | Dependencies | Essential |
| --- | --- | --- | --- |
| Status quo: in each role | three declarations, two lists of slices | yes | a new role copies them |
| `monad.host` in `contracts/host/` | one | no: the type of `repository` is the one of the Nix slice | one |
| `monad.host` in `roles/host.nix` | one | yes: the roles already read the slices | one |

## Decision

- Chosen: `roles/host.nix`. The rule: what every role has, with the same type and the same
  meaning, is declared or turned on there; what only looks alike stays in its role.
- By the rule: `user` and `repository`, required, and boot, disks, memory, network, nix,
  persistence, secrets and users. Not the disks to install on, whose form differs in each role.
- The installer asks the role first, then these two: who may enter depends on the role. One it
  cannot read as a single known role stops it.
- Why it wins: driver 1 against the status quo, driver 2 against the contract.
- Details: `claude_docs/code/roles.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 1 | `workstation.nix`, `server.nix`, `cloud.nix` and `base.nix` before this change | the roles had different persons or sources |
| The contract | driver 2 | `claude_docs/overview.md`, its table of the layers | `repository` had a type of its own |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A `host.nix` in the old form, as in a fork | it does not evaluate, before any disk, and the error names the field. The installer asks the two again until then, and offers no repository of such a host | `testRefusesInARoleThePersonOfTheHost`, `testRefusesInARoleTheRepositoryOfTheHost` |
| A system changes | the derivations of the three hosts are compared | the same on `main` and here (trial) |

## Confirmation

- `testTurnsTheseSlicesOnForEveryRole`, `testRefusesAHostThatNamesNoRepository`,
  `testRefusesAServerThatNamesNobody`, `testLeavesToEachRoleOnlyWhatIsItsOwn`,
  `TestCompleteRefusesARoleThatIsNotOneWithItsSettings`.

## Critique

- With `user` out of the role, a `role` written wrong, as the word `server`, read as no server:
  the installer offered it people with no SSH key, and only the evaluation stopped it.
  Accepted: it refuses such a role before any question.

## Consequences

- A fork moves the two lines of each `host.nix` out of the role, by hand, with its next merge.
- A new role states only what is its own.

## Revisit when

- A role has no person, updates from nowhere, or needs not all eight slices.
