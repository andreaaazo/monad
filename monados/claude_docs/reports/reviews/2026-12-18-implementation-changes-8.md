<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of changes-8, 2026-12-18

- Skill: /implementa
- Commit: `e0fc8a1c`, with the changes not yet committed of the reviews before. Not part
  of this change, from other sessions: `modules/home/tests.nix`,
  `claude_docs/code/tests.md`, `code/modules.md`, `code/modules/home.md` and
  `code/modules/power.md`; ADRs 0010 and 0012 to 0015 with their lines of the register;
  the designs of the home and of the TLP profiles.

## Agreed

- The report: `claude_docs/reports/reviews/2026-12-18-changes-8.md`, findings 1, 2 and
  3, with the fixes it chose and the answer of the user on step 5. One review, so one run.
- Level: full. `installer/` is a critical part (`claude_docs/overview.md`), and the level
  is never lower than the one of the report it implements. `/revisiona` attacks the diff
  next.

## Points

Every point is a two-way door: docs, and tests that run before a release. A revert gives
back what was there before.

1. Done, finding 1, with "Toglilo", the answer of the user.
   - `../README.md`: step 5 is gone, and "Delete this note" is step 5 again. The file is
     as it is at `e0fc8a1`, so it leaves the change.
   - `claude_docs/code/modules/persistence.md`: the bullet on #334 is gone. A new one,
     beside the one on the flags of a bind, says that systemd creates the missing source
     of a bind, with its source and what was not seen.
   - `claude_docs/code/installer.md`: the open point of the first boot is gone.
   - ADR 0011: the third risk gives systemd as its mitigation and `mount.c` as its proof;
     "Revisit when" knows no event, and says why the update of impermanence is none;
     "Critique" names this report, then `PENDING` for the next review.
2. Done, finding 2. `installer/vm-test/steps.py`: `"bound": "test /var/log -ef
   /persist/var/log && echo bound"`. `installer.md`, "The test of the ISO", says why
   `-ef`.
   - Only CI runs it: `test:iso`, in the job ISO of monadOS, after the merge. Its red: the
     wait for `bound=[bound]` on the console ends with no match.
   - Its shell command was tried in folders, with bash 5.3p20, the one of `vader`: true on
     the same folder, false on two different, missing or closed ones. The old command
     printed `bound` on the last two (the table of the trial below).
3. Done, finding 3. `installation_test.go`: `TestInstallLeavesThePasswordAndTheRepository`
   expects 0o400 for the password and 0o700 for its folder, as literals, through `modeOf`.
   Seen red on each wrong mode in a scratch copy (M1 to M4), and green with the right
   ones.

## Mutation trial

By a general-purpose subagent, in a scratch copy: 6 mutants of `writePassword` and its
constants in `install.go`, 6 killed, none survived. With the test as it was before this
change, M1, M2 and M4 survive, rerun in a scratch copy; M3 was already caught.

| # | Mutant | Result |
| --- | --- | --- |
| M1 | line 23, `privateFile` 0o600 | killed: `TestInstallLeavesThePasswordAndTheRepository`, `:195` |
| M2 | line 24, `privateFolder` 0o755 | killed: the same, `:198` |
| M3 | line 272, the password written with `logFile` | killed: the same, `:195` |
| M4 | line 268, the folder made with `publicFolder` | killed: the same, `:198` |
| M5 | line 272, an empty password | killed: the same, `:192` |
| M6 | lines 268-270, no `MkdirAll` | killed: the same, `:187`, and two others |

## Surface

None. The code that runs on the ISO and on a machine is the one the review read.

## Rollout

- Nothing reaches a machine: no line of `install.go`, `plan.nix` or of a module changed.
- After the merge, the owner checks the job ISO of monadOS on the merge commit, with its
  checks `log` and `bound`.
- The signal to roll back: that job red at `bound`.

## Checks

- The fast checks, `task --dir .. check`: exit 0, on the final tree.
- The unit tests, `task --dir .. test:unit`: exit 0, the Go tests of the
  installer built and `ok` inside Nix, nix-unit "99/99 successful", three of them from
  another session.
- What only CI can show: `test:iso` after the merge, with `log` and `bound`; the Checks of
  #79 after its rebase.

## Verified

- On 2026-12-18: `mount_enter_mounting` of systemd 262.2 creates the source of a bind
  (`src/core/mount.c:1237-1239`, 0755 at `:192`), and the initrd of `vader` runs that
  version; a bind with a missing source, asked to systemd 259 of this machine, made it.
- Not verified: the creation of the two folders in a boot at 262.2; `-ef` across a real
  bind, which `test:iso` shows.

## Way back

Revert the commit: the docs, the check and the test go back to their text before. Nothing
on a machine changes.

## Independent critique

- Level: full, because `installer/` is a critical part (`claude_docs/overview.md`). At
  the full level the critics of `/revisiona` attack the diff: no critic ran here.
