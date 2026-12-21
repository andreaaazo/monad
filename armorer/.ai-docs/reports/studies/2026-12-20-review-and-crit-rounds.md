<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review and crit rounds that do not end: the study for ADR 0016

- Skill: none, a study kept because it leads to ADR 0016.
- Read: the folder `armorer/`, not in git, on 2026-12-20.

## Question

What ends a review and a crit where they should end, before Armorer loops as the operating
system of the monorepo did (the user, 2026-12-20)?

## What Armorer has

- Two gates that judge the same work again after each fix: `/revisiona`, "ready" or "not
  ready", and `/direzione-critica`, "ready" or "revise". Each held the work back while one
  important finding stood, and neither had a limit on rounds.
- So far, two crits and no review: `.ai-docs/reports/crits/` holds
  `2026-12-20-design-systems-colour-foundations.md` and its second.
- `.ai-docs/codex.md` says `.agents/skills/` holds links only; each of its 23 folders was
  a copy, the same today, so a change to a skill would have reached Claude Code and not
  Codex. They are links again.

## How others end a review

Google's guide to code review, read on 2026-12-20:

- A reviewer should "favor approving a CL once it is in a state where it definitely
  improves the overall code health" (Standard).
- "LGTM With Comments": approve with comments open when "the reviewer is confident that
  the developer will appropriately address all the reviewer's remaining comments" (Speed).
- "Nit:" marks a point of polish that the author may ignore (Standard); the crit already
  has it, as "Preference".
- A conflict goes up, to "a Technical Lead"; "Don't let a CL sit around" (Standard,
  "Resolving Conflicts").

"Design Docs at Google" (Malte Ubl, 2020): a design doc is "the place to write down the
trade-offs", not an implementation manual, and the code starts once "further reviews are
unlikely to require major changes to the design".

## Why two

- One round leaves the fix of a blocking finding unseen, and a fix written without a run
  or a render is often wrong again.
- A third round reads a work that the second already changed, so it finds new faults, not
  fewer: rounds shift, they do not converge.
- After the second, what stands is a choice, and the user makes it.

## Independent critique

- Level: normal, because it changes skills and the brief of the critics, whose failure is
  silent.
- Critic: `.claude/agents/critic.md`.
- Count: 9 findings: 7 accepted, 2 rejected, 0 to decide; 2 withdrawn after the rebuttal.
  Cost: 67673 tokens, 2 minutes. The second review, of the fixes alone: 3 findings, 1
  accepted, 2 rejected, made with no third review, by ADR 0016.

### Brief

