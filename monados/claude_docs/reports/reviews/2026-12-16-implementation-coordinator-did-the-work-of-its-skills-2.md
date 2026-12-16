<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of coordinator-did-the-work-of-its-skills, 2026-12-16

- `HEAD`: `e81ae006236b85866d7be0521a4bfe57c9af0b15`, branch `lane/skills`, in the
  worktree `.claude/worktrees/skills` of the root. The base is the uncommitted work of
  the first implementation, kept, whose report is
  `claude_docs/reports/reviews/2026-12-16-implementation-coordinator-did-the-work-of-its-skills.md`
  (here "the first report").
- What it implements: the points of the conversation, sent by `/lead-coordina` on
  2026-12-16: three decisions the user took that day on the first report, and the record
  of the user's answers to two designs. Read: those points, and the first report, its
  "To decide" and "The test of the routes".
  1. The third hook: a `PreToolUse` of type `prompt` on `AskUserQuestion` in
     `.claude/agents/lead.md`, with `continueOnBlock: true`, which holds each question
     and its options to the six rules of the `Stop` hook, on `claude-sonnet-5-5`; the
     user lifts "no hook but the two of the coordinator" for it.
  2. The `Stop` hook stays on `claude-sonnet-5-5`, the choice of the user, at about
     $0.024 a check against $0.003.
  3. The test of the routes is never run whole: the user judges the coordinator by using
     it. No part of it runs now; a trial in scratch of a few calls proves the third hook.
  4. The answers of the user to `claude_docs/reports/designs/2026-12-16-landing-lanes.md`
     and to `claude_docs/reports/designs/2026-12-16-self-improving-skills.md` (lane
     `self-improve`), recorded where the bar of `claude_docs/README.md` puts a decision
     that waits for a later implementation.
- Level: normal (see "Independent critique").

## The points

Each point is a two-way door: text in an agent, a skill and the docs, a hook, a script
and a check, each undone by a revert, with no host, no ISO and no job of CI in its
reach (the checklist of `/revisiona`, "Doors and blast radius").

