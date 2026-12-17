<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0115. A fourth hook of `lead.md`, a `Stop` command, sends a turn back once when a session of a lane needs the watch and none runs

- Status: Accepted
- Date: 2026-12-17
- Area: `claude_docs`
- Decided by: user

## Context

- The watch of ADR 0114 ends at every change, so the coordinator must launch it again
  after every event; on 2026-12-16 its `Monitor` was armed again by words, and a watch
  that dies unseen leaves every lane waiting for the user.
- The design, its options and its critique:
  `claude_docs/reports/designs/2026-12-16-durable-queue.md`, choice 3 and its "To decide"
  3, which the user answered yes, as recommended, on 2026-12-17. This ADR comes with its
  increment 3.
- It changes two lines of ADR 0103, which stays in force, by the rule of "When to write
  what" of `claude_docs/README.md` for one line of a decision changed (the user decided,
  2026-12-17): "no hook but the three of Q10" of Q2, as ADR 0112 did for the lane, and
  the three hooks of Q10, now four.

## Drivers

1. Fail fast, fail loud, from principle 11: a turn that leaves a lane unwatched does not
   end silently.
2. Verifiable and deterministic, from the design characteristics: a script reads the
   board and the input, not a model.
3. Essential only, from principle 10: one call of the board a turn, about 0.1 s.

The user's choice is a constraint: no hook but those the user lifted (ADRs 0103, 0112).

## Options

| Option | Fails loud | Deterministic | Essential |
| --- | --- | --- | --- |
| Status quo: the words of `/lead-coordina` | no: a missed launch shows only when the user asks | no | yes |
| A `Stop` hook of type command: blocks once when a session of a lane is `blocked`, or `working` with no end record, and no shell task of `background_tasks` runs the watch | yes, in the same turn | yes: the board, the records and the input | one call of the board a turn |
| A seventh rule in the two prompts of `lead.md` | yes, when the model sees it | no: a model judges, and it reads no board | the rules stay one text in two prompts |
| A scheduled task that launches the watch again | yes | yes | a turn per firing, against ADR 0114 |

## Decision

- Chosen: `.claude/hooks/lead-watch-guard`, the first `Stop` hook of `lead.md`, before its
  prompt. It reads the text of the watch from `.claude/hooks/lead-allowlist
  --print-watch`, compares it whole with the `command` of each shell task of
  `background_tasks`, which Claude Code caps at 1000 characters (`hooks.md`, "Stop
  input"), and reads the record of a session in `jobs/<id>/tmp/` of the config folder of
  Claude Code, `CLAUDE_CONFIG_DIR` or else `~/.claude`, checking its
  `session`. It passes on `stop_hook_active`; a failure of the board, of the allowlist,
  or an input with no `background_tasks`, blocks once with its message. It blocks by the
  JSON decision, as the hook of a lane, and takes no `onFailure`.
- Why it wins: it holds by code the one step of ADR 0114 that words held, and costs one
  call of the board. It loses on a hook more, which the user lifted.
- Details: `claude_docs/skills/coordinator.md`, "What holds it".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | fails loud | the `Monitor` of 2026-12-16 armed again by words | ten turns of a real coordinator never missed a launch |
| A seventh rule of the prompts | deterministic | a prompt reads the reply and the input, not the board (`claude_docs/skills/coordinator.md`) | the board were in the input of `Stop` |
| A scheduled task | essential | a turn per firing | a turn cost nothing |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| It loops | it passes when `stop_hook_active` is true; Claude Code caps the continuations at eight (`hooks.md`, "Stop") | the case "a second stop" of its table in `claude_docs/checks` |
| It blocks for a lane that needs no watch | only `blocked`, or `working` with no record of its own session; `done` and the main checkout pass | the cases of its table: a lane done, a session of the main checkout, a record of another session |
| The watch grows past 1000 characters, is clipped in the input, and never matches | `claude_docs/checks` fails on a watch over 1000 characters | that check |
| It fails open, silently | a failure of the board or of the allowlist, or no `background_tasks`, blocks once with its message | the cases "the board failing" and "no background_tasks" |
| A session `working` again after its record asks for no watch | the record says that a turn ended, not which | an open point of `claude_docs/skills/coordinator.md`; a hope |
| The hooks of a project agent need the folder trusted | the main checkout is trusted on the PC | the first real coordinator after the merge; until then, a hope |

## Confirmation

- `claude_docs/checks` fails when the hooks of `lead.md` differ from the four, when the
  guard is missing, not executable or reads `/dev/stdin`, when the watch passes 1000
  characters, and when the guard gives a wrong verdict on eleven planted boards, records
  and inputs, a shim of `claude`, a planted home and a planted `CLAUDE_CONFIG_DIR`.

## Critique

- The critic of `claude_docs/reports/reviews/2026-12-17-implementation-durable-queue.md`,
  "Independent critique", found the guard closed on every malformed board it tried. It
  asks for the watch for any session of a lane, while the skill stopped it when no
  session of the coordinator ran (finding 6), accepted: the skill keeps the watch for
  every session of a lane. It read records under `$HOME` alone (finding 10), accepted:
  it reads `CLAUDE_CONFIG_DIR` first, a case of its table.

## Consequences

- Each turn of the coordinator costs one call of the board; a turn that forgot the watch
  goes on once, to launch it.

## Revisit when

- Claude Code carries a monitor over `/bg` and a restart, or the guard blocks a turn that
  needed no watch in a real coordinator.
