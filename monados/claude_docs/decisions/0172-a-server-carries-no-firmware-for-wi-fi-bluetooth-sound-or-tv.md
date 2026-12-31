<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0172. A server carries no firmware for Wi-Fi, Bluetooth, sound or TV

- Status: Accepted
- Date: 2026-12-31
- Area: `modules/firmware`, `roles`
- Decided by: user (the user decided, 2026-12-31)

## Context

- On a real machine NixOS adds the firmware of every card, 430 MiB of the 1207 of `r2d2`. The Wi-Fi
  of a server is off (ADR 0100), and nothing on it plays sound.
- A server is reached by the network alone: without the firmware of its card, someone goes to it.
- The measures: `claude_docs/reports/performance/2026-12-30-what-ships.md`, proposal 2.

## Drivers

1. Resilient (design characteristics): a cable or a disk that works today works after the update.
2. Lightweight, Bloat-free: nothing stays unused.
3. Agnostic: any hardware, and the card added tomorrow.

## Options

| Option | Resilient | Firmware, MiB | Agnostic |
| --- | --- | --- | --- |
| Status quo: all that NixOS brings | yes | 430 (built) | yes |
| **`linux-firmware` without the folders of radios and sound** | yes: no other driver names a file that goes, and a check says when one does (trial) | 204 (built) | any wired card, any disk |
| Only what the hardware report names | a card added later is dead | about 7 (computed) | no |
| Also without graphics | the screen of some cards may stay dark (inferred) | about 61 (computed) | no |

## Decision

- Chosen: the second, by `monad.firmware.server.enable`, which the role `server` sets.
- Why it wins: on 2 over the status quo, by 226 MiB; on 1 and 3 over the other two. On 1 it
  loses only by the names the check misses, in the doc.
- Details: `claude_docs/code/modules/firmware.md`.

## Rejected

| Option | Loses on | Would win if |
| --- | --- | --- |
| Status quo | 2 | the check could not read the drivers |
| By the report | 1, 3 | a server's hardware never changed |
| Without graphics | 1: the console is the way back | no server had a screen |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A new kernel's wired card asks for a file that is gone | the check of "Confirmation", red at the update that brings it | five fake drivers in it, which it must find |
| A folder changes its name in `linux-firmware` | `rm` without `--force`: the build stops | `test-firmware-drivers`, which builds it |
| NixOS adds a package a server needs | a unit test holds the whole list | `testTakesFromAServerAllThatNixosBringsButOneFirmware` |
| The firmware a service adds is dropped | no `mkForce` | `testKeepsTheFirmwareThatAServiceOfAServerAdds` |
| Only Wi-Fi to reach it | off today too; the firmware of USB adapters for a cable stays | read in the build |

## Confirmation

- The tests of `modules/firmware/tests.nix`.
- `test-firmware-drivers`, in `test:unit`: red when a driver, loadable or built in, that is not for a
  radio, TV or sound names a path that goes, folder, file or link. Green on Linux 6.18.71.
- When it is red, what the driver asks for stays (the user decided, 2026-12-31).

## Critique

- Both critics: `mkForce` dropped in silence what a service adds, as NVIDIA's firmware. Accepted:
  NixOS's switch is off instead.
- The check must see the links that fall with the folders, and a name stuck to the bytes before it.
  Accepted: a fake driver for each.
