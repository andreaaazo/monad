<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0250. A crashed program leaves its name in the journal, and nothing it held

- Status: Accepted
- Date: 2027-01-01
- Area: `modules/persistence`
- Decided by: the manager session, on the user's delegation

## Context

- By default systemd 262.2 writes the environment and the command line of a crashed program, where a token
  may be, in the kept journal (`src/coredump/coredump-context.c`; trial).
- No setting of `coredump.conf` or `journald.conf` leaves one field out (read whole).

## Drivers

1. Private (principle 16): nothing it held is kept, whatever field a later systemd adds.
2. A server still says what crashed, and where.
3. Least and native (principles 8 and 10).

## Options

Tried on Linux 6.18 and 7.4, as a service and as a person, with journald awake and stopped. systemd
uses the first unit before 6.19, the second from it.

| Option | 1. Nothing it held | 2. What and where | 3. Least |
| --- | --- | --- | --- |
| Status quo | no | all, with the stack trace | one line |
| A. `LogFilterPatterns` on the two units | no: a late journald no longer finds the unit, and keeps all | name, unit, the kernel's line | one setting, twice |
| **B. The two units see no journal** | yes | as A | one setting, twice |
| C. `LogNamespace`, with no storage | yes | as A | another journald, and a cycle that drops `systemd-coredumpd` |
| D. No handler, and a pattern that writes no file | yes | no line of a person's program that aborts | two lines, four units less |

## Decision

- Chosen: B. `TemporaryFileSystem=/run/systemd/journal:ro` on `systemd-coredump@` and
  `systemd-coredumpd`: with no socket, `sd_journal_sendv` does nothing, as `sd_journal_print(3)` says.
- The line of the name is written before, by the kernel's helper outside the unit, or by the worker on
  its standard error.
- `ProcessSizeMax = 0`: nobody reads the stack trace, so no memory touches the disk for it.
- It wins on driver 1 over A, on 2 over D, on 3 over C. It loses the stack trace.
- Details: `claude_docs/code/modules/persistence.md`.

## Rejected

| Option | Loses on | Would win if |
| --- | --- | --- |
| A | 1 | journald knew the unit of a program that has ended |
| C | 3 | B stopped working |
| D | 2 | the kernel named each program that aborts |
| The stack trace in a journal in memory | 1: the environment stays there for months on a server | systemd wrote it apart |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A later systemd or Linux takes another way to the journal | both units are closed; the test reads the whole journal | the VM test `persistence` |
| journald or PID 1 crashes: before 6.19 their own environment is written outside the unit | no secret is there | none: read |

## Confirmation

- `testKeepsOnlyTheNameOfACrashedProgram`, and the VM test `persistence`: after two crashes
  and a restart, the whole journal holds the two names and no token.

## Critique

- PENDING

## Consequences

- No `coredumpctl`, and no stack trace. It is back until the next start with `ProcessSizeMax=32G` in
  `/run/systemd/coredump.conf.d/`, and `TemporaryFileSystem=` in `systemctl edit --runtime
  --drop-in=trace` of the unit (trial, 6.18).
- What a program prints stays, as a shell's line of a dead child.
