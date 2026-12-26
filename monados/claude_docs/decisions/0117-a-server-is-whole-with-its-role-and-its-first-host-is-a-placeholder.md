<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0117. A server is whole with its role, and its first host is a placeholder

- Status: Accepted
- Supersedes: 0039
- Date: 2026-12-25
- Area: `roles`, `hosts`, `core`
- Decided by: the session `manager-sessioni-claude`, which the user delegated; the
  placeholder and the short example, user

## Context

- ADR 0039, of the user, kept every server host out until the slices fitted one. They do:
  ADRs 0095 and 0112, and the slices of its disks and access.
- The user asked for a simple placeholder host that starts, to build a homelab from.
- The specs: `claude_docs/reports/specs/2026-12-24-the-server-role.md`, S6 and S10, and
  `claude_docs/reports/specs/2026-12-25-the-server-role-on-every-hardware.md`.

## Drivers

1. Essential, principle 10: who writes a host states what only they know.
2. Strict, principle 11: a server with a slice forgotten fails, and says so.
3. Data apart from code, principle 12.

## Options

| Option | Essential | Strict | Data apart |
| --- | --- | --- | --- |
| Status quo: the role turns on part of the slices | no host evaluates | yes | yes |
| Each host turns its slices on | a list copied in each | a slice forgotten is silent | logic in a host |
| The role turns all on, and takes the disks, the repository and the person | three settings | the types refuse what lacks | yes |

## Decision

- Chosen: the role turns every slice of a server on. `disks`, `repository` and `user` have no
  default.
- A service is a slice of `modules/`, turned on in `roles/server.nix`; its data go in
  `monad.disks.data`.
- `r2d2`, with the person `luke`, is invented, and marked `placeholder` (ADR 0079). Its report
  is written by hand, not read on the owner's PC.
- `test:host` installs and starts it, and goes in over SSH.
- Why it wins: on every driver. No server can leave one slice out: none is asked for.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 1 | nothing mounts `/persist` (trial) | the slices did not fit a server |
| Each host its slices | drivers 2 and 3 | principle 12 | two servers at home differed in their base |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The VM is not the host | it changes the names and sizes of the disks and the key of the machine, and adds a key to go in | `test:host`, which needs them to start; the tests of `core` |
| `test:host` goes in with a key of its own, not the person's | the role refuses a server with no key of its person | `testMakesAWholeServerOfItsSettings` |
| A real disk behaves otherwise than QEMU's | the installer refuses the role until it is tried | none yet: a hope |

## Confirmation

- `testMakesAWholeServerOfItsSettings`, `testMakesAServerOfAnyDisks`,
  `testRefusesTheRepositoryOfAPlaceholder`, `test:host`.

## Critique

- The placeholder named the owner's repository: a copy would take root's code from there.
  Accepted: its owner begins with `example--`, and no host without `placeholder` evaluates with
  it. Not verified: that GitHub gives no such name.
- `test:host` named no service, and trusted the ports of the host it tested. Accepted: both
  are in the test.

## Consequences

- `test:host` takes longer: one more machine, started twice.

## Revisit when

- The installer installs a server.
