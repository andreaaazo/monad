<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# monados

What every Claude Code session needs before it touches monados. The rest of
what Claude knows of monados is in `claude_docs/`: "Where to look" says where.

## What monados is

- The personal NixOS infrastructure of the monad monorepo: a NixOS flake built
  with flake-parts, in `monados/`.
- `README.md` lists the design characteristics every change is judged against: minimal,
  bloat-free, declarative, reproducible, deterministic, verifiable, rigorous, and so on.
  In practice: take the strictest option that works, install nothing that is not needed,
  and never depend on the machine that runs the command.
- The rest of the monorepo: `tools/checks` (linters and formatters of the
  whole repo), `tools/commits` (commitlint, and czg to write a commit),
  `tools/monad-yamlfmt` (YAML formatter in Go), `tools/maps` (the maps of
  `CONTRIBUTING.md`, and the check of the lists of the benchmarks), the root
  `Taskfile.yml`, and `.github/` (CI, Renovate).
  Each module pins its own tools and has its own locks.

## How to work here

- **Important: never run a long test on the PC of the user. Long tests run in CI**
  (the user decided). It is about `task test:slice`, `task test:host`,
  `task test:iso`, `task iso:build`, the benchmarks, so also `task test` and
  `task bench`, which run them, and any trial that builds an image or starts a VM. On
  the PC run only what ends in a couple of minutes: `task check` and `task test:unit`.
  Then say what is left to CI, and start nothing longer unless the user asks for it.
- The user speaks Italian. Everything written in the repo is in English.
- The user writes the code of monados. By default give snippets, verified
  first in a scratch copy of the repo outside the working tree (in the
  scratchpad of the session, or in a `mktemp -d`). In the copy, `git add` every
  new file: `flake:check` and `test:unit` read the repo through `git+file://`.
  Edit files in monados only when the user explicitly asks ("fallo tu"); then
  change only the files the change needs and run `task check`.
- "Dimmi soltanto" or "non modificare" means: answer the design question and
  do any trial in scratch only.
- `claude_docs/` and this file are the exception to the rule on editing: Claude
  keeps them in line by itself, in the same turn as the decision or the change,
  without being asked (the user decided). "Dimmi soltanto" and "non modificare"
  still cover them: then record the decision once the user lets you edit.
- Never push or open pull requests: the user does, and makes and signs every commit that
  leaves the PC. A session commits only in a lane, to land or to refresh it, on its
  branch and `landed`, with `git -c commit.gpgSign=false`. A commit message is a single
  header line, `type(scope): subject`, with no body and no trailers (no Co-Authored-By).
- Work runs in lanes, one worktree of the root `.claude/worktrees/` per change
  (`claude_docs/skills.md`, "Lanes"). Other sessions may write here: read
  `git status` and `git diff HEAD` before editing, never overwrite changes that
  are not yours, and when a file differs from what you expect, say so and ask.
- Never run sudo, and never work around a denied permission.
- Prefer the native configuration of a tool to a helper script. The one
  exception: every task calls a script in `scripts/`.
- Do not delete the Docker volumes `monad-nix` and `monad-verify-nix`, and do
  not drop the git stash "wip: monados, github checks, tool bumps".
- The shell of the user is zsh: it has no `PIPESTATUS` and no `mapfile`, and
  its `path` is `PATH`, so never name a variable `path`; run such code with
  `bash -c`. In `rm`, guard variables as `"${dir:?}"`.

## Commands

- From the root, `task verify` runs what CI runs on a pull request but the title,
  `PR_TITLE='<title>' task lint:title`, and is short enough for the PC.
- After a change to an option: `task docs` rewrites `docs/options.md`, and
  `docs:check`, inside `check`, fails while it is out of line.
- The pinned nixpkgs, to read an option at its source (principle 15), from
  `monados/`; it writes nothing, `flake.lock` included:

  ```bash
  nix --extra-experimental-features 'nix-command flakes' eval --raw --inputs-from path:. nixpkgs#path
  ```

## Skills

`claude` in `monados/` opens the coordinator, `/lead-coordina`: it routes each request by
one table to a skill of `.claude/skills/`, a role of a large engineering company, run as a
session in a lane; it edits nothing, and dispatches what a rule here asks a session to do.
The critic, `.claude/agents/critic.md`, attacks their work as its risk asks. Any other
session names the next skill. Roles, flow, lanes: `claude_docs/skills.md`.

## Principles

Binding for every change to monados and every snippet given to the user: a
change that breaks one is wrong even when it works. One line each here; read
the full text in `claude_docs/principles.md` before you design, write or
review code.

1. Modular monolith in vertical slices: a slice owns `modules/<slice>/` from
   end to end, and talks to the rest only through declared options.
2. Clean Architecture: the top folders are layers, dependencies point towards
   the schema, and the composition root only wires.
3. Schema-first: the options come first, with the strictest type, a
   description, and a default only when one value is obviously right.
4. Testing pyramid: every change ships with tests at the lowest level that can
   catch its failure.
5. Production code: complete, pinned, pure and deterministic; `task check`
   passes before anything is handed over.
6. Explicit over implicit: no `with`, `let` over `rec`, imports listed by hand,
   long options in scripts.
7. No comments in code: only the SPDX header and directives for tools, with
   their reason.
8. Best practice first, workaround last: a workaround is said, explained and
   recorded.
9. Single source of truth: every fact in one place, derived values computed,
   generated files never edited by hand.
