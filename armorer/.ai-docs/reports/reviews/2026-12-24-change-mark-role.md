<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of the change mark role, 2026-12-24

- Skill: /revisiona
- Commit: `1cc9e61`, in the worktree `.claude/worktrees/change-mark-role`, on `d33ba74`; the default branch is at `cbfe150`, which touches monados alone.
- Reviews: the whole change of that worktree, `feat(armorer): add the colour of the line that marks a change`, the one increment of `.ai-docs/reports/designs/2026-12-24-change-mark-role.md`.

## Verdict

- **Ready with fixes.** Nothing is blocking. One important finding stands, with a fix that was tried and the test that proves it.
- The role, its values, its words, its rules and the style sheet are what was signed. What is weak is one test of the changelog.
- Level: full, as the change it reads: a published token is added. This is the first review of the code; the design had its own.

## Findings

Gravity by the "Scale of gravity" of the checklist. A name *stands* when the changelog says that a product can use it: it was added, and not removed since. `source/fix.patch` fixes findings 1 and 2 together, and `source/faults.txt` holds what each fault below gave, on the commit and with the patch.

### 1. A changelog that changes a name already removed passes

- **Where:** `tokens/tokens_test.go:281`, `TestChangelogChangesOnlyNamesItAdds`; `namesInRelease`, line 540.
- **What breaks:** a release that removes a name, then a newer one that lists it under "Changed". At `d33ba74` `TestChangelogNamesTheRoles` refused it; at `1cc9e61` every test passes. After a rename, a product would read of a change to a role that it no longer has. Nothing is wrong today, since there is one release; it goes silent with the second. No doc says so.
- **Why:** the new test asks that a name is *known*, and a removed name is. Three more faults have the same cause:
  - a name changed in an older release than the one that adds it passes too;
  - the name of the test and its message, "never added", say more than it proves;
  - no case in the test shows that it refuses: made to refuse nothing, it passes.
- **Fix, tried:** go from the oldest release to the newest. A name is refused when its release neither adds nor removes it, and it does not stand in the older ones. The function gets a changelog written in the test, as `TestNewestReleaseSaysWhichNamesStand` has. From `armorer/`:

  ```sh
  git apply .ai-docs/reports/reviews/2026-12-24-change-mark-role/source/fix.patch
  ```

  In `.ai-docs/code/tokens.md`, "The changelog", the line on "Changed" becomes:

  ```markdown
  - **Only "Added" and "Removed" say whether a name stands.** So a role taken out of "Added" is
    found even when another heading names it. Under any other heading a name must stand: its
    release adds it, or an older one did and none removed it since. A name removed and changed in
    one release passes, and stays for the review.
  ```

  In the line before it, `outside "Changed"` becomes `under "Added" or "Removed"`.
- **Proof:** with the patch, the test refuses the three faults, and each of nine edits to the new code fails a test. golangci-lint: 0 issues.
- **Not chosen:** to name the loss in the doc alone. The user asked for this test so that a wrong name is refused, and the fix is as short as the words.
- Gravity: important, since a check weakens in silence. Sure: reproduced. Found by: me and both critics.

### 2. "Fixed" and "Deprecated" still make a name stand

- **Where:** `tokens/tokens_test.go:540`.
- **What breaks:** finding 1 of the review of the design is closed for "Changed" alone. `color.border.structure` taken out of "Added" passes when a line under "Fixed" or "Deprecated" names it. It passed at `d33ba74` too. ADR 0011 plans deprecated names from 1.0.0.
- **Fix, in the same patch:** the skip is for every heading but "Added" and "Removed", with a "Deprecated" line in `TestNewestReleaseSaysWhichNamesStand`.
- Gravity: minor. Sure: reproduced. Found by: critic B.

### 3. What a product reads does not say that a veil takes the contrast away

- **Where:** `CHANGELOG.md:51`; `README.md`, which names neither a veil nor a dialog.
- **What breaks:** the changelog offers structure for the lines round a dialog. In light, a black veil of 10% takes them on the page to Lc 42.6, under 45. Only `.ai-docs/topics/design/motion.md` says so, and no product reads it.
- **To decide: does `README.md` say it now?** Recommended: no. No product uses Armorer, and the dialog has no veil yet: who designs it writes the rule. **The user: wait for the dialog.** It stays an open point of `motion.md`: nothing to fix here.
- Gravity: minor. Sure: the numbers reproduced, the consequence inferred. Found by: critic A.

