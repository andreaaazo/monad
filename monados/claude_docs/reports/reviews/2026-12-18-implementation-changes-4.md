<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of changes-4, 2026-12-18

- Skill: /implementa
- Commit: `19019f8b`, with the changes not yet committed of the reviews below. Not part
  of this change, from another session writing at the same time: `modules/power/`,
  `docs/options.md`, `modules.md`, `graphics.md` and `power.md` of `claude_docs/code/`.

## Agreed

- The report: `claude_docs/reports/reviews/2026-12-18-changes-4.md`, findings 1, 3 and
  5, with G, which the user chose in that review (ADR 0011). One review, so one run.
- Level: full. `installer/` is a critical part (`claude_docs/overview.md`), and the
  critical parts set the full level of `claude_docs/critique.md`. `/revisiona` attacks
  the diff next.

## Points

Every point is a two-way door: the installer reaches only the next installation from a
new ISO, and a revert gives the code before back.

1. Done, finding 1: G.
   - The code of F was put back to `19019f8b`, then changed for G alone. F's own diff
     is kept in a scratch copy.
   - Schema: `plan.nix:15`, `log = "${config.monad.persistence.root}/installer.log"`.
   - Code: `install.go:226-227`. `keepLog` writes the log at that path with `logFile`,
     0o600, and creates no folder. Gone with F: `logFolder`, `logParents`, their
     refusals, `errNoLogMode`, `makeFolder`, and the fake that made the folder.
   - Docs: `installer.md`, the copy of the log and why it is not under `/var/log`.
     `modules/persistence.md` is back to its committed text, since the installer reads
     nothing of impermanence. Also `topics/ci/renovate.md`, and the critique of ADR 0011.
2. Done, finding 3.
   - `TestInstallCreatesNoFolderForTheLog` (`installation_test.go:219`). It gives the
     plan a log in a missing folder, and expects "keep the log" to fail on
     `fs.ErrNotExist`, with no folder created. It failed on the `keepLog` of
     `19019f8b`, which creates the folder: `:229: Install() did not stop at the log:
     <nil>`.
   - `TestInstallLeavesThePasswordAndTheRepository` reads the log at
     `/persist/installer.log`, and its mode through `modeOf` (`:203`, `:322`). Written
     at 0o644, it fails: `:204: the log has mode -rw-r--r--`.
   - `testPutsTheLogAtTheRootOfThePersistence` (`tests.nix:68`) expects
     `/persist/installer.log`. With the path of `19019f8b` it fails, 95/96.
   - `test:iso`: the check `log` of `steps.py:56` reads `/persist/installer.log`, and
     `:180` expects `root 600`. Only CI runs it, in the job ISO of monadOS after the
     merge. Its red: `stat` finds no file, and the check differs from `root 600`.
3. Done, finding 5. `installer.md`, "Open points": with #334, nothing creates
   `/persist/var/log` and `/persist/var/lib/nixos` before the first boot. Its systemd
   initrd binds them with no `mkdir`; #223 creates them. Inferred at boot, and
   `test:iso` settles it after the update of the lock, as the risk of ADR 0011 says.
   - The open point on `logFile` now names the unit test that holds the mode.

## Mutation trial

By a general-purpose subagent, on the diff before its survivor was fixed: 6 mutants, 5
killed, 1 survived, then killed.

| # | Mutant | Result |
| --- | --- | --- |
| G1 | `install.go:227`, `os.MkdirAll` of the folder put back | killed: `TestInstallCreatesNoFolderForTheLog` |
| G2 | `install.go:227`, 0o644 for `logFile` | killed: `TestInstallLeavesThePasswordAndTheRepository` |
| G3 | `install.go:227`, `filepath.Base` of the path | killed: both tests above |
| G4 | `install.go:227`, the error of the write dropped | killed: `TestInstallCreatesNoFolderForTheLog` |
| N1 | `plan.nix:15`, the log back under `/var/log` | killed: `testPutsTheLogAtTheRootOfThePersistence` |
| N2 | `plan.nix:15`, `install.log` for `installer.log` | survived; accepted: the test compared only `dirOf`. It now expects the whole path, and fails on N2 and N1, 95/96 each, rerun by the author |

## Surface

- Before: the log was `/persist/var/log/installer.log`, 0o600, owned by `root`. It was
  seen at `/var/log/installer.log` through the bind of impermanence.
