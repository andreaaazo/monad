<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Quality audit of the two server roles, 2027-01-01

- Skill: /qa-analizza
- Commit read: `312be0a7`; CI from 2026-12-25 to 2027-01-01 12:00 UTC. Baseline: `2026-12-30-disks-boot-installer-network-ssh.md`.

## Summary

- Of 534 faults seeded, a unit test sees 336, a machine alone 62, other checks 11, **nobody 125**. Of these
  93 are held in `main`, 10 do no harm, 22 are left.
- Two causes: a shared setting compared on the workstation alone; a cloud assumed from the home.
- 100 of 130 promises are held.
- Worth the most: what the roles share on each (in), each program called in its `PATH` (in), the cloud on a cloud machine.

## The suite

| Level | Count | Time | Where |
| --- | --- | --- | --- |
| Small and medium, 97% | Go 1129, Nix 586, Python 560, 30 builds | the slower job 453 s, 729 on 1 January | beside each part; `Test` |
| Large, 3% | 51 slices, 3 hosts, 2 of the ISO, 7 benchmarks | 43 minutes, 10 more of queue | CI, monadOS |

## Measures

Evidence in `source/2027-01-01-the-two-server-roles/`; the baseline in brackets.

- Faults, `survivors.csv`. Picked by hand, about 190 run, the rest read: no rate to set beside the 90%
  of the baseline.
- Flaky: 23 of 6,801 jobs, 0.34%; a run of monadOS is red by chance 23 times in 100 (inferred). `flaky.csv`.
  #572 was the test, cured by #589; #573 the product and its wait, by #669; #580 the product, by #600.
  `installer-cut-start`, red 3 times of 167 with no issue, was the product, by #675.
- A pull request that changes a test waits 30.8 minutes; `installer-repair` ends last, 14 times of 14.
- Twice: monadOS repeats 21,560 of the 107,311 machine minutes of a week; its 9 reds were chance or network.
- Coverage: not measured.

## Traceability

`traceability.csv`: 130 rows, 100 held, 18 partly, 10 missing. "Held" is a test that exists, not one that is green.

- Cloud: memory at rest; a panic or a start that fails; a service with its port; a dead mount; `sudo` broken; the PC lost;
  sockets and kept paths.
- Home: in within two minutes; `sudo` after a repair. Both: a damaged block on one disk.
- Fixes, `fixes.csv`: 31 of 35 are red when taken back; `cd7ffcca` in part.

## Scorecard

Level, then the baseline's:

1. Strategy 3, 3: each level in CI; `Gate` lifted for windows, user's decision.
2. Critical paths 2, 3: the cloud.
3. Effectiveness 2, 3: a fifth unseen.
4. Flakiness 2, 2: counted, owners by hand.
5. Speed 2, 2: slower.
6. Hermeticity 3, 3: four tests read the true clock.
7. Data 3, 3: the driver sets what a server lacks.
8. Contracts 2, 3: `layout.json`, older data.
9. Regression 3, 4: 31 of 35, by hand.
10. Techniques 2, 3: no fuzzing.

## Proposals

Matrices in `proposals.csv`. Each is a two-way door, undone by a revert.

### 1. The cloud's promises on a cloud machine

- A panic, no key, no `sudo`, a service with its port, a dead mount, wrong keys from a `/48`, two copies of the metadata.
- Before, by reading alone: four promises of S8, S9 and S12 never tried there; of eight faults, one red in a machine, two by
  chance, five green. No run shows those five green.
- After: each of the five, seeded alone, is red by its own words (`trials.csv`).
- 520 lines, 14 minutes of machine, M.
- Runner-up, the unit tests of proposal 2: five of the eight, none of the four promises. Steps in the jobs of today: one of 18
  minutes (ADR 0140).
- In: #702 and #708.

### 2. What the roles share, on each role

- In: #631, #633, #636, #654, #679. They hold 67 of the 125; #686, by another's hand, 9.
- Runner-up, a machine of each role, 8 minutes each.

### 3. Two checks before a merge

- In: #663, types of each driver and words waited for, 6 s: three of the night's nine breaks, one false alarm in 547 commits.
- The flag that a unit test did not know had its check, 8 s: nobody waited for it.
- Runner-up, one CI run on the sum of a window: seven of nine, no code; the manager session works so now.

### 4. What one program writes, read by the other

