<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0130. The installer of a server asks everything before the erase, and writes its start last

- Status: Accepted (0231)
- Date: 2026-12-26
- Area: `installer/program`
- Decided by: the session `manager-sessioni-claude`, which the user delegated; **the first erase of a real
  server, the layout worked out and the passphrase on paper alone, to be confirmed by the user in person**

## Context

- The user wants any number and kind of disks (ADR 0088), and a cut installation that never looks good.
- Today a server shows its passphrase after the erase.
- The design: `claude_docs/reports/designs/2026-12-26-a-server-installed-from-the-iso.md`.

## Drivers

1. Resilient: no cut, wrong size or unwritten passphrase loses data.
2. Agnostic: no list of machines.
3. Minimal (principle 10).

## Options

| Option | Resilient | Agnostic | Minimal |
| --- | --- | --- | --- |
| Status quo: `host.nix` by hand | a wrong size stops after the wipe | yes | no code |
| Ask each option of the disks | the same wrong size | yes | nine questions |
| A fixed set of layouts | yes | no | a table |
| **Worked out and shown; all asked first; the start last** | yes | yes | one Go package |

## Decision

1. The owner chooses the disks; the layout follows from the fastest kind:

   | Disks | Layout |
   | --- | --- |
   | one | `alone`, `md` |
   | two or more of the fastest kind | they are `fast`, `btrfs` |
   | one of the fastest kind, and others | a pair on `md`: it is copied on the fastest other that holds it; if none does, the largest other is `fast`, copied on it |
   | what is left, the rest of the partner included | two or more: `large`; one, or a rest under 1 GiB: `none` |

   `systemSize` is 64 GiB, or 24 when a disk is under 128 GB. A lone fast disk leaves 64 MiB free, for a
   smaller copy. The owner reads it in plain words and says yes; when speed leaves a disk unused and room does
   not, they choose. What does not fit is refused before the erase. A hand-written `host.nix` is only checked.
2. Password and recovery passphrase come before the word `erase`; two of its eight groups are typed back.
3. For every role the start is written last, but for the Secure Boot keys and the log. A cut one does not
   start, and is run again whole.

- Why it wins: on 1 over the first two, on 2 over the third. It loses on 3, for a step done once.

## Rejected

- The status quo and asking lose on 1; asking wins if owners want others.
- A fixed set loses on 2; wins on known machines.
- The copy on the largest: an NVMe waits for an HDD beside an equal SSD.

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A layout refused, or that does not fit | one table of shapes | the real module, `sgdisk` on empty files |
| A cut format taken for good | every disk is wiped first | `installer-cut` |

## Confirmation

- That table, the Go test of the order, `installer-server`, `installer-cut`.

## Critique

- Of both critics: the rule refused an NVMe with a smaller SSD. Accepted: the pair takes either role.

## Consequences

- Another layout is a new installation.
