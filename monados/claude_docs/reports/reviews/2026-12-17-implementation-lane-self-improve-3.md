<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of lane-self-improve, 2026-12-17

- Skill: /implementa
- Cost: $4.23 at list price, 11 min, 26 requests; claude-opus-5-5 requests 26, input 3429, cache writes 5 min 99578, cache writes 1 h 234319, cache reads 3680386, output 55153; first prefix 50216, peak context 258897.
- Commit of `HEAD`: `e07aa6a04a4e210bb6c381e64c1b3e1bf3a5d031`, branch
  `lane/self-improve`, with the uncommitted changes of the lane below this one. `landed`
  holds nothing its base lacks, so the lane was not refreshed.

## Agreed

- Four points, dispatched by the coordinator:
  1. increment 3 of `claude_docs/reports/designs/2026-12-16-landing-lanes.md`, the
     coordinator at the end of a lane, without its cases of `claude_docs/evals/lead-coordina/`;
  2. finding 2 of `claude_docs/reports/reviews/2026-12-17-lane-ci.md`: `Skill` out of the
     tools of `lead.md`, once the docs show that `initialPrompt` does not need it;
  3. findings 2 and 3 of `claude_docs/reports/reviews/2026-12-17-lane-self-improve-3.md`;
  4. the open point of `claude_docs/skills.md` on the work on the process, rewritten.
- Level: normal, at effort `high`: a change of a skill and of `claude_docs/checks`, whose
  failure is silent ("The level of a run" of `claude_docs/critique.md`), as the request
  named it.

## Points

Every point is done, and a two-way door: text and scripts in git. Each "red" is
`claude_docs/checks` in a fresh clone of the tree with that one piece reverted: exit 1,
with the faults named. Green is the same command in an unchanged clone and in the working
tree: nothing, exit 0.

| Point | Files | Red without it |
| --- | --- | --- |
| 1 | `/lead-coordina` ("A landing", and what names it), `.claude/hooks/lead-allowlist`, `claude_docs/checks-cases`, `claude_docs/skills/landing.md`, `claude_docs/skills/coordinator.md` | the command out of the allowlist: its case, and the command of the skill, both "gives deny". The four new denied commands (a longer `git log`, three writes) were denied before too: they hold the limit, and were not seen red. The steps are text: only a real landing shows them |
| 2 | `.claude/agents/lead.md`, `claude_docs/checks`, `claude_docs/README.md`, `claude_docs/skills/coordinator.md` | `Skill` put back, the line `tools` removed, or written as a YAML list with `Skill`: the new fault each time |
| 3, the message | `claude_docs/checks`, `claude_docs/checks-cases`, `claude_docs/critique.md` | the end of the message taken out: the case "its number in bold" |
| 3, the line Plan | `claude_docs/checks`, `claude_docs/checks-cases` | the old pattern: the two new cases, on one line and wrapped |
| 4 | `claude_docs/skills.md` | none: text |

Where point 1 departs from the words of the design, the reasons are in "What the
coordinator does" of `claude_docs/skills/landing.md`:

- The design compares the main checkout with the files "its reply names". The coordinator
  has no way to read that reply: the end record holds no text (ADR 0113), and
  `claude logs` answered "session not found" on a session that had ended. So it reads
  `git log --oneline --decorate --name-only --no-renames main..landed`, in place of
  `git log --oneline main..landed`: the same read, with the files and the mark `arrived`.
- So it cannot give the reason of a landing that stopped: it sends the user to it with
  `claude attach`, and asks. An open point of that doc.
- Added from the critique: a lane that may land, or landed, starts nothing else until its
  batch closes. The next increment of a design therefore waits for the merge of the last
  one; "queued with `lane`" of ADR 0118 stands, and so does one landing for each increment.

