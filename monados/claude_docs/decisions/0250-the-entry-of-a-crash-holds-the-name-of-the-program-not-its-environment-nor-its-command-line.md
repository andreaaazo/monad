<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0250. The entry of a crash holds the name of the program, not its environment nor its command line

- Status: Accepted
- Date: 2027-01-01
- Area: `modules/persistence`
- Decided by: the manager session, on the user's delegation

## Context

- By default systemd 262.2 puts in the entry of a crash the environment and the command line, where a
  token may be (`src/coredump/coredump-context.c`; trial), and the journal is kept.
- No setting of `coredump.conf` or `journald.conf` leaves one field out (read).

## Drivers

1. Private (principle 16): nothing the program held, whatever a later systemd adds.
2. A server still says what crashed, and where.
3. Least and native (principles 8 and 10).

## Options

Tried as a service and a person, journald awake and stopped, on Linux 6.18, as every host, and 7.4:
`systemd-coredumpd` writes the entry from 6.19, `systemd-coredump@` before.

| Option | 1. Private | 2. What and where | 3. Least |
| --- | --- | --- | --- |
| Status quo | no | all | one line |
| A. `LogFilterPatterns` on both | no: a late journald keeps all | as B | as B |
| **B. Both units see no journal** | yes | name, user, signal; the lines of the kernel and of the unit. Not the executable, folder, stack trace | one setting, twice |
| C. `LogNamespace`, no storage | yes | as B | another journald; a cycle drops `systemd-coredumpd` |
| D. No handler, no file | yes | nothing of a person's program that aborts | four units less |

## Decision

- Chosen: B, by `TemporaryFileSystem=/run/systemd/journal:ro`: with no socket `sd_journal_sendv` does
  nothing (`sd_journal_print(3)`). The name comes before, by the kernel's helper outside the unit or
  the worker's standard error.
- `ProcessSizeMax = 0`: no memory touches the disk for a trace nobody reads.
- It loses on driver 2 alone.
- Details: `claude_docs/code/modules/persistence.md`.

## Rejected

| Option | Loses on | Would win if |
| --- | --- | --- |
| A | 1 | journald knew an ended program's unit |
| C, even in memory for some hours | 3 | somebody read the trace |
| D | 2 | the kernel named each program that aborts |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A later systemd finds another way | the whole journal is read | VM test `persistence` |
| `systemd-coredumpd` writes | closed too | by hand alone, on 7.4; from Linux 6.19 that test covers it |
| Before 6.19, a crash of journald or PID 1 writes its environment | no secret is there | read, not verified |

## Confirmation

- `testKeepsOnlyTheNameOfACrashedProgram`; that VM test: two crashes leave two names, no token.

## Critique

- Full, two critics, 5 findings, all accepted. The strongest: what a crash wrote before stays.

## Consequences

- It stays up to 90 days on a server, with no limit on a PC. `journalctl --rotate --vacuum-time=1s`, as
  root, removes it with the whole journal.
- A child that dies while its service lives leaves a name of 15 characters, no unit.
- The trace returns until the next start: `ProcessSizeMax=32G` in `/run/systemd/coredump.conf.d/`,
  `TemporaryFileSystem=` in `systemctl edit --runtime --drop-in=trace` of the unit (trial, 6.18), a restart
  of `systemd-coredumpd` (read). Each crash then writes both in the kept journal; undoing it removes
  nothing.
- Other lines hold command lines: `_CMDLINE`, a shell's for a dead child.
