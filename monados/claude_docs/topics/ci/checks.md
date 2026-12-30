<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The checks

- Budget: 1300 words (the user decided, 2026-12-19)

What the root `task check` runs on the whole repo, and why each rule is set so. A part of
`claude_docs/topics/ci.md`.

## What runs

- The root `task check` runs the checks of `../tools/checks/` (every language), of
  `../armorer/` and `../tools/monad-yamlfmt/` (their Go code), of `../tools/maps/`
  (below) and of monados (`claude_docs/code/scripts.md`).
- `refusals:check` gives each check a good file, and each of its tools a wrong one it must
  refuse; a language with no row in `scripts/test_refusals.py` fails. Not in Test, the
  slower job.
- Each module has the tasks `bootstrap`, `lock`, `lock:check` and `outdated`, for its own
  `mise.toml`.
- A script runs the tool that `mise -C <module> which` names, never one found on the
  machine (principle 6).
- `../tools/checks/` has `scripts/<language>/` and `config/<language>/`; Bash is ShellCheck
  and shfmt.
- Go is checked by module: monados, armorer and monad-yamlfmt include `Taskfile.go.yml`:
  golangci-lint and `go mod tidy -diff`.

## Go

- Each `mise.toml` that pins Go shuts out eleven settings of the machine, and keeps mise's
  tools first in `PATH` with `activate_aggressive` (the user decided):
  `GOFLAGS=-run=Nothing` ran no test, in green (trial). An empty value leaves the default;
  `GOTOOLCHAIN=local` keeps Go from downloading another.
- `scripts/go/lint` gives each a wrong value, and fails on one that gets in. Others
  check `GOTOOLCHAIN` alone.
- nolintlint, with `allow-unused: false`, fails a `//nolint` that the pinned linter does
  not need: one for a newer linter goes in the change of its update, and a fix for
  both versions can go first.
- `goconst` lets a test write the value of a constant of its program: one that shares the
  constant moves with a wrong value, and passes (trial).

## Nix

- deadnix with `--fail --warn-used-underscore`, statix with every rule, nixfmt, and
  `nix-instantiate --parse` of the Nix that `../tools/checks/flake.lock` pins. Rejected:
  `nil diagnostics`, built from source, with an output that changes.
- The parser reads only `config/nix/nix.conf`, never the machine's: no
  experimental feature, so no `|>`, and the three lints of literals fatal. A warning on
  that file rejects it, since Nix only warns about an unknown setting.
- The parser catches syntax errors, undefined variables and duplicate attributes (trial).
  A name hidden by `with`, a wrong type and `config = …` in `lib.mkOption` need evaluation:
  `task check` of monados, for every host.

## Licenses

- A license is in one of three places (the user decided): an SPDX header in every file that
  can hold a comment, `../REUSE.toml`, or a `.license` file next to the rest.
- `../REUSE.toml` holds the generated files, which a header would put out of line. A new
  generated file goes there. Rejected: a `.license` file next to each.
- It holds the test suite and the official schemas of the design tokens too, under the license
  and the holder of their authors: their files may not change by a byte.
- `task annotate` touches only the files REUSE finds without a license. It asks first and
  knows a script by its first line: REUSE goes by the name.
- Its `main` ends with `exit 0`: it may write the header into itself, and Bash would go on
  reading the old file.
- `../LICENSE` is a copy of `../LICENSES/AGPL-3.0-or-later.txt`: REUSE wants the second,
  GitHub looks for the first.

## Python

- Ruff formats and lints the whole repo (`config/python/ruff.toml`); `fmt` sorts the
  imports, then formats.
- Every rule is on, in preview too, but five: the formatter, REUSE or the opposite rule
  does the work of four, and `RUF106` asks for their names.
- The rules are written by code: Ruff only warns about an unknown name, and renames
  rules in a patch release.
- The preview is off for the format: its style can change at every patch, and stop
  Renovate.
- monados asks for no docstring (`D1`, principle 7), benchmarks and tests are no package
  (`INP001`), tests use `unittest` (`PT009`), those of scripts start programs (`S404`,
  `S603`, `S606`).
- The paths of `per-file-ignores` start from the current directory, so the scripts first
  move to the root.

