<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review rounds that do not end: the evidence for ADR 0034

- Skill: none, a study kept because it leads to ADR 0034.
- Commit read: `4885269`, with the uncommitted reports of the checkout and of the
  worktrees `server-disks-spec`, `secure-boot-spec` and `design-secrets-sops-nix`.

## Question

Why did four works run review after review for two days, and what ends a review where it
should end?

## Evidence

| Work | Reviews | With a blocking finding | Said "ready" |
| --- | --- | --- | --- |
| Design of the disks of the server | 4 | 4 | 0 |
| Design of secrets with sops-nix | 4 | 4 | 0 |
| Design of Secure Boot | 2 | 2 | 0 |
| Code of the TLP profiles | 15 | 1 | 4 |

- Each review of the disks fixed most findings of the one before, and the fix of the last
  blocking finding brought the next: a monthly md `repair` that can overwrite the good
  copy (review 2), a masked timer that matches no array (review 3), the mask on one array
  of several (review 4). Each was a detail of code, written in prose, that nothing ran.
  Its important findings went 8, 9, 8, 13.
- The code of TLP held from its fourth review on, by the words of each verdict. Most
  findings after it were facts of `claude_docs/`: a cut past a budget of words, a line of
  `tests.md` made false, sources dropped from `power.md`. Two were gaps in the tests
  (`2026-12-19-changes-10.md`, `2026-12-20-changes-3.md`), and one a budget of words
  broken, blocking (`2026-12-19-changes-7.md`). After each "ready", the next change opened
  a new round.
- What made each round: "not ready" while one important finding stood, a doc of
  `claude_docs/` out of line among them; no limit on rounds; and each review read the
  whole work again with new critics.

## How others end a review

Google's guide to code review, read on 2026-12-20:

- A reviewer should "favor approving a CL once it is in a state where it definitely
  improves the overall code health" (Standard).
- "LGTM With Comments": approve with comments open when "the reviewer is confident that
  the developer will appropriately address all the reviewer's remaining comments" (Speed).
- "Nit:" marks a point of polish that the author may ignore (Standard).
- A conflict goes up, to "a Technical Lead"; "Don't let a CL sit around" (Standard,
  "Resolving Conflicts").

"Design Docs at Google" (Malte Ubl, 2020): a design doc is "the place to write down the
trade-offs", not an implementation manual; the code starts once "further reviews are
unlikely to require major changes to the design", and the doc is updated as the code
teaches.

## What the rules would have done

| Work | Reviews | With ADR 0034 |
| --- | --- | --- |
| Disks | 4 | 2, then the user's answers |
| Secrets | 4 | 2: the user had settled its blocking finding |
| Secure Boot | 2 | 2, then the user's answers |
| TLP | 15 | 1 a change; 2 for the change of `-7`, blocking on a budget of words |

## Independent critique

- Level: normal, because it changes skills and the brief of the critic, whose failure is
  silent.
- Critic: `.claude/agents/critic.md`.
- Count: 9 findings: 8 accepted, 1 rejected, 0 to decide; 0 withdrawn after the rebuttal.
  Cost: 63115 tokens, 2 minutes. The second review, of the fixes alone: 2 findings, 2
  accepted, made with no third review, by ADR 0034.

### Brief

