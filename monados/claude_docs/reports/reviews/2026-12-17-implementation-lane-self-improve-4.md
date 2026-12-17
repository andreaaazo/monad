<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of lane-self-improve, 2026-12-17

- Skill: /implementa
- Cost: $3.52 at list price, 9 min, 23 requests; claude-opus-5-5 requests 23, input 2809, cache writes 5 min 76889, cache writes 1 h 188950, cache reads 3021429, output 50397; first prefix 49840, peak context 213528.
- Commit of `HEAD`: `e07aa6a04a4e210bb6c381e64c1b3e1bf3a5d031`, branch
  `lane/self-improve`, with the uncommitted changes of the lane below this one. `landed`
  is that commit, so the lane was not refreshed.

## Agreed

- The findings 1 to 8 of `claude_docs/reports/reviews/2026-12-17-lane-self-improve-4.md`,
  with its one remedy for 2, 3 and 4: the lanes that landed are read from the queue.
- **The user decided, 2026-12-17**: on process work, one review per lane, and a second
  review only after a blocking finding on what reaches a machine or the pipeline. It is
  action 3 of `incidents/2026-12-17-skills-too-slow-and-costly.md`, in the lane `retro`.
  So `/consegna` comes after this run, with no new `/revisiona`: the "Not ready" of the
  review above rests on five important findings, none blocking, none on a machine or the
  pipeline, all closed here. For this lane the choice of the user wins over the gate of
  `/consegna`, and of "A landing", on a latest review that says "not ready". The text of
  those two gates is unchanged, since the rule belongs to the lane `retro`.
- Level: normal, at effort `high`, one critic: a change of a skill and of
  `claude_docs/checks`, whose failure is silent, and the level the request named.

## Points

All done, all two-way doors: text and scripts in git. SKILL is
`.claude/skills/lead-coordina/SKILL.md`, CONSEGNA is `.claude/skills/consegna/SKILL.md`.
The text of a skill has no automatic test: its proof is the git or the queue it relies on.

| Finding | What changed | Proof |
| --- | --- | --- |
| 1 | CONSEGNA, step 1: a fix of a lane of the coordinator replaces its own landing. SKILL: such a fix never waits for its own merge | scratch repo, with `main` moved and not: the old guard stops, the replacement gives one commit with the work and the fix; a failure at step 5 leaves the first landing in the batch and the fix uncommitted |
| 2 | SKILL, "The batch" and "A landing"; `claude_docs/skills/landing.md`: a lane landed by its `start` line, not by its mark. A later `/consegna` is named `-2`, so its stop leaves the line of the first | new lines of the planted queue in `claude_docs/checks-cases`; red when the second landing keeps the first name |
| 3 | the same: the name comes from the queue | the same case; after the amend the batch prints `(landed)` alone, in scratch |
| 4 | SKILL: a stop appends `queue … answer /implementa`, the `drop`, then `seen`; `drop` names this use | the same case: only the open item of the stop stays |
| 5 | SKILL and `landing.md`: a fix takes the lane until the ship block runs, then goes on the branch of the pull request | text |
| 6 | SKILL: "ship" has its own list of reads | text |
| 7 | SKILL: the close starts each open item that waited for it | text |
| 8 | `claude_docs/checks`: fails when the value of `tools:` goes on below; five planted cases | red with the old check: the cases "on a second line" and "after an empty line"; red with `Skill` on a second line of the real `lead.md` |

Each red is `claude_docs/checks` in a fresh clone with that one piece reverted, exit 1;
the unchanged clone prints nothing, exit 0. Two new allowed commands of the hook (the
`-2` name, the line "landed, the user said") passed before too: they hold the pattern,
and were not seen red.

Two departures from the words of the review:

- Finding 1: the review undoes the landing first. A failure would then leave the batch
  empty, against "leaves the lane as it found it", so `landed` moves last.
- Finding 4: the review writes `seen`, then `drop`. A crash between them would leave a
  stop that reads as a landing, so the `drop` comes first; the worst is a question twice.

No ADR: ADRs 0110 and 0114 stand, and the choice with its runner-up is in "What the
coordinator does" of `landing.md`.

## Surface

None: nothing reaches a host.

## Rollout

None on a machine. The coordinator runs the new text once this lane is on `main`, in a
new `claude` in `monados/`. The signal to go back: it names the wrong lanes as landed.

## Tasks

- `task check`: "all checks passed!", exit 0. `task test:unit`: 95 of 95, exit 0. Both
  after the fixes of the critique.
- `claude_docs/checks`: nothing, exit 0, after this report.
- Only CI can show: nothing, since nothing in CI reads these files.

## Verified

- Reproduced: the proofs above, and the evidence of findings 1, 2 and 4 of the critic.
- Not verified: a real coordinator on "A landing", which the first landings show; the
  fixes written after the critic, which no second reader saw; findings 5, 6 and 7, text.
