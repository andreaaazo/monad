<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0047. GRUB's command line stays off, and the seal marks every entry of the menu unrestricted

- Status: Superseded by 0048
- Date: 2026-12-21
- Area: `modules/boot`
- Decided by: user

## Context

- Our GRUB is built with `--disable-cli` (ADR 0045), so that no one at the keyboard sets
  `check_signatures=no`, which GRUB 2.14 accepts at any time (`pgp.c:865-870`): finding B5
  of `claude_docs/reports/reviews/2026-12-20-design-secure-boot-2.md`.
- The VM trial of increment 1 found that GRUB then refuses every entry without
  `--unrestricted` (`normal/auth.c:243`, `commands/menuentry.c:277-283`). NixOS writes
  its default entry with it, but its submenus, the entries of specialisations and, by
  default, older generations without, with no option for the first two
  (`install-grub.pl:531,557,580`; `grub.nix:552`).
- Rolling back from the menu would be refused, with Secure Boot on and off.

## Drivers

1. Resilient, a design characteristic: an older version starts from the menu.
2. No one at the keyboard turns the signatures off (finding B5).

## Options

| Option | 1. Rollback | 2. Keyboard |
| --- | --- | --- |
| The seal marks the entries; `subEntryOptions` natively | yes (reproduced in QEMU) | closed |
| Drop `--disable-cli` | yes | open: an unsigned initrd behind a signed kernel |
| A password of GRUB (`boot.loader.grub.users`) | behind a password | closed |

## Decision

- Chosen: the command line stays off; `subEntryOptions` gets `--unrestricted`; before it
  signs the menu, the seal marks each entry and submenu without it, and stops on one it
  cannot mark.
- The user chose it for the submenus on 2026-12-21; the entries of specialisations, found
  after the answer, follow the same rule.
- Why it wins: both drivers, at the cost of rewriting lines NixOS generates (principle 8).
- Details: `claude_docs/code/modules/boot.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Drop `--disable-cli` | driver 2 | `pgp.c:865-870` | the keyboard were out of the threats |
| A password of GRUB | a secret typed at every rollback | `menu.c:215` | NixOS marked its submenus |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| nixpkgs writes an entry the seal cannot mark | the seal stops, and nothing is signed | `test-seal` |
| an entry of ours lacks the mark | written with it | `tests.nix` |

## Confirmation

- `test-seal` fails when the seal stops marking or stops refusing; `test:slice` starts an
  older version through NixOS's submenu.

## Critique

- `claude_docs/reports/reviews/2026-12-21-changes-4.md`, finding 3: the spec excludes the
  attacker at the PC this choice answers.

## Consequences

- The menu NixOS writes never equals the sealed one, so its old signature never holds;
  the seal still deletes it first, for a nixpkgs that marks its own entries.

## Revisit when

- nixpkgs gives submenus and specialisations an option for their entries.
