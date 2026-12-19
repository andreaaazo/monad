<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0014. On mains PCI devices stay awake and the links save no power; on battery they sleep, and graphics cards may turn off in both

- Status: Accepted
- Date: 2026-12-18
- Area: `modules/power`
- Decided by: user

## Context

- TLP writes neither runtime power management, which lets an idle PCI device sleep, nor
  ASPM, which lets a PCIe link save power. Analysis:
  `claude_docs/reports/designs/2026-12-19-the-two-tlp-profiles-at-their-extremes-2.md`.
- A function of a card kept awake keeps the card awake (`quirks.c`), against ADR 0004.
- SATA links at full power block DevSleep, which a notebook may need asleep (`libahci.c`).

## Drivers

1. Extreme: each profile at its end.
2. Resilient: no device lost.
3. Essential.

Constraints: the cards still turn off (ADR 0004); the Wi-Fi is each host's; ASPM off on
mains; SATA at full power only with no battery, by the kernel (the user decided).

## Options

| Option | Extremes | Cards |
| --- | --- | --- |
| Status quo | neither | kept |
| Runtime PM and ASPM with TLP's list of drivers | both | lost: no sound function in it |
| The same, the drivers of the cards and PCIe ports left alone | both, but those | kept |
| The same, by addresses of the report | both | lost when a bus moves |
| SATA by `ahci.mobile_lpm_policy=1`, or by TLP | mains; TLP stops at a refusing port | kept |

## Decision

- Chosen: `RUNTIME_PM` `on` and `auto`, `PCIE_ASPM` `performance` and `default`, the
  drivers of the cards, their functions and the PCIe ports left alone; with no battery,
  `ahci.mobile_lpm_policy=1`.
- Not measured: waking from L1 takes µs (`aspm.c`).
- Why it wins: alone at the extremes with the cards kept; it loses on driver 2, accepted.
- Details: `claude_docs/code/modules/power.md`, once implemented.

## Rejected

| Option | Loses on | Would win if |
| --- | --- | --- |
| Status quo | driver 1 | a device broke on battery |
| TLP's list, or addresses | the constraint | TLP left the cards' functions alone |
| `powersave` links, firmware's ASPM on mains | driver 2, the constraint | a measure showed no gain |
| TLP for SATA | drivers 1, 3 | a desktop often went to `power-saver` |
| Full SATA power on a notebook | driver 2 | TLP set the links before a suspension |
| `min_power`, `powersupersave`, `WIFI_PWR` | the constraint | the owner changed it |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A device sleeps badly on battery | revert the increment alone | a hope (ADR 0008) |
| A card's driver leaves the list | the list is tested | a unit test |
| TLP ignores the list, or the kernel renames the `ahci` parameter | the VM test reads both back | CI |
| The firmware keeps ASPM | `tlp-stat -e` says so | a hope |

## Confirmation

- Unit tests of the list and both profiles; the VM test reads devices, links and `ahci`.

## Critique

- `claude_docs/reports/reviews/2026-12-19-design-the-two-tlp-profiles-at-their-extremes.md`,
  `-2` and `-3`: no test held the links, now held; full SATA power on a notebook blocks
  DevSleep, so only machines with no battery get it.

## Consequences

- Sound on `snd_hda_intel`, USB and PCIe ports keep their default.
- A desktop suspended to idle uses more power.

## Revisit when

- TLP leaves the functions of a card alone by itself.
