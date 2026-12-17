<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of durable-queue, 2026-12-17

- Skill: /implementa
- Commit of `HEAD`: `e07aa6a`, which is `landed` too, so the lane needed no refresh
  (`git merge-base --is-ancestor landed HEAD` exited 0). The lane already held,
  uncommitted, increments 1 to 5 of the self-improving skills
  (`claude_docs/reports/reviews/2026-12-17-implementation-self-improving-skills.md`).

## Agreed

- The design `claude_docs/reports/designs/2026-12-16-durable-queue.md`, copied byte for
  byte from the lane `queue` (`cmp` silent), so it lands with its implementation; no
  `design-durable-queue` review exists, so no "not ready" stops it. All three of its
  increments, since the user answered its three "To decide" (in "Open points" of
  `claude_docs/skills.md`, now done and deleted there): (1) the coordinator writes the
  root `.claude/queue`, yes; (2) one script, `.claude/hooks/lane-stop`, writes the end
  record after its checks, yes; (3) a fourth hook of `lead.md`, a `Stop` command, yes.
  The precedent report names this run "the durable queue … in later runs of the same
  lane", the whole of it.
- Finding 7 of the critique of the self-improving skills: the user chose (a) on
  2026-12-17: ADRs 0110, 0111 and 0112 stay "supersedes none", and a rule of
  `claude_docs/README.md` says that an ADR may change a line of another without
  superseding it.
- Not in this run, by the arguments: increment 3 of the landing design, `/revisiona` and
  `/consegna`.
- The level: normal, by "The level of a run" of `claude_docs/critique.md`: a change of a
  skill, of three hooks and of `claude_docs/checks`, whose failure is silent (a lane
  left unwatched, a queue lost); no one-way door, and nothing that reaches a machine.

## Points

Every point is a two-way door: text and scripts in git, which a revert takes back, and an
ignored file, `.claude/queue`, which a delete takes back. `claude_docs/` and `.claude/` are
checked by nothing in CI (ADR 0103), so no test of `task test:unit` covers them: the
tests are tables of `claude_docs/checks`. Each was proven in a scratch copy of the lane,
`git init` with every file added and committed, where one mutation at a time of the code
it covers, by `sed` or a script, turned `claude_docs/checks` red with the line named
below, and the restored copy printed nothing; the working tree prints nothing.

1. **The copy of the design.** Done: `claude_docs/reports/designs/2026-12-16-durable-queue.md`,
   byte for byte (`cmp` silent).
2. **Increment 1, the end record.** Done: `.claude/hooks/lane-stop` writes
   `$CLAUDE_JOB_DIR/tmp/turn-end.json` after its checks, by a temporary file and a
   rename, and none while `background_tasks` or `session_crons` holds work; `tasks` is
   `none`, or `unknown` when either array is missing. ADR 0113; `claude_docs/skills/learning.md`,
   `claude_docs/skills.md`, `claude_docs/README.md`. The table of eight planted inputs
   (`RECORD_CASES`), red on: the call of `write_record` removed (`on an end in a lane
   gives absent, not none`); the record moved before the checks (`on a fault of the
   checks gives block and a record none, not block`); the guard of work in flight
   removed (`on a shell running gives busy, not absent`); `unknown` made `none` (`on the
   arrays absent gives none, not unknown`); the guard of `CLAUDE_JOB_DIR` removed (`on no
   job folder gives status 70`).
