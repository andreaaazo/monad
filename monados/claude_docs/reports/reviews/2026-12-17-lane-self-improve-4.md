<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of lane-self-improve, 2026-12-17

- Skill: /revisiona
- Cost: $2.72 at list price, 5 min, 15 requests; claude-opus-5-5 requests 15, input 1720, cache writes 5 min 112040, cache writes 1 h 148380, cache reads 1321703, output 34867; first prefix 49724, peak context 172958.
- Commit of `HEAD`: `e07aa6a04a4e210bb6c381e64c1b3e1bf3a5d031`, branch
  `lane/self-improve`, with its uncommitted changes. Read: the change of
  `claude_docs/reports/reviews/2026-12-17-implementation-lane-self-improve-3.md` alone, as
  the difference between the state its author saved before it and the working tree. The
  rest of the lane passed the earlier reviews.

## Verdict

- **Not ready.** Five important findings stand (1 to 5), all in "A landing" of
  `/lead-coordina`, four of them in or through the fixes written after the first critic.
  None loses work: the coordinator waits for ever, or tells the user something false.
- `Skill` out of `lead.md`, the two minors and the open point are right as they are.
- Level: normal, with one critic: the user's choice of 2026-12-17, and the rule for a
  change of a skill and of `claude_docs/checks`.

## Findings

"SKILL" is `.claude/skills/lead-coordina/SKILL.md`, "CONSEGNA" is
`.claude/skills/consegna/SKILL.md`.

1. **A lane of the coordinator that landed can never land a fix, though the text tells it
   to.** Important; reproduced for git and the hook, the wait inferred; found by both.
   - Where: "A landing" of SKILL, its second and third bullets and "On ship", against step
     1 of "The landing" of CONSEGNA.
   - What breaks: the text wants "a fix landing before the batch ships", and queues the
     `/consegna` of such a lane with `merge:` "while the batch holds any landing". That
     landing is its own, so the fix waits for the merge, and the merge for the fix.
     Dispatched anyway, `/consegna` stops: the batch holds a file of the coordinator, and
     `landed` is not `main`. This lane is such a lane: a fault found after its landing
     would meet it.
   - Fix: in step 1 of CONSEGNA, when the batch holds only the landing of this same lane
     (`landed` is its `HEAD`, and `HEAD~1` is `main`), undo it first: `git update-ref
     refs/heads/landed main "$l"`, `git reset --soft main`, then land whole. In SKILL, "any
     landing" becomes "a landing of another lane". Tried in a scratch repo: one commit with
     the work and the fix, the fast-forward accepted. It never arrived, so nothing else is
     undone, and every gate runs again.
   - Not `git add` in the ship block, before its `--amend`: the fix would ship without
     `claude_docs/checks`. Not a second commit on the batch: the ship block amends one.
2. **A marked lane with work uncommitted has two meanings, and the text gives both.**
   Important, reproduced, found by both.
   - Where: "The batch" of "The commands" of SKILL ("was only refreshed onto that commit"),
     against "On ship" ("or its status is not empty … that lane lands again"); the same
     reading in "What the coordinator does" of `claude_docs/skills/landing.md`.
   - What breaks: the batch prints `(lane/c, lane/a)` with both dirty, when `a` landed and
     is being fixed and `c` never landed. The coordinator ships without the fix of `a`, or
     holds a ready batch for the unfinished work of `c`. Once the fix of `a` is refreshed,
     its landing bears no name of its own. After a restart nothing asks it to read the
     batch before a step that is no `/consegna`, so a held increment can start.
   - Fix, for 2, 3 and 4 together: take the landed lanes from the queue, which survives a
     restart, and from git only the files and what arrived. A lane landed when the view
     holds the `start` line of its `/consegna`, whose end was read as a landing; the line
     stays until its `drop` at the close. A landing that stopped gets its `drop`, as 4
     says. Tried on the view with planted queues: a landed lane keeps its line beside its
     held increment, a stopped one leaves only its open item. One case to settle in the
     text: a second landing of a lane that stops takes the line of the first one away.
   - The runner-up, of the critic: a record that `/consegna` writes beside the ship file at
     each landing and stop. It names the lanes exactly and gives the reason of a stop, but
     it changes what `/consegna` writes and the allowlist, which needs a design. It wins if
     the first real landings show the queue is not enough.
