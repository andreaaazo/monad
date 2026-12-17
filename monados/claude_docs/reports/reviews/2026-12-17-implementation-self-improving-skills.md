<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of self-improving skills, 2026-12-17

- Skill: /implementa
- Commit of `HEAD`: `e07aa6a`, the lane `self-improve` refreshed onto `landed` (`main`
  after #100) before the work, by "Lanes" of `claude_docs/skills.md`.

## Agreed

- Increments 1 to 5 of `claude_docs/reports/designs/2026-12-16-self-improving-skills.md`,
  with the answers of the user in "Open points" of `claude_docs/skills.md`: its "To
  decide" 1, 2 and 3 yes, as recommended; its T5 falls. The user decided on 2026-12-17
  that this lane is the one lane of the coordinator, and that it implements only these
  increments now; the durable queue and increment 3 of the landing design follow in later
  runs of the same lane, then one review and one pull request for all.
- In this run too: (a) the escape of `/consegna` the user found on 2026-12-17, its close
  block in a lane with no command for the merge; (b) two open points of
  `claude_docs/skills/landing.md`, answered by the `/consegna` of the lane `landing`: the
  first real landing, `ce97d97`, #100, passed every step, and `task verify` costs about
  72 s a landing.
- The level: full, by "The level of a run" of `claude_docs/critique.md`: the design sets
  increment 4 at full, a hook that runs at the end of every turn of every lane, and the
  higher level of a run wins.

## Points

Every point is a two-way door: text and a script in git, which a revert takes back; the
hook leaves with its three lines of `lane.md`. The tests are the harness of the design's
T1 to T4, two Bash scripts in the job folder of the session, run on a scratch repo built
from the working tree with every file added to git, once with this `claude_docs/checks`
and once with the one of `e07aa6a`: each expectation of a new fault holds with the new
script and fails with the old one, which knows neither the fault nor the modes
(`unknown option: --metrics`). `claude_docs/` is checked by nothing in CI (ADR 0103), so
no test of `task test:unit` covers it.

1. **Increment 1, the measure.** Done. `claude_docs/checks`: `--metrics`, `--due`, the
   line `- Skill: /<name>` read in the head of a report, the counts of the lines Count
   compared with the verdicts, `--help`; `claude_docs/README.md`, "Reports" and
   "Checks"; `claude_docs/critique.md`; the detector columns of "Escapes" in
   `claude_docs/skills.md`; the line `- Skill:` in the "Report" of `/progetta`,
   `/revisiona`, `/staff-pianifica`, `/sre-indaga`, `/devops-analizza`,
   `/security-analizza`, `/sre-analizza`, `/implementa` and `/devops-implementa`. T1:
   the row of `/revisiona` in `--metrics` on eleven planted reports (runs 11; levels 1,
   10, 0; verdicts 13, 2, 0; accepted by gravity 1, 1, 10, 1; tokens 17000; lessons 1, 0,
   0, 0, 11, 1), the escape of `/consegna` read as 1, 0, 0, and "Reverts on main: 2, 1 of
   them named by a postmortem." on a planted history of `revert(audio): …` and `Revert
   "feat(x): y"`; in `--due`, the five empty runs of a critic, the unnamed revert and not
   the named one, an evaluation older than its bar, and each signal of the plan (an
   escape after the plan, a `held:` twice on one file in two runs and not twice in one
   report, nor on a rejected finding, nor before the plan, ten runs with no plan, 25 days
   with a run after it and not 24): 18 expectations, green with the new script, and none
   produced by the old one.
2. **Increment 2, the shape of a report.** Done. `check_shape` reads the numbered items of
   the "Report" of the skill a report names, an item marked "only for" or "at the …
   level" optional, and finds the sections in that order; `check_skill_reports` fails on
   a skill whose "Report" names `claude_docs/reports/` and numbers no item. `/implementa`
   and `/devops-implementa` get a numbered "Report"; the five sections of `/sre-indaga`
   left out at SEV 3 say so in their items; `/progetta` validates the request itself in
   its Phase 1. T2: a report without "## Rollout" fails, the same with every section
   passes, a report dated 2026-12-18 with no line `- Skill:` fails and one of 2026-12-17
   does not, nor one already on `main`, a report of `reviews/` naming `/progetta` fails,
   numbered headings fail, a report with its reply in a code fence and rows `M1` passes,
   and a `SKILL.md` with its items unnumbered fails: nine expectations.
3. **Increment 3, the lessons.** Done. The column Lesson and its kinds, the gravity read
   from the reply by the number of the row (and a capital letter for a second subagent,
   `M` for a mutation trial), `check_rows`, the limit of 500 lines of a `SKILL.md`, the
   open lessons and the `held:` twice in `--due`; `claude_docs/skills/learning.md`, new;
   the row of a lesson in "When to write what"; `claude_docs/checks --due` in the `bash`
   fence and the start of `/lead-coordina`, and in the fixed commands of its allowlist;
   "A skill learns too" of `monados/CLAUDE.md`, rewritten in its three lines; ADR 0111.
   T3: an accepted important finding with no lesson, a lesson of no kind, a `held:` with
   no file, a row with no row in a reply, a grave row of a reply with no row in the
   verdicts, the counts against the verdicts, a `SKILL.md` of 501 lines and not one of
   500: ten expectations; the open lesson closed by a later
   implementation that names `<report>#2`. The allowlist: without its line
   `claude_docs/checks --due`, the checks print `its command claude_docs/checks --due
   gives deny in .claude/hooks/lead-allowlist, not allow`; with it, nothing.
4. **Increment 4, the hook of the lanes.** Done, but for its trial in a real lane. The
   `Stop` hook of `.claude/agents/lane.md`, its script `.claude/hooks/lane-stop`, the
   mode `--changed`, the checks of the hooks; `claude_docs/skills.md`,
   `claude_docs/skills/coordinator.md`, the line on hooks of `monados/CLAUDE.md`,
   rewritten in place; ADR 0112. T4, on a lane planted under a folder
   `.claude/worktrees/` and a main checkout beside it: a clean lane lets the turn end; a
   doc over its limit and a `Taskfile.yml` whose doc did not change block, by JSON and
   exit 0, while a fault outside the changes is not named; a doc renamed while another
   doc still names it blocks; `stop_hook_active` and the main
   checkout let the turn end; the doc changed with its path clears its line; a broken
   checks that prints "No such file or directory" blocks once with its message, and not
   on `stop_hook_active`; the checks of the hooks accept the hook, and fail on no hook,
   another hook, the script not executable, a read of `/dev/stdin`, and a third file in
   `.claude/hooks/`; the old checks reject the hook of `lane.md` and know no `--changed`:
   20 expectations.
5. **Increment 5, the retrospective.** Done. `/staff-pianifica` takes the area
   `claude_docs` with the inputs of choice 6, each proposal a hypothesis for `/progetta`;
   the signals of the plan in `--due`; "The roles" and "The flow" of
   `claude_docs/skills.md`. T1 above holds its signals.
6. **(a) The escape of `/consegna`.** Done. Its close block of a lane opens with `gh pr
   merge --squash --delete-branch=false <the branch of the pull request>`, so the block
   fails at its first command while the pull request is blocked; its row in "Escapes";
   the close block of `claude_docs/skills/landing.md`; the close of `claude_docs/skills.md`
   and of `/lead-coordina`, "once the checks are green". No test can see a text of a
   skill: the source is `gh` 2.107.0, `pkg/cmd/pr/merge/merge.go` at `v2.107.0`, where a
   state `BLOCKED` gives "is not mergeable: the base branch policy prohibits the merge"
   and a silent error, a pull request merged already only a warning, and the flag given
   no prompt (`IsDeleteBranchIndicated`); and the ruleset `main-branch` of
   `.github/settings.json`, which requires the checks `Gate` and `GitGuardian Security
   Checks`, resolved review threads, and no merge queue.
7. **(b) The open points of `landing.md`.** Done. The first real landing in its
   introduction, the 72 s in its ship block, each with its source, the reply of the
   `/consegna` of the lane `landing`; both open points deleted.

The departures from the design, each said in its doc:

- `--changed` reads the map of the docs behind their code, not the map of `--read` of
  the lane `claude-docs`, which does not exist yet (`claude_docs/skills/learning.md`,
  "Open points").
- The hook blocks by `{"decision": "block", "reason": …}` on stdout and exit 0, not by
  exit 2: an exit 2 of a `Stop` hook with blank stdout and "No such file" in stderr counts
  as a missing script (`hooks.md`, "Exit code output"), and the output of a broken checks
  may hold those words (ADR 0112).
- The checks of the reports start on 2026-12-18, one date for the line `- Skill:`, the
  shape and the lessons, since the reports of 2026-12-17 cannot change; this report
  follows the shape all the same.
- Increment 5 ships before the baseline of ten runs, by the word of the user in this
  dispatch; the baseline stays the trigger of the plan, since `--due` names it at ten
  runs, or on an earlier signal.
- `--due` gives no signal for the evaluation of `/lead-coordina`, which runs in part
  only when the user asks (`claude_docs/skills/coordinator.md`); with T5 fallen, its case
  is not written.
- A fault of a path missing now names the doc that names it (`<doc>: names <path>, which
  is missing`), and `--changed` keeps it when the lane changed the doc or the path.
- The checks of the reports read only those the tree adds against `main`: a report
  already there is a photo no fix may rewrite, so a fault on it would stand for good,
  and a lane that wrote one before the rule reached it is not failed (finding 4).
- The headings of a report have no number, the form `check_critiques` already reads from
  2026-12-17 on (finding 10).
- The cost: `claude_docs/checks` grows from 1186 to 2064 lines, against about 250 in the
  design for all five increments (finding 8). Counted by function against `e07aa6a`:
  the parse of a report, about 210 lines; the shape and the rows, about 120; `--metrics`
  with the escapes and the reverts, about 135; `--due`, about 200; `--changed`, about 65
  net, since the docs behind their code now share its map; the checks of the hooks,
  about 35; the rest the constants, the usage, `main` and the blank lines between
  functions. ADR 0111, "Why it wins", says it.
- The six topics take the line `In line with: e07aa6a`: `--changed` lists
  `claude_docs/topics/ci.md` for `claude_docs/README.md`, then its four parts, then
  `release.md`, the cycle of the topics (finding 9).

## Mutation trial

Eight mutants of `claude_docs/checks` and `lane-stop`, by a general-purpose subagent in
its own scratch copy (its reply below, "Reply M"): six killed by the harness; two
survived, both off by one at a threshold, `count <= SKILL_LIMIT` made `<` (M4) and `days
< PLAN_DAYS` made `<=` (M8). Each survivor rerun here, and killed by a case at the
boundary: a `SKILL.md` of exactly 500 lines passes and one of 501 fails; 25 days after the
plan it is due and 24 days after it is not. With each mutant the new case fails (`FAIL T3
checks (present): security-analizza/SKILL.md`, `FAIL T1 d25`), and without it the
harness gives 37 of 37.

## Surface

None on any host: nothing here reaches a machine. On the PC, each turn of a lane runs
`claude_docs/checks --changed` through its hook, about 6 s, measured on this lane.

## Rollout

None: no `switch` and no `boot`. After the merge, the user checks in the first turn of a
lane that a fault of its own changes comes back as the reason of the hook, and that
`/lead-coordina` shows the lines of `claude_docs/checks --due` at its start. The signal
to go back: a lane blocked on a correct change, or a turn that ends with a fault of its
own changes and no reason fed back.

## Tasks

- `task check` from `monados/`: green, 27 s. `task check` from the root: green, 42 s,
  with the strict shellcheck and shfmt of the whole repo, after fixing what they found in
  the new code. Both run last, after every fix of the critique.
- `task test:unit` from `monados/`: 95 of 95, 32 s.
- `claude_docs/checks` and `--changed` on the working tree: nothing, once this report
  is in place; `--metrics` and `--due` exit 0, and `--due` prints the one signal of
  today, `/revisiona: its bar has never been evaluated, for /revisiona eval`.
- What only CI can show: nothing of this change, since CI checks neither `claude_docs/`
  nor `.claude/` (ADR 0103); the root linters run there too.

## Verified

- Verified: T1 to T4 above, 57 expectations, each red with the old checks, the planted
  fault or the fix reverted, and green with the change. Each fix of the critique
  reverted alone in the scratch copy turns its case red: finding 2, `FAIL a renamed doc
  another doc still names blocks`; 3, `FAIL T3 checks … finding 5, important in its
  reply, has no row in the verdicts`; 4, `FAIL T2 checks (present): 2026-12-18-photo.md`;
  11, `FAIL T2 checks (present): implementation-fenced.md`; 12, `FAIL T1 due (present):
  twice.md: held twice`. The allowlist line red and green; the source of `gh` and the
  ruleset of the merge; the documentation of the hooks (`hooks.md`, "Exit code output",
  "Stop decision control", "Hooks in skills and agents", the cap of eight
  continuations).
- Not verified: that Claude Code loads the hook of `lane.md` in a real lane and feeds its
  reason back, which the first turn of a lane after the merge shows (ADR 0112, risk of
  the trust); that `gh pr merge --squash --delete-branch=false` fails on a pull request
  whose checks still run, read in the source only; the boundaries of ten runs and five
  runs.
- Left to the user: finding 7 below, whether ADRs 0111 and 0112, which each change one
  line of ADR 0103 and supersede none, need a rule of `claude_docs/README.md` for a
  change of part of an ADR.

## Way back

`git revert` of the commit of the batch, or, before it ships, `git restore` of the files
of this lane. The hook alone: drop its lines from `lane.md` and the script, and the checks
of the hooks with them, by a new decision that supersedes ADR 0112.

## Independent critique

- Level: full, because the design sets increment 4 at full, a hook that runs at the end
  of every turn of every lane, and the higher level of a run wins ("The level of a run"
  of `claude_docs/critique.md`).
- Critic: `.claude/agents/critic.md`.
- Count: 14 findings: 13 accepted, 1 rejected, 1 to decide, over 15 rows since finding 9
  splits in two; 1 withdrawn after the rebuttal; 0 settled later by the user for the
  critic. Cost: 434,137 tokens, 13 minutes: 215,820 tokens in 12.6 minutes for the
  critique, 218,317 tokens in 32 s for the rebuttal.
- Critic M: a general-purpose subagent, mutation trial, at effort `medium`.
- Count M: 8 mutants: 2 accepted, 0 rejected, 0 to decide; 6 killed. Cost: 64,756 tokens,
  7 minutes.

### Brief

Find what is wrong. Each finding with evidence anyone can rerun.

The work: the whole uncommitted diff of the lane `self-improve` of monados, in `/home/andreaaazo/.claude/jobs/3f2ce41d/tmp/diff.patch`: `git diff HEAD` of the worktree `/home/andreaaazo/Dev/monad/.claude/worktrees/self-improve`, then each untracked file but the design. Read the files themselves in `/home/andreaaazo/Dev/monad/.claude/worktrees/self-improve/monados`.

What was agreed: increments 1 to 5 of `claude_docs/reports/designs/2026-12-16-self-improving-skills.md` (in that working tree), with the answers of the user: its "To decide" 1, 2 and 3 yes, as recommended, and its T5 falls. The user decided that this lane implements only increments 1 to 5 now; the durable queue and increment 3 of the landing design come later in the same lane. Also, in this run: (a) an escape of `/consegna` that the user found on 2026-12-17: in a lane, its close block assumed the squash merge and held no command for it, so the user ran the close block on PR #100 still open and it stopped at `git diff --quiet`; the merge command goes into the bar of `/consegna`, and the escape is counted in "Escapes" of `claude_docs/skills.md`; (b) two open points of `claude_docs/skills/landing.md` answered: the first real landing (ce97d97, PR #100) passed every step, and `task verify` costs about 72 s per landing. The ADRs of this lane take 0111 and on.

The bar, one by one: `monados/CLAUDE.md`; `monados/claude_docs/principles.md`; `monados/.claude/skills/revisiona/checklist.md`, with its "Scale of gravity"; `monados/claude_docs/README.md`; `monados/claude_docs/critique.md`; the ADRs in force of the area `claude_docs`, as `claude_docs/checks --decisions claude_docs` lists them, 0103 and 0110 above all; the documentation of Claude Code saved in `/home/andreaaazo/.claude/jobs/3f2ce41d/tmp/docs/` (`hooks.md`, `sub-agents.md`, `skills.md`, read from `code.claude.com/docs/en/` on 2026-12-17, for Claude Code 2.1.351).

The fidelity of its docs: for each path the diff touches, read its doc first (`claude_docs/skills.md`, `claude_docs/skills/learning.md`, `claude_docs/skills/coordinator.md`, `claude_docs/skills/landing.md`, `claude_docs/critique.md`, "Reports" and "Checks" of `claude_docs/README.md`, ADRs 0111 and 0112), write what the doc says the change does, then find where the code (`claude_docs/checks`, `.claude/hooks/lane-stop`, `.claude/agents/lane.md`, `.claude/hooks/lead-allowlist`, the skills) does otherwise. A doc that misleads the next session is a finding.

And: does the change do what increments 1 to 5 of the design ask, no less and no more? Where it departs from the design, is the departure said and argued?

Rules you keep by words: no WebFetch; no long test (no `task test`, no `task bench`, no image, no virtual machine); write nothing in the working tree. Any trial goes in your own copy under `/home/andreaaazo/.claude/jobs/3f2ce41d/tmp/critic/`, as a `git init` of a copy of the files, since `claude_docs/checks` reads git. `claude_docs/checks` and its modes write nothing, and may run in the working tree.

Reply with your table `| # | Finding | Gravity | Evidence | Sure | Refuted by |`, your runner-up, and what you found right.

### Reply

- **What I was given:** the uncommitted diff of the lane `self-improve` (`/home/andreaaazo/.claude/jobs/3f2ce41d/tmp/diff.patch`), the design `claude_docs/reports/designs/2026-12-16-self-improving-skills.md`, the user's answers and the two extra items, the bar, and the saved Claude Code docs (`hooks.md`, `sub-agents.md`, `skills.md`).
- **What I was not given:** the implementation report. It does not exist yet: both new ADRs name `reviews/2026-12-17-implementation-self-improving-skills.md`. The brief held no verdict from the author.
- **How I read the bar:** I read principles, the "Scale of gravity", `critique.md`, `README.md` ("Reports", "When to write what", "Checks"), ADR 0090, and the lines of ADR 0103 that 0111 and 0112 change. I read `principles.md` only at principle 6 and the checklist only at its "Scale of gravity". ADR 0110 I did not read.
- **Tools:** Read, Bash, WebSearch (not used), Yield (not used), SubagentHandback.
- **Where I worked:** every trial ran in `/home/andreaaazo/.claude/jobs/3f2ce41d/tmp/critic/`. `repo/` is a clone of the lane at e07aa6a with the diff applied and committed. `w/.claude/worktrees/t/` is a clone whose path matches the hook's pattern. I wrote nothing in the working tree.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **`claude_docs/checks` fails on the work as handed over, so its own hook blocks this lane.** ADRs 0111 and 0112 name a report under "Critique" that does not exist, and they are not marked `PENDING`. The scale says "a check fails" is blocking. Most likely this clears when the implementation report is written, but the work cannot be handed over before that. | blocking (until the report exists) | Run in the lane: `claude_docs/checks` printed `…0112-…md: its critique names no report that holds one, and is not marked PENDING`, the same for 0111, exit 1. `claude_docs/checks --changed` printed the same two lines. | reproduced | the report written, then `claude_docs/checks` printing nothing |
| 2 | **The hook lets a lane end a turn after it renames or deletes a file that another, unchanged doc still names.** `check_paths` now prints `<doc>: names <path>, which is missing`. `run_changed` keeps a fault only when its first field is a changed path. The missing path is changed (deleted), but the doc that names it is not, so the fault is dropped. The old format, `<path>: named by a doc, and missing`, would have been kept. So the format change (from finding 3 of the design's critic) breaks the hook's promise in G3 for this whole class of fault. | important | In `w/.claude/worktrees/t/monados`: `git mv claude_docs/skills/landing.md claude_docs/skills/landing2.md` and fix `skills.md`. Full `claude_docs/checks` prints `claude_docs/README.md: names claude_docs/skills/landing.md, which is missing`. `claude_docs/checks --changed` exits 0, and `.claude/hooks/lane-stop` exits 0 with no output. | reproduced | `--changed` keeping a fault that names a changed path in any field |
| 3 | **The author can still owe no lesson for a grave finding by leaving its row out of the verdicts.** `check_rows` loops over the verdict rows only. Nothing compares the rows of the reply, or its "N findings", with the verdicts. So the claim of ADR 0111 and `learning.md` that "the author cannot lower it to owe nothing" holds only for rows the author chose to write. This is the Goodhart hole of choice 4, one step up. | important | In `repo/monados`, a planted copy of the design dated 2026-12-18 with `- Skill: /progetta`: drop verdict row 1 (blocking in the reply), put `work:` on the other rows, change Count to "16 findings: 16 accepted". `claude_docs/checks` prints nothing for it. | reproduced | a check that each numbered row of a reply has a verdict row |
| 4 | **`FIRST_MEASURED_REPORT=2026-12-18` is a fixed date before this change can reach `main`.** Any lane that writes a report from 2026-12-18 on with the skills as they are on `main` (no `- Skill:` line) leaves a fault once this merges. That fault can only be fixed by rewriting a report, which `README.md` forbids ("never rewritten"). The worktrees `claude-docs` and `queue` are open at e81ae00. | important | A copy of `reviews/2026-12-17-implementation-lane-ci.md` saved as `2026-12-18-implementation-other-lane.md`: `…: no line "- Skill: /<name>" in its header`. `git worktree list` shows the two lanes at e81ae00. | reproduced (fault), inferred (timing) | a start date set at landing, or a rule that exempts reports written before the merge |
| 5 | **The docs still describe the close block as run after the merge, which is the cause of the escape this lane fixes.** The new `/consegna` close block does the merge itself, once the checks are green. Two lines were not updated: `skills.md:99` ("Close, once the pull request merged: the close block…") and `/lead-coordina` `SKILL.md:249` ("Once the user says the pull request merged, the user closes the lane with the second block"). So the coordinator will still send the user to the close block after a merge. If the user merged in the web page, the block now starts with `gh pr merge` on a pull request that is already merged. What gh does then is not verified. | important | `grep -n 'pull request merged' claude_docs/skills.md .claude/skills/lead-coordina/SKILL.md`; `consegna/SKILL.md:153` ("once the checks of the pull request are green … `gh pr merge --squash`") | verified (stale text), inferred (gh) | those lines changed to "once the checks are green" |
| 6 | **`skills.md`, "How a skill changes", keeps the old rule next to the new one.** It still says a fault "the user found instead goes into its bar … in the same turn and without being asked": the user as the only detector, and the session itself writing. `CLAUDE.md`, the new row of `README.md` and `learning.md` say "the user, CI or a machine", "by a session other than the one that erred", dispatched by the coordinator. `README.md` says the old text is replaced, never kept below the new. The new operative texts also drop "recorded in that turn", which "To decide" 2 kept and the user approved; ADR 0111 says it only in its Context. | important | `claude_docs/skills.md:236-241` against `CLAUDE.md:194-196`, `README.md:194`, `learning.md` "The escapes"; design §13 "To decide" 2 | verified | one rule in all four places, with "recorded in that turn" |
| 7 | **ADRs 0111 and 0112 change two user decisions of ADR 0103, which is still in force, but supersede nothing.** The two lines are Q2:93 ("no hook but the three of Q10 (the user decided)") and Q6:135 ("a miss written into its bar in the same turn"). `README.md:185` says: "A decision changed → a new ADR with 'Supersedes: NNNN'". The ADRs cite 0110 as precedent, but a precedent does not change the written rule. `claude_docs/checks --decisions claude_docs` lists 0103 unchanged, so a session that reads it finds the lane hook forbidden. | important | `0103-…md:93,135`; `README.md:185`; the Context of 0111 and of 0112 ("It supersedes none") | verified | a rule in `README.md` for changing part of an ADR, or a superseding ADR |
| 8 | **ADR 0111 understates its cost by about three times, and the departure from the design is not said.** It says the cost is "about 300 lines of the checks with the measure". The design estimated about 250 lines over all five increments. The diff adds 871 lines and removes 28, taking the script from 1,186 to 2,029 lines (+71%). Principle 18; and the design's own conflict, "Essential against Verifiable", was weighed at 250. | important | `git diff HEAD --numstat -- claude_docs/checks` gives `871 28`; `git show HEAD:monados/claude_docs/checks \| wc -l` gives 1186; 0111 "Why it wins" | verified | — |
| 9 | **`--changed` fires on the false positive that `landing.md` already lists, and the only way out is an edit with no content.** `topics/ci.md` covers `claude_docs/README.md`. This lane changes `README.md`, so `--changed` printed `claude_docs/README.md: changed, and its doc claude_docs/topics/ci.md not`. The author then set `In line with: e07aa6a` in `ci.md`, and in five other topics that no check asked for. The rule for `In line with` is about commits. Under the hook it becomes a way to silence the check by touching the file, and nothing tells the next session how to answer such a false positive. These are also edits in the area of the topics of `ci`, outside increments 1 to 5. | important | In `repo/monados`, with the six topics as at HEAD: `--changed` gives only the `ci.md` line above. Committed without the bumps, full checks give only `topics/ci.md: … trial without bumps`. The other five topics give nothing. | reproduced | a doc rule for a false positive under `--changed`, and the five bumps dropped |
| 10 | **`check_shape` and the parser disagree on numbered headings.** `PARSED_CRITIQUE_PATTERN` accepts `## 15. Independent critique`, but then stores the heading as "15. Independent critique", which never matches the title. `## 16. Sources` does not match the end marker either. Every design, DevOps audit and postmortem so far numbers its headings (16, 11, 12, 11). `README.md` now says `## <Title>`, so the first `/progetta` report written like its predecessors gets one fault. | minor | Planted design dated 2026-12-18: `no section "## Summary" where the "Report" of /progetta puts it`. `grep -c '^## [0-9]+\. '` over the reports. | reproduced | one heading form, accepted in both places |
| 11 | **A reply kept in a code fence is never read, so every row gets "no row in a reply".** `parse_report` skips fenced lines. The postmortem keeps its reply in a ```` ```text ```` fence, which is why `--metrics` shows 17 "unknown" for `/sre-indaga`. `critique.md`, "The report", does not say the reply must not be fenced. | minor | `--metrics` row of `/sre-indaga`: `0, 0, 0, 17`; the fence at lines 828-877 of the postmortem | reproduced | a line in `critique.md` |
| 12 | **"Held twice" counts rows, not runs.** `held_lessons` gets one entry per row, so two `held:` rows on the same file in one report fire the signal. `learning.md` says "in two runs". It also counts rows of any verdict. | minor | `checks`, `due_lessons`: `held_lessons[${held}]+="${file}#${number} "` | verified | one entry per report |
| 13 | **Small gaps against principles 6 and 15.** `sed -n '$p'` is a short option in a script (`--quiet` exists). `landing.md` says "about 72 s" with no source, and says the landing was "reported by its `/consegna`", while the escape was found by the user. `skills.md` dropped sourced facts (`mise trust --show`, "as `flake:check` and `test:unit` do") to stay at 300 of 300 lines. | minor | `checks`, `read_escapes`; `landing.md:14-16,174`; `git diff HEAD -- claude_docs/skills.md` | verified | — |
| 14 | **If the hook itself fails, the lane goes on with no check, in a background lane where no one may see it.** Examples: `jq` not on PATH, or the script not executable. `lead.md` sets `onFailure: block` on its own command hook; `lane.md` does not, and the option is not weighed. The author's reason partly holds: the cap of eight continuations resets on each tool call (`hooks.md:2992`), so a block on failure could loop. | minor | `.claude/agents/lead.md:16` against `lane.md`; `hooks.md:979` | verified | the trade-off written in `learning.md` |

- **Runner-up:** choice 3's runner-up, where the coordinator runs `claude_docs/checks` on a lane's worktree at each event of that lane on its board.
  - It needs no change to the user's "no hooks" decision, so no ADR that silently amends 0103 (finding 7).
  - It runs the full checks rather than a filter keyed on the first field, so it catches the rename and delete class the hook drops (finding 2).
  - It reaches every lane the coordinator sees, including those still at e81ae00.
  - The design scored it one point lower, only on D2 (words). With findings 2 and 9, the hook's "mechanism" holds less than claimed, so the gap on D2 is smaller than the score says.

- **Right as it is:**
  - The hook blocks by JSON with exit 0, passes on `stop_hook_active`, passes on a path outside `.claude/worktrees/`, and passes on a fault outside the lane's changes. All reproduced in `w/.claude/worktrees/t`. Using JSON instead of exit 2 is argued correctly (`hooks.md:849`).
  - Frontmatter hooks fire when `lane.md` runs as the main session through `--agent` (`sub-agents.md:804`). Exec form with `args: []` matches `lead.md` and `hooks.md:488-490`.
  - The gravity is joined from the reply by number, a grave accepted finding with no lesson fails, and the Count lines are compared with the verdicts. All seen on the planted report.
  - The 500-line limit of a `SKILL.md` has its source (`skills.md:577`). `--due` is in the coordinator's allowlist, and the check of its `bash` fences passes.
  - `--metrics` reads only the repo, in 0.55 s, and exits 0. `--changed` takes 6.8 s against the "about 6 s" in the docs.
  - The `/consegna` escape is fixed in its bar with `gh pr merge --squash`, squash being the only merge method allowed (`.github/settings.json:187-189`), and counted in "Escapes" under the user.
  - The two open points of `landing.md` (b) were taken off its "Open points", their answers moved into its text (finding 13 on the source of the 72 s).
  - Departures that are said: T5 dropped, as the user decided; no signal for the evaluation of `/lead-coordina`, with its reason; `--read` replaced by the map of `each_doc`, as an open point; `lead.md` untouched; `CLAUDE.md` at 200 lines.
  - Increments 1 to 5 are all present: `/progetta` validates the request itself, `/implementa` and `/devops-implementa` have numbered reports, and `/staff-pianifica` has the area `claude_docs`. Increment 5 is gated through the signals of `--due`, a fair reading of "after ten runs, or the first due signal".

### Brief M

Run a mutation trial on a change of monados, in your own scratch copy only. Never write in `/home/andreaaazo/Dev/monad/.claude/worktrees/self-improve`, the working tree: read it only. No WebFetch. Nothing longer than the two harness scripts below: no `task test`, no image, no virtual machine.

The change: `/home/andreaaazo/.claude/jobs/3f2ce41d/tmp/diff.patch`. The code under trial: `monados/claude_docs/checks` (its modes `--metrics`, `--due` and `--changed`, its check of the reports of the skills, the limit of a `SKILL.md`, its checks of the hooks) and `monados/.claude/hooks/lane-stop` (the `Stop` hook of a lane).

The tests that cover it are two harness scripts: `/home/andreaaazo/.claude/jobs/3f2ce41d/tmp/t.sh` (T1 to T3: planted reports and history, run with the new and the old checks) and `/home/andreaaazo/.claude/jobs/3f2ce41d/tmp/t4.sh` (T4: the hook on planted worktrees, and the checks of the hooks). Both read the variable `J`: a folder that holds `scratch-path`, a file with the path of a committed scratch repo, and `checks.old`, the old `claude_docs/checks`.

Setup: `M=/home/andreaaazo/.claude/jobs/3f2ce41d/tmp/mut`; copy `t.sh`, `t4.sh` and `checks.old` from `/home/andreaaazo/.claude/jobs/3f2ce41d/tmp/` into it; build `$M/base` from the working tree with `mkdir -p "$M/base" && cd /home/andreaaazo/Dev/monad/.claude/worktrees/self-improve && git ls-files -z --cached --others --exclude-standard | tar --null -T - -cf - | tar -xf - -C "$M/base"`, then in `$M/base`: `git init -q -b main && git add -A && git -c commit.gpgSign=false -c user.name=t -c user.email=t@t commit -qm base`; write the path `$M/base` into `$M/scratch-path`. Run `J=$M bash $M/t.sh` and `J=$M bash $M/t4.sh` once: each must end with "fail 0".

Then make five or six mutants, each one small fault the tests should catch, in `monados/claude_docs/checks` or `monados/.claude/hooks/lane-stop` of `$M/base`: a value changed (a threshold, a date), a condition inverted, a definition dropped, an element left out of a list (a kind of lesson, a kind of subagent), an assertion relaxed. Choose the ones a real bug would look like. Commit each mutant in `$M/base` before you run the harness that covers it, and revert it after. Record which expectation failed, or "survived".

Reply in the table `| # | Finding | Gravity | Evidence | Sure | Refuted by |`, one row a mutant: the finding is the mutant (its file, its line, what changed); the gravity `important` for a survivor and `minor` for a mutant killed; the evidence is the command and the expectation that failed, or "survived".

### Reply M

I ran 8 mutants against the change. 6 were killed and 2 boundary mutants survived. I wrote only in `/home/andreaaazo/.claude/jobs/3f2ce41d/tmp/mut`; the working tree was only read. Before the trial both harness scripts passed on the unmutated base copy: `t.sh` with pass 28, fail 0 and `t4.sh` with pass 19, fail 0. I committed each mutant in `$M/base` before running its harness and reverted it after with `git reset --hard HEAD~1`. `$M/base` is back at its base commit `e8809aa` and has no uncommitted changes. The driver script is `/home/andreaaazo/.claude/jobs/3f2ce41d/tmp/mut-run.sh`.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| M1 | `claude_docs/checks:193`: `bar` dropped from the kinds of lesson in `LESSON_PATTERN` | minor | `J=$M bash $M/t.sh`: FAIL T3 checks (present): `lessons.md: finding 2` (pass 27, fail 1) | yes | - |
| M2 | `claude_docs/checks:199`: `critic` dropped from `SUBAGENT_KINDS` | minor | `t.sh`: FAIL T1 due (new no): `^/revisiona: its critic gave nothing in its last 5 runs` | yes | - |
| M3 | `claude_docs/checks:197`: `GRAVE_PATTERN` relaxed to `^(blocking\|important\|minor)$`, so a minor accepted finding counts as useful | minor | `t.sh`: FAIL T1 due (new no): `^/revisiona: its critic gave nothing in its last 5 runs` | yes | - |
| M4 | `claude_docs/checks:385`: `count <= SKILL_LIMIT` became `count < SKILL_LIMIT`, so a `SKILL.md` of exactly 500 lines is wrongly flagged | important | survived: `t.sh` pass 28, fail 0. T3 plants the existing `spiega/SKILL.md` plus 501 lines, far above the limit, so nothing tests the boundary at 500 against 501 | yes | - |
| M5 | `claude_docs/checks:1000`: `-x ${LANE_HOOK}` became `-f ${LANE_HOOK}`, so a `lane-stop` that is not executable is accepted | minor | `J=$M bash $M/t4.sh`: FAIL `the hooks check: lane-stop not executable` (want yes) | yes | - |
| M6 | `claude_docs/checks:1158`: the guard `((${#own[@]} == 0)) \|\| return 0` of `changed_without_doc` replaced by `true`, so a path is flagged even when its doc changed too | minor | `t4.sh`: FAIL `the doc changed with its path: no line for it` (want no): `Taskfile.yml: changed` | yes | - |
| M7 | `.claude/hooks/lane-stop`, the `faults=` line: `--changed 2>&1` became `--changed 2>/dev/null`, so the error message of a broken checks is lost from the block reason | minor | `t4.sh`: FAIL `a broken checks blocks once, by JSON, with its message` (want yes): `failed with status 3.*No such file or directory: boom` | yes | - |
| M8 | `claude_docs/checks:1880`: `days < PLAN_DAYS` became `days <= PLAN_DAYS`, so the plan is due one day late | important | survived: `t.sh` pass 28, fail 0. The planted history gives 39 days since the plan of 2026-12-24 (`SOURCE_DATE_EPOCH` set to 2027-02-01), against `PLAN_DAYS=25`, so nothing tests the boundary at exactly 25 days | yes | - |

Both survivors are off-by-one changes to a threshold. The tests plant values far above each limit and never one at the limit:
- **M4:** a T3 case with a `SKILL.md` of exactly 500 lines (not flagged) and one of 501 (flagged) would kill it.
- **M8:** a T1 history with exactly 24 days (not due) and 25 days (due) since the last plan would kill it.

`PLAN_RUNS` and `SUBAGENT_RUNS` are likely untested at their boundaries in the same way. That is an inference: I did not mutate them.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted | This report holds the critique the two ADRs name; `claude_docs/checks` and `--changed` print nothing with it in place (Tasks). | work: an ADR names its report before the report exists, inside one run |
| 2 | Accepted | `run_changed` keeps a fault of a missing path when that path is changed, beside the first field. T4: `git mv` of `claude_docs/skills/landing.md` blocks with `names claude_docs/skills/landing.md, which is missing`; with the fix reverted, `FAIL a renamed doc another doc still names blocks`. | check: `--changed` keeps a missing path that the lane changed |
| 3 | Accepted | `check_rows` prints `finding N, <gravity> in its reply, has no row in the verdicts` for each grave row of a reply with no row of its number in the verdicts. T3: the planted reply row 5, important, with no verdict row; with the fix reverted, the case fails. `critique.md`, "The verdicts", says it. | check: a grave row of a reply owes a row of the verdicts |
| 4 | Accepted | `collect_reports` marks a report new when `git diff --name-only --relative main` or `git ls-files --others` lists it; `check_reports` reads only those. T2: a report of 2026-12-18 with no line `- Skill:`, committed on `main`, gives no fault; with the fix reverted, it does. README "Checks", `critique.md` and `learning.md` say it. | check: the report checks read only reports the tree adds against `main` |
| 5 | Accepted | `claude_docs/skills.md`, "Close", and `/lead-coordina`, its step after `/consegna`, now say "once the checks of the pull request are green", the block merging it. The merge is `gh pr merge --squash --delete-branch=false`: in `gh` 2.107.0, `pkg/cmd/pr/merge/merge.go`, `deleteLocalBranch` prompts only when `!IsDeleteBranchIndicated`, which the flag sets, and on a pull request merged already warns "was already merged" and returns nil, so the block goes on. | work: a fact said in three places, two missed; one place per fact is the task of the lane `claude-docs` |
| 6 | Accepted | "How a skill changes" of `claude_docs/skills.md` rewritten in place: the user, CI or a machine, a session other than the one that erred, recorded in the same turn; the same words in `CLAUDE.md`, the row of `claude_docs/README.md` and `learning.md`. | held: `CLAUDE.md` |
| 7 | To decide | Evidence cannot settle it: ADR 0110 already changed a line of 0103 and superseded none, and `README.md` speaks of a decision changed, not of a line of one. Recommended: keep "supersedes none" and write it as a rule of `README.md` for a change of part of an ADR, since the lane `claude-docs` splits 0103 next; else a merged ADR superseding 0103, or a status "Amended by". It goes to the user, and to the "Open points" of `learning.md`. | |
| 8 | Accepted | ADR 0111, "Why it wins", and the departures of this report give the measured cost, 1186 to 2064 lines against about 250 in the design, by function. | work: the cost of this work, measured |
| 9a | Accepted | `claude_docs/README.md`, "When to write what", extends the row of `In line with:` to a path `--changed` lists whose doc says nothing it changed, and one bump of a topic calling for all six; `learning.md`, "Open points", says the cycle. | work: the answer to a false positive of `--changed`, in its row |
| 9b | Rejected | `--changed` with only `ci.md` bumped lists its four parts, and with those `release.md`; the six bumps are what the hook asks (Rebuttal). Withdrawn by the critic after the rebuttal. | |
| 10 | Accepted | One heading form: `## <Title>` with no number, the form `check_critiques` reads; `parse_report` matches the heading of the critique and of the sources whole; `claude_docs/README.md`, "Reports", says "with no number". T2: a report with numbered headings fails, `no section "## Agreed"`. | check: one form of heading for every report |
| 11 | Accepted | `parse_report` keeps the rows of a reply inside a code fence. T2: a reply in a fence with rows `M1` passes; with the fix reverted, `FAIL T2 checks (present): implementation-fenced.md`. `critique.md` says it. | |
| 12 | Accepted | `due_lessons` counts a `held:` once a report and only on an accepted finding. T1: two rows of one report, and one rejected row, do not fire; with the fix reverted, `FAIL T1 due (present): twice.md: held twice`. | |
| 13 | Accepted | `sed --quiet --expression='$p'`; `claude_docs/skills/landing.md` gives the source of the 72 s and of the landing, the reply of the `/consegna` of the lane `landing`, and the user as the finder of the escape; `claude_docs/skills.md` gets back "as `flake:check` and `test:unit` do". `mise trust --show` stays out, for its 300 lines. | |
| 14 | Accepted | `learning.md`, "The hook of the lanes", weighs `onFailure: block` and says why not: a hook that fails before it reads `stop_hook_active` would block every stop, the cap of eight resetting at each tool call (`hooks.md`, "Stop"). | |
| M4 | Accepted | A case at the boundary: a `SKILL.md` of 500 lines passes and one of 501 fails. With the mutant, `FAIL T3 checks (present): security-analizza/SKILL.md`; without it, 37 of 37. | work: the case lives in the harness of this run, since no test of the repo covers `claude_docs/checks` (ADR 0103) |
| M8 | Accepted | A case at the boundary: 25 days after the plan it is due, 24 days after it is not. With the mutant, `FAIL T1 d25`; without it, 37 of 37. | work: the case lives in the harness of this run, since no test of the repo covers `claude_docs/checks` (ADR 0103) |

### Rebuttal

The message sent back:

Rebuttal of finding 9, its second part only: one finding, rejected, sent back once with its counter-evidence.

Finding 9 is split. 9a, the missing doc rule for a false positive under `--changed`: accepted; `claude_docs/README.md`, "When to write what", now extends the row of `In line with:` to a changed path that `--changed` lists and whose doc says nothing it changed, and `claude_docs/skills/learning.md` says it in its "Open points". 9b, "the five other topics that no check asked for": rejected.

Counter-evidence for 9b, in the working tree `/home/andreaaazo/Dev/monad/.claude/worktrees/self-improve/monados`, rerun just now: with only `claude_docs/topics/ci.md` bumped (the other five reverted with `git checkout -- claude_docs/topics/release.md claude_docs/topics/ci/{alerts,checks,github,renovate}.md`), `claude_docs/checks --changed` printed:

claude_docs/topics/ci.md: changed, and its doc claude_docs/topics/ci/renovate.md not
claude_docs/topics/ci.md: changed, and its doc claude_docs/topics/ci/github.md not
claude_docs/topics/ci.md: changed, and its doc claude_docs/topics/ci/alerts.md not
claude_docs/topics/ci.md: changed, and its doc claude_docs/topics/ci/checks.md not

With those four bumped too, it printed `claude_docs/topics/ci/github.md: changed, and its doc claude_docs/topics/release.md not`; with all six bumped, none of these lines. Each part of `ci/` names `claude_docs/topics/ci.md`, and `release.md` names `ci/github.md`, so under `--changed`, which the hook of a lane runs, the bump of `ci.md` asks for the other five: the cycle of the topics that the "Open points" of `claude_docs/skills/landing.md` name. Your trial without the bumps committed them and ran the full checks, which read commits, not the working tree.

Withdraw 9b, or keep it with new evidence. Write nothing in the working tree.

The answer of the critic:

I withdraw finding 9b: your counter-evidence holds, and I reproduced it.

**What I reran.** I worked in my own clone, `/home/andreaaazo/.claude/jobs/3f2ce41d/tmp/critic/w/.claude/worktrees/t/monados`: e07aa6a plus the lane's diff left uncommitted, with only `topics/ci.md` bumped and the other five topics as at HEAD.

`claude_docs/checks --changed` printed:

```
claude_docs/topics/ci.md: changed, and its doc claude_docs/topics/ci/renovate.md not
claude_docs/topics/ci.md: changed, and its doc claude_docs/topics/ci/github.md not
claude_docs/topics/ci.md: changed, and its doc claude_docs/topics/ci/alerts.md not
claude_docs/topics/ci.md: changed, and its doc claude_docs/topics/ci/checks.md not
```

With no topic bumped, it printed only `claude_docs/README.md: changed, and its doc claude_docs/topics/ci.md not`.

**Why I withdraw it.** Under `--changed`, which is what the hook runs, bumping `ci.md` brings in its four parts, and bumping `ci/github.md` brings in `release.md`. So all six edits are needed for the hook to pass.

**Where my trial went wrong.** It committed the change and ran the full checks, which read commits and not the working tree. It tested the wrong mode.

**What this adds to 9a, which you accepted.** One false positive on `claude_docs/README.md` forces six edits with no content, through the cycle of the topics that the "Open points" of `claude_docs/skills/landing.md` already name. Your new rule (`README.md`, "When to write what", and the "Open points" of `learning.md`) should say that one bump can bring in the whole cycle. Otherwise the next session will find out the way this lane did. I did not read your new text, since it was written after my run.

The rest of my findings are unchanged. I wrote nothing in the working tree.

## Sources

- The design: `claude_docs/reports/designs/2026-12-16-self-improving-skills.md`, its
  increments 1 to 5 and its T1 to T4.
- The documentation of Claude Code 2.1.351, read with `curl` from
  `code.claude.com/docs/en/` on 2026-12-17: `hooks.md` ("Exit code output", "Stop
  decision control", "Hooks in skills and agents", the cap of eight continuations),
  `sub-agents.md` (the hooks of the frontmatter of an agent run with `--agent`),
  `skills.md` ("Add supporting files": keep `SKILL.md` under 500 lines).
- `gh` 2.107.0, `pkg/cmd/pr/merge/merge.go` at the tag `v2.107.0`: `canMerge`, the state
  `BLOCKED`, `deleteLocalBranch` and `IsDeleteBranchIndicated`.
- `.github/settings.json`, the ruleset `main-branch`: the squash merge only, the checks
  `Gate` and `GitGuardian Security Checks`, the review threads resolved, no merge queue.
- The reply of the `/consegna` of the lane `landing`, relayed by the coordinator in the
  dispatch of 2026-12-17: the first real landing, `ce97d97`, #100, and the 72 s of
  `task verify`.
- ADRs 0103, 0110, 0111 and 0112; `claude_docs/critique.md`; `claude_docs/README.md`.
