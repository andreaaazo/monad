<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0020. The memory benchmark gives the shell of the test driver a timeout on the host until nixpkgs has one

- Status: Accepted
- Date: 2026-12-19
- Area: `modules/memory`
- Decided by: user

## Context

The NixOS test driver waits for the answer of each command with no timeout on the host:
`_next_newline_closed_block_from_shell` returns only on a newline or at end of file, and
the timeout of a command runs inside the machine (`_shell_command`,
`nixos/lib/test-driver/src/test_driver/machine/__init__.py:1205-1219` and `:1256-1276`,
the same at the pinned nixpkgs and at master `14ceea29e51d`, read on 2026-12-19). On run
50416518302 the kernel killed that shell, and the test waited 19 minutes for its global
timeout. Claude opened
[NixOS/nixpkgs#604564](https://github.com/NixOS/nixpkgs/issues/604564) at the request of
the user, who asked for a workaround noted in the root `README.md` beside the others, on
2026-12-19. The analysis:
`claude_docs/reports/incidents/2026-12-19-monados-red-on-main-memory-benchmark.md`.

## Drivers

1. A command whose shell is gone fails with its name, not after the global timeout
   (principle 11).
2. The supported way first, a workaround last, said and recorded (principle 8).
3. Essential only (principle 10).

The user chose the workaround: a constraint, not a driver.

## Options

| Option | 1. Fails with its name | 2. Supported | 3. Essential |
| --- | --- | --- | --- |
| Status quo, the issue upstream only | no: the global timeout, 20 minutes, says `timeout reached` | yes | yes |
| `globalTimeout` at 600 s | no: 10 minutes, with no name | yes, an option of the test | yes |
| A timeout on the socket of the shell, `machine.shell.settimeout`, in `measures.py` | yes: the read raises `TimeoutError: timed out`, and the trace names the line of the script, not the command (reproduced on a socket pair with the pinned driver) | no: `shell` is an attribute of `QemuMachine` (line 1109), not a documented interface | no: with ADR 0019 no run is known to kill the shell |
| `signal.alarm` around the work on each machine, in `measures.py` | yes, and its handler can name the machine (inferred, not tried) | yes, as to the driver: the `signal` module of Python, and the driver sets only `SIGTERM` (`driver.py:521`) | no, as the socket; and its handler raises wherever the main thread is when it fires, inside the driver too (inferred, not verified on the docs of Python) |
| The driver patched by an overlay | yes | no | no |

## Decision

- Chosen: the timeout on the socket of the shell, in `measures.py`, noted in the root
  `README.md` with the issue, and removed when a fix reaches the pinned nixpkgs.
- Why it wins: with `signal.alarm`, it alone wins on driver 1. It loses on drivers 2
  and 3. Driver 3 is the user's decision: principle 10 asks for nothing without a present
  use, and after ADR 0019 the 21 runs show no case of a killed shell. Driver 2 is lost
  to `signal.alarm`, accepted because the socket raises only in the read where the
  driver waits, while an alarm raises wherever it falls; `shell` is typed, so ty fails
  the build of the driver if nixpkgs renames it.
- Its value, 300 s, is above the longest command of the benchmark: at most 57.0 s in the
  126 runs of the program that ADR 0019 keeps, over the 21 runs of monadOS up to
  2026-12-19; 95.1 s on a run that it drops.
- Details: `claude_docs/code/modules/memory.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | 1 | run 50416518302 | the user had not asked for the workaround |
| `globalTimeout` at 600 s | 1 | it names no command | a hang of 10 minutes were enough |
| `signal.alarm` | 3, and where it raises | not tried: a handler that raises inside the code of the driver | it were tried, and the driver held no state across that raise |
| The driver patched | 2, 3 | a patch of nixpkgs to keep | the change were needed by every test |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A command longer than the timeout fails | 300 s, five times the longest command kept, 57.0 s | the job of the benchmark in monadOS |
| nixpkgs renames `shell` | ty fails the build of the driver, in CI: a script that reads `shell` of a `BaseMachine` gave `missing-attribute` (reproduced with the ty of the pinned nixpkgs) | the job of the benchmark after each update of nixpkgs |

## Confirmation

- None that fails when the code leaves it: after ADR 0019 no run kills the shell, so its
  removal changes no result. The note in the root `README.md` keeps it in sight.

## Critique

- `claude_docs/reports/reviews/2026-12-19-implementation-monados-red-on-main-memory-benchmark.md`,
  "Independent critique". The strongest objection: `signal.alarm` was left out of the
  options, and it wins on driver 2. Accepted, and written above with what it loses on;
  the choice stays.

## Consequences

- One attribute of the driver that is not a documented interface, to remove when the
  issue upstream is fixed.

## Revisit when

- NixOS/nixpkgs#604564 is closed by a fix that reaches the pinned nixpkgs.