3. **Increment 2, the queue and the watch.** Done but for one part. The four lines, the
   view, the board command and the watch, each pinned whole in `.claude/hooks/lead-allowlist`,
   the watch only with `run_in_background`, `--print-watch`; `Monitor` out of the `tools`
   of `lead.md`; `/lead-coordina` rewritten (sources, cap, the ledger, the start with
   its view and catch-up, the order of every dispatch, the watch and its order, questions
   in the reply while work runs); `/.claude/queue` in the root `.gitignore`;
   `claude_docs/skills/coordinator.md`, "The queue and the watch"; ADR 0114. Red on: the
   watch allowed in the foreground; `claude agents --json --all` allowed alone; `>` for
   `>>`; a skill that does not exist in a `queue` line; `seen` that keeps every line
   (`its view of the queue prints, on the planted ledger, …`); a view that exits 0 on a
   missing file; the fallback to the background removed from the check of the fences
   (`its command board() { … gives deny`); `{} ';'` back to `{} +` (`its board command
   gives, on two records with no final newline and one cut short, status 0 and:
   aaaa1111 2026-12-17T09:00:00Z null null | …`); the watch without `|| exit 1` (`its
   watch ends with status 124 when the board fails first`, and `status 0 … later`).
   Not done, stopped: the cases of the start and of a full board in the test of the
   routes, `claude_docs/evals/lead-coordina/`. That test runs `lead` under `-p`, which
   waits for a background command until it ends or for 10 minutes (`headless.md`,
   "Background tasks at exit"), so every case would wait on the watch; how it runs the
   watch is a design, for `/progetta`. Its `START_COMMANDS` and its `Monitor` are left as
   they are, an open point of `claude_docs/skills/coordinator.md`, and finding 5 below.
4. **Increment 3, the guard.** Done: `.claude/hooks/lead-watch-guard`, the first `Stop`
   hook of `lead.md`, before its prompt; `HOOKS_SHAPE` of the four hooks; the watch held
   within 1000 characters; ADR 0115; `CLAUDE.md` and `claude_docs/critique.md` name the
   four hooks. The table of eleven planted boards, records and inputs (`GUARD_CASES`),
   red on: the pass on `stop_hook_active` removed (`on a second stop gives block, not
   pass`); a record of any session taken as its own (`on a lane working with the record
   of another session gives pass, not block`); `blocked` ignored; a failed board that
   passes (`on the board failing gives pass, not block`); the watch taken as always
   running (`on a lane working with no record gives pass, not block`); the record read
   from `$HOME` alone (`on a lane working with its record under CLAUDE_CONFIG_DIR gives
   block, not pass`); the hook dropped from `lead.md` (`its hooks differ from the four of
   ADRs 0103 and 0115`); a watch of 1107 characters (`its watch holds 1107 characters,
   over the 1000 …`).
5. **Finding 7 of the self-improving skills.** Done, as the user chose on 2026-12-17: a
   row of "When to write what" of `claude_docs/README.md` for one line of a decision
   changed; ADRs 0111 and 0112 say the user kept "supersedes none"; its open point in
   `claude_docs/skills/learning.md` deleted. Text: `claude_docs/checks` checks its shape.

Departures from the design, each in its doc: the board projects `cwd`, which the start
reads for a second coordinator, and `started`, for a restart (finding 9); it reads each
record with its own `jq` (finding 3) and under `CLAUDE_CONFIG_DIR` (finding 10); the
function of the watch is `board`, not `p`, and the watch ends with 1 on a failed board
(finding 2); `tasks` is `unknown` when either array is missing; a session `done` with no
`ended` makes the coordinator ask.

## Surface

None on a host: nothing reaches a machine of monados. On the PC of the user: the file
`.claude/queue` of the root, ignored by git, written only by the coordinator through
four commands pinned whole, whose text expands nothing (need: the queue outlives the
session; threat: a line that runs as shell or breaks the view; test: the table of the
allowlist); one call of `claude agents --json --all` and one of the allowlist at the end
of each turn of the coordinator, by the guard (need: no lane left unwatched; threat: a
loop or a false block; test: its table); one small file per turn of a lane, in its own
job folder (need: an exact end; threat: an end read during a pause; test: the table of
the record).

## Rollout

None: no `switch` and no `boot`. After the merge, the user opens `claude` in `monados/`
of the main checkout: its start says "no queue file: empty, or lost" until the first
line, then lists the open items; a dispatch writes a `queue` and a `start` line before
it runs, and the watch runs in `/tasks` while a lane runs. The signals to go back: a
turn of the coordinator sent back by the guard while the watch runs, a watch that ends
at once again and again, or a lane `done` with no `ended` on the board.

## Tasks

