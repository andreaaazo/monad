<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of the relock check of the modules, 2026-12-22: the critics' briefs and replies

A part of `.ai-docs/reports/reviews/2026-12-22-changes.md`. It holds, word for word, what each critic was given and what it returned, then the fix that was tried. The verdicts are in the report.

## Brief A

Find what is wrong. Each finding with evidence anyone can rerun.

The work: one commit, `d7674dc`, `ci(maps): check that renovate relocks every module`, in the worktree /home/andreaaazo/Dev/monad/.claude/worktrees/maps-relock-check, against `9e4bdc6`, the point where its branch left the default branch. Read it with `git -C /home/andreaaazo/Dev/monad/.claude/worktrees/maps-relock-check diff 9e4bdc6 d7674dc`, and read whole each new file: `tools/maps/templates/modules.tmpl`, `tools/maps/templates/relock.tmpl`, `armorer/.ai-docs/reports/reviews/2026-12-22-implementation-dtcg-mechanism.md`. All paths below start from that worktree.

What it implements: increment 1 of `armorer/.ai-docs/reports/designs/2026-12-21-dtcg-mechanism.md` (G5, Choice 7, "Plan" point 1), with findings 10 and 19 of `armorer/.ai-docs/reports/reviews/2026-12-22-design-dtcg-mechanism.md`.

Read first, in this order:
1. `armorer/CLAUDE.md`, then `armorer/.ai-docs/principles.md`, whole.
2. `armorer/.claude/skills/revisiona/checklist.md`: the "Scale of gravity", and the sections of the first half in its table "The two halves": Reversibility and blast radius; Configuration and composition; State and data; Start and storage; Deployment and update; Design system. Say in one line which do not apply.
3. The docs of the paths it touches: `monados/claude_docs/topics/ci.md`, `monados/claude_docs/topics/ci/checks.md`, `monados/claude_docs/topics/ci/renovate.md`, with the writing rules and budgets of `monados/CLAUDE.md` and `monados/claude_docs/README.md`; and the ADRs in force `armorer/.ai-docs/decisions/0002*`, `0017*` and `0026*`.
4. What the change reads or guards: `tools/maps/scripts/docs`, `tools/maps/config/gomplate.yml`, the other templates beside the new ones, the root `mise.toml` and `Taskfile.yml`, `.github/renovate.json`, `.github/workflows/renovate.yml`, `scripts/ci/cache-key`, the note on Renovate at the top of `README.md`.

Judge also the fidelity of the docs: for each path, write what its doc, its help text or the implementation report says the change does, then find where the code does otherwise. Does the change do what was agreed, no less and no more? A claim about gomplate or Renovate is checked at the version the project pins (gomplate 5.3.1 in `tools/maps/mise.lock`; Renovate 44.257.9 in `.github/workflows/renovate.yml`), on its source at that tag, read with `curl` or `gh api`, never from memory.

To try something: a clone of the worktree made with `git clone -q --no-hardlinks` in a folder of `mktemp -d`, with `git config commit.gpgsign false` in it and `export MISE_TRUSTED_CONFIG_PATHS=<that folder>` for your process only. The check runs in half a second from the root of the clone: `tools/maps/scripts/docs --check --commitlint "$PWD/tools/commits/scripts/lint"` (0 in line, 65 a rule broken, 69 a tool failed). Never `mise trust`, never a global setting.

Limits: no WebFetch; nothing written in the worktree or in /home/andreaaazo/Dev/monad; no virtual machine, no `task check` of the whole repository, nothing longer than a minute. Read-only calls to GitHub.

Return your findings, the most serious first: for each, `file:line`, what breaks and where, the command or the source that proves it, the fix, the gravity by the "Scale of gravity", and how sure you are (verified, reproduced, inferred). If a part is right, one line. Prefix each finding with A: A1, A2, and so on.

## Reply A

- Given: the commit `d7674dc`, its brief, the design, the review findings and the bar. Not given: any run of Renovate or of CI. The brief states no verdict. The implementation report states its own ("accepted, fixed"); I tested it and did not take it as given.
- Tools: Read, Bash, WebSearch, SubagentHandback. I used Bash and SubagentHandback only.
- Checklist: "Start and storage", "State and data" and "Design system" do not apply (nothing kept, started or seen). "Deployment and update" applies only as Renovate's update path.
- Trials: run in a `git clone --no-hardlinks` in `/tmp`, now deleted. Paths start from `/home/andreaaazo/Dev/monad/.claude/worktrees/maps-relock-check`. "The check" is `tools/maps/scripts/docs --check --commitlint "$PWD/tools/commits/scripts/lint"`.

