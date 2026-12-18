<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of changes, 2026-12-18

- Skill: /implementa
- Commit: `5f34b26d69371d4d316de1d7eedfe91e966cb1eb`, with the changes not yet committed
  of the review below. Not part of this change, written by another session: ADRs 0004
  to 0007, their lines in `claude_docs/decisions/README.md`,
  `claude_docs/code/modules/graphics.md` and `claude_docs/code/modules/power.md`.

## Agreed

- The report: `claude_docs/reports/reviews/2026-12-18-changes.md`, findings 1, 2, 3 and
  4, with the fix the user chose there, E (ADR 0003). They are the findings of one review,
  so one run.
- Level: full. `installer/` is a critical part (`claude_docs/overview.md`), and the
  critical parts set the full level of `claude_docs/critique.md`. The review is not a
  design of `/progetta`, so the stop for a design without its review does not apply.
  `/revisiona` attacks the diff next.

## Points

1. Done, finding 1. Door: two-way. It changes only what the next ISO does on a new
   machine, and a revert gives the `os.MkdirAll` back.
   - Code: `install.go:220-230`, `keepLog` without its `os.MkdirAll`. It writes into the
     folder that the activation run by `nixos-install` creates.
   - Tests:
     - `installation_test.go:96-106`, the fake `Run`: on `nixos-install` it creates
       `<root>/persist/var/log`, unless its new field `unactivated` (`:68`) is true. It
       uses `privateFolder`: no assertion reads that mode, and gosec v2.30.0 refuses
       0o755 through `publicFolder` in a test too (G301 at `:105` with golangci-lint
       2.16.0, tried).
     - `:224-234`, the new test `TestInstallStopsWhenTheLogHasNoFolder`: with no folder,
       `Install` fails at "keep the log", with a missing file error.
     - The assertion of `privateFolder` on `/persist/var/log` is gone.
   - Proof:
     - In the working tree, written before the code: `installation_test.go:231:
       Install() did not stop at the log: <nil>`, FAIL.
     - With the code: `ok`.
     - In a scratch copy whose `install.go` equals that of `main` (`diff` empty), that is
       with the `os.MkdirAll` put back: `installation_test.go:232: Install() did not stop
       at the log: <nil>`, FAIL, for the reason it names.
     - The changed fake keeps `TestInstallLeavesThePasswordAndTheRepository` green.
2. Done, finding 2. `claude_docs/code/installer.md:195-202` says why the installer must
   not create a folder that the persistence slice persists: impermanence copies its mode
   onto the root at every activation. Door: two-way, a doc.
3. Done, finding 3. ADR 0003 and its line in the register were written by the review.
   Here `installer.md:188-194` marks the choice "(the user decided, ADR 0003)", and
   `claude_docs/topics/ci/renovate.md:92-94` gives the fix and the ADR instead of
   pointing to the report. Door: two-way, docs.
4. Done, finding 4. `installer.md:188-202` drops the sentence on G301 and "so does
   gosec", which no longer apply, and says that `/var/log` is bound from
   `/persist/var/log` in the initrd at every boot. The open point of a 0o700 window at
   the first boot is gone, as moot. A new open point (`:254-258`) says what is
   inferred: that the activation in the chroot reaches the snippet. Door: two-way, a doc.

Found on the way, and fixed within the points:

- `claude_docs/topics/ci/checks.md` now says that gosec v2.30.0 reads the tests too.
- "Creates no folder under the persistence root" was false: "write the password"
  creates `/persist/passwords` at 0o700 (`install.go:265-272`), which impermanence does
  not persist (`environment.persistence` of `vader`: `/var/log` and five folders of
  `/var/lib`). The title and the Context of ADR 0003, its line in the register, and
  `installer.md` now say "no folder that the slice persists". The decision is unchanged,
  and the ADR is not yet on `main`, where only its status and `Details:` could change.

## Mutation trial

By a general-purpose subagent, in its own scratch copy, on the Go suite of the unit
tests. Each survivor was run again by the author, and all six again on the final test
file:

| # | Mutant | Result |
| --- | --- | --- |
| M1 | `install.go:222`, `readErr != nil` to `== nil` | killed by `TestInstallStopsWhenTheLogHasNoFolder` and `TestInstallLeavesThePasswordAndTheRepository` |
| M2 | `install.go:223`, `return readErr` to `return nil` | survived `go test` and `scripts/test/unit`; rerun by the author: nilerr reports `install.go:223:3` with golangci-lint 2.15.0 and 2.16.0 |
| M3 | `install.go:226`, `filepath.Base(todo.plan.Log)` instead of the path | killed by both tests: "did not stop at the log", "open installer.log: no such file or directory" |
| M4 | `install.go:229`, `content[:0]` written | killed by `TestInstallLeavesThePasswordAndTheRepository`: "the log is \"\"" |
| M5 | `install.go:229`, the log written `0o644` | survived `go test` and `scripts/test/unit`; rerun by the author: mnd reports the literal with both versions; with `publicFile`, 0o644 by name, 0 issues from both |
| M6 | `install.go:229`, the error of `os.WriteFile` dropped | killed by `TestInstallStopsWhenTheLogHasNoFolder` |

The verdicts of M2 and M5 are in "Independent critique". M6 is the fault the new test
exists for.

## Surface

None. On a real installation `/persist/var` and `/persist/var/log` are 0755 before and
after, made by the activation in the chroot before "keep the log". The `os.MkdirAll` did
nothing there (finding 1 of the review), and the log stays `root 600`. Only a missing
folder behaves differently: the installer used to create it at 0o755, and now the step
fails.

## Rollout

- The installer reaches its users only inside an ISO. monadOS tests each commit merged
  into `main`, `test:iso` among the tests. monadOS Release publishes the last commit green
  in CI and in monadOS, on Sunday at 20:17 and Monday at 08:17, Europe/Zurich
  (`claude_docs/topics/release.md`, "monadOS Release").
- It takes effect at the next installation from that ISO. Machines already installed are
  untouched: they update with `nh os switch`, which does not run the installer
  (`claude_docs/code/installer.md`).
- After the merge, the owner checks the run of monadOS on the merge commit. In the job
  ISO, `install` waits for "Done" (`installer/vm-test/steps.py:151-153`). Then `check`
  expects `running`, no failed unit, and the log `root 600` (`:49-56`, `:166-180`). Then
  #79, rebased by Renovate, must pass Checks whole.
- The signal to roll back: the job ISO red, waiting for "Done" with "keep the log" on the
  console, when the activation did not create the folder. `stable` does not move to that
  commit (`claude_docs/topics/release.md`). Revert it, and ADR 0003 is revisited.

## Checks

- The fast checks, `task --dir .. check`: exit 0, "all checks passed!", "0 issues." for
  both Go modules with golangci-lint 2.15.0, the pin of `main`.
- The unit tests, `task --dir .. test:unit`: exit 0. The Go tests in the build of
  `installer` are `ok`: printed in the first run, then taken from the store for the same
  sources. The 20 tests of the history of the benchmarks are OK, and nix-unit is 95/95.
- Out of `task`: golangci-lint 2.16.0, the version of #79, on the Go module: "0 issues.",
  with no format diff. `go mod tidy -diff`: empty.
- What only CI can show:
  - the Checks of #79 with every tool of the group;
  - `test:iso`, in the job ISO of monadOS after the merge: that the activation run by
    `nixos-install` creates `/persist/var/log` on a real installation.

## Verified

- Verified: E, again on its sources on 2026-12-18. `flake.lock` is unchanged since the
  review read it. `os.MkdirAll` was the only call that created that folder in the
  installer. The fake models the activation, which creates the folder before "keep the
  log" (`create-directories.bash` of impermanence `fa627f4c8b8e`).
- Not verified: that the activation in the chroot reaches `createPersistentStorageDirs`
  on a real installation (inferred, an open point of `installer.md`); the Checks of #79
  with the rest of its tools. CI tells both.

## Way back

