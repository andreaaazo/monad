<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of landing lanes, 2026-12-16

- `HEAD` read: `e81ae006236b85866d7be0521a4bfe57c9af0b15`, branch `lane/skills`, in the
  worktree `.claude/worktrees/skills` of the root, with the uncommitted changes of that
  lane.
- The request: how the work of the lanes reaches the user, from the idea of the user of
  2026-12-16, a hypothesis to validate. Started by `/lead-coordina`.

Terms, defined once:

- *MAIN*: the main checkout of the user, `/home/andreaaazo/Dev/monad`, where `claude`
  opens the coordinator.
- *Lane*: one change, a branch `lane/<lane>` and a worktree under the root
  `.claude/worktrees/`, as "Lanes" of `claude_docs/skills.md` says.
- *Landing*: moving the finished work of one lane into the batch.
- *Batch*: the work landed since the user last shipped; one pull request.
- *`landed`*: a local branch, never pushed, that holds the batch as one commit per
  landing, on top of a commit of `main`.
- *Arrival*: the changes of the landings not yet in MAIN, written there as uncommitted
  changes. *`arrived`*: a local branch, never pushed, at the last commit of `landed`
  that arrived in MAIN.
- *Closing lane*: a lane that must ship in a batch of its own: one at the full level of
  `claude_docs/critique.md`, or one that changes the files of the coordinator.
- *Mechanical conflict*: one a rule resolves without judging intent (two rows appended
  to the register; an ADR number taken; a generated file). *Content conflict*: two lanes
  changed the same lines with different intent. *Semantic conflict*: no conflict in the
  text, but a lane built on a base that has changed since.
- *Fast-forward*: a branch moved to a commit that has its old tip as an ancestor, so
  nothing is rewritten.

## 1. Summary

- Each finished lane lands: its last session, `/consegna`, makes one local unsigned
  commit on the lane's branch, rebases it onto `landed`, resolves the mechanical
  conflicts there, checks the very tree that will ship, moves `landed` by a fast-forward
  only, then brings MAIN from `arrived` to `landed` with `git apply`, which writes
  uncommitted changes or nothing at all. The user sees the whole batch in MAIN, commits it
  signed when they choose, and opens one pull request for it.
- It lives in the rules and the skills, not in a layer of NixOS: `monados/CLAUDE.md`
  (who commits), `/consegna` (it lands), `/lead-coordina` (it dispatches the landing and
  reports the batch), `/implementa` (it refreshes a lane on a changed base),
  `claude_docs/skills.md` ("Lanes"), `claude_docs/README.md` ("The register"), the
  checklist of `/revisiona` ("One change, one increment"), and two new checks in
  `claude_docs/checks`. The batch the user decided, e81ae00 with the lanes `ci` and
  `skills`, ships first, by increment 0, with no rule changed.
- Level: normal, by "The level of a run" of `claude_docs/critique.md`: a change of
  skills, of the coordinator and of `claude_docs/checks`, whose failure is silent; no
  one-way door (section 7); nothing a machine, the ISO or a job of CI runs. The critic
  asked for full and withdrew it after the rebuttal (section 15).

## 2. Goals

The problem, in the words of the user: "when a lane finishes, its files arrive in my
main checkout as unstaged changes; I see them there, the final result of all the lanes,
then I commit and push when I want, with one pull request when it is needed, not one
pull request per lane; I can authorize the git commands this needs."

| # | Goal | How to tell it is met |
| --- | --- | --- |
| G1 | The files of a finished lane arrive in MAIN as uncommitted changes, with no command of the user | after a landing, `git -C MAIN status --short` lists the files of `git diff --name-only <old arrived> landed`, which the landing's reply names; trials T5, T12, T13 |
| G2 | MAIN shows the final result of every landed lane, and nothing else but the user's own edits | the user's own edits, and only them, through a temporary index: `idx=$(mktemp -u); GIT_INDEX_FILE=$idx git add --all && GIT_INDEX_FILE=$idx git diff --cached --stat arrived; rm -f "$idx"`; empty on a MAIN the user did not touch (T13, T12) |
| G3 | The user commits and pushes when they choose, one pull request for a batch | the ship block of the last landing: one signed commit, one push, one `gh pr create`; the pull request green on `Gate` and `GitGuardian` |
| G4 | Conflicts between lanes, generated files and ADR numbers are resolved by someone who can write and owns the change, and checked before they reach MAIN | each landing runs `task verify`, `claude_docs/checks` and `git diff --check` on its commit, on the integrated tree; a content conflict stops it; trials T1, T7 |
| G5 | Nothing is lost: no landing overwrites an edit of the user or the work of a lane, MAIN never holds a later landing without an earlier one, and each landing can be undone | the arrival refuses as a whole on an overlapping edit (T4b, T5); a refused arrival holds every later one (T13); a failed landing leaves the lane as it found it; the last landing is undone by three commands |
| G6 | The bar holds: each lane keeps its review and critique; the pull request says what every lane changed and risks; no session uses the user's signing key | `/consegna` keeps its gates; the PR body is rebuilt whole from each landed lane's reports; every commit made by a session has no `gpgsig` (T14) |

Questions to the user: none asked. The run was started by the coordinator, and no
choice blocks the design: the three that change it are in "To decide", each with its
recommendation, for the coordinator to ask.

## 3. Non-goals

- The durable queue and the signal of the end of a turn: out of scope by the request,
  the next design of this lane. This design needs only that the coordinator learns that a
  lane ended, as it does today.
- Merging on GitHub by a session: the user merges, as today.
- A tool or a script of the repo for landing: native git commands in the skills are
  enough (principles 8 and 10); a script would be code with no test level of its own.
- New lanes opened from `landed`, so that a lane sees the batch before it merges: a
  lane keeps opening from `main`, as today, and a dependent lane waits for the merge, as
  the user decided for `claude-docs` and `self-improve`. Opening from `landed` would
  change the open command of the coordinator, the allowlist and the gate's reading of a
  lane, for minutes of waiting; it is the alternative if the waits grow.
- Signing the commits of a lane: they never leave the PC (C3, section 8).
- The other machines of the user: the lanes run on the PC only.

## 4. Choices

Drivers, with the weights used in every matrix below:

| # | Driver | Weight | From |
| --- | --- | --- | --- |
| D1 | Nothing lost, reversible: no write over work that is not in a commit, every step undone | 30 | principles 17 and 11 |
| D2 | The time of the user: no command per lane, no conflict for the user to resolve | 25 | principle 14, the requirement of the user |
| D3 | Conflicts resolved where a session can write, by the owner of the later change, and checked on the tree that ships | 20 | principles 4 and 11 |
| D4 | Essential and native: git as it is, no new tool, file or setting | 15 | principles 10 and 8 |
| D5 | Consistent with the lanes, the coordinator and the decisions of the user | 10 | principle 13, the precedence |

Constraints of the user, not drivers: e81ae00 and the lanes ship as one pull request
(2026-12-16); the coordinator edits nothing (ADR 0103, Q5); `.claude/settings.json`
holds one key (ADR 0103, Q4); a change to the coordinator ships through its lane, its
review and its test before the user opens `claude` on it (ADR 0103, Q10); the user
commits, signed, with a single header line (`monados/CLAUDE.md`); GitHub `main` takes
squash merges only, with `Gate` and `GitGuardian` required and the branch up to date
(`.github/settings.json`).

### Facts and trials the choices rest on

Facts, verified on 2026-12-16:

- F1. MAIN is on `chore/claude-docs-and-skills` at e81ae00, clean (`git status --short
  --branch`); local `main` is e81ae00 too, "ahead 1" of the fetched `origin/main`,
  1991644. GitHub `main` is `f417d66`, six commits past 1991644, which change eight
  files (benchmark pages and results, `monados/flake.lock`, `tools/checks/flake.lock`)
  (`gh api repos/andreaaazo/monad/compare/1991644...main`); none of them is among the
  239 files of e81ae00 and of the lanes `ci` and `skills` (`comm -12` of the two lists).
  e81ae00 is unknown to GitHub (the same compare from e81ae00 answers 404).
- F2. e81ae00 carries an SSH signature (`git cat-file -p e81ae00` shows `gpgsig`); the
  PC cannot verify it, since `gpg.ssh.allowedSignersFile` is not set.
- F3. `.github/settings.json`: the ruleset `all-branches` requires signatures on every
  branch (`~ALL`); `main-branch` allows the merge method `squash` only, linear history,
  and `strict_required_status_checks_policy: true` with `Gate` and `GitGuardian Security
  Checks`; `allow_update_branch: false`, so a branch is brought up to date on the PC.
- F4. git is the system git of the PC, 2.53.0 at `/usr/bin/git`, pinned by no
  `mise.toml`; `commit.gpgsign` is `true` and `gpg.format` is `ssh` in the git config of
  the user. Every git fact below is read in its man pages (`git help -m`), which are of
  the version installed.
