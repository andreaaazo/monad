<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# tests

What the unit tests share, the levels of the tests and where each runs.

## Files

| File | What it holds |
| --- | --- |
| `default.nix` | the functions that build a machine from the example host, and the list of every `tests.nix`, by hand |
| `host.nix` | the example host, a workstation |
| `slices.nix` | the test of no single slice: a slice that is off sets nothing outside `monad` |
| `changed.nix` | which slice tests a commit changes (`claude_docs/topics/ci/slices.md`) |
| `machine.nix` | the test of `machine`: where it writes the kind of machine, read through nixpkgs |

- A part's tests live in its folder: `tests.nix`, `*-test.nix`, `*_test.go` or
  `test_*.py`.

## The levels

| Level | What it catches | Task | Where |
| --- | --- | --- | --- |
| static | what a linter or a parser refuses, a generated file out of line | the root `task check` | the PC, CI |
| evaluation | an error, a failed assertion or a warning of a host, the ISO or a package | `flake:check`, in `check` | the PC, CI |
| unit | a rule of ours | `test:unit` | the PC, CI |
| virtual machine | what only a whole machine shows | `test:slice`, `test:host`, `test:iso` | CI only (ADR 0001): after each merge, a changed slice before |

- The static checks: `../tools/checks` (`claude_docs/topics/ci/checks.md`), `docs:check`
  and `secrets:check`. `flake:check` evaluates every host, the ISO, the
  drivers of the tests, the benchmarks and the docs, with `abort-on-warn`
  (`claude_docs/code/flake-modules.md`).

## Unit tests

- `scripts/test/unit` runs the Python tests of the benchmarks, of `scripts/secrets/` and
  of `scripts/release/`, builds `installer` and `monad-disks`, with their Go tests,
  `test-seal` and `test-secrets-key`, and runs nix-unit on `lib.tests`.
- The test of `scripts/secrets/` types into a terminal of its own, on a small flake with
  two hosts that are data (ADR 0050).
- The one of `scripts/release/` gives the pinned `gh` a false GitHub, on a Unix socket.
- Two unit tests read a pinned source, TLP's and sbctl's; never a module (the user decided,
  ADR 0017).
- A refusal is tested by its message; a new test is seen once to fail without its rule.
- A test covers a rule of ours, never what NixOS does, nor a setting word for word unless it
  is a decision of the owner that breaks in silence (the user decided).
- Rejected: `lib.runTests`, which cannot check an error's message; a saved layout, red at
  each intended change; a coverage percentage, which no tool measures for Nix.
- The machine is built from `tests/host.nix` and a report made in the test, never from
  `hosts/`; each test changes only what it is about.
- With no `virtualisation` from a test, nixpkgs takes the machine for neither real nor
  virtual: a real one gives `none`, a virtual one `kvm`, in the report (the user decided).
- `evaluate` returns the `type` of the toplevel, so it checks only the assertions; `card`, a
  card of the report, as `lspci -n` prints; `withoutThePerson`, settings with nobody.

## Tests in virtual machines

- Three, each a job of monadOS (the user decided): `test:slice`, one slice, a job per
  test, in `modules/<slice>/vm-test/`; `test:host`, every host whole, in
  `core/vm-test/`; `test:iso`, the installation from the ISO, in `installer/vm-test/`.
- What one slice shows alone stays in `test:slice`. Each has `machines.nix` and
  `steps.py`; a slice adds its line to `flake-modules/vm-tests.nix`, a host none;
  `test:iso` is in `flake-modules/installer.nix`.
- The scripts run them outside the Nix build, which may lack `/dev/kvm`. Each sets a
  `globalTimeout` under its job's: a hung test fails with its log.
- `test:host` starts the machine of `task run`, types the passphrase, logs in, and checks:
  - the system: no failed unit, `sudo` asks the password, `/etc` read-only, the firewall
    on, no TCP port beyond the loopback;
  - the person: the login, the keyboard layout, the fonts, Hyprland, kitty,
    PipeWire with a sound card, no failed unit;
  - the driver of AMD cards holds `abmlevel` at 0 (ADR 0016), checked here, with no
    new job of CI (the user decided);
  - after a reboot: `/` and the home empty again, the persistent files kept, the same
    `machine-id`.
- It assumes a workstation: another role fails the steps of the person and of the
  driver.
- It types with the US layout, as QEMU sends key positions.
- A VM has no Wi-Fi, Bluetooth or real card; QEMU cannot unplug the disks of its Q35.

## Open points

- Only after the merge: what only a build sees, as a wrong time zone, by `test:host`,
  earlier not decided; a build tool the ISO lacks, by `test:iso` (the user decided).
