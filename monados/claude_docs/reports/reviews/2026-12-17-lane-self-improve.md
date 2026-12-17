<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of lane-self-improve, 2026-12-17

- Skill: /revisiona
- Cost: $5.16 at list price, 10 min, 25 requests; claude-opus-5-5 requests 25, input 3119, cache writes 5 min 239463, cache writes 1 h 251889, cache reads 3792403, output 58868; first prefix 49934, peak context 252045.
- Commit of `HEAD`: `e07aa6a04a4e210bb6c381e64c1b3e1bf3a5d031`, branch
  `lane/self-improve`, with all its uncommitted changes: 30 files changed and 22 new.
  Every one belongs to the lane.

## Verdict

- **Not ready.** Two blocking findings stand: the queue loses an item in the very crash
  it was made for (1), and a truthful report of a full-level run fails the checks (2).
  Seven important ones follow, one of them fixed here (8), and one finding is left to
  decide (11).
- Level: normal, with one critic: the user's choice of 2026-12-17, against the higher
  level the rule would give, to cut cost.

## Findings

Findings 1 to 13 keep the numbers of the critic's reply, below. "The view" is the `awk`
command that prints the queue to the coordinator; "the allowlist" is
`.claude/hooks/lead-allowlist`, which denies the coordinator every other command.

1. **The queue hides an item that was started and never dispatched.** Blocking,
   reproduced, found by both.
   - Where: `.claude/skills/lead-coordina/SKILL.md:145` (the view) against `:199-202`
     (start, step 6); `VIEW_COMMAND` of the allowlist.
   - What breaks: the coordinator writes `start`, then dispatches. If it crashes between
     the two, the rule says the item "goes to the user". The view deletes an item at its
     `start` line and prints nothing of it, and the allowlist denies any other read of
     the file. The step is lost in silence, against ADR 0114 (decided by the user) and
     principle 11. `VIEW_OPEN`, the expected output in the checks, holds this as right.
   - Fix: at `start`, the view prints the last `start` line of each session name with its
     item. Tried on the ledger of two lines: it prints
     `… start 1 sample-progetta | … queue sample slot /progetta the subject`. It changes
     the skill, the allowlist and `VIEW_OPEN` together. Not every item with its state, the
     critic's runner-up: that output grows with each item ever queued.
2. **A truthful full-level report fails the checks.** Blocking, reproduced, found by the
   critic.
   - Where: `check_critiques`, `claude_docs/checks:871-878`, with `COUNT_PATTERN` (`:75`).
   - What breaks: by ADR 0120 (decided by the user), at full `/progetta` runs only `Plan`
     and `/implementa` only the mutation trial. The check asks for a table of verdicts
     unless a line `- Count: 0 findings` stands, and reads no `- Count M:`. A design at
     full, or an implementation whose mutants were all killed, must invent a row or a
     count, or `/consegna` stops on it.
   - Fix: read `- Count [A-Z]:` as well, ask for verdicts only when a count is above
     zero, and accept a full report whose only subagent is `Plan`. Plant both cases, and
     say the shape in "The report" of `claude_docs/critique.md`.
3. **The gate on grave findings trusts the third column.** Important, reproduced, found by
   the critic.
   - Where: `parse_report`, `claude_docs/checks:1796`.
   - What breaks: with the gravity in another column, the checks pass a report whose
     verdicts leave out a blocking finding, and an accepted one with no lesson.
     `critic.md:54` puts the gravity third, so it takes a brief that asks for another
     order, as the one of this review did.
   - Fix: find the column by its header, and fail on a value that is not blocking,
     important or minor. The order stays free, so a brief cannot turn the gate off.
4. **Closing lesson 12 closes lesson 1 too.** Important, reproduced, found by the critic.
   - Where: `due_lessons`, `claude_docs/checks:2240-2244`.
   - What breaks: the key `<report>#1` is searched as plain text, and `<report>#12` holds
     it. The lesson leaves `--due` without being applied.
   - Fix: match the key only when no letter or digit follows,
     `\Q<key>\E(?![0-9a-z])`; tried: no match on `#12`, a match on `#1,`.
