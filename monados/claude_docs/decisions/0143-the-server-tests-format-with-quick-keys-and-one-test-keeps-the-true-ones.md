<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0143. The server tests format with quick keys, and one test keeps the true ones

- Status: Accepted
- Date: 2026-12-26
- Area: `modules/disks`, `core`
- Decided by: the session `manager-sessioni-claude`, which the user delegated

## Context

- It wins on one line of ADR 0140, the quick key, rejected unless one piece kept the real one.
- argon2id takes 26 to 28 s for each LUKS of an install, 3 to 7 s to open at a start (CI logs).

## Drivers

1. No machine but one of a test may have a quick key, from principle 11.
2. A pull request on a server waits less, from principle 14.
3. The true keys stay tested on each pull request that touches them, from principle 4.

## Options

| Option | Driver 1 | Driver 2 | Driver 3 |
| --- | --- | --- | --- |
| Status quo | nothing to guard | the last job ends at 764 s | every test |
| A. The test machines pass `extraFormatArgs` to disko | an evaluation refuses it elsewhere | 92 s less at the median (−10 to 125), simulated on 50 runs | one whole test |
| B. A quick `cryptsetup` over the real one | nothing to guard | 10 s more than A (inferred) | another program runs |

## Decision

- Chosen: A, on the slot of the key file; the recovery slot stays argon2id.
- `core/`, on every machine but those of slice tests and benchmarks, refuses a format that weakens a key; a unit
  test lists each file that formats.
- `disks-true-keys` installs, starts, replaces a disk, and reads that each slot is argon2id.
- It wins on driver 2 over the status quo, 3 over B.
- Details: `claude_docs/code/modules/disks.md`, `code/core.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | 2 | the simulation | long jobs had no keys |
| B | 3 | a workaround (principle 8) | disko took no arguments |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A host, or what the installer plans, gets a quick key | its evaluation stops | unit tests on a workstation and a server |
| The ISO, or the code, formats out of disko | the list of the files that format | red on one more |
| A test keeps the true keys, or this one loses them | the list of the tests with them | red on both |
| A fault only a slow opening shows | `disks-true-keys`, `disks`, `test:iso` | the CI jobs |

## Confirmation

- `tests/keys.nix`, `tests/nodes.nix`, `core/tests.nix`, `disks-true-keys`.

## Critique

- "`-i1` passes, and the test reads only the name argon2id." Accepted: the refusal reads each line that formats.
- "The true keys are seen on one layout, two btrfs disks." Accepted: the test took that of `disks-scrubbed`.

## Consequences

- The other server tests no longer see how long a key file takes to open at a start, nor its memory.
  `disks-true-keys` sees both, on 1 GiB of RAM; no test on less.
- One test more, about 7 minutes; 18 machine minutes less a run.
- `bench:disks-server` had these quick keys already: its machines are unchanged.

## Revisit when

- disko passes arguments to `luksAddKey`: the recovery slot is the 8 s left of each format.