- `task check` from `monados/`: green ("all checks passed!"). `task check` from the root:
  green, with the strict shellcheck and shfmt of the repo, after fixing what they found:
  `main` of the guard never returned, so shellcheck took `on_error` for never invoked
  (SC2329), a function in an `||` condition (SC2310, twice in the checks, once in the
  guard), and a process substitution without the directive of the repo (SC2312). Both
  ran last, after every fix of the critique.
- `task test:unit` from `monados/`: 95 of 95, last too.
- `claude_docs/checks` and `--changed`: nothing, once this report is in place.
- What only CI can show: nothing of this change, since CI checks neither `claude_docs/`
  nor `.claude/` (ADR 0103); the root linters run there too, on the three scripts.

## Verified

- Verified: the tables above, each case red on its mutation and green restored; the
  board, the view and the watch run under `bash` and `zsh` on a scratch home and a shim
  of `claude`: the watch ends with 1 at once on a failed board, and with 0 about 3 s
  after a record planted at 3 s with a sleep of 1 s; the board reads records under a
  scratch `CLAUDE_CONFIG_DIR`; the guard blocks on an object, a string or a board that
  is no JSON. The facts of Claude Code, in the docs of 2.1.351 named in "Sources".
- Not verified, for the first real coordinator after the merge, by the user: that the
  hooks of `lead.md` and `lane.md` load in a trusted folder; that a lane's end reaches
  the coordinator within 30 s; that the watch survives `/bg`, and for how long, since
  the docs do not say whether `/bg` makes a session "unattended"; that the lines of the
  queue and the board ask no permission in the mode the user runs `claude` in. Not
  tested: two coordinators appending at once.
- Left to the user: finding 5, the test of the routes.

## Way back

`git revert` of the commit of the batch, or, before it ships, `git restore` and a
delete of the new files of this lane; `.claude/queue` deleted by hand. The guard alone:
its lines out of `lead.md`, its script and its table, by a new decision on ADR 0115.

## Independent critique

- Level: normal, because the change touches a skill, three hooks and
  `claude_docs/checks`, whose failure is silent, with no one-way door and nothing that
  reaches a machine ("The level of a run" of `claude_docs/critique.md`).
- Critic: `.claude/agents/critic.md`.
- Count: 10 findings: 9 accepted, 0 rejected, 1 to decide; 0 withdrawn after the
  rebuttal; 0 settled later by the user for the critic. Cost: 150,348 tokens, 8 minutes.

### Brief

