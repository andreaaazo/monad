<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of the change mark role, 2026-12-24: the critics' briefs and replies

A part of `.ai-docs/reports/reviews/2026-12-24-change-mark-role.md`. It holds, word for word, what each critic was given and what it returned, but for the paths of the machine: `<scratch>` is a scratch folder. The verdicts are in the report.

## Brief A

You are critic A of a code review. The work is a change to a design system, made of one commit.

The work: commit `1cc9e61` of the git worktree you start in (branch `worktree-change-mark-role`), whole: `git show 1cc9e61`, and each new file. It implements `armorer/.ai-docs/reports/designs/2026-12-24-change-mark-role.md`, with findings 1, 3, 5, 6 and 7 of `armorer/.ai-docs/reports/reviews/2026-12-24-design-change-mark-role.md`; both are what was agreed. The choices signed there by the user, and ADR 0061 (which both call 0047), are constraints: a choice of the user is no defect; name the better practice if you know one. The commit also holds the report of its author, `armorer/.ai-docs/reports/reviews/2026-12-24-implementation-change-mark-role.md`: read it last, as claims to check and never as a verdict.

Read first, whole: `armorer/CLAUDE.md`, `armorer/.ai-docs/principles.md`, `armorer/.ai-docs/sources.md`. Then the bar: `armorer/.claude/skills/revisiona/checklist.md`, of which you judge by the sections "Reversibility and blast radius", "Configuration and composition", "State and data", "Start and storage", "Deployment and update", "Design system", and by its "Scale of gravity"; "Design characteristics" of `armorer/README.md`; the ADRs in force that bear on it, by the register `armorer/.ai-docs/decisions/README.md` (at least 0009, 0011, 0018, 0023, 0038, 0058, 0061). Then the doc of each path the commit touches, in `armorer/.ai-docs/code/` and `armorer/.ai-docs/topics/`, and the code beside it.

The question: find what is wrong. Each finding with evidence anyone can rerun. Does the commit do what was agreed, no less and no more? And the fidelity of the docs: read the doc of each path first, write what it says the change does, then find where the data, the tests or the generated file do otherwise, and any doc of the project that the change made false and did not touch.

Rules: no `WebFetch`; no long test; nothing written in the working tree; no push, no commit. Never read `assets/` at the root of the repository, and never open anything of the repositories `apca-w3` or `SAPC-APCA`, copies on the machine included. Any trial runs in a scratch copy under `<scratch>/critic-a`. The unit tests take a second: from `armorer/` of the worktree, `mise exec -- go -C <your copy of armorer/> test ./tokens ./cmd/... ./internal/...`. `mise exec -- go -C <your copy> run ./cmd/generate tokens generated/armorer.css` prints the style sheet; read `armorer/scripts/generate` for how the project calls it. Run what does not depend on each other together, and keep a trial to about a minute.

Write no path of a home folder and no personal detail in your reply: it goes word for word into a public repository. Name your findings A1, A2 and so on, under the heading `### Reply A`.

## Brief B

You are critic B of a code review. The work is a change to a design system, made of one commit.

The work: commit `1cc9e61` of the git worktree you start in (branch `worktree-change-mark-role`), whole: `git show 1cc9e61`, and each new file. It implements `armorer/.ai-docs/reports/designs/2026-12-24-change-mark-role.md`, with findings 1, 3, 5, 6 and 7 of `armorer/.ai-docs/reports/reviews/2026-12-24-design-change-mark-role.md`; both are what was agreed. The choices signed there by the user, and ADR 0061 (which both call 0047), are constraints: a choice of the user is no defect; name the better practice if you know one. The commit also holds the report of its author, `armorer/.ai-docs/reports/reviews/2026-12-24-implementation-change-mark-role.md`: read it last, as claims to check and never as a verdict.

Read first, whole: `armorer/CLAUDE.md`, `armorer/.ai-docs/principles.md`, `armorer/.ai-docs/sources.md`. Then the bar: `armorer/.claude/skills/revisiona/checklist.md`, of which you judge by the sections "Services", "Security", "Dependencies and cost", "Tests", "What is seen", and by its "Scale of gravity"; "Design characteristics" of `armorer/README.md`; the ADRs in force that bear on it, by the register `armorer/.ai-docs/decisions/README.md` (at least 0011, 0018, 0034, 0035, 0038, 0039, 0061). Then the tests and what they read: `armorer/tokens/*_test.go`, `armorer/tokens/contrast.json`, `armorer/tokens/theme/`, `armorer/tokens/generated/`, `armorer/CHANGELOG.md`, `armorer/internal/contrast/`, `armorer/internal/css/`, `armorer/cmd/generate/`, `armorer/.ai-docs/code/tokens.md`.

