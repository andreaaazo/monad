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
| `evaluated.nix` | what `nix-eval-jobs` evaluates, by `nodes.nix`'s rules |
| `machine.nix` | where `machine` writes its kind, read through nixpkgs |
| `keys.nix` | what may weaken a key (ADR 0143) |
| `nodes.nix` | no slice test or benchmark adds documentation, builds its system's image, names a server's disk by letter, card `ethN`; only two make true keys |
| `pieces.nix` | each piece of a test is in the list; its steps: `scripts/test/test_slice.py` |

- A part's tests live in its folder: `tests.nix`, `*-test.nix`, `*_test.go` or
  `test_*.py`.

## The levels

| Level | What it catches | Task | Where |
| --- | --- | --- | --- |
| static | a linter's or parser's refusal, a stale generated file | the root `task check` (`claude_docs/topics/ci/checks.md`) | the PC, CI |
| evaluation | an error, a failed assertion, a warning | `flake:check` | the PC, CI |
| unit | a rule of ours | `test:unit` | the PC, CI |
| virtual machine | what only a machine shows | `test:slice`, `test:host`, `test:iso` | CI only (ADR 0001): all in monadOS, those changed in CI |

## Unit tests

- `scripts/test/unit` runs each tracked `test_*.py` but a report's, `test_refusals.py`,
  TOML's and those of `../tools/maps/`, builds `BUILDS`, longest first, runs nix-unit
  on pieces of `lib.tests` within a limit (ADR 0149), four parts at once (ADR 0114), Go tests
  shuffled.
- A test that runs Git drops each `GIT_*` and sets `GIT_CONFIG_GLOBAL`,
  `GIT_CONFIG_SYSTEM` and `XDG_CONFIG_HOME`, or Git reads `~/.config/git/ignore` (trial).
- `scripts/secrets/`'s types into its own terminal (ADR 0050).
- GitHub is false, on a socket; `unit` fetches the flake's inputs, then gives tests,
  not Nix's daemon, dead proxies.
- Four read a pinned source, TLP's, sbctl's, facter's, Linux's, never a module
  (the user decided, ADR 0017, 0107).
- A refusal: by message. A test covers a rule of ours, not what NixOS does, nor a setting word for word, unless an
  owner's decision that breaks in silence (the user decided).
- Rejected: `lib.runTests`, no message; a saved layout, often red; coverage, unmeasured.
- The machine comes from `tests/{host,server,cloud,person}.nix` and the test's report, not
  `hosts/` or `people/`.
- With no `virtualisation` in the report the machine is neither real, `none`, nor virtual,
  `kvm` (the user decided).
- `evaluate` returns the toplevel's `type`: assertions only.

## Tests in virtual machines

- Three jobs (the user decided): `test:slice`, a job per test, in `vm-test/` of a slice or
  of `installer/`; `test:host`, every host, in `core/vm-test/`; `test:iso`, in
  `installer/vm-test/`.
- Each has `machines.nix` and `steps.py`; a slice adds its line to
  `flake-modules/vm-tests.nix`, naming its `pieces` if cut (ADR 0140).
- They run outside the Nix build, which may lack `/dev/kvm`; a `globalTimeout` under the job's
  keeps the log.
- The driver reads the console by line: a prompt without newline shows late. Wait, with a
  timeout, for the line before it, for systemd `Starting password query on /dev/ttyS0`:
  later input stays.
- The driver sets `-e` and `pipefail`: a background loop ends at a failure;
  `! a | grep b` passes when `a` fails. A program left behind prints to `>&2`, or the
  step hangs. systemd refuses a sixth start in 10 seconds.
- A shutdown soon after a first boot loses the `machine-id`: wait for
  `systemd-machine-id-commit.service`. A switch soon after a person's last session
  fails: `linger` keeps theirs.
- After `mkfs`, `mount` names the type: udev is late (util-linux #4527).
- `test:host` starts the machine of `task run`, gets in, checks:
  - no failed unit, `sudo` asks the password, `/etc` read-only, the firewall, no port but
    SSH's;
  - on a server: its services, size, what it leaves out, sets whole, start partitions mounted;
  - with the desktop: login, keyboard, fonts, Hyprland, kitty, PipeWire
    with a sound card;
  - the AMD driver holds `abmlevel` at 0 (ADR 0016), with no new CI job
    (the user decided);
  - after a reboot: the same, `/` and the home empty, the persistent files and
    `machine-id` kept.
- By console or SSH; the disk's passphrase in US layout: QEMU sends key positions.
- A VM has no Wi-Fi, Bluetooth or real card, nor unplugs its disks.

## Open points

- Only after the merge: a build tool the ISO lacks, by `test:iso` (the user decided).
- Perhaps read too early: `expect`, `answers`, `sound-server`.