5. **`--cost` starts the run again at any command.** Important, reproduced, found by both.
   - Where: `cost_program`, `claude_docs/checks:2360`, against "The cost" of
     `claude_docs/skills/learning.md`, which says "that invokes a skill".
   - What breaks: a built-in command typed during a run cuts all that came before it: a
     planted run of $8.00 and 20 min reads $4.00 and 1 min. The transcripts of the PC
     record `/exit`, `/clear` and `/resume` in that form. The budgets of ADR 0117 then
     read too low, with no warning.
   - Fix: accept only the names of the folders of `.claude/skills/`. Plant a built-in
     command after the skill.
6. **The hook of a lane misses a fault printed under another file.** Important, reproduced,
   found by the critic.
   - Where: `run_changed`, `claude_docs/checks:1627-1645`.
   - What breaks: an edit of the allowlist that denies a command of `/lead-coordina` is
     printed under `SKILL.md`, which did not change, so `--changed` drops it and the turn
     ends. The whole checks catch it only at the landing, against ADR 0112.
   - Fix: keep a fault when any path its line names has changed. Not one more pattern per
     fault, as `MISSING_PATTERN` is: the next fault would be missed again.
7. **Four new gates have no case.** Important, reproduced, found by the critic.
   - Where: `check_rows`, `check_shape`, `due_lessons`, `run_changed`.
   - What breaks: each one, emptied, leaves the checks silent, so a regression passes
     (principle 4). Findings 3, 4 and 6 passed for this reason. `learning.md` admits the
     gap only for the missing cost line and the sums of `--metrics`.
   - Fix: planted reports and one planted change in the folder of `mktemp` the checks
     already make. It needs lines, so it waits for finding 11.
8. **The template of the verdicts fails its own check.** Important, reproduced, found by
   the critic; **fixed in this review**.
   - Where: `claude_docs/critique.md`, "The report", against `LESSON_PATTERN`.
   - What broke: the example wrote the kind of a lesson in backticks, which the pattern
     refuses, so each author who copied it was sent back.
   - Fix: the backticks are gone from the example.
9. **A first critic with no finding hides the verdicts of the second.** Important,
   reproduced, found by the critic.
   - Where: the same filter as finding 2.
   - What breaks: with `- Count: 0 findings` and `- Count A: 1`, an accepted row with no
     evidence passes. `/revisiona` at full has two critics.
   - Fix: the one of finding 2, with this case planted.
10. **The hook tells `/consegna` to fix what its skill tells it to stop on.** Minor,
    inferred, found by the critic, who gave it important.
    - Where: `block` in `.claude/hooks/lane-stop`, against "If one fails, stop and say
      why" of `.claude/skills/consegna/SKILL.md:79`. `learning.md` exempts the skill in
      the main checkout only.
    - What breaks: a release session may edit work its critic already read. Minor here,
      since the block comes once, and the faults are in what Claude owns and shows in the
      diff.
    - Fix: one clause in the reason: a session that ships reports the fault, and does not
      fix it.
11. **The checks are at their ceiling, so the fixes above do not fit.** Minor, verified,
    found by the critic. **To decide.**
    - Where: `claude_docs/checks`, 2800 lines of 2800. `README.md`, `skills.md` and
      `skills/coordinator.md` of `claude_docs/` are at 300 of 300.
    - What breaks: the rule lets a new fault in "for a regression, an escape or a near
      miss", but the code fails at 2801 whatever the reason. The user set the ceiling.
    - Options: (a) move the planted cases and their tables to a file beside the script,
      with a ceiling of its own; (b) raise the number; (c) keep it, and take out a check
      for each one that enters.
    - Recommended: (a). A session that reads how a check works does not need its cases,
      so the aim of ADR 0118, less context, holds. (b) gives it up; (c) weakens a gate.
12. **Steps 3 to 6 of "A request" are folded into step 2.** Minor, verified, found by
    both.
    - Where: `.claude/skills/lead-coordina/SKILL.md:233-253`; on `e07aa6a` each began its
      line.
    - What breaks: the check against the ADRs, the cap and the order of a dispatch read as
      the end of "when the request is unclear".
    - Fix: give the four steps their lines back.
