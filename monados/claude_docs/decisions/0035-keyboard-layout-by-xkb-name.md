<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0035. The keyboard layout by its XKB name, a setting of the role

- Status: Accepted
- Date: 2026-12-13
- Area: `modules/keyboard`
- Decided by: user

## Context

The passphrase, the login and Hyprland need the layout printed on the keys, and a server
is used over SSH.

## Decision

- `monad.keyboard.layout`, from the workstation setting `keyboardLayout`, is an XKB
  name; `console.useXkbConfig` derives the keymap of the console from it (the user
  decided).
- It is not a field of the contract, because a server is used over SSH (the user
  decided).
- Details: `claude_docs/code/modules/keyboard.md`.

## Rejected

| Option | Why not |
| --- | --- |
| A closed list of keyboard layouts | it needs a table of ours from each name to the one of the console; `console.useXkbConfig` does it for any layout (the user decided) |
| The name of the keyboard in the host | almost every laptop keyboard has the same name in Linux, and the name is not read before the desktop |
