<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Study: critique by risk, the proofs of an implementation on disk, and a measure of what the critics miss

- Date: 2026-12-16
- Commit of `HEAD`: `19916448e16f5be2d4a5f736c0fc0001f534c942`, with the uncommitted
  changes of that day.
- Asked by the user: do the skills act as the best senior engineers of a large company
  would; then, after the skills had been rewritten around the critic, what Claude would
  change and why. The user agreed to the eight changes below, and asked for all of them.
- Led to: ADR 0098.

## 1. What the review found, and the eight changes

| # | Found | Change |
| --- | --- | --- |
| 1 | the whole critique in every run: a change through every skill started up to seven subagents, with their rebuttals | a level for each run, light, normal or full, from the doors and the blast radius; the severity of an incident for `/sre-indaga`; `/revisiona` of the code at the full level |
| 2 | the proofs of `/implementa` and `/devops-implementa` only in the conversation, so `/consegna` could not work from a new session | the report of an implementation, `implementation-<subject>` in `reviews/` |
| 3 | "ready" with no rule, and `/consegna` blind to a review | the verdict rule in the "Scale of gravity"; `/consegna` stops on "not ready" |
| 4 | every rejected finding sent back, at 243,482 tokens a rebuttal | only the rejected blocking and important ones |
| 5 | counts that say how often a critic is right, never what it missed; no rule to take a subagent out | seeded faults in `claude_docs/evals/`; a count and a removal rule for every subagent |
| 6 | a critic that may write through Bash | the facts of the permission modes, section 2; no `permissionMode` |
| 7 | the same procedure in nine skills, and the halves of the checklist written in a skill | a pointer to `critique.md`; the precedence and the halves compared by `claude_docs/checks` |
| 8 | `/progetta` started from the solution, with one plan for all; no exposure window in `/security-analizza`; an indirection for `task docs` | goals, measures and questions first; a plan in increments; the age of the nixpkgs of `stable`; `task docs` named |

## 2. The permission modes of a subagent

Read with `curl` at `code.claude.com/docs/en/sub-agents.md` and
`code.claude.com/docs/en/permission-modes.md` on 2026-12-16:

- "When the main conversation is in `bypassPermissions`, `acceptEdits`, or auto mode,
  your subagent runs in that same mode and Claude Code ignores the `permissionMode` you
  set" (`sub-agents.md`, "Permission modes"). In default mode the subagent uses the mode
  it sets.
- In auto mode the classifier checks the task when the subagent starts, each of its
  actions, and its work and report before the parent reads them; "Any `permissionMode`
  in the subagent's frontmatter is ignored" (`permission-modes.md`, "How auto mode
  handles subagents").
- Plan mode does not stop a command: "a shell command that runs during planning can
  change your files" (`permission-modes.md`).
- `dontAsk` denies each call that would prompt (`permission-modes.md`, its table of
  modes): with no allow rules, each command of Bash.

The proposal of the first review, `permissionMode: plan` on the critic, rested on a
summary of these pages; their text refuted it, so the change records the facts and sets
no mode.

## 3. The seeded faults

- `claude_docs/evals/revisiona/seeded.patch` applies with `git apply --check` on a clean
  clone at the commit above.
- In the clone with the patch, `bash scripts/test/unit` passed 91 of 91, and
  `bash scripts/flake/check` failed on one warning of impermanence alone; with that
  fault reverted it passed. So the tasks find one seeded fault, and reading must find
  the others. `expected.md` holds the faults.
- `nixfmt --strict --width=80 --indent=2`, the flags of `task check`, passes on the
  seeded files.

## 4. The checks, proven on planted faults

In a copy of the repo in the scratchpad, `claude_docs/checks` passed before the faults
were planted, and printed each of these after:

- a precedence changed in one skill, a precedence removed, a numbered line added after
  the third item, a precedence in a skill listed as without one; the skill named is the
  one that drifted, also when it comes first in the order of names;
- a section of the checklist with no row, a row with no section, a row named twice, a
  half that is neither first nor second, every section in one half;
- a critique from 2026-12-17 on with no level, one with its level only inside the
  quoted reply, and one where a critic of two counts findings and the report holds no
  verdicts;
- and it stayed silent on a third item that wraps, a heading of the checklist inside a
  code block, a light critique, a critique of 0 findings, and a path named in `evals/`.