3. **The ship block of a lane of the coordinator takes its name off the batch.**
   Important; reproduced for git and the hook, the reading inferred; found by the critic.
   - Where: CONSEGNA, "Report", the `git commit --amend` in the worktree; SKILL, "A
     landing", "marks a commit of the batch" and "`merge:` and the lanes of the batch".
   - What breaks: after the amend the batch prints `(landed)` with no lane until the close.
     A restarted coordinator reads a landing that stopped, and cannot queue the other
     landings: there is no lane to name, and the hook refuses `merge:` alone, exit 2.
   - Fix: the one of 2, which gives the name from the queue.
4. **A landing that stopped leaves nothing open in the queue.** Important; reproduced for
   the view, the loss inferred; found by the critic.
   - Where: SKILL, "A landing", "Otherwise the landing stopped", against "Nothing lives
     only in this conversation" and "Watching the lanes", which writes `seen` only for a
     next step or a "To decide".
   - What breaks: with `seen` written, the view shows a `/consegna` started and seen, as
     one that landed: after a restart nobody raises the stop again. Without `seen`, the same
     end comes back at each event.
   - Fix: say what to append: `queue <lane> answer /implementa` with the stop in its
     arguments, then `seen`, then the `drop` of the item of that `/consegna`, then the
     question; and add this use to the definition of `drop`.
5. **A fix asked once the batch ships has no route, and stops the close halfway.**
   Important, found by the critic; the stop of `git worktree remove` on a lane with work,
   exit 128, reproduced, the rest inferred.
   - Where: SKILL, "A landing", "until its batch closes, the lane runs nothing but … a
     review or a fix of what it lands".
   - What breaks: a review on the pull request asks for a fix, and the coordinator may
     dispatch it in the lane. It cannot land before the merge, and the close block stops at
     the dirty worktree, after `landed` was reset. Nothing is lost, and it fails loud.
   - Fix: the lane takes a fix only until its ship block runs. After that the fix goes on
     the branch of the pull request, where the user starts the session: the main checkout,
     or for a lane of the coordinator its worktree. The close block already expects "the
     fixes of the review".
6. **"Ship" needs more reads than the cap of four.** Minor, verified on the text, found by
   both. The batch, the board and one `status --short` for each lane are five commands with
   three lanes. Fix: give "ship" its own list, as a lane event has.
7. **At the close the text starts only what waited with `merge:`.** Minor, verified on the
   text, found by the reviewer. The held increment waits with `lane`, and no lane event
   follows the word of the user, so it can stay until the next one. Fix: "start each open
   item that waited for the close".
8. **The check on the tools is silent on `Skill` on a second line.** Minor, reproduced,
   found by the reviewer; the first critic had named it among what is right. `tools: …
   ToolSearch,` then an indented `Skill` is one YAML value, and the checks exit 0, while
   `claude_docs/skills/coordinator.md` says they fail on it. Fix: fail too when the line
   after `tools:` is indented.

Right as it is, tried:

- The plain road: a lane that lands and arrives, one only refreshed and dirty, a second
  landing, the close and the empty batch after it (exit 0) read as the text says.
- The held increment stays in the view after a restart, whatever its `<after>`.
- Each piece of the checks fails when reverted: `Skill` put back, no line `tools`, the old
  pattern of the line Plan (two cases), the old message, the batch out of the allowlist
  (two faults).
- Of the five fixed findings of the first critic: 4 is closed; 1, 2, 3 and 5 are closed
  for the case they named, and leave findings 3, 2, 1 with 5, and 3 here.

