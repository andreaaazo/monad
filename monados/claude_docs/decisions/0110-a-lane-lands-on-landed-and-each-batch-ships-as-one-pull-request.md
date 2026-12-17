<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0110. A finished lane lands by an unsigned local commit on the branch `landed`, the batch arrives in the main checkout as uncommitted changes, and the user ships each batch as one pull request, a lane that changes the coordinator alone

- Status: Accepted
- Date: 2026-12-17
- Area: `claude_docs`
- Decided by: user

## Context

- The request of the user, 2026-12-16, a hypothesis to validate: "when a lane finishes,
  its files arrive in my main checkout as unstaged changes; I see them there, the final
  result of all the lanes, then I commit and push when I want, with one pull request
  when it is needed, not one pull request per lane; I can authorize the git commands
  this needs." Until then each lane shipped alone from its branch, one pull request for
  each increment ("One change, one increment" of the checklist of `/revisiona`), and
  `monados/CLAUDE.md` said "Never commit, push or open pull requests: the user does", a
  rule of the user with no ADR.
- The design, its options, its trials T1 to T14 and its critique:
  `claude_docs/reports/designs/2026-12-16-landing-lanes.md`. The user answered its "To
  decide" on 2026-12-16, and confirmed 3 again on 2026-12-17 when the flow was explained:
  1 (a), all of it; 2 (a), a lane that changes the files of the coordinator ships alone;
  3 (b), every batch whatever its lanes, against the recommended (a), with 2 (a) as its
  exception. Its increment 0, the batch of 2026-12-16, merged as #98 under the rules of
  before; this ADR comes with its increments 1 and 2.
- It changes no decision of ADR 0103, so it supersedes none, though the plan of the
  design said it would supersede the part of Q5 it changes: the template allows
  "Supersedes" only when an ADR is replaced, and with To decide 2 (a) no decision line
  of 0103 changes. The coordinator still edits nothing (Q5), and runs only files that
  passed their review (Q10). What changes is the rule of `monados/CLAUDE.md` that the
  risk (Q5) of 0103, a lane that writes outside what it owns, rests on: a lane now writes
  in the main checkout by its arrival, and nowhere else. Its mitigation, the coordinator
  comparing `git status` of the main checkout on each event, cannot tell an arrival from
  a stray write until increment 3 of the design gives it the files of each landing.

## Drivers

1. Nothing lost, reversible, from principles 17 and 11: no write over work that is not
   in a commit, and each step undone. Weight 30.
2. The time of the user, from principle 14 and the request: no command for each lane,
   and no conflict for the user to resolve. Weight 25.
3. Conflicts resolved where a session can write, by the owner of the later change, and
   checked on the tree that ships, from principles 4 and 11. Weight 20.
4. Essential and native, from principles 10 and 8: git as it is, no new tool, file or
   setting. Weight 15.
5. Consistent with the lanes and the decisions of the user, from principle 13. Weight 10.

Constraints of the user: the user commits what leaves the PC, signed, with a single
header line (`monados/CLAUDE.md`); the coordinator edits nothing, `.claude/settings.json`
holds one key, and a change to the coordinator ships through its review before the user
opens `claude` on it (ADR 0103, Q4, Q5, Q10); GitHub `main` takes squash merges only,
with its checks required and the branch up to date, and every branch takes signed
commits only (`.github/settings.json`).

## Options

