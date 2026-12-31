<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Under Codex

How the harness runs under Codex beside Claude Code: one text of each rule, each skill and
each critic, read by both (the user decided, ADR 0001). Read on 2026-12-19, with Codex CLI
0.178.0 and Claude Code 2.1.353; "Sources" names each page, file and trial.

## What each reads

| What | Claude Code | Codex |
| --- | --- | --- |
| The rules of every session | `CLAUDE.md` | `AGENTS.md`, its copy, byte for byte |
| A skill | `.claude/skills/<name>/` | `.agents/skills/<name>`, a link to that folder |
| A skill only the user starts, `/manager-gestisci` | `disable-model-invocation: true` in its front matter | `allow_implicit_invocation: false` in its `agents/openai.yaml`; true is the default, so no other skill has that file |
| A critic | `.claude/agents/<name>.md` | `.codex/agents/<name>.toml`, which sends it to that file |
| The effort of a critic | `effort: medium` | `model_reasoning_effort = "medium"` |

- `.agents/skills/` holds links only, and `.codex/agents/` only the lines that send a
  critic to its file: neither is a second text, and neither names `.ai-docs/` (ADR 0002).
- Codex needs no setting to find them, so the project has no `.codex/config.toml`. It
  reads `.agents/skills/` from the working directory up to the root of the repository,
  and `.codex/agents/` once the user trusts the project: untrusted, it skips `.codex/`,
  and a run has no critic.
- Codex follows a link to a folder, never a link to a file: each link is the folder of
  its skill.
- Codex ignores the keys of the front matter it does not know (`argument-hint`,
  `disable-model-invocation`, `disallowed-tools`), so a `SKILL.md` is one file for both.
  In the file of an agent an unknown key is an error, and Codex drops the agent.
- Claude Code reads no `.agents/skills/`, so no skill shows twice there.

## What the words of a skill mean there

The skills and the docs are written in the words of Claude Code. Under Codex, read:

| In a skill or a doc | Under Codex |
| --- | --- |
| `/name <argument>` | `$name <argument>`, in the message of the user |
| `$ARGUMENTS` | what the user wrote after the name of the skill: Codex does not replace it |
| `AskUserQuestion` | the tool of Codex that asks the user, or the reply itself; then wait for the answer |
| a `critic` or `critic-visivo` subagent | the agent of that name, spawned with `fork_turns` set to `"none"` |
| a `Plan` or `general-purpose` subagent | the built-in agent `default`, spawned the same way, with the same brief |
| in the background | spawn, go on, and wait for the reply before the verdict |
| `Read`, `Grep`, `Glob`, `Bash` | the shell of Codex |
| `WebSearch` | the web search of Codex, which finds where a source lives and never stands for it |
| the worktree of the work, made or entered | `git worktree add .claude/worktrees/<work>` from the default branch, or that folder when it exists: the session works there |
| `WebFetch` | nothing: `.ai-docs/sources.md` stands as written |

## What does not hold there

- An empty context is not the default. A spawned agent sees the conversation of its parent
  unless it is spawned with `fork_turns` set to `"none"`; under Claude Code a subagent
  gets its brief only. A critic of Codex that sees that conversation says so in its first
  line.
- A critic is read-only by words only: the file of an agent cannot narrow the sandbox or
  the approvals it inherits. Under Claude Code its `tools` are an allowlist
  (`.ai-docs/critique.md`).
- The effort of a critic holds only on a spawn with `fork_turns` set to `"none"`: a fork
  of the whole conversation inherits the model and the effort of its parent.
- `disallowed-tools: WebFetch` has no counterpart: the rule holds by words.
- `/manager-gestisci` runs under Claude Code alone: it lists, starts, writes to and closes
  the sessions with the commands of Claude Code. Under Codex, stop and say so.
- Three subagents at once is also what Codex allows with no setting: four slots, the
  primary agent included.

## Keeping it in line

- A new skill: its folder in `.claude/skills/`, and its link in `.agents/skills/`, relative,
  as `../../.claude/skills/<name>`.
- A new critic: its file in `.claude/agents/` and its file in `.codex/agents/`, with the
  same name and the same description; its text lives in the first only.
- A copy of the project keeps the links, as `cp -a` does. A copy that drops them leaves
  Codex with no skill; one that follows them makes a second text of each.

## Sources

- `https://learn.chatgpt.com/docs/build-skills.md`: "How ChatGPT and Codex use skills",
  "Where Codex loads local skills", "Optional metadata".
- `https://learn.chatgpt.com/docs/agent-configuration/subagents.md`: "Orchestration and
  thread controls", "Approvals and sandbox controls", "Custom agents".
- `https://learn.chatgpt.com/docs/config-file/config-basic.md`: the project config and
  the trust of a project.
- `https://learn.chatgpt.com/docs/agent-configuration/agents-md.md`: how `AGENTS.md` is
  found, 32 KiB at most.
- `https://github.com/openai/codex` at the tag `rust-v0.178.0`, under `codex-rs/`:
  `skills/src/parser.rs` (the front matter), `ext/skills/src/loader/discovery.rs` (the
  links), `agent-roles/src/agent_role_config.rs` (the file of an agent),
  `skills/src/assets/samples/skill-creator/references/openai_yaml.md` (the policy).
- `https://code.claude.com/docs/en/skills.md`, "Where skills live".
- Trials in a scratch copy, with a home of Codex of its own that trusts it:
  - `codex debug prompt-input` shows `AGENTS.md` and, in the list of skills, each of the
    project but `/manager-gestisci` (again on 2026-12-31, with 0.160.0). The text it renders
    for the agents names `fork_turns` and the four slots.
  - `codex app-server`, on the start of a thread, warns of no agent; with an unknown key
    in `.codex/agents/critic.toml` it warns "Ignoring malformed agent role definition".

## Open points

- No run called the model: a skill started with `$name`, and a critic spawned by a skill,
  are read in the pages above and not tried.
- Whether the other surfaces of Codex (its extension, its application, its hosted
  environment) read `.agents/skills/` and `.codex/agents/` as the CLI does is read in the
  pages above and not tried.