```text
Find what is wrong. Each finding with evidence anyone can rerun, and its gravity (blocking, important, minor) by the "Scale of gravity" of `before/armorer/.claude/skills/revisiona/checklist.md` (the version before this change).

Read first: `/home/andreaaazo/Dev/monad/.claude/worktrees/anti-loop-reviews/armorer-patch/after/armorer/CLAUDE.md`.

## The work

A change to Armorer, a design-system project that is not in git. Two copies in `/home/andreaaazo/Dev/monad/.claude/worktrees/anti-loop-reviews/armorer-patch/`: `before/armorer` (as it is today) and `after/armorer` (with the change). See the change with:
`cd /home/andreaaazo/Dev/monad/.claude/worktrees/anti-loop-reviews/armorer-patch && diff -ruN --no-dereference before/armorer after/armorer`
It edits `.claude/skills/{revisiona/SKILL.md,revisiona/checklist.md,implementa,consegna,progetta,direzione-critica,direzione-esplora,brand-disegna,sistema-progetta,ux-progetta,copy-scrive}`, `.ai-docs/{critique.md,crit.md,skills.md,decisions/README.md}`; adds `.ai-docs/decisions/0016-...md` and `.ai-docs/reports/studies/2026-12-20-review-and-crit-rounds.md` (its "Independent critique" and the ADR's "Critique" are PENDING on purpose); and turns the 23 folders of `.agents/skills/` from copies into symlinks to `../../.claude/skills/<name>`. Read each changed skill whole, not only its hunks.

## The request, as the user gave it (translated from Italian)

The skills of another project of the same monorepo looped for days: design → review → "not ready" → design, never reaching code. There the user approved, "as a large company does it": a third verdict "ready with fixes" (only important findings stand, each with its fix and check, the author makes them with no new round); at most two reviews of the same work, the second only on the findings of the first and the diff that answers them, then what stands goes to the user, a third only on the user's request; a fact of the AI docs out of line is minor; in a design, a detail only code can settle is minor when the design names the test of its increment that catches it; the critics of a second round get only the findings and the diff. The user now asked for the same rules in Armorer, which has a second gate of its own, the crit of `/direzione-critica` ("ready" or "revise"), so that neither the review nor the crit can loop.

## The bar

In `after/armorer`: `.ai-docs/principles.md`, `.claude/skills/revisiona/checklist.md`, `.ai-docs/critique.md`, `.ai-docs/crit.md`, `.ai-docs/skills.md`, `.ai-docs/skills/learning.md`, `.ai-docs/agency.md`, `.ai-docs/codex.md`, `.ai-docs/README.md`, `.ai-docs/templates/adr.md`, and `CLAUDE.md`. Read each whole.

## The question

Does the change do what was asked, no less and no more? Find where it is wrong: a rule that contradicts another line of the skills or docs; a path through the flow (the design skills → `/direzione-critica` → `/progetta` or `/implementa` → `/direzione-critica` on what is built → `/revisiona` → `/consegna`) that still loops, dead-ends, or ships a blocking finding no one saw; a gate in `/implementa` or `/consegna` that stops a work the rules let go on, or lets one go that they hold; an ambiguity a session would read two ways; the fidelity of the docs to the skills; the symlinks of `.agents/skills/` against `.ai-docs/codex.md`; and the ADR and the study against the template and the files they cite. Also check that the change names no path, ADR or report of the other project's AI docs.

By words: no `WebFetch`, no long test, nothing written in any working tree or copy. Your reply holds 400 words at most.
```

### Reply

