<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of durable-queue, 2026-12-16

Read at `HEAD` e81ae006236b85866d7be0521a4bfe57c9af0b15 of the lane `queue`. Also read,
never written: the uncommitted lane `skills` (`.claude/worktrees/skills`), which holds
the new coordinator, and the lane `self-improve` (`.claude/worktrees/self-improve`). The
implementation waits for the first batch (e81ae00, `ci` and `skills`) to merge.

Terms, defined once:

- **coordinator**: the agent `lead`, the main session that `claude` opens in `monados/`.
- **lane, session, step**: a lane is a worktree under the root `.claude/worktrees/`; a
  step is one skill run in a lane, as one background session.
- **board**: the output of `claude agents --json --all`, one row per session.
- **turn**: what a session does from one input to its final reply; its **end** is the
  hook event `Stop`.
- **queue item**: a step that waits to start. A **pending answer**: an answer of the
  user that a later step must apply.
- **ledger**: a file of lines that is only appended to; the state is computed from the
  lines, never edited in place.
- **end record**: a small JSON file that a lane session writes at the end of a turn
  with nothing left in flight.
- **watch**: the command of the coordinator that waits for the board to change.

Times are CET (UTC+1), as the user gave them; the transcripts hold UTC.

## Summary

- The queue and the pending answers move out of the conversation of the coordinator into
  a ledger, the root `.claude/queue`, ignored by git, written only by four commands that
  its allowlist pins. A lane marks the real end of each turn with an end record that its
  `Stop` hook writes only when nothing of its own is in flight. The watch of the
  coordinator becomes a background command that ends at the first change of the board or
  of a record, so an idle coordinator wakes within 30 s and starts the next step; unlike
  a `Monitor`, it survives `/bg` and a restart. While work is in flight, the coordinator
  asks in its reply rather than in an open dialog; while it is closed, nothing advances
  and nothing is lost: its start catches up.
- Where it goes: `.claude/agents/lane.md` and one hook script of the lanes;
  `.claude/hooks/lead-allowlist`, `.claude/skills/lead-coordina/SKILL.md`,
  `.claude/agents/lead.md`, and, if the user agrees, a fourth hook of `lead.md`;
  `claude_docs/checks`, `claude_docs/skills.md`, `claude_docs/skills/coordinator.md`; one
  line of the root `.gitignore`. No slice, no host, no core, nothing that a machine, the
  ISO or CI runs.
- Level: normal, because the run changes a skill, two hooks and `claude_docs/checks`,
  whose failure is silent ("The level of a run" of `claude_docs/critique.md`), with no
  one-way door and nothing a machine, the ISO or the pipeline runs.

## Goals

### The problem

In the words of the user, on 2026-12-16: "per la coda dove sta la coda? è scritta da
qualche parte? e se ti scade la sessione viene persa la coda. inoltre come fai a
chiamarla? non puoi perché sei fermo. Anche questo da correggere non va bene come cosa."
And later, when a finished lane waited for the user to ask: "perché non l'hai fatto
prima? avevi bisogno del mio prompt per farlo? sennò rimaneva tutto così no?"

### Where each expectation holds

| The expectation | Holds? | Evidence |
| --- | --- | --- |
| The queue is written nowhere | yes | `/lead-coordina` of the lane `skills`, "Role and bar": "A fourth request waits in a queue that you show the user", and no command of "The commands" writes it; the answers that wait for a later lane reached `claude_docs/skills.md` only because a session of the lane `skills` wrote them into its Open points (`git diff HEAD` of that lane). Verified |
| When the session ends, the queue is lost | yes | a session started by `claude` "is tied to that terminal and ends when it closes" (`agent-view.md`:828), and the next `claude` in `monados/` opens a new conversation of `lead` (the setting `agent`, ADR 0099), which starts empty. Verified on the docs; a resume keeps the conversation only as its compaction keeps it |
| The coordinator cannot call the next step because it is idle | no, as stated | an idle session starts a turn on a line of its `Monitor`, on the notice that a watch ended, and on a message ("When the receiving session is idle, Claude Code starts a new turn with the message", `cross-session-messaging.md`:67); the transcript of the coordinator (job `7b960215`) shows its task notifications starting turns, as at 19:18:48. Verified. Three other causes stopped it on 2026-12-16, below |
| Without the prompt of the user, everything would have stayed as it was | yes, for the first two causes | the board kept `working` and nothing scheduled would change it; inferred from the timeline of `0382f7dd`, whose last entry is `working` |

The three causes, each verified in the transcripts of 2026-12-16:

1. **A false signal.** The session `0382f7dd` (lane `ci`, `/revisiona`) wrote its final
   reply, `stop_reason` `end_turn`, at 19:10:52, and its turn closed at 19:10:54
   (`turn_duration`); every task notification it had queued was consumed by 19:06:33,
   so nothing was in flight. Its timeline (`~/.claude/jobs/0382f7dd/timeline.jsonl`)
   ends on `working`, with the detail "ora /implementa 1–11, con il 5 prima". The watch
   of the coordinator saw `working` at 19:18:58 and at 19:28:30, printed no change, and
   the coordinator moved only at 19:28:59, after the message of the user. The request
   says the reply came at 19:21; that time is from the coordinator's own reply of
   19:31:29 ("Alle 19:21 ci-revisiona aveva scritto la sua risposta finale"), which the
   transcript of the lane does not match, and `claude_docs/skills/coordinator.md` of the
   lane `skills` repeats it. The wait was 18 minutes, not 7.
2. **An open question.** At 09:58:39 the coordinator asked with `AskUserQuestion`. The
   notice that `ci-implementa` was idle, at 10:11:12, and the expiry of its `Monitor`, at
   10:26:53, were queued (`queue-operation` `enqueue`) and started no turn until the
   session was interrupted at 18:35:05: "Questions stay open until you answer them"
   (`tools-reference.md`:147). In that span `ci-implementa` stopped at the usage limit.
3. **A closed session.** A coordinator whose terminal closed has no process: no line,
   notice or message reaches it (`agent-view.md`:828).

The request also says that the notice of an idle session came three times for a session
that only waited for its background runs (the row of "Escapes" of the lane `skills`):
the notice comes when a session "finished a turn with nothing queued"
(`cross-session-messaging.md`:90), which a pause on background work is. Not reproduced
in this run; consistent with the docs.

### Goals, and how to tell each is met

| # | Goal | Met when |
| --- | --- | --- |
| G1 | No queue item and no pending answer lives only in a conversation, and neither does which ends were handled | each is a line of the ledger before the reply that names it, and a new coordinator lists the same open items and the same handled ends at its start: the table of the allowlist in `claude_docs/checks` allows the commands that write and read the ledger and denies their variants; the table of the view proves the open items and the handled ends on planted ledgers. That the coordinator writes the line before its reply is held by words: a hope, until the test of the routes covers it |
| G2 | The end of a turn of a lane is signalled exactly: one record per turn that ends with nothing in flight, none while the lane waits for its own work | the table of the hook of the lanes in `claude_docs/checks`, on planted inputs; trial T1, rerun on the Claude Code of the day. Its limit: `Stop` does not run on an interrupt or an API error (`hooks.md`:2979 to :2981), so no record is written then, and the board's `blocked` ("an error only you can clear") or `failed` (`agent-view.md`:815 to :817) is the signal, as today |
| G3 | While the coordinator runs, the next step starts without the user: within one period of the watch (30 s) after an end record, unless a decision of the user is needed; and no question of the coordinator stops the events | the trial in a real coordinator, by the user, at the rollout of increment 2; on the facts of 2026-12-16 the record of `0382f7dd` would have been written at 19:10:54 and seen by 19:11:24 (inferred, a replay) |
| G4 | While the coordinator is closed nothing is lost, and its next start catches up | the start reads the view of the ledger and the end records of its sessions: two cases of the test of the routes, run only when the user asks; the user knows how to step away without closing it |

No question was asked: the request names the problem and leaves the design open, and the
three choices it leaves to the user are in "To decide", since a run started by the
coordinator leaves them there (`claude_docs/skills.md`, "To decide").

## Non-goals

- **An always-on runner that advances while the coordinator is closed.** A cloud
  scheduled task starts from a fresh clone (`routines.md`:117), with no nix or mise and
  no local lanes; a Desktop task needs the app open, runs at most once an hour and
  "starts a fresh session" (`desktop-scheduled-tasks.md`:132, :138), which in `monados/`
  would be a second coordinator; a timer on the PC is a helper outside the repo,
  rejected by the design of self-improving skills (its choice 6); `/loop` lives in one
  session (ADR 0100). Choice 5 weighs them again.