## Doors

None: every change is a two-way door, text and scripts in git. Nothing reaches a machine,
so no surface of a host changes. Blast radius: the coordinator of the PC, once the lane is
on `main`; until then it runs the text of before.

## Since the last review

Of `claude_docs/reports/reviews/2026-12-17-lane-self-improve-3.md`, and of
`claude_docs/reports/reviews/2026-12-17-lane-ci.md`:

| Finding | Now |
| --- | --- |
| 2, the new fault does not say what to do | fixed, and its case fails without it |
| 3, a line Plan that says it did not run | fixed as agreed; the other ways to say it are an open point of `claude_docs/skills/learning.md`, true |
| `lane-ci` 2, `Skill` in `lead` | fixed; finding 8 here is what its check leaves |

## Tasks

- `task check`: "all checks passed!", exit 0. `task test:unit`: 95 of 95, exit 0.
- `claude_docs/checks`: nothing, exit 0, before this report and after it.

## Independent critique

- Level: normal, at effort `high`, because the user chose it on 2026-12-17, and it
  reviews a change of a skill and of `claude_docs/checks`.
- Critic: `.claude/agents/critic.md`.
- Count: 6 findings: 6 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 120795
  tokens, 2 minutes, as its completion reports them.
- The findings of the reviewer were in a draft before the reply arrived: 1, 2, 6, 7 and 8
  here, with the restart now in 2.

### Brief

Find what is wrong. Each finding with evidence anyone can rerun.

The work: an uncommitted change in the git worktree /home/andreaaazo/Dev/monad/.claude/worktrees/self-improve (its folder monados/). The whole diff of this change, docs included, is /home/andreaaazo/.claude/jobs/1c2e05b1/tmp/change.diff (472 lines); the state before of the files it touches is under /home/andreaaazo/.claude/jobs/9d290c2d/tmp/before/; the state after is the worktree. Everything else uncommitted in the worktree was reviewed before and is not yours. No Nix code, no machine, no CI job: the coordinator of monados, an agent of Claude Code, with its skill, its allowlist hook, the checks and the docs.

What was agreed, and what the author says was done: the sections "Agreed" to "Way back" of claude_docs/reports/reviews/2026-12-17-implementation-lane-self-improve-3.md, claims to test, not evidence. An earlier critic read a first form of this change: its six findings are in "Independent critique" of that same report. The author then wrote fixes for findings 1 to 5, which no second reader has seen, and left 6 as an open point of claude_docs/skills/learning.md. Look at those five fixes above all: does each close its finding, does it open a new hole, does it contradict another part of the same skill or of the docs? Do not repeat the six, but say so when one is still open, or when an open point is false.

The bar, read whole: claude_docs/principles.md; .claude/skills/revisiona/checklist.md, every section, its "Scale of gravity" included; CLAUDE.md of monados. Then, only the parts you need: claude_docs/skills/landing.md, claude_docs/skills/coordinator.md, claude_docs/skills.md, claude_docs/critique.md, claude_docs/README.md, .claude/skills/consegna/SKILL.md, .claude/skills/implementa/SKILL.md (its refresh of a lane), .claude/hooks/lead-allowlist, "Increment 3: the coordinator at the end of a lane" of claude_docs/reports/designs/2026-12-16-landing-lanes.md, and ADRs 0110, 0113, 0114 and 0118 of claude_docs/decisions/.

Look first where a failure is silent. Play the coordinator by the text of .claude/skills/lead-coordina/SKILL.md alone, with only the commands its allowlist lets through: a lane that lands and arrives; a landing that stops; a lane refreshed onto `landed` and not landed; a lane clean for another reason, such as one just opened or one that only answered a question; a lane that landed and whose review then asks for a fix; a lane with a second increment, held until the batch closes, and how that held item starts again after a restart of the coordinator; a lane of the coordinator from its landing to its close; "ship" while a session runs in a lane of the batch; a batch empty with the main checkout off `main`; a merge and its close. Where does it act wrongly, wait for ever, dispatch twice, or tell the user something false? Trial the git side in scratch repos with the steps of /consegna and the refresh of /implementa. Then the new check of the tools and the new planted cases: does each fail when reverted, and does one raise a false alarm on a truthful file?

