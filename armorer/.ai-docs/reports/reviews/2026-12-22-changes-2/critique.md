<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of the Go settings of the modules, 2026-12-22: the critics' briefs and replies

A part of `.ai-docs/reports/reviews/2026-12-22-changes-2.md`. It holds, word for word, what each critic was given and what it returned, then the fix that was tried. The verdicts are in the report.

## Brief A

Find what is wrong. Each finding with evidence anyone can rerun.

The work: one commit, `93bd2bb`, `fix(mise): shut the go settings of the machine out of every module`, in the worktree /home/andreaaazo/Dev/monad/.claude/worktrees/go-settings, against `33bae0d`, the point where its branch left the default branch. Read it with `git -C /home/andreaaazo/Dev/monad/.claude/worktrees/go-settings diff 33bae0d 93bd2bb`, and read whole each new file: `armorer/.ai-docs/reports/reviews/2026-12-22-implementation-dtcg-mechanism-2.md` and `armorer/.ai-docs/reports/reviews/2026-12-22-implementation-dtcg-mechanism-2/critique.md`. All paths below start from that worktree.

What it implements: increment 2 of `armorer/.ai-docs/reports/designs/2026-12-21-dtcg-mechanism.md` (G4, Choice 6, "Plan" point 2), with findings 9, 11 and 19 of `armorer/.ai-docs/reports/reviews/2026-12-22-design-dtcg-mechanism.md`.

Read first, in this order:
1. `armorer/CLAUDE.md`, then `armorer/.ai-docs/principles.md`, whole.
2. `armorer/.claude/skills/revisiona/checklist.md`: the "Scale of gravity", and the sections of the first half in its table "The two halves": Reversibility and blast radius; Configuration and composition; State and data; Start and storage; Deployment and update; Design system. Say in one line which do not apply.
3. The docs of the paths it touches: `monados/claude_docs/topics/ci.md`, `monados/claude_docs/topics/ci/checks.md`, `monados/claude_docs/code/scripts.md`, `monados/claude_docs/sources.md`, with the writing rules and budgets of `monados/CLAUDE.md` and `monados/claude_docs/README.md`; and the ADRs in force `armorer/.ai-docs/decisions/0002*`, `0017*` and `0026*`.
4. What the change reads, guards or reaches: `tools/checks/scripts/go/` (`lint`, `fmt`, `check`), `tools/checks/Taskfile.go.yml`, `tools/monad-yamlfmt/scripts/`, both changed `mise.toml`, the root `mise.toml` and `Taskfile.yml`, `scripts/ci/cache-key`, `.github/actions/setup/action.yml`, `.github/workflows/ci.yml`, `.github/renovate.json`.

Judge also the fidelity of the docs: for each path, write what its doc, its help text or the implementation report says the change does, then find where the code does otherwise. The change also removes words from `checks.md`, `ci.md`, `scripts.md` and `sources.md`: say whether a fact a reader needs was lost. Does the change do what was agreed, no less and no more? A claim about Go, mise or golangci-lint is checked at the version the project pins (Go 1.27.5 and golangci-lint 2.16.0 in the `mise.lock` files; mise as `scripts/ci/install-mise --print-version .` says), on its source at that tag or in its installation, read with `curl` or `gh api`, never from memory.

To try something: a clone of the worktree made with `git clone -q --no-hardlinks` in a folder of `mktemp -d`, with `git config commit.gpgsign false` in it and `export MISE_TRUSTED_CONFIG_PATHS=<that folder>` for your process only. The check runs in about a second from the root of the clone: `tools/checks/scripts/go/lint tools/monad-yamlfmt` and `tools/checks/scripts/go/lint monados/installer/program` (0 clean, 1 or 3 an issue of the linter, 69 a tool failed, 78 the configuration). The shell you get has mise active; `env -i HOME="$HOME" PATH=/usr/bin:/bin` gives a plain one. Never `mise trust`, never a global setting, never `go env -w`.

