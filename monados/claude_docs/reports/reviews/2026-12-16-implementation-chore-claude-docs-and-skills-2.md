<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of chore-claude-docs-and-skills, 2026-12-16

Written on `HEAD` `e81ae006236b85866d7be0521a4bfe57c9af0b15` of the lane `lane/ci`, local
and not pushed, on top of the uncommitted work of the same lane, which is kept. Every
change is left uncommitted. Started by `/lead-coordina`. The second implementation of
this subject on this day: the first is
`claude_docs/reports/reviews/2026-12-16-implementation-chore-claude-docs-and-skills.md`.

It implements the points of the conversation, as `/lead-coordina` gave them, and
nothing else:

- (1) A fix of numbering. The lane `lane/skills` holds its own draft ADR 0103,
  `claude_docs/decisions/0103-claude-docs-coordinator-held-by-routes-and-hooks.md` in
  its worktree, taken before this lane wrote its ADR 0103 on the tags of the release;
  the coordinator did not tell this lane. This lane's ADR becomes 0104: its file name,
  its title line, its row in the register, and every reference to it in this lane.
- (2) The answer of the user of 2026-12-16 to "To decide" of the first implementation
  report, finding 1b of its critic: the ruleset on the tags first, and no check of the
  author of a release or of the commit of its tag in `release:publish` for now;
  `/implementa` adds it if the ruleset is ever turned off for long. Recorded in ADR 0104,
  where "The register" and "Reports" of `claude_docs/README.md` put a decision of the
  user on a report.

The review report `claude_docs/reports/reviews/2026-12-16-chore-claude-docs-and-skills.md`
is left as it is, a photo of its date: it names no ADR 0103.

## Level

Light, by the rule "the work changes nothing a machine, the ISO or the pipeline runs:
docs that change no rule" of "The level of a run" in `claude_docs/critique.md`. The
renumbering changes a label of a draft and its links. The answer of the user keeps
`release:publish` as it is, and changes no file that a machine, the ISO or CI runs. The
doors: both points are two-way doors, undone by reverting the files; the number is
free in every lane (below). `/revisiona` at the full level of the whole lane follows,
started by the coordinator.

## Files, in order

1. `claude_docs/decisions/0103-release-tags-only-by-monad-release.md` renamed to
   `claude_docs/decisions/0104-release-tags-only-by-monad-release.md` (an untracked
   file, moved with `mv`), and its title line `# 0104.`.
2. `claude_docs/decisions/README.md`: its last row, `[0104](0104-…)`.
3. `claude_docs/decisions/0096-github-settings-checked-by-monad-settings.md`, the
   "Critique": `ADR 0104`.
4. `claude_docs/decisions/0101-ci-target-architecture-rows-and-thin-yaml.md`, the row I7:
   `ADRs 0073 and 0104`. It names this ADR: the row is about `release:publish`, and the
   ADR 0103 of `lane/skills` is about the coordinator of `claude_docs/`.
5. `claude_docs/topics/release.md`: the row of `release:publish` and the open point "Not
   yet made" (`ADR 0104`); the open point "Not checked" now says what the user decided,
   in place of "the user decides".
6. `claude_docs/reports/reviews/2026-12-16-implementation-chore-claude-docs-and-skills.md`:
   15 lines, `ADR 0103` to `ADR 0104`, `` `0103…md` `` to `` `0104…md` ``, and the repo
   path of the ADR in the brief of its critic. The quotes of its brief and of its reply
   keep their words but for the number, since the number names the same draft.
7. `claude_docs/decisions/0104-release-tags-only-by-monad-release.md`: the answer of the
   user (below).
8. This report.

## The points

### 1. The number

- Done. Files 1 to 6.
- The number 0104 is free: on 2026-12-16 the worktrees of the root `.claude/worktrees/`
  held `0101`, `0102` and `0103` (`lane/ci`), `0103` (`lane/skills`), and none above
  `0100` in `lane/claude-docs`, `lane/self-improve` and `dx-tasks`; the register of
  `main` ends at 0100 (`git show main:monados/claude_docs/decisions/README.md`).
- The register of this lane now ends 0102, 0104: the row 0103 belongs to `lane/skills`,
  and comes into this register when this lane takes `main` again after that lane merges.
  `claude_docs/checks` fails on two ADRs of one number, not on a gap
  (`check_register` in `claude_docs/checks`).
- Left as it is, on purpose: line 426 of the first implementation report names
  `/home/andreaaazo/.claude/jobs/a6645981/tmp/runrepo/monados/claude_docs/decisions/0103-release-tags-only-by-monad-release.md`,
  the scratch copy its critic read. That file is still on disk under that name (`ls` of
  that folder on 2026-12-16); renaming the path would make the record false, and its
  slug names this ADR, not the one of `lane/skills`.
- Proof: no test covers the text of `claude_docs/`. `git grep -n -I -E '\b0103\b'` over
  the lane, tracked and untracked files, the locks and `assets/` aside, printed only line
  426 above before this report was written, which names 0103 to tell the story;
  `claude_docs/checks` exits 0 with no line.

### 2. The answer of the user to finding 1b