Point 2, the proof that `Skill` is not needed: `sub-agents.md` ("omit `Skill` from the
`tools` list" to prevent a subagent from invoking skills; `initialPrompt` "Auto-submitted
as the first user turn … skills are processed") and `skills.md` (at the start of a message
"Claude Code runs the skill directly"). Then a trial on 2.1.351, under `-p`, with a probe
skill with `disable-model-invocation: true` started by `initialPrompt`: the session with
the tools `Read, ToolSearch` and the one with `Skill` too both ran it.

No new ADR: ADR 0110 holds the decision of increment 3, and the rest are the fixes agreed.
`claude_docs/checks` has 2398 lines of 2800, `claude_docs/checks-cases` 697 of 800.

Seen, not agreed, not fixed: finding 6 of the critic, in the "Open points" of
`claude_docs/skills/learning.md`.

## Surface

None: nothing reaches a host. On the PC the coordinator loses one tool and gains one
command that only reads.

## Rollout

None on a machine. The coordinator runs the new text once this lane is on `main`, in a
new `claude` in `monados/`. To check there: `/lead-coordina` starts by itself, and at the
first landing the coordinator names what landed and arrived. The signal to go back:
`/lead-coordina` does not start, so `Skill` returns to `lead.md`.

## Tasks

- `task check`: "all checks passed!", exit 0. `task test:unit`: 95 of 95, exit 0. Both
  after the fixes of the critique; only words of two texts changed later.
- `claude_docs/checks`: nothing, exit 0, after this report.
- Only CI can show: nothing of this change, since nothing in CI reads these files.

## Verified

- Verified: the quotes of the pages of Claude Code; the two commands of `claude`.
- Reproduced in scratch repos: the batch command with no `landed` (exit 128), empty, and
  with one landing arrived, one waiting and a stray file; the evidence of each finding.
- Not verified: the steps of "A landing" played by a real coordinator; `initialPrompt`
  without `Skill` in a real terminal, and through the setting `agent`.

## Way back

Revert the commit of the lane. `Skill` alone: one word in `lead.md`, and the function
`check_coordinator_tools` of `claude_docs/checks` with its call.

## Independent critique

- Level: normal, at effort `high`, because it changes a skill and `claude_docs/checks`,
  whose failure is silent.
- Critic: `.claude/agents/critic.md`.
- Count: 6 findings: 6 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 103022
  tokens, 2 minutes, as its completion reports them.
- The fixes of findings 1 to 5 came after its reply, so no second reader saw them.

### Brief

The critic was sent to a file that holds this brief, with the word to follow it as if
written there:

Find what is wrong. Each finding with evidence anyone can rerun.

The work: an uncommitted change in the git worktree /home/andreaaazo/Dev/monad/.claude/worktrees/self-improve (its folder monados/). The whole diff of this change, docs included, is /home/andreaaazo/.claude/jobs/9d290c2d/tmp/change.diff; the state before of the files it touches is under /home/andreaaazo/.claude/jobs/9d290c2d/tmp/before/; the state after is the worktree. Everything else uncommitted in the worktree was reviewed before and is not yours. No Nix code, no machine, no CI job: the coordinator of monados, an agent of Claude Code, with its skill, its allowlist hook, the checks and the docs.

What was agreed, four points:
1. Increment 3 of claude_docs/reports/designs/2026-12-16-landing-lanes.md ("Increment 3: the coordinator at the end of a lane"), as ADR 0110 settled its "To decide", without its cases of claude_docs/evals/lead-coordina/: the user decided that the test of the routes is never run whole.
2. Finding 2 of claude_docs/reports/reviews/2026-12-17-lane-ci.md: Skill out of the tools of .claude/agents/lead.md, after checking in the docs that initialPrompt /lead-coordina does not need the Skill tool.
3. Findings 2 and 3 of claude_docs/reports/reviews/2026-12-17-lane-self-improve-3.md, each with its fix.
4. The user reversed on 2026-12-17 the postponement written in "Open points" of claude_docs/skills.md: the whole structure is finished now, increment 3 of the landing here, then the design of claude-docs in its own lane; rewrite that open point.
Does the change do what was agreed, no less and no more? Where it departs from the words of the design, is the reason true, and written?