- Seen by the critic, not fixed: a second line `tools:` in `lead.md` passes the checks.

## Way back

Revert the commit of the lane. No state to undo: the queue only gains lines that the old
view reads too.

## Independent critique

- Level: normal, at effort `high`, because it changes a skill and `claude_docs/checks`,
  whose failure is silent.
- Critic: `.claude/agents/critic.md`.
- Count: 6 findings: 6 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 81746
  tokens, 2 minutes, as its completion reports them.

### Brief

Find what is wrong. Each finding with evidence anyone can rerun.

The work: an uncommitted change in the git worktree /home/andreaaazo/Dev/monad/.claude/worktrees/self-improve (its folder monados/). The whole diff of this change, docs included, is /home/andreaaazo/.claude/jobs/59e2971e/tmp/change.diff; the state before of the files it touches is under /home/andreaaazo/.claude/jobs/59e2971e/tmp/before/; the state after is the worktree. Everything else uncommitted in the worktree was reviewed before and is not yours. No Nix code, no machine, no CI job: the coordinator of monados, an agent of Claude Code, with its skill, /consegna, the checks and the docs.

What was agreed: the findings 1 to 8 of claude_docs/reports/reviews/2026-12-17-lane-self-improve-4.md, section "Findings", each with its fix, where one remedy serves 2, 3 and 4: the lanes that landed are read from the queue. Does the change close each finding, no less and no more? Where it departs from the words of a fix, is the departure right, and written?

The bar: claude_docs/principles.md; .claude/skills/revisiona/checklist.md, its "Scale of gravity" included; CLAUDE.md of monados. Then only the parts you need of claude_docs/skills/landing.md, claude_docs/skills/coordinator.md, claude_docs/critique.md, claude_docs/README.md, .claude/skills/consegna/SKILL.md, .claude/skills/implementa/SKILL.md (its refresh of a lane), .claude/hooks/lead-allowlist, and ADRs 0110, 0113, 0114 and 0118 of claude_docs/decisions/.

Look first where a failure is silent. Play the coordinator by the text of .claude/skills/lead-coordina/SKILL.md alone, with only the commands its allowlist lets through, on the view of a queue you plant: a lane that lands and arrives; a landing that stops; a second landing of a plain lane, that lands or stops; a fix of a lane of the coordinator after its landing, that lands or stops; a lane refreshed onto `landed` and not landed; a second increment held until the close, also when a landing stops; "ship"; a fix asked after the ship block ran; the merge and the close; a restart between any two of these steps. Where does it act wrongly, wait for ever, dispatch twice, or tell the user something false? Trial the git side of the replaced landing in scratch repos with the steps of /consegna, with `main` moved and not moved, and a failure at each step. Then the new check of the tools and the new planted cases: does each fail when reverted, and does one raise a false alarm on a truthful file?

Fidelity of the docs: for each path the change touched, read its doc before its code, write what the doc says the change does, then find where the code does otherwise. A doc that misleads the next session is a finding.

Settled by the user, not findings: one critic at the normal level; one review per lane of process work; no case of the test of the routes; every item marked "Decided by: user" or "(the user decided)".

Rules: no WebFetch and no summary of the web; no long test, and do not run task check nor task test:unit, which another session runs; write nothing in the working tree nor in another worktree: each trial goes in a copy under a `mktemp -d`; never run claude stop or claude rm, and start no session of Claude Code. One run of claude_docs/checks takes about 8 seconds. Be brief: at most the six findings that matter most, and stop after about six minutes.

Reply as your definition says: your tools first, then the table with its header `| # | Finding | Gravity | Evidence | Sure | Refuted by |`, the number bare, the gravity one of blocking, important, minor, the most serious first, no unescaped pipe inside a cell; then the runner-up, what is right, and what you could not verify.

### Reply