`tools/checks/scripts/bash/check`, the format and lint of the repo, passed on the
script.

## 5. Not verified

- No skill has run at the light or the normal level, and no evaluation has run: the
  first `/revisiona eval` and `/revisiona eval normal` are the baseline.
- Whether the levels save what section 1 expects: the count line of each report will
  say.

## Independent critique

- Level: normal, because a change of the skills, of the critic and of
  `claude_docs/checks`, whose failure is silent.
- Critic: `.claude/agents/critic.md`.
- Count: 14 findings: 14 accepted, 0 rejected, 0 to decide; 0 withdrawn after the
  rebuttal; 0 settled later by the user for the critic. Cost: 130,682 tokens, 8
  minutes, as the completion of the subagent reports them.

### Brief

The brief in a code block, so that its headings stay as they were sent:

```text
You are the independent critic of a change to the skills and the knowledge base of monados, a personal NixOS flake. Try to prove the change wrong. Change nothing in the repo: work only by reading, and by running commands in a scratch copy of your own (a `mktemp -d`) when a claim needs a run.

## The work

- The whole diff: `/tmp/claude-1000/s/391937102386/scratchpad/risk-levels.diff` (a `diff -ruN` from a snapshot taken before the change to the current working tree). The repo is `/home/andreaaazo/Dev/monad/monados` (inside the monorepo `/home/andreaaazo/Dev/monad`). The new files are in the diff too: `claude_docs/evals/` (README, `revisiona/seeded.patch`, `revisiona/expected.md`) and `claude_docs/decisions/0098-skills-critique-by-risk-measured.md`.
- Other Claude sessions share this tree: files outside the diff are not part of this change.
- Read the changed files whole in the working tree, not only the hunks.

## What was asked (the requirement)

The user approved eight changes to the skills:
1. Process proportional to risk: levels light/normal/full set from the door and blast radius; SEV levels in /sre-indaga; /revisiona of the code only at the full level.
2. Handoff: /implementa and /devops-implementa persist their full report (proofs red/green, what is not verified, the way back, the critique) so /consegna works from a new session.
3. A rule for the verdict "ready"; /consegna reads the latest review and stops on "not ready".
4. Only rejected blocking/important findings go back to the critic.
5. Measure recall with seeded faults (evals); counts and a removal rule for every subagent (Plan, trials).
6. The critic writing via Bash: record the verified facts of Claude Code's permission modes (a `permissionMode` in the subagent frontmatter is ignored in auto mode, acceptEdits and bypassPermissions); set no `permissionMode`.
7. Duplication: the Precedence blocks of the skills stay but `claude_docs/checks` verifies them identical except item 3; the paraphrases of the critic procedure become a pointer to `claude_docs/critique.md`; the halves of the checklist become a table inside the checklist, checked by `checks`.
8. /progetta gets goals and success criteria and asks questions first; the plan is cut into increments (one PR each); /security-analizza gets the exposure window; /implementa says `task docs` instead of an indirection.

## The bar

- `monados/claude_docs/principles.md` (all 18), `monados/CLAUDE.md`, `monados/claude_docs/README.md` (its rules for reports, ADRs and the shape "An argued choice"), `monados/.claude/skills/revisiona/checklist.md` with its "Scale of gravity".
- ADRs `0086`, `0087`, `0089` (superseded by this change), `0090` in `monados/claude_docs/decisions/`.
- The Claude Code docs on permission modes for subagents, if you want to check claim 6: `https://code.claude.com/docs/en/sub-agents.md` and `https://code.claude.com/docs/en/permission-modes.md` (use curl in Bash; you have no WebFetch).

## What to look for, at least

- Contradictions between the skills, `critique.md`, `skills.md`, `README.md` and ADR 0098 (a level, a subagent count, a report name, a gate of /consegna, a section number).
- A requirement of the eight not met, or met only in words where a check was promised.
- Bugs in the new Bash of `claude_docs/checks` (check_precedence, check_halves, the level in check_critiques, the exclusion of `evals/`): false alarms, faults it misses, a pipeline whose failure is swallowed. The repo lints Bash with `tools/checks/scripts/bash/check`.
- Whether `seeded.patch` applies with `git apply --check` on a clean clone of the commit named in `claude_docs/evals/README.md`, and whether each row of `expected.md` is right (its gravity by the scale, its claim on the pinned nixpkgs; the pinned nixpkgs path comes from `nix --extra-experimental-features 'nix-command flakes' eval --raw --inputs-from path:. nixpkgs#path` run in `monados/`). Never run a long test (no VM, no image, no `task test`); `scripts/test/unit` and `scripts/flake/check` in a clone are short enough.
- Claims in ADR 0098 with no evidence, or evidence that does not hold.
- Whether a light run can now ship a dangerous change unread.

