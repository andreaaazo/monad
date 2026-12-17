<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# claude_docs

What Claude knows of monados, written, ordered and checked by Claude alone: the user
does not edit it. `monados/CLAUDE.md` holds what every session needs and points here;
this file says how the folder is made and how to keep it. The decisions behind it:
`claude_docs/checks --decisions claude_docs`.

## What is here

Read from the top down, from wide to narrow:

| Path | What it holds | When it changes |
| --- | --- | --- |
| `overview.md` | how the parts of monados connect, end to end, each step with its doc | when a connection changes |
| `principles.md` | the principles every change is judged against | when the user changes one |
| `sources.md` | how Claude reads the documentation of today, at its source | when a way of reading changes |
| `critique.md` | how a skill gets its work attacked by an independent critic, and uses subagents | with `.claude/agents/`, in the same change |
| `skills.md` | the skills of `.claude/skills/`: roles, flow, the coordinator and its lanes, boundaries, names; and `.claude/settings.json` | with the skills, in the same change |
| `code/` | each path of monados as it is today, with the reason of each fact | with the code, in the same change |
| `topics/` | the same, for what no single path owns: CI, the release | with the code, in the same change |
| `decisions/` | the decisions, each with what was rejected and why | never: a new ADR replaces an old one |
| `reports/` | the report of each analysis, by "Reports": a photo of its date, not of today | never: each analysis adds one |
| `evals/` | the seeded faults that measure what `/revisiona` and its critics find | when their bar changes, or misses a fault |
| `templates/` | the shape of a new slice doc, doc and ADR | when the shape changes |
| `checks`, `checks-cases` | the checks of this folder, by "Checks", and the planted cases that prove them | when a rule here changes |

## Finding a doc

- The doc of `monados/A/B` is `code/A/B.md` when it exists, otherwise `code/A.md`.
  `flake.nix` and `flake.lock` share `code/flake.md`; `Taskfile.yml`, `mise.toml`
  and `mise.lock` share `code/scripts.md`; `.claude/skills/` has `skills.md`, the files
  of the coordinator (`lead.md`, `.claude/hooks/`, `/lead-coordina`, `.claude/settings.json`)
  its part `skills/coordinator.md`, and `.claude/agents/` has `critique.md`.
  `README.md` has no doc: it is read as it is.
- A doc that has parts lists them at its top.
- A topic exists only when no path of monados owns the subject.
- The ADRs in force of an area: `claude_docs/checks --decisions AREA...`, with the area
  and the areas above it (`modules/boot modules monados`). A decision on every slice
  holds for each one too. The whole history is the register, `decisions/README.md`.
- The open points of every doc: `claude_docs/checks --open-points`.

## Writing

- English, in plain words and short sentences, as the rest of the repo.
- Every file starts with the SPDX header, as this one: `REUSE.toml` does not
  cover this folder.
- Paths of monados are written from `monados/` (`modules/disks/layout.nix`).
  Paths of these docs are written from `monados/` too, so they start with
  `claude_docs/` (`claude_docs/code/tests.md`).
- A path outside `monados/` is written from the root of the repo (`tools/checks/`,
  `.github/`). When monados has the same path, "the root" comes right before it,
  on the same line: the root `Taskfile.yml`, the root `scripts/ci/install-mise`.
- Only the facts of today. What was true before goes to an ADR, or nowhere: git
  has it. A report holds the facts of its own date.
- Each fact with its reason, and with how it was verified: on the pinned source,
  in a VM, by a benchmark, or not verified.
- Absolute dates (December 2026), never "now" or "recently".
- "(the user decided)" after a choice of the user.
- Nothing that the code or a generated file already says: no copy of
  `docs/options.md`, no list of what `ls` shows, except the table of the slices
  in `code/modules.md`.
- A new doc, slice doc or ADR starts from its file in `templates/`.

## Limits

- `monados/CLAUDE.md` has 200 lines at most: it loads in every session.
- A doc has 300 lines at most. Past that, `X.md` gets a folder `X/` next to it,
  with its parts. `X.md` stays where it is, keeps what holds for every part, and
  lists the parts at its top, so no link breaks. The parts follow the
  subfolders of the code when it has them (`code/installer/iso.md` for
  `installer/iso/`), otherwise one subject each.
- An ADR holds the decision of one subject.
- The register has 300 lines at most. Past that, `decisions/README.md` keeps
  the years, and each year has its own register, `decisions/<year>.md`.
- A report is never split, as it is never rewritten; a design holds 200 lines and an
  implementation 150, outside its critique, as a session reads it whole (ADR 0118).
- `checks` has 2800 lines at most, `checks-cases` 800, by `skills/learning.md`.

## Reports

