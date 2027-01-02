<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The limit of a test in a virtual machine

- `limited.nix` alone ends each test in a machine, 10 seconds before its `globalTimeout` (the manager session decided,
  for the user, 2026-12-30): INT, so the log names the line that stood still, KILL 10 seconds later, then KILL to all
  that it started. Its driver reads no terminal.
- The driver's own, later, names no line, and stops with the script: a machine of `create_machine` left on after a red
  held it, mute, until CI cut the job (pinned source, `test_driver/driver.py`; trial).
- So such a machine starts by `running` of `installer/vm-test/steps.py`, or under a `finally`: `test_slice.py` refuses
  one started by name without; the limit ends any other.
- `limits.nix`: the tests of a job, all still, end in its minutes (`jobs.json`, held to the workflows), 5 of them for
  what comes before. Of 18 jobs of the hosts, that took 5.3, a host 6.8 of its 16.
- `folder-stories` is cut in two (`pieces`): each half ends within half of its limit on the slowest runner seen (estimated, not run there). A story
  starts Git thousands of times, and that runner, a machine itself, took 8 to 10 times as long as the PC with no machine: in 18 minutes
  67 of 80 had ended (log of CI, EPYC 7763). Go's limit comes before the driver's, and names the stories at work.
- Its clock is `tsc`: `acpi_pm`, which the tests of nixpkgs set, is read out of the guest, and the same stories took 30% more in a machine
  inside a machine (trial).

## Open points

- A job that starts later than its 5 minutes: no test is near today; the tightest is the benchmark `disks-server`, with
  105 of 110, which starts within one. With every table red it takes 81 to 92 (times of 11 logs, added).
- A cancelled run writes no log.
