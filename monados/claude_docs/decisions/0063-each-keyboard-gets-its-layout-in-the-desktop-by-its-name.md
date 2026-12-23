<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0063. Each keyboard gets its layout in the desktop, by its name

- Status: Accepted
- Date: 2026-12-23
- Area: `modules/home`, `modules/keyboard`, `roles`
- Decided by: user

## Context

- The person has keyboards with different layouts printed on them, and wants each to write
  with its own, over USB too. On 2026-12-19 the user had chosen the Bluetooth address,
  encrypted with sops: a USB keyboard has none.
- Before the desktop Linux has one keymap for all the keyboards
  (`claude_docs/code/modules/keyboard.md`).

## Drivers

1. Agnostic: USB, Bluetooth and dongles, with one mechanism.
2. Native (principle 8) and essential (principle 10).
3. Protected and private (principle 16): what reads the keys, and what the repo shows.

## Options

| Option | Every kind of keyboard | Native, essential | Protected, private |
| --- | --- | --- | --- |
| Status quo: one layout | no | nothing to add | nothing shown |
| By name, in Hyprland | yes; two of one name are not told apart | `hl.device`, applied at each connection (`InputManager.cpp` of 0.57.2) | the names are public |
| By Bluetooth address, with sops | Bluetooth only | a service in the session: Hyprland shows no address, and calls the second of two `<name>-1` | the address stays hidden; its ciphertext is public for good |
| A daemon that rewrites the keys, as keyd 2.6.0, or our own | yes, before the desktop too | accents need a keymap of ours or the compose of the desktop (`docs/keyd.scdoc`) | it reads every key, the passphrase of the disk included |

## Decision

- Chosen: by name. The list is `monad.home.keyboards`, one for all; each workstation
  states whether it uses it, `keyboard.detection`. A keyboard not listed has the one of the
  machine.
- Why it wins: drivers 1 and 2, with no program of ours. It loses on driver 3 to the
  address: accepted, since a name says only the model.
- Details: `claude_docs/code/modules/home.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 1 | one layout for all | the person had one layout |
| By address | drivers 1 and 2 | no address on USB; none in `hyprctl devices` | Hyprland matched the address |
| A daemon | drivers 2 and 3 | it grabs each keyboard (`EVIOCGRAB`) | the passphrase had to be typed on any layout |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A name written wrong matches nothing | an assertion on its form; past it, the person sees the other layout | unit tests |
| Two keyboards of one name | none: the second connected is `<name>-1`, with the layout of the machine | `vm-test/` |
| A layout that does not exist | the build stops: the list before the merge, a host after | `vm-test/`, `test:host` |

## Confirmation

- The unit tests and `vm-test/` of `modules/home`.

## Critique

- Strongest objection: a name is of a model, not of a keyboard, and `-1` follows the order
  of connection, so one of two equal keyboards can change layout. Accepted: the address
  fixes only Bluetooth.

## Consequences

- `modules/secrets` has no consumer: it stays for the first secret (the user decided).
- Another compositor reads the same list.

## Revisit when

- Hyprland matches a device by more than its name.
