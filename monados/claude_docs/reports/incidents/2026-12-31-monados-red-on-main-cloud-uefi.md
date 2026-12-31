<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Incident monadOS red on main, cloud-uefi, 2026-12-31

- Skill: /sre-indaga
- Commit: `ff600075`, red; read on `aeaff519`, the same steps.
- Severity: SEV 2: `monadOS Gate` red on `main`, which holds the release; no system was hurt.

## Summary

- `cloud-uefi` found two ends of the installer, which had ended once, as it must.
- The test knew where a run begins by the line it typed. Bash had redrawn it with a space, so the test read from the run
  before. A step could also pass so.
- Cure: the shell prints where a run begins, and the steps wait for it.

## Impact

`ff600075` cannot be released; its `update-cloud` was red too, cured by `65828c35`. Chance can stop any release.

## Way back

None needed: `cloud-uefi` is green on the same commit in CI (run 52858215053), and on the five others looked at.

## Timeline

UTC, from git, `gh` and the log of job 163637858151.

- 2026-12-30 23:12:41: the job starts; at 127 s the line comes back broken.
- 23:18:27: `found ['0', '1'], not ['1']`.
- 2026-12-31 00:04:53: `monadOS Gate` is red.

## Root cause

1. `stops` read each end since the last typed `echo "installer ended: $?"`, so the 0 of `cloud reach` too
   (replayed on the red log).
2. The log holds `"installer ended: $ ?"` (verified, line 8323): `$` is the 80th character, after 27 of the prompt.
3. With the 80th column full and no next letter yet, readline writes a space to move down, then a return and the letter
   (`putc (' ')`, `display.c`, 8.3). The driver drops the return.
4. Root: the steps read back a typed line, which the terminal redraws.

- Trigger: the letter after `$` came late. On the pinned bash, of a pause at each of 26 places this one alone breaks the
  text, as in the log; at 200 columns, none.
- Reach: `cloud-uefi` and `cloud-bios`. On the ISO the text ends by column 71; no other `vm-test` looks for a typed
  line.
- A false green: on the red log, `follow` took the 0 of `cloud reach` for the end of `cloud install`.
- The skill: `/implementa`, a row in "Escapes".

## Detection

`monadOS Gate`. The unit tests gave the steps whole lines.

## Fix

Drivers, by weight: 1, no typed line decides (Deterministic); 2, all that is refused today still is; 3, Minimal.

| Option | 1 | 2 | 3 |
| --- | --- | --- | --- |
| As it is | no | – | yes |
| **A the shell prints where a run begins** | yes (trial) | yes (trial) | 40 lines |
| B a wide terminal, `stty` | until a longer line | yes | one line |
| C a pattern that allows the space | for this redraw alone | yes | 2 lines |
| D the length of the log before typing | yes | yes | a value through each step |
| E `stops` reads the last end alone | yes | no: two ends pass | one line |

- **A** loses to B and C on 3.
- B, the runner-up, leaves the steps alone; a longer line brings the fault back unseen. It wins if a typed line
  must be read.
- Searched: the pinned driver marks no typed command.
- Replayed on the red log, with the line now printed added: green.
- Risk: that line lost: `launch` is red (test). Two-way.

Actions, one commit:

1. `installer/vm-test/`: `launch` and `read_run` of `steps.py`, used by `cloud.py`, `server.py` and `workstation.py`.
2. `installer/vm-test/answers.py`: the test below.
3. `claude_docs/code/tests/vm.md`: the rule.

Decided by the manager session, for the user: no line in `/implementa`; proposed, "A step of a test reads what a program
prints, never the line that was typed: a shell redraws it."

## Regression test

`test-installer-answers`, of the unit tests: two runs, the second typed line broken at each place: `stops` passes, and
refuses an end with 0 and two ends; `follow` refuses the failed run. `launch` runs on a real shell. Red with the old
reading, and on five more faults. The long tests alone see a caller without `launch`.

## Lessons

A looser `stops` would have hidden it.

## Independent critique

- Level: full, because the fix touches `installer/`, a critical part; one critic, as the skill says.
- Critic: `.claude/agents/critic.md`.
- Count: 4 findings: 4 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 120091 tokens, 2 minutes.

### Brief

Find what is wrong. Each finding with evidence anyone can rerun. Is the cause named here the root cause, or a symptom?

The work, in the git worktree <repo>/monados (work from there; change nothing in it): the draft of a postmortem, claude_docs/reports/incidents/2026-12-31-monados-red-on-main-cloud-uefi.md (its "Independent critique" is PENDING: it is yours), and the fix it proposes, already in the worktree and not committed: `git diff` shows it all, with the docs.

What was asked: why the test cloud-uefi, on ff600075, was red in the run 52858214965 of monadOS (job 163637858151) and green in CI on the same commit: "AssertionError: found ['0', '1'], not ['1']", in cut, stops, of from_the_pc. Look at it before choosing between two guesses: the test also reads the line of the command before, or the program says twice how it ended; if the product is wrong, cure the product. Do not loosen the test: what it refuses today it must refuse still, proven with a fault. Look for the same defect in the other tests that use `stops`.

