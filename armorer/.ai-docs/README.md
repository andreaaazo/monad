<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# .ai-docs

How this folder is made and kept; finding a doc is in `CLAUDE.md` and `AGENTS.md`, the
same text under two names.

## What is here

- `overview.md`: how the parts of the project connect. `principles.md`: the 21 principles,
  changed only by the user. `sources.md`: how a source is read. `critique.md`: the levels
  and the critic. `skills.md`, with its part `skills/learning.md`: the skills.
  `agency.md`, `craft.md` and `crit.md`: how the design skills work together, the
  standards of their craft, and how work that is seen is judged. `codex.md`: how the same
  skills and critics run under Codex.
- `code/`: each path of the project as it is today; `topics/`: what no path owns.
  `decisions/`: the ADRs and their register. `reports/`: each analysis, a photo of its
  date. `evals/`: seeded faults that measure the skills. `templates/`: the shape of a new
  doc, module or ADR, and of `topics/design.md`.

## The module file

- `go.mod` makes this folder a module of its own, so Go leaves it out of the package `armorer`.
  Tried on 2026-12-25 as a consumer, with a module that fetches Armorer from a clone: the zip goes
  from 174.3 MB to 3.4, and from 5,736 files to 522, all 5,214 left out being these. The program of
  the consumer, and `cmd/generate` run from it, gave the same bytes.
- It names no version of Go and no dependency: nothing here is built, and Renovate finds nothing to
  update. No test holds it, since code never names this folder. Without it nothing breaks but the
  size.
- **The package still holds `AGENTS.md`, `CLAUDE.md` and `.claude/`** (326 KB), which send an agent to
  this folder, and there it is not. They bind who builds Armorer, and a tool that works on a project
  reads the files of that project, not those of a package it uses (inferred). Whether `.claude/` goes
  out too is open.
- **To run a Go program that a report keeps,** delete this file in a scratch copy: they import
  `internal/`, and are run from the root of the module, as before. Of the 13 folders that hold one,
  three still build there today.

## The attributes

- `.gitattributes` says two things of this whole folder: `export-ignore`, no archive of GitHub and
  no ISO of monados takes it; `-check`, no format, lint or test of Python reads it. So a script that a
  report keeps stays as it ran, and is never formatted. REUSE still asks its license, and the test of
  the fonts refuses one kept here. The first goes with the second: what ships is checked.

## Writing

- English, plain words, short sentences. Every file starts with the license header of the
  project.
- Paths are written from the root of the project, so those of these docs start with
  `.ai-docs/`.
- Only the facts of today, each with its reason and how it was verified (on the pinned
  source, in a trial, by a benchmark, or not).
- Absolute dates. "(the user decided)" after a choice of the user. Nothing that the code or a
  generated file already says.

## Limits

- `CLAUDE.md` and `AGENTS.md` hold 200 lines, since every session loads one of them; a
  `SKILL.md` 500, loaded whole by each of its runs; a doc 300, read whole when it is
  needed.
- Past 300 lines, `X.md` stays, keeps what holds for every part and lists them at its top,
  and its parts go in a folder `X/`, by the subfolders of the code when it has them.

## Reports

- An analysis keeps its report in `reports/<kind>/YYYY-MM-DD-<subject>.md`, in kebab-case,
  with `-2` for a second one of the day. The kind is the one its skill names, or
  `studies`, outside the skills, kept when the user asks or when it leads to an ADR. In
  `reviews`, the subject is the path or part, `pr-<number>`, the branch, `changes`,
  `design-<subject>`, `eval`, `eval-normal`, or `implementation-<subject>`. In `crits`,
  the path or part, `changes`, `eval`, `eval-normal`, or `design-<kind>-<subject>`, its
  kind the folder of the design report.
- It is in English, and starts with the license header, its title, `- Skill: /<name>`,
  and the commit it read; a report that answers a review or a crit names its path there.
  Its sections are the numbered items of the "Report" of its skill, or of the section of
  the mode it ran (the `prr` of `/sre-analizza`), in order, each a heading `## <Title>`
  with no number; an item "only for" or "at the ... level" that does not apply is left
  out. "Independent critique", by `critique.md`, comes before "Sources".
- Once its run has ended, it is never rewritten, moved or renamed: what it found and still
  holds goes to the docs, what the user decided on it to the ADRs, and a changed design is
  a new report. Verify each of its facts again before you use it.
- It ships in the commit of the change it served, by `/consegna`; a report of an analysis
  with no code change ships alone, as its own change.
- A report that shows renders keeps them in a folder beside it, named as the report
  without `.md`, each file named by what it shows; they ship and stay with it (the user
  decided, ADR 0021), each at its size of use, and one an earlier report of the work
  shipped is named by its path, never copied again. For a design before code, the source
  of each render (the vectors or the page, and the command that turned it into the image)
  is kept there too, in `source/`: a render can be made again, and a later round changes
  the source, never draws it again from the image.
- An image of the work of others (a reference, a product of the category) is saved
  outside the working tree, in the one folder that "Level references" of
  `.ai-docs/topics/design.md` names, each file named by its origin and its date; the
  report names its origin, its date and what it shows, and it ships only with its licence
  for that use, recorded. A session that does not find an image there reads it again at
  its origin, and says when the origin changed. The notes, recordings and transcripts of
  research with people stay outside the repo.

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
- **Critique**: the report that holds it, the strongest objection and how it ended, or
  `PENDING` and why.

## When to write what

| What happened | What to write |
| --- | --- |
| The code changed, or moved without its doc | the doc of its path, replacing the old text; `overview.md` when a connection changed |
| A decision with real alternatives, which the user took or which is costly to undo | an ADR from `templates/adr.md`, attacked by a critic, and its line in the register; any other choice goes into the doc of its path, with its reason |
| A decision changed | a new ADR with "Supersedes: NNNN", and the status of the old one; when only a line of it changed, a new ADR whose Context quotes each line it wins on, and answers its reason; first search `.ai-docs/decisions/` for the words of what goes, and name each ADR in force that asks for it |
| A module was added, or removed | its doc from `templates/module.md`, and its line in `.ai-docs/overview.md`; or both deleted, and its ADRs "Deprecated" |
| A choice of design the user signed off: the brief, a route, the mark, a name, a grammar of names, a theme, the accessibility target | its ADR, area `design` or the path of the system, "Decided by: user"; its fact of today in `.ai-docs/topics/design.md`, from `templates/design.md`, and its row of "Engagement" there |
| An open point | the "Open points" of its doc, deleted once resolved |
| A skill changed | `.ai-docs/skills.md` and the skill, with no ADR while its structure is kept |
| A rule of every session changed | `CLAUDE.md` and `AGENTS.md`, the same text in both, byte for byte, in the same change |
| A skill missed a fault, or its critic caught one | "How a skill changes" of `.ai-docs/skills.md` |

## Order

- A fact lives in one doc, the one of its path; a doc that moves takes its links along.
- On the default branch only the status and the `Details:` line of an ADR change. When
  those in force of one subject grow, one ADR supersedes them all, and keeps each mark of
  the user.
- An ADR not yet on the default branch whose number was taken there gets the next free one
  when its work merges that branch: its Context says the old number, the docs and the
  register follow, and the reports stay as they are (the user decided).

## The register

- `.ai-docs/decisions/README.md` is a table ordered by number: a line is added at the
  end, never changed on the default branch. The status is in the ADR only. The area is the
  path the decision is about, or the topic (`ci`, `release`).
