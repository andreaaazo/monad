<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of monadOS red on main, the memory benchmark, 2026-12-19

- Skill: /implementa
- Commit: `0571be449dd1476dd6f580661c2e21ca4c9693ef`, with the changes not yet committed
  of the postmortem below, in the worktree `sre-indaga-memory-benchmark`.

## Agreed

- The report: `claude_docs/reports/incidents/2026-12-19-monados-red-on-main-memory-benchmark.md`,
  actions 1 to 5, the fix the user chose there: option D, ADR 0019, and the workaround of
  ADR 0020. They ship as one pull request, since the note of the root `README.md`
  describes the code of action 3, and action 5 is the body of that pull request.
- Level: normal. It is an incident of SEV 2 whose fix touches no critical part of
  `claude_docs/overview.md`, and a two-way door that reaches the pipeline: the job
  Benchmark (memory) / Measure, part of `monadOS Gate`. One critic.

## Points

1. Done. `modules/memory/benchmark/measures.py:134-145`: `measure` runs data that do not
   shrink only on a machine with a swap disk (`has_swap_disk`); `table` and
   `measures_of` (`:159`, `:208`) go over the runs of the machine instead of every
   content. Door: two-way. The history gets one entry, since the list of the measures
   changes (`benchmarks/history.py:171`), and keeps every earlier one; a revert brings
   the row back and adds another entry. Proof: CI only, Benchmark (memory) / Measure,
   whose table "Without a swap disk" loses the row "Data that does not shrink".
2. Done. `measures.py:18`, `:78-91`, `:98`, `:107-110`: the program runs in
   `program.service` (`--unit=program`), and after each run `kernel_faults` reads `dmesg`
   and fails on each `oom-kill:` line of another group, and when systemd says the program
   was killed and no line names it (finding 2). Its 8 unit tests,
   `modules/memory/benchmark/test_measures.py`, run in `test:unit`
   (`scripts/test/unit`; `PT009` taken by Ruff there, `../tools/checks/config/python/ruff.toml`).
   Door: two-way. Proof:
   - with the `measures.py` of `HEAD`, in a scratch copy: 8 errors, `module 'measures'
     has no attribute 'kernel_faults'`;
   - with the change: 8 tests OK;
   - in a scratch copy of the final file, each mutant fails the test that names its
     fault: the comma after the group left out, `test_a_unit_whose_name_starts_as_the_program_is_another`;
     the group read as `memcg=` instead of `,task_memcg=`,
     `test_a_kill_within_the_limit_of_the_program_is_another`; the check that the program
     is named left out, `test_a_kill_of_the_program_missing_from_the_log_is_a_fault` and
     `test_another_kill_does_not_stand_for_the_program`; that check inverted, those two and
     `test_no_kill_is_no_fault`;
   - replayed on the 21 job logs, with `run-p*-i*.service` read as `program.service`: red
     on 49719547774 (2 lines), 50004039998 (1), 50012205562 (1) and 50416518302 (9) as
     they ran; red on none with the lines after the kill of the dropped run cut away
     (inferred); the 42 machines whose program systemd reported killed all have its line;
   - in CI, Benchmark (memory) / Measure, whose red reads `ram_after: the kernel killed
     more than the program: [   59.876138] oom-kill:...,task_memcg=/system.slice/nscd.service,task=nsncd,pid=645,uid=998`.
3. Done. `measures.py:19`, `:127-131`, `:134-136`, `:248`: `bound_the_shell` sets 300 s
   on the socket of the shell of the driver once the machine is started; `measure` and
   `main` take a `QemuMachine`. The note of the root `README.md` says 5 minutes, that the
   trace names the line of the script, and to remove `bound_the_shell` and
   `SHELL_TIMEOUT`. Door: two-way. Proof:
   - the script as `nixos/lib/testing/driver.nix` assembles it, with the prepend of the
     pinned nixpkgs: ty 1.4.0 and `ruff check --select F` 0.17.4 of the pinned nixpkgs
     pass; with `measure` typed `BaseMachine`, ty gives `missing-attribute` twice; without
     the check of `None`, `missing-union-attribute`;
   - `_execute` of the pinned driver on a socket pair that does not answer, with 1 s:
     `TimeoutError: timed out` at `recv`, `machine/__init__.py:1210`, and the trace names
     `File "<string>", line 6, in run_program`;
   - in CI it never fires: no run kept kills the shell (ADR 0020, "Confirmation").