Limits: no WebFetch; nothing written in the worktree or in /home/andreaaazo/Dev/monad; no virtual machine, no `task check` of the whole repository, nothing longer than a minute; run independent commands at the same time. Read-only calls to GitHub.

Return your findings, the most serious first: for each, `file:line`, what breaks and where, the command or the source that proves it, the fix, the gravity by the "Scale of gravity", and how sure you are (verified, reproduced, inferred). If a part is right, one line. Prefix each finding with A: A1, A2, and so on.

## Reply A

- Given: commit `93bd2bb` against `33bae0d`, its report and seeds, the design, its review, ADR 0026, and the bar. I read ADRs 0002, 0016 and 0017 by title only. Not run: `task check`, `task test:unit`, CI, and the merge with `main`, which has moved to #180. This reply runs past 400 words.
- Tools: Read, Bash, WebSearch, SubagentHandback (Read and WebSearch not used).
- Sections that do not apply: State and data; Start and storage; Design system. Deployment and update applies only through the pipeline.

No blocking finding.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| A1 | Two settings outside the eight still change the lint in silence, but the help says the check "shuts out the Go settings of the machine". The report's "Agreed" says no setting changes a result in silence. | important | See "A1 in detail". `tools/checks/scripts/go/lint`, `usage`; report, "Agreed" | reproduced | the same trial giving exit 1 under `CGO_ENABLED=0` |
| A2 | `sources.md` now says `go env` does not print `GOPACKAGESDRIVER`. At the pinned Go 1.27.5 it does, so the doc sends a reader to another source for no reason. | minor | `monados/claude_docs/sources.md`, "Go"; `GOPACKAGESDRIVER=/x go env` prints `GOPACKAGESDRIVER='/x'`; `src/cmd/go/internal/envcmd/env.go:109-113` | verified and reproduced | a 1.27.5 `go env` without that line |
| A3 | With `GOTOOLCHAIN` missing, `task check` never reaches the new message. `go/check` runs `fmt` first, which stops with 78 and names `monados/installer/program/mise.toml`, a file that does not exist. | minor | delete `GOTOOLCHAIN` and `GOFLAGS` from `monados/mise.toml`, run `tools/checks/scripts/go/check monados/installer/program`: only the `fmt` error shows, and `GOFLAGS` is not named | reproduced | `go/check` printing the message of `lint` |
| A4 | The report says that in an active shell a folder ahead in `PATH` gives its `go` "to every `mise exec`". Only programs that look for `go` themselves, such as golangci-lint, get it. | minor | mise activated, a false `go` put first: `mise exec -- go version` gives 1.27.5 and `go mod tidy` is right, but `type -P go` in a child gives the false one and `lint` ends in 78, blaming the configuration | reproduced | `mise exec -- go` running the false `go` |
| A5 | The report proves mise's behaviour on 2026.12.11, the version on this machine. CI installs 2026.12.7, and the report does not say so. | minor | `scripts/ci/install-mise --print-version .`; I ran the seeds on the pinned binary: 46 ok, 0 bad, so only the claim is at fault | reproduced | a run on 2026.12.7 recorded in the report |
| A6 | A fact was lost: `scripts.md` no longer says that `GOTOOLCHAIN=local` keeps Go from downloading another version, and no other current doc does. "Shuts out the machine's Go settings" does not explain it. | minor | `git show 33bae0d:monados/claude_docs/code/scripts.md`, lines 84-85; a search of `claude_docs` for "toolchain", reports aside, finds only `checks.md:34` | verified | another doc in force that says it |

**A1 in detail**
- Trial: in `tools/monad-yamlfmt/internal/zz/`, a clean `b.go`, and an `a.go` with `//go:build cgo` and an unused function.
- `lint` exits 1 and names the function. With `CGO_ENABLED=0` it exits 0 with "0 issues.".
- With the tag `amd64.v3`, `lint` exits 0 by default and 1 with `GOAMD64=v3`.
- This is the fault of finding 9 (`GOOS=windows`: 0 issues where Linux finds 1).
- Limit: no Go file under `tools/` or `monados/` has a build tag or imports C today, so no current result changes.
- The code does what the user agreed, eight lines. The wording promises more.