- Each analysis keeps its whole report in `reports/<kind>/YYYY-MM-DD-<subject>.md`:
  the date of the analysis, and what it is about in kebab-case. A second one on the
  same day and subject ends in `-2`. The kinds (ADR 0100):

  | Kind | Written by | Subject |
  | --- | --- | --- |
  | `devops` | `/devops-analizza` | its focus, or `all` |
  | `designs` | `/progetta` | what it designs |
  | `reviews` | `/revisiona` | the path or slice, `pr-<number>`, the branch, `design-<subject>` for a design, `changes` for the uncommitted ones, or `eval` and `eval-normal` for the seeded faults |
  | `reviews` | `/implementa`, `/devops-implementa` | `implementation-<subject>`: what they implemented, the proof of each test, and the critique of its diff |
  | `security` | `/security-analizza` | its focus, or `all` |
  | `reliability` | `/sre-analizza` | its focus, or `all` |
  | `plans` | `/staff-pianifica` | its area, or `all` |
  | `incidents` | `/sre-indaga` | what failed |
  | `studies` | Claude, outside the skills | the question it answers |

- A study is kept when the user asks for it, or when the analysis leads to an ADR: the
  Context of the ADR then links it in one line, and stays short.
- A report of a skill holds its section "Independent critique" before its "Sources",
  as `critique.md` says: the level of its run first; then, when a critic ran, its brief
  and its reply word for word, and the verdict and evidence of each finding. A critique
  is an analysis too, so it is never dropped.
- The report of an implementation, `implementation-<subject>` in `reviews/`, holds what
  `/consegna` needs in a new session: each agreed point, done or not, the proof of each
  test with its command, what was not verified, the way back, and the critique.
- A report starts with the SPDX header, its title, the line `- Skill: /<name>` of the
  skill that wrote it, the line `- Cost:` of its run, which `checks --cost` prints at its
  end (ADR 0116), and the commit of `HEAD` it read; its sections follow, in order,
  the numbered items of the "Report" of that skill, each as a heading `## <Title>` with
  no number, the form the check of the critique reads, an item marked "only for" or "at
  the ... level" left out when it does not apply. It is in English.
- A report is a photo of its date: never rewritten, moved or renamed, like an ADR. What
  it found and still holds lives in the docs; what the user decided on it, in the ADRs.
  A design the user changes in the conversation gets a new report.
- A report is not a source of the facts of today. Read it to compare an analysis with the
  one before, or to implement what it proposes, and verify each fact again first.

## An argued choice

Every decision, of an ADR or of a report, says why it is the best one and why each
other one loses, in this shape (after MADR 4.0.0, `adr/madr`,
`template/adr-template.md`, read on 2026-12-16; ADR 0090):

- **Drivers**: the criteria, in order of weight, each from a principle or a design
  characteristic. A choice of the user is a constraint, not a driver.
- **Options**: the status quo and at least two real options, in a matrix of option and
  driver; each cell with its evidence and how sure it is.
- **Why it wins**: the drivers it wins on and by how much, the one it loses on and why
  that is accepted.
- **Rejected**: each other option, the driver it loses on, its evidence, and what would
  make it win.
- **Risks**: each risk of the chosen option, its mitigation, and the test or check that
  proves the mitigation; without one, it is a hope, and is called so.
- **Confirmation**: the test, check or benchmark that fails when the code leaves the
  decision, or "none" and why.
- **Critique**: the report that keeps the critique, the strongest objection, and how it
  ended; or `PENDING` and why, which `checks --open-points` then lists.

No gate proves a choice the best there is: the gates prove it the best against stated
criteria, on evidence, after a critic that did not make it tried to break it.

| Gate | What it stops | Who holds it |
| --- | --- | --- |
| Evidence | a claim with no source anyone can rerun | the critic |
| Alternatives | fewer than the status quo and two real options; a rejected one without the driver it loses on | `claude_docs/checks` for the shape, the critic for the substance |
| Critique | an ADR or a report of a skill with no critique, unless marked `PENDING`; a finding with no verdict or no evidence | `claude_docs/checks` |
| Confirmation | a decision with no check that keeps it, that does not say so; a placeholder such as "TBD"; a risk with no proof | `claude_docs/checks` |
| Door | a one-way door without the approval of the user | principle 17 |

`claude_docs/checks` reads the shape of each ADR from 0089 on; an older ADR is a photo of
its date, and stays as it was written.

## Order

Claude orders this folder as it grows, without asking (ADR 0099):

- A fact lives in one doc, the doc of its path. Found in two, it stays there and
  leaves the other; found in the wrong doc, it moves.
- A doc that moves or changes its name takes its links along: every path to it in
  `monados/CLAUDE.md` and here is rewritten (`claude_docs/checks` prints the ones left).
- An ADR on `main` never moves and is never renamed; only its status line changes, and
  its `Details:` line, which follows its doc when the doc moves. A report never moves
  and never changes.
