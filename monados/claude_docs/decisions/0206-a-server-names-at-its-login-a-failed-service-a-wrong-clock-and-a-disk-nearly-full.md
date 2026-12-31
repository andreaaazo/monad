<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0206. A server names at its login a failed service, a clock that no time server confirms and a disk nearly full, by a slice of its own

- Status: Accepted
- Date: 2026-12-31
- Area: `modules/health`, `roles`
- Decided by: the session `manager-monados`, which the user delegated

## Context

- Nothing tells the owner of a server that a service failed, the clock is wrong or a disk fills
  (`claude_docs/reports/reliability/2026-12-30-prr-the-first-server-at-home.md`): no alerts (the user, ADR 0035).
- ADR 0150 puts a new warning "into the status of its program, never into a new line": written for the disks of the
  server at home, whose program the cloud lacks. This one wins on that line.

## Drivers

1. The same on both servers.
2. True now, or `not known`, as in ADR 0150.
3. A login never waits long, as there.
4. Modular (principle 1): one capability, one folder.

## Options

| Option | Both servers | True now | Short wait | Modular |
| --- | --- | --- | --- | --- |
| Status quo: three commands each month | yes | when typed | none | nothing |
| Into `monad-disks status` | home alone | yes | within its two seconds | services in the program of the disks |
| Each slice its line: `disks`, `network`, `headless` | a second rule for the cloud's disk | yes | three waits in a row | three folders |
| **A slice, `health`, that asks systemd and the kernel** | yes | yes | five seconds at worst, all at once | one folder |

## Decision

- The slice, on in `roles/base.nix`, with no option but its switch.
- With no fault it says one line: silence would look like a greeting that broke.
- It wins on 1 and 4, and ties on 2. On 3 it adds five seconds, at worst, to the six of the disks: accepted.
- A tenth of the room, not a setting: the owner knows no fact that would move it (ADR 0178).
- Details: `claude_docs/code/modules/health.md`, `claude_docs/code/modules/login.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | 2 | a step of `installer/README.md` | alerts existed |
| Into `monad-disks status` | 1 | `modules/disks/layout-file.nix` | the cloud had the program |
| Each slice its line | 3, 4 | `claude_docs/code/modules/login.md` | one of the three left the roles |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A program that hangs holds the login | two seconds each, a pipe of its own | `test-health-greeting` |
| "No fault" said of what was not read | any other answer is `not known` | the same test |
| A command that does not run as printed | names quoted for Bash | `health`, which types each |
| A greeting that fails closes SSH | `control = "optional"` | `testTellsTheStateOfEachServerToWhoEnters` |

## Confirmation

- The tests above; `test:host`, on each example server.

## Critique

- The steps of an update read each command of the greeting as work left, so a full disk left it never over. Accepted:
  they now read only the lines that end with `type:`.

## Consequences

- A warning on the whole machine goes into this slice; one on the disks stays in `monad-disks status`.

## Revisit when

- The alerts of the server are specified.