| Option | Nothing lost | Time of the user | Conflicts, checks | Native | Consistent |
| --- | --- | --- | --- | --- | --- |
| Status quo: one pull request for each lane, from its branch | each lane its own commit on `main`, reverted alone (verified, `.github/settings.json`) | a cycle for each lane, and each later pull request rebased and pushed again, since the branch must be up to date and GitHub has no update button (verified) | met at the rebase of each later pull request, by the user or a lane | native | as before |
| A. Each diff of a lane applied straight into the main checkout with `--3way` | a failed landing mixes with the earlier ones, no record of which lane brought what (inferred from T4) | conflicts land with markers in the main checkout, which only the user fixes (reproduced, T1, T4) | the integrated tree exists only in the main checkout | native | no rule changes |
| B. A local branch `landed`: each lane rebased onto it by `/consegna` and committed there, unsigned; the batch brought to the main checkout by plain `git apply` and a branch `arrived` (chosen) | each landing a commit undone alone; a failed landing leaves the lane as it was; the arrival refuses as a whole and holds the later ones (reproduced, T4b, T5, T7, T13, and the trial of 2026-12-17) | nothing for each lane; the user ships the batch | the later lane resolves in its own worktree and checks the tree that ships (reproduced, T7b) | native: two local branches, `rebase --onto`, `fetch .`, `apply`, `update-ref` | a session commits, locally and unsigned, which the rule of the user forbade before |
| C. The local `main` as the branch of the batch | commits, so undone; but the local `main` holds commits no one reviewed, the state that made the gate of the coordinator read `origin/main` (verified, `claude_docs/skills/coordinator.md`) | as B | as B | native | the work arrives as commits, not unstaged |
| D. A worktree where one integrator session merges every lane | each merge a commit | as B | the integrator owns neither side of a content conflict | one more session against the cap of three | a new role |

## Decision

- Chosen: B, as the user answered To decide 1 (a), 2 (a) and 3 (b) of the design.
- A finished lane lands: `/consegna` commits its work locally with `git -c
  commit.gpgSign=false`, rebases it onto `landed`, resolves the mechanical conflicts
  there by rule, checks the landing commit with `task verify`, `claude_docs/checks` and
  `git diff --check`, moves `landed` by a fast-forward only, then applies
  `arrived..landed` to the main checkout with plain `git apply`, and moves `arrived` by
  a compare-and-swap. `/implementa` refreshes a lane on a changed base the same way, and
  undoes its commit.
- Every batch ships as one pull request, whatever the levels of its lanes; a lane that
  changes the files of the coordinator lands only into an empty batch, closes it until
  it merges, does not arrive, and is shipped by the user from its worktree.
- No session pushes, and the user makes and signs every commit that leaves the PC.
- Why it wins: it wins the three heaviest drivers, nothing lost (each landing a commit,
  an arrival that writes all or nothing), the time of the user (nothing for each lane)
  and conflicts resolved by the owner of the later change on the tree that ships. It
  loses on consistency, since sessions now commit: accepted because the commits are
  local, unsigned and refused by GitHub on any branch, as the user authorized.