```text
- What I was given: the before and after copies, the request, the bar, and the files to read. I was not given the author's verdict or reasoning, and none of the gates' runtime behaviour, because I only read the text. This report runs past 400 words because it has four blocking findings.
- Tools: Read, Bash, WebSearch (not used), SubagentHandback.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | When a crit of what is built says "ready with fixes", `/implementa` makes the fixes and skips the crit, but `/consegna` still requires a crit that says "ready" and is dated on or after the new implementation report, so it stops and names `/direzione-critica`. That starts a second crit the rules do not call for (no "revise" came first), so the crit can still loop. | blocking | `after/armorer/.claude/skills/consegna/SKILL.md:50-52` was not changed by the diff | verified | a line in `/consegna` that accepts "ready with fixes" once an implementation report names that crit |
| 2 | After a second review or crit, once the user has decided and `/implementa` has made the fixes, `/implementa` still names `/revisiona` and `/direzione-critica`, which starts a third round nobody asked for. `skills.md:87-89` says a run "that answers a second one" names the step after "ready", but the `skills.md` table row for `/implementa` leaves this out too. | blocking | `.claude/skills/implementa/SKILL.md:114-117`; `.ai-docs/skills.md:87-89` against `:96` | verified | none in the text |
| 3 | In the same case, `/consegna` reads the second review, which the implementation report names, still says "not ready", and stops. The work ends there unless the user asks for a third review. | blocking | `consegna/SKILL.md:64-67` | verified | a `/consegna` rule that lets the user's decision on a second review stand in for that verdict |
| 4 | The crit gate in `/progetta` still stops whenever the latest crit says "revise". Unlike `/implementa`, it has no exception for a design that answers a second crit, so after the user decides the work reaches a dead end. | blocking | `progetta/SKILL.md:83-86` against `implementa/SKILL.md:23-24` | verified | a matching exception in `/progetta` |
| 5 | "No newer design answers as a second review/crit" can be read two ways, and no design report records which review or crit it answers. A session has to guess whether the gate applies. | important | `implementa/SKILL.md:21-24`; `progetta/SKILL.md` has no such field in its report | verified | a report field that is named and written |
| 6 | When a crit of a design-skill design says "ready with fixes", the gates in `/progetta` and `/implementa` pass whether or not the fixes were made, so important findings can reach code without anyone seeing them. | important | `progetta/SKILL.md:83-85`, `implementa/SKILL.md:22-24` | inferred | a gate that checks for a newer design naming that crit |
| 7 | The ADR's Confirmation says the `/staff-pianifica` retrospective "counts the reports of each subject". That skill and `learning.md` read the Skill, Level and Count lines and count nothing per subject, so nothing fails when a third round happens. | minor | `staff-pianifica/SKILL.md:75-80`; `learning.md:30` | verified | a line in the retrospective that counts rounds |

There are 2 more minor findings. The study's "PENDING" does not say why no critic ran, which `.ai-docs/README.md:90` asks for. `codex.md` says the project has no `.codex/config.toml`, but one exists; this was already there before the change.

- Runner-up: lift the round limit into the gates (`/consegna`, `/progetta`, `/implementa`) instead of the skills' "next step" lines. A gate that counts the rounds can never loop, while advice in "next step" lines is ignored by the gates, as findings 1 to 4 show.
- Right as it is:
  - All 23 links in `.agents/skills/` resolve, are relative as `codex.md` says, and the old copies were identical to the skills.
  - The change names no path, ADR or report of the other project; it mentions it only as "the operating system of the monorepo".
  - The ADR has every section of the template, and "Decided by" is a value the template allows.
  - The verdict rules in `crit.md` and `checklist.md` match each other and the request.
  - The second-round brief in `critique.md` is right.
```

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted: the crit bullet of `/consegna` takes a crit "ready with fixes" that the report of the implementation names | `consegna/SKILL.md`, the crit bullet | work: a gate not updated |
| 2 | Rejected, then withdrawn: after the answers a second round says "ready with fixes" | `revisiona/SKILL.md:53-55,156`; `direzione-critica/SKILL.md:51-53,135` | - |
| 3 | Rejected, then withdrawn: as 2 | as 2 | - |
| 4 | Accepted: `/progetta` and `/implementa` hold the same crit gate | `progetta/SKILL.md`, `implementa/SKILL.md` | work: two gates out of step |
| 5 | Accepted: the exemption for a newer design is gone | `implementa/SKILL.md` | work: a term not defined |
| 6 | Accepted: a crit "ready with fixes" stops `/progetta` and `/implementa` until a newer design names it and makes its fixes | as 4 | work: a gate that let fixes pass unmade |
| 7 | Accepted, minor: "Confirmation" says no check counts the rounds | ADR 0016 | - |
| 8 | Accepted, minor: the critique is filled | this report | - |
| 9 | Accepted, minor, outside the change: `codex.md` says there is no `.codex/config.toml`, and one exists | `ls .codex` | - |

### Rebuttal

```text
Rebuttal of findings 2 and 3, and a scoped second review of the fixes. 300 words at most; same rules: evidence anyone can rerun, nothing written anywhere.

Rebuttal (withdraw each, or keep it with new evidence):
- #2 and #3 assume a second review or crit still says "not ready"/"revise" once the user has decided. It does not: the verdict is written after the answers (`after/armorer/.claude/skills/revisiona/SKILL.md:156`, "Then the verdict, after the answers"; `direzione-critica/SKILL.md:135`), an answered "To decide" no longer holds the work back (`revisiona/SKILL.md`, Phase 3), and a blocking finding whose fix the user chose "counts as important" (`revisiona/SKILL.md:53-55`, `direzione-critica/SKILL.md:51-53`). With only important findings standing, the verdict is "ready with fixes" (`checklist.md`, "Scale of gravity"; `crit.md`, "Gravity and the verdict"). Then `/implementa` names the next step of "ready" (its last paragraph), and `/consegna` accepts a review "ready with fixes" that the report of the implementation names. The one case where `/implementa` names a third review is the reread the user chose for a blocking fix in what is built, which is meant.

Fixes made, in `after/armorer` (`diff -ruN --no-dereference before/armorer after/armorer`):
1. `consegna/SKILL.md`, the crit bullet: a crit "ready" dated on or after the report of the implementation, or one "ready with fixes" that a report of the implementation names and whose fixes it made.
4, 5, 6. The exemption "no newer design answers as a second review/crit" is gone from `implementa/SKILL.md` (after the answers, a second round no longer says "not ready" or "revise"). Instead, `implementa/SKILL.md` and `progetta/SKILL.md` stop on a crit "ready with fixes" while no newer design names it and makes its fixes.
7. ADR 0016, "Confirmation": no check; the Verdict of each review and crit says first or second round.
Your minor on `codex.md` and `.codex/config.toml` predates the change: left to the user.

Judge only these fixes, the lines they touch, and the rebuttal.
```

