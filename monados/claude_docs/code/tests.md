<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# tests

## Files

| File | What it holds |
| --- | --- |
| `default.nix` | what builds a machine, or one per role; the list of `tests.nix`, by hand |
| `{host,server,cloud,person}.nix`, `laptop.nix` | each role, and `alice`; the report of a laptop |
| `slices.nix` | an off slice sets nothing outside `monad` |
| `changed.nix` | which slices and hosts a commit changes (`claude_docs/topics/ci/slices.md`) |
| `machine.nix` | where `machine` writes its kind, read through nixpkgs |
| `nodes.nix` | no test or benchmark adds documentation outputs, or builds an image of its system |

- A part's tests live in its folder: `tests.nix`, `*-test.nix`, `*_test.go` or
  `test_*.py`.

## The levels

| Level | What it catches | Task | Where |
| --- | --- | --- | --- |
| static | what a linter or parser refuses, a generated file out of line | the root `task check` | the PC, CI |
| evaluation | an error, a failed assertion, a warning | `flake:check`, in `check` | the PC, CI |
| unit | a rule of ours | `test:unit` | the PC, CI |
| virtual machine | what only a whole machine shows | `test:slice`, `test:host`, `test:iso` | CI only (ADR 0001): after a merge; a changed slice or host in CI too |

- Static: `claude_docs/topics/ci/checks.md`. `flake:check` aborts on a warning.

## Unit tests

- `scripts/test/unit` runs each tracked `test_*.py` but a report's, `test_refusals.py`,
  TOML's and those of `../tools/maps/`, builds what `BUILDS` lists, runs nix-unit
  on `lib.tests`, four parts at once (ADR 0114), Go tests shuffled.
- A test that runs Git drops each `GIT_*` and sets `GIT_CONFIG_GLOBAL`,
  `GIT_CONFIG_SYSTEM` and `XDG_CONFIG_HOME`, or Git reads `~/.config/git/ignore` (trial).
- That of `scripts/secrets/` types into its own terminal (ADR 0050).
- GitHub is false, on a socket; `unit` fetches the flake's inputs, then gives tests,
  not Nix's daemon, dead proxies.
- Four unit tests read a pinned source, TLP's, sbctl's, facter's, Linux's, never a module
  (the user decided, ADR 0017, 0107).
- A refusal is tested by message.
- A test covers a rule of ours, not what NixOS does, nor a setting word for word, unless a
  decision of the owner that breaks in silence (the user decided).
- Rejected: `lib.runTests`, which checks no message; a saved layout, red at each intended
  change; coverage, unmeasured for Nix.
- The machine comes from `tests/{host,server,cloud,person}.nix` and a report of the test, not
  `hosts/` or `people/`.
- With no `virtualisation` in the report the machine is neither real, `none`, nor virtual,
  `kvm` (the user decided).
- `evaluate` returns the `type` of the toplevel: assertions only; `card`, a card as `lspci -n` prints; `withoutThePerson`, settings with nobody.

## Tests in virtual machines

- Three jobs (the user decided): `test:slice`, a job per test, in
  `modules/<slice>/vm-test/`; `test:host`, every host, in `core/vm-test/`;
  `test:iso`, the installation, in `installer/vm-test/`.
- Each has `machines.nix` and `steps.py`; a slice adds its line to
  `flake-modules/vm-tests.nix`, a host none.
- They run outside the Nix build, which may lack `/dev/kvm`; a `globalTimeout` under the job's
  keeps the log.
- The driver reads the console by line: a prompt without newline shows late. Wait, with a
  timeout, for the line before it, for systemd `Starting password query on /dev/ttyS0`:
  later input stays.
- The driver sets `-e` and `pipefail`: a background loop ends at a failure;
  `! a | grep b` passes when `a` fails. A program left behind prints to `>&2`, or the
  step hangs. systemd refuses a sixth start in 10 seconds.
- A shutdown soon after a first boot loses the `machine-id`: wait for
  `systemd-machine-id-commit.service`. A switch soon after the last session of a person
  fails: `linger` keeps theirs.
- After `mkfs`, `mount` names the type: udev is late (util-linux #4527).
- `test:host` starts the machine of `task run`, gets in, checks:
  - no failed unit, `sudo` asks the password, `/etc` read-only, the firewall, no port but
    SSH's;
  - on a server: its services, size, what it leaves out, sets whole, start partitions mounted;
  - with the desktop: login, keyboard layout, fonts, Hyprland, kitty,
    PipeWire with a sound card, no failed unit;
  - the AMD driver holds `abmlevel` at 0 (ADR 0016), with no new CI job
    (the user decided);
  - after a reboot: the same, `/` and the home empty again, the persistent files and
    `machine-id` kept.
- It enters by the console, or SSH, and types the disk's passphrase, in US layout: QEMU sends
  key positions.
- A VM has no Wi-Fi, Bluetooth or real card, and cannot unplug its disks.

## Open points

- Only after the merge: a build tool the ISO lacks, by `test:iso` (the user decided).
- Read once, perhaps too early: `mdadm --re-add`, `expect`, `answers`, `sound-server`.