- Nix's `layout.json` read by the test of `monad-disks`, each key by its place; the program goes on ignoring a new one.
- Before, a key renamed on one side: green; after: red, tried on layouts written by hand. 120 lines, S.
- Runner-up, a schema: one more file, no proof that both follow it.
- In: #747; eight keys that nobody read are gone.

### 5. The tests of a server without the workstation

- Five jobs hold the closure of a workstation, NVIDIA's driver too. 15 lines, S.
- Before: setup and build, 201 to 317 s of each job; after: 168 to 242, some 75 s less, in one run and with the other cuts of the
  day; two of the five save under a minute.
- Runner-up, as it is: nearer to the ISO, which `least` tries.
- In: #748.

## Next

- Fuzzing of the answers of a rented server, a guest's errand, EFI lists.
- `hear` takes the journal for the screen (`test-instrumentation.nix`).
- The records of the first release that installs a server, kept for later programs to read (B1).
- SSH, and an update, with no memory or no room left.
- The fake of the installer answers by a random prefix (`fakes_test.go:261`).
- QEMU with `io_uring` in `installer/vm-test/server.nix` may lose a start.
- The 22 of `survivors.csv`, `start/S15` and `wayback/W03` first.

## Already the best

- The random stories of `internal/halves`; who enters; `Gate`, red on a skipped job.

## To decide

The manager session answered for the user, who decides the two open:

- 1,200 words? Yes.
- Two lines for "Tests" of `.claude/skills/revisiona/checklist.md`? Both:
  - "A test framework may give by itself what the code under test should give, as a word of the kernel, a longer limit or a log on
    the screen: the test takes it away, or waits for a value that only ours has."
  - "A fact that more kinds of deployment share is compared on each of them: compared on one, the others lose it unseen."
- ADR 0188, thirty equal runs: at today's chance they take some 210. Recommended: drop the count. Open.
- ADR 0054, "Revisit when" past one chance red a month: 23 in three days. Recommended: keep it, as all 21 causes are cured. Open.

## Independent critique

- Level: full, because an audit of every dimension of the suite of two roles.
- Critic: `.claude/agents/critic.md`, two as auditors, one on the proposals.
- Count: 29 findings: 29 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 614,873 tokens, 22 minutes.
- Word for word, with the paths of the PC as `<repo>`, `<scratch>`, `<state>` and `<gh>`.

### Brief A

````text
You are one of two independent auditors of a test suite. The work you attack is the suite itself, not a diff.

Read first, in <repo>/monados (read only): `CLAUDE.md`, `claude_docs/principles.md`, `claude_docs/sources.md`, `claude_docs/code/tests.md`, `claude_docs/code/tests/vm.md`, the sections "## Tests" and "## Scale of gravity" of `.claude/skills/revisiona/checklist.md`, the ADRs in force of the tests and of `ci` by the register `claude_docs/decisions/README.md` (at least 0051, 0054, 0106, 0114, 0127, 0128, 0143, 0149, 0166, 0175, 0188, 0190). Then the inventory, the measures, the sources and the scale: `<scratch>/audit/inventory.md`, and the evidence it names.

Audit dimensions 1, 2, 3, 4 and 5 of that file, for the two server roles first. For each dimension return its level (0 to 4, by the scale) and what is wrong, each finding with evidence anyone can rerun (`file:line`, a command and its output, a run of CI, a source with its version). Check the measures too: sample at least eight rows of the faults of different areas and three of the traceability, and say which you believe wrong. Say what the measures do not see.

Limits: read only, no virtual machine, no `task check`, `verify` or `test:*`. Each `nix build`, evaluation or compile goes by `<state>/room.sh <command>`, and the PC is full: prefer reading. `gh` only reads: <gh> . Nothing in ~/.ssh, ~/.config, ~/.cache. No WebFetch.

Reply in English in the shape your definition gives, findings numbered A1, A2..., under a heading `### Reply A`, the five levels in one table first, at most 600 words (a blocking or important finding is never dropped). End with a line `- Count A:`.
````

### Brief B

````text
You are one of two independent auditors of a test suite. The work you attack is the suite itself, not a diff.

