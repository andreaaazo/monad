<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Nothing points to claude_docs: the critique of the decision

- Skill: none, a study kept because it leads to ADR 0002.
- Commit read: `7058f09`, with the uncommitted ADR 0002, its line in the register and the
  line of `CLAUDE.md`.

## Independent critique

- Level: normal, because it is a rule of every session, whose failure is silent.
- Critic: `.claude/agents/critic.md`.
- Count: 13 findings: 10 accepted, 1 rejected, 2 to decide; 0 withdrawn after the
  rebuttal. Cost: 92393 tokens, 8 minutes.

### Brief

Find what is wrong. Each finding with evidence anyone can rerun, and its gravity (blocking, important, minor).

The work (uncommitted, in /home/andreaaazo/Dev/monad, project root `monados/`):
- `monados/claude_docs/decisions/0002-nothing-outside-the-harness-points-to-claude-docs.md` (new ADR), read it whole;
- its line at the end of `monados/claude_docs/decisions/README.md`;
- the new line in `monados/CLAUDE.md`, "How to work here" (see `git -C /home/andreaaazo/Dev/monad diff -- monados/CLAUDE.md`).

The request of the user, word for word (Italian): "Nessuno e nulla per nulla al mondo bisogna referenziare o fare riferimento diretto ed indiretto ai documenti scritti in claude_docs/. Ne in PR messages, ne in commmit messages e neanche nel codice."

The bar, file by file:
- `monados/claude_docs/README.md`: "Writing", "An argued choice", "When to write what", "The register";
- `monados/claude_docs/templates/adr.md`;
- `monados/claude_docs/principles.md`;
- `monados/CLAUDE.md`.

The question: does the decision and its rule do what the user asked, no less and no more? Is the ADR argued as the bar asks, and is each of its facts true (you may rerun `git grep`, `git log`, and read-only `gh pr view <n> --json body` on the repository andreaaazo/monad)? Does the new line of `CLAUDE.md` contradict any other rule of `CLAUDE.md`, the principles or the skills of `monados/.claude/`?

By words: no WebFetch, no long test, nothing written in the working tree.

### Reply

