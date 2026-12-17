<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of cost and speed of the skills, 2026-12-17

- Skill: /implementa
- Cost: $10.16 at list price, 35 min, 150 requests; claude-opus-5-5 requests 150, input 290, cache writes 5 min 123066, cache writes 1 h 257841, cache reads 21249843, output 161672; first prefix 46844, peak context 278586.
- Commit of `HEAD`: `e07aa6a04a4e210bb6c381e64c1b3e1bf3a5d031`, with the uncommitted work of the lane `self-improve`.

## Agreed

- Increment 1, measure and budgets (ADRs 0116, 0117), of
  `claude_docs/reports/designs/2026-12-17-cost-and-speed-of-the-skills-2.md`, which
  replaces the first version; no review `design-cost-and-speed-of-the-skills` exists.
  The user answered its three "To decide" yes, as recommended, on 2026-12-17 (the
  arguments of this run, from `/lead-coordina`). Increments 2 and 3 are later sessions.
- Level: normal, because the change is "a change of a skill ... or of
  `claude_docs/checks`, whose failure is silent" (`claude_docs/critique.md`, "The level
  of a run"); every point is a two-way door, text and Bash in git, with no machine, ISO
  or pipeline reached.

## Points

1. `--cost SESSION` in `claude_docs/checks`, done, two-way. It reads `<id>.jsonl` under
   `projects/` of `CLAUDE_CONFIG_DIR` or `~/.claude`, and beside it
   `subagents/agent-*.jsonl` and the compactions of `subagents/model-calls/*.jsonl.record`,
   each request once (by `message.id`, a compaction by `requestId`), from the last record
   that invokes a skill, priced by `PRICES` (Opus 5.5, Sonnet 5.5, Haiku 5.5 on its two
   tiers), and prints the line `- Cost:`. Proof: `COST_CASES`, nine planted sessions, run
   by `check_cost` in each `claude_docs/checks`. Red in a scratch copy (a clone with the
   lane's tree, every file added), one mutant at a time, `bash claude_docs/checks`, each
   printing a fault: requests not deduplicated; a compaction dropped; the subagents not
   read; minutes floored; the input price of Opus, then of Sonnet, times ten; the writes
   of Sonnet swapped; the rounding removed; the long tier of Haiku priced as the short;
   the start of the skill ignored; the first prefix unsorted; the peak taken as the last
   request; a transcript found twice let through; the check of the inference region, of a
   cost of zero, of a write not split, of fast mode, of a model with no price, of
   requests in subagents alone, each removed. Green: `$4.44 at list price, 21 min, 7
   requests` in the tree, equal to the sum by hand. On the PC: session `2665cb62` gives
   207 requests, output 298084 and reads 38633181, equal to an independent `jq` count of
   its 206 messages and its one compaction.
2. `- Cost:` in each report, done, two-way: the line in the "Report" of nine
   `SKILL.md`, named in the reply when over budget; `parse_report` reads it; the checks
   fail on a report they hold with none. Proof: the planted report of `check_cost`; red
   with `COST_PATTERN` broken. The fault itself, by a trial in the copy: five planted
   reports of 2026-12-18, one with no `- Cost:`, give the fault for it alone; with the
   fault removed, none.
3. The sums of `--metrics`, done, two-way: columns "Cost at list price" and "Minutes"
   per skill. Proof: the run in the tree prints them; no planted case, as `--metrics`
   reads the repo itself (an open point of `claude_docs/skills/learning.md`).
4. The budgets and the line of `--due`, done, two-way: `BUDGETS` light 300 cents and 15
   min, normal 1000 and 30, full 2000 and 60; `due_budgets` passes the costed runs of
   each level, by date, to `budget_line`, which compares the medians of the last five.
   Proof: `BUDGET_CASES`, six lists, and a case of `due_budgets` on planted runs of two
   levels out of the order of their dates. Red: the median taken as the maximum; `>=`
   for `>`, in dollars and in minutes; the minutes unsorted; the first five runs for the
   last five; the runs unsorted by date; the filter of the level removed.
5. `/consegna` sums the lane into the body of the pull request, done, two-way: step 8 of
   "The landing" and its "Report". Only words, proven by its next run.
6. Docs and ADRs, done: `claude_docs/README.md` ("Reports", "Checks"),
   `claude_docs/skills/learning.md` ("The cost", "The signals", "Open points"),
   `claude_docs/skills/landing.md`, `claude_docs/skills.md`, ADRs 0116 and 0117 and
   their lines in the register.
7. The answers of the user recorded: answer 3 in ADR 0117 and "The cost"; answers 1 and
   2 in the "Open points" of `claude_docs/skills.md`, for the ADRs 0118 to 0120 of
   increments 2 and 3; finding 5 of the queue was already in the "Open points" of
   `claude_docs/skills/coordinator.md`.
8. Not done, stopped on it: the ceiling of 2400 lines on `claude_docs/checks` (answer 2,
   increment 2) no longer holds. The checks had 2356 lines and now hold 2738, most of the
   growth the planted cases the critique asked for; the design planned about 250 lines
   for the whole of it. To decide by the user before increment 2: raise the ceiling to
   about 2800 lines (recommended: the tables are the proof, and a ceiling the checks
   cannot meet would fail every lane), or move the cost into a script of its own, which
   the design did not propose.

## Surface

None: no host, no slice, nothing a machine runs. `--cost` reads the transcripts of the
user's config folder, read only, on the PC.

## Rollout

No machine: no `switch`, no `boot`. After the landing the owner runs
`claude_docs/checks`, empty, and reads `- Cost:` in the next report of a skill. The
signal to go back: `--cost` failing on a real session after an update of Claude Code, or
a cost of zero.

## Tasks

- `task check` from `monados/`: "all checks passed!", exit 0. `task test:unit`: 95/95,
  exit 0. `tools/checks/scripts/bash/check .` from the root, the ShellCheck 0.12.0 and
  shfmt that root `task check` runs: exit 0 (finding 1 of the critique). `claude_docs/checks`:
  empty.
- Only CI: nothing; `claude_docs/` is not checked in CI (ADR 0099), and the Bash lint of
  the root runs in `task verify`, green here.

## Verified

- Verified: the prices on `pricing.md` (Opus 5.5 $4, $5, $8, $0.20, $20; Sonnet 5.5
  half; Haiku 5.5 on two tiers at 100,000 tokens); `${CLAUDE_SESSION_ID}` in
  `skills.md`; the transcript layout on the PC; each test red then green; ShellCheck
  0.12.0 with the repo's `shellcheckrc`, and shfmt, clean.
- Not verified: where a lane run `--bg` writes its transcript; the price of fast mode
  and of US-only inference, which fail loud; web searches, not counted.

## Way back

Revert the change: `claude_docs/checks`, the nine `SKILL.md` and `/consegna`, the docs
named in point 6, and delete ADRs 0116 and 0117 and their lines, drafts of the lane.

## Independent critique

- Level: normal, because the change is a change of skills and of `claude_docs/checks`,
  whose failure is silent (`claude_docs/critique.md`, "The level of a run").
- Critic: `.claude/agents/critic.md`.
- Count: 9 findings: 8 accepted, 0 rejected, 1 to decide. Cost: 128206 tokens, 8
  minutes, as the completion of the subagent reports them.

### Brief

````markdown
You are the independent critic of a change to monados (repo at /home/andreaaazo/Dev/monad/.claude/worktrees/self-improve, module in its `monados/` folder). Try to prove it wrong, with evidence anyone can rerun. Change nothing in the repo; do any trial in a `mktemp -d` copy. Never run a long test (no VM, no image, no `task test`); `claude_docs/checks` and jq runs are fine. If a trial in a copy of the repo needs mise, set `MISE_TRUSTED_CONFIG_PATHS=<copy>` in the environment; never run `mise trust`.

## The work

Increment 1, "measure and budget" (ADRs 0116 and 0117), of the design `monados/claude_docs/reports/designs/2026-12-17-cost-and-speed-of-the-skills-2.md` (read its C1, Plan item 1, Tests, Pre-mortem and To decide 3). The user answered its three "To decide" yes, as recommended, on 2026-12-17; increments 2 and 3 are later sessions and are NOT part of this change. Answer 3: budgets light $3/15 min, normal $10/30 min, full $20/60 min, read and flagged, never blocking; a trial of Sonnet 5.5 on /consegna after 5 measured runs.

The diff of this change alone is in `/home/andreaaazo/.claude/jobs/55adc21b/tmp/diff.txt` (the worktree also holds uncommitted work of earlier sessions of the lane that is not under review). It contains:
- `claude_docs/checks`: full diff against its state before this change (base copy at `/home/andreaaazo/.claude/jobs/55adc21b/tmp/base/checks`): the mode `--cost SESSION`, `PRICES`, `COST_PATTERN`, `BUDGETS`, the parse of `- Cost:` in `parse_report`, the fault in `check_reports` for a report with no `- Cost:`, the columns of `--metrics`, `due_budgets`/`budget_line` in `--due`, and the planted tables `COST_CASES`/`BUDGET_CASES` run by `check_cost` (the scratch folder moved from `check_hooks` to `run_checks`).
- Word diffs of the "Report" of nine `.claude/skills/*/SKILL.md` (base copies in `/home/andreaaazo/.claude/jobs/55adc21b/tmp/base/skills/`; the base paragraphs were rewrapped, so only words count).
- Filtered hunks of `claude_docs/README.md`, `claude_docs/skills/landing.md`, `claude_docs/skills.md`, `.claude/skills/consegna/SKILL.md` (step 8 of "The landing" and the last bullet of "Report"), `claude_docs/decisions/README.md` (the lines 0116 and 0117).
- Not in the diff file, untracked: `claude_docs/decisions/0116-*.md` and `0117-*.md` (new), and in the untracked `claude_docs/skills/learning.md` this change wrote: the ADR sentence of its intro, the whole section "## The cost", the last row of the table of "## The signals", and the last two bullets of "## Open points". Read them in place.

## The bar

`monados/claude_docs/principles.md`, the checklist `monados/.claude/skills/revisiona/checklist.md` with its "Scale of gravity", `monados/claude_docs/README.md` ("Reports", "An argued choice", "Limits"), `monados/claude_docs/critique.md`, and the ADRs in force of the area `claude_docs` (`monados/claude_docs/checks --decisions claude_docs .claude`). Facts of Claude Code: `code.claude.com/docs/en/` (skills.md for `${CLAUDE_SESSION_ID}`, cli-reference.md); prices: `platform.claude.com/docs/en/about-claude/pricing.md`. Real transcripts are under `~/.claude/projects/` (read-only).

## Questions

1. Correctness of `--cost`: does it count every request once (main, `subagents/agent-*.jsonl`, compactions in `subagents/model-calls/*.jsonl.record`), price each kind right, compute minutes, first prefix and peak right, fail loud where it should? Is anything silently dropped or double counted on real transcripts?
2. Are the planted tests strong enough: does each case fail when the code it covers is wrong? Name any mutant that survives.
3. The fault on a missing `- Cost:`, the `--metrics` sums and the `--due` budget line: right, and right on the boundaries (median, last five by date, the level)?
4. Does the change do what increment 1 agreed and nothing more; does any part conflict with the design or with increments 2 and 3 as agreed (e.g. the ceiling of 2400 lines on `claude_docs/checks`)?
5. The fidelity of the docs: do `claude_docs/README.md`, `claude_docs/skills/learning.md`, `claude_docs/skills/landing.md`, `claude_docs/skills.md`, the skills and the ADRs say what the code does, no more and no less? Are ADRs 0116 and 0117 argued as "An argued choice" asks, with real alternatives and a proof for each risk?

Reply with numbered findings, each: the claim, its gravity on the Scale of gravity (blocking, important, minor), the evidence with the command to rerun it, and the fix you suggest. Say "0 findings" if nothing holds. End with the count of findings and the tokens you think you used.
````

### Reply

````markdown
- **What I was given:** the diff of increment 1 at `/home/andreaaazo/.claude/jobs/55adc21b/tmp/diff.txt`, the base copies, the untracked ADRs 0116 and 0117 and `claude_docs/skills/learning.md`, the design, and the bar. The brief held no verdict from the author.
- **What I was not given:** the implementation report the ADRs name, `claude_docs/reports/reviews/2026-12-17-implementation-cost-and-speed-of-the-skills.md`. It does not exist yet, so `claude_docs/checks` in place prints 2 faults today, "its critique names no report", one for 0116 and one for 0117.
- **Tools:** Read, Bash, WebSearch, Yield, SubagentHandback. I edited nothing in the repo. The mutants ran in a `mktemp -d` copy of `claude_docs/checks` alone, and the scratch is deleted.

## Findings

**1. Blocking: `task check` fails, because pinned ShellCheck rejects the new code.**
- **Claim:** root `task check` runs `checks:bash:check` → `scripts/bash/lint .` → ShellCheck 0.12.0 with `--rcfile tools/checks/config/bash/shellcheckrc` (`enable=all`) on every Bash file, and that includes `monados/claude_docs/checks`. The new code fails it. The base file passes.
  - SC2178 at lines 2326 and 2366. `minutes` is a scalar in `run_cost`, but ShellCheck sees it as the `local -A minutes` of `run_metrics`.
  - SC2128 at line 2375.
  - SC2310 and SC2312 at line 2345, on `"$(cost_program)"` inside `||`.
- **Breaks:** principle 5, and CI (`task verify`).
- **Evidence:** reproduced.
  ```
  SC=~/.local/share/mise/installs/shellcheck/0.12.0/shellcheck-v0.12.0/shellcheck
  $SC --rcfile=../tools/checks/config/bash/shellcheckrc claude_docs/checks          # exit 1
  $SC --rcfile=../tools/checks/config/bash/shellcheckrc /home/andreaaazo/.claude/jobs/55adc21b/tmp/base/checks   # exit 0
  ```
- **Fix:** rename the scalar in `run_cost`, e.g. `span`. Build the jq program into a variable before the call, as the rest of the file does.
- **Refuted by:** a `task check` log on this tree that exits 0.

**2. Blocking: the change sets aside a user decision.**
- **Claim:** the user answered "To decide" 2 yes on 2026-12-17, and it includes "checks 2400" (design, line 136). This increment takes `claude_docs/checks` from 2356 to 2652 lines.
- **What the change writes:** `claude_docs/skills.md` line 299 says "the ceiling of 2400 lines for `claude_docs/checks` there no longer holds, as its implementation report of increment 1 says". That report does not exist.
- **Breaks:** a choice of the user (principle 14, and the "(the user decided)" rule in `monados/CLAUDE.md`). Increment 2 cannot add its "checks fail past a ceiling" fault without the checks failing on themselves.
- **Evidence:** verified. `wc -l claude_docs/checks` gives 2652. `grep -n 2400 claude_docs/skills.md` finds line 299.
- **Fix:** take the conflict to the user as a "To decide": raise the ceiling, or cut about 250 lines. Until then, write it as an open point, not as a fact. Or shrink this increment, e.g. drop `cost_call`/`plant_transcripts` in favour of a fixture folder.
- **Refuted by:** a message from the user lifting the 2400 ceiling.

**3. Important: a run that spawns a built-in Haiku subagent gets no cost line, and its lane is held.**
- **Claim:** `PRICES` holds only Opus 5.5 and Sonnet 5.5. The pinned Claude Code (2.1.351) runs its built-in `claude-code-guide`, `web-fetch` and `Explore` agents on `claude-haiku-5-5`. On this PC, 7 subagent transcripts did so, 2 of them in monados sessions since 2026-12-16.
- **What breaks:** such a run makes `--cost` exit 70 with "no price for the model claude-haiku-5-5". The skill cannot write `- Cost:`, `check_reports` then faults, and the lane's Stop hook blocks the turn.
- **The table cannot simply take a Haiku row:** Haiku 5.5 has two price tiers, by prompt length over 100,000 tokens (`pricing.md` lines 36–37 and 257), and the 6-column table has no place for that. So learning.md's "a new model ... gets its price there first" does not hold for Haiku.
- **Evidence:** reproduced. `claude_docs/checks --cost 840e82e5-2206-4961-b8d6-a3263a010d12` exits 70. The `*.meta.json` files beside those transcripts show `"agentType":"claude-code-guide","model":"claude-haiku-5-5"`.
- **Fix:** add Haiku 5.5 with its two tiers, chosen per request by input + writes + read > 100000. Or forbid built-in Haiku agents in the skills, and say so.
- **Refuted by:** a skill bar that prevents any built-in Haiku agent.

**4. Important: one session that runs two skills is counted twice, silently.**
- **Claim:** `--cost SESSION` measures the whole session up to now. Session `55f97835` (one `sessionId`) ran `/devops-analizza` at 03:32 and then `/devops-implementa` at 04:09.
- **What breaks under ADR 0116:**
  - Both reports would carry `--cost 55f97835`, and the second line includes the first run, so `--metrics` and the `--due` medians are inflated.
  - The same happens when `/consegna` runs in the session of `/implementa`: the body sums the report's line plus a `/consegna` line that already contains it.
- **What the docs say:** nothing states "one run, one session", and nothing detects a breach. Increment 2 (one session per increment) is not agreed for sessions the user starts by hand.
- **Evidence:** reproduced. `grep -o '<\command-name>/[a-z-]*' <55f97835 transcript>` lists both skills. `jq -r .sessionId` gives a single id.
- **Fix:** measure from the last user record that invokes the skill (`<\command-name>/<skill>`), or fail loud when the transcript holds more than one skill invocation.
- **Refuted by:** a rule, enforced somewhere, that a session runs a single skill.

**5. Important: the planted tests let real mutants live, and the ADRs claim proofs that do not exist.**
- **Method:** each mutant applied to a scratch copy of `claude_docs/checks`, then `check_cost` run. Every mutant below passes all cases:
  - M1 and M15: the input price of Opus or Sonnet ×10 or more. 16 and 2 tokens cannot move a cent.
  - M2: the 5 min and 1 h write prices of Sonnet swapped. Sonnet has 0 writes in the planted session.
  - M3: `+500000` rounding removed.
  - M4: no sort of the minutes in `budget_line`. Every case's middle minute is already the median.
  - M5: `times[middle] >=`. No case has a minute median equal to its budget.
  - M6: the `inference_geo` check replaced by `true`.
  - M7: `== 1` → `>= 1`. "Found twice" is untested.
  - M8: `sort_by(.time)` removed from the first prefix.
  - M9: the peak replaced by the last request.
  - M10: "no request in the transcript of the session itself" removed.
  - Killed, as a control: M13, `dollars >=`.
- **Untested code:** `due_budgets`, which filters measured runs by level and takes the last five by date, has no case at all. The table calls `budget_line` directly.
- **False claims in the docs:**
  - ADR 0116, Risks: "fast mode or US-only inference ... the cases of the table, one each". There is no US-only case.
  - ADR 0117, Risks: "only those of the level ... the last five by date: the cases of the budgets table". Its Confirmation: "fails when `--due` gives another line". Neither holds.
  - learning.md: "a transcript missing or found twice ... a request not at standard speed and global inference ... each a case of its table". Found twice and US-only have no case.
- **Evidence:** reproduced, by the mutation script described above.
- **Fix:** plant tokens big enough to move each price (e.g. 1M input on both models, Sonnet writes in both buckets). Add a `us` case and a duplicate-transcript case. Make the peak an earlier request than the last. Add a minute median equal to the budget, with unsorted minutes. Add a planted `due_budgets` case over reports of mixed levels and dates. Or correct the ADRs and learning.md to what is actually proven.
- **Refuted by:** the same mutants killed on a new table.

**6. Important: nothing triggers or counts the Sonnet trial on `/consegna`.**
- **Claim:** ADR 0117 decides a Sonnet 5.5 trial "once five of its runs are measured". `/consegna` writes no report. Its `- Cost:` goes only into `batch-body.md`, which the close block deletes, and into the PR body on GitHub.
- **What breaks:** `--metrics` shows `/consegna` with 0 runs and $0.00, and `--due` has no signal for the trial. The decision has no check that confirms when it fires, and the dollars of `/consegna` never reach the repo's history.
- **Evidence:** reproduced. `claude_docs/checks --metrics | grep consegna` gives `| /consegna | 0 | ... | $0.00 | 0 |`.
- **Fix:** record each `/consegna` cost line in the repo (e.g. in the landing record), count it, and add a `--due` line at five. Or state who reads the five PR bodies, and when.
- **Refuted by:** an existing place in the repo that keeps the cost of `/consegna`.

**7. Minor: "every kind" overstates; web searches are not counted.**
- **Claim:** 48 transcripts used `WebSearch`, and none records `web_search_requests > 0` in usage. The tool result carries `"searchCount":1`. Web search costs $10 per 1,000 searches on top of tokens (`pricing.md` line 380). `--cost` ignores it, while ADR 0116 and the skills say "every kind".
- **Evidence:** reproduced. `grep -l '"name":"WebSearch"'` over the transcripts finds 48 files. `grep -l 'web_search_requests":[1-9]'` finds 0.
- **Fix:** add `searchCount` × $0.01 from the `toolUseResult` records, or name the gap in learning.md and the ADR.
- **Refuted by:** a usage record of a web search found inside a transcript.

**8. Minor: some docs say less than, or other than, the code.**
- `claude_docs/README.md` says `--due` flags "a level whose last five runs cost more than its budget". The code flags dollars **or** minutes.
- learning.md says "a new model, fast mode or US-only inference gets its price there first". Fast mode and US-only are rejected in jq whatever `PRICES` holds, so a row there alone changes nothing.
- ADRs 0116 and 0117 cite a critique report that does not exist yet, hence the 2 faults of the checks.
- **Fix:** align those words. Write the report before the hand-over.

**9. Minor: ADR 0116 leaves a documented option out of its comparison.**
- **Claim:** `statusline.md` documents `cost.total_cost_usd` ("computed client-side at list price") and `cost.total_duration_ms`. That is a documented measure, whereas the chosen option is a workaround on an undocumented interface (principle 8).
- **Why it was likely rejected:** it is reachable only through a `statusLine` setting, which the settings rule of ADRs 0103 and 0115 restricts. The ADR should say so in its Rejected table.
- **Use even if rejected:** it is a free cross-check of `--cost` on one interactive session.
- **Evidence:** verified. `code.claude.com/docs/en/statusline.md`, lines 200–201.
- **Fix:** add the option and the criterion it loses on.

## Runner-up

The strongest case for the rejected "by hand / documented measure" side is the statusline field. It is documented, kept by Claude Code across versions, already priced at list price, and it counts whatever Claude Code itself bills, likely including Haiku agents and searches. Findings 3 and 7 are exactly the gaps the jq approach has and that field would not. It loses only on needing a setting that does not reach a `--bg` lane.

## Right as it is

Each point below I tried to break and could not:
- **Prices:** Opus 5.5 at 400/500/800/20/2000 and Sonnet 5.5 at 200/250/400/10/1000 cents per MTok match `pricing.md` lines 23, 31, 42 and 164–165. Long context bills at the standard price (line 255).
- **Counting on real transcripts:** checked against an independent jq count on 3 real sessions.
  - Requests match: 336 = 334 + 2 compactions, 307 = 305 + 2, and 153 = 152 + 1.
  - Compaction `requestId`s appear nowhere else, so there is no double count.
  - Usage is identical across the content blocks of one `message.id`, so `max` is safe.
  - No `message.id` is null, and none crosses files.
- **Planted session arithmetic:** $1.85, 21 min (ceiling of 20.5), first prefix 100010, peak 220005, all correct.
- **The fault on a missing `- Cost:`:** it is placed in `check_reports` and limited to reports the tree adds from 2026-12-18 on, so no report already on `main` is touched.
- **`COST_PATTERN` and `10#` parsing:** `1.85 dollars` is correctly not read as a cost.
- **`budget_line`:** median index, last five by order, the four-runs case, and the dollar boundary at `>` (mutant M13 killed).
- **`--metrics` columns:** they render correctly, and `--due` runs clean in place.
- **`${CLAUDE_SESSION_ID}`:** documented for skills (`skills.md`, line 511).
- **The scratch folder:** moving it to `run_checks` keeps one EXIT trap.

Count: 9 findings, 2 blocking, 4 important, 3 minor. Tokens used: about 95k.
````

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted | Rerun: ShellCheck 0.12.0 with `tools/checks/config/bash/shellcheckrc` gave SC2178, SC2128, SC2310, SC2312; the `task check` of `monados/` lints no Bash. Fix: `span` for the scalar, the jq program in a variable; the same ShellCheck and `tools/checks/scripts/bash/check .` exit 0 | `bar:` `/implementa` that changes a Bash file runs the Bash checks of the root, `tools/checks/scripts/bash/check .` or `task verify`, since `task check` of `monados/` lints none: the case of `claude_docs/checks` here |
| 2 | To decide | `wc -l claude_docs/checks`: 2738 against the ceiling of 2400 the user agreed for increment 2; no cut of 340 lines keeps the proofs. The doc now leaves it to the user; point 8 holds the recommendation | |
| 3 | Accepted | Rerun: `--cost 840e82e5-2206-4961-b8d6-a3263a010d12` exited 70 on `claude-haiku-5-5`. Fix: Haiku 5.5 on its two tiers, chosen by input, writes and reads over 100,000; the planted session holds one request on each; the same session now prints its line | `work:` the built-in agents of Claude Code run Claude Haiku 5.5 |
| 4 | Accepted | Rerun: the transcript of `55f97835` holds two `<command-name>` records. Fix: a run starts at the last one; the planted session holds an earlier skill and a request before the start, and the mutant that ignores it prints a fault | `work:` a session may run more than one skill |
| 5 | Accepted | Rerun: the ten mutants lived on the first table. Fix: larger tokens on both models, Sonnet writes in both buckets, the first request later in key order, the peak in the middle, cases for US-only, found twice and subagents alone, minutes at and around the budget out of order, a case of `due_budgets`; nineteen mutants, each now printing a fault (point 1 and 4) | `work:` a planted case moves each constant it covers past the rounding |
| 6 | Accepted | Rerun: `--metrics` gives `/consegna` 0 runs. Fix: `claude_docs/skills/learning.md` and ADR 0117 say that `/staff-pianifica claude_docs` counts its lines in the bodies of the merged pull requests with `gh`; no signal, said as a hope in the risks | `work:` the runs of `/consegna` leave no report |
| 7 | Accepted | Rerun of the source: `pricing.md`, web search $10 for 1,000. Fix: the gap named in "The cost" and in the consequences of ADR 0116 | |
| 8 | Accepted | Fix: `claude_docs/README.md` says dollars or minutes; "The cost" says fast mode and US-only change the program; this report now exists, and the checks print nothing | |
| 9 | Accepted | Rerun: `statusline.md`, lines 200 and 201. Fix: the status line is an option of ADR 0116, rejected on the one setting of ADR 0099 and on no status line in a `--bg` lane | |

## Sources

- `platform.claude.com/docs/en/about-claude/pricing.md`, "Model pricing", "Prompt
  caching", "Long context pricing", "Fast mode pricing", data residency: read with `curl`
  on 2026-12-17.
- `code.claude.com/docs/en/skills.md` (`${CLAUDE_SESSION_ID}`, `${CLAUDE_EFFORT}`) and
  `statusline.md` (`cost.total_cost_usd`): read with `curl` on 2026-12-17.
- Claude Code 2.1.351 and jq 1.8.2 on the PC; the transcripts of
  `~/.claude/projects/`, read only, on 2026-12-17.
- The repo at `e07aa6a04a4e210bb6c381e64c1b3e1bf3a5d031` with the lane's tree: the design
  named above, `claude_docs/checks`, `claude_docs/README.md`, `claude_docs/critique.md`,
  `claude_docs/skills.md`, `claude_docs/skills/learning.md`, `claude_docs/skills/landing.md`,
  the "Report" of each skill, ADR 0115 for the shape.
