<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0079. A placeholder host says it is one, and the installer refuses it

- Status: Accepted
- Date: 2026-12-24
- Area: `contracts/host`, `hosts`, `installer/program`
- Decided by: the session `manager-sessioni-claude`, which the user delegated; the
  placeholder itself, user

## Context

- The user wants a server host with an invented name and invented disks, evaluated in CI
  as every host, that nobody installs by mistake.
- Its disks stop nobody: for a disk the machine lacks, the installer offers another
  (`device`, in `installer/program/internal/interview/facts.go`).
- The spec: `claude_docs/reports/specs/2026-12-24-the-server-role.md`, S10.

## Drivers

1. Secure (principle 16): an installation erases disks, and cannot be undone.
2. Strict (principle 11): the refusal is said, with its reason.
3. Essential (principle 10).

## Options

| Option | Secure | Strict | Essential |
| --- | --- | --- | --- |
| Status quo, invented disks | another disk is offered, then erased | silent | yes |
| A warning | a person may go on | said, not enforced | one text |
| The host says it is a placeholder | refused before a question | an error with its reason | one field |

## Decision

- Chosen: the contract of the host holds the mark, and the installer stops on it before it
  asks or erases anything.
- It holds for the server and the cloud. `vader` has none: it is the workstation the user
  will install.
- A person removes the mark by hand when the machine becomes real.
- Why it wins: only a refusal keeps the disks. It loses on Essential, by one field.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | Secure | `facts.go`, read | the installer refused a missing disk |
| A warning | Strict | – | an installation could be undone |
| The mark on `vader` too | Essential | the user installs it as it is | `vader` stayed invented |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The mark is left on a real machine | the installer names it, and how to remove it | the test of the refusal |
| The mark is removed on an invented host | the review of its pull request | none: a hope |

## Confirmation

- `TestNothingStartsForAHostThatCannotBeInstalled`: the installer reads the host, then stops
  before any other program, question or change of its files.

## Critique

- The critic of the spec raised nothing against it: the ISO test brings its own hosts, so
  the refusal does not block it.

## Consequences

- CI evaluates and starts a placeholder as every host.
