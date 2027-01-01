<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The size

What a host may weigh: `tests/sizes.{nix,py,json}`.

## How it works

- `test:host` ends with the weight of each host, its whole closure: red past 5% more than its role in
  `tests/sizes.json`; it says what grew, and the entry to write.
- By role, not by host (the manager session decided, for the user, 2026-12-30): a new host has its limit at once. The
  heaviest gives it; a role with none does not evaluate.
- 5% (decided likewise): 10% let the 212 MiB that `vader` lost come back
  unseen. It comes from one update seen, `lando` 2% lighter: when two in a row pass it by no fault of ours,
  raise it. A nixpkgs update past it, security fixes included, waits for the new entry.
- Red too when the list of the role lacks a package past 10 MiB and 5%, whatever the host weighs: under the 5% of a
  workstation, 165 MiB, `age` came in unseen. At 10 flat, `aws-lc` was red at one of two updates. Once listed,
  it leaves the limit as it was.
- Not seen: under 5%, a package of less, or one listed that grows; what only the ISO holds, as the NVIDIA drivers and gcc.
- Red too when a host weighs over 5% less: until the new size is written, what it lost could come back unseen.
- The ISO: no limit (ADR 0066; the user decided, 2026-12-31).
- It weighs the largest start of the role too, against the start partition: `claude_docs/code/modules/boot/room.md`.
- Rejected: a round limit set by hand, 1700 MiB for a server of 1279; a history.

## Open points

- `vader` is weighed as a virtual machine, with no firmware and no NVIDIA driver: a real workstation weighs 430 MiB of
  firmware more, and no limit reads either (ADR 0194).
- `workstation` was measured one nixpkgs before today's.