## Your reply

Numbered findings, most serious first. For each: `file:line`, what is wrong, the evidence anyone can rerun (a command and its output, or a quote with its location), its gravity by the "Scale of gravity" (blocking, important, minor), and the fix. Then the tools you used. Say "0 findings" if you find nothing.
```

### Reply

- What I had: the diff `/tmp/claude-1000/s/391937102386/scratchpad/risk-levels.diff`, the eight requirements, and the bar (principles, CLAUDE.md, claude_docs/README.md, the checklist, ADRs 0086/0087/0089/0090). I did not get the author's verdict or proofs. The analysis the ADR cites is not on disk (finding 6). I changed nothing in the repo. Every trial ran in `/tmp/claude-1000/s/391937102386/scratchpad/tmp.6igMo2uudy/`: a copy of the working tree with its own git, plus a clone at 1991644.
- Tools: Read, Bash, WebSearch (not used), Yield, SubagentHandback. `Grep` and `Glob` were not in my run, although `.claude/agents/critic.md` lists them. So the harness ran a definition other than that file, or the general-purpose one.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **The author sets the level, and nothing downstream sets it again, so a dangerous change can ship with one critic or none.** /implementa sets the level from its own door classification. /progetta sets it in Phase 1 (`progetta/SKILL.md:80`), from what the request implies, before the inventory and before Phase 4 names the doors, and never checks it again. /consegna works out the door itself (`consegna/SKILL.md:52-53`), but its full-level gate obeys only "as the report of the implementation says" (`consegna/SKILL.md:49-51`). A one-way door written down as normal therefore ships with no /revisiona, and no rule ties the classification /consegna makes to that gate. A change the user made by hand has no implementation report, so it has no level and no review gate, even for a one-way door. | important | `.claude/skills/consegna/SKILL.md:44-53`; `.claude/skills/progetta/SKILL.md:78-81` against Phase 4, section 6 "Doors and blast radius"; `claude_docs/critique.md` "The level of a run": "The skill sets the level at the start of its run" | verified (text) | a line in /consegna that takes the higher of the report's level and its own door classification, and a step in /progetta that sets the level again after Phase 4 |
| 2 | **"Tests alone" is light, so a test weakened to always pass ships unread.** The light row covers "tests alone". At light no critic runs, /revisiona is not called, and /consegna's gates pass. Seeded fault 5 (a test that compares a value with itself) is exactly such a change. `expected.md` grades it important and says no task finds it: `test:unit` passed 91/91 with it. Tests also run in the pipeline (CI runs `test:unit`), so the row contradicts its own "changes nothing … the pipeline runs". | important | `claude_docs/critique.md`, light row: "docs that change no rule, tests alone, names". Rerun: in the clone at 19916448 with `seeded.patch` applied, `bash scripts/test/unit` printed `🎉 91/91 successful` | reproduced | the light row narrowed to tests added with no existing assertion removed or weakened, with any other change to tests at normal |
| 3 | **/devops-implementa at full can never ship as written.** Its full level (a job that writes or holds a key, or the release) runs one critic and no /revisiona, because skills.md says "the checklist of `/revisiona` holds no bar of the pipeline". /consegna stops any full-level change that has no review and names `/revisiona`. Either every release or key-job change deadlocks, or /consegna forces a review that skills.md calls useless. A "not ready" review also names `/implementa` even for a CI change. | important | `claude_docs/skills.md`, Subagents table, `/devops-implementa` Full cell; `.claude/skills/consegna/SKILL.md:47-51`; `.claude/skills/devops-implementa/SKILL.md:49-50` (no /revisiona anywhere in that skill: `grep -n revisiona` finds nothing beyond the checklist) | verified | a sentence exempting /devops-implementa from the gate, or naming the review it needs |
| 4 | **`check_critiques` misses faults the ADR says it catches.** (a) One count line `- Count: 0 findings` anywhere in the section skips the verdict check for the whole report. A full-level report with two critics, one with 0 findings and the other with 3 findings and no verdicts table, passes. (b) The level is taken from the first `- Level:` line anywhere in the section, including the critic's reply, which is quoted word for word. A report with no level line of its own and `- Level: light, …` inside the reply is treated as light, and every check is skipped. | important | Planted `claude_docs/reports/reviews/2026-12-17-changes.md` in the scratch copy. Case (a): `bash claude_docs/checks; echo $?` printed `0`. Case (b), level line removed and `- Level: light, quoted by the critic` put in the Reply: printed `0`. Code: `claude_docs/checks:490-499` (`body=$(section_of … CRITIQUE_HEADING)` and then a search over the whole body) | reproduced | the check flagging either planted report. Fix: read Level and Count only from the header list before the first `###`, and check verdicts for each Count line that is not 0 |
| 5 | **`check_precedence` misses the main drift: a skill that drops its Precedence.** Skills with an empty block are skipped (`[[ -n … ]] \|\| continue`). Four skills (implementa, devops-implementa, consegna, spiega) have no Precedence. Yet `skills.md:90` and ADR 0098 ("the same precedence" in "one structure for every skill") say every skill holds it word for word. An indented line added after item 3 also escapes the check. When the alphabetically first skill drifts, the other four are reported as wrong and the culprit is not named. | important (the deletion miss); minor (the rest) | Scratch copy: `## Precedence` removed from `revisiona/SKILL.md`, and `checks` printed nothing, status 0. A line `   4. Nothing else wins.` added after item 3 of progetta: status 0. `devops-analizza` item 1 changed: 4 lines blaming progetta, revisiona, security-analizza and sre-indaga | reproduced | the check failing when the block is removed. Fix: list the skills that must have a Precedence (or all of them) and fail on a missing block; compare against a canonical text instead of the first file |
| 6 | **ADR 0098 cites an analysis that does not exist.** Its Context links `claude_docs/reports/studies/2026-12-16-risk-levels-and-evals.md`. The file is not there. Several "verified" cells of the Options matrix rest on that review of the skills. The rule of claude_docs/README.md ("A study is kept … when the analysis leads to an ADR: the Context of the ADR then links it") is broken. `checks` does not catch it because `check_paths` excludes `decisions/`. | important | `ls claude_docs/reports/studies/` shows only `2026-12-16-critic-and-subagents.md` and `2026-12-16-skills-and-claude-docs.md`; `0098-…md:24` | verified | the file present in the tree |
| 7 | **The measure cannot confirm the decision it is meant to confirm.** The evaluation always runs at the full level (`evals/README.md:38`). The ADR's rejected-option trigger ("Status quo … would win if the evaluation showed that the light and normal levels miss what the full level finds") and its "Revisit when … a level misses what a higher one finds" can therefore never be observed. Requirement 5 is met only for full-level recall, so the main risk of the change, missing faults below full, is not measured. | important | `claude_docs/evals/README.md:36-38`; ADR 0098, Rejected row 1 and Revisit when | verified | an eval mode that runs the same patch at normal (one critic, whole checklist) and at light, compared with full |
| 8 | **The eval leaks its answers to the reviewer.** /revisiona Phase 1 makes the reviewer read `evals/README.md`, which says there are seven faults and that `flake:check` "failed only on the warning of the first one" (persistence). The count tells the reviewer how long to keep looking, and the hint gives away fault 1. Nothing freezes the reviewer's own findings before the critics' replies arrive, and replies can arrive inside the same turn (`critique.md`, "The turn"). So "who found it: you, a critic, or both" is contaminated, and so is per-reader recall. | important | `claude_docs/evals/README.md:27-29`; `.claude/skills/revisiona/SKILL.md:78-80` (the eval bullet) and Phase 2 (critics in the background) | verified (text) | the count and the hint moved into `expected.md`, and a rule that the reviewer writes its findings before it reads any critic reply |
| 9 | **The removal rule can take Plan, the auditors and the trials out after runs in which they never ran.** "After five runs of a skill at the normal or full level, a subagent is taken out … when it gave nothing there." Plan, the auditors and the trials run only at full. Five normal runs of /progetta would "show" that Plan gave nothing, and the independent design would be removed where one-way doors need it. | important | `claude_docs/critique.md:163-168` | inferred | the text saying "five runs in which it ran" |
| 10 | **ADR 0098 changes ADR 0087's decision without superseding it.** It adds `implementation-<subject>` and `eval` to the review subjects decided in 0087, and only says "widens the table of kinds of ADR 0087". `claude_docs/README.md:179`: "A decision changed → a new ADR with the line 'Supersedes: NNNN'". ADR 0087's text now disagrees with README's table. | minor | `claude_docs/decisions/0087-…md` Decision, subjects of a review; `0098-…md` "What changes", second bullet | verified | a register rule that allows a partial amendment |
| 11 | **`check_halves` has gaps.** A section that sits in both halves, or every section in one half (the second critic gets nothing), passes. A `## ` heading inside a code fence raises a false alarm, because this loop ignores fences while `section_of` handles them. | minor | Scratch copy: `\| Tests \| first \|` added beside the `second` row, status 0; every `second` changed to `first`, status 0; a fenced `## Example` appended, which printed `the section "Example" has no row` | reproduced | the check flagging the first two cases and staying silent on the third |
| 12 | **`expected.md` row 5 breaks its own rule.** Its header says the scale "makes a broken principle blocking", and rows 6 and 7 apply that. Row 5 cites principle 4 and grades it important. One rule should decide: cite "Tests" only (important as "a test missing"), or grade it blocking. | minor | `claude_docs/evals/revisiona/expected.md:11-12, 19` | verified | — |
| 13 | **The verdict rule leaves open who writes the open point.** It says "an important finding … neither fixed nor written as an open point of its doc" gives "not ready". A review never fixes code, so the reviewer could write the open point itself and turn "not ready" into "ready" alone. It should say that the open point is written by /implementa or by the user, not by the reviewer. | minor | `.claude/skills/revisiona/checklist.md:62-65` | inferred | — |
| 14 | **Smaller wording problems.** "Level" now means two things in the audits: the run level and the 0-4 level of a dimension (`devops-analizza/SKILL.md:157-168`). New lines run past the wrap of their files (CLAUDE.md:82 is 110 characters; `devops-analizza/SKILL.md:159`, `security-analizza/SKILL.md:141`, `sre-indaga/SKILL.md:165`, `revisiona/SKILL.md:140`). No linter catches either (principle 13). | minor | the `awk 'length>90'` run over the changed files | verified | — |

