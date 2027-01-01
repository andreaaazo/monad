<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0231. The losses of the two server roles are accepted, each by who was asked

- Status: Accepted
- Date: 2026-12-31
- Area: `roles`, `installer`
- Decided by: the user in person, where the tables say so; for the rest the session `manager-monados`, by a general
  delegation of the user in person that day, not by their yes on each point

## Context

Eighteen ADRs left a loss to confirm before the first server.

## Drivers

1. Transparent: who said yes to what.
2. The word of the user (principle 17).
3. Essential (principle 10).

## Options

| Option | 1 | 2 | 3 |
| --- | --- | --- | --- |
| Status quo: roles closed | no | kept | no server |
| "Confirmed" in each status | no: two hands in one word | read into it | a word each |
| **One table, two hands apart** | yes | what they heard | one ADR |

## Decision

"User": in person, on 2026-12-31, from the list of the losses ("IL resto si va bene cosi").

| ADR | User | Session |
| --- | --- | --- |
| 0163 | 64 letters after each restart; the provider reads the memory and changes the start; the price until it is deleted | no provider was tried |
| 0164 | who learns the passphrase opens every copy; one disk and no backup | – |
| 0183 | – | its division stays, never shrinks |
| 0130 | chosen disks and stick erased; recovery passphrase on paper alone | the layout worked out |
| 0112 | off after some faults until you go there | – |
| 0113, 0119, 0121, 0153 | slower than a plain NixOS | each number; RAID5 out |
| 0095, 0089 | – | our start alone; by BIOS too |
| 0108, 0152 | – | `keep` erases a half: it asks each time; halves never join (0230) |
| 0123, 0129, 0132, 0139 | – | rare writes lost when disks return |
| 0109 | – | nothing left: no name is public (ADR 0194) |

With no ADR:

- User, at home: who takes server and stick reads all; no backup; it never calls you; updates by hand.
- Session, in the cloud: it never calls you; everyone reaches port 22; updates the day a release comes.

The user put the backup off: until then, nothing in one copy. This erases nothing: installer and `keep` ask first.

- Their status is "Accepted (0231)", a word past some budgets (the session agreed).
- It wins on 1, 2.
- Details: `claude_docs/code/roles/cloud.md`.

## Rejected

| Option | Loses on | Would win if |
| --- | --- | --- |
| Status quo | 3 | a loss were refused |
| One word in each status | 1, 2: nobody named the format of 0183 to the user | one hand had confirmed all |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The user refuses a row | until the first server a format changes for free | none |

## Confirmation

- The layout is asked: `TestCompleteWorksOutTheDisksOfAServer`; `erase` too:
  `TestInstallErasesTheDisksOnlyAfterTheWholeWord`, `TestKeepRefusesWhatItCannotJudge`.
- No two halves join: `disks-spares`.

## Critique

- 0095, 0108 and 0130 wanted the user in person. Accepted: the header says by which hand.

## Revisit when

- The user refuses a row; a backup exists.
