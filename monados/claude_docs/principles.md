<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Principles

These principles are binding for every change to monados, and for every
snippet given to the user. A change that breaks one of them is wrong even
when it works. Where a principle cannot apply as written (a Bash script has
no options, a JSON file has no types), its nearest rule applies.

## 1. Modular monolith in vertical slices

- monados is one monolith: one flake and one `flake.lock`, built and checked
  as a whole. It is modular inside, and its modules are vertical slices.
- A slice is one capability from end to end. It owns its namespace
  (`monad.<slice>.*`), its schema, its implementation, its tests and the part
  of the documentation generated from its schema, all in one folder:
  `modules/<slice>/`. A role is a slice too: `roles/<role>.nix` owns its
  `attrTag` variant and its settings.
- A slice talks to the rest only through declared options, its public
  interface. It never reads or sets the internals of another slice.
- A slice that needs something of the system asserts the fact, such as GRUB
  being on, and not the slice that provides it today. It names another slice
  only to use its options.
- Adding a capability adds one folder and one import. Removing it deletes
  the folder, its import, its switch in the roles and its line in
  `tests/default.nix`. Nothing else changes, unless other slices use its
  options: which ones do is in `claude_docs/code/modules.md`.
- Code goes to `core/` only when every machine needs it. There are no
  `utils`, `common`, `misc` or `helpers` folders.

## 2. Clean Architecture

- The top folders are layers. Dependencies point towards the schema, never
  outwards:

  | Layer | May depend on | Must not |
  | --- | --- | --- |
  | `contracts/` | `lib` | any other layer |
  | `modules/` | the contract, its own options, NixOS, `pkgs` | roles, hosts, the internals of other slices |
  | `roles/` | the contract, the options of the modules (to set them, and to reuse their types) | NixOS options directly, hosts |
  | `core/` | the contract, NixOS, `pkgs` | roles, the internals of slices |
  | `hosts/` | the fields of the contract, as data | anything else (being data enforces it) |
  | `flake-modules/` | every layer, to wire them | logic |
  | `installer/`, `docs/` | the schema, NixOS, and for the ISO a reference machine | the behaviour of a machine |

- Policy (what a machine is) lives in the roles and in the host data.
  Mechanism (how it is done) lives in the modules and in `core/`.
- NixOS, nixpkgs, disko and home-manager are frameworks: used through their options inside
  `modules/` and `core/`, never leaked into host data.
- The composition root is the only place that knows every layer, and it
  only wires them.

## 3. Schema-first design

- The schema comes first. Before the implementation of a capability, write
  its options: name, the strictest type that fits, a default only when one
  value is obviously right, a description, and an example where it helps.
- The schema is the single source of truth for validation (types reject bad
  data at evaluation), documentation (`docs/options.md` is generated from
  it), tests (they assert what it accepts and rejects) and the host data the
  installer writes (`host.nix` must match it).
- The strictest type: `enum` over `str`, `attrTag` over `attrsOf`, closed
  submodules (no `freeformType`), bounded integers, `path` for paths. Never
  `anything`, `attrs`, `raw` or `unspecified` under `monad.*`.
- An option without an obviously right default has none, so the host must
  state it.
- Every option has a description, and a default that depends on `config` has
  a `defaultText`. The documentation build fails otherwise.

## 4. Testing pyramid

- Every change ships with tests at the lowest level that can catch its
  failure, and every fixed bug gets the test that reproduces it.
- Most tests are static and unit tests; fewer evaluate whole machines; the
  fewest build or boot them. The levels are in `claude_docs/code/tests.md`.
- The tests of a slice live in the slice.
- Every level that exists runs in `task check` or `task test`, and in CI: without
  a virtual machine on the pull request, with one before the release.

## 5. Production code

- Everything committed is production code: complete, working and checked.
  No TODO, FIXME, placeholders, dead code, commented-out code, debug output
  or experiments.
- Reproducible: every tool and input is pinned by a lock. Evaluation is pure:
  no `--impure`, no `builtins.getEnv`, `currentSystem` or `currentTime`, no
  fetcher without a hash, no channels, no `NIX_PATH`, no flake registry.
- Deterministic: a generated file is byte-identical from one run to the next.
  The one exception is the results of the benchmarks, in `benchmarks/results/` and
  `docs/benchmarks/`: a measure changes a little at every run, so no check compares
  those files.
- Every failure is handled and reported. Scripts follow the strict template
  with sysexits codes, and every message says what failed and where.
- Secure by default, by principle 16.
- `task check` passes before anything is handed over.

## 6. Explicit over implicit

- No `with`: it hides where a name comes from, and the parser cannot catch a
  typo under it. Write `lib.types.str`, or bind names with `inherit (lib) …`
  in a `let`.