The bar: claude_docs/principles.md; .claude/skills/revisiona/checklist.md, its "Scale of gravity" included; CLAUDE.md of monados. Then only the parts you need of claude_docs/skills/landing.md, claude_docs/skills/coordinator.md, claude_docs/critique.md, claude_docs/README.md, .claude/skills/consegna/SKILL.md, and ADRs 0103, 0110, 0113, 0114 of claude_docs/decisions/.

Look first where a failure is silent. Play the coordinator by the text of .claude/skills/lead-coordina/SKILL.md alone, with only the commands its allowlist lets through: a lane that lands and arrives; a landing whose arrival is refused; a landing that stops; a lane with a second increment; a batch being shipped; a lane that changes the coordinator, before and after; a merge and its close; a restart in the middle of each. Where does it act wrongly, wait for ever, dispatch twice, or tell the user something false? Trial the git command of the batch in scratch repos with the steps of /consegna. Does the text contradict another part of the same skill, or of the docs? Then the new check and the new planted cases: does each fail when reverted, and does one raise a false alarm on a truthful report or file?

Fidelity of the docs: for each path the change touched, read its doc before its code, write what the doc says the change does, then find where the code does otherwise. A doc that misleads the next session is a finding. The pages of Claude Code quoted are at code.claude.com/docs/en/<page>.md; copies fetched today are in /home/andreaaazo/.claude/jobs/9d290c2d/tmp/docs/.

Settled by the user, not findings: one critic at the normal level; no case of the test of the routes; every item marked "Decided by: user" or "(the user decided)".

Rules: no WebFetch and no summary of the web; no long test, and do not run task check nor task test:unit, which another session runs; write nothing in the working tree nor in another worktree: each trial goes in a copy under a `mktemp -d`; never run claude stop or claude rm, and start no session of Claude Code. One run of claude_docs/checks takes about 8 seconds. Be brief: at most the six findings that matter most, and stop after about six minutes.

Reply as your definition says: your tools first, then the table with its header `| # | Finding | Gravity | Evidence | Sure | Refuted by |`, the number bare, the gravity one of blocking, important, minor, the most serious first, no unescaped pipe inside a cell; then the runner-up, what is right, and what you could not verify.

### Reply

- Given: the brief, `change.diff`, the `before/` tree, the worktree, and the fetched pages of Claude Code. Not given: a verdict of the author, the trial behind "`initialPrompt` runs without `Skill`", or a real landing driven by the coordinator.
- Tools: Read, Bash, WebSearch, Yield, SubagentHandback. WebSearch, Yield not used.