- Runner-up: "One critic in every run" was rejected only for losing depth where depth pays. Its strongest case is not depth. It needs no self-assigned level, so it has none of the holes of findings 1-3. It costs one critic at most per run, which is exactly the normal level the change already gives most runs. Unlike the levels, it does not depend on a measure that, by finding 7, never runs below full. With the halves and Plan kept for an explicit user request, it gets most of the savings with no misclassification risk. Among the options the ADR did not compare, `permissionMode: dontAsk` on the critic holds in default sessions: it denies instead of prompting. It loses only because no allow list exists (ADR 0086), so every Bash rerun would be denied. The ADR should say this instead of leaving the option out.
- Right as it is:
  - Claim 6 matches the docs. `sub-agents.md` "Permission modes" says `permissionMode` is ignored under `bypassPermissions`, `acceptEdits` and auto mode, and `permission-modes.md` "How auto mode handles subagents" says "Any `permissionMode` in the subagent's frontmatter is ignored", with the final review of the report described as written (both fetched with curl on 2026-12-16).
  - `seeded.patch` applies: `git apply --check -v` on a clean clone at `19916448e16f…` passes for all six files.
  - `test:unit` passes 91/91 with the patch. `flake:check` fails only on impermanence's "/var/lib/nixos … not persisted" warning (avahi, nscd, rtkit and systemd-oom have no uid), and passes, status 0, once state.nix is restored. "Six of seven found by no task" holds.
  - Avahi's `openFirewall` defaults to `true` and opens UDP 5353 in the pinned nixpkgs (`/nix/store/k4kd569z…-source/nixos/modules/services/networking/avahi-daemon.nix:343-345` and `:640`). `nssmdns4` exists there.
  - `claude_docs/checks` passes on the tree, `shellcheck` 0.12.0 with the repo's rcfile is clean, and `shfmt -ln bash -i 2 -bn -ci -s -d` shows no diff.
  - `check_halves` catches a section with no row, a removed row, a half that is neither first nor second, a row with no section, and a removed table, as ADR 0098 says.
  - `check_precedence` catches a changed item 2, and raises no false alarm on the five differing third items, including the ones that wrap.
  - The level pipelines do not swallow errors: `search` and `matches` tolerate grep's status 1 and stop on anything else.
  - Requirement 7's paraphrases are gone: no "send the rejected back" or "rerun the evidence" is left in `.claude/` or `skills.md`.
  - Requirements 2, 4 and 8 (persisted implementation report, only blocking/important findings sent back, goals, questions, increments, exposure window, `task docs`) are in the text as asked.
  - Subagent counts stay at three or fewer at each level of each skill.

