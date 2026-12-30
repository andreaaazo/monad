<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Principles

These principles are binding for every change to the project, and for every snippet
given to the user. A change that breaks one of them is wrong even when it works. Where a
principle cannot apply as written (a shell script has no schema, a JSON file has no
types), its nearest rule applies. Each principle but the 19th names its facts of this
project in the doc of its path, never here.

## 1. Modular monolith in vertical slices

- The project is one monolith: one build and one lock, built and checked as a whole. It
  is modular inside, and its modules are vertical slices.
- A slice is one capability from end to end. It owns its namespace, its schema, its
  implementation, its tests and the part of the documentation generated from its schema,
  all in one folder.
- A slice talks to the rest only through its declared interface. It never reads or sets
  the internals of another slice.
- A slice that needs something asserts the fact it needs, not the slice that provides it
  today. It names another slice only to use its interface.
- Adding a capability adds one folder and one import. Removing it deletes the folder, its
  import, and its wiring. Nothing else changes, unless other slices use its interface:
  which ones do is in the doc of the modules.
- Code goes to a shared core only when every part needs it. There are no `utils`,
  `common`, `misc` or `helpers` folders.

## 2. Clean Architecture

- The top folders are layers. Dependencies point towards the schema, never outwards. The
  table of what each layer may depend on lives in `claude_docs/overview.md`.
- Policy (what the system is) lives in configuration and data. Mechanism (how it is
  done) lives in the modules and the core.
- Frameworks are used through their interfaces inside the modules, never leaked into the
  data.
- The composition root is the only place that knows every layer, and it only wires them.

## 3. Schema-first design

- The schema comes first. Before the implementation of a capability, write its interface:
  name, the strictest type that fits, a default only when one value is obviously right, a
  description, and an example where it helps.
- The schema is the single source of truth for validation (types reject bad data as early
  as possible), documentation (generated from it), tests (they assert what it accepts and
  rejects) and the data the project writes.
- The strictest type: an enumeration over a string, a tagged union over a free map, closed
  records, bounded integers, a path type for paths. Never "any".
- A setting without an obviously right default has none, so its user must state it.
- Every setting has a description. A check fails otherwise.

## 4. Testing pyramid

- Every change ships with tests at the lowest level that can catch its failure, and every
  fixed bug gets the test that reproduces it.
- Most tests are static and unit tests; fewer test whole systems; the fewest build or
  start them. The levels are in the doc of the tests.
- The tests of a slice live in the slice.
- Every level that exists runs in a task, and in CI.

## 5. Production code

- Everything committed is production code: complete, working and checked. No TODO,
  FIXME, placeholders, dead code, commented-out code, debug output or experiments.
- Reproducible: every tool and input is pinned by a lock. No build reads the time, the
  environment or the network without a hash.
- Deterministic: a generated file is byte-identical from one run to the next; an
  exception, such as the results of a benchmark, is named in its doc.
- Every failure is handled and reported. Scripts follow one strict template with
  documented exit codes, and every message says what failed and where.
- Secure by default, by principle 16.
- The fast checks pass before anything is handed over.

## 6. Explicit over implicit

- No construct that hides where a name comes from, or that a parser cannot check.
- Imports are listed by hand. Discovery by folder only where it is the point, and named
  in the doc of its area.
- Every module names what it uses, so an error points at its source.
- An override of a priority or a default appears only where it is the point, and the
  reason is recorded in the doc of its area.
- Scripts say each call in full: no abbreviated option, no program found by chance on
  the machine, no path that could be read as an option.
- Nothing depends on the environment of the machine: global configuration and shell
  settings are ignored explicitly where they could leak in.
- Versions are pinned, never "latest".

## 7. No comments in code

- Code carries no comments. The only exceptions are the license header and directives
  for linters and tools, with their reason on the same line. The version after a
  dependency pinned by commit is such a directive, when the updater reads it.
- Not allowed: explanations, section banners, commented-out code, TODO and FIXME, notes.
- An explanation lives where it is checked or read: in names (files, settings, variables,
  functions), in the descriptions of the schema (they become the generated docs), in the
  usage text of scripts, in commit messages, and in `claude_docs/` for decisions.
- This applies to every file of the project, to the snippets given to the user, and to
  the snippets in `claude_docs/`.

## 8. Best practice first, workaround last

- For every problem, look in this order: the native mechanism (an option of the
  framework or of the tool, its own configuration file); how the upstream projects solve
  it, checked on their pinned sources; the documented upstream approach.
- A workaround (a wrapper script, string munging, a forced override to silence a
  conflict, a patch, an impure trick) is the last option, used only when no supported way
  exists. Then say so explicitly, explain why, and record it in the doc of its area.
- When the user asks whether something is a workaround, answer honestly, with evidence.

## 9. Single source of truth

- Every fact lives in one place: the list of modules in its composition root, the
  documentation of a setting in its schema, the version of a tool in its lock, every
  choice about a deployment in its data.
- A derived value is computed, never copied.
- A generated file is never edited by hand, and a check proves it is in line.

## 10. Essential only

- Build what is needed now, nothing speculative: no setting, abstraction or dependency
  without a present use.
- Nothing is installed without a reason.
- No compatibility with old programs unless the user decided otherwise: what current
  programs still need is not old.

## 11. Fail fast, fail loud, strict by default

- Errors surface as early as possible: at the type check, at check time (every linter on
  its strictest settings, warnings treated as errors), or at build time. Never at runtime
  in a deployment.
- No silent fallback: a missing fact is an error, not a default.