- `let` over `rec`.
- Imports are listed by hand in each `default.nix`. The only discovery is
  `hosts/`: one host per folder.
- Every module names the arguments it uses, and every inline module sets
  `_file`, so an error points at its source.
- Priorities (`mkDefault`, `mkForce`, `mkOverride`) appear only where the
  priority is the point, and the reason is recorded in the doc of its area.
- Scripts use long options (`--no-link`, `--print-out-paths`), resolve every
  binary with `type -P`, and put `--` before paths.
- Nothing depends on the environment of the machine: the global `nix.conf`,
  mise configuration and shell settings are ignored explicitly where they
  could leak in.
- Versions are pinned, never "latest".

## 7. No comments in code

- Code carries no comments. The only exceptions are the SPDX license header
  and directives for linters and tools, with their reason on the same line,
  such as `# shellcheck disable=SC2292 # Must parse under POSIX sh.`. The
  version after an action pinned by commit
  (`uses: owner/action@<sha> # v32.1.0`) is such a directive: Renovate reads
  it to update the pin.
- Not allowed: explanations, section banners, commented-out code, TODO and
  FIXME, notes.
- An explanation lives where it is checked or read: in names (files, options,
  variables, functions), in option descriptions (they become
  `docs/options.md`), in the usage text of scripts, in commit messages, and in
  `claude_docs/` for decisions.
- This applies to every file of monados (Nix, Bash, YAML, TOML, `nix.conf`),
  to the snippets given to the user, and to the snippets in `claude_docs/`.

## 8. Best practice first, workaround last

- For every problem, look in this order: the native mechanism (an option of
  NixOS or of the tool, a function of nixpkgs, the tool's own configuration
  file); how nixpkgs, home-manager and nix-darwin solve it, checked on the
  pinned sources; the documented upstream approach.
- A workaround (a wrapper script, string munging, `mkForce` to silence a
  conflict, a patch, an impure trick) is the last option, used only when no
  supported way exists. Then say so explicitly, explain why, and record it
  in the doc of its area.
- When the user asks whether something is a workaround, answer honestly,
  with evidence.

## 9. Single source of truth

- Every fact lives in one place: the module list in `nixos-modules.nix`,
  the documentation of an option in its schema, the version of Nix in
  `flake.lock`, the hardware in `facter.json`, everything chosen about a
  machine (role, its settings such as the disks, `stateVersion`,
  `timeZone`) in its `host.nix`, the type of a setting passed to a
  module in the option of that module.
- A derived value is computed, never copied: AES and the size of the swap
  file from the facter report, the disk layout from the chosen disks.
- A generated file is never edited by hand, and a check proves it is in line
  (`docs:check`, `lock:check`).

## 10. Essential only

- Build what is needed now, nothing speculative: no option, abstraction or
  package without a present use. The man page was dropped for this reason.
- Nothing is installed on a machine without a reason.
- No compatibility with old programs, in any slice (the user decided): nothing
  is added for a program that speaks only an old interface. It is about
  software, not hardware: the disks slice keeps Adiantum for a CPU without AES.
  What current programs still need is not old: Firefox and Chromium play only
  through PulseAudio or ALSA, so the audio slice keeps the first.

## 11. Fail fast, fail loud, strict by default

- Errors surface as early as possible: at evaluation (types, assertions such
  as the `deepSeq` of the host data), at check time (every linter on its
  strictest settings, warnings treated as errors), or at build time. Never at
  runtime on a machine.
- No silent fallback: a missing fact is an error, not a default.

## 12. Data apart from code, generated apart from hand-written

- Hosts are data. A host has one file of choices, `host.nix`, and one
  generated file, `facter.json`, written by nixos-facter.
- A program never patches the text of a file, and never assembles Nix as
  text from Bash. A generated file has one owner and is rewritten whole.
- The installer may write `host.nix`, but only whole: it reads its value,
  adds the answers for what is missing, and writes the result through
  `lib.generators.toPretty` and nixfmt, so every value already there is kept.
  This works because a host file is data only: no logic, no comments.

## 13. Consistency

- Follow the existing patterns before inventing one: the script template,
  the layout of a slice, the names of tasks (see `claude_docs/code/scripts.md`). A new
  pattern is a decision, and it gets an ADR.

## 14. Developer experience and CI/CD

- Every change is also judged by its effect on the developer experience and
  on CI/CD, and it is judged against the best practice and the right choice,
  not against what exists today. An existing task, script or workflow is no
  precedent when a better practice applies: question it, say why, and
  propose the better one.
