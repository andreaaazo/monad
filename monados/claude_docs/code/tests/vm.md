<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Tests in virtual machines

All in CI alone (ADR 0001). The other levels: `claude_docs/code/tests.md`.

## The jobs

- Three jobs (the user decided): `test:slice`, in `vm-test/` of a slice or
  `installer/`; `test:host`, in `core/vm-test/`; `test:iso`, in
  `installer/vm-test/`.
- Each has `machines.nix` and `steps.py` (`claude_docs/code/modules.md`); one cut has `pieces`
  (ADR 0140).
- Many in one folder: the steps of one test are in `<test>.py`, which its script pastes; those that
  two use are in `steps.py`, a module that each `<test>.py` imports. `tests/python.nix` checks its types, since the
  driver checks only what is pasted. No step is named as another; one that no test runs, or a shared one that one test
  alone uses, is refused (`scripts/test/test_slice.py`).
- A command that fails in `steps.py` shows in the red the line that called its step, not its own (pinned source,
  `test_driver/driver.py`): the command is the last one above.
- Outside Nix builds, which may lack `/dev/kvm`; a `globalTimeout` under the job's keeps
  the log; past nine tenths `slice --room` fails: cut waits.

## The driver and the machines

- The driver reads the console by line, so a prompt shows late: wait for
  `Starting password query`.
- The kernel cuts a sentence in two: `test:host` and `test:iso` drop its lines. A slice's
  journald writes the same stamp (`test-instrumentation.nix`): only `hear` of `boot` and
  `asks` of `disks` read past them.
- The kernel writes on tty1 too, after `login: `: a step that wants the prompt last on the screen
  starts with `dmesg --console-off`, as `home` does (trial).
- The driver sets `-e` and `pipefail`: a background loop ends at a failure;
  `! a | grep b` passes when `a` fails; `a | grep -q b` fails while `a` writes:
  `grep b >/dev/null` (grep 2.28). A program left behind prints to `>&2`, or the step
  hangs. systemd refuses a sixth start in 10 seconds.
- A shutdown soon after a first boot loses `machine-id`
  (`claude_docs/code/modules/persistence.md`). A switch soon after a person's last session
  fails: `linger`.
- After `mkfs`, `mount` names the type: udev is late (util-linux #4527).
- `test:host`, on `task run`'s machine:
  - no failed unit, or why; `sudo` asks the password, `/etc` read-only, the firewall, only
    SSH's port;
  - what it leaves out; on a server, its services, size, sets whole, start partitions mounted;
  - with the desktop: login, keyboard, fonts, Hyprland, kitty, PipeWire;
  - AMD's `abmlevel` at 0 (ADR 0016), no new CI job (the user decided);
  - after a reboot: the same, `/` and home empty, `machine-id` and what persists kept.
- The passphrase in US layout: QEMU sends key positions.
- No Wi-Fi, Bluetooth or real card.

## Open points

- Only after the merge: a build tool the ISO lacks, by `test:iso` (the user decided).
- Other slices keep `| grep -q`.
- A red would show the line of a module too, if the driver kept its frames beside those of `<string>`: a patch of two
  lines, or a change asked of NixOS.
- Read too early? `expect`, `answers`, `sound-server`.