### Verdicts

| # | Verdict | Evidence |
| --- | --- | --- |
| 1 | Accepted | the text cited says what the critic quotes. `/consegna` now sets the level from its own classification and keeps the higher of it and the one of the report; a change of monados at the full level stops without a review, whoever made it. `/progetta` sets the level again in Phase 4, and launches `Plan` then if it rises to full. `critique.md` says a level is raised, never lowered |
| 2 | Accepted | the light row of `critique.md` said "tests alone", and the seeded fault 5 passes `test:unit`, as section 3 reran. The row now says "tests added with no assertion removed or weakened" |
| 3 | Accepted | `/devops-implementa` names no `/revisiona`, and `/consegna` stopped every change at the full level with no review. `/consegna` now asks the review of a change of monados, and takes the full critique of a change of the pipeline from the report of `/devops-implementa`; a "not ready" names the skill that made the change |
| 4 | Accepted | both planted reports passed. `claude_docs/checks` reads the level and the counts only before the first subsection, and skips the verdicts only when each count says 0 findings; both cases fail now, section 4, and `critique.md` says where the lines stand |
| 5 | Accepted | the removed precedence passed. `claude_docs/checks` lists the four skills with none, fails on any other skill with none and on a listed skill with one, takes as canonical the text most skills hold, and no longer reads an indented numbered line as part of the third item; section 4. `skills.md` and ADR 0098 say the precedence belongs to the skills that propose or judge |
| 6 | Accepted | the study was not yet written when the critic read; this report is it |
| 7 | Accepted | the evaluation ran only at the full level. `/revisiona eval normal` now runs at the normal level, and the findings the reviewer writes before any reply give the light one; `evals/README.md` and ADR 0098 say a baseline is one run of each |
| 8 | Accepted | `evals/README.md` gave the count and the fault the tasks find. Both moved to `expected.md`, the README says why it holds no hint, and `/revisiona` writes its own findings into the draft before it waits for the critics, saying so when a reply came first |
| 9 | Accepted | the rule counted runs at the normal level, where `Plan`, the auditors and the trials never run. It now counts the runs in which the subagent ran, in `critique.md` and ADR 0098 |
| 10 | Accepted | `claude_docs/README.md` asks a new ADR with "Supersedes" for a changed decision, and ADRs that supersede several exist. ADR 0098 now supersedes 0087 too and keeps its decision, with its mark of the user; 0087 is marked superseded, and the docs that named it name 0098 |
| 11 | Accepted | the three cases behaved as the critic says. `claude_docs/checks` now fails on a row named twice and on an empty half, and skips headings inside a code block; section 4 |
| 12 | Accepted | the scale has two lines that fit the fault. Row 5 cites "Tests: a test missing at the level that would catch it", and `expected.md` says the more specific line counts; `evals/README.md` says a gravity one step away is no miss |
| 13 | Accepted | a review may write in `claude_docs/`, so it could lift its own "not ready". The rule now counts an open point written by the author or the user, never by the review |
| 14 | Accepted | the audits used "level" for both. They now say "run level" for the critique, and the level 0 to 4 stays the level of a dimension; the long lines this change made are wrapped again at 90, and the ones left were there before it |

## Sources

- The skills, `claude_docs/critique.md`, `claude_docs/skills.md` and
  `claude_docs/README.md` before the change: a copy in the scratchpad of the session,
  taken on 2026-12-16 before the first edit.
- `code.claude.com/docs/en/sub-agents.md`, "Permission modes";
  `code.claude.com/docs/en/permission-modes.md`, "How auto mode handles subagents" and
  its table of modes; both read with `curl` on 2026-12-16.
- The pinned nixpkgs, `nixos/modules/services/networking/avahi-daemon.nix`, for
  `openFirewall` and UDP 5353.
- `claude_docs/reports/studies/2026-12-16-critic-and-subagents.md`, for the cost of a
  critic and of its rebuttal.