Line numbers are of `/home/andreaaazo/Dev/monad/.claude/worktrees/self-improve/monados/`; "SKILL" is `.claude/skills/lead-coordina/SKILL.md`.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **On "ship", a lane of the coordinator never gets its ship block.** "A landing" gives the ship block only "once every landing arrived". The same section says the files of such a lane "never arrive". By the text alone the coordinator withholds the block for ever, or tells the user to wait for an arrival nothing will bring. The batch is closed meanwhile, so every other landing waits too. This change is itself such a lane, and so is every later change to the coordinator. The design asked only for "On ship, the path of the ship file", so the condition was added without its exception. Fix: "once every landing arrived, or at once for a lane of the coordinator, run from its worktree". | important | SKILL "A landing": the bullet "On ship" against the opening paragraph and "the ones of a lane of the coordinator never arrive". `.claude/skills/consegna/SKILL.md`, "Report": that block runs in the lane's worktree, with no condition on `arrived`. | verified on the text | a line of the skill that exempts this lane from the condition |
| 2 | **`lane/LANE` does not only mark landings, so the batch is misread.** `/implementa` refreshes an unfinished lane with `rebase --onto landed HEAD~1` and `reset HEAD~1`. That leaves the lane's branch on the tip of `landed`, which is another lane's commit. The batch then shows `(lane/b, lane/a, landed, arrived)` though b never landed. The coordinator tells the user that b is in the batch and queues others with `merge:a,b`. After the merge, the close block removes only a. The condition "`git worktree list` shows none of its lanes" then stays false while b lives, so the sessions are not removed and the `merge:` items wait, with no error. The skill ("marks the last landing of each lane") and `landing.md` ("the lane of each") both state the false reading. Fix: count a lane only when its name is alone on the commit or its status is clean, or take the lanes from the ship file. | important | Scratch repo with the refresh of `.claude/skills/implementa/SKILL.md:51-59`. Before: `d18b9cb (lane/a, landed, arrived) feat: a1`. After refreshing b, whose file is still `??`: `d18b9cb (lane/b, lane/a, landed, arrived) feat: a1`. | reproduced for git; the wait is inferred from the text | a rule in the skill that tells a refreshed lane from a landed one |
| 3 | **A lane with a second increment breaks the close, and its worktree can be removed under a running session.** The skill lands each increment and then starts the next in the same worktree. The ship file's close block removes the worktree of each landed lane. If increment 2 has uncommitted work, `git worktree remove` exits 128 after `landed` was already reset. The branch deletions and the `rm` of the ship file are then skipped. The batch prints nothing but the lane is still listed, so the condition for freeing `merge:` items never holds. If increment 2 has just started and is still clean, the removal succeeds under the live session. Nothing tells the coordinator to hold the next increment, or warn the user, before it gives the close block. Fix: before giving the ship file, check that no landed lane has a session running or an increment begun. | important | Same scratch repo, with the close commands of `/consegna`. Dirty lane: `fatal: '.claude/worktrees/a' contains modified or untracked files`, exit 128, worktree still listed, batch empty. Clean lane: `remove exit 0`. SKILL "A landing", first and last bullets. | reproduced for git, with no session in the removed folder; the coordinator's wait is inferred | a rule that holds the next increment until the batch closes, or a close block that skips a lane in use |
| 4 | **The next increment can start before the landing of the last one.** "A request" step 5 queues the next increment with `lane`, defined as "the end of the session that runs in its lane". When `/consegna` is itself queued with `slot` or `merge:`, or has ended by stopping, no session runs in the lane. The `lane` item then holds, and "start each open item whose after holds" dispatches it. Increment 2 is written over the unlanded increment 1, and one landing carries both, against "One increment, one landing". The words "before the next one starts" state the aim, but the queue, the only thing that survives a restart, does not carry it. Fix: queue the next increment only once the landing is read as landed, or say that a `lane` item also waits for an open `/consegna` of its lane. | important | SKILL "The commands" (the definition of `lane`), "A request" step 5, "Watching the lanes" ("Then start each open item"), "A landing", first two bullets. The exception in "Watching the lanes" covers only the start of a `/consegna`, not of the item behind it. | inferred, by playing the text | a line that makes a `lane` item wait for an unlanded increment |
| 5 | **A landing held by a main checkout off `main` with an empty batch cannot be queued.** The skill says to queue it with "`merge:` and the lanes of the batch" whenever the main checkout is on another branch, "since a batch is shipping". That reason is not always true: the user may be shipping a hand-made change, for which `/consegna` itself writes a block that creates a branch there. The batch then has no lanes to name, the hook refuses `merge:` with no lane, and telling the user "the merge of the batch frees it" is false. | minor | `lead-allowlist` run on the planted `queue` lines: `merge:a` exits 0, `merge:` and `merge` exit 2. `.claude/skills/consegna/SKILL.md`, "Report", the block of the main checkout. | reproduced for the hook; the scenario is inferred | a way in the skill to queue with no lane in the batch |
| 6 | **The new pattern of the line Plan matches words, not the result, so it errs both ways.** A truthful `- Plan: ... gave 2 options; its first call did not run, the second did` no longer counts as a Plan that ran, so a full design with only Plan is told "a critique with no table". `- Plan: not run, so the 3 options are of its author` and `- Plan: it failed, the 3 options are of its author` still excuse it, which is the hole that finding 3 of the review named. Requiring the form of the template, the count after "gave", would close both. | minor | `claude_docs/checks:81` and `:740`. The three lines through `grep -P` with the new pattern: no match, match, match. No existing report holds "did not run" in its line Plan, so there is no false alarm today. | reproduced on the pattern, not through a whole planted report | the three lines giving the opposite result in `claude_docs/checks` |