- F5. Claude Code 2.1.349. A background session started inside a linked worktree is not
  moved, nor is a write outside its working directory (`agent-view.md`, "How file edits
  are isolated"); the checks that block a write to the main checkout hold only for a
  session started with `--worktree` or moved by `EnterWorktree` (`worktrees.md`, "How
  Claude Code enforces isolation"). So a lane session can write into MAIN: the rule that
  it does not is held by words (`claude_docs/skills.md`, "Lanes").
- F6. `worktree.bgIsolation: "none"` lets background sessions "edit the working copy
  directly" (`settings-reference.md`, `worktree.bgIsolation`).
- F7. A pull request runs CI in about 2 minutes (`CONTRIBUTING.md`, "How the Commands
  Fit Together"); monadOS runs after every merge, about 45 minutes, and of the merges
  that come meanwhile only the last waits (`claude_docs/topics/release.md`).
- F8. Shared files: the lanes `ci` and `skills` both change `monados/CLAUDE.md`,
  `claude_docs/README.md`, `claude_docs/checks` and the register; `claude-docs` changes
  `claude_docs/README.md` too (`git status --porcelain` of each worktree, compared). The
  coordinator reported the same at about 20:15, and that `ci` split `topics/ci.md` into
  four parts that the approved design of `claude-docs` has not seen.
- F9. The lane `skills` changes the coordinator. Its report of implementation gives its
  test of the routes red, then green on one run of each case, "the full green run …
  is not done"; no `/revisiona` of it exists yet
  (`claude_docs/reports/reviews/2026-12-16-implementation-coordinator-did-the-work-of-its-skills.md`,
  "The test of the routes"). The latest review of e81ae00 says "Not ready", at the full
  level (the review of e81ae00 in the worktree `ci`, "Verdict").

Trials, reproduced in a scratch clone (`git clone --no-local` of MAIN at e81ae00, under
the job folder of this session), with each lane's worktree copied as one commit
`lane-<name>` at about 20:15, while `ci` was still under `/implementa` (`ci` 53 files,
+5178 −368; `skills` 28 files, +4089 −147; `claude-docs` 2; `self-improve` 1). T13 and
T14 ran in small repos of their own, T14 with a throwaway SSH key and the signing config
of F4:

| # | What | Result |
| --- | --- | --- |
| T1 | `git cherry-pick --no-commit` of `lane-skills`, then of `lane-ci`, on e81ae00 | one conflict, the register; `CLAUDE.md`, `claude_docs/README.md` and `claude_docs/checks` merged by themselves; `CLAUDE.md` integrated: 200 lines |
| T1b | `claude_docs/checks` with the conflict markers still in the register, staged; then `git diff --cached --check e81ae00` | `claude_docs/checks`: no output, exit 0; `git diff --check`: "leftover conflict marker" three times, exit 2. With the rows ordered by number: both exit 0 |
| T2 | the same with `merge=union` on the register | no conflict; rows in the order 0103, 0101, 0102, 0104; `claude_docs/checks` exit 0 |
| T3 | `git merge --squash` of `lane-skills`, then of `lane-ci` | the second aborts: "Please commit your changes or stash them before you merge" |
| T4 | `git apply --3way` of the two diffs | everything staged (35 `A`, 41 `M`), the register `UU` |
| T4b | plain `git apply` of the two diffs | the first lands unstaged (11 ` M`, 6 `??`); the second fails whole, "patch does not apply", and writes nothing |
| T5 | the integrated tree to a checkout at e81ae00 that holds an edit of the user in `CLAUDE.md` | `git restore --source=integrated --worktree -- :/`: the edit erased, exit 0. `git diff --binary HEAD integrated \| git apply`: the edit kept, exit 0. On a clean checkout, the second gives the same tree as `integrated` |
| T6 | `git switch --merge -C` of the uncommitted lane `claude-docs` onto the integrated commit | `claude_docs/README.md` in conflict: both `skills` and `claude-docs` rewrote "Finding a doc" and the coverage of `skills.md`; a content conflict |
| T7 | `git fetch . lane-skills:landed`, then `git fetch . lane-ci:landed` | the first fast-forwards; the second: "! [rejected] lane-ci -> landed (non-fast-forward)", exit 1 |
| T7b | `git rebase landed` of `lane-ci` | the register only in conflict |
| T9 | the integrated tree squashed onto 1991644, as GitHub would; then the lane `claude-docs`, based on e81ae00, rebased onto it | `git rebase newmain`: 36 files in conflict, since it replays e81ae00; `git rebase --onto newmain HEAD~1`: `claude_docs/README.md` only |
| T10 | `git diff --check 1991644 e81ae00`, and `e81ae00 integrated` | the first flags trailing whitespace in `claude_docs/evals/revisiona/seeded.patch`, the context lines of a patch; the second, none |
| T11 | two uncommitted lane worktrees: `git add --intent-to-add --all` in each, then `git -C <lane> diff --binary HEAD \| git apply` for `skills`, then `--3way` for `ci` | the second refused whole, "does not match index", on the four shared files; with the first arrival staged first, the register `UU`, resolved by number, both checks exit 0, the tree equal to `integrated`; `git reset` in a lane drops its intent-to-add entries |
| T12 | increment 0 as written: `git -C ci add --all`, `git -C skills add --intent-to-add --all`, `git -C skills diff --binary HEAD \| git -C ci apply --3way`, the register ordered, then `git -C ci diff --binary HEAD \| git -C MAIN apply` | the register `UU` in `ci` only; `git diff --cached --check HEAD` and `claude_docs/checks` exit 0; in MAIN, 42 ` M` and 15 `??`, unstaged, and the tree equal to `integrated` (through a temporary index). The close check `git -C ci diff --cached --quiet <squashed main> -- $(git -C ci diff --cached --name-only HEAD)`: exit 0; the same for `skills` alone: exit 1, since the shared files on `main` hold the rows of `ci` too. The batch check of the steady state, `git diff --quiet integrated <squashed main> -- $(git diff --name-only <squashed main>...integrated)`: exit 0, 239 files |
| T13 | a refused arrival, then a second landing; `arrived` moved by `git update-ref refs/heads/arrived <new> <old>` only on success | an edit of the user overlaps landing 1: refused, `arrived` unchanged; after landing 2, `arrived..landed` refused too, so MAIN does not get landing 2 alone; the edit moved, the same command brings both. `git diff --stat arrived` shows a new file of the batch as deleted and misses a file of the user; the temporary index of G2 shows exactly the user's edit and file |
| T14 | `git commit --no-gpg-sign`, then a plain `git rebase --onto landed HEAD~1`, with `commit.gpgsign true` and an SSH key | the commit unsigned, the rebased one signed (`gpgsig` 1); `git rebase --no-gpg-sign` keeps 0, and so does `git -c commit.gpgSign=false` on the commit, the rebase and `rebase --continue` after a conflict; the critic reproduced both |

What the man pages of git 2.53.0 say, each the text to find:

- `git-apply`: "For atomicity, git apply by default fails the whole patch and does not
  touch the working tree when some of the hunks do not apply"; `--3way` "implies the
  --index option".
- `git-cherry-pick`, `--no-commit`: "your index does not have to match the HEAD commit".
- `git-merge`: "generally, the index must match HEAD".
- `git-restore`: "In no-overlay mode, remove tracked files that do not appear in the
  <tree> … The default is no-overlay mode."
- `git-fetch`, `<refspec>`: "an optional plus +"; its example: "tmp will not be" updated
  when it does not fast-forward.
- `git-worktree`, `remove`: "Only clean worktrees (no untracked files and no
  modification in tracked files) can be removed. Unclean worktrees … can be removed with
  --force."
- `git-commit`: "--no-gpg-sign is useful to countermand both commit.gpgSign
  configuration variable, and earlier --gpg-sign"; `git-rebase` lists the same option.
- `git-diff`, `--check`: "Warn if changes introduce conflict markers or whitespace
  errors."
- `gitattributes`, `union`: "This tends to leave the added lines in the resulting file in
  random order and the user should verify the result."
- `git-rebase`: "TRANSPLANTING A TOPIC BRANCH WITH --ONTO"; `git-range-diff`: "Compare two
  commit ranges (e.g. two versions of a branch)"; `git-update-ref`: "Given three
  arguments, stores the <new-oid> in the <ref> … after verifying that the current value
  of the <ref> matches <old-oid>."

No NixOS option bears on this subject: nothing here is evaluated or built, so the
pinned nixpkgs has nothing to declare, and the change has no place in `core/`, a slice,
a role or the data of a host. The program underneath is git, with the settings of
GitHub and of Claude Code above.

### The landing, as designed

Run by `/consegna` in the lane, once the lane's work may ship. Every command that can
make a commit runs as `git -c commit.gpgSign=false` (binding: T14 and section 8). Each
step that fails stops the landing loud, and leaves the lane as it found it.

1. The gates of today: the review, the level, "To decide" (`.claude/skills/consegna/SKILL.md`).
2. Preconditions: MAIN holds no commit of its own (`git -C MAIN merge-base
   --is-ancestor HEAD main`), so no batch is shipping; `landed` and `arrived` exist, or
   are created at `main`; the batch holds no closing lane (`git log main..landed`, read
   with the level of each landed lane from its report); a closing lane lands only into
   an empty batch.
3. Read each untracked file, then `git add --all` and a commit with one header line;
   note its hash, P.
4. `git rebase --onto landed HEAD~1`. A mechanical conflict is resolved by the rules of
   C4, then `GIT_EDITOR=true git -c commit.gpgSign=false rebase --continue`, so no editor
   waits in a background session. A content conflict: `git rebase --abort`, `git reset
   HEAD~1`, and the reply names `/implementa`.
5. Regenerate the generated files of the change; when anything changed, `git add --all`
   and `commit --amend --no-edit`.
6. `task verify` from the root, `claude_docs/checks`, `git diff --check HEAD~1 HEAD`,
   and `git range-diff P~1..P landed..HEAD`, which shows what the resolution changed. On
   a failure: `git reset --hard P`, then `git reset HEAD~1`.
7. `git fetch . lane/<lane>:landed`: a fast-forward only; refused when another landing
   moved `landed`, and then back to step 4.
8. The arrival, but for a lane that changes the coordinator (To decide 2): with
   `old=$(git rev-parse arrived)` and `new=$(git rev-parse landed)`, run
   `git diff --binary "$old" "$new" | git -C MAIN apply`, then
   `git update-ref refs/heads/arrived "$new" "$old"`. Refused: `arrived` stays, the
   landing stays in `landed`, and every later arrival waits for it (T13).
9. The reply: what landed; each conflict and its resolution, with the range-diff; the
   checks; the files that arrived, or the arrival pending and the same command to run
   once the user's edit moved (or with `--3way`, to merge in MAIN); the batch
   (`git log --oneline main..landed`); the way back; and the ship file, rebuilt whole
   outside the repo: the header, the PR body from the reports of each landed lane, the
   ship block and the close block.

The ship block, run by the user in MAIN once `arrived` is `landed`: `git switch
--create <type/short-description>`, `git add --all`, `git commit` with the header
(signed by `commit.gpgsign`), `git fetch origin`, `git rebase origin/main`, `task
verify`, `git push --set-upstream origin HEAD`, `gh pr create --base main --body-file
<path>`. The close block, after the merge: `git switch main`, `git pull --ff-only`, the
check that the batch is on `main` (`git diff --quiet landed main -- $(git diff
--name-only main...landed)`, T12), `git branch --force landed main`, `git branch --force
arrived main`, `git worktree remove` of each landed lane, clean since its landing, and
`git branch --delete --force` of its branch and of the branch of the pull request; then
the coordinator removes the sessions with `claude rm`.

The way back of the last landing: `git diff --binary landed~1 landed | git -C MAIN apply
--reverse` when it arrived, then `git update-ref refs/heads/arrived landed~1 landed`, and
`git update-ref refs/heads/landed landed~1 <its hash>`. An earlier landing is taken back
by a new landing that reverts it, prepared by `/implementa`.

The refresh, by `/implementa` at its start, only when the lane holds uncommitted work and
`landed` holds a landing its base lacks (`git merge-base --is-ancestor landed HEAD`
false): `git add --all`, a commit, `git rebase --onto landed HEAD~1`, with any conflict
resolved by `/implementa` itself, then `git reset HEAD~1`, so the work is uncommitted
again on the new base; any failed command stops it. Then it verifies the facts of its
design again, and stops for `/progetta` when one changed.

### C1. Where the lanes are integrated before the user commits

- **Drivers**: D1, D2, D3, D4, D5, by the weights above.
- **Options**:

| Option | D1 lost, reversible | D2 time of the user | D3 conflicts, checks | D4 native | D5 consistent |
| --- | --- | --- | --- | --- | --- |
| Status quo: no integration; one pull request per lane, from its branch | each lane its own commit on `main` (F3) | a cycle per lane; each later pull request rebased and pushed again, since the branch must be up to date and GitHub has no update button (F3, F7) | each conflict met at the rebase of a later pull request, by the user or a lane | native | as today (`/consegna`) |
| A. Directly into MAIN: each lane's diff applied with a three-way merge, the user's idea taken literally | a failed landing mixes with the earlier ones; no record of which lane brought what (inferred from T4) | conflicts land in MAIN with markers, where a background session cannot write (F5), so the user resolves them (T1, T4) | the integrated tree exists only in MAIN, which a background session can read and not fix | native | no rule changes |
| B. A local branch `landed`: each lane rebased onto it and committed there, then MAIN brought up to it (chosen) | each landing a commit, undone alone; the lane kept as it was when a landing fails; the arrival refuses as a whole, and holds the later ones (T4b, T5, T7, T13) | nothing per lane when `/consegna` runs it; the user ships | the later lane resolves in its own worktree, where it writes, and checks the tree that ships (T7b) | native: two local branches, `rebase --onto`, `fetch .`, `apply`, `update-ref` | a lane session commits locally, which `monados/CLAUDE.md` forbids today (To decide 1) |
| C. Local `main` as the integration branch, a commit per lane on it | commits, so undone; but local `main` holds unreviewed commits, the state that made the gate read `origin/main` (`claude_docs/skills/coordinator.md`, "The gate") | as B | as B | native | new lanes see the batch; the work arrives as commits, not unstaged |
| D. An integration worktree where one integrator session merges every lane | each merge a commit | as B | the integrator owns neither side of a content conflict | one more worktree and session, against the cap of three (`claude_docs/skills.md`) | a new role |

- **Why it wins**: B wins D1, D2 and D3: each landing is a commit, the arrival refuses
  rather than overwrites and never splits the batch (T4b, T5, T13), the user runs nothing
  per lane, and the owner of the later change resolves in a worktree it can write, on
  the tree that ships. It loses on D5: lane sessions commit, locally and unsigned, which
  is To decide 1; increment 0 needs no such change.
- **Rejected**:
  - Status quo: loses D2, a cycle per lane and a rebase per later pull request (F3, F7).
    Would win if lanes rarely ran in parallel, or every lane were a closing lane.
  - A: loses D1 and D3: conflicts in MAIN, which only the user can fix (F5, T4), and no
    record per lane. Would win if the user wanted to resolve conflicts in their editor
    and no session ever to commit.
  - C: loses D5 and the wish of the user: the work arrives as commits, and local `main`
    holds unreviewed commits again. Would win if the user wanted new lanes to see the
    batch with no branch of its own.
  - D: loses D3 (an integrator that owns neither side) and D4 (a session against the
    cap). Would win if many lanes landed at once with conflicts spanning several.
- **Risks**:
  - A lane session uses the user's key, or a commit of a lane is pushed: every command
    that can make a commit runs with `-c commit.gpgSign=false`, since a plain rebase
    signs again (T14); GitHub refuses an unsigned commit on any branch (F3). Proof: T14;
    in the trial of increment 2, `git cat-file -p` of each landing commit holds no
    `gpgsig`.
  - Untracked scratch files of a session land with the lane: `/consegna` reads each
    untracked file before it commits, as it does today (`claude_docs/skills.md`, "What
    every skill holds"). Proof: the reply of each landing lists the files committed.
- **Confirmation**: the two checks of increment 1; the trial of increment 2, kept in its
  report.

### C2. How the work arrives in MAIN

- **Drivers**: D1 first, then D2, D4.
- **Options**:

| Option | D1 | D2 | D4 |
| --- | --- | --- | --- |
| Status quo: nothing arrives; the user checks out the branch of the pull request | nothing written | a branch per lane to look at | native |
| `git diff --binary arrived landed \| git -C MAIN apply`, then `git update-ref` of `arrived` with its old value (chosen) | unstaged; refuses as a whole on an overlapping edit; a refused arrival holds the later ones (T4b, T5, T13) | no conflict when MAIN holds only arrivals | native |
| The same with `landed~1..landed`, the commit of this landing only (the first draft) | a refused arrival is skipped by the next one, so MAIN holds a later lane without an earlier one, and the user could ship it so (T13; finding 3 of the critic) | as the chosen | native |
| `git apply --3way` or `git cherry-pick --no-commit` | stages everything, leaves markers in MAIN (T1, T4) | the user resolves | native |
| `git restore --source=landed --worktree -- :/` | erased an edit of the user, exit 0 (T5) | none | native |
| `git merge --squash` | refuses the second landing until a commit (T3) | a commit per landing | native |
| `git stash` | the stash stack is shared by every worktree, and one entry must never be dropped (`monados/CLAUDE.md`) | none | native |
| Copy the files | no deletion, no merge, overwrites | none | native |

- **Why it wins**: plain `git apply` is the only form that is atomic and keeps the
  user's edit (T5), and it writes the changes unstaged, new files untracked, as the user
  asked (T4b, T12). `arrived` makes the arrival a function of the batch, not of one
  landing: whatever has not arrived arrives whole, or nothing does (T13).
- **Rejected**: the commit of one landing loses D1 (T13); the three-way forms lose D1
  and D2 (markers in MAIN, everything staged); `restore` loses D1 (T5); `merge --squash`
  loses D2 (T3); `stash` loses D1 (a shared, mutable stack); a copy loses D1. Each of
  the last five would win only if MAIN never held an edit of the user, and the three-way
  forms if the user resolved conflicts in MAIN.
- **Risks**: the user edited a file the landing changes: the arrival writes nothing,
  exit 1, and the reply gives the same command for later, or `--3way` (T13). The user
  pulled `main` during a batch: the arrival still applies, since it carries deltas and
  the bot merges touch other files (F1); a delta that does overlap is refused whole.
  `git diff arrived` misleads on untracked files (T13), so the reply names the
  temporary index of G2.
- **Confirmation**: after each landing, the files of `git diff --name-only <old>
  <new>`, named in the reply, are those `git -C MAIN status --short` gained; the
  coordinator compares them (C3).

### C3. Who runs the landing and the arrival

- **Drivers**: D5 (the decisions of the user) first, then D2, D1.
- **Options**:

| Option | D5 | D2 | D1 |
| --- | --- | --- | --- |
| Status quo: the user runs the commands `/consegna` writes | as today | a block per lane, and every conflict by hand | the user sees each step |
| `/consegna` in the lane runs the landing and the arrival (chosen) | changes "never commit" of `monados/CLAUDE.md` for a local unsigned commit; a lane writes into MAIN by one `git apply`, which F5 does not stop | nothing per lane | a failed landing undone by the skill; the arrival atomic |
| `/consegna` runs the landing; the user runs the arrival when they want to see or ship the batch, one command (the critic's runner-up) | no lane writes into MAIN; changes "never commit" as the chosen | one command per look, not per lane | as the chosen, and MAIN changes only when the user asks |
| The coordinator runs them | breaks "edits nothing" (ADR 0103, Q5, the user decided); it moved local `main` with a command of its own in the incident (`claude_docs/reports/incidents/2026-12-16-coordinator-did-the-work-of-its-skills.md`) | nothing per lane | as the chosen |
| `worktree.bgIsolation: "none"`, so background sessions write in MAIN | a second key in `.claude/settings.json`, against Q4 of ADR 0103 (the user decided); every background session started in MAIN would write there (F6) | nothing per lane | conflicts resolved in MAIN by a session |
| A session the user opens in MAIN, in the foreground | as today | a terminal to watch per landing | as the chosen |

- **Why it wins**: the files arrive "when a lane finishes", as the user asked, at no
  cost of the user per lane (D2), and it breaks no decision once the user answers To
  decide 1, which the user offered ("I can authorize the git commands this needs").
- **Rejected**: the status quo loses D2; the runner-up loses D2 by one command per look
  and the user's "when a lane finishes", and would win if the user wanted no lane ever
  to write into MAIN: it is answer (b) of To decide 1; the coordinator and `bgIsolation`
  lose D5, each against a decision of the user, and would win only if the user lifted
  it; the foreground session loses D2, and would win if the user wanted to watch each
  landing.
- **Risks**: a lane writes into MAIN beyond its `git apply`: the coordinator compares
  `git status --short` of MAIN with the files the reply names, on each landing, as it
  compares on each event today. Proof: a case of increment 3's test, where a landing
  touches one more file and the coordinator tells the user. Two landings at once: the
  coordinator runs one at a time, and the fast-forward refuses a race anyway (T7).
- **Confirmation**: the allowlist of the coordinator holds no write command (its fixed
  table in `claude_docs/checks`, ADR 0103).

### C4. How conflicts are resolved, by whom, and who checks

- **Drivers**: D3 first, then D1, D4.
- **Options**:

| Option | D3 | D1 | D4 |
| --- | --- | --- | --- |
| Status quo: "one area, one lane", and "hold the later one" on a shared file (`/lead-coordina`, "Watching the lanes") | the shared files of every lane (F8) hold every lane but one | nothing lost, lanes wait | native |
| By kind, at landing (chosen): mechanical by `/consegna` by rule; content by `/implementa` of the later lane; semantic by `/implementa` when it refreshes, and `/progetta` when a fact of its design changed | each by the owner of the later change, where it writes; checked by `task verify`, `claude_docs/checks`, `git diff --check` on the landing commit, and `git range-diff` | a failed landing leaves the lane as it was | native |
| `merge=union` on the register | silent: rows out of order, and no check reads the order (T2) | no loss, a wrong order | a `.gitattributes` |
| `rerere`, which replays a recorded resolution | each conflict here is met once | none | a setting of the PC, outside the repo |
| The user resolves every conflict | the user owns neither side | as the chosen | native |

- **Why it wins**: each kind goes to the role that holds its bar: the rule-bound rows to
  the release engineer, the intent to the engineer who owns the later change, with its
  critic, a stale design back to its designer. "One area, one lane" stays; only the
  shared files of every lane stop holding the later lane.
- **Rejected**: the status quo loses D3, the shared files serialize every lane. Union
  loses D3 and principle 11 (T2); it would win if the register were not ordered.
  `rerere` loses D4 and buys nothing for conflicts met once; it would win if lanes landed
  again and again with the same conflict. The user loses D2 and D3.
- **The rules**, which `/consegna` applies during its rebase and the docs hold:
  - The register: keep every row of both sides, ordered by number (T1b).
  - An ADR number taken by a landed lane: the landing lane takes the next free one,
    renames its draft and the links to it, as "The register" of `claude_docs/README.md`
    says, with "merged" read as "landed".
  - A generated file: never merged by hand; regenerated by its task after the rebase,
    and its `:check` task in `task verify` proves it (principle 9).
  - `monados/CLAUDE.md` over 200 lines (integrated today: 200, T1), a lock, or the same
    lines changed apart (T6): a content conflict, for `/implementa`.
- **Risks**: a conflict marker resolved by `git add` with the marker left:
  `claude_docs/checks` passes it today (T1b); the new check of increment 1 fails on one
  in `claude_docs/` and `CLAUDE.md`, and `git diff --check` on the landing commit fails
  on one anywhere, run on that commit only, since `seeded.patch` holds legitimate
  trailing whitespace (T10). A renumbering that rewrites a "0103" that was not a link:
  `git range-diff` shows each line the resolution changed. Proof: the new check, seen red
  on the register of T1b and green after.
- **Confirmation**: the two checks of increment 1; the existing check of two ADRs with
  one number (ADR 0103, "Confirmation").

### C5. How many pull requests, and the closing lanes

- **Drivers**: D1 (a revert takes back one step), D2 (cycles of CI and commands), D5
  (the checklist, ADR 0103 Q10, the wish of the user).
- **Options**:

| Option | D1 | D2 | D5 |
| --- | --- | --- | --- |
| Status quo: one per increment, "One change, one increment" of the checklist | each lane reverted alone | a cycle per lane and a rebase per later pull request (F3, F7) | the checklist as it is |
| Every batch, whatever its lanes (the user's words taken literally) | a revert takes back the whole batch, a red release included (finding 2 of the review of e81ae00) | one cycle | the checklist changes; the coordinator's files reach MAIN before they ship, against Q10 |
| A batch by default; a closing lane lands only into an empty batch, and closes it until it ships (chosen) | the lanes that can stop `stable` or a machine, and the coordinator, revert alone | one cycle for the rest | the checklist changes for light and normal lanes only; Q10 kept when To decide 2 says so |
| A batch only of lanes of one type and scope | as the chosen | more cycles | one header fits |

- **Why it wins**: it keeps the revert where principle 17 needs it, the full level of
  `claude_docs/critique.md` (a one-way door, the release, a job of CI that writes or
  holds a key, what can stop a machine), and gives the user one cycle for the rest,
  where a fix forward is as cheap as a revert. monadOS costs the same either way, since
  it waits only for the last merge (F7). A batch is closed after a closing lane, so no
  lane can land after it and take its revert away (finding 8 of the critic).
- **Rejected**: the status quo loses D2; every batch loses D1 where it matters, and
  would win if no lane were ever a closing lane; one type per batch loses D2, and would
  win if the release notes grouped by commit type.
- **The coordinator's files**: a lane that changes them is a closing lane, and, by
  To decide 2, does not arrive in MAIN: the user ships it from its worktree, and its files
  reach MAIN with `git pull` after the merge. So Q10 of ADR 0103 holds, and the gate of
  the coordinator, which reads its files in MAIN, never closes in the middle of a batch
  (finding 7). The alternative, an arrival like any other, supersedes "before the user
  opens `claude` on it" of Q10, and closes the gate until the batch merges.
- **Risks**: a batch takes one header for lanes of several types: `/consegna` takes the
  type and scope of the lane with the largest blast radius, and the PR body lists each
  lane. Lanes wait while a closing batch waits for the user: the coordinator tells the
  user what waits. Proof: cases of the trial of increment 2 (a full-level landing into a
  non-empty batch held; a landing after a closing lane held).
- **Confirmation**: the checklist line "One change, one increment", rewritten to say what
  a batch may hold, read by `/revisiona`; the decision of the user on e81ae00 stands as
  its own (it ships the release and the coordinator with the rest).

### C6. ADR numbers

- **Drivers**: D3, D1, D4.
- **Options**:

| Option | D3 | D1 | D4 |
| --- | --- | --- | --- |
| Status quo: the number after the last line of `main` when the lane takes it; the later to merge renumbers (`claude_docs/README.md`, "The register") | a collision shows as a register conflict at the rebase (T7b) | renaming the draft only | a check exists |
| The same, with "landed" for "merged" (chosen) | the collision shows at the landing, where the later lane resolves it | as status quo | as status quo |
| The coordinator reserves numbers at dispatch | it told one lane and not the other on 2026-12-16 (the request) | a number reserved for a lane that never lands leaves a gap, and numbers are never reused | state in the coordinator |
| Drafts unnumbered until landing | every ADR renamed at landing, and the register cannot list a draft | more renames | breaks the check of the register |

- **Why it wins**: it moves the existing rule to the moment that now decides the order,
  with the conflict that reveals a collision and the check that fails on one.
- **Rejected**: reservation loses D3 (it failed once) and D1 (gaps); unnumbered drafts
  lose D4 (the check of the register). Reservation would win if the coordinator kept a
  ledger the hooks could check.
- **Risks**: as C4 (renumbering). **Confirmation**: the check of two ADRs with one
  number, and the new check of the order.

## 5. Conflicts

- Reversible against the time of the user (C5): the time wins for light and normal
  lanes, reversible wins for closing lanes.
- The user's literal idea (integrate in MAIN) against Rigorous and Verifiable (integrate
  where a session writes and checks): both kept, since the integration happens in
  `landed` and only a checked, conflict-free batch arrives in MAIN.
- Essential (no new branch, no new check) against Fail fast (two checks, `arrived`):
  fail fast wins, for two checks and two local branches.
- The wish to see every lane in MAIN against Q10 of ADR 0103 (the coordinator's files
  ship before the user opens `claude` on them): Q10 wins by default, To decide 2.
- Decided by the user against the checklist: e81ae00 and the lanes ship as one pull
  request, the release and the coordinator with them, against the six the review
  recommended. User's decision: it stands, and it is no defect of this design.

## 6. Pre-mortem

Six months on, the design was undone. The likeliest reasons, and what changed:

1. The user edited MAIN while lanes landed, an arrival was refused, later ones arrived,
   and the user shipped a batch without one of its lanes. Changed: `arrived` makes an
   arrival all of what has not arrived, or nothing (T13); the reply names a pending
   arrival and its command; the temporary index of G2 shows exactly the user's own
   edits; the close block checks that the batch is on `main` before it resets anything
   (T12).
2. A mechanical resolution went wrong silently (a register misordered, a marker left, a
   renumber that rewrote the wrong string) and shipped. Changed: increment 1 adds the two
   checks first; the landing runs `git diff --check` on its commit and shows
   `git range-diff` in its reply.
3. A batch grew, and a red release, or a coordinator that blocked its own commands,
   forced a revert of everything in it. Changed: closing lanes land alone and close the
   batch (C5), and a coordinator change does not arrive in MAIN before it merges (To
   decide 2).
4. Sessions signed with the user's key, silently, since a plain rebase signs again
   (T14). Changed: `-c commit.gpgSign=false` on every command that can make a commit,
   binding, and a proof of it in the trial of increment 2.

## 7. Doors and blast radius

| Choice | Door | Blast radius | What tells the owner |
| --- | --- | --- | --- |
| Local unsigned commits in a lane | two-way: a branch of the PC, in the reflog; never pushed, refused by GitHub (F3) | the lane | `git log` of the lane |
| The branches `landed` and `arrived` | two-way: local refs, moved only by a fast-forward or a compare-and-swap, reset after each merge | the batch | `git log --oneline main..landed`, `git rev-parse arrived` |
| The arrival into MAIN | two-way: atomic, undone by `git apply --reverse` of the same range; `restore` was rejected because it would make it one-way (T5) | MAIN | `git status` of MAIN |
| One pull request per batch | two-way, at the grain of the batch: one revert takes back the batch, and closing lanes ship alone | `main`, then `stable` at the next release | the PR body lists each lane |
| The close after a merge | two-way until the objects are pruned: it runs only once the batch is on `main` (T12), and `git worktree remove` refuses an unclean worktree (man page) | the lanes | `git worktree list` |

No one-way door. No host and no ISO: nothing evaluated or built changes, so no machine
can stop for any of this.

## 8. Surface

- On the machines: none. No NixOS module, `core/`, role or host changes.
- On the PC: a lane session may commit on its own branch and on `landed`, and write into
  MAIN through one `git apply` (To decide 1). Need: the request of the user. Threats: a
  lane that overwrites the user's work; a session that uses the user's signing key; a
  commit of a lane that is pushed. Answers: the arrival refuses as a whole and holds the
  later ones (T4b, T5, T13); every git command of a lane that can make a commit (`commit`,
  `commit --amend`, `rebase`, `rebase --continue`, `cherry-pick`), in `/consegna` and in
  the refresh of `/implementa`, runs as `git -c commit.gpgSign=false`, so no session uses
  the key (binding; T14 proves that without it a rebase signs); GitHub refuses unsigned
  commits on every branch (F3), which Settings compares every day
  (`claude_docs/topics/ci.md`); no session pushes. Test: T14, and the trial of increment
  2, where each landing commit holds no `gpgsig`. No key is used, no setting or hook is
  added; `/security-analizza` is not needed, since no machine is reached.

## 9. Host and slice

Nothing: the change lives in `monados/CLAUDE.md`, `claude_docs/` and `.claude/skills/`.
No host data and no slice; a host turns nothing on.

## 10. Tests

| Test | Level | Where | Confirms |
| --- | --- | --- | --- |
| `claude_docs/checks` fails on a conflict marker in `claude_docs/` or `CLAUDE.md` | check | PC, at each session start and after each write there | C4 |
| `claude_docs/checks` fails on a register whose numbers do not strictly increase (101 rows, none out of order today) | check | PC | C4, C6 |
| the allowlist allows the new read command and still denies every write (its fixed table) | check | PC | C3 |
| the trial of the landing, in a scratch clone with an SSH key and `commit.gpgsign true`: two lanes with no conflict; the register conflict; a content conflict that leaves the lane as it was; a failed check after the rebase that leaves it as it was; a race refused; a refused arrival that holds the next; an empty lane not refreshed; a closing lane held and closing; no `gpgsig` on any commit | trial, kept in the report of `/implementa` | PC, scratch | C1 to C5, G5, G6 |
| `claude_docs/evals/lead-coordina/`: a finished lane gets `/consegna`; a second waits while one lands; a landing that wrote more than its files is reported; a coordinator lane is not sent to arrive | behavioral test, paid by the user | PC | C3, C5, the coordinator |
| `task verify` and `claude_docs/checks` on the integrated tree, at each landing | check | PC | G4 |
| `Gate` and `GitGuardian` on the batch pull request | CI | GitHub | G3 |

Nothing longer runs: no VM, no ISO, no benchmark.

## 11. Plan

Each increment green and reverted alone. Increment 0 ships first, under today's rules,
since the gate of the coordinator routes only to `/consegna` and `/revisiona` until its
files are on `origin/main` (`claude_docs/skills/coordinator.md`, "The gate").

### Increment 0: the batch the user decided, with no rule changed

Integrated in the lane `ci`, where sessions can write their reports, then brought into
MAIN by one plain `git apply`. The commands below are the shape verified in T12;
`/consegna` writes them for the user, who runs them, as today's skill does.

- Preconditions, which `/consegna` checks: the `/implementa` of `ci` ended with its
  report; the lane `skills` has its review and its test of the routes, as Q10 of ADR 0103
  asks (F9: one run of each case green, no review yet); the latest review of the batch
  says "ready".
1. From the root of MAIN: `git -C .claude/worktrees/ci add --all`, so that `ci` is staged
   and `--3way` can run (T11); `git -C .claude/worktrees/skills add --intent-to-add
   --all`, so that its new files enter the diff; then `git -C .claude/worktrees/skills
   diff --binary HEAD | git -C .claude/worktrees/ci apply --3way`. The register
   conflicts: the user keeps every row of both sides, ordered 0101 to 0104, runs
   `git -C .claude/worktrees/ci add --all`, `git -C .claude/worktrees/ci diff --cached
   --check HEAD`, and `claude_docs/checks` in `.claude/worktrees/ci/monados` (T12).
2. `/revisiona` of the batch, in the lane `ci`, at the full level, since e81ae00 holds
   the release (the review of e81ae00, "Verdict"); then `/consegna` in the lane `ci`.
3. The arrival: from the root of MAIN, `git -C .claude/worktrees/ci diff --binary HEAD |
   git apply`, which writes the batch unstaged, new files untracked (T12).
4. Ship: `git add --all`, `git commit --amend` with the header of `/consegna`, which
   folds e81ae00 and the lanes into one commit signed by `commit.gpgsign`; `git fetch
   origin`, `git rebase origin/main` (no file in common, F1), `task verify`, then the
   push and `gh pr create` of the report of `/consegna`.
5. After the merge: `git fetch origin`, `git branch --force main origin/main` (local
   `main` held e81ae00, now in the squash), `git switch main`; the check that `ci` holds
   nothing `main` lacks, `git -C .claude/worktrees/ci diff --cached --quiet origin/main
   -- $(git -C .claude/worktrees/ci diff --cached --name-only HEAD)`, exit 0 (T12; it
   covers `skills`, whose work `ci` holds, while a check of `skills` alone fails on the
   shared files); then `git worktree remove --force` of `ci` and `skills`, since their
   work is uncommitted, and `git branch --delete --force` of `lane/ci`, `lane/skills`
   and `chore/claude-docs-and-skills`.

The coordinator files of `skills` reach MAIN at step 3, before the merge: that follows
from the decision of the user to ship them with e81ae00, and MAIN already runs the
coordinator of e81ae00, unmerged, with its gate closed. The lanes `claude-docs` and
`self-improve` stay as they are: they implement after this merge, as the user decided,
and refresh first (increment 2), where `claude-docs` meets the content conflict of T6.

### Increment 1: two checks in `claude_docs/checks`

- `claude_docs/checks`: fail on a line that starts with `<<<<<<< ` or `>>>>>>> ` in
  `claude_docs/` or `CLAUDE.md`; fail on a register whose numbers do not strictly
  increase. Its `--help`, and "Checks" of `claude_docs/README.md`.
- Tests: each seen red on the register of T1b and on the order of T2, green after.
- Docs: `claude_docs/README.md`, "Checks". No ADR: a check of a rule that exists.

### Increment 2: `/consegna` lands, and the rules

- `.claude/skills/consegna/SKILL.md`: in a lane, "The landing, as designed" above, steps
  1 to 9, with the ship and close blocks, the way back and the binding signing rule; in
  MAIN, for a change the user made by hand, the text of today.
- `.claude/skills/implementa/SKILL.md`: the refresh, as designed above, with its guard.
- `monados/CLAUDE.md`, within 200 lines, the line on commits: "Never push or open pull
  requests: the user does, and makes every commit that leaves the PC, signed. A lane
  commits only to land, on its own branch and `landed`, with `-c commit.gpgSign=false`. A
  commit message is a single header line, `type(scope): subject`, with no body and no
  trailers (no Co-Authored-By)."
- `claude_docs/skills.md`, "Lanes": the landing, `landed` and `arrived`, the refresh,
  the closing lanes, the close after a merge, and the shared files of every lane resolved
  at landing. `claude_docs/README.md`, "The register": "landed" for "merged". The
  checklist of `/revisiona`, "One change, one increment": what a batch may hold (To
  decide 3).
- ADR: who commits in a lane and how the work reaches the user, decided by the user,
  superseding the parts of ADR 0103 it changes (Q5: a lane keeps to its worktree, save
  its arrival; Q10 only if To decide 2 says so).
- Tests: the trial of the landing (section 10), in the report of `/implementa`.

### Increment 3: the coordinator at the end of a lane

- `.claude/skills/lead-coordina/SKILL.md`, "A result": when a lane's work may ship,
  dispatch `/consegna` in it; one landing at a time; after it, compare `git status
  --short` of MAIN with the files its reply names, and tell the user in a few lines: the
  lane landed, its files arrived or wait, the lanes of the batch, the path of the ship
  file; a landing that stopped, with its reason and the skill dispatched. On "ship", the
  path of the ship file. After the merge, `claude rm` of the sessions of the landed
  lanes. "Watching the lanes": two lanes on a shared file of every lane run, and the
  later landing resolves; a closing lane waits for an empty batch.
- Its commands: `git log --oneline main..landed`; `.claude/hooks/lead-allowlist` and its
  fixed table.
- `claude_docs/skills/coordinator.md`.
- Tests: the fixed table of the allowlist; the cases of `claude_docs/evals/lead-coordina/`
  in section 10, red then green, paid by the user (ADR 0103). This increment is a closing
  lane itself: it ships alone, from its worktree.

## 12. Rollout

No increment reaches a machine: nothing to `switch` or `boot`, nothing restarted,
nothing to check on a machine after an update. On the PC, after increment 2 merges, the
first real landing is its test. The signal to go back: a landing that wrote anything but
its own files into MAIN, left a lane changed after a stop, or made a commit with a
`gpgsig`; then revert the increment, and land by increment 0's commands until it is
fixed.

## 13. To decide

1. May `/consegna`, in a lane, commit the lane's work locally with
   `-c commit.gpgSign=false`, rebase it, move `landed` by a fast-forward, and apply the
   batch to MAIN, and may `/implementa` commit to refresh a lane? It changes "never
   commit" in `monados/CLAUDE.md` for commits that cannot leave the PC. (a) Yes, all of
   it, recommended: the files arrive when a lane finishes; (b) yes but the arrival, which
   the user runs when they want to see or ship the batch, so no lane writes into MAIN;
   (c) no: the same commands written for the user, a block per lane.
2. The files of the coordinator: (a) a lane that changes them ships alone from its
   worktree and does not arrive in MAIN before it merges, so Q10 of ADR 0103 holds and the
   gate never closes in the middle of a batch, recommended; (b) they arrive like any
   lane's, which supersedes "before the user opens `claude` on it" of Q10, and the
   coordinator dispatches only `/consegna` and `/revisiona` until the batch merges.
   Increment 0 is outside both, by the decision of the user on e81ae00.
3. The pull requests: (a) a batch by default, with each lane at the full level, or that
   changes the coordinator, in a batch of its own, recommended; (b) every batch whatever
   its lanes; (c) one per lane, as the checklist says today.

## 14. Independent design

Not run: the level is normal, and `Plan` runs at the full level only
(`claude_docs/critique.md`). The critic's runner-up, the arrival when the user asks,
was weighed in C3 and is answer (b) of To decide 1.

## 15. Independent critique

- Level: normal, because the run changes skills, the coordinator and
  `claude_docs/checks`, whose failure is silent, with no one-way door and nothing a
  machine, the ISO or a job of CI runs ("The level of a run" of `claude_docs/critique.md`).
- Critic: `.claude/agents/critic.md`.
- Count: 14 findings: 13 accepted, 1 rejected, 0 to decide; 1 withdrawn after the
  rebuttal (finding 10); 0 settled later by the user. Cost: 98,669 tokens and 5.4
  minutes for the critique, then 101,650 tokens and 23 seconds for the rebuttal, as the
  completions of the subagent report them.

### Brief

Sent as the file `/home/andreaaazo/.claude/jobs/131caefb/tmp/brief.md`, with the prompt
"Read /home/andreaaazo/.claude/jobs/131caefb/tmp/brief.md whole first, and follow it: it
holds the work, the request, the bar, the rules you keep, and the question. Reply as it
asks." The file, word for word:

````markdown
# Brief for the critic: the design of landing lanes, 2026-12-16

## The work

A design of monados, in draft: `/home/andreaaazo/.claude/jobs/131caefb/tmp/draft.md`.
Read it whole. It is the work itself, its argument included: attack the argument as
written. The repo it designs for is the monad monorepo; the worktree of this lane is
`/home/andreaaazo/Dev/monad/.claude/worktrees/skills` (monados is its `monados/`), the
main checkout of the user is `/home/andreaaazo/Dev/monad`, and the other lanes are
`/home/andreaaazo/Dev/monad/.claude/worktrees/ci`, `.../claude-docs`, `.../self-improve`.
The scratch clone of its trials is
`/home/andreaaazo/.claude/jobs/131caefb/tmp/scratch/repo`, with branches `lane-ci`,
`lane-skills`, `lane-claude-docs`, `lane-self-improve`, `integrated`, `landed`,
`newmain2`; you may make your own scratch clone to rerun any trial.

## The request, as the user gave it

Design how the work of the lanes reaches the user, from the user's idea of 2026-12-16,
a hypothesis to validate, not a decision. The user's words: "when a lane finishes, its
files arrive in my main checkout as unstaged changes; I see them there, the final result
of all the lanes, then I commit and push when I want, with one pull request when it is
needed, not one pull request per lane; I can authorize the git commands this needs."
Decided by the user on 2026-12-16: e81ae00 (the commit on local main and on the branch
chore/claude-docs-and-skills of the main checkout, not pushed, GitHub main 6 commits
ahead with no file in common) and the work of the lanes ship as one single pull
request, against the six that the review of e81ae00 recommended
(`claude_docs/reports/reviews/2026-12-16-chore-claude-docs-and-skills.md` in the worktree
`ci`). Facts given: a background session cannot write in the main checkout; the
coordinator edits nothing and never commits, the user commits, signed, and a commit
message is one header line; GitHub main takes squash merges only, with Gate and
GitGuardian required and the branch up to date (`.github/settings.json`); lanes touch
shared files (`monados/CLAUDE.md` at 200 of 200 lines, `claude_docs/README.md`, the
register of `claude_docs/decisions/README.md`), and two lanes took the same ADR number
0103 because the coordinator told one lane and not the other (fixed: lane ci renumbered
to 0104). In scope: how conflicts between lanes, generated files and ADR numbers are
resolved when lanes land together, who resolves them and who checks the result; what
`/consegna` becomes; what the coordinator does at the end of a lane. Out of scope: the
durable queue and the signal of the end of a turn.

The goals, as the design states them, are its section 2; judge them against the request
above, not only against themselves.

## The bar

Read in the lane worktree `/home/andreaaazo/Dev/monad/.claude/worktrees/skills/monados`:

- `CLAUDE.md` and `claude_docs/principles.md`, whole.
- `.claude/skills/revisiona/checklist.md`, whole, with its "Scale of gravity".
- `claude_docs/README.md`: "An argued choice", "Reports", "The register".
- The ADRs in force of its area: `claude_docs/decisions/0103-claude-docs-coordinator-held-by-routes-and-hooks.md`.
- `claude_docs/skills.md` ("Lanes", "The flow", "To decide"), `claude_docs/skills/coordinator.md`,
  `claude_docs/critique.md` ("The level of a run"), `.claude/skills/consegna/SKILL.md`,
  `.claude/skills/lead-coordina/SKILL.md`, `.claude/skills/progetta/SKILL.md` (what a
  design report must hold).
- `.github/settings.json` and `CONTRIBUTING.md` of the main checkout.

## Rules you keep by words

- No `WebFetch`. No long test: no VM, no ISO, no benchmark, no `task test`; `task check`
  and `task test:unit` only, and only in a scratch clone.
- Nothing written in any working tree of the repo or its worktrees, and no git command
  that writes in them (no commit, add, apply, fetch, branch, worktree, stash, reset there).
  Write only in your own scratch directory under `/home/andreaaazo/.claude/jobs/131caefb/tmp/critic/`.
- `gh` only with GET.

## The question

Find what is wrong. Each finding with evidence anyone can rerun. Does the design do what
was asked, no less and no more? Look at least at: whether each git claim and trial holds
(rerun them); whether the landing procedure can lose work of a lane or of the user, or
leave a lane or the main checkout in a broken state, at any step and on any failure;
whether it breaks a principle, a decision of the user or ADR 0103; whether the
increments are each green and reverted alone, in a workable order given the gate of the
coordinator; whether the options are complete and each rejected one loses on the driver
named; whether the doors, the level and the surface are right; whether the report has
every section `/progetta` asks for.

Reply with a table: #, finding, gravity (blocking, important, minor, by the "Scale of
gravity"), evidence (a command and its output, or a file and its line), how sure
(verified, reproduced, inferred). Then the strongest case for a runner-up design, and
what you found right.
````

### Reply

The reply of the critic, word for word:

> - What I was given: the brief `/home/andreaaazo/.claude/jobs/131caefb/tmp/brief.md`, the draft `/home/andreaaazo/.claude/jobs/131caefb/tmp/draft.md`, the bar files it names, the lane worktrees (read only) and the scratch clone of the trials. I was not given the author's verdict, and the brief does not tell me what to conclude. I wrote only under `/home/andreaaazo/.claude/jobs/131caefb/tmp/critic/`. In the repo and its worktrees I ran only read-only git, with `--no-optional-locks` on `status`.
> - Tools: Read, Bash, WebSearch (not used), SubagentHandback.
>
> | # | Finding | Gravity | Evidence | Sure | Refuted by |
> | --- | --- | --- | --- | --- | --- |
> | 1 | **Lane sessions sign with the user's key.** `git rebase` honours `commit.gpgSign=true` (F4), so it re-signs the commit that `git commit --no-gpg-sign` left unsigned. This covers step 5 of the landing, its `--continue` after a conflict, and the refresh of `/implementa`. Three things break. The proof in C1 ("`grep -c gpgsig` is 0") fails. Section 8, "No key is used", is false. The mitigation "GitHub refuses an unsigned commit" is gone: commits in `landed` would pass the `required_signatures` rule if pushed. Also, a background session now uses the user's SSH signing key, a surface no section names (principle 16). If the key needs a passphrase that no agent holds, every landing stops at its rebase. The fix: `--no-gpg-sign` on every `rebase`, `rebase --continue` and `cherry-pick`, or `-c commit.gpgSign=false` on every git command a lane runs. | blocking | Throwaway SSH key, `commit.gpgsign true`, `gpg.format ssh`: `git commit --no-gpg-sign` gives "lane commit gpgsig: 0"; `git rebase -q --onto landed HEAD~1` then gives "after rebase gpgsig: 1". After a conflict, `git rebase --continue` also gives gpgsig 1. `git help -m rebase` lists `--no-gpg-sign` "to countermand … commit.gpgSign". Scratch: `critic/sig/r` | reproduced, git 2.53.0 | a rebase in the design's own trial, under the user's real config, giving gpgsig 0 |
> | 2 | **Coordinator files reach MAIN before they ship, against ADR 0103.** ADR 0103 Q10 (Decided by: user) says: "A change to the coordinator ships through its lane, its review and the test before the user opens `claude` on it." A landing writes `lead.md`, `.claude/hooks/lead-allowlist` and `/lead-coordina` into MAIN, unshipped, and the running coordinator loads them from there. The design admits this (C1, third risk) and adds only "lands only after its test ran green". Its new ADR (increment 2) supersedes parts of Q5, not Q10. So the design breaks a decision of the user without asking to supersede it, and To decide does not list it. | blocking | `claude_docs/decisions/0103-…md:192-195`; draft lines 227-233 and 530-532 | verified | Q10 added to the ADR the design supersedes, and to To decide |
> | 3 | **A refused arrival goes unnoticed, and the lane can be lost.** Nothing checks that MAIN holds every earlier arrival. After a refused arrival, the next landing applies on top of it, so MAIN holds lane 2 without lane 1. The recovery "the same command" (`git diff landed~1 landed`) then names the wrong commit: lane 2's diff, which fails. If the user ships what MAIN shows, lane 1 never reaches GitHub. "landed reset after each merge" would then leave it only in the reflog, and the close's "deleted only after its content is on main" has no check behind it. The fix: record the last arrived commit, refuse a landing while MAIN lacks any earlier one, and give the recovery command by hash. | important (a path to losing a lane's work) | Scratch `critic/ar`: arrival 1 of lane1 gives "patch does not apply", exit 1 (user edit in A). Arrival 2 gives exit 0, and MAIN status shows ` M A` (the user's edit) and ` M B` (lane2). Rerunning "the same command" gives "B: patch does not apply" | reproduced | a precondition in step 8 that I missed in the draft |
> | 4 | **The check of G2 is wrong, and so is the confirmation of C2.** "`git -C MAIN diff landed` prints only the user's own edits (empty when there are none)" fails at once. New files arrive untracked, so `git diff landed` shows every new file of the batch as deleted, and none of the user's own untracked files. Pre-mortem 1 and the landing report rest on this command. T5 used `git add -A; git diff --cached --quiet`, a different command. | important | Scratch `critic/g2` (MAIN and the lane share refs, as worktrees do): after the arrival, status shows ` M a`, `?? new`; then `git -C MAIN diff --stat landed` prints "new \| 1 -, 1 file changed, 1 deletion(-)" | reproduced | none; replace it with a temporary-index comparison or `git add -N` before the diff |
> | 5 | **Increment 0's close cannot run as written.** The lanes `skills` and `ci` are uncommitted at e81ae00 (17 and 45 changed paths), and step 1 also adds intent-to-add entries to their index. After shipping, `git worktree remove` without `--force` refuses. `git branch -d` then refuses too: the branch is held by its worktree, and after the squash e81ae00 is no longer an ancestor of `main`. The user is left needing `--force`, or `-D`, or a hard reset, and no step says which. | important | Scratch `critic/wt`: "fatal: '../wt-lane' contains modified or untracked files, use --force to delete it", exit 128; "cannot delete branch 'lane/x' used by worktree". `git help -m branch`: `-d` "must be fully merged". Live: `git --no-optional-locks -C .claude/worktrees/ci status --porcelain \| wc -l` gives 45, HEAD e81ae00 | reproduced | a close block that discards the lane's tree only after checking its content is on `origin/main` |
> | 6 | **Bot merges on GitHub stall every landing.** The precondition `merge-base --is-ancestor MAIN-HEAD landed` fails as soon as the user pulls `main`. Bot pull requests merge often: six benchmark, flake.lock and renovate commits since 1991644 (F1). The design resets `landed` only after its own batch merges. Nothing moves `landed`, and with it the lanes based on it, onto a new `main` while a batch is open. Landings then wait with no route out. | important | draft lines 262-265 (precondition), 418 ("reset after each merge"); F1's own compare | inferred (from the precondition as written) | a step that rebases `landed` onto `origin/main`, with its rule for lanes based on the old tip |
> | 7 | **The coordinator freezes mid-batch.** The gate (`/lead-coordina` "At the start" 2) routes only to `/consegna` and `/revisiona` while a coordinator file in MAIN differs from `main`. Once a lane that touches the coordinator lands, the coordinator can dispatch no `/progetta` or `/implementa`, and cannot open a lane from `landed` (To decide 3), until the user ships. D2 ("nothing per lane") and the parallel lanes then stop. C1 counts this as a risk but weighs it on no driver. Section 6 and To decide do not mention it. | important | `.claude/skills/lead-coordina/SKILL.md:152-159`; draft lines 227-233 and 569-570 | verified (text) | a gate that reads committed state only, proposed and weighed |
> | 8 | **C5's isolation of a full-level lane has a hole.** Step 3 holds a full-level landing until the batch is empty. Nothing holds a normal lane that lands after it, so the full-level lane no longer reverts alone, and pre-mortem 3's fix fails. | important | draft lines 503-504 and 359-361 | verified (text) | a rule that closes the batch after a full-level landing |
> | 9 | **The refresh corrupts an empty lane.** The refresh of `/implementa` (`add --all; commit; rebase --onto landed HEAD~1; reset HEAD~1`) has no guard. In a lane with nothing to commit, `commit` exits 1 and the rebase replays the lane's base commit instead. The lane ends up holding another lane's file as its own uncommitted change, which it would land a second time. | important (silent) | Scratch `critic/em`: "commit exit 1", "dropping … land1 -- patch contents already upstream", "rebase exit 0"; then `git status` shows `?? l2` (another lane's file) | reproduced | the skill text stopping on a failed commit, or skipping the refresh when the lane is clean |
> | 10 | **The level should be full, not normal.** By `critique.md`, full covers "keys and secrets" and "the release". The design uses the user's signing key in sessions (#1). Increment 0 ships the release change of e81ae00 (C5: "it ships the release with the rest"). At full, `Plan` runs (section 14 says "Not run") and the report keeps a "15. Independent critique". | important | `claude_docs/critique.md:39`; draft lines 46-48, 363-364, 575-576 | inferred | a reading of "the release" that excludes shipping a release workflow inside a batch |
> | 11 | **Steps 6-7 of the landing promise what they cannot do.** "Each step stopping loud and leaving the lane as it found it" cannot hold after a successful rebase whose `task verify` then fails: going back needs `reset --hard ORIG_HEAD` or the reflog, and no command is given. Generated files regenerated in step 6 are never amended into the commit, so step 8 does not carry them to MAIN. `git rebase --continue` after a conflict opens `GIT_EDITOR`, which can hang a background session. | minor | Scratch: `GIT_EDITOR='sh -c "echo EDITOR-CALLED"' git rebase --continue` prints "EDITOR-CALLED"; draft lines 500-513 | reproduced (editor), inferred (rest) | step text naming `commit --amend --no-gpg-sign` and `-c core.editor=true` |
> | 12 | **The check of G1, and the coordinator's comparison, work only for the first landing.** G1 compares `git -C MAIN status` with `landed~1..landed`. From the second landing on, MAIN holds every arrival, so the right range is `<base>..landed`. Increment 3 adds no allowlist command that yields the landing's file list. | minor | draft lines 59, 539-546 | inferred | none |
> | 13 | **The new CLAUDE.md line drops two rules.** It removes "`type(scope): subject`" and "no body and no trailers (no Co-Authored-By)". Those are the only guard against attribution trailers. | minor | draft lines 523-525 against `monados/CLAUDE.md`, "How to work here" | verified | the dropped text kept elsewhere in CLAUDE.md |
> | 14 | **Increment 0 skips a precondition of ADR 0103.** The lane `skills` changes the coordinator, and ADR 0103 asks for its review and the test of `evals/lead-coordina/` before it ships. Increment 0 does not state either as a precondition. `/consegna` in lane `ci` also has no stated way to read the gates of lane `skills`. | minor | ADR 0103 Q10; draft lines 462-485 | inferred | a report of the `skills` lane showing the test green, named in increment 0 |
>
> - **Runner-up: "pull at ship" instead of "push per landing".** Keep `landed` and the rebase in the lane: that is where B really wins on D3. Drop the per-landing `git apply` into MAIN. When the user wants to see or ship the batch, they run one command in MAIN, `git merge --squash landed`. The whole batch then shows staged, reviewable, and committed signed by the user. This loses a little on D2: one command per batch, not zero per lane. It removes findings 2, 3, 4, 6 (in part) and 7 outright: no coordinator file reaches MAIN before the user chooses, there is no refused or partial arrival to track, and G2 becomes trivially true. It also keeps the rule that lanes do not write into MAIN, which today holds only by words (F5). The user's "files arrive in my main checkout as unstaged changes" is met at ship time instead of at landing time. The design should weigh this option against its D1/D2 trade, not leave it out.
> - **Right as it is:**
>   - F3, the settings of `.github/settings.json`: verified, lines 187-292 (squash only, strict checks, `allow_update_branch: false`, `required_signatures` on all branches, `COMMIT_MESSAGES`).
>   - T1: reproduced. Cherry-picking `lane-skills` then `lane-ci` on e81ae00 conflicts only in the register, and the integrated `CLAUDE.md` is 200 lines.
>   - Plain `git apply` is atomic, and `git restore --source` erases an edit of the user: right, and T4b/T5 agree with my trial `critic/ar`.
>   - `git fetch . lane:landed` refuses a move that is not a fast-forward, and works from a worktree on shared refs: right (`critic/g2`).
>   - `merge=union`, `restore`, `stash` and `rerere` are each rejected on a named driver with evidence: sound.
>   - The register's numbers increase strictly today (101 rows, none out of order), so the new order check will not fail on what is already there.
>   - The user's decision on e81ae00 (one pull request) is marked as the user's decision and not counted as a defect, per the precedence.
>   - At most three To decide items. The design asks no question that a decision of the user already settled.
>   - Sections 1-14 and 16 are present. Section 15 is rightly absent until this critique returns.

### Verdicts

| # | Verdict | Evidence |
| --- | --- | --- |
| 1 | Accepted | Rerun, T14: a plain rebase gives `gpgsig` 1; `rebase --no-gpg-sign` and `git -c commit.gpgSign=false` on the commit, the rebase and `rebase --continue` give 0. Fix: the binding rule of "The landing, as designed" and section 8, and pre-mortem 4 |
| 2 | Accepted | ADR 0103, Q10, read. Fix: a lane that changes the coordinator is a closing lane that does not arrive before it merges (C5), Q10 named in the constraints and in increment 2's ADR, and To decide 2 |
| 3 | Accepted | Rerun, T13. Fix: `arrived`, moved by `git update-ref` with its old value only after a whole arrival; the arrival is `arrived..landed`, so a refused one holds the next; the close checks that the batch is on `main` first (T12) |
| 4 | Accepted | Rerun, T13: `git diff --stat arrived` shows a new file as deleted and misses a file of the user. Fix: the temporary index of G2, in G2, C2 and pre-mortem 1 |
| 5 | Accepted | Rerun in T12: a check that `ci` holds nothing `main` lacks, exit 0, then `--force` and `--delete --force`; the check of `skills` alone exits 1, so `ci`'s check covers both |
| 6 | Accepted | The precondition read as written. Fix: the precondition is now that MAIN holds no commit of its own, so a pull of `main` does not stall a landing, and an arrival carries deltas that apply across bot merges unless they overlap, then refused whole (C2, risks) |
| 7 | Accepted | `/lead-coordina`, "At the start", step 2, read. Fix: with To decide 2 (a), the coordinator's files never arrive before the merge, so the gate does not close mid-batch; with (b), the freeze is the cost named |
| 8 | Accepted | Fix: a closing lane lands only into an empty batch and closes it until it ships (step 2 of the landing, C5), with a case in the trial of increment 2 |
| 9 | Accepted | Fix: the refresh runs only when the lane holds uncommitted work and `landed` moved past its base, and any failed command stops it; a case in the trial of increment 2 |
| 10 | Rejected | `claude_docs/critique.md`, the full row, names "keys and secrets" among what "can stop a machine or open it"; with the fix of 1, no session uses a key (T14). The design writes nothing of the release; the ship of e81ae00 carries its own full-level review and `/consegna` sets its level again. Withdrawn by the critic after the rebuttal, on the condition that the fix of 1 is binding, which section 8 states |
| 11 | Accepted | Rerun with `GIT_EDITOR=true` in T14's conflict case. Fix: steps 4 to 6 name `GIT_EDITOR=true`, the amend of the regenerated files, and the way back by the hash P |
| 12 | Accepted | Fix: G1 and the coordinator compare with `git diff --name-only <old arrived> <new>`, which the reply names; the coordinator reads it in the reply, with no new command |
| 13 | Accepted | Fix: the line of increment 2 keeps `type(scope): subject`, no body and no trailers |
| 14 | Accepted | F9, read in the report of the lane `skills`. Fix: the preconditions of increment 0 name its review and its test, and the review of the batch |

### Rebuttal

Sent to the same critic, word for word:

> Rebuttal of your finding 10 (the level should be full), the only important or blocking finding I reject. The other 13 are accepted, each rerun: 1 (`git rebase` re-signs: reproduced, and both `rebase --no-gpg-sign` and `git -c commit.gpgSign=false` keep gpgsig 0 through a conflict and `--continue`), and 3 and 4 (reproduced, fixed by a ref `arrived` moved by `git update-ref` with its old value, plus a temporary index for the user's own edits).
>
> Counter-evidence on 10:
> (a) Keys: with the fix of 1, every git command a lane runs that makes a commit runs as `git -c commit.gpgSign=false`, so no session uses the user's key. Proof, scratch `/home/andreaaazo/.claude/jobs/131caefb/tmp/v1`: "rebase --no-gpg-sign gpgsig: 0", "-c commit.gpgSign=false on each: 0". The full row of `claude_docs/critique.md` names "the substituters, keys and secrets" among what "can stop a machine or open it", that is, the keys of a machine. No such key is in reach.
> (b) The release: the design changes no workflow, script or setting of the release: no file under `.github/` or `scripts/release/` and no ruleset. Increment 0 ships e81ae00 as the user decided. e81ae00 has its own review at the full level (`claude_docs/reports/reviews/2026-12-16-chore-claude-docs-and-skills.md` in the worktree ci, "Level: full"). By `critique.md`, `/consegna` sets the level again from the change it ships and keeps the higher, so the ship of e81ae00 is judged at full by that review and by `/consegna`, not by this design. C5 decides whether a full-level lane may share a pull request, and it isolates such lanes. It writes none of the release.
> (c) Blast radius, by the checklist: the user's uncommitted work in MAIN, the lanes, and the coordinator. No host, no ISO, no job of CI.
>
> Withdraw finding 10, or keep it with new evidence. If you keep it, it goes to the user.

The answer of the critic, word for word:

> Answer to the rebuttal of finding 10: **withdrawn.** All 14 findings of my first report other than 10 stand as I sent them. The coordinator says they are accepted.
>
> Why I withdraw it. I reran the evidence and it holds.
> - (a) Keys. In a fresh scratch (`/home/andreaaazo/.claude/jobs/131caefb/tmp/critic/sig2`) I set up a throwaway SSH key with `commit.gpgsign true` and `gpg.format ssh`. I committed with `git -c commit.gpgSign=false`, rebased onto a conflicting `landed` the same way, resolved, and ran `git -c commit.gpgSign=false rebase --continue`. The result was "gpgsig after conflict+continue: 0". The fix to finding 1 removes my premise that a lane session uses the user's key. I also accept the reading of `claude_docs/critique.md:39`: its "keys and secrets" sits among what "can stop a machine or open it", and with the fix no such key is in reach.
> - (b) The release. The review of e81ae00 says "Level: full, because the commit holds jobs of CI that write or hold a key … release" (`/home/andreaaazo/Dev/monad/.claude/worktrees/ci/monados/claude_docs/reports/reviews/2026-12-16-chore-claude-docs-and-skills.md:24-26`). Under `critique.md`, `/consegna` sets the level again from the change it ships and keeps the higher one. So the ship of e81ae00 in increment 0 is judged at full by that review and by `/consegna`. This design writes nothing of the release, so its own run does not inherit that level.
> - (c) The blast radius: the user's uncommitted work in MAIN, the lanes and the coordinator, with no host, ISO or job of CI. That matches my reading of the draft. Normal fits: "a change of a skill … or of `claude_docs/checks`, whose failure is silent".
>
> One condition. The withdrawal holds only if the final design states the fix to finding 1 as binding: every git command a lane runs that can make a commit uses `-c commit.gpgSign=false` or `--no-gpg-sign`. That means `commit`, `rebase`, `rebase --continue` and `cherry-pick`, in `/consegna` and in the refresh of `/implementa`. Section 8 should say it, with its proof. Without that fix, the premise of finding 10 comes back.
>
> Tools in this run: Read, Bash, WebSearch (not used), SubagentHandback.

## 16. Sources

- `monados/CLAUDE.md`, `claude_docs/overview.md`, `claude_docs/principles.md`,
  `claude_docs/README.md`, `claude_docs/critique.md`, `claude_docs/sources.md`,
  `claude_docs/skills.md`, `claude_docs/skills/coordinator.md`,
  `claude_docs/topics/release.md`, `.claude/skills/revisiona/checklist.md`,
  `.claude/skills/consegna/SKILL.md`, `.claude/skills/lead-coordina/SKILL.md`,
  `.claude/skills/progetta/SKILL.md`, `.claude/agents/lead.md`, ADR 0103 and the
  register: at `HEAD` e81ae00 with the uncommitted changes of the lane `skills`, read on
  2026-12-16.
- `claude_docs/reports/reviews/2026-12-16-implementation-coordinator-did-the-work-of-its-skills.md`
  in this lane, "The test of the routes"; the review of e81ae00,
  `claude_docs/reports/reviews/2026-12-16-chore-claude-docs-and-skills.md` in the
  worktree `ci`: its verdict, finding 2, "Doors" and "To decide".
- `.github/settings.json` and `CONTRIBUTING.md` of MAIN at e81ae00.
- git 2.53.0, its man pages (`git help -m`), read on 2026-12-16.
- `code.claude.com/docs/en/agent-view.md`, `worktrees.md` and `settings-reference.md`,
  read raw with `curl` on 2026-12-16, for Claude Code 2.1.349.
- GitHub: `gh api repos/andreaaazo/monad/compare/1991644...main` and
  `compare/e81ae00...main`, 2026-12-16.
- The coordinator's message on the shared files, about 20:15 on 2026-12-16, checked
  against `git status --porcelain` of each worktree.
- The trials T1 to T14, in scratch clones under the job folder of this session.

Not verified:

- That the running coordinator reads its hook script again at each call: inferred from
  its path under `CLAUDE_PROJECT_DIR` (`claude_docs/skills/coordinator.md`); it matters
  only for increment 0, and for answer (b) of To decide 2.
- Whether GitHub keeps the squash message of a pull request of one commit to its header
  (`squash_merge_commit_message: COMMIT_MESSAGES`, F3): the ship block keeps one commit,
  so the question does not arise.
- The final diff of `ci`: its snapshot was taken while `/implementa` ran there, so it may
  conflict elsewhere at increment 0; step 1 shows it.
- The cost of running `task verify` at each landing: the review of e81ae00 timed its
  parts at 22.5 to 33.1 seconds each ("Tasks"); the whole, against the time of a lane, is
  measured by the first landings.
