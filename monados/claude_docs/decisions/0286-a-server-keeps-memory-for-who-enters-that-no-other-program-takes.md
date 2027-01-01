# 0286. A server keeps memory for who enters, that no other program takes

- Status: Accepted
- Date: 2027-01-02
- Area: `modules/ssh`, `roles`
- Decided by: the session `manager-monados`, by delegation of the user

## Context

- After ADR 0280 a program that leaks still shuts the owner out of a server on one hard disk for 31 and 40 s: ADR 0252 wants 20.
- Short of memory, the kernel throws away the files of sshd, logind, D-Bus, the journal and systemd, and each waits for the disk to read
  them again (measured each second). A server full with no leak is at the limit too: entries of 9 to 20 s.
  Report: `claude_docs/reports/reliability/2027-01-01-the-server-and-cloud-roles-under-load.md`.

## Drivers

1. The owner gets in (ADR 0252).
2. The rest loses nothing: a build, a service, an update, fast disks.
3. Essential (principle 10).

## Options

One hard disk, two pairs each, today > with it. "Shut out": the longest time with nobody let in, seconds.

| Option | 1. Leak, disk busy | 1. Leak, data that do not shrink | 1. Full, no leak: worst entry |
| --- | --- | --- | --- |
| ADR 0280 alone | 68 > 31, 103 > 40 | @@RANDOM@@ | 20 > 13, 9 > 9 |
| `memory.min` alone | 89 > 18, 84 > 26 | 130 > 44, 153 > 44 | not run |
| **Both** | 79 > 19, 55 > 22 | 154 > 30, 74 > 33 | 12 > 3, 17 > 4 |

## Decision

- `modules/ssh` gives `memory.min`, which the kernel takes back from nobody (`cgroup-v2.rst`, 6.18.71): 96 MiB to `entry.slice`, with
  sshd, logind, D-Bus and the journal; 96 to the sessions; 32 to systemd. In use at rest: 31, 21 and 57.
- **The limit of ADR 0252 is nearly held, not held**: 21.8 s in one pair of two, and 30 and 33 with data that do not shrink. The rule
  written before the runs, under 20 in each, was not passed. It enters as the first cure that lets the owner in: 4 entries of 216
  failed, where 65 did.
- @@CLOUD@@
- @@PAIR@@
- No option: a server without it is not wanted, and the amounts are measured. Not on a workstation: nobody enters it.

## Rejected

| Option | Loses on | Would win if |
| --- | --- | --- |
| ADR 0280 alone | 1 | – |
| `memory.low` | 1: the kernel takes it back when nothing else is left, the state of a leak (`cgroup-v2.rst`) | the reserve starved a service |
| A limit on every other program | 2: no service has one to measure yet | the first service: its own `MemoryMax` |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A session of the owner, or a visit of `monad-folder`, uses the 96 MiB of the sessions | the next login still has sshd | none: a limit |
| Ending the sessions ends sshd | its slice is another | the test of `ssh`: `loginctl terminate-user`, then in again |
| A switch leaves logind and D-Bus where they were until the next start | no reserve for them, as before | the same test, from a version without it |

## Confirmation

- `testReservesMemoryForWhoEntersAServer`; `memory-of-who-enters` of `test:host` reads the kernel. No benchmark holds the gain: `bench:memory`
  would, a work of its own.

## Critique

- PENDING.

## Revisit when

- The first service: what it needs is weighed beside these 224 MiB, a ninth of the smallest server.
