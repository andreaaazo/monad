<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0041. The system of a server, and the data of a lone fast disk, are md RAID1 over dm-integrity on each leg, with a system spare on every other disk

- Status: Accepted
- Supersedes: 0040
- Date: 2026-12-20
- Area: `modules/disks`
- Decided by: Claude, approved by user

## Context

The review `claude_docs/reports/reviews/2026-12-20-design-the-disks-of-the-server-2.md`
found that md `repair` copies the first leg read over the others, so btrfs DUP over md
can lose a good copy (finding 1); that LVM raid1 must turn integrity off to repair a leg
(finding 2); and that a system member active on every disk writes at the slowest one's
speed (finding 3). The analysis:
`claude_docs/reports/designs/2026-12-20-the-disks-of-the-server-2.md`. Asked three times,
for the lone fast disk, where the system lives and this shape, the user answered "Lo sai
tu, applica le design characteristics", on 2026-12-20.

## Drivers

1. Resilient: every block repaired from a good leg; a rebuild with nobody there.
2. Fast: writes at the fast disks' speed.
3. Optimized: the space of the fast disks.

Constraint of the owner: never lose data.

## Options

| Option | Resilient | Fast | Optimized |
| --- | --- | --- | --- |
| Status quo: ADR 0040 | LVM's window; every member active | the slowest disk | 1% |
| md, LUKS, btrfs DUP, a scrub per leg | a double bad copy reads as an error | the fast disks | half |
| md over dm-integrity, spares elsewhere | every read repairs (`md.4:748-765`) | the fast disks; the journal writes twice | 1% |
| btrfs RAID1 across kinds | native | half the reads slow (`fs/btrfs/sysfs.c:1320-1324`) | all |

## Decision

- Chosen: md RAID1 over dm-integrity, journal mode, under LUKS and btrfs, for the system
  and for a lone fast disk with its write-mostly partner; a system member on every disk,
  active on the fast disks and the partner, a spare elsewhere; `repair` never runs.
- Integrity in the initrd follows nixpkgs's `dm-verity.nix` pattern until NixOS has a
  module (principle 8).
- Why it wins: on all three drivers; it costs the journal's writes and initrd units.
- Details: the design, choices 2 and 3; `claude_docs/code/modules/disks/server.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| ADR 0040 | drivers 1, 2 | the review, findings 2, 3 | LVM kept integrity through a repair |
| DUP with a scrub per leg | driver 3 | half the disk | the initrd could not carry integrity |
| btrfs RAID1 across kinds | driver 2 | `pid` only | btrfs preferred a device |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The boot with a member gone stops at integrity | `integritytab` with `nofail` | the VM test of increment A |
| The journal slows writes below X | bitmap mode, in an ADR | the benchmark of increment E |

## Confirmation

- The VM test of increment A: a block changed on each leg reads right, and the system
  boots with a member gone.

## Critique

- `claude_docs/reports/reviews/2026-12-20-design-the-disks-of-the-server-3.md`: the
  stacks hold; finding 1, blocking, accepted: the masked timer names an array mdadm
  never creates without `CREATE names=yes`, so the partner set mounts with a disk gone.

## Consequences

- The yes on formatting the first server comes with its installer.

## Revisit when

- NixOS ships a module for `integritytab` in its initrd.