- **Advancing past a merge or a decision of the user.** The user commits, pushes and
  merges, and answers "To decide" (`monados/CLAUDE.md`); an item that waits for either
  waits for the user's word, as today.
- **The landing of a lane** (`/consegna`, the design of landing lanes) and **the checks
  at the end of a turn** (the design of self-improving skills): this design shares the
  hook of the second, and changes neither.
- **The `state` of the board.** It is Claude Code's; the design stops depending on it
  for the end of a turn and keeps it for `blocked` and `failed`.
- **Work past the usage limit**: no session runs; the ledger and the records keep the
  state until it resets.
- **Another machine.** The lanes, the ledger and the records live on the PC.

## Choices

The drivers come from the principles and the design characteristics; their order is
their weight. A choice of the user is a constraint, not a driver: "edits nothing" of the
coordinator (ADR 0103 Q5), one key in `.claude/settings.json` (ADR 0103 Q4), and the
hooks that the user allowed, three in `lead.md` (ADR 0103) and one `Stop` hook in
`lane.md` (the answer to To decide 1 of the design of self-improving skills, in Open
points of `claude_docs/skills.md` of the lane `skills`).

### 1. Where the queue and the pending answers live

**Drivers**: (1) durable across the end of any session (principle 11, the problem);
(2) one source and one owner (principles 9 and 12); (3) the smallest surface
(principles 10 and 16); (4) checked by code (principles 5 and 11).

**Options**:

| Option | Durable | One source, one owner | Surface | Checked by code |
| --- | --- | --- | --- | --- |
| Status quo: the conversation, and answers in Open points through a lane | no: a new `claude` starts empty (verified, above) | one, but invisible once the session ends | none | no |
| A ledger, the root `.claude/queue`, ignored by git, appended by four pinned commands, read by one pinned view | yes: a file outside every session store; lost only when deleted, and no task runs `git clean` (`grep` of the root and `monados/`, verified) | one file, one writer, the state computed by the view (reproduced, the view on planted ledgers) | one ignored file, five commands of the allowlist | the allowlist pins the shape of each line; its table in `claude_docs/checks` |
| A tracked file, written by a session of a lane | yes, once committed | a second place for what the docs hold: the backlog of open points that ADR 0103 Q1 rejected; and live state through pull requests | a doc and a session per change | `claude_docs/checks` could read it |
| The task list of Claude Code, shared by `CLAUDE_CODE_TASK_LIST_ID` (`env-vars.md`:458) | in `~/.claude/tasks/`, cleaned with `cleanupPeriodDays` (`claude-directory.md`:334, :422) | no: the `env` of the settings reaches every session, lanes included, whose own task lists would join it (inferred from the scope of `env`, `agent-view.md`:682) | a settings key, against Q4; an opt-in of the tools on models after Opus 4.7 (`interactive-mode.md`:736) | its format is not an interface |
| Open points of the doc of the area, written by a dispatched session | once written | the doc of the area | a session per item; a step that waits for a slot has no session to write it, since the slot is what it waits for | `checks --open-points` lists them |

**Why it wins**: the ledger is the only option durable from the first second and owned by
the one session that decides the order, with nothing new in a session, a setting or a
pull request. It loses on the constraint "edits nothing": an append to an ignored file
outside `monados/` is still a write, so it goes to To decide 1.

**Not the rejected backlog**: ADR 0103 Q1 rejects "a backlog file of the open points" as
"a second place for each one (principle 9)", and names what would make it win: "the open
points needed an order the docs cannot give". The ledger holds no open point of a doc:
it holds steps to dispatch, which need exactly such an order (first in, first out, under
the cap of three sessions), and answers that no doc holds yet; an answer that a doc
already holds is named by its path, never copied. ADR 0103 Q5 already keeps a queue; the
ledger moves it from the conversation to a file.

**Rejected**:

- The status quo loses on durability, the problem itself. It would win if the coordinator
  never ended, which choice 5 shows it does.
- A tracked file loses on one source and one owner: it is the backlog of ADR 0103 Q1,
  and the queue changes in minutes while a pull request takes hours. It would win if the
  queue had to travel to another machine.
- The task list loses on one source: a key of `env` in the settings reaches every lane,
  and Q4 allows one key. It would win if Claude Code scoped a task list to one agent.
- Open points through a session lose on surface and on the slot: a session per item, and
  none can run while the cap is full. They stay the place of an answer that a doc already
  holds: the ledger names it by its path.
- Also weighed: `memory: project` for `lead` adds `Read`, `Write` and `Edit`, which "work
  outside the memory directory too" (`sub-agents.md`:702), so it opens what the
  allowlist closes; GitHub issues need `gh`, which the coordinator may not run, and the
  repo is public (`gh repo view`, verified), so a pending answer would be published;
  `claude --continue` keeps the conversation only as its compaction keeps it.

**The ledger**:

- One line per event: the time, a verb, and its fields.

  ```text
  2026-12-16T21:45:29+01:00 queue self-improve merge:ci,skills /implementa increment 1 of claude_docs/reports/designs/2026-12-16-self-improving-skills.md, with the answers in Open points of claude_docs/skills.md
  2026-12-16T21:46:02+01:00 queue spiega slot /spiega how zswap is sized
  2026-12-16T21:52:40+01:00 start 2 spiega-spiega
  2026-12-16T22:03:11+01:00 seen 0382f7dd 2026-12-16T19:10:54+01:00
  ```

- `queue <lane> <after> /<skill> <arguments>`: an item; its line number is its id.
  `<after>` is what it waits for: `slot` (a free session under the cap), `lane` (the end
  of the session that runs in its lane), `answer` (the user's answer to the questions its
  arguments name), or `merge:<lane>[,<lane>]` (the user's word that those lanes merged).
  The arguments carry the pending answers, as a dispatch carries them today, within the
  characters the allowlist allows in arguments.
- `start <n> <name>`: item `n` started as the session `<name>`. Every dispatch is first a
  `queue` line and then a `start` line, the next step of a flow included, so a crash
  between the line and the dispatch leaves a started item with no session, which the
  start shows the user rather than dispatching it twice.
- `drop <n> <reason>`: item `n` withdrawn, or replaced by a later line.
- `seen <id> <ended>`: the end of the session `<id>` recorded at `<ended>` was handled.
  The order is `queue` of what follows, then `seen`, then `start`, then the dispatch; at
  the start, an end counts as handled when a `seen` line names it, or when its lane has
  a `queue` line written after its `ended`, so a crash between the first two lines adds
  no second item.
- The commands, each pinned whole by the allowlist, from `monados/` of the main checkout:

  ```bash
  printf '%s %s\n' "$(date --iso-8601=seconds)" "queue <lane> <after> /<skill> <arguments>" >> ../.claude/queue
  printf '%s %s\n' "$(date --iso-8601=seconds)" "start <n> <name>" >> ../.claude/queue
  printf '%s %s\n' "$(date --iso-8601=seconds)" "drop <n> <reason>" >> ../.claude/queue
  printf '%s %s\n' "$(date --iso-8601=seconds)" "seen <id> <ended>" >> ../.claude/queue
  awk '$2 == "queue" { open[NR] = $0 } $2 == "start" || $2 == "drop" { delete open[$3] } $2 == "seen" { if ($3 in at) delete line[at[$3]]; at[$3] = NR; line[NR] = $0 } END { for (n = 1; n <= NR; n++) { if (n in open) print n ": " open[n]; if (n in line) print line[n] } }' ../.claude/queue
  ```

  The view printed, on a planted ledger of three items, one started and one dropped, and
  three `seen` lines of two sessions, the open item with its id and the last `seen` of
  each session, in the order of the file (reproduced in scratch). A missing file makes
  `awk` fail ("cannot open file"): the start says so to the user, "no queue file: empty,
  or lost", rather than reading it as empty.
- A pending answer lives in the line of the step that applies it until that step writes
  the ADR of its increment (each ADR with its increment, the user decided, 2026-12-16).

**Risks**:

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A line breaks the view or the shell | only the pinned commands write it; arguments exclude `"`, `$`, backtick, backslash and `!`, as a dispatch does, and the allowlist drops a command with control characters | the table of the allowlist: each command allowed with placeholders, and denied with `$(…)`, `;`, `>` for `>>`, another file, a non-numeric id |
| The file is deleted | no task runs `git clean`; the start says "missing", never "empty" | `grep -rn 'git clean'` of the repo (verified, none); the case of the start in the test of the routes, when the user asks |
| Two coordinators append at once | the start already tells the user of a second coordinator; an append of one short line is one `write` with `O_APPEND` | the rule of the start; the atomicity of a short append is inferred, not tested |
| The ledger grows without end | the view prints only the open items and the last `seen` of each session | the table of the view |
| The coordinator replies before it writes the line | the rule of the skill | none by code: a hope, until the test of the routes covers it |

**Confirmation**: the table of the allowlist and the table of the view in
`claude_docs/checks` fail when a command or the view changes shape.

**Critique**: section "Independent critique". The strongest objection, finding 2: which
ends were handled lived only in the conversation; accepted, with the verb `seen` and a
`queue` line before every dispatch. Finding 6 corrected the reading of ADR 0103 Q1.

### 2. The signal that a lane ended

**Drivers**: (1) exact: no false end while the lane waits for its own work, no missed end
(principle 11); (2) a documented interface, not Claude Code's internals (principles 8 and
15); (3) no new surface (principle 10); (4) tested at the lowest level (principle 4).