```text
Find what is wrong in this change of monados. Each finding with evidence anyone can rerun.

## The work

The implementation of the durable queue of the coordinator of monados (all three increments of its design), plus one rule asked by the user. The whole diff of this change, docs and ADRs included, written before you run:

- Patch: /home/andreaaazo/.claude/jobs/2665cb62/tmp/critic/diff.patch (19 files, 1820 lines; `a/before/...` is the tree before this change, `b/after/...` the tree after).
- The two trees, whole, to read and rerun: /home/andreaaazo/.claude/jobs/2665cb62/tmp/before/ and /home/andreaaazo/.claude/jobs/2665cb62/tmp/after/ (root of the monorepo; monados is in `monados/`). The live worktree is /home/andreaaazo/Dev/monad/.claude/worktrees/self-improve (same content as `after/`): read it if you like, never write there.
- The tree `before/` already holds, uncommitted on top of commit e07aa6a, an earlier change of the same lane (the self-improving skills: `.claude/hooks/lane-stop`, the Stop hook of `lane.md`, ADRs 0110-0112, already critiqued). Attack only what this patch changes; the earlier change is context.
- Not in the patch: `monados/claude_docs/reports/designs/2026-12-16-durable-queue.md`, copied byte for byte from another lane; it is what was agreed, not the work.

## What was agreed

- The design `monados/claude_docs/reports/designs/2026-12-16-durable-queue.md` (in `after/`), its three increments: (1) the end record written by the Stop hook of a lane, (2) the ledger `.claude/queue` with four pinned commands, its view, the board command that joins the board with the records, the background watch that replaces the Monitor, questions asked in the reply while work runs, catch-up at start; (3) a fourth hook of `lead.md`, a Stop command, that blocks once when a session of a lane needs the watch and none runs.
- The user's answers to its "To decide": (1) the coordinator writes `.claude/queue`: yes; (2) one script, the Stop hook of `lane.md` (`.claude/hooks/lane-stop`) also writes the end record, after its checks: yes; (3) a fourth guard hook in `lead.md`: yes.
- The user chose, on 2026-12-17, about finding 7 of `monados/claude_docs/reports/reviews/2026-12-17-implementation-self-improving-skills.md`: ADRs 0110, 0111 and 0112 stay "supersedes none", and a rule in `monados/claude_docs/README.md` says an ADR may change a line of another without superseding it.
- New ADRs numbered 0113 and on. Only `task check` and `task test:unit` may run on the PC.

## The bar

Judge it by, one by one (paths under `after/monados/` unless said):
- `CLAUDE.md`, `claude_docs/principles.md` (whole), the "Design Characteristics" of `README.md`.
- `.claude/skills/revisiona/checklist.md`, with its "Scale of gravity".
- `claude_docs/README.md` (the rules of claude_docs, ADRs, the bar of an ADR, "An argued choice"), `claude_docs/templates/adr.md`.
- The ADRs in force of the area `claude_docs`: list them with `claude_docs/checks --decisions .claude claude_docs` run from `after/monados/`; read at least 0103, 0110, 0111, 0112, 0113, 0114, 0115.
- The docs of Claude Code 2.1.351 (the installed version; `claude --version`), fetched on 2026-12-17, in /home/andreaaazo/.claude/jobs/2665cb62/tmp/docs/: hooks.md, env-vars.md, agent-view.md, tools-reference.md, cross-session-messaging.md, headless.md. Use these, not memory.

## Fidelity of the docs

For each path the change touched, read its doc first (`claude_docs/skills/coordinator.md` for `lead`, its hooks and `.claude/settings.json`; `claude_docs/skills/learning.md` and `claude_docs/skills.md` for `lane-stop` and `lane.md`; `claude_docs/README.md` for `claude_docs/checks`), write what the doc says the change does, then find where the code does otherwise. A doc that misleads the next session is a finding.

## Rules

- No WebFetch. No long test: never `task test`, `task test:slice`, `task test:host`, `task test:iso`, `task iso:build`, `task bench`, an image or a VM. `claude_docs/checks` (about 10 s) and the hooks themselves you may run.
- Write nothing in the working tree /home/andreaaazo/Dev/monad/.claude/worktrees/self-improve, nor in `before/` or `after/`: make your own copies for trials under /home/andreaaazo/.claude/jobs/2665cb62/tmp/critic/ (e.g. `cp -a` a tree there; `claude_docs/checks` reads git, so `git init`, `git add -A` and commit in your copy, with `-c commit.gpgSign=false`).
- Never write a `turn-end.json`, nor anything else, under the real `~/.claude/jobs/` of any session: trials of the hooks use a scratch HOME and a scratch CLAUDE_JOB_DIR. Never append to the real `/home/andreaaazo/Dev/monad/.claude/queue` or any `.claude/queue` outside your scratch.
- No sudo; do not delete Docker volumes; do not touch the git stash.
- The user's shell is zsh: run multi-line shell with `bash -c`.

Return your findings ranked by gravity, each with: where (file:line in `after/`), what is wrong, the evidence (a command or a quote anyone can rerun), and its gravity by the scale of the checklist.
```

### Reply