- Details: `claude_docs/skills/landing.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | the time of the user: a cycle for each lane, and a rebase for each later pull request | `.github/settings.json`: strict checks, no update button; CI takes about 2 minutes a pull request (`CONTRIBUTING.md`) | lanes rarely ran in parallel |
| A | nothing lost, and conflicts: markers in the main checkout, which only the user fixes, and no record for each lane | T1, T4 of the design | the user wanted to resolve conflicts in an editor, and no session to commit |
| C | consistency, and the wish of the user: the work arrives as commits, and the local `main` holds commits no one reviewed | `claude_docs/skills/coordinator.md`, "The gate" | the user wanted new lanes to see the batch with no branch of its own |
| D | conflicts, by an integrator that owns neither side, and native, by a session against the cap | `claude_docs/skills.md`, "Lanes": at most three sessions | many lanes landed at once with conflicts across several |
| The arrival run by the user, one command when they want to see the batch (To decide 1 b) | the time of the user, and "when a lane finishes" | the request | the user wanted no lane ever to write in the main checkout |
| The files of the coordinator arrive like any lane's (To decide 2 b) | consistency with ADR 0103, Q10: the coordinator would run files no one reviewed, and its gate would close until the batch merged | ADR 0103, Q10; `claude_docs/skills/coordinator.md`, "The gate" | the user lifted Q10 |
| A lane at the full level in a batch of its own (To decide 3 a, the recommended) | the time of the user: the user chose one cycle for every batch | the answer of the user, 2026-12-16, confirmed 2026-12-17 | a revert of a batch took back a lane that was fine |
| `merge=union` on the register | fail loud: rows left out of order, and no check read the order | T2 of the design | the register were not ordered |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A session signs with the key of the user, since a plain rebase signs again | every git command of a lane that can make a commit runs as `git -c commit.gpgSign=false` | the trial of 2026-12-17: no `gpgsig` on any commit of the landings and the refresh, and a plain rebase of the control signed with a throwaway key |
| A commit of a lane leaves the PC | no session pushes; GitHub refuses an unsigned commit on every branch | `.github/settings.json`, the ruleset `all-branches`, `required_signatures`, whose rules Settings compares every day (`claude_docs/topics/ci/github.md`) |
| An arrival overwrites an edit of the user, or the main checkout holds a later landing without an earlier one | plain `git apply`, atomic; `arrived` moved only after a whole arrival, from the value read before | the trial: an arrival refused by an edit of the user writes nothing, and holds the next one; both arrive by the same command once the edit moved |
| A mechanical resolution goes wrong silently: a marker left, a register out of order | `claude_docs/checks` fails on both; `git diff --check` on the landing commit; `git range-diff` in the reply | both checks red on a planted fault and silent before the change (the report of the implementation) |
| A failed landing leaves the lane changed | back to the commit before the rebase, P, by `git reset --hard P`, then `git reset HEAD~1`, also after a refused fast-forward, whose second rebase aborts to the first; a refresh that meets a conflict it cannot resolve aborts the same way | the trial: a content conflict, a failed check, and a conflict on the second pass each leave the status of the lane as it was, and so does a refresh on a conflict; on the text before the critique the last two failed |
| Two landings at once overwrite each other | `landed` moves by a fast-forward only | the trial: the second `git fetch . BRANCH:landed` refused, then landed after a new rebase |
| The files of the coordinator reach the main checkout before their review | such a lane lands only into an empty batch, closes it, and does not arrive; an empty batch moves to the `main` the user pulled, so a pull never leaves such a lane held for good | the trial: held by a non-empty batch, landed into an empty one without an arrival after a merge of a bot that the user pulled, and the next lane held |
| The close resets `landed` with the batch not on `main`, or removes a lane that landed meanwhile | the close block joined by `&&`, since zsh goes on after a failure; `main` moved by a fetch while the main checkout still holds the commit of the batch, so no landing starts before the reset | the trial: the block stops at its check on an edit of the user, a landing in that window is held, and the block run again from the reset closes the batch; on the text before the critique it reset `landed` anyway |
| A revert of a batch takes back lanes that were fine | a fix forward, or a new landing that reverts one lane | none: the cost the user accepted with To decide 3 (b), a hope that a batch rarely needs a revert |
| The coordinator acts by the rules of before until increment 3 of the design ships, and its comparison of `git status` of the main checkout cannot tell an arrival from a stray write | the reply of each landing names the files that arrived; its open points in `claude_docs/skills/landing.md` | none until that increment: a hope |

## Confirmation

- `claude_docs/checks` fails on a conflict marker in `claude_docs/` or `CLAUDE.md`, and
  on a register whose numbers do not strictly increase.
- The trial of the landing, kept in the report of the implementation; the first real
  landing tests the text of the skills. Nothing in CI reads `claude_docs/` or the
  skills (ADR 0103, Q2).

## Critique

- `claude_docs/reports/reviews/2026-12-17-implementation-landing-lanes.md`, "Independent
  critique", on the diff of increments 1 and 2. The design was attacked first, in its
  section 15: the strongest objection, that a plain rebase signs again with the key of
  the user, was accepted, and the rule `-c commit.gpgSign=false` is binding.

## Consequences

- A lane holds commits of its own, local and unsigned, and moves the shared branches
  `landed` and `arrived`; the main checkout gets the batch as uncommitted changes; the
  user ships it with the blocks of the ship file.
- A revert of a batch takes back every lane in it; `task verify` runs at each landing.
- A lane that changes the coordinator closes the batch, so the lanes that finish after
  it wait for its merge.

## Revisit when

- The waits for a merge grow: lanes would then open from `landed`, which changes the
  command that opens a lane, the allowlist of the coordinator and its gate.
- Claude Code isolates a session started in a linked worktree from writing outside it.