```text
Find what is wrong. Each finding with evidence anyone can rerun, and its gravity (blocking, important, minor) by the "Scale of gravity" of the checklist below as it stood BEFORE this change (read it with `git -C /home/andreaaazo/Dev/monad/.claude/worktrees/anti-loop-reviews show :monados/.claude/skills/revisiona/checklist.md`).

Read first: `/home/andreaaazo/Dev/monad/.claude/worktrees/anti-loop-reviews/monados/CLAUDE.md`.

## The work

A change, not committed, in the git worktree `/home/andreaaazo/Dev/monad/.claude/worktrees/anti-loop-reviews` (project root `monados/`). The index (staged) holds a baseline that mirrors the owner's checkout; the work is only what differs from it:
- `git -C /home/andreaaazo/Dev/monad/.claude/worktrees/anti-loop-reviews diff` (unstaged): edits to `monados/.claude/skills/revisiona/SKILL.md`, `monados/.claude/skills/revisiona/checklist.md`, `monados/.claude/skills/implementa/SKILL.md`, `monados/.claude/skills/consegna/SKILL.md`, `monados/.claude/skills/progetta/SKILL.md`, `monados/claude_docs/critique.md`, `monados/claude_docs/skills.md`, `monados/claude_docs/decisions/README.md`.
- Two new files, read whole: `monados/claude_docs/decisions/0034-a-work-gets-at-most-two-reviews-and-ready-with-fixes-ends-one-with-important-findings.md` and `monados/claude_docs/reports/studies/2026-12-20-review-rounds-that-do-not-end.md` (its "Independent critique" says PENDING on purpose, and so does the ADR's "Critique").
Read each changed skill whole, not only its hunks: a rule elsewhere in the same file may now contradict the change.

## The request, as the user gave it (translated from Italian)

Five Claude sessions ran the skills for two days and kept looping design → review → "not ready" → design, never reaching code. The user asked for a way, "as a large company does it", to stop these endless review loops, and approved these rules: a third verdict "ready with fixes" (only important findings stand, each with its fix and check, the author makes them with no new review); at most two reviews of the same work, the second only on the findings of the first and the diff that answers them, then what stands goes to the user, a third review only on the user's request; a fact of `claude_docs/` out of line is a minor finding; in a design, a detail only code can settle is minor when the design names the test of its increment that catches it; the critics of a second review get only the findings and the diff. Plus an ADR and the evidence that led to it.

## The bar

`monados/claude_docs/principles.md`, `monados/.claude/skills/revisiona/checklist.md`, `monados/claude_docs/critique.md`, `monados/claude_docs/skills.md`, `monados/claude_docs/skills/learning.md`, `monados/claude_docs/README.md` ("Limits", "Reports", "An argued choice", "When to write what", "The register"), `monados/claude_docs/templates/adr.md`, and `monados/CLAUDE.md`. Read each whole.

## The question

Does the change do what was asked, no less and no more? Find where it is wrong: a rule that contradicts another line of the skills or docs, a path through the flow of the skills (`/progetta`, `/revisiona`, `/implementa`, `/consegna`, `/devops-implementa`) that still loops or now dead-ends or lets a change ship with a blocking finding unseen by anyone, an ambiguity a session would read two ways (what "the same work" or "a second review" is), the fidelity of its docs (read the doc of each path first, write what it says the change does, then find where the skills do otherwise), the ADR against its template and the budgets of words, and every claim of the ADR and the study against the reports it cites (the reviews live in `monados/claude_docs/reports/reviews/` of the worktree and of the worktrees `/home/andreaaazo/Dev/monad/.claude/worktrees/server-disks-spec`, `secure-boot-spec`, `design-secrets-sops-nix`).

By words: no `WebFetch`, no long test, nothing written in any working tree. Your reply holds 400 words at most.
```

### Reply

