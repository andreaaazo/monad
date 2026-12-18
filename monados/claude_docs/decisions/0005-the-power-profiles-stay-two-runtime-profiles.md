<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0005. The power profiles stay the two runtime profiles of TLP, with the Intel and AMD graphics cards added; a specialisation waits for a kernel per profile

- Status: Accepted
- Date: 2026-12-18
- Area: `modules/power`
- Decided by: user

## Context

- The README asks for three profiles, Gaming, Study and Performance, built with NixOS
  `specialisation`, each with its own kernel (`README.md:115-122`). The kernel is out of
  this plan (the owner). Analysis:
  `claude_docs/reports/plans/2026-12-18-power-management.md`.
- The power slice has two TLP profiles, `performance` and `power-saver`, chosen by the
  charger with a battery (`modules/power/profiles.nix:16-27`). TLP 1.10.2 has settings for
  the Intel and AMD cards (`tlp.conf.in`, lines 372-417); for an NVIDIA card it has only
  runtime power management of PCI, which leaves the `nvidia` driver out by default
  (lines 474-476).
- The NVIDIA card has one knob, RTD3, the same in both profiles (ADR 0004); holding it
  awake in `performance` is the `0x00` that ADR 0004 rejects for want of a source. The one
  link between the CPU and the NVIDIA card is Dynamic Boost (ADR 0006).
- A specialisation is a whole second system (`extendModules`,
  `nixos/modules/system/activation/specialisation.nix:60` of the pinned nixpkgs), with an
  entry in GRUB under every generation kept (`install-grub.pl:524-560`), switched at
  runtime only by root with `switch-to-configuration test` (`specialisation.nix:49-53`),
  which lasts until the reboot.

## Drivers

1. A switch at runtime, at once and undone at once (Fast, Reversible).
2. Nothing without a present use (principle 10): without the kernel the README states no
   CPU or GPU difference between Gaming and Performance.
3. The cost in CI and for the developer (principle 14).

Constraints: two profiles and no `balanced`, chosen by the charger with a battery (the
user decided, `claude_docs/code/modules/power.md`); the graphics cards join the profiles
(the user decided, 2026-12-18).

## Options

| Option | Switch | Present use | Cost | Constraints |
| --- | --- | --- | --- | --- |
| Status quo: two TLP profiles, CPU and firmware | 0.1 to 0.2 s with the charger (`power.md`, seen in a VM) | yes | none | the cards are not in them |
| The two, with the Intel and AMD cards added | the same | yes, through TLP's settings for them | none | kept |
| Three specialisations now | a reboot, or root until the reboot | no difference stated between Gaming and Performance | a whole system each to evaluate and build (inferred from `extendModules`) | broken |
| Three TLP profiles now, `balanced` included | at runtime | the same gap | none | broken |

## Decision

- Chosen: the two TLP profiles, with the Intel and AMD cards added; the NVIDIA card is
  not in the profiles: its RTD3 is the same in both (ADR 0004), and Dynamic Boost stays as
  it is (ADR 0006). The three named profiles, and any specialisation, come with the plan
  of the kernel, where a kernel per profile is the part that needs a reboot.
- Why it wins: on drivers 1, 2 and 3, and it keeps the constraints; the status quo ties
  on the drivers and breaks the second constraint.
- Details: `claude_docs/code/modules/power.md`; the plan, increment 1.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | the second constraint | the owner's answer, 2026-12-18 | the cards stayed out of the profiles |
| Three specialisations now | drivers 1, 2, 3; the first constraint | `specialisation.nix:49-60`, `install-grub.pl:524-560`, `README.md:115-122` | a kernel per profile existed |
| Three TLP profiles now | driver 2; the first constraint | `README.md:115-122`; `power.md` | the profiles had a content of their own |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The plan of the kernel brings specialisations that fight the charger's switch | that plan decides how both coexist | none yet: named in "Revisit when" |

## Confirmation

- None: no test fails when a specialisation or a third profile is added, and a unit test
  may not repeat a setting word for word (`claude_docs/code/tests.md`); the review of a
  change reads it against this ADR.

## Critique

- `claude_docs/reports/plans/2026-12-18-power-management.md`, "Independent critique".
  Strongest objection, `A4`: the first version put "the graphics cards" in the profiles
  with evidence for the Intel and AMD cards only, and no mechanism for the NVIDIA card;
  accepted, the decision now names the cards it covers.

## Consequences

- The "Profiles" of the README stay unmet until the plan of the kernel; no profile ties
  the CPU to the NVIDIA card but Dynamic Boost.

## Revisit when

- The plan of the kernel chooses a kernel per profile.
