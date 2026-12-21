<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0025. The ISO stays unsigned: to install with Secure Boot, the firmware is put in Setup Mode

- Status: Accepted
- Date: 2026-12-20
- Area: `installer/iso`
- Decided by: user

## Context

R11 of `claude_docs/reports/specs/2026-12-19-secure-boot.md`, a should: the ISO starts on
a PC with Secure Boot on as shipped. Under the keys of a PC as shipped only what
Microsoft signed starts, and NixOS has no such first stage (NixOS wiki, read 2026-12-19).
The design `claude_docs/reports/designs/2026-12-20-secure-boot.md` asked the user, who
chose "out" on 2026-12-20. Setup Mode: a firmware with no platform key, which enforces
nothing.

## Drivers

1. Resilient, a design characteristic: no third party can stop the ISO on every PC.
2. Secure, principle 16: no key that signs what a PC starts is kept in CI.
3. Essential, principle 10.

## Options

| Option | 1. Resilient | 2. Secure | 3. Essential |
| --- | --- | --- | --- |
| Status quo: unsigned, Secure Boot off | nothing outside | no key | nothing added |
| Unsigned, Setup Mode for the install | nothing outside | no key in CI | a written step |
| A shim of another distribution, with MOK | its maker or Microsoft can revoke it (shim-review) | no key in CI | a borrowed binary, a confirmation per PC |
| A key of the project in CI | nothing outside | a secret in CI (`claude_docs/topics/release.md`, rejected) | a key to renew |

## Decision

- Chosen: the ISO stays unsigned; the person puts the firmware in Setup Mode by a written
  step, and the installer enrolls the keys (ADR 0027).
- Why it wins: it adds no dependency and no secret; it loses a step per PC, accepted
  since the user takes any written step (spec, interview).
- Details: `claude_docs/code/installer.md`, once increment 3 ships.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | the spec, R3 | `scripts/release/publish:108` | Secure Boot were not wanted |
| A borrowed shim | Resilient | shim-review, SBAT | R11 became a must |
| A key in CI | Secure | `release.md` | the release signed with a key anyway |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| a firmware with no Setup Mode | the installer says so before the erase, and goes on with Secure Boot off on a yes (R5) | Go unit test of the check, increment 3 |
| a repair with Secure Boot on | the steps turn it off for the repair, then on (R10) | the steps, read on the ASUS |

## Confirmation

- None: the ISO module of nixpkgs signs nothing (`iso-image.nix`, nixpkgs `23bf3288`);
  a shim would be a new input, seen in review.

## Critique

- `claude_docs/reports/reviews/2026-12-20-design-secure-boot.md`. Its strongest finding,
  1, keeps the keys out of a folder made in the chroot; none touches this ADR.

## Consequences

- The steps of the release ask for Setup Mode instead of "Secure Boot off".

## Revisit when

- R11 becomes a must, or NixOS ships a first stage signed by Microsoft.