- Given: the diff, the state before, the worktree, the eight agreed findings, and the bar. Not given: any real run of the coordinator on this text. No author verdict was in the brief.
- Tools: Read, Bash, WebSearch, Yield, SubagentHandback. I used only Bash, then this hand-back. Every trial ran in a `mktemp -d`.
- Short names: SKILL is `.claude/skills/lead-coordina/SKILL.md`, CONSEGNA is `.claude/skills/consegna/SKILL.md`, LANDING is `claude_docs/skills/landing.md`, all under `/home/andreaaazo/Dev/monad/.claude/worktrees/self-improve/monados/`.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | The replacement also accepts a plain lane that already **arrived** and whose fix adds a file of the coordinator. Its only guard is "`git rev-list main..landed` prints the `HEAD` of this lane and nothing else", which is true there. SKILL sends it on: "for a lane that changes one … its own it replaces, so a fix of it never waits". The new landing does not arrive, but the files of the first stay uncommitted in the main checkout, and no commit of the batch is marked `arrived`. The coordinator then says nothing arrived and may report those files as a stray write. The close block merges, then stops at `git pull --ff-only`. It fails loud and loses nothing, but only after the merge. On the narrower reading of "such a lane" (the first landing was already of the coordinator), `/consegna` stops while SKILL says the fix never waits. Fix: also require that the landing being replaced holds a file of the coordinator, or that `arrived` is not it, and say what the other case does. | important | Scratch repo: lane `a` changes `plain`, lands and arrives; its fix changes `coord`; I ran the steps of CONSEGNA step 1. Output: `exception: yes`; batch marks `[HEAD -> lane/a, landed]`, no `arrived`; main checkout ` M plain`. After a push of the result to the origin, `git pull --ff-only` printed `Your local changes to the following files would be overwritten by merge: plain`, exit 1. | reproduced for git, inferred for what the coordinator says | a line in either text that excludes a landing that arrived |
| 2 | The new test of a landing is weaker than the old one, and wrong in silence. It is now "the status of the lane is empty, and the batch holds **a** landing". The old one also asked that `lane/<lane>` mark a commit of the batch. From step 2 to step 6 the work of the lane is committed, so its status is empty before `landed` moves. If a `/consegna` ends its turn there while another lane is in the batch, the coordinator writes `seen` and tells the user it landed. "Ship" does not hold it, since its status is empty, so the batch ships without it. The change also opens a way in: on `tasks` `unknown` ("could not tell an end from a pause") the old text asked the user; a `/consegna` now goes straight to this test. "Every stop leaves the work uncommitted" (LANDING) holds only for a stop that ran its clean-up. Fix: right at the end of a `/consegna`, also ask that `lane/<lane>` mark a commit of the batch. The mark misleads only later, after a refresh or an amend. | important | Scratch repo: `a` landed, `b` committed and rebased onto `landed`, its state at step 5. `git status --short` of `b` is empty, and the batch prints only `(lane/a, landed) A`. Text: SKILL, "A landing", "At its end", and "Watching the lanes", `unknown`. `.claude/hooks/lane-stop` writes `unknown` when the input lacks an array. | reproduced for git, inferred for the turn that ends there | proof that a `/consegna` cannot end a turn between steps 2 and 6, or a read in SKILL that tells the two apart |
| 3 | LANDING contradicts itself on how `landed` moves. "The landing" still says "`landed` moves by a fast-forward only … so two landings at once never overwrite each other", and that the batch "holds no lane that changes the files of the coordinator". The replacement moves `landed` by `git update-ref`, which is no fast-forward, with such a lane in the batch. The exception is written only in "The batch and its pull request", about 140 lines below. A session that reads the first section, as the docs ask, learns a guarantee that no longer holds. Fix: name the exception in those two bullets. | important, by "a doc … out of line" of the scale | LANDING lines 53-55 and 69, against lines 209-218 and CONSEGNA step 1, "step 6 is `git update-ref refs/heads/landed HEAD "$l"`". `grep -n 'fast-forward only' claude_docs/skills/landing.md` | verified | a pointer to the exception in "The landing" |
| 4 | The sign that the ship block ran also shows while a replacement is running. SKILL reads "the batch marks `landed` with no `lane/<lane>`" as shipped. Step 1 of the replacement (`git reset --soft HEAD~1`, then a new commit) takes the branch off `landed` in the same way until step 6, so for all of `task verify`. A fix asked then is sent to "the branch of the pull request", which does not exist. The same holds after a session that fails there. Fix: read the sign only when no `/consegna` of that lane is `working`, `blocked` or `failed`. | minor | CONSEGNA step 1 against SKILL, "A fix of what landed runs in the lane". In git, the branch moves at the soft reset and `landed` only at step 6. | inferred from the steps; I did not print that middle state | a read in SKILL that tells an amend from a replacement in progress |
| 5 | The rule "landed = the `start` line of a `/consegna` whose end is `seen`" is ambiguous after a first landing that stopped. The suffix `-2` is only for "a lane that landed", so the retry is `<lane>-consegna` again. `seen` holds a session id and `start` a name, joined only through the board, where the stopped session has the same name and is already `seen`. Until the retry ends, or if it fails with no end record, the lane can read as landed. Fix: a new name for every `/consegna` after the first, landed or stopped, or say to take the session whose `started` follows the `start` line. | minor | The view of SKILL on a planted queue (stop, `drop`, `seen 11111111`, fix, second `start 8 a-consegna`) prints both `seen 11111111 T1` and `start 8 a-consegna`, and nothing ties one to the other. | reproduced for the view, inferred for the reading | a sentence in SKILL that joins the name to the right session |
| 6 | The answer to "ask which lane it is", for a landing the user started, has no line to live in. The queue has no command that records a landing without a dispatch. After a restart the question comes back, and the lane is missing from "each lane that landed", so its status is not read on "ship", its name may be left out of `merge:`, and its held items are not released at the close. | minor | SKILL, "A landing", first bullet, against "each answer of the user that a later step applies … is a line of the root `.claude/queue`"; the allowlist accepts only `queue`, `start`, `drop` and `seen`. | verified on the text, effect inferred | a written way to record that answer with the four lines |