Read first, in <repo>/monados (read only): `CLAUDE.md`, `claude_docs/principles.md`, `claude_docs/sources.md`, `claude_docs/code/tests.md`, `claude_docs/code/tests/vm.md`, the sections "## Tests" and "## Scale of gravity" of `.claude/skills/revisiona/checklist.md`, the ADRs in force of the tests and of `ci` by the register `claude_docs/decisions/README.md` (at least 0042, 0050, 0106, 0114, 0143, 0149, 0179, 0182). Then the inventory, the measures, the sources and the scale: `<scratch>/audit/inventory.md`, and the evidence it names.

Audit dimensions 6, 7, 8, 9 and 10 of that file, for the two server roles first. For each dimension return its level (0 to 4, by the scale) and what is wrong, each finding with evidence anyone can rerun (`file:line`, a command and its output, a run of CI, a source with its version). Look hard at: the fakes of the Go programs (`installer/program/internal/installation/fakes_test.go`, `modules/disks/program/cmd/monad-disks/*_test.go`), what the instrumentation of the NixOS test driver hides of a real machine, real clocks and sleeps in tests, the names that two programs or a program and a script type of each other, an update from the data of an older release, parsers of input from outside with no fuzzing or property test. Check the measures too: sample five fixes of `fixes.csv`.

Limits: read only, no virtual machine, no `task check`, `verify` or `test:*`. Each `nix build`, evaluation or compile goes by `<state>/room.sh <command>`, and the PC is full: prefer reading. `gh` only reads: <gh> . Nothing in ~/.ssh, ~/.config, ~/.cache. No WebFetch.

Reply in English in the shape your definition gives, findings numbered B1, B2..., under a heading `### Reply B`, the five levels in one table first, at most 600 words (a blocking or important finding is never dropped). End with a line `- Count B:`.
````

### Brief

````text
You are the independent critic of the draft of a quality audit: its five proposals, the measures and the traceability they rest on. Find what is wrong. Each finding with evidence anyone can rerun.