Fidelity of the docs: for each path the change touched, read its doc before its code, write what the doc says the change does, then find where the code does otherwise. A doc that misleads the next session is a finding.

Settled by the user, not findings: one critic at the normal level; no case of the test of the routes; every item marked "Decided by: user" or "(the user decided)".

Rules: no WebFetch and no summary of the web; no long test, and do not run task check nor task test:unit, which another session runs; write nothing in the working tree nor in another worktree: each trial goes in a copy under a `mktemp -d`; never run claude stop or claude rm, and start no session of Claude Code. One run of claude_docs/checks takes about 8 seconds. Be brief: at most the six findings that matter most, and stop after about six minutes.

Reply as your definition says: your tools first, then the table with its header `| # | Finding | Gravity | Evidence | Sure | Refuted by |`, the number bare, the gravity one of blocking, important, minor, the most serious first, no unescaped pipe inside a cell; then the runner-up, what is right, and what you could not verify.

### Reply

- Given: the brief, `change.diff`, the worktree, and the report with the first critique. Not given: a real landing driven by the coordinator. I took the claims of the report as claims to test.
- Tools: Read, Bash, WebSearch, Yield, SubagentHandback. WebSearch and Yield not used.

Line numbers are of `/home/andreaaazo/Dev/monad/.claude/worktrees/self-improve/monados/`. "SKILL" is `.claude/skills/lead-coordina/SKILL.md`; "CONSEGNA" is `.claude/skills/consegna/SKILL.md`. The git trials are in `/tmp/tmp.FyIWXcxCMi`, the trials of the checks in `/tmp/tmp.6osDYFlVQX`.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **A lane of the coordinator that landed can never land a fix, yet the new text tells it to.** The fix of old finding 3 allows "a fix of what it lands, a fix landing before the batch ships", and "ship" says "that lane lands again before the ship". For a coordinator lane, the skill queues its `/consegna` with `merge:` "while the batch holds any landing", and that landing is its own. So the fix waits for the merge that must wait for the fix. If dispatched anyway, `/consegna` stops: the batch holds a coordinator file, and such a lane lands only when `landed` is `main`. The closed batch holds every other lane meanwhile. This change is itself such a lane. Fix: state the way out, for example undo the last landing by "The way back" of `landing.md`, then land again. | important | SKILL:350-358 and 463-465; CONSEGNA:114-117. Scratch r3, lane `k` landed with a fix uncommitted: `main...landed: monados/.claude/agents/lead.md`, `landed equals main: exit 1`, so both stops of step 1 hold. The hook accepts `merge:k` queued for lane `k`, exit 0. | reproduced for git and the hook; the wait is inferred from the text | a line that lets a coordinator lane replace its own landing |
| 2 | **Shipping a lane of the coordinator takes its name off the batch.** Its ship block runs `git commit --amend` and a rebase in its worktree, so `lane/k` leaves `landed`. From then until the close, the batch shows a landing with no lane. "Its `lane/<lane>` marks a commit of the batch" is false for a lane that did land, so a restarted coordinator reads "Otherwise the landing stopped, and left the work uncommitted". The rule "until its batch closes" no longer finds the lane, so a held increment can start in a worktree the close will remove. Other landings must be queued with `merge:` "and the lanes of the batch", and there is no name to write: the hook refuses `merge:` alone. This is old finding 5 again, with a batch that is not empty, which the new `slot` rule does not cover. | important | CONSEGNA:157-158; SKILL:139-142, 356-360, 363, 370. Scratch r3 after the amend: the batch prints `173a64d (landed) feat: lead` with no `lane/k`, while `git worktree list` shows `da4c60e [lane/k]`, status empty. Hook on `merge:`: exit 2. | reproduced for git and the hook; the coordinator's reading is inferred | a rule that names a landed lane without its decoration, or a ship block that leaves `lane/k` on `landed` |
| 3 | **The new mark "landed = marked and status empty" cannot tell a landed lane with a fix in progress from an unfinished lane.** Both are marked and dirty. The definition of the batch says such a lane "was only refreshed onto that commit", which is false for the first. "On ship" says a lane of the batch whose status is not empty "lands again before the ship", which is false for the second, and asks the user to hold a ready batch for unfinished work. So the coordinator either ships without the fix or holds the batch for nothing. `lane/<lane>` also moves: after the refresh of the fix, the landing of `a` carries no name. Fix: use the `start` line of the lane's `/consegna` in the queue, or the list of lanes in the ship file. | important | SKILL:139-142 against 370-371 and 463-465; `claude_docs/skills/landing.md:138-141`. Scratch r1 (a landed, fix in progress, refreshed): `(lane/b, lane/a, landed, arrived) feat: b1`, a dirty, `feat: a1` with no name. Scratch r2 (c never landed, refreshed): `(lane/c, lane/b, landed, arrived) feat: b1`, c dirty. | reproduced | a rule in the skill that gives a different answer for r1 and r2 |
| 4 | **A landing that stopped leaves no line in the queue, so a restart forgets it.** "Otherwise the landing stopped" only tells the user and asks which skill. It names no `queue` line with `answer` and no `seen`. "Watching the lanes" writes `seen` only for a next step in the flow or a "To decide", and a stop is neither. With `seen` written, nothing is open and the stop is never raised again. Without it, the same end is handled at every event. The question also cannot be rebuilt from "the open items whose `<after>` is `answer`". Against the skill's own rule "Nothing lives only in this conversation" (ADR 0114). Fix: queue a default next step, `/implementa`, with `answer`, then `seen`, then ask. | important | SKILL:43-46, 295-298, 332-334, 370-373. The view of SKILL:159 on a planted queue, with the `/consegna` started and its end `seen`, prints only its `start` and `seen` lines: nothing says that it stopped. | reproduced for the view; the loss is inferred | a line that tells what to append for a stopped landing |
| 5 | **A fix asked while the batch ships has no route, and breaks the close.** The skill allows "a fix landing before the batch ships" but not what to do once the ship block ran, when a review on the pull request asks for one. The lane may still run that fix, since "until its batch closes" it runs "a review or a fix of what it lands". Its landing is then queued with `merge:` and its own lane. The close block finds the worktree dirty and stops at `git worktree remove`, after `landed` was reset, so `git worktree list` still shows the lane and the sessions and `merge:` items wait. This is the failure of old finding 3 through the exception its fix added. Fix: forbid a fix in the lane once the ship block ran, and say where it goes. | important | SKILL:350-353, 356-357, 382-385; CONSEGNA:159-170, where the reset of `landed` comes before the removal. The exit 128 on a dirty worktree is the earlier critic's trial, which I did not rerun. | inferred | a line that names the route of a fix after the ship |
| 6 | **"Ship" asks for more reads than the cap allows.** It needs the board, the batch, and `status --short` of each lane of the batch. With three lanes that is five commands, and the cap is four. The list of a lane event gives only the status of "the lane that changed". The coordinator either breaks the cap or skips a status, and then misses the warning that the fix of finding 3 relies on. | minor | SKILL:38-42, 304-308, 461-465 of the diff (377-381 of the file). | verified on the text | a list of its own for "ship" |

