<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Plan of the structure said with less, 2026-12-30

- Skill: /staff-pianifica
- Commit read: `5fa58570`.
- Area: Minimal, Modular, Bloat-free and Orthogonal of `README.md`, against the structure of the
  code: `monados/`, `../tools/`, `../scripts/` and the root.

## Summary

- The copies are in Bash: 12,346 of its 18,438 lines sit in blocks another script already has. In
  Nix, Go and Python few repeat: there the files are long, 18 past 800 lines, and 11 hold more than
  one topic.
- 1, 3, 4 and 5, in 14 commits, take about 5,000 lines away and lose no test and no behaviour. 6
  moves lines, and takes none away.
- First: 1, what only the AI needs leaves the code; 3, one `check` script for ten; 6a to 6d, the
  long files that nobody is changing now.
- The C++ checks stay (the user decided). The YAML formatter, 8,560 lines for 27 files, waits for
  the user.

## Gap

| Characteristic | State | Evidence |
| --- | --- | --- |
| Minimal | partial | 94 Bash scripts, 67% repeated (blocks of 8 equal lines); Nix 7.6%, Python 1.8% (of 5); Go, no clone of 60 tokens (`dupl`) |
| Bloat-free | done | used: every Go function (`deadcode`), every Nix file, all 136 options by name; one constant is not, `KEY` of `modules/disks/vm-test/server.py`. The C++ checks serve no file yet, by choice of the user |
| Modular | partial | a slice is one folder and one import (`tests/slices.nix`); 11 files past 800 lines hold several topics, against one file per topic (the user decided) |
| Orthogonal | partial | Ruff, Biome and `scripts/test/unit` each know where reports are kept |

- By hand where a library does it: the three Go programs use the standard library alone. Each of the
  17 scripts and services written in the modules is named by its doc; whether nixpkgs does one today
  was not compared.

## Conflicts

- One script for each benchmark is a choice of the user (`claude_docs/code/benchmarks.md`): 5 keeps
  the six, of 9 lines each, as `disks-server` is today.
- ADR 0111 rejected one script for `bootstrap`, `lock` and `outdated`: no copy changed since, so they
  stay out. Its driver, a module that moves alone, does not touch 3 and 4, whose scripts are in one
  module.
- The C++ checks: proposal 2 would have removed them. The user refused on 2026-12-30: `Taskfile.cpp.yml`,
  its scripts, its configuration, clang-format and clang-tidy stay, for they will be needed. Not to be
  proposed again.
- `../armorer/.mcp.json` stays where it is (the user decided, 2026-12-30).
- User's decision (ADR 0051): the old reviews stay, 25,856 lines, 87 files of 132 named by no living
  doc. Better practice: git keeps them.

## Dependencies

- 1, 3 and 4 touch `../tools/checks/`: one at a time, 3 before 4, which would rewrite its scripts.
- 5, and 6a to 6d, are independent.
- 6e to 6i wait for the work on the disks of a server; 6j for that on the limits of the boot; 6k for
  that on the role of the server.

## Plan

`P` is `claude_docs/reports/plans/2026-12-30-the-structure-said-with-less.md`. Every door is two-way
and every level normal: the pipeline runs these files, no deployment does. A row is one commit, under
1000 changed lines.

| # | What it delivers | Serves; costs | Before → after | Command |
| --- | --- | --- | --- | --- |
| 1 | Nothing in the code knows where reports are kept | Orthogonal; an attribute to know | 3 places → 0; no file renamed | `/implementa P 1` |
| 3a | One `check LANGUAGE DIRECTORY`: Bash, JS, JSON, Nix, Python, TOML | Minimal; a folder no longer holds its whole language | with 3b, 1,345 lines → 158 (run) | `/implementa P 3a` |
| 3b | Go, YAML, GitHub and C++, with its first refusal test | the same | the same | `/implementa P 3b` |
| 4a | One frame for `fmt` and `lint`, with JS and ADR 0167 | Minimal; a script is read with its frame | with 4b, 892 → 377 (run) | `/implementa P 4a` |
| 4b to 4i | JSON, Bash, Nix, Python, TOML, YAML, Go, C++, one each | the same | 3,198 → about 640 (inferred) | `/implementa P 4b`, and so on |
| 5a | `scripts/measure BENCHMARK`; `audio`, `boot` and `memory` call it | Minimal; one usage for six | with 5b, 1,264 → 440 (run) | `/implementa P 5a` |
| 5b | `network`, `disks` and `disks-server` | the same | the same | `/implementa P 5b` |
| 6a to 6k | One file, one topic: the table of 6 | Modular; about 25 lines of header a new file | files past 800 lines with several topics, 11 → 0 | `/implementa P 6a`, and so on |