No blocking finding. Today's configuration is correct and the check passes on it. A1 is the only important one.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| A1 | **The `.mise/locks` assertion passes on a filter that commits none of those files.** `tools/maps/templates/relock.tmpl:32` tests the literal text `<module>/.mise/locks/**` with Go's `path.Match`. There `*` matches the characters `**`, so a filter ending in `/*` passes. Renovate uses minimatch, where `*` stops at `/`, and the real files are two folders deeper (`tools/checks/.mise/locks/pypi-reuse/6.3.0/uv.lock`).<br>In practice: with that one-character slip, the next PyPI or npm tool update commits `mise.lock` without its graphs, and the dependency group turns red. That is the fault the report says M3 closed. The help (`tools/maps/scripts/docs`, "commits its mise.lock and its .mise/locks") and the report ("Three assertions more", M3) claim more than the code does.<br>**Fix:** require a filter that ends in `/**` and whose prefix matches the folder. In a new `define`: `if strings.HasSuffix "/**" .`, then `path.Match (strings.TrimSuffix "/**" .) $graphs`. I tried it: 0 on clean data, 65 on the seed. | important | In a clone: `sed -i 's#tools/\*/.mise/locks/\*\*#tools/*/.mise/locks/*#' .github/renovate.json`, then the check: exit 0.<br>minimatch 10.2.6 (the version in Renovate 44.257.9's `package.json`), with `dot: true`, on that `uv.lock`: `**` true, `*` false.<br>gomplate v5.3.1 `internal/funcs/path.go:55`: `Match` calls Go's `path.Match`.<br>Renovate `execute-post-upgrade-commands.ts`: `minimatch(pattern, { dot: true }).match(relativePath)` | reproduced for the check and the glob; the red group is inferred, Renovate was not run | the check failing on that `sed`, or minimatch matching the nested file |
| A2 | **A pattern with `!` passes in silence.** Adding `"!tools/maps/mise.toml"` to `matchFileNames` leaves `tools/maps` without its relock, and the check exits 0. `renovate.md` and the report disclose it, but the help says without exception that the rule "matches its mise.toml". One assertion would replace the caveat (principle 11).<br>**Fix:** in `relock.tmpl`, assert that no entry of `matchFileNames` starts with `!`, and drop the caveat from `renovate.md`. | minor, since it is disclosed and none exists today | the check after adding that entry: exit 0. Renovate `lib/util/string-match.ts`, `matchRegexOrGlobList`: every negative pattern must hold | reproduced | the check failing on that entry |
| A3 | **The `uv` step is not guarded.** Without `mise -C tools/checks install --locked uv` in `commands`, or without `installTools.mise`, the check still exits 0. `renovate.md` and the rule's own description say mise needs that `uv` for the PyPI graphs. The help does not claim this, and the design did not ask for it.<br>**Fix:** name the limit in `renovate.md`, or assert the command. | minor: a failed command becomes an artifact error, so it is loud | `sed -i '/install --locked uv/d' .github/renovate.json`, then the check: exit 0. Same with `"mise": {}` changed to `"node": {}` | reproduced for the check; the failing relock is inferred | `mise lock --bump` of `tools/checks` working with no `uv` |
| A4 | **Two messages say something false, so the developer is sent the wrong way.**<br>(a) `relock.tmpl:20` compares for equality but reports only excess. With `description` deleted, it says the rule "has more than description, matchFileNames and postUpgradeTasks: drop the rest".<br>(b) `modules.tmpl:11` ignores Task's short include, `maps: ./tools/maps/Taskfile.yml`, then says `Taskfile.yml` "does not include tools/maps/Taskfile.yml", though it does.<br>**Fix:** (a) say "must have exactly"; (b) read the string form too, or say "with `taskfile:`". | minor: both fail on the safe side | (a) `sed -i '/"description": "Relock the root/d' .github/renovate.json`, then the check: 65 with that text. (b) the include rewritten in short form: 65 with that text | reproduced | other messages on those two edits |
| A5 | **Valid globs are refused, and no doc says so.** `renovate.md` names only `!` as unread. `**/mise.toml` as the sole pattern covers the root in minimatch, but the check says Renovate "does not relock after an update of mise.toml". `tools/{checks,commits,maps,monad-yamlfmt}/mise.toml` is refused too. mise also allows `tools/*` in `config_roots`, and the check refuses it.<br>**Fix:** in `renovate.md`, say the check reads only `*` within one folder and a final `/**`. | minor: false red, never false green | the check on each edit: 65. mise v2026.12.11 `docs/tasks/monorepo.md`: "or a single-level glob" | reproduced | the check passing on them |
| A6 | **A module whose file has another name mise accepts is still seen by nothing.** `docs` lists only `**/mise.toml`. A tracked `armorer/.mise.toml` in no list exits 0, though Renovate's mise manager would update it. Finding 10 asked for the same listing as `scripts/ci/cache-key`, so this is as agreed, and no such file exists today.<br>**Fix:** none needed now; one clause in `checks.md` if wanted. | minor | `cp tools/maps/mise.toml armorer/.mise.toml; git add armorer`, then the check: exit 0. Renovate `lib/modules/manager/mise/config-files.ts`: `.mise{,.*}.toml` | reproduced | the check failing on that file |
| A7 | **Step 2 of the README note is past the writing budget.** It grew from 23 to 53 words; "Writing" of `monados/CLAUDE.md` gives a bullet 40 and names a README.<br>**Fix:** for example, "In the same change, delete `tools/maps/templates/relock.tmpl` and every mention of it or of the relock in `tools/maps/` and `CONTRIBUTING.md`." | minor; whether the budget of `monados/` binds the root README is a reading of mine | `awk '/^> 2\./{f=1}/^> 3\./{exit}f' README.md \| sed 's/^> *//' \| wc -w`: 53; 23 at `9e4bdc6` | verified | the budget not applying to the root README |

- Runner-up: build nothing. renovatebot/renovate#47884 is open and will delete `relock.tmpl`. A forgotten module already fails loudly, as a red group. The check also has no test of its own, and A1 shows what that costs: one of its assertions tests nothing useful for a one-character fault. Its strongest part is `modules.tmpl`, which is permanent and catches what nothing else does. The change still wins, because the stalled group would hold every tool update and increment 3 adds a module soon.

Right as it is:
- Agreed scope: finding 10 (both assertions, listed from git) and finding 19 (help and `ci.md`) are done. The two assertions live in a file that survives the README steps.
- Two templates instead of one: justified, and disclosed in the report.
- "Of two that match a file Renovate runs only the last": true. `postUpgradeTasks` has no `mergeable` in `lib/config/options/index.ts` at 44.257.9, and `mergeChildConfig` replaces it.
- Grouped updates: a first upgrade from another manager does not lose the relock. Renovate collects `executionMode: branch` tasks from every upgrade of the branch.
- The permission match: Renovate also tests each command against each pattern as a regular expression.
- A module included but called by no root task passes, as `checks.md` says. I reproduced it by deleting `maps:lock:check`.
- renovate#47884: open, last updated 2026-12-18, as the report says.
- Budgets of the docs: `checks.md` 1296 of 1300, `ci.md` 2191 of 2200. `renovate.md` is past 800 but shrank from 854 to 851.
- ADR 0002: nothing outside the exempt paths points to `.ai-docs/` or `claude_docs/`.
- ADR 0017: one commit, one header line, no body or trailer, by the user alone.
- ADR 0026: its "Risks" row on `tools/maps` is now true.
- Reversibility: a two-way door. A revert loses no data, lock or permission.

## Brief B

Find what is wrong. Each finding with evidence anyone can rerun.

The work: one commit, `d7674dc`, `ci(maps): check that renovate relocks every module`, in the worktree /home/andreaaazo/Dev/monad/.claude/worktrees/maps-relock-check, against `9e4bdc6`, the point where its branch left the default branch. Read it with `git -C /home/andreaaazo/Dev/monad/.claude/worktrees/maps-relock-check diff 9e4bdc6 d7674dc`, and read whole each new file: `tools/maps/templates/modules.tmpl`, `tools/maps/templates/relock.tmpl`, `armorer/.ai-docs/reports/reviews/2026-12-22-implementation-dtcg-mechanism.md`. All paths below start from that worktree.

What it implements: increment 1 of `armorer/.ai-docs/reports/designs/2026-12-21-dtcg-mechanism.md` (G5, Choice 7, "Plan" point 1), with findings 10 and 19 of `armorer/.ai-docs/reports/reviews/2026-12-22-design-dtcg-mechanism.md`.

Read first, in this order:
1. `armorer/CLAUDE.md`, then `armorer/.ai-docs/principles.md`, whole.
2. `armorer/.claude/skills/revisiona/checklist.md`: the "Scale of gravity", and the sections of the second half in its table "The two halves": Services; Security; Dependencies and cost; Tests; What is seen. Say in one line which do not apply.
3. The docs of the paths it touches: `monados/claude_docs/topics/ci.md`, `monados/claude_docs/topics/ci/checks.md`, `monados/claude_docs/topics/ci/renovate.md`; and the ADRs in force `armorer/.ai-docs/decisions/0002*`, `0017*` and `0026*`.
4. What the change reads or guards: `tools/maps/scripts/docs`, `tools/maps/config/gomplate.yml`, the other templates beside the new ones, the root `mise.toml` and `Taskfile.yml`, `.github/renovate.json`, `.github/workflows/renovate.yml`, `scripts/ci/cache-key`.

The heart of your half is Tests. For each assertion the two templates make: is there an input for which it stays green while the thing it promises is false, and one for which it turns red while everything is right? Seed plausible mistakes, one at a time: a module added, moved, renamed or removed; a rule of Renovate changed; an include of the Taskfile written in another way it accepts; a file name with a space or an accent; a path that git quotes. Compare how the templates match a file name or a command with how Renovate itself matches them. A claim about gomplate or Renovate is checked at the version the project pins (gomplate 5.3.1 in `tools/maps/mise.lock`; Renovate 44.257.9 in `.github/workflows/renovate.yml`), on its source at that tag, read with `curl` or `gh api`, never from memory. Then judge whether the proofs that the implementation report gives show what they claim.

To try something: a clone of the worktree made with `git clone -q --no-hardlinks` in a folder of `mktemp -d`, with `git config commit.gpgsign false` in it and `export MISE_TRUSTED_CONFIG_PATHS=<that folder>` for your process only. The check runs in half a second from the root of the clone: `tools/maps/scripts/docs --check --commitlint "$PWD/tools/commits/scripts/lint"` (0 in line, 65 a rule broken, 69 a tool failed). Never `mise trust`, never a global setting.

Limits: no WebFetch; nothing written in the worktree or in /home/andreaaazo/Dev/monad; no virtual machine, no `task check` of the whole repository, nothing longer than a minute. Read-only calls to GitHub.

Return your findings, the most serious first: for each, `file:line`, what breaks and where, the command or the source that proves it, the fix, the gravity by the "Scale of gravity", and how sure you are (verified, reproduced, inferred). If a part is right, one line. Prefix each finding with B: B1, B2, and so on.

## Reply B

- Given: commit `d7674dc` against `9e4bdc6`, the bar, the design and its review, the implementation report. Not given: a live Renovate run. I read Renovate 44.257.9 at its tag but did not run it. I read no gomplate source: its behaviour below is observed with the pinned binary.
- Tools: Read, Bash, WebSearch (not used), SubagentHandback.
- Sections that do not apply: Services (no process or port); What is seen (nothing rendered). Security: no permission, secret or new source of code. Dependencies: none added; the check runs in 0.4 s.

Paths start from `/home/andreaaazo/Dev/monad/.claude/worktrees/maps-relock-check`. "Green" and "red" are the exit of `tools/maps/scripts/docs --check --commitlint "$PWD/tools/commits/scripts/lint"` in a scratch clone, with one fault seeded at a time from the clean commit. I found no blocking fault.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| B1 | **The check stays green when Renovate can no longer lock the PyPI tools.** `tools/maps/templates/relock.tmpl:27-36` asserts only `lock --bump`. `tools/checks` also needs `mise -C tools/checks install --locked uv` before it. If that command or its permission is lost, `tools/checks/mise.lock` is not rewritten and the update group stalls: the failure G5 exists to prevent. | important | Three seeds, all exit 0: the `uv` line deleted from `commands` in `.github/renovate.json`; its pattern deleted from `RENOVATE_ALLOWED_COMMANDS`; `installTools` dropped. In a clean HOME with no uv, `mise -C tools/checks lock --bump` exits 1: "pypi:reuse dependency graph needs uv >= 0.12.10 ... run `mise install uv`". | reproduced (the green check, the mise failure); the effect of dropping `installTools` is inferred | mise locking `tools/checks` without uv |
| B2 | **The `.mise/locks` assertion passes on a glob that commits nothing.** `relock.tmpl:33` matches the literal text `<module>/.mise/locks/**` as if it were a file. A pattern ending in one `*` matches those two characters, but no real file, which sits two folders deeper. The report marks M3 "Accepted, fixed"; that holds only when the line is absent, not when it is wrong. | important | `tools/*/.mise/locks/**` changed to `tools/*/.mise/locks/*`: exit 0. The same with `tools/*/.mise/*/*`. Renovate filters with `minimatch(pattern, { dot: true })` (`execute-post-upgrade-commands.ts`). minimatch 10.2.5 (Renovate declares 10.2.6) on `tools/checks/.mise/locks/pypi-reuse/6.3.0/uv.lock`: `**` true, `*` false. | reproduced | minimatch 10.2.6 matching that file with `locks/*` |
| B3 | **A module can be listed everywhere while nothing ever checks its lock.** `modules.tmpl:17` asks only for the include; its message asks for the calls, but nothing asserts them. The new text of `renovate.md` says a stale lock "would turn the group red". That is true only if the root `lock:check` calls the module. Otherwise the stale lock merges in silence. ADR 0026 also relies on this check for "A new module calls no lint", which an include does not prove. | important, unless written as an open point with its reason: `checks.md` states it as a fact under "The maps", not under "Open points" | `armorer` seeded through all the lists, with no root task calling it and no `armorer/Taskfile.yml` on disk: exit 0. `maps:lock:check` deleted from the root `lock:check`, then `task docs`' script run: exit 0. | reproduced | another check that fails on it |
| B4 | **An exclusion in `matchFileNames` is ignored in silence.** Renovate requires every `!` pattern to hold (`matchRegexOrGlobList`, `lib/util/string-match.ts`). `relock.tmpl:6-9` just finds no match for it and goes on. `renovate.md` admits this, but the usage text of `docs` promises the match without the limit. Principle 11: refuse what is not read. | important (silent; no such pattern exists today) | `"!tools/maps/mise.toml"` added after `tools/*/mise.toml`: exit 0, while Renovate leaves that module out of the rule. | reproduced (check), verified (source) | — |
| B5 | **A removed module leaves its relock command behind, unseen.** The check goes from the modules to the commands, never back. Renovate then runs `mise -C <gone> lock --bump`, which fails on each tool update. The other modules are still relocked, since each command has its own `try`, but the pull request gets an artifact error and its comment every time, which hides a real one. | minor | `tools/monad-yamlfmt` removed from disk, `config_roots` and the Taskfile, with its command left in `renovate.json`: exit 0. `mise -C tools/gone lock --bump` exits 1, "Directory specified with --cd does not exist". `.github/settings.json` requires Gate, not the artifact status, so I do not claim that the merge stops. | reproduced (check, mise); the effect on the pull request is read on the source | — |
| B6 | **Correct configurations turn red, with a message that misleads.** The templates read fewer spellings than the tools accept. | minor: loud, and today's files pass | All exit 65. `maps: ./tools/maps/Taskfile.yml`, the short include: "include it by that path", which it already does. `taskfile: ./tools/maps`, a folder. `config_roots = ["monados", "tools/*"]`, which mise 2026.12.11 documents (`docs/tasks/monorepo.md`, "Config roots"): "does not list tools/checks". `**/mise.toml`, a regex `/(^\|/)mise\\.toml$/`, or `tools/{checks,commits,maps,monad-yamlfmt}/mise.toml` in `matchFileNames`: "Renovate does not relock". minimatch accepts the first and third, and `getRegexPredicate` the second. Only the `!` limit is documented. | reproduced | — |
| B7 | **A path that git quotes breaks the check.** `tools/maps/scripts/docs:220` calls `git ls-files` without `-z`, so git escapes a name with an accent. `scripts/ci/cache-key`, the existing pattern for the same list, uses `-z`. | minor: module names are plain ASCII today | `tools/café` in every list: exit 65, `"tools/caf\303\251/mise.toml" pins tools, and config_roots ... does not list "tools/caf\303\251`. A name with a space is read correctly. | reproduced | — |
| B8 | **A module pinned in another mise file is unseen.** Only `mise.toml` is listed. Renovate's mise manager also updates `.mise.toml`, `.config/mise/config.toml` and others (`lib/modules/manager/mise/config-files.ts`). | minor: the scripts of the modules and `cache-key` also know only `mise.toml` | `tools/new/.mise.toml` tracked: exit 0. `tools/new/.config/mise/config.toml`: exit 0. | reproduced | — |
| B9 | **One message says the opposite of the fault.** `relock.tmpl:20` wants exactly three keys. With `description` missing it says the rule "has more than description, matchFileNames and postUpgradeTasks: drop the rest". | minor | `description` deleted: exit 65 with that text. | reproduced | — |
| B10 | **The proofs in the report cannot be rerun as written.** The case table gives an exit and a keyword, not the edit or the command. No row has a wrong glob, a lost `uv`, a `!`, a removed module or a missing call, which is where B1 to B5 are. "Renovate relocks every module: done" is wider than what the table shows. | minor | the report, "Points" and its table | verified | — |

**Fixes**
- B1: for each module whose `.mise/locks` holds a `pypi-*` folder, assert that its `install --locked uv` stands before its `lock --bump` in `commands`, that `RENOVATE_ALLOWED_COMMANDS` allows it, and that `installTools` has `mise`. I tried the first part: today 0, `uv` line deleted 65. The other two are not tried.
- B2: take only the `fileFilters` that end in `/**`, strip that ending, and match the rest against `<module>/.mise/locks`. Tried: today 0, `locks/*` 65.
- B3: assert that the `cmds` of the root `lock:check` call `<include>:lock:check` for each module; all five modules of today are called there. That also closes the stale lock of G5. The lint of ADR 0026 needs its own assertion or an open point, since `commits` has no call in the root `check`. Not tried.
- B4: assert that no `matchFileNames` pattern starts with `!`, and drop the limit from `renovate.md`. Tried: today 0, seeded 65.
- B5: assert that each `mise -C X` in `commands` names `.` or a module of `config_roots`.
- B6: accept the short include, or have the messages name the one spelling accepted.
- B7: `git -c core.quotePath=false ls-files`. This covers accents, not quotes or control characters.
- B9: "must have description, matchFileNames and postUpgradeTasks, and nothing else".
- B10: put the edit of each row in the report, and add the rows of B1 to B5.

- **Test of the change itself:** none exists. Reverting or weakening a template leaves `task check` green, as M4 to M6 of the report admit. `monados/claude_docs/topics/ci.md` already carries this as an open point, extended here to the lists, so I do not count it again. B1 and B2 are what it costs: both are faults that a run of seeded cases would have shown.
- **Runner-up:** a small script with its own seeded cases, run by `task check`, instead of gomplate templates. It could match with real `**`, braces and `!`, read `git ls-files -z`, and hold the case table as a test. gomplate wins on having no new tool and following the pattern beside it, and the relock half is due to be deleted. The case is stronger for `modules.tmpl`, which is permanent.

**Right as it is**
- The `armorer` sequence of the report (untracked, tracked, `config_roots`, include, `matchFileNames`, `fileFilters`, command, permission) gives the exits it claims, each with the right message.
- M1 (`matchManagers` added) and M3 as the report seeded it (the line removed) are both red. With no git repository, `docs` reports that git cannot list the files.
- "Of two rules that match a file Renovate runs only the last": `postUpgradeTasks` is not marked mergeable, so `mergeChildConfig` replaces it.
- The match of allowed commands is an unanchored regular expression in both the check and Renovate.
- `CONTRIBUTING.md` is in line: `--check` exits 0 on the clean commit.
- Step 2 of the `README.md` note names the files that `relock` touches, and rightly leaves the `mise` data source, which `modules.tmpl` still reads.
- Outside the harness, no line of the diff names `.ai-docs/` (ADR 0002).

I wrote nothing in the worktree: `git status --short` there is empty. All trials ran in temporary folders.

## The fix that was tried

Findings 1 to 6, on a scratch copy of `d7674dc`. The docs, the help and finding 8 are not in it.

```diff
diff --git a/tools/maps/templates/modules.tmpl b/tools/maps/templates/modules.tmpl
index b2eaa17..79fac95 100644
--- a/tools/maps/templates/modules.tmpl
+++ b/tools/maps/templates/modules.tmpl
@@ -6,14 +6,25 @@ SPDX-License-Identifier: AGPL-3.0-or-later
 {{- $files := strings.Split "\n" (include "mise-files") }}
 {{- test.Assert "git tracks no mise.toml at the root: the modules cannot be read" (has $files "mise.toml") }}
 {{- $roots := (ds "mise").monorepo.config_roots }}
-{{- $taskfiles := coll.Slice }}
-{{- range (ds "root").includes }}
-{{-   if test.IsKind "map" . }}{{ $taskfiles = $taskfiles | coll.Append (path.Clean .taskfile) }}{{ end }}
+{{- $root := ds "root" }}
+{{- $calls := coll.Slice }}
+{{- range $root.tasks }}
+{{-   range .cmds }}{{ if test.IsKind "map" . }}{{ if has . "task" }}{{ $calls = $calls | coll.Append .task }}{{ end }}{{ end }}{{ end }}
 {{- end }}
 {{- range $file := $files }}
 {{-   if ne $file "mise.toml" }}
 {{-     $module := path.Dir $file }}
+{{-     $taskfile := path.Join $module "Taskfile.yml" }}
 {{-     test.Assert (printf "%s pins tools, and config_roots of mise.toml does not list %s: add it there" $file $module) (has $roots $module) }}
-{{-     test.Assert (printf "%s pins tools, and Taskfile.yml does not include %s/Taskfile.yml: include it by that path, and call its tasks from those of the same name" $file $module) (has $taskfiles (path.Join $module "Taskfile.yml")) }}
+{{-     $name := "" }}
+{{-     range $key, $include := $root.includes }}
+{{-       if test.IsKind "map" $include }}{{ if eq (path.Clean $include.taskfile) $taskfile }}{{ $name = $key }}{{ end }}{{ end }}
+{{-     end }}
+{{-     test.Assert (printf "%s pins tools, and no include of Taskfile.yml has taskfile: ./%s: add one" $file $taskfile) (ne $name "") }}
+{{-     range $task, $_ := (file.Read $taskfile | data.YAML).tasks }}
+{{-       if and (has $root.tasks $task) (not (has (coll.Slice "default" "verify") $task)) }}
+{{-         test.Assert (printf "no task of Taskfile.yml calls %s:%s: call it from %s" $name $task $task) (has $calls (printf "%s:%s" $name $task)) }}
+{{-       end }}
+{{-     end }}
 {{-   end }}
 {{- end -}}
diff --git a/tools/maps/templates/relock.tmpl b/tools/maps/templates/relock.tmpl
index b4455bb..d75b022 100644
--- a/tools/maps/templates/relock.tmpl
+++ b/tools/maps/templates/relock.tmpl
@@ -7,6 +7,10 @@ SPDX-License-Identifier: AGPL-3.0-or-later
 {{-   $file := index . 0 }}
 {{-   range index . 1 }}{{ if path.Match . $file }}true{{ end }}{{ end }}
 {{- end }}
+{{- define "covered" }}
+{{-   $folder := index . 0 }}
+{{-   range index . 1 }}{{ if strings.HasSuffix "/**" . }}{{ if path.Match (strings.TrimSuffix "/**" .) $folder }}true{{ end }}{{ end }}{{ end }}
+{{- end }}
 {{- define "allowed" }}
 {{-   $command := index . 0 }}
 {{-   range index . 1 }}{{ if regexp.Match . $command }}true{{ end }}{{ end }}
@@ -17,21 +21,27 @@ SPDX-License-Identifier: AGPL-3.0-or-later
 {{- end }}
 {{- test.Assert (printf "%d rules of .github/renovate.json have postUpgradeTasks: keep one, the one that relocks every module, since of two that match a file Renovate runs only the last" (len $relocks)) (eq (len $relocks) 1) }}
 {{- $relock := index $relocks 0 }}
-{{- test.Assert "the rule of .github/renovate.json with postUpgradeTasks has more than description, matchFileNames and postUpgradeTasks: drop the rest, since another matcher leaves out some updates of those files" (eq (coll.Sort (coll.Keys $relock) | data.ToJSON) `["description","matchFileNames","postUpgradeTasks"]`) }}
+{{- test.Assert "the rule of .github/renovate.json with postUpgradeTasks must have description, matchFileNames and postUpgradeTasks, and nothing else, since another matcher leaves out some updates of those files" (eq (coll.Sort (coll.Keys $relock) | data.ToJSON) `["description","matchFileNames","postUpgradeTasks"]`) }}
+{{- test.Assert "the rule of .github/renovate.json with postUpgradeTasks leaves out files with a ! in matchFileNames: name the files it takes" (not (regexp.Match `"!` (data.ToJSON $relock.matchFileNames))) }}
+{{- test.Assert "postUpgradeTasks of .github/renovate.json does not install mise: add mise to its installTools" (has (index $relock.postUpgradeTasks "installTools") "mise") }}
 {{- $patterns := coll.Slice }}
 {{- range (ds "workflows" "renovate.yml").jobs.renovate.steps }}
 {{-   if has . "env" }}{{ if has .env "RENOVATE_ALLOWED_COMMANDS" }}{{ $patterns = data.JSONArray .env.RENOVATE_ALLOWED_COMMANDS }}{{ end }}{{ end }}
 {{- end }}
-{{- range $module := coll.Prepend "." (ds "mise").monorepo.config_roots }}
+{{- $commands := coll.Slice }}
+{{- range $module := coll.Prepend "." (coll.Sort (ds "mise").monorepo.config_roots) }}
 {{-   $config := path.Join $module "mise.toml" }}
 {{-   $lock := path.Join $module "mise.lock" }}
 {{-   $graphs := path.Join $module ".mise/locks" }}
-{{-   $command := printf "env MISE_SAFE=1 mise -C %s lock --bump" $module }}
 {{-   test.Assert (printf "Renovate does not relock after an update of %s: add it to matchFileNames of the rule with postUpgradeTasks in .github/renovate.json" $config) (ne (tmpl.Exec "globbed" (coll.Slice $config $relock.matchFileNames)) "") }}
 {{-   test.Assert (printf "Renovate does not commit %s: add it to fileFilters of postUpgradeTasks in .github/renovate.json" $lock) (ne (tmpl.Exec "globbed" (coll.Slice $lock $relock.postUpgradeTasks.fileFilters)) "") }}
 {{-   if file.Exists $graphs }}
-{{-     test.Assert (printf "Renovate does not commit %s/**: add it to fileFilters of postUpgradeTasks in .github/renovate.json" $graphs) (ne (tmpl.Exec "globbed" (coll.Slice (path.Join $graphs "**") $relock.postUpgradeTasks.fileFilters)) "") }}
+{{-     test.Assert (printf "Renovate does not commit %s/**: add it to fileFilters of postUpgradeTasks in .github/renovate.json" $graphs) (ne (tmpl.Exec "covered" (coll.Slice $graphs $relock.postUpgradeTasks.fileFilters)) "") }}
+{{-     if regexp.Match `"pypi-` (file.ReadDir $graphs | data.ToJSON) }}{{ $commands = $commands | coll.Append (printf "env MISE_SAFE=1 mise -C %s install --locked uv" $module) }}{{ end }}
 {{-   end }}
-{{-   test.Assert (printf "Renovate does not write %s: add to commands of postUpgradeTasks in .github/renovate.json: %s" $lock $command) (has $relock.postUpgradeTasks.commands $command) }}
-{{-   test.Assert (printf "Renovate may not run %s: allow it in RENOVATE_ALLOWED_COMMANDS of .github/workflows/renovate.yml" $command) (ne (tmpl.Exec "allowed" (coll.Slice $command $patterns)) "") }}
+{{-   $commands = $commands | coll.Append (printf "env MISE_SAFE=1 mise -C %s lock --bump" $module) }}
+{{- end }}
+{{- test.Assert (printf "commands of postUpgradeTasks in .github/renovate.json do not relock the root and every module, and nothing else: make them %s" (data.ToJSON $commands)) (eq (data.ToJSON $relock.postUpgradeTasks.commands) (data.ToJSON $commands)) }}
+{{- range $commands }}
+{{-   test.Assert (printf "Renovate may not run %s: allow it in RENOVATE_ALLOWED_COMMANDS of .github/workflows/renovate.yml" .) (ne (tmpl.Exec "allowed" (coll.Slice . $patterns)) "") }}
 {{- end -}}
```
