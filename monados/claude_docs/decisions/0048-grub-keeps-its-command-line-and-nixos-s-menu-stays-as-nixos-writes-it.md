<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0048. GRUB keeps its command line, and NixOS's menu stays as NixOS writes it

- Status: Accepted
- Date: 2026-12-21
- Area: `modules/boot`
- Decided by: user

## Context

- ADR 0047 built our GRUB with `--disable-cli`, against someone at the keyboard, and had
  the seal mark the entries of NixOS's menu `--unrestricted`, since GRUB then refuses
  every other entry (`normal/auth.c:243`).
- The review `claude_docs/reports/reviews/2026-12-21-changes-4.md`, finding 3, found that
  the spec excludes that threat ("Stop an attacker at the PC", a non-goal); that the
  marking edits a generated file (principle 12); that with Secure Boot off the editor is
  gone too, against R6; and that the seal signs at the next rebuild what it finds
  changed on the ESP, so the command line off stops no one at the PC.

## Drivers

1. Principle 12: a program never patches the text of a file.
2. R6, a must of the spec: a PC with Secure Boot off starts as today.

## Options

| Option | 1. Principle 12 | 2. R6 |
| --- | --- | --- |
| Command line on, the menu as NixOS writes it | holds | holds |
| Command line off, the entries marked (ADR 0047) | broken | the editor gone |
| A password of GRUB (`boot.loader.grub.users`) | holds | a password for the editor |

## Decision

- Chosen: no `--disable-cli`; the seal signs NixOS's menu as written, and changes no
  option of its entries.
- Why it wins: both drivers; the threat it gives up is outside the spec.
- It supersedes ADR 0047.
- Details: `claude_docs/code/modules/boot.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Command line off (ADR 0047) | drivers 1 and 2 | the review, finding 3 | the spec took in an attacker at the PC |
| A password of GRUB | a secret for every edit and rollback | ADR 0047 | the same |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| someone at the keyboard turns the signatures off with Secure Boot on | outside the spec; `/security-analizza` when that changes | the spec's non-goals |

## Confirmation

- `test:slice` starts an older version through NixOS's submenu, as NixOS writes it.

## Critique

- `claude_docs/reports/reviews/2026-12-21-changes-4.md`, finding 3, from a critic: the
  command line off answers a threat the spec excludes.

## Consequences

- Our entries and NixOS's need no mark, and `commit` signs the menu as it is.

## Revisit when

- The spec takes in an attacker at the PC.