**Options**:

| Option | Exact | Documented | Surface | Tested low |
| --- | --- | --- | --- | --- |
| Status quo: `state` on the board | no: `working` 18 minutes after the final reply, nothing in flight (verified, cause 1) | the field is (`agent-view.md`:811); how it is judged is not | none | no, it is Claude Code's |
| The `Stop` hook of `lane.md` writes `$CLAUDE_JOB_DIR/tmp/turn-end.json` when `background_tasks` and `session_crons` are empty | yes: the arrays "are empty when nothing is in flight or scheduled" and exist to tell "session is done" from "paused waiting for background work" (`hooks.md`:2996); reproduced in trial T1 | the input (`hooks.md`:2990), the folder (`env-vars.md`:490) and the advice to "have it write a file of its own, for example under `$CLAUDE_JOB_DIR/tmp`" (`agent-view.md`:824) | none new: the `Stop` hook of `lane.md` that the user approved for the checks gains a part | planted inputs in `claude_docs/checks` (reproduced, six cases) |
| The notice of an idle session | no: it comes when a turn ends "with nothing queued" (`cross-session-messaging.md`:90), a pause included | yes | a call per session per turn, dropped after 12 hours (:108) | no |
| The last `end_turn` of the transcript | no: the same false end on a pause | no: the transcript is not an interface | a parser | on fixtures |

**Why it wins**: it is the one signal that Claude Code documents for exactly this
distinction, it is written by the session itself in the place the docs advise, and it
adds no hook. It loses only on coupling: it shares the script of the hook of the
self-improving skills, so the order of the two parts matters (To decide 2).

**Rejected**:

- `state` loses on exactness (cause 1). It would win if Claude Code documented it as set
  at the end of the turn from the same arrays.
- The notice of an idle session loses on exactness, and sees no `blocked` in the middle
  of a turn (`claude_docs/skills/coordinator.md` of the lane `skills`). It would win if
  it carried the two arrays.