- Critic: none in this run. The mutation trial: one general-purpose subagent, at its
  usual effort, since it is no critic.
- Count M: 6 mutants: 0 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 63382 tokens, 1 minute.

### Brief

````text
You run a mutation trial on an uncommitted change of the repository at /home/andreaaazo/Dev/monad (the monorepo; the project is its folder `monados/`). Read first, only the lines you need: `/home/andreaaazo/Dev/monad/monados/CLAUDE.md`, the section "Subagents" of `/home/andreaaazo/Dev/monad/monados/claude_docs/critique.md`, and "Unit tests" of `/home/andreaaazo/Dev/monad/monados/claude_docs/code/tests.md`.

The change (see it with `git -C /home/andreaaazo/Dev/monad diff -- monados/installer`):
- `monados/installer/program/internal/installation/installation_test.go`: `TestInstallLeavesThePasswordAndTheRepository` now expects the mode of the password file and of its folder as literals, through the helper `modeOf`. The code under test is `writePassword` in `install.go`, with its constants `privateFile` and `privateFolder`.
- `monados/installer/vm-test/steps.py`: the check `bound` is now `test /var/log -ef /persist/var/log && echo bound`; the test expects the text `bound=[bound]`. Only a virtual machine in CI runs it.

Your task: make four to six small faults, one at a time (a value changed, a constant swapped, an element left out), in `writePassword` of `install.go` and its two constants. Run the Go suite on each, and report for each mutant the test that failed, or "survived". Never mutate a test file. Then, for the check `bound`, run its shell command as `echo "bound=[$(...)]"` with bash, in folders you make: the same folder by two paths (a symbolic link is enough), two different folders, one missing folder, two missing folders, and two folders inside a folder with mode 0 of your own; report what each prints, for the new command and for the old one, `test "$(stat --format %d:%i A)" = "$(stat --format %d:%i B)" && echo bound`.

Rules, by words:
- Work only in `/home/andreaaazo/.claude/jobs/1ae96567/tmp/mutation/`. Never write anything in `/home/andreaaazo/Dev/monad`. No git worktree. No WebFetch. No long test (nothing of `task test`, `task bench`, no virtual machine).
- Setup: `mkdir -p /home/andreaaazo/.claude/jobs/1ae96567/tmp/mutation && cp -r /home/andreaaazo/Dev/monad/monados/installer/program /home/andreaaazo/.claude/jobs/1ae96567/tmp/mutation/program`. Then in that copy: `umask 022 && PATH=/home/andreaaazo/.local/share/mise/installs/go/1.27.4/bin:$PATH GOTOOLCHAIN=local GOCACHE=/home/andreaaazo/.claude/jobs/1ae96567/tmp/mutation/gocache go test -count=1 ./...`. Run it once with no mutant first: it must pass, or stop and report that. Restore the file between mutants, and check it with `cmp` against the original.
- No mutant may make the tests write outside their temporary folder: never remove `todo.paths.Target` from a path.

Report, as plain text: for each mutant, its file and line, the exact edit (before and after), the command you ran, and the result: the name of the test that failed with its message, or "survived". Then the baseline result, and the table of the shell check. Give the commands so anyone can rerun them. Do not judge whether a survivor matters; only report.
````

### Reply

````text
MUTATION TRIAL: six mutants, all six killed, none survived. The baseline passes before and after.

BASELINE
Run in the copy `/home/andreaaazo/.claude/jobs/1ae96567/tmp/mutation/program`:
  umask 022 && PATH=/home/andreaaazo/.local/share/mise/installs/go/1.27.4/bin:$PATH GOTOOLCHAIN=local GOCACHE=/home/andreaaazo/.claude/jobs/1ae96567/tmp/mutation/gocache go test -count=1 ./...
With no mutant: exit 0. The six packages with tests are "ok" (cmd/installer, internal/command, internal/installation, internal/interview, internal/machine, internal/terminal); internal/schema has "no test files". The result was the same after the last mutant. Go is go1.27.4 linux/amd64, run as uid 1000.

MUTANTS
All are in `internal/installation/install.go` of the copy. The line numbers are those of the repository file. Each mutant was made with `sed -i '<edit>' internal/installation/install.go`, then the baseline command was run. Between mutants the original was copied back and checked with `cmp`. In every case only the package internal/installation failed, with exit 1.

M1, line 23, `sed '23s/0o400/0o600/'`
  before: privateFile     = 0o400
  after:  privateFile     = 0o600
  failed: TestInstallLeavesThePasswordAndTheRepository
  "installation_test.go:195: the password has mode -rw-------"

M2, line 24, `sed '24s/0o700/0o755/'`
  before: privateFolder   = 0o700
  after:  privateFolder   = 0o755
  failed: TestInstallLeavesThePasswordAndTheRepository
  "installation_test.go:198: the folder of the password has mode -rwxr-xr-x"