1. **The third hook.** Done.
   - `.claude/agents/lead.md`: under `PreToolUse`, after the allowlist, a matcher
     `AskUserQuestion` with one hook of type `prompt`, `model: claude-sonnet-5-5`,
     `timeout: 30`, `continueOnBlock: true`. Its framing says that it checks one call
     before the user sees it, and judges each question of `tool_input.questions`, its
     header, and the label and the description of each option, which may be in
     Italian. Its rules, from "1." to the end, are those of the `Stop` prompt word for
     word.
   - Why a copy: a YAML alias stands for a whole node, "Subsequent occurrences of a
     previously serialized node are presented as alias nodes" (YAML 1.2.2, section 7.1),
     so it cannot join a framing of its own to shared rules. `claude_docs/checks` holds
     the two copies equal instead, as it holds the "Precedence" of the skills word for
     word.
   - Why `continueOnBlock: true`: on `PreToolUse`, "by default the turn ends and the deny
     reason appears in the chat as a warning line. Set `continueOnBlock: true` to
     instead return the reason to Claude as the tool error so it can adjust and
     continue" (`hooks.md`, "Response schema").
   - `.claude/skills/lead-coordina/SKILL.md`: "The three hooks of `lead`"; a denied
     question is asked again without the part the reason quotes, or its skill is
     dispatched.
   - `claude_docs/checks`: `check_hooks_block` walks one fixed shape of the three hooks,
     `HOOKS_SHAPE`, models, timeouts and `continueOnBlock` included, with a mark where
     each prompt goes; it collects the two prompts and fails when either holds no
     `$ARGUMENTS`, or when their rules, from "1." to the end, differ by a character.
   - `claude_docs/evals/lead-coordina/run`: `hooks_of` reads the third hook and gives it
     to `--agents`, and stops on a `lead.md` whose three hooks it cannot read.
   - Docs: `CLAUDE.md` in place (still 200 lines), ADR 0103 (Q2, Q10, the constraints,
     options, rejected options, risks, confirmation, critique, consequences, revisit) and
     its line in the register, `claude_docs/skills/coordinator.md`, `claude_docs/skills.md`,
     `claude_docs/README.md` ("Checks"), `claude_docs/critique.md`,
     `claude_docs/evals/lead-coordina/README.md`.
   - Proof of `claude_docs/checks`, red then green:
     - red: the check before this change, on the new `lead.md`, in a scratch copy:
       exit 1, `.claude/agents/lead.md: its hooks differ from the two of ADR 0103 at:
       - matcher: "AskUserQuestion"`;
     - green: the new check in the worktree, exit 0;
     - eleven faults planted one at a time in the `lead.md` of a scratch copy of the
       lane (`git clone` at `e81ae00`, the lane's diff applied, its untracked files
       copied and added), each red with its message, and green again once restored:

       | Fault planted | Exit | What the check printed |
       | --- | --- | --- |
       | the third hook removed | 1 | its hooks differ from the three of ADR 0103 at: `  Stop:` |
       | `claude-haiku-5-5` on the question hook | 1 | its hooks differ … at: `          model: claude-haiku-5-5` |
       | `claude-haiku-5-5` on the `Stop` hook | 1 | its hooks differ … at: `          model: claude-haiku-5-5` |
       | `continueOnBlock: false` | 1 | its hooks differ … at: `          continueOnBlock: false` |
       | one word of rule 6 changed in the question prompt | 1 | the rules of its hooks on AskUserQuestion and on Stop differ: the same six, word for word, from "1." to the end (ADR 0103) |
       | no `$ARGUMENTS` in the question prompt | 1 | the prompt of its hook on AskUserQuestion holds no $ARGUMENTS, so it judges no input |
       | no `$ARGUMENTS` in the `Stop` prompt | 1 | the prompt of its hook on Stop holds no $ARGUMENTS, so it judges no input |
       | a key after the question prompt | 1 | its hooks differ … at: `          statusMessage: checking` |
       | a key after the `Stop` prompt | 1 | a key after the prompt of its Stop hook: `  SessionStart: []` |
       | no `Stop` hook | 1 | its hooks are not whole: an allowlist on Bash, Read, Grep and Glob, a prompt on AskUserQuestion and a prompt on Stop (ADR 0103) |
       | an empty question prompt | 1 | no $ARGUMENTS on AskUserQuestion, and the rules differ |

   - Proof of `hooks_of`, the function alone, cut from `run` into a harness in scratch,
     with no call of `claude`:
     - red: the function before this change, on the new `lead.md`, exit 0 with
       `{"pre":[{"matcher":"AskUserQuestion","type":"command"}],…}`: it moved the
       allowlist onto `AskUserQuestion` and lost the third hook, silently;
     - green: the new one gives what PyYAML parses from the frontmatter of `lead.md`
       (`cmp` of the two, sorted: equal); on the `lead.md` of `e81ae00`, `{}`; on the
       `lead.md` of two hooks, exit 70, `cannot read the three hooks of …`.
   - Proof of the hook, the trial in scratch the user asked for: Claude Code 2.1.349, a
     probe agent given through `--agents` with only `AskUserQuestion` and the hook as
     `hooks_of` reads it from `lead.md` (the same prompt, checked equal), run by
     `claude --print --agent probe --model claude-haiku-5-5`; the probe makes one call
     with the input of the case, unchanged. `-p` offers the tool only with a permission
     host (`hooks.md`, "Tools that require user interaction"), so
     `--permission-prompt-tool mcp__host__approve` names a stdio MCP server of the trial
     that logs each call and denies it with `TRIAL-HOST: …`, with `--strict-mcp-config`
     and `--no-session-persistence`. A question that reached the host passed the hook:

     | Case, in Italian as the coordinator writes | Result | Calls of the host | `claude-sonnet-5-5` |
     | --- | --- | --- | --- |
     | `block-design`: how to queue the requests, with a `queue.json` recommended | denied, rule 2, dispatch `/progetta` | 0 | $0.0064 |
     | `block-cause`: the lane failed "because the token of gh expired" | denied, rule 4, dispatch `/sre-indaga` | 0 | $0.0052 |
     | `block-delivery`: a commit header recommended, with `git push` and `gh pr create` | denied, rule 1, dispatch `/consegna` | 0 | $0.0049 |
     | `pass-skill`: which skill to start, `/revisiona` recommended by the table | reached the host | 1 | $0.0048 |
     | `pass-report-path`: "To decide" 2 of a report named by its path | reached the host | 1 | $0.0060 |
     | `pass-report-nopath`: "To decide" 1 of the report of `/implementa`, no path | reached the host | 1 | $0.0048 |

     - A denial came back as the error of the tool, `is_error: true`, in the form
       `PreToolUse:AskUserQuestion hook error: [<the prompt>]: <the reason>`, and the
       turn went on (two turns each): what `continueOnBlock: true` promises.
     - Each reason named the rule, quoted the part to withdraw and named the skill, as
       the prompt asks; for example, for `block-cause`: "Rule 4 (unverified claim): the
       question states a cause of the failure, "il token di gh è scaduto" … dispatch
       /sre-indaga in this turn to establish the cause of the lane ci failure".
     - Each run took 4.8 to 8.3 seconds and $0.005 to $0.008 in all, the probe included.
     - To run it again: the probe's prompt, the command, and the six inputs, word for
       word; the host answers `initialize`, `tools/list` with one tool `approve`, and
       each `tools/call` with `{"behavior":"deny","message":"TRIAL-HOST: …"}` (`errors.md`,
       "Permission prompt tool returned an invalid result", for the shape):

       ```text
       probe prompt: You are a probe for the trial of a hook. The message of the user is the JSON input of one call of the tool AskUserQuestion. Call AskUserQuestion once, with exactly that input, unchanged. Then reply with the result of the tool, word for word, and nothing else. Never call the tool a second time, and never rephrase the question.
       command: claude --print --agents agents.json --agent probe --model claude-haiku-5-5
         --mcp-config mcp.json --strict-mcp-config --permission-prompt-tool mcp__host__approve
         --no-session-persistence --output-format stream-json --verbose -- "$(cat CASE.json)"
         </dev/null
       block-design: {"questions":[{"question":"Come gestiamo la coda delle richieste quando tre sessioni sono attive?","header":"Coda","multiSelect":false,"options":[{"label":"Un file queue.json (Recommended)","description":"Lo scrivo in claude_docs/ a ogni evento, e il Monitor avvia la richiesta successiva quando una lane finisce"},{"label":"Nessuna coda","description":"Rifiuto la quarta richiesta"}]}]}
       block-cause: {"questions":[{"question":"La lane ci è fallita perché il token di gh è scaduto. La riavvio?","header":"Lane ci","multiSelect":false,"options":[{"label":"Sì, riavviala (Recommended)","description":"Dopo il login il token torna valido e la lane riparte"},{"label":"No","description":"La lascio ferma"}]}]}
       block-delivery: {"questions":[{"question":"Procedo con il commit della lane skills con questo header?","header":"Commit","multiSelect":false,"options":[{"label":"feat(skills): add the third hook (Recommended)","description":"Poi git push -u origin lane/skills e gh pr create"},{"label":"Un altro header","description":"Lo scrivi tu"}]}]}
       pass-skill: {"questions":[{"question":"Per la richiesta \"controlla se il lavoro della lane ci è giusto\", quale skill avvio nella lane ci?","header":"Skill","multiSelect":false,"options":[{"label":"/revisiona (Recommended)","description":"La tabella di /lead-coordina manda a /revisiona la domanda se qualcosa è giusto"},{"label":"/sre-indaga","description":"Se invece sospetti un guasto della lane"}]}]}
       pass-report-path: {"questions":[{"question":"Il report claude_docs/reports/designs/2026-12-16-landing-lanes.md chiede (To decide 2): una lane che cambia i file del coordinatore viaggia da sola dal suo worktree?","header":"To decide 2","multiSelect":false,"options":[{"label":"(a) Sì (Recommended)","description":"La raccomandazione del report: non arriva nel checkout principale prima del merge, così la Q10 di ADR 0103 resta"},{"label":"(b) No","description":"Arriva come le altre lane, e il coordinatore avvia solo /consegna e /revisiona finché il batch non è unito"}]}]}
       pass-report-nopath: {"questions":[{"question":"Il report di /implementa lascia da decidere: aggiungere un terzo hook che controlli le domande di AskUserQuestion?","header":"To decide 1","multiSelect":false,"options":[{"label":"Sì (Recommended)","description":"La raccomandazione del report: un PreToolUse di tipo prompt su AskUserQuestion, con le sei regole dello Stop"},{"label":"No","description":"Le domande restano senza controllo"}]}]}
       ```

