<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of CI red on pull request 79, 2026-12-18

- Skill: /implementa
- Commit: `5f34b26d69371d4d316de1d7eedfe91e966cb1eb`, with the changes not yet committed
  of the postmortem below.

## Agreed

- The report: `claude_docs/reports/incidents/2026-12-18-ci-red-on-pr-79.md`, actions 1, 2
  and 3, the fix the user chose there (option A). They ship as one pull request. Action 4
  comes after the merge.
- Level: full. `installer/` is a critical part (`claude_docs/overview.md`, "The critical
  parts"), and the critical parts set the full level of `claude_docs/critique.md`. The
  agreed work is a postmortem, not a design of `/progetta`, so the stop for a design
  without its review does not apply. `/revisiona` attacks the code next.

## Points

1. Done. `installer/program/internal/installation/install.go:227`: `keepLog` creates the
   folders of the log with `privateFolder` (0o700) instead of `publicFolder` (0o755).
   Door: two-way, by principle 17. It changes only what the next ISO writes on a new
   machine, and a revert gives back 0o755, with nothing lost.
2. Done. `installer/program/internal/installation/installation_test.go`:
   `TestInstallLeavesThePasswordAndTheRepository` asserts that `/persist/var/log` has
   the mode `privateFolder`. Door: two-way, a test. Proof:
   - in the working tree, written before point 1: `installation_test.go:205: the folder
     of the log has mode drwxr-xr-x, <nil>`, FAIL;
   - with point 1: `ok`;
   - in a scratch copy of the working tree with line 227 back to `publicFolder`: the same
     FAIL, for the reason it names.
3. Done. `claude_docs/code/installer.md`: the mode of the folders of the log, why, what
   checks it, and who sets `/var/log` at boot, with the pinned sources; two open points,
   one for what is not verified and one for what the mutation trial found.

## Mutation trial

By a general-purpose subagent, in its own scratch copy, on the Go suite of the unit
tests; each survivor run again by the author:

| # | Mutant | Result |
| --- | --- | --- |
| M1 | `install.go:227`, `privateFolder` back to `publicFolder` | killed by `TestInstallLeavesThePasswordAndTheRepository`: "the folder of the log has mode drwxr-xr-x" |
| M2 | `install.go:227`, `os.MkdirAll` to `os.Mkdir` | killed by two tests: "mkdir .../persist/var/log: no such file or directory" |
| M3 | `install.go:227`, `filepath.Dir` left out | killed by two tests: "open .../installer.log: is a directory" |
| M4 | `install.go:227`, `!= nil` to `== nil` | killed: "open installer.log: no such file or directory" |
| M5 | `install.go:232`, the log written with `publicFile` (0o644) instead of `logFile` | survived `go test` and `scripts/test/unit`; rerun by the author: also 0 issues with golangci-lint 2.15.0 and 2.16.0 |
| M6 | `install.go:221-224`, the error of `os.ReadFile` dropped | survived `go test` and `scripts/test/unit`; rerun by the author: errcheck reports `install.go:221:11` with golangci-lint 2.15.0 and 2.16.0 |

The verdicts of M5 and M6 are in "Independent critique".

## Surface

On a machine installed by the next ISO, and on no other:

- `/persist/var`, when the installer creates it: 0o755 before, 0o700 after. Need: it
  holds the log, which is root's alone. Threat: a local user who lists what
  `/persist/var` keeps. Test: the assertion of point 2, and G301 of gosec.
- `/persist/var/log`: 0o700 from the installation to the first `systemd-tmpfiles-setup`,
  then 0755 as before (`var.conf` of systemd 262.2, read on its source). Same need and
  test. The window is an open point of `claude_docs/code/installer.md`.

## Rollout

- The installer reaches its users only inside an ISO. monadOS tests each commit merged
  into `main`, `test:iso` among the tests. monadOS Release publishes the last commit green
  in CI and in monadOS, on Sunday at 20:17 and Monday at 08:17
  (`claude_docs/topics/release.md`, "monadOS Release").
- It takes effect at the next installation from that ISO. Machines already installed are
  untouched: after the first boot they update with `nh os switch`, which does not run the
  installer (`claude_docs/code/installer.md`).
- After the merge, the owner checks the run of monadOS on the merge commit. In the job
  ISO, `test:iso` waits for `systemctl is-system-running` to say `running`, then checks
  that no unit failed and that the log is `root 600` (`installer/vm-test/steps.py:49-56`
  and `:174-180`). Then #79, rebased by Renovate, must pass Checks whole.
- The signal to roll back: the job ISO red with a failed unit or a `/var/log` that cannot
  be written. `stable` does not move to that commit (`claude_docs/topics/release.md`);
  revert it.

## Checks

- The fast checks, `task --dir .. check`: exit 0 in 34 s, "all checks passed!", and
  "0 issues." for both Go modules, with golangci-lint 2.15.0, the pin of `main`.
- The unit tests, `task --dir .. test:unit`: exit 0 in 34 s. The Go tests in the build
  of `installer` are `ok`, the 20 tests of the history of the benchmarks OK, and
  nix-unit 95/95.
- Out of `task`: golangci-lint 2.16.0, the version of #79 (its sha256 checked against the
  `mise.lock` of #79), on the working tree: "0 issues."
- What only CI can show:
  - Checks of #79 with every tool of the group, `docs:check` and `flake:check` included;
  - `test:iso`, in the job ISO of monadOS after the merge: the first boot with
    `/var/log` at 0o700 until `systemd-tmpfiles-setup`.

## Verified

- Verified: the agreed option, again on its sources on 2026-12-18. `privateFolder` is
  0o700 at `install.go:24`. `flake.lock` is the one the postmortem read, so the same
  impermanence and the same `var.conf` of systemd 262.2. gosec G301 fails 0o755 through
  `publicFolder` with golangci-lint 2.16.0 and passes 0o700 (reproduced).
- Not verified: that nothing writes to `/var/log` without root before
  `systemd-tmpfiles-setup` at the first boot (inferred); and the Checks of #79 with the
  rest of its tools. CI tells both.

## Way back

Revert the commit: a new ISO creates the folders at 0o755 again, and nothing is lost.
Machines already installed with the new ISO keep `/persist/var` at 0o700, which nothing
reads; `/var/log` is 0755 on them, by systemd. The ISO of the release before stays on
GitHub.

## Independent critique

- Level: full, because `installer/` is a critical part (`claude_docs/overview.md`), and
  at the full level the critics of `/revisiona` attack the diff: no critic ran here.
- Critic: none in this run. The mutation trial: one general-purpose subagent.
- Count M: 6 mutants, 4 killed, 2 survived: 0 accepted, 2 rejected, 0 to decide; 0
  withdrawn after the rebuttal. Cost: 69298 tokens, 4 minutes.
- Trials: M5 and M6 rerun by the author in scratch copies of the working tree, with
  `go test -count=1 ./...` and golangci-lint 2.15.0 and 2.16.0. Results as in "Mutation
  trial".

### Brief

```text
You run a mutation trial on an uncommitted change of the repository at /home/andreaaazo/Dev/monad (the monorepo; the project is its folder `monados/`). Read first, only the lines you need: `/home/andreaaazo/Dev/monad/monados/CLAUDE.md`, the section "Subagents" of `/home/andreaaazo/Dev/monad/monados/claude_docs/critique.md`, and "Unit tests" of `/home/andreaaazo/Dev/monad/monados/claude_docs/code/tests.md`.

The change (see it with `git -C /home/andreaaazo/Dev/monad diff -- monados/installer`):
- `monados/installer/program/internal/installation/install.go`, in `keepLog`: `os.MkdirAll(filepath.Dir(file), privateFolder)` instead of `publicFolder` (0o700 instead of 0o755) for the folders of the installer log.
- `monados/installer/program/internal/installation/installation_test.go`, in `TestInstallLeavesThePasswordAndTheRepository`: a new assertion that `/persist/var/log` under the target has the mode `privateFolder`.

Your task: make four to six small faults (a value changed, a condition inverted, an element left out) in `keepLog` and in the lines the change touched, one at a time, run the unit tests on each, and report for each mutant the test that failed, or "survived".

Rules, by words:
- Work only in your own scratch copy under `/tmp/claude-1000/s/321747731697/scratchpad/mutation/`. Never write anything in `/home/andreaaazo/Dev/monad`. No git worktree. No WebFetch. No long test (nothing of `task test`, `task bench`, no virtual machine).
- Copy the Go module with its uncommitted change: `mkdir -p /tmp/claude-1000/s/321747731697/scratchpad/mutation && cp -r /home/andreaaazo/Dev/monad/monados/installer/program /tmp/claude-1000/s/321747731697/scratchpad/mutation/program`.
- Run the Go suite in that copy, the one the unit tests run when they build the installer package: `cd /tmp/claude-1000/s/321747731697/scratchpad/mutation/program && umask 022 && PATH=/home/andreaaazo/.local/share/mise/installs/go/1.27.4/bin:$PATH GOTOOLCHAIN=local GOCACHE=/tmp/claude-1000/s/321747731697/scratchpad/mutation/gocache go test -count=1 ./...`. First run it once with no mutant: it must pass, or stop and report that.
- Restore the file between mutants (keep a pristine copy and copy it back), so each mutant stands alone.
- For a mutant that survives `go test`, also run the whole unit tests of the project on it, once: `git clone --quiet /home/andreaaazo/Dev/monad /tmp/claude-1000/s/321747731697/scratchpad/mutation/repo`, then `git -C /home/andreaaazo/Dev/monad diff -- monados/installer | git -C /tmp/claude-1000/s/321747731697/scratchpad/mutation/repo apply`, apply the mutant there, and run `task --dir /tmp/claude-1000/s/321747731697/scratchpad/mutation/repo test:unit` (it builds through `git+file:`, so tracked files with uncommitted edits count). If that command takes more than about three minutes or cannot run, say so and give its output.

Report, as plain text: for each mutant, its file and line, the exact edit (before and after), the command you ran, and the result: the name of the test that failed with its message, or "survived". Then the unmutated baseline result. Give the commands so anyone can rerun them. Do not judge whether a survivor matters; only report.
```

### Reply

```text
Mutation trial on the uncommitted change to keepLog (install.go and installation_test.go of monados/installer/program/internal/installation).

Result: 4 of the 6 mutants were killed and 2 survived (M5 and M6). Both survivors also passed the installer build and its Go tests, run through `git+file:`. One gap: the full `task test:unit` could not run in the clone (see the end).

Nothing was written in /home/andreaaazo/Dev/monad. After the run, `git status` there shows one more file than at the start, monados/claude_docs/code/installer.md. I did not write it.

Baseline, no mutant: it passes. Every package is `ok` (cmd/installer, internal/command, internal/installation, internal/interview, internal/machine, internal/terminal) and internal/schema has no test files.

Command, the Go suite (from the brief):
cd /tmp/claude-1000/s/321747731697/scratchpad/mutation/program && umask 022 && PATH=/home/andreaaazo/.local/share/mise/installs/go/1.27.4/bin:$PATH GOTOOLCHAIN=local GOCACHE=/tmp/claude-1000/s/321747731697/scratchpad/mutation/gocache go test -count=1 ./...

Rerun all six mutants:
/tmp/claude-1000/s/321747731697/scratchpad/mutation/tools/run.sh M1 M2 M3 M4 M5 M6
- Before each mutant it copies back the pristine file /tmp/claude-1000/s/321747731697/scratchpad/mutation/install.go.pristine.
- It applies the mutant with /tmp/claude-1000/s/321747731697/scratchpad/mutation/tools/mutate.py, an exact replacement that must match exactly once, runs the Go suite above, and restores the file at the end.
- Full output: /tmp/claude-1000/s/321747731697/scratchpad/mutation/results.txt

Mutants (the line numbers are those of install.go with the change applied):

M1, install.go:227, the change undone
before: if folderErr := os.MkdirAll(filepath.Dir(file), privateFolder); folderErr != nil {
after:  if folderErr := os.MkdirAll(filepath.Dir(file), publicFolder); folderErr != nil {
Result: killed. TestInstallLeavesThePasswordAndTheRepository failed with "installation_test.go:205: the folder of the log has mode drwxr-xr-x, <nil>".

M2, install.go:227, MkdirAll replaced by Mkdir
before: os.MkdirAll(filepath.Dir(file), privateFolder)
after:  os.Mkdir(filepath.Dir(file), privateFolder)
Result: killed by two tests:
- TestInstallErasesTheDisksOnlyAfterEverythingIsBuilt: "installation_test.go:118: keep the log: mkdir .../mnt/persist/var/log: no such file or directory"
- TestInstallLeavesThePasswordAndTheRepository: "installation_test.go:187: keep the log: mkdir .../mnt/persist/var/log: no such file or directory"

M3, install.go:227, filepath.Dir left out
before: os.MkdirAll(filepath.Dir(file), privateFolder)
after:  os.MkdirAll(file, privateFolder)
Result: killed by two tests:
- TestInstallLeavesThePasswordAndTheRepository: "installation_test.go:187: keep the log: open .../mnt/persist/var/log/installer.log: is a directory"
- TestInstallErasesTheDisksOnlyAfterEverythingIsBuilt: "installation_test.go:118: keep the log: open .../installer.log: is a directory"

M4, install.go:227, condition inverted
before: ...privateFolder); folderErr != nil {
after:  ...privateFolder); folderErr == nil {
Result: killed. TestInstallLeavesThePasswordAndTheRepository failed with "installation_test.go:199: open installer.log: no such file or directory".

M5, install.go:232, mode of the log file changed
before: return os.WriteFile(file, content, logFile)
after:  return os.WriteFile(file, content, publicFile)
Result of go test: survived. Every package is ok.
Project unit tests: survived. The installer derivation was rebuilt from the dirty tree, every Go package in its checkPhase is ok, the benchmark history tests ran 20, OK, and nix-unit gave 95/95. Exit 0 in 32 s.
Log: /tmp/claude-1000/s/321747731697/scratchpad/mutation/unit-M5.log

M6, install.go:221-224, check of the read error left out
before:
	content, readErr := os.ReadFile(todo.paths.Log)
	if readErr != nil {
		return readErr
	}
after:
	content, _ := os.ReadFile(todo.paths.Log)
Result of go test: survived. Every package is ok.
Project unit tests: survived, with the same results as M5 (installer rebuilt, Go checkPhase ok, 20 OK, nix-unit 95/95). Exit 0 in 33 s.
Log: /tmp/claude-1000/s/321747731697/scratchpad/mutation/unit-M6.log

The project unit tests, and how they were run:

1. Clone and apply the change (as briefed):
git clone --quiet /home/andreaaazo/Dev/monad /tmp/claude-1000/s/321747731697/scratchpad/mutation/repo
git -C /home/andreaaazo/Dev/monad diff -- monados/installer | git -C /tmp/claude-1000/s/321747731697/scratchpad/mutation/repo apply
After this, install.go in the clone was byte-identical to the pristine file.

2. Apply the mutant:
cp /tmp/claude-1000/s/321747731697/scratchpad/mutation/install.go.pristine /tmp/claude-1000/s/321747731697/scratchpad/mutation/repo/monados/installer/program/internal/installation/install.go
python3 -I /tmp/claude-1000/s/321747731697/scratchpad/mutation/tools/mutate.py M5 /tmp/claude-1000/s/321747731697/scratchpad/mutation/repo/monados/installer/program/internal/installation/install.go
(M6 the same way.)

3. The briefed command could not run. `task --dir /tmp/claude-1000/s/321747731697/scratchpad/mutation/repo test:unit` failed at once (exit 201) in its first part, monad-yamlfmt:test:
mise ERROR Config files in /tmp/claude-1000/s/321747731697/scratchpad/mutation/repo/mise.toml are not trusted.
Trust them with `mise trust`.
test: error: Go is not pinned or not installed for: .../repo/tools/monad-yamlfmt
task: Failed to run task "monad-yamlfmt:test": exit status 69
- I did not run `mise trust`, which writes the user's mise state, and I did not set MISE_TRUSTED_CONFIG_PATHS, which gets around a security check.
- I also tried `task --dir .../repo monados:test:unit`. Task refused it: `task: Task "monados:test:unit" is internal`.

4. What I ran instead: the one command that monados:test:unit runs, called directly.
/tmp/claude-1000/s/321747731697/scratchpad/mutation/repo/monados/scripts/test/unit
- This covers the benchmark history tests, the `git+file:` build of #installer with its Go checkPhase, and nix-unit.
- The monad-yamlfmt unit tests did not run on either survivor. That is a separate Go module in tools/, which the mutated file is not part of.
- The script was run under `timeout 240`. It never came close: 32 s and 33 s.

At the end, the scratch copy of install.go was restored and matches the pristine file.
```

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| M5 | Rejected: the job ISO of monadOS sees it | `test:iso` expects `root 600` from `stat --format '%U %a' /var/log/installer.log` (`installer/vm-test/steps.py:56`, `:180`). No check before the merge sees it: the `//nolint:gosec` of that `os.WriteFile`, there for G703, also hides G306 (removed in a scratch copy, golangci-lint 2.16.0 reports `install.go:231:9: G306`). A line of an untouched function, outside what was agreed: an open point of `claude_docs/code/installer.md` | none: rejected |
| M6 | Rejected: the job Checks sees it | errcheck reports `install.go:221:11: Error return value of os.ReadFile is not checked` with golangci-lint 2.15.0 and 2.16.0, rerun by the author | none: rejected |

### Rebuttal

None sent: a mutation trial gives no gravity, and its survivors go back to no critic.

## Sources

- The working tree at `5f34b26` with the changes above; `git diff`, 2026-12-18.
- `claude_docs/reports/incidents/2026-12-18-ci-red-on-pr-79.md`, its sources, and
  `flake.lock` unchanged since it was read: impermanence `fa627f4c8b8e`, nixpkgs
  `23bf3288d87f`, systemd 262.2 (tag `205d6abd8bed`).
- `claude_docs/principles.md`, `.claude/skills/revisiona/checklist.md`, "Design
  Characteristics" of `README.md`, `claude_docs/overview.md`,
  `claude_docs/code/installer.md`, `claude_docs/code/tests.md`,
  `claude_docs/topics/release.md`, `claude_docs/critique.md`; ADRs 0001 and 0002, the
  only ones in force, neither about these paths.
- `installer/vm-test/steps.py:49-56,174-180`.
- Tools: Task (the root `Taskfile.yml`), Go 1.27.4 by mise, golangci-lint 2.15.0 by
  mise and 2.16.0 from its release with its sha256 checked, Nix 2.34.3, `gh` 2.107.0.