State of the earlier six:
- 1: closed for the ship block itself. Giving it opens finding 2.
- 2: closed for a plain refreshed lane at the end of a `/consegna`. Still open on "ship" (finding 3).
- 3: closed for the next increment. Still open through the exception for a fix (findings 1 and 5).
- 4: closed. The held increment stays in the view after a restart, and "A landing" holds it.
- 5: closed for an empty batch. Still open for a shipped coordinator lane (finding 2).
- 6: open, as the report says, and the open point in `claude_docs/skills/learning.md` is true: no line `- Plan` of `claude_docs/reports` holds "not run".

- Runner-up: a small record that `/consegna` writes in the common git folder at each landing and each stop, with lane, commit, files, arrived or not, and the reason of a stop. Findings 2, 3 and 4 all come from reading a lane's history out of branch marks that the refresh, the amend and a second landing move. The record would remove all three, and would give the stop reason that the user must now open by hand. `/consegna` already rewrites `batch.md` there. Its cost is a change of `/consegna` and one more read in the allowlist, outside what was agreed.

- Right as it is:
  - The checks on a clean copy print nothing, exit 0.
  - Each new check fails when reverted, in a copy: `Skill` put back, the old Plan pattern (both new cases), the end of the Count message, and the batch command out of the allowlist (two faults).
  - A lane just opened, or one that only answered a question, is on `main`, so the batch does not mark it and it is not read as landed.
  - A plain lane that lands and arrives is read correctly: the marks, the files and `arrived` agree.
  - A landing that stops is told apart from one that landed, by the dirty status.
  - The plain ship of a batch from the main checkout leaves the lane marks in place, by the text of its block.
  - `claude_docs/skills.md`, `claude_docs/README.md` and `claude_docs/critique.md` say what the change does.

