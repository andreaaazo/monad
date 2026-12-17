<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The landing

A part of `claude_docs/skills.md`: how the work of a finished lane reaches the user. The
decision is ADR 0110 (the user decided); the design, its options and its trials are in
`claude_docs/reports/designs/2026-12-16-landing-lanes.md`. Each fact of git here was read
in the man pages of git 2.53.0, the system git of the PC (`git help -m`), on 2026-12-17,
and the commands were run in the trial of
`claude_docs/reports/reviews/2026-12-17-implementation-landing-lanes.md`; the first real
landing, `ce97d97`, shipped as #100, passed every step, as its `/consegna` reported to
the coordinator on 2026-12-17; its close block then stopped, since it held no merge (the
escape found by the user, below).

## The terms

- *The main checkout*: the first `worktree` of `git worktree list --porcelain` ("The main
  worktree is listed first", `git-worktree`), where `claude` opens the coordinator.
- *The batch*: the work landed since the user last shipped, one pull request.
- *`landed`*: a local branch, never pushed, that holds the batch as one commit for each
  landing, on a commit of `main`.
- *`arrived`*: a local branch, never pushed, at the last commit of `landed` that arrived
  in the main checkout.
- *The ship file*: `batch.md` in the common git folder of the repo, `git rev-parse
  --path-format=absolute --git-common-dir`: the header of the batch, the path of the body
  of its pull request, `batch-body.md` beside it, and the two blocks of commands of the
  user. The body is a file of its own, since `gh pr create --body-file` reads it whole.
  The folder is outside every working tree, beside the refs `landed` and `arrived`, and
  the same from every lane and from the main checkout, so each landing rewrites the two
  files whole.
- Branches and the common git folder are shared by every worktree of a repo, so a lane
  moves `landed` and `arrived` for all of them.

## Who commits

- A session commits only in a lane, to land it or to refresh it; the user makes and
  signs every commit that leaves the PC (`monados/CLAUDE.md`, the user decided).
- Every git command of a lane that can make a commit, `commit`, `commit --amend`,
  `rebase`, `rebase --continue`, runs as `git -c commit.gpgSign=false`. The user's git
  config sets `commit.gpgsign`, and a plain rebase signs again a commit made unsigned
  (T14 of the design, and the trial); with the option no session uses the key of the
  user. GitHub refuses an unsigned commit on every branch (the ruleset `all-branches` of
  `.github/settings.json`), so a commit of a lane cannot leave the PC by mistake.

## The landing

`/consegna` lands a lane once its gates pass; the steps are in its `SKILL.md`. In short:

- Preconditions: the main checkout holds no commit of its own (`git merge-base
  --is-ancestor HEAD main` there), so no batch is shipping; the batch holds no lane that
  changes the files of the coordinator, but for a fix of that same lane ("The batch and
  its pull request"), read in `git diff --name-only main...landed`, which leaves out
  what `main` gained since.
- An empty batch starts on the `main` the user pulled: when `landed` is an ancestor of
  `main`, `landed` and `arrived` move to `main` by `git update-ref` with the values read
  before, so a landing that moved them meanwhile is never erased. Without it a `landed`
  left behind by a pull of `main` would never equal `main` again, and a lane of the
  coordinator could never land.
- One local commit of the work of the lane, rebased onto `landed` with `git rebase
  --onto landed HEAD~1`; each conflict resolved by its kind, below; the generated files
  written again by `task docs`; then `task verify`, `claude_docs/checks`, `git diff
  --check` on that commit, the tree that ships, and `git range-diff` of the commit
  before and after, which shows what the resolution changed. `git diff --check` runs on
  the landing commit only, since `claude_docs/evals/revisiona/seeded.patch` holds
  trailing whitespace on purpose (T10 of the design).
- `landed` moves by a fast-forward only: `git fetch . <branch>:landed` without `+`
  refuses any other move (`git-fetch`, `<refspec>`), so two landings at once never
  overwrite each other; the refused one rebases again. The fix of a lane of the
  coordinator is the one exception: `git update-ref` from the value read before, which
  refuses too when `landed` moved.
- A failed step leaves the lane as it found it: back to the commit before the rebase,
  P, with `git reset --hard P`, then `git reset HEAD~1`, so the work is uncommitted again.
  A content conflict aborts the rebase first; after a refused fast-forward the abort
  returns to the commit of the first rebase, not to P, so the reset to P is never
  skipped.
- `claude_docs/checks` on the landing commit sees the change of the lane for the first
  time in its check of the docs behind their code, which reads commits and counts what is
  not yet in git as in line. A lane that changed a path a doc covers without that doc
  stops there, a doc of `claude_docs/` that a topic names included: in the trial, a lane
  that changed `claude_docs/code/tests.md` alone left `claude_docs/topics/ci.md` and
  `claude_docs/topics/release.md` behind. `/implementa` then puts the doc in line.
- So a topic that names one of the files every lane may touch, below, stops each landing
  that changes that file without it: `claude_docs/topics/ci.md` names
  `claude_docs/README.md`, and stopped the first landing of `lane/landing` on 2026-12-17.
  A change to a topic puts behind each topic that names it, and the topics name each
  other in one cycle: each part names its topic, and `claude_docs/topics/release.md`
  names a part and two parts name it. So putting the topics that name it in line puts
  behind the ones that name them, through the cycle to all six. #99 changed four of the
  six, and `tools/maps/templates/workflows.tmpl` under the `tools/` that
  `claude_docs/topics/ci/renovate.md` names, without that page and
  `claude_docs/topics/ci/checks.md`, so `claude_docs/checks` failed on `main`; a check
  red on `main` stops every landing until a lane puts it in line, since nothing in CI
  runs it (ADR 0103, the user decided).
- The lane that changes a file a topic names puts that topic in line in its own change:
  its text, or, when the change touched nothing it says, the line
  `In line with: <commit>` below its title, with the commit of `HEAD`, by "When to write
  what" of `claude_docs/README.md`. Either puts the doc in the landing commit, which the
  check then reads as its last change, since the commit of `HEAD` is older. The commit
  of `HEAD` differs for each lane of a batch once it is refreshed onto `landed`, so the
  line of a later lane is a change of its own; a commit of `main` shared by the batch
  would write the line a landed lane already wrote, and the rebase would drop it.

## The arrival

- After each landing, `git diff --binary arrived landed | git -C <main checkout> apply`,
  then `git update-ref refs/heads/arrived <new> <old>`, which moves `arrived` only from
  the value read before (`git-update-ref`). The changes arrive unstaged, new files
  untracked, as the user asked.
- Plain `git apply` is atomic: it "fails the whole patch and does not touch the working
  tree when some of the hunks do not apply" (`git-apply`). An edit of the user on a
  file of the batch refuses the whole arrival, `arrived` stays, and the next arrival
  carries the earlier one too, so the main checkout never holds a later landing without
  an earlier one (T13 of the design). The same command, run again once the user moved
  the edit, brings them all; `--3way` merges in the main checkout instead.
- Rejected: `git apply --3way` and `git cherry-pick --no-commit` stage everything and
  leave conflict markers in the main checkout; `git restore --source=landed` erased an
  edit of the user with exit 0 (T5); `git merge --squash` refuses a second landing
  before a commit (T3); `git stash` is a stack shared by every worktree.
- The user's own edits: `git diff arrived` shows a new file of the batch as deleted and
  misses a new file of the user (T13); a temporary index shows them exactly, in the main
  checkout: `idx=$(mktemp -u); GIT_INDEX_FILE=$idx git add --all && GIT_INDEX_FILE=$idx
  git diff --cached --stat arrived; rm -f -- "${idx:?}"`.

## What the coordinator does

The steps are in "A landing" of `/lead-coordina`; why they are so:

- It dispatches `/consegna` by itself when a lane may ship, one at a time: two landings at
  once are safe, since the fast-forward refuses one, but the refused one pays its checks
  twice.
- It reads the batch, not the reply of `/consegna`, which nothing shows it: the end record
  holds no text (ADR 0113), and `claude logs` prints "recent terminal output" of a session
  (`claude logs --help`, 2.1.351), and on one that had ended it answered "session not
  found" (2026-12-17). The design had it read the files in that reply.
- `git log --oneline --decorate --name-only --no-renames main..landed` gives in one
  command the landings, their files, and what arrived: the commit marked `arrived` and
  those below it. Without `--no-renames` the old path of a moved file is missing, and
  would read as a stray write.
- It takes the lanes that landed from its queue, never from the marks `lane/<lane>`: the
  refresh puts the branch of an unfinished lane on the tip of `landed`, the refresh of a
  fix takes the branch of a landed one off its commit, and the ship block of a lane of
  the coordinator amends in its worktree (findings 2 and 3 of
  `claude_docs/reports/reviews/2026-12-17-lane-self-improve-4.md`). The queue keeps the
  `start` line of each session name until its `drop`: a stop drops its own, the close the
  others, and a second landing has a name of its own, `-2`, or its `start` would take the
  line of the first one away. Set aside: a record that `/consegna` writes beside the ship
  file at each landing and stop, which also gives the reason of a stop, but needs a design;
  it wins if the first real landings show the queue is not enough.
- A stop is told from a landing at the end of its `/consegna` alone, when the mark still
  holds: the branch marks a commit of the batch and the status is empty. The status alone
  would lie: between the commit and the fast-forward the work is committed and not landed.
- It compares those files with `git status --short` of the main checkout one way only: a
  path no landing holds is a lane that wrote outside its worktree, or the user. A path of
  the batch missing from the status proves nothing, since the batch may be shipping. A
  stray write inside a file of the batch shows only in "The user's own edits", above.
- A lane that may land, or landed, runs nothing more until the batch closes, but a review
  or a fix of what it lands: the close block resets `landed`, then removes the worktree of each lane
  of the batch. With work in it the removal fails there and the rest of the block does not
  run; with a session that just started, and nothing written, it succeeds under it (both
  reproduced on 2026-12-17). So the next increment waits for the merge of the last one,
  in a lane opened again from `main`: slower than the same lane at once, which would need
  a close block that skips a lane in use. A fix takes the lane only until the ship block
  runs, for the same close; after it, the fix is a commit of the user on the branch of
  the pull request, which the check of the close block expects.
- It holds a landing while the main checkout is not on `main`, the state of a batch that
  ships: stricter than the precondition of `/consegna`, which only asks for no commit of
  its own there, and read in `git worktree list` with no new command.

## Conflicts, by kind

Each kind goes to the role that holds its bar:

- Mechanical, resolved by `/consegna` with a rule, during its rebase:
  - the register keeps every row of both sides, ordered by number;
  - an ADR number that a landed lane took: the landing lane takes the next free one, as
    "The register" of `claude_docs/README.md` says;
  - a generated file is never merged by hand: its task writes it again after the
    rebase, and its `:check` in `task verify` proves it (principle 9).
- Content, two lanes that changed the same lines with different intent, a lock, or
  `monados/CLAUDE.md` past its limit: the landing aborts, leaves the lane as it found it,
  and names `/implementa` of the later lane.
- Semantic, no conflict in the text but a base that changed: `/implementa` refreshes the
  lane at its start, below, and stops for `/progetta` when a fact of its design changed.
- `claude_docs/checks` fails on a conflict marker left in `claude_docs/` or `CLAUDE.md`,
  and on a register out of order, which `git add` and every other check pass; `git
  range-diff` shows a renumbering that rewrote more than the links.
- The files every lane may touch, `monados/CLAUDE.md`, `claude_docs/README.md`, the
  register and `claude_docs/checks`, no longer hold a lane: the later landing resolves
  them. "One area, one lane" holds for the rest ("Lanes" of `claude_docs/skills.md`).

## The refresh

- `/implementa`, at its start in a lane, only when the lane holds uncommitted work and
  `landed` holds a landing its base lacks (`git merge-base --is-ancestor landed HEAD`
  false): one commit, `git rebase --onto landed HEAD~1` with any conflict resolved by
  itself, then `git reset HEAD~1`, so the work is uncommitted again on the new base. A
  conflict it cannot resolve: `git rebase --abort`, `git reset HEAD~1`, and it stops with
  the work uncommitted on its old base, never in the middle of a rebase.
- A lane with nothing uncommitted is not refreshed: there the commit fails, and the
  rebase would replay the base of the lane as its own change (finding 9 of the critique
  of the design).

## The batch and its pull request

- Every batch ships as one pull request, whatever the levels of its lanes (the user
  decided, ADR 0110): one cycle of CI, and the squash reverts the whole batch. Before
  the ship, the last landing is undone alone, below; after it, an earlier landing is
  taken back by a new landing that reverts it, prepared by `/implementa`.
- A lane that changes the files of the coordinator, as
  `claude_docs/skills/coordinator.md` lists them, ships alone (the user decided, ADR
  0110): it lands only into an empty batch, and closes it until it merges; it does not
  arrive, and the user ships it from its worktree, so its files reach the main checkout
  through `git pull` after the merge. A fix of it before the ship replaces its landing,
  or it would wait for its own merge: `landed` moves once every check passed, from the
  value read before, so a fix that fails leaves the first landing in the batch. It
  replaces only a landing that did not arrive: when a plain lane landed, arrived, and
  its fix then touches the coordinator, its files would stay in the main checkout and
  stop the `git pull` of the close, so `/consegna` stops, and the user takes the landing
  back first, below. Not undone at the start, as the review that found it proposed: a
  failure would then leave the batch empty. The coordinator then runs only files that
  passed their review (ADR 0103), and its gate never closes in the middle of a batch.
- The header of a batch takes the type and scope of its lane with the largest blast
  radius; the body lists each lane, from its reports, read in `landed`, with the sum of
  the lines `- Cost:` of the reports it adds and the line `- Cost:` of the `/consegna`
  that landed it, kept from the body each landing replaces, then the total of the batch
  (ADR 0116).
- The ship block, by the user in the main checkout once `arrived` is `landed`: a new
  branch, `git add --all`, one commit signed by `commit.gpgsign`, a rebase on
  `origin/main`, `task verify`, about 72 s at the first landing (the reply of its
  `/consegna`, 2026-12-17), the push, and `gh pr create --title --body-file`.
- The close block, once the checks of the pull request are green, its commands joined by
  `&&`, since zsh goes on after a command that fails: `gh pr merge --squash
  --delete-branch=false` of the branch of the pull request, the merge itself. With the
  flag given, it asks nothing; while the ruleset holds the pull request, a required check
  not green or a review thread open, its state is `BLOCKED` and it exits 1, so nothing
  after it runs; on a pull request merged already in the web page it only warns (`gh`
  2.107.0, `pkg/cmd/pr/merge/merge.go`, `canMerge` and `deleteLocalBranch`). It is the
  escape of `/consegna` found by the user on 2026-12-17, when the block assumed a merge no
  command made. Then `git fetch origin main:main`, which moves `main` while the main
  checkout still holds the commit of the batch, so no landing starts before `landed` is
  reset; the check that the batch is on `main`, `git diff --quiet landed main -- $(git
  diff --name-only main...landed)`; `landed` and `arrived` set to `main`; `git switch
  main`; each landed worktree removed, clean since its landing; its branch and the branch
  of the pull request deleted with `--force`, since a squash leaves neither an ancestor of
  `main`; the ship file and the body removed. A lane of the coordinator leaves the main
  checkout on `main`, so its block pulls in place of the fetch, while the closed batch
  holds every other lane. The coordinator then removes the sessions with `claude rm`.
- The check fails too when the user edited a file of the batch after its arrival, or
  the review fixed one: `git diff landed main` on those files shows it, and when it
  holds only such changes the block runs again from the reset of `landed`.
- The way back of the last landing: `git diff --binary landed~1 landed | git -C <main
  checkout> apply --reverse` when it arrived, `git update-ref refs/heads/arrived
  landed~1 landed`, then `git update-ref refs/heads/landed landed~1 <its commit>`, and
  `git reset HEAD~1` in its lane, so the next landing of the lane is whole.

## Open points

- The coordinator cannot read why a landing stopped, nor the command of an arrival that
  waits: both are in the reply of `/consegna`, so the user opens it with `claude attach`.
  A file that a stopped `/consegna` leaves for it would change what `/consegna` writes,
  perhaps into the common git folder, beside the ship file: not designed, so not done.
- The steps of the coordinator at a landing have no case in
  `claude_docs/evals/lead-coordina/`: the test of the routes is never run whole (the user
  decided), and its first real landing shows them. The table of the allowlist in
  `claude_docs/checks` proves only which commands it may run.
- A topic covers every path it names, by "Checks" of `claude_docs/README.md`: a doc of
  `claude_docs/`, or a whole folder, as `claude_docs/topics/ci/renovate.md` names
  `tools/`, puts the topic behind on changes that touch nothing it says, and the cycle of
  the topics makes each change to one of them touch all six. Narrowing what a topic
  covers, to the paths outside `claude_docs/`, changes a rule of `claude_docs/checks`: it
  was not proposed, so not done.
- In a lane refreshed onto `landed`, the commit of `HEAD` in a line `In line with:` is a
  landing commit, which the squash of the batch leaves off `main`. The line is then
  ignored, since the doc changed later, but once git no longer holds that commit,
  `claude_docs/checks` prints `fatal: Not a valid object name` on stderr for it, and
  exits 0: `since_doc` does not silence `git merge-base --is-ancestor`. Silencing it
  changes `claude_docs/checks`, which was not agreed.
