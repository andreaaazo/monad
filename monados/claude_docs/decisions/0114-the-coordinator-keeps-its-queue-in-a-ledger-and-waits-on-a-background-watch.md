<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0114. The coordinator keeps its queue in a ledger, the root `.claude/queue`, appended only by four pinned commands, and waits on a background watch that ends at the first change of the board or of an end record

- Status: Accepted
- Date: 2026-12-17
- Area: `claude_docs`
- Decided by: user

## Context

- The user, on 2026-12-16: "per la coda dove sta la coda? è scritta da qualche parte? e
  se ti scade la sessione viene persa la coda. inoltre come fai a chiamarla? non puoi
  perché sei fermo." The queue and the answers that waited for a later lane lived only
  in the conversation of the coordinator, which a new `claude` does not keep; its
  `Monitor` stopped on `/bg` and ended within 30 minutes; an open question held back
  every event for eight and a half hours.
- The design, its options and its critique:
  `claude_docs/reports/designs/2026-12-16-durable-queue.md`, choices 1, 3, 4 and 5. The
  user answered its "To decide" 1 yes, as recommended, on 2026-12-17: a narrow exception
  to "edits nothing". This ADR comes with its increment 2.
- It changes three lines of Q5 of ADR 0103, which stays in force, by the rule of "When
  to write what" of `claude_docs/README.md` for one line of a decision changed (the user
  decided, 2026-12-17): the coordinator "watches the board with a `Monitor`" becomes the
  watch, and `Monitor` leaves its tools; "it edits nothing" becomes nothing but its
  queue, by four commands; "a fourth request waits in a queue" becomes a line of it.
- The review of the lane (`claude_docs/reports/reviews/2026-12-17-lane-self-improve.md`,
  finding 1) found that the view hid an item started and never dispatched, the crash the
  ledger is for: it now shows the last `start` of each session name.

## Drivers

1. Durable across the end of any session, from principle 11: the problem itself.
2. One source and one owner, from principles 9 and 12.
3. The smallest surface, from principles 10 and 16.
4. Robust to the loss of the watch, `/bg` and a restart included, from principle 11.
5. No tokens while nothing changes, from principle 18.

The user's choices are constraints: the coordinator edits nothing but what the user
allows (ADR 0103, Q5); one key in `.claude/settings.json` (Q4); the hooks the user lifted.

## Options

| Option | Durable | One owner | Surface | Robust | Quiet |
| --- | --- | --- | --- | --- | --- |
| Status quo: the conversation, and a `Monitor` on the board | no: a new `claude` starts empty | yes, but unseen once the session ends | none | no: a monitor stops on `/bg` (`agent-view.md`, "What carries over when you background") and ends within 30 minutes | yes |
| A ledger appended by four pinned commands, read by one view; a background command that ends at the first change | yes: a file outside every session store | yes: one file, one writer, the state computed by the view | one ignored file, seven commands of the allowlist | yes: a background shell command carries over `/bg` (the same section), with no time limit in a local session (`tools-reference.md`) | yes: the shell polls |
| A tracked file, written by a session of a lane | once committed | no: the backlog ADR 0103 rejects, and live state through pull requests | a session per change | yes | yes |
| The task list of Claude Code, shared by `CLAUDE_CODE_TASK_LIST_ID` | until `cleanupPeriodDays` | no: the `env` of the settings reaches every lane | a key of the settings, against Q4 | yes | yes |
| A scheduled task of the session, `CronCreate` | no, for the queue | yes | a tool of `lead` | yes, until 30 days | no: a turn per firing |

## Decision

- Chosen: the ledger, the root `.claude/queue`, ignored by git: `queue <lane> <after>
  /<skill> <arguments>`, `start <n> <name>`, `drop <n> <reason>` and `seen <id> <ended>`,
  each appended by a command the allowlist pins whole, and read by one view, an `awk`
  that prints the open items, the last `start` of each session name with its item until
  the `drop` of that item, and the last `seen` of each session. A pending answer
  lives in the line of the step that applies it. The board command joins
  `claude agents --json --all` with the end records of ADR 0113; the watch runs it every
  30 s in the background and ends at the first change with status 0, or with 1 when the
  board fails, its text once in the allowlist, allowed only with `run_in_background`.
  While a session of a lane runs or an item could start, the coordinator asks in its
  reply, not in an open dialog. Closed, nothing
  advances, and its next start catches up; to step away, the user moves it with `/bg`.
- Why it wins: the only option durable from the first second and owned by the session
  that decides the order, with nothing new in a session, a setting or a pull request;
  the only watch that survives `/bg` and a restart. It loses on "edits nothing", which
  the user lifted for this file, and on a launch of the watch at each event, which ADR
  0115 holds by a hook.