## Doors

- **`color.mark.change`, `--color-mark-change` and the wider meaning of `color.border.structure`:** one-way from 1.0.0. The plan is there: the user's yes (ADR 0061), a changelog line until then, then an alias marked `$deprecated` (ADR 0011). The reader refuses `$deprecated` today, and ADR 0023 plans it before the first product.
- All the rest is two-way: a revert of one commit gives the tree of `d33ba74`.

## Since the last review

`.ai-docs/reports/reviews/2026-12-24-design-change-mark-role.md`, of the design:

| Finding | Now |
| --- | --- |
| 1, the changelog | fixed for "Changed", with the loss of finding 1 here |
| 3, the panic; 5, the generated files; 7, the doc | fixed. The author names another report than 7 did, and is right: only the first foundations hold the 12 values |
| 6, the words | read here: structure is the sentence of ADR 0061, the role that of the design, the same in both themes |
| 2, 8, 9 | closed in that review |
| 4, the older sheet | an open point of `motion.md` |

## Checks

- The fast checks, on `1cc9e61`: exit 0.
- The unit tests, `task test:unit`: exit 0.

## Independent critique

- Level: full, because the change adds a published token.
- Critic: `.claude/agents/critic.md`, twice: A with the first half of the checklist, B with the second.
- Count A: 2 findings: 1 accepted, 0 rejected, 1 to decide; 0 withdrawn. Cost: 110,334 tokens, 2.0 minutes.
- Count B: 4 findings: 4 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 136,493 tokens, 3.1 minutes.
- Author: the core of finding 1, and its missing case, written down before a reply arrived. The author of the review also wrote the change, in the same session: findings 2 and 3 come from a critic alone.
- The briefs and the replies, word for word but for the paths of the machine: `.ai-docs/reports/reviews/2026-12-24-change-mark-role/critique.md`.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1 | Accepted: finding 1 | run on `d33ba74` and on `1cc9e61`: refused, then passed | `held:` `.claude/skills/revisiona/checklist.md`, "Tests": a check that is moved keeps what it proved before. The class came back, so it asks more than words: "Proposal" |
| A2 | To decide: finding 3 | `README.md` searched; the numbers are those of `motion.md` | |
| B1 | Accepted: finding 1 | as A1 | `held:` the same line |
| B2 | Accepted: finding 1 | both seeds pass. A name removed and changed in one release passed at `d33ba74` too, and passes with the fix: its doc says so | |
| B3 | Accepted: finding 1 | the edit passes, alone and with a wrong name | |
| B4 | Accepted: finding 2 | both headings pass | |

### Rebuttal

None: nothing was rejected.

### Proposal

The class of finding 1 is in the bar, and came back: in `2026-12-22-design-dtcg-mechanism.md`, in `2026-12-24-implementation-open-fonts.md`, and twice in this work. Its next rung is a trial to run, not a principle to recall. Asked of the user, word for word, for `.claude/skills/implementa/SKILL.md`, "Write and prove": "A check whose code changes: run the old and the new on the same faults, with each state its input can hold. What only the old one refuses is refused again, or the doc of its path names it." **The user: add it.** Written in this run. No case of `.ai-docs/evals/` goes with it: they measure the skills that review, and both critics saw this fault.

## Sources

Read on 2026-12-24:

- The commit, whole; the design, its review and the report of the author; ADRs 0009, 0011, 0018, 0023, 0038 and 0061; `tokens/` and the docs of its paths at `1cc9e61` and at `d33ba74`.
- The Figma file *Personal Brand → Main*, through its MCP server, earlier in this session: the texts of Brand Foundations and Color Specification. The change takes no value from it.
- Keep a Changelog 1.1.0, as served, by `curl`: its six headings.
- Tools: Go 1.27.5, Chrome headless shell 159.0.8154.112 and golangci-lint 2.16.0, as pinned; Python of the machine for the faults.

Not verified:

- The lines on a page: nothing draws them yet.
- The browser on the runner of CI.
