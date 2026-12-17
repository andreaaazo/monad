<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of landing-lanes, 2026-12-17

- `HEAD` read: `30b2e4b5d2ea2abba74744f56a51af99ac2a4467`, branch `lane/landing`, in the
  worktree `.claude/worktrees/landing` of the root, clean before this change.
- What it implements: increments 1 and 2 of
  `claude_docs/reports/designs/2026-12-16-landing-lanes.md`, with the answers of the user
  to its "To decide", as the arguments of the run and the "Open points" of
  `claude_docs/skills.md` gave them: 1 (a), all of it; 2 (a), a lane that changes the
  files of the coordinator ships alone; 3 (b), every batch whatever its lanes, with 2 (a)
  as its exception, confirmed by the user on 2026-12-17. Also finding 4 of
  `claude_docs/reports/reviews/2026-12-17-lane-ci.md`. Increment 0 merged as #98;
  increment 3, the coordinator, is not in this lane. No review of the design exists, so
  none says "not ready". Started by `/lead-coordina`; the user asked for a fast and lean
  run, `task check` and `task test:unit` only.
- Level: normal, by "The level of a run" of `claude_docs/critique.md`: a change of skills
  and of `claude_docs/checks`, whose failure is silent; no one-way door, and nothing a
  machine, the ISO or a job of CI runs. No key is used: every commit a session makes is
  unsigned, as the design binds (its section 8, and the rebuttal of its finding 10).

## The points

Every point is a two-way door: text of skills and docs, a check that only reads, and an
ADR, each undone by reverting its lines. Nothing reaches a machine.

| # | Point | Done | Files |
| --- | --- | --- | --- |
| 1 | Increment 1: `claude_docs/checks` fails on a conflict marker in `claude_docs/` or `CLAUDE.md` | yes | `claude_docs/checks`, `claude_docs/README.md` ("Checks") |
| 2 | Increment 1: `claude_docs/checks` fails on a register whose numbers do not strictly increase | yes | the same |
| 3 | Increment 2: `/consegna` lands, in a lane: the steps, the ship and close blocks, the way back, the signing rule; in the main checkout, the text of before | yes | `.claude/skills/consegna/SKILL.md` |
| 4 | Increment 2: the refresh of `/implementa`, with its guard | yes | `.claude/skills/implementa/SKILL.md` |
| 5 | Increment 2: the line on commits in `monados/CLAUDE.md`, within 200 lines | yes | `CLAUDE.md` |
| 6 | Increment 2: "Lanes" of `claude_docs/skills.md`: the landing, `landed` and `arrived`, the refresh, the lane of the coordinator, the close, the shared files | yes, in a new part | `claude_docs/skills.md`, `claude_docs/skills/landing.md` |
| 7 | Increment 2: "The register" with "landed" for "merged" | yes | `claude_docs/README.md` |
| 8 | Finding 4 of the review of lane-ci: a draft rewritten in place until its pull request merges | yes | `claude_docs/README.md` |
| 9 | Increment 2: "One change, one increment" of the checklist, by To decide 3 (b) | yes | `.claude/skills/revisiona/checklist.md` |
| 10 | Increment 2: the ADR of the decision, number 0110 | yes, superseding none | `claude_docs/decisions/0110-a-lane-lands-on-landed-and-each-batch-ships-as-one-pull-request.md`, the register |
| 11 | Beyond the list of the design, required by To decide 3 (b): no skill still asks one pull request for each increment | yes | `.claude/skills/progetta/SKILL.md`, `.claude/skills/devops-implementa/SKILL.md`, "The flow" of `claude_docs/skills.md` |

After the critique, within what was agreed (its verdicts below): the close block joined
by `&&`, with `main` moved by a fetch and a way out when its check fails; the reset to P
after a second rebase; the abort of a refresh on a conflict it cannot resolve; the empty
batch moved to the `main` the user pulled; the body of the pull request in a file of its
own; step 8 after a refused arrival; the row "A decision changed" of "When to write
what"; the line on a report that quotes a conflict; and the deviation from the plan in
the Context of ADR 0110.

Choices made here, each with its reason:

- `claude_docs/skills.md` holds 300 lines, its limit, so the landing went into a part,
  `claude_docs/skills/landing.md`, listed at its top, as "Limits" of
  `claude_docs/README.md` asks; "Lanes" keeps one bullet that points to it, and no link
  breaks.
- ADR 0110 supersedes no ADR: the template allows "Supersedes" only when an ADR is
  replaced, and the status of an ADR cannot say "in part". No decision of ADR 0103
  changes: the coordinator still edits nothing (Q5), and Q10 holds by To decide 2 (a).
  What changes is the rule of `CLAUDE.md` under the risk (Q5) of 0103, which no ADR
  held; 0110 says so in its Context. The design said "superseding the parts of ADR
  0103 it changes", and with 2 (a) it changes none.
- With 3 (b), the closing lanes of the design reduce to one kind: a lane that changes the
  files of the coordinator. A lane at the full level lands into a batch like any other.
