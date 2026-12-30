<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of the lock of the screen, 2026-12-30

- Skill: /progetta
- Commit read: `18ec4142`

## Summary

- A slice `modules/lock/`, off by default, and its topic in the home: swaylock and hypridle, by home-manager.
- The login of the first console is the desktop: they end together.
- Level: full. Weights: Protected 4, Resilient 3, Minimal 2, Fast 1.

## Goals

R1 to R10 of `claude_docs/reports/specs/2026-12-30-the-next-options-of-a-workstation.md`; "Tests" says what holds each. Two do not hold:

- hyprlock: swaylock serves better.
- The page of R5: the lock itself comes back, and asks the password.

## Non-goals

Those of the spec; a card that dies at the return from sleep.

## Choices

### How the login ends (R6)

| Option | Protected | Resilient | Minimal |
| --- | --- | --- | --- |
| Status quo, `start-hyprland` typed | leaves a shell, logged in | restarts | a word at each login |
| **`exec Hyprland`, on tty1 alone** | asks for a login | a crash ends the session | a line, in `programs.bash.profileExtra` |
| `exec start-hyprland` | after a crash, no key of the lock, layout `us` | restarts, without the settings of the person | a line |
| greetd with tuigreet | asks for a login | not tried | a daemon as root, 6 MiB |

- Hyprland advises against it, with a red bar at each start, over a lock too: `misc.disable_watchdog_warning` hides it alone.
- The runner-up helps when settings crash Hyprland, which the build checks. It wins once its restart reads them.

### Which programs

| Option | Open issues: crash, NVIDIA | Closed after the key | Size |
| --- | --- | --- | --- |
| hyprlock 0.9.7 | 78, 37 | 0.6 to 2 s | 3 MiB |
| **swaylock 1.8.6** | 14, 1: draws without the card | 0.1 to 0.3 s | 0.1 MiB |
| gtklock 4.0.0 | not read | not tried | 102 MiB |

- With no 3D, as in CI: hyprlock fails R2. It wins on looks: here, a ring on black.
- hypridle 0.1.8 counts: it hears a film from Wayland, D-Bus and systemd, and holds the sleep until the lock. swayidle misses D-Bus.

### When the lock dies (R5)

| Option | Protected | Resilient |
| --- | --- | --- |
| The page of Hyprland | closed | tty2, a command; the page then stays (tried) |
| Comes back, delay 1000 ms (default) | the desktop shows: 5 deaths in 14, and 4 in 4 of a slowed lock | the password |
| **Comes back, delay 0** | never (`SessionLockManager.cpp:250`): 0 in 13, and 0 in 4 | the password, after the page for a second at most |

- `Restart=on-failure`, no limit, a wait that grows to 5 s; `misc.allow_session_lock_restore`; `misc.lockdead_screen_delay = 0`.
- swaylock that loses Hyprland exits 0: `ExecStopPost` asks `hyprctl locked`, and fails while closed. Tried: `SIGTERM`, three cut connections.
- Cost: the page flashed at a normal closing, 1 in 4. A lock that never starts leaves the screen open.
- Any program of the person may replace a dead lock: it can already open a live one, with `SIGUSR1`.

### Machine and person

- Machine: the switch, the assertions (desktop, home), the PAM service that checks the password, which NixOS gives with every desktop.
- Person, `modules/home/lock.nix`: the programs, the unit `lock`, `SUPER+L`, five minutes.
- Key, count and sleep start one unit; the key works with hypridle dead.
- NixOS has less: `services.hypridle`, no settings, and a unit that stops after five deaths (tried); `services.systemd-lock-handler`, no count, and its unit for swaylock hides a death (`MainPID=0`, tried).

## Conflicts

Protected against Resilient: a crash ends the session. Protected wins.

## Pre-mortem

1. Hyprland does not start, and the login goes round: tty2, or GRUB.
2. An update while closed restarts the lock: `X-SwitchMethod = "keep-old"`. Tried: the same process.
3. The real card fails at the return: the role comes last, after a sleep of the owner's PC.

## Doors and blast radius

All two-way. Workstations alone; at worst, a login more.