- When the ADRs in force of one subject grow, they are merged into one ADR that
  supersedes them all, and keeps the mark of each choice of the user.
- What a session had to read in the code because the doc did not say it goes into
  the doc: how the part works and why, never a copy of the code.

## When to write what

| What happened | What to write |
| --- | --- |
| The code changed | the doc of its path, in the same change: replace the old text |
| The code moved without its doc, as the checks show | the doc of its path, from the code as it is; an ADR when the commits took a decision |
| The commits the checks list changed nothing the doc says | the line `In line with: <commit>` below its title, with the commit of `HEAD`; the same when `--changed`, in the hook of a lane, lists a changed path whose doc says nothing it changed, which the doc then changes by that line alone; for a topic, one such line can call for it in each topic that names it, all six (`skills/learning.md`) |
| How the parts connect changed | `overview.md` too |
| A session learned from the code what a doc did not say | that doc, by "Order" |
| The checks printed a fault | fix it in the same turn, and say so in one line |
| A decision with real alternatives, which the user took or which is costly to undo | a new ADR from `templates/adr.md`, argued by "An argued choice" and attacked by a critic, and its line in the register |
| Any other choice, with its reason | the doc of its path only, with no ADR |
| A decision changed | a new ADR with the line "Supersedes: NNNN"; in the old ADR only the status changes, to "Superseded by NNNN"; a draft of a lane is rewritten in place instead, by "The register" |
| One line of a decision in force changed, the rest of it kept | a new ADR whose Context names the ADR and the line it changes, and which wins on that line; no "Supersedes", which replaces a whole ADR, and the old ADR stays as it is, in force (the user decided, 2026-12-17) |
| A change to how this folder is made | an ADR of the area `claude_docs`, "Decided by: Claude", when it passes the bar of an ADR |
| A slice was added | `code/modules/<slice>.md` from `templates/slice.md`, and its line in `code/modules.md` |
| A slice was removed | delete its doc and its line; its ADRs change only their status, to "Deprecated" |
| A new open point | the "Open points" of its doc |
| An open point was resolved | delete it; when a decision resolved it, an ADR |
| A doc passed 300 lines | split it, by "Limits" |
| An analysis ran | its report in `reports/`, by "Reports"; never change an earlier one |
| A skill changed, its structure kept | `skills.md` and the skill, with no ADR |
| A skill missed a fault that the user, CI or a machine found | recorded in the same turn: its bar, the checklist or the phases of that skill, with the source, and its row of "Escapes" in `skills.md`, written by a session other than the one that erred, dispatched by the coordinator to the lane that owns `.claude/skills/`; for `/revisiona` and its critics, a case of `evals/` too (ADRs 0103, 0111) |
| A critic caught a fault, accepted, blocking or important in its reply | a lesson in the column Lesson of its verdicts, by `critique.md`; applied in a batch by `skills/learning.md` |

## The register

- `decisions/README.md` is a table: ADR, date, area, decision, ordered by number. A
  line is only added at the end, and a line on `main` is never changed or removed.
- It holds only what never changes. The status of an ADR is in its file only.
- The next number is the one after the last line. Numbers are never reused.
- An ADR of a lane is a draft until its pull request merges: it takes the number after
  the last line of `main` when the lane took it. When another lane landed first with
  that number (`claude_docs/skills/landing.md`), the lane takes the next free one as it
  lands, renaming its draft and the links to it, so no ADR on `main` is ever renamed;
  `claude_docs/checks` fails on two ADRs of one number, and on a register whose numbers
  do not strictly increase.
- Until its pull request merges, a draft may be rewritten in place, its line in the
  register included, when its decision changes before it reaches `main`; its Context
  says what changed and why. A new ADR that supersedes a draft would leave on `main`,
  for good, an ADR that was never in force there.
- The area is the path of monados the decision is about (`modules/disks`,
  `installer`), or the topic (`release`, `ci`) when no path owns it.
- A decision that replaces others ends its title with "(supersedes NNNN, NNNN)".

## Checks

Nothing in CI checks this folder (ADR 0099), so Claude runs `claude_docs/checks` from
anywhere in the repo at the first task of a session, and before it ends a turn that
wrote here. It prints nothing and exits 0 when all is in line; each line it prints is a
fault to fix. `checks-cases`, which it sources, holds its planted inputs, run in a folder
of `mktemp`. Its `--help` lists what it checks:

- the limits of lines, of the checks too, outside `reports/`, and every SPDX header;
- the register against the ADRs: a file for each line and a line for each file, the
  numbers in strictly increasing order, the status and the area of each ADR, its
  `Details:` line, and for an ADR in force the doc it names;