13. **A missing `lane.md` hides every other fault.** Minor, reproduced, found by the
    critic.
    - Where: `check_lane_hook`, `claude_docs/checks:1152`.
    - What breaks: the checks stop with status 70 and print none of the faults found.
    - Fix: return when the file is missing; `check_settings` already names it.

Right as it is: neither `Stop` hook can hold a session for ever, as both pass on
`stop_hook_active`; a board that fails never reads as a change; the prices of `PRICES`
are the list prices of today; the hooks take whole commands only.

## Doors

None: every change is a two-way door, text and scripts in git, undone by a revert. The one
file outside git, `.claude/queue`, does not exist yet. Nothing reaches a machine, so no
surface of a host changes.

## Since the last review

- No earlier review read these paths of this lane. Its five implementation reports each
  had a critic.
- Finding 9 of `2026-12-17-implementation-durable-queue.md`, on a crash between `start`
  and dispatch, was accepted and fixed by adding `started` to the board. That fix rests on
  a `start` line the coordinator cannot see: finding 1 here.
- The "To decide" of `2026-12-17-implementation-cost-and-speed-of-the-skills-3.md` is
  answered by the user: no `ENABLE_CLAUDEAI_MCP_SERVERS=false` until a lane shows a
  connector.

## Tasks

- `task check`: "all checks passed!", exit 0. `task test:unit`: 95 of 95, exit 0. Both ran
  before the one line changed in `claude_docs/critique.md`, which neither reads.
- `claude_docs/checks`: nothing, before and after. CI reads neither `claude_docs/` nor
  `.claude/`, but for the linters of the root.

## Independent critique

- Level: normal, at effort `high`, because the user chose it on 2026-12-17, below the
  level of the rule.
- Critic: `.claude/agents/critic.md`.
- Count: 14 findings: 12 accepted, 1 rejected, 1 to decide; 0 withdrawn. Cost: 244400
  tokens, 5 minutes, as its completion reports them.
- The reviewer's own findings, 1, 5 and 12, were in the draft before the reply arrived.

### Brief

Find what is wrong. Each finding with evidence anyone can rerun.

The work: every uncommitted change of the git worktree /home/andreaaazo/Dev/monad/.claude/worktrees/self-improve, on its HEAD e07aa6a. It changes how Claude's own skills, hooks and checks work in monados (no Nix code, no machine, no CI job). It holds, together: increments 1-5 of the self-improving skills (lessons, the Stop hook of a lane, its end record), the durable queue of the coordinator (a ledger, a background watch, a fourth hook), an escape of /consegna, and increments 1-3 of the cost design (the cost line of a report, budgets, effort by level, less context).

How to read it, from /home/andreaaazo/Dev/monad/.claude/worktrees/self-improve/monados:
- `git status --short`, then `git diff HEAD -- <path>` one path at a time, never the whole diff at once;
- each untracked file, read directly, since no diff shows it: `.claude/hooks/lane-stop`, `.claude/hooks/lead-watch-guard`, `claude_docs/decisions/0111-*.md` to `0120-*.md`, `claude_docs/skills/learning.md`;
- the designs it implements: `claude_docs/reports/designs/2026-12-16-self-improving-skills.md`, `2026-12-16-durable-queue.md`, `2026-12-17-cost-and-speed-of-the-skills.md`, `2026-12-17-cost-and-speed-of-the-skills-2.md`;
- what its authors reported: `claude_docs/reports/reviews/2026-12-17-implementation-*.md`. They are claims to test, not evidence.

Where a failure is silent, look first, in this order: `claude_docs/checks` (Bash and what it calls, the largest change), `.claude/hooks/lane-stop`, `.claude/hooks/lead-watch-guard`, `.claude/hooks/lead-allowlist`, `.claude/agents/*.md`, then the skills (`.claude/skills/*/SKILL.md`), then the docs.

The bar, read whole:
- `claude_docs/principles.md`;
- `.claude/skills/revisiona/checklist.md`, every section, its "Scale of gravity" included: give each finding the gravity that scale gives;
- `CLAUDE.md` and `claude_docs/README.md`, for the rules on docs, ADRs and reports.

