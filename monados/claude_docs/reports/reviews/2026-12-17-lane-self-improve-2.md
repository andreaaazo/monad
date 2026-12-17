<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of lane-self-improve, 2026-12-17

- Skill: /revisiona
- Cost: $3.24 at list price, 7 min, 21 requests; claude-opus-5-5 requests 21, input 2500, cache writes 5 min 148857, cache writes 1 h 145020, cache reads 2215338, output 44042; first prefix 49675, peak context 169598.
- Commit of `HEAD`: `e07aa6a04a4e210bb6c381e64c1b3e1bf3a5d031`, branch
  `lane/self-improve`, with its uncommitted changes. Read: the fixes of
  `claude_docs/reports/reviews/2026-12-17-implementation-lane-self-improve.md` alone, as
  the difference between the state its author saved before them and the working tree. The
  rest of the lane passed the first review.

## Verdict

- **Not ready.** Nothing blocks, and both blocking findings of the first review are
  closed. Two important ones are neither fixed nor written as open points (1 and 2);
  two are minor. Nothing is left to decide.
- Level: normal, with one critic: the user's choice of 2026-12-17.

## Findings

"The gate" is the part of `claude_docs/checks` that reads the reply of a critic and fails
when a grave finding, blocking or important, has no verdict or no lesson.

1. **A grave finding can still vanish from a report with no word.** Important,
   reproduced, found by both; the second form by the critic alone.
   - Where: `parse_report`, the rows set aside in `loose`, `claude_docs/checks:1465`;
     `REPLY_ROW_PATTERN`, `:172`.
   - What breaks, in two forms. A table with no column Gravity is ignored when another
     table of the same reply has one, or when the header names its critic in a form other
     than `- Critic A:`. The old code caught a blocking finding there, so this is a loss,
     made by the fix for a second table of trials. And a row numbered `**1**` is not read
     as a row: an old hole, of the class finding 3 of the first review asked to close.
     `claude_docs/critique.md`, "The report", says the checks fail on a row with no
     gravity, which is not so here.
   - How likely: low. The 36 tables of critics in the reports all have the column, and
     `critic.md` asks for it. But nothing would tell when one does not.
   - Fix: compare the number N of each line `Count: N findings` with the rows read in its
     reply, and fail when they differ. It closes both forms. Tried on the 30 such lines of
     the reports: 24 equal; five replies hold no table of that shape, and one critique
     counts two rounds in one line. All are dated before the gate applies. Leave out
     `- Count M:`, whose N counts survivors only. Plant both forms.
   - Not the critic's two fixes. N against accepted, rejected and to decide would fail a
     truthful report whose finding is split into 1a and 1b, as two reports are. The
     gravity `none` read as unknown misses a row left out of the verdicts.
2. **The hook of a lane lets a new slice end its turn with no doc.** Important,
   reproduced, found by the critic.
   - Where: `run_changed`, `claude_docs/checks:1287`, against `check_slices`, `:527`.
   - What breaks: the fault names the folder, `modules/zeta: no doc in …`, and the changed
     path is `modules/zeta/default.nix`, so `--changed` drops it. The landing finds it. It
     is the class of finding 6 of the first review, and the open point of
     `claude_docs/skills/learning.md` covers only a line that names another file. The old
     code missed it too.
   - Fix: keep a fault when the path its line starts with is a folder that holds a changed
     path. Only that path, not any folder named in the line, or a fault that says where a
     doc should be would match every change of the docs. Plant it.
3. **A true line `Plan` that wraps before its count fails the report.** Minor, reproduced
   on the pattern, found by the critic.
   - Where: `PLAN_LINE_PATTERN`, `claude_docs/checks:80`, matched on one line of text.
   - What breaks: a design at full must write "N options" on the first line. The message,
     "a critique with no table", does not name the line at fault. It fails loud, and the
     template passes.
   - Fix: match the item with its continuation lines joined, as `parse_items` does.
