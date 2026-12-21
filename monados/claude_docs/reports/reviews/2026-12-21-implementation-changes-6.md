<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of changes 4, 2026-12-21

- Skill: /implementa
- Commit read: `c04a5c6`, the worktree `tlp-pcie-links`.

## Agreed

- `claude_docs/reports/reviews/2026-12-21-changes-6.md`, findings 1 to 6, "ready with
  fixes". Level: full; `/consegna` next, no new review.

## Points

Two-way doors: the doc of a path and the machines of the tests; no code under test changed.

| # | Done | Files | Proof |
| --- | --- | --- | --- |
| 1 | yes: `sudo tlp-stat -e` | `power.md` | `tlp-stat.in:102-105` |
| 2 | yes: the design's check and signal, in "Rollout" below | this report | the design's "Rollout" |
| 3 | yes: "64 µs or more, up to 3.1 ms with L1.2" | `power.md` | `aspm.c:499-500,514-524` |
| 4 | yes: the policy and the floor in two clauses | `power.md` | the line |
| 5 | yes: a GTX 860M, `10de:1392`; the disk at `ata-example` | `modules/power/tests.nix` | F4, F4b, F5, F6 rerun: red, 122/123 |
| 6 | yes: the Intel laptop's AX210, `8086:2725` | `modules/power/tests.nix` | Intel's Wi-Fi fault: 123/123 before, red after, 122/123 |

- `power.md`: 1250 of 1250 words; every bullet at 40 or less, no line past its width.

## Mutation trial

None new: the code under test is the same. The faults of the first trial and of the critics
are rerun above.

## Surface

None.

## Rollout

- With the next move of `stable` and `nh os switch`: TLP restarts when its file changes
  (`restartTriggers`, `tlp.nix`), so the policy applies at once.
- Checks, in both profiles, after `tlp-stat -m`: `sudo tlp-stat -e`, its first lines,
  `[performance]` on mains, `[default]` on battery;
  `grep . /sys/bus/pci/devices/*/link/l1_aspm`, 0 on mains, 1 on battery where the firmware
  allows it.
- "(using BIOS preferences)" beside the policy: the firmware keeps ASPM, no fault.
- Back if a PCIe device drops from the bus, or the kernel logs errors of `pcieport`.

## Checks

- In the worktree: the fast checks exit 0; the unit tests exit 0, nix-unit 123/123.
- Only CI runs the step of the policy, `test:slice` on `q35`, after the merge.

## Verified

- Each proof above. Not verified: the policy on a real machine (ADR 0008).

## Way back

Revert the commit; TLP restarts and writes nothing, so the policy stays until the next start.

## Independent critique

- Level: full. No new review: the fixes of a review "ready with fixes".

No subagent ran: the code under test is the same, so no critic and no new trial.

## Sources

All read on 2026-12-21: the review; the design's "Rollout"; TLP 1.10.2 `tlp-stat.in`; Linux
v6.18.68 `aspm.c`, by `gh api`; `task`, nix-unit 2.35.1.