4. Done. `claude_docs/code/modules/memory.md`: the runs of each machine, the unit of the
   program, the check and its tests, the timeout and its note; the open point that named
   ADR 0019 and ADR 0020 "not yet in the code" removed. Action 4 called it "its first
   open point"; the first in order is "Real hardware is not tested", which stays (finding
   8). With it, from the critique: `claude_docs/code/tests.md` and
   `claude_docs/code/benchmarks.md` (the fourth suite of `test:unit`), the row of
   Benchmark (memory) in `../CONTRIBUTING.md`, "When a Check Fails" (finding 3), ADR 0019
   ("Confirmation", "Critique") and ADR 0020 (an option, the numbers, a risk, "Critique"),
   neither of them yet on the default branch.
5. For `/consegna`: the body of the pull request ends with `Closes #125`.

`git add -N` marked `test_measures.py` for the index of the worktree, with no content, so
the checks that read the files Git tracks see it; nothing is committed.

## Surface

- None on a machine of the project: the code runs only in the four virtual machines of
  the benchmark, in CI. There it adds a unit named `program.service` in place of a
  `run-*` one, and a read of `dmesg` by the root shell the test already has. No port, no
  privilege, no new source of code.
- `test:unit` runs 8 more tests, in milliseconds, in the Test job of CI.

## Rollout

- No machine gets it. After the merge monadOS runs, since the change is not only in
  `docs/benchmarks/` and `benchmarks/results/` (`claude_docs/topics/release.md`).
- Benchmark (memory) / Measure runs the new script. The list of its measures changes, so
  its history gets an entry, and the job that proposes the result opens a pull request
  with the page and the history, which merges by itself once CI passes
  (`../.github/workflows/monados-benchmarks.yml`, "It merges by itself once CI passes",
  and the step "Merge it once CI passes, and wait until it is merged", read on
  2026-12-19).
- The owner checks: the Test job of the pull request green, with the 8 new tests; in the
  first monadOS run after the merge, Benchmark (memory) / Measure green, and its table
  "Without a swap disk" without the row of data that do not shrink; the pull request of
  the result adds one line to `benchmarks/results/memory.jsonl` and removes none; #125
  closed by the pull request.
- Signal to roll back: none that a revert fixes. A red of the check names the line of each
  process killed, and goes to `/sre-indaga`, since the old code would hang on it; a
  `TimeoutError: timed out` after 5 minutes is the same case, the shell killed.

## Checks

- The fast checks, `task --dir .. check`: exit 0, "all checks passed!", after the fix of
  one line that Ruff found too long.
- The unit tests, `task --dir .. test:unit`: 20 tests of the history OK, 8 of the memory
  benchmark OK, the installer built, nix-unit 99/99.
- Only CI shows: the build of the driver, which runs ty and Ruff on the script (reproduced
  in a scratch copy, as point 3 says); the run of the benchmark in its machines; the entry
  of the history. The timeout of the shell does not fire there.

## Verified

- Verified: the driver sets `shell` in `start()`, before `connect()`
  (`machine/__init__.py:1607` of the pinned nixpkgs); its shell sources `/etc/profile`
  (`test-instrumentation.nix`), and `util-linux`, which has `dmesg`, is a required package
  (`config/system-path.nix`); the ring buffer of the kernel is 1 MiB
  (`common-config.nix:1161`); the line of a kill reads `,global_oom` or
  `,oom_memcg=<group>`, then `,task_memcg=<group>,task=` (`mm/oom_kill.c:446-456`,
  `mm/memcontrol.c:1554-1562` of Linux v6.18.68); `systemd-run --unit=program` names the
  unit `program.service`, and with no `--slice` sets no slice (`src/run/run.c` of systemd
  v262.2, `transient_cgroup_set_properties` and the use of `arg_unit`), so it stays in
  `system.slice`, as the transient units of the 21 logs; the longest run of the program
  kept, 57.0 s, from the lines "Consumed ... wall clock time" of 126 units in the 21 logs.
