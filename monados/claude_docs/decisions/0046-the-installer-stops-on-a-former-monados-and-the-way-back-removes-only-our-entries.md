<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0046. The installer stops on a former monadOS, and the way back removes only our entries

- Status: Accepted
- Supersedes: 0031
- Date: 2026-12-20
- Area: `installer/program`
- Decided by: user

## Context

ADR 0031 chose `--append`, Microsoft's KEK 2023 by `--custom` where missing, a backup,
and a way back (R15) that removes what the installer added. The review
`claude_docs/reports/reviews/2026-12-20-design-secure-boot-2.md` found that `sbctl reset`
removes only entries of our owner, not the KEK 2023 owned by sbctl's custom GUID (finding
2); that a reinstall backs up a former monadOS's entries as the firmware's (6); that the
factory keys may drop a CA Windows needs (7); and that KEK 2023 went to firmwares with no
key of Microsoft (13). The user approved the corrections on 2026-12-20, in the design
`claude_docs/reports/designs/2026-12-20-secure-boot-3.md`.

## Drivers

1. Reversible, principle 17: R15 does what it says.
2. Secure, principle 16: no trust added beyond the need.
3. Resilient: Windows starts after R15.

## Options

| Option | 1. Reversible | 2. Secure | 3. Resilient |
| --- | --- | --- | --- |
| ADR 0031 as it is | R15 fails on KEK 2023 (`reset.go`) | KEK 2023 on any firmware | a reinstall loses the true backup |
| The corrections | R15 removes ours, says KEK 2023 stays | KEK 2023 only beside KEK 2011 | stops before the erase |

## Decision

- Chosen: before the erase, an entry of KEK or db named "Database Key" or "Key Exchange
  Key", or owned by sbctl's custom GUID, stops the installer with R15's steps; KEK 2023
  only where the KEK holds Microsoft's KEK 2011; the rest of ADR 0031.
- R15: `sbctl reset --partial db`, then `KEK`, with `--cert-files` naming our
  certificates; Microsoft's KEK 2023 stays, said in the steps. The maker's PK through the
  firmware's factory keys only once db equals `dbDefault` (equal on the ASUS, read
  2026-12-20).
- Details: `claude_docs/code/installer.md`, once increment 2 ships.

## Migration plan

1. The steps of the release, as ADR 0031, with R15 as above.
2. Backup: `${monad.persistence.root}/keys/sbctl/backup`, and the factory keys.
3. Test before the release: `test:iso` on a maker's KEK with no KEK 2023; R15 there.

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| a former monadOS whose keys sbctl named otherwise | the custom GUID of its KEK 2023 | Go unit test with both |
| Windows minds the owner of the KEK 2023 | added only where missing | not verified |

## Confirmation

- A Go test fails when a former monadOS does not stop the plan; `test:iso` fails when R15
  leaves db and KEK unlike the backup, KEK 2023 aside.

## Critique

- No critic: the design answers a second review (ADR 0034).

## Consequences

- R15 leaves Microsoft's KEK 2023 where the installer added it.

## Revisit when

- sbctl removes entries of any owner, or changes how it enrolls.
