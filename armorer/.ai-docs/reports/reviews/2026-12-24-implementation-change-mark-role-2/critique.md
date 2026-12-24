<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the change mark role, fixes, 2026-12-24: the trial

A part of `.ai-docs/reports/reviews/2026-12-24-implementation-change-mark-role-2.md`. It holds, word for word, the brief and the reply of the mutation trial, but for the paths of the machine: `<scratch>` is a scratch folder. The verdicts are in the report.

## Brief M

You run a mutation trial on a small change to a design system's tests. You judge nothing else, and you change nothing in the working tree.

The work: the uncommitted change of the git worktree you start in, in `armorer/`: `git diff -- armorer/tokens armorer/.ai-docs/code` from the root of the worktree (or `git diff -- tokens .ai-docs/code` from `armorer/`). It changes a check of the changelog in `armorer/tokens/tokens_test.go` and the section "The changelog" of `armorer/.ai-docs/code/tokens.md`.

Read first: `armorer/CLAUDE.md`; "Subagents" of `armorer/.ai-docs/critique.md`; "Tests" of `armorer/.claude/skills/revisiona/checklist.md`; the section "The changelog" of `armorer/.ai-docs/code/tokens.md`; `armorer/CHANGELOG.md`; the functions the diff touches and their callers.

What to do:
1. Copy `armorer/` whole into a new empty folder, `<scratch>/mutation`. Work only there.
2. Make six small faults, one at a time, each alone on a clean copy: a value changed, a condition inverted, an element left out. At least three in the changed Go code, at least two in `CHANGELOG.md`, seeded so that they break what the section "The changelog" of the doc promises. Choose the ones you think most likely to survive, and that a person could make by mistake.
3. On each, run the unit tests, from the worktree's `armorer/`: `mise exec -- go -C <your copy of armorer> test ./tokens ./cmd/... ./internal/...`. They take a few seconds; `./tokens` alone is enough where only that package can see the fault. Run copies side by side, at most four at a time.
4. Return for each: the fault, as the exact old and new text; the test that failed, with its message, or "survived". For each survivor, say whether it can be told apart from the right code by any changelog at all, and which one.
5. Then compare each sentence that the diff changed in `tokens.md` with what the code does, and say which are false or incomplete, with the changelog that shows it.

Rules: no web; no test longer than a minute; no push, no commit, nothing written in the working tree. Never read `assets/` at the root of the repository, and never open anything of the repositories `apca-w3` or `SAPC-APCA`, copies on the machine included. If you find a file named `faults.py` or `compare.py` in a report's folder, do not open it: your faults must be your own.

Write no path of a home folder and no personal detail in your reply: it goes word for word into a public repository. Name the faults M1 to M6, in a table, under the heading `### Reply M`. Keep it under 500 words.

### Reply M

The unmutated copy passes. Each fault ran alone on a clean copy, with the whole command (`./tokens ./cmd/... ./internal/...`). One was killed and five survived.

| # | Where | Old → new | Result |
| --- | --- | --- | --- |
| M1 | `namesThatDoNotStand` | `if _, named := here[name[1]]; !named && !older[name[1]] {` → `if !here[name[1]] && !older[name[1]] {` | survived |
| M2 | `namesInRelease` | `if kind != "### Added" && kind != "### Removed" {` → `if kind == "### Changed" \|\| kind == "### Deprecated" {` | survived |
| M3 | `namesThatDoNotStand` | `strings.Split(changelog, "\n## ")` → `strings.Split(changelog, "\n## ")[1:]` | survived |
| M4 | `CHANGELOG.md`, "Added" | ``borders: `color.border.structure`, `color.border.control`,`` → ``borders: `color.border.control`,`` | killed |
| M5 | `CHANGELOG.md`, "Changed" | `` `color.border.structure` is no longer`` → `` `primitive.chromatic.274.58` is no longer`` | survived |
| M6 | `CHANGELOG.md`, "Changed" | `` `color.border.structure` is no longer`` → `` `--color-border-line` is no longer`` (no such property) | survived |

M4 failed two tests:
- `TestChangelogSpeaksOfNamesThatStand`: `the changelog speaks of ["color.border.structure"], which do not stand`
- `TestChangelogNamesTheRoles`: `color.border.structure has no line in the changelog, or its last one removes it`

**Survivors: all can be told apart**

- **M1:** one release with `color.a` under both "Removed" and "Changed", and no older release adding it. The right code passes it; M1 refuses it. The doc promises that pass, and no test holds it.
- **M2:** M4's changelog with "### Changed" renamed "### Fixed". The right code fails both tests; M2 passes everything, so the lost role goes unseen. The fixtures name only "Changed" and "Deprecated", never "Fixed", "Security" or text under no heading.
- **M3:** `color.z` named before the first `## `. The right code refuses it; M3 does not. The doc does not mention this text.
- **M5:** this changelog itself. "It names no primitive" has no test, and the doc does not say so.
- **M6:** this changelog itself. The check reads only names in backticks that start with `color.`.

One larger fixture kills M1, M2 and M3, and the right code passes it (run on all four). In the fixture of `TestChangelogSpeaksOfNamesThatStand`:
- `color.g` before the first release;
- in [3], `color.e` under "Changed" and "Removed", and `color.f` under "Fixed";
- the wanted list becomes `color.d`, `color.b`, `color.f`, `color.g`.

**The changed sentences of `tokens.md`**

None is false on every reading. Each was tried with a changelog.

1. "the newest release that names a role, under "Added" or "Removed"…": true. A name in the words of such a line counts too: [2] Removed "`color.a`, use `color.b`" marks `color.b` as removed.
2. "Only "Added" and "Removed" say whether a name stands": true.
3. "a role taken out of "Added" is found even when another heading names it": true (M4), but incomplete. With `color.border.structure` out of the list and named in the words of the "primitives" line, also under "Added", every test passes.
4. "Under any other heading a name must stand… none removed it since":
   - "Since" is ambiguous. [1] adds `color.a`, [2] changes it, [3] removes it: this passes, because the code looks only at releases older than the one that names it. Read as "until today", the sentence is false.
   - Incomplete: names before the first release, or in a release before any `###`, are held too.
5. "A name removed and changed in one release passes": true, but incomplete. It passes even if no release ever added the name. A name under "Removed" alone that was never added, such as a misspelt one, passes too, and the doc does not say so.

Nothing was written in the working tree.