- `/consegna` finds the main checkout as the first `worktree` line of `git worktree list
  --porcelain` ("The main worktree is listed first", `git-worktree`), so no skill names a
  path of the PC; and the files of the coordinator from
  `claude_docs/skills/coordinator.md`, so no skill names them as paths.
- The ship file is `batch.md` in `git rev-parse --path-format=absolute --git-common-dir`,
  and the body of the pull request `batch-body.md` beside it (finding 6 of the critique):
  the design asked a file outside the repo, rewritten whole at each landing, and named
  none. The common git folder is outside every working tree, the same from every lane
  and the main checkout (trial T7), beside the refs of the batch, and outlives the
  session that wrote it.
- The conflict marker check follows `git diff --check`: a run on git 2.53.0 flagged
  `<<<<<<<` alone, `<<<<<<< ours` and `>>>>>>>` with a tab, and not `<<<<<<<x`, so the
  pattern is seven `<` or `>` then a space or the end of the line. The design wrote "a
  line that starts with `<<<<<<< `", with a space; the end of the line is added to match
  git. `=======` is left out: Markdown uses it under a heading.
- `CLAUDE.md` stays at 200 lines: the new line on commits takes four lines for three,
  and the bullet on `README.md` above it is wrapped again at 88 columns, as the later
  sections of the file are, with no word changed.

## The proof of each test

### Increment 1, the two checks

In a scratch clone of the lane (`git clone --no-local`, then the new `claude_docs/checks`
copied in), each fault planted, then the old check (`git show HEAD:monados/claude_docs/checks`)
and the new one run from `monados/`:

| Case | Planted | Old | New |
| --- | --- | --- | --- |
| A, T1b of the design | the register with the markers of a conflict left in, both sides' rows (0110 and 0111, both files present), staged | exit 0, no output | exit 1: `claude_docs/decisions/README.md:128: a conflict marker, left by a merge`, and the same at `:132` |
| B, T2 of the design | the rows 0111 then 0110, as `merge=union` left them | exit 0 | exit 1: `claude_docs/decisions/README.md: 0110 comes after 0111, and the numbers must strictly increase` |
| C | `>>>>>>> lane-ci` as the last line of `CLAUDE.md`, still 200 lines | exit 0 | exit 1: `CLAUDE.md:200: a conflict marker, left by a merge` |
| D | the rows ordered, no marker | | exit 0 |

On the working tree the new check prints nothing, with exit 0; on case A `git diff
--cached --check HEAD` also flagged the lines 128, 130 and 132.

### Increment 2, the trial of the landing

`/home/andreaaazo/.claude/jobs/bb04a1fa/tmp/trial.sh`, run with Bash on 2026-12-17 in 69
seconds: a scratch clone of the lane with this change committed as its `main` (the
Critique of 0110 set to `PENDING` there, since this report did not exist yet), a bare
clone of it as `origin`, fifteen lanes as linked worktrees, a throwaway SSH key, and a
git config of its own (`GIT_CONFIG_GLOBAL`, `GIT_CONFIG_NOSYSTEM=1`) with
`commit.gpgsign true` and `gpg.format ssh`, as the user's. Its function `land` runs the steps of "The landing" of
`/consegna` as written, from the root of the lane, with `claude_docs/checks`, `git diff
--check HEAD~1 HEAD` and `git range-diff` for step 5; `task verify` and `task docs` are
left out for time, since they judge the content, not the procedure. Its function
`refresh` runs the refresh of `/implementa` as written. A resolution by rule is a
function of the script, as `/consegna` would write it; the ship is a branch and a signed
commit in the main checkout, and the merge a signed squash commit pushed to `origin`.
Its output on the text after the critique, word for word:

```text
== base: claude_docs/checks on the base
  PASS: checks pass on the base
== T1: two lanes, the second takes the ADR number of the first: the register conflicts
  [a] landed: 18fadcc docs(monados): lane a
  [a] arrived: monados/claude_docs/code/contracts.md monados/claude_docs/decisions/0111-a-thing.md monados/claude_docs/decisions/README.md
  PASS: a landed and arrived
  [b] conflict in: monados/claude_docs/decisions/README.md
  [b] resolved by rule, rebase continued
  [b] landed: 1d0fb00 docs(monados): lane b
  [b] arrived: monados/claude_docs/code/scripts.md monados/claude_docs/decisions/0112-b-thing.md monados/claude_docs/decisions/README.md
  PASS: b renumbered to 0112, the register ordered, checks green
  PASS: the range-diff of b shows the renumbering
== T2: a content conflict leaves the lane as it found it
  [c] conflict in: monados/claude_docs/code/contracts.md
  [c] content conflict: rebase aborted, back to P, commit undone
  PASS: c held by a content conflict, unchanged
== T3: a failed check after the rebase leaves the lane as it found it
  [d] a check failed: claude_docs/decisions/0113-d-thing.md: no line in the register
  PASS: d stopped by its check, unchanged
== T4: two landings at once: the later fast-forward is refused, then lands
  [e] landed: 6af503d docs(monados): lane e
  [e] arrived: monados/claude_docs/overview.md
  [f] fast-forward refused (): rebase again
  [f] landed: 8d6d88d docs(monados): lane f
  [f] arrived: monados/claude_docs/code/core.md
  PASS: e and f both in landed, f last
== T4b: a refused fast-forward, then a content conflict on the second pass
  [m] landed: 516e7eb docs(monados): lane m
  [m] arrived: monados/claude_docs/code/flake-modules.md
  [n] fast-forward refused (): rebase again
  [n] conflict in: monados/claude_docs/code/flake-modules.md
  [n] content conflict: rebase aborted, back to P, commit undone
  PASS: n held by the conflict of its second pass, back as it was
== T5: an edit of the user refuses the arrival, and holds the next one
  [g] landed: 9b67263 docs(monados): lane g
  [g] arrival refused: error: patch failed: monados/claude_docs/code/flake.md:7
  PASS: g landed, its arrival refused, the main checkout untouched
  [h] landed: 149e219 docs(monados): lane h
  [h] arrival refused: error: patch failed: monados/claude_docs/code/flake.md:7
  PASS: h landed, its arrival refused too, so h never arrives without g
  PASS: once the edit moved, the same command brings g and h
  PASS: the temporary index shows no edit of the user: the main checkout is the batch
  PASS: the main checkout holds the batch unstaged, new files untracked
== T6: the refresh
  [j] nothing uncommitted: no refresh
  PASS: a clean lane is not refreshed
  [i] refreshed onto landed
  PASS: i is uncommitted again, on landed
== T6b: a refresh on a conflict it cannot resolve
  [o] conflict not resolved: rebase aborted, commit undone
  PASS: o back as it was, with no rebase in progress
== T7: the ship file is one path, from a lane and from the main checkout
  PASS: one common git folder
== T8: a lane of the coordinator, the ship and the close
  [k] held: a lane of the coordinator lands only into an empty batch
  PASS: k held: the batch is not empty
  the user edits a file of the batch after its arrival, then ships
  [k] held: a batch is shipping
  PASS: k held: a batch is shipping
  GitHub squashes the pull request onto origin main
  PASS: the close block stops at its check, on the edit of the user: landed not reset
  [k] held: a batch is shipping
  PASS: k still held between the fetch and the switch: a batch is shipping
  PASS: git diff landed main shows only the edit of the user
  PASS: the block run again from the reset of landed closes the batch
  PASS: each landed worktree removed without --force
  a bot merges on origin main, and the user pulls: landed is behind main
  PASS: landed is behind main, the batch empty
  [k] the empty batch moved to main
  [k] landed: ea55003 docs(monados): lane k
  [k] a lane of the coordinator: no arrival
  PASS: k lands into the empty batch moved to main, with no arrival
  [l] held: the batch is closed
  PASS: l held: the batch is closed by k
== T9: no session signed
  commits of the sessions: 24, signed: 0
  PASS: no commit of a session holds gpgsig
  PASS: control: a plain rebase signs with the key of the config
  PASS: the squash commit of the user is signed
== fails: 0
```

What each case shows:

- T1: a register conflict where the later lane took the number of the earlier one is
  resolved by the rules (rows of both sides, ordered; the draft renamed to the next free
  number), and its range-diff shows each line the resolution changed.
- T2 and T3: a content conflict, and a check that fails after the rebase, each leave the
  lane exactly as found: the same `HEAD`, the same status, the same diff and the same
  untracked files, compared by hash.
- T4: the later of two landings at once is refused by the fast-forward (`! [rejected]
  tmpx -> landed (non-fast-forward)`, exit 1, rerun alone in the clone), rebases again,
  checks again, and lands. T4b: when that second rebase meets a content conflict, the
  lane is still left exactly as found.
- T5: an edit of the user on a file of a landing refuses its arrival whole and holds the
  next one, so the main checkout never holds lane h without lane g; once the edit moved,
  the same command brings both. The temporary index then shows no edit of the user, and
  the batch is unstaged, with new files untracked.
- T6: a clean lane is not refreshed; a lane with uncommitted work is rebased onto
  `landed` and left uncommitted on it. T6b: a refresh on a conflict it cannot resolve
  leaves the lane as found, with no rebase in progress.
- T8: a lane of the coordinator is held by a non-empty batch and while the user ships.
  The user edited a file of the batch after its arrival, so the close block stops at its
  check with `landed` untouched; a landing in that window is held; `git diff landed
  main` shows only the edit; the block run again from the reset of `landed` closes the
  batch, and each landed worktree is removed without `--force`. A merge of a bot, pulled
  by the user, leaves `landed` behind `main`: the empty batch moves to `main`, the lane of
  the coordinator lands with no arrival, and holds the next lane.
- T9: 19 commits made by the landings and the refreshes, rebases included, read from the
  refs and every reflog: none holds `gpgsig`. The control, a plain rebase in the same
  config, signed; the squash commit of the user is signed.

