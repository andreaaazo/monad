<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0035. A server with a dead disk boots reachable with its data unmounted until its owner acts, and keeps running when a disk dies while it runs

- Status: Accepted
- Date: 2026-12-19
- Area: `modules/disks`
- Decided by: user

## Context

The owner wants a server back alone, always on, managed remotely, never losing data, with
no alert for now. A file system over several disks forces a choice at a reboot with one
dead:

- btrfs waits for every disk (systemd 262.2, `rules.d/64-btrfs.rules.in`);
- a failed mount ends in the emergency target (`units/local-fs.target`), where root is
  locked (`modules/users/account.nix:21`): only the console reaches it;
- md starts the array with a disk less after 30 seconds (mdadm-4.4,
  `systemd/mdadm-last-resort@.timer`; nixpkgs pins 4.6 with its units).

The analysis: `claude_docs/reports/specs/2026-12-19-the-disks-of-the-server.md`. The user
chose "Aspetta, dati salvi (Recommended)", then, told that a stop is unreachable,
"Acceso, dati smontati (Recommended)", on 2026-12-19.

## Drivers

1. No silent fallback, from principle 11: data mounted with a disk less, and no alert,
   hide that the next failure loses them.
2. Resilient, a design characteristic: reachable with no one on site.

Constraints of the owner: never lose data; remote management; no alerts now. While the
server runs, a disk that dies stops nothing (the owner's answer): it wins over driver 1
there, and the owner reads the state in one command (R7 of the spec).

## Options

| Option | No silent fallback | Reachable |
| --- | --- | --- |
| Status quo, no server | nothing runs | no |
| Stop at boot | the stop shows it | no: console only |
| Boot, data unmounted | the stopped services show it (inferred) | yes |
| Boot, data mounted with a disk less | runs reduced, unseen | yes |

## Decision

- Chosen: the system boots and is reachable; the data stay unmounted, and their services
  stopped, until the owner acts. It binds whichever file system the design chooses.
- Why it wins: on both drivers. It loses the services until the owner acts, accepted
  against "never lose data".
- Details: the spec of the disks of the server, until the layout has its doc.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | both | `claude_docs/code/roles.md` | never |
| Stop at boot | driver 2 | `local-fs.target`, a locked root | no remote access were wanted |
| Data mounted with a disk less | driver 1 | no alert, by the owner | the alerts exist |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The owner away, the services down for days | none now | a hope, until the alerts |
| A default that mounts with a disk less | the design turns it off | a VM test: a reboot with a disk pulled, reachable, data unmounted |

## Confirmation

- None yet: the layout of the server does not exist. Its first VM test is the proof of
  the second risk.

## Critique

- `claude_docs/reports/specs/2026-12-19-the-disks-of-the-server.md`, "Independent
  critique": the strongest objection, that "waits" could stop the boot out of remote
  reach, was accepted, and the user chose again.

## Consequences

- A reboot with a dead disk stops the services until the owner acts; the system must boot
  without every disk of the data.

## Revisit when

- The alerts of the server are specified.