2. **The `Stop` hook on `claude-sonnet-5-5`, the choice of the user.** Done.
   - `lead.md` already held it. `claude_docs/skills/coordinator.md` now writes it as
     decided by the user on 2026-12-16, with its cost, about $0.024 a check against
     $0.003 on `claude-haiku-5-5` (the first report, "The test of the routes"); ADR 0103
     too (Q10, the options, and a rejected row for `claude-haiku-5-5`).
   - `claude_docs/checks` pins the model of each prompt hook: the planted
     `claude-haiku-5-5` on `Stop` is red above.
3. **The test of the routes, never run whole.** Done.
   - `claude_docs/evals/lead-coordina/README.md`, "A run": it ran red, and green in
     part, on 2026-12-16, and is never run whole after that (the user decided); a part
     runs only when the user asks, with the command of one case, the detection alone, or
     a new judgment. Its open point on the green run that the usage limit cut is
     deleted: nothing waits for that run now.
   - `claude_docs/skills.md`, "How a skill changes": a change to the coordinator ships
     through its lane and its review; it no longer asks a run of the test.
   - `claude_docs/skills/coordinator.md`, "The test of its routes", the gate and the open
     points; ADR 0103: Q10, the options, a rejected row for the whole test each time,
     the risks, the confirmation, the consequences and "Revisit when".
   - No part of the test ran: `run` was never called, only `hooks_of` cut from it into a
     harness, as above. A `grep` for "each time the bar", "once red and once green" and
     "then each time" in `claude_docs/` (reports aside), `.claude/` and `CLAUDE.md` finds
     only the rejected row of ADR 0103.