- What I was given: the uncommitted ADR 0002, its line in the register, the diff of `monados/CLAUDE.md`, the user's request word for word, and the bar files. I read all of them in full, plus ADR 0001, the skills of `.claude/`, `.github/workflows/ci.yml`, `Taskfile.yml`, and the bodies of PRs #97 to #110. What I was not given: the conversation in which the user saw (or did not see) the exact wording of the line, and any verdict from the author. The brief did not try to steer my conclusion. The second part of the user's message (check whether the code already has a rule against writing messages) is not in the brief, so I did not judge it.
- Tools: Read, Bash, WebSearch (not used), Yield, SubagentHandback. No WebFetch. Nothing was written in the working tree: `git status --short` shows the same three entries as at the start.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **A false fact would become permanent.** The ADR says "the commit messages of `main` named none" (Context) and "the history of `main` names none" (Consequences). Both are false. The squash commit of #98 on `main` names the docs directly, and the header of #108 names them indirectly. The title of #98 names them too, but Context speaks only of "bodies". On top of that, "main" was read from a stale local ref that lacks #109. Once merged, an ADR's Context and Consequences can no longer be changed (only Status and `Details:`), so the error could only be fixed by a superseding ADR. Any check of commit messages over the whole history would also fail today. | blocking | `git -C /home/andreaaazo/Dev/monad log main --format='%h %s' \| grep -i -E 'claude\|docs of each path'` gives `30b2e4b ci(repo): align the workflows, bound the keys that write and add the claude docs and skills (#98)` and `cc6573a feat(monados): adopt the generic claude harness and write the docs of each path (#108)`. `gh pr view 98 --repo andreaaazo/monad --json title` shows the same title. `git rev-parse main` gives `cc6573a`, but `gh api 'repos/andreaaazo/monad/commits?sha=main&per_page=1'` gives `7058f09 … (#109)`. ADR lines 17-18 and 75-76. `claude_docs/README.md:88` says only Status and `Details:` change on the default branch. | verified | A reading of the user's words in which "the claude docs" in a commit header does not point to `claude_docs/` |
| 2 | **Indirect pointers exist on `main` today, and the ADR neither records nor resolves them.** The ADR's only evidence is a search for the literal string `claude_docs`, so it cannot see indirect pointers, although both the user and the new line forbid them. The root `README.md` and `CONTRIBUTING.md` send readers to `monados/CLAUDE.md` for "the architecture, and every decision with its reason" and for three workarounds. That content is not in `CLAUDE.md` any more: it lives only in `claude_docs/`. The README notes also ask a person to edit what ADR 0001 says only Claude writes. The ADR also never decides whether a pointer to `CLAUDE.md` itself is allowed. | important | `git -C /home/andreaaazo/Dev/monad grep -n 'CLAUDE\.md' -- ':!monados/claude_docs' ':!monados/.claude' ':!monados/CLAUDE.md'` gives `CONTRIBUTING.md:342` and `README.md:63,83,90,112`. `grep -n -i workaround monados/CLAUDE.md` finds nothing. `git grep -n -i workaround -- monados/claude_docs/code` finds `contracts.md:75`, `installer.md:85` and `modules/persistence.md:67`. `CONTRIBUTING.md:342` is outside the generated map blocks (lines 121-154 and 208-292). | verified | The user saying that a pointer to `CLAUDE.md` is not an indirect pointer to `claude_docs/` |
| 3 | **Changes made inside `claude_docs/` cannot be shipped as written.** A change whose diff is in `claude_docs/` still needs a commit header and a PR body. Examples: this very change, a report that "ships alone, as its own change", a rewrite of a doc. `/consegna` requires that "a reviewer can judge the pull request without asking: what changed", and a "Changes" section. The new line forbids naming "an ADR, a report", "directly or not". The ADR's own Consequence, "describes what changes, not the path", is itself an indirect pointer by the ADR's definition. For exactly these PRs the chosen option loses Driver 3, yet the matrix says it wins it. The ADR does not say how this change itself will be committed. | important | ADR lines 42-44 and 77, against `CLAUDE.md:37-39`. `.claude/skills/consegna/SKILL.md:29-30`, `:37-39`, `:77-78`. `claude_docs/README.md:55-56`. | verified (the conflict between texts); inferred (that it fails at the next delivery) | A commit header and PR body for this change that state what changed without naming an ADR, a report or the docs, accepted by the user |
| 4 | **Confirmation and Risks rest on a false fact and hide the real reason.** The ADR says "no check reads a pull request" and that the body can be held by no check. In fact the Commits job of CI already reads the PR title and number from the event, and it lints the commit messages of the whole history. The real reason no check can hold this rule is that the check's own pattern and its path exclusions would have to name `claude_docs` in code, which the rule forbids. By saying a check "could" hold the code and commit messages, the ADR invites a later session to write that forbidden check. Risk row 2 gives as proof a search of 2026-12-18: that is a snapshot, not a test of the mitigation, so by the bar it is a hope. | important | `.github/workflows/ci.yml:73-80` (`PR_TITLE: ${{ github.event.pull_request.title }}`, `task lint:title`, `task lint:commits`). `Taskfile.yml` `lint:commits` "Lint the commit messages of the whole history". ADR lines 61-62 and 66-67. `claude_docs/README.md:68`. | verified for the title and history; inferred that the body is in the same event payload | A check that enforces the rule and names neither `claude_docs` nor a pattern built to stand for it |
| 5 | **Claude's reading is filed as the user's decision.** The user said "Nessuno e nulla per nulla al mondo" ("nobody and nothing, for anything in the world"). The exemption of `CLAUDE.md` and `.claude/`, and the choice to leave the bodies of #98 to #109 as they are, are Claude's reading. They are probably right in substance, since ADR 0001 has `CLAUDE.md` point into `claude_docs/`. But "Decided by: user" stands until the user changes it, so this reading becomes untouchable. The ADR should mark that part as derived from ADR 0001 (or as "Claude, approved by user") and put it to the user. | important | ADR lines 12, 19-20, 44-45 and 75. `CLAUDE.md:105-106` and `:141`. `claude_docs/templates/adr.md:13`. | inferred (I have no view of what the user approved) | The user's yes to the exemption and to leaving the PR bodies, word for word |
| 6 | **The options compared are not the choices that were actually open.** The user decided the rule itself. What was left open: how wide the exemption is, a rule alone versus a rule plus a check, what to do with existing pointers (PR bodies, commit `30b2e4b`, `README.md`, `CONTRIBUTING.md`), and how a change made only in `claude_docs/` is described. None of these is compared. The user's choice is used as evidence to reject Option 3 ("the user decided"; "Would win if: the same"), where it should appear as a constraint. | important | ADR lines 34-38 and 55. `claude_docs/README.md:62-67` ("A choice of the user is a constraint, not a driver"). `claude_docs/templates/adr.md:25`. | verified | A version of the matrix whose rows are these open choices |
| 7 | **The ADR misses parts of the required shape.** Driver 3 names no principle or design characteristic. The matrix cells do not say how sure each claim is. "Why it wins: on the three drivers" gives no "by how much". There is no constraints line, as the template asks. | minor | ADR lines 30, 36-38 and 46. `claude_docs/README.md:62-66`. `claude_docs/templates/adr.md:22-31`. | verified | none |
| 8 | **The example "see the docs" is ambiguous.** In the same file, "the docs" is the name of a command that rewrites `docs/options.md`, and principle 7 tells explanations to live in the generated docs. A session could refuse to point a usage text to `docs/options.md`. That forbids more than the user asked. | minor | `CLAUDE.md:38` against `CLAUDE.md:58`. `claude_docs/principles.md:97-99`. | inferred | none |
| 9 | **The ADR states the rule more narrowly than the line in `CLAUDE.md`.** The ADR's Decision is a closed list: code, comment, directive, usage text, commit message, PR title or body. The line in `CLAUDE.md` and the user's words are general. The list leaves out PR comments and reviews, issues (for example the upstream issue text that `/sre-indaga` drafts), branch names, tags and release notes. One rule now has two texts that differ. | minor | ADR lines 42-44 against `CLAUDE.md:37-39`. `.claude/skills/sre-indaga/SKILL.md:162`. | verified | none |
| 10 | **"#98 to #109" reads as a range.** Context lists six PRs (#98, #99, #100, #103, #108, #109). #101 and #104 to #107 named nothing, and #102 does not exist. | minor | `gh pr view <n> --repo andreaaazo/monad --json body` for 97 to 110. #102 returns "Could not resolve". | verified | none |
| 11 | **The rule can be missed by sessions working at the root.** It lives only in `monados/CLAUDE.md`, with Area `claude_docs`. PRs and commits cover the whole repo (#98 and #99 were `ci(repo)`). A session started at the monorepo root, working on `tools/` or `.github/`, may never load the file, and the register by area does not lead there either. | minor | `git ls-files \| grep -i 'CLAUDE.md'` gives only `monados/CLAUDE.md`. `CLAUDE.md:103-104`. | inferred (Claude Code's loading of nested `CLAUDE.md` files not read at its source: no WebFetch) | A session at the repo root that loads `monados/CLAUDE.md` before it writes a PR body |
| 12 | **Driver 1 uses a hypothetical when real evidence exists.** It cites "a later rewrite leaves stale". In fact 10 of the 18 `claude_docs/` paths named in the bodies of #98 to #103 no longer exist at HEAD, because #108 deleted them. This strengthens the ADR. | minor | Loop over `gh pr view 98/99/100/103 … --jq .body \| grep -o 'claude_docs/…'`, then `git cat-file -e HEAD:monados/<path>`. GONE includes `reports/designs/2026-12-16-landing-lanes.md` and `skills/landing.md`. | verified | none |
| 13 | **The work sits on an already merged branch.** It is on `docs/claude-rules`, which was the head of #109, already squash-merged as `7058f09`. Local `main` is stale. A PR from this branch would carry `38750ee` again. This is outside the question asked, but it explains why "main" was misread in finding 1. | minor | `gh pr view 109 --repo andreaaazo/monad --json headRefName,headRefOid` gives `docs/claude-rules 38750ee`. `git rev-parse main` gives `cc6573a`. | verified | none |

- Runner-up (the rule plus a machine check, the option missing from the matrix): only a check binds everyone the user meant by "nessuno". That includes the user's own commits, other agents, and sessions that never load `monados/CLAUDE.md`, and it fails loudly, as principle 11 asks. It is cheap: CI already reads the PR title and lints the whole commit history (`ci.yml:73-80`). Its cost is that its own pattern must name the folder. Only the user can grant that one named exception. It would also need a cutoff for commit `30b2e4b`, which cannot be rewritten. If the user refuses the exception, the ADR's honest Confirmation is: "none, because any check would itself name `claude_docs/`, which the user forbids".
- Right as it is:
  - No tracked file outside the harness names `claude_docs` literally, on HEAD or on `main`: `git grep -n claude_docs -- ':!monados/claude_docs' ':!monados/.claude' ':!monados/CLAUDE.md'` exits 1 on both.
  - The six PRs listed in Context are exact. Body lines naming `claude_docs` per `gh pr view`: #98 10, #99 4, #100 7, #103 9, #108 7, #109 3. `gh search prs … claude_docs` returns the same six.
  - "#108 named 8 lines" holds once its mention of ADR 0001 (body line 17) is counted with the 7 lines that name the path.
  - The part on code is not redundant with principle 7: comments are already forbidden, but usage texts, schema descriptions and the reasons of directives are allowed text where a pointer could sit.
  - No skill and no PR template asks for a pointer. `/consegna` writes the Reason "from the report" without naming it, and `.github/PULL_REQUEST_TEMPLATE.md` asks for no link.
  - The line does not contradict the one-line commit rule, "Never commit", the exception for `claude_docs/` and `CLAUDE.md`, or principles 7, 8 and 9.
  - Register line: added at the end, in order, area given as a path, status kept only in the ADR.
  - Format: license header present, template sections in order, `CLAUDE.md` at 145 of its 200 lines.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted | `git log origin/main --format='%h %s' \| grep -i claude` gives `cc6573a` and `30b2e4b`; the Context and the Consequences now name both | `work:` the search read the literal path only, while the rule forbids indirect pointers too |
| 2 | To decide | the user, 2026-12-18: the pointers of `../README.md` and `../CONTRIBUTING.md` are removed; the snippet went to the user, who edits those files | `work:` the indirect pointers, through `CLAUDE.md` |
| 3 | To decide | the user, 2026-12-18: a change inside `claude_docs/` is described by what changes; the Decision and the line of `CLAUDE.md` say it | `work:` the delivery of a change of the docs |
| 4 | Accepted | `../.github/workflows/ci.yml` lines 73 to 80 read the title and lint the whole history; the Confirmation is now "none", and the user chose words only | `work:` the reason no check holds the rule |
| 5 | Accepted | the exemption now cites ADR 0001, and the user confirmed it and the past pointers left as they are | `work:` the reading of the author marked as the user's |
| 6 | Accepted | the matrix compares the choices that were open, and the choices of the user are constraints | `work:` the options of a decision the user took |
| 7 | Accepted | the drivers cite principles 9, 7 and 11, each cell says how sure, and the constraints have their line | |
| 8 | Accepted | "see the docs" became "a sentence that sends the reader there" | |
| 9 | Accepted | the Decision and the line of `CLAUDE.md` cover every place, in the same words | |
| 10 | Accepted | the Context lists the six pull requests | |
| 11 | Accepted | a row of the Risks, a hope | |
| 12 | Accepted | rerun: 7 of the 12 `.md` paths that #98, #99, #100 and #103 named are gone at HEAD; the critic counted 10 of 18 with another pattern | |
| 13 | Rejected | `git branch --show-current` gives `docs/claude-rules-2`, made from `7058f09`, the merge of #109 | |

### Rebuttal

- None: the only rejected finding is minor.

## Sources

- `gh pr view <n> --json title,body` for #97 to #110, `git log origin/main`, `git grep`,
  `git cat-file -e`, and `../.github/workflows/ci.yml`, all on 2026-12-18.
