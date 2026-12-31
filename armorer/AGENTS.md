<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Armorer

## What Armorer is

- Armorer is the design system for Monad, in `armorer/`. Its input is the Figma file
  below. Its code is written in Go (the user decided, ADR 0020): today the colour tokens,
  the space and the shape, the measures of a canvas and of a result, the motion of a change
  and the styles of the text, as data, with their reader, the generator of the neutrals and
  of the families of colour, the check of the contrast and of the order of the roles, the
  style sheet and the views resolved in JSON.
- The Figma file *Personal Brand → Main* defines the brand: its strategy, the selected
  art direction, the colours and their uses (ADR 0004). Before any work, read it through
  the Figma MCP server: Brand Foundations and Color Specification whole, but for its old
  Brand Book frame, then the frames the task needs. Its link stays out of the repo, which
  is public. If the Figma MCP does not answer or the file cannot be found, stop at once
  and tell the user. Where a doc differs from the file, the file wins: say so, and fix the
  doc.
- The type of that file is a template and no source: never open its page Typography, nor
  the type specimens of its UI Kit (the user decided, ADR 0029). Armorer's type comes from
  its own brief, ADRs 0030 and 0031.
- `README.md` holds, under "Design characteristics", what every change is judged against,
  and the specs of what the project must do: the skills judge and plan by them.
- Never read `../assets/`: its brand book and exports are old, and the brand comes only
  from the Figma file (the user decided). `../monados/` holds the operating system, and
  `../tools/` the shared repository checks.

## How to work here

- **Never run a long test on the machine of the user: long tests run in CI** (ADR 0001):
  the long tests of "Commands", and any trial longer than a couple of minutes. On it only
  the fast checks and the unit tests, unless the user asks; say what is left to CI.