The red of the cases added for the critique, each on the text before it, in copies of
the script: `trial-old.sh`, with the reset to P, the move of the empty batch, the abort of
the refresh and the `&&` of the close taken out, and the close of before (`git switch
main; git pull --ff-only; …`): 9 FAIL, T4b ("n held by the conflict of its second pass,
back as it was"), T6b ("o back as it was, with no rebase in progress"), and seven of T8,
from "the close block stops at its check" on, since the close of before reset `landed`
anyway and removed the worktrees. `trial-old5.sh`, with only the move of the empty batch
taken out: 2 FAIL, "k lands into the empty batch moved to main" (k "held: a lane of the
coordinator lands only into an empty batch") and the hold of l that follows. The script
above, on the text after: 0 FAIL.

What the trial found and the docs now say: the first landings failed in `claude_docs/checks`
until the lanes of the trial left the docs that a topic names. That check reads commits,
and counts what is not yet in git as in line, so it sees the change of a lane for the
first time at its landing: a lane that changed `claude_docs/code/tests.md` alone left
`claude_docs/topics/ci.md` and `claude_docs/topics/release.md` behind. This is the check
doing its work earlier than before; `claude_docs/skills/landing.md` says it, and step 5
of `/consegna` names `/implementa` with what failed.

### What only a real run shows

- The text of the skills run by a session, not by a script: the first real landing.
- `task verify` and `task docs` inside a landing, and their time against the time of a
  lane: the first landings.
- Nothing runs in CI: `claude_docs/` and the skills are not checked there (ADR 0103, Q2).

## Surface

- On the machines: none. No module, `core/`, role, host, contract or flake input
  changes, so `surface.nix` was not run.
- On the PC: a session in a lane commits on its branch and on `landed`, unsigned, moves
  `arrived`, writes the ship file in the common git folder, and writes in the main
  checkout by one plain `git apply`. Need: the request of the user. Threats: the work of
  the user overwritten; the key of the user used; a commit of a lane pushed. Tests: T5
  and T2, T3 (nothing overwritten, nothing lost), T9 (no signature), and the ruleset
  `all-branches` of `.github/settings.json`, which refuses an unsigned commit on every
  branch; no session pushes.

## Rollout

Nothing to `switch` or `boot`, nothing restarted, nothing to check on a machine. On the
PC, after this merges, the first real landing is the test. The signal to go back: a
landing that wrote anything but its own files in the main checkout, left a lane changed
after a stop, or made a commit with `gpgsig`; then revert this change, and ship lanes as
before, one pull request each.

## Checks

- `task check` from `monados/`, after the fixes of the critique: exit 0, "all checks
  passed!", in 29 seconds.
- `task test:unit` from `monados/`, after the same fixes: exit 0, 95 of 95, in 33
  seconds.
- `tools/checks/scripts/bash/check monados` from the root, the lint and format of the
  Bash scripts that the root `task check` runs, on `claude_docs/checks` among them: exit
  0.
- `claude_docs/checks`: exit 0, once this report holds its critique.

## Verified, and not

- Verified: the man pages of git 2.53.0 for each command the skills give
  (`git-worktree`, "The main worktree is listed first"; `git-rev-parse`,
  `--path-format`; `git-apply`, "For atomicity"; `git-fetch`, `<refspec>`;
  `git-update-ref`, the three arguments); `gh pr create --help` of gh 2.107.0, for
  `--title`, `--base` and `--body-file`, which reads the body from a file; zsh goes on
  after a command that fails (`zsh -f -c 'false; echo continued-after-failure'`), so the
  close block is joined by `&&`; zsh splits an unquoted `$(…)`, as the close block
  needs (`zsh -f -c 'f() { print $#; }; f $(printf "a\nb\n")'` prints 2); the ruleset
  `all-branches` with `required_signatures` in `.github/settings.json`, whose rules
  Settings compares every day (`claude_docs/topics/ci/github.md`).
- Not verified: a session running the skills; `task verify` and `task docs` inside a
  landing; the ship and close blocks against GitHub (the trial pushed a signed squash
  commit, made by `git commit-tree`, to a bare clone as `origin`).

## How to undo

Revert the commit of this change. The branches `landed` and `arrived`, and the ship file,
exist only once a landing ran: `git branch --delete --force landed arrived` and `rm` of
the ship file take them away, after the batch they hold shipped or was taken back.

## Independent critique

- Level: normal, because the change is to skills and to `claude_docs/checks`, whose
  failure is silent, with no one-way door, and nothing a machine, the ISO or a job of CI
  runs ("The level of a run" of `claude_docs/critique.md`).
- Critic: `.claude/agents/critic.md`.
- Count: 10 findings, 11 rows once finding 9 is split: 10 accepted, 1 rejected, 0 to
  decide; 0 withdrawn; 0 settled later by the user. Cost: 101,766 tokens, 6.7 minutes,
  as the completion of the subagent reports them.
- Trials: the landing trial of this report, extended for findings 2 to 5: each new case
  red on the text before the critique and green on the text after it.

### Brief

````markdown
# Brief for the critic: the implementation of landing lanes, increments 1 and 2, 2026-12-17

## The work

An uncommitted change of monados, in the lane worktree
`/home/andreaaazo/Dev/monad/.claude/worktrees/landing` (monados is its `monados/`), on
the branch `lane/landing` at `30b2e4b`. Read all of it: `git -C
/home/andreaaazo/Dev/monad/.claude/worktrees/landing diff HEAD`, and the two untracked
files `monados/claude_docs/skills/landing.md` and
`monados/claude_docs/decisions/0110-a-lane-lands-on-landed-and-each-batch-ships-as-one-pull-request.md`.
It changes `claude_docs/checks`, `claude_docs/README.md`, `claude_docs/skills.md`,
`monados/CLAUDE.md`, the register `claude_docs/decisions/README.md`, and the skills
`consegna`, `implementa`, `progetta`, `devops-implementa` and the checklist of
`revisiona` under `monados/.claude/skills/`. Docs and the ADR are part of the work.

## What was agreed

- Increments 1 and 2 of the design
  `monados/claude_docs/reports/designs/2026-12-16-landing-lanes.md` (section 11, "Plan";
  the procedure is in section 4, "The landing, as designed", the refresh just after it,
  and C1 to C6). Increment 0 merged as #98; increment 3, the coordinator, is not in this
  change: it ships alone later, so this change must not touch the files of the
  coordinator (`lead.md`, `.claude/hooks/`, `/lead-coordina`, `.claude/settings.json`).
- The user's answers to its "To decide" (section 13): 1 (a), all of it; 2 (a), a lane
  that changes the files of the coordinator ships alone; 3 (b), every batch whatever its
  lanes, against the recommended (a), with 2 (a) as its exception, confirmed by the user
  on 2026-12-17.
- Also finding 4 of `monados/claude_docs/reports/reviews/2026-12-17-lane-ci.md`: a line
  in "The register" of `claude_docs/README.md` that lets a draft ADR of a lane be
  rewritten in place until its pull request merges.
- This change takes ADR number 0110. The user asked for a fast and lean change: `task
  check` and `task test:unit` only, no long test.

## The bar

In `/home/andreaaazo/Dev/monad/.claude/worktrees/landing/monados`:

- `CLAUDE.md` and `claude_docs/principles.md`, whole; the "Design Characteristics" of
  `README.md`.
- `.claude/skills/revisiona/checklist.md`, whole, with its "Scale of gravity".
- `claude_docs/README.md`: "Writing", "Limits", "An argued choice", "The register",
  "Checks", "When to write what".
- The ADRs in force of the area `claude_docs`: 0090, 0103, and the new 0110.
- `claude_docs/skills.md`, `claude_docs/skills/coordinator.md`, `claude_docs/critique.md`
  ("The level of a run").
- git is the system git of the PC, 2.53.0; its man pages are `git help -m <command>`.

## Rules you keep by words

- No `WebFetch`. No long test: no VM, no ISO, no benchmark, no `task test`; `task check`
  and `task test:unit` only, and only in a scratch clone.
- Nothing written in any working tree of the repo or its worktrees, and no git command
  that writes there (no commit, add, apply, fetch, branch, worktree, stash, reset,
  update-ref). Write only under `/home/andreaaazo/.claude/jobs/bb04a1fa/tmp/critic/`. A
  scratch clone there may hold any trial; if you use git signing in a trial, use a
  throwaway key and `GIT_CONFIG_GLOBAL` pointing at your own file, never the user's key.
- `gh` only with GET.

## The question

Find what is wrong. Each finding with evidence anyone can rerun.

- Does the change do what was agreed, no less and no more?
- The fidelity of the docs: read the doc of each path the change touched before its
  code (`claude_docs/skills/landing.md`, `claude_docs/skills.md`, "The register" and
  "Checks" of `claude_docs/README.md`, ADR 0110), write what the doc says the change
  does, then find where the code (`claude_docs/checks`, the `SKILL.md` files, the
  checklist) does otherwise. A doc that misleads the next session is a finding.
- Look at least at: whether the commands of "The landing" in `/consegna` and of the
  refresh in `/implementa`, run as written, can lose work of a lane or of the user, leave
  a lane or the main checkout broken on any failure, or sign a commit with the user's key
  (the user's config has `commit.gpgsign true` and `gpg.format ssh`); whether they run
  from the root of a linked worktree and in the shells they name; whether the two new
  checks of `claude_docs/checks` fail where they should and pass where they should;
  whether the change breaks a principle, a decision of the user, ADR 0103 or a check;
  whether the ADR has the shape `claude_docs/README.md` asks and argues truly; whether a
  skill now states a fact of the code (`claude_docs/checks` lists what it forbids).

Reply with a table: #, finding, gravity (blocking, important, minor, by the "Scale of
gravity"), evidence (a command and its output, or a file and its line), how sure
(verified, reproduced, inferred). Then the strongest objection to the change as a whole,
and what you found right. Open your reply with the tools you have.
````

### Reply

- **What I was given:** the brief `/home/andreaaazo/.claude/jobs/bb04a1fa/tmp/brief.md`. It covers the uncommitted diff of `lane/landing` at `30b2e4b`, the two untracked files (`monados/claude_docs/skills/landing.md` and ADR 0110), what was agreed, the bar and the question. It carried no verdict of the author.
- **What I was not given:** the report of the implementation, `claude_docs/reports/reviews/2026-12-17-implementation-landing-lanes.md`. Both the ADR and `landing.md` cite it as the proof of the trial, and it does not exist. Every claim of "the trial of 2026-12-17" was therefore checked again by me or marked unverified.
- **Tools:** Read, Bash, WebSearch, Yield, SubagentHandback. WebSearch was not used. Every trial ran under `/home/andreaaazo/.claude/jobs/bb04a1fa/tmp/critic/`: a `git clone --no-local` with the diff applied, plus small repos `t1` to `t4` that use a throwaway SSH key and `GIT_CONFIG_GLOBAL`. Nothing was written in any working tree. I did not run `task check` or `task test:unit`: mise refuses the scratch clone until it is trusted, and trusting it would write to the user's mise state. I ran `shellcheck` on `claude_docs/checks` instead, and it passes.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **`claude_docs/checks` fails on the change as it stands.** ADR 0110's "Critique" names a report that does not exist and is not marked PENDING. The same missing report is the only "Proof" offered for five Risks rows and for the Confirmation ("both checks red on a planted fault", "no gpgsig on any commit", and so on), and `landing.md` cites it twice. Until it exists, the ADR argues from evidence no one can read. | blocking (a check fails) | In the scratch clone, from `monados/`: `./claude_docs/checks` prints `claude_docs/decisions/0110-...md: its critique names no report that holds one, and is not marked PENDING`, exit 1. `ls claude_docs/reports/reviews/` has no `2026-12-17-implementation-landing-lanes.md`. | reproduced | The report committed in this same change, or the critique marked `- PENDING` |
| 2 | **The close block does not stop when its batch check fails, and the check itself fails falsely, with no way out.** `/consegna` says `git diff --quiet landed main -- $(...)` "stops the block when the batch is not on `main`". But the block is a list of zsh commands with no `&&` and no `setopt err_exit`, and zsh carries on after a failure. The next lines then run anyway: `git branch --force landed main`, `git worktree remove`, and `git branch --delete --force` of each lane. A lane that landed in the window between `git pull` and the close loses its commit. Separately, the check fails whenever `main` legitimately differs from `landed` on a file of the batch: an edit the user made after the arrival, a fix pushed during review, or a bot merge that touched the same file. When the block is chained so that it does stop, it then stays stuck for good. No step says how to close in that state, and every later landing piles onto the stale `landed`. | important | **`t3`:** arrival, then the user tweaks `f`, then ship and squash. The close block run as `zsh -c` printed `check=1` and then `landed reset anyway: 0`. `zsh -fc 'false; echo continued-after-failure'` prints `continued-after-failure`. Text: `.claude/skills/consegna/SKILL.md`, "Report", the ship and close block. | reproduced | A block written with `&&` (or `setopt err_exit`), plus a check that tolerates edits made after the arrival, with a written way out when it fails |
| 3 | **A refused fast-forward breaks the promise that a failed landing "leaves the lane as it found it".** Step 6 refused sends the lane back to step 3. If that second rebase hits a content conflict, step 3 runs `git rebase --abort; git reset HEAD~1`. The abort returns to the rebased commit, not to P, so the lane ends with its work uncommitted on the old `landed`: its base now holds other lanes' landing commits. The work is not lost, but `landing.md` ("A failed step leaves the lane as it found it") and the ADR's Risks row ("each leave the status of the lane as it was") misstate it. | important | **`t2`:** C lands, B rebases, A lands, B's `fetch . lane/B:landed` is refused (exit 1), B rebases again and conflicts, then abort and reset. Result: `B HEAD now: c5f3bd9 feat(c): c`, `B began on: c9b1676 init`, and C's file `c` is in B's tree. | reproduced | Step 3 on the second pass written as `git reset --hard P; git reset HEAD~1`, the same as step 5 |
| 4 | **The refresh in `/implementa` has no way out of a conflict it cannot resolve.** Its text is "each conflict resolved by you … A command that fails stops the run, loud". A rebase that stops on a conflict exits non-zero, so the run stops mid-rebase: the work is committed as P on a detached HEAD, and the next skill finds a rebase in progress. The landing has an abort path; the refresh does not. | important | `.claude/skills/implementa/SKILL.md`, the new bullet; `claude_docs/skills/landing.md`, "The refresh". **`t1`:** the second rebase exits 1 with `UU f`, `UU reg`. | reproduced (git behaviour); the text is verified | A line in the refresh: on a conflict it does not resolve, `git rebase --abort`, then `git reset HEAD~1`, and stop |
| 5 | **A `landed` that falls behind local `main` blocks lanes that change the coordinator, and stales every base.** Lanes open from local `main` (`skills.md`, "Lanes"), and the user pulls `main` between batches (bot merges land daily, as the recent commits show). After that pull, `landed` is still the `main` of the last close, so "it lands only when `landed` is `main`" (step 1) is false even though the batch is empty, and a lane that changes the coordinator can never land. Normal lanes rebase onto the older `landed`, so `task verify` tests a tree without the newer `main`. Separately, `git diff --name-only main landed` also lists the commits of `main` that `landed` lacks. The emptiness test should be `git rev-list main..landed` empty, with `landed` moved forward to `main` when the batch is empty. | important | `.claude/skills/consegna/SKILL.md`, "The landing", step 1; `claude_docs/skills.md:79`. | inferred | A rule elsewhere that moves `landed` forward to `main` whenever the batch is empty |
| 6 | **The pull request body would carry the command blocks.** The ship file holds "the header, the body of the pull request, and the two blocks"; the report gives "the absolute path … of the ship file, which holds both"; the ship block runs `gh pr create … --body-file <path>`. Read as written, the PR body gets the header and the ship and close commands, against "Its sections, and nothing beside them". | minor | `.claude/skills/consegna/SKILL.md`, step 8 and "Report"; `landing.md`, "The terms" | inferred | A separate body file named in the ship file |
| 7 | **A refused arrival says "write nothing more", then step 8 rewrites the ship file.** It is unclear whether step 8 runs. If it does not, the PR body lacks a lane that `landed` holds. | minor | `.claude/skills/consegna/SKILL.md`, steps 7 and 8 | verified on the text | — |
| 8 | **The new draft rule contradicts "When to write what".** That table still says, unqualified, "A decision changed: a new ADR with the line Supersedes" (`claude_docs/README.md:182`), while "The register" (`:204-207`) now lets a draft be rewritten in place. This leaves two rules for one case, the same principle-13 fault that finding 4 of the lane-ci review was opened for. | minor | `claude_docs/README.md:182` and `:204-207` | verified | Row 182 qualified with "an ADR on `main`" |
| 9 | **The conflict-marker check also scans `reports/`.** A report that quotes git conflict output at the start of a line will fail the check. The trial report that finding 1 still needs is the likeliest first case. | minor | `claude_docs/checks`, `check_conflict_markers` (no `--exclude-dir`); a planted `<<<<<<<\tx` is caught: `claude_docs/skills/landing.md:162: a conflict marker, left by a merge` | reproduced | Reports excluded, as `check_paths` already excludes them |
| 10 | **ADR 0110 says it "changes no decision of ADR 0103, so it supersedes none", but the plan (design §11, increment 2) said it would supersede the part of Q5 it changes.** It also defeats 0103's Q5 mitigation: "the coordinator compares `git status` of the main checkout … on each event" can no longer tell an arrival from a stray write until increment 3. The Context says so honestly; only the plan deviation and the defeated mitigation are left unstated. | minor | `claude_docs/decisions/0103-*.md:250`; design `2026-12-16-landing-lanes.md`, §11, increment 2, "ADR" | verified | — |

**Runner-up.** The strongest case against the change as a whole is To decide 1 (b): `/consegna` lands, and the user runs the arrival with one command when they want to see the batch. That option removes three things together:

- the only write a lane makes outside its worktree;
- the race between two lanes on `arrived`;
- every false alarm of a coordinator that still compares `git status` of the main checkout and still reads "never commit", until increment 3 ships.

It costs one command per look, not per lane. The user chose (a), so this is weighed, not proposed. The same goes for 3 (a), which keeps a revert for lanes at the full level; it was declined by the user on 2026-12-17.

**Right as it is:**
- **No signing with the user's key.** The `-c commit.gpgSign=false` rule holds through `commit`, `rebase`, `rebase --continue` after a conflict, and `commit --amend`. In `t4`, `gpgsig after landing: 0`, against `control plain amend gpgsig: 1`. The signing config lives in the repo's `.git/config` and no hooks are installed, so nothing bypasses the `-c`.
- **Register order check.** It is red on two rows swapped (`0108 comes after 0109`) and on a duplicate (`0110 comes after 0110`), and silent on the real register.
- **Conflict-marker check.** It is red on the T1b markers planted in the register, and finds no existing marker in `CLAUDE.md` or `claude_docs/`.
- **Fast-forward only.** `git fetch . lane/B:landed` is refused with `! [rejected] … (non-fast-forward)`, exit 1 (`t1`, `t2`).
- **A failed landing on its first pass restores the lane.** Step 3 abort-and-reset and step 5 `reset --hard P; reset HEAD~1` both bring the lane back.
- **Scope.** No file of the coordinator is touched: no `lead.md`, `.claude/hooks/`, `lead-coordina` or `settings.json`.
- **`CLAUDE.md`.** It stays at exactly 200 lines. The reflow of its first bullet is what makes room for the new commit rule, so it is not scope creep.
- **Unsigned commits stay on the PC.** GitHub refuses unsigned commits on every branch: `.github/settings.json` has `all-branches` with `required_signatures` on `~ALL`.
- **Finding 4 of the lane-ci review** is implemented as agreed.
- **The answers to To decide** (1 a, 2 a, 3 b) appear consistently in the ADR, `landing.md`, the checklist, `/consegna` and `skills.md`.
- **The ADR passes the shape and register checks.** Apart from finding 1, `checks` raises no fault on the skills, the shape of the ADR or the register.

### Verdicts

| # | Verdict | Evidence |
| --- | --- | --- |
| 1 | Accepted | Reproduced: `claude_docs/checks` printed the same line, exit 1. The fix is this report, which holds the trial the ADR and `claude_docs/skills/landing.md` cite and this critique; `claude_docs/checks` now exits 0. |
| 2 | Accepted | Reproduced: `zsh -f -c 'false; echo continued-after-failure'` prints `continued-after-failure`. The close block of `/consegna` and of `claude_docs/skills/landing.md` is now joined by `&&`; `main` moves by `git fetch origin main:main` while the main checkout still holds the commit of the batch, so a landing in that window is held by the first precondition; a failed check has its way out, `git diff landed main` on the files of the batch and the block run again from `git branch --force landed main` when it holds only the user's edits or the fixes of the review. Proof, T8 of the trial: the block stops at its check on an edit of the user, a landing in the window is held, the diff shows only that edit, and the block run again closes the batch. On the text before (`trial-old.sh`) the same case reset `landed` anyway, and the landing in the window landed: FAIL. |
| 3 | Accepted | Reproduced as T4b: lane n's fast-forward refused after m landed, its second rebase conflicts. Step 3 of `/consegna` now runs `git reset --hard P` after the abort, and `claude_docs/skills/landing.md` and the risk row of ADR 0110 say why. T4b green: n back as it was, compared by hash; on the text before, FAIL. |
| 4 | Accepted | Reproduced as T6b: lane o, uncommitted, conflicts with m on `landed`. The refresh of `/implementa` and `claude_docs/skills/landing.md` now abort, `git reset HEAD~1`, and stop with the work on its old base. T6b green: o as it was, no `rebase-merge` folder; with the run stopping at the conflict, as the text before said, FAIL. |
| 5 | Accepted | Reproduced in T8: a merge of a bot on `origin/main`, pulled by the user, leaves `landed` behind `main`; with only the move of the empty batch taken out (`trial-old5.sh`), lane k is held for good: "held: a lane of the coordinator lands only into an empty batch", FAIL. Step 1 of `/consegna` now moves `landed` and `arrived` to `main` when `landed` is an ancestor of `main`, by `git update-ref` with the values read before, and reads the closed batch in `git diff --name-only main...landed`, which leaves out what `main` gained. T8 green: "the empty batch moved to main", k lands with no arrival, l held. |
| 6 | Accepted | On the text: the ship file held the body and the blocks, and `--body-file` reads a file whole (`gh pr create --help`, gh 2.107.0). The body is now `batch-body.md` beside the ship file, which names it; the ship block passes `--body-file <the body>`, and the close block removes both. |
| 7 | Accepted | On the text: step 7 said "write nothing more" before step 8. It now says that step 8 still runs, so the body holds every lane of `landed`. |
| 8 | Accepted | On the text, `claude_docs/README.md` "When to write what", row "A decision changed". It now ends "a draft of a lane is rewritten in place instead, by "The register"". |
| 9a | Accepted | A report that quotes a conflict at the start of a line fails the check. "Checks" of `claude_docs/README.md` now says that a report quoting a conflict indents it: `git diff --check` flags `<<<<<<< ours` and not `  <<<<<<< ours` (rerun on 2026-12-17 in a scratch repository: rc 2 with `r/x.md:2: leftover conflict marker`, then rc 0 for the indented line). |
| 9b | Rejected | Leaving `reports/` out of the check gains nothing: step 5 of the landing runs `git diff --check HEAD~1 HEAD` on every file of the landing commit, a report included (the same scratch repository: `r/x.md:2: leftover conflict marker`, rc 2), so such a report would still stop its landing; and a marker that a merge leaves in a report is a fault to catch. Minor: not sent back. |
| 10 | Accepted | On the text: the plan of the design, increment 2, "ADR", said 0110 would supersede the part of Q5 it changes; ADR 0103 at line 250 holds the mitigation. The Context of 0110 now states the deviation and why, and that the mitigation cannot tell an arrival from a stray write until increment 3; its risk row says so, with the reply of each landing naming the files that arrived. |

No finding of gravity blocking or important was rejected, so no rebuttal was sent.

## Sources

- `monados/CLAUDE.md`, `claude_docs/principles.md`, the "Design Characteristics" of
  `README.md`, `.claude/skills/revisiona/checklist.md`, `claude_docs/README.md`,
  `claude_docs/skills.md`, `claude_docs/skills/coordinator.md`, `claude_docs/critique.md`,
  ADRs 0090 and 0103, at `30b2e4b`.
- The design `claude_docs/reports/designs/2026-12-16-landing-lanes.md`, and the review
  `claude_docs/reports/reviews/2026-12-17-lane-ci.md`, finding 4.
- git 2.53.0 and its man pages; gh 2.107.0; zsh of the PC; mise-pinned shellcheck 0.12.0
  and shfmt 3.15.0 through the root bash check.
