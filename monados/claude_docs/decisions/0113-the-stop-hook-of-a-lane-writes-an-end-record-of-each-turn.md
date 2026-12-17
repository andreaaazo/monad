<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0113. The `Stop` hook of a lane writes an end record of each turn that ends with nothing in flight, after its checks

- Status: Accepted
- Date: 2026-12-17
- Area: `claude_docs`
- Decided by: user

## Context

- The coordinator read the end of a lane from the `state` of the board: on 2026-12-16
  the session `0382f7dd` wrote its final reply at 19:10:52 and its turn closed at
  19:10:54, and the board still gave `working` at 19:28:30, so the coordinator waited
  for the user, 18 minutes ("Where each expectation holds" of the design).
- The design, its options and its critique:
  `claude_docs/reports/designs/2026-12-16-durable-queue.md`, choice 2. The user answered
  its "To decide" 2 yes, as recommended, on 2026-12-17: the `Stop` hook of `lane.md`,
  approved for the checks of ADR 0112, also writes the end record, in its one script,
  only when the checks let the turn end. This ADR comes with its increment 1.
- It changes no line of ADR 0112, whose "Consequences" already name the record.

## Drivers

1. Exact, from principle 11: no end while a lane waits for its own work, and no end
   missed when a turn ends.
2. A documented interface, from principles 8 and 15: what Claude Code documents for this
   distinction, not its internals.
3. No new surface, from principle 10.
4. Tested at the lowest level, from principle 4.

The user's choice is a constraint: no hook but those the user lifted (ADRs 0103, 0112).

## Options

| Option | Exact | Documented | Surface | Tested low |
| --- | --- | --- | --- | --- |
| Status quo: `state` on the board | no: `working` 18 minutes after the end, nothing in flight (verified, the transcript of `0382f7dd`) | the field is (`agent-view.md`); how it is judged is not | none | no: it is Claude Code's |
| The `Stop` hook of `lane.md` writes `$CLAUDE_JOB_DIR/tmp/turn-end.json` when `background_tasks` and `session_crons` are empty, after its checks | yes: the arrays "distinguish 'session is done' from 'session is paused waiting for background work'" (`hooks.md`, "Stop input"); T1 of the design showed them full, then empty | the input, the folder (`env-vars.md`, `CLAUDE_JOB_DIR`) and the advice to "write a file of its own" there (`agent-view.md`) | none: a part of the hook the user approved | eight planted inputs in `claude_docs/checks` |
| A second `Stop` hook in `lane.md` for the record | no: the hooks of one event "run in parallel" (`hooks.md`), so it would mark as ended a turn the checks send back | yes | a hook more | yes |
| The notice of an idle session | no: it comes when a turn ends "with nothing queued" (`cross-session-messaging.md`), a pause included | yes | a call per session per turn | no |
| The last `end_turn` of the transcript | no: the same false end on a pause | no: the transcript is not an interface | a parser | on fixtures |

## Decision

- Chosen: the record, written by `.claude/hooks/lane-stop` after its checks. It holds
  `session`, `lane`, `ended` and `tasks`, `none`, or `unknown` when an array is missing,
  and no text of the reply. It is written whole to a temporary file and renamed, so no
  reader sees half of it; none is written outside a lane, without `CLAUDE_JOB_DIR`, or
  while either array holds work. On `stop_hook_active` the checks are skipped and the
  record is written, since that turn ends.
- Why it wins: it is the one signal Claude Code documents for this distinction, written
  by the session itself where the docs advise, with no hook more. It loses on coupling:
  it shares the script of the checks, so the order of the two parts matters, and the
  record comes last.
- Details: `claude_docs/skills/coordinator.md`, "The queue and the watch", and
  `claude_docs/skills/learning.md`, "The hook of the lanes".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | exact | the 18 minutes of `0382f7dd` | Claude Code documented `state` as set from the same arrays at the end of a turn |
| A second hook | exact | `hooks.md`: the hooks of one event run in parallel | Claude Code ran the hooks of one event in order |
| The notice of an idle session | exact | `cross-session-messaging.md`: a pause counts | it carried the two arrays |
| The transcript | documented | its format is internal | never |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| An update of Claude Code drops the arrays, and a pause reads as an end | `tasks` `unknown`, shown by the board command, on which the coordinator asks | the case "the arrays absent" of the table of the record |
| A record while work runs | none while either array holds an entry | the cases "a shell running" and "a wakeup scheduled" |
| A record for a turn the checks send back | the record comes after the checks, in the same script | the case "a fault of the checks", a stub that fails |
| The hook fails, and no record comes | an exit other than 0 or 2 is a non-blocking error (`hooks.md`, "Exit code output"); the board still shows `done`, on which the coordinator asks before it advances | the docs; the rule of `/lead-coordina` holds by words, a hope |
| An interrupt or an error of the API ends the turn | no `Stop` comes then (`hooks.md`, "Stop"): `blocked` or `failed` on the board stay the signal | documented; that the board sets them on an error of the API is not verified, a hope |
| The hooks of a project agent need the folder trusted | a worktree is trusted with its repo | the first turn of a real lane after the merge; until then, a hope |

## Confirmation

- `claude_docs/checks` runs `.claude/hooks/lane-stop` on eight planted inputs, with a stub
  of the checks, and fails when a record appears with work in flight, after a block, in
  the main checkout or without `CLAUDE_JOB_DIR`, or is missing or malformed at an end.

## Critique

- The critic of `claude_docs/reports/reviews/2026-12-17-implementation-durable-queue.md`,
  "Independent critique", found the record right as it is: written after the checks,
  renamed whole, and none in the main checkout or without `CLAUDE_JOB_DIR`. Its reader
  lost a record with no final newline, read by one `jq` with the next one (finding 3),
  accepted: the board reads each record with its own `jq`, under `CLAUDE_CONFIG_DIR`
  when it is set (finding 10).

## Consequences

- Each turn of a lane in the background leaves one small file in its job folder, which
  goes with the session; the coordinator reads the job folders, under
  `CLAUDE_CONFIG_DIR` or else `~/.claude`, through its board command.

## Revisit when

- Claude Code documents an end of turn on the board, or drops `background_tasks` and
  `session_crons` from the `Stop` input.