4. **The definition of `drop` leaves out its two new uses.** Minor, verified, found by the
   critic.
   - Where: `.claude/skills/lead-coordina/SKILL.md:136`, against `:204` and
     `:323`.
   - What breaks: a coordinator that reads the definition alone leaves ended items in the
     view, which read as crashes at the next start, and go to the user.
   - Fix: add "the user settles its crash" and "its session is about to be removed".

Right as it is: the view of the queue, on five ledgers of this review (a crash, an
increment that waits, an item queued again before and after its `drop`, an unknown
number); `--cost` on seven real sessions of the lane, each started at its skill; the
split of the checks, where every function moved is the same; the order of steps 3 to 6.

## Doors

None: every change is a two-way door, text and scripts in git. Nothing reaches a machine,
so no surface of a host changes.

## Since the last review

Of `claude_docs/reports/reviews/2026-12-17-lane-self-improve.md`:

| Finding | Now |
| --- | --- |
| 1 blocking, the queue hides a started item | fixed |
| 2 blocking, a true full report fails | fixed; finding 3 here is what remains |
| 3, the gravity read from the third column | fixed for one table; finding 1 here |
| 4, lesson 12 closes lesson 1 | fixed |
| 5, `--cost` starts again at any command | fixed |
| 6, a fault printed under another file | fixed for files; finding 2 here |
| 7, four gates with no case | fixed; that the checks call each gate is an open point |
| 8, the template of the verdicts | fixed in that review |
| 9, a second critic hidden by the first | fixed |
| 10, the hook and `/consegna` | fixed |
| 11, the ceiling of the checks | done as the user chose, (a): 2373 lines of 2800, 676 of 800 |
| 12, steps 3 to 6 | fixed |
| 13, a missing `lane.md` | fixed; the same for `lead.md` is an open point |

## Tasks

- `task check`: "all checks passed!", exit 0. `task test:unit`: 95 of 95, exit 0.
- `claude_docs/checks`: nothing, exit 0, before this report and after it.

## Independent critique

- Level: normal, at effort `high`, because the user chose it on 2026-12-17, below the
  level of the rule.
- Critic: `.claude/agents/critic.md`.
- Count: 6 findings: 5 accepted, 1 rejected, 0 to decide; 0 withdrawn. Cost: 152400
  tokens, 3 minutes, as its completion reports them.
- The reply arrived before the draft of this report was written. The reviewer had
  reproduced the first form of finding 1 by then, and no other finding.

### Brief

Find what is wrong. Each finding with evidence anyone can rerun.

The work: the fixes made to the git worktree /home/andreaaazo/Dev/monad/.claude/worktrees/self-improve (its folder monados/) after a first review, and what they touched. No Nix code, no machine, no CI job: Claude's own skills, hooks and checks of monados. The rest of the lane passed that first review and is not yours.

How to read it:
- /home/andreaaazo/.claude/jobs/fad72ca3/tmp/rest.diff : the fixes to every file but the checks, before against after (about 500 lines);
- /home/andreaaazo/.claude/jobs/fad72ca3/tmp/checks-by-function.diff : the fixes to claude_docs/checks, which was split into claude_docs/checks and claude_docs/checks-cases, compared function by function (about 990 lines); a function moved with no change does not appear;
- the state before: /home/andreaaazo/.claude/jobs/ed250910/tmp/before.TqkB/repo/monados ; the state after: the worktree. Open only the lines you need.

What was asked: claude_docs/reports/reviews/2026-12-17-lane-self-improve.md, its "Findings" 1 to 13, each with its fix. 8 was fixed in that review. On 11 the user chose (a): move the planted cases of claude_docs/checks into a file beside it, with a cap of its own. What the author says was done: the sections "Points" to "Way back" of claude_docs/reports/reviews/2026-12-17-implementation-lane-self-improve.md, claims to test, not evidence. An earlier critic already read a first form of these fixes: its findings and what was done for each are in "Independent critique" of that same report; do not repeat one that is closed, but say so when the fix written for it does not hold.

