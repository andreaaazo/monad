<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of lane-self-improve, 2026-12-17

- Skill: /revisiona
- Cost: $2.65 at list price, 6 min, 18 requests; claude-opus-5-5 requests 18, input 2185, cache writes 5 min 90780, cache writes 1 h 146815, cache reads 1607843, output 34453; first prefix 49743, peak context 171392.
- Commit of `HEAD`: `e07aa6a04a4e210bb6c381e64c1b3e1bf3a5d031`, branch
  `lane/self-improve`, with its uncommitted changes. Read: the fixes of
  `claude_docs/reports/reviews/2026-12-17-implementation-lane-self-improve-2.md` alone, as
  the difference between the state its author saved before them and the working tree. The
  rest of the lane passed the earlier reviews.

## Verdict

- **Ready.** The four points are fixed as agreed. The one important finding was a doc the
  new check left incomplete, corrected in this review (1); two minor ones are left (2, 3).
- It rests on that correction, three lines of `claude_docs/critique.md` no second reader saw.
- Level: normal, with one critic: the user's choice of 2026-12-17.

## Findings

1. **A truthful report with two critics fails, and no doc gave the form that passes.**
   Important, reproduced, found by the critic; **fixed in this review**.
   - Where: `check_rows`, `claude_docs/checks:1659`, against "The verdicts" of
     `claude_docs/critique.md`.
   - What broke: the new comparison holds each line `- Count:` to the reply of its letter,
     but the doc gave the second critic only `### Reply A` and rows `A1`, not the lines
     `- Critic A:` and `- Count A:`. Every report with two critics so far wrote two bare
     `- Count:`, so the next `/revisiona` at the full level would have failed on a true
     report. It fails loud, but names the count, not the missing letter.
   - Fix: the doc now gives the two lettered lines and why. No change of the code: the
     lettered form passes, and a trial that loses the letter fails two planted cases.
2. **The new fault does not say what to do, and the easy way out hides a finding again.**
   Minor, reproduced, found by the critic.
   - Where: the message at `claude_docs/checks:1664`, against the one on the gravity, which
     ends in "ask its critic again".
   - What breaks: with a blocking row numbered `**1**`, an author who lowers N to the rows
     read gets a clean run with that finding gone. Principle 14 asks that a failure say
     the next step.
   - Fix: end the message with "ask its critic again, never change N".
3. **A line Plan that says it did not run excuses a full design, when it names options.**
   Minor, reproduced, found by the critic.
   - Where: `PLAN_LINE_PATTERN`, `claude_docs/checks:80`.
   - What breaks: "it did not run, so the 3 options are of its author alone" counts as a
     Plan that ran, so a design with no critique passes. On one line the hole was there
     before; the join of the agreed fix opens it to a wrapped line too.
   - Fix: refuse "did not run" in the pattern, `^- Plan\b(?!.*\bdid not run\b)` before the
     rest, and plant it. Tried in a copy: both forms fail, and every planted case still
     passes. Not the count at the start of the line alone: it would bring back the failure
     of a true line, finding 3 of the last review.
4. **The open point on a critic with no line Count was too wide.** Minor, reproduced, found
   by the critic; **fixed in this review**. A lone critic with no Count does fail; only a
   second one passes with no word. `claude_docs/skills/learning.md` now says so.

Right as it is, tried beyond the planted cases:

- Ten planted reports: five true ones pass (two lettered critics at full, a finding split
  in two, a Count that wraps before its number, a fenced reply, no finding), and five that
  hide a finding fail (a number in bold, `#1`, a finding outside the table, an indented
  table, a number used twice).
- Seven mutants of the fixes, each caught by a planted case.
- `--changed` from end to end: a new `modules/zeta` gives both of its faults. The only
  faults of the checks that start with a folder are those two, so the match stops no other
  lane.
- The open point on `git rm` is true: `--changed` prints nothing, the whole checks three
  faults. Neither it nor the one on `- Count M:` breaks what was agreed.
- The definition of `drop` agrees with the steps of its skill, `coordinator.md` and ADR 0114.

## Doors

None: every change is a two-way door, text and scripts in git. Nothing reaches a machine,
so no surface of a host changes.

## Since the last review

