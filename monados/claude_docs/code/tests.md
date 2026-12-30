<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# tests

## Files

| File | What it holds |
| --- | --- |
| `builds.nix` | a script runs each `test-*`; which Go builds test |
| `default.nix` | builds a machine, or one per role; lists each `tests.nix` and `tests/` |
| `{host,server,cloud,person}.nix`, `laptop.nix` | each role, `alice`, a laptop's report |
| `slices.nix` | an off slice sets nothing outside `monad` |
| `changed.nix` | which slices and hosts a commit changes (`claude_docs/topics/ci/slices.md`) |
| `evaluated.nix` | `flake:check`'s tests alone, by `nodes.nix`'s rules |
| `machine.nix` | where `machine` writes its kind, through nixpkgs |
| `keys.nix` | what may weaken a key (ADR 0143) |
| `nodes.nix` | no slice test or benchmark adds documentation, builds its system's image, names a server's disk by letter, card `ethN`; only two make true keys |
| `pieces.nix` | each piece of a test is listed; its steps, each name once: `scripts/test/test_slice.py` |

- A part's tests live beside it: `tests.nix` or `tests/`, `*-test.nix` with its `*-test/`, `*_test.go`,
  `test_*.py`.

## The levels

| Level | What it catches | Task | Where |
| --- | --- | --- | --- |
| static | a linter's or parser's refusal, a stale file | the root `task check` (`claude_docs/topics/ci/checks.md`) | the PC, CI |
| evaluation | an error, a failed assertion, a warning | `flake:check` | the PC, CI |
| unit | a rule of ours | `test:unit` | the PC, CI |
| virtual machine | what only a machine shows | `test:slice`, `test:host`, `test:iso` | CI only (ADR 0001): `claude_docs/topics/release.md` |

## Unit tests

- `scripts/test/unit` runs each tracked `test_*.py` but those marked `-check`, `test_refusals.py`,
  TOML's and those of `../tools/maps/`, builds `BUILDS`, longest first, nix-unit
  on pieces of `lib.tests` (ADR 0149), four parts at once (ADR 0114), Go tests
  shuffled.
- One that runs Git drops each `GIT_*` and sets `GIT_CONFIG_GLOBAL`,
  `GIT_CONFIG_SYSTEM` and `XDG_CONFIG_HOME`, or Git reads `~/.config/git/ignore`.
- `scripts/secrets/`'s types into its own terminal (ADR 0050).
- GitHub is false, on a socket; `unit` fetches the flake's inputs, then gives tests,
  not Nix's daemon, dead proxies.
- A Go test that runs a program it wrote is never parallel (`t.Setenv` or
  `//nolint:paralleltest`): another's fork holds it open (golang/go#22315). Unchecked.
- Four read a pinned source, TLP's, sbctl's, facter's, Linux's, never a module
  (the user decided, ADR 0017, 0107).
- A refusal: by message. No test of what NixOS does, nor of a setting word for word, unless an
  owner's decision breaks in silence (the user decided).
- Rejected: `lib.runTests`, no message; a saved layout; coverage.
- The machine: `tests/{host,server,cloud,person}.nix` and the test's report, not
  `hosts/` or `people/`.
- No `virtualisation` in the report is neither real, `none`, nor virtual, `kvm` (the user
  decided).
- `evaluate` returns the toplevel's `type`: assertions only.

## Tests in virtual machines

- Three jobs (the user decided): `test:slice`, in `vm-test/` of a slice or
  `installer/`; `test:host`, in `core/vm-test/`; `test:iso`, in
  `installer/vm-test/`.
- Each has `machines.nix` and `steps.py` (`claude_docs/code/modules.md`); one cut has `pieces`
  (ADR 0140).
- Outside Nix builds, which may lack `/dev/kvm`; a `globalTimeout` under the job's keeps
  the log; past nine tenths `slice --room` fails: cut waits.
- The driver reads the console by line, so a prompt shows late: wait for
  `Starting password query`.
- The kernel cuts a sentence in two: `test:host` and `test:iso` drop its lines. A slice's
  journald writes the same stamp (`test-instrumentation.nix`): only `hear` of `boot` and
  `asks` of `disks` read past them.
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
- Read too early? `expect`, `answers`, `sound-server`.
