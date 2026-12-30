<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of the frame of the scripts, 2026-12-30

- Skill: /progetta
- Commit read: `7b450f42`

## Summary

- Two files that a script sources (reads at its start): `scripts/pinned.bash` fetches a tool that `flake.lock` pins; `scripts/frame.bash` holds the start and the errors.
- 17 scripts go from 3,899 lines to 2,515, and 126 shared. Level: full.

## Goals

- G1: one place fetches a pinned tool, in three tries, and never builds it here.
- G2: an error says which script and why.
- G3: a script is read alone, or with the files it names, which ShellCheck follows.
- G4: fewer lines, no new language: the counts below.

The request:

- Of the 20 scripts, 17 are of monados, two of them copies. `history/check` and `release/choose` call no Nix, and repeat the start.
- ADR 0167 holds as a pattern, not as one file: its frame wants a folder to check, mise, a list of files. `Taskfile.yml` replaces no script.

## Non-goals

- The start of `bootstrap`, `lock`, `outdated` (ADR 0111); other modules.
- `scripts/bench/`, 63 lines (the user decided).
- What the daemon loses inside a build, and `api.github.com`: still open.

## Choices

Drivers, by weight: 1, one fetch (principles 9, 11); 2, a clear error (11); 3, read and run alone (1); 4, few lines (10).

### The shape

The 17 scripts, written each way:

| Option | 4, lines | 1 | 2 | 3 |
| --- | --- | --- | --- | --- |
| Status quo | 3,899 | 21 places | yes | yes |
| **Two sourced files** | 2,641 | yes | `file:line` | with 126 lines more |
| One program, one file | 2,554 | yes | the same | no |
| One program, a file for each command | 2,608 | yes | the same | no |
| Tasks for `docs`, `run`, `update`, `iso/build` | their 688 to about 60 (inferred) | needs a script | status 201 always (trial) | in YAML |
| `nix run`, each script a package | the frame stays | `--max-jobs 0` forbids its wrapper | yes | in Nix |

- It wins on 3, and loses 33 lines to the runner-up, the program in files: there ShellCheck knows no variable of the start (92 warnings, trial), and each path in the tasks and in CI moves.
- No task does what those four do: refuse an unknown input or host, find the ISO, tell a difference from a fault.

### Where the fetch lives

| Option | 1 | 3 | 4, lines |
| --- | --- | --- | --- |
| In `frame.bash` | not for `lock`, whose job fell | one file | 20 fewer |
| **`pinned.bash`, equal in both modules** | yes | two files | 40, twice |
| A program, `scripts/pinned` | yes | the error names it, not the script | about 60, twice |

- The rule of ADR 0111 compares one more name: a changed copy is red (trial). Each script sources it: ShellCheck does not follow it from `frame.bash` (trial).
- The caller names the flake: `secrets/` stores no file that Git does not track.
- With no `flake.lock` Nix would choose a version: it stops first, with 78.

### What enters the frame

- The start, `die`, `usage_error`; two steps to call, `take_no_argument` and `use_work_dir`. `parse_arguments` has 15 texts, and stays out.
- The rule: past the start, one text in three scripts, never run unasked.

## Conflicts

Read alone against one place: `run` goes from 168 lines to 93, and 126 to read once. One place wins.

## Pre-mortem

1. The frame became a `utils`: hence its rule.
2. A fault stopped scripts that no unit test ran: hence increment 1, green on old and new.
3. A tool left the cache: a limit below.

## Doors and blast radius

All two-way. No system is reached; at worst CI or the release stops, and Alert says so.

- `../scripts/ci/alert` lists what runs the tests: the two files join it.
- A site that never connects costs 15 s a try, as in every red log; one that answers with errors, 3 s in all.

Two limits, accepted:

- A site that connects, then is silent, holds each try 300 s: the third meets the limit of the job. One is red today too, and no red job showed it. `stalled-download-timeout` is for a trusted user: in CI (its installer), not on the PC (trial).
- A tool missing from the cache is red, never built: its build failed after 1,600 lines. The pull request that moves the lock shows it; all eight are there today.

## Surface

None.

## Data and code

None.

## Tests

All in `test:unit`.

