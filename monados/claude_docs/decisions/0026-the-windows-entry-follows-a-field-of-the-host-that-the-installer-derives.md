<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0026. The Windows entry follows a field of the host that the installer derives

- Status: Superseded by 0030
- Date: 2026-12-20
- Area: `modules/boot`
- Decided by: user

## Context

The design `claude_docs/reports/designs/2026-12-20-secure-boot.md` puts Limine in place of
GRUB. Limine reaches Windows on any disk by restarting into the firmware's entry "Windows
Boot Manager" (`CONFIG.md`, `efi_boot_entry`, Limine v12.11.3), and panics when that
entry is missing (`common/protos/efi_boot_entry.c`). GRUB showed Windows only when it found
it at boot. The user chose the field on 2026-12-20.

## Drivers

1. Resilient, a design characteristic: no entry of the menu that ends in a panic.
2. Data apart from code, principle 12: what differs between machines is data.
3. Essential, principle 10.

## Options

| Option | 1. Resilient | 2. Data | 3. Essential |
| --- | --- | --- | --- |
| Status quo: GRUB searches at boot | no panic | nothing | as today; GRUB is replaced |
| A field `windows`, derived by the installer | no panic | in `host.nix` | a field and a fact |
| The entry always shown | a panic where Windows is missing | nothing | nothing added |
| No entry | no panic; Windows from the firmware's menu | nothing | R8 left out |

## Decision

- Chosen: `windows`, a boolean of the workstation role in `host.nix`, passed to
  `monad.boot.windows`, with no default; the installer derives it from the firmware's
  `Boot####` entries, as it derives `battery`, and asks only when they disagree.
- Why it wins: no panic, and the fact is data; it costs a field of the schema.
- Details: `claude_docs/code/modules/boot.md`, once increment 1 ships.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Always shown | Resilient | `efi_boot_entry.c` | Limine hid a missing entry |
| No entry | R8 | the spec | the menu needed no Windows |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| Windows installed after monadOS | the owner sets `windows = true`; `installer prepare` derives it again | unit test of the role, true and false |
| a firmware that names the entry otherwise | the installer reads the description of each entry | Go unit test with that name |

## Confirmation

- A unit test fails when `windows = true` does not add the entry, or `false` does.

## Critique

- `claude_docs/reports/reviews/2026-12-20-design-secure-boot.md`, finding 10: Limine looks
  only in `BootOrder`, so `windows` is derived from the entries of `BootOrder` named
  exactly "Windows Boot Manager".

## Consequences

- `hosts/vader/host.nix`, the fixtures of the tests and the reference of the ISO gain
  the field.

## Revisit when

- Limine hides an `efi_boot_entry` whose entry is missing.