Fidelity of the docs: for each path the change touched, read its doc first (`claude_docs/skills.md`, `claude_docs/skills/coordinator.md`, `claude_docs/skills/landing.md`, `claude_docs/skills/learning.md`, `claude_docs/critique.md`, the ADRs), write what it says the change does, then find where the code does otherwise. A doc that misleads the next session is a finding.

For each part also ask: which test or check fails when it is reverted; what happens on bad, missing or hostile input (an empty file, a missing folder, a name with a space, a ledger half written, two sessions at once); whether a hook can let through what it must stop, or hold a session for ever; whether two rules of the skills contradict each other.

Settled by the user, not findings: one critic at the normal level for this review; the items marked "Decided by: user" in an ADR or "(the user decided)" in a doc; no `ENABLE_CLAUDEAI_MCP_SERVERS=false`; the answers in "Open points" of `claude_docs/skills.md`.

Rules: no WebFetch and no summary of the web; no long test (no `task test`, `test:slice`, `test:host`, `test:iso`, `iso:build`, no benchmark; `task check` and `task test:unit` are already being run by someone else, so do not run them); write nothing in the working tree, nor in any other worktree, nor in the real ledger or records of the coordinator: any trial goes in a copy under a `mktemp -d`, with its own HOME when the code writes under it. Do not commit, push or stop any process you did not start. Read only the lines you need, and send independent calls in one message.

Reply with your tools first, then the table of findings (number, file:line, what breaks and when, evidence as a command and its output, gravity, how sure: verified, reproduced or inferred, the fix), the most serious first, then what you found right, in few lines, and what you could not verify.

### Reply

I was given the uncommitted changes of the worktree `self-improve` on `e07aa6a`, the four designs, the authors' reports, and the bar. No author verdict was in the brief. A new file, `claude_docs/reports/reviews/2026-12-17-lane-self-improve.md`, appeared in the tree while I worked. I did not open it and it is not covered here.

Tools: Read, Bash, WebSearch, plus Yield and SubagentHandback from the harness. I had no Grep or Glob, and did not use WebSearch. I read `hooks.md` with `curl` from `code.claude.com/docs/en/`.

All trials ran in copies under `/tmp/critic-fBn9tY` (left in place; `repo/` is the tree as I read it). I wrote nothing in the working tree, in another worktree, or in the real queue or records. On the unmodified copy, `claude_docs/checks` and `--changed` both give rc=0, in about 7 s each.