## JSON, YAML and TOML

- Biome formats JSON with sorted keys, but skips every `facter.json` and `.mise/locks`:
  a second owner of a generated file, as of the tokens in
  `../armorer/tokens/generated/`. It skips every `*.sops.json` too: sorted keys would break
  the MAC of sops. And the suite and schemas of the design tokens, in each
  `testdata/dtcg-2025.10/` of `../armorer/`: a test compares their digests.
- monad-yamlfmt formats YAML (`claude_docs/topics/ci/monad-yamlfmt.md`) and yamllint
  checks it.
- Tombi formats and lints TOML, and validates each `mise.toml` and `ruff.toml` by the
  schema of its tool, which mise installs at the same version (ADR 0122): with one missing,
  `lint` and `fmt` exit 69. The others, but `tombi.toml`, are checked for syntax alone.

## GitHub Actions

- actionlint and zizmor run on every workflow and action. actionlint does not know
  `cache-mode`, `queue` or the image `ubuntu-26.04`: `config/github/actionlint.yaml`
  ignores the first two and lists the third as a label.
- A finding of zizmor that does not apply is ignored on its line, with the reason there
  (principle 7), as `undocumented-permissions` on each permission `write`.

## Commit messages

- `task lint:commits` lints every commit of the history with commitlint and the rules of
  `../tools/commits/config/commitlint.config.mjs`. Warnings fail, and a shallow clone is
  refused.
- A header holds 92 characters without the ` (#N)` of a squash commit; its scope is
  required and names a module.
- `task lint:title` lints the title of a pull request as the header of its squash commit,
  with `PR_NUMBER` also `TITLE (#NUMBER)`, then reads its type with
  `../tools/commits/scripts/type`, the parse Labels runs after the merge.
- That parse takes the lower-case word before `(`, as commitlint does on every title it
  accepts (pinned source, `conventional-changelog-conventionalcommits`).
- The title passes through `PR_TITLE`: Task runs the templates in
  `CLI_ARGS`, so after `--` it would be linted with its `{{…}}` already run (trial).

## The maps

- `task docs` of the root draws the two maps of `../CONTRIBUTING.md` from the Taskfiles
  and the workflows, with gomplate and `../tools/maps/templates/`; `docs:check` fails on
  one not in line, so a new task or workflow needs `task docs` (the user decided).
- In its table of failures the cell of the memory benchmark holds 45 words, past the 25
  of a cell, since `monados/modules/memory/benchmark/measures.py` prints none of its four
  fixes (the user decided, 2026-12-19).
- First it checks that the benchmarks are listed alike everywhere
  (`claude_docs/code/benchmarks.md`), the modules, the types of the commits, and the
  rules of `claude_docs/topics/ci.md`. A failure exits 65 and says what to add.
- The root `config_roots` and `Taskfile.yml` hold each module git tracks. A root task, of
  any name, calls each task it shares with the root, but `default` and `verify`.
- `bootstrap`, `lock` and `outdated` of a module are, byte for byte, those of
  `../tools/checks/` when it has a `flake.nix`, or else of `../tools/maps/` (ADR 0111).
- The types are the `type-enum` that `--print-config` of `../tools/commits/scripts/lint`
  prints.
- Each type has a label in `../.github/settings.json` and a category of
  `../.github/release.yml` with that one label, beside one for `dependencies` and, last,
  one for `*`; its `exclude` names only authors.
- The category of each type that Renovate writes (`semanticCommitType`) also leaves out
  the label `dependencies`.

## Open points

- The types and scopes in "Names" of `../CONTRIBUTING.md` are a copy of commitlint's that
  no check compares.
- The C++ checks of `../tools/checks/` serve no module yet and stay (the user decided, 2026-12-30);
  no test sees them refuse.
- zizmor's audit `self-repository` is off, unexplained.
- Each run still downloads Go modules, Nix and the attestations of npm: no red by
  2026-12-25.
- `CGO_ENABLED` reaches Go; no file uses cgo.
- `_.path`, in `mise.local.toml` or, outside the lint, mise's global file, gives another
  `go`.
- `../tools/` holds comments that explain (`commitlint.config.mjs`, monad-yamlfmt): whether
  principle 7 binds it is unsaid.
