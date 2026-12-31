<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Incident monadOS red on main, the ISO test looks for a list that nobody real is in, 2026-12-31

- Skill: /sre-indaga
- Commit: read at `1f5096a8`; red on `1b4debf2` and `35a16b94`.
- Severity: SEV 2: `monadOS Gate` is red on `main` (#514) and holds the release; no system was hurt.

## Summary

- `test:iso` chooses "someone new" in a list. Since #507 nobody in the repository is real: the installer rightly asks the
  name with no list, and the test stops.
- The unit test of those answers invented who is real. The fix types the name, and that test reads who is real from the ISO.

## Impact

No commit after `bace25dd` can be released. Nothing reached a machine.

## Way back

None needed. For `main` alone, reverting #507 (inferred).

## Timeline

UTC, from the runs and git.

- 2026-12-26 23:59: `d2598fa5` gives the unit test its invented `alice`.
- 2026-12-31 16:10:54: ISO green on `bace25dd`, job 164083680904.
- 16:15:33: #507 merges, its checks green.
- 16:43:30: ISO red on `1b4debf2`, job 164105241882.
- 17:16:48: the alert opens #514.
- 17:23:05: ISO red on `35a16b94`, job 164126423633.

## Root cause

1. Both logs show the question, `Answer:` with no list, then `not each of ('someone new',) once in` (verified).
2. `offer` (`installer/program/internal/interview/facts.go:163`) asks the name at once when nobody is real (verified).
   `vader` was the only real person of the repository; #507 marked it `placeholder` (ADR 0192).
3. "someone new" was a fixed answer (`installer/vm-test/steps.py:37`), right only while someone is real.
4. `test-installer-answers` ties the answers to the questions before a merge, but `entrants()` of
   `installer/program/cmd/questions/main.go` gave every role a real `alice`.

- Trigger: #507. Cause: 4.
- Reproduced: reading the ISO, that test passes on `bace25dd` and stops on `1b4debf2` with the words of CI.
- The slices hold (read): each has its own answers, or asks nothing.
- The skill: `/implementa` (`d2598fa5`), a row in "Escapes"; #507 was made outside the skills. No line is proposed: the
  checklist already asks a stand-in for every state, and now a test holds it.

## Detection

The ISO job, 28 minutes after the merge. The unit test should have, on #507.

## Fix

Drivers: 1, a change of who is real is red before the merge (principle 4); 2, an ISO that offers someone invented is red
(11); 3, no branch that no virtual machine runs (10). The installer and #507 stay.

| Option | 1 | 2 | 3 | Loses on |
| --- | --- | --- | --- | --- |
| Status quo | no | no | yes | 1 |
| **A: type the name; the unit test reads the ISO** | yes (trial) | yes | yes | – |
| B: the test answers a list or a name | both pass | no | no | 2, 3 |
| C: type the name; the unit test has nobody real | no | yes | yes | 1 |
| D: the ISO test writes a real person first | both pass | no | yes | 2; nobody real, as shipped, goes untried |

- The case for B: no edit the day someone real enters that ISO. But ADR 0194 and `tests/invented.nix` keep them out, so
  only the unit test would run its second branch.
- Searched: `realPeople` of the installer reads the mark with Nix, on the machine; the unit test does on the same folder.
- Risk: the rest of the ISO test ran last on `bace25dd`, before #508 and #511: the ISO job shows it.
- Replayed: the failing run types `tester` at `Answer:`; the unit test answers the other questions.
- Door: two-way. Confirmation: the unit test, then the ISO job after the merge.

Actions:

1. `installer/vm-test/steps.py`: take "someone new" out of `ANSWERS`.
2. `installer/program/cmd/questions/main.go`, `installer/vm-test/answers.py`, `answers-test.nix`: the test below.

To decide: A or B? Recommended: A. Decided by the manager session, on the user's delegation: A.

## Regression test

`test-installer-answers`, in `test:unit`: a workstation with who is real in the ISO, then with a real `alice` too, by the
list. In scratch copies: green with the fix; red with the old answer back, `vader` real, or no folder of people.

## Lessons

- Badly: the fix of 2026-12-26 tied answers and questions; within a day a stand-in untied them.

## Independent critique

- Level: normal, because it is a SEV 2 whose fix is tests alone, none weaker.
- Critic: `.claude/agents/critic.md`.
- Count: 3 findings: 3 accepted, 0 rejected, 0 to decide; 0 withdrawn. No rebuttal: none blocking, none rejected. Cost: 108865 tokens, 2 minutes.

### Brief

Find what is wrong. Each finding with evidence anyone can rerun. Is the cause named here the root cause, or a symptom?

The work, in the git worktree <repo>/monados (work from there; change nothing in it): the draft of a postmortem, `claude_docs/reports/incidents/2026-12-31-monados-red-on-main-iso-someone-new.md` (its "Independent critique" is PENDING: it is yours; the words REST and NOTVER stand where the result of a trial of the whole ISO, still running in another session, will go), and the fix it proposes, already in the worktree and not committed: `git diff` shows it all, with the docs. It ships as one pull request.

What was asked: why the job ISO of monadOS is red on `main` since #507, runs 52997744658 (1b4debf2, job 164105241882) and 53005300375 (35a16b94, job 164126423633), with `AssertionError: ... not each of ('someone new',) once in`; a cure that holds for the ISO of today, with nobody real in the repository, without breaking the tests in virtual machines installer-* and cloud-*, which have a real person; and a test before the merge that would have caught it, in place of a rule in words. The program stays as it is: with nobody to choose, a list of one is worse for who installs.

Read first, whole: `CLAUDE.md`, then the draft and the diff. The bar: `claude_docs/principles.md`; `claude_docs/sources.md`; `claude_docs/critique.md` ("The level of a run", "The verdicts"); "Limits", "Reports" and "An argued choice" of `claude_docs/README.md`; "Scale of gravity" and "Tests" of `.claude/skills/revisiona/checklist.md`; "Role and bar", "Phase 4" and "Report" of `.claude/skills/sre-indaga/SKILL.md`. Then the code: `installer/program/cmd/questions/main.go`, `installer/vm-test/{steps,answers,machines,server,workstation,cloud}.py`, `installer/vm-test/answers-test.nix`, `installer/program/internal/interview/{facts,entrant}.go`, `installer/program/internal/installation/prepare.go` (`realPeople`, `isInvented`), `tests/invented.nix`. For the fidelity of the docs: read `claude_docs/code/people.md` ("In the installer"), `claude_docs/code/installer.md` ("The test of the ISO") and `claude_docs/code/installer/vm-test.md`, write what they say the change does, then find where the code does otherwise.

The evidence, all rerunnable, in <scratch>: `164105241882.log` and `second.log`, the logs of the two red jobs; `trial/<name>/`, scratch copies of the repository, and `trial/<name>.log`, the build of the unit test on each: `fix` (the fix), `undone` (the old answer back), `real` (the mark of `vader` taken out), `at507` and `before507` (`1b4debf2` and `bace25dd` with only the new `questions` program and `alice` given to the server). `answers.sh <folder>` builds the unit test of one such folder in about 10 s, under a cap of memory; you may copy a folder to `critic-a/` there, change it and run it, one at a time.

Limits: write nothing in the worktree; run git only inside it. Any other trial starts as `systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 timeout 60 <command>`, one at a time; no virtual machine, no other nix build, no `task check` or `test:unit`. No WebFetch, no raised privilege; `gh` only to read; delete no file you did not make.

Your reply holds 400 words at most: drop the minor findings first, never a blocking or important one.

### Reply

- Given: the draft, the diff with its docs, the bar, both red logs and five trials. Not given: the whole-ISO trial, so REST and NOTVER are unjudged. No author verdict was used.
- Tools: Read, Bash, WebSearch, SubagentHandback.

**Root or symptom?** Step 4 is the root: a stand-in decided who is real, apart from the ISO. The cure narrows that gap but keeps a second reader of the mark (finding 1).

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | "Written otherwise, the person counts as real: red, never green (trial)" is false: a real person can pass the unit test, so the ISO goes red only after the merge, as in #507. | important | In `<scratch>/critic-a/let`, `vader` has `let placeholder = true; in { git… }`. Nix finds no `placeholder` attribute, as `isInvented` would, yet `answers.sh` exits 0. None of the five trials rewrites the mark; `real` removes it. | reproduced | That folder's build failing |
| 2 | `strings.Contains` on Nix source is string munging (principle 8), neither called a workaround nor compared with the native way: Nix reads the mark and passes the names as `PERSON` arguments. The draft searched only `realPeople`. | important | `tests/invented.nix`, `marksIn`, already does it with `import … .placeholder or false`. The same expression on `trial/fix/monados/people` gives `{ luke = true; vader = true; }`, with no machine. | verified; its wiring into `answers-test.nix` inferred | A reason `answers-test.nix` cannot evaluate `people/` |
| 3 | The report is over its 800-word limit before REST and NOTVER are filled. | minor | `wc -w`: 824, about 4 of them the pending critique. | verified | A budget line under its title |

- Runner-up, absent from the matrix: the ISO test brings its own real person and keeps choosing "someone new". It would hold whoever is real, and keep the only virtual-machine run of that list, which A drops. `change_key` in `installer/vm-test/server.py` already writes a person into `/root/monad`. It loses because the shipped state, nobody real, would go untested (inferred, not tried).

Right as it is:
- Both logs stop in `prepare`, at `choose`, on "someone new"; `offer` (`facts.go:163`) skips the list when nobody is real.
- Job results and times, the #507 merge and #514 match `gh`; `d2598fa5` matches git.
- `at507` fails with CI's words; `before507` and `fix` pass; `undone` and `real` fail (logs read, not rerun).
- `installer-server` and cloud choose `alice` in their own answers; the fix leaves these alone.
- B's rejection holds: ADR 0194 keeps real people out.
- The docs match the code on the typed name, the line read and the list with `alice`.
- Installer code and #507 are untouched; the door is two-way.

I made `critic-a/let`, `critic-a/let.log` and an unchanged copy, `critic-a/nixread`; nothing in the worktree.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted | rerun: green on `critic-a/let`. Nix now reads the mark, and the same folder is red | held: `.claude/skills/revisiona/checklist.md`, "a stand-in holds every state the real one can bring" |
| 2 | Accepted | rerun: Nix reads the folder with no store and no machine; `questions` now runs it on the folder of the ISO, not of the source | held: `claude_docs/principles.md`, 8 |
| 3 | Accepted | cut to its budget | – |

- The runner-up of the critic is option D.

## Sources

- Jobs 164083680904, 164105241882 and 164126423633, #507 and #514, by `gh` 2.108.0; read on 2026-12-31.
- Git: `d2598fa5`, `bace25dd`, `1b4debf2`, `35a16b94`.
- ADRs 0192 and 0194; the postmortem of 2026-12-26 on the role answer.
- The trials: builds of the unit test, with Nix of the machine.
- Not verified: the ISO itself with the fix; its job runs after the merge.