- Not verified: the four denied cases of the allowlist, which the report itself says were never seen red; a real session whose worktree is removed; `initialPrompt` without `Skill`; `gh` and the push of the ship block; `task check` and `task test:unit`, left to the other session.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted | rerun in a scratch repo: the batch holds `lead.md`, `landed` is not `main`; the hook takes `merge:k` for the lane `k`, exit 0. Its fix tried: finding 1 above | work: how a lane of the coordinator lands a fix |
| 2 | Accepted | rerun: after the amend the batch prints `(landed)` with no `lane/k`; the hook refuses `merge:`, exit 2. Finding 3 above | work: a mark of git that the ship moves is no record of a landing |
| 3 | Accepted | rerun: `(lane/c, lane/a)`, both dirty, one landed and one not; after the refresh the landing of `a` has no name. Finding 2 above | work: the same as 2 |
| 4 | Accepted | rerun on the view: a stopped `/consegna`, seen, prints as one that landed. Finding 4 above | work: the lines of a stopped landing |
| 5 | Accepted | rerun: `git worktree remove` on a dirty lane exits 128, and the block resets `landed` before it, by its text. The close expects "the fixes of the review", and names no place for them. Finding 5 above | work: where a fix goes after the ship |
| 6 | Accepted | reread: the cap, the list of a lane event and "On ship". Finding 6 above | |

### Rebuttal

None: no finding was rejected.

## Sources

- The repo on `e07aa6a` with the changes of the lane, read on 2026-12-17: the report and
  the reviews named above, the principles, the checklist, `claude_docs/critique.md`,
  `claude_docs/sources.md`, parts of `claude_docs/README.md`, `claude_docs/skills.md`,
  `claude_docs/skills/landing.md`, `claude_docs/skills/coordinator.md` and
  `claude_docs/skills/learning.md`, ADR 0110, increment 3 of the design, `/consegna`,
  `/lead-coordina` from "The commands" on, the refresh of `/implementa`.
- The state before the change, saved by its author in its job folder.
- The trials, in scratch repos and clones under the job folder of this session, on
  2026-12-17.

Not verified: a real coordinator on "A landing"; `initialPrompt` without `Skill`, and the
quotes of the pages of Claude Code, taken from the report of the author and its critic; the
fixes of findings 2 and 4 beyond the view of the queue.