- First line: I was given the patch (19 files), the `before/` and `after/` trees, the agreed design and the user's answers, the bar (CLAUDE.md, principles, the checklist with its scale, `claude_docs/README.md`, the ADRs), and the Claude Code 2.1.351 docs. I was not given the author's verdict, and none was suggested. I attacked only what this patch changes. All trials ran in scratch folders under `/home/andreaaazo/.claude/jobs/2665cb62/tmp/critic/` (`run/`, `guard.*`, `board.*`, `watch.*`). I wrote nothing to the worktree, `before/`, `after/`, the real `~/.claude/jobs` or any real `.claude/queue`.
- Tools: Read, Bash, WebSearch (not used), Yield (not used), SubagentHandback.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **The agreed rule "ask in the reply while work runs" is only half done.** `/lead-coordina` "A request", step 2, still says to ask an unclear request with `AskUserQuestion`, whatever is running. ADR 0114 (Decided by: user) says: "While a session of the coordinator runs or an item could start, it asks in its reply, not in an open dialog." Only "A result" (SKILL.md:294-298) was changed. In practice, a new unclear request that arrives while lanes run opens a dialog. The watch's notice then waits behind it: this is cause 2 of the design, the 8.5-hour wait. | blocking (by the scale it breaks a decision of the user; the fix is one clause) | `after/monados/.claude/skills/lead-coordina/SKILL.md:230` "When the request is unclear, ask the user with `AskUserQuestion`", against ADR 0114, "Decision", and SKILL.md:294-298 | verified | a rule elsewhere in SKILL.md or `lead.md` that sends step 2 to the reply while a session runs (`grep -n AskUserQuestion` shows none) |
| 2 | **The watch exits 0 at once when the board fails, so its exit cannot tell a failure from a change.** If `base=$(board)` fails, the loop ends on its first test with status 0. The skill's order is "When the watch ends … launch it again" first (SKILL.md:260), with no case for a failure. If `claude agents` keeps failing (the supervisor is down, or an update changes the output), each relaunch ends at once and its notice starts a new coordinator turn. That is a loop of paid turns (the main model plus the Sonnet Stop prompt). The guard does not stop it: it blocks once and only says "say so to the user". The doc even records the immediate end ("at once with no `claude` in PATH") as if it were a feature. | important | Reproduced, run from the critic folder: a `claude` shim that prints to stderr and exits 1, then `env HOME=… PATH=shim:$PATH timeout 100 bash -c "$(lead-allowlist --print-watch)"` gives `exit 0 after 0 s` under both bash and zsh, with "jq: error … Cannot iterate over null". Code: `after/monados/.claude/hooks/lead-allowlist:66`, SKILL.md:168 and :260, `claude_docs/skills/coordinator.md:208-209`. The loop of turns is inferred from the skill's rule. | reproduced (the exit); inferred (the loop) | a watch that exits non-zero on a failed board, plus a skill rule not to relaunch then; or a trial where a coordinator with a failing board stops after one turn |
| 3 | **The board command does not read each record on its own.** `find … -exec jq --raw-input 'fromjson? \| objects' {} +` runs one jq over all the files, and `--raw-input` joins lines across file boundaries. A `turn-end.json` with no final newline (a stray file, a truncated write) swallows the next session's valid record. That lane's `ended` then reads `null`, so the coordinator never sees the end. The doc states the opposite. | important (a doc out of line, and an end that can be missed silently; unlikely, since `lane-stop` always ends its records with a newline) | Reproduced in `critic/board.*`: a stray `{"note":"stray"` with no newline in job `aaaa1111` and a valid record for `S2` in `bbbb2222`. The board gave `"id":"bbbb2222",…,"ended":null,"tasks":null`. Doc: `after/monados/claude_docs/skills/coordinator.md:210` "parses each record alone (`fromjson? \| objects`), so a stray file skips". | reproduced | the same planted pair giving `ended` for `bbbb2222` (it would with `--slurp` and one jq per file, `-exec … {} \;`) |
| 4 | **The board covers every session on the machine, so the watch wakes on changes that have nothing to do with the lanes.** `claude agents --json --all` lists "every live session" across "all your projects", interactive sessions included. The board keeps `name`, `cwd` and `waitingFor`, and `waitingFor` is set on any session, the coordinator's own included, whenever a permission prompt or dialog is open. Any session of the user opening, closing, or opening a prompt ends the watch and costs a coordinator turn. This works against driver 5 of ADR 0114, "no tokens while nothing changes". It also means one extra turn after each `/bg`, since the coordinator's own entry gains `id` and `state`. | important (works, but spends turns; no other project appears on the PC today) | `docs/agent-view.md:107` ("across all your projects"), :796 ("every live session"), :802-807 (`waitingFor` "When `status` is `waiting`", `status` "While the process is alive"). The live board today has 43 entries, all in monad, all background (`claude agents --json --all \| jq …`, projected). | inferred | a trial in which an interactive session in another folder opens a permission prompt and the watch keeps running; or a board scoped with `--cwd <root of the repo>` plus a filter on `kind == "background"` |
| 5 | **The test of the coordinator's routes cannot run validly after this change.** Its `START_COMMANDS` name `claude agents --json --all`, which the allowlist now denies. `hooks_of` reads three hooks and drops the guard, and under `-p` a background watch keeps the run open for up to 10 minutes. The doc says so in "Open points", but no check fails, so the coordinator ships with its only behavioural test known to be broken. | important (by the scale: a test missing at the level that would catch it; disclosed) | `after/monados/claude_docs/evals/lead-coordina/run:43-49` (also `EVAL_DROPPED_TOOLS` still lists `Monitor`) and :274-365, `claude_docs/skills/coordinator.md:261-266`; the test now in the allowlist table: `'deny Bash claude agents --json --all'` | verified | the eval updated in the same change, or a check that fails while its start commands are denied |
| 6 | **The guard and the skill disagree on when the watch is needed.** The guard asks for it whenever any session under any `.claude/worktrees/*/monados` is `blocked`, or `working` with no record. That includes lanes the user started by hand with `--bg`, which `skills.md` allows. The skill says "Stop it with `TaskStop` when no session of yours runs". With a user-started lane running, each turn that follows the skill and stops the watch is sent back once to relaunch it. | minor (one extra continuation a turn, and loud) | `after/monados/.claude/hooks/lead-watch-guard:35`, :169; SKILL.md:259 | inferred | the guard limited to sessions whose name the coordinator gave, or the skill rule widened to every lane session |
| 7 | **The docs left behind by this change are out of line.** (a) `checks --help` still says "the three hooks of the coordinator" and does not name the tables of the guard, the record or the view, while README says its `--help` lists what it checks. (b) The "Escapes" row of `/lead-coordina` in `skills.md` says its bar "waits for the design of the queue ('Open points' of coordinator.md)". That open point was removed by this patch, which implements the design. (c) coordinator.md:124 reads "a failure before it reads the guard would block every stop": that is garbled, and means before it reads `stop_hook_active`. | important by the scale (docs out of line); minor in effect | `after/monados/claude_docs/checks:315`; `run claude_docs/checks --help \| sed -n 8p`; `after/monados/claude_docs/skills.md:276`; `after/monados/claude_docs/skills/coordinator.md:124` | verified | — |
| 8 | **"Moved with `/bg`, it keeps its watch" ignores the time limit.** `tools-reference.md` limits background commands to 30 minutes (2 hours at most) in "a session that runs unattended", and `/status` calls a detached background job "background job · unattended". Nothing shows whether that limit applies after `/bg`. If it does, the watch is stopped every 30 minutes and costs a turn to relaunch. coordinator.md:217 states "no time limit" without that condition, and the open point covers only that the watch survives `/bg`. | minor | `docs/tools-reference.md:208`, :214; `docs/agent-view.md:830`; `after/monados/claude_docs/skills/coordinator.md:217`, :226 | inferred | `/tasks` in a detached `/bg` coordinator showing the watch still running after 31 minutes |
| 9 | **Crash safety relies on names that `--all` reuses.** "An item started with no session of its name on the board goes to the user" (SKILL.md:200). The board keeps old completed sessions, so a second `/progetta` in the same lane after a crash between `start` and dispatch finds the earlier `sample-progetta` and looks dispatched. Separately, the view prints the last `seen` of every session ever handled, so its output grows with every session, against the "grows without end" mitigation of ADR 0114. | minor | SKILL.md:200, :241; the view's `seen` branch in `lead-allowlist` (`VIEW_COMMAND`); the live board already lists 43 sessions | inferred | a `start` line keyed to the session id, or the board filtered by `startedAt` after the `start` time |
| 10 | **Two smaller, untested points.** (a) The records are read under `$HOME/.claude/jobs` (the board and `ended()`), while the hook writes under `$CLAUDE_JOB_DIR`. With `CLAUDE_CONFIG_DIR` set, the two differ, and every lane reads as unended. (b) Each event now needs three or more appends that contain `$(…)`, plus a board with `$HOME` and `find -exec`. No trial shows whether a real coordinator in default mode is prompted for these. A prompt is an open dialog in the coordinator, the cause the design removes. | minor | `docs/agent-view.md:864`; `lead-watch-guard` `ended()`; SKILL.md:168 and :177-180 | inferred | the first real coordinator after the merge running the four lines with no prompt; a guard and board that read `$CLAUDE_CONFIG_DIR` |

