<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0285. The guard looks as a switch ends, so the next command connects after it

- Status: Accepted
- Date: 2027-01-01
- Area: `modules/boot`
- Decided by: Claude, approved by the manager session, delegated by the user

## Context

- `monad-boot` writes a version only for the `sudo` of a connection opened since that version runs. "Since" is when the guard saw it: at
  its look of each second, then each 100 ms until the switch ends.
- A short switch ends before that look. `nh os switch` opens its connection first of all (`nixos.rs`, nh 4.5.2), so pasted after
  `nh os test` it was older than the version, and refused after the whole build. `cloud-bios` was red in CI for it.
- `inotify` was left out before, for 85 lines in place of the looks. Here the looks stay, and it costs 47.

## Drivers

1. Secure (principle 16): a connection proves only what it was opened after.
2. Usable: who pastes both commands is not refused.
3. Essential (principle 10), and no more wakeups at rest.

## Options

| Option | Secure | Usable | Essential |
| --- | --- | --- | --- |
| Status quo | yes | the look comes 0.05 to 0.93 s after a short switch (12 trials) | nothing |
| `monad-boot` waits for the look | yes | no better: the connection is older than the look, however long it waits | a loop |
| A look each 100 ms, always | yes | nearly never refused | ten wakeups a second |
| **The kernel tells when the lock is closed** (`inotify`) | yes | within 0.01 s (12 trials) | 47 lines |
| The guard waits on the lock itself | yes | the same | it would hold it, and fail a switch |

## Decision

- Chosen: `IN_CLOSE_WRITE` on `/run/nixos`, which ends the guard's rest. The look judges as before, so a file closed in the middle of a
  switch writes nothing.
- The looks of each second stay: with no `inotify`, or no folder yet, nothing changes. The watch is asked for at each rest, so a folder
  made again is heard too.
- Details: `claude_docs/code/modules/boot/guard.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | 2 | CI | nh connected late |
| `monad-boot` waits | 2 | read in nh and in `sessions.go` | the connection opened after |
| Each 100 ms | 3 | arithmetic | the guard had few hours to live |
| Waits on the lock | 1 | `main.rs` of NixOS takes it without waiting | it waited |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The kernel tells it just before it frees the lock | the next look is 100 ms later | read in `__fput`, not seen |
| A guard of before | it takes effect one restart after its version | `guard.md` |

## Confirmation

- `TestASwitchIsSeenAsItEnds`, `TestARestEndsWhenAFileOfItsFolderIsClosed`; `hears` of `update-running`; `cloud-bios`, which types both
  commands at once.

## Critique

- The strongest: no test held that the looks stay, as a rest twice as long passed. Accepted: one does. No way was found to make the guard
  record too early.

## Consequences

- None.

## Revisit when

- NixOS frees its lock before it ends.
