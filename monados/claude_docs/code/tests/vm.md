<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Tests in virtual machines

All in CI alone (ADR 0001). Other levels: `claude_docs/code/tests.md`.

## The jobs

- Three jobs (the user decided): `test:slice`, in `vm-test/` of a slice or `installer/`; `test:host`, in
  `core/vm-test/`; `test:iso`, in `installer/vm-test/`.
- Each has `machines.nix` and `steps.py` (`claude_docs/code/modules.md`); one cut has `pieces`
  (ADR 0140).
- Many in one folder: the steps of one test are in `<test>.py`, which its script pastes; those
  two use are in `steps.py`, a module each imports, its types checked by `tests/python.nix`: the driver checks only
  what is pasted. No step is named as another; one that no test runs, or a shared one that one test
  alone uses, is refused (`scripts/test/test_slice.py`).
- A command that fails in `steps.py` shows the line that called its step: its command is the last.
- Outside Nix builds, which may lack `/dev/kvm`; `claude_docs/code/tests/limits.md` keeps
  the log; past nine tenths `slice --room` fails: cut waits.

## The driver and the machines

- The driver reads the console by line, so a prompt shows late: wait for
  `QUERY`, with Plymouth `QUESTION`, of `disks`.
- Steps read what a program prints, never a typed line: bash spaces it at column 80 (readline 8.3, `display.c`).
- Enter a server by `at_login` of `tests/typed.py`, which types once it prompts: earlier letters are echoed inside the
  greeting (trial). `test_slice.py` refuses `-tt`.
- Linux drops, for that start, a PS/2 keyboard that gives over 16 bytes as its driver loads (`i8042_flush`, 6.18.71;
  trial): type once it asks.
- A command reads the driver's terminal: one that closes its output before it ends, as `ssh`, may take the driver's
  next line, and both wait for ever (trial). So `ssh -n`: `test_slice.py` refuses the other forms it lists. A
  printed one gets `</dev/null`. `wait_until_*` and `execute` are safe by their `timeout` alone.
- Wait by `hear`, `hears` in `core`: `test_slice.py` refuses the driver's method. The
  kernel cuts sentences: `core` and `installer` drop its lines; `boot` and `disks`, whose journald stamps alike
  (`test-instrumentation.nix`), read past. SeaBIOS too (`claude_docs/code/installer/vm-test/cloud-bios.md`): only
  `installer` drops its codes. Untested: a BIOS in `boot`, a word in `get_console_log`.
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
  - after a reboot: the same, `/` and home empty, `machine-id` and what persists kept.
- The passphrase in US layout: QEMU sends key positions.
- No Wi-Fi, Bluetooth or real card.

## The size

- `test:host` ends with the weight of each host, its whole closure: red past 5% more than its role in
  `tests/sizes.json`; it says what grew and gives the entry to write.
- By role, not by host (the manager session decided, for the user, 2026-12-30): a new host has its limit at once. The
  heaviest gives it; a role with none does not evaluate.
- 5% (decided likewise): 10% let the 212 MiB that `vader` lost come back
  unseen. It comes from one update seen, `lando` 2% lighter: when two in a row pass it by no fault of ours,
  raise it. A nixpkgs update past it, security fixes included, waits for the new entry.
- Not seen: less than 5%, 165 MiB on a workstation, what only the ISO holds, as the NVIDIA drivers and gcc.
- A lighter system, not red, writes its size.
- The ISO: no limit (ADR 0066; the user decided, 2026-12-31).
- Rejected: a round limit set by hand, 1700 MiB for a server of 1279; a history of the sizes, which stops nothing.

## Open points

- The report of `vader` is of a virtual machine: a real workstation weighs 430 MiB of firmware
  more, and no limit reads it (ADR 0194).
- `workstation` was measured one nixpkgs before today's.
- Listing the changed hosts holds 0.8 GB more, 4.7 (one run): `claude_docs/topics/ci/slices.md`.
- Only after the merge: a build tool the ISO lacks, by `test:iso` (the user decided).
- Other slices keep `| grep -q`.
- A red could name a module's line: by patching the driver or NixOS.
- `installer-workstation`, `cloud-uefi`, `test:host` type before the question, until the user's yes. A start stays closed:
  look for `i8042: No controller found`.
- `QUESTION` also takes a cut `Directory Watch`, 2 places of 63.
- Read too early? `expect`, `answers`, `sound-server`.