The evidence, in <scratch>: red.log, the whole log of the red job; repro/repro.py (a pause at each place of the typed text, on the pinned bash at 80 and 200 columns), repro/real.py (the real steps on that bash; repro/old/steps.py is the file before the change), repro/replay.py (the red log given to the steps of a folder; with "began" it adds the line the shell would now print), repro/rl/readline-8.3/display.c; logs/, the logs of the other cloud jobs. The pinned driver: /nix/store/pv0rzgjwjxwhy6ps20p4xcicznc5xmbn-source/nixos/lib/test-driver/src/test_driver/machine/__init__.py.

The bar, read whole before you judge: CLAUDE.md; claude_docs/principles.md; claude_docs/sources.md; claude_docs/critique.md ("The level of a run", "The verdicts"); "Limits", "Reports" and "An argued choice" of claude_docs/README.md; "Scale of gravity" and "Tests" of .claude/skills/revisiona/checklist.md; "Role and bar", "Phase 4" and "Report" of .claude/skills/sre-indaga/SKILL.md. Then the code: installer/vm-test/{steps,cloud,server,workstation,answers}.py.

Limits: write nothing in the worktree; a trial goes in <scratch>/critic-a. Any trial that may not end starts as `systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 nice timeout 60 <command>`, one at a time; no virtual machine, no nix build, no download, no `task check` or `test:unit`. For Python use a python3.14 of /nix/store (`ls -d /nix/store/*-python3-3.14*/bin/python3.14 | head -1`), with -B. No WebFetch, no raised privilege, `gh` only to read, delete no file you did not make.

Your reply holds 400 words at most: drop the minor findings first, never a blocking or important one.

### Reply

- Given: the draft postmortem, the uncommitted diff, the logs and the trials. Not given: a run of the cure in a virtual machine. No verdict of the author was used.
- Tools: Read, Bash, WebSearch, SubagentHandback.
- Root or symptom: the root. The steps used a typed line, which the terminal redraws, as the start of a run. The product ended once.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | The regression test never proves that `RUN` prints what `BEGAN` reads: its fixture writes that line by hand, so the cure can vanish with the unit test green. | important | In `critic-a`, `RUN` with `begun`, with no first `echo`, or with no `$?`: `end` and `tell_runs_apart` stay green (`repro/unit.py <folder> end`, a stub `installer` in `PATH`). On real bash, `real.py word` gives `found ['0', '1']` even with the line whole. | reproduced | A unit test red on these three; asserting in `end` that the real shell's log matches `BEGAN` would do. |
| 2 | `read_run` falls back in silence: with no `BEGAN` since the last run, it returns the earlier run, so `follow` can pass on an old 0 (principle 11). The report calls this a risk "as today", with no mitigation or test, which "An argued choice" asks for. | important | `steps.py:100-101`; `replay.py` on the new steps without `began`: "it ended with 1, 0 is wanted follow green". | reproduced | A step that fails when the line is missing. |
| 3 | The matrix omits the option that closes 2: one shared step that sends `RUN` and waits for `BEGAN`, in place of the send repeated in `cloud.py` and `server.py`. | minor | `cloud.py:195,204,246,506`; `server.py:502,532`. | verified | A reason it cannot work. |
| 4 | "Not verified: how often" leaves out evidence at hand: both red `cloud-uefi` jobs of `03c1b4da` print the console, and there the line is whole. | minor | `grep -a 'root@pc' logs/163580734053.txt logs/163599116551.txt` | verified | – |

- Runner-up: B, a wide terminal, leaves each step and its reading alone, and the trial at 200 columns breaks nothing. It still trusts a typed line, so A is the better choice once 1 and 2 are closed.
- Right as it is:
  - The cause: line 8323 of the red log holds `$ ?`, and `repro.py` breaks the text only at the 80th column, never at 200 columns.
  - The cure on real bash: `real.py` passes with the new steps and gives `['0', '1']` with the old ones.
  - Not loosened: with the line present, `stops` still refuses an end with 0, two ends and a missing text; `follow` now refuses the failed run.
  - Reach: I found no other `vm-test` that takes a typed line as a boundary.
  - The timeline: `gh` confirms the end of the job, the red gate and the green `cloud-uefi` on the same commit.
  - Limits: the report holds 798 words without its critique; `vm.md`, already past 800, did not grow (883).

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted | rerun: the cure taken out stayed green. `answers.py` now runs `launch` on a real shell: red with no start, other words, or no number | held: `.claude/skills/implementa/SKILL.md`, "Each line of code the change adds or edits is undone alone" |
| 2 | Accepted | rerun on the red log. `launch` waits for the line, and a console without it is red | held: `claude_docs/principles.md`, 11 |
| 3 | Accepted | `launch` is that step | – |
| 4 | Accepted | rerun: whole in both; now in "Sources" | – |

### Rebuttal

None: nothing blocking, nothing rejected.

## Sources

- Jobs 163637858151 and 163637858368; the cloud jobs of `487e7487`, `c3b1c8c7`, `cddb2dc0`, `aeb5cab4`,
  `ac364641`; read on 2026-12-31.
- nixpkgs of `flake.lock`: the driver, bash 5.3p20 and its prompt; readline 8.3, its archive in the Nix store.
- Tools: `gh`, Python 3.14.
- Not verified: how often the line breaks: whole in both red jobs of `03c1b4da`, and a green one prints no console; the
  whole test with the cure: its PC alone ran `launch`, `stops` and `follow`.