- Runner-up: for the wake-up, a scheduled task of the session (`CronCreate`), which ADR 0114 rejects on "quiet". It carries over `/bg`, comes back on `--resume`, and has no "launch it again" step. That removes the fourth hook (ADR 0115), the hot loop of finding 2, the time limit of finding 8, and the self-wakes of finding 4. The board would be read once per firing, and only when something changed would the coordinator do more than compare. Its cost is a short turn per firing, every 5 to 10 minutes, against no turn while nothing changes. Findings 2 and 4 show the watch also spends turns on things that are not real changes, so that cost gap is smaller than the ADR assumes. It still loses on latency: up to its period, against 30 s.
- Right as it is:
  - `claude_docs/checks` passes on a committed scratch copy of `after/` (status 0, about 7.6 s).
  - The allowlist denies backticks, backslashes, a `"`-escape with `; id ;`, a leading-zero item and an empty lane after `merge:`. It allows braces and globs, which are literal inside double quotes. Reproduced.
  - The guard blocks, rather than passing, on an object, string, null or non-JSON board, or an array of strings (`wait "$!"` holds). Reproduced; it also prints a spurious "error: line 129" on stderr.
  - The watch is 503 characters, under the 1000-character cap on `command` (`hooks.md:3006`).
  - T1 of the design (`/home/andreaaazo/.claude/jobs/d82a3fc7/tmp/trial/stop.log`) shows `command` is the exact text, the job folder name is the first 8 characters of the session UUID, and the arrays go from full to empty.
  - The record is written after the checks, in the same script. Writing to a temporary file and renaming it means no reader sees half a record, and none is written in the main checkout or without `CLAUDE_JOB_DIR`. The table has 8 cases, the guard's has 10, matching the ADRs.
  - `run_in_background` is a documented field of the Bash input (`hooks.md:819`, :1957), so allowing the watch only in the background holds.
  - The README rule for one changed line, and the 0111 and 0112 lines, match the user's choice of 2026-12-17. The register has 0113-0115.
  - No `Monitor` is left in `lead.md`, the skill or the hooks.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted | The design asks in the reply for every question while work runs (its "Decision" and the chosen row of choice 4), and step 2 of "A request" asked with `AskUserQuestion` alone. Step 2 now asks where "A result" says: in the reply while a session of a lane runs or an open item could start, with `AskUserQuestion` otherwise; `grep -n AskUserQuestion` of the skill shows no other place. | held: `.claude/skills/implementa/SKILL.md` |