The question: find what is wrong. Each finding with evidence anyone can rerun. Does the commit do what was agreed, no less and no more? Seed faults of your own in a scratch copy, in the data, the changelog and the tests that changed: what survives that no doc names? Did a check that was changed keep what it proved before? Are the expected values, worked out apart from the Go code, and the counts right? Is each test at the lowest level that can catch the failure, and does the script kept beside the author's report run as that report says?

Rules: no `WebFetch`; no long test; nothing written in the working tree; no push, no commit. Never read `assets/` at the root of the repository, and never open anything of the repositories `apca-w3` or `SAPC-APCA`, copies on the machine included, but for the one document that `armorer/.ai-docs/sources.md` names under "The pinned versions". Any trial runs in a scratch copy under `<scratch>/critic-b`. The unit tests take a second: from `armorer/` of the worktree, `mise exec -- go -C <your copy of armorer/> test ./tokens ./cmd/... ./internal/...`. `mise exec -- go -C <your copy> run ./cmd/generate tokens generated/armorer.css` prints the style sheet; read `armorer/scripts/generate` for how the project calls it. Run what does not depend on each other together, and keep a trial to about a minute.

Write no path of a home folder and no personal detail in your reply: it goes word for word into a public repository. Name your findings B1, B2 and so on, under the heading `### Reply B`.

### Reply A

- Given: commit `1cc9e61`, its design and review, the ADRs, the docs and the code beside them. Not given: any render, since nothing draws the lines yet. I read the author's report last, and checked its claims.
- Tools: Read, Bash, WebSearch, SubagentHandback. WebSearch was not used.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| A1 | The changelog test lost a fault it caught before: a "Changed" line for a name that an earlier release removed now passes, so after a rename a product can be told of a change to a role that no longer exists. | important | In a copy of `CHANGELOG.md`, above `[Unreleased]`, I put `[0.3.0]` with "Changed" `color.border.rule`, over `[0.2.0]` with "Removed" `color.border.rule`. The new `tokens_test.go` says `ok`. The one of `1cc9e61^` fails: "color.border.rule is in the changelog, neither a role nor removed". Cause: `TestChangelogChangesOnlyNamesItAdds` asks only `!known`, and a removed name is known, with the value false. Bar: checklist, "Tests", a moved check keeps what it proved. | reproduced | A test of the commit that fails on that changelog, or a doc that gives this case up. |
| A2 | The changelog now offers `color.border.structure` for lines round a dialog, but no doc a product reads says that a dark veil takes them under Lc 45. | minor | The limit is only in `.ai-docs/topics/design/motion.md`, "Open points"; `grep -niE "veil\|dialog" README.md` finds nothing. The design's Python gives, in light on the page, 56.5 with no veil, 49.5 under 5% black and 42.6 under 10%. Bar: checklist, "Design system", a limit goes in the doc its user reads. Minor because the review already settled it as an open point, and no product exists. | numbers reproduced, consequence inferred | A line in `README.md` or `CHANGELOG.md`, or the user's choice to wait for the dialog. |

- Fix for A1: a name under "Changed" must stand in the changelog read from that release down, not merely be known. The fault above becomes a case of the test. The present test's message, "never added", is also untrue of a name found only under "Removed".
- Runner-up: a role of its own for the lines that stay. A product could then restyle dialog lines without moving chart grids, and no published meaning would widen. ADR 0061 rejects it, by the user's choice, because its values would be the same in every view; splitting later is only an addition.

Right as it is:

- **Scope:** the data, rules, signed rows, changelog and generated file match the plan, with findings 1, 3, 5, 6 and 7. The one extra, `TestChangelogChangesOnlyNamesItAdds`, is declared in the report as added by the user.
- **Words:** both descriptions are the same in light and dark. Structure matches ADR 0061; the new role matches step 3 of the plan.
- **Values:** the design's Python gives the 18 contrasts again, and all 273 signed values match with no mismatch.
- **Counts in the docs:** 38 rules, 93 rows, 31 roles, 30 colours in Brand, and 210 of 273 changed without rounding, 9 of them new: all correct.
- **Finding 7:** the author is right to name the first foundations report. The second lacks structure on pressed in dark and in Brand.
- **Generated file:** the generator's output is byte-identical to `armorer.css`. The unit tests of `tokens`, `cmd` and `internal` pass, the browser one included.
- **Author's faults:** `faults.py`, run again, gives exactly `faults.txt`.
- **Doors:** the name and the wider meaning are one-way from 1.0.0, approved in ADR 0061, with the migration of ADR 0011. The rest is undone by a revert.
- **Other docs:** I found none made false. `design.md` already names the lines at rest.
- **Start and storage, state, deployment:** nothing applies, since no deployment or kept data reads the tokens.

### Reply B

- Given: commit `1cc9e61`, the design, its review, the bar, the ADRs and the author's report, read last as claims. Not given: the open works, renders, a CI run. I did not run the fast checks or lint, and did not open the Figma file.
- Tools: Read, Bash, WebSearch (not used), SubagentHandback.

No blocking finding; one important, three minor.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| B1 | The changed changelog check lost a refusal, and nothing says so. A newer release that names under "Changed" a role an older release removed was refused before, and now passes. `TestChangelogChangesOnlyNamesItAdds` asks only that the name is known, and a removed name is. It needs two releases, so nothing is wrong today, but it goes silent once releases exist. | important | `armorer/tokens/tokens_test.go:281`. Seed `[2]` Changed `color.gone.role`, `[1]` Removed `color.gone.role`: all of `./tokens` passes. Without the skip and the new test, `TestChangelogNamesTheRoles` fails. | reproduced | a test that fails on that seed, or a doc that names the loss |
| B2 | The name and message of the new test say more than it proves: a name only under "Removed" and "Changed", never added, passes. So does a role changed in an older release than the one that adds it. The author's trial calls the first case "right". | minor | `source/faults.py`, "a name changed, then removed, which is right": `color.gone.role` is under no "Added", and no test fails. `### Changed` moved into an older `## [0]`: passes. | reproduced | either seed failing |
| B3 | No seeded case holds the refusal of the new test. With its condition made always false, every test passes, a misspelt name under "Changed" included. The report names this gap for the test of the words (f5), not for this one. | minor | `!known {` changed to `!known && false {`, alone and with `color.border.structur`: both pass. | reproduced | a test that fails on that edit |
| B4 | Finding 1 is closed for "Changed" alone. Structure taken out of "Added" still passes when a line under "Fixed" or "Deprecated" names it, and ADR 0011 plans deprecated names from 1.0.0. `tokens.md` says "outside Changed", but not this effect. | minor | `### Changed` renamed to `### Fixed`, then `### Deprecated`, with structure out of "Added": both pass. | reproduced | either seed failing |

- **Fix for B1 and B2, tried:** go release by release. A name must be in that release outside "Changed", or stand in the older ones. It refuses the seed of B1, the misspelt name and a change before its addition, and it takes a role added, changed, then removed over three releases. A name removed and changed in one release still passes. Not linted.

- Runner-up: drop the skip and let "Changed" vouch for a name, as the design planned. It refuses B1 and the misspelt name with no new test. It loses, since structure taken out of "Added" then passes.

- Right as it is:
  - **Agreed work:** every step of the plan and findings 1, 3, 5, 6 and 7 are there. The one extra test is recorded as the user's choice.
  - **Expected values:** my own Python, with another form of the OKLCH matrices, gives all 273 signed values with no mismatch. Structure on pressed is 50.71, -52.70, -52.70.
  - **Counts:** 38 rules, 93 rows, 273 values, 210 changed without rounding (9 of them new), 31 roles, 30 in Brand.
  - **Finding 7:** naming the first foundations report is correct. The second holds structure on pressed in light alone.
  - **Words:** both sentences match the design, and that of structure matches ADR 0061.
  - **Generated files:** both are byte-identical when derived again.
  - **Comparison by path:** a role missing in light no longer panics, and is named.
  - **Scripts:** the author's gives `faults.txt` byte for byte. The review's 33 faults give 27 refused, six passing, as reported.
  - **Other survivors:** no "Changed" section, or a rule's reason that says nothing. The docs name both.
  - **Test level:** all are unit tests, and the browser proves the new property.
  - **Services, security, dependencies:** nothing added. No page changes, so no render is due.

This reply runs past 400 words, to keep the evidence of the important finding and the points checked.
