<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0049. A server finds each member by the path of its declared disk

- Status: Accepted
- Date: 2026-12-21
- Area: `modules/disks`
- Decided by: user

## Context

- The server's units and tables found each member by its partition label,
  `system-<n>` or `data-<n>`. A disk put back after its replacement repeats the label, and
  udev points the name at one of the two: the set may open the stale one and start
  reduced.
- Review: `claude_docs/reports/reviews/2026-12-21-modules-disks.md`, finding 5.

## Drivers

1. Resilient, a design characteristic: a set opens the disk it declares, never another.
2. Minimal: no step or record more than the layout needs.

The design asks that each disk be declared in `host.nix` before it joins or replaces
another (`claude_docs/reports/designs/2026-12-20-the-disks-of-the-server-4.md`, choice 6).

## Options

| Option | Resilient | Minimal |
| --- | --- | --- |
| Status quo: the partition label | two disks can answer one name | nothing more |
| `<device>-part<k>`, the order pinned by `priority` | one physical disk per path | a priority per partition |
| A declared PARTUUID, disko's `uuid` | one partition per path | three identifiers per disk in `host.nix`, new at each replace |

## Decision

- Chosen: `<device>-part<k>`, with `priority` 1, 2 and 3 for the ESP, the system and the
  data, read from the declared `device` in `/dev/disk/by-id`.
- Why it wins: on driver 1, at the cost of one number per partition; the labels stay as
  names.
- Details: `claude_docs/code/modules/disks.md`, "The server".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| The partition label | driver 1 | udev keeps one link per label | a disk could never come back |
| A declared PARTUUID | driver 2 | `gpt.nix:84-90,126-138`, disko `a4a30114`: the host holds each one | the installer wrote `host.nix` |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| disko numbers the partitions otherwise | `priority`, which sorts them (`gpt.nix:11,244-247`, disko `a4a30114`) | a unit test of `_index` and of the paths |
| After a replace, an earlier generation of NixOS looks for the disk removed: one leg, the fast data unmounted (the user accepted it, 2026-12-22) | back to the generation that declares the new disk; a PARTUUID has the same cost | none: inferred from integritytab |
| A disk swapped without its declaration | the design's rule: declared, then deployed, then joined | the VM test's node that declares the new disk |

## Confirmation

- `testFormatsWhatAServerNeeds`, for disko's own paths, the ESPs included;
  `testOpensEveryIntegrityInTheInitrd` and `testKeepsTheDataMountedWhenADiskDies`; the VM
  test `disks-server`, after the replace.

## Critique

- `claude_docs/reports/reviews/2026-12-22-modules-disks.md`: disko still formats and
  mounts by label, so the decision was half done; accepted, and fixed since (finding 1).
  The cost on an earlier generation was missing here; accepted, and the user kept the
  decision.

## Consequences

- A disk that replaces another is declared before its first boot as a member.
- Its briefs and replies, kept word for word, call it ADR 0045, its number before `main`
  took that one.

## Revisit when

- The installer writes the host's file, so that it can keep PARTUUIDs.