10. Essential only: nothing speculative, nothing installed without a reason,
    no compatibility with old programs.
11. Fail fast, fail loud: errors at evaluation, check or build, never on a
    machine; no silent fallback.
12. Data apart from code: hosts are data, and a generated file has one owner
    and is rewritten whole.
13. Consistency: follow the existing patterns; a new pattern is a decision.
14. Developer experience and CI/CD: judge every change by its effect on both;
    CI runs the tasks a developer runs.
15. Current documentation first: read the pinned sources, as
    `claude_docs/sources.md` says, never write an option from memory, and name the
    source of every claim.
16. Secure and private by default: every surface answers a need and a threat; no
    secret in the repo or the store.
17. Reversible by default: a one-way door comes with its migration plan, backup,
    test before `stable`, and the approval of the user.
18. Measured, not assumed: a setting for speed, size or power names its benchmark,
    or is marked not measured with its source.

## Map

| Path | What it is | Rule |
| --- | --- | --- |
| `flake.nix`, `flake.lock` | the inputs, pinned | imports `./flake-modules` only |
| `flake-modules/` | the composition root | wiring only, no logic |
| `contracts/host/` | the schema of `monad.host`: what a host may say; `redact.nix`: what its report may not | |
| `core/` | always on, on every machine | only what every machine needs |
| `modules/<slice>/` | bricks, each behind an `enable` switch, off by default | a host never turns them on |
| `roles/` | switches only: a role turns modules on | |
| `hosts/<name>/` | the data of one machine: `host.nix` and `facter.json` | data, never a module |
| `installer/` | the ISO in `iso/`, its program in `program/`, their test in `vm-test/` | does not import `core/` |
| `docs/` | what a person reads: `options.md` and the pages of the benchmarks | every page is generated |
| `benchmarks/` | what the benchmarks share, and their histories in `results/` | `results/` is generated |
| `scripts/` | one Bash script per task, at the path of its name | bounded to `monados/` |
| `tests/` | what the unit tests share | the tests of a slice are in its own `tests.nix` |
| `claude_docs/` | what Claude knows of monados: overview, principles, sources, skills, docs, ADRs, reports, evals, and its `checks` | Claude's alone |

## Where to look

Read from wide to narrow, only the lines you need, and stop once you know enough. Send
independent calls in one message: each request reads the whole context again (ADR 0118).

1. This file: the rules, the principles in one line each, the map.
2. `claude_docs/overview.md`: how the parts connect, end to end.
3. `claude_docs/principles.md`, whole, before you design, write or review.
4. The doc of the path: `claude_docs/code/<path>.md`, or, when that file does
   not exist, the one of the nearest folder above it (`modules/audio/server.nix`
   → `claude_docs/code/modules/audio.md`, `installer/iso/` →
   `claude_docs/code/installer.md`). `flake.nix` and `flake.lock` →
   `claude_docs/code/flake.md`; `Taskfile.yml`, `mise.toml` and `mise.lock` →
   `claude_docs/code/scripts.md`; `.claude/skills/` and `lane` → `claude_docs/skills.md`;
   `lead`, its hooks and `.claude/settings.json` → `claude_docs/skills/coordinator.md`;
   the critic → `claude_docs/critique.md`. What spans several folders, or lives
   outside `monados/` (CI, the release): `claude_docs/topics/`.
5. Why it is so: the ADRs in force of the area and of the areas above it, as
   `claude_docs/checks --decisions modules/disks modules monados` lists them.
6. The code: for the lines you change, for what the docs do not say, and to
   verify a claim. A doc in line with its code (`claude_docs/checks` lists the
   ones that are not) is trusted: the code is not read again only to learn how
   it works.

- Before you propose an option, a tool or a structure, check the ADRs of its area: never
  propose a rejected alternative again unless its context changed, and say what changed.
- "Decided by: user" in an ADR, and "(the user decided)" in a doc, mark a
  choice of the user: it stands until the user changes it (principle 14).

## `claude_docs/` is Claude's

Claude writes it, orders it and checks it alone, and the user does not edit it (the user
decided). What Claude knows of monados is this file and `claude_docs/`, nothing else: no
other `CLAUDE.md`, no hook but the four of the coordinator and the one of a lane, one
setting that opens it, and a skill or an agent only when the user asks (ADRs 0103, 0112, 0115).

- At the first task of a session in monados, run `claude_docs/checks`. Rewrite
  a doc it lists before you rely on it, and fix every other fault in the same
  turn; say so in one line.
- A change to the code rewrites the doc of its path in the same change, and a
  decision gets its ADR in the same turn, without being asked, when it passes
  the bar of an ADR in `claude_docs/README.md`. The old text is
  replaced, never kept below the new one: the past is in git and in the ADRs.
- Learn once: what you had to read in the code because its doc did not say it
  (how a part works, why it is so) goes into that doc, so the next session
  reads it there. Not a copy of the code: the idea and its reason.
- A skill learns too: a fault it let pass is recorded that turn, and goes into its bar
  with its source by a session other than the one that erred; one its critic caught
  gets a lesson, applied in a batch (the user decided, ADR 0111).
- Order it as it grows: split, move, merge and delete by the rules of
  `claude_docs/README.md`, which Claude keeps too.
- Before you write there, read `claude_docs/README.md`. Before you end a turn
  that wrote there, run `claude_docs/checks` again.
