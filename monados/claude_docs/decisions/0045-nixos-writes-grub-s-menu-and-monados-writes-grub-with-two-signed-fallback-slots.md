<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0045. NixOS writes GRUB's menu, and monadOS writes GRUB, with two signed fallback slots

- Status: Accepted
- Date: 2026-12-20
- Area: `modules/boot`
- Decided by: user

## Context

ADR 0030 keeps GRUB and its theme under Secure Boot. The review
`claude_docs/reports/reviews/2026-12-20-design-secure-boot-2.md`, finding 1, found that
signing after `install-grub.pl` leaves no version that starts when the signing stops.
The user asked for native integration first, with staging, signing before use and a
fallback, else one image of the project's, tested by cutting updates in a VM. The design
`claude_docs/reports/designs/2026-12-20-secure-boot-3.md` found native alone impossible:
GRUB reads each signature beside its file (GRUB 2.14 `pgp.c`), `install-grub.pl` deletes
them before any later hook, and `grub-install` takes no early config. The user chose the
half native way on 2026-12-20.

## Drivers

1. Resilient, a design characteristic: a cut at any moment leaves a version that starts.
2. Best practice first, principle 8: as much of NixOS' own installer as holds.

The theme of GRUB is a choice of the user (ADR 0030), a constraint.

## Options

| Option | 1. Resilient | 2. Principle 8 |
| --- | --- | --- |
| GRUB through `grub-install`, signed after | none during the signing (review, finding 1) | NixOS' installer whole |
| Half native: NixOS' menu, our image, two slots | a signed set at every moment (reproduced in QEMU) | NixOS writes menu, kernels, theme |
| One image with the menu inside (option 2) | one file to swap | the menu written by us |

## Decision

- Chosen: `efiSupport = false`, so NixOS writes the menu and installs no GRUB; our image,
  signed, holds the key and a config that reads the menu only when its signature holds,
  else the newest slot, then the other, else the firmware's next entry. Each update deletes
  the menu's signature first, signs the files, signs the menu last, then renews the
  older slot.
- Why it wins: it alone keeps NixOS' menu and a signed set at every moment; it costs a
  workaround: the image, the seal and the slots are ours.
- Details: `claude_docs/code/modules/boot.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| `grub-install`, signed after | Resilient | `install-grub.pl:667-675` | NixOS signed before it renamed |
| One image with the menu | principle 8 | the menu re-derived by us | NixOS' menu could not be read |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| a step leaves no signed set | the order of the seal | a unit test of every prefix |
| a firmware tries no next entry | the image changes least often | not verified on hardware |

## Confirmation

- The unit test fails when a prefix of the seal leaves no signed set; the VM test of the
  boot slice fails when a cut leaves no version that starts.

## Critique

- No critic: the design answers a second review (ADR 0034). The strongest objection, the
  Plan's choice in the early config, was refuted: GRUB's core parser runs no `if`
  (reproduced in QEMU 10.2.1).

## Consequences

- The slots take about 100 MiB of the ESP's 4 GiB; the slice refuses
  `boot.initrd.secrets`.

## Revisit when

- nixpkgs gives GRUB an option for Secure Boot, or NixOS' installer signs.