- A change that adds something a developer or the pipeline must run, see or
  keep in line ships with that part, and the reason is stated. For example:
  - a generated file comes with its task, its `:check` task, and the wiring
    of that check into the `check` of monados, and so into the root one and
    into CI, as `docs/options.md` did;
  - a new tool comes pinned, with its lock, and covered by `bootstrap`,
    `lock:check`, `outdated` and Renovate;
  - a new test level comes with its task, its CI job, and the setup that job
    needs (Nix, KVM).
- Ask these questions whenever a change touches DX or CI/CD:
  - How does a developer find it? `task` in the folder of the module, the
    `--help` of the script, `docs/`.
  - Is the local command the same one CI runs?
  - What keeps it in line, and does CI fail when it drifts?
  - What does a failure tell the developer to do next?
  - What does it cost in CI: time, cache, runners? Can it run in parallel or
    be skipped when nothing it covers changed?
  - Do the updates stay automated (Renovate) and the pipeline reproducible
    (actions pinned by commit, tools pinned by lock)?
- CI runs the same tasks a developer runs. What concerns the whole repo, such as
  a pull request, runs from the root `Taskfile.yml`; a workflow of one module runs
  from its folder, with `working-directory` (the user decided). No logic lives
  only in workflow YAML.
- A decision the user recorded stands until the user changes it, even when
  a better practice exists: name the better practice and the reason, and let
  the user decide. Such decisions are marked "(the user decided)" in the docs,
  and "Decided by: user" in the ADRs.

## 15. Current documentation first, never invent

- Before writing code, read the documentation of the version in use. Never
  write an option, a flag, a function or an API from memory: memory is often
  out of date, and it produces deprecated code or misses a better option
  that arrived recently.
- The reference is the version the repo defines: the nixpkgs and Nix of
  `flake.lock`, the tools of `mise.lock`. Read them at the source:
  - NixOS options: their declaration in the pinned nixpkgs (`nix eval
    --raw --inputs-from path:. nixpkgs#path` gives its path), or
    `options.<path>.description` and `.declarations` of a host;
  - deprecations and new features: the release notes of the pinned nixpkgs
    (`nixos/doc/manual/release-notes/rl-<release>.section.md`), and
    `lib.mkRenamedOptionModule` or `lib.mkRemovedOptionModule` next to an
    option;
  - tools: the `--help` and the documentation of the pinned version.
- Then compare with the latest upstream release and its current
  documentation, searching the web when needed. When a newer release
  deprecates what we use, or brings a better option, say so, and propose to
  move the pin (through its lock and Renovate) rather than keep the old
  pattern. Never write code for a version newer than the pinned one.
- Deprecated code does not enter the repo: every host and the ISO evaluate
  with no NixOS warning, and `task check` fails on one.
- Name the source of every claim: verified on the pinned source, read in
  the upstream documentation (with its link and version), or not verified.
  When something cannot be found, say so; never guess a name.

## 16. Secure and private by default

- Every port, privilege, group, setuid wrapper, capability, substituter and
  trusted key of a machine answers a need, and is the smallest that meets it.
- A control answers a threat, never a list of settings: nixpkgs removed its
  hardened profile in 26.05, because it "lacks a consistent and transparent
  baseline" and is "more of a “grab bag” of settings than a cohesive security
  policy" (`nixos/doc/manual/release-notes/rl-2605.section.md`, lines 214 to
  218 of the pinned nixpkgs). `/security-analizza` models the threats.
- No secret in the repo or in the Nix store, which every user can read.
- A machine tells the network and the vendors only what it needs, and keeps
  only what it needs.
- Each control has its test, as any other code (principle 4).

## 17. Reversible by default

- A two-way door is undone by booting the previous generation or reverting
  its commit, with nothing lost. Most changes are, and the tests catch them.
- A generation brings back the system, never the data or the disk. A change
  that leaves what a rollback cannot undo is a one-way door: the layout or the
  encryption of a disk, a filesystem, a path taken out of the persistence,
  `stateVersion`, the UIDs and GIDs, a key, the branch `stable`, a release.
- A one-way change comes with a migration plan, as steps on the machine in
  order; a backup of what it can lose; a test in a virtual machine that runs
  before `stable` moves; and the explicit approval of the user on that point.

## 18. Measured, not assumed

- A setting chosen for speed, latency, size or power names the measure of its
  effect: the benchmark of its slice, which fails when the setting loses it
  (`claude_docs/code/benchmarks.md`).
- What a virtual machine cannot measure, such as turbo, power or a real
  graphics card, is marked not measured in the doc of its slice, with the
  source of the effect it expects.
- A setting with neither a measure nor a source is not added. When speed
  conflicts with another characteristic, such as Reproducible, the measure
  says what the speed is worth.