**Fixes**
- A1: say "eight Go settings" in the help, and name `CGO_ENABLED` and `GOAMD64` as an open point of `checks.md`. Whether to add them is the user's choice, since ADR 0026 fixes eight. Check: rerun the trial.
- A2: drop "which `go env` does not print". The same claim is in finding 9 of the design's review.
- A3: have `fmt` say "the mise files that apply to", as `lint` does. Finding 11 left the check in `fmt` as it is, so only its message changes.
- A4: narrow the sentence, and the open point of `checks.md`, to golangci-lint.
- A5: name 2026.12.7 in the report.
- A6: put the half sentence back.

- Runner-up: the root `mise.toml` would hold the eight lines once, so a new module could not forget them. The user rejected it (ADR 0026), and the lint makes up for the copies in each module that calls it.

**Right as it is**
- Scope: eight lines in both modules, the check, its help and its message, with findings 9, 11 and 19 followed. Moving `config verify` is extra but justified: on `33bae0d`, `GOTOOLCHAIN=go1.99` ends in "rejected its configuration".
- Seeds: 46 of 46 on mise 2026.12.11 too. The new `lint` on the old `mise.toml` files gives 78 on both modules and names the seven.
- `scripts/test` under hostile `GOFLAGS`, `GOARCH` and `GOWORK` runs its tests.
- `GO111MODULE=off` fails loudly with 3, as the report says.
- Go source: an empty value counts as absent and `GOENV=off` skips the file (`cfg.go`, `EnvFile` and `Getenv`). x/tools 0.53.0 is the one in golangci-lint 2.16.0, and `off` stops the driver.
- The gap in `scripts/test` under a `mise.local.toml` is real (green, "[no tests to run]"), but finding 11 accepted it and `checks.md` says it.
- `go/lint` has no test in CI: `ci.md` says so, and the user deferred that level of test.
- The other words cut from `checks.md` and `ci.md` are examples, paths and proof. `checks.md` is at 1300 words, its budget.
- Way back: a two-way door, undone by one revert. The commit is one header line with no trailers.

## Brief B

Find what is wrong. Each finding with evidence anyone can rerun.

The work: one commit, `93bd2bb`, `fix(mise): shut the go settings of the machine out of every module`, in the worktree /home/andreaaazo/Dev/monad/.claude/worktrees/go-settings, against `33bae0d`, the point where its branch left the default branch. Read it with `git -C /home/andreaaazo/Dev/monad/.claude/worktrees/go-settings diff 33bae0d 93bd2bb`, and read whole each new file: `armorer/.ai-docs/reports/reviews/2026-12-22-implementation-dtcg-mechanism-2.md` and `armorer/.ai-docs/reports/reviews/2026-12-22-implementation-dtcg-mechanism-2/critique.md`. All paths below start from that worktree.

What it implements: increment 2 of `armorer/.ai-docs/reports/designs/2026-12-21-dtcg-mechanism.md` (G4, Choice 6, "Plan" point 2), with findings 9, 11 and 19 of `armorer/.ai-docs/reports/reviews/2026-12-22-design-dtcg-mechanism.md`.

Read first, in this order:
1. `armorer/CLAUDE.md`, then `armorer/.ai-docs/principles.md`, whole.
2. `armorer/.claude/skills/revisiona/checklist.md`: the "Scale of gravity", and the sections of the second half in its table "The two halves": Services; Security; Dependencies and cost; Tests; What is seen. Say in one line which do not apply.
3. The ADR in force `armorer/.ai-docs/decisions/0026*`, and `monados/claude_docs/topics/ci/checks.md`, "Go" and "Open points".
4. The code: `tools/checks/scripts/go/lint`, whole, line by line, as a Bash script that runs on Bash 4.4 or later; beside it `fmt` and `check`; `tools/monad-yamlfmt/scripts/` (`build`, `test`); both changed `mise.toml`; `scripts/ci/cache-key`, whose reading of a process substitution the new function follows.