- Reproduced: the ty and Ruff of the driver build, the timeout on a socket pair, the
  replays, the mutants.
- Not verified: a run in a virtual machine; that `dmesg` there prints each `oom-kill:`
  record on one line, as the console of the 21 logs does (inferred: the same record of
  the kernel); that no other process is killed without the dropped run (inferred from the
  order of the kills); `signal.alarm`, not tried.

## Way back

- Before the merge: nothing to undo but this worktree.
- After it: revert the commit. The history keeps the entry it got, and the revert adds
  another, since the list of the measures changes back; no data is lost. The old code
  would hang again on a kill of the shell.

## Independent critique

- Level: normal, because an incident of SEV 2 whose fix touches no critical part of
  `claude_docs/overview.md`, and a two-way door that reaches the pipeline.
- Critic: `.claude/agents/critic.md`.
- Count: 9 findings: 8 accepted, 0 rejected, 1 to decide; 0 withdrawn after the rebuttal. Cost: 167918 tokens, 7 minutes.

### Brief

```text
You are asked to attack a change not yet committed to the monados project (a NixOS flake in a git worktree). Find what is wrong. Each finding with evidence anyone can rerun.

## The work

The worktree: /home/andreaaazo/Dev/monad/.claude/worktrees/sre-indaga-memory-benchmark (monados is its subfolder `monados/`). The change is everything `git -C /home/andreaaazo/Dev/monad/.claude/worktrees/sre-indaga-memory-benchmark diff` and `git -C ... status --short` show; read it whole. The code is `monados/modules/memory/benchmark/measures.py` and the note it adds to the root `README.md`; the rest is in `monados/claude_docs/` and `monados/.claude/`.

What was agreed, and what the change implements: actions 1 to 5 of the "Fix" of `monados/claude_docs/reports/incidents/2026-12-19-monados-red-on-main-memory-benchmark.md`, with ADR 0019 and ADR 0020 in `monados/claude_docs/decisions/`. Action 5 (the body of the pull request) is for later and has no code.

For the fidelity of the docs: read first `monados/claude_docs/code/modules/memory.md` (section "Benchmark" and "Open points") and `monados/claude_docs/code/benchmarks.md`, write what they say the change does, then find where the code does otherwise.

## Read first, whole

1. `monados/CLAUDE.md`
2. `monados/claude_docs/principles.md`
3. `monados/.claude/skills/revisiona/checklist.md`
4. `monados/README.md`, section "Design characteristics"
5. ADR 0019 and ADR 0020, and the incident report above
6. `monados/claude_docs/code/modules/memory.md`, `monados/claude_docs/code/benchmarks.md`, `monados/claude_docs/code/tests.md`
7. `monados/claude_docs/sources.md`
8. The code: `monados/modules/memory/benchmark/measures.py` and `machines.nix`, `monados/benchmarks/history.py`, `monados/flake-modules/benchmarks.nix`

## Evidence you can use

- The job logs of the memory benchmark, one per monadOS run up to 2026-12-19, named <run id>.log: /home/andreaaazo/.claude/jobs/fbcbe1c1/tmp/logs/ (the red run is 50416518302).
- The pinned nixpkgs: /nix/store/5q9z4gxizaxcifgzyvg7nzccqi2chxm5-source (the test driver is nixos/lib/test-driver/src/test_driver/, how it type-checks and lints a script is nixos/lib/testing/driver.nix, the helpers it prepends nixos/lib/test-script-prepend.py).
- The test driver package of this benchmark, with its Python packages: /nix/store/qdnrb33kldzmj7hjva2m5d2a7m0x97a1-nixos-test-driver-1.1 (its site-packages are listed in bin/.nixos-test-driver-wrapped); its Python /nix/store/phzh0ymkfypfmmcgcdmj6rhd73iypiax-python3-3.14.10; ty /nix/store/92ndi1l1q0w08nd50z1m0qiq6adiybsh-ty-1.4.0/bin/ty and ruff /nix/store/fn7qgb196c5qkxcvblykdma94qczfvfw-ruff-0.17.4/bin/ruff, both of the pinned nixpkgs.
- systemd v262.2 `src/run/run.c`: /home/andreaaazo/.claude/jobs/fbcbe1c1/tmp/critic/run.c. Linux v6.18.68 `mm/oom_kill.c`: /home/andreaaazo/.claude/jobs/fbcbe1c1/tmp/kernel/oom_kill.c.
- `gh` is logged in and may only read; the repository is andreaaazo/monad.

## Rules

- Read only. No WebFetch. No long test: never start a virtual machine, never run `task test`, `task bench`, a benchmark driver or a build of a host; a `nix eval`, a ty or ruff run, a Python script on the logs, of a couple of minutes, is fine.
- Write nothing in /home/andreaaazo/Dev/monad: other sessions share it. Write only under /home/andreaaazo/.claude/jobs/fbcbe1c1/tmp/critic2/.
- Use `git -C` and absolute paths.
- Number each finding, give its gravity (blocking, important or minor, by "Scale of gravity" of the checklist), its evidence (a command and its output, or a file and line), how sure it is (verified, reproduced or inferred), and what would fix it.
```