The bar, read whole: claude_docs/principles.md; .claude/skills/revisiona/checklist.md, its "Scale of gravity" included; CLAUDE.md of monados. Then, only the parts you need: claude_docs/README.md, claude_docs/critique.md, claude_docs/skills/learning.md, claude_docs/skills/coordinator.md, and ADRs 0103, 0111, 0112, 0114, 0116, 0118 and 0120 of claude_docs/decisions/.

Look first where a failure is silent: check_critiques, parse_report, check_rows, due_lessons, run_changed, cost_program, planted and check_reports in claude_docs/checks; then claude_docs/checks-cases; then the view of the queue in .claude/skills/lead-coordina/SKILL.md and .claude/hooks/lead-allowlist; then .claude/hooks/lane-stop; then the docs. Ask of each: does the fix do what its finding asked, on inputs its planted case does not hold, the real reports of claude_docs/reports/ included; was a check lost or weakened; what happens on missing, malformed or hostile input; does it raise a false alarm that would stop every lane or every report; which case fails when it is reverted.

Fidelity of the docs: for each path the change touched, read its doc before its code, write what the doc says the change does, then find where the code does otherwise. A doc that misleads the next session is a finding.

Settled by the user, not findings: one critic at the normal level; option (a) of finding 11; every item marked "Decided by: user" or "(the user decided)".

Rules: no WebFetch and no summary of the web; no long test, and do not run task check nor task test:unit, which another session runs; write nothing in the working tree nor in another worktree: each trial goes in a copy under a `mktemp -d`. One run of claude_docs/checks takes about 8 seconds. Be brief: at most the ten findings that matter most, and stop after about eight minutes.

Reply as your definition says: your tools first, then the table with its header `| # | Finding | Gravity | Evidence | Sure | Refuted by |`, the gravity one of blocking, important, minor, the most serious first, no unescaped pipe inside a cell; then the runner-up, what is right, and what you could not verify.

### Reply

I was given the two diffs, the state before, the worktree, the review with its findings 1 to 13, the implementation report with its earlier critique, and the bar. I was not given a real lane under the hook or a real coordinator. The brief held no author verdict. I read the report's "Points" as claims to test.

Tools: Read, Bash, WebSearch, plus Yield and SubagentHandback from the harness. I did not use WebSearch.