- After: `/persist/installer.log`, 0o600, owned by `root`, under no bind. Its need is
  the record of an installation. The threat is that someone other than `root` reads it,
  which 0o600 answers. The tests are the unit test of its mode and `test:iso`,
  `root 600`.
- No folder is created any more under `/persist`.

## Rollout

- The installer reaches its users only inside an ISO. monadOS tests each commit merged
  into `main`, `test:iso` among the tests. monadOS Release publishes the last commit
  green in CI and in monadOS (`claude_docs/topics/release.md`, "monadOS Release").
- It takes effect at the next installation from that ISO; machines already installed
  are untouched.
- After the merge, the owner checks the job ISO of monadOS on the merge commit: `check`
  expects `root 600` for `/persist/installer.log` (`installer/vm-test/steps.py:56,180`).
  Then #79, rebased by Renovate, must pass Checks whole.
- The signal to roll back: the job ISO red at "keep the log", or at the check `log`.
  `stable` does not move to that commit.

## Checks

- The fast checks, `task --dir .. check`: exit 0, "0 issues." for both Go modules, "all
  checks passed!" for the flake.
- The unit tests, `task --dir .. test:unit`: exit 0, the Go tests `ok`, nix-unit 96/96.
  Both were rerun after the fix of N2, which touched only `tests.nix`: exit 0 again,
  96/96, the Go build taken from the store, unchanged since its run.
- Out of `task`: golangci-lint 2.15.0 and 2.16.0, "0 issues." and no format diff;
  `go mod tidy -diff` empty; nixfmt 1.5.0 with the rules of the checks, no diff.
- What only CI can show: `test:iso` after the merge, and the Checks of #79.

## Verified

- On 2026-12-18: `/persist` is the subvolume `@persist`, mounted by disko
  (`modules/disks/layout.nix:219-220`); `fileSystems."/persist".neededForBoot` is true
  on `vader` (evaluated).
- G passes gosec v2.30.0: golangci-lint 2.16.0, "0 issues.".
- Not verified: what the first boot does with #334 (`test:iso` after the lock moves).

## Way back

Revert the commit. The next ISO writes the log under `/persist/var/log` again, through
`os.MkdirAll` with `publicFolder`, which golangci-lint 2.16.0 refuses in #79. Nothing on
a machine changes.

## Independent critique

- Level: full, because `installer/` is a critical part (`claude_docs/overview.md`). At
  the full level the critics of `/revisiona` attack the diff: no critic ran here.
- Critic: none in this run. The mutation trial: one general-purpose subagent, at its
  usual effort, since it is no critic.
- Count M: 6 mutants: 1 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 61425 tokens, 3 minutes.
- Trials: the author's own, on scratch copies, as "Points" says.

### Brief