```text
- Given: the uncommitted diff of 8 files, ADR 0034, the study, the bar, and the reviews of four worktrees. Not given: the author's verdict, and the critique of 0034 (PENDING on purpose). This report runs past 400 words because it has a blocking finding and six important ones.
- Tools: Read, Bash, WebSearch, SubagentHandback.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | ADR 0034 is over its 600-word budget, and `/consegna` stops on that. | blocking | `wc -w` gives 607; review `2026-12-19-changes-7.md:24-28` rated ADR 0014 at 607 blocking | verified | A word count under 600 that includes the header |
| 2 | After a second review, a blocking finding becomes important and its fix ships unread; the user did not ask for this. | important | `revisiona/SKILL.md:52-54`; ADR's driver-1 cell; disks review 2 | verified | A rule that rereads such a fix |
| 3 | An important finding with no fix or check now falls into "ready", and the open-point path is gone. | important | `checklist.md:67-71` against the baseline at `:66-70` | verified | A line that routes it elsewhere |
| 4 | A second design review that stays "not ready" dead-ends. | important | `/progetta` skips review → `/implementa` stops on "not ready" → `/progetta` (`implementa/SKILL.md:20-21`, `progetta:234-235`) | inferred | A second review can never say "not ready" |
| 5 | `/consegna` can stop a fixed change or ask for a third review. Reports carry dates, not times, so "dated after" fails the same day. A later fix report leaves "no such review". | important | `consegna/SKILL.md:54-60` | inferred | A rule on which implementation report counts |
| 6 | "The same work" reads two ways. | important | `revisiona/SKILL.md:49-51` | inferred | A definition that covers every case |
| 7 | The evidence is miscounted. | important | the review headers and verdicts | verified | A recount of the reports |
| 8 | ADR template gaps. | minor | `templates/adr.md` | verified | — |

Details:
- **#6, the readings of "the same work":**
  - a later redesign of the same subject;
  - a doc cut after "ready";
  - a `changes` or pipeline review that is not an increment.
- **#7, what the reports show:**
  - `2026-12-19-changes.md` reviews the installer ("G"), not TLP.
  - The TLP reviews number 15, over two increments; increment 1 had 13 of them.
  - 4 said "ready", not 5.
  - `-7` had a blocking finding, so the "0 in all" for blocking is wrong.
  - `2026-12-20-changes-3` found a test gap: its fixtures vary neither `cppc` nor the card count. That was not a fact of `claude_docs/`.
  - The ADR's "none with a blocking finding" is false for the designs: every design review had at least one.
  - TLP would not have been "1", because budget breaks stay blocking under "meets no gravity above".
- **#8, the template gaps:**
  - "Rejected" lacks its Evidence column.
  - The cells of "Options" do not say how sure they are.
  - "Critique: PENDING" does not say why.

There is also one minor I left out: `checklist.md` says it holds "never a fact of this project", yet the new line names `claude_docs/`.

- **Runner-up:** two reviews, with no demotion of blocking to important. After round 2, only the diff that fixes a blocking finding gets one scoped reread. It is cheap because the diff is small. It also keeps driver 1, which round 2 of the disks shows matters: a fix there brought a `repair` that can overwrite the good copy.

**Right as it is:**
- The next-step table in `skills.md` matches `revisiona/SKILL.md:191-198`.
- The 0034 register row is well formed, and its number follows 0033, which lives in the worktree `design-secrets-sops-nix`.
- The brief line in `critique.md` matches the brief rule for critics in `/revisiona`.
- The path through `/devops-implementa` still ends at `/consegna`.
- The disks and Secure Boot counts in the study match their reports.
```

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted: cut to 592 words, counting the whole file | `wc -w` gave 607; `CLAUDE.md`, "Writing": a file its budget, whole | held: `CLAUDE.md` |
| 2 | Accepted: for a blocking finding, the user may choose a reread of its fix alone | the bullet after "At most two reviews" in `revisiona/SKILL.md` | work: the demotion was not in the text the user approved |
| 3 | Accepted: an important finding with no fix goes to "To decide"; the open point is back | the verdict of the "Scale of gravity" | work: the rule dropped a case |
| 4 | Accepted: `/implementa` goes on with a newer design that answers a second review | the first paragraph of `implementa/SKILL.md` | work: a gate not updated |
| 5 | Accepted: `/consegna` reads the review that the report of the fixes names | the review bullet of `consegna/SKILL.md` | work: a gate not updated |
| 6 | Accepted: a design and the designs that answer its reviews, or a change and its fixes; a new request starts a new work | the bullet "At most two reviews" | work: a term not defined |
| 7 | Accepted: `2026-12-19-changes.md` reads `e0fc8a1`, the installer; 15 reviews of TLP, 4 ready, `-7` blocking; the study and the ADR recounted | the commit and verdict of each review, by `grep` | held: `claude_docs/README.md`, "Verify each of its facts again before you use it" |
| 8 | Accepted: an Evidence column, how sure, the critique filled | `claude_docs/templates/adr.md` | - |
| 9 | Rejected, minor: the checklist already names the docs of the harness | `checklist.md:11,13,16,21` name `claude_docs/` | - |

### Rebuttal

None: no finding of gravity blocking or important was rejected.

### Brief of the second review

```text
Second review, scoped: judge only the fixes made for your findings 1 to 8, and whether each fix breaks something in the lines it touches. Same rules as before: evidence anyone can rerun, gravity by the pre-change "Scale of gravity", nothing written in any working tree, 300 words at most.

The fixes, all in /home/andreaaazo/Dev/monad/.claude/worktrees/anti-loop-reviews/monados (read the current files; `git -C /home/andreaaazo/Dev/monad/.claude/worktrees/anti-loop-reviews diff` shows the whole change against the baseline):
1. ADR 0034 rewritten and cut: `wc -w` on the whole file.
2. `.claude/skills/revisiona/SKILL.md`, the two bullets that start "At most two reviews" and "What still stands after a second review": for a blocking finding, the user may choose a reread of its fix alone, as a third review.
3. `.claude/skills/revisiona/checklist.md`, the verdict bullet of "Scale of gravity": an important finding with no fix goes to "To decide"; an open point written by the author or the user no longer stands.
4. `.claude/skills/implementa/SKILL.md`, its first paragraph: the stop on a design "not ready" now exempts a newer design that answers a second review.
5. `.claude/skills/consegna/SKILL.md`, the bullet that starts "Read the latest review of this change": it reads the review that the report of the implementation names as the one whose fixes it made.
6. The definition of "the same work" in the "At most two reviews" bullet.
7. The study's "Evidence", "What the rules would have done" and "Sources", and the ADR's "Context": recounted.
8. The ADR's "Options" (how sure), "Rejected" (Evidence column), "Critique".
Your minor on `checklist.md` naming `claude_docs/` was rejected: `checklist.md:11,13,16,21` already name `claude_docs/`.
```