All trials ran in copies under `/tmp/critic2.RUIhgb`, left in place. `base` is the tree as I read it, and `claude_docs/checks` prints nothing there (rc=0, 8 s). The other copies are `g` (my cases in place of `GATE_CASES`, written by `mk.py`), `o` and `n` (the same planted reports under the old and new checks), `r` (real reports forced through the gates) and `s` (the `--changed` trial). I wrote nothing in a worktree. Paths below are relative to `/home/andreaaazo/Dev/monad/.claude/worktrees/self-improve/monados/`.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **A grave finding still escapes when its table has no Gravity header and another table of the same reply has one. The old checks caught one form of this.** `parse_report` sets aside rows with no Gravity column and judges them only if no table of that reply has one (`! -v scaled[...]`). `check_rows` then reads the verdict's gravity as `none`, which is neither empty nor grave, so it passes. This is the side effect of the fix for finding 7 of the earlier critique. `claude_docs/critique.md` ("The report") says the checks fail "on a row of a reply with no gravity of the scale", which is not true here. The same silence occurs with `- Critic A:` above an unlettered `### Reply`, because `judging[A]` never matches `loose[first]`. Fix: in `check_rows`, treat gravity `none` on a verdict row as unknown. I tried it: it catches both accepted forms, and the only existing case it disturbs is "a table with no column Gravity", which then gets two messages, so merge them. A row left out of the verdicts needs finding 2's fix. | important | Report `2026-12-18-wide.md`: table one is `#, Finding, Weight` with `1, a, blocking`; table two has Gravity with `2 minor`; both are Accepted with no lesson. Old checks: `finding 1, accepted and blocking in its reply, has no lesson`. New checks: nothing. In `g`, "first table no gravity, left out", "... accepted no lesson" and "critic A, reply unlettered no gravity" all print nothing. | reproduced | the new checks naming finding 1 on `wide` |
| 2 | **A reply row whose number is not bare is skipped without a word, and the total that would reveal it is never read.** `REPLY_ROW_PATTERN` accepts only `1` or `A1`. A row written `**1**` is dropped, so a blocking finding can be missing from the verdicts. `- Count: 2 findings: 1 accepted, 0 rejected, 0 to decide` also passes, because the "N findings" total is not compared with its parts. An indented table is skipped too. The old checks had the same hole, but it is the class finding 3 of the review asked to close ("a brief cannot turn the gate off"). Fix: fail when N differs from accepted + rejected + to decide. This also exposes the left-out form of finding 1. | important | In `g`: "bold number blocking left out", "count total differs" (5 findings, 1 accepted) and "indented table" print nothing. `2026-12-18-bold.md` is silent under both old and new. Over the 19 full Count lines in `claude_docs/reports/`, 17 add up and 2 do not (`9 findings: 9 accepted, 0 rejected, 1 to decide` and `14 findings: 13 accepted, 1 rejected, 1 to decide`). | reproduced | the checks naming the bold row or the wrong total |
| 3 | **`--changed` passes a new slice that has no doc, so the class of finding 6 stays open for directories.** `check_slices` prints the folder, `modules/<slice>: no doc in ...`. `run_changed` compares with changed files, and `modules/zeta` followed by `:` never equals `modules/zeta/default.nix`. `each_doc` does not help either, since it falls back to `modules.md`, which the lane did change. The open point in `claude_docs/skills/learning.md` covers only faults that name "only its victim"; here the line names what the lane added. The landing still catches it, but ADR 0112 promises it at the end of the turn. The old code missed it too. Fix: also accept a named path that is a parent folder of a changed path, and plant it. | important | In `s`, on a committed base: add `modules/zeta/default.nix` and its row in `claude_docs/code/modules.md`. `claude_docs/checks`: `modules/zeta: no doc in claude_docs/code/modules/`, rc=1. `claude_docs/checks --changed`: nothing, rc=0. | reproduced | `--changed` printing that line |
| 4 | **A truthful full-level design can still fail if its Plan line wraps.** `PLAN_LINE_PATTERN` needs "N options" on the first physical line, while `parse_items` joins continuation lines for the same item. Reports wrap near 88 columns, so any wording that names the subagent before its count fails with `a critique with no table under "Verdicts"`. That message does not point to the Plan line. The template's own wording puts the count early and passes, so this needs an author who writes more. It is a remnant of blocking finding 2. Fix: match on the joined item. | minor | In `g`, "plan wrapped": `- Plan: the built-in Plan subagent at effort medium, on the brief below, gave`, then `  2 options, 1 choice`. Output: `a critique with no table under "Verdicts"`. | reproduced | that report passing |
| 5 | **A Plan that gave nothing still exempts a full design from its verdicts.** `[0-9]+ options?` accepts 0, so `- Plan: 0 options, it failed` passes as "Plan alone ran". Finding 6 of the earlier critique was closed by asking for "N options", and this is the input that fix does not hold. A Plan that ran and truthfully found 0 new options is legitimate under the template, so the count cannot tell the two apart. Fix: have the line state that it ran, or fail on a Plan line that reports a failure. | minor | In `g`, "plan zero options", a design at full: nothing printed. | reproduced | the checks failing on it |
| 6 | **`/lead-coordina` gives two definitions of `drop`.** "The commands" says a drop is written "when the user withdraws it or a later line replaces it". The change adds two more uses, after the user settles a crashed item and before `claude rm`, and states them only in "At the start" step 6 and the end of "A result". A coordinator that follows the definition leaves finished items in the view, and they read as crashes at the next start. Fix: add the two uses to the definition. | minor | `.claude/skills/lead-coordina/SKILL.md`: the paragraph that opens "The queue, the root `.claude/queue`", against step 6 and the last bullet of "A result". | verified for the text; inferred for the behaviour | the definition naming the two uses |

