<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The checks

What the root `task check` runs on the whole repo, and why each rule is set so. A part of
`claude_docs/topics/ci.md`.

## What runs

- The root `task check` runs the checks of `../tools/checks/` (the format and the lint of
  every language), of `../tools/monad-yamlfmt/` (its Go code), of `../tools/maps/` (the
  maps of `../CONTRIBUTING.md`, the lists of the benchmarks and of the types of the
  commits, and the rules of the workflows) and of monados (the installer,
  `docs/options.md` and every host, without building them: `claude_docs/code/scripts.md`).
  It passes before anything is handed over, and the job Checks of CI runs it.
- Each module of `../tools/` pins its tools in its own `mise.toml` and `mise.lock`, and
  has the tasks `bootstrap`, `lock`, `lock:check` and `outdated`, which the root tasks of
  the same name call for each module. A script runs the tool that `mise -C <module> which`
  names, never one found on the machine (principle 6).
- The languages of `../tools/checks/`, one script for each in `scripts/<language>/` and
  its configuration in `config/<language>/`: Bash (ShellCheck, shfmt), Nix (deadnix,
  statix, the Nix parser, nixfmt), Python (Ruff), JSON and JavaScript (Biome), TOML
  (Tombi), YAML (monad-yamlfmt, yamllint), GitHub Actions (actionlint, zizmor) and the
  licenses (REUSE). Go is checked by module: monados (its installer) and monad-yamlfmt
  include `Taskfile.go.yml`, which runs golangci-lint and `go mod tidy -diff`.

## Go

- A new golangci-lint can find what the one before missed: gosec v2.30.0, in
  golangci-lint 2.16.0, reads a named constant as a file mode, which v2.29.0 did not
  (its commit `aaca8946492f`), and turned the group of Renovate red on 2026-12-17. It
  reads the tests too: a fake that creates a folder at 0o755 through `publicFolder`
  fails G301 (tried in the tests of the installer on 2026-12-18).
- nolintlint, with `allow-unused: false`, fails a `//nolint` that the pinned linter does
  not need. So a directive for a finding of a newer linter goes in the same change as
  its update; a fix that passes both versions can go to `main` first (tried with 2.15.0
  and 2.16.0 on 2026-12-18).

## Nix

- deadnix with `--fail --warn-used-underscore`, statix with every rule
  (`config/nix/statix.toml`), and `nix-instantiate --parse` of the Nix that
  `../tools/checks/flake.lock` pins. Rejected: `nil diagnostics`,
  built from source, with its own parser and an output that changes.
- The parser reads only `config/nix/nix.conf`, never the nix.conf of the machine
  (`NIX_CONF_DIR`, `NIX_USER_CONF_FILES=''`, `NIX_CONFIG=''`). That file sets
  `experimental-features =` (empty, so no `|>`) and makes `lint-url-literals`,
  `lint-absolute-path-literals` and `lint-short-path-literals` fatal. A warning while the
  parser reads that file rejects it, because Nix only warns about an unknown setting.
- The parser catches syntax errors, undefined variables (such as a missing `config` in the
  argument set) and duplicate attributes (tried with the Nix 2.34.3 of the machine on
  2026-12-18). It does not catch a name hidden by `with`, a wrong type, or `config = …`
  written inside `lib.mkOption`: those need evaluation, which `task check` of monados does
  for every host.
- nixfmt writes an argument set that does not fit on one line one argument per line, and
  keeps `{ imports = [ ]; }` on one line (tried with nixfmt 1.5.0 on 2026-12-18).

## Licenses

- The license of a file is in one of three places (the user decided): an SPDX header
  inside every file that can hold a comment; `../REUSE.toml` for the generated files (the
  locks, `docs/options.md`, the results and pages of the benchmarks, each `facter.json`,
  `../.github/settings.json`), which a header would put out of line with what generates
  them, and for `../assets/`, where the license next to a file, if any, wins, for a font
  or an image of someone else; a `.license` file next to the rest, four JSON files on
  2026-12-18. Rejected: a `.license` file next to each script, image and generated file:
  there were about 250, and a header inside or one line of `REUSE.toml` says the same. A
  new generated file goes in `REUSE.toml`.
