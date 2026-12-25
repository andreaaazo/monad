<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0088. The server role names no machine, and reads or adapts to what differs

- Status: Accepted
- Date: 2026-12-25
- Area: `roles`
- Decided by: user

## Context

The user, in person, on 2026-12-25: «il ruolo non deve valere in base a quanti dischi o a come è
fatto, deve essere ottimizzato e funzionale in ogni caso, indipendente dai dischi o da altro». The
analysis: `claude_docs/reports/specs/2026-12-25-the-server-role-on-every-hardware.md`.

## Drivers

1. Agnostic: the real machine is not known, and may change.
2. Optimized, Lightweight: the least and the widest machine both use what they have.
3. Essential (principle 10).

The words of the user are a constraint.

## Options

| Option | Agnostic | Optimized | Essential |
| --- | --- | --- | --- |
| Status quo: silent past the disks | no: a new processor closes the disks once its report is deployed (evaluated) | no: 5 GiB of 1 TiB for one table (inferred, `zram_drv.c:1597`) | nothing |
| Values tuned for one machine | no: the machine is not known (the user) | the best on that one (inferred) | one set of values |
| Classes chosen in the host | what the owner classifies | by class (inferred) | a setting, and tests for each class |
| No value of a machine: read from its report, or left to what adapts while it runs | yes, on six reports but for the faults of the spec (evaluated) | less than one tuned machine (inferred, not measured) | tests alone |

## Decision

- Chosen: no value of a machine, in the role or in the slices it turns on.
- What differs is read from the hardware report, or adapts by itself; what neither can tell, as
  the disks and the stick, is data of the host, which the installer writes.
- Why it wins: on driver 1, by the constraint. It loses to one tuned machine on driver 2,
  accepted: a loss against plain NixOS turns a benchmark red.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | drivers 1 and 2 | the table of the spec, "Problem" | – |
| One tuned machine | driver 1 | the user's words | never |
| Classes | drivers 1 and 3 | no fact of a machine that the report or the kernel does not tell | a setting were found that neither can tell |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| Invented machines miss a fault of a real one | the report of the real machine joins them before its installation | the first real server |
| A value of one machine enters as a number, with no name | two reports, one host: any difference off the list of S15 fails | S15 |

## Confirmation

- None until S15 and H19 of the spec ship, at step 3 of the server.

## Critique

- The strongest objection: unit tests alone remove the known faults, and the first real report
  would say which machines deserve CI. Not taken: memory that runs out, or a card that holds the
  start, show in no evaluation. The matrix had no evidence: accepted, each cell says it.

## Consequences

- Workstations keep their choices: ADR 0013 stands for them.
- `README.md`, "Tailored Build", does not hold for a server.