### Reply to the rebuttal and the second review

```text
- I was given the rebuttal of my findings 2 and 3, the claimed fixes, and the after copy. I was not given a new diff summary beyond those claims; I judged only those lines.
- Tools: Read, Bash, WebSearch (not used), SubagentHandback.

**I withdraw findings 2 and 3.** The rebuttal's evidence holds. The verdict is written only after the user answers (`revisiona/SKILL.md:156-157`, `direzione-critica/SKILL.md:135`), and a blocking finding whose fix the user chose counts as important (`revisiona/SKILL.md:53-55`). So a second round after the answers says "ready with fixes", which `/implementa` and `/consegna` now let through.

**Fixes I checked and accept:**
- Finding 1: the crit bullet in `consegna/SKILL.md:50-54` now accepts a crit "ready with fixes" that an implementation report names. This holds.
- Findings 4 and 6: `progetta/SKILL.md:84-86` and `implementa/SKILL.md:22-24` agree with each other.
- Finding 7: ADR 0016 lines 67-68 now honestly say "None by a check".

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 8 | The new gates pass only when a newer design "names it and makes its fixes", but no design skill's report is required to name the crit it answers. A properly fixed design can still be stopped, or let through only by chance. This is finding 5 again, now attached to the new gate. | important | `awk '/^## Report/,0' .claude/skills/{sistema-progetta,ux-progetta,brand-disegna,copy-scrive,direzione-esplora}/SKILL.md \| grep -i crit` finds no item that names the crit being answered | verified | a report item in each design skill that names the crit it answers |
| 9 | The rebuttal says a design or a fix never answers a second round that still says "not ready" or "revise". Yet the clause "or answers a second review/crit" survives in six places, describing a case that can no longer happen. A session will look for that state and not find it. | minor | `grep -n 'answers a second\|second one' .ai-docs/skills.md .claude/skills/*/SKILL.md` gives `skills.md:88,95` and `sistema-progetta:249`, `ux-progetta:180`, `copy-scrive:151`, `direzione-esplora:162` | verified | a path in which a second round still says "not ready" or "revise" after the answers |
| 10 | The rebuttal says `/implementa` names a third review only when the user chose a reread of a blocking fix. No line of `/implementa` says so: after the fixes of a "ready with fixes" review it names `/consegna`. The reread the user chose is never named. | minor | `implementa/SKILL.md:114-117`; `grep -n 'reread\|third' implementa/SKILL.md skills.md` returns nothing | verified | a line that names the reread |

- Right as it is: the crit gate in `/consegna` and the review gate in `/consegna` now accept the same things.
```

### Verdicts of the second review

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 8 | Accepted: a report that answers a review or a crit names its path, by "Reports" of `.ai-docs/README.md` | `.ai-docs/README.md`, "Reports" | work: a gate that needed a field |
| 9 | Rejected, minor: "answers a second round" names what a design answers, not its verdict, as a rework the user asks after it | `progetta/SKILL.md`, its last paragraph | - |
| 10 | Rejected, minor: a reread the user chose leaves the finding blocking, so `/implementa` names `/revisiona` at the full level | `implementa/SKILL.md`, its last paragraph | - |

## Sources

- `.ai-docs/crit.md`, `.ai-docs/skills.md`, `.ai-docs/codex.md`,
  `.claude/skills/revisiona/`, `.claude/skills/direzione-critica/SKILL.md`, read on
  2026-12-20.
- `https://google.github.io/eng-practices/review/reviewer/standard.html` and
  `https://google.github.io/eng-practices/review/reviewer/speed.html`, read on
  2026-12-20.
- `https://www.industrialempathy.com/posts/design-docs-at-google/`, published
  2020-07-06, read on 2026-12-20.