- `task annotate` touches only the files that REUSE finds without a license. REUSE knows
  a file by its name: it takes a script without an extension for an unknown file, one
  called `build` for a file of Bazel, and it writes a `.license` file next to a
  `nix.conf` that has its header inside. So the script asks first, and knows a script by
  its first line. Deleting every `.license` file and running it puts them back as they
  were. Its `main` ends with `exit 0`, because it may write the header into its own file:
  Bash would go on reading from a file that has moved.
- `../LICENSE` is a copy of `../LICENSES/AGPL-3.0-or-later.txt`: REUSE wants the second,
  GitHub looks for the first. REUSE ignores the copy.

## Python

- Ruff formats and lints the whole repo (`config/python/ruff.toml`). `fmt` sorts the
  imports, then formats: Ruff has no single command for both.
- Every rule is on, those in preview too. Five are off: `COM812`, `CPY001`, `D203` and
  `D213`, because the formatter, REUSE or the opposite rule does the same work, and
  `RUF106`, because it asks for the names of the rules.
- The rules are written by code: Ruff only warns about a name it does not know, and
  renames rules in a patch release (0.17.7 did, its release notes, "Renamed rules", read
  on 2026-12-18; the pin is 0.17.6).
- The preview is on for the rules and off for the format, whose style can change at every
  patch: it would stop the updates of Renovate.
- In monados no docstring is asked for (`D1`), because of principle 7. A benchmark is read
  by Nix and is not a package (`INP001`). The tests of the history of the benchmarks use
  `unittest`, which Python already has, not pytest (`PT009`).
- The paths of `per-file-ignores` start from the current directory, so the scripts move to
  the root of the repo before they call Ruff.

## JSON, YAML and TOML

- Biome formats JSON with sorted keys. `select_json_files` of `scripts/json/fmt` and
  `scripts/json/lint` skips every `facter.json` and `.mise/locks`: nixos-facter does not
  sort its keys, and Biome would become a second owner of a generated file.
- monad-yamlfmt formats YAML and yamllint checks it, both strict: keys sorted, double
  quotes, document start and end. So the jobs of a workflow are in alphabetical order,
  and `on` is quoted, since yamllint checks the keys for truthy values.
- monad-yamlfmt is the formatter of the repo, a Go program in `../tools/monad-yamlfmt/`
  on `google/yamlfmt` v0.21.0 (its `go.mod`): it adds fixers (key order, quoted strings,
  document end, explicit null, scalar layout, structure) and refuses a result that changes
  what the YAML means (`internal/verification/`). Its rules are
  `config/yaml/monad-yamlfmt.yml`. The YAML tasks of `../tools/checks/` build it first;
  its tests run in the root `task test:unit`.
- Tombi formats and lints TOML, and validates each file against its SchemaStore schema,
  which it fetches (its usage text: "a schema it cannot fetch" fails).

## GitHub Actions

- actionlint and zizmor both run on every workflow and action. actionlint 1.7.12 does not
  know `cache-mode` or `queue`, so `config/github/actionlint.yaml` ignores the first in
  every workflow and the second in the two that use it; nor the image `ubuntu-26.04`, as
  its list stops at 24.04 (`rule_runner_label.go` at v1.7.12, read on 2026-12-18), so the
  file lists it as a label.
- A finding of zizmor that does not apply is ignored on its line, with the reason on the
  same line (principle 7), as `undocumented-permissions` on each permission `write`.

## Commit messages

- `task lint:commits` lints the message of every commit of the history with commitlint:
  `@commitlint/config-conventional` and the rules of
  `../tools/commits/config/commitlint.config.mjs`. Warnings count as failures, and a
  shallow clone is refused, so the job Commits checks out the whole history.
- A header is `type(scope): subject`: the scope is required and names a module of the
  repo, the subject is in lower case with no punctuation at its end, and the header holds
  92 characters without the ` (#N)` that GitHub adds to a squash commit.