- Answer the user in Italian. Everything written in the repo is in English.
- The user writes the code. By default give snippets, verified first in a scratch copy
  outside the working tree. Edit the project only when the user explicitly asks ("fallo
  tu"): then only the files the change needs, and run the fast checks.
- "Dimmi soltanto" or "non modificare": answer the design question, try in scratch only.
- `.ai-docs/`, `CLAUDE.md` and `AGENTS.md` are the exception: Claude keeps them in line by
  itself, in the turn of the decision or the change (ADR 0001); under "dimmi soltanto",
  once the user lets you edit.
- `CLAUDE.md` and `AGENTS.md` are one text, byte for byte: the first for Claude Code, the
  second for the agents that read that name. A change to one is made to the other in the
  same change. Where they, `.claude/` or `.ai-docs/` say Claude, read the agent that works
  in the session.
- A work is what one pull request ships: an increment with its design, reviews and fixes,
  or a report that ships alone. It has its own git worktree, `.claude/worktrees/<work>`,
  made from the default branch of the forge by its first skill, the one started with no
  worktree named; each next step names it, and a skill started elsewhere enters it first
  (ADR 0017).
- A skill that changed files ends with one commit of them in that worktree, as the user
  alone and signed as git is set. A commit message is one header line,
  `type(scope): subject`, with a type and a scope that `../CONTRIBUTING.md` lists under
  "Names": no body, no trailers, no Co-Authored-By.
- Never push, open a pull request, or commit in the checkout of the user: `/consegna`
  brings the work there, squashed and not committed, and the user commits, pushes and
  opens the pull request. Only the session where the user started `/manager-gestisci`
  pushes the branch of a work, opens its pull request and has it merged (ADR 0173).
- Nothing but `CLAUDE.md`, `AGENTS.md`, `.claude/` and `.ai-docs/` names or points to
  `.ai-docs/` or what it holds, directly or not (a path, an ADR, a report, a sentence that
  sends the reader there): not the code, a commit, a branch, a pull request, an issue or a
  README. A change inside it is described by what changes (ADR 0002).
- Others may write here: read the changes not yet committed, and each new file, before
  editing; never overwrite changes that are not yours, and ask when a file differs from
  what you expect.
- Never raise your privileges, and never work around a denied permission.
- No tool is assumed: find the one the project uses, from "Commands", its files, or what
  the machine has, and say which one you used.

## Commands

The skills name each command by its name here, never by its text. A command the project
does not have reads "none", and the skills say what is left unchecked; the verify may be
several commands, in order.

| Name | Command | What it runs |
| --- | --- | --- |
| the fast checks | `cmp AGENTS.md CLAUDE.md && git diff --check -- . && task --dir .. check` | instruction parity, whitespace on unstaged tracked changes, and the check CI runs on the whole repository: formats, lints, licences and the generated files (36.6 s on 2026-12-21) |
| the unit tests | `task test:unit` | the Go tests of Armorer, three packages of them in a pinned browser: 13 to 36 s on a busy machine, most of it in `tokens/` and `results/` (2026-12-26) |
| the verify | `task --dir .. verify`, then `PR_TITLE='type(scope): subject' task --dir .. lint:title` | what CI runs on a pull request: the fast checks, the commit messages, the locks and the unit tests of the whole repository, then the title |
| the docs | `task generate` | the files of `tokens/generated/`, the neutral and chromatic tokens, the style sheet, the resolved views and the list of the roles, and `results/generated/texts.md`, the words of the results to read, after a change to a token, to a rule of `tokens/rules/`, to `results/monados.json` or to what writes them; the documents are written by hand |
| the long tests | none | no Armorer suite yet |
| the renders | none | no component renderer yet; the three pictures, `docs/slide.png`, `docs/cover.png` and `docs/sheet.png`, are drawn by their tests (`.ai-docs/code/docs.md`) |

## Principles

The 21 principles of `.ai-docs/principles.md` bind every change and every snippet: one
that breaks them is wrong even when it works. Read them whole before you design, write or
review. Broken most easily: no comments in code but the license header and directives with
their reason (7), the schema before the code (3), a test with every change (4), nothing
speculative (10), no silent fallback (11), data apart from code (12), never from memory,
each claim with its source (15), the user's yes on a one-way door (17), and every claim
of what is seen made from a render (19).

## Map

| Path | What it is |
| --- | --- |
| `README.md`, `CHANGELOG.md` | scope, design characteristics and proposed first trial; every change to the tokens and to the contract of a result |
| `tokens/` | the decisions of the system, as data, with their tests: the colour tokens, the space and the shape, the measures of a canvas and of a drawn result, the motion of a change, the styles of the text, the rules of the neutrals and of the families of colour, what is generated from them, the pairs with their contrast, the gaps between roles, and the official schemas that hold the tokens |
| `docs/` | how to use Armorer, for who has only the package: the colour, the text, the space and the shape, the motion, a measured result, a web page, a slide, a cover and a sheet, to copy too, and a program that reads no CSS, with the tests of what they take from the data |
| `results/` | the contract of a result, as a schema, with the cases it takes and refuses, the register that makes results of the contract out of those of monados, and the list of its words, to read |
| `cmd/generate/` | the command that derives each generated file |
| `fonts/` | the four open families, the style sheet that gives a page their faces, the list of their origins and SHA-256, and the test that refuses any other font in the whole repository |
| `internal/dtcg/` | the reader of the design tokens, and the official test suite it runs |
| `internal/css/` | the writer of the style sheet |
| `internal/views/` | the writer of the resolved views, in JSON |
| `internal/roles/` | the writer of the list of the roles, to read |
| `internal/register/` | the writer of the words of a register, to read |
| `internal/result/` | the reader of a result, which refuses by name what leaves its contract, judges its differences and writes the words of a page, an image, a slide, a sheet and a cover |
| `internal/browser/` | what opens a page in the pinned browser, reads it, draws it and prints it |
| `internal/oklch/`, `internal/contrast/`, `internal/ramp/` | a color as sRGB shows it, the contrast of two colors, of each pair and each gap a file names, and the generator of a ramp from its rule |
| `go.mod`, `go.sum`, `mise.toml`, `Taskfile.yml`, `scripts/` | the Go module, its pinned Go and browser, its tasks and the script of each |
| `.ai-docs/`, `.claude/` | what Claude knows of the project, and its skills |
| `.agents/`, `.codex/` | the same skills and critics for Codex: links, no second text |

## Where to look

From wide to narrow, only the lines you need. Send independent calls in one message: each
request reads the whole context again.

1. `.ai-docs/overview.md`: how the parts connect. For a design,
   `.ai-docs/topics/design.md` too: what the project supports, the gates the user
   signed, the route, the accessibility target.
2. Before you change a path, its doc: `.ai-docs/code/<path>.md`, or the one of the
   nearest folder above it. `.claude/` → `.ai-docs/skills.md` and
   `.ai-docs/critique.md`; `.agents/` and `.codex/` → `.ai-docs/codex.md`; what spans
   several folders, as CI and the release → `.ai-docs/topics/`. Then search the path in
   `.ai-docs/` and `.claude/` for each file that names it.
3. Why: the ADRs in force of its area and of the areas above it, by the register
   `.ai-docs/decisions/README.md` and the status of each. Never propose a rejected
   alternative again unless its context changed, and say what changed. "Decided by: user"
   and "(the user decided)" stand until the user changes them.
4. The code, for the lines you change and what the docs do not say: a doc in line with its
   code is trusted.

## The skills

The skills of `.claude/` act as the roles of an engineering company and of a design agency
(ADR 0001). "The flow" and "The next step" of `.ai-docs/skills.md` say which comes after
which. Under Codex a skill written `/name` here is started as `$name`; read
`.ai-docs/codex.md` before one runs there: it says what the words of Claude Code mean under
Codex. The user alone starts `/manager-gestisci`, whose session starts the others in their
place. You start one only (ADR 0174):

- when the user asks for it: by its name, by its work ("fai la revisione"), or with a yes to
  the one you named;
- when the brief that started your session names that of `/manager-gestisci`, and that one
  says so;
- as the `Next step:` of a skill, in the same worktree, when that brief lets you go on.

Even then, never start a review or a crit of a work in the session that made it, nor
`/consegna` in one that the manager runs, since the manager delivers: name it, and stop.

- A product idea: `/pm-definisci`. A change: `/progetta`, `/implementa` one increment at a
  time, `/consegna`; `/revisiona` at the full level. The direction: `/staff-pianifica`.
  CI/CD: `/devops-analizza`, then `/devops-implementa`. Security, reliability,
  performance and quality: `/security-analizza`, `/sre-analizza`, `/perf-analizza`,
  `/qa-analizza`. Before a launch: `/sre-analizza prr`. A failure: `/sre-indaga`. A
  question on a part: `/spiega`. Every session to its end, with the user away:
  `/manager-gestisci`.
- Design, as an agency works (`.ai-docs/agency.md`): research, `/ricerca-analizza`; the
  brief, `/strategia-definisci`; the routes, `/direzione-esplora`; the identity,
  `/brand-disegna`; the system, `/sistema-progetta`; an experience, `/ux-progetta`; the
  words, `/copy-scrive`; accessibility, `/a11y-analizza`; the crit of a design or of what
  is built, `/direzione-critica`.
- Before you start any other request, check which skills cover it, or would do it better
  with their bar and critic (a change that reaches a deployment, the pipeline or a critical
  part, or that changes what people see or use): name each, in the order of "The flow",
  the first with its argument ready to copy, and why, then wait. In doubt whether the user
  asked for a skill, name it and wait. Never do their work without them unless the user
  asks.

## `.ai-docs/` is Claude's

Claude alone writes, orders and checks it (ADR 0001). Beside it, `CLAUDE.md` and
`AGENTS.md`: no other copy of either, no hook, no setting of Claude Code, and a skill or
an agent only when the user asks (ADR 0001).

- Read `.ai-docs/README.md` before you write there.
- A change to the code rewrites the doc of its path, in the same change; a decision that
  passes the bar of an ADR gets its own, in the same turn.
- A rule on how to use Armorer has one home, outside: the description of the one thing it
  is about, or the page of `docs/` that joins several. The increment that ships it writes it
  there, and leaves in `.ai-docs/` its reason, the rejected options and a pointer.
- Learn once: what you had to read in the code because its doc did not say it goes into
  that doc, the idea and its reason, never a copy.
- When the user shows a fault a skill let pass, write its row of "Escapes" of
  `.ai-docs/skills.md` that turn; a fault of CI or of a deployment goes to
  `/sre-indaga`, which writes it once the cause is known.
- A skill, or a rule of this file, improves only on the yes of the user, or of the session
  of `/manager-gestisci` while they are away (ADR 0174). When a fault passed a skill, or
  its critic caught one that no line of its bar covers, propose the line that would have
  caught it, word for word, and where it goes (the bar of the skill, or this file when
  every session needs it), and let them choose ("The proposal" of
  `.ai-docs/skills/learning.md`).
