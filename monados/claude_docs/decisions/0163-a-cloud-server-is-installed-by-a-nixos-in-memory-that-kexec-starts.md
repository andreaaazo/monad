<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0163. A cloud server is installed by a NixOS in memory, which our installer starts by kexec

- Status: Accepted
- Date: 2026-12-30
- Area: `installer`
- Decided by: the session `manager-sessioni-claude`, which the user delegated; **the first real machine, to be confirmed by the
  user in person**

## Context

- A rented machine has the provider's Linux, and no stick. The owner installs it from their PC
  (`claude_docs/reports/specs/2026-12-25-the-cloud-role.md`, C3).
- `claude_docs/code/installer.md` rejected nixos-anywhere, which "needs a second PC": here there is one.
- The design: `claude_docs/reports/designs/2026-12-30-a-cloud-server-installed-from-the-pc.md`.

## Drivers

1. Secure (principle 16): nothing is sent to a machine with another identity than the console's; then only the
   owner's key enters.
2. Agnostic: any provider, 2 GB of memory (ADR 0083).
3. Essential (principles 8 and 10): what exists, before code or a patch of ours.

## Options

| Option | Secure | Agnostic | Essential |
| --- | --- | --- | --- |
| Status quo | – | no cloud server | – |
| nixos-anywhere 1.14.0, not tried | no: it turns ssh's check off before our options (reproduced); a key of its own enters | the widest use | a patch |
| **nixpkgs' netboot system and `kexec-tools`, joined by our installer** | yes (trial) | Debian 13 tried, 2 GiB | no new input; 200 lines |
| nixos-images' kexec system | copies the panel's keys too | as above | one more input |

## Decision

- Chosen: a command of the PC sends the system by ssh into the machine's memory, and `kexec` starts it.
- The owner writes the identity that the console shows before the command shows one: whole, or its last 12
  characters. ssh then accepts that alone.
- The PC makes that system's key, one a run, and sends it as a credential of systemd: ssh accepts it alone. Only the
  person's keys enter, as root.
- What the machine lacks is read before anything is sent. The same system mends a machine, by disko's mount script.
- Why it wins: on driver 1, with no patch. It loses on driver 2, accepted: the rescue system is the second way in.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| nixos-anywhere | driver 1 | `nixos-anywhere.sh`, lines 70, 543-566; issue 552 | "Revisit when" |
| nixos-images | driver 1 | its `kexec-run.sh` | it took only given keys |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A provider's Linux refuses kexec, or never comes back | asked before; a restart brings it back; the rescue system | `cloud-uefi`; on a real provider, a hope |
| Until kexec, who has the panel's password or key may change what starts | create the machine right before, with your key alone; delete one you doubt | none: a hope |
| The image outgrows 2 GB | its size is held | nix-unit, `cloud-uefi` |

## Confirmation

- `cloud-uefi`: an impostor receives nothing, the panel's key is refused. None until increment 2 of the design.

## Critique

- Strongest objection: a reason against nixos-anywhere, that no agent works with it, was false. Accepted: it is gone.

## Consequences

- Part of the installer runs on the PC.

## Revisit when

- nixos-anywhere releases pull request 740 or 760, C5 holds with no patch of ours, and one provider does not start ours.