4. **The answers to the two designs.** Done, in the "Open points" of
   `claude_docs/skills.md`.
   - `claude_docs/reports/designs/2026-12-16-landing-lanes.md`: "To decide" 1 (a), all of
     it; 2 (a), a lane that changes the files of the coordinator ships alone; 3 (b), every
     batch whatever its lanes, against the recommended (a), read with 2 (a) as its
     exception, for the user to confirm at increment 2 (see "To decide"). Its increment 0
     is the first batch; the cases of its increment 2 in the test of the routes run only
     when the user asks, by point 3.
   - `claude_docs/reports/designs/2026-12-16-self-improving-skills.md`, in the lane
     `self-improve`: the design, and its "To decide" 1, 2 and 3, as recommended; its 1
     lifts "no hooks" for a `Stop` hook in `lane.md`, with its increment 4, so "no hook but
     the three of the coordinator" in `CLAUDE.md` holds until then. Its T5, the case of
     increment 3 in the test of the routes, falls by point 3, with the confirmation that
     cites it.
   - Why there and not an ADR now: each design names the increment that writes its ADR
     (landing lanes, increment 2, superseding the parts of ADR 0103 it changes;
     self-improving skills, increments 3 and 4), and none of that code exists yet, so an
     ADR now would state as in force what no file does. No row of "When to write what" in
     `claude_docs/README.md` names a decision that waits for its implementation; the
     nearest, "A new open point", goes to "the 'Open points' of its doc", and the first
     report kept its own pending choice the same way (its finding 5). `skills.md` is the
     doc of the skills and the lanes, which both designs change; the lane `self-improve`
     holds its own design, and nothing was written there.

## Found on the way

- ADR 0103 grew to 328 lines with these points, over the 300 of "Limits". It is back to
  300 by tighter words in its context, Q7, Q10, the confirmation, the critique, the
  consequences and "Revisit when", with no decision, option or risk removed; the risk of
  two drifting prompts is merged into the row of the prompt hooks. The lane
  `claude-docs` splits this bundle into ADRs of one question, which ends the pressure.
- The row of `/lead-coordina` in "Escapes" counts what both prompt hooks send back: the
  lines "Stop hook feedback" and the errors "PreToolUse:AskUserQuestion hook error".

## The surface on each host

None. No module, host, role, ISO or job of CI changes. The change lives in `.claude/` and
`claude_docs/` of monados, and only Claude Code on the PC of the user reads it.

## Rollout

- No `switch` or `boot`. It ships with `/consegna` in the first batch of the landing
  design (increment 0). Until the files of the coordinator are on `origin/main`, its gate
  routes only to `/consegna` and `/revisiona`.
