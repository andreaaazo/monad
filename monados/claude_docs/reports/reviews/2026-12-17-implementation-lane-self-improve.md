<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of lane-self-improve, 2026-12-17

- Skill: /implementa
- Cost: $6.10 at list price, 22 min, 36 requests; claude-opus-5-5 requests 36, input 4990, cache writes 5 min 207567, cache writes 1 h 248692, cache reads 6027335, output 92470; first prefix 49949, peak context 273270.
- Commit of `HEAD`: `e07aa6a04a4e210bb6c381e64c1b3e1bf3a5d031`, branch
  `lane/self-improve`, with the uncommitted changes of the lane below this one. `landed`
  holds nothing its base lacks, so the lane was not refreshed.

## Agreed

- Findings 1 to 7, 9, 10, 12 and 13 of
  `claude_docs/reports/reviews/2026-12-17-lane-self-improve.md`; finding 8 was fixed by
  that review. Its "To decide" 11: the user chose (a) on 2026-12-17, the planted cases of
  `claude_docs/checks` in a file beside it, with a cap of its own.
- Level: normal, at effort `high`: a change of a skill and of `claude_docs/checks`, whose
  failure is silent ("The level of a run" of `claude_docs/critique.md`), as the
  coordinator named it.

## Points

Every point is done, and a two-way door: text and scripts in git. Each "red" is
`claude_docs/checks` in a fresh clone of the tree with that one piece put back as it was
or taken out: exit 1, with the message named. Green is the same command in the working
tree: nothing printed, exit 0.

| Point | What changed | Red without it |
| --- | --- | --- |
| 11 | `claude_docs/checks-cases` holds the tables and the functions of the planted cases; `checks` sources it and ends each fault of a case with its name. 2373 lines of 2800 and 676 of 800; before, 2800 | 200 lines added to it: "876 lines, over 800". Run alone it exits 69. Nothing lost: the sorted lines of the two files against the old one, right after the move, differ only by its header |
| 1 | the view of `/lead-coordina` and its copy in `lead-allowlist` print the last `start` of each session name with its item, until a `drop` | the old view in both: "its view of the queue prints, on the planted ledger" |
| 2, 9 | `check_critiques` reads the lettered Count lines, and lets a design at full pass with `Plan` alone; the shape is in "The report" of `critique.md` | the old function: four cases, `Plan` alone, every mutant killed, a second critic with no evidence, or with no verdicts. Three more hold the exemption to full, to a design, and to no critic beside it |
| 3 | `parse_report` finds the gravity by its header, and a word off the scale fails | the third column again: three cases; the test of the word taken out: two |
| 4 | `due_lessons` refuses a digit or letter after the key | plain text again: "on lessons 1 and 12 with 12 applied" gives nothing |
| 5 | a run starts only at a command named as a folder of `.claude/skills/` | any command again: a planted `/model` cuts the run to $0.26 |
| 6 | `run_changed` keeps a fault when its line names a changed path, whole; `MISSING_PATTERN` is gone | the first path only: two of four planted faults lost; any substring: one too many |
| 7 | cases for `check_rows`, `check_shape`, `due_lessons` and `run_changed`, through `check_reports` | each one emptied: its cases fail |
| 10 | the reason of `lane-stop` tells a session that ships to report the fault, not fix it | none: words of a message |
| 12 | steps 3 to 6 of "A request" begin their lines again, same words | none: text |
| 13 | `check_lane_hook` returns when `lane.md` is missing | the guard taken out: "on a missing .claude/agents/lane.md" |

Two things follow from point 1, and are in the skill: an item is dropped once the user
has settled it, and before `claude rm` of its session, or its `start` line would read as
a crash at each start.

The docs of each path are in line: `README.md`, `critique.md`, `skills/learning.md` and
`skills/coordinator.md` of `claude_docs/`. ADRs 0112, 0114, 0116 and 0118, drafts of this
lane, are rewritten in place. No new ADR: the choice of the user on finding 11 changes
ADR 0118, whose Context now says it.

Seen, not agreed, not fixed, in the "Open points" of `claude_docs/skills/learning.md`: a
missing `lead.md` or `/lead-coordina` still stops the checks with status 70.

## Surface

None: nothing reaches a host.

## Rollout

None on a machine. The files of the coordinator count once they are on `main`; the queue
does not exist yet, so no line of it is read by the new view.

## Tasks