What the check promises: whatever the shell, the file that `GOENV` names, or a `go.work` in a folder above hold, `lint <module>` fails when one of the eight settings of the machine could reach Go or golangci-lint in that module, and passes when none can. Attack it: find a machine, a shell, a configuration of mise or of Go, or an edit of the two `mise.toml` for which it is green and a setting still changes a result in silence, or for which it is red on a right configuration, or says something false. Attack its error paths too, and each program it starts. Is there another setting, beside the eight, that changes the result of the lint, the tests or the build in silence, by the list of `go help environment` and by what golangci-lint reads? The user chose the eight (ADR 0026): one more is a proposal, with its evidence, not a defect of the change. Then the tests: for each rule of the check, which test fails when it is reverted, and what runs that test? Is each proof in the implementation report true, and can it be run again? A claim about Go, mise or golangci-lint is checked at the version the project pins (Go 1.27.5 and golangci-lint 2.16.0 in the `mise.lock` files; mise as `scripts/ci/install-mise --print-version .` says), on its source at that tag or in its installation, read with `curl` or `gh api`, never from memory.

To try something: a clone of the worktree made with `git clone -q --no-hardlinks` in a folder of `mktemp -d`, with `git config commit.gpgsign false` in it and `export MISE_TRUSTED_CONFIG_PATHS=<that folder>` for your process only. The check runs in about a second from the root of the clone: `tools/checks/scripts/go/lint tools/monad-yamlfmt` and `tools/checks/scripts/go/lint monados/installer/program` (0 clean, 1 or 3 an issue of the linter, 69 a tool failed, 78 the configuration). The seeds of the implementation report are in its `critique.md`, "The seeds", ten seconds on a folder that holds the clone as `repo`. The shell you get has mise active; `env -i HOME="$HOME" PATH=/usr/bin:/bin` gives a plain one. Never `mise trust`, never a global setting, never `go env -w`.

Limits: no WebFetch; nothing written in the worktree or in /home/andreaaazo/Dev/monad; no virtual machine, no `task check` of the whole repository, nothing longer than a minute; run independent commands at the same time. Read-only calls to GitHub.

Return your findings, the most serious first: for each, `file:line`, what breaks and where, the command or the source that proves it, the fix, the gravity by the "Scale of gravity", and how sure you are (verified, reproduced, inferred). If a part is right, one line. Prefix each finding with B: B1, B2, and so on.

## Reply B

- Given: commit `93bd2bb` against `33bae0d`, the design, its review, ADR 0026, the bar. Not given: a verdict, or any CI run of this commit. I did not run `task check`. The reply is past 400 words, to keep each command. "Rerun" below means in a scratch clone.
- Tools: Read, Bash, WebSearch, SubagentHandback (Read and WebSearch not used).
- Sections: Services and What is seen do not apply (no service, nothing visual). Security, Dependencies and cost, Tests do.