Of `claude_docs/reports/reviews/2026-12-17-lane-self-improve-2.md`:

| Finding | Now |
| --- | --- |
| 1, a grave finding vanishes from a report | fixed, both forms; findings 1 and 2 here are its side effects |
| 2, the hook lets a new slice pass with no doc | fixed |
| 3, a line Plan that wraps | fixed; finding 3 here is its side effect |
| 4, the definition of `drop` | fixed |

## Tasks

- `task check`: "all checks passed!", exit 0. `task test:unit`: 95 of 95, exit 0. Both
  before the two corrections of docs, which they do not read.
- `claude_docs/checks`: nothing, exit 0, before this report, after the two corrections and
  after this report.

## Independent critique

- Level: normal, at effort `high`, because the user chose it on 2026-12-17.
- Critic: `.claude/agents/critic.md`.
- Count: 4 findings: 4 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 98552
  tokens, 2 minutes, as its completion reports them.
- The reply arrived before the draft of this report was written. The trials of the reviewer
  were done by then, and had found none of the four.

### Brief

Find what is wrong. Each finding with evidence anyone can rerun.

The work: the uncommitted fixes of four findings in the git worktree /home/andreaaazo/Dev/monad/.claude/worktrees/self-improve (its folder monados/). The whole diff of this change, docs and ADRs included, is /home/andreaaazo/.claude/jobs/3ef9d890/tmp/change.diff (310 lines); the state before of the files it touches is under /home/andreaaazo/.claude/jobs/f9cb05d2/tmp/before/; the state after is the worktree. Everything else uncommitted in the worktree was reviewed before and is not yours. No Nix code, no machine, no CI job: Claude's own checks, skills and docs of monados.

What was agreed: the section "Findings", 1 to 4, of claude_docs/reports/reviews/2026-12-17-lane-self-improve-2.md, each with its fix. Does the change do what was agreed, no less and no more? What the author says was done: the sections "Points" to "Way back" of claude_docs/reports/reviews/2026-12-17-implementation-lane-self-improve-2.md, claims to test, not evidence. An earlier critic already read a first form of these fixes: its two findings are in "Independent critique" of that same report, and both are now open points of claude_docs/skills/learning.md; do not repeat them, but say so when an open point is false, or breaks something agreed.

The bar, read whole: claude_docs/principles.md; .claude/skills/revisiona/checklist.md, its "Scale of gravity" included; CLAUDE.md of monados. Then, only the parts you need: claude_docs/README.md, claude_docs/critique.md, claude_docs/skills/learning.md, claude_docs/skills/coordinator.md, and ADRs 0111, 0112, 0114 and 0120 of claude_docs/decisions/.

Look first where a failure is silent: parse_report, parse_items, check_rows, check_critiques, critique_header_of and run_changed in claude_docs/checks; then the planted cases in claude_docs/checks-cases; then the definition of `drop` in .claude/skills/lead-coordina/SKILL.md; then the docs. Ask of each: does the fix hold on inputs its planted case does not hold, the real reports of claude_docs/reports/ included; was a check or a case lost or weakened; does it raise a false alarm on a truthful report written by the template of claude_docs/critique.md and the shape of .claude/agents/critic.md, at the normal and at the full level, or on a correct turn of a lane; which case fails when it is reverted.

Fidelity of the docs: for each path the change touched, read its doc before its code, write what the doc says the change does, then find where the code does otherwise. A doc that misleads the next session is a finding.

Settled by the user, not findings: one critic at the normal level; every item marked "Decided by: user" or "(the user decided)".

Rules: no WebFetch and no summary of the web; no long test, and do not run task check nor task test:unit, which another session runs; write nothing in the working tree nor in another worktree: each trial goes in a copy under a `mktemp -d`. One run of claude_docs/checks takes about 8 seconds. Be brief: at most the six findings that matter most, and stop after about six minutes.

Reply as your definition says: your tools first, then the table with its header `| # | Finding | Gravity | Evidence | Sure | Refuted by |`, the gravity one of blocking, important, minor, the most serious first, no unescaped pipe inside a cell; then the runner-up, what is right, and what you could not verify.

### Reply

