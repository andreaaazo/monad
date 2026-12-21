<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0030. With Secure Boot on, GRUB keeps its theme, and Windows is chosen from the firmware's menu

- Status: Accepted
- Supersedes: 0024, 0026
- Date: 2026-12-20
- Area: `modules/boot`
- Decided by: user

## Context

ADR 0024 put Secure Boot first, then the Windows entry, then the look of GRUB. The design
`claude_docs/reports/designs/2026-12-20-secure-boot-2.md` found that under Secure Boot
each GRUB design loses one of the two (GRUB 2.14):

- With keys of the machine, lockdown hands a chainloaded image to a verifier, and
  without a shim only GPG remains, so Windows' loader is refused (`kern/lockdown.c`; the
  trial of `claude_docs/code/modules/boot.md`).
- With a borrowed shim, fonts are refused (`kern/efi/sb.c`).

Limine keeps Windows, not the theme. Asked on 2026-12-20, the user chose "GRUB, Windows
from the firmware" over Limine and over GRUB with a shim.

## Drivers

1. Agnostic, a design characteristic: Secure Boot on for both systems.
2. Best practice first, principle 8: a native mechanism before a workaround.

The theme of GRUB is a choice of the user, a constraint.

## Options

| Option | 1. Agnostic | 2. Principle 8 | The theme |
| --- | --- | --- | --- |
| Limine | both on | native (`limine.nix`) | lost |
| GRUB, keys of the machine, GPG | both on | workaround: no option in `grub.nix` | kept |
| GRUB, a borrowed shim | both on; others can revoke | workaround | fonts refused |

## Decision

- Chosen: GRUB, signed by the machine and checked by GPG under lockdown; with Secure Boot
  on, Windows is chosen from the firmware's boot menu, and its entry in GRUB shows only
  with Secure Boot off.
- Why it wins: it alone keeps the theme the user puts first; it loses on principle 8, a
  workaround, accepted by the user.
- Details: `claude_docs/code/modules/boot.md`, once increment 1 ships.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Limine | the theme | the user's answer | the theme mattered less than Windows' entry |
| GRUB, a borrowed shim | the theme, Resilient | `kern/efi/sb.c`, shim-review | GRUB loaded fonts under shim |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| a file left unsigned stops the start, Secure Boot off included | the signing step covers every file GRUB reads | `test:host` and `test:iso` start each version |
| an update of GRUB changes what lockdown checks | the pinned source is read at each update | `test:iso` at each merge |

## Confirmation

- A unit test fails when `grub.cfg` loses the lockdown guard, or Windows' entry leaves it.

## Critique

- `claude_docs/reports/reviews/2026-12-20-design-secure-boot-2.md`, finding 1: a signing
  step that stops leaves no version that starts, so GRUB's own image checks `grub.cfg` and
  else starts the last signed set.

## Consequences

- R8 of the spec holds only with Secure Boot off; the field `windows` of ADR 0026 is not
  built.

## Revisit when

- nixpkgs gives GRUB an option for Secure Boot, or the user ranks again.