### Reply to the second review

```text
- Given: the fixes for my findings 1 to 8 in the current files, plus the whole diff. I judged only those fixes and the lines they touch. I accept your rejection of my minor on `claude_docs/`: `checklist.md` already names it at lines 11, 13, 16 and 21.
- Tools: Read, Bash, WebSearch, SubagentHandback.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 2 | The reread the user may choose for a design never runs: the newer design skips review and `/implementa` lets it pass. | important | `progetta/SKILL.md:234-235`, `skills.md:64`, `implementa/SKILL.md:20-21` | verified | `/progetta` or `/implementa` routing it back to `/revisiona` |
| 7 | The study's TLP row gives verdicts where the other rows give a count of reviews, so it does not show the cap working. | minor | study, "What the rules would have done", row TLP | verified | A count of reviews in that row |

For #2, the path:
1. A blocking finding still stands after a second review of a design, and the user chooses a reread of its fix. The finding then stays blocking, so the verdict is "not ready".
2. The next step is `/progetta`. Its new design "answers a second review", so `/progetta` names `/implementa` and skips `/revisiona`.
3. `/implementa` no longer stops on "not ready" when a newer design answers a second review, so it builds the code.

The reread the user chose never happens, and the code is reviewed only later, as code. The fix would route a design that carries a chosen reread to `/revisiona <design>`, scoped to that one fix.

- Runner-up: drop the user's choice of a reread for designs, since the code review that follows reads the fix anyway; only code then needs the scoped third review.

**Right as it is:**
1. ADR 0034 is 592 words with its header, under 600. The study is 591 words without its "Independent critique", under 800.
2. For code, the reread of a blocking fix is sound: the finding stays blocking, the verdict "not ready", and the next step `/implementa` then the third review.
3. The checklist's verdict bullet: an important finding with no fix goes to "To decide", and an open point written by the author or the user clears it. Every important finding now has a route.
4. `/consegna` accepts the review that the report of the implementation names, which removes the problem of same-day dates and of a fix report dated later.
5. "The same work" now covers a design with its redesigns, a change with its fixes, and a new request. I found no reading that goes two ways.
6. The recounts hold against the reports: 15 TLP reviews, 4 "ready", 1 blocking (`-7`), 2 test gaps, and every design review with a blocking finding.
7. The ADR's "Options" say how sure each cell is, "Rejected" has its Evidence column, and "Critique" names the study and its strongest objection.
```

### Verdicts of the second review

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 2 | Accepted, the runner-up: the reread of a blocking fix holds for code; in a design the review of its code reads it | the bullet "What still stands" of `revisiona/SKILL.md` | work: a choice with no route |
| 7 | Accepted: the row counts reviews | the study, "What the rules would have done" | - |

## Sources

- The reviews, in `claude_docs/reports/reviews/`: `2026-12-20-design-the-disks-of-the-server.md`
  to `-4` (worktree `server-disks-spec`); `2026-12-19-design-secrets-with-sops-nix.md`,
  `2026-12-20-design-secrets-with-sops-nix.md` to `-3` (worktree
  `design-secrets-sops-nix`); `2026-12-20-design-secure-boot.md` and `-2`; and
  `2026-12-19-changes-2.md` to `-12`, `2026-12-20-changes.md` to `-4`.
- `https://google.github.io/eng-practices/review/reviewer/standard.html` and
  `https://google.github.io/eng-practices/review/reviewer/speed.html`, read on
  2026-12-20.
- `https://www.industrialempathy.com/posts/design-docs-at-google/`, published
  2020-07-06, read on 2026-12-20.
