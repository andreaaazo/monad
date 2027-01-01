<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Tests in virtual machines

All in CI alone (ADR 0001). Other levels: `claude_docs/code/tests.md`. What a host may weigh: `claude_docs/code/tests/size.md`.

## The jobs

- Three jobs (the user decided): `test:slice`, in `vm-test/` of a slice or `installer/`; `test:host`, in
  `core/vm-test/`; `test:iso`, in `installer/vm-test/`.
- Each has `machines.nix` and `steps.py` (`claude_docs/code/modules.md`); one cut has `pieces`
  (ADR 0140).
- Many in one folder: the steps of one test are in `<test>.py`, which its script pastes; those
  two use, in `steps.py` or the first's file, modules whose types `tests/python.nix` checks: the driver checks only
  what is pasted. No step is named as another; one that no test runs, or a shared one that one test
  alone uses, is refused (`scripts/test/test_slice.py`).
- A command that fails in `steps.py` shows the line that called its step: its command is the last.
- Outside Nix builds, which may lack `/dev/kvm`; `claude_docs/code/tests/limits.md` keeps
  the log; past nine tenths `slice --room` fails: cut waits.

## Before a machine

- `steps:check`, first in `check`: `ty` on the Python files that each driver pastes or is given, in 6 s; of the ISO
  and the benchmarks too, which no pull request builds (ADR 0271). Python inside a Nix file: the build of its driver.
- `steps:words`, in `verify` and in Commits: a work takes from monadOS no four words in a row that a step waits for.
  A sign or a number ends the row: the source often makes them, and joining them gave false alarms (trial). It
  misses a shorter row, and one wrong from its first day. One false alarm in 822 commits, the name of a case: write
  it otherwise.

## The driver and the machines

- A machine of slices with no role imports `tests/without-a-role.nix`: what they assert and the rest of monados gives
  (resolvconf off, userborn, a time zone, accounts that do not change), and no password for root.
- The driver reads the console by line, so a prompt shows late: wait for
  `QUERY`, with Plymouth `QUESTION`, of `disks`.
- Steps read what a program prints, never a typed line: bash spaces it at column 80 (readline 8.3, `display.c`).
- Enter by `at_login` of `tests/typed.py`, which types at its prompt: earlier letters are echoed inside the
  greeting (trial). `test_slice.py` holds it.
- Linux drops, for that start, a PS/2 keyboard that gives over 16 bytes as its driver loads (`i8042_flush`, 6.18.71;
  trial): type once it asks.
- A command reads the driver's terminal: one that closes its output before it ends, as `ssh`, may take the driver's
  next line, and both wait for ever (trial). So `ssh -n`: `test_slice.py` refuses the other forms it lists. A
  printed one gets `</dev/null`. `wait_until_*` and `execute` are safe by their `timeout` alone.
- Wait by `hear`, `hears` in `core`: `test_slice.py` refuses the driver's method. The
  kernel cuts sentences: `core` and `installer` drop its lines; `boot` and `disks`, whose journald stamps alike
  (`test-instrumentation.nix`), read past. SeaBIOS too (`claude_docs/code/installer/vm-test/cloud-bios.md`): only
  `installer` drops its codes. `boot` hears nothing by BIOS. Untested: `get_console_log`.
- On tty1, as `home` does (trial): `dmesg --console-off`, or the kernel writes after `login: `; settle udev and restart
  `systemd-vconsole-setup` before `loadkeys`, or a late card undoes it.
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
  - what it leaves out; on a server, its services, greeting, whole sets, mounted start partitions;
  - with the desktop: login, keyboard, fonts, Hyprland, kitty, PipeWire;
  - AMD's `abmlevel` at 0 (ADR 0016), no new CI job (the user decided);
  - after a reboot: the same, `/` and home empty, `machine-id` and what persists kept;
  - on a server, a build lost in a cut comes back.
- The passphrase in US layout: QEMU sends key positions.
- No real card.

## Open points

- Listing the changed hosts holds 0.8 GB more, 4.7 (one run): `claude_docs/topics/ci/slices.md`.
- Only after the merge: a build tool the ISO lacks, by `test:iso` (the user decided).
- Other slices keep `| grep -q`.
- A red could name a module's line: by patching the driver or NixOS.
- `installer-workstation`, `cloud-uefi`, `test:host` type before the question, until the user's yes. A start stays closed:
  look for `i8042: No controller found`.
- `QUESTION` also takes a cut `Directory Watch`, 2 places of 63.
- Read too early? `expect`, `answers`, `sound-server`.