- `test_calls.py`: seven scripts whole, a false Nix and a false machine. The same behaviour: 14 faults, 14 red.
- `test_pinned.py`: an answer at the first, the third, no try; no lock, no Nix. G1: ten faults, ten red.
- `test_nix.py`: a second place that names `nixpkgs#`. G1.
- `test_frame.py`: five failures; each script takes the frame, `--help`, a wrong option. G2: 16 faults, ten red; two change nothing, and increment 3 closes `CDPATH`, `HUP`, `INT`, a status.
- Those of `release/` and `secrets/`: green in the copy.

## Plan

1. `test(monados): run seven scripts whole with a false nix`, 170 lines: `test_calls.py`; `slices.md`.
2. `feat(monados): ask each pinned tool three times`, 740: `pinned.bash`, `lock`, `outdated`, twice; 15 scripts, `nix/lint`; `test_pinned.py`, `test_nix.py`; the seven tests that copy scripts, with `../scripts/ci/test_last_tested.py`; `modules.tmpl`, `test_docs.py`; `alert`, `test_alert.py`; `flake.md`.
3. `refactor(monados): give seven scripts one frame`, 770: `frame.bash`, `test_frame.py`; `docs`, `run`, `update`, `iso/build`, `history/*`, `measure`; two tests; `alert`, `test_alert.py`; `scripts.md`.
4. `refactor(monados): give the tests the same frame`, 550: `flake/check`, `test/*`; four tests.
5. `refactor(monados): give the release and the secrets that frame`, 320: `release/*`, `secrets/*`; two tests.

Each is green alone, and none touches `../.github/workflows/`; a revert goes in reverse order. The second alone cures the red jobs.

## Rollout

- With the push. Tasks, arguments and statuses stay; `line N` becomes `file:N`; `sh docs` stops on an error of Bash (ADR 0167).
- After 5, the next monadOS Release is green: it runs `release/`.
- Back, `git revert`: a script stops with 70 in a shared file.

## To decide

Each recommended, and answered yes by the session `manager-sessioni-claude`, for the user, 2026-12-30:

1. Two sourced files, not one program.
2. `pinned.bash` in both modules, one more name in the rule of ADR 0111.
3. `lock` and `outdated` keep their start: the frame would save 75 lines in each of four files.

## Independent design

`Plan`, on its own, made the same three. From it: `use_work_dir`, the names, the rule of the frame. It left out `take_no_argument`, which five scripts call: it stays.

## Independent critique

- Level: full, because it touches the release and the secrets.
- Critic: `.claude/agents/critic.md`, two, each with one half of the checklist.
- Count: 12 findings: 12 accepted, 0 rejected, 0 to decide; 2 withdrawn after the rebuttal, the blocking ones. Cost: 329736 tokens, 24 minutes.
- Plan: no option that was missing; it changed `cleanup` into `use_work_dir`.
- A1, blocking: `../scripts/ci/test_last_tested.py` copies `test/changed`, and was not in the plan. Accepted: increments 2 and 4; red without, green with it.
- A2, important: a fault of `test/host` or `test/iso` showed first on `main`. Accepted: increment 1.
- A3, important: a program with a file for each command was not compared. Accepted: written and counted.
- B1, blocking: a slice by hand, where long tests run in CI alone. Accepted: out of the plan; increment 1 in its place.
- B2, important: "45 s in CI" is false for a site that connects and is silent. Accepted: 300 s a try.
- B3, important: five scripts could break with every unit test green. Accepted: increment 1, red on each of those faults.
- B4, important: the rule of `test_nix.py` was untried, and false for `secrets/sync`. Accepted: written in the copy, red on a second fetch.
- B5, important: `test_frame.py` lost a script that lost its frame. Accepted: it lists the few that take none.
- B6, important: a site that answers with errors spends the tries in 3 s. Accepted: said, as today; no red job showed it.

## Sources

- The scripts, their tests and the CI at `7b450f42`; ADRs 0050, 0106, 0111, 0159, 0167.
- Trials, 2026-12-30: Nix 2.34.3, 2.35.6, 2.36.1, ShellCheck 0.12.0, go-task 3.55.0; `test:slice -- power`, on the PC, green.
- Not verified: a silent site in CI.