The gravity stays in the third column on purpose: finding 3 shows why.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **A queue item started but never dispatched disappears, which is the crash case the ledger was made for.** `.claude/skills/lead-coordina/SKILL.md:199-202` (start, step 6), `claude_docs/skills/coordinator.md:198` and the risk "a step started twice" of ADR 0114 (decided by the user) all say such an item "goes to the user". The view deletes every started item and prints no `start` line, and the allowlist denies any other read of the file. So the coordinator cannot see it: the step is lost with no message. The table of the view in the checks (`VIEW_OPEN`) fixes this behaviour as correct. Fix: the view also prints each started item with its `start` line (at least the last one per lane), in the skill and the allowlist, with a row in `VIEW_OPEN`. | blocking (breaks a decision of the user) | Ledger of two lines, `... queue boot slot /implementa increment 1` and `... start 1 boot-implementa`, then the `awk` of the skill: no output, rc=0. `Read` and `Grep` of `.claude/queue`, and `cat ../.claude/queue`, through `lead-allowlist`: all three "denied". | reproduced | a command the allowlist accepts that prints the started item |
| 2 | **A full-level report that follows ADR 0120 cannot pass the checks.** At full, `/progetta` runs only `Plan`, so it has no Count line and no verdicts. `/implementa` runs only the mutation trial, so when every mutant is killed it has `- Count M: 0 findings` and no verdicts. `check_critiques` (`claude_docs/checks:871-878`) counts only `- Count: `, so both fail, and the hook of the lane sends the turn back. The only ways out are a false `- Count: 0 findings` or an invented row. `claude_docs/critique.md` ("The report") has no shape for this case either. Fix: accept a full report with no critic that names `/revisiona`, read `- Count [A-Z]:` too, and plant both cases. | blocking (a check fails on correct work) | Two planted reports dated 2026-12-18, with every section, skill line, cost and level. `claude_docs/checks` prints for each `a critique with no table under "Verdicts"`, rc=1. Files in `/tmp/critic-fBn9tY/t1/monados/claude_docs/reports/`. | reproduced | a truthful full report of `/progetta` with no critic that passes |
| 3 | **A critic's table with another column order turns off the gate on grave findings, silently.** `parse_report` takes the gravity from the third cell (`claude_docs/checks:1796`) without reading the header, and a word that is no gravity is not a fault. A blocking finding can then be left out of the verdicts, and an accepted one owes no lesson. This is likely: the brief of this very review asks for the gravity after the evidence. Fix: find the column by its header `Gravity`, and fail on a value other than blocking, important or minor. | important | Reply with columns `#, File, What breaks, Evidence, Gravity` and two blocking rows; verdicts with row 1 only and no lesson. `claude_docs/checks` prints nothing, rc=0 (`t2`, report `2026-12-18-implementation-cc.md`). | reproduced | the checks failing on that report |
| 4 | **Closing lesson #12 also closes lesson #1.** `due_lessons` (`claude_docs/checks:2240-2244`) looks for `<report>#1` as a plain substring, which `<report>#12` contains. The lesson leaves `--due` for good without being applied. Any report with ten findings or more is exposed, and two in this tree have them. Fix: require that no letter or digit follows the key. | important | Report `aa` with open lessons 1 and 12: `--due` lists both. Add a later implementation report that names only `...aa.md#12`: `--due` lists neither. | reproduced | `--due` still listing #1 |
| 5 | **`--cost` restarts the run at any slash command, not at a skill.** The program tests `<command-name>/[a-z]` (`claude_docs/checks:2360`), while `claude_docs/skills/learning.md:70` says "the last user record that invokes a skill". `/exit`, `/resume`, `/clear` and `/remote-control` all match. The cost, and so the budgets of ADR 0117, come out too low with no warning. Fix: accept only the names in `.claude/skills/`, and plant a built-in command after the skill in the table. | important | Planted run: $8.00, 30 min, 2 requests. Same run plus `/remote-control` and one more request: $4.00, 1 min, 1 request. Real session `7b960215…`, whose last command is `/exit`: $25.03 and 266 requests, against $25.94 and 281 when only skill names count. | reproduced | the code telling a built-in command from a skill |
| 6 | **The hook of the lanes passes a change of the allowlist that breaks the coordinator.** `run_changed` (`claude_docs/checks:1627-1645`) keeps a fault only when the path it starts with changed. When the allowlist denies a command of `/lead-coordina`, the fault is printed under `SKILL.md`, which did not change, so it is dropped. The landing still catches it, but ADR 0112 promises it at the end of the turn. Fix: name both files in the fault, or match every path a line names. | important | On a committed base, remove `'claude_docs/checks --due'` from the allowlist and touch `coordinator.md`. `claude_docs/checks`: `SKILL.md: its command claude_docs/checks --due gives deny`, rc=1. `claude_docs/checks --changed`: nothing, rc=0 (`t6`). | reproduced | `--changed` printing that fault |
| 7 | **The new gates on reports, lessons and `--changed` have no test.** With `check_rows`, `check_shape`, `due_lessons` or `run_changed` emptied, the checks report no broken behaviour. This is why findings 3, 4 and 6 passed. `learning.md` admits it only for the missing Cost line and the sums of `--metrics`. It breaks principle 4. Fix: planted reports and one planted change in the scratch folder the checks already make. | important | `return 0` inserted at the top of each function, one copy each (`m1` to `m4`): the only line printed is `2801 lines, over 2800`, caused by the inserted line itself. | reproduced | a case that goes red for one of the four |
| 8 | **The example in `critique.md` fails the checks.** Its template writes the lesson as `` `bar:` the line, and its case ``, with backticks, and `LESSON_PATTERN` (`claude_docs/checks:318`) refuses a backtick before the kind. Every author who copies the template is sent back. Fix: drop the backticks in the template, or accept them in the pattern. | important | The template rows copied as they are into a valid report: `finding 1 has a lesson of no known kind (bar:, case:, ...): `bar:` the line, and its case`, rc=1 (`t8`). | reproduced | the template row passing |
| 9 | **When the first critic finds nothing, the verdicts of a second one are not checked for evidence.** The same filter as finding 2: `- Count: 0 findings` skips the table even when `- Count A:` holds findings. `critique.md` says it is skipped only when "each of its subagents counts 0 findings". `/revisiona` at full has two critics, so it can happen. Fix: count the lettered lines too. | important | Count 0, Count A 1, and a row `A1`, Accepted, with empty evidence: the checks print nothing, rc=0 (`t2`, `...-dd.md`). | reproduced | the checks naming A1 |
| 10 | **In a lane, the hook tells `/consegna` to do what its skill forbids.** `/consegna` says "If one fails, stop and say why", and a failed landing leaves the work uncommitted. `lane-stop` then blocks with "Fix each one ... then end the turn". `learning.md:184-186` exempts `/consegna` and `/revisiona` only in the main checkout. A release session could then edit work that its critic already read. Fix: the reason tells a session that ships or reviews to report the fault, not fix it. | important | The text of `.claude/hooks/lane-stop` (`block`), and "Verify" and "The landing" of `.claude/skills/consegna/SKILL.md`. | inferred; a real lane with a failed landing would show it | a rule that exempts the two skills in a lane |
| 11 | **`checks` is at exactly 2800 lines, its limit, so the next allowed addition fails.** The message says a fault may enter "for a regression or a near miss it stops", but the code fails at 2801 whatever the reason. The fixes above need lines too. `claude_docs/README.md`, `skills.md` and `coordinator.md` are each at exactly 300 of 300, so the next row of "Escapes" forces a split. Fix: move the planted tables to a file beside the script, or ask the user for another limit. | minor | `wc -l` of the four files; the mutants of finding 7. | verified | none expected |
| 12 | **Steps 3 to 6 of "A request" are folded into the paragraph of step 2** (`.claude/skills/lead-coordina/SKILL.md:233-253`). On `e07aa6a` each began its own line. These steps hold the cap, the ADR check and the order of the dispatch. Fix: restore the line breaks. | minor | `grep -n '^[3-6]\. '` on `git show HEAD:monados/.claude/skills/lead-coordina/SKILL.md` finds them at 197, 200, 202 and 209; in the tree "3. Check it" is in the middle of line 233. | verified | none expected |
| 13 | **A missing agent file hides every other fault.** With `lane.md` gone, the checks stop at status 70 and print none of the faults already found. It is loud, but it does not say what else is wrong. Fix: return from `check_lane_hook` when the file is missing; `check_settings` already names it. | minor | `lane.md` removed and a conflict marker planted: only `line 1152: .claude/agents/lane.md: No such file or directory`, rc=70 (`t5`). | reproduced | the marker being printed |
| 14 | **`lane-stop` writes no end record when `$CLAUDE_JOB_DIR/tmp` is missing**, and the turn ends with rc=70. All 51 job folders on the PC have `tmp`, so this is only a guard. Fix: `mkdir --parents` first. | minor | `lane-stop` run with an empty job folder: `mktemp: failed to create file`, rc=70. | reproduced | none expected |

