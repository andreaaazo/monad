<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0164. A cloud server is built on the PC the first time, and makes its own secrets

- Status: Accepted (0231)
- Date: 2026-12-30
- Area: `installer`, `modules/disks`
- Decided by: the session `manager-sessioni-claude`, which the user delegated

## Context

- ADR 0087 has the server build its updates. At the installation a machine of 2 GB holds a system in memory, and has no
  disk yet. This ADR wins on that line for the first installation alone.
- ADR 0084 wants a passphrase of letters on the same key everywhere. The recovery key of systemd has dashes.
- The design: `claude_docs/reports/designs/2026-12-30-a-cloud-server-installed-from-the-pc.md`.

## Drivers

1. Secure and private (principle 16): a secret is only where it is needed.
2. Lightweight: 2 GB are enough.
3. Essential (principle 10): the steps that install a server at home, unchanged.

## Options

| Option | Secure, private | Lightweight | Essential |
| --- | --- | --- | --- |
| Status quo: the server builds, disko asks the passphrase | the owner picks a weak one | evaluating takes 606 MiB (ADR 0087) | – |
| All on the PC, secrets too | each private key is there first | yes | the steps run on a folder of the PC |
| **The PC evaluates, builds and copies; the machine makes its secrets** | no private key leaves the machine | 608 MiB free at the least (trial) | the steps run there |

## Decision

- Chosen: the PC evaluates, builds and copies the system onto the new disk; the machine takes the public packages itself.
  No signature is asked: a server has nothing else to trust yet.
- The installer, on the machine, makes its key, the SSH identity and the keys of the boot on the encrypted disk. The PC
  gets the public halves. The passphrase and the password are shown and typed in the owner's terminal, and never written
  on the PC.
- The passphrase is 64 letters of an alphabet of 16, 256 bits, with no dash: the only key of the disk, shown once, two
  groups asked back before the erase.
- From the first update on, ADR 0087 holds.
- Why it wins: on driver 1 over the second, on driver 2 over the first.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 2 | ADR 0087, `claude_docs/code/modules/boot/compile.md` | the least were 4 GB |
| All on the PC | driver 1 | ADR 0028: the machine makes its key | the installer could not run there |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The passphrase is lost | two groups are asked back | Go; the disk is lost |
| A letter is lost at the console | a wrong try asks again | `test:host` of `lando` |
| A secret stays in a log, the store or a file of the PC | none is an argument | `cloud-uefi` searches them |

## Confirmation

- nix-unit: the layout of the cloud reads the passphrase from the file, and makes no other key. The format
  refuses any other form. Go: its letters.

## Critique

- Strongest objection: the design hid that the passphrase crosses the PC. Accepted: it is said.

## Consequences

- The PC needs an Intel or AMD processor, Linux and Nix, as for an update.