- Given: the diff, the state before, the worktree, the four agreed findings, the author's report (its "Points" to "Way back" read as claims, its earlier critique read so as not to repeat it) and the bar. Not given: a real lane under the hook, a real coordinator, a real mutation trial. The brief told me no conclusion to reach.
- Tools: Read, Bash, WebSearch, Yield, SubagentHandback. I used Bash and SubagentHandback only.
- Result: the four agreed fixes are in, and their planted forms hold. Nothing blocks. One important finding: fix 1 fails a truthful full-level report, because the template never gives the form of the line it now needs.

All trials ran in copies under a `mktemp -d`, now deleted. "Old" is the same tree with `checks` and `checks-cases` from the state before. Each planted report was the implementation report with its "Independent critique" replaced, saved as `claude_docs/reports/reviews/2026-12-18-implementation-<name>.md`. Paths are relative to `/home/andreaaazo/Dev/monad/.claude/worktrees/self-improve/monados/`.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **A truthful report with two critics, the full level of `/revisiona`, now fails when both lines are written `- Count:`, and no doc says the second must be `- Count A:`.** `check_rows` compares each `- Count:` with the rows that have no letter, so the second critic's N is held to the first critic's reply. `critique.md` gives the second critic only `### Reply A` and rows `A1`; it spells out lettered Critic and Count lines for the mutation trial alone. The message then blames the count, which is true, and not the missing letter. Fix: say in `critique.md`, "The verdicts" and the template, that the second critic writes `- Critic A:` and `- Count A:`, and plant the case. | important | Planted at level normal, since `check_rows` does not read the level: `- Count: 2 findings: 2 accepted...`, then a second `- Critic:` and `- Count: 1 finding: 1 accepted...`; rows 1 and 2 under `### Reply`, A1 under `### Reply A`; verdicts 1, 2, A1. New: `the findings in its line "- Count" are 1, and the rows numbered as 1 or A1 under a column Gravity in its reply 2`. Old: no fault. With `- Critic A:` and `- Count A:` the new checks pass. `grep -rnE "Count A" .claude claude_docs/critique.md claude_docs/README.md claude_docs/skills.md claude_docs/skills claude_docs/decisions` finds nothing. A real two-critic report, `claude_docs/reports/reviews/2026-12-17-lane-ci.md:234` and `:238`, uses two bare `- Count:` lines; it predates the gate. | reproduced | a line of a doc or skill that gives `- Count A:` for a second critic |
| 2 | **The new fault gives no next step, and the easy way to silence it reopens the hole.** When a critic numbers a row `**1**`, `#1` or `1a`, the reply may not be edited, so the only right move is to ask the critic again. The gravity fault just above says so; this one only prints two numbers. An author who lowers N to the rows read gets a clean run with the blocking finding gone. `critique.md` says "a row the checks cannot read fails there" and does not say what to do. Principle 14 asks what a failure tells the developer to do next. Fix: end the message with "ask its critic again, never change N", and say the same in `critique.md`. | minor | `claude_docs/checks:1664` against `:1651`. Planted: reply rows `**1**` blocking and `2` minor, only 2 in the verdicts, `- Count: 1 finding: 1 accepted`. The checks print nothing. With truthful counts, replies numbered `**1**`, `#1`, or `1a` and `1b` all fail, with no hint of the remedy. | reproduced; that an author would lower N is inferred | a message or doc line that names the remedy for this fault |
| 3 | **Fix 3 also lets a wrapped line Plan that says it did not run excuse a full design from its verdicts.** The joined item is matched by `^- Plan\b.*\b[0-9]+ options?\b`, so a later mention of options counts as Plan's result. The old checks caught the wrapped form; on one line the hole was already there. The planted case "whose Plan did not run" has no number in it, so it does not see this. Fix: require the count in its template form, or refuse "did not run", and plant it. | minor | Planted design, level full, only `- Plan: it did not run, a failure of the call, so the design was written from the`, then `  3 options of its author alone.` Old: `a critique with no table under "Verdicts"`. New: that fault is gone; only an unrelated missing-Cost fault of my plant remains. | reproduced | that design failing on its missing verdicts under the new checks |
| 4 | **The new open point on a critic with no line Count is wrong for a lone critic, the normal level.** It says what the checks cannot read "passes with no word, unless a verdict names it". With one critic it always fails: with no verdicts, "a critique with no table"; with any verdict, the sums differ from 0. The silence is real only when another critic's Count covers the sums. Fix: limit the point to a second critic. | minor | `claude_docs/skills/learning.md`, "Open points". Lone critic, no Count, `**1**` blocking: with no verdicts, `a critique with no table under "Verdicts"`; with verdict 2 alone, `its Count lines give 0 accepted, 0 rejected, 0 to decide, and its verdicts 1, 0, 0`. A second `- Critic A:` with no Count and a blocking `**A1**` left out: nothing printed. | reproduced | a report with one critic, no Count and an unreadable grave row that passes |

