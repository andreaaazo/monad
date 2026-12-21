<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# A worktree for each work: the evidence for ADR 0043

- Skill: none, a study kept because it leads to ADR 0043.
- Commit read: `4885269`, with the uncommitted changes of the checkout and the worktrees
  of `.claude/worktrees/`, on 2026-12-20.

## Question

Why did no work of the sessions reach the branch of the user through `/consegna`, and
how does a work reach it with its conflicts resolved before the pull request?

## Evidence

- Five sessions ran at once. One wrote in the checkout of the user; the others in a
  worktree each, `server-disks-spec`, `secure-boot-spec`, `design-secrets-sops-nix`, made
  from `a2a46b1`, seven commits behind the checkout. None committed, as `CLAUDE.md` said.
- A work in a worktree came back as a patch to apply by hand, or as files to copy:
  `secure-boot-design-3.patch` waited in its worktree. A skill of the next step, started
  in the checkout, did not see it: on 2026-12-19 `/progetta` stopped on a spec not yet
  copied there.
- The checkout held the changes of four works at once, some in the same files
  (`progetta/SKILL.md`, the checklist of `/revisiona`, the register of the ADRs), so
  `/consegna`, which adds "each path of the change, and only those", could not tell one
  work from another.
- Two works took the ADRs 0024 to 0031 for different decisions; one was renumbered 0035
  to 0042 by hand.

## The flow

1. The first skill of a work makes its worktree from the default branch; each next step
   names it, and a session that starts elsewhere enters it.
2. Each skill that changed files commits there, as the user, by the convention of
   `CLAUDE.md`, signed as git is set (the user decided, 2026-12-20).
3. `/consegna` merges the default branch into the branch of the work, resolves the
   conflicts and the numbers of the ADRs there, and runs the verify.
4. It checks that the checkout of the user is clean on the default branch, and brings
   the work there by a squash merge, not committed: the user reads it as git shows it.
5. The user creates the branch, commits once, pushes and opens the pull request; after
   the merge, the worktree is removed.

## Independent critique

- Level: normal, because it changes skills and `CLAUDE.md`, whose failure is silent.
- Critic: `.claude/agents/critic.md`.
- Count: 10 findings: 10 accepted, 0 rejected, 0 to decide; 0 withdrawn after the
  rebuttal. Cost: 54642 tokens, 2 minutes. No blocking finding: the fixes were made with
  no second review, by ADR 0034.

### Brief

```text
Find what is wrong. Each finding with evidence anyone can rerun, and its gravity (blocking, important, minor) by the "Scale of gravity" of `/home/andreaaazo/Dev/monad/monados/.claude/skills/revisiona/checklist.md`.

Read first: `/home/andreaaazo/Dev/monad/monados/CLAUDE.md` (as it is today, before the change).

## The work

A change, not applied yet, to the harness of the project `monados` (in the git repository `/home/andreaaazo/Dev/monad`, project root `monados/`). Two copies of the touched files: `/home/andreaaazo/Dev/monad/.claude/worktrees/anti-loop-reviews/flow-patch/before/monados` (today) and `.../flow-patch/after/monados` (with the change). See it with:
`cd /home/andreaaazo/Dev/monad/.claude/worktrees/anti-loop-reviews/flow-patch && diff -ruN before/monados after/monados`
It edits `CLAUDE.md`, `.claude/skills/{consegna,implementa,devops-implementa,revisiona}/SKILL.md`, `claude_docs/{skills.md,critique.md,decisions/README.md}`, and adds `claude_docs/decisions/0043-...md` and `claude_docs/reports/studies/2026-12-20-a-worktree-for-each-work.md` (their critique is PENDING on purpose). Every other file of the project, the skills it does not touch included, is in `/home/andreaaazo/Dev/monad/monados/` as it is today: read there each skill that the flow passes through, whole.

## The request, as the user gave it (translated from Italian)

Five sessions worked in parallel; their work stayed uncommitted in worktrees or mixed in the user's checkout, and came back as patches to copy by hand. The user decided: each work has its own git worktree; the sessions commit there, as the user alone (signed with the user's key, as git is set), with the commit convention (one header line `type(scope): subject`, no body, no trailers, no Co-Authored-By); `/consegna` merges the user's branch (the default branch, aligned with GitHub) into the work's branch and resolves the conflicts locally, then brings the work into the user's checkout as a squash merge, staged and not committed, so the user reads it with git; then it gives the commands with which the user creates the branch, commits once, pushes and opens the pull request. Claude never pushes or opens a pull request.

## The bar

In `/home/andreaaazo/Dev/monad/monados`: `claude_docs/principles.md`, `.claude/skills/revisiona/checklist.md`, `claude_docs/critique.md`, `claude_docs/skills.md`, `claude_docs/skills/learning.md`, `claude_docs/README.md`, `claude_docs/templates/adr.md`, `CLAUDE.md`; and the changed files in the `after` copy. Read each whole.

## The question

Does the change do what the user asked, no less and no more? Walk a work through the whole flow (`/pm-definisci` or `/progetta` → `/revisiona` → `/implementa` → `/revisiona` → `/consegna`, and an audit such as `/security-analizza` → `/implementa`) and find: a skill that still says or does something the new rules contradict (do not commit, the uncommitted changes, the checkout, a patch, "since the last commit"); a step with no owner (who makes the worktree, who names it to the next session, how a new session finds it); a git step of `/consegna` that fails or loses work (the squash with untracked files, a checkout that is a monorepo, the default branch behind the forge, a fix after the pull request is open, the worktree removed with work in it); an ambiguity a session would read two ways (what "a work" is, "the first skill"); and the ADR and the study against the template, the budgets of words and the files they cite.

By words: no `WebFetch`, no long test, nothing written in any working tree or copy, no git command that changes anything. Your reply holds 400 words at most.
```