**Runner-up**
- For the queue: keep the ledger, but let the view print each item with its state (open, started, dropped) instead of only the open ones. It costs a few more lines at each start, and gives the recovery ADR 0114 promises.
- For the report gates: a small JSON block in each report, written by the skill and read with `jq`, instead of parsing Markdown tables in Bash. Findings 2, 3, 8 and 9 all come from that parsing. It loses on a second form of the same facts (principle 9).

**Right as it is**
- `lane-stop` cannot hold a session for ever: it passes on `stop_hook_active`. A failure of the checks blocks once.
- `lead-watch-guard` reads `background_tasks` correctly: `hooks.md` ("Stop input") says each entry is an in-flight task, so a finished watch does not count as running. The watch is 582 characters, under the cap of 1000.
- The board command works on the real board: 49 sessions, none without `startedAt`, `id` or `sessionId`.
- A failed board ends the watch with 1, never as a change (read in the code, and covered by a planted case).
- The allowlist matches whole commands; I found no pattern that lets shell expansion through.
- The shim of `evals/lead-coordina/run` reads the right argument, `${6}`, after `--strict-mcp-config` was added.
- `--cost` counts a repeated `message.id` once and fails loudly on an unknown model (read, and covered by planted cases).

**Not verified**
- That Claude Code loads the hooks of `lane.md` and `lead.md` in a real session, and that a lane run with `--bg` writes its transcripts where `--cost` reads.
- That the watch survives `/bg`, and that two appends to the queue at once never mix.
- `gh pr merge` in the close block of `/consegna`: read, not run.
- `task check` and `task test:unit`, left to whoever runs them.
- I read the decisions, risks and confirmations of ADRs 0111 to 0117, and 0118 to 0120 whole. I did not read the four designs, and of the authors' reports I only searched lines.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted | the ledger of two lines through the view prints nothing, exit 0; `cat`, `grep` and `Read` of the queue give exit 2; the fixed view prints the item | check: a started item in the planted ledger of the view |
| 2 | Accepted | its two planted reports give "a critique with no table under "Verdicts"", exit 1; `COUNT_PATTERN` is `^- Count: ` | check: a planted full report with `Plan` alone, and one with every mutant killed |
| 3 | Accepted | its report `cc`, two blocking rows and one verdict with no lesson: nothing printed, exit 0 | check: a planted reply with its columns in another order |
| 4 | Accepted | `--due` lists lessons 1 and 12 without the closing report, and neither with it, though it names only 12 | check: a planted report that closes lesson 12 and not 1 |
| 5 | Accepted | a planted run reads $8.00, and $4.00 after `/model`; `/exit`, `/clear` and `/resume` are user records on the PC | check: a built-in command after the skill in the planted transcripts |
| 6 | Accepted | in a fresh clone, the line of `--due` taken out of the allowlist: the checks name `SKILL.md`, `--changed` does not | check: a planted change whose fault is printed under another file |
| 7 | Accepted | in a fresh clone, each of the four functions made to return at once: nothing printed | held: `claude_docs/principles.md` |
| 8 | Accepted | the row of the template copied as it is: "a lesson of no known kind"; fixed here, and the new text matches the pattern | work: an example of one doc |
| 9 | Accepted | its report `dd`, row A1 accepted with no evidence: nothing printed, exit 0 | check: a planted report with a first critic at 0 findings and a second at 1 |
| 10 | Accepted | the two texts read; minor for the reviewer, as finding 10 says | work: one clause of the message of a hook |
| 11 | To decide | `wc --lines` gives 2800; the ceiling is the user's choice, so the way past it is too | |
| 12 | Accepted | the four numbers stand in the middle of lines 233, 236, 237 and 253 | |
| 13 | Accepted | in a fresh clone, `lane.md` removed and a conflict marker planted: status 70, the marker not named | |
| 14 | Rejected | 51 job folders on the PC, none without `tmp` (`test -d` on each); a missing one already fails with its message, so the guard has no present use (principle 10) | |