- `task lint:title` lints the title of a pull request as the header of its squash commit,
  and with `PR_NUMBER` also `TITLE (#NUMBER)`, with no message ignored. Then it reads the
  type of the title with `../tools/commits/scripts/type`, the parse that Labels runs after
  the merge (`claude_docs/topics/release.md`), so a title it cannot read fails here first.
  The parse takes the lower-case word before `(`: commitlint reads the type as `\w*`
  before an optional scope (`headerPattern` of
  `conventional-changelog-conventionalcommits` 10.4.1, the one the lock of
  `../tools/commits/` installs, read on 2026-12-19), and here the scope is required and
  each type of `type-enum` is lower case, so the two agree on every title commitlint
  accepts. The script needs no tool, so a job without the tools of the modules runs it.
  Anybody who opens a pull request writes its title, so it passes through `PR_TITLE` in
  the environment, which the shell of Task expands as one word: Task runs the templates in
  `CLI_ARGS`, so a title after `--` would be linted with its `{{…}}` already run (tried
  with Task 3.55.0 on 2026-12-16: `{{.HOME}}` became the home folder).
- `task commit` asks for the type, the scope and the subject with czg, with the scopes of
  commitlint, then commits what is staged.

## The maps

- `task docs` of the root draws the two maps of `../CONTRIBUTING.md`, the one of the
  commands and the one of CI, from the Taskfiles and the workflows, with gomplate and the
  templates of `../tools/maps/templates/`; its `docs:check` fails when one is not in line,
  so a new task or a new workflow needs `task docs` too (the user decided).
- Before it draws, it checks that the benchmarks are listed alike everywhere
  (`claude_docs/code/benchmarks.md`), that the types of the commits are (below), and that
  every workflow keeps the rules of `claude_docs/topics/ci.md`. Any failure exits 65 with
  a message that says what to add.
- The types are those of the rule `type-enum` that `commitlint --print-config json` prints
  (`@commitlint/cli/src/cli.ts:236-242` at v21.3.0, read on 2026-12-19), with the rules of
  `@commitlint/config-conventional`: `--print-config` of `../tools/commits/scripts/lint`
  runs it, and `docs` gives its JSON to gomplate on the standard input, the datasource
  `commits` (`stdin:`). The Taskfile of `../tools/maps/` passes that script as
  `--commitlint`, as `../tools/checks/` passes monad-yamlfmt as `--formatter`. Each type
  has a category of `../.github/release.yml` with that one label and its title alone,
  beside one for `dependencies` and, last, one for `*`; the category of each type that
  Renovate writes (`semanticCommitType` of `../.github/renovate.json`) also leaves out the
  label `dependencies`, and no other; the `exclude` of the file names only authors; and
  each type has a label in `../.github/settings.json`. So a new type in a version of
  commitlint fails on the pull request of Renovate that brings it, and the owner adds its
  label and its category there.

## Open points

- The types and the scopes in "Names" of `../CONTRIBUTING.md` are copies of commitlint by
  hand, and no check compares them; seen on 2026-12-19, out of the change that checks the
  types against the release notes.
- `../tools/checks/Taskfile.cpp.yml`, with `scripts/cpp/`, `config/cpp/` and the pins of
  clang-format and clang-tidy, serves no module: no Taskfile includes it and the repo
  holds no C++ (`grep` on 2026-12-18), against principle 10. Found on 2026-12-18; not
  proposed.
- The audit `self-repository` of zizmor, which asks `$/...` for `./...` (1.33.1), is off
  in `config/github/zizmor.yml` since the first workflow lint, and no file says why.
- The TOML lint fetches its schemas from SchemaStore at each run, unpinned: the check needs
  the network and can change with a schema, against principle 5. Not proposed.
- `../tools/` holds comments that explain: the rules of `commitlint.config.mjs`, and the
  doc comments of the Go code of monad-yamlfmt. Principle 7 allows only the license header
  and directives; no file says whether the principles bind `../tools/` as they bind
  monados.