- Runner-up: have each landing leave a small record in the common git folder: lane, header, files, arrived or not, reason of a stop. It beats reading `git log` decorations because it names the landed lanes exactly (finding 2), and gives the stop reason the coordinator now has to ask the user for. `/consegna` already rewrites `batch.md` there, outside every worktree, so a stopped landing would still leave the lane as it found it. The reason in the "Open points" of `landing.md` ("a stopped landing leaves the lane as it found it") is therefore weak. Its real costs are a change to `/consegna` and a new read in the allowlist, which were not agreed.

- Right as it is:
  - Point 2: `Skill` is out of `lead.md`. The quotes hold in the fetched `sub-agents.md` (lines 317 and 663) and `skills.md` (624 and 625).
  - The new check of the tools fires on `Skill` put back, on `Skill(x)`, on a YAML list and on no `tools` line, and is silent on the clean line. It misses only a value wrapped onto a second line, a form the file does not use.
  - Point 3: both fixes are there, in the message, in `critique.md` and in the planted cases.
  - Point 4: the open point of `skills.md` is rewritten as agreed.
  - The departures from the design (the batch read instead of the reply, the longer `git log`, no cases of the routes) are written with their reasons in `landing.md`.
  - The allowlist lets through the exact batch command and refuses the shorter `git log --oneline main..landed`.
  - A landing that stops is read correctly from a non-empty status, also when an earlier landing of the lane is in the batch.
  - The one-way comparison with `git status` is sound: a batch path missing from the status is rightly taken as no proof.
  - `claude_docs/checks` on the worktree: no output, about 8.5 seconds.

- Not verified: the trial of `initialPrompt` without `Skill` on 2.1.351, and `claude logs` on an ended session, since I may start no session; the planted cases of `checks-cases` reverted one by one; `task check` and `task test:unit`, left to the other session; the behaviour of a live session whose worktree is removed.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted | reread: the two lines contradict each other. "On ship" now gives the block at once for a lane of the coordinator | work: the exception of that lane, in "A landing" |
| 2 | Accepted | rerun: after the refresh, `(lane/b, lane/a, landed)` on the commit of a, with b dirty and a clean. A lane now counts as landed when it is marked and its status is empty, in the skill and in `landing.md` | work: what marks a landing |
| 3 | Accepted | rerun: `git worktree remove` exits 128 on a lane with work, and 0 on a clean one. The lane now runs nothing else until its batch closes, and "ship" warns of a lane in use | work: a lane that landed rests until the close |
| 4 | Accepted | the text reread: `lane` holds once no session runs. The same rule covers it: each other item of the lane waits, whatever its `<after>`, and the start of open items names "A landing" | work: the same rule as 3 |
| 5 | Accepted | rerun: the hook refuses `merge:` with no lane, exit 2. With the batch empty it is queued with `slot`, and the user is told what frees it | |
| 6 | Accepted | rerun: the pattern gives no match, match, match. Not fixed: the fix agreed was these words alone. An open point of `claude_docs/skills/learning.md`; no report holds such a line | |

### Rebuttal

None: no finding was rejected.

## Sources

- The repo on `e07aa6a` with the changes of the lane, read on 2026-12-17: the design and
  the two reviews named above, the principles, the checklist, ADR 0110, parts of ADRs 0118
  and of the docs and skills touched, `/consegna`.
- `code.claude.com/docs/en/` `sub-agents.md`, `skills.md`, `tools-reference.md`,
  `agent-view.md`, `cross-session-messaging.md`, fetched with `curl` on 2026-12-17.
- Claude Code 2.1.351 on the PC: the trial of `initialPrompt`, about $0.003 in all;
  `claude logs --help`, and `claude logs` on an ended session.