### Rebuttal

None: the one rejected finding is minor.

## Sources

- The diff and the new files of the lane on `e07aa6a`, read on 2026-12-17: the hooks, the
  agents, `claude_docs/checks` from line 957 and its constants, `/lead-coordina`,
  `/consegna`, `/implementa`, `/progetta`, `/revisiona`, the docs of `claude_docs/` and the
  decisions, risks and critiques of ADRs 0112, 0114, 0115 and 0117 to 0120.
- `platform.claude.com/docs/en/about-claude/pricing.md`, read with `curl` on 2026-12-17:
  the prices of Claude Opus 5.5, Claude Sonnet 5.5 and Claude Haiku 5.5.
- The transcripts and the job folders of `~/.claude` on the PC, on 2026-12-17, for the
  commands recorded and the folders `tmp`.
- The trials of the critic, rerun in its copies under `/tmp/critic-fBn9tY`, and others in
  a clone of the job folder of this session.
- Not verified: that Claude Code loads the hooks of `lane.md` and `lead.md` in a real
  session; that the watch survives `/bg`; the close block of `/consegna`, read and not
  run; the four designs, not read whole, nor the critiques of the five implementation
  reports; the texts of `/security-analizza`, `/sre-analizza`, `/sre-indaga`,
  `/staff-pianifica` and the two skills of the pipeline, only skimmed or left to the
  critic.