### 1. What only the AI needs leaves the code

- `../tools/checks/config/python/ruff.toml` and `../tools/checks/config/js/biome.json` leave out
  `armorer/**/source/**`: 3,508 files, all kept with reports. `scripts/test/unit` leaves out
  `**/reports/**`, for one file.
- In their place that folder says it of itself, `* -check` in its own `.gitattributes`, and the scripts
  that list files leave out what Git says is not to check, for the format as for the lint: four scripts
  of a report turned `main` red for their look alone. Its test marks an invented folder.
- Tried: the lint reads the same files, 49 and 5, and the same 26 tests run.
- Runner-up: the file renamed, and `export-ignore`, which the folder has, read by the linters. It edits
  a report, and a folder kept out of the ISO would leave the linters in silence.
- `export-ignore` stays (ADR 0159): it lightens what every machine downloads.

### 3. One `check` for ten

- Nine scripts run `fmt --check`, then `lint` unless the format cannot be checked, and differ by 1 to
  25 lines; GitHub's calls `lint` alone. On the one script the refusal tests pass, and turn red once
  either half is taken away.
- C++ goes through it with the same words. It has no refusal test today: 3b writes one, whose
  `compile_commands.json` names its folder by its whole path, or clang-tidy skips the file.
- Runner-up: two `deps` of Task, no script, JSON in 180 ms, not 370. Rejected: the refusal tests would
  not see a half lost, and a `failfast` of the machine stops the second.

### 4. One frame for the linters

- Of each script 17 to 93 lines are of its language; about 190 are the frame: how it starts, its
  arguments, the list of files, the pinned tool. On JS and JSON, output and exit codes are the same on
  good files and wrong ones.
- A new pattern (principle 13): 4a writes ADR 0167. If it disappoints, 4b does not start.

### 5. One script for the benchmarks

- Five are one text, but for the name, the usage and what `disks-server` adds. The four tests of
  `scripts/test_bench.py` pass, once its setup copies `measure` too. It closes an open point.

### 6. One file, one topic

| # | File, lines | Topics and cut |
| --- | --- | --- |
| 6a | `installer/program/internal/installation/installation_test.go`, 1,385 | it tests `install.go` and `prepare.go`, not `installation.go`: `install_test.go`, `prepare_test.go`, and `fakes_test.go` for what 12 files share |
| 6b | `server_test.go` beside it, 1,042 | the copies, the stick and the passphrase go to `copies_test.go`, `stick_test.go`, `passphrase_test.go`, beside their sources |
| 6c | `modules/boot/seal-test.nix`, 1,892 | six: `seal`, `mirror`, `trial`, `retire`, `turn`, `halves`, of 150 to 345 lines, on 340 shared |
| 6d | `modules/network/benchmark/measures.py`, 843 | three: the cable, the radios, the page |
| 6e | `modules/disks/tests.nix`, 3,184, 97 tests | a folder `tests/`: `workstation` 594, `virtual` 118, `start` 452, `upkeep` 430, `layout-file` 359, `server` 1,052, cut again in the choice of the disks and their format |
| 6f | `modules/disks/vm-test/server.py`, 2,299 | each test takes its steps beside it (`read.nix`, `read.py`), 29 to 368 lines; 526 stay shared |
| 6g | `modules/disks/server.nix`, 875 | `server`, `start`, `upkeep`, `layout-file`: the names of 6e |
| 6h | `modules/disks/program/cmd/monad-disks/join_test.go`, 1,091 | what 14 files share goes to `trial_test.go`, the commands to `commands_test.go` |
| 6i | `modules/disks/benchmark/test_server.py`, 1,303 | the limits, with those of `server.py`, to `limits.py` and its test |
| 6j | `modules/boot/vm-test/steps.py`, 1,682 | as 6f: 88 to 409 lines a test, 323 shared |
| 6k | `installer/vm-test/steps.py`, 1,323 | as 6f: 55 to 673, 238 shared |

