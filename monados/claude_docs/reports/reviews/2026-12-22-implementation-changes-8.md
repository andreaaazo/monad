<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of changes 8, 2026-12-22

- Skill: /implementa
- Commit read: `a678625`, the worktree `tlp-sata-links`.

## Agreed

- `claude_docs/reports/reviews/2026-12-21-changes-8.md`, findings 1 to 7, "ready with
  fixes". Level: full; `/consegna` next, no new review.

## Points

Two-way doors: a description, the order of a line, a machine of the tests and docs. The code
under test, `sata.nix`, is the same.

| # | Done | Files | Proof |
| --- | --- | --- | --- |
| 1 | yes: "and the SATA links stay at full power" | `modules/power/options.nix`, `docs/options.md` | the page written by the docs task; the fast checks compare it |
| 2 | yes: `SATA` above `CHARGER` | `modules/power/vm-test/steps.py` | `git revert --no-commit 461fb5f` conflicts in `modules.md` and `power.md` alone |
| 3 | yes: "TLP gets no key for SATA"; "with a battery the kernel chooses" | `power.md` | `15-tlp-func-disk:452-453` |
| 4 | yes: 10 ms from slumber, 20 from DevSleep, and when the kernel gives it | `power.md` | `Kconfig`; `ahci.c:1881-1886` |
| 5 | yes: "findings 1, 5, 6, 8, 9 and 11"; the parameter in the row of `tests.nix` | `power.md` | the third review of the design |
| 6 | yes: the processor and the PCIe links follow the charger | `roles.md` | `profiles.nix`, `PCIE_ASPM_ON_*` |
| 7 | yes: the Intel desktop has an NVIDIA card too | `modules/power/tests.nix` | the parameter dropped with one: 135/135 before, red after, 134/135 |

- `power.md`: 1356 of 1600 words; `roles.md`: 703, as before.

## Mutation trial

None new: the code under test is the same. The six faults of the trial, rerun on the final
tests: red, 130 to 134 of 135.

## Surface

None.

## Rollout

- With the next move of `stable` and `nh os switch`, then a start: the parameter reaches
  the kernel only at the boot.
- On a machine with no battery,
  `grep . /sys/class/scsi_host/host*/link_power_management_policy`: `max_performance` in both
  profiles; `keep_firmware_settings` is a port the board lacks.
- Back if the log of the kernel shows errors of `ata`.
- monadOS is red on `main` by other works, issue #157: no machine gets this until it is
  green.

## Checks

- In the worktree: the fast checks exit 0; the unit tests exit 0, nix-unit 135/135.
- Only CI runs the step of `ahci`, `test:slice`, after the merge: the job `VM (slices)`; its
  red is the `grep` that finds no 1.

## Verified

- Each proof above. Not verified: the step of `ahci`, and the links of a real desktop
  (ADR 0008).

## Way back

Revert the commit; the parameter leaves at the next start.

## Independent critique

- Level: full. No new review: the fixes of a review "ready with fixes".

No subagent ran: the code under test is the same, so no critic and no new trial.

## Sources

All read on 2026-12-22: the review; the design and its third review; Linux v6.18.68
`ahci.c`, `Kconfig`, by `gh api`; TLP 1.10.2; `task`, nix-unit 2.35.1.
