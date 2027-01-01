<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# monados

## What monados is

- monadOS, the personal NixOS infrastructure of the monad monorepo: a NixOS flake built
  with flake-parts, its installer in Go, in `monados/`. Paths here start from `monados/`.
- `README.md` holds, under "Design characteristics", what every change is judged against,
  and the specs of what the project must do: the skills judge and plan by them.
- Beside it, in the monorepo: `../tools/` (`checks`, the linters and formatters of the
  whole repo; `commits`, commitlint and czg; `maps`, the maps of `../CONTRIBUTING.md`),
  the root `../Taskfile.yml`, `../scripts/`, and `../.github/` (CI, Renovate, the
  settings). Each pins its tools in its own `mise.toml` and `mise.lock`.

## How to work here

- **Never run a long test on the machine of the user: long tests run in CI** (ADR 0001):
  the long tests of "Commands", and any trial longer than a couple of minutes. On it only
  the fast checks and the unit tests, unless the user asks; say what is left to CI.
  A trial of a fault, or of what may never end, runs under a cap of memory and time: a
  stop by the cap is a fault seen.
- Answer the user in Italian. Everything written in the repo is in English.
- The user writes the code. By default give snippets, verified first in a scratch copy
  outside the working tree. Edit the project only when the user explicitly asks ("fallo
  tu"): then only the files the change needs, and run the fast checks.
- "Dimmi soltanto" or "non modificare": answer the design question, try in scratch only.
- `claude_docs/` and this file are the exception: Claude keeps them in line by itself, in
  the turn of the decision or the change (ADR 0001); under "dimmi soltanto", once
  the user lets you edit.
- A work is what one pull request ships: an increment with its design and the fixes of its
  critique, at most 1000 changed lines with its tests, or a report that ships alone. It
  has its own git worktree, `.claude/worktrees/<work>`, made from the default branch of the
  forge, or from the branch of the open pull request it fixes, by its first skill, the one
  started with no worktree named; each next step names it, and a skill started elsewhere
  enters it first (ADR 0043).
- A skill that changed files ends with one commit of them in that worktree, as the user
  alone and signed as git is set. A commit message is one header line,
  `type(scope): subject`: no body, no trailers, no Co-Authored-By.
- Never push, open a pull request, or commit in the checkout of the user: `/consegna`
  brings the work there, squashed and not committed, and the user commits, pushes and
  opens the pull request. Only the session where the user started `/manager-gestisci`
  pushes the branch of a work, opens its pull request and has it merged (ADR 0191).
- A delivery waits only for the checks of its pull request, never for those of the default
  branch or for its green, and adds no red of its own. On a red there, name `/sre-indaga`
  to the user at once: the repair goes in parallel (ADR 0190).
- Nothing but this file, `.claude/` and `claude_docs/` names or points to `claude_docs/`,
  `.claude/` or what they hold, directly or not (a path, an ADR, a report, a skill by its
  command, a sentence that sends the reader there): not the code, what a script writes, a
  commit, a branch, a pull request, an issue or a README.
  A change inside it is described by what changes (ADR 0002).
- Others may write here: read the changes not yet committed, and each new file, before
  editing; never overwrite changes that are not yours, and ask when a file differs from
  what you expect.
- Never raise your privileges, and never work around a denied permission.
- No tool is assumed: find the one the project uses, from "Commands", its files, or what
  the machine has, and say which one you used.

## Writing

What a person reads is as short as its reader needs: a commit header, a pull request, a
README, `../CONTRIBUTING.md`, a doc, an answer. The reader is the owner, who knows the
project.

- The point first, then only what the reader acts on.
- A fact is said once, in one sentence: nothing the diff, the code, a generated file or
  another section already says.
- Steps for a person are walked in order, on the program each names, from the state each
  reader starts in: what each needs first, what it uses up, and that it ends.
- No story of how it was found and no option not taken: they stay in the report or the
  ADR of the change. A claim names its source in a few words, never the trial behind it.
- Budgets: a commit header, 72 characters; a pull request body, 200 words, 300 for a
  one-way door; a bullet, 40; a table cell, 25; docs, ADRs and reports, by "Limits" of
  `claude_docs/README.md`.
- Past a budget, cut. When what the reader acts on still does not fit, ask the user for
  a higher one for that text: never drop it, never split to fit.

## Commands

The skills name each command by its name here, never by its text. A command the project
does not have reads "none", and the skills say what is left unchecked; the verify may be
several commands, in order.

| Name | Command | What it runs |
| --- | --- | --- |
| the fast checks | `task --dir .. check` | every linter and static check of the monorepo, with the evaluation of every host and the ISO |
| the unit tests | `task --dir .. test:unit` | the unit tests of the monorepo, with no virtual machine |
| the verify | `task --dir .. verify`, then `PR_TITLE='type(scope): subject' task --dir .. lint:title` | what CI runs on a pull request, but the tests of the slices and hosts it changes: checks, commit messages, locks, unit tests, then the title |
| the docs | `task --dir .. docs` | rewrites `docs/options.md` and the maps of `../CONTRIBUTING.md` |
| the long tests | `task test`, then `task bench` | the tests in virtual machines of slices, hosts and ISO, then the seven benchmarks: CI runs them after a merge, of those during a run only the last; a changed slice's or host's before too |

Each command runs from `monados/`; `--dir ..` runs a task of the root.

## Principles

The 19 principles of `claude_docs/principles.md` bind every change and every snippet: one
that breaks them is wrong even when it works. Read them whole before you design, write or
review. Broken most easily: no comments in code but the license header and directives with
their reason (7), the schema before the code (3), a test with every change (4), nothing
speculative (10), no silent fallback (11), data apart from code (12), never from memory,
each claim with its source (15), the user's yes on a one-way door (17), and no option that
turns out useless: a fact the PC cannot read, and a gain measured on the common cases (19).

## Map

| Path | What it is |
| --- | --- |
| `flake.nix`, `flake.lock` | the inputs, pinned; the flake imports `flake-modules/` only |
| `flake-modules/` | the composition root: it wires the layers, with no logic |
| `contracts/host/` | the schema of `monad.host`, what a host may say; `redact.nix`, what its hardware report may not |
| `contracts/person/` | the schema of `monad.people`, whose fields are in `roles/people.nix` |
| `core/` | on for every machine: only what every machine needs |
| `modules/<slice>/` | one slice each, behind `monad.<slice>.enable`, off by default |
| `roles/` | a role turns slices on and passes them its settings; a host has exactly one |
| `hosts/<name>/` | the data of one invented machine: `host.nix`, `facter.json` and `key.pub`; no real one enters the repository (ADR 0194) |
| `people/<name>/` | the data of one invented person, once for all their machines: `person.nix`, and their `*.sops.json` with their `owner.pub`; the name is their login |
| `installer/` | the offline ISO in `iso/`, the system that installs a cloud server in `memory/`, the Go program in `program/`, their test in `vm-test/`, the steps in `README.md` and `first-servers.md` |
| `docs/` | what a person reads, all generated: `options.md` and the pages of the benchmarks |
| `benchmarks/` | what the benchmarks share, and their histories in `results/`, written by CI |
| `template/` | the `flake.nix` that starts the folder of an owner, with their real machines and people |
| `scripts/` | one Bash script per task, at the path of its name, with its test beside it when it has one |
| `tests/` | what the tests share; the tests of a slice live in its folder |
| `Taskfile.yml`, `mise.toml`, `mise.lock` | the tasks of monados, and its pinned Go |
| `claude_docs/`, `.claude/` | what Claude knows of the project, and its skills |

## Where to look

From wide to narrow, only the lines you need. Send independent calls in one message: each
request reads the whole context again.

1. `claude_docs/overview.md`: how the parts connect.
2. Before you change a path, its doc: `claude_docs/code/<path>.md`, or the one of the
   nearest folder above it. `flake.nix`, `flake.lock` → `claude_docs/code/flake.md`;
   `Taskfile.yml`, `mise.toml`, `mise.lock` → `claude_docs/code/scripts.md`; `.claude/` →
   `claude_docs/skills.md` and `claude_docs/critique.md`; what spans several folders, as
   CI and the release, and what lives outside `monados/` → `claude_docs/topics/`. Then search the path in `claude_docs/` and
   `.claude/` for each file that names it.
3. Why: the ADRs in force of its area and of the areas above it, by the register
   `claude_docs/decisions/README.md` and the status of each. Never propose a rejected
   alternative again unless its context changed, and say what changed. "Decided by: user"
   and "(the user decided)" stand until the user changes them.
4. The code, for the lines you change and what the docs do not say: a doc in line with its
   code is trusted.

## The skills

The skills of `.claude/` act as the roles of an engineering company (ADR 0001). "The flow"
and "The next step" of `claude_docs/skills.md` say which comes after which. The user alone
starts `/manager-gestisci`, whose session starts the others in their place. You start one
only (ADR 0218):

- when the user asks for it: by its name, by its work ("fai la revisione"), or with a yes to
  the one you named;
- when the brief that started your session names that of `/manager-gestisci`, and that one
  says so;
- as the `Next step:` of a skill, in the same worktree, when that brief lets you go on.

Even then, never start a review of a work in the session that made it, nor `/consegna`
in one that the manager runs, since the manager delivers: name it, and stop.

- A product idea: `/pm-definisci`. A change: `/implementa`, one increment at a time, with
  its critics and their fixes, then `/consegna`; before them `/progetta`, only for a
  one-way door, or in a critical part with more than one real solution. A second reading,
  when the user asks: `/revisiona`. The direction: `/staff-pianifica`.
  CI/CD: `/devops-analizza`, then `/devops-implementa`. Security, reliability,
  performance and quality: `/security-analizza`, `/sre-analizza`, `/perf-analizza`,
  `/qa-analizza`. Before a launch: `/sre-analizza prr`. A failure: `/sre-indaga`. A
  question on a part: `/spiega`. Every session to its end, with the user away:
  `/manager-gestisci`.
- Before you start any other request, check which skills cover it, or would do it better
  with their bar and critic (a change that reaches a deployment, the pipeline or a critical
  part): name each, in the order of "The flow", the first with its argument ready to copy,
  and why, then wait. In doubt whether the user asked for a skill, name it and wait. Never
  do their work without them unless the user asks.

## `claude_docs/` is Claude's

Claude alone writes, orders and checks it (ADR 0001). Beside it and this file: no
other `CLAUDE.md`, no hook, no setting of Claude Code, and a skill or an agent only when the
user asks (ADR 0001).

- Read `claude_docs/README.md` before you write there.
- A change to the code rewrites the doc of its path, in the same change; a decision that
  passes the bar of an ADR gets its own, in the same turn.
- Learn once: what you had to read in the code because its doc did not say it goes into
  that doc, the idea and its reason, never a copy.
- When the user shows a fault a skill let pass, write its row of "Escapes" of
  `claude_docs/skills.md` that turn; a fault of CI or of a deployment goes to
  `/sre-indaga`, which writes it once the cause is known.
- A skill, or a rule of this file, improves only on the yes of the user, or of the session
  of `/manager-gestisci` while they are away (ADR 0218). When a fault passed a skill, or
  its critic caught one that no line of its bar covers, propose the line that would have
  caught it, word for word, and where it goes (the bar of the skill, or this file when
  every session needs it), and let them choose ("The proposal" of
  `claude_docs/skills/learning.md`).
