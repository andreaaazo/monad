<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0173. The login of the first console is the desktop, and a lock that dies comes back by itself

- Status: Accepted
- Date: 2026-12-30
- Area: `modules/home`, `modules/lock`
- Decided by: the session `manager-sessioni-claude`, which the user delegated

## Context

- The person types `start-hyprland` in the shell of their login: it answers, logged in, when
  the desktop ends.
- When the program of the lock dies, Hyprland stays closed and shows a page with the steps back, which R5 of the
  spec asked for.
- Analysis: `claude_docs/reports/designs/2026-12-30-the-lock-of-the-screen.md`.

## Drivers

1. Protected: no crash, of the desktop or of the lock, opens the session.
2. Resilient: after a crash the password is enough.
3. Minimal: what exists already.

## Options

| Start of the desktop | After a crash |
| --- | --- |
| Status quo, typed | a shell, once its starter dies (trial) |
| `exec start-hyprland`, as Hyprland advises | closed, without the settings of the person: no key of the lock (trial) |
| **`exec Hyprland`** | a login (trial) |
| greetd | a login (not tried), and a daemon as root |

| Lock that dies | The desktop shows | Back in |
| --- | --- | --- |
| Status quo, the page | never | another console; the page stays (trial) |
| Comes back, delay 1000 ms, the default | in 4 deaths of 4, the lock slowed (trial) | the password |
| **Comes back, delay 0** | in 0 of 4 (trial) | the password |

## Decision

- The login of tty1 runs `exec Hyprland`; the other consoles keep a shell.
- Hyprland advises against it; `misc.disable_watchdog_warning` hides its red bar and nothing else
  (`Compositor.cpp:925`, 0.57.2): other errors still show.
- It loses on Resilient: a crash closes the open programs. Protected wins.
- The lock starts again after every end while Hyprland says it is closed, exit 0 included, without limit, with a
  growing wait.
- The program is swaylock, not hyprlock, which the request named: in a VM with no 3D it closes in 0.1 to 0.3 seconds,
  against 0.6 to 2, where R2 asks for 1; 14 open issues say crash, against 78. The person sees a ring
  on black, no clock.

## Rejected

| Option | Would win if |
| --- | --- |
| `exec start-hyprland` | it restarted with those settings: this reopens the ADR |
| greetd | a desktop could not end its login |
| The page | a lock could not come back |
| hyprlock | it met R2 with no 3D, and crashed less |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| swaylock exits 0 when it loses Hyprland | the unit asks Hyprland, and fails while closed | trial: `SIGTERM`, three cut connections |
| A lock that falls at once eats the CPU | the wait grows to 5 seconds | trial: 5% of a core, 3% at rest; the page shows |
| A lock that never starts leaves the screen open | the build checks its settings | none |
| Hyprland does not start | the build checks its settings | `hyprland-settings` |

## Confirmation

- With the code: a unit test, only tty1 runs `exec Hyprland`; VM tests, a killed desktop asks for a login, a lock
  comes back.

## Critique

- Of both critics: an exit 0 left the lock dead. Accepted.
