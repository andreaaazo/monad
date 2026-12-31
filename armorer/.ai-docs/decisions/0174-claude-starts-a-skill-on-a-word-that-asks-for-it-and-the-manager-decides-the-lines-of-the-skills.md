<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0174. Claude starts a skill on a word that asks for it, and the manager decides the lines of the skills

- Status: Accepted
- Date: 2026-12-31
- Area: `.claude/skills`
- Decided by: user

## Context

- The user, that day: "cosi puoi eseguire le skills anche tu"; and on the lines: "le aggiungi tu, e decidi tu".
- Every skill had `disable-model-invocation: true`: "Claude can't invoke the skill on its own" (`https://code.claude.com/docs/en/skills.md`), and a subagent preloads nothing, in silence (trial, Claude Code 2.1.358).
- This ADR wins on ADR 0001, "each skill started by the user" and "improves only on the user's yes"; and on ADR 0173, "which end at their commit": now at that of the last skill it lets them run.

## Drivers

1. Works go on while the user is away.
2. A skill starts only on the word of who may give it.
3. No author judges its own work (ADR 0001).

## Options

| Option | Driver 1 | Driver 2 | Driver 3 |
| --- | --- | --- | --- |
| Status quo: the mark on each | a session for each step | by the tool | by the tool |
| **No mark, a rule in `CLAUDE.md` and `AGENTS.md`** (chosen) | yes | by words | by words |
| The mark on what judges or ships, too | yes | in part by the tool | by the tool |
| No mark, a deny rule `Skill(<name>)` | as the status quo | by the tool | by the tool |

## Decision

- Chosen: "The skills" of `CLAUDE.md` and `AGENTS.md`. `/manager-gestisci` keeps the mark: it gives the right to push.
- What the manager decides, and what the user alone: "What Claude applies alone" of `.ai-docs/skills/learning.md`.
- No session starts a review or a crit of its own work, nor, when the manager runs it, `/consegna`, which writes in the checkout of the user.
- The brief that starts a session names its manager: a message alone starts nothing (ADR 0173, driver 2).
- A description holds 250 characters: by `/context`, the skills take 8k tokens of each session, 10k with the old ones, 6.4k with the mark; past 10k, 1% of the context, Claude Code drops some.
- Codex follows with no file: `allow_implicit_invocation` is true by default (`openai_yaml.md` of `rust-v0.178.0`), so only `/manager-gestisci` keeps its `agents/openai.yaml`.
- Why it wins: on driver 1, with every skill at the user's word. It loses the refusal of the tool, accepted: none of them pushes.
- Details: `.ai-docs/skills.md`.

## Rejected

| Option | Loses on | Would win if |
| --- | --- | --- |
| Status quo | driver 1 | each step needed the user |
| The mark on what judges or ships | "fai la revisione" would be refused | the rule failed there |
| A deny rule | driver 1, and no setting is allowed (ADR 0001) | it told the manager's sessions apart |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A request that a skill only covers starts it | "in doubt, name it and wait" | three trials with `claude -p`, and twelve in monados on the same rule: each case ended as written |
| The manager weakens a bar | its report names each line | a hope |

## Confirmation

- None: no check reads a skill.

## Critique

- One critic, normal level: 6 important, 2 minor, all accepted. The strongest: a yes started a review in the session that made the work; the exceptions now hold in every case.

## Consequences

- A session that goes on holds more context.