- Done, in ADR 0104 (file 7), by "An argued choice":
  - Options: a row "Both, and the check of the author of a release made before and of
    the commit of its tag", with its evidence;
  - Decision, "Chosen": `release:publish` does not check the author or the commit of the
    tag, the user's answer of 2026-12-16 and its condition; "Why it wins": the driver it
    loses on, secure, only while the ruleset is off;
  - Rejected: the same option, which loses on essential while the ruleset holds, and
    wins once it is turned off for long;
  - Risks: the row "Another key makes the release first with the attested ISO" names the
    check as the mitigation once the ruleset is turned off for long;
  - Critique: the strongest objection now ends with the user's answer;
  - Revisit when: the ruleset turned off for long, with the step for `/implementa`.
- `claude_docs/topics/release.md`, the open point "Not checked", says the same (file 5).
- Verified again on 2026-12-16, with GET requests only:
  `gh api repos/andreaaazo/monad/releases/tags/monados-20261214.7e15659d58b2` gave
  `author` `monad-release[bot]`, `target_commitish`
  `7e15659d58b2ce5daa09b8aa6fbca37fd628ad3f` and `immutable` `true`;
  `gh api repos/andreaaazo/monad/git/ref/tags/monados-20261214.7e15659d58b2` gave a
  `commit` object at that sha; `pkg/cmd/release/shared/fetch.go` of `cli/cli` at
  `v2.106.1` lists the fields `author` (line 25) and `targetCommitish` (line 38).
- Inferred, and so marked in the ADR: while the ruleset holds, the check would refuse
  nothing more, as only `monad-release` creates a tag `monados-*`.
- Proof: no test, as the decision keeps the code as it is; the "Confirmation" of ADR 0104
  holds unchanged.

## The surface on each host

None changes: no file of `modules/`, `core/`, `roles/`, `hosts/`, `installer/`, of the
scripts or of `.github/` changed in this run.

## Rollout

None: the run changes only `claude_docs/`. No machine updates for it, and no job of CI
runs anything new.

## What `task check` and `task test:unit` said

- `task check`, from `monados/`: exit 0, "all checks passed!", in 21 seconds.
- `task test:unit`, from `monados/`: exit 0, "95/95 successful", in 22 seconds. It reads
  the repo through `git+file://`, so it does not see the untracked files of this run: it
  shows only that the tracked tree still passes.
- `claude_docs/checks`: exit 0, no line, before and after the run. Once in between it
  printed, on this report, "a critique with no table under "Verdicts"": a report dated
  before 2026-12-17 is spared that table only by a line "- Count: 0 findings"
  (`check_critiques` in `claude_docs/checks`), now in "Independent critique".

## Verified, and not verified

- Verified: the references, by `git grep`; the number free in every worktree, by `ls`;
  the facts of the new option, by `gh api` and the source of `gh` at `v2.106.1`; that
  `lane/skills` never names this lane's ADR: `git grep -n -I -E 'release-tags-only|ADR 0103'`
  in its worktree, tracked and untracked files, finds only its own ADR 0103, on the hooks
  of `lead` and the coordinator.
- Not verified: nothing else this run claims.
- Not done, outside what was agreed: the numbering collision came from the coordinator,
  which did not tell this lane the number `lane/skills` held. Its bar is in `.claude/` and
  `claude_docs/skills.md`, which `lane/skills` holds ("One area, one lane" of
  `claude_docs/skills.md`), so this lane does not write there; the coordinator decides
  whether its bar gets a line.

## How to undo it

- Before the merge: rename `claude_docs/decisions/0104-release-tags-only-by-monad-release.md`
  back to `0103-…`, and revert by hand the lines of files 2 to 7, listed above; they are
  untracked or carry earlier work of the lane, so `git checkout` would drop that work
  too. Delete this report.
- After the merge: revert the pull request.

## Independent critique

- Level: light, by the rule above: docs that change no rule, and nothing a machine, the
  ISO or the pipeline runs. No subagent ran: a critic of a renumbering and of a
  decision the user took would cost more than it finds, and `/revisiona` at the full
  level attacks the whole diff of the lane next, this run included.
- Count: 0 findings, since no critic ran. Cost: none.
- My own read of the diff against the checklist of `/revisiona` and its "Scale of
  gravity" found two claims I had written into ADR 0104, both fixed, and the checks ran
  again after: "turned off, which the owner alone can do" had no source, and may not
  hold, since the token of `monad-settings` gets every permission of its App (ADR 0096),
  so it was dropped; "the check refuses nothing more" was not marked inferred, and now
  is.

## Sources

All read on 2026-12-16.

- The arguments of `/lead-coordina` for this run.
- `claude_docs/reports/reviews/2026-12-16-implementation-chore-claude-docs-and-skills.md`,
  "To decide" and the reply of its critic, finding 1 and its runner-up.
- `claude_docs/README.md` ("Reports", "An argued choice", "The register"),
  `claude_docs/critique.md` ("The level of a run"), `claude_docs/principles.md`, the
  checklist of `/revisiona`, `claude_docs/skills.md` ("Lanes"), `claude_docs/checks`
  (`check_register`).
- GitHub, with `gh` 2.107.0 and GET requests: the release and the tag ref of
  `monados-20261214.7e15659d58b2`; `cli/cli` at `v2.106.1`,
  `pkg/cmd/release/shared/fetch.go`.