### Reply

```text
- What I was given: the uncommitted change in the worktree (the `measures.py` code, the note in the root `README.md`, ADR 0019, ADR 0020, the incident report, `memory.md`, the register and the `/sre-indaga` line), the bar files, the 21 job logs, the pinned nixpkgs, the driver package, ty, Ruff, and the systemd and kernel sources. I was not given a verdict from the author, and the brief did not tell me what to conclude. No virtual machine was started.
- Tools: Read, Bash, WebSearch, SubagentHandback. I did not use WebSearch. With `gh` I only read: NixOS/nixpkgs#604564, #125, and `src/core/{unit,manager,dbus-manager}.c` of systemd v262.2. My files are in `/home/andreaaazo/.claude/jobs/fbcbe1c1/tmp/critic2/`.
- I have to report one slip. My import probe (finding 1) wrote `__pycache__/measures.cpython-314.pyc` and `__pycache__/history.cpython-314.pyc` into the worktree at 09:19:43. I removed exactly those two files and their now-empty folders. `git status --short --ignored` is back to the starting state; the ignored `tools/monad-yamlfmt/bin/` was already there.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **The rule that reads the kernel log has no unit test, though one is possible today.** The doc gives a precedent as the reason: "no `measures.py` has one" (`memory.md:116-119`). Principle 4 asks for the test at the lowest level that can catch the failure, and principle 14 says an existing practice is no precedent. `measures.py` imports in plain Python: `test_driver` is only imported under `TYPE_CHECKING`, and `history` sits in `benchmarks/`, which `test_history.py` already tests in `test:unit`. The incident report asked for exactly this ("Regression test": "if `/implementa` makes it a function that the unit tests import"). The function was written and the test was not. Fix: a `test_measures.py` beside `test_history.py`, run by `test:unit`. It should use the 4 red lines and the program line from the logs, plus a value just past the edge (`program.service-x.service`, a line without `,task=`). Check once that it fails when the trailing comma of the needle is removed. | important | `python3 -I critic2/scripts/unit_probe.py <worktree>/monados/modules/memory/benchmark <worktree>/monados/benchmarks …` imports `measures`. It returns the `backdoor` line and the `program.service-x.service` line, and not the `program.service` line. | reproduced | An import of `measures.py` that needs the driver at runtime |
| 2 | **The check can go blind without a sound.** It only looks for lines that contain `oom-kill:`. If `dmesg` returns nothing, or a kernel update renames that summary, every run is green forever. The benchmark already has a positive control on every run: `ram_before` kills its program each time (`result: oom-kill`), and in all 21 logs that kill shows in the kernel log as `task_memcg=/system.slice/run-…service`. The fix is to fail when `messages` holds `result: oom-kill` but the log has no `oom-kill:` line for `program.service`. This is principle 11, and the checklist's "fails … silently … at the next update". | important | `oom_kill.c:450-456` (v6.18.68): the line is built with `pr_info` and `pr_cont`. In every log, `ram_before` has 2 program kills and `ram_after` has 1 (the `grep` loop over `critic2` logs gives "21 … ram_after_oom=1 ram_before_oom=2"). | inferred (the blindness); verified (the control exists) | A test or assertion that already ties `result: oom-kill` to a line in the log |
| 3 | **`../CONTRIBUTING.md`, "When a Check Fails", is out of line.** The row for Benchmark (memory) says "the message names what `monados/modules/memory/` lost". The change adds two failures that are not a lost effect: `… the kernel killed more than the program: …` and `TimeoutError: timed out` after 5 minutes. A developer who reads the row looks for a lost setting. Principle 14 asks: "What does a failure tell the developer to do next?" | important | `CONTRIBUTING.md:339`; `measures.py:101-103`; my trial below prints `TimeoutError: timed out` | verified | none |
| 4 | **ADR numbers 0019 and 0020 are already taken.** The other worktree has its own uncommitted `0019-the-labels-that-split-the-release-notes-…` and `0020-no-app-reviews-the-pull-requests-…`. Whichever branch merges second collides. Both append after 0018 in the register, so the conflict there can easily be resolved by keeping duplicate numbers. Once merged, the register cannot be changed on the default branch (`claude_docs/README.md`, "The register"). `memory.md`, the incident report and both ADRs cite these numbers. | important | `ls /home/andreaaazo/Dev/monad/.claude/worktrees/*/monados/claude_docs/decisions/ \| grep -E '^00(19\|20)-'` lists 4 files | verified | The other worktree being abandoned |
| 5 | **The docs say CI shows the timeout working, but CI never exercises it.** `memory.md:116-118` says both mechanisms "are seen to work only in CI: the first run … shows them green". After ADR 0019, no run kills the shell, so a green run proves only that 300 s is not too short. ADR 0020's own "Confirmation" says so. The mechanism can be proven on the host without a VM: on a socketpair, the pinned driver's `_execute` raises `TimeoutError: timed out` from `recv`, at `machine/__init__.py:1210`. The trace names the test script's frames by line number only (`File "<string>", line 6, in run_program`), with neither the command text nor the machine. That matches the README's "names the line", but only as a number. Fix: say what is proven and how; optionally keep the trial as a unit test. | minor | `critic2/scripts/timeout_trial.py`, run with the driver's site-packages and Python 3.14.10 | reproduced | none |
| 6 | **ADR 0020 leaves out a host-side bound that does not touch an undocumented attribute.** `signal.setitimer` or `signal.alarm` around each command in `measures.py` is plain Python, runs in the main thread where `exec` runs the script, and could name the command and machine in its own message. The driver itself uses only `SIGTERM` (`driver.py:521`). It is still a workaround, but it would score "yes" on driver 2 where `machine.shell` scores "no". It should be in the matrix with what it loses on. | minor | `driver.py:5,521`; ADR 0020 "Options" | inferred (not tried) | A use of `SIGALRM` by the driver, or the user's choice naming the socket |
| 7 | **ADR 0020 cites stale numbers and the wrong failure point.** (a) It sizes the timeout against 95.1 s, which was the run ADR 0019 drops (49719547774, `ram_after`). The runs that are kept peak at 57.0 s, as `memory.md` says. Both texts are right in their own scope, but the "Risks" row should cite 57.0 s. (b) Risk 2 says a rename of `shell` "fails at its first command". It actually fails earlier, at the ty check of the driver build: a mutant typed `BaseMachine` gives `missing-attribute`, 2 diagnostics. | minor | `python3 -I critic2/scripts/dropped.py logs` gives `[(95.1,'49719547774','ram_after',1),(67.0,…),(57.0,'50338422590','disk_before',0)…]`; the ty run on `critic2/mut.py` | reproduced | none |
| 8 | **Incident action 4 does not match the code.** It says "its first open point removed". The first open point at HEAD is "Real hardware is not tested", and it is rightly kept. The text seems to refer to an earlier draft's open point. | minor | `git show HEAD:monados/claude_docs/code/modules/memory.md`, "Open points" | verified | none |
| 9 | **One line of `memory.md` covers only part of the failure path.** `memory.md:101-102` says that with `panic_on_oom = 0` the benchmark fails "by the check of its kernel log" when anything else is killed. When the killed process is the shell, the check never runs: the program's `execute` is what times out (finding 5). The line should name both paths. | minor | `measures.py:90-103`; `machine/__init__.py:1294` | verified | none |

- Runner-up (option B, anonymous memory for that one run): the collateral kills happen only because the tmpfs outlives fio. B removes that window at its root and keeps the "killed \| killed" row, its history, and the same fio for every row that measures a wait. With B, the run that killed the shell would have passed the new check, so ADR 0020's workaround would have no case at all. D removes the window too, at the cost of one row whose value cannot move. That makes D the cheaper choice only as long as that row really cannot move. The ADR states that condition ("would win if that row could move"), which is fair.
- Right as it is:
  - The driver still builds. ty 1.4.0 and Ruff 0.17.4 (`--select F`), both of the pinned nixpkgs, pass on the script as `driver.nix:85-101` assembles it. The prepend types the machines as `QemuMachine`, and the `BaseMachine` mutant fails, so ty does resolve `test_driver`.
  - The repo's Ruff 0.17.7 with `tools/checks/config/python/ruff.toml` passes lint and format on `measures.py`.
  - `machine.shell` exists right after `start()`, because `start()` accepts it (`machine/__init__.py:1607`). So `bound_the_shell` cannot hit `None` in practice, and the `connect()` loop uses `select`, which the timeout does not affect.
  - The replay holds. Using `run-*.service` as the program's unit, it is red on 49719547774, 50004039998, 50012205562 and 50416518302 as they ran. It is red on none once the dropped run and the lines after it are cut. The longest kept program is 57.0 s over 126 runs, all with a matched end (`critic2/scripts/replay.py`).
  - The needle with its trailing comma matches the kernel's format, `…,task_memcg=<path>,task=…` (`oom_kill.c:450-456`, and the log lines). An unrelated unit such as `program.service-x.service` is still flagged, which is correct.
  - Reusing `--unit=program` twice per machine does not break. In v262.2, `systemd-run --wait` returns at `inactive` (`run.c:1776-1784`), while the unit is held by `AddRef` (`run.c:1183-1186`), and `manager_setup_transient_unit` refuses a unit that is not pristine (`unit.c:4942`). Yet 100 back-to-back `systemd-run --user --wait --collect --unit=critic2-probe` calls on this host (systemd 259) all passed, so I dropped this line of attack.
  - `LOG_BUF_SHIFT = 20` (`common-config.nix:1161`); the line numbers cited from `oom_kill.c` (202, 322-330, 643, 700/709) and from the driver (1109, 1205-1219, 1256-1276) are right.
  - The history gets an entry on the first run after the merge, because the set of measures changes (`history.py:171`). `table` and `measures_of` iterate `before.runs`, so the "Without a swap disk" rows lose only "does not shrink".
  - `ram_after` killed the program with data that do not shrink in all 21 runs, and `ram_before` killed its program twice per run, as `memory.md` and ADR 0019 say.
  - NixOS/nixpkgs#604564 exists, is open and has the stated title. The README note points nowhere into `claude_docs/`.
```

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted, important: `kernel_faults` has 8 unit tests in `modules/memory/benchmark/test_measures.py`, beside it as principle 4 asks, run by `test:unit`; each seen red, point 2 | rerun: `measures.py` imports with `benchmarks/` on the path; the tests red on `HEAD` and on 4 mutants, green with the change | held: `claude_docs/principles.md`, principle 4, "tests at the lowest level that can catch its failure", and principle 14: the doc gave a precedent as its reason |
| 2 | Accepted, important: `kernel_faults` fails when systemd says the program was killed and no line names it | rerun: `oom_kill.c:446-456` and `memcontrol.c:1554-1562` of v6.18.68; the 42 machines of the 21 logs whose program was killed all have its line | held: `claude_docs/principles.md`, principle 11, "No silent fallback: a missing fact is an error" |
| 3 | Accepted, important: the row names the three failures and what to do on each | rerun: `../CONTRIBUTING.md`, "When a Check Fails", row Benchmark (memory) | held: `claude_docs/principles.md`, principle 14, "What does a failure tell the developer to do next?" |
| 4 | To decide: which work renumbers is a choice between two sessions, which evidence cannot settle. Asked: "Chi cambia numero?", with "L'altro lavoro (Consigliata)", "Rinumero le mie" and "Chi va su main dopo". Answer of the user: "L'altro lavoro (Consigliata)": these stay 0019 and 0020, and the ADRs of `devops-analizza-labels-ai-review` take 0021 and 0022 before their `/consegna` | rerun: the decisions of both worktrees, 0019 and 0020 here at 08:57, there at 09:12 and 09:13 | work: each session numbered from its own worktree |
| 5 | Accepted, minor: the open point of `memory.md` says the timeout never fires in CI, and what the trial on a socket pair showed | rerun: the trial with the driver of the pinned nixpkgs, `TimeoutError: timed out` at `machine/__init__.py:1210` | |
| 6 | Accepted, minor: `signal.alarm` in the matrix of ADR 0020, with where it loses; the choice stays, with its reason | rerun: `driver.py:521` sets only `SIGTERM` | |
| 7 | Accepted, minor: ADR 0020 cites 57.0 s for the runs kept, and the failure of ty for a renamed `shell` | rerun: the units of the 21 logs, longest kept 57.0 s; the mutant typed `BaseMachine`, `missing-attribute` | |
| 8 | Accepted, minor: point 4 above names the open point removed; the incident report is not changed | rerun: `git show HEAD:monados/claude_docs/code/modules/memory.md` | |
| 9 | Accepted, minor: the line names the check and the timeout of the shell | rerun: `measures.py`, the kill of the shell ends in the `execute` of the program | |

### Rebuttal

None: no finding was rejected.

## Sources

Read on 2026-12-19:

- The repository at `0571be4`, with the changes of the worktree: `modules/memory/benchmark/`,
  `benchmarks/history.py`, `benchmarks/test_history.py`, `flake-modules/benchmarks.nix`,
  `scripts/test/unit`, `../tools/checks/config/python/ruff.toml`,
  `../tools/checks/scripts/python/check`, `../CONTRIBUTING.md`, `../README.md`,
  `../.github/workflows/monados-benchmarks.yml`, `docs/benchmarks/memory.md`,
  `benchmarks/results/memory.jsonl`, and the docs of `claude_docs/` named above.
- nixpkgs `23bf3288d87fd6d46b0f2ef6e7050b770839f5d6`, the pinned one, at
  `/nix/store/5q9z4gxizaxcifgzyvg7nzccqi2chxm5-source`:
  `nixos/lib/test-driver/src/test_driver/machine/__init__.py`, `driver.py`,
  `nixos/lib/testing/driver.nix`, `nixos/lib/test-script-prepend.py`,
  `nixos/modules/testing/test-instrumentation.nix`, `nixos/modules/config/system-path.nix`,
  `pkgs/os-specific/linux/kernel/common-config.nix`.
- From it: ty 1.4.0, Ruff 0.17.4, Python 3.14.10, and the package
  `nixos-test-driver-1.1` of this benchmark, built from the evaluation of
  `packages.x86_64-linux.benchmark-memory` with Nix 2.34.3.
- Linux v6.18.68, `gregkh/linux`, with `gh api`: `mm/oom_kill.c`, `mm/memcontrol.c`.
  systemd v262.2: `src/run/run.c`, read for the incident.
- The 21 job logs of the memory benchmark of monadOS up to 2026-12-19, fetched for the
  incident with `gh` 2.107.0.
- The checks of the monorepo: `task --dir .. check` and `task --dir .. test:unit`, with the
  tools their `mise.lock` pins.
- Not verified: listed under "Verified".
