<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0174. The scripts share one fetch of a pinned tool and one frame

- Status: Accepted
- Date: 2026-12-30
- Area: `scripts`
- Decided by: the session `manager-sessioni-claude`, which the user delegated

## Context

- 17 scripts, 3,899 lines, repeat one start; 20, three of them in `../tools/checks/`, one fetch of
  the tools of `flake.lock`.
- One setting changed all 20. A silent site felled three jobs there; one runs `lock`.
- ADR 0111 holds `lock` and `outdated` equal in the modules; this one adds a name to its rule.
- `claude_docs/reports/designs/2026-12-30-the-frame-of-the-scripts.md`.

## Drivers

1. One fetch, that tries again: principles 9 and 11.
2. A clear error, principle 11: the script and the reason.
3. Modular: a script is read and run alone, or with the files it names.
4. Minimal, principle 10.

## Options

| Option | 1 | 2 | 3 | 4, lines |
| --- | --- | --- | --- | --- |
| Status quo | 21 places, one try | yes | yes | 3,899 |
| Two sourced files | one text, in two modules | the script, `file:line` | 126 lines more to read | 2,641 |
| One program, a file for each command | one | the same | no | 2,608 |
| Tasks, for four scripts | needs a script | status 201 always (trial) | in YAML | 630 fewer (inferred) |
| `nix run`, each script a package | builds a wrapper here | yes | in Nix | the frame stays |

## Decision

- Chosen: two files that a script sources. `pinned.bash`: `use_pinned`, three tries with
  `--max-jobs 0`. `frame.bash`: the start, the errors, and steps to call.
- `pinned.bash` is in both modules, equal byte for byte: `lock` and `outdated` stay copies.
- A step enters the frame when three scripts have it in one text. Only the start runs unasked.
- It wins on 3. It ties with the program on 1 and 2, and loses 33 lines to it.
- A two-way door: a revert undoes it.

## Rejected

- Status quo: 1 and 4; three jobs fell.
- One program: 3; no command runs or passes ShellCheck alone (trial). It would win if no script ran
  by path.
- Tasks: 1 and 2.
- `nix run`: 1, as `--max-jobs 0` builds nothing. It would win with a cache of its own.
- The fetch inside the frame: 1, as `lock` could not call it. It would win without ADR 0111.
- The fetch as a program: 2, as the error names it alone.

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A fault in it stops every script | each is started; seven run whole with a false Nix | `test_frame.py`, `test_calls.py` |
| The two copies part | a rule compares them | `../tools/maps/scripts/test_docs.py` |
| A tool leaves the cache: red, accepted | seen on the change of the lock, before the merge | today all eight are there |
| A silent site holds a try 300 s: accepted | the limit of the job; today it is no shorter | none: no red job showed it |

## Confirmation

- `test_pinned.py`, `test_frame.py`, and `test_nix.py`: `pinned.bash` alone names `nixpkgs#`.

## Critique

- Two critics, 12 findings, all accepted. The strongest: no unit test ran some scripts whole; the
  first increment is that test.

## Revisit when

- Nix tries a timeout again by itself: the tries go.
