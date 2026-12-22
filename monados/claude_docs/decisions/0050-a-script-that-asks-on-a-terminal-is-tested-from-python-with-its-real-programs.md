<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0050. A script that asks on a terminal is tested from Python, with its real programs

- Status: Accepted
- Date: 2026-12-22
- Area: `scripts`
- Decided by: Claude, approved by user

## Context

`scripts/secrets/owner` makes the key of the owner and `scripts/secrets/sync` changes who
reads each secret: a fault loses a key, and no revert brings it back. Both take the
passphrase from `/dev/tty`, through age, and no script of monados had a test. The design:
`claude_docs/reports/designs/2026-12-20-secrets-with-sops-nix-4.md`.

## Drivers

1. Verifiable, principle 4: each fault is seen before the merge, on the programs the
   script runs.
2. Minimal, principle 10: no new tool.
3. Consistency, principle 13: the unit tests already run Python.

## Options

| Option | Verifiable | Minimal | Consistency |
| --- | --- | --- | --- |
| Status quo, no test | the owner finds the fault with their only key | nothing | as the other scripts |
| Python's `unittest` with `pty.fork()`, beside the script | a terminal of its own, the pinned sops, age and Git (run) | the standard library | the Python tests of the benchmarks |
| A Nix build, as `test-secrets-key` | the script calls Nix, which a build does not have (inferred) | nothing new | the tests of two scripts |
| bats with expect | a terminal | two tools to pin | a new language |

## Decision

- Chosen: Python, in `test_<area>.py` beside the script, run by `scripts/test/unit`. It
  copies the scripts and their Nix files into a scratch repo, whose hosts are data, so
  nothing of NixOS is evaluated, and types the answers when a prompt shows.
- A pinned `strace` shows in which order the files reach the disk, and makes a disk fail.
- For a script that asks on a terminal, or that writes what no revert brings back. The
  others stay without one, since the tasks of CI run them.
- Why it wins: only it runs the whole script on its real programs with nothing to pin.
- Details: `claude_docs/code/tests.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | Verifiable | `age --output` overwrites a key already there (age 1.4.0, `cmd/age/age.go`) | the script wrote nothing kept |
| A Nix build | Verifiable | it would test the script with a false `nix` | the script took its programs as arguments |
| bats with expect | Minimal | two more pins and updates | many scripts asked on a terminal |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A prompt changes with an update of age, and the test hangs | a limit of two minutes for each run | the test fails with what the script said |
| The scratch repo hides a fault of the real hosts | `testPlansTheValuesOfAMachine` reads an evaluated machine | nix-unit |

## Confirmation

- `scripts/secrets/test_secrets.py`, in the job Test of CI.

## Critique

- `claude_docs/reports/reviews/2026-12-22-changes-5.md`: a `sync` that keeps the
  old data key passed every test (important); a test now sees it.

## Consequences

- The unit tests take 35 seconds more on the PC.
- Ruff lets these tests start programs (`S404`, `S603`, `S606`).

## Revisit when

- A third script needs such a test: the terminal and the scratch repo then move to a file
  they share.