- Details: `claude_docs/skills/coordinator.md`, "The queue and the watch"; the commands
  in `.claude/skills/lead-coordina/SKILL.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | durable, robust | a new `claude` starts empty; a monitor stops on `/bg` | the coordinator never ended |
| A tracked file | one owner | the backlog of ADR 0103, Q1; a queue changes in minutes, a pull request in hours | the queue had to travel to another machine |
| The task list | one owner, a constraint | the `env` of the settings reaches every lane, and Q4 allows one key | Claude Code scoped a task list to one agent |
| A scheduled task | quiet | a turn per firing, changed or not | a turn of the coordinator cost little |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A line breaks the view or runs as shell | only the pinned commands write it, with no `"`, `$`, backtick, backslash, `!` or control character in their text | the table of the allowlist: `$(…)`, `;`, `>` for `>>`, another file, a word for a number, a time that is no time, a skill that does not exist, all denied |
| The file is deleted | the start says "no queue file: empty, or lost", never "empty"; no task runs `git clean` | the case of the missing file in the table of the view |
| The ledger grows without end | the view prints only the open items, the last `start` of each session name and the last `seen` of each session, so it grows by a line per name and per session handled, not per event | the table of the view |
| An end handled twice, or a step started twice, after a restart | `seen` for each end handled; a `queue` and a `start` line before each dispatch; a started item with no session of its name started after its `start` line goes to the user, since the board keeps ended sessions under the same names; the view shows its `start` line with its item, until a `drop` settles it or follows its session out of the board | the table of the view, with an item started and never dropped, and `started` in the table of the board; that the coordinator follows the order, and starts nothing in the lane of an unsettled item, is held by words, a hope |
| The board fails, and a watch launched again ends at once, a turn each time | the watch ends with 1 on a failed board, at its start or later; after any status but 0 the coordinator reads the board before it launches another, and tells the user when it fails | the table of the board and the watch in `claude_docs/checks`; the rule of the skill, a hope |
| A stray record hides the end of a lane | the board reads each record with its own `jq` | the table of the board: two records with no final newline and one cut short |
| A change of any session of the PC ends the watch, other projects included (`agent-view.md`, "List sessions as JSON") | none yet: on 2026-12-17 all 43 sessions of the board were of this repo | an open point of `claude_docs/skills/coordinator.md`, until a measure of those turns |
| A session moved with `/bg` counts as unattended, and its background commands stop after 30 minutes (`tools-reference.md`) | a watch so stopped ends with a status but 0, and is launched again once the board answers | the docs do not say; the first real coordinator after the merge, a hope |
| The coordinator replies before it writes the line | the rule of `/lead-coordina` | none by code: a hope |
| A change between two watches goes unseen | the new watch starts before the coordinator reads the board | the order is a rule of the skill: a hope |
| The watch is a background command in `-p`, which waits for it | the test of the routes, which runs `-p`, is not valid until `/progetta` settles it | an open point of `claude_docs/skills/coordinator.md`; `headless.md`, "Background tasks at exit" |
| Two coordinators append at once | the start tells the user of a second coordinator; a short append is one write | the rule of the start; that two appends never interleave is inferred, a hope |

## Confirmation

- `claude_docs/checks`: the table of the allowlist, which allows the four lines and the
  watch only in the background, and denies their variants, the old loop and the board
  alone; each command of the `bash` fences of `/lead-coordina` allowed; the view, run on
  a planted ledger, and on a missing one; the board command on planted records; the
  watch on a board that fails at once and on one that fails later.

## Critique

- The critic of `claude_docs/reports/reviews/2026-12-17-implementation-durable-queue.md`,
  "Independent critique", attacked it: questions asked in the reply covered only "A
  result" (finding 1); the watch ended with 0 on a failed board, a turn each launch
  (finding 2); a board of every session of the PC ends the watch on any change (finding
  4); `/bg` may make the session unattended, with 30 minutes for a background command
  (finding 8); names reused on the board (finding 9). Each accepted: the rule covers
  every question, the watch ends with 1 on a failure and the coordinator reads the
  board first, `started` on the board, and the scope and the time limit as risks and
  open points. The test of the routes under `-p` (finding 5) goes to the user. Its
  runner-up, a scheduled task, stays rejected: a turn at each firing, and up to its
  period of delay against 30 s.
- The critic of
  `claude_docs/reports/reviews/2026-12-17-implementation-lane-self-improve.md`
  showed that the next `start` of one name hides a crashed one (finding 3): no item of a
  lane starts before the user settles it, by words. Its runner-up, a view keyed by item
  with the item in each `seen`, would hold it by code, for a wider command.

## Consequences

- The coordinator writes one file, outside `monados/`, that git ignores; its pending
  answers stay there and in the messages of the user. A question waits in a reply while
  work runs, repeated at the end of each reply. The test of the routes waits for a
  design of how it runs the watch.

## Revisit when

- Claude Code carries a monitor over `/bg`, scopes a task list to one agent, or runs an
  agent unattended with the hooks of a trusted folder.