```text
You run a mutation trial on an uncommitted change of the repository at /home/andreaaazo/Dev/monad (the monorepo; the project is its folder `monados/`). Read first, only the lines you need: `/home/andreaaazo/Dev/monad/monados/CLAUDE.md`, the section "Subagents" of `/home/andreaaazo/Dev/monad/monados/claude_docs/critique.md`, and "Unit tests" of `/home/andreaaazo/Dev/monad/monados/claude_docs/code/tests.md`.

The change (see it with `git -C /home/andreaaazo/Dev/monad diff -- monados/installer`):
- `monados/installer/program/internal/installation/nix/plan.nix`: the plan puts the log of the installer at `${config.monad.persistence.root}/installer.log`, at the root of the persistence slice, instead of under `/var/log`.
- `monados/installer/program/internal/installation/install.go`: `keepLog` writes the log at that path with mode `logFile` (0o600), and creates no folder: a missing folder fails the step.
- The tests: `installation_test.go` (Go) and `monados/installer/program/tests.nix` (nix-unit). The long test `monados/installer/vm-test/steps.py` is not yours to run.

Your task: make four to six small faults (a value changed, a condition inverted, an element left out), one at a time: one or two in `plan.nix`, and three or four in `keepLog` of `install.go` (for example a folder created again before the write, another mode, another path). Run the unit tests on each, and report for each mutant the test that failed, or "survived". Never mutate a test file.

Rules, by words:
- Work only in your own scratch folder `/tmp/claude-1000/s/321747731697/scratchpad/mutation5/`. Never write anything in `/home/andreaaazo/Dev/monad`. No git worktree. No WebFetch. No long test (nothing of `task test`, `task bench`, no virtual machine).
- For a mutant of `install.go`, the Go suite: `mkdir -p /tmp/claude-1000/s/321747731697/scratchpad/mutation5 && cp -r /home/andreaaazo/Dev/monad/monados/installer/program /tmp/claude-1000/s/321747731697/scratchpad/mutation5/program`, then in that copy `umask 022 && PATH=/home/andreaaazo/.local/share/mise/installs/go/1.27.4/bin:$PATH GOTOOLCHAIN=local GOCACHE=/tmp/claude-1000/s/321747731697/scratchpad/mutation5/gocache go test -count=1 ./...`. Run it once with no mutant first: it must pass, or stop and report that. Restore the file between mutants.
- For a mutant of `plan.nix`, and for a Go mutant that survives `go test`, nix-unit on a clone: `git clone --quiet /home/andreaaazo/Dev/monad /tmp/claude-1000/s/321747731697/scratchpad/mutation5/repo`, then `git -C /home/andreaaazo/Dev/monad diff -- monados/installer | git -C /tmp/claude-1000/s/321747731697/scratchpad/mutation5/repo apply`, apply the mutant in the clone, and run `timeout 300 /nix/store/hwd0h4j1z21m8lkkbdr6nj7m4dasmark-nix-unit-2.35.1/bin/nix-unit --extra-experimental-features 'nix-command flakes' --flake "git+file:///tmp/claude-1000/s/321747731697/scratchpad/mutation5/repo?dir=monados&shallow=1#lib.tests"` (nix-unit pinned by the lock; it reads tracked files with their uncommitted edits). Run it once with no mutant first: it must report 96/96. For a Go survivor, run instead `timeout 300 /tmp/claude-1000/s/321747731697/scratchpad/mutation5/repo/monados/scripts/test/unit` once (do not run `mise trust`). Restore the file between mutants.

Report, as plain text: for each mutant, its file and line, the exact edit (before and after), the command you ran, and the result: the name of the test that failed with its message, or "survived". Then the baseline results. Give the commands so anyone can rerun them. Do not judge whether a survivor matters; only report.
```

### Reply

````text
Mutation trial on the uncommitted installer change: 6 mutants, 5 killed, 1 survived (N2). Nothing was written in /home/andreaaazo/Dev/monad. After the trial, its working tree for monados/installer still has the same 5 modified files and the same diff stat, and the scratch copies of install.go and plan.nix are byte-equal to it (checked with cmp). No test file was mutated. No long test or VM was run, and no `mise trust`.

Scratch folder: /tmp/claude-1000/s/321747731697/scratchpad/mutation5/
- program/: copy of monados/installer/program, used for the Go mutants.
- repo/: clone with `git -C /home/andreaaazo/Dev/monad diff -- monados/installer` applied, used for the plan.nix mutants.
- mutate.py: one exact, unique string replacement per mutant.
- rungo.sh: the Go command below.
- install.go.orig, plan.nix.orig: the originals, copied back after each mutant.

## Commands

Go suite, run in /tmp/claude-1000/s/321747731697/scratchpad/mutation5/program:
`umask 022 && PATH=/home/andreaaazo/.local/share/mise/installs/go/1.27.4/bin:$PATH GOTOOLCHAIN=local GOCACHE=/tmp/claude-1000/s/321747731697/scratchpad/mutation5/gocache go test -count=1 ./...`

nix-unit, on the clone:
`timeout 300 /nix/store/hwd0h4j1z21m8lkkbdr6nj7m4dasmark-nix-unit-2.35.1/bin/nix-unit --extra-experimental-features 'nix-command flakes' --flake "git+file:///tmp/claude-1000/s/321747731697/scratchpad/mutation5/repo?dir=monados&shallow=1#lib.tests"`

## Baselines (no mutant)
- Go suite: all packages ok (cmd/installer, command, installation, interview, machine, terminal; schema has no test files).
- nix-unit: "96/96 successful", including installer.testPutsTheLogAtTheRootOfThePersistence.

## Mutants

**G1, install.go line 227 (keepLog): the folder is created again before the write.**
- Before:
  ```
  	//nolint:gosec // The path is the one the configuration of the host gives.
  	return os.WriteFile(filepath.Join(todo.paths.Target, todo.plan.Log), content, logFile)
  ```