No blocking finding. The eight settings are shut out in every case I tried, except through B2.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| B1 | Proposal, not a defect of the eight: `GOLANGCI_DIFF_PROCESSOR_PATCH` in the shell makes the lint hide every issue outside that patch, except type errors, and pass. | important, as a proposal | golangci-lint v2.16.0, `pkg/result/processors/diff.go`, `os.Getenv(envGolangciDiffProcessorPatch)`. With an unused function in a new `internal/zz/zz.go`: `lint` gives 1; with the variable set to any non-empty text it gives 0, "0 issues.", in both modules; `go/check` gives 0 too. Fix: `GOLANGCI_DIFF_PROCESSOR_PATCH = ""` in both files and in `GO_SETTINGS`, or unset it in `lint`. The user chooses. | reproduced | the same trial exiting 1 |
| B2 | In a shell with mise active, a folder put ahead of mise's in `PATH` gives its own `go`, and the lint can pass on it: `which go` (line 206) names the pinned Go, but `exec` runs another. | important if it stood; recorded as an open point of `checks.md`, which gives neither the reason nor that the lint stays green | A `go` wrapper that sets `GOOS=windows`, first in `PATH` after `mise activate bash`, and an unused function in `zz_linux.go`: exit 0, "0 issues.". Fix: compare the `go` that `mise exec` finds with `mise which go`, 78 when they differ; or write the consequence and the reason in the open point. | reproduced | the same trial failing |
| B3 | No committed test holds the check: a rule can leave the script together with its line, and all stays green. The 46 seeds are only text in a report. | important if it stood; `ci.md` records it with its reason, and the user left tests of Bash scripts to a later `/qa-analizza` | Delete `'GOFLAGS='` from `GO_SETTINGS` and `GOFLAGS` from `tools/monad-yamlfmt/mise.toml`: exit 0. Deleting a line of `mise.toml` alone is caught, by `task check`. | reproduced | a job that runs the seeds |
| B4 | Proposal: `GOAMD64` and `GOFIPS140` change the binary in silence, though the help of `build` promises "a static and reproducible binary". | minor: it is a tool of the repository, not released | `scripts/build`, exit 0 each time, SHA-256 of the binary: plain `e17066b8…` twice, `GOAMD64=v3` `e563eeec…`, `GOFIPS140=latest` `6a053d0d…`. Fix: two more lines, or none by choice. | reproduced | equal hashes |
| B5 | Line 213 still says "golangci-lint rejected its configuration" when the failure is Go's. The settings no longer cause it; a foreign `go` does. | minor | Active shell, a `go` that exits 1 first in `PATH`: "command "go env -json GOMOD": exit status 1", then that message. The fix of B2 removes this case. | reproduced | another message |
| B6 | Line 171 tells the developer to set lines that are already there when an override is the cause, and names no override. | minor | `MISE_NO_ENV=1`: 78, asks for all eight. A `mise.local.toml` with `GOFLAGS="-v"`: 78, asks for `GOFLAGS = ""`. Fix: add the value that arrived, as `GOFLAGS is "seeded"` (line missing) or `"-v"` (overridden). | reproduced | — |
| B7 | The report contradicts itself: "Surface" says the change takes away the `go` of the machine; "Not verified" says an active shell can still run it. | minor | report, lines 71 and 98; the trial of B2 | reproduced | — |
| B8 | The report verified mise 2026.12.11, but the project pins 2026.12.7. The claim holds there. | minor | `scripts/ci/install-mise --print-version .`; I installed 2026.12.7 in a scratch folder: seeds 46 ok, 0 bad. Fix: name the pinned version. | reproduced | — |
| B9 | The docs lose facts this change does not touch, and one it does: why `GOTOOLCHAIN=local` ("keeps Go from downloading another"). | minor | diff of `code/scripts.md`, "mise"; in `checks.md`, "a new type of commitlint fails on the pull request of Renovate" and the paths of the C++ checks. `checks.md` is at 1300 of its 1300 words, which probably explains the cuts. Fix: restore the `GOTOOLCHAIN` reason. | verified | the fact in another doc |

**Runner-up:** the lines once in the root `mise.toml` give one source instead of copies. The user rejected it (ADR 0026), and the check covers the copies.