- Runner-up: for fix 1, the strongest alternative is to read the reply strictly, and fail on any table row in it whose first cell is not a bare number. That names the row at fault, does not depend on an N the author types, and would also cover a mutation trial and a critic with no Count. Its cost is a false alarm on any second table in a reply, such as a table of trials. The N comparison is what was agreed, so this is no defect.

- Right as it is:
  - Finding 1, agreed forms: a truthful control report passes. So do a Count wrapped after its number, a gravity in bold and an escaped pipe in a cell.
  - Finding 2, end to end: a new `modules/zeta/default.nix` in a committed copy makes `--changed` print both `modules/zeta:` faults, exit 1.
  - The folder match adds no broad false alarm that I found: the only faults I saw that start with a folder are the two on `modules/<slice>`.
  - The open point on `git rm` is right that a plain `rm` is caught: after `rm -rf modules/keyboard`, `--changed` lists its four files, exit 1.
  - Finding 4: the definition of `drop` holds its four uses and agrees with step 6 of "At the start" and the last bullet on a result. `coordinator.md` and ADR 0114 do not contradict it.
  - The changed case "a verdict on no finding" still tests its own fault; no case was removed in the diff.
  - `README.md`, `learning.md` ("The hook of the lanes") and ADR 0112 describe `--changed` as the code does it.
  - `claude_docs/checks` on a copy of the worktree: no output, exit 0, 8 seconds.

- Could not verify:
  - That Claude Code loads `lane-stop` in a real lane; I ran only `claude_docs/checks --changed`.
  - The author's reverts, piece by piece: I did not rerun them, nor the open point on `- Count M:`, nor the `git rm` half of the other one.
  - The author's three mismatches on real reports with the date lifted: not rerun.
  - `task check` and `task test:unit`, as told; ShellCheck and shfmt.
  - Of `claude_docs/README.md`, `coordinator.md` and ADRs 0111, 0112 and 0114 I read only the changed or matching lines. I did not open ADR 0120.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted | rerun: the planted report with two bare lines passes the old checks and fails the new; with `- Count A:` it passes both. Two earlier words of `claude_docs/critique.md` hint at the letter ("lettered ones too"), none gives the line. Corrected there | work: the form of the lines of a second critic, now in `claude_docs/critique.md` |
| 2 | Accepted | rerun: N lowered to 1 with a blocking `**1**` left out prints nothing; finding 2 above | |
| 3 | Accepted | rerun: the wrapped line fails the old checks and passes the new; the one-line form passes both; the fix tried in a copy, finding 3 above | |
| 4 | Accepted | rerun: a lone critic with no Count fails with and without verdicts, a second one prints nothing. Corrected in `claude_docs/skills/learning.md` | |

### Rebuttal

None: no finding was rejected.

## Sources

- The repo on `e07aa6a` with the changes of the lane, read on 2026-12-17: the two reports
  named above, the principles, the checklist, `claude_docs/critique.md`,
  `claude_docs/skills/learning.md`, parts of `claude_docs/README.md` and
  `claude_docs/skills.md`, the functions of `claude_docs/checks` and
  `claude_docs/checks-cases` the fixes touch, and `/lead-coordina` where it names `drop`.
- The state before the fixes, saved by the session that made them, in its job folder.
- The trials, in clones under the job folder of this session, on 2026-12-17.

Not verified: a real lane under the hook, a real coordinator on the definition of `drop`, a
real mutation trial; ShellCheck and shfmt, taken from the report of the author.