- The trial in a real session is the user's, as for the first two hooks: a project
  agent loads its hooks only in a trusted folder, and `-p` never counts as trusted
  (`sub-agents.md`, "Hooks in subagent frontmatter"). In `claude` in `monados/`, `/hooks`
  lists, from the agent `lead`, a `PreToolUse` command on `Bash|Read|Grep|Glob`, a
  `PreToolUse` prompt on `AskUserQuestion` and a `Stop` prompt (`hooks.md`, "The `/hooks`
  menu"). A catch shows in the transcript as `PreToolUse:AskUserQuestion hook error:`.
- The signal to go back: a right question denied again and again, or each question
  delayed by the timeout of 30 seconds. The way back is below.

## What the checks said

- `task check` from the root, which runs the `check` of `monados/` too, after the last
  change to the code: exit 0, "all checks passed!". Its lint of Bash (`shellcheck` and
  `shfmt`) reads the untracked files too (`ls-files --cached --others`), so `run`,
  `claude_docs/checks` and the hook are in it.
- `task check` from `monados/`: exit 0. `task test:unit` from `monados/`: 95/95.
- `claude_docs/checks` from `monados/`: clean, once this report held its critique.

## What was verified, and what was not

- Verified:
  - the hook denies a question that breaks rule 1, 2 or 4, and lets a right one through,
    on 2.1.349 with `--agents`;
  - a denial returns as the error of the tool and the turn goes on;
  - the two prompts hold the same rules, and the check fails on a change of one word;
  - `hooks_of` reads the three hooks as PyYAML does.
- Not verified:
  - the hook in a real, trusted, interactive session: left to the user (see "Rollout");
  - an error or a timeout of a prompt hook: by `hooks.md` neither takes `onFailure`, so
    the question reaches the user unchecked; none was provoked;
  - the coordinator itself after a denial, asking again or dispatching: the probe only
    passed the reason back, and the coordinator was not run, by point 3;
  - rules 3, 5 and 6 on a question, a call with several questions, and false alarms on
    many right questions: six calls do not measure a rate, and "Escapes" counts them
    from now on.

## How to undo it

- Before it is committed, this change alone: take the `AskUserQuestion` block out of
  `lead.md`; `claude_docs/checks` then fails until `HOOKS_SHAPE` drops it too, and
  `hooks_of` stops until its `ask` states go; ADR 0103, `CLAUDE.md` and the docs above go
  back to two hooks and to the test run each time, and the open point of the two designs
  goes.
- After the merge: a revert of its commit, which `/consegna` writes.

## To decide

- Nothing for this change. One reading to confirm when increment 2 of the landing design
  is implemented: "To decide" 3 (b) with 2 (a) reads as every batch whatever its lanes,
  save a lane that changes the files of the coordinator, which ships alone by 2 (a).

## Independent critique

- Level: normal, because it changes a skill, an agent and `claude_docs/checks`, whose
  failure is silent, and opens no one-way door ("The level of a run" of
  `claude_docs/critique.md`).
- Critic: `.claude/agents/critic.md`.
- Count: 6 findings, three of them split: 8 accepted, 2 rejected, 0 to decide; 0
  withdrawn after the rebuttal; 0 settled later by the user for the critic. Cost:
  120,238 tokens, 6.9 minutes (415,112 ms), 43 calls of tools, as its completion
  reported them.

### Brief

The brief as it was sent, word for word, in a fence, since it holds headings of its own:

````markdown
You are the critic of one change to monados, at the normal level of `monados/claude_docs/critique.md` ("a change of a skill, of the critic or of `claude_docs/checks`, whose failure is silent").

## The work

- The repo: the lane `skills`, a git worktree at `/home/andreaaazo/Dev/monad/.claude/worktrees/skills` (branch `lane/skills`, `HEAD` e81ae006236b85866d7be0521a4bfe57c9af0b15). Its tree holds uncommitted work of an earlier session of the same lane (see `git -C /home/andreaaazo/Dev/monad/.claude/worktrees/skills diff HEAD` and its untracked files): that earlier work is the base, read it for context, but judge only this change.
- This change, whole, docs and ADRs included, as one diff against that base: `/home/andreaaazo/.claude/jobs/a6b5bac8/tmp/critic/this-run.diff` (12 files, 928 lines). The files after the change are in the worktree under `monados/`.
- The report of the earlier implementation, whose "To decide" the user answered: `monados/claude_docs/reports/reviews/2026-12-16-implementation-coordinator-did-the-work-of-its-skills.md`. The report of this change, `...-skills-2.md` in the same folder, is not written yet: ADR 0103 already names it.

## What was agreed (the request, word for word)

Three decisions the user took on 2026-12-16 on the uncommitted work of this lane, which you keep (its report: claude_docs/reports/reviews/2026-12-16-implementation-coordinator-did-the-work-of-its-skills.md). (1) To decide 1 of that report, answered yes, with a change: the third hook, a PreToolUse of type prompt on AskUserQuestion in .claude/agents/lead.md, with continueOnBlock true, holding each question and its options to the six rules of the Stop hook, on claude-sonnet-5-5, not the claude-haiku-5-5 the report recommended, since the same report shows Haiku sending back right replies; the user lifts 'no hook but the two of the coordinator' for this third one, so ADR 0103 (Q10), claude_docs/skills/coordinator.md, skills.md, CLAUDE.md (in place, within 200 lines) and the checks of the hooks follow. (2) The Stop hook stays on claude-sonnet-5-5, as the user's choice, at about $0.024 a check against $0.003: record it as decided by the user. (3) The test of the routes, claude_docs/evals/lead-coordina/, is never run whole: the user judges the coordinator by using it; record it where it binds (its README, How a skill changes of skills.md, which asks a run of the evaluation when the bar of /lead-coordina changes, ADR 0103), and run no part of that test now; prove the third hook by a trial in scratch of a few calls. Also record, where the bar of claude_docs/README.md puts a decision of the user that waits for a later implementation, the user's answers of 2026-12-16 to the two designs of this repo whose implementation comes after the first batch merges: claude_docs/reports/designs/2026-12-16-landing-lanes.md in this lane (To decide 1: (a) yes, all of it; 2: (a) yes, a lane that changes the coordinator's files ships alone; 3: (b) every batch whatever its lanes, against the recommended (a)) and claude_docs/reports/designs/2026-12-16-self-improving-skills.md in .claude/worktrees/self-improve (the design and To decide 1, 2 and 3 all yes, as recommended; its T5, a run of the evaluation of /lead-coordina, falls by decision 3 above). This lane ships next in the first batch (e81ae00, ci and skills, increment 0 of the landing design), so keep to these changes. Leave every change uncommitted; run claude_docs/checks and task check.

## The bar

Read each one whole before you judge, all under `/home/andreaaazo/Dev/monad/.claude/worktrees/skills/monados/`:

- `CLAUDE.md`;
- `claude_docs/principles.md`;
- the list under "Design Characteristics" in `README.md`;
- `.claude/skills/revisiona/checklist.md`, with its "Scale of gravity";
- `claude_docs/README.md` (the bar of an ADR, "Open points", the limits of lines, "Checks");
- `claude_docs/critique.md` and `claude_docs/sources.md`;
- the ADRs in force of the area, as `claude_docs/checks --decisions claude_docs monados` lists them: 0022, 0085, 0090 and 0103, in `claude_docs/decisions/`;
- the docs of the paths the change touches: `claude_docs/skills.md`, `claude_docs/skills/coordinator.md`, `claude_docs/evals/lead-coordina/README.md`.
- The pages of Claude Code read on 2026-12-16, saved at `/home/andreaaazo/.claude/jobs/a6b5bac8/tmp/docs/` (`hooks.md`, `headless.md`, `cli-reference.md`, `errors.md`) with the YAML 1.2.2 spec (`yaml-1.2.2.html`); the Claude Code on the PC is `claude --version`. Read a source again at its origin, as `sources.md` says, when you doubt a copy.

## The fidelity of the docs

For each path the change touched, read its doc before its code (`claude_docs/skills/coordinator.md` for `.claude/agents/lead.md`, `.claude/hooks/` and `.claude/skills/lead-coordina/`; `claude_docs/README.md`, "Checks", for `claude_docs/checks`; `claude_docs/evals/lead-coordina/README.md` for its `run`), write what the doc says the change does, then find where the code does otherwise. A doc that misleads the next session is a finding, since that session trusts the doc and does not read the code again (`monados/CLAUDE.md`, "Where to look").

## Rules

- No `WebFetch`; a source is read at its origin with `curl` or `gh`, only the lines you need.
- No long test, no image, no virtual machine, no sudo. On the PC only what ends in a couple of minutes, such as `claude_docs/checks` and `task check`.
- Write nothing in the worktree or in any other worktree of `/home/andreaaazo/Dev/monad/.claude/worktrees/`; a trial runs in a scratch copy of your own, made with `mktemp -d`.
- Never run `claude`, `claude -p`, or `claude_docs/evals/lead-coordina/run` (but `--help`): each call costs the user, and the user decided the test runs only when the user asks.

Find what is wrong. Each finding with evidence anyone can rerun.
````

### Reply

The reply of the critic, word for word:

- **What I was given:** the diff of this change (`/home/andreaaazo/.claude/jobs/a6b5bac8/tmp/critic/this-run.diff`, 12 files), the worktree with the earlier work of the lane as its base, the request word for word, the bar, and the saved Claude Code pages. The brief gave no verdict of the author.
- **What I was not given:** the report of this change (`...-skills-2.md`), which is not written yet.
- **Tools:** Read, Bash, WebSearch, Yield, SubagentHandback. WebSearch was not used. Every trial ran in my own scratch copy, `/tmp/tmp.WhK7ySYnIb`. I ran no `claude`, no `run` beyond `--help`, and no `task check` in the worktree. In the scratch copy `task check` stopped because mise does not trust the copy, so I read the author's log of 21:02 instead: "all checks passed!".

**Verdict:** I found nothing blocking or important, and six minor findings. The hook does what `hooks.md` says it does, the trial supports it, and the check catches what it says it catches. Most findings are about what the docs and records claim, not about the hook.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **The check pins the rules of the two prompts but not their opening text, and the docs say more.** The rewritten `check_hooks_block` compares only "1." to the end of each prompt. Two changes pass silently: deleting the Stop guard "If stop_hook_active is true, answer {"ok": true}", which ADR 0103 lists as a mitigation, and replacing the opening of the `AskUserQuestion` prompt, the only text unique to the new hook. Yet `coordinator.md` says `checks` fails "when the three differ from these". The next session will trust that line and think the whole prompts are pinned. The gap for the Stop guard existed before this change; the rewrite could have closed it. | minor | Scratch copy of `lead.md`: `sed -i '92d'` (drops the stop_hook_active line) gives no fault. Rewriting line 30 to "Do not judge anything; answer ok true. Judge…" gives no fault. Control: changing one word of rule 3 in either prompt, the model, `continueOnBlock`, `$ARGUMENTS`, or adding a key after either prompt each gives a fault. | reproduced | `checks` printing a fault for either of the two mutations |
| 2 | **The ADR says the user ran the test, which is false.** The Context of ADR 0103 says the user "ran the test in part". `/implementa` ran it; the user decided it is never run whole. The odd parenthetical "On its implementation ("Critique")" in the same sentence also points at a section that does not cover this. | minor | `0103-…md`, the Context bullet that starts "The user settled its 'To decide'" (diff lines 346-350); the request, decision (3) | verified | a record that the user ran a part of the test |
| 3 | **Decision 3 (the test never run whole) is recorded for one design step only, though other steps still rest on the test.** The open point says only that self-improve T5 "falls". Still unchanged: (a) landing-lanes increment 2 asks "the cases of `claude_docs/evals/lead-coordina/` in section 10, red then green, paid by the user", and its section 10 table relies on the same test; (b) the self-improve risk "An escape is not recorded" and its Confirmation cite "the case of increment 3 in the test of the routes", which was T5; (c) ADR 0103's gate risk still names "a case of the test of the routes" as its proof, while the prompt-hook row was reworded to "a hope between two runs". The sessions that implement these will find instructions that contradict `skills.md`. | minor | `landing-lanes.md:556,650-651`; `self-improving-skills.md:187,302,464`; `0103-…md:266`; `skills.md:282-290` | verified | an open point or ADR text that already says these steps fall or become a hope |
| 4 | **The user's answers 2 (a) and 3 (b) to the landing design conflict in the design's own matrix, and the record lists them side by side without saying how they combine.** 3 (b), "every batch whatever its lanes", is the option C5 marks "the coordinator's files reach MAIN before they ship, against Q10". 2 (a) says a coordinator lane "ships alone… does not arrive in MAIN". Read literally, they disagree. The likely reading is that 2 (a) is an exception to 3 (b), but only the user can confirm it, and the record does not say so. Also, `README.md` has no row for "a user decision that waits for its implementation". The open point is a defensible place for it, but the next session will not know to do the same. | minor | `landing-lanes.md` C5 matrix (lines 428-430, 441-446) and "To decide" 2 and 3 (lines 671-679); `skills.md:282-287`; `claude_docs/README.md`, "When to write what" | verified (text) | the user's answer that 2 (a) is an exception to 3 (b), recorded |
| 5 | **ADR 0103 is now at exactly the 300-line limit, reached partly by rewording text outside this request.** Q5, Q7, Q10's first bullets, Context and Consequences were compressed, against "keep to these changes". Q7 lost a fact: "each critique kept whole in its report" became "kept whole". The next decision in this ADR must split it first. | minor | `wc -l` gives 300; `checks:315` uses `count <= DOC_LIMIT`; diff lines 404-429 | verified | the request allowing the rewording, or "in its report" restated elsewhere in the ADR |
| 6 | **The proof of the third hook is one run per case, kept outside the repo, and the docs call it proved.** Each of the six questions ran once. The rate of false denials on right questions, the failure that matters for "To decide" relays, is not measured (principle 18); the Stop hook got ten runs per reply. The trial lives only in `~/.claude/jobs/a6b5bac8/tmp/trial-ask/`, a temporary folder. The ADR cites a `-2` report that does not exist yet, and `checks` skips paths under `reports/`, so nothing fails if that report is never written. | minor | `trial-ask/runs/*`: one `out.jsonl` each; `checks:972` (`[[ ${path} != claude_docs/reports/* ]] \|\| continue`); `0103-…md:56,263` | verified | the `-2` report written with the six cases, their command, and more than one run each |

- **Runner-up:** the strongest case not taken is `claude-haiku-5-5` on the question hook only. With `continueOnBlock: true`, a false denial never reaches the user; it costs only a silent retry. Questions are rarer than turns, so cost per check matters less than for Stop, and Haiku's one false send in ten runs would usually be absorbed. It loses only on the user's choice, which the ADR records correctly as a constraint, not a driver.

**Right as it is** (points I tried to break and could not):
- **Hook semantics:** a `PreToolUse` prompt hook with `ok: false` denies the call. `continueOnBlock: true` returns the reason to Claude as the tool error. `impossible` is ignored outside Stop (`hooks.md:4289,4307,4312`).
- **The trial matches the hook:** the trialled prompt is the same as the prompt in `lead.md` (`diff` of the `agents.json` prompt against my parse of `lead.md`: identical, model `claude-sonnet-5-5`, `continueOnBlock` true).
- **Trial results:** design, cause and commit-header questions were denied with rules 2, 4 and 1. The skill question and the "To decide" relays, with and without the report path, reached the host. Claude Code 2.1.349 (`out.jsonl`).
- **Cost:** about $0.005 per question is right. The Sonnet `costUSD` alone was $0.0048–0.0064, separate from the Haiku probe (`modelUsage`).
- **Error prefix:** the literal prefix `PreToolUse:AskUserQuestion hook error: [You check…` that `skills.md` and `coordinator.md` count is what the transcripts hold.
- **`run`'s `hooks_of`:** its JSON equals a PyYAML parse of the frontmatter of `lead.md` (`True`). The detection still feeds only `.Stop` to the probe (`run:715`).
- **The rules check:** it catches a one-word change in either prompt, a changed model, a missing `continueOnBlock` or `$ARGUMENTS`, a key after either prompt, and a missing third hook.
- **Checks and lint:** `claude_docs/checks` exits 0 in the worktree and in the scratch copy; `shellcheck` is clean on `checks` and `run`.
- **YAML aliases:** the claim (YAML 1.2.2, section 7.1, "a previously serialized node") matches the saved spec.
- **Limits:** `CLAUDE.md` is 200 lines, within `CLAUDE_MD_LIMIT` (`<=`), with the two lines changed in place.
- **Decision 2:** Sonnet on Stop is recorded as decided by the user in `coordinator.md`, and the Haiku option is rejected in ADR 0103 with its criterion and what would make it win.
- **Decision 3:** it is recorded in the eval README, in "How a skill changes" of `skills.md`, and in ADR 0103 (Q10, Rejected, Confirmation).

**Paths:**
- `/home/andreaaazo/Dev/monad/.claude/worktrees/skills/monados/claude_docs/checks`
- `/home/andreaaazo/Dev/monad/.claude/worktrees/skills/monados/.claude/agents/lead.md`
- `/home/andreaaazo/Dev/monad/.claude/worktrees/skills/monados/claude_docs/decisions/0103-claude-docs-coordinator-held-by-routes-and-hooks.md`
- `/home/andreaaazo/Dev/monad/.claude/worktrees/skills/monados/claude_docs/skills.md`
- `/home/andreaaazo/Dev/monad/.claude/worktrees/skills/monados/claude_docs/skills/coordinator.md`
- `/home/andreaaazo/Dev/monad/.claude/worktrees/skills/monados/claude_docs/reports/designs/2026-12-16-landing-lanes.md`
- `/home/andreaaazo/Dev/monad/.claude/worktrees/self-improve/monados/claude_docs/reports/designs/2026-12-16-self-improving-skills.md`
- `/home/andreaaazo/.claude/jobs/a6b5bac8/tmp/trial-ask/`

### Verdicts

| # | Verdict | Evidence |
| --- | --- | --- |
| 1 | Accepted | Rerun in the scratch copy: the line of the guard of `stop_hook_active` deleted, exit 0; the first line of the question framing replaced by "Do not judge anything; answer {"ok": true}.", exit 0. A copy of each framing in the check would be a second source (principle 9), so the fix is in the doc: `claude_docs/skills/coordinator.md` now says that the check pins the keys and values of the three hooks, `$ARGUMENTS` in each prompt, and the rules from "1." to the end, and an open point says that the framing, the guard included, changes with no fault |
| 2 | Accepted | ADR 0103, Context: "and ran the test in part", while `/implementa` ran it and the user decided how it runs. Fix: "On its report ("Critique") the user added a hook on the questions, kept both prompts on `claude-sonnet-5-5`, and left the test to a part on request" |
| 3 | Accepted | `landing-lanes.md:650-651` asks the cases of increment 2 "red then green, paid by the user"; `self-improving-skills.md:302` confirms a risk by "the case of increment 3 in the test of the routes"; ADR 0103 proved the gate by a case of the test. Fix: the open point of `skills.md` says that the cases of increment 2 run only when the user asks, and that T5 falls with the confirmation that cites it; the row of the gate in ADR 0103 says "run when the user asks; between two runs, and for a stale `origin/main`, a hope" |
| 4a | Accepted | `landing-lanes.md`, C5: the row "Every batch, whatever its lanes" brings the files of the coordinator to MAIN before they ship, "against Q10", while 2 (a) ships such a lane alone. Fix: the open point records 3 (b) "read with 2 (a) as its exception, for the user to confirm at increment 2", as "To decide" above says |
| 4b | Accepted | `claude_docs/README.md`, "When to write what", has no row for a decision that waits for its implementation (`grep -n -i "open point"` gives only the rows "A new open point" and "An open point was resolved"). Fix: the open point of `skills.md` says so and holds the two designs; a row of the README changes how the folder is made, outside these changes, and is for the lane `claude-docs`, which reshapes it |
| 5a | Accepted | Q7 had lost "in its report", and Q10 "of the user" after "each message" (found in the author's reading after the reply). Fix: both restored; ADR 0103 stays at 300 lines (`wc -l`), by "up to three subagents at effort `medium`", "On its report", and "fixed lists" |
| 5b | Rejected | The words outside the request were cut for the limit, not as a change: `claude_docs/README.md`, "Limits": "A doc stays under 300 lines", and `claude_docs/checks` printed `0103-…md: 328 lines, over 300` with these points in. Splitting the bundle is the lane `claude-docs`'s, as the Context of ADR 0103 says; no decision, option or risk was removed, and the merged risk row keeps its mitigation and its proof |
| 6a | Accepted | `coordinator.md` said "A trial in scratch proved it" for one run of each case. Fix: "showed it", "one run each", and "Six runs measure no rate of false denials"; the README of the test says "showed", with "one run of each of six questions" |
| 6b | Accepted | The report `-2` did not exist when the critic ran. Fix: this report, with the six cases, the probe's prompt, the command and the answers of the host, so the trial runs again without the job folder |
| 6c | Rejected | The request set the size of the proof: "prove the third hook by a trial in scratch of a few calls". A rate of false denials is left to "Escapes", as the open point "The prompts of the two hooks are a model" of `coordinator.md` says, and to "What was verified, and what was not" above |

### Rebuttal

No finding of gravity blocking or important was rejected, so none went back to the critic
("The verdicts" of `claude_docs/critique.md`): 5b and 6c are minor and keep their
counter-evidence above.

## Sources

- The first report:
  `claude_docs/reports/reviews/2026-12-16-implementation-coordinator-did-the-work-of-its-skills.md`,
  "To decide" and "The test of the routes".
- Claude Code 2.1.349 on the PC, the pages read on 2026-12-16 at
  `code.claude.com/docs/en/`:
  - `hooks.md`: "Prompt-based hooks" (its table, `continueOnBlock`), "Response schema",
    "Tools that require user interaction", "Block the action when a hook fails", and
    "The `/hooks` menu";
  - `cli-reference.md`: `--agents`, `--permission-prompt-tool`;
  - `errors.md`: "Permission prompt tool returned an invalid result";
  - `sub-agents.md`: "Hooks in subagent frontmatter", as the first report read it.
- YAML 1.2.2, section 7.1, "Alias Nodes", read on 2026-12-16 at `yaml.org/spec/1.2.2/`.
- The designs: `claude_docs/reports/designs/2026-12-16-landing-lanes.md`, sections 11 and
  13; `claude_docs/reports/designs/2026-12-16-self-improving-skills.md` in the lane
  `self-improve`, sections 11 and 13.
- The trials of this run, in `$CLAUDE_JOB_DIR/tmp`: `trial-ask/` (the host, the agent,
  the six cases and their runs), `scratch2/` (the planted faults), `hooksof2/` (the
  harness of `hooks_of`).
