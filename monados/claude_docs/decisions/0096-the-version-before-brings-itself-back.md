<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0096. A process of the version before, started before the system, brings it back

- Status: Accepted
- Date: 2026-12-25
- Area: `modules/boot`
- Decided by: the session `manager-sessioni-claude`, which the user delegated

## Context

- ADR 0078 wants a version nobody confirms undone alone, and leaves open how, when the new version
  has lost its own way back (A4 of `claude_docs/reports/specs/2026-12-25-the-server-role.md`).
- The analysis: `claude_docs/reports/designs/2026-12-25-the-start-of-the-server-and-the-cloud.md`, choices 4 to 6.

## Drivers

1. Resilient, a design characteristic, by S8: the way back "needs nothing of the new version".
2. Native first (principle 8).
3. Essential (principle 10).

## Options

| Option | 1. Resilient | 2. Native | 3. Essential |
| --- | --- | --- | --- |
| Status quo: nothing | the owner is shut out | – | – |
| Units of systemd: on the kernel's command line in a trial, a service while it runs | need the new systemd; the new version's unit decides if the service is stopped (`switch-to-configuration-ng`, `main.rs:738`) | yes | no program |
| A hardware watchdog | what it watches is of the new version | yes | a non-goal of the spec |
| A process of the version before | needs the new kernel alone (tried in five cases) | no | a small static program |

## Decision

- Chosen: the guard. Each slot starts it before systemd (`rdinit=`), from an archive signed with the
  initrd; in a trial the archive is the one of the version before. It lives until the machine stops,
  and ends both trials: by a restart at home, by a switch in the cloud.
- The version the guard comes from also writes the start, whatever version asks.
- A new version is tried once, by a flag on one disk that GRUB erases first. The trial has a number,
  which each disk repeats: ended on one, it never starts from another.
- Why it wins: on driver 1, which S8 states. It loses on 2 and 3, accepted.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Units of systemd | driver 1 | read in the sources | a new version could be trusted to run systemd |
| `BootNext` for the trial | BIOS | the firmware's variable | the cloud started by UEFI alone |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A process of root outside systemd's sandbox | no socket, signed with the initrd | `/security-analizza`, not run yet |
| It restarts a machine nobody asked to | one rule says when the server is at rest | the unit tests, with increment 3 |
| A power cut right after the flag repeats the trial | none | a hope |

## Confirmation

- The slice tests `update-running` and `update-shut-out`; `update-restarted` with increment 4.

## Critique

- Both critics: with a service as watch, the second update had no way back. Accepted: one process,
  which lives as long as the machine runs.

## Consequences

- 2.3 MiB of memory on every server. A new guard takes effect one restart after its version.

## Revisit when

- systemd learns to go back to the version before by itself, on BIOS too.