- `task check`: "all checks passed!", exit 0. `task test:unit`: 95 of 95, exit 0. Both
  after the last change to the code.
- ShellCheck and shfmt, pinned by `tools/checks`, with its configuration, on `checks`,
  `checks-cases` and the hooks: nothing.
- CI reads none of this but through the linters of the root.

## Verified

- Verified: each row above, in clones; a line taken out of the register, which
  `--changed` now prints; that the checks print nothing on the tree.
- Not verified: a real lane under the hook, a real coordinator on the view, a real
  mutation trial; that the coordinator follows the order of its ledger, held by words.

## Way back

Revert the change, or put back from `e07aa6a` and the earlier state of the lane the files
of "Points"; nothing outside git changes.

## Independent critique

- Level: normal, at effort `high`, because the change touches a skill and
  `claude_docs/checks`, whose failure is silent.
- Critic: `.claude/agents/critic.md`.
- Count: 10 findings: 9 accepted, 1 rejected, 0 to decide; 0 withdrawn. Cost: 212898
  tokens, 7 minutes, as its completion reports them.

### Brief

Find what is wrong. Each finding with evidence anyone can rerun.

The work: the fixes to findings 1-7, 9, 10, 12 and 13 of a review, and the split of its "To decide" 11, in the git worktree /home/andreaaazo/Dev/monad/.claude/worktrees/self-improve (no Nix code, no machine, no CI job: Claude's own skills, hooks and checks of monados). The whole diff of this change, and of it alone, is /home/andreaaazo/.claude/jobs/ed250910/tmp/critic-change.diff (the lane holds other uncommitted work, already reviewed: not yours). The state before it is the folder `before.*/repo` beside that file; the state after it is the worktree.

What was agreed: claude_docs/reports/reviews/2026-12-17-lane-self-improve.md (under monados/), "Findings" 1-7, 9, 10, 12, 13, each with its fix; 8 was already fixed; on 11 the user chose (a): move the planted cases of claude_docs/checks into a file beside it, with a cap of its own, so the script stays short and no check is weakened. Nothing else was agreed.

The bar, read whole: monados/claude_docs/principles.md; monados/.claude/skills/revisiona/checklist.md, its "Scale of gravity" included; monados/CLAUDE.md and monados/claude_docs/README.md for the rules on docs, ADRs and reports. The ADRs in force of the paths: 0103, 0111 to 0120 of monados/claude_docs/decisions/.

Look first where a failure is silent: claude_docs/checks (check_critiques, parse_report, check_rows, due_lessons, run_changed, cost_program and run_cost, planted, run_checks), then claude_docs/checks-cases, then the view of the queue in .claude/skills/lead-coordina/SKILL.md and .claude/hooks/lead-allowlist, then .claude/hooks/lane-stop, then the docs. Ask for each: was a line or a check lost or weakened in the split; does each fix do what its finding asked, on inputs its planted case does not hold (real replies in claude_docs/reports/ included); which case fails when it is reverted; what happens on bad, missing or hostile input; does it raise a false alarm that would hold every lane.

Fidelity of the docs: for each path the change touched, read its doc first (claude_docs/README.md, claude_docs/critique.md, claude_docs/skills/learning.md, claude_docs/skills/coordinator.md, ADRs 0112, 0114, 0116, 0118), write what it says the change does, then find where the code does otherwise. A doc that misleads the next session is a finding.

Settled by the user, not findings: one critic at the normal level; option (a) of finding 11; the items marked "Decided by: user" or "(the user decided)".

Rules: no WebFetch and no summary of the web; no long test (no task test, test:slice, test:host, test:iso, iso:build, no benchmark), and do not run task check nor task test:unit, which others run; write nothing in the working tree nor in another worktree: any trial goes in a copy under a `mktemp -d`. One run of claude_docs/checks takes about 8 seconds.

Reply as your definition says: your tools first, then the table with its header `| # | Finding | Gravity | Evidence | Sure | Refuted by |`, the gravity one of blocking, important, minor, the most serious first; then the runner-up, what is right, and what you could not verify.
### Reply

I was given the diff of this change, the state before it, the worktree, the agreed review and the bar. The brief held no verdict of the author. I was not given the implementation report that ADR 0118 names as proof, `2026-12-17-implementation-lane-self-improve.md`. It was not in `claude_docs/reports/reviews/` when I listed it.

Tools: Read, Bash, WebSearch, plus Yield and SubagentHandback from the harness. I did not use WebSearch.

All trials ran in copies under `/tmp/tmp.iTUpZTxhJZ`, left in place:
- `base`: the tree as I read it.
- `rep` and `repold`: the same planted reports under the new and the old `checks`.
- `mut.py` and `one.sh`: the mutants.
- `chg.sh`: the `--changed` trials.

I wrote nothing in a working tree. On the unmodified copy, `claude_docs/checks` and `--changed` both give rc=0, in about 8 s each. Paths below are from `/home/andreaaazo/Dev/monad/.claude/worktrees/self-improve/monados/`. To rerun a copy, use `/usr/bin/python3`: the mise shim refuses untrusted folders.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **The fix of finding 3 weakens the gate on grave findings: a blocking finding can now vanish where the old code caught it.** `parse_report` now keeps one gravity per key and the last table wins. Before, `reply_keys` held one entry per row, so each grave row was judged. With two tables numbered from 1 in one `### Reply`, a later `minor` overwrites an earlier `blocking`. That shape is real: `claude_docs/reports/reviews/2026-12-16-lane-ci.md` keeps two critics under one `### Reply` (tables at lines 319 and 349). Fix: keep the highest gravity per key, or fail on a key seen twice with two gravities, and plant the case. | important | Planted `2026-12-18-t-twotables.md`: table one has `1 blocking` and `2 minor`, table two has `1 minor`, and the verdicts hold row 2 only. Old `checks`: `finding 1, blocking in its reply, has no row in the verdicts`. New `checks`: nothing. With `check_rows` forced on the real `lane-ci.md`, the old code prints six such lines and the new code three. | reproduced | the new `checks` naming finding 1 on that report |
| 2 | **A truthful full-level `/implementa` report can still fail, so the fix of finding 2 (blocking) is only half done.** Every row of every reply now needs a gravity of the scale, mutation trials included. The rule "gives each killed mutant the gravity minor" stands only in "The report" of `claude_docs/critique.md`. The bullet that tells what a trial returns ("Subagents") says only "in the table of the critic, with the test that failed or 'survived'". `.claude/skills/implementa/SKILL.md`, which sends the author to "Subagents", says nothing of it. A trial that writes `-` or `killed` fails. The reply may not be edited, so the message sends the author to run the subagent again. The same holds for a trial of `/sre-indaga` whose table of hypotheses has no gravity. The planted case hides this, because its mutant already says `minor`. Fix: exempt `M` rows and trial replies, or put the rule in the brief of the trial. | important | Planted full report with `- Count M: 0 findings: 0 accepted, 0 rejected, 0 to decide; 2 killed` and gravities `-` and `killed`: `finding M1 has the gravity "none" in its reply ... ask its critic again`, and the same for M2 with `"killed"`. Planted `/sre-indaga` report with `### Reply A` and the columns `#, Hypothesis, Result, Evidence`: `finding A1 has the gravity "none"`. | reproduced for the checks; inferred that a trial omits the gravity, since no real one has run | text in the brief of the trial that asks for a gravity on killed mutants |
| 3 | **The view still loses a started item when the next one takes the same session name, which is the normal case for increments.** The name is `<lane>-<skill>`, so increments 1 and 2 of a design share it. Suppose increment 1 crashes between `start` and dispatch while increment 2 waits with `lane`. The start then tells the user about 1 and goes on to "each open item". No session runs in the lane, so 2 can start, and its `start` line deletes the line of 1. After that no allowed command shows item 1, and a second restart has lost it. The agreed fix asked for "the last `start` line of each session name", so the code does what was agreed, but the loss of finding 1 remains in this case. Fix: delete an older `start` line only once its session was seen or its item dropped, or forbid a start under a name whose earlier start is unsettled. | important | Ledger `queue boot slot /implementa increment 1`, `queue boot lane /implementa increment 2`, `start 1 boot-implementa`, `start 2 boot-implementa`, through the `awk` of the skill: only `start 2 ... increment 2` is printed. With `drop 2` added, nothing is printed, rc=0. | reproduced for the view; inferred that the coordinator starts 2 before 1 is settled | a rule of the skill that holds the items of a lane while a crashed start in it is open |
| 4 | **`--changed` still drops a fault whose cause file is not named in its line, so the class of finding 6 stays open.** The agreed fix works for the allowlist, whose message names both files. These messages name only the victim: a line removed from the register, or an area changed in it, is printed under the ADR; the shape of the lane hook changed in `checks` is printed under `lane.md`. The turn ends with rc=0 and the landing finds the fault. Every lane with an ADR edits the register, so this is a common path. `claude_docs/skills/learning.md` ("under whatever file they are printed") reads as if the class were closed. Fix: name `claude_docs/decisions/README.md` in the two register messages, and the source file in the others. | important | In a committed copy, the row of 0110 removed from `claude_docs/decisions/README.md`: whole checks rc=1, `...0110-...md: no line in the register`; `--changed` rc=0, empty. Area of 0110 changed there: rc=1 against rc=0. `Stop:` changed in `LANE_HOOKS_SHAPE` of `checks`: rc=1 against rc=0. The old code missed these too. | reproduced | `--changed` printing one of the three |
| 5 | **The gates of finding 7 are proven alone, not where they are called.** `check_gates` calls `check_shape`, `check_rows` and `check_critiques` directly. If `check_reports` or `run_checks` stops calling them, every real report goes unchecked and nothing turns red. The new wrapper `planted` is also one point that silences all the planted tables: emptied, the checks stay green, where before each table was called on its own. Two other additions have no case: the suffix that keeps a planted fault in `--changed`, and the 800-line cap. "Open points" of `learning.md` admits only the missing `- Cost:` line and the sums of `--metrics`. Fix: run one planted bad report through `check_reports`, and one known-red case through `planted`. | important | Each mutant gives rc=0 and no output: `check_rows` not called in `check_reports`; `check_shape` not called; `check_critiques` not called in `run_checks`; `check_reports` emptied; `planted` emptied to `:`; `planted` without its suffix; `CASES_LIMIT` never compared. | reproduced | a case red on one of them |
| 6 | **A full design passes with a line that says `Plan` did not run.** `PLAN_LINE_PATTERN` is `^- Plan\b`, so `- Plan: it did not run` skips the table of verdicts. The old code stopped it. A design that nobody read then passes as "Plan alone ran". Fix: ask for the counted form, `N options`. | minor | Planted `designs/2026-12-18-t-notrun.md`, level full, `- Plan: it did not run`. New: nothing. Old: `a critique with no table under "Verdicts"`. | reproduced | the checks failing on that report |
| 7 | **A second numbered table in a reply, or an unescaped pipe, now fails the report with the wrong advice.** A table such as `# / Trial / Result` with more rows than findings gives the gravity "none". A pipe inside backticks, in a cell before the gravity, shifts the column. Both say "ask its critic again", which costs a run, when the finding itself is sound. No real report triggers it today. Fix: read only tables that have a Gravity column, and fail when a reply has none; name the pipe in the message. | minor | Planted `t-secondtable`: `finding 2 has the gravity "none"`. Planted `t-pipe`, with a cell holding `a \| b` unescaped: `finding 1 has the gravity "b"`. The old code printed nothing on either. | reproduced | both reports passing |
| 8 | **An item started under two names leaves a line that no `drop` removes.** `from[$3]` keeps only the last start, so the first line stays in the view for good and reads as a crash at each start. The skill asks to queue the item again instead, so it takes a slip of the coordinator. | minor | `queue boot slot /implementa x`, `start 1 boot-implementa`, `start 1 boot-implementa-2`, `drop 1 done`: the view still prints `start 1 boot-implementa`. | reproduced | the view printing nothing there |
| 9 | **ADR 0114 was rewritten without saying so.** Its Decision now gives the view a new rule, on an ADR "Decided by: user". "The register" of `claude_docs/README.md` asks that the Context of a draft rewritten in place "says what changed and why". ADR 0118 does it in this same change; 0114 does not name the review or the lost item. | minor | `claude_docs/decisions/0114-*.md`: the diff touches only the Decision and the Risks, and its "Context" has no line on the change. | verified | a line of its Context on the view |
| 10 | **The new clause of the hook covers `/consegna` only.** `/revisiona` run in a lane is still told to "Fix each one", while its skill says "Change no code". `learning.md` says the main checkout protects both skills, then names only the one that ships for a lane. The agreed fix named only the session that ships, so this is a gap left, not a deviation. | minor | `.claude/hooks/lane-stop`, the text of `block`; the opening of `.claude/skills/revisiona/SKILL.md`; "The hook of the lanes" in `claude_docs/skills/learning.md`. | inferred | a real review in a lane that ends without an edit when the hook blocks |

- Runner-up: for the view, keying by item rather than by session name. Print every `start` whose item has neither a `drop` nor a handled end, and let `seen` carry the number of the item. The output then grows only with unsettled items, not with each item ever queued, which was the reason given against the wider form. It closes 3 and 8 together, and it needs no `drop` before each `claude rm`. Its cost is one more field in the `seen` command and in the allowlist.

- Right as it is:
  - The split lost nothing. Comparing each function body before and after, every moved one is identical, except `plant_transcripts`, which gains the `/model` line. The only lines gone are those the fixes replace.
  - A missing or broken `checks-cases` fails loud: rc=70 when it is deleted or has a syntax error, in both modes where I deleted it. A `die` inside a planted case also gives rc=70 through the pipe.
  - These reverts each turn a case red: the two Count patterns, the `Plan` exemption and its three conditions, the gravity by header, the gravity word, the lesson key, the skill names of `--cost`, the missing `lane.md`, and both boundaries of `--changed`.
  - `check_rows`, `check_shape`, `due_lessons`, `run_changed` and `check_critiques`, each emptied, turn a case red.
  - No false alarm on real replies. With `check_rows` forced on every report of the tree that holds reply rows, no gravity fault appears, and `2026-12-17-implementation-lane-ci.md` is now read correctly.
  - Finding 9 is fixed: `Count: 0` with `Count A: 1` is judged, for a missing table and for missing evidence.
  - Finding 4 is fixed: `#12` no longer closes `#1`.
  - Finding 5 is fixed. The transcripts of this PC hold `/resume`, `/exit` and `/clear` in the same record as the skills, and only folder names of `.claude/skills/` now start a run.
  - The view of the skill and the one of the allowlist agree, and a missing queue still exits non-zero.
  - Steps 3 to 6 of "A request" have their lines back, with the same text.
  - `shellcheck` 0.12.0 with `--external-sources` prints nothing on the two files and the two hooks. I did not run it through the repo's own task.
  - Sizes: `checks` 2354 of 2800, `checks-cases` 652 of 800.

- Not verified: `task check` and `task test:unit`, as told; a real lane under the hook; a real mutation trial; how long the board keeps ended sessions, which decides how often a finished item reads as a crash.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted | a number in two tables keeps the graver gravity; its planted case is red with the last one winning | check: a finding left out, then a minor one of its number |
| 2 | Accepted | the bullet of the mutation trial in "Subagents" of `critique.md` asks its brief for a gravity, minor when killed; the reply of a trial with no Count line owes none, and its case is red when it is judged | check: a trial of hypotheses with no gravity |
| 3 | Accepted | its ledger run through the view: the crashed item shows until `start 2`, then only increment 2; the skill now starts no item of a lane whose crashed item is not settled. By words: a view keyed by item is another design, kept as the runner-up in ADR 0114 | bar: "At the start" of `/lead-coordina`, with no case, since none can be seeded in the checks |
| 4 | Accepted | the two messages on the register name it, and `--changed` prints the line of 0110 taken out, exit 1; the rest, a fault that names only its victim, is an open point of `learning.md` | work: the text of two messages |
| 5 | Accepted | the cases now go through `check_reports`, and a case runs `planted`: `check_rows` or `check_shape` not called, `planted` emptied or with no suffix, each red. The calls in `run_checks` and the ceilings stay proven by trial, an open point of `learning.md` | check: the cases through `check_reports`, and the one of `planted` |
| 6 | Accepted | the line Plan needs "N options"; its case is red with any line | |
| 7 | Accepted | a table with no Gravity is read only when the reply holds no other; the message names the unescaped pipe. A case for the first, red when it is always read | |
| 8 | Accepted | a second `start` of an item takes the line of the first; the ledger holds it, red without it | |
| 9 | Accepted | the Context of ADR 0114 names the review and the lost item | |
| 10 | Rejected | not agreed, as it says itself; and `/revisiona` does fix what the checks print: its skill ends with "run `claude_docs/checks` from `monados/`, and fix what it prints" | |

### Rebuttal

None: the one rejected finding is minor.

## Sources

- The repo on `e07aa6a` with the changes of the lane, read on 2026-12-17: the review above,
  `claude_docs/checks`, the hooks, `/lead-coordina`, the principles, the checklist, and the
  docs and ADRs named in "Points".
- `tools/checks`: its configuration of ShellCheck and the rules of its script for shfmt.
- The trials, in clones under the job folder of this session, on 2026-12-17.
