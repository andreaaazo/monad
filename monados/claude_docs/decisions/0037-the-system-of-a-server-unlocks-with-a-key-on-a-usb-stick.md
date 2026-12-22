<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0037. The system of a server unlocks with a key on a USB stick left in the machine, and a recovery passphrase

- Status: Accepted
- Date: 2026-12-19
- Area: `modules/disks`
- Decided by: user

## Context

A server comes back alone after a reboot, and a disk taken out of it is unreadable (R4 of
`claude_docs/reports/specs/2026-12-19-the-disks-of-the-server-2.md`), so the key that
opens its system cannot be on its disks. The analysis:
`claude_docs/reports/designs/2026-12-19-the-disks-of-the-server.md`. Asked which key, the
user chose "Chiavetta USB inserita (Recommended)" on 2026-12-19.

## Drivers

1. Agnostic, a design characteristic: every server hardware.
2. Secure: a disk taken out alone stays unreadable.
3. Essential, principle 10: one way to unlock.

## Options

| Option | Agnostic | Secure |
| --- | --- | --- |
| Status quo: a passphrase at the console | yes | yes; the server waits for a person |
| A key on a USB stick | yes | a disk alone: yes; the machine with its stick: no |
| TPM2 | only with the chip | with no PCR by default (`systemd-cryptenroll.xml:656-665`, v262.2) and no Secure Boot, as the stick |
| Both, chosen per host | yes | as each |

## Decision

- Chosen: the key in the raw partition of the stick, found by its PARTUUID, through
  `keyFile` and `keyFileTimeout` (`luksroot.nix:168-196`, nixpkgs `23bf3288`); without the
  stick, the boot asks for the passphrase.
- Why it wins: on driver 1, with the same protection as TPM2 today.
- Details: the design above, choice 5; `claude_docs/code/modules/disks.md`, "The server".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | the spec, R4 | the owner's answer | nobody needed it back alone |
| TPM2 | driver 1 | the table above | Secure Boot and measured boot were on |
| Both | driver 3 | twice the code and tests | some servers had no USB port |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The machine stolen with its stick boots unlocked | `/security-analizza` before the first real server | its report |
| The stick dies or is lost | the passphrase, asked at the console | a VM test boots without the stick and waits |

## Confirmation

- The VM test of increment A: with the stick the system opens alone; without it, the
  boot waits for the passphrase.

## Critique

- `claude_docs/reports/reviews/2026-12-20-design-the-disks-of-the-server.md`: no finding
  against the stick; its strongest, finding 1, is on the layout (ADR 0038).

## Consequences

- The installer writes the key to a stick and its PARTUUID to `host.nix`.

## Revisit when

- Secure Boot is on, or `/security-analizza` rejects the stick.
