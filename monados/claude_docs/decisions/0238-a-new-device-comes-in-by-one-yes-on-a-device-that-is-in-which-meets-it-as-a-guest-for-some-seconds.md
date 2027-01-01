<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0238. A new device comes in by one yes on a device that is in, which meets it as a guest for some seconds

- Status: Accepted
- Date: 2026-12-31
- Area: `modules/folder`
- Decided by: the session `manager-monados`, by delegation; how the two meet by Claude, within its limits

## Context

- Two PCs meet only after a person carries a file by stick.
- The design, `claude_docs/reports/designs/2026-12-31-the-folder-kept-alike.md`, names one command and one yes, not how a device hears one that
  it does not know: WireGuard drops it.

## Drivers

1. Secure (principle 16).
2. Essential (principle 10): what the owner types.
3. Best practice (principle 8): no cryptography of ours.

## Options

| Option | Secure | Essential | Best practice |
| --- | --- | --- | --- |
| Status quo: the file by stick | yes | six commands on two PCs | yes |
| The key read from a packet of the new one | yes | one command | Noise written by us, as root |
| A key made for each ISO | only that ISO is a guest | one command | a secret in the store, open to all |
| **A guest key of WireGuard, that both work out** | open for seconds, to who knows the public key of the old one | one command | yes (trial: 0.6 s) |

## Decision

- The new PC knows the devices from its ISO. Until it is in, its key is the SHA-256 of a fixed word and the `meets` of the first of them.
  `sudo monad-folder let-in` calls it on the link, takes its name and keys, and shuts.
- The owner compares one identity on the two screens, made of all that both say, and types yes. The change is signed and given at once.
- The interface ends with the program, whose network it is in; the port is an element of nftables that lasts a minute.
- For a day each terminal says who came in, and by whom: a program of the owner could do it too.
- Why it wins: driver 2 over the stick, 3 over the others.
- Details: `claude_docs/code/modules/folder/let-in.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| The stick | driver 2 | six commands | two PCs shared no cable |
| A key for each ISO | driver 1 | principle 16 | Nix kept it out of the store |
| The packet | driver 3 | Go has no BLAKE2s in its standard library | WireGuard told who is unknown |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| Someone stands between the two | the identity holds both sides | Go test |
| Two answer | nftables counts the answers of WireGuard; it stops | `folder-let-in` |
| The program dies with the door open | the network ends with it, the port in a minute | `folder-let-in` |

Left to who is on the link and knows the public key of the old PC: to answer in the place of the new one, with another identity; while a new
PC waits, one packet of handshake from it.

## Confirmation

- `test-monad-folder`, in `test:unit`; `folder-let-in`, in `test:slice`.

## Critique

- Any junk packet passed for a second new PC, and a true one could hide behind conntrack. Accepted: answers of WireGuard alone enter,
  counted before the firewall.

## Consequences

- A PC of another ISO cannot be let in.