- Runner-up: for the gates, read the reply strictly instead of tolerantly. Require one table per `### Reply`, with bare numbers and the Gravity header, and fail on any other numbered table. It closes 1 and 2 with less code than `loose`, `scaled`, `judging` and `unscaled`, and `.claude/agents/critic.md` already fixes that table. Its cost is the false alarm the earlier critic found on a second table of trials, which would need another heading. For the view, I agree with the earlier runner-up (keyed by item), which is already recorded in ADR 0114.

- Right as it is:
  - Finding 1 of the review: the view shows a started, undispatched item until its `drop`. It held on a renamed session, a retry under the same name, a start with a wrong number, and the drop of an old item after its name was reused.
  - Findings 2 and 9: lettered Count lines are read. `Count: 0 findings` above a blocking row is caught on a measured report.
  - Finding 3 for a single table: the column is found by its header, and an escaped pipe in a cell does not shift it.
  - A gravity that a later table lowers or garbles keeps the graver value.
  - Finding 4: by reading, the lookahead separates `#1` from `#12`, and its case covers it.
  - Finding 5: by reading, only folder names of `.claude/skills/` start a run, and the planted `/model` covers it.
  - Finding 10: the clause is in the reason of `lane-stop`, and the hook still blocks only once a turn.
  - Finding 12: steps 3 to 6 have their own lines again.
  - Finding 13: `check_lane_hook` returns on a missing file, with a case.
  - No false gravity alarm on real reports. With every real report forced through `check_rows`, the only faults, after I filtered out missing headers, sections and line limits, are `has no row in a reply` on the three `implementation-cost-and-speed-of-the-skills` reports. Their replies hold no table of the critic's shape, and they predate 2026-12-18, so the gate does not apply to them.

- Not verified: `task check` and `task test:unit`, as told; ShellCheck and shfmt on the two files; a real lane under the hook; a real mutation trial; how long the board keeps ended sessions. I did not rerun the author's reverts one by one, nor `--cost` on real transcripts.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted | rerun: on a planted report the old checks name the finding, the new ones print nothing; finding 1 above, whose fix names that report | check: a table with no Gravity beside one that has it |
| 2 | Accepted | rerun: a blocking row numbered `**1**` left out passes both old and new; joined to finding 1, with another fix, since the one proposed fails a report with a split finding | check: the rows read against N of the line Count |
| 3 | Accepted | rerun in a clone: the whole checks print `modules/zeta: no doc`, `--changed` does not; finding 2 above | check: a fault on the folder of a changed path |
| 4 | Accepted | the pattern run on the wrapped line does not match; finding 3 above | |
| 5 | Rejected | `claude_docs/critique.md`, "The report": the line is "N options it found that the author did not", so 0 is a true result, and the rule of five runs counts it; the critic says the count cannot tell the two apart. A line that says the subagent failed is read by who ships | |
| 6 | Accepted | the text of the skill read at the three places; finding 4 above | |

### Rebuttal

None: the one rejected finding is minor.

## Sources

- The repo on `e07aa6a` with the changes of the lane, read on 2026-12-17: the two reports
  named above, the principles, the checklist, `claude_docs/critique.md`, `README.md` and
  `skills/learning.md` of `claude_docs/`, `claude_docs/checks`, `claude_docs/checks-cases`,
  the hooks and `/lead-coordina`.
- The state before the fixes, saved by the session that made them, in its job folder.
- The transcripts of Claude Code for this lane, for `--cost`, on 2026-12-17.
- The trials, in clones under the job folder of this session, on 2026-12-17.

Not verified: a real lane under the hook, a real coordinator on the queue, a real mutation
trial; how long the board keeps an ended session, which decides when an item with no
`drop` reads as a crash; ShellCheck and shfmt, taken from the report of the author.