Revert the commit: a new ISO creates the folder again when it is missing, and nothing on
a machine changes, since the folder is there already. That revert turns #79 red again
under golangci-lint 2.16.0. The ISO of the release before stays on GitHub.

## Independent critique

- Level: full, because `installer/` is a critical part (`claude_docs/overview.md`). At
  the full level the critics of `/revisiona` attack the diff: no critic ran here.
- Critic: none in this run. The mutation trial: one general-purpose subagent.
- Count M: 6 mutants, 4 killed, 2 survived: 0 accepted, 2 rejected, 0 to decide; 0
  withdrawn after the rebuttal. Cost: 61476 tokens, 3 minutes.
- Trials: M2 and M5 rerun by the author in scratch copies of the working tree, with
  `go test -count=1 ./...` (exit 0 each) and golangci-lint 2.15.0 and 2.16.0. All six
  rerun with the driver of the subagent on the final test file: the same results.

### Brief

```text
You run a mutation trial on an uncommitted change of the repository at /home/andreaaazo/Dev/monad (the monorepo; the project is its folder `monados/`). Read first, only the lines you need: `/home/andreaaazo/Dev/monad/monados/CLAUDE.md`, the section "Subagents" of `/home/andreaaazo/Dev/monad/monados/claude_docs/critique.md`, and "Unit tests" of `/home/andreaaazo/Dev/monad/monados/claude_docs/code/tests.md`.

The change (see it with `git -C /home/andreaaazo/Dev/monad diff -- monados/installer`):
- `monados/installer/program/internal/installation/install.go`, in `keepLog`: the `os.MkdirAll` of the folder of the log is gone; `keepLog` writes the log with `os.WriteFile` into a folder that must already exist.
- `monados/installer/program/internal/installation/installation_test.go`: the fake `programs.Run` creates `<root>/persist/var/log` when it runs `nixos-install`, unless its new field `unactivated` is true; a new test, `TestInstallStopsWhenTheLogHasNoFolder`, asserts that `Install` fails at the step "keep the log" with a missing file error when the folder is missing.

Your task: make four to six small faults (a value changed, a condition inverted, an element left out) in `keepLog` of `install.go`, one at a time, run the unit tests on each, and report for each mutant the test that failed, or "survived". Mutate only `install.go`, never the test file.

Rules, by words:
- Work only in your own scratch copy under `/tmp/claude-1000/s/321747731697/scratchpad/mutation2/`. Never write anything in `/home/andreaaazo/Dev/monad`. No git worktree. No WebFetch. No long test (nothing of `task test`, `task bench`, no virtual machine).
- Copy the Go module with its uncommitted change: `mkdir -p /tmp/claude-1000/s/321747731697/scratchpad/mutation2 && cp -r /home/andreaaazo/Dev/monad/monados/installer/program /tmp/claude-1000/s/321747731697/scratchpad/mutation2/program`.
- Run the Go suite in that copy, the one the unit tests run when they build the installer package: `cd /tmp/claude-1000/s/321747731697/scratchpad/mutation2/program && umask 022 && PATH=/home/andreaaazo/.local/share/mise/installs/go/1.27.4/bin:$PATH GOTOOLCHAIN=local GOCACHE=/tmp/claude-1000/s/321747731697/scratchpad/mutation2/gocache go test -count=1 ./...`. First run it once with no mutant: it must pass, or stop and report that.
- Restore the file between mutants (keep a pristine copy and copy it back), so each mutant stands alone.
- For a mutant that survives `go test`, also run the unit tests of the project on it, once: `git clone --quiet /home/andreaaazo/Dev/monad /tmp/claude-1000/s/321747731697/scratchpad/mutation2/repo`, then `git -C /home/andreaaazo/Dev/monad diff -- monados/installer | git -C /tmp/claude-1000/s/321747731697/scratchpad/mutation2/repo apply`, apply the mutant there, and run `/tmp/claude-1000/s/321747731697/scratchpad/mutation2/repo/monados/scripts/test/unit` under `timeout 240` (the whole `task test:unit` of the clone stops on an untrusted mise configuration; do not run `mise trust` and do not set `MISE_TRUSTED_CONFIG_PATHS`). Give its output if it cannot run.

Report, as plain text: for each mutant, its file and line, the exact edit (before and after), the command you ran, and the result: the name of the test that failed with its message, or "survived". Then the unmutated baseline result. Give the commands so anyone can rerun them. Do not judge whether a survivor matters; only report.
```

