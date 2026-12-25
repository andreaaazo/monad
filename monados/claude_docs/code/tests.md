<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# tests

## Files

| File | What it holds |
| --- | --- |
| `default.nix` | what builds a machine from the example host, and the list of `tests.nix`, by hand |
| `host.nix`, `person.nix` | the example host, a workstation, and `alice`, who uses it |
| `slices.nix` | a slice that is off sets nothing outside `monad` |
| `changed.nix` | which slice tests a commit changes (`claude_docs/topics/ci/slices.md`) |
| `machine.nix` | where `machine` writes the kind of machine, read through nixpkgs |

- A part's tests live in its folder: `tests.nix`, `*-test.nix`, `*_test.go` or
  `test_*.py`.

## The levels

| Level | What it catches | Task | Where |
| --- | --- | --- | --- |
| static | what a linter or parser refuses, a generated file out of line | the root `task check` | the PC, CI |
| evaluation | an error, a failed assertion, a warning | `flake:check`, in `check` | the PC, CI |
| unit | a rule of ours | `test:unit` | the PC, CI |
| virtual machine | what only a whole machine shows | `test:slice`, `test:host`, `test:iso` | CI only (ADR 0001): after a merge, a changed slice before |

- The static checks: `../tools/checks` (`claude_docs/topics/ci/checks.md`), `docs:check`
  and `secrets:check`. `flake:check` evaluates every host, the ISO, the
  drivers of the tests, the benchmarks and the docs, with `abort-on-warn`
  (`claude_docs/code/flake-modules.md`).

## Unit tests

- `scripts/test/unit` runs the Python tests of the benchmarks, `scripts/history/`,
  `scripts/secrets/`, `scripts/release/` and `../scripts/ci/`, builds `installer` and
  `monad-disks`, their Go tests, `test-seal`, `test-secrets-key`, `test-ssh-key`,
  `test-users-password`, and nix-unit on `lib.tests`.
- The test of `scripts/secrets/` types into its own terminal, on a flake of two hosts and
  two people (ADR 0050).
- Those of `scripts/release/` and `../scripts/ci/` give `gh` a false GitHub.
- Two unit tests read a pinned source, TLP's and sbctl's, never a module (the user decided,
  ADR 0017).
- A refusal is tested by its message.
- A test covers a rule of ours, never what NixOS does, nor a setting word for word unless it
  is a decision of the owner that breaks in silence (the user decided).
- Rejected: `lib.runTests`, which checks no message; a saved layout, red at each intended
  change; coverage, which no tool measures for Nix.
- The machine comes from `tests/host.nix`, `tests/person.nix` and a report of the test, never
  `hosts/` or `people/`.
- With no `virtualisation` in the report the machine is neither: a real one gives `none`, a
  virtual one `kvm` (the user decided).
- `evaluate` returns the `type` of the toplevel: the assertions, not a missing setting; `card`, a card as `lspci -n` prints; `withoutThePerson`, settings with nobody.

## Tests in virtual machines

- Three jobs of monadOS (the user decided): `test:slice`, one slice, a job per test, in
  `modules/<slice>/vm-test/`; `test:host`, every host, in `core/vm-test/`;
  `test:iso`, the installation, in `installer/vm-test/`.
- Each has `machines.nix` and `steps.py`; a slice adds its line to `flake-modules/vm-tests.nix`, a host none;
  `test:iso` is in `flake-modules/installer.nix`.
- They run outside the Nix build, which may lack `/dev/kvm`, with a `globalTimeout` under
  the job's, to keep the log.
- The driver reads the serial console by line: a prompt with no newline shows only when
  another line ends it. Wait, with a timeout, for the line logged before it, for systemd
  `Starting password query on /dev/ttyS0`: input after it is kept.
- The driver sets `-e` and `pipefail`: a background loop ends at a failure, and
  `! a | grep b` passes whenever `a` fails.
- A shutdown soon after a first boot loses the `machine-id`: wait for
  `systemd-machine-id-commit.service`. A switch soon after the last session of a person fails:
  `linger` keeps theirs.
- After `mkfs`, `mount` names the type: udev learns it late (util-linux #4527).
- `test:host` starts the machine of `task run`, types the passphrase, logs in, checks:
  - no failed unit, `sudo` asks the password, `/etc` read-only, the firewall on, no TCP
    port beyond the loopback;
  - the person: the login, the keyboard layout, the fonts, Hyprland, kitty,
    PipeWire with a sound card, no failed unit;
  - the driver of AMD cards holds `abmlevel` at 0 (ADR 0016), with no new CI job
    (the user decided);
  - after a reboot: `/` and the home empty again, the persistent files kept, the same
    `machine-id`.
- A role other than workstation fails the steps of person and driver.
- It types in US layout: QEMU sends key positions.
- A VM has no Wi-Fi, Bluetooth or real card; QEMU cannot unplug its Q35's disks.

## Open points

- Only after the merge: what only a build sees, as a wrong time zone, by `test:host`,
  earlier not decided; a build tool the ISO lacks, by `test:iso` (the user decided).