The work, whole, in <scratch>/report/ : `2027-01-01-the-two-server-roles.md` (the draft; "To decide", "Independent critique" and "Sources" are not written yet, on purpose) and `source/` (`proposals.csv`, `survivors.csv`, `traceability.csv`, `fixes.csv`, `flaky.csv`). The code of proposal 1 is in two branches, `test/promises-of-the-cloud` and `test/faults-of-the-cloud`; that of the trial that proves it in `trial/faults-with-the-tests-of-today` and `trial/faults-with-the-new-tests` (read them with `git diff origin/main...<branch>` in the repository). Proposals 2 and 3 are in main already (#631, #633, #636, #654, #663, #679).

The request, as it was given to the audit (by the session that stands in for the user): "The tests of monados, servers and cloud first. Does each promise of the two server roles have a test that goes red without it? Seed faults in the guarantees that an optimisation could take away: persistence, discovery of a damaged block, copies, encryption, a right start after a fault, the way back, SSH that comes back, the least that an update keeps free. Say which faults nobody sees. Then the tests that are red by chance (issues 572, 573, 580 and the incidents), the time of each, and what runs twice. On 2027-01-01 five machine tests broke while merges outran the CI, and one unit test did not know a new flag: what would have said so within a minute, at low cost?"

Repository, read only: <repo>, its folder `monados/`. Read first, whole: `CLAUDE.md`; `claude_docs/principles.md`; `claude_docs/README.md` ("Limits", "Reports", "An argued choice"); `.claude/skills/qa-analizza/SKILL.md` ("Role and bar", "Precedence", "Phase 5", "Report"); `.claude/skills/revisiona/checklist.md` ("Scale of gravity", "Tests"); the ADRs in force of the areas of the proposals by `claude_docs/decisions/README.md` (at least 0051, 0053, 0054, 0106, 0140, 0143, 0188, 0190, 0249). The evidence of the measures: <scratch>/out/<area>/report.md and `faults.csv`, `out/history/report.md`, `out/minute/report.md`.

Questions: does each proposal do what was asked, no less and no more? Does the evidence hold when you read it again? Is an option missing, or a mark in a matrix wrong? What does each proposal break, lose or hide that the draft does not say? Do the new machine tests really observe the fact they name, on a machine that goes through the changed code, and would each of the eight faults of the trial turn red the job it names? Are the numbers of the draft those of the sources? Is the count of what closes each survivor true where you sample it (at least eight rows, in main)?

Limits: read only, no virtual machine, no `task check`, `verify` or `test:*`. Any `nix` evaluation or build goes by `<state>/room.sh <command>`, and its queue is over an hour: prefer reading. Every other command of yours that could grow runs under `systemd-run --user --scope -q -p MemoryMax=2G -p MemorySwapMax=0`; never glob /nix/store. `gh` only reads: <gh> . Nothing in ~/.ssh, ~/.config, ~/.cache. No WebFetch.

Reply in English in the shape your definition gives, findings numbered 1, 2..., under a heading `### Reply`, at most 400 words (a blocking or important finding is never dropped), with a last line `- Count:`.
````

### Reply A, B and that of the proposals

````markdown
### Reply A

- Given: the suite, `inventory.md` and its evidence, at 312be0a7. Not given: a machine, a coverage number, or any rerun of a seeded fault. I checked the faults by reading their code and tests. The worktree changed while I read it, so lines are at 312be0a7 unless I say otherwise. Over 600 words, because no important finding is dropped.
- Tools: Read, Bash, WebSearch (not used), SubagentHandback.

| Dimension | Level | Baseline | Why |
| --- | --- | --- | --- |
| 1 Strategy | 2 | 3 | Every level has a task and a CI job, but on 1 January the gate did not hold (A1) |
| 2 Critical paths | 2 | 3 | 27 of 130 promises are not held, mostly of the cloud |
| 3 Effectiveness | 2 | 3 | About a fifth of the faults go unseen, and the measure is by hand |
| 4 Flakiness | 2 | 2 | Issues open by themselves, but have no owner |
| 5 Speed | 2 | 2 | Slower than the baseline |

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| A1 | The gate is lifted for each batch of merges, so tests run after the merge, if at all. `Gate` left the live ruleset 20 times on 1 January, while `.github/settings.json` declares it. | important (`stable` still needs both gates) | `gh api repos/{owner}/{repo}/rulesets/27803603/history`, then each version; 67 of the last 100 pull requests merged within 10 minutes of opening | verified | A recorded choice of the user to lift it |
| A2 | `main` has had no finished CI run since the one started at 02:57 UTC; 60 were cancelled since 31 December 12:00. Reds pile up: #571 covers over 45 merges. | important | `gh run list --workflow ci.yml --event push`, read at 12:30 UTC | verified | A finished run on a later commit |
| A3 | The cloud is the least tested role. Nobody tests a panic, a service, a lost PC, wrong SSH attempts or memory at rest there. | important | `modules/boot/tests.nix:274,312` use the home server; `modules/ssh/vm-test/steps.py:438` floods at home only; `roles/benchmark/machines.nix` has no cloud | verified | A cloud test of any of these |
| A4 | The cloud's disk arguments are compared by nobody: AES-128, or a single copy of the metadata, stays green. | important | `modules/disks/tests/virtual.nix:60-140` never reads `extraFormatArgs` or `extraArgs`; faults E01, C2 | verified by reading; the runs are theirs | A unit test red on E01 |
| A5 | Tests evaluate one role and the promise covers three: DNS over TLS and `minsources 2` can be lost on the home server alone. | important | `modules/network/tests.nix`: both tests use `machine { }` | verified | The same tests over `onEachRole` |
| A6 | Some assertions follow the code. The guard's tests use its own `interval`, so 20 s in place of 1 passes. The 10 minutes are read from the option's default, never from a role. | important | `guard_test.go:189,248,504`; `modules/boot/tests.nix:392` | verified | A literal in each |
| A7 | The 110 "nobody" count is not 110 gaps. At least 10 are the same fault twice (C16/D03, C17/Q3, C22/room08, C06/C2, C14/S34, W11/room01, W10/room02, Q2/room34, P29/room39, NC3/P24). Six more are called harmless or without effect by their own rows or report (R2, N13, NC1, NC2, S03, H05). | important | `out/*/faults.csv` | verified | – |
| A8 | Some "seen" and "held" verdicts are too kind. Damage S1 counts as seen by a machine, yet its row says green on 160 days of 365, and the trace says it survives. S6b is "held", yet its note says a heavier entry passes: it is partly. | important | `damage/faults.csv` S1; `trace.csv` R10, S6b | verified | – |
| A9 | "Held" means a test exists, not that it is green. S18a cites 119 MiB, while `Benchmark (server)` was red; S7c rests on `update-alone`, red in the same run (#626 merged since, its effect not checked). | important | run 53128946257, 08ce6bd3 | verified | A green run of both |
| A10 | The unit tests are no fast check. `Test (programs)` took 878 s of its 900; `test_copy.py` takes 512 s on a loaded PC. The split of #602 had no run yet. | important | run 53127974147; `history/report.md` §1; `ci.md`, "Open points" | verified; 512 s is theirs | Three green runs under 600 s |
| A11 | Flaky tests have a date and a count, but no owner: #571, #573 and #531 have no assignee. `installer-cut-start`, a suspected product fault, has no issue by their report. | important | `gh issue view` | verified; the last is theirs | An owner on each |

Two minor findings left out.

**Sample of the measures**
- Survivors, 11 read, all agree: E01, C2, C19, F01, F02, W01, W08, D05, NC3, room25, room34. room25 looks cured at cefa86c8 by #608 (`not_listed` in `tests/sizes.py`).
- Seen, 4 read, all agree: F15, P07, S8, W18.
- Trace, 6 read: S4b, S12d, M1 and C7 right; S6b and S18a wrong, as above.

**What the measures do not see**
- The faults were picked by hand, and about 310 of 499 were only read. So the rate is no probability, and cannot be set against the baseline's 90%.
- They date from 312be0a7: count the survivors again on today's `main`.
- No real hardware. The test driver also hides the console level, the device timeout and the journal on the console (`start/report.md`).

- Runner-up: keep the gate off during a burst. `stable` needs `Gate` and `monadOS Gate`, so no machine gets an untested commit, and a pull request that changes a test waits 31 minutes at the median. It loses on diagnosis: a red then covers dozens of merges. One CI run on the combined branch keeps most of the speed.
- Right as it is:
  - `Gate` fails on a failed, cancelled or skipped job.
  - The second run of a Nix test is logged, alone and under a memory cap.
  - Flaky issues do not close on a green run.
  - The totals of 499 faults and 130 promises add up.
- Count A: 11 findings: 0 blocking, 11 important, 0 minor listed (2 left out).
````

````markdown
### Reply B

- Given: the suite, `inventory.md`, its evidence and the bar. Not given: any verdict. The worktree changed while I read it, with uncommitted edits by others.
- Tools: Read, Bash, WebSearch, SubagentHandback.
- Not run: my one trial (fuzzing of two parsers, a detector for B6) never got a turn in the room within 540 s. Nothing below rests on it. No finding is "reproduced" by me.

Paths start from `monados/`.

| Dimension | Level | Why |
| --- | --- | --- |
| 6 Hermeticity | 3 | locks, shuffled Go, synctest; real clocks remain |
| 7 Data, fakes | 3 | built in code; the fakes are permissive |
| 8 Contracts | 2 | no older release, no shared layout schema |
| 9 Regression | 3 | 31 of 35 killed, but measured by hand; nothing in CI enforces it |
| 10 Techniques | 2 | random stories in CI; no fuzzing, no migration test |

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| B1 | No test updates from an older release's data: the "older" archive in `update-remote` is a symlink to the newest, so a changed record would break first on the owner's server. Open since two audits. | important | `modules/boot/vm-test/remote.nix:125`; `git diff monados-20261229.f828230857b8 HEAD -- modules/disks/program/internal/sets/read.go`: the read record gained ten fields, `moved`, `waits` and `ended` among them | verified | a test that reads a record written by a released tag |
| B2 | The test driver sends the whole initrd journal to the console, so `hear` passes when the owner's screen shows nothing. | important | nixpkgs 0a961f2b `test-instrumentation.nix:134-139`, `:252`; `hear` in `modules/boot/vm-test/steps.py:197`; `out/start/faults.csv` P01: `StandardOutput = "kmsg"` removed, seen by nobody (the audit's run) | verified | a VM test red without that line |
| B3 | Nix writes `layout.json` and Go reads it, with no shared schema: each side's test types its own copy. Go ignores unknown keys and zeroes missing ones; only the system's members are required. A renamed key shows only in a machine, if there. | important | `modules/disks/program/internal/sets/health.go:170-182`; `cmd/monad-disks/main_test.go`, `declared`; `modules/disks/tests/layout-file.nix`; `DisallowUnknownFields` appears once in the Go code, in `schema_test.go:74` | verified | a unit test that gives Nix's layout to `Declared` |
| B4 | Nothing fuzzes what comes from outside: the output of a rented server, a guest's errand, EFI lists, md superblocks. I found no crash by reading the last two. | important | `grep -rn 'func Fuzz' --include=*_test.go .`: none; `installer/program/internal/remote/network.go:150`, `modules/folder/program/internal/tunnel/guest.go:66`, `installer/program/internal/firmware/firmware.go:161` | verified; the harm is inferred | fuzz runs that find nothing, kept as seeds |
| B5 | Tests judge on the real clock: some fail on a loaded runner, others across midnight, since the expected day is read apart from the one the program prints. | minor | `installer/program/internal/command/command_test.go:65-67` (4 s); `modules/boot/program/cmd/monad-boot/restarts_test.go:110`; `modules/folder/program/internal/meet/meet_test.go:303`; `internal/restore/restore_test.go:388` | verified; no red seen | a fixed clock there |
| B6 | The installer's fake answers by the first matching prefix of a Go map, whose order is random. `MendCloud`'s tests hold two answers for one command; both pass today. | minor | `fakes_test.go:261`; `cloud_test.go:288` with `cloud_mend_test.go:170`; path `prepare.go:109` | verified by reading | one matching prefix per command |
| B7 | The fake's `Run` succeeds for any program or flag, so a wrong one passes wherever the test does not compare the whole list. | minor | `fakes_test.go:191-209`; partial checks at `enroll_test.go:177`, `:190` | verified | whole lists compared everywhere |

- Measures: I read six fixes of `fixes.csv` against the code: `9d93f519`, `6f75351f`, `649ce6ae`, `cd7ffcca`, `a68228ee`, `dcb9eca3`. I opened the cited tests of `9d93f519`, `6f75351f` and `a68228ee`, and they hold. For `cd7ffcca` I saw the unlock in `ask`, not its missing test. For `649ce6ae` and `dcb9eca3` I saw only the commit and nearby code. I reran none. "Killed" hides the level: `08e6b0c7` is caught only in a machine, and `6f75351f` by a literal equal to the setting.
- Runner-up: for B1, keep no old data, since no real server exists yet and most records are rebuilt when unreadable. It loses at the first real install.
- Right as it is:
  - `update-cloud` sets `vm.panic_on_oom = 0`, so its `oom_kill 0` check can fail.
  - `questions.json` is one file, read by Nix and Go.
  - A random story replays from its seed.
  - Accessibility and visual tests: not judged.
- Count B: 7 findings: 0 blocking, 4 important, 3 minor; none left out.
````

````markdown
### Reply

- Given: the draft, its five CSVs, the area reports, and the four branches. "To decide", "Independent critique" and "Sources" are not written yet. No machine and no Nix ran here: reds and greens below are read, not reproduced. This reply runs past 400 words, since no important finding was dropped.
- Tools: Read, Bash, WebSearch (unused), SubagentHandback.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | Proposal 1's "before: eight faults green in each machine" is false: the scrub fault (`unhealed = "4"`) is already caught in main, so the trial "with the tests of today" will show a red. | important | #661 (`d7357fd4`) is an ancestor of that trial. `modules/disks/vm-test/read.py` wants "a full scrub met blocks that no copy repairs", `scrubbed.py` `loses_a_file` the same. `survivors.csv` S13b says closed by #661. | verified | `disks-read` and `disks-scrubbed` green on `trial/faults-with-the-tests-of-today` |
| 2 | Two more of the eight were never recorded as survivors: the audit marks `--recursive` and `O_SYNC` as seen by a machine, by inference or timing, so "before" is at best five sure greens. | important | `out/persistence/faults.csv` P01 and P21, `out/start/faults.csv` P07, `out/wayback/faults.csv` W07: all `vm`. None is in `survivors.csv`. | verified | `boot-parts` and `test:host` green in the same trial, more than once for `O_SYNC` |
| 3 | The matrix of proposal 1 undervalues unit tests: they hold five of the eight, not four. At mark 2 they total 250 and beat the chosen 225. | important | `--recursive`, `-m single` and the panic words: #631. sshd's `network-online`: #636, `waitsForANetwork`. Scrub code: `scrub_test.go:140`. | verified; the mark is a judgement | one of these five tests green with its fault |
| 4 | An option is missing: extend the existing jobs, without `update-cloud-faults`. That new job, about 13 minutes, is the only machine for one fault of the eight, the panic words, which #631 already holds. The other seven fall to existing jobs. Its real gain (S8f, S9b, S12b, S12d) has no seeded fault. | important | `out/vmboot/report.md`, "Cut in pieces"; trial diff; `roles/tests.nix`, `restarts` | verified | a seeded fault that only `update-cloud-faults` turns red |
| 5 | "After: eight red" is stated as a result, but the trial has not run. All eight faults also sit in one tree, so a job can be red for another's fault; counting red jobs proves nothing without each cause. | important | `gh run list` is empty for both trial branches | verified (no run); inferred (masking) | logs where each named job fails on its own assertion |
| 6 | Proposal 3 says its runner-up was "refused with ADRs 0053 and 0190". They say the opposite: both describe `main` as taking only a branch up to date, and 0053 rejects dropping that. | important | `proposals.csv`; ADR 0053 "Context", "Rejected"; ADR 0190 "Decision" | verified | an ADR that refuses it |
| 7 | Proposal 3 omits the option that sees all nine breaks, one run on the sum of the works, and does not say that the unit test with the unknown flag, asked about by name, is not caught by #663. | important | ADR 0271 "Options"; `out/minute/report.md` sections 2 and 5, row 8 | verified | a line of the draft that says so |
| 8 | The flaky tests asked for by number are missing from the text. So is `installer-cut-start`, red 3 of 167, suspected product: fast data unmounted for 15 minutes. `flaky.csv` is stale too: #600 is merged, #573 and #580 are closed. | important | draft "Measures", "Next"; `out/history/report.md` section 1; `gh issue view`; #618 is a trial of that fault | verified | a line naming each, with its state and owner |
| 9 | Two ADR conditions met by these measures are not put to the user. ADR 0188's 30 equal runs come 5 times in 100, after some 210 runs. ADR 0054 is to be revisited past one chance red a month; 23 came since 30 December. | important | `out/history/report.md` sections 2 and 4; ADR 0188 "Rejected"; ADR 0054 "Revisit when"; checklist, "Blast radius" | verified; slices' share of the 23 not counted | both in "To decide" |
| 10 | "The works of the day hold 92" counts what is not in main: #605 is open (room41), four rows wait on #702 and #708, two name only "the benchmark of each role at rest". In main: 85. | important | `closed_by` counted; `gh pr view 605` | verified | those merged before the report |
| 11 | Proposal 4 does not say whether the program or only a test refuses an unknown key. In the program it is a product change, not "tests alone", and contradicts the design in main: "An older version ignores new fields of `layout.json`". | important | `health.go:193`; `reports/designs/2027-01-01-what-disks-and-boot-offer.md`, "Plan" | verified (text); inferred (effect) | the words "in the test alone" |

Three minor findings left out.

- Runner-up (proposal 1): unit tests, plus the steps added to `boot-parts`, `update-running`, `update-restarted`, `ssh`, `cloud-uefi` and `test:host`. By reading, all eight faults are seen, in seconds or a few minutes, with no new job.
- Right as it is:
  - By reading, each of the eight faults reaches an assertion on its own fact; `ownWords` rightly removes the driver's `panic=1`.
  - The third start does show a missing `--recursive`.
  - Matrix sums are right; 534, 336, 63, 124, 66, 101, 17 and 10 match the sources.
  - Sixteen survivor rows sampled in main hold: cloud C14, C17, C18; damage C2; E01; N8; persistence P29; S2; F03; E05; NC3; W12; capacity P20, P21, P23, P25.
- Count: 11 findings: 0 blocking, 11 important, 0 minor listed (3 minor left out).
````

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1 | Accepted as a fact, no defect: the user lifts `Gate` for windows; strategy stays at 3 | the mandate of the day; `.github/settings.json` | `work:` a choice of the user |
| A2 | Accepted: proposal 3 names one run on the sum of a window | `gh run list --workflow ci.yml --event push` | `work:` the day of the many merges |
| A3 | Accepted: proposal 1 | #702, #708 | `bar:` a fact that more kinds of deployment share is compared on each of them |
| A4 | Accepted: the arguments of the cloud's disk are compared | #631, faults E01 and C2 red | `bar:` the same line |
| A5 | Accepted: over `onEachRole` | #636 | `bar:` the same line |
| A6 | Accepted: the times of the guard as numbers | #633 | `held:` `.claude/skills/revisiona/checklist.md`, "Tests" |
| A7 | Accepted: ten doubles joined, ten rows marked as no harm | `survivors.csv` | `work:` the lists of twelve hands |
| A8 | Accepted, after the critic of the proposals had read: S1 goes to nobody, 125 for 124, and #631 holds it; S6b to partly | `survivors.csv`, `traceability.csv` | `work:` the same |
| A9 | Accepted: "Traceability" says so | the draft | `work:` the word "held" |
| A10 | Accepted: speed stays at 2 | run 53127974147 | `work:` the split is #602 |
| A11 | Accepted: each of the four has its cure and its author | "Measures"; `flaky.csv` | `held:` `.claude/skills/qa-analizza/SKILL.md`, "Role and bar" |

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| B1 | Accepted: in "Next", at the first release that installs a server; no such machine exists today | `modules/boot/vm-test/remote.nix:125` | `held:` `claude_docs/principles.md`, 10 and 17 |
| B2 | Accepted: in "Next"; the panic words are read without the driver's own in #708 | `test-instrumentation.nix:134-139` | `bar:` a test framework may give by itself what the code under test should give |
| B3 | Accepted: proposal 4 | `modules/disks/program/internal/sets/health.go:193` | `held:` `claude_docs/principles.md`, 3 |
| B4 | Accepted: in "Next" | no `func Fuzz` in the tree | `work:` no crash found by reading |
| B5 | Accepted: "Scorecard", 6 | `installer/program/internal/command/command_test.go:65` | – |
| B6 | Accepted: in "Next" | `fakes_test.go:261` | – |
| B7 | Accepted, minor: no work | `fakes_test.go:191` | – |

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted: "Before" says that `disks-read` is red | #661; `survivors.csv`, S13b | `work:` a work entered while the draft was written |
| 2 | Accepted: two of the eight may be red by chance, and "Before" says so | `persistence` P01 and P21, `start` P07 | `work:` the choice of the eight |
| 3 | Accepted in part: they hold five of the eight, and the text says so. The mark stays 1 of 3, as they see none of the four promises, five facts of twelve; at 2 they would win, 250 to 225. They are in already, so nothing is lost by it | `proposals.csv` | `work:` the matrix |
| 4 | Accepted: the option is in the matrix; one job would pass the 15 minutes of ADR 0140 | `proposals.csv` | `held:` `.claude/skills/qa-analizza/SKILL.md`, "Phase 5" |
| 5 | Accepted: "expected", and each red by its own assertion | `gh run list` is empty for both branches | `held:` `claude_docs/critique.md`, "verified, reproduced or inferred" |
| 6 | Accepted: the rule of `main` is the option "as it is" | ADR 0053, "Rejected" | `work:` two ADRs read wrong |
| 7 | Accepted: the option is in the matrix, the flag in the text | `out/minute/report.md`, row 8 | `held:` `.claude/skills/qa-analizza/SKILL.md`, "Phase 5" |
| 8 | Accepted: each named with its state | "Measures" | `work:` the request of this run |
| 9 | Accepted: both are in "To decide" | ADR 0054, "Revisit when" | `held:` `.claude/skills/revisiona/checklist.md` |
| 10 | Accepted: 88 in `main`, with S1 of A8 and the two that the benchmark of each role at rest holds; 5 by works then open, #732, #702 and #708 | `survivors.csv` | `work:` the count |
| 11 | Accepted: "refused there alone" | `health.go:193` | `work:` a word left out |

### Trials

The five faults of proposal 1, in `trials.csv`: each alone in a copy of the code, with the new tests, on the PC. Left out:
by reading, `disks-read`, red before this work, and the panics not synced and the old root with subvolumes, red before by
chance.

### Rebuttal

None: nothing blocking, and nothing rejected.

## Sources

Read on 2027-01-01:

- The repo; GitHub Actions and the ruleset of `main`, by `gh api`.
- nixpkgs `0a961f2b` (its test driver); nix-unit 2.35.1; Go 1.27.5.
- "Software Engineering at Google", chapters 11, 12, 14, 23, `abseil/abseil.github.io@e9e24835`.
- Not verified: the tests of before on the five faults; #631 and #636, red on their last text; the faults only read.