### Reply

Kept whole in the conversation of this run; its results, word for word in their claim:

```text
Mutation trial on keepLog: 6 mutants that compile. 4 killed, 2 survived both `go test` and the project's unit tests (M2, M5). One more fault did not compile, so I replaced it.
Unmutated baseline: passes. All Go packages print "ok" and internal/schema prints "[no test files]".
M1, install.go line 222, condition inverted [...] result: killed. TestInstallStopsWhenTheLogHasNoFolder: installation_test.go:232: Install() did not stop at the log: <nil> TestInstallLeavesThePasswordAndTheRepository: installation_test.go:208: open installer.log: no such file or directory
M2, install.go line 223, value changed (read error swallowed) [...] result: survived. All packages ok. Project unit tests on it: survived, exit 0. [...] nix-unit printed "95/95 successful".
M3, install.go line 226, element left out (the folder of the log path) [...] result: killed. [the same two failures as M1]
M4, install.go line 229, element left out (the content of the log) [...] result: killed. TestInstallLeavesThePasswordAndTheRepository: installation_test.go:209: the log is "" [...] The first version, `os.WriteFile(file, nil, logFile)`, did not compile [...] so it tested nothing. content[:0] replaces it.
M5, install.go line 229, value changed (mode of the log) [...] after: return os.WriteFile(file, content, 0o644) [...] result: survived. All packages ok. Project unit tests on it: survived, exit 0.
M6, install.go line 229, element left out (the error of the write) [...] result: killed. TestInstallStopsWhenTheLogHasNoFolder: installation_test.go:232: Install() did not stop at the log: <nil>
```

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| M2 | Rejected: the job Checks sees it | nilerr reports `install.go:223:3: error is not nil (line 221) but it returns nil` with golangci-lint 2.15.0 and 2.16.0, rerun by the author; nilerr is on in `tools/checks/config/go/golangci.yml:106` | none: rejected |
| M5 | Rejected: the job ISO of monadOS sees it | as the literal, mnd fails Checks with both versions. Through `publicFile`, no check before the merge sees it: the `//nolint:gosec` of that `os.WriteFile` also hides G306 (0 issues from both, rerun). `test:iso` expects `root 600` (`installer/vm-test/steps.py:56`, `:180`). The same survivor as M5 of the implementation of 2026-12-18, outside what was agreed: still an open point of `claude_docs/code/installer.md` | none: rejected |

### Rebuttal

None sent: a mutation trial gives no gravity, and its survivors go back to no critic.

## Sources

- The working tree at `5f34b26` with the changes above; `git diff`, 2026-12-18.
- `claude_docs/reports/reviews/2026-12-18-changes.md` and its sources, with `flake.lock`
  unchanged since: impermanence `fa627f4c8b8e`, nixpkgs `23bf3288d87f`, systemd 262.2.
- `claude_docs/principles.md`, `.claude/skills/revisiona/checklist.md`, "Design
  characteristics" of `README.md`, `claude_docs/overview.md`,
  `claude_docs/code/installer.md`, `claude_docs/code/tests.md`,
  `claude_docs/topics/release.md`, `claude_docs/topics/ci/checks.md`,
  `claude_docs/critique.md`; ADRs 0001, 0002 and 0003, the last one about this path.
- `installer/vm-test/steps.py:49-56,151-153,166-180`;
  `installer/program/internal/installation/installation.go:132-158`.
- Tools: Task 3.55.0 (the root `Taskfile.yml`), Go 1.27.4 by mise, golangci-lint 2.15.0
  by mise and 2.16.0 from its release with its sha256 checked, Nix 2.34.3, `gh` 2.107.0.

Not verified: that the activation run by `nixos-install` reaches
`createPersistentStorageDirs` on a real installation; `test:iso` tells after the merge.
