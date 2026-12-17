<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Study: subagents, an independent critic, skills free of the code, and argued decisions

- Date: 2026-12-16
- Commit of `HEAD`: `19916448e16f5be2d4a5f736c0fc0001f534c942`, with the uncommitted
  changes of that day.
- Asked by the user: can the skills run subagents in parallel, at most three in a run,
  to be faster and more precise; can they stay agnostic of the code, so a change of the
  code does not break them; can a subagent with an empty context criticize the work,
  since a session tends to confirm its own decisions; can the critiques be kept; and why
  do the decisions not say why the choice is the best and why the others lose, with
  gates that prove it.
- Led to: ADRs 0089 and 0090.

## 1. Subagents and the critic

- What changed since ADRs 0065 and 0088, which rejected subagents: they rejected them
  for reading the web (a summary in place of the lines, 60,082 and 96,252 tokens for two
  reads, `claude_docs/sources.md`) and for the dimensions of an audit. The user now asks
  for them, at most three in a run, to criticize and to split an audit, and accepts
  their cost. `WebFetch` stays out: the subagents read as `sources.md` says.
- Facts of Claude Code, read in `code.claude.com/docs/en/sub-agents.md` on 2026-12-16:
  - a subagent that is not a fork starts with a fresh context and does not see the
    conversation ("What loads at startup");
  - a custom subagent loads the `CLAUDE.md` files, while the built-in Explore and Plan
    do not; `omitClaudeMd` turns them off;
  - `disallowedTools` removes the tools it names and keeps Bash, the MCP tools and the
    rest of the pool; `tools` is an allowlist ("Restrict which tools a subagent can
    use");
  - Plan excludes Edit, Write and NotebookEdit ("Built-in subagents");
  - project subagents are found by walking up from the directory where the session
    started, or in a folder added with `/add-dir` ("Choose the subagent scope");
  - `isolation: worktree` branches from the default branch, not from `HEAD` or the
    uncommitted changes;
  - a subagent can spawn its own, up to three layers by default.
- Where subagents pay, and where they do not:

  | Skill | Subagents | Gain |
  | --- | --- | --- |
  | `/progetta` | `Plan` designs on its own; a critic attacks the design | two designs made apart: their differences are what to argue |
  | `/revisiona` | two critics, each half of the bar | two readings not anchored on the reviewer's |
  | `/implementa`, `/devops-implementa` | a critic on the diff | the author no longer approves its own work |
  | `/devops-analizza`, `/security-analizza` | two auditors on half of the dimensions; a critic on the proposals | the last dimensions no longer go shallow |
  | `/sre-indaga` | two trials of hypotheses at once; a critic on the root cause | "cause or symptom" asked by another |
  | `/consegna`, `/spiega` | none | nothing to judge apart (principle 10) |

- What an empty context cannot do: it removes the anchoring on the conversation, not the
  blind spots of the model, which the critic shares. So each verdict rests on evidence,
  and a disagreement that evidence cannot settle goes to the user.

## 2. Skills free of the code

Measured on 2026-12-16 with `grep` in `.claude/skills/`: `/security-analizza` named
eight slices and the installer by path; `metrics.md` named two workflow files and a
workflow by its name; the checklist named a file of a slice, a workflow, and five line
numbers of the pinned nixpkgs, which move at each update of nixpkgs (Renovate takes
`nixos-unstable` without waiting, `claude_docs/topics/release.md`). A skill holds the method and
the knowledge of its domain; the facts of the repo live in `claude_docs/`, which its
checks keep in line with the code.

## 3. Argued decisions

- The ADR template of 2026-12-16 had Context, Decision, a "Rejected" table with one line
  of reason and no evidence, Consequences: no criteria, no comparison, no mitigation
  with its test, no check that confirms the decision.
- MADR 4.0.0 (`adr/madr`, `template/adr-template.md`, its latest release, of 2024-09-17)
  has Decision Drivers, Considered Options, Decision Outcome, Consequences,
  Confirmation ("is there any automated or manual fitness function?") and the pros and
  cons of each option.
- No gate proves a choice the best there is. Five gates prove it the best against
  stated criteria, on evidence, after a critic tried to break it: evidence,
  alternatives, critique, confirmation, door. A script checks the shape; only a reader
  checks whether the evidence is true.

## Independent critique

- Critic: a general-purpose subagent with the text of `.claude/agents/critic.md` as its
  brief, read only by its words, since `critic` was not found when it was launched; it
  was launched before the subagents went to `medium`, so at the effort of the session.
- Count: 14 findings, split into 19 rows: 15 accepted, 4 rejected, 0 to decide; 4
  withdrawn after the rebuttal; 0 settled later by the user. Cost: 230,374 tokens and
  13 minutes for the critique; the rebuttal, which resumes the critic with its whole
  context, reported 243,482 tokens and 49 seconds.

### Brief

```text
Your instructions for this task are in /tmp/claude-1000/s/206721135567/scratchpad/critic-body.md: read that file first and follow it exactly. It makes you an independent critic. You run as a general-purpose subagent only because the dedicated critic agent was not loaded in this session, so the rule "read only" holds by these words alone: never use Edit, Write or NotebookEdit on any file of the repository at /home/andreaaazo/Dev/monad, never write in its working tree, and never spawn subagents or use WebFetch.

The work to judge: a change made on 2026-12-16 to the Claude Code skills of monados and to `monados/claude_docs/`. All paths below are under /home/andreaaazo/Dev/monad/monados. Most of these files are uncommitted or untracked, so read them as they are on disk; `git diff` will not show all of it.

What the user asked for (the requirement the work must meet):
1. Skills may use subagents, at most 3 per run, to be faster, more precise and do more.
2. Skills must be as agnostic as possible of the code and the codebase, so that a change of the code does not break them.
3. Since a session tends to confirm its own decisions, a subagent with an empty context analyses and criticizes the work, and the main agent checks, discusses and corrects, with verifiable evidence.
4. The critiques are saved, because they are analyses.
5. Decisions (in ADRs and in reports) must explain why the choice is the best, why the other options lose and how their risks are mitigated, with gates that show the choice is really right.

Files of the work:
- `.claude/agents/critic.md` (new: the critic subagent definition)
- `claude_docs/critique.md` (new: the protocol of the critique and of the subagents)
- `claude_docs/checks` (a Bash script; new functions `check_skills_agnostic`, `section_of`, `table_rows`, `check_argued_adrs`, `check_critiques`, and the line `behind claude_docs/critique.md .claude/agents/`)
- `claude_docs/templates/adr.md` (rewritten)
- `claude_docs/README.md` (new section "An argued choice"; changes in "What is here", "Finding a doc", "Reports", "When to write what", "Checks")
- `claude_docs/decisions/0089-skills-critic-and-subagents.md` and `claude_docs/decisions/0090-argued-decisions-and-gates.md` (new; their "Critique" sections say PENDING on purpose, they are filled from your findings), the status lines of `0065-*.md` and `0088-*.md`, the last two lines of `claude_docs/decisions/README.md`
- `claude_docs/skills.md`
- `claude_docs/reports/studies/2026-12-16-critic-and-subagents.md` (new)
- `.claude/skills/*/SKILL.md`: progetta, revisiona, implementa, devops-implementa, devops-analizza, security-analizza, sre-indaga, consegna (and one reference in spiega)
- `.claude/skills/revisiona/checklist.md`, `.claude/skills/devops-analizza/metrics.md`
- `CLAUDE.md` (sections "Skills" and "Where to look")

The bar, read each whole before you judge: `claude_docs/principles.md`; `claude_docs/README.md`; the ADRs in force of the area `claude_docs` (run `claude_docs/checks --decisions claude_docs` from monados/ to list them); `claude_docs/sources.md`. The documentation of Claude Code subagents was read from https://code.claude.com/docs/en/sub-agents.md on 2026-12-16; a copy is at /tmp/claude-1000/s/206721135567/scratchpad/sub-agents.md, which you may read to verify any claim the work makes about Claude Code. The documentation of skills is at https://code.claude.com/docs/en/skills.md (fetch it with curl into the scratchpad if you need it; never WebFetch).

You may run `claude_docs/checks` (it only reads) and plant faults in a scratch copy outside the working tree to test the new checks (for example rsync the repo /home/andreaaazo/Dev/monad into /tmp/claude-1000/s/206721135567/scratchpad/critic-copy, then `git init`, add and commit there before running it). Never write in the working tree, never run a long test (no task test, no VM, no image build).

Find what is wrong. Each finding with evidence anyone can rerun. Return it in the shape your instructions give.
```

### Reply

```text
- I was given the user's five requirements, the list of files, the bar (principles.md, README.md, sources.md, the ADRs in force of `claude_docs`: 0086, 0087, 0089, 0090) and a copy of sub-agents.md. I was not given the author's verdict. The brief says the Critique sections of 0089 and 0090 say PENDING on purpose. I took that as a fact about the files, not as a conclusion, and finding 1 still holds. Three files changed on disk while I worked: `critic.md` (effort went from xhigh to medium), `critique.md` and `skills.md`. I judged them as they stood at the end. Repo commands are run from `monados/`. "Scratch" means an rsync copy of the repo at `/tmp/claude-1000/s/206721135567/scratchpad/critic-copy`, with `git init` and one commit.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **Nothing checks that a critique happened.** (a) `check_argued_adrs` only requires the ADR's Critique section to be non-empty, so "PENDING" passes. Seven ADRs are "Status: Accepted" today with no critique: 0089 and 0090, and 0091 to 0095, which say "PENDING: no critic ran on this change". Yet README:138 says `checks` holds the Critique gate, and README:171 requires each ADR to be attacked by a critic. (b) `check_critiques` only reads reports that already have the heading, so a design, review or audit report with no critique passes. `/consegna` also ships a change with no critique. (c) The allowed status values have no "Proposed", so a decision still waiting for its critic can only be written as Accepted. MADR 4.0.0, which the work cites, has "proposed". | blocking | `claude_docs/checks` exits 0 today. `checks:39` (allowed status values), `checks:359-362` (non-empty test), `checks:379-380` (reports without the heading are skipped). `awk '/^## Critique/{p=1;next} /^## /{p=0} p' claude_docs/decisions/009[1-5]-*.md` prints the five PENDING lines. Scratch: a report with no critique section exits 0. `consegna/SKILL.md:37-40`. `gh api -H 'Accept: application/vnd.github.raw' 'repos/adr/madr/contents/template/adr-template.md?ref=4.0.0'`, line 3: `status: "{proposed \| rejected \| accepted …`. | verified, reproduced | `checks` printing a fault for an ADR whose Critique says PENDING, or for a skill report with no critique |
| 2 | **The other gates are shallower than ADR 0090 and README:134-140 say.** (a) A GFM alignment row such as `\| :- \|` is counted as an option. A planted ADR with 2 options and 1 rejected option therefore passes; the same file with `\| --- \|` fails. (b) A Confirmation section that says "TBD" passes. (c) A risk with an empty Proof cell passes, although README:125-126 says such a risk must be called a hope. (d) In a report's critique, a row marked Accepted or Rejected with an empty Evidence cell passes, although the gate claims to stop "a finding with no verdict and evidence". (e) A finding that contains an escaped pipe (`\|`, normal in a critic's shell commands) is misread and reported as "no verdict". The author would then have to change the critic's words, which `critique.md:77` forbids ("as the critic wrote it"). | important | `checks:339-348` (`table_rows` only skips lines starting `\| ---`), `checks:384` (splits on `\|` without honouring escapes). Scratch, planted `0091-planted.md`: exit 0 with `:-` separators; with `---`: "2 options, fewer than…" and "1 rejected options". Scratch report: rows 1 and 3 have empty evidence and pass; row 2 has `\|` and gets a false fault. | reproduced | the same plants making `checks` print faults |
| 3 | **The saved critique loses the critic's own evidence (requirement 4).** The report table keeps only "Finding \| Verdict \| Evidence", and that Evidence is the author's fix or counter-evidence. The critic's own Evidence, Gravity, Sure and Refuted-by columns, and its "Right as it is" list, are dropped. The brief is not kept either. So nobody can later rerun the critic's evidence against a rejection. Independence (driver 1 of ADR 0089) then rests on the author's one-line statement "given …, not given …". | important | `critique.md:67-82` against `.claude/agents/critic.md:46-55`. | verified | a report format that keeps the critic's reply and the brief word for word |
| 4 | **sources.md contradicts ADR 0089 and seven skills.** sources.md:21 still says "No subagent and no `WebFetch`: every skill removes them (`disallowed-tools`)", citing ADR 0063, which has since been superseded twice. Line 11 was updated to ADR 0089; line 21 was not. Every skill reads sources.md "before the first source", and so does every subagent (`critique.md:99`). | important | `sed -n 21,24p claude_docs/sources.md`. `grep -n disallowed-tools .claude/skills/*/SKILL.md`: only consegna and spiega still remove `Agent`. | verified | sources.md saying the same as ADR 0089 |
| 5 | **Allowing `Agent` reopens web reads that ADR 0089:67 says stay closed ("`WebFetch` stays out of every skill and every subagent").** (a) Subagents started with the Agent tool can call WebFetch even when the main conversation has none. Only `critic.md` removes it; Plan and general-purpose subagents keep it. This general-purpose subagent has WebFetch in its own tool list. (b) In a session that reads the web through the built-in `web-fetch` subagent, `disallowed-tools: WebFetch` removes nothing, and `Agent` now lets Claude start `web-fetch`. That is the path ADRs 0063 and 0065 closed by removing `Agent`. (c) The cap of three subagents and the no-WebFetch rule are kept only by the skills' wording. No row of the Risks table says so. | important | sub-agents.md, "Available tools", the note: "the main conversation has no `WebFetch` tool… Other subagents that Claude starts with the Agent tool can still call `WebFetch` themselves". The Agent tool in this session lists a `web-fetch` agent type. | verified (doc); inferred (main session) | a skill run in which Plan, general-purpose and `web-fetch` cannot read the web |
| 6 | **The skills' `effort` and `disallowed-tools` only last for the turn that started the skill.** The critics and auditors run in the background, and their results reach Claude "in a later turn". With fork mode on, Claude cannot wait for them in interactive sessions. So the verdicts, the report, and in the analyses everything after the auditors return, probably run without `effort: xhigh` and without the WebFetch block. No skill says how to wait for the subagents. | important | Skills doc, frontmatter reference: `effort` lasts "for the rest of the current turn"; `disallowed-tools` "applies during the turn in which you or Claude invoke the skill". sub-agents.md: "A background subagent's results reach Claude as a completion notification in a later turn"; "While fork mode is on, Claude also can't wait for a subagent". `grep -n -i 'yield\|wait for' .claude/skills/*/SKILL.md` finds nothing relevant. | inferred | a run in which the critic's result is handled in the turn that started the skill, or a doc saying the fields last until the skill ends |
| 7 | **The implementing skills run the critic before they write the docs and ADRs.** The critic sees only the code. ADRs that `/implementa` and `/devops-implementa` write are never attacked, although ADR 0090 says "the critic attacks the substance" and README:171 requires every new ADR to be attacked. The rewritten docs are never reviewed either. | important | `implementa/SKILL.md`: critique at 82-97, docs and ADRs at 104-109. `devops-implementa/SKILL.md`: critique at 97, docs and ADRs at 110-122. | verified | the skills writing docs and ADRs before the critique and giving the critic the whole diff |
| 8 | **ADR 0089 wins on "read only by the harness", which is not true (0089:43, 53-55).** The critic keeps Bash; the doc's own example says "The subagent can still change files through Bash". It also keeps every MCP tool of the session (here: publishing artifacts, creating and editing Claude Docs, Figma writes), plus EnterWorktree, SendMessage and Skill. That breaks sources.md:20 ("nothing here writes, on the PC or on a forge"). The stricter allowlist, `tools: Read, Grep, Glob, Bash` (plus WebSearch if wanted), is not among the options, and the risk "the critic edits the repo" covers only Edit and Write. `critique.md:104` likewise calls Plan read only, but Plan has Bash. | important | sub-agents.md, "Restrict which tools a subagent can use": the subagent "keeps Bash, MCP tools, and the rest of its pool". This subagent's own list includes `mcp__claude-artifacts__publish_files`. | verified (doc); inferred (critic's MCP pool) | a critic run showing no MCP or Bash write tools, or an ADR that weighs the allowlist |
| 9 | **An option is missing for the weakness the work names itself.** `critique.md:20-22` says the critic shares the author's blind spots, because it runs on the same model. The native `model` field could run the critic on another model; ADR 0089 does not weigh it. The critic also runs at `medium` against an author at `xhigh`. That is the user's choice, but the risk "a shallower critic misses what matters" is still owed a row. | important | sub-agents.md, "Choose a model": by default a subagent runs on "the same model as the conversation that starts it", and `model` accepts `sonnet`, `opus`, `haiku`, `fable` or a full ID. `critic.md:8`. | verified | an ADR row that weighs `model` and loses on a named driver |
| 10 | **The measure that can remove the critic is controlled by the side it checks.** A critic "never accepted" in five runs is removed, but "accepted" is the author's verdict. A finding the user later settles in the critic's favour is not counted. Cost is not recorded at all, although driver 4 says "each subagent is measured", and the study's "about half the time" for an audit has no source. Each completion notification already reports tokens and duration; sources.md's 60,082 and 96,252 tokens were measured that way. | important | `critique.md:87-88`. ADR 0089: Risks row 5 and driver 4. Study line 46. | verified | a count line that records the user's settlements, tokens and minutes |
| 11 | **The code-agnostic check covers fewer forms than README:208-210 and ADR 0089's risk row claim.** A planted line in a skill naming `.github/renovate.json`, `.github/actions/setup/action.yml`, `flake.nix`, `Taskfile.yml`, `task test:unit`, `task bench:disks`, `monad.disks.layout`, "L42" and a path without backticks: only the backticked `modules/disks/layout.nix:42` is reported. Facts of the code still in the skills today: `.github/PULL_REQUEST_TEMPLATE.md` (consegna:33 and 55), `Taskfile.yml` and `mise.toml` (devops-implementa:55-58), and task names in seven files. Workflow display names such as "monadOS Release" are not caught, though study §2 counted one as a fault. The paths docs give for `.claude/` files are not checked either: renaming `critic.md` in scratch still exits 0, while CLAUDE.md:81 and critique.md:26 and 72 name it. | important | `checks:42, 46-47, 302-321`. Scratch plant in `spiega/SKILL.md`; scratch `mv` of `critic.md`. | reproduced | the plants making `checks` print faults |
| 12 | **A native way to load the critic from the repo root is not weighed.** `/add-dir monados` (or `--add-dir`) loads `monados/.claude/agents/` and keeps the harness restrictions; `critique.md:31-37` goes straight to the wording-only fallback. The same lines give "its folder did not exist when the session started" as the reason the critic was missing; the doc says `.claude/agents/` is watched, so that reason is a guess. The study says new files are "picked up within seconds", which today's run contradicts. The ADR's risk row ("not found from the root") misses today's case: a session started inside `monados/`. | minor | sub-agents.md:173 ("also loads its `.claude/agents/` folder") and :247-255. Study:34-35. | verified (doc); inferred (cause) | a session in which `/add-dir` does not load the critic |
| 13 | **Inconsistencies.** (a) ADR 0089:109 says "Six skills may use `Agent`"; seven do. (b) README:91 names `/revisiona` as the only writer of `reviews/`, but README:100, `implementa:94` and devops-implementa write there too; ADR 0087, in force, was not amended. (c) README:98 says the report "ends with" its critique; `critique.md:67` says it comes before "Sources". (d) CLAUDE.md:180-181 ("nothing else… a skill only when the user asks") does not allow `.claude/agents/`. (e) `/consegna` reads "the latest… `changes`" report, which can be a `/revisiona` review of other uncommitted changes. | minor | Python YAML parse of every SKILL.md frontmatter: `Agent` is missing from `disallowed-tools` in all skills except consegna and spiega. The lines cited. | verified | — |
| 14 | **ADR 0089 bundles several decisions under one comparison table that only tells apart the critic mechanism.** How subagents are shared out per skill has no options and no risks: two critics on halves of the checklist (so no critic reads the whole bar, `revisiona:86-91`), Plan in `/progetta`, two general-purpose trials in `/sre-indaga`. README:76: "An ADR holds the decision of one subject." | minor | ADR 0089:38-46 and 59-72. | verified | an ADR or report that argues this allocation |

- **Runner-up** (the ADR's prompt file run by a general-purpose subagent): its edge over the agent file is small. Bash and every MCP tool remain in both, so the agent file only adds the removal of Edit, Write, NotebookEdit, Agent and WebFetch. The prompt file works in every session: from the root, in a session started before `.claude/agents/` existed (today's case, for this critique and for the session that wrote ADRs 0091 to 0095), and even when no agent is registered. It means one path to keep instead of an agent plus a fallback that must also work. It adds no fourth home of knowledge against CLAUDE.md's "nothing else" rule. The Agent tool's per-call `effort` gives the same `medium`. The ADR says it would win "if a session started outside `monados/` were the usual case", but that leaves out today's case. The agent file earns its place only if it carries a `tools:` allowlist (finding 8).
- **Right as it is** (each point I tried to break and could not):
  - These Claude Code claims match the sub-agents doc: a subagent other than a fork starts fresh; custom subagents load CLAUDE.md while Explore and Plan do not; `isolation: worktree` branches from the default branch; nesting goes three layers deep; SendMessage resumes with full context, needs no agent teams and makes no new Agent call; `context: fork` runs the skill as a subagent; the effort order; the format of `disallowedTools`; `effort: medium` is a valid value.
  - MADR 4.0.0 (tag 4.0.0, 2024-09-17) has the Decision Drivers, Considered Options and Confirmation sections, as the work says.
  - The Workflow tool is opt-in, as claimed: workflows.md says a direct request is "the same opt-in".
  - The frontmatter of the agent and of all nine skills parses as YAML, and every skill has `disable-model-invocation: true`.
  - The cap of three is respected in every skill (2, 2, 1, 1, 3, 3, 3), and a send-back through SendMessage rightly does not count.
  - `claude_docs/checks` passes shellcheck with the repo's rc file and shfmt with the repo's rules (`-ln bash -i 2 -bn -ci -s`). It exits 0 on the tree. With standard `---` separators it catches too few options or rejected ones, and it catches a backticked code path in a skill.
  - The register and status lines are right: 0065 and 0088 are "Superseded by 0089", and `--decisions claude_docs` lists 0086, 0087, 0089, 0090.
  - Rejecting a fork as reviewer is right: a fork inherits the whole conversation.
  - Rejecting `isolation: worktree` is right: a worktree would not see the uncommitted changes or the untracked `claude_docs/`.
```

### Verdicts

| # | Verdict | Evidence |
| --- | --- | --- |
| 1a | Accepted | `claude_docs/checks` fails on an accepted ADR from 0089 whose Critique neither names a report that holds a critique nor says `PENDING`; `checks --open-points` lists each `PENDING` one. Planted Critique "A critic ran, trust me." gave "its critique names no report that holds one, and is not marked PENDING". |
| 1b | Rejected | A fault on `PENDING`: ADRs 0091 to 0095 say the user chose to leave their critique for later, and `CLAUDE.md` asks to fix every fault in the same turn, so the checks would stay red against a choice of the user. Withdrawn after the rebuttal. |
| 1c | Accepted | `claude_docs/checks` fails on a report of `designs/`, `reviews/`, `devops/`, `security/` or `incidents/` from 2026-12-17 on with no "Independent critique": planted `designs/2026-12-17-x.md` gave `no section "Independent critique"`. `/consegna` stops on a change of a skill with no critique. |
| 1d | Rejected | A "Proposed" status: an ADR approved by the user is in force; `PENDING`, listed by `--open-points`, says what "proposed" would say of the critique, without a fourth status. Withdrawn after the rebuttal. |
| 2 | Accepted | Every separator row is skipped, `:-` included; an escaped `\|` stays in its cell; a placeholder outside quotes, an empty Proof and a verdict with no evidence fail. Planted: two options with `:-` separators gave "2 options, fewer than the status quo and two real ones"; "TBD" and "TODO." gave "holds a placeholder"; an empty Proof gave "a risk with no proof of its mitigation"; an empty Evidence gave "finding 1 has no evidence for its verdict"; a row with `\|` gave no fault. |
| 3 | Accepted | `claude_docs/critique.md`, "The report": the brief, the reply and the rebuttal are kept word for word, as below. |
| 4 | Accepted | `claude_docs/sources.md` now says that no skill has `WebFetch`, and that the subagents of ADR 0089 read as it says. |
| 5 | Accepted | Recorded, since no documented field enforces it in a skill: the brief of `Plan` and of a general-purpose subagent forbids `WebFetch`; ADR 0089 holds the risk with "none by the harness"; `Agent(name)` is documented for settings and the CLI only (`sub-agents.md`, "Disable specific subagents"), and trying it in `disallowed-tools` is an open point of `critique.md`. |
| 6 | Accepted | The skills doc, "Frontmatter reference": `effort` holds "for the rest of the current turn", `disallowed-tools` "during the turn". `critique.md` and `skills.md`: a skill waits for its subagents in the turn that started it, with `Yield` when the session has it, or keeps its rules by words and says so. |
| 7 | Accepted | `/implementa` and `/devops-implementa` write the docs and the ADRs first, and give the critic the whole diff. |
| 8 | Accepted | A run of `critic` on 2026-12-16 listed its own tools: every MCP tool of the session, `Skill`, `EnterWorktree` and `SendMessage`, which is `disallowedTools` on a background subagent. `critic.md` now has `tools: Read, Grep, Glob, Bash, WebSearch`, not yet proven by a run, since the harness still ran the earlier definition. "Read only by the harness" is gone from ADR 0089 and `critique.md`, and `Plan` is said to keep Bash. |
| 9 | Accepted | ADR 0089 weighs the `model` field among the rejected options, and holds the risk "a critic at `medium` misses what matters". |
| 10 | Accepted | The count line records what the user settles later, tokens and minutes; the rule that removes a critic counts the settlements of the user; "about half the time" is gone from this study. |
| 11a | Accepted | `claude_docs/checks` catches a path without backticks or with `monados/`, an option `monad.*`, a path of `.github`, a workflow name of more than one word, and a missing path of `.claude/` that a doc names. Planted: `monados/modules/boot/`, `modules/nix`, `monad.disks.layout`, `.github/renovate.json`, "monadOS Release" and the move of `critic.md` were each reported. `/consegna` no longer names the file of the pull request template. |
| 11b | Rejected | Task names, `Taskfile.yml`, `mise.toml`, `flake.nix`: `CLAUDE.md` names them ("Commands", "How to work here", "Where to look") and Claude keeps it in line, so they are the stated interface. Withdrawn after the rebuttal. |
| 12 | Accepted | `critique.md` names `/add-dir monados`, and says the cause of "not found" is not explained; "picked up within seconds" is gone from this study. |
| 13 | Accepted | (a) "Seven skills" in ADR 0089; (b) the table of kinds of `claude_docs/README.md` names `/implementa` and `/devops-implementa` for `reviews/`, and ADR 0089 says it widens ADR 0087; (c) "before its Sources" in the README; (d) `CLAUDE.md`: "a skill or an agent"; (e) the subject `critique-<subject>`, which `/consegna` reads. |
| 14a | Rejected | The bundle: `claude_docs/README.md`, "When the ADRs in force of one subject grow, they are merged into one ADR that supersedes them all". Withdrawn after the rebuttal. |
| 14b | Accepted | `claude_docs/skills.md`, "Subagents": a reason for each skill, the halves of the checklist included. |

### Rebuttal

```text
Rebuttal of four parts of your findings, sent back once with counter-evidence: withdraw each one, or keep it with new evidence. The rest was accepted and fixed; do not recheck it. Stay read only, as before; no WebFetch, no subagents. Answer in one short table: | Part | Withdrawn or kept | Evidence |.

1b (from your finding 1, your "Refuted by": checks should print a fault for an ADR whose Critique says PENDING). Rejected. Counter-evidence: `grep -h -A2 '^## Critique' claude_docs/decisions/009[1-5]-*.md` shows "the user chose on 2026-12-16 to leave it for later". CLAUDE.md, section "claude_docs/ is Claude's": "fix every other fault in the same turn". A fault on PENDING would be one no session can fix without overriding a choice of the user, so checks would stay red. What changed instead: checks now fails on an Accepted ADR from 0089 whose Critique neither says PENDING nor names a report that holds "## Independent critique" (function critique_report), and `claude_docs/checks --open-points` lists each PENDING one ("no critic has attacked it yet"). Run `claude_docs/checks --open-points | grep 'no critic'`.

1d (from finding 1c: no "Proposed" status). Rejected. Counter-evidence: the status says whether a decision is in force, and an ADR "Decided by: Claude, approved by user" is in force once the user approved it; the critique checks a decision in force, it does not make it one. The PENDING mark, now listed by --open-points, says what "proposed" would say for the critique, without a fourth status in the register (README of decisions) and in STATUS_PATTERN (checks:39). A decision the critique changes gets a new ADR that supersedes it, per claude_docs/README.md, "When to write what".

11b (from finding 11: task names, Taskfile.yml, mise.toml, flake.nix in skills). Rejected. Counter-evidence: CLAUDE.md names them itself: section "Commands" (`task verify`, `check`, `lint:commits`, `lock:check`, `test:unit`, `task docs`), section "How to work here" (`task check`, `task test:unit`, the long tasks), and the "Where to look" line "`Taskfile.yml`, `mise.toml` and `mise.lock` → claude_docs/code/scripts.md". CLAUDE.md is kept in line by Claude in the same turn as a change, so these are the stated interface, not facts that move behind the skill's back. ADR 0089 now says: a skill may name what CLAUDE.md names. Accepted in the same finding: paths without backticks or with a `monados/` prefix, options `monad.*`, `.github/<file>` paths, workflow display names of more than one word, and `.claude/` paths a doc names and is missing are now caught (checks, check_skills_agnostic and NAMED_PATH_PATTERN); `.github/PULL_REQUEST_TEMPLATE.md` is gone from /consegna.

14a (from finding 14: ADR 0089 bundles several decisions). Rejected. Counter-evidence: claude_docs/README.md line 156: "When the ADRs in force of one subject grow, they are merged into one ADR that supersedes them all, and keeps the mark of each choice of the user." The subject is how the skills work; 0089 merges 0065 and 0088 on it. Accepted in the same finding: the per-skill allocation is now argued in claude_docs/skills.md, section "Subagents", one reason per skill.
```

```text
I withdraw all four parts: I reran each piece of counter-evidence and it holds. I have no new evidence to keep any of them.

| Part | Withdrawn or kept | Evidence |
| --- | --- | --- |
| 1b | Withdrawn | `grep -h -A4 '^## Critique' claude_docs/decisions/009[1-5]-*.md` shows "the user chose on 2026-12-16 to leave it for later". A check that failed on PENDING would therefore stay red against a choice of the user. The finding's real point was that nothing checks a critique happened, and that now holds. `claude_docs/checks` lines 450-456 skip PENDING and otherwise require a named report that holds the critique heading. The check works on the live tree: it prints "0089-…: its critique names no report that holds one, and is not marked PENDING" and exits 1. `claude_docs/checks --open-points \| grep 'no critic'` lists 0090 to 0096. |
| 1d | Withdrawn | Under this design the critique checks a decision already in force; it is not a condition for being in force. The PENDING mark, listed by `--open-points`, records what "proposed" would have recorded for the critique. A decision that the critique changes gets a superseding ADR, as README "When to write what" says. I found no case that this design breaks. |
| 11b | Withdrawn | CLAUDE.md names every disputed item. Line 25: `Taskfile.yml`. Lines 34 and 42: `task check`, `task test:unit`. Lines 67-68: `task verify`, `check`, `lint:commits`, `lock:check`, `test:unit`. Line 134: `flake.nix`. Lines 158-159: `Taskfile.yml`, `mise.toml`. ADR 0089 line 76 and README line 214 now state "may name what `CLAUDE.md` names". My original finding gave no evidence beyond that argument. |
| 14a | Withdrawn | The merge rule is at `claude_docs/README.md` lines 159-160, not 156; the text is as quoted. The per-skill allocation is now argued in `claude_docs/skills.md` lines 54-61, one reason per skill. That includes why the checklist is split in halves, "while the reviewer reads the whole checklist itself", which answers the missing-risk part of my finding. |
```
