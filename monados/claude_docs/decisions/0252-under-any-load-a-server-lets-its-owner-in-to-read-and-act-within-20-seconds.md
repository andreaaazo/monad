<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0252. Under any load a server lets its owner in, to read and act, within 20 seconds

- Status: Accepted
- Date: 2027-01-01
- Area: `roles`
- Decided by: the session `manager-monados`, by delegation of the user

## Context

- The README asks for "all of its hardware under load", and for an owner who works on the server from another machine. No
  number said what that owner gets while the server is full.
- `update-cloud` accepts a login of 30 seconds while a compiler works; no test logs in while the disks are busy, a mirror
  is rebuilt or the memory ends. Analysis:
  `claude_docs/reports/reliability/2027-01-01-the-server-and-cloud-roles-under-load.md`.
- ADR 0176 stands: no service level before the first service. This one is for the access of the owner alone.

## Drivers

1. The owner can end what hurts the server, from where they are: in the cloud a restart waits for 64 letters, at home for a
   person beside it.
2. A target that a measure can refuse (principles 4 and 18).
3. Essential (principle 10).

## Options

| Option | 1. In reach | 2. Measured | 3. Essential |
| --- | --- | --- | --- |
| Status quo: no number | nobody knows | no | nothing |
| 30 s, as `update-cloud` | yes, past what a person waits with attention, 10 s (Nielsen, read) | yes | one number |
| **20 s always, 10 s for 95 of 100** | yes, and most times with attention | yes | three numbers |

## Decision

- One probe: a new SSH connection that reads the state (`systemctl is-system-running`, `monad-boot status`, at home
  `monad-disks status`) and does one `sudo systemctl start` that writes and syncs a line.
- It ends within 20 s at any moment, 95 of 100 within 10 s, none fails: at rest, under load on the disks, in an update that
  compiles, in a scrub, a check or a rebuild, with a disk out, with little memory or room.
- After the load ends, it takes at most twice its time at rest within 60 s.
- Outside: a flood from the network (`claude_docs/code/modules/ssh.md`), and a kernel that hangs.
- It wins on 1 and 2 over the status quo, on 1 over 30 s. It loses two numbers on 3.

## Rejected

| Option | Loses on | Would win if |
| --- | --- | --- |
| Status quo | 1, 2 | nobody worked on a server from afar |
| 30 s | 1 | 20 s cost a guarantee of the disks |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A provider's host slower than the limits of the trial | the disk of the trial is held at 3000 operations and 125 MiB a second | none: a hope until the first real server |
| A program that leaks shuts everybody out | ADR 0280 | holds in the cloud; still broken on a hard disk, up to 52 s |

## Confirmation

- None yet: the runs of the report, by hand. Its proposal 2 puts the probe in `update-cloud`.

## Critique

- "The evidence it cites is not there" (the two critics of ADR 0280): accepted, its runs are named there until the report ships.

## Revisit when

- The first service: ADR 0176 asks for its level, and this one may follow it.
