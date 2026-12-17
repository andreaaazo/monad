<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The checks

In line with: 5702a7a

What `task check` runs on the whole repo, and why each rule is set so. A part of
`claude_docs/topics/ci.md`.

## The tools

- `task check` at the root must pass before anything is handed over.
- Nix lint (`tools/checks/scripts/nix/lint`): deadnix with
  `--fail --warn-used-underscore`, statix with every rule
  (`config/nix/statix.toml`), and the parser of the pinned Nix,
  `nix-instantiate --parse`.
  - The parser reads only `tools/checks/config/nix/nix.conf`, never the
    nix.conf of the machine (`NIX_CONF_DIR`, `NIX_USER_CONF_FILES=''`,
    `NIX_CONFIG=''`). That file sets `experimental-features =` (empty, so
    no `|>`) and makes `lint-url-literals`, `lint-absolute-path-literals`
    and `lint-short-path-literals` fatal. A warning while the lint reads
    that file rejects it, because Nix only warns about unknown settings.
  - The parser catches syntax errors, undefined variables (such as a
    missing `config` in the argument set) and duplicate attributes. It does
    not catch names hidden by `with`, wrong types, or `config = …` written
    inside `lib.mkOption` ("unexpected argument 'config'"). Those need
    evaluation.
- Nix format (nixfmt): an argument set that does not fit on one line is
  written one argument per line; `{ imports = [ ]; }` stays on one line.
- Licensing (REUSE): the license of a file is in one of three places.
  - Inside it, as an SPDX header, for every file that can hold a comment.
  - In `REUSE.toml`, for generated files (the locks, `docs/options.md`, the results
    of the benchmarks, each `facter.json`), which a header would put out of line with
    what generates them, and for `assets/`. There the license next to a file, if any,
    wins: for a font or an image of someone else.
  - In a `.license` file next to it, for the rest: a few JSON files.
- `task annotate` touches only the files that `reuse lint-file` finds without a
  license. REUSE knows a file by its name: it takes a script without an extension for
  an unknown file, one called `build` for a file of Bazel, and it writes a `.license`
  file next to a `nix.conf` that has its header inside. So the script asks first, and
  knows a script by its first line. Deleting every `.license` file and running it puts
  them back as they were. A new generated file goes in `REUSE.toml` before that. Its
  last line is `exit 0` because it may write the header into itself: Bash would go on
  reading from a file that has moved.
- `LICENSE` in the root is a copy of `LICENSES/AGPL-3.0-or-later.txt`: REUSE wants the
  second one, GitHub looks for the first one. REUSE ignores the copy.
- JSON is formatted by biome, with sorted keys; YAML by monad-yamlfmt and
  checked by yamllint.
- Python is formatted and linted by Ruff, on the whole repo
  (`config/python/ruff.toml`). `fmt` sorts the imports, then formats: Ruff has
  no single command for both.
  - Every rule is on, those in preview too. Four are off because the formatter
    (`COM812`), REUSE (`CPY001`) or the opposite rule (`D203`, `D213`) does the
    same work, and `RUF106` because it asks for the names of the rules.
  - The rules are written by code: 0.17.7 renamed some of them in a patch
    release, and Ruff only warns about a name it does not know.
  - The preview is on for the rules and off for the format, whose style can
    change at every patch: it would stop the updates of Renovate.
  - In monados no docstring is asked for (`D1`), because of principle 7. A
    benchmark is read by Nix and is not a package (`INP001`). The tests of the
    history use `unittest`, which Python already has, and not pytest (`PT009`).
  - The paths of `per-file-ignores` start from the current directory, so the
    scripts move to the root of the repo before they call Ruff.
- `select_json_files` in `tools/checks/scripts/json/fmt` and
  `tools/checks/scripts/json/lint` skips every `facter.json`, as it skips
  `.mise/locks`: nixos-facter does not sort its keys, and biome would become
  a second owner of a generated file.
