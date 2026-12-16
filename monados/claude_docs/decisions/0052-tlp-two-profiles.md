<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0052. TLP with two profiles that follow the charger

- Status: Accepted
- Date: 2026-12-14
- Area: `modules/power`
- Decided by: user

## Context

The processor and the firmware have power profiles, and on a laptop the right one
depends on the charger.

## Decision

- TLP with `performance` and `power-saver`, and no `balanced` (the user decided). With a
  battery the profile follows the charger; without one it is always `performance`.
- The governor is not set.
- Details: `claude_docs/code/modules/power.md`.

## Rejected

| Option | Why not |
| --- | --- |
| power-profiles-daemon | `balanced` cannot be removed, and the values of its profiles are written in the program |
| TuneD | a daemon in Python, always running; its switch for the desktop asks for `balanced` too |
| `low-power` for the firmware, or its name in `host.nix` | some laptops do not have it, and a wrong name gives no error |
| A fixed preference for the CPU, without profiles | the same value on mains and on battery |
| The governor `performance` | on Intel it holds the highest frequency at any load |