## 12. Data apart from code, generated apart from hand-written

- What differs between deployments is data, in its own files, with no logic and no
  comments.
- A program never patches the text of a file, and never assembles code as text. A
  generated file has one owner and is rewritten whole.
- A program that rewrites a file a person also edits changes only its own values, and
  keeps every other one.

## 13. Consistency

- Follow the existing patterns before inventing one: the script template, the layout of a
  slice, the names of tasks (see their docs in `claude_docs/code/`). A new pattern is a
  decision, and it gets an ADR.

## 14. Developer experience and CI/CD

- Every change is also judged by its effect on the developer experience and on CI/CD, and
  it is judged against the best practice and the right choice, not against what exists
  today. An existing task, script or workflow is no precedent when a better practice
  applies: question it, say why, and propose the better one.
- A change that adds something a developer or the pipeline must run, see or keep in line
  ships with that part, and the reason is stated. For example:
  - a generated file comes with its task, its check task, and the wiring of that check into
    the fast checks, and so into CI;
  - a new tool comes pinned, with its lock, and covered by the automated updates;
  - a new test level comes with its task, its CI job, and the setup that job needs.
- Ask these questions whenever a change touches DX or CI/CD:
  - How does a developer find it? The list of tasks, the usage text of the script, the
    docs.
  - Is the local command the same one CI runs?
  - What keeps it in line, and does CI fail when it drifts?
  - What does a failure tell the developer to do next?
  - What does it cost in CI: time, cache, runners? Can it run in parallel or be skipped
    when nothing it covers changed?
  - Do the updates stay automated and the pipeline reproducible (each step of CI pinned by
    its digest, tools pinned by lock)?
- CI runs the same tasks a developer runs. No logic lives only in the configuration of CI.
- A decision the user recorded stands until the user changes it, even when a better
  practice exists: name the better practice and the reason, and let the user decide. Such
  decisions are marked "(the user decided)" in the docs, and "Decided by: user" in the
  ADRs.

## 15. Current documentation first, never invent

- Before writing code, read the documentation of the version in use. Never write an
  option, a flag, a function or an API from memory: memory is often out of date, and it
  produces deprecated code or misses a better option that arrived recently.
- The reference is the version the project pins, in its locks. Read it at the source, as
  `claude_docs/sources.md` says: the declaration in the pinned source, its release notes,
  the usage text and the documentation of the pinned version.
- Then compare with the latest upstream release and its current documentation, searching
  the web when needed. When a newer release deprecates what we use, or brings a better
  option, say so, and propose to move the pin (through its lock and the automated
  updates) rather than keep the old pattern. Never write code for a version newer than the
  pinned one.
- Deprecated code does not enter the repo: the build runs with no deprecation warning, and
  the fast checks fail on one.
- Name the source of every claim: verified on the pinned source, read in the upstream
  documentation (with its link and version), or not verified. When something cannot be
  found, say so; never guess a name.

## 16. Secure and private by default

- Every port, privilege, permission, capability, key and trusted source answers a need,
  and is the smallest that meets it.
- A control answers a threat, never a list of settings: `/security-analizza` models the
  threats.
- No secret in the repo, nor anywhere every user can read.
- The system tells the network and the vendors only what it needs, and keeps only what it
  needs.
- Each control has its test, as any other code (principle 4).

## 17. Reversible by default

- A two-way door is undone by rolling back to the previous release or reverting its
  commit, with nothing lost. Most changes are, and the tests catch them.
- A rollback brings back the code, never the data. A change that leaves what a rollback
  cannot undo is a one-way door: a schema of stored data, a migration, a key, an
  identifier others depend on, a published interface, a release.
- A one-way change comes with a migration plan, as steps in order; a backup of what it can
  lose; a test that runs before the release; and the explicit approval of the user on that
  point.

## 18. Measured, not assumed

- A setting chosen for speed, latency, size or power names the measure of its effect: the
  benchmark that fails when the setting loses it.
- What the project cannot measure is marked not measured in its doc, with the source of
  the effect it expects.
- A setting with neither a measure nor a source is not added. When speed conflicts with
  another characteristic, the measure says what the speed is worth.

## 19. Told what it cannot know, monadOS tunes itself

- This is what makes monadOS strong (the user decided, ADR 0178): it reads by itself all
  that a machine can tell, asks only what no machine can know, and tunes itself with the
  answer.
- An option is born when monadOS lacks a piece of information that it cannot find out by
  itself and that, once known, lets it configure the PC better: faster, more precise,
  lighter, by the design characteristics and these principles. It enters only when all four
  hold:
  1. Missing: the PC cannot read that information by itself; if it can, it is done
     automatically, with no option.
  2. Useful: the answer really changes the configuration.
  3. Measured: a trial shows the improvement, real and effective, with a number before and
     after; otherwise it is dropped. It tries the most common cases, not every possible
     answer: its purpose is that no option comes in and then proves useless.
  4. Nothing more: no new program and no new feature.
- The model is `monad.disks.*.holds`. The PC sees a disk and its size, never what will be
  kept on it; each answer changes how that content is written:
  - `vms`: no copy at each write, so an image does not scatter over the disk;
  - `gaming` and `data`: no compression;
  - `ai`: compressed on a SATA or USB SSD only.

  Its number is that of `vms`; the other answers owe none (the user decided).
- `bluetooth.mode` and `network.wifi` are of the same kind: they say a preference that the
  PC cannot know.
- It holds for what is new and for what exists already. On an option it wins over principle
  18, which lets in a setting not measured when its source is named.
