<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The independent critique

How a skill gets its work attacked by a reader that did not write it, how much of it
each run gets, and how it uses subagents. The decision is ADR 0103; which skill uses
which subagent at each level is in `claude_docs/skills.md`; how the reviewer and its
critics are measured is in `claude_docs/evals/README.md`. Every fact of Claude Code here
was read in `code.claude.com/docs/en/sub-agents.md`, `code.claude.com/docs/en/skills.md`
and `code.claude.com/docs/en/permission-modes.md` on 2026-12-16, under the section
named.

## Why

- An agent that wrote a piece of work in a conversation tends to confirm it in the same
  conversation (the user observed it, December 2026). A subagent that is not a fork
  starts with a fresh context and does not see the conversation ("What loads at
  startup"), so it reads the work without the reasons that made it.
- An empty context removes the anchoring on the conversation, not the blind spots of the
  model, which the critic shares. So no finding is taken on trust, in either direction:
  every verdict rests on evidence, and what evidence cannot settle goes to the user.

## The level of a run

A critique costs: one critic cost 230,374 tokens and 13 minutes on 2026-12-16, and the
round that answered its rejected findings 243,482 tokens
(`claude_docs/reports/studies/2026-12-16-critic-and-subagents.md`). So each run gets the
critique its risk asks for, as a large company gives a small change one reviewer and a
launch a review board:

| Level | When | Subagents |
| --- | --- | --- |
| light | the work changes nothing a machine, the ISO or the pipeline runs: docs that change no rule, tests added with no assertion removed or weakened, names; an incident of SEV 3 | none |
| normal | every other run: a two-way door that reaches the machines or the pipeline; a change of a skill, of the critic or of `claude_docs/checks`, whose failure is silent; an incident of SEV 2; an audit with a focus | one critic |
| full | a one-way door; what can stop a machine or open it: the bootloader, the initrd, the kernel, the disks and their encryption, the persistence, the users and their privileges, what listens on the network, the substituters, keys and secrets; a job of CI that writes or holds a key; the release; an incident of SEV 1; an audit of every dimension | up to three, as `claude_docs/skills.md` says for each skill |

- The skill sets the level at the start of its run, from the request and the doors and
  blast radius of the checklist of `/revisiona`, and writes it with the rule that set
  it. Between two levels, the higher one wins. When its work shows a higher level, it
  raises it, and never lowers it; `/consegna` sets it again from the change, and keeps
  the higher of the two, since an author can misjudge its own work.
- A level the user names in the arguments wins, higher or lower; a lower one is written
  as the user's choice.
- At the light level no subagent runs, and the report says why in its "Independent
  critique".

## The critic

- `.claude/agents/` holds the critic, and two agents that are never subagents: `lead`,
  the coordinator, and `lane`, a session in a lane, each a main session as
  `claude_docs/skills/coordinator.md` says.
- `.claude/agents/critic.md` may use only `Read`, `Grep`, `Glob`, `Bash` and `WebSearch`
  (`tools`, "Restrict which tools a subagent can use"): no tool that edits, no MCP
  tool, no subagent, no `WebFetch`. It keeps Bash to rerun evidence (`nix eval`, `gh`,
  `grep`), and Bash can write: that part is read only by its words.
- What else holds its Bash is the permission mode of the session, not the critic. In
  auto mode the classifier checks each action of a subagent with the rules of the
  session, then its work and its report before Claude reads it ("How auto mode handles
  subagents" of `permission-modes.md`); in default mode a command outside the allow
  rules asks the user; in `acceptEdits` or `bypassPermissions` nothing but its words
  holds it. So `critic.md` sets no `permissionMode`: auto mode ignores it, and so do
  `acceptEdits` and `bypassPermissions` ("Permission modes" of `sub-agents.md`), and in
  default mode the prompts already hold. A hook of the subagent would block a command,
  but ADRs 0103, 0112 and 0115 allow only the four hooks of `lead` and the one of `lane`
  (the user decided).
- `disallowedTools` alone is not enough: a run on 2026-12-16 with `disallowedTools:
  Edit, Write, NotebookEdit, Agent, WebFetch` still had every MCP tool of the session,
  `Skill`, `EnterWorktree` and `SendMessage`, as its own list of tools showed. The
  allowlist held in a later run that day: the critic listed only `Read`, `Bash` and
  `WebSearch`, beside `Yield` and `SubagentHandback` of the harness; that build had no
  `Grep` or `Glob` at all, in the parent session either
  (`claude_docs/reports/studies/2026-12-16-risk-levels-and-evals.md`). Each reply of
  the critic opens with its tools, so each report shows which definition ran.
- It runs at effort `medium` (the user decided), on the model of the session.
- It loads `monados/CLAUDE.md`, as every custom subagent does, so it knows the rules of
  the repo; it gets no conclusion.
- Claude Code finds a project subagent by walking up from the directory where the
  session started ("Choose the subagent scope"). From the root of the repo, start the
  session in `monados/`, or add it with `/add-dir monados`, which loads its
  `.claude/agents/`. When `critic` is still not found, the skill launches a
  general-purpose subagent with the text of `critic.md` as its brief, at effort
  `medium`, and writes in the report that the critic was read only by its words.
- In the session that wrote `critic.md`, on 2026-12-16, `critic` was not found right
  after the file was written, and was found later in the same session; the
  documentation says the folder is watched, so the delay is not explained.

## The brief

- The work: the diff, the path of the report, the design, the decision. For a change
  that writes docs and ADRs too, the whole diff, written before the critic runs.
- The bar: the files to judge it by, named one by one.
- Never the verdict of the author, how sure the author is, or what it should find. A
  report or a design is the work itself, its argument included: the critic attacks the
  argument as written.
- The rules that only words hold in a subagent: no `WebFetch`, no long test, nothing
  written in the working tree.
- A question that asks for evidence: "Find what is wrong. Each finding with evidence
  anyone can rerun."
- For a diff, the fidelity of its docs: the critic reads the doc of each path the change
  touched before its code, writes what the doc says the change does, then finds where
  the code does otherwise. A doc that misleads the next session is a finding, since
  that session trusts the doc and does not read the code again (`monados/CLAUDE.md`,
  "Where to look").
- For a design, the request as the user gave it, with the question beside the bar: does
  the design do what was asked, no less and no more?

## The verdicts

The skill reruns the evidence of each finding before it writes a verdict, never on
trust:

| Verdict | When | What the report holds |
| --- | --- | --- |
| Accepted | the evidence holds | the fix, and the proof that it works |
| Rejected | counter-evidence refutes it | the counter-evidence, as a command and its output, or a source and its line; "I think" is not evidence |
| To decide | evidence cannot settle it: a trade-off, a taste, a one-way door | why, and the recommendation; it goes to "To decide" for the user |

- A row of the verdicts takes the number of its finding in the reply: `1`, split into
  `1a`, `1b` when its parts get different verdicts. When more than one subagent replies,
  the second and later take a capital letter in all they write: `### Reply A`, rows `A1`,
  and the lines `- Critic A:` and `- Count A:`, since the checks hold a line Count to the
  reply of its letter; a mutation trial takes the letter M.
  Its gravity is read from that reply, under the header Gravity wherever the column
  stands, kept whole even inside a code fence, never from a cell of the author; a row of
  gravity blocking or important in a reply has its row in the verdicts, so no grave
  finding is left out. A number in two tables of one reply keeps its graver gravity. A
  gravity that is not blocking, important or minor fails the checks: ask the critic
  again, since its reply is never edited.
- The column Lesson names what the finding changes beyond this work, by its kind:
  `bar:` a line of a bar, with the case that proves it; `case:` a case of an evaluation;
  `check:` a fault of `claude_docs/checks` or a test; `hook:` a hook; `held:` followed by
  the file of the bar that already said it, in backticks, when the skill did not follow
  it; `work:` a fact of this work, of no class. An accepted finding of gravity blocking
  or important owes one; the others may hold one or none. What a lesson does next, and
  who applies it: `claude_docs/skills/learning.md` (ADR 0111).
- The rejected findings of gravity blocking or important go back to the same critic
  once, with their counter-evidence, through `SendMessage`, which keeps its context and
  starts no new subagent. It withdraws them or keeps them with new evidence. What it
  keeps after that round goes to "To decide": the user settles it.
- A rejected minor finding does not go back: it keeps its counter-evidence in the
  verdicts, and the reply stays whole beside it. By the scale of gravity a minor finding
  changes nothing a machine does, and the round is not cheap: it resumes the critic with
  its whole context, 243,482 tokens in 49 seconds on 2026-12-16 against 230,374 tokens
  in 13 minutes for the critique itself (whether that counts tokens billed or held in
  context is not documented). So the findings that go back go in one message.

## The report

The report of the work holds, before its "Sources":

```markdown
## Independent critique

- Level: light, normal or full, at effort <`${CLAUDE_EFFORT}`>, because <the rule of "The level of a run" that set it>.
- Critic: `.claude/agents/critic.md` (or a general-purpose subagent with its text).
- Count: N findings: A accepted, R rejected, D to decide; W withdrawn after the
  rebuttal; U settled later by the user for the critic. Cost: T tokens, M minutes, as
  the completion of the subagent reports them.
- Plan, when it ran: N options it found that the author did not, C choices it changed.
- Trials, when they ran: N hypotheses they settled, each with its result rerun.

### Brief

The brief as it was sent, word for word.

### Reply

The reply of the critic, word for word: its table, its runner-up, what it found right.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted | the fix and its proof | bar: the line, and its case |
| 2 | Rejected | the counter-evidence; withdrawn, or kept and sent to "To decide" | |

### Rebuttal

The rejected findings as sent back, and the answer of the critic, word for word.
```

- The level, and the lines Critic and Count of each subagent that ran, stand in the
  list before the first subsection: `claude_docs/checks` reads them there, never in a
  brief or a reply, which quote other words.
- At the light level the section holds its first line only, with "No subagent ran."
  after the rule. A critic with no finding says so in its count, "0 findings", and its
  reply stays whole, with no verdicts. A design at the full level, where `Plan` alone
  ran, holds its line Plan and no Count, no reply and no verdicts (ADR 0120). A mutation
  trial that killed every mutant writes `- Count M: 0 findings: 0 accepted, 0 rejected,
  0 to decide; N killed`, and gives each killed mutant the gravity minor, which owes no
  row.
- The brief and the reply are kept whole, so anyone can rerun the critic's own evidence
  against a verdict.
- `claude_docs/checks` fails on a row of the verdicts with no verdict among "Accepted",
  "Rejected" and "To decide", or with no evidence; on a report of `designs/`,
  `reviews/`, `devops/`, `security/`, `incidents/`, `reliability/` or `plans/` dated
  from 2026-12-17 on with no "Independent critique", the first day after the rule, or
  with no level; and on a critique at the normal or full level with no verdicts, unless
  each of its subagents, lettered ones too, counts 0 findings, or a design at the full
  level ran `Plan` alone. On a report dated from 2026-12-18 on that the tree adds
  against `main`, at the normal and full levels, it fails too on a row with no row of
  its number in a reply, on a row of a reply with no gravity of the scale, on a grave
  row of a reply with no row in the verdicts, on a lesson of no kind above, on a grave
  accepted finding with no lesson, when the sums of the lines Count differ from the
  verdicts, and when the N of a line Count, but for `Count M`, whose N counts survivors
  only, differs from the rows read in its reply. A row is read when its number is bare,
  `1` or `A1`, in a table with a column Gravity; a table with none is judged only when
  its reply, under the letter of its critic, holds no other. So N is the findings of the
  reply, before any is split, and a row the checks cannot read fails there: ask the
  critic again, never change N.
- `claude_docs/checks --metrics` sums the counts of each skill, and `--due` names a
  subagent that gave nothing in the last five runs of a skill in which it ran.
- The counts measure what each subagent is worth (principle 18). After five runs of a
  skill in which a subagent ran, it is taken out of that skill when it gave nothing
  there: no accepted finding of gravity blocking or important, none settled by
  the user for it, no option or changed choice for `Plan`, no settled hypothesis for a
  trial, no survivor that became a test for a mutation trial. "U" is written when the
  user settles a finding later, in the ADR or doc it changes, since a report never
  changes.
- The counts say how often a critic is right, never what it missed. The evaluation of
  `claude_docs/evals/` measures that: the seeded faults that the reviewer and each
  critic of `/revisiona` found, against the same diff, at the normal and the full level;
  the reviewer alone gives the light one.

## Subagents

- At most three subagents in one run of a skill (the user decided). Sending a finding
  back to the same critic does not count: it starts no new one.
- Every subagent runs at effort `medium`, to burn fewer tokens (the user decided): the
  critic by the `effort` of its definition, which "Overrides the session effort level"
  (`sub-agents.md`, the field `effort`); `Plan`, `Explore` and a general-purpose
  subagent by the `effort` parameter of the call, which each skill names where it
  launches one. Without either, a subagent inherits the `effort` of the session, set by
  level (ADR 0119; "Choose an effort level").
  Only the variable `CLAUDE_CODE_EFFORT_LEVEL` would override them all; it was unset on
  the PC on 2026-12-16.
- No subagent reads the web through a summary. The critic has no `WebFetch`; `Plan` and a
  general-purpose subagent keep it ("Available tools"), so their brief forbids it; the
  `web-fetch` subagent is never launched. These hold by words only.
- A subagent returns its findings in the table of the critic, each with its evidence. The
  skill verifies each one before it uses it, as for the verdicts above: a subagent is
  confident in the same tone whether it is right or wrong.
- The kinds: `critic` judges, alone or one per half of an audit; the built-in `Plan`
  designs on its own: it has no tool that edits, but keeps Bash, and does not load
  `CLAUDE.md` ("Built-in subagents"), so its brief names `monados/CLAUDE.md` first; a
  general-purpose subagent runs a short trial in its own scratch copy, never in the
  working tree: a hypothesis of `/sre-indaga`, or a mutation trial of `/implementa`.
- A mutation trial makes four to six mutants of the change, each one small fault a test
  should catch (a value changed, a definition dropped, a condition inverted, an element
  left out of a list, an assertion relaxed), runs `task test:unit` on each, and returns
  each mutant in the table of the critic, with the test that failed or "survived", and a
  gravity of the scale, minor for a killed one, which its brief asks for; its lines in
  the report are `- Critic M: a general-purpose subagent, mutation trial` and its own
  Count, as above. It runs at effort `medium` and in the background, and its brief holds
  the rules it keeps by words: its own scratch clone outside the working tree, every new
  file added to git, `task test:unit` and nothing longer, no `WebFetch`, nothing written
  in the working tree. A test proven red only by the revert of its change can still miss
  the faults the change is likely to have. Google runs mutation testing on the diff,
  with few mutants chosen for interest, in the code review of 6,000 engineers (Petrović
  and Ivanković, "State of Mutation Testing at Google", ICSE-SEIP 2018, its abstract on
  `research.google`, read on 2026-12-16). Its row of the verdicts is a survivor:
  accepted with the test that kills it, or rejected with the job of CI whose test sees
  it.
- The turn: the `effort` and `disallowed-tools` of a skill hold only for the turn that
  started it ("Frontmatter reference" of the skills), and a subagent in the background
  reports "in a later turn" ("Run subagents in foreground or background"). So a skill
  waits for its subagents in the turn that started it, with the tool that pauses until
  they report when the session has one (`Yield` in the session of 2026-12-16, where the
  report of a subagent also arrived inside the turn that launched it, while Claude kept
  working). Without one, it keeps its rules by words in the later turn, no `WebFetch`
  and the bar it started with, and its report says so.
- Not `isolation: worktree`: the worktree branches from the default branch, not from the
  uncommitted changes (the field `isolation`), so it sees neither them nor
  `claude_docs/` while it is untracked.
- Not `context: fork` in a skill: the skill would run as a subagent, and the user would
  see only its summary.

## Open points

- An ADR written at the full level stays `PENDING` until a session names the report of
  its `/revisiona` there: no step does it yet (ADR 0120).
- The critic had run twice on 2026-12-16, both times outside a skill, on the changes
  that made it and that set the levels: 14 findings, 230,374 tokens and 13 minutes, then
  14 findings, all accepted, 130,682 tokens and 8 minutes
  (`claude_docs/reports/studies/2026-12-16-critic-and-subagents.md`,
  `claude_docs/reports/studies/2026-12-16-risk-levels-and-evals.md`). The counts of the
  first five runs of each skill say whether it pays.
- No mutation trial had run by 2026-12-16: the counts of its first five runs say
  whether it pays, as for any subagent.
- Whether a skill can block one subagent type, such as `web-fetch`, with
  `disallowed-tools: Agent(web-fetch)`: documented for settings and the CLI only, and
  not tried.