**Right as it is:**
- **Seeds:** 46 ok on this machine, on the pinned mise, and with Bash 4.4.18 built from source, so `wait "$!"` works there.
- **Stale shell:** with mise active and its environment loaded before the edit, deleting each of five lines (`GOFLAGS`, `GOOS`, `GOARCH`, `GOEXPERIMENT`, `GOENV`) gives 78, in both modules.
- **Real leaks:** a `go.work` in the folder above, plus a user `go/env` with `GOFLAGS` and `GOOS`, gives lint 0; with `GOARCH=386` as well, no package reports "no tests to run".
- **Before the change:** 16 packages said "no tests to run" with `GOFLAGS=-run=Nothing`; `GOTOOLCHAIN=go1.99`, or that `go.work`, gave the false "rejected its configuration".
- **Mutants M2 and M3:** 44 and 41 of 46, as reported.
- **Odd variable names** (an exported function, `a]b`, `@`, `*`, `$(…)`): exit 0, nothing executed.
- **Sources:** `Getenv` and `EnvFile` of Go 1.27.5, and `off` in `external.go` of x/tools 0.53.0, the version golangci-lint pins, say what the report says.
- **Other settings:** `GO111MODULE=off` fails loudly (lint 3, build 1). A wrong `GOROOT` is overridden by mise. `CGO_ENABLED=0` hides issues only in files tagged `cgo`, and there are none.
- **Coverage:** only two `mise.toml` pin Go, and both have the lines.
- **Security, cost:** no new privilege, secret or dependency.

## The fix that was tried

Findings 1, 2, 4 and 6, on a clone of `93bd2bb`: 46 of 46 seeds, with the wanted text of "two lines" changed to the new message. It leaves the help and the docs to write. To apply it: `git apply --unidiff-zero`.

```diff
diff --git a/monados/mise.toml b/monados/mise.toml
index 784c8f1..809f7d9 100644
--- a/monados/mise.toml
+++ b/monados/mise.toml
@@ -5,0 +6 @@
+activate_aggressive = true
@@ -15,0 +17 @@ go = "1.27.5"
+GOAMD64 = ""
@@ -18,0 +21 @@ GOEXPERIMENT = ""
+GOFIPS140 = ""
@@ -19,0 +23 @@ GOFLAGS = ""
+GOLANGCI_DIFF_PROCESSOR_PATCH = ""
diff --git a/tools/checks/scripts/go/lint b/tools/checks/scripts/go/lint
index 005f5ff..385e24a 100755
--- a/tools/checks/scripts/go/lint
+++ b/tools/checks/scripts/go/lint
@@ -37,0 +38 @@ readonly -a GO_SETTINGS=(
+  'GOAMD64='
@@ -40,0 +42 @@ readonly -a GO_SETTINGS=(
+  'GOFIPS140='
@@ -41,0 +44 @@ readonly -a GO_SETTINGS=(
+  'GOLANGCI_DIFF_PROCESSOR_PATCH='
@@ -157 +160,2 @@ check_go_settings() {
-      "${mise_bin}" -C "${module_dir}" exec -- "${env_bin}" --null
+      "${mise_bin}" -C "${module_dir}" exec -- "${env_bin}" --null \
+      || exit "$?"
@@ -166 +170 @@ check_go_settings() {
-      missing+="${missing:+, }${setting%%=*} = \"${setting#*=}\""
+      missing+="${missing:+, }${setting%%=*} = \"${setting#*=}\", not \"${reached[${setting%%=*}]-}\""
@@ -171,0 +176,8 @@ check_go_settings() {
+
+  local aggressive
+  aggressive=$("${mise_bin}" -C "${module_dir}" settings get activate_aggressive) \
+    || die "${EX_UNAVAILABLE}" "mise cannot read its settings for: ${module_dir}"
+  readonly aggressive
+
+  [[ ${aggressive} == true ]] \
+    || die "${EX_CONFIG}" "the mise files that apply to ${module_dir} must set, under [settings]: activate_aggressive = true"
diff --git a/tools/monad-yamlfmt/mise.toml b/tools/monad-yamlfmt/mise.toml
index 784c8f1..809f7d9 100644
--- a/tools/monad-yamlfmt/mise.toml
+++ b/tools/monad-yamlfmt/mise.toml
@@ -5,0 +6 @@
+activate_aggressive = true
@@ -15,0 +17 @@ go = "1.27.5"
+GOAMD64 = ""
@@ -18,0 +21 @@ GOEXPERIMENT = ""
+GOFIPS140 = ""
@@ -19,0 +23 @@ GOFLAGS = ""
+GOLANGCI_DIFF_PROCESSOR_PATCH = ""
```