- no conflict marker in `CLAUDE.md` or this folder: a line that starts with `<<<<<<<`
  or `>>>>>>>` and then a space or its end, as `git diff --check` reads one, since a
  conflict staged with its markers passes every other check. A report that quotes a
  conflict indents it, since the landing runs `git diff --check` on every file too;
- the slices against their docs, and against the table of `code/modules.md`;
- the paths of monados that the docs name. The ADRs, the reports and `evals/` are not
  read, since they name the paths of their date or of their commit;
- the skills and agents of `.claude/` free of the facts of the code: no path of a
  folder of the code or of `.github`, no option, no host, no workflow file or name of
  more than one word, no line number, which all move with the code; a skill reads them
  from the docs when it runs, and may name what `CLAUDE.md` names (ADR 0100);
- the one setting of Claude Code, `.claude/settings.json`, which holds only the agent
  `lead` (ADR 0099);
- the tools of the coordinator, in `lead.md`, without `Skill`, and its four hooks, there
  and nowhere else, their models, the same rules word for word in its two prompts, and its allowlist, which must deny and
  allow the commands and reads of a fixed table, and allow each command in a `bash`
  fence of `/lead-coordina`; the guard of its watch on a table of planted boards and
  records; the view of its queue on a planted ledger; its board command on planted
  records, and its watch on a failing board (ADRs 0103, 0114, 0115);
- the "Precedence" of the skills, word for word the same but for its third item, in
  each skill but those it lists, and the two halves of the checklist of `/revisiona`,
  one row for each of its sections and none empty;
- the shape of each ADR from 0089 on, by "An argued choice": every section there,
  without a placeholder, enough options and rejected ones, a proof for each risk, and a
  Critique that names its report or says `PENDING`;
- the "Independent critique" of each report of a skill from 2026-12-17 on, with its
  level before its first subsection, and the verdict and the evidence of each finding,
  unless the level is light, no subagent found anything, or `Plan` ran alone (ADR 0120);
- each report of a skill dated from 2026-12-18 on that the tree adds against `main`, so
  never a report already there, which no fix may rewrite: its line `- Skill:`, naming a
  skill the table of "Reports" lets write its kind; its line `- Cost:`; for a design or
  an implementation, its lines outside `## Independent critique` to `## Sources`; its
  sections against the numbered items of the "Report" of that skill; at the normal and
  full levels, the gravity of each row, read from its reply under the header Gravity, a
  row of the verdicts for each grave row of a reply, a lesson of a known kind, one for
  each grave accepted finding, and the lines Count equal to the verdicts and, but for a
  mutation trial, to the rows of their replies (`critique.md`). Each skill whose "Report"
  names a report numbers its sections, and a `SKILL.md` stays within 500 lines, the limit
  Claude Code advises (`skills.md`, "Add supporting files");
- the `Stop` hook of `lane.md`, the one hook beside those of the coordinator, word for
  word as ADR 0112 sets it, and its script `.claude/hooks/lane-stop`, executable, with
  the end record it writes on a table of planted inputs (ADR 0113);
- the docs behind their code: the commits since a doc last changed, or since its line
  `In line with: <commit>` when that is newer, on what the doc covers. A doc of `code/`
  covers its path, by "Finding a doc"; a topic covers each path it names, outside
  `monados/` too, so naming a path is what puts it under the check; `skills.md` covers
  `.claude/skills/`, `skills/coordinator.md` the files of the coordinator, `critique.md`
  covers `.claude/agents/`. The generated files do not count: the locks, the pages and
  histories of the benchmarks, `docs/options.md` and each `facter.json`. A doc not yet
  in git counts as in line; a folder with no doc prints `no doc:`. `overview.md` and
  `principles.md` are not checked this way: the first changes with a connection, the
  second only by the user.

Its modes, beside the checks:

- `--changed`: only the faults whose line names a changed path or starts with its
  folder, and each changed path whose doc, by the map of the docs behind their code, did
  not change; the `Stop` hook of a lane runs it (ADR 0112).
- `--metrics`: for each skill, from the repo alone, its runs, levels, verdicts, the
  gravity of what it accepted, tokens, cost, minutes, lessons, escapes and lines, then
  the reverts on `main` and how many a postmortem names; a report before 2026-12-18 with
  no line `- Skill:` goes to its one writer, or to `unknown`.
- `--due`: the signals of the rules, one line each with the skill it asks for, nothing
  when none: a subagent that gave nothing in five runs, a lesson open, a revert no
  postmortem names, `/revisiona` not evaluated since its bar changed, the plan of the
  area `claude_docs` due, and a level whose last five runs, by their median, cost more
  dollars or minutes than its budget (`skills/learning.md`).
- `--cost SESSION`: the line `- Cost:` of a run, from its transcripts (ADR 0116).
- `--open-points` and `--decisions`, as "Finding a doc" says.
