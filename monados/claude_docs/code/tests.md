<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# tests

`tests/` holds what the unit tests share; this doc holds the levels of the tests of the
whole project, the task that runs each, and where it runs (principle 4).

## Files

| File | What it holds |
| --- | --- |
| `default.nix` | the functions that build a machine from the example host, and the list of every `tests.nix`, by hand |
| `host.nix` | the example host, a workstation |
| `slices.nix` | the test of no single slice: a slice that is off sets nothing outside `monad` |

- The tests of a slice live in the slice (principle 4): `modules/<slice>/tests.nix`, and
  so for the contract, the roles, `core/`, the ISO, the program of the installer and the
  benchmarks, each in its own `tests.nix`. The tests of the Go code sit next to it, in
  `*_test.go`, and those of the Python of a benchmark too, in `test_*.py`.

## The levels

| Level | What it catches | Task | Time | Where |
| --- | --- | --- | --- | --- |
| static | what a linter or a parser refuses, and a generated file out of line | the root `task check` | a couple of minutes | the PC, CI |
| evaluation | an error, a failed assertion or a warning of any host, of the ISO or of a package | `flake:check`, in `check` | 22 s | the PC, CI |
| unit | a rule of ours: what a type or an assertion refuses, a value derived from the data | `test:unit` | 29 s | the PC, CI |
| virtual machine | what only a whole machine shows | `test:slice`, `test:host`, `test:iso` | 4, 6 and 27 minutes | CI only |

- The times of `flake:check` and `test:unit` were measured on the machine of the user on
  2026-12-18; those of the virtual machines are the jobs of monadOS run 50012205562 of
  2026-12-17, read with `gh`, the ISO with `release:build`.
- The fast checks and the unit tests run on the machine of the user; the tests in
  virtual machines, and the benchmarks, only in CI, after each merge (`CLAUDE.md`, ADR
  0001; `claude_docs/topics/release.md`).
- There is no level that builds: no task builds a host before the merge (see "Open
  points"). `test:host` builds every host whole, and `test:iso` the ISO.
- The benchmarks are no level: they measure, and fail only when a setting lost its
  effect (`claude_docs/code/benchmarks.md`).

## Static and evaluation

- The static checks of every file are those of `../tools/checks`, run by the root
  `task check`: deadnix, statix and the parser of the pinned Nix for Nix, shellcheck and
  shfmt for Bash, Ruff for Python, golangci-lint for Go, and the rest
  (`claude_docs/topics/ci/checks.md`). With them, `docs:check` keeps `docs/options.md` in
  line (`claude_docs/code/docs.md`).
- `scripts/flake/check` runs `nix flake check --no-build` with `abort-on-warn`, through
  `git+file:` and an empty store (`claude_docs/code/flake.md`): every host evaluates
  whole, through its check output (`claude_docs/code/flake-modules.md`), and so do the
  ISO, the drivers of the tests and the benchmarks, and the docs. A failed assertion or a
  warning of NixOS fails it.
- What only a build sees, as `system.checks` and so the time zone
  (`claude_docs/code/core.md`), is not covered there.

## Unit tests

- `scripts/test/unit` runs four suites: the 20 tests of the history of the benchmarks,
  then the 8 of the kernel log of the memory benchmark (`modules/memory/benchmark/`), with
  the Python of the pinned nixpkgs; through `git+file:`, the Go tests, by building the
  package `installer`, whose build runs them (`doCheck` is on by default, line 308 of
  `pkgs/build-support/go/module.nix`), and nix-unit, of the pinned nixpkgs, on the output
  `lib.tests` of the flake, 99 tests on 2026-12-19.
- nix-unit, and each refusal tested by its message (`expectedError.msg`, a regular
  expression), so a test never passes on another error. A new test must fail when its
  rule is removed: check it once. Rejected: `lib.runTests`, which cannot check the
  message of an error; comparing the whole layout with a saved copy, which fails at
  every intended change; a coverage percentage, since no tool measures it for Nix
  (`addCoverage` of nix-unit only checks that a group of tests has the name of what it
  covers) and evaluating one host already reads almost every line.
- A test covers a rule of ours that can break: what a type or an assertion refuses, or a
  value derived from the data of a host. Never what NixOS does, a setting repeated word
  for word, or what a type of nixpkgs refuses by itself, as a value outside an `enum`.
- The machine is built from `tests/host.nix` and a report made in the test (a CPU with
  AES, 1 GiB of RAM, an AMD graphics card), never from a folder of `hosts/`, whose data
  belong to a real machine. Each test changes only what it is about: the settings of the
  workstation, the hardware, or a module of its own.
- `evaluate` returns the `type` of the toplevel, which checks the assertions and not the
  warnings (`claude_docs/code/flake-modules.md`): a warning is caught by `flake:check`.

## Tests in virtual machines

- Three kinds, each in a job of its own of monadOS (the user decided):

  | Task | What it tests | Where it is |
  | --- | --- | --- |
  | `test:slice` | one slice: today disks, persistence and power | `modules/<slice>/vm-test/` |
  | `test:host` | every host of `hosts/`, whole | `core/vm-test/` |
  | `test:iso` | the installation from the ISO (`claude_docs/code/installer.md`) | `installer/vm-test/` |

- They are for what only a whole machine shows: what reaches the hardware, what survives
  a reboot, how the slices work together. What an evaluation can see stays a unit test,
  and what one slice shows alone stays in `test:slice`.
- The layout is the one of the benchmarks: `vm-test/machines.nix` has the machines and
  `vm-test/steps.py` the steps. The test of a slice adds its line to
  `flake-modules/vm-tests.nix`; a new host is tested with no change.
- The scripts build the drivers and run them outside the Nix build: the builders of Nix
  may lack the access to `/dev/kvm`, as on the PC monados is developed on. They stop when
  `/dev/kvm` is missing, and print the log of a machine only when its test fails.
- `test:host` starts the machine of `task run` without a window, types the passphrase,
  logs in, and checks:
  - the system: it is running with no failed unit, `sudo` asks for the password, `/etc`
    is read-only, the firewall is on, and no TCP port listens beyond the loopback;
  - the person: the login on the screen, the layout of the keyboard, Hyprland with a
    monitor, PipeWire and WirePlumber with a sound card, no failed unit of the person;
  - after a reboot: `/` and the home are empty again, what is persistent is still there,
    and the machine has the same `machine-id`.
- It does all of its checks and then names every one that failed: a start takes
  minutes, so stopping at the first would cost a run for each fault.
- It types with the US layout, since QEMU sends the position of a key, not its letter:
  so it first compares the layout of the console with the one of the host. It needs a
  hard limit of 524288 open files to install a host.
- A virtual machine has no Wi-Fi, no Bluetooth and no real graphics card: those are seen
  only on a real one.

## Open points

- What only a build sees, as a time zone that does not exist, is caught first by
  `test:host`, after the merge: no task builds the hosts before it. Whether a level that
  builds every host on a pull request is worth its time in CI is not decided.