- One topic, so they stay: `replace_test.go`, `return_test.go`, `main_test.go` (one table, the faults of
  `status`), `guard_test.go`, `interview_test.go`, `health.go`, and `../scripts/ci/test_alert.py`.
- Why 6f: ten tests read `server.py` whole, and use 166 to 532 of its lines. CI gains little: of 47
  commits that changed it since 20 December, 6 changed only tests.
- A moved line counts twice in a diff, so under 1000 lines a commit moves one topic: 6e takes seven.
- The proof of a move: in Go, `go test -list` and each declaration, the same; in Nix, the names and
  values of the tests, and for 6g the same derivation of a server; in Python, the same syntax tree of
  each step; for 6c, the names of its cases. Its six parts were built alone, green, and the 131 names the whole test printed in 115 s are all among the 280 of the parts.
- The folders: no level is useless, but for those that Go, GitHub and mise ask for, and none needs
  another name. `modules/disks/` has 27 files side by side; 6e and 6g add two.
- A rule: in 6f, `scripts/test/test_slice.py` refuses a shared step that only one test uses, which has
  no false alarm. A limit of lines is left out: 7 of the 18 long files have one topic.

### The order

- 1 first: a rule of the user. 3 before 4. 5 and 6a to 6d beside them, on files nobody changes now.
- The strongest other order starts from 4, half of the gain. Rejected: it is the only one with a
  pattern to prove.

## Seen outside this area

- monados-prestazioni: `claude_docs/` and `.claude/` are 1.7 of the 6.0 MB each update downloads
  (`git archive`); no machine needs them.
- monados-server-largo: `modules/disks/server.nix` cut by topic, once its work ends.
- monados-ci: `../tools/maps/templates/workflows.tmpl`, 660 lines of rules in a template.

## To decide

Answered by the manager session, delegated by the user, on 2026-12-30, but where the user is named.

| # | Choice | Recommended | Answer |
| --- | --- | --- | --- |
| 1 | The proposals, in this order | yes | yes to 1, 3, 4 and 5; 2 refused by the user; 6 asked for by the manager session |
| 2 | How 1 closes the leaks: an attribute of its own, or a file renamed and `export-ignore` | the attribute | the attribute, for the format too, tested on an invented folder |
| 3 | The ADR of 4 | a number | 0167 |
| 4 | `monad-yamlfmt`, 8,560 lines: kept, or `yamlfmt` v0.21.0, which differs by 33 lines on the 27 files and loses the order of the keys, the quotes and the check of the meaning | replaced | waits for the user; it stays until then |

## Independent critique

- Level: normal, because it orders what is built next.
- Critic: `.claude/agents/critic.md`.
- Count: 8 findings: 8 accepted, 0 rejected, 0 to decide; 2 withdrawn after the rebuttal. Cost: 145,901 tokens, 3 minutes.
- Not read by a critic: proposal 6, written after its reply.

### Brief

Find what is wrong. Each finding with evidence anyone can rerun. Beside the bar: does the plan read the `README.md` as it is, no less and no more, and does its order hold?

The work: the draft of a plan, `claude_docs/reports/plans/2026-12-30-the-structure-said-with-less.md`, in the worktree `<repo>/monados` (paths in it start from there). "To decide" and "Independent critique" are not written yet.

What was asked: a plan, short, of at most five proposals, in order of value, each with the characteristic it serves, the one it costs, the measure before and the one expected, and the exact command that brings it into code, each commit under 1000 changed lines. The area: Minimal, Modular, Bloat-free, Orthogonal against the structure of the code (lines, files too long, folders and names, copies, code nobody uses, code written by hand where a library or nixpkgs does it, abstractions in excess), for `monados/`, `../tools/`, `../scripts/` and the root. No test and no behaviour may be lost. First among the proposals, whatever its size, goes what exists in the code only for the AI: nothing outside `claude_docs/`, `.claude/`, `../armorer/.ai-docs`, `.agents`, `.codex`, `CLAUDE.md` and `AGENTS.md` may be there only because an agent needs it. Other sessions look at bugs and tests, performance, CI and new options at the same time: what belongs to them takes one line.

Read first, whole: `CLAUDE.md`, the draft, `README.md` ("Design Characteristics"), `claude_docs/principles.md`, `.claude/skills/revisiona/checklist.md`, `claude_docs/decisions/README.md`, then the ADRs 0002, 0051, 0090, 0111 and 0159 and `claude_docs/topics/ci/checks.md`.

