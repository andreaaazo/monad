<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# scripts and tasks

The tasks of Armorer (`Taskfile.yml`), the script behind each one (`scripts/`), and the Go
and the browser that mise pins here (`mise.toml`, `mise.lock`).

## The tasks

| Task | What it does |
| --- | --- |
| `bootstrap` | installs the Go and the browser of `mise.toml`, from their lock |
| `check` | the shared Go checks, then `generate:check` |
| `fmt`, `fmt:check`, `lint` | the shared Go checks, `../tools/checks/Taskfile.go.yml` |
| `generate` | writes the files of `tokens/generated/`: the neutral tokens, the chromatic families, then the style sheet, the resolved views and the list of the roles; then the list of the words of the results, `results/generated/texts.md` |
| `generate:check` | shows how the first file out of line differs, and changes nothing |
| `lock`, `lock:check` | bring `mise.lock` in line, moving no pin, or check it |
| `outdated` | says when Go or the browser has a newer release |
| `test:unit`; `test`, which runs each `test:<kind>` | the Go tests, two packages of them with the browser, never from the cache and in a random order |

- The names are those of the other modules, and the root task of each name runs the one
  here too. `test` runs each `test:<kind>`, as in monados: a new kind is added to it.
- **`generate` is the one name of its own.** The other modules name this pair `docs`, but
  tokens are not documentation. The root has no `generate`: it has only names that every
  module can share, and its `check` already runs the comparison here.
- There is no `build`: the one program, `cmd/generate`, is run by `go run`.
- `bootstrap`, `lock` and `outdated` are those of `../tools/maps/scripts/`, byte for byte,
  or the root `task check` fails: each module keeps its own, so that it can be read and
  moved alone.
- `test:unit` runs `../tools/checks/scripts/go/test`, shared with monad-yamlfmt: its own test
  makes a nested package red, since a script that skips a test says nothing (2026-12-25).
- `scripts/generate` has the shape of `../monados/scripts/docs`. It derives each file into a temporary
  folder first, so when that fails the file stays as it is. Its check prints the difference and the task
  that settles it. The six files take 0.92 s with a warm cache, on the machine of the user under other
  work, and no module is downloaded (2026-12-29). Each file of its list has its folder, `tokens/` or
  `results/`, which is the first argument of the command.
- **The order of its list matters:** the style sheet, the views and the list of the roles read both files
  of steps, so these come first, in either order, and one run brings all in line. The check stops at the
  first file out of line: the next ones would be compared with what a stale file gives. A run that fails
  halfway leaves the first new and the next ones old; the check sees it, and the next run repairs it. The
  words of the results read no token: they stand last, and could stand anywhere.
- When two branches change the tokens, the generated files conflict: `task generate` rewrites
  them whole.

## Go

- `mise.toml` shuts out eleven settings of the machine that change what Go does (ADRs
  0026 and 0027). The lint of `../tools/checks/` fails when one is missing.
- **The lint of this module alone is `../tools/checks/scripts/check go .`,** 5 s: it gives golangci-lint
  the rules of the repository. `golangci-lint run ./...` finds no configuration here and reads its few
  base rules: it said 0 issues on a change with 39 (2026-12-30).
- The code follows the strict lint of the repository, as it is. Where it does not fit, a
  directive names the linter and the reason: `maintidx`, whose index falls under its
  limit in any function past a few lines; `wrapcheck`, which asks to wrap an error that is
  already ours; `funlen` and `goconst` in tests that are tables; `godoclint` in every test,
  whose name is its description (ADR 0035); `revive` on the `embed` tag of
  `encoding/json/v2`, which it does not know.

- **Which package may import what** is a list of the rule `depguard`, in
  `../tools/checks/config/go/golangci.yml`, for all that is no test: `armorer`, the standard library and
  this module; `armorer-browser`, for `internal/browser/` alone, the standard library and `chromedp`.
  It is no ban on libraries: one that exists and fits enters by a line there, with its reason in the
  doc of the package (principle 8). ADR 0140 took it for a ban, and we wrote a client that existed.

## The browser

The style sheet is proved in Chrome headless shell, the build of Chrome for Testing that has
no window (ADR 0039).

- **Pinned** in `mise.toml` by the `http` backend of mise: the address of the package, and the
  list of Google that says the Stable version, for `outdated` and `lock --bump`. Its SHA-256 is
  in `mise.lock`: with another one the installation stops, and leaves nothing (tried).
- **Its update** comes from Renovate, by a rule of its own in `../.github/renovate.json`: the
  manager `mise` skips this backend. It has a pull request of its own, so a browser that fails
  holds back no other tool, and no release age, since the list has no dates (the user
  decided). `../monados/claude_docs/topics/ci/renovate.md` holds both.
- **It takes libraries from the system,** as `libnss3`, `libgbm1` and `libasound2`: `deb.deps`,
  in its package, lists them. The CI image has them, since it has Google Chrome (read, not
  tried). A missing one stops it with its name, which the test prints.
- **When it is missing,** the test names `task bootstrap`. On the machine of a developer mise
  installs it by itself, at the first command run here; only CI turns that off.
- **In a scratch copy** mise does not trust the `mise.toml` of the new folder, so its shim stops
  and the test prints the error of mise. Put first in `PATH` the folder that
  `mise where http:chrome-headless-shell` prints in the real one, and that of Go: the test then
  runs in the copy too, and no trust is given (tried on 2026-12-25).
- **How it is run,** with which switches, and why nothing reaches the network or the desktop:
  `.ai-docs/code/internal/browser.md`.
- **What it costs:** 126 MB to download and 282 on disk. Of the unit tests, on a busy machine, 1.7
  to 3.0 s in `tokens` and 1.2 to 1.7 in `internal/browser` (2026-12-25). Four jobs of CI restore it
  with the other tools, whose cache was of 689 MiB. Before it, a job took 13 to 26 s to prepare with
  a full cache, and 58 to 94 with an empty one (two runs of each, 2026-12-23). Each update empties
  that cache.

## Open points

- The time to prepare a job with the browser in the cache is not measured: the first run of CI
  on `main` with a full cache gives it, beside the 13 to 26 s above.
- The browser runs in CI since 2026-12-24. The package `tokens`, which starts it, takes 2.5 s
  there, the median of 28 runs, and 6.2 s at most.
- No test runs `scripts/generate`, as no script here: its paths were tried by hand on
  2026-12-23. A Go test reads its list, and a stale file fails another
  (`.ai-docs/code/cmd.md`), so a check that never fails would hide nothing. In CI its check
  runs in the job Checks, where its time is not measured.
