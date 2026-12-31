<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0231. The losses of the two server roles are accepted, each by who was asked

- Status: Accepted
- Date: 2026-12-31
- Area: `roles`, `installer`
- Decided by: the user in person, where the tables say so; the session `manager-monados`, which the user delegated,
  for the rest

## Context

Eighteen ADRs left a loss to confirm before the first server, and the two reviews of
`claude_docs/reports/reliability/` hold the roles until each has its answer.

## Drivers

1. Transparent: who said yes to what.
2. The word of the user (principle 17), never given for them.
3. Essential (principle 10).

## Options

| Option | 1 | 2 | 3 |
| --- | --- | --- | --- |
| Status quo: roles closed | no | kept | no server |
| "Confirmed" in each status | no: two hands in one word | read into it | one word each |
| **One table, the two hands apart** | yes | only what they heard | one ADR |

## Decision

"User": in person, on 2026-12-31, from the list of the losses ("IL resto si va bene cosi").

| ADR | User | Session |
| --- | --- | --- |
| 0163 | 64 letters after each restart; the provider reads the memory and changes the start; the price until it is deleted | no provider was tried |
| 0164 | who learns the passphrase opens every copy; one disk and no backup | – |
| 0183 | – | the disk stays divided so, never shrinks |
| 0130 | chosen disks and stick erased; recovery passphrase on paper alone | the layout worked out |
| 0112 | off after some faults until you go there | – |
| 0113, 0119, 0121, 0153 | slower than a plain NixOS | each number, limit and measure; RAID5 out |
| 0095, 0089 | – | our start alone; by BIOS too |
| 0108, 0152 | – | `keep` erases a half: it asks each time |
| 0123, 0129, 0132, 0139 | – | rare writes lost as a disk comes back |
| 0109 | – | nothing left: no name is public (ADR 0194) |

With no ADR that waited:

- User, at home: who takes server and stick reads all; no backup; it never calls you; updates by hand.
- Session, in the cloud: it never calls you; everyone reaches port 22; updates the day a release comes.

The user put the backup off: until then, nothing whose only copy is there.

- Their status is "Accepted (0231)", a word past the 600 of some: agreed by the session.
- It wins on 1 and 2.
- Details: `claude_docs/code/roles/cloud.md`.

## Rejected

| Option | Loses on | Would win if |
| --- | --- | --- |
| Status quo | 3 | a loss were refused |
| One word in each status | 1, 2: nobody named the format of 0183 to the user | one hand had confirmed all |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The user refuses a row | before the first server a format changes for free | none |

## Confirmation

- None: words.

## Critique

- PENDING: the critics of this change.

## Consequences

- From the first real server each format is one-way.

## Revisit when

- The user refuses a row; a backup exists.