### Reply

```text
- What I had: the before and after copies, the user's request, and the bar. The brief did not tell me what to conclude. Where the change's critique is marked PENDING, I judged the change myself rather than any critique of it.
- Tools: Read, Bash, WebSearch, SubagentHandback. I used only Read and Bash, and ran trials only in a fresh repo under `/tmp`.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | A fix for an open PR, squashed onto the PR branch after the work merged main, stages other works' changes and leaves a conflict. | important | scratch repo: `git merge --squash work` on `pr` gives `A o`, `AA w` | reproduced | a clean squash under the same steps |
| 2 | A session isolated in a worktree may not run git in the user's checkout, so the squash step cannot run. | important | harness refused `git` in `/home/andreaaazo/Dev/monad`: "must stay in its own worktree" | reproduced | `/consegna` defined to run from the checkout |
| 3 | The next step points to a worktree that the close block's step 6 has already removed. | important | `after/.../consegna/SKILL.md` step 6 vs `claude_docs/skills.md:55`, 62 | verified | a rule saying an increment starts a new work |
| 4 | "A work" and "the first skill" are never defined, and no skill makes the worktree or names its branch. | important | grep finds no worktree-creating step in any after or untouched skill | verified | a skill line making it |
| 5 | `/devops-implementa` still reads only changes "since the last commit", so its self-review and critic miss commits the work already made. | important | `after/.../devops-implementa/SKILL.md:46`, `:108` | verified | those lines changed |
| 6 | The ADR says `.claude/worktrees/` is "excluded in the repository", but only this clone excludes it. | minor | `git check-ignore -v`: `.git/info/exclude:11` | verified | a tracked `.gitignore` entry |
| 7 | After a squash merge, `git branch -d` refuses the work branch, so close-block step 6 fails as written. | minor | scratch: "not fully merged" | reproduced | step 6 naming `-D` |
| 8 | The `/revisiona` description still says "the uncommitted changes". | minor | `after/.../revisiona/SKILL.md:6` | verified | — |
| 9 | The study says the worktrees were "five commits behind", but the count is 7. | minor | `git rev-list --count a2a46b1..4885269` → 7 | verified | another commit read |
| 10 | The ADR's Options cells say "yes" without evidence or how sure, as the template asks. | minor | ADR 0043 Options table; `templates/adr.md` | verified | — |

- Runner-up: the user pushes the work branch itself and the forge squash-merges it. That gives one commit and no checkout gate, and avoids findings 1 and 2. It loses only on the user reading the work in the checkout.
- Right as it is:
  - Claude never pushes or opens a PR.
  - The commit convention is kept word for word.
  - Signing works without a prompt (`commit.gpgsign=true`, `gpg.format=ssh`).
  - The squash into a clean checkout on an up-to-date main stages exactly the work.
  - The `critique.md` worktree line matches the new rules.
  - Budgets hold: the ADR is 581 of 600 words, the study 403 of 800, and `CLAUDE.md` 169 of 200 lines.
```

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted: a fix of an open pull request merges nothing, so the squash brings the fix alone | `consegna/SKILL.md`, "Up to date" | work: a path of git not tried |
| 2 | Accepted: when the session may not run git in the checkout, the squash is the first command of the user | `consegna/SKILL.md`, "Into the checkout of the user" and its commands | work: a limit of the isolation |
| 3 | Accepted: the next increment is a new work | `consegna/SKILL.md`, its next step; `claude_docs/skills.md` | work: a term not defined |
| 4 | Accepted: a work is what one pull request ships, and its first skill, started with no worktree named, makes it | `CLAUDE.md`, "How to work here" | work: a term not defined |
| 5 | Accepted: `/devops-implementa` reads the changes of the work from the default branch | `devops-implementa/SKILL.md` | work: a line left behind |
| 6 | Accepted, minor: excluded by `.git/info/exclude` of the clone | ADR 0043, "Risks" | - |
| 7 | Accepted, minor: the branches are deleted by force after a squash | `consegna/SKILL.md`, the close block | - |
| 8 | Accepted, minor: the description of `/revisiona` | `revisiona/SKILL.md` | - |
| 9 | Accepted, minor: seven commits behind | this report | - |
| 10 | Accepted, minor: each cell says how sure | ADR 0043, "Options" | - |

### Rebuttal

None: no finding of gravity blocking or important was rejected.

## Sources

- `git worktree list` and `git rev-list --count` on the repository, and the state of the
  sessions, read on 2026-12-20.
- `.claude/skills/consegna/SKILL.md` and `CLAUDE.md`, before this change.
