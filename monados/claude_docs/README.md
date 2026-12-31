<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# claude_docs

How this folder is made and kept.

## What is here

- `overview.md`: how the parts of the project connect. `principles.md`: the 19 principles,
  changed only by the user. `sources.md`: how a source is read. `critique.md`: the levels
  and the critic. `skills.md`, with its part `skills/learning.md`: the skills.
- `code/`: each path of the project as it is today; `topics/`: what no path owns.
  `decisions/`: the ADRs and their register. `reports/`: each analysis, a photo of its
  date. `evals/`: seeded faults that measure the skills. `templates/`: the shape of a new
  doc, module or ADR.

## Writing

- English, plain words, short sentences. Every file starts with the license header of the
  project.
- Paths are written from the root of the project, so those of these docs start with
  `claude_docs/`.
- Only the facts of today, each in one sentence: its reason in a clause, its proof in a
  few words, as (pinned source, its file), (trial) or (not verified). Source lines, runs,
  dates and numbers stay in the report.
- Absolute dates. "(the user decided)" after a choice of the user.

## Limits

- `CLAUDE.md` holds 200 lines, since every session loads it; a `SKILL.md` 500, loaded
  whole by each of its runs; a doc 300, read whole when it is needed.
- In words (the user decided, 2026-12-19): a doc of a path or a topic holds 800; an ADR
  600; a report 800 without its "Independent critique", a design or a plan 1200; the
  rest is in "Writing" of `CLAUDE.md`.
- Words are counted with `wc -w` before the run ends, the critique left out for a report.
- Past a budget, cut; a file already past it must not grow. A budget the user raised is
  written under the title of its file:
  `- Budget: <words> words (the user decided, <date>)`.
- Past 300 lines, `X.md` stays, keeps what holds for every part and lists them at its top,
  and its parts go in a folder `X/`, by the subfolders of the code when it has them.

## Reports

- An analysis keeps its report in `reports/<kind>/YYYY-MM-DD-<subject>.md`, in kebab-case,
  with `-2` for a second one of the day. The kind is the one its skill names, or
  `studies`, outside the skills, kept when the user asks or when it leads to an ADR. A
  review and an implementation keep none (ADR 0051): `reviews` takes only `eval` and
  `eval-normal`.
- It is in English, and starts with the license header, its title, `- Skill: /<name>`, and
  the commit it read. Its sections are the numbered items of the "Report" of its skill,
  or of the section of the mode it ran (the `prr` of `/sre-analizza`), in order, each a
  heading `## <Title>` with no number; an item "only for" or "at the ... level" that does
  not apply is left out. "Independent critique", by `critique.md`,
  comes before "Sources".
- Once its run has ended, it is never rewritten, but a design until its first increment
  ships: what still holds goes to the docs, what the user decided to the ADRs. Verify each
  of its facts again before you use it.
- It ships in the commit of the change it served; one with no code change ships alone.

## The handover

- `claude_docs/handover.md`, in the worktree of the work, ignored by git: what a run leaves
  to the next session, in 400 words without its review, under the headings its skill
  names.
- Written after the commit it covers, whose hash is its first line. The skill that makes
  the change rewrites it; `/revisiona` only adds its section.

## An argued choice

Each decision, of an ADR or of a report:

- **Drivers**: the criteria, in order of weight, each from a principle or a design
  characteristic. A choice of the user is a constraint, not a driver.
- **Options**: the status quo and at least two real ones, in a matrix of option and driver,
  each cell with its evidence and how sure it is.
- **Why it wins**: on which drivers and by how much; the one it loses on, and why accepted.
- **Rejected**: each other one, the driver it loses on, its evidence, what would make it win.
- **Risks**: each with its mitigation and the test that proves it, or it is called a hope.
- **Confirmation**: what fails when the code leaves the decision, or "none" and why.
- **Critique**: the strongest objection and how it ended, or `PENDING` and why.

## When to write what

| What happened | What to write |
| --- | --- |
| The code changed, or moved without its doc | the doc of its path, replacing the old text; `overview.md` when a connection changed |
| A decision with real alternatives, which the user took or which is costly to undo | an ADR from `templates/adr.md`, attacked by a critic, and its line in the register; any other choice goes into the doc of its path, with its reason |
| A decision changed | a new ADR with "Supersedes: NNNN", and the status of the old one; when only a line of it changed, a new ADR whose Context names that line, and which wins on it |
| A module was added, or removed | its doc from `templates/module.md`, and its line in `claude_docs/overview.md`; or both deleted, and its ADRs "Deprecated" |
| An open point | the "Open points" of its doc, deleted once resolved; one that can lose data goes to the user as a work in the same turn |
| A skill changed | `claude_docs/skills.md` and the skill, with no ADR while its structure is kept |
| A skill missed a fault, or its critic caught one | "How a skill changes" of `claude_docs/skills.md` |

## Order

- A fact lives in one doc, the one of its path; a doc that moves takes its links along.
- On the default branch only the status and the `Details:` line of an ADR change. When
  those in force of one subject grow, one ADR supersedes them all, and keeps each mark of
  the user.

## The register

- `claude_docs/decisions/README.md` is a table ordered by number: a line is added, never
  changed on the default branch. The status is in the ADR only: "Accepted (NNNN)" when NNNN
  confirms it. The area is its path, or its topic (`ci`, `release`).