| Risk | Answer |
| --- | --- |
| Hyprland draws its notices over a lock (`Renderer.cpp:2428`) | none tells of the desktop; pictures in CI |
| logind waits 5 s, then sleeps (hypridle #166) | closed after 0.2 s |
| hypridle #197: mpv not heard | heard (tried) |

## Surface

The PAM service, already there (R4); hypridle, a delay of the sleep and a name on the bus of the person. No port, no root.

## Data and code

Only the switch is data.

## Tests

| Level | What | Holds |
| --- | --- | --- |
| build | `home.checks`: `unrecognized option` of swaylock, `Config has errors` of hypridle | R8 |
| unit | off; on without desktop or home; 300 seconds; PAM; tty1 alone | R1, R8, R10 |
| VM `lock` | key, ten wrong, empty, right, count, journal; a password with `'`, on two layouts (tried) | R1, R2, R4, R9 |
| VM `lock-faults` | killed, `SIGTERM`, cut, a loop; desktop killed, exit; an update; pictures | R5, R6 |
| VM `lock-sleep` | a sleep (`pm_test`), a film | R3, R7 |

- They count 20 seconds. Lid and hibernation, the same signal: not tried.
- R9: `Idled` or `PrepareForSleep` before `Started Lock`; neither is the key. `got unlocked` is the password; `Failed`, a death.
- In the log, `premise:` is a fault of the test: its own acts alone (a word typed while open, a kill that found its process). `R5:` is monadOS. Neither: a slow machine; run again.

## Plan

1. `feat(monados): end the login when the desktop ends`, 200 lines: `modules/home/{desktop,options,tests}.nix`, `modules/home/vm-test/`, `core/vm-test/steps.py`, `docs/options.md`, `desktop.md`, `home.md`; ADR 0173.
2. `feat(monados): lock the screen, off by default`, 700: `modules/lock/`, `modules/home/lock.nix`, `modules/default.nix`, `tests/default.nix`, `flake-modules/vm-tests.nix`, `lock.md`, `modules.md`, `docs/options.md`.
3. `feat(monados): lock the screen of a workstation`, 400: `lock-faults`, `lock-sleep`, `roles/workstation.nix`, `roles.md`.

## Rollout

- `nh os switch`, then a new login.
- `systemctl --user is-active hypridle`; `SUPER+L`; `journalctl --user -u lock -u hypridle`.
- Back: `nh os rollback`, or GRUB, when the right password does not open.

## To decide

Answered by the session `manager-sessioni-claude`, for the user, 2026-12-30.

1. `exec Hyprland`, against its advice. Recommended. **Yes, with ADR 0173.**
2. swaylock, not hyprlock. Recommended. **Yes.**
3. The lock comes back, and R5 loses its page. Recommended. **Yes; tests for every end, a loop, the password after.**

Waits for the user: a line for "Services" of the checklist, each way a restarted program ends, exit 0 too.

## Independent design

`Plan` chose `exec start-hyprland`, hyprlock and the page: the trials decided.

## Independent critique

- Level: full, because it decides who gets into a session.
- Critic: `.claude/agents/critic.md`, two, each with a half; B is the second.
- Count: 12 findings: 12 accepted, 0 rejected, 0 to decide. Cost: 295000 tokens, 3 minutes.
- 1, B1: an exit 0 left the lock dead. `ExecStopPost`; `bar:` proposed.
- 2: the red bar and the advice of Hyprland were not told. Told.
- 3: increment 1 missed `options.nix`. Added.
- B2: a death read as an opening. The unit now fails.
- B3: "never" rested on films with gaps. Now on the source, and on a slowed lock.
- B4: the page at a normal closing was not told. Told.
- B5: no test of the layout. Added, and tried.
- B6: `premise:` could hide a fault of monadOS. Narrower.
- B7: `systemd-lock-handler` was not weighed. A line.

## Sources

- nixpkgs and home-manager at the pins; Hyprland 0.57.2, hyprlock 0.9.7, hypridle 0.1.8, swaylock 1.8.6, swayidle 1.9.1: code, 2026-12-30.
- Issues, by `gh`, 2026-12-30: counted by word, not read.
- Trials: 28 VMs, 3 not valid, `<scratch>/evidence/design`.
- Not verified: a real card, a true sleep, the lid, hibernation, a browser's film.