Rerun its numbers where you doubt them: `git ls-files` with `wc -l`, `../tools/checks/scripts/`, `../tools/checks/Taskfile.yml`, `scripts/bench/`, `scripts/test_bench.py`, `../tools/checks/scripts/test_refusals.py`. The tools of the project run through mise (`mise -C ../tools/checks which <tool>`).

Limits: change nothing in the working tree. A trial goes in a new folder of your own under `<scratch>/critic`, kept under 50 MB; never `/tmp` or `/run/user`. No `task check`, `task verify` or `test:unit`, no virtual machine, nothing longer than a minute; put `systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 timeout 60` before anything that could hang. No WebFetch. At most 400 words, in the shape of your definition.

### Reply

- Given: the draft plan, its bar and the worktree at `5fa58570`. Not given: the user's own words, or an author verdict. No full `task check` was run. Past 400 words, since nothing important is dropped.
- Tools: Read, Bash, WebSearch, SubagentHandback.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | Proposal 4 loses a test: `test_refusals.py` now runs `<lang>/check`, proving both halves are wired. Once it calls the halves itself, a Taskfile `check` that lost its `lint` stays green. | blocking (no test may be lost) | `test_refusals.py` `ROWS` (`"bash/check"`…); plan section 4, last line; checklist, "A check that is moved" | inferred | a named test that is red when one `deps` line goes |
| 2 | Proposal 4 loses "both always run": with `failfast` in the machine's `~/.taskrc.yml` or `TASK_FAILFAST=true`, a red `fmt` kills `lint`, and `failfast: false` in the Taskfile does not win. | important (principle 6) | Task 3.55.0, two `deps`, one failing at 0.2 s, one printing at 1 s: both print by default, only the first with either setting | reproduced | a repo setting that beats both |
| 3 | The order is not by value, as asked, and its reason is false: 2 is called "the most lines for one idea", but saves less than 3, 4 or 5. | important | the plan's table: 2 saves 824, 3 saves 935, 4 about 1,185, 5 about 2,730 | verified | a stated value other than lines |
| 4 | Proposal 1 gives `export-ignore` a second meaning: a code folder marked to shrink the ISO silently leaves Ruff and Biome too. | important (principle 11) | `installer/iso/repository.nix:14` tells people to add that mark; in a trial repo, `git ls-files -- ':(literal,attr:!export-ignore).'` drops the marked `.py` | reproduced | a test that refuses the mark outside working papers |
| 5 | Proposal 1 renames one file and drops the `reports` exclusion, so the next `test_*.py` kept with a report runs in `test:unit`; it also edits Armorer's old evidence. | important | `':(exclude,attr:export-ignore)'` in `LEFT_OUT` lists the same 26 tests today, with no rename | reproduced | a reason to refuse the attribute here but use it for the linters |
| 6 | 5a passes the 1000-line limit once its ADR is in. | important | the author's `proto_frame.py`, `git diff --shortstat`: +241 −756 = 997; ADRs 0111, 0122 and 0159 have 78 to 85 lines | reproduced; the ADR's size inferred | a smaller diff, or JS and JSON split |
| 7 | "Not in Nix or Go" is too strong: `modules/disks` and `installer/program`, 50,805 lines, were "not read line by line", and the plan shows no search for hand-written code that nixpkgs or a library replaces, nor for excess abstractions, both asked. | important | "Summary" against "Gap"; "Sources" lists only clone and dead-code tools | verified | that search and its result |
| 8 | "Nothing else found" omits the `export-ignore` machinery, which `.ai-docs` caused: the plan should name it and say why it stays. | minor | `install.go:53`, `scripts/iso/build:136`, `repository.nix:14`; ADR 0159, "Context" | verified | a need for it without `.ai-docs` |

One minor left out: "the four tests pass" in 2 holds only after the prototype edits the fixture of `test_bench.py`.

- Runner-up: one `check <language>` instead of `deps`. It costs 150 lines, but keeps the output order, the tested wiring and "both always run" on every machine, which answers 1 and 2.
- Right as it is:
  - `README.md` is read fairly: the four characteristics are its own, and no spec is stretched.
  - C++: 935 lines, no C++ file, no Taskfile includes it.
  - Benchmarks: 1,264 to 440 lines reproduced; the six names that `benchmarks/tests.nix` and `benchmarks.tmpl` read stay.
  - Ruff: 49 files left with the attribute; today it drops exactly the `source` files.
  - The YAML formatter (8,560) and the old reviews (25,856) are counted right.
  - ADR 0111 is respected; 3 before 4 and 5 holds.
  - 1 first follows the user's rule.

