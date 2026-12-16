<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# tests: the testing pyramid

`tests/` holds what the unit tests share: the example host, the functions that
build a machine from it, and the tests of no single slice. The tests of a slice,
of the contract, of the roles, of the ISO, of the installer or of the benchmarks are in
its own `tests.nix`.

1. Static: deadnix, statix, the parser. Done.
2. Unit: `task test:unit` of monados, inside the one of the root and so in the
   Test job of CI. `scripts/test/unit` runs nix-unit, from the pinned nixpkgs,
   on the `lib.tests` output of the flake. It takes less than 30 seconds. Done.
   - A test covers a rule of ours that can break: what a type or an
     assertion refuses, or a value derived from the data of a host. Never
     what NixOS does, nor a setting repeated word for word, nor what a type of
     nixpkgs refuses by itself, such as a value that is not in an `enum`.
   - A refusal is tested by its message (`expectedError.msg`, a regular
     expression), so a test never passes on another error.
   - The machine is built from `tests/host.nix`, never from a folder of
     `hosts/`, whose data belong to a real machine. Each test changes only
     what it is about. `test:host` is the exception: the real machines are what it
     tests.
   - A new test must fail when its rule is removed: check it once.
   - nix-unit has no `--no-update-lock-file`, and needs none: with `--flake`
     it refuses a stale lock and never writes it.
   - The history of the benchmarks is in Python, so its tests are too:
     `benchmarks/test_history.py`, which `scripts/test/unit` runs first, with
     the Python of the pinned nixpkgs.
   - The installer is in Go, with its tests next to its code.
     `scripts/test/unit` builds the package of the ISO, whose build runs them.
3. Evaluation: `task flake:check` of monados, inside `task check` and so in the
   Checks job of CI. `scripts/flake/check` runs `nix flake check
   --no-build` with `abort-on-warn`, so every host and the ISO evaluate
   whole, and a failed assertion or a warning of NixOS fails. It takes less
   than 20 seconds. What only a build sees (`system.checks`, such as the time
   zone) is not covered. Done.
4. Build. Planned.
5. VM tests, in three kinds, each in a job of its own of the monadOS workflow (the
   user decided). All three have passed in CI.

   | Task | What it tests | Where it is |
   | --- | --- | --- |
   | `test:slice` | one slice: today disks and persistence | `modules/<slice>/vm-test/` |
   | `test:host` | every host of `hosts/`, whole | `core/vm-test/` |
   | `test:iso` | the installation from the ISO | `installer/vm-test/` |

   - They are for what only a whole machine shows: what reaches the hardware, what
     survives a reboot, how the slices work together. What an evaluation can see
     stays a unit test, and what one slice shows alone stays in `test:slice`.
   - The layout is the one of the benchmarks (see `claude_docs/code/benchmarks.md`): `vm-test/machines.nix`
     has the machines and `vm-test/steps.py` the steps. The test of a slice adds its
     line to `flake-modules/vm-tests.nix`; a new host is tested without a change.
   - The scripts build the tests and run them outside the Nix build: the
     builders of Nix may lack the access to `/dev/kvm`, as on the PC monados is
     developed on. They print the log of a machine only when its test fails.
   - `test:host` starts the machine of `task run`, without a window. It types the
     passphrase, logs in, and checks:
     - the system: no failed unit, `sudo` asks for the password, `/etc` is read-only,
       the firewall is on, and no TCP port is open to the network;
     - the person: the login on the screen, the layout of the keyboard, Hyprland with
       a monitor, PipeWire with a sound card;
     - after a reboot: `/` and the home are empty, what is persistent is there, and
       the machine has the same `machine-id`.
   - `test:host` does all of its checks and then names every one that failed: a start
     takes minutes, so stopping at the first would cost a run for each fault.
   - `test:host` types with the US layout: QEMU sends the position of a key, not its
     letter. So it first compares the layout of the console with the one of the host.
   - A virtual machine has no Wi-Fi, no Bluetooth and no real graphics card: those
     are seen only on the real one.
