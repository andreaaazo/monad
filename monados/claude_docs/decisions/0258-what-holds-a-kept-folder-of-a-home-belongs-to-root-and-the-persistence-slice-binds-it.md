<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0258. What holds a kept folder of a home belongs to root, and the persistence slice binds it

- Status: Accepted
- Date: 2027-01-01
- Area: `modules/persistence`
- Decided by: the session `manager-monados`, by delegation of the user

## Context

- A workstation keeps folders of a home under `/persist/home/<person>`; no server does. Who owns what holds them, and
  what binds them?

## Drivers

1. Secure (principle 16): root acts only on what the person cannot move.
2. Fail loud (principle 11): a folder that is not kept is named.
3. Resilient: a home stops few switches.
4. Native first (principle 8), and essential (principle 10).

## Options

| Option | 1. Secure | 2. Loud | 3. Resilient | 4. Native, essential |
| --- | --- | --- | --- | --- |
| Status quo: impermanence makes and binds them | by mount units too | a mount unit fails | retried at each switch | a module, two workarounds |
| Parents of root, mount units | 48 of 150 binds out of place (trial) | as above | as above | the fewest lines |
| Parents of root, a service that enters the folder and binds on it | 0 of 150 (trial) | the service fails, and names it | retried when its unit changes or failed | a script, one unit |
| Links in the home, no bind | yes | nothing says so | stops none | no script, but parents open to the person |

## Decision

- Chosen: under `/persist`, the home and each folder above a kept one belong to root, at `0700`, by `systemd-tmpfiles`;
  the kept folder alone is the person's. `bind-kept-folders.service` binds each on the folder it entered, never on a
  path. impermanence gets none.
- An assertion refuses a kept folder inside another, and a path of the system that is, holds or is in a home.
- Why it wins: driver 1, and over the links driver 2. It loses on driver 4, accepted: no mount unit binds on an open
  folder.
- Details: `claude_docs/code/modules/persistence.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 1 | `nixos.nix` of impermanence | it bound on an open folder |
| Mount units | driver 1 | trial, on util-linux 2.42.4 | "Revisit when" |
| Links | driver 2 | a program that replaces the link | a lost link were named |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A folder is not bound, so not kept | the service fails and names it; its switch ends with 4, and nh keeps that system only after a restart | the VM test `persistence` |
| A slice gives a parent back | the assertion | the unit test of each line under `/persist/home`, by role |
| A machine made before this | `systemd-tmpfiles` sets the owners at the switch | the VM test; no real workstation exists |

## Confirmation

- `testGivesThePersonNoParentOfAKeptDirectory`, `testKeepsAPrivateDirectoryThatTheUserAloneOpens`; the VM test
  `persistence`.

## Critique

- The strongest objection: a home can still stop a switch. Accepted: the first risk, held by the VM test.

## Consequences

- What a former list kept opens as root alone.
- The way back loses nothing kept.

## Revisit when

- systemd binds on the folder that it checked: then mount units.