- The transcript loses on the interface: its format is internal. It would win never.
- Also weighed: a message from each skill to the coordinator at its end rests on the
  words of every skill, and a hook cannot send one (the protocol of the socket is not
  documented beyond its first line); the `Notification` hook `agent_completed` fires
  only "while agent view is open" (`agent-view.md`, the paragraph after "Read session
  state from a script").

**The record**: the part of the `Stop` hook of `lane.md` that runs after the checks of
the self-improving skills let the turn end, in the same script:

- It exits 0 with no record outside a lane (its `cwd` not under
  `.claude/worktrees/<lane>/monados`), without `CLAUDE_JOB_DIR`, or while
  `background_tasks` or `session_crons` is not empty.
- When both arrays are missing, it writes the record with `tasks` `unknown`, and the
  watch shows that field, so a change of Claude Code reaches the coordinator, which then
  reads the report and asks the user instead of advancing alone.
- It writes the whole record to a temporary file in `$CLAUDE_JOB_DIR/tmp` and renames it
  to `turn-end.json`, so a reader never sees half of it:
  `{"session": "<session_id>", "lane": "<lane>", "ended": "<time>", "tasks": "none"}`.
  No text of the reply: the coordinator reads the report, and nothing would show it.
- A prototype gave, on planted inputs: a record for an end in a lane; none with a shell
  running; none with a scheduled wakeup; `tasks` `unknown` with the arrays absent; none in
  the main checkout; none without `CLAUDE_JOB_DIR` (reproduced in scratch).
- One script with the checks, not a second hook: the hooks of one event "run in
  parallel" (`hooks.md`:435), so a second hook would write a record for a turn that the
  checks then send back, and the coordinator would start the next step while the lane
  still works.

**Risks**:

| Risk | Mitigation | Proof |
| --- | --- | --- |
| An update of Claude Code drops the arrays | `tasks` `unknown` is written and shown, and the coordinator asks rather than advances | the planted case "arrays absent" in the table; T1 rerun after an update that touches hooks |
| The hook fails | a command hook that exits with a code other than 0 or 2 is a non-blocking error (`hooks.md`:833): the turn ends with no record, and the board still shows `done` | the planted cases; the watch reads the board too |
| An interrupt or an API error ends the turn | no `Stop`, no record (`hooks.md`:2979 to :2981): the board's `blocked` or `failed` is the signal, as today | that the board sets them on an API error is documented (`agent-view.md`:815 to :817), not verified |
| A project agent's hooks need the folder trusted | a worktree takes the trust of its main checkout (`permissions.md`:856) | the trial in a real lane, by the user, as for the checks of the self-improving skills |

**Confirmation**: the table of the hook of the lanes in `claude_docs/checks` fails when
the record appears with work in flight or disappears at a real end.

**Critique**: section "Independent critique". The strongest objection, finding 1: the
field `unknown` never reached the coordinator, so a change of Claude Code would have
brought back the false end silently; accepted, the watch shows `tasks`. Finding 4 named
the limit of `Stop`.

### 3. Who starts the next step while the coordinator runs

**Drivers**: (1) latency to the next step without the user (the problem); (2) robust to
the loss of the watch: its deadline, `/bg`, a restart (principle 11); (3) no tokens while
nothing changes (principle 18); (4) the smallest addition (principle 10); (5) the
patterns in force (principle 13).

**Options**:

| Option | Latency | Robust to loss | Tokens while quiet | Addition | Patterns |
| --- | --- | --- | --- | --- | --- |
| Status quo: the `Monitor` loop on the board, of the lane `skills` | none for a missed `state`: 18 minutes, until the user (cause 1) | ends within 30 minutes (`tools-reference.md`:404); stops on `/bg` (`agent-view.md`:477) and with its process (:844) | none | none | the lane `skills`, not merged |
| The same `Monitor`, joined with the end records | at most 30 s after a record (reproduced: one pass under `zsh` and `bash`) | as above: re-armed by words, 2 of 2 times on 2026-12-16 (19:18:48 to 19:18:54, 21:10:48 to 21:10:58); a restart without a turn leaves it dead | none | one command | the same tool |
| A background command that ends at the first change of the board or of a record | at most 30 s after a record (reproduced: it ended 1 to 2 s after a planted record, under `zsh` and `bash`, with a malformed record present) | carries over `/bg` and a restart of the process (`agent-view.md`:475, :844); no time limit in a session worked from a terminal, 30 minutes or the `timeout` up to 2 hours unattended, with a notice at the limit (`tools-reference.md`:208, :214, :219); a session with a background command running stays `working` (T1), so the supervisor keeps its process | none: the shell polls, the coordinator sleeps | two commands; `Monitor` leaves the tools of `lead` | the same pinned loop, ending instead of printing |
| A scheduled task of the session (`CronCreate`) | its period, a minute at least | carries over `/bg`, restored on `--resume` (`scheduled-tasks.md`:26), ends after 30 days (:221) | one turn per firing, changed or not | `CronCreate` in the tools of `lead` | new |
| A monitor of a plugin, `when: on-skill-invoke:lead-coordina` | at most 30 s | "runs in the background for the whole session" (`plugins/components.md`, "Monitors") | none | a plugin, its marketplace and settings keys, against Q4; the key is `experimental.monitors` (`plugins/manifest-reference.md`, "monitors") | new |

**Why it wins**: the background command is the only option that survives the three
losses of a watch, and choice 5 tells the user to step away with `/bg`, which stops a
`Monitor` ("Stops: work that can't move to the background session, such as a running
monitor", `agent-view.md`:477). It costs no token while quiet, as the `Monitor` does. It
loses on two counts, both accepted: its notice of completion carries no output (verified:
a background command of this session ended with a notice that held its status, its exit
code and the path of its output file, nothing printed), so after each end the
coordinator runs the board command; and it ends at each change, so the coordinator
launches it again in each turn, which the guard of To decide 3 holds by code.

**Rejected**:

- The status quo loses on latency (cause 1).
- The `Monitor` joined with the records is the runner-up: it streams every change with no
  new launch and no gap. It loses on robustness: `/bg` and a restart stop it, and a
  restart starts no turn to arm it again. It would win if Claude Code carried a monitor
  over `/bg`, or if the user never stepped away with `/bg`.
- The scheduled task loses on tokens: a turn per firing whether or not anything changed.
  It would win if a turn of the coordinator cost little.
- The plugin loses on the constraint of one setting and on an experimental key. It would
  win if the user allowed a plugin and `monitors` left `experimental`.

**The commands**, pinned by the allowlist in place of the loop and of
`claude agents --json --all` of the lane `skills`. The board command, run at the start
and after each end of the watch:

```bash
{ claude agents --json --all; find "$HOME/.claude/jobs" -mindepth 3 -maxdepth 3 -path '*/tmp/turn-end.json' -exec jq --compact-output --raw-input 'fromjson? | objects' {} +; } | jq --slurp --compact-output '.[0] as $board | .[1:] as $ends | $board | map(. as $s | ([$ends[] | select(.session == $s.sessionId)] | max_by(.ended)) as $end | {id, name, state, waitingFor, ended: $end.ended, tasks: $end.tasks})'
```

The watch, run with `run_in_background`, which the allowlist requires for it:

```bash
p() { { claude agents --json --all; find "$HOME/.claude/jobs" -mindepth 3 -maxdepth 3 -path '*/tmp/turn-end.json' -exec jq --compact-output --raw-input 'fromjson? | objects' {} +; } | jq --slurp --compact-output '.[0] as $board | .[1:] as $ends | $board | map(. as $s | ([$ends[] | select(.session == $s.sessionId)] | max_by(.ended)) as $end | {id, name, state, waitingFor, ended: $end.ended, tasks: $end.tasks})'; }; base=$(p); while now=$(p) && [ "$now" = "$base" ]; do sleep 30; done
```

- The text of the board is kept once in the allowlist, which builds both commands from
  it (principle 9).
- Each record is parsed alone, so a file that is not a JSON object is skipped and the
  board still reads (reproduced, a planted "stray" file); the job folder of a session
  is its own, so a stray file there is not one of ours. When the board itself fails, the
  watch ends at once (reproduced, `claude` out of `PATH`), and the board command then
  shows the error.
- No glob and no feature of one shell, since the shell of the user is `zsh`.
- `claude agents --json --all` took 0.03 to 0.05 s three times; 32 job folders on the PC.
- When the watch ends, the coordinator, in this order: launches the watch again, so a
  change during the turn ends the next one; runs the board command and the view; then for
  each session of a lane whose `ended` has no `seen`: with `tasks` `none`, reads the
  report, as "A result" says, and with no "To decide" and a next step in the flow,
  appends its `queue`, `seen` and `start` lines and dispatches it; with a "To decide",
  appends `queue` with `answer` and `seen`, and asks in its reply; with `unknown`, reads
  the report, appends `seen` and asks the user. Then it starts each open item whose
  `<after>` holds, under the cap. `blocked` and `failed` stay as today. These commands do
  not count against the cap of four commands a message, as opening a lane and
  dispatching do not.
- When no session of the coordinator runs, it stops the watch with `TaskStop`, as it
  stops the `Monitor` today.

**Risks**:

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The coordinator forgets to launch the watch again | the guard of To decide 3 sends back the end of a turn with a session to watch and no watch among `background_tasks` | the table of the guard, if approved; words otherwise, a hope |
| A change between two watches goes unseen | the new watch starts before the coordinator reads the board, so a change after its start ends it, and one before shows in the read | the order is a rule of the skill; the case of the test of the routes, when the user asks |
| An unattended coordinator meets the time limit of background commands | the limit ends the command with a notice (`tools-reference.md`:219), which starts a turn that launches it again | documented, not reproduced |
| One end handled twice, after a restart | `seen` lines; the newest session of a lane is its step | the table of the view; the case of the start, when the user asks |

**Confirmation**: the table of the allowlist allows the board command and the watch (the
watch only in the background) and denies the old loop.

**Critique**: section "Independent critique". The strongest objection was the runner-up
of the critic: the background command, against the `Monitor` this design first chose;
adopted, after a trial of its notice. Findings 3 and 5 changed the parsing of records
and the guard.

### 4. A question while work is in flight

**Drivers**: (1) events handled while the user is away (the problem); (2) the user
decides each "To decide" (the rule of `claude_docs/skills.md`); (3) checked by the hooks
of the coordinator (ADR 0103); (4) the smallest change.

**Options**:

| Option | Events while away | The user decides | Checked | Change |
| --- | --- | --- | --- | --- |
| Status quo: `AskUserQuestion` always | wait: 8 and a half hours on 2026-12-16 (cause 2) | yes | its prompt hook | none |
| In the reply while a session of the coordinator runs or an item could start; `AskUserQuestion` otherwise | each event starts a turn (`cross-session-messaging.md`:67; the task notifications of `7b960215`) | yes, in text | the `Stop` prompt reads the reply with the same six rules, which `claude_docs/checks` holds equal in the two prompts | one rule |
| Never `AskUserQuestion` | as above | yes, in text | the `Stop` prompt only | drops a tool and the hook of ADR 0103 Q10 |
| `askUserQuestionTimeout` | the dialog closes and Claude "proceeds on its own judgment" (`tools-reference.md`:149) | no | | a setting of the user scope only (`settings-reference.md`:2787), with no effect in a background session (`tools-reference.md`:153) |

**Why it wins**: it removes cause 2 with one rule, and keeps the dialog, with its
options and its hook, when nothing waits on the coordinator.

**Rejected**: the status quo loses on events (cause 2); never asking with the dialog
loses a check of ADR 0103 Q10 for no gain when nothing runs; the timeout decides for the
user and lives outside the repo. Each would win if Claude Code delivered events while a
dialog is open.

**Risks**: a question in the reply scrolls away under the turns that follow. Mitigation:
each reply of the coordinator ends with the questions still open, read from its own
conversation and, after a restart, from the open items of the ledger whose `<after>` is
`answer`. Proof: the `Stop` prompt holds what is asked; that it is repeated is a hope
until the test of the routes covers it.

**Confirmation**: none by code: a rule of the skill, judged by the test of the routes
when the user asks, and by "Escapes".

**Critique**: section "Independent critique": no finding; the critic found that this
choice answers a cause the request named.

### 5. While the coordinator is closed

**Drivers**: (1) nothing lost (the problem); (2) the routing, the cap and the allowlist
hold (ADR 0103); (3) nothing outside the repo (the design characteristics: never depend
on the machine); (4) the smallest addition.

**Options**:

| Option | Nothing lost | Routing and allowlist | Outside the repo | Addition |
| --- | --- | --- | --- | --- |
| Status quo | no | yes | none | none |
| Durable state, catch-up at the start, and step away with `/bg` instead of closing | yes (choice 1) | yes, the same coordinator | none | the start reads the view and the records; one line to the user |
| A timer on the PC that runs `lead` with `claude -p` | yes | no: a `-p` session never accepts the trust dialog, so the hooks of `lead.md` do not load (`hooks.md`:733) | a unit on the PC | a timer |
| A cloud or Desktop scheduled task | yes | cloud: no local lanes, no nix or mise; Desktop: a fresh session in `monados/`, a second coordinator | the app, or the cloud | a task |
| The `Stop` hook of a lane dispatches the next item | yes | no: a lane would start sessions past the routing and the cap | none | a hook that spawns sessions |

**Why it wins**: it is the only option that keeps the allowlist, the routing and the cap
and adds nothing outside the repo. It loses on advancing while closed, which no option
does within the constraints: the honest answer to "non puoi perché sei fermo" is that a
closed coordinator cannot, and that the coordinator should not be closed while work is
in flight. A coordinator moved with `/bg` keeps its process and its watch: the watch is a
background command, which carries over (`agent-view.md`:475), and a session with one
running stays `working` (T1), whose process the supervisor keeps (`agent-view.md`:837).

**Rejected**: the timer loses the allowlist; the scheduled tasks lose the lanes or open
a second coordinator; the hook of a lane breaks the routing. Each would win only if
Claude Code ran an agent unattended with the hooks of a trusted folder.

**Risks**: the user closes the terminal anyway. Mitigation: nothing is lost, and the
start catches up: it launches the watch, runs the board command and the view, and
handles each end with no `seen` and each open item, as choice 3 says. Proof: the cases
of the start in the test of the routes, when the user asks.

**Confirmation**: the step of the start in `/lead-coordina` that reads the view; the
table of the allowlist allows it.

**Critique**: section "Independent critique": no finding; the critic checked its
rejections of `claude -p`, of the Desktop tasks and of the timeout.

## Conflicts

- **Minimal against durable**: a file and five commands against the conversation.
  Durable wins: it is the problem.
- **"Edits nothing" against durable**: the user decided the first; To decide 1 asks.
- **Fail loud against minimal**: a fourth hook that holds the launch of the watch by
  code against one more hook. To decide 3 asks; the recommendation is the hook.
- **Robust against simple**: a background command that ends at each change, launched
  again by the coordinator, against a `Monitor` that streams. Robust wins: the `Monitor`
  dies on the `/bg` that choice 5 recommends.

## Pre-mortem

It is June 2027, and the queue was undone or stopped the work. The likeliest reasons:

1. **An update of Claude Code changed the `Stop` input or the job folder**, the records
   stopped, and the coordinator waited again. Changed: a record with `tasks` `unknown`
   when the arrays are missing, shown by the watch, on which the coordinator asks; the
   watch still reads the board; the doc names the version read, 2.1.350, and T1 to rerun
   after an update that touches hooks.
2. **A step ran twice in one lane**, from a stale record after a restart or a crash
   between the dispatch and its line. Changed: a `queue` line and a `start` line before
   every dispatch; `seen` for every handled end; a started item with no session goes to
   the user.
3. **The watch died unseen**, and nothing advanced, as on 2026-12-16. Changed: the watch
   is a background command, which survives `/bg` and a restart of the process; the guard
   of To decide 3 holds its launch after each event; a new watch starts before each read.

## Doors and blast radius

| Choice | Door | Way back |
| --- | --- | --- |
| 1, the ledger | two-way | revert the commands; delete the file and its line of `.gitignore`; its pending answers are also in the messages of the user |
| 2, the record | two-way | revert the part of the script; the records go with their sessions (`env-vars.md`:490) |
| 3, the watch | two-way | the `Monitor` loop back in the allowlist and in the tools of `lead` |
| 4, the questions | two-way | one rule of the skill |
| 5, closed | two-way | one step of the start |

- No one-way door, so none goes to "To decide" as one.
- Blast radius: the PC of the user, the coordinator and the end of each turn of a lane.
  No host, no ISO, no CI. If it is wrong, the coordinator stops advancing, as today, or
  starts a step early; it reads the report before it advances, and the user sees each
  dispatch in its reply.

## Surface

None on any machine of the fleet. On the PC of the user:

| Entry | Need | Threat | Test |
| --- | --- | --- | --- |
| the root `.claude/queue` | G1 | a line that runs as shell, or text of the user published | written only by pinned commands with no `"`, `$`, backtick, backslash or `!`; ignored by git | the table of the allowlist |
| `~/.claude/jobs/<id>/tmp/turn-end.json` per lane session | G2 | a record that steers the coordinator | four fields, no text of a reply; the coordinator's commands are pinned | the table of the hook, the allowlist |
| the part of the hook of the lanes | G2 | an error that blocks a turn | it never exits 2; any other code is non-blocking | the planted cases |
| the watch, a background command of the coordinator | G3 | none new: it reads the board and the records every 30 s | pinned, and only in the background | the table of the allowlist |
| the guard of `lead.md`, if approved | G3 | a block that loops | blocks once, passes on `stop_hook_active` | its table |

## Host and slice

None: no module, role or host changes. The user chooses, at the rollout, whether to step
away with `/bg`; everything else is fixed in the skill and its hooks.

## Tests

| Test | Level | Where | Confirms |
| --- | --- | --- | --- |
| T1: a background session of `haiku` with a `Stop` hook that logs its input, a shell running then done | trial | the PC, in scratch, about a minute | 2, and that a background command keeps a session `working`; reproduced on 2026-12-16 |
| The notice of a background command: what it carries | trial | this session, on 2026-12-16 | 3: status, exit code and output path, no output |
| The table of the hook of the lanes: six planted inputs | unit | `claude_docs/checks`, on the PC | 2 |
| The table of the allowlist: the four appends, the view, the board command and the watch allowed with placeholders, the watch only in the background; variants and the old loop denied | unit | `claude_docs/checks` | 1, 3 |
| The table of the view: planted ledgers with every verb, a missing file | unit | `claude_docs/checks` | 1 |
| The table of the guard, if approved: planted inputs, a board from a shim | unit | `claude_docs/checks` | 3 |
| The cases of the start and of a full board | behavioral | the test of the routes, only when the user asks | 1, 3, 4, 5 |
| A real coordinator: a lane ends, the next step starts within 30 s; after `/bg` the watch still runs (`/tasks`) | trial | the PC, by the user, at the rollout | 3, 5 |

`claude_docs/checks` runs in no task of CI: it runs at the start of the coordinator and
in each session that writes `claude_docs/` (`monados/CLAUDE.md`). Nothing here is long.

## Plan

Every increment waits for the first batch to merge, and a change of the coordinator
ships alone (To decide 2 (a) of the design of landing lanes).

1. **The end record.** After To decide 2.
   - `.claude/hooks/lane-stop`: the script of the `Stop` hook of `lane.md`, shared with
     increment 4 of the self-improving skills: the checks first, then the record. The
     first of the two increments to land creates it.
   - `.claude/agents/lane.md`: the `Stop` hook, if that increment has not added it.
   - `claude_docs/checks`: the table of the record; the check of the hooks accepts the
     one of `lane.md`.
   - `claude_docs/skills/coordinator.md`: the signal, and the times of cause 1 corrected.
   - Tests: T1, the table. ADR: the end of a turn of a lane, Decided by: user.
2. **The ledger and the watch.** After To decide 1.
   - The root `.gitignore`: `/.claude/queue`.
   - `.claude/hooks/lead-allowlist`: the four appends, the view, the board command and
     the watch, the text of the board once; the watch only with `run_in_background`; the
     old loop and `claude agents --json --all` out.
   - `.claude/agents/lead.md`: `Monitor` out of its tools.
   - `claude_docs/checks`: the tables of the allowlist and of the view, and the shape of
     `lead.md` if it holds the tools.
   - `.claude/skills/lead-coordina/SKILL.md`: "The commands"; "At the start", the watch,
     the board command, the view and the catch-up; "A request", steps 3 and 4 append a
     line; "Watching the lanes", the watch, the order of a turn after it ends, and the
     rule to advance; "A result", the pending answers in the line and the questions in
     the reply while work is in flight; the cap of four commands, without these; one
     line on `/bg`.
   - `claude_docs/skills/coordinator.md`: the open point on the end of a lane closed; the
     watch and why it is not a `Monitor`.
   - `claude_docs/skills.md`: "Lanes", one line on the queue; it holds 299 lines in the
     lane `skills`, so a line moves to `coordinator.md`.
   - `claude_docs/evals/lead-coordina/cases`: the cases of the start and of a full board.
   - Tests: the tables; the trial by the user. ADR: the durable queue and its watch,
     Decided by: user.
3. **The guard.** After To decide 3, if yes.
   - `.claude/hooks/lead-watch-guard`: blocks once when a session in a lane needs a watch
     (`blocked`, or `working` with no end record) and no `shell` task of
     `background_tasks` runs the watch; the text of the watch read from the allowlist.
   - `.claude/agents/lead.md`: a `Stop` hook of type command.
   - `claude_docs/checks`: the shape of the hooks of `lead.md`, its table.
   - `monados/CLAUDE.md`: the line on hooks. ADR: the fourth hook, Decided by: user.

## Rollout

Nothing reaches a NixOS machine: no `switch`, no `boot`, nothing restarts.

| Increment | After the merge | Signal to go back |
| --- | --- | --- |
| 1 | a new lane; after its first turn, `jq . ~/.claude/jobs/<id>/tmp/turn-end.json` shows `tasks` `none`; no record while it waits for its runs | a record while its work runs, or a turn sent back by the record part: revert the increment |
| 2 | `claude` again in `monados/` (the gate reads `origin/main`); a fourth request appends a line, `cat ../.claude/queue` shows it; `/tasks` shows the watch; after `/bg`, `/tasks` in the background session still shows it | a step started twice, a watch missing after `/bg`, or the view wrong: revert |
| 3 | a turn of the coordinator with a lane running and no watch is sent back once | a loop of blocks: revert |

## To decide

1. **May the coordinator append to its own ledger**, the root `.claude/queue`, ignored by
   git, through four commands that its allowlist pins whole, with the pending answers in
   it: a narrow exception to "edits nothing" (ADR 0103 Q5, the user decided)?
   Recommendation: yes. It is the only place durable at once and owned by the session
   that orders the work. On a no: each item and pending answer goes to a session of the
   lane of its area, which writes it in Open points; a request that waits for a slot then
   stays in the conversation, and so does which ends were handled.
2. **May the `Stop` hook of `lane.md`, approved for the checks of the self-improving
   skills, also write the end record**, in one script that writes it only when the checks
   let the turn end? Recommendation: yes. One hook, the documented signal and place; on a
   no, a second hook would run in parallel and mark as ended a turn that the checks send
   back.
3. **A fourth hook in `lead.md`**: a `Stop` command that blocks once when a session in a
   lane needs a watch and none runs? Recommendation: yes. The watch ends at every change,
   so the coordinator launches it again after every event, and today only words hold
   that; the hook costs one call of `claude agents --json`, about 0.04 s, at each end of a
   turn of the coordinator.

## Independent critique

- Level: normal, because the run changes a skill, two hooks and `claude_docs/checks`,
  whose failure is silent, with no one-way door ("The level of a run" of
  `claude_docs/critique.md`).
- Critic: `.claude/agents/critic.md`.
- Count: 8 findings: 8 accepted, 0 rejected, 0 to decide; 0 withdrawn after the
  rebuttal; 0 settled later by the user for the critic. Cost: 125,538 tokens, 6.3
  minutes, as the completion of the subagent reports them. Its runner-up for choice 3,
  the background command, was adopted.

### Brief

The work: a design of monados, the draft at /home/andreaaazo/.claude/jobs/d82a3fc7/tmp/draft-durable-queue.md, written by `/progetta` in the lane `queue` (worktree /home/andreaaazo/Dev/monad/.claude/worktrees/queue, HEAD e81ae006236b85866d7be0521a4bfe57c9af0b15). Its sections "Independent critique" and "Sources" are still empty: this critique fills the first.

The request, as the coordinator gave it to `/progetta`, word for word:

"a durable queue for the coordinator of monados, and who advances it, from a problem the user raised on 2026-12-16, in these words: 'per la coda dove sta la coda? è scritta da qualche parte? e se ti scade la sessione viene persa la coda. inoltre come fai a chiamarla? non puoi perché sei fermo. Anche questo da correggere non va bene come cosa.' and later, when a finished lane waited for the user to ask: 'perché non l'hai fatto prima? avevi bisogno del mio prompt per farlo? sennò rimaneva tutto così no?'. The user names the problem, not a solution: validate what is needed, weigh the options, say where an expectation does not hold. Facts of 2026-12-16 to build on: the queue of the coordinator lives only in its conversation, and so do the user's answers that wait for a later lane (some are now in Open points of claude_docs/skills.md, in .claude/worktrees/skills); the coordinator acts only on an event or a message of the user, and is idle between them; its Monitor expires after at most 30 minutes and must be armed again; the board of claude agents --json can say state working, status busy, minutes after a session wrote its final reply (0382f7dd: reply at 19:21, still working at 19:28), and notify_when_idle fired three times for a session that only waited for its background runs; the last entry of a session's transcript (an assistant message with stop_reason end_turn) marks the end of a turn, with false alarms when a session waits for its own background work; the uncommitted lane skills (.claude/worktrees/skills) holds the new coordinator (its skill, the allowlist hook that pins its commands and its monitor loop, the Stop and AskUserQuestion prompt hooks, ADR 0103, claude_docs/skills/coordinator.md with an open point on this escape), and its approved design of landing lanes (claude_docs/reports/designs/2026-12-16-landing-lanes.md, with the user's answers in Open points of skills.md); the approved design of self-improving skills is in .claude/worktrees/self-improve; cloud scheduled tasks have no nix or mise, and /loop is session-scoped (ADR 0100, and that design); the user decided that the test of the routes of the coordinator is never run whole. In scope: where the queue and the pending answers live so that nothing is lost when a session ends; who starts the next item when the coordinator is idle or closed; the signal that a lane ended. Read the two lanes, never write them. This lane writes only its design now; its implementation waits for the first batch (e81ae00, ci and skills) to merge."

The question: does the design do what was asked, no less and no more? Find what is wrong. Each finding with evidence anyone can rerun: a command and its output, or a file and its line.

The bar, file by file:
- /home/andreaaazo/Dev/monad/.claude/worktrees/queue/monados/claude_docs/principles.md
- /home/andreaaazo/Dev/monad/.claude/worktrees/queue/monados/.claude/skills/revisiona/checklist.md
- /home/andreaaazo/Dev/monad/.claude/worktrees/queue/monados/README.md, its "Design Characteristics"
- /home/andreaaazo/Dev/monad/.claude/worktrees/queue/monados/claude_docs/README.md, "Reports" and "An argued choice"
- /home/andreaaazo/Dev/monad/.claude/worktrees/queue/monados/claude_docs/critique.md, "The level of a run"
- the ADRs in force of the area, in /home/andreaaazo/Dev/monad/.claude/worktrees/queue/monados/claude_docs/decisions/: 0022, 0085, 0090, 0099, 0100; and the draft ADR 0103 of the lane skills, /home/andreaaazo/Dev/monad/.claude/worktrees/skills/monados/claude_docs/decisions/0103-claude-docs-coordinator-held-by-routes-and-hooks.md
- what the design changes, as the lane skills holds it: /home/andreaaazo/Dev/monad/.claude/worktrees/skills/monados/.claude/skills/lead-coordina/SKILL.md, .claude/hooks/lead-allowlist, .claude/agents/lead.md, claude_docs/checks, claude_docs/skills.md, claude_docs/skills/coordinator.md, and claude_docs/reports/designs/2026-12-16-landing-lanes.md; and the design of self-improving skills, /home/andreaaazo/Dev/monad/.claude/worktrees/self-improve/monados/claude_docs/reports/designs/2026-12-16-self-improving-skills.md

Evidence the draft cites, to rerun:
- The documentation of Claude Code 2.1.350, fetched with curl on 2026-12-16 into /home/andreaaazo/.claude/jobs/d82a3fc7/tmp/docs/ (agent-view.md, hooks.md, tools-reference.md, settings-reference.md, cross-session-messaging.md, scheduled-tasks.md, desktop-scheduled-tasks.md, routines.md, env-vars.md, permissions.md, plugin-components.md, plugin-manifest.md, and others). `claude --version` prints the version.
- The transcript of the session 0382f7dd: /home/andreaaazo/.claude/projects/-home-andreaaazo-Dev-monad--claude-worktrees-ci-monados/0382f7dd-5022-42a0-9091-825d28197962.jsonl, and its timeline /home/andreaaazo/.claude/jobs/0382f7dd/timeline.jsonl.
- The transcript of the coordinator: /home/andreaaazo/.claude/projects/-home-andreaaazo-Dev-monad-monados/7b960215-*.jsonl. Its timestamps are UTC; the draft writes CET (UTC+1).
- The prototypes of the draft, in scratch: /home/andreaaazo/.claude/jobs/d82a3fc7/tmp/trial3/lane-stop (the record), /home/andreaaazo/.claude/jobs/d82a3fc7/tmp/loop-once (one pass of the loop), /home/andreaaazo/.claude/jobs/d82a3fc7/tmp/trial/ (trial T1: its hook and stop.log).

Rules that only words hold here:
- No WebFetch. Read sources with the files above, `grep`, `sed`, `jq`, `curl` or `gh`, only the lines you need.
- No long test: no `task test:*`, no benchmark, nothing that builds an image or starts a VM, and no background session of `claude` (`claude --bg`), which spends tokens; `claude agents --json --all` is fine.
- Write nothing in any working tree: not in /home/andreaaazo/Dev/monad, not in its worktrees under .claude/worktrees/ (the lanes skills and self-improve above are read only). A trial of your own goes under /home/andreaaazo/.claude/jobs/d82a3fc7/tmp/critic/ only, and must not write a file named turn-end.json under ~/.claude/jobs/ of any session.
- Do not commit, push, stop or remove any session.

Answer with your tools first, then a table of findings (number, gravity by the scale of the checklist, the finding, its evidence), the runner-up you would choose for any choice you think wrong, and what the design gets right.

### Reply

- I was given the draft `/home/andreaaazo/.claude/jobs/d82a3fc7/tmp/draft-durable-queue.md` (571 lines, its "Independent critique" and "Sources" still PENDING), the coordinator's request word for word, the bar files, the two read-only lanes, and the evidence the draft cites. I was not given the author's verdict or confidence, and the brief did not tell me what to conclude. I wrote only under `/home/andreaaazo/.claude/jobs/d82a3fc7/tmp/critic/` (`planted.jsonl`), started no session and wrote no `turn-end.json`.
- Tools: Read, Bash, WebSearch (not used), Yield (not used), SubagentHandback.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **The safeguard against a Claude Code change never reaches the coordinator, so it fails silently.** Pre-mortem 1 and the first risk of choice 2 rest on the record writing `tasks: "unknown"` when the arrays disappear, "so a change of Claude Code shows instead of hiding". But the loop keeps only `ended` from each record, and the allowlist refuses any read of `~/.claude/jobs`. Suppose an update drops `background_tasks` and `session_crons`. Then every `Stop`, including a pause while the lane waits for its own background work, shows up as a plain `ended`, the same as a real end. That is the false end the design exists to remove, and the coordinator starts the next step early. The `reply` field (300 characters) is never shown either. So it is dead data that the "private against verifiable" conflict pays for (principles 10, 11, 16). | important | Draft:334, the projection is `{id, name, state, waitingFor, ended}`. Rerun: `jq --slurp ... planted.jsonl` on a board plus a record with `"tasks":"unknown"` prints `[{"id":"aaaa1111",...,"ended":"2026-12-16T19:10:54+01:00"}]`, with no `tasks`. The allowlist of the lane `skills`, fed a `Read` of `~/.claude/jobs/0382f7dd/tmp/turn-end.json`, says "denied: a read of ..." and exits 2. | reproduced | A loop that projects `tasks`, and a rule that `unknown` makes the coordinator ask instead of advancing. Or an allowed read of the records. |
| 2 | **Which ends were "handled" lives only in the conversation, which is the very thing the design moves out.** The rule is to act on an `ended` "it has not handled", and the start "handles each end not yet handled" (draft:341, :421). The ledger has no verb that records a handling. A next step dispatched straight from an end is not a `queue` item, so it gets no `start` line, and the crash protection of `start` (draft:197) does not cover it. After a restart, every lane whose newest session has a record looks unhandled. Take a lane where the user said "not yet", or that waits for a merge, or whose report has no To decide: the new coordinator re-asks, or dispatches the next step of the flow against the user's earlier word. That is the "starts a step early" outcome of the blast radius. It breaks G4 and the mitigation of pre-mortem 2 ("one handling per session"). | important | Draft:190-200 (the verbs `queue`, `start`, `drop` only), :341-344, :352, :421. Skills lane `SKILL.md` "A result": "Dispatch the next step of the flow in the same lane, as a new session". | inferred | A verb such as `handled <session>`, or a rule that every advance is first a `queue` line, so that `start` lines are the record of handling, with a planted case in the table of the view. |
| 3 | **One bad file under `~/.claude/jobs/*/tmp/turn-end.json` blinds the whole watch, after one loud line.** The loop prints `error` once. After that `now` stays `error`, equal to `last`, so later board changes are never printed, including `blocked` and `failed`, which the old loop reported. The coordinator cannot delete the file ("edits nothing"). Any session may write its own `$CLAUDE_JOB_DIR/tmp` without a prompt (`env-vars.md`:490), and a record of a dead session stays until `claude rm`. This is a regression from the status quo, and it is fail-loud-once-then-silent (principle 11). | minor (low odds; important if it happens) | Rerun in `critic/`: three passes with a stray record `"stray"` and a board that goes `working`, then `blocked`, then `failed` print only `printed: error`. | reproduced | A loop that reads each record with `try` (or skips non-objects) and always prints the board, the error included. |
| 4 | **"No missed end" (G2) is stated without its limit.** `Stop` does not fire on an API error or an interrupt: `StopFailure` and `Interrupt` fire instead. The usage limit, which stopped `ci-implementa` on that same day, is the `rate_limit` case. No record is written, so the coordinator falls back on the board, which this design shows can lag. The draft never names `StopFailure`, and T1 does not cover it. | minor | `hooks.md`:2979-2981 "Does not run if the stoppage occurred due to a user interrupt ... API errors fire StopFailure instead of Stop"; `hooks.md`:59, :332 (`rate_limit`). | verified (docs); effect inferred | A doc line or a trial showing the board reliably reads `failed` or `blocked` on an API error. Otherwise, the same script on `StopFailure`, writing `tasks: "error"`. |
| 5 | **The guard of To decide 3 does not cover the case the pre-mortem gives it.** Pre-mortem 3 lists "a restart of the process" and answers it with the guard. But monitors stop with the process, and a restart ends no turn of the coordinator, so its `Stop` guard never fires. The guard also decides on the board's `state` `working`, which choice 2 rejects as inexact. So it blocks once for nothing when a lane is stuck at `working`. | minor | `agent-view.md`:842-844 "Running monitors and shell commands a subagent started stop with the process"; draft:453, :530-531. | inferred | Evidence that a restarted coordinator starts a turn on its own, for example the "didn't finish before the previous session ended" notice, seen at 17:35:05Z in `7b960215`, waking an idle session. |
| 6 | **The rejection of the tracked file misquotes ADR 0103 Q1, and the draft never says why its own ledger is not that rejected backlog.** Q1 rejects "a backlog file of the open points" for being "a second place for each one (principle 9)", not because of how often it changes. A ledger that holds pending answers is close to that rejected alternative. `monados/CLAUDE.md` asks: "Never propose a rejected alternative again unless its context changed, and then say what changed". | minor | Skills lane `decisions/0103-...md`:206; draft:153, :166-167. | verified | A paragraph saying what changed: a queue of steps owned by the coordinator, not open points; ADR 0103 Q5 already holds a queue, only in conversation. |
| 7 | **G1, the core goal, holds by words, and the draft does not call it a hope.** Its confirmation proves only that the commands have the right shape. Nothing checks that the coordinator writes the line "before the reply that names it". The `Stop` prompt does not judge it, and the routes test runs only when the user asks. "An argued choice": a risk "without [a test] is a hope, and is called so". | minor | Draft:102, :226-227; `claude_docs/README.md`:132-133. | verified | A check that proves ordering, or the words "a hope" in the table. |
| 8 | **One citation slip.** "No time limit in a terminal session (`tools-reference.md`:209)": line 209 is empty, and the text is on line 210. | minor | `sed -n 209,210p tools-reference.md` | verified | — |

- **Runner-up (choice 3): the background shell that exits at the first change.** This is the strongest case against the chosen `Monitor` loop. The likeliest failure in the draft's own pre-mortem (#3) is a watch that dies unseen. A background shell carries over `/background` and process restarts (`agent-view.md`:475, :844), and has no 30-minute deadline in a local session (`tools-reference.md`:210). The `Monitor` has a deadline of at most 30 minutes and stops on `/bg` (:404, :476), and only words or a guard that cannot see a restart answer for it. The draft rejects the shell on pattern and on reads: its output sits in a file the allowlist does not read, and what its notice carries is unverified. Both are fixable in the pinned allowlist, and both are cheaper than a fourth hook. I would have run the one-minute trial of what its completion notice carries before choosing. For choice 1, I would keep the ledger, but make every advance a `queue` line, so that `start` lines record handling (fixes #2).
- **Right as it is:**
  - Cause 1 timeline: 0382f7dd's final reply is at 18:10:52Z, its `turn_duration` at 18:10:54Z, its queue empty at 18:06:33Z, and its timeline ends on `working`. The "19:21" came from the coordinator's own reply at 18:31:29Z, and `coordinator.md`:181 repeats it. The correction is right.
  - "Idle, so cannot call": an idle coordinator does start a turn on a `Monitor` line. At 19:18:18Z an enqueue was followed by a dequeue and a turn, so "no, as stated" holds.
  - Cause 2: notices were enqueued at 09:11:12Z and 09:26:53Z under an open `AskUserQuestion` (08:58:39Z) and dequeued only at 17:35:05Z. `tools-reference.md`:147 and :153 confirm that questions stay open.
  - The signal choice: `background_tasks` and `session_crons` are the documented way to tell "done" from "paused" (`hooks.md`:2996). T1's `stop.log` shows a shell listed, then empty arrays. Frontmatter hooks fire in the main-session case (`sub-agents.md`:804).
  - One script instead of a second hook is required: matching hooks run in parallel (`hooks.md`:435).
  - Newline injection into the ledger is already blocked: the allowlist drops any command with control characters (`TEXT_FILTER`).
  - The trust of a worktree comes from the main checkout (`permissions.md`:856).
  - Choice 5's honest answer, that a closed coordinator cannot advance, stays within ADR 0103. Its rejections of `claude -p` (`hooks.md`:733), Desktop tasks (:132, :138) and `askUserQuestionTimeout` (:149, :153) check out.
  - Scope: the draft does no more and no less than asked. Choices 4 and 5 and the guard each answer a cause the request named; it writes no slice, host or CI, and each of the user's choices goes to "To decide".
  - Level normal matches `critique.md` (a change of a skill and of `claude_docs/checks`, no one-way door).
  - The loop has no glob and no zsh-only feature.

### Verdicts

| # | Verdict | Evidence |
| --- | --- | --- |
| 1 | Accepted | the watch and the board command now show `tasks` beside `ended`; the record drops the text of the reply; on `unknown` the coordinator reads the report and asks (choices 2 and 3). Proof: one pass of the new board command under `zsh` printed `"ended":"2026-12-16T22:45:04+01:00","tasks":"none"` for a planted record (scratch `trial4`); the old projection had no `tasks` (`loop-once`) |
| 2 | Accepted | the verb `seen <id> <ended>`, and a `queue` line and a `start` line before every dispatch, the next step of a flow included; the view prints the last `seen` of each session (choice 1). Proof: the view on a planted ledger of every verb printed the one open item and the last `seen` of two sessions, in the order of the file (scratch `trial5`) |
| 3 | Accepted | each record is parsed alone with `fromjson? \| objects`; a failure of the board ends the watch. Proof: with a planted "stray" file present from the start, the watch still ended 1 to 2 s after a real record, under `zsh` and `bash`; with `claude` out of `PATH` it ended at once on `Cannot iterate over null` (scratch `trial4`) |
| 4 | Accepted | G2 and choice 2 name the limit: no `Stop` on an interrupt or an API error (`hooks.md`:2979 to :2981), and the board's `blocked` or `failed` (`agent-view.md`:815 to :817) as the signal then; that the board sets them on an API error is listed as not verified |
| 5 | Accepted | the restart is no longer the guard's case: the watch is a background command, which carries over a restart (`agent-view.md`:844); the guard watches a session that is `blocked`, or `working` with no end record, so a lane stuck on `working` after its record asks for no watch (plan, increment 3) |
| 6 | Accepted | the reading of ADR 0103 Q1 corrected, with "Not the rejected backlog": the ledger holds steps that need the order Q1 names as what would make a backlog win, and no open point of a doc. Proof: `sed -n 206p` of the ADR 0103 of the lane `skills` |
| 7 | Accepted | G1 and the risks of choice 1 call the order of the line and the reply a hope, until the test of the routes covers it |
| 8 | Accepted | the citation is `tools-reference.md`:208 (`grep -n 'has no time limit on background commands'` prints 208); the same check moved the citation of "Stops" to `agent-view.md`:477 |
| R | Accepted | the runner-up of choice 3, the background command, became the choice. Proof: the notice of a background command of this session held `<status>completed</status>`, the exit code and the output path, no output, so the coordinator reads the board after it; T1 showed a session `working` while its background command ran; `agent-view.md`:475 and :477 say a background command carries over `/bg` and a monitor stops |

### Rebuttal

None: no finding was rejected.

## Sources

Read on 2026-12-16.

- The documentation of Claude Code, fetched with `curl` from
  `https://code.claude.com/docs/en/<page>.md` on 2026-12-16 (between 21:28 and 21:57
  CET), for Claude Code 2.1.350, the version on the PC (`claude --version`):
  `agent-view.md` ("Read session state from a script", "The supervisor process", "Send
  or copy a session to the background", "What carries over when you background", "Row
  summaries"), `hooks.md` ("Stop", "Stop input", "Hooks in skills and agents", the exit
  codes, "Run hooks in parallel"), `tools-reference.md` ("AskUserQuestion tool
  behavior", "Monitor tool", "Time limit for background commands"),
  `settings-reference.md` (`askUserQuestionTimeout`), `cross-session-messaging.md`,
  `scheduled-tasks.md`, `desktop-scheduled-tasks.md`, `routines.md`, `env-vars.md`
  (`CLAUDE_JOB_DIR`, `CLAUDE_CODE_TASK_LIST_ID`, `CLAUDE_CODE_ENABLE_TODO_TOOLS`),
  `permissions.md` (workspace trust), `sub-agents.md` (`memory`), `interactive-mode.md`
  ("Task list"), `claude-directory.md`, `plugins/components.md` ("Monitors") and
  `plugins/manifest-reference.md` ("monitors"); also read, with nothing cited:
  `agent-teams.md`, `channels.md`, `channels-reference.md`, `cli-reference.md`,
  `commands.md`, `headless.md`, `hooks-guide.md`, `remote-control.md`, `settings.md`,
  `worktrees.md` and the pages of mods.
- The transcripts of 2026-12-16: the session `0382f7dd` of the lane `ci`
  (`~/.claude/projects/-home-andreaaazo-Dev-monad--claude-worktrees-ci-monados/0382f7dd-5022-42a0-9091-825d28197962.jsonl`)
  and its timeline (`~/.claude/jobs/0382f7dd/timeline.jsonl`); the coordinator, job
  `7b960215` (`~/.claude/projects/-home-andreaaazo-Dev-monad-monados/7b960215-*.jsonl`).
- The lane `skills`, uncommitted, as it stood on 2026-12-16 at about 22:00 CET:
  `.claude/skills/lead-coordina/SKILL.md`, `.claude/hooks/lead-allowlist`,
  `.claude/agents/lead.md`, `claude_docs/checks`, `claude_docs/skills.md`,
  `claude_docs/skills/coordinator.md`, ADR 0103,
  `claude_docs/reports/designs/2026-12-16-landing-lanes.md`,
  `claude_docs/evals/lead-coordina/README.md`.
- The lane `self-improve`: `claude_docs/reports/designs/2026-12-16-self-improving-skills.md`
  (its choices 3 and 6, increment 4, To decide 1).
- At `HEAD` of the lane `queue`: `monados/CLAUDE.md`, `README.md`, `claude_docs/README.md`,
  `claude_docs/principles.md`, `claude_docs/overview.md`, `claude_docs/sources.md`,
  `claude_docs/skills.md`, `claude_docs/critique.md`,
  `.claude/skills/revisiona/checklist.md`, `.claude/agents/lead.md`,
  `.claude/agents/lane.md`, ADRs 0099 and 0100, the root `.gitignore`.
- GitHub: `gh repo view` of the repo (`visibility` `PUBLIC`).
- Trials, in scratch under the job folder of this session: T1 (a background session of
  `haiku` with a logging `Stop` hook, removed after with `claude rm`); the prototype of
  the record on six planted inputs; the board command and the watch under `zsh` and
  `bash`; the view of the ledger on planted ledgers; the notice of a background command.

Not verified:

- Whether `/bg`, or a restart of the process, starts a turn of the coordinator by itself:
  the notice of a stopped watch at 18:35:05 came with the next message of the user, so
  that evidence does not settle it. The design no longer depends on it.
- Whether a local background session counts as unattended for the time limit of
  background commands: `tools-reference.md`:208 names `-p`, the Agent SDK, CI and cloud
  sessions.
- How the board judges `state`, and that it marks an API error `blocked` or `failed`.
- The three notices of an idle session for a session that only waited: not reproduced.
- That two appends of one short line each never interleave.
- That the hooks of `lane.md` load in a real lane: documented by the trust of a
  worktree; the trial is the user's, at increment 1.
- How `experimental.monitors` with `on-skill-invoke` treats a project skill.
