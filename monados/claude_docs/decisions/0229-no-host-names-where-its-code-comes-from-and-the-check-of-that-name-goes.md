<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0229. No host names where its code comes from, and the check of that name goes with it

- Status: Accepted
- Date: 2026-12-31
- Area: `roles`, `core`, `modules/nix`, `installer/program`
- Decided by: user, that `repository` leaves the host (ADR 0194); the session `manager-monados`, by delegation, that the check
  goes too

## Context

- ADR 0194 takes `repository` out of the host. ADR 0117 still has two lines on it: "`disks`, `repository` and `user` have no
  default", and that no host without `placeholder` evaluates with an owner that begins with `example--`.
- That check answered one threat: who copies `r2d2` takes the code of root from a name that anyone may register on GitHub.

## Drivers

1. Secure (principle 16): a control answers a threat.
2. Essential (principle 10), and no question whose answer changes nothing (principle 19).

## Options

| Option | Secure | Essential |
| --- | --- | --- |
| Status quo: the field, its question and its check | the check guards a value that no update reads | a false question |
| The check moved to the address of monad in `flake.nix` | nobody copies that address from an invented host: the template has the true one | a new check with no threat |
| **None of them** | the threat is gone with the field | three files and a question less |

## Decision

- Chosen: `monad.host.repository`, `monad.nix.origin` and `core/placeholder.nix` go. It wins on those two lines of 0117.
- `placeholder` stays: the installer and `cloud` refuse invented data by it (ADR 0079).
- Why it wins: on both drivers.
- Details: `claude_docs/code/hosts.md`, `claude_docs/code/roles.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 2 | `modules/nix/updates.nix` reads the folder alone | an update read the host again |
| The check on `flake.nix` | driver 2 | `template/flake.nix` | the template left the address to its owner |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A `host.nix` written before has the line | it does not evaluate, and the error names the field: delete that line | `testRefusesAnUnknownField`; tried with that line |
| The question comes back | the fields of a host are a literal | `testAsksOnlyWhatAHostFileMaySay` |

## Confirmation

- `testAsksOnlyWhatAHostFileMaySay`, `testUpdatesFromTheFolderWhereItIsWhole`.

## Critique

- Two lines of 0117 stood against the code, with no ADR that wins on them. Accepted: this one.

## Consequences

- A fork is named once, in `flake.nix`.