### Verdicts

The proposals had other numbers in the draft: its 2 is 5 here, its 3 was refused, its 4 is 3, its 5 is 4.

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted: one `check` in place of `deps` | run: without its `lint`, 16 cases red | `held:` `.claude/skills/revisiona/checklist.md`, "A check that is moved" |
| 2 | Accepted: it falls with 1 | run: with `TASK_FAILFAST=true` the second half never prints | `work:` a setting of Task on the machine |
| 3 | Accepted: ordered by the rule of the user, then by dependency | the table of the plan | `held:` `.claude/skills/staff-pianifica/SKILL.md`, "by dependency first, then by value" |
| 4 | Accepted: an attribute of its own | run: the same files listed | `work:` what `export-ignore` already means here |
| 5 | Accepted: `scripts/test/unit` reads it too, no file renamed | run: the same 26 tests | `work:` the same attribute |
| 6 | Accepted: one language a commit | the prototype, 997 changed lines before its ADR | `held:` `.claude/skills/revisiona/checklist.md`, "past 1000 changed lines" |
| 7 | Accepted: "Gap" says what was looked for; "Sources", what was not | no module required by the three `go.mod`; 17 scripts and services | `held:` `.claude/skills/staff-pianifica/SKILL.md`, "Evidence before opinion" |
| 8 | Accepted: named in 1 | ADR 0159 | — |

### Rebuttal

Finding 1 (blocking) is accepted, and 2 with it: your runner-up takes the place of Task's `deps`. No finding was rejected. The draft is rewritten in place, `claude_docs/reports/plans/2026-12-30-the-structure-said-with-less.md`; proposal 3 there is the old 4. Say whether the fix answers finding 1: withdraw it, or keep it with new evidence.

The fix: one `../tools/checks/scripts/check [--formatter PATH] LANGUAGE DIRECTORY`, 158 lines, runs `<language>/fmt --check`, then `<language>/lint`; both always run, and a red of either is a red. The nine `<language>/check` go. `test_refusals.py` keeps every row: a row `bash/check` runs `check bash .`, so the wiring of both halves is still under test.

Run in a scratch copy, prototype `<scratch>/proto_one.py`:
- `python3 -m unittest discover --start-directory tools/checks/scripts`: 2 tests, OK; `--start-directory tools/checks/scripts/toml`: 3 tests, OK, with the path of its script changed.
- The call of `lint` in `check` replaced by `true`: FAILED (failures=16).
- ShellCheck with every check on, and shfmt: clean.

Read only; at most 150 words, and nothing longer than a minute.

The critic:

**Finding 1: withdrawn. Finding 2: withdrawn with it**, since no `deps` of Task remains.

I reran your prototype in my own scratch copy; its `check` is byte for byte yours (158 lines).

| Trial | Result |
| --- | --- |
| Refusal tests as they are | 2 tests, OK |
| `lint` call replaced by `true` | FAILED (failures=16), as you said |
| `fmt` call replaced by `true`, which you had not tried | FAILED (failures=8): Bash, JS, JSON, Nix, Python, YAML and Go |

So losing either half is red.

- TOML has no row in `test_refusals.py`, but it now goes through the same tested script: better than before, when nothing tested `toml/check`.
- One wording to fix (minor): "both always run" is not exact. As today, a `fmt` that exits above 1 stops before `lint`; the usage text of the prototype says so correctly.

Not rerun: the three TOML tests, ShellCheck and shfmt. I did not review the rest of the rewritten draft.

## Sources

- The repository at `5fa58570`: `README.md`, `claude_docs/principles.md`, the register, ADRs 0002,
  0051, 0090, 0111 and 0159, the docs of the paths above.
- Run in `<scratch>`: Task 3.55.0; Git's `attr` pathspec; `yamlfmt` v0.21.0, `dupl` v1.1.0, `deadcode`
  of `golang.org/x/tools` v0.54.0; prototypes of 3, 4, 5 and 6c; a script of this run for the repeated
  blocks.
- Not verified: 6d, 6h and 6i, cut by their outline alone; the lines of 4c to 4i; the whole `task check` on the prototypes; `modules/disks` and
  `installer/program` read line by line.