**The eight agreed findings**
- 1: closed for a lane that was of the coordinator from its first landing; finding 1 here is the case it lets in.
- 2 and 3: closed, with the gaps of findings 2, 5 and 6 here.
- 4, 5, 6, 7 and 8: closed on the text, with finding 4 here on the sign that 5 uses.
- Departure on 1, replace at the end and not undo at the start: right and written. A failure leaves the first landing in the batch.
- Departure on 4, `drop` before `seen`: right, with its reason in SKILL. A crash between the two brings the same end back, so the question may be queued twice, but it never reads as a landing.

**Runner-up**
- The record that `/consegna` writes beside the ship file at each landing and stop. It names the lane exactly, so findings 2, 5 and 6 here would not exist, and it gives the reason of a stop, which the coordinator still cannot read. Its cost, a design and a change of the allowlist, is real. LANDING sets it aside "if the first real landings show the queue is not enough", but finding 2 here is silent, so a real landing may not show it.

**Right as it is**
- The replaced landing, with `main` moved and not moved: one commit with the work and the fix.
- Its failure at step 5 in both cases, and a conflict at step 3 with `main` moved: the first landing stays in the batch, the fix is uncommitted again, and the file is identical by checksum.
- The check of the tools: the worktree passes, exit 0. With the new condition removed, both planted cases of `Skill` on a later line fail. `Skill` planted on a second line of the real `lead.md` fails. An empty line after `tools:` raises no false alarm.
- The name `<lane>-consegna-2` fits the pattern of the allowlist, and by the new planted case the `drop` of a second landing leaves the line of the first.
- A held increment stays open in the view beside a landed lane, and the close now releases it.

**Not verified**
- No session of the coordinator ran: each reading of SKILL is mine.
- Failures at steps 4, 7 and 8, and a refused `update-ref` at step 6, were not tried.
- The new planted lines of the view test an `awk` that this change does not touch. I did not revert it to see them fail.
- A second `tools:` line with `Skill` in `lead.md` passes the checks, exit 0. I did not check which of the two Claude Code would read, so it is not a finding.
- I did not open `claude_docs/critique.md`, `claude_docs/README.md`, or ADRs 0114 and 0118. I read ADRs 0110 and 0113 only by search, and `claude_docs/principles.md`, the checklist and `claude_docs/skills/coordinator.md` only in part. I did not check the change against the parts I did not read.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted | rerun: the old guard says yes on a landing that arrived. Step 1 now asks that `arrived` is not that commit, else stops and names the way back, which now resets the lane too: tried, the main checkout is clean and the next landing is whole | work: a landing that arrived is taken back, not replaced |
| 2 | Accepted | rerun: a lane between steps 2 and 6 has an empty status and no mark. At the end of a `/consegna` both are asked again; an empty status with no mark goes to the user as unknown | work: the mark is right at the end of a landing, and wrong later |
| 3 | Accepted | reread: the two bullets of "The landing" in `landing.md` now name the exception | work: an exception is named where its rule stands |
| 4 | Accepted | rerun: in the middle of a replacement the batch prints `(landed)` alone. The sign now asks that no `/consegna` of the lane runs or failed | |
| 5 | Accepted | reread, and the view of the planted queue: nothing ties `seen` to a name. Each `/consegna` after the first now has a new name, landed or stopped, and the end read is the one of that name on the board | |
| 6 | Accepted | reread: no line held that answer. It is now an item `/consegna landed, the user said`, with `merge:` and its own lane, dropped at the close; the hook allows it, a new case | |

### Rebuttal

None: no finding was rejected.

## Sources

- The repo on `e07aa6a` with the changes of the lane, read on 2026-12-17: the review named
  above; the principles, the checklist, `claude_docs/critique.md`, parts of
  `claude_docs/README.md`, `claude_docs/skills.md`, `claude_docs/skills/learning.md`, and
  whole `claude_docs/skills/landing.md` and `claude_docs/skills/coordinator.md`; the two
  skills; `.claude/hooks/lead-allowlist`; parts of `claude_docs/checks`.
- The incident named in "Agreed", its actions, in the lane `retro`, on 2026-12-17.
- The trials, in scratch repos and clones under the job folder of this session.