M3, line 272, `sed '272s/privateFile/logFile/'`
  before: return os.WriteFile(file, todo.password, privateFile)
  after:  return os.WriteFile(file, todo.password, logFile)
  failed: TestInstallLeavesThePasswordAndTheRepository
  "installation_test.go:195: the password has mode -rw-------"

M4, line 268, `sed '268s/privateFolder/publicFolder/'` (publicFolder = 0o755, prepare.go:29)
  before: os.MkdirAll(filepath.Dir(file), privateFolder)
  after:  os.MkdirAll(filepath.Dir(file), publicFolder)
  failed: TestInstallLeavesThePasswordAndTheRepository
  "installation_test.go:198: the folder of the password has mode -rwxr-xr-x"

M5, line 272, `sed '272s/todo.password/nil/'`
  before: return os.WriteFile(file, todo.password, privateFile)
  after:  return os.WriteFile(file, nil, privateFile)
  failed: TestInstallLeavesThePasswordAndTheRepository
  "installation_test.go:192: the password is """

M6, lines 268-270, `sed '268,270d'`
  before: the whole `if folderErr := os.MkdirAll(...); folderErr != nil { return folderErr }` block
  after:  nothing
  failed, three tests, each with "write the password: open <temporary folder>/mnt/persist/passwords/alice: no such file or directory":
  - TestInstallCreatesNoFolderForTheLog (installation_test.go:235, "Install() did not stop at the log: ...")
  - TestInstallErasesTheDisksOnlyAfterEverythingIsBuilt (installation_test.go:118)
  - TestInstallLeavesThePasswordAndTheRepository (installation_test.go:187)

To rerun all six and the final baseline: `bash /home/andreaaazo/.claude/jobs/1ae96567/tmp/mutation/mutants.sh`

Two facts about the conditions:
- All runs used umask 022, as briefed. I did not try another umask.
- The test helper `write` (installation_test.go, line 400) also uses `privateFolder`, so M2 changes the folders the helper makes too. The assertion that failed is on the folder of the password.

SHELL CHECK `bound`
To rerun: `bash /home/andreaaazo/.claude/jobs/1ae96567/tmp/mutation/bound.sh`
Each command ran as `bash -c 'echo "bound=[$(...)]"'`, with A and B replaced by folders under `/home/andreaaazo/.claude/jobs/1ae96567/tmp/mutation/shell/`:
  new: test A -ef B && echo bound
  old: test "$(stat --format %d:%i A)" = "$(stat --format %d:%i B)" && echo bound

Case (A, B)                                        | new           | old
same folder by two paths (one, link)               | bound=[bound] | bound=[]
same, link with a final slash (one, link/)         | bound=[bound] | bound=[bound]
two different folders (one, two)                   | bound=[]      | bound=[]
one missing folder (one, gone)                     | bound=[]      | bound=[]
two missing folders (gone, lost)                   | bound=[]      | bound=[bound]
two folders in a mode 0 folder (closed/a, closed/b)| bound=[]      | bound=[bound]

- The old command prints `bound=[]` on the plain symbolic link because `stat` without `--dereference` reads the link itself. I added the row with the final slash so that both paths resolve to the folder.
- On missing or closed folders the old command also writes "stat: cannot statx '...': No such file or directory" or "Permission denied" to stderr, once per folder it cannot read. The new command writes nothing to stderr.
- I ran the table with bash 5.3.9 and two versions of `stat`: the machine's default (uutils coreutils 0.10.0) and GNU coreutils 9.7 (`/usr/bin/gnustat`, put first in PATH as `stat`). The results were identical.
- Not tried: a real bind mount, which is the case in the virtual machine, and running as root, where a mode 0 folder does not block access.

STATE
I wrote nothing in /home/andreaaazo/Dev/monad. At the end `diff -r` between the repository's `installer/program` and the copy shows no difference. No long test or virtual machine was run. The scratch files, including both scripts, are still in `/home/andreaaazo/.claude/jobs/1ae96567/tmp/mutation/`.
````

### Verdicts

No survivor, so no verdict is owed. The trial ran on the final code: `diff -r` of the
program and its copy finds nothing.

### Rebuttal

None sent.

## Sources

- `claude_docs/reports/reviews/2026-12-18-changes-8.md` and its sources; ADR 0011.
- `installer/program/internal/installation/install.go:17-26,264-273` and
  `installation_test.go`; `installer/vm-test/steps.py`.
- systemd `v262.2`, `src/core/mount.c`, by `gh api`, as read in `2026-12-18-changes-8.md`.
- Tools: Task (the root `Taskfile.yml`), Go 1.27.4 by mise, golangci-lint 2.15.0 by
  mise ("0 issues."), bash 5.3p20 of the pinned nixpkgs, nix-unit 2.35.1, Nix 2.34.3.
