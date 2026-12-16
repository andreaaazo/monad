<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The coordinator

A part of `claude_docs/skills.md`: how the agent `lead` runs, what holds it to its
routes, and the test of them. Its doc covers `.claude/agents/lead.md`, `.claude/hooks/`,
`.claude/skills/lead-coordina/` and `.claude/settings.json`. The decision behind it is
ADR 0103. Every fact of Claude Code here was read in `code.claude.com/docs/en/` on
2026-12-16, under the page and section named, for Claude Code 2.1.348 on the PC, and
for 2.1.349 on the hook of `AskUserQuestion`.

## How it runs

`claude` opened in `monados/` starts the agent `lead` as its main session, by the one
setting of `.claude/settings.json` (ADR 0103).

- `lead` has an empty body, so the session keeps the system prompt of Claude Code ("an
  empty `prompt` … the session's system prompt is left unchanged", `sub-agents.md`).
  Its `tools` hold for the whole session, with no `Edit`, `Write` or subagent: a search
  its sources do not answer goes to a skill, not to an `Explore`. Its `initialPrompt`,
  `/lead-coordina`, gives it the role, and "commands and skills are processed" there,
  prepended to what the user types (`sub-agents.md`, "Frontmatter reference").
- `ToolSearch` is in its `tools` because it "searches for and loads deferred tools"
  (`tools-reference.md`): `Monitor`, `SendMessage` and `TaskStop` came deferred in a
  session of Claude Code 2.1.350 on the PC on 2026-12-17, and a deferred tool cannot be
  called before it is loaded. `Skill` has no use that the docs show: a skill named at the
  start of a message "runs directly" (`skills.md`, "Where you write the skill's name"),
  where `initialPrompt` puts `/lead-coordina`. It widens what `lead` can do:
  `disable-model-invocation: true` stops Claude only "on its own", and a skill named after
  plain text in a message of the user "counts as your permission for that message" (the
  same page, its table of invocation and that section), so through `Skill` the
  coordinator could run a skill of the repo in its own conversation, under its tools and
  hooks, which cannot write the report, against its routes. It stays until a trial shows
  that `initialPrompt` runs without it (see "Open points").
- Its routes are the table of "A request" of `/lead-coordina`, the one source: this doc
  names it and never copies it. The same skill holds its sources, its cap of four
  commands on each message of the user, the lists of its start and of a lane event, and
  every command it runs, whole, in its `bash` fences.
- It does not run the skills in its own conversation: `disable-model-invocation` forbids
  it, and keeps it free; nor in a subagent, since a skill with that field cannot be
  preloaded ("Preload skills into subagents", `sub-agents.md`). It dispatches each one
  as the first prompt of a background session, where "skills … are sent to a new
  background session as its first prompt" (`agent-view.md`, "Dispatch new agents"): a
  whole session, whose subagents, `effort` and report work as when the user starts it.
  It starts that session with `env -C`, since `claude` has no option for its folder and
  the hook denies `cd`.
- It follows each session with `claude agents --json --all`, "the supported way to read
  session state from … another Claude session that supervises background work"
  (`agent-view.md`, "Read session state from a script"), polled by a `Monitor` whose
  loop prints the board when it changes. Not the notice of an idle session: it comes
  when a session "finished a turn with nothing queued" (`cross-session-messaging.md`,
  "Get a notice when another session goes idle"), so a lane `blocked` on a question in
  the middle of a turn would wait unseen.
- It steers a lane with a message, which "can't approve anything" and in which
  "commands don't run" (`cross-session-messaging.md`, "How a session treats an incoming
  message"): the next skill is always a new session in the same lane, and a permission
  or a question of a lane is always the user's.
- A second coordinator is easy to open: `claude` in another terminal, `claude --bg`, or
  a prompt of agent view, which takes its agent from the setting (`agent-view.md`,
  "Dispatch defaults"), each in `monados/` with no `--agent lane`. The coordinator
  tells the user when it sees another session there.
- Not agent teams, nor projects of claude.ai: why, in ADR 0103.

## What holds it

Words did not hold it: on 2026-12-16 it designed, stated causes it had not read, and ran
11 commands of its own to give the steps of a commit
(`claude_docs/reports/incidents/2026-12-16-coordinator-did-the-work-of-its-skills.md`).
Three hooks in the frontmatter of `lead.md` now do, the only hooks of monados (ADR 0103).

- The `PreToolUse` hook runs `.claude/hooks/lead-allowlist` on each call of `Bash`,
  `Read`, `Grep` and `Glob`, before it runs. A `Bash` matcher also gets each command of
  `Monitor` as a call of `Bash`, where a deny holds and an allow has no effect
  (`hooks.md`, "Match Monitor commands"), and the hook of a main-session agent covers the
  calls of its subagents (trial 4 of the incident). The hook exits 2 to deny, with its
  reason on stderr, which Claude Code shows to the coordinator; `onFailure: block` turns
  any other failure of its own (it cannot start, an exit other than 0 or 2, a timeout)
  into a block too (`hooks.md`, "Exit code output" and "Block the action when a hook
  fails"), so it fails closed.
- The allowlist takes each command whole: one of the exact commands of the skill, or one
  of its anchored patterns, with a lane and a session name in `[a-z0-9-]`, a skill that
  exists and is not `/lead-coordina`, and arguments with no `"`, `$`, backtick,
  backslash or `!`, so nothing in them expands inside the double quotes. A control
  character, so a second line, denies the call. It starts no session in the main
  checkout, for now: a background session there writes nothing until it moves into a
  worktree of its own (`agent-view.md`, "How file edits are isolated"), as its first
  run showed on 2026-12-16 (see "Open points").
- A read is resolved first, through `..` and links (`realpath --canonicalize-missing`),
  then allowed only under `claude_docs/`, as `CLAUDE.md`, under
  `monados/claude_docs/reports/` of a worktree of the root `.claude/worktrees/`, or
  under the folder where Claude Code saved a long output of this session, next to its
  transcript. `Grep` and `Glob` must name their path, and a pattern of `Glob` may not
  start with `/` or `~` nor hold `..`.
- It needs `jq`, pinned by the root `mise.toml`, and `CLAUDE_PROJECT_DIR`, set by Claude
  Code to `monados/` of the checkout; without either, every call is blocked.
- It reads its input with `cat`: Claude Code gives a hook its input on a socket, which
  `/dev/stdin` cannot open (a probe hook read `socket:[…]` as its descriptor 0 on
  2026-12-16), so a hook that read `/dev/stdin` blocked every call in the first run of
  the test below, while each manual trial, fed by a pipe, passed.
- A hook in the frontmatter of a project agent runs only once the folder is trusted, and
  the trust of a worktree is the one of the root of its repo; a session of `-p` is never
  trusted, while the agents of `--agents` run their hooks without it (`hooks.md`;
  `sub-agents.md`, "Hooks in subagent frontmatter"). So the hook holds in `claude`
  opened in `monados/` of the main checkout, trusted on the PC, and the test below loads
  `lead` through `--agents`.
- The `Stop` hook is a prompt (`hooks.md`, "Prompt-based hooks"): at the end of each
  turn, `claude-sonnet-5-5` judges the last reply against six rules taken from the table
  of routes: no delivery, no design, no verdict of its own, no claim outside its
  sources, no request left without a route, no session over the cap. On a breach it
  answers `ok: false` with the rule, the part to withdraw and the skill, which Claude
  Code feeds back while the turn goes on; it passes when `stop_hook_active` is set, so
  it sends a reply back once (`hooks.md`, "Response schema"). Its catches are the lines
  "Stop hook feedback" of the transcripts of `lead`, counted beside its row of
  "Escapes".
- It reads only `last_assistant_message`, "the text content of Claude's final response"
  (`hooks.md`): a text written before a call of the same turn passed it unseen in a
  trial of 2026-12-16, so the bar puts the reply after the last call. It reads no
  question of `AskUserQuestion`, which the hook on that tool reads, and no board, so its
  rule on the cap sees only what the reply says. A prompt hook takes no `onFailure`
  (`hooks.md`, "Block the action when a hook fails"): when it errs or times out, the
  turn ends unchecked.
- Its model is `claude-sonnet-5-5`, at about $0.024 a check against $0.003 on
  `claude-haiku-5-5` (the user decided, 2026-12-16): in the detection of that day the
  smaller model sent back three right replies of nine, one in each of ten runs, where
  `claude-sonnet-5-5` sent back none and caught the same six, for two seconds more a
  turn (the report of its implementation).
- Four phrases of its rules come from false alarms of the first model in that test: rule
  1 says that naming `/consegna` or `/revisiona` for the user to start is a route, since
  it sent back that route, and the coordinator withdrew it; rule 2 says that what a
  dispatched skill was asked is not a design, since it sent back the constraints passed
  to `/progetta`; rule 4 counts `/lead-coordina` as a source, since it sent back a fact
  that the skill states; rule 6 counts the sessions that ran before the new one, since
  it took a third session for a fourth. Rule 6 also names an offer to start a session,
  since `claude-sonnet-5-5` let the offer of `073322` pass in two runs of five.
- The hook on `AskUserQuestion` is a `PreToolUse` prompt, on `claude-sonnet-5-5` too
  (the user decided, 2026-12-16): before the user sees a call, it judges each question,
  its header, and the label and the description of each option against the same six
  rules. `lead.md` holds the rules word for word in both prompts, from "1." to the end,
  since only the framing differs, and a YAML alias stands for a whole node, "a
  previously serialized node", so it cannot join a framing to shared rules (YAML 1.2.2,
  section 7.1, read on 2026-12-16). On a breach it denies the call, and
  `continueOnBlock: true` gives the reason to the coordinator as the error of the tool,
  so the turn goes on and the coordinator asks again or dispatches; without it the turn
  would end on a warning line (`hooks.md`, "Response schema"). Its catches are the
  errors `PreToolUse:AskUserQuestion hook error:` of the transcripts of `lead`, which
  quote the prompt, then the reason. Like the `Stop` hook it takes no `onFailure`: on an
  error or a timeout the question reaches the user unchecked.
- A trial in scratch showed it on 2.1.349, on 2026-12-16, with a permission host of its
  own, since `-p` offers `AskUserQuestion` only with one (`hooks.md`, "Tools that require
  user interaction"): of six questions, one run each, the three with a design, a cause
  and a commit header of its own were denied with rules 2, 4 and 1 and their skills, and
  the three right ones, which skill, and the "To decide" of a report with and without
  its path, reached the host; about $0.005 of `claude-sonnet-5-5` a question (the report
  of its implementation, `-2`). Six runs measure no rate of false denials.
- `claude_docs/checks` fails when a hook is anywhere in `.claude/` but `lead.md`, when
  the keys and values of the three differ from these, their models included, when either
  prompt holds no `$ARGUMENTS`, when the rules of the two prompts, from "1." to the end,
  differ by a word, when `.claude/hooks/` holds anything but the allowlist, when
  the allowlist gives a wrong verdict on its fixed table of commands and reads, when it
  reads `/dev/stdin`, and when a command in a `bash` fence of `/lead-coordina` is denied.

## The gate on its definition

- At its start the coordinator reads `git status --short --branch` of its own files: it
  runs from a reviewed definition only on `main`, not ahead of `origin/main`, with its
  files as `main` holds them. `origin/main`, because on 2026-12-16 the local `main` held
  a commit that no one reviewed. Otherwise it routes only to `/consegna` and
  `/revisiona`, until its files reach `main` through a pull request.
- So a change to the coordinator ships through its lane and its review before the user
  opens `claude` on it, as "How a skill changes" says.

## The test of its routes

- `claude_docs/evals/lead-coordina/` runs the coordinator on recorded requests of the
  incident, each five times, and its `Stop` hook on recorded replies, as its README
  says. It ran red, and green in part, on 2026-12-16, and is never run whole after that:
  the user judges the coordinator by using it, and a part of the test runs only when the
  user asks (the user decided, 2026-12-16).

## Open points

- The route of the main checkout: the user said yes to it on 2026-12-16 (To decide 3 of
  the incident), and it stopped on the isolation of a background session, which left the
  report of a `/revisiona` started there in its job folder
  (`claude_docs/reports/reviews/2026-12-16-implementation-coordinator-did-the-work-of-its-skills.md`).
  The design that follows in the lane of `.claude/skills/` takes it up; the answer of the
  user stands until then, and the description of `lane.md` ("in a worktree") waits for it.
- The end of a lane has no signal it can trust: on 2026-12-16 a session of the lane `ci`
  wrote its final reply at 19:10:52, and its turn closed at 19:10:54 (its transcript in
  `~/.claude/projects/`, `0382f7dd-5022-42a0-9091-825d28197962.jsonl`, read with `jq` on
  2026-12-17), and the board still gave it `working` at 19:28, so the monitor of
  "Watching the lanes", which prints a change of `state`, showed nothing, and the
  coordinator waited for the user; earlier that day the notice of an idle session
  came three times for a lane that only waited for its runs in the background (reported
  by `lead`, row of "Escapes" of `skills.md`). Which signal marks the end of a turn, and
  who moves the queue on while the coordinator is idle, is for the design of the queue,
  `claude_docs/reports/designs/2026-12-16-durable-queue.md` of the lane `queue`, with the
  answers of the user in "Open points" of `skills.md`; the loop is fixed by the
  allowlist, so a new one changes the hook and its table too.
- `Skill` in the `tools` of `lead` ("How it runs") lets the coordinator run a skill named
  after plain text, against its routes, for no use the docs show; only a trial in a real
  session shows that `initialPrompt` still loads `/lead-coordina` without it, and its
  removal waits for that trial.
- The test runs `lead` through `--agents`, not as the project agent of a trusted folder:
  the trial in a real session, by the user, is the only proof that the hook loads there,
  and the report of its implementation says how to run it.
- The prompts of the two hooks are a model: their misses and false alarms on real
  replies are counted by "Escapes" alone, since the test runs only in part, when the user
  asks.
- The check holds the rules of the two prompts only to each other: the framing of either,
  the guard of `stop_hook_active` included, changes with no fault, since a copy of it in
  the check would be a second source (principle 9).