- After:
  ```
  	file := filepath.Join(todo.paths.Target, todo.plan.Log)
  	if folderErr := os.MkdirAll(filepath.Dir(file), publicFolder); folderErr != nil {
  		return folderErr
  	}

  	//nolint:gosec // The path is the one the configuration of the host gives.
  	return os.WriteFile(file, content, logFile)
  ```
- Command: the Go suite.
- Result: killed by TestInstallCreatesNoFolderForTheLog, "installation_test.go:229: Install() did not stop at the log: <nil>".

**G2, install.go line 227: another mode.**
- Edit: `todo.plan.Log), content, logFile)` became `todo.plan.Log), content, 0o644)`.
- Command: the Go suite.
- Result: killed by TestInstallLeavesThePasswordAndTheRepository, "installation_test.go:204: the log has mode -rw-r--r--".

**G3, install.go line 227: another path (the folder of the plan left out, so the log lands at the root of the target).**
- Edit: `filepath.Join(todo.paths.Target, todo.plan.Log)` became `filepath.Join(todo.paths.Target, filepath.Base(todo.plan.Log))`.
- Command: the Go suite.
- Result: killed by two tests:
  - TestInstallCreatesNoFolderForTheLog: "installation_test.go:229: Install() did not stop at the log: <nil>"
  - TestInstallLeavesThePasswordAndTheRepository: "installation_test.go:200: open installer.log: no such file or directory"

**G4, install.go line 227: the error of the write is dropped.**
- Before: `	return os.WriteFile(filepath.Join(todo.paths.Target, todo.plan.Log), content, logFile)`
- After:
  ```
  	_ = os.WriteFile(filepath.Join(todo.paths.Target, todo.plan.Log), content, logFile)

  	return nil
  ```
- Command: the Go suite.
- Result: killed by TestInstallCreatesNoFolderForTheLog, "installation_test.go:229: Install() did not stop at the log: <nil>".

No Go mutant survived, so `repo/monados/scripts/test/unit` was not run.

**N1, plan.nix line 15: the log back in a subfolder.**
- Edit: `log = "${config.monad.persistence.root}/installer.log";` became `log = "${config.monad.persistence.root}/var/log/installer.log";`.
- Command: nix-unit on the clone.
- Result: killed by installer.testPutsTheLogAtTheRootOfThePersistence. The diff shows `"/persist/var/log"` where `"/persist"` was expected; the run ends "95/96 successful", exit 1.

**N2, plan.nix line 15: the name of the file changed, still at the root.**
- Edit: `log = "${config.monad.persistence.root}/installer.log";` became `log = "${config.monad.persistence.root}/install.log";`.
- Command: nix-unit on the clone.
- Result: survived ("96/96 successful", exit 0).
- Two facts, no judgement:
  - The nix-unit test compares only `builtins.dirOf (plan config).log` with the persistence root.
  - The Go tests do not evaluate plan.nix. `trial()` in installation_test.go answers "nix eval" with its own plan, `Log: "/persist/installer.log"`. plan.nix reaches the Go code only through `//go:embed nix/plan.nix` (prepare.go:33).
````

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| N2 | Accepted | `testPutsTheLogAtTheRootOfThePersistence` now expects `/persist/installer.log`; on N2 it fails, 95/96, rerun by the author | none: a survivor of the trial, fixed in this run |

### Rebuttal

None sent: no finding was rejected.

## Sources

- The working tree at `19019f8b` with the changes above; `git diff`, 2026-12-18.
- `claude_docs/reports/reviews/2026-12-18-changes-4.md` and its sources; ADR 0011.
- `modules/disks/layout.nix:219-220`; `installer/vm-test/steps.py:56,180`;
  `claude_docs/topics/release.md`; `claude_docs/principles.md`;
  `.claude/skills/revisiona/checklist.md`.
- Tools: Task (the root `Taskfile.yml`), Go 1.27.4 by mise, golangci-lint 2.15.0 by
  mise and 2.16.0 from its release, nixfmt 1.5.0 by mise, nix-unit 2.35.1 of the pinned
  nixpkgs, Nix 2.34.3.

Not verified: what the first boot does with #334; CI and the update of the lock tell.