| 2 | Accepted | Rerun: a `claude` that exits 1 gave `exit 0 after 0 s`. The watch now reads `while now=$(board) \|\| exit 1; …`, and ends with 1 on a board that fails at once or later, under `bash` and `zsh`; `/lead-coordina` reads the board after any status but 0 and launches nothing while it fails, which the guard then reports once. Its table in `claude_docs/checks`, red without the fix: `its watch ends with status 124 when the board fails first`, `status 0 … later`. | check: the watch on a board that fails at once or later |
| 3 | Accepted | Rerun: a record with no final newline gave `"ended":null` for the next one. The board runs one `jq` per record (`{} ';'`); its table, two records with no final newline and one cut short, is red with `{} +` (`aaaa1111 2026-12-17T09:00:00Z null null \| …`) and green with the fix. | check: the board command on records with no final newline |
| 4 | Accepted | `agent-view.md`, "List sessions as JSON": "every live session", and "across all your projects". The `Monitor` it replaces read the same board, so the cost is not new; the skill now says "no tokens while the board stays the same", and `claude_docs/skills/coordinator.md` and a risk of ADR 0114 say what ends the watch. A board of this repo alone waits, in "Open points", for a measure of those turns: the 43 sessions of the board were all of this repo on 2026-12-17. | work: the board holds every session of the PC, other projects included |
| 5 | To decide | Evidence cannot settle it: the test runs `lead` under `-p`, where the watch holds the run for up to 10 minutes (`headless.md`), so a valid run needs a choice of design, not a fix. Recommended: `/progetta` of how the test of the routes runs with the watch, in this lane before `/revisiona`, since it is the one test of how the coordinator behaves and the pull request would ship it known broken; otherwise ship with the open point of `claude_docs/skills/coordinator.md` and design it after. | |
| 6 | Accepted | `/lead-coordina` keeps the watch while a session of a lane runs, "yours or one the user started", stops it when none runs, and catches up and asks on the same condition, as the guard reads the board. | |
| 7 | Accepted | (a) `claude_docs/checks --help` names the four hooks and the tables of the guard, the board, the watch, the view and the record; (b) the row of "Escapes" says its bar got the end record, the queue and the watch (ADRs 0113 to 0115); (c) "a failure before it reads `stop_hook_active`". | held: `.claude/skills/implementa/SKILL.md` |
| 8 | Accepted | `tools-reference.md`, "Time limit for background commands", and `agent-view.md`, `/status`: the docs do not say whether `/bg` makes a session unattended. `claude_docs/skills/coordinator.md` quotes both conditions; a watch so stopped ends with a status but 0, and the rule of finding 2 launches it again once the board answers; the open point of the first real coordinator asks how long the watch lives after `/bg`; a risk of ADR 0114. | |
| 9 | Accepted | The board projects `started`, `startedAt` as an ISO time in UTC, and the start sends to the user only an item with no session of its name started after its `start` line; the table of the board checks `started` (`2026-12-17T09:00:00Z`). The growth of the view, a line per session handled, is said in `claude_docs/skills/coordinator.md` and in ADR 0114. | |
| 10 | Accepted | (a) `agent-view.md`, "Where state is stored": with `CLAUDE_CONFIG_DIR` set, "the supervisor uses that directory instead of `~/.claude`". The board and the guard read `${CLAUDE_CONFIG_DIR:-$HOME/.claude}/jobs`; a case of the table of the guard, red when it reads `$HOME` alone; the board read a scratch `CLAUDE_CONFIG_DIR` in a trial. (b) The open point of the first real coordinator asks whether the lines of the queue and the board prompt in the mode the user runs `claude` in. | |

