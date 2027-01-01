<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0268. The name of a host has one form, the one the installer takes

- Status: Accepted
- Date: 2027-01-01
- Area: `contracts/host`, `installer/program`
- Decided by: the session `manager-monados`, by delegation of the user

## Context

- `monad.host.name` took any text, and NixOS refused a wrong one later, by the name of its own option.
- The installer takes a small letter, then small letters, digits and hyphens, 63 at most (`installation.go`). So `Vader` or `my_pc`
  evaluated, and stopped at the machine.
- No machine is installed yet. Once one is, a stricter form could stop its update: one-way from then.
- Finding R10 of `claude_docs/reports/studies/2027-01-01-base.md`.

## Drivers

1. Fail early (principle 11): at the evaluation, by the field of the host.
2. One fact, one place (principle 9), and the strictest type that fits (principle 3).
3. Reversible (principle 17).

## Options

| Option | Early | One fact | Reversible |
| --- | --- | --- | --- |
| Status quo | no: at the machine | two rules | – |
| The form of `networking.hostName`, not empty | but for capitals and underscores | two rules | a stricter one cannot follow |
| **The form of the installer** | yes | one, held by a test | a looser one can follow |

## Decision

- Chosen: the form of the installer, in the contract. A unit test reads it in `installation.go` too, so neither moves alone.
- Why it wins: drivers 1 and 2, and on 3 it leaves the way open: what it refuses today can be taken tomorrow, never the other way.
- Details: `claude_docs/code/contracts.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | 1 | the error of `a b` named `networking.hostName` (trial) | never |
| The form of NixOS | 1, 2 | `A-1_a…` evaluated, the installer refused it (read) | an owner had such a machine |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| An owner wrote a host by hand with a capital | the error names the field and the form | unit tests |
| The two rules part | the test that reads both | unit test, seen to fail |

## Confirmation

- `contracts/host/tests.nix`: one letter, 63 and 64, a dot, a capital, a hyphen first and last; the form in `installation.go`.

## Critique

- The strongest objection: the first cure took the form of NixOS, and fixed as right, in a test, a name that the installer refuses.
  Accepted: this decision.

## Consequences

- No host of the repository changes. `scripts/run` checks its argument by a looser form, before it looks for the folder.

## Revisit when

- A machine that exists needs a name this form refuses.
