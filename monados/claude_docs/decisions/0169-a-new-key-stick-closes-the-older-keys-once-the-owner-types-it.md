<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0169. A new key stick closes the older keys, once the owner types it

- Status: Accepted
- Date: 2026-12-31
- Area: `modules/disks`
- Decided by: the manager session, on the user's delegation

## Context

- `sudo monad-disks stick` left each older key: a lost stick opened the system for ever.
- The design, `claude_docs/reports/designs/2026-12-30-a-new-key-stick-for-a-server.md`, left the drop "To decide" (1), as
  one-way. That session's answer: yes, with the door kept by the owner, at the command. It reports that on 2026-12-31 it
  told the user, who said "Ora e corretto" and left it the open decisions: no yes of theirs to closing a key.
- Its "To decide" 3, a line for a skill: accepted, for the work that writes them all.

## Drivers

1. Secure: a lost stick opens nothing in use.
2. Resilient: no step leaves its owner with no way in.
3. Principle 17: what has no way back is the owner's to say.

## Options

| Option | 1 | 2 | 3 |
| --- | --- | --- | --- |
| Status quo: no key leaves | no | yes | yes |
| Each run drops them, unasked | yes | good copies die | no |
| Only a stick said lost | a thrown one may still read | yes | yes |
| **Each run asks, and drops them on `close`** | yes, once typed | good copies die, by the owner's word | yes |

## Decision

- Chosen: the last. The question names what stops opening the disks, that nothing brings it back, and the disks that
  keep the older keys. Any other answer keeps all, and says so.
- It wins on 1 over the status quo, on 3 over the unasked.
- With a stick that opens already, the command asks again: after a cut, a no, a later loss.
- Details: `claude_docs/code/modules/disks/close.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | 1 | the older key opens (trial) | none were lost |
| Unasked | 3 | principle 17 | a key came back |
| Only a lost one | 1 | a broken one may still read | many copies |
| `cryptsetup reencrypt`, a new key for the disk itself | 2 | it writes the whole system again, in use | the older header had leaked |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| It drops the new key, or the passphrase | each must open a slot, which stays | `TestStickClosesNoKeyWhenItIsNotSureWhichAreOlder` |
| The new stick opens here, not at a start | the passphrase stays | `disks-stick` starts by it, then alone |
| A cut between two slots | the next run | `TestStickClosesTheRestOnTheNextRunWhenOneStopsHalfway` |

## The plan of the door

- Migration: none: no update closes a key.
- Backup: the recovery passphrase, proved in the same run.
- Test before a release: `disks-stick`.

## Confirmation

- `close_test.go`; `disks-stick`.

## Critique

- "A one-way door with no yes of the user on record", both critics, blocking. It fell for the change: only the owner's
  word closes a key. One kept it for the merge, which that session took as two-way: a revert undoes it.

## Consequences

- A good copy of an older stick dies too. A disk that is out keeps the older keys (ADR 0156).
