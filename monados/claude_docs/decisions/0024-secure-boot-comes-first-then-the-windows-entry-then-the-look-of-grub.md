<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0024. Where no design holds all three, Secure Boot comes first, then the Windows entry, then the look of GRUB

- Status: Superseded by 0030
- Date: 2026-12-19
- Area: `modules/boot`
- Decided by: user

## Context

The user asked that monadOS install and run with Secure Boot on, "for the most
compatibility". Three choices of the user stand around it: GRUB, chosen for its look
(`claude_docs/code/modules/boot.md`); the spec "Bootloader" of `README.md`, choosing the
system from Linux; and now Secure Boot. One design of GRUB with Secure Boot refused
Windows in a trial (`boot.md`); whether another design holds all three is not known. In
the interview of `claude_docs/reports/specs/2026-12-19-secure-boot.md`, on 2026-12-19,
the user chose the order "SB, Windows, aspetto" among four.

## Drivers

1. Agnostic, a design characteristic: Windows on the same PC needs Secure Boot on for
   programs that require it, as Battlefield 6 (EA, read 2026-12-19).

Between the Windows entry and the look no principle weighs: both are choices of the
user, and their order is the user's.

## Options

| Option | 1. Agnostic |
| --- | --- |
| Status quo: the look of GRUB first | Secure Boot off; Battlefield 6 refuses (verified) |
| Secure Boot, Windows entry, look | Secure Boot on for both systems |
| Secure Boot, look, Windows entry | Secure Boot on; Windows from the firmware's menu |
| Windows entry, look, Secure Boot | Secure Boot only where a design keeps both |

## Decision

- Chosen: Secure Boot, then the Windows entry, then the look (the user decided).
- Why it wins: with the next one it meets the driver; the user put the README's spec
  before the look.
- It applies only where a design cannot hold all three: `/progetta` shows that first.
- Details: `claude_docs/code/modules/boot.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | Agnostic | `scripts/release/publish:108` | Windows needed no Secure Boot |
| Look before the Windows entry | the user's order | the interview | the user ranked again |
| Windows entry first | Agnostic | the trial of `boot.md` | a design held all three |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| the look is dropped where a design could keep it | the spec lets R8 and R14 yield only when no design holds them | `/revisiona` of the design: a hope until then |

## Confirmation

- None: an order for `/progetta`, not code; the design that follows names its tests.

## Critique

- `claude_docs/reports/specs/2026-12-19-secure-boot.md`. The strongest objection: the
  conflict is not proven, since a first stage signed by Microsoft may keep GRUB and
  Windows (inferred by the critic). Accepted in part: the order applies only where no
  design holds all three.

## Consequences

- `/progetta` may weigh boot loaders other than GRUB: the rows of Limine and lanzaboote
  in `boot.md` no longer hold by themselves.

## Revisit when

- The user ranks the three again.
