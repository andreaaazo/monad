<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0070. The list of keyboards alone gives each its layout

- Status: Accepted
- Date: 2026-12-24
- Area: `roles`, `modules/home`
- Decided by: user

## Context

- ADR 0063 has each workstation state whether it uses the list of keyboards, with
  `keyboard.detection`. The list was then one for all the hosts. This ADR wins on that line.
- Since ADR 0069 each host has its own list, `keyboard.byName`, so the switch repeats what
  the list says, empty or not.

## Drivers

1. Single source of truth (principle 9): one fact, one setting.
2. Essential only (principle 10): no setting without a use.
3. Strict (principle 11): a host that forgets its keyboards fails.

## Options

| Option | One fact, one setting | Essential | Strict |
| --- | --- | --- | --- |
| Status quo: the list and the switch | no: a full list with the switch off does nothing, with no word | one setting more, and one question more of the installer | yes: both stated |
| The list alone | yes | yes | yes: the list has no default |
| The switch, by default on when the list is not empty | no: it can still contradict the list | the setting stays | no: a setting of the workstation with a default |

## Decision

- Chosen: the list alone. Empty, every keyboard has the layout of the machine; else each
  listed one has its own.
- Why it wins: drivers 1 and 2; it equals the status quo on driver 3.
- Details: `claude_docs/code/modules/home.md`, `claude_docs/code/roles.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | drivers 1 and 2 | with the switch off, a listed keyboard gave Hyprland no layout (its unit test, until this change); vader, with an empty list, is the same system without the switch (trial) | one list served several hosts again |
| The switch with a default | drivers 1 and 3 | no setting of the workstation has a default (the user decided) | a host kept a list it does not use |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A `host.nix` that still says `detection` | the evaluation stops and names the setting | the contract is a closed record (trial) |

## Confirmation

- The unit tests of `modules/home`: the settings of Hyprland with an empty list and with a
  full one, the layouts the build checks, and a host without its list.

## Critique

- Strongest objection: the switch turned the layouts off and kept the names, which
  `hyprctl devices` gives only while a keyboard is connected; an emptied list loses them.
  Accepted: Git keeps them, while a list switched off did nothing, with no word.

## Consequences

- To turn the layouts of a host off for a while, its owner empties the list.

## Revisit when

- Several hosts share one list again.
