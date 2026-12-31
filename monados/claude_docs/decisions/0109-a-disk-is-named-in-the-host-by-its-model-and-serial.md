<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0109. A disk is named in the host by its model and serial

- Status: Accepted (0231)
- Date: 2026-12-25
- Area: `modules/disks`, `installer`, `hosts`
- Decided by: the session `manager-sessioni-claude`, which the user delegated. The user confirms it
  in person before the first real machine enters the repository

## Context

- `host.nix` is public for good. The installer preferred the maker's number, an EUI (NVMe) or a WWN
  (SATA, SAS), to hide the serial.
- Equal disks can share it, and the name moves between them: a reinstall erases the other.
- A constraint of the user: `/dev/disk/by-id` (ADR 0049).
- `claude_docs/reports/security/2026-12-25-what-a-host-publishes.md`.

## Drivers

1. Resilient: the name erases one disk, present or not.
2. Private (principle 16).
3. Minimal (principle 10).

## Options

| Option | Resilient | Private | Minimal |
| --- | --- | --- | --- |
| Status quo: EUI or WWN first | no: the name moves (trial on SATA; `core.c:4053`, Linux 6.18) | 29 of 113 hold the end of the serial | a rank, a mark |
| The serial when twins are seen | not with the declared one unplugged (trial) | most serials hidden | the most code |
| No name in Git: asked at install | as good as each answer | yes | largest change |
| **Model and serial** | yes, but twins with one serial, which rule 2 stops | the serial is public | less code |

## Decision

1. The installer writes the name with model and serial: `ata-`, `nvme-<model>_<serial>_<n>`, `mmc-`.
   First it says that the name is public.
2. A disk without one (virtual, SAS, RAID card; `usb-`, whose serial can be the adapter's) gets
   another name of `by-id`, and it says so. Either is good only when no other disk
   present claims it, by `udevadm info` (trial), and never `lvm-pv-uuid-`, which the format erases.
3. With no such name it stops, and says why. For a declared disk that is missing it asks again,
   showing the name and contents of each other.
4. The type refuses `nvme-eui.`, `nvme-uuid.` and `wwn-`, for hosts written by hand.

- It wins on drivers 1 and 3. It loses on 2, accepted: the serial adds only the maker's warranty
  page. In `facter.json` (ADR 0107) nothing would read it.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo; the serial for twins only | 1 | above | makers kept their numbers unique |
| No name in Git | 3 | ADR 0049 | the user reopened it |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A SAS name is the WWN again (`scsi_serial.c:38`); adapters can share a serial | rule 2; the screen before the erase | with both, `machine_test.go`; one unplugged, none |
| A disk of the cloud has no name | rule 3; ADR 0085 names it by its place | none |

## Confirmation

- `machine_test.go` (twins, one unplugged, one serial for both, no serial, no name), and
  `testRefusesTheNumberOfTheMaker`.

## Critique

- The draft kept the EUI, and took the twin of an unplugged disk with no question. Accepted.
- The menu showed equal disks as equal lines. Accepted: rule 3.

## Consequences

- No host changes: the only one has made-up names. A fork with a refused name
  writes the other, then updates.

## Revisit when

- A published serial does harm.