### Rebuttal

None: no finding was rejected.

## Sources

- The design: `claude_docs/reports/designs/2026-12-16-durable-queue.md`, its three
  increments, its T1 trial log, and its "To decide", answered in "Open points" of
  `claude_docs/skills.md` before this run.
- The documentation of Claude Code 2.1.351 (`claude --version`), read with `curl` from
  `code.claude.com/docs/en/` on 2026-12-17: `hooks.md` ("Stop input", "PreToolUse
  input", "Exit code output", "Run hooks in parallel", the cap of eight continuations),
  `env-vars.md` (`CLAUDE_JOB_DIR`), `agent-view.md` ("List sessions as JSON", "What
  carries over when you background", "Where state is stored", `/status`),
  `tools-reference.md` ("Time limit for background commands", "AskUserQuestion tool
  behavior"), `cross-session-messaging.md`, `headless.md` ("Background tasks at exit").
- GNU Bash 5.3.9 (`patsub_replacement`: an `&` in the replacement of `${var//pat/repl}`
  stands for the match unless quoted), jq 1.8.2, GNU Awk 5.3.2, zsh of the PC, ShellCheck
  0.12.0 pinned by `tools/checks`, on 2026-12-17.
- The report of the self-improving skills,
  `claude_docs/reports/reviews/2026-12-17-implementation-self-improving-skills.md`, its
  finding 7 and the choice of the user.
- ADRs 0103, 0110, 0111 and 0112; `claude_docs/principles.md`;
  `.claude/skills/revisiona/checklist.md`; `claude_docs/critique.md`;
  `claude_docs/README.md`; `claude_docs/templates/adr.md`.
