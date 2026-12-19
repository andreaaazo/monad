<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of github-refused-the-token-of-monados-release, 2026-12-19

- Skill: /devops-implementa
- Commit: `073289320c6405e61184fafb9418fa50cae64b01`, the tree it changes, in the worktree
  `.claude/worktrees/incident-release-app-permission` of the repository.

## Approved

- The actions 3, 4 and 5 of
  `claude_docs/reports/incidents/2026-12-19-github-refused-the-token-of-monados-release.md`:
  the probe that takes the token of the release, the row of Publish, and `Closes #124`.
- Level: full, by "The level of a run" of `claude_docs/critique.md`: a job that holds a key,
  the one of the release.
- The sources of today: `create-github-app-token` has v3.5.0 since 2026-12-18T16:07Z, which
  only adds OIDC for an App of an organization; the pin stays v3.4.0, the one of Publish,
  and Renovate moves both after its 7 days. `checkout` v7.0.1 is the latest.

## Proposals

### 3. The probe: done

- Files: `../.github/workflows/monados-release-token.yml`, new;
  `../tools/maps/templates/workflows.tmpl` and the usage text of
  `../tools/maps/scripts/docs`; `../CONTRIBUTING.md`, its map, a paragraph and a row; ADR
  0018 and the docs.
- What it does: after a merge into `main` that changes `monados-release.yml` or itself, its
  job `take` runs the step "Create a token for monad-release" of Publish, in the
  environment `monad-release`, and ends. No checkout, no setup, no cache. Its `alert` opens
  an issue when it is red. `monados-release.yml` is untouched.
- Its check, six rules of `tools/maps`, in the fast checks: each breach below was made in a
  scratch copy, then `tools/maps/scripts/docs --check`, which exits 65 with a message that
  says what to put back; with no breach it exits 0.

  | Rule | Breaches seen red |
  | --- | --- |
  | `monados-release.yml` starts only on its schedule or by hand | a push to `main` added |
  | the workflow exists | the file removed |
  | its trigger, whole | `branches: stable`; the path excluded by a later `!`; the path dropped |
  | its jobs are `alert` and `take` | a second job that publishes; a skipped job that `take` needs; `take` renamed |
  | the keys of `take`, and the `if` of Choose | `if: false`; `continue-on-error` |
  | one step, the one of Publish but for its `id`, and its environment | a permission more in Publish; one less in the probe; another version; `if: false` or `continue-on-error` on the step; a second step; another environment |

- Only CI can show that the probe works: the job "Take the token of monad-release" of
  monadOS Release Token runs at the merge of this change, since its own file is in the
  paths. Green: its log says "Token revoked" in the last step. Red: the step "Create a token
  for monad-release" says why, as in run 50419579265 (422), and an issue "monadOS Release
  Token is red on main" opens. That it goes red on a permission not granted is known from
  that run of the same step, not from this workflow.

### 4. The row of Publish: done

- `../CONTRIBUTING.md`, "When a Check Fails", "Publish the ISO and move stable": the
  sentence on a token that GitHub refuses, as the incident wrote it.

### 5. `Closes #124`: left to the pull request

- The Summary of its body ends with `Closes #124`: `/consegna` writes it. The issue was open
  on 2026-12-19.

## Settings left to the user

None: the environment `monad-release`, its key, the variable `RELEASE_APP_CLIENT_ID` and the
permission of the installation exist, and run 50422299203 used all four. The policy
`monad-events` allows `push`.

## Checks

- `task check` at the root, on the final tree: exit 0, with actionlint and zizmor on the new
  workflow ("No findings to report").
- `task test:unit` at the root: exit 0, 99 of 99 of monados, and the Go tests.
- Only CI: the probe, above, and its `alert`.

## Verified

- Each rule of `tools/maps`, on 17 breaches, red, and green with none (reproduced).
- That the same step passes with the permission granted, and fails without it: runs
  50422299203 and 50419579265 (read).
- That a push with `paths` starts a workflow here: Settings, run 49947818288 of
  2026-12-17T01:07:59Z, at the merge of #98 (read).
- Not verified: the probe and its `alert` on GitHub; that actionlint and zizmor accept a YAML
  anchor, for the option not chosen.

## Way back

Revert the commit: the probe, its rules and its row go, and nothing else used them. The
release does not change either way. Two-way, with nothing lost.

Order with other work: the ADRs 0013 to 0017 are in the main checkout, not committed, and add
their lines at the end of the same table of `claude_docs/decisions/README.md`. Whichever
change ships second puts its lines in order, 0018 last.

## Independent critique

- Level: full, because the change adds a job that holds the key of the release.
- Critic: `.claude/agents/critic.md`.
- Count: 10 findings: 10 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 125060 tokens, 2 minutes.

### Brief

The work: an implementation in the CI of the monorepo `andreaaazo/monad`, not yet committed, in the git worktree `/home/andreaaazo/Dev/monad/.claude/worktrees/incident-release-app-permission` on top of `0732893`. Read it with `git diff HEAD` there, whole, docs and ADR included; the same diff is in `/home/andreaaazo/.claude/jobs/cec2fc1e/tmp/change2.patch`. The project is the folder `monados/`; paths of its docs start there.

Two runs wrote that diff, and they ship together. The earlier one, an incident, already had its critique: its report `claude_docs/reports/incidents/2026-12-19-github-refused-the-token-of-monados-release.md`, the line in `.claude/skills/consegna/SKILL.md`, the row in `claude_docs/skills.md`, and the parts of `claude_docs/topics/` on what happened on 2026-12-19. Judge this run: `.github/workflows/monados-release-token.yml`, `tools/maps/templates/workflows.tmpl`, `tools/maps/scripts/docs`, `CONTRIBUTING.md`, ADR 0018 with its line in `claude_docs/decisions/README.md`, `claude_docs/overview.md`, and what `claude_docs/topics/ci.md`, `claude_docs/topics/ci/alerts.md`, `claude_docs/topics/ci/github.md` and `claude_docs/topics/release.md` say of monadOS Release Token. The report of the implementation is not written yet, and the "Critique" of ADR 0018 says PENDING for that reason.

What was approved: the actions 3, 4 and 5 of that incident report, its section "Fix", "Actions", and the user's answer in "To decide". The request, as the user gave it: "/devops-implementa claude_docs/reports/incidents/2026-12-19-github-refused-the-token-of-monados-release.md 3 4 5". Action 5, `Closes #124`, goes in the body of the pull request, which another skill writes later. Does the change do what was approved, no less and no more?

Read first, in `monados/`: `CLAUDE.md`, `claude_docs/overview.md`, `claude_docs/sources.md`. The bar: `claude_docs/principles.md`; `claude_docs/topics/ci.md` with its parts `checks.md`, `alerts.md`, `github.md`; `claude_docs/topics/release.md`; the ADRs in force of the areas `ci` and `release` (0018 is the first); the sections "Rules of this repo for CI/CD" and "Built to last" of `.claude/skills/devops-implementa/SKILL.md`; "An argued choice" of `claude_docs/README.md` for the ADR; "Scale of gravity" of `.claude/skills/revisiona/checklist.md`. For each path, read its doc first, write what it says the change does, then find where the code does otherwise.

Find what is wrong. Each finding with evidence anyone can rerun. The rules of `tools/maps` run with `task --dir tools/maps docs:check`, in a few seconds; to try a breach, copy the tree into a scratch folder under `/home/andreaaazo/.claude/jobs/cec2fc1e/tmp/critic2/` and run `tools/maps/scripts/docs --check` there with `MISE_TRUSTED_CONFIG_PATHS` set to that folder.

Limits: read only, nothing written in the worktree or in `/home/andreaaazo/Dev/monad`; no `WebFetch`; no long test, no build of the ISO or of a virtual machine; `gh` only for calls that read, and never start, rerun or cancel a workflow.

### Reply

- Given: the uncommitted diff on `0732893`, the approved actions 3, 4 and 5, the bar, and the incident report. Not given: the implementation report, the proofs of the new rules, or a run of the probe (none exists before the merge). The brief did not say what to conclude.
- Tools: Read, Bash, WebSearch, SubagentHandback. I used only Bash. Breaches ran in `/home/andreaaazo/.claude/jobs/cec2fc1e/tmp/critic2/`. In each, I redrew the maps with `tools/maps/scripts/docs`, then ran `--check`. The untouched copy passes with exit 0.
- Short answer: the workflow does what was approved, and I found nothing blocking in it. The weak part is its guard. Several breaches that the docs or ADR 0018 say turn the check red stay green, and the ADR records a user decision that has not been taken yet.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **The trigger check passes when the probe never runs after a merge.** The rule only asks that the path appears in `on.push.paths`. It reads neither `branches` nor a later negative pattern. Its message speaks of "its push to main", and the ADR's "Confirmation" relies on it. The probe would then die silently, the same fault as the incident. | important | `tools/maps/templates/workflows.tmpl`, the last new assert (line 135). Breach a: `branches: [main]` changed to `[stable]`; draw 0, check 0. Breach b: `'!.github/workflows/monados-release.yml'` added after the path; draw 0, check 0. GitHub: "A matching negative pattern … after a positive match will exclude the path" (`data/reusables/actions/workflows/triggering-a-workflow-paths1.md`, `github/docs` at `92b5c4d58ad6`, read 2026-12-19). Fix: assert that `branches` is exactly `main` and `paths` is exactly the two files. | reproduced | Another fast check that goes red on a or b. I tried only `docs:check`, not the whole `task check` |
| 2 | **"Its job can be skipped" is not held.** The rule compares the `if` and the number of steps, but not `needs`. If `take` needs a job that is skipped, `take` is skipped too, and the alert stays silent because nothing failed. ADR "Confirmation" and `topics/release.md` both say the check fails when the job can be skipped. | important | Breach: job `other` with `if: false`, `take: needs: other`, `other` added to the alert's `needs`, and its row in `CONTRIBUTING.md`; draw 0, check 0. Fix: assert that `take` has no `needs`. | reproduced (the check stays green); inferred (the skip on GitHub, not run) | `docs:check` red on that breach |
| 3 | **Driver 1, the one that decides for A, has no check.** The ADR says A holds "by construction: it holds no step that publishes". The rule limits the steps of `take`, not the jobs of the workflow. A second job beside it, with the environment `monad-release` and a publishing step, passes. So does adding `push` to `monados-release.yml`, which would publish at every merge. The incident's action 3 asks "to hold: Choose and Publish never run on that event". "Built to last" asks a check for each invariant. | important | Breach c: job `other`, environment `monad-release`, `run: task release:publish`, with its alert `needs` and its row; draw 0, check 0. Breach d: `push: branches: [main]` added to `monados-release.yml`; draw 0, check 0. Fix: assert that the probe's jobs are exactly `alert` and `take`, and that `monados-release.yml` has only `schedule` and `workflow_dispatch`. | reproduced | A check that goes red on c or d |
| 4 | **The probe can ask with another key than the release.** The rule compares the step, but the key comes from the job's `environment`, which is not compared. If Publish moves to another environment, the probe stays green on the old one while the release may fail. The ADR says the probe asks "exactly what the release will ask", and its risk row says "the steps are compared whole". | important | Breach: the environment of Publish changed to `monad-release-2` only; draw 0, check 0. Fix: compare `environment` of `take` and `publish` too. | reproduced | `docs:check` red on that breach |
| 5 | **The ADR records an approval that is still pending.** Its header says "Status: Accepted" and "its place is put to the user before it ships", so the decision in its title is not yet the user's. `topics/release.md` already writes "(ADR 0018, the user decided)" after the whole design. `CLAUDE.md` makes that mark stand until the user changes it, so a design Claude chose would become binding. | important | ADR 0018, header; `topics/release.md`, "monadOS Release Token". The incident's "To decide" records only "Sì, aggiungilo (Recommended)", to a probe, and action 3 leaves "where it lives" to this run. Fix: ask before shipping, write the answer, and until then limit the mark to the existence of the probe. | verified | A recorded answer of the user on the place |
| 6 | **The ADR quotes words the record does not show as the user's.** It rejects a start by hand on "the user's words 'only when a merge changes the file'". The recorded answer is the one in finding 5. The nearest text is action 3, written by the incident run: "a job that runs only when a merge into `main` changes …". An option is rejected on that quote. | minor | `grep -rn "only when a merge" monados/claude_docs` finds the quote only in the ADR. | verified (the record); the conversation was not given | The user's message with those words |
| 7 | **Option B is weighed in its weakest form.** The ADR says B loses on driver 1 "by a condition on Choose". That condition could be held by `tools/maps`, as A's own rules are. On driver 3, B is listed as "two steps in one file", but GitHub supports YAML anchors, so inside one file the `with` block could be written once. That gives B a better driver 3 than A, which keeps a copy. | minor | ADR, "Options" and "Rejected". `content/actions/reference/workflows-and-actions/reusing-workflow-configurations.md:192-240`, `github/docs` at `92b5c4d58ad6`. Not tried: whether the repo's YAML formatter and gomplate accept anchors. | verified (GitHub); inferred (the effect on B) | The formatter or gomplate refusing anchors |
| 8 | **The new failure row covers one cause only.** `topics/release.md` and the ADR say a new version of the action that breaks also turns the probe red, and "Re-run all jobs" is the way to see a renewed key. The row only says GitHub "refuses a permission". For a wrong key or a broken action it sends the owner to a page that shows nothing. | minor | `CONTRIBUTING.md`, row "Take the token of monad-release"; compare the Renovate row, which names the key and the installation. Principle 14: what does a failure tell the developer to do next? | verified | None |
| 9 | **Small facts in the ADR.** (a) It calls the file "about 60 lines, two thirds of it the `alert`". It has 67 lines and the alert is 27, about 40%. (b) `apps.json`, `actions-group-concurrency.md:3,17-18` and `re-run-workflows-and-jobs.md:4` have no commit or date, which `sources.md` requires. The last two say what the ADR claims at `92b5c4d58ad6`. (c) "the token is revoked when the job ends" is best effort: a failed revocation is only a warning. | minor | (a) `wc -l` and `awk` on the workflow. (b) read with `gh api`. (c) `lib/post.js` of `create-github-app-token` at `f418cff`: `core.warning("Token revocation failed…")`. | verified | None |
| 10 | **The register skips 0013 to 0017.** Those files exist in the main checkout, not in this branch. The register is ordered by number and lines are added at the end. If this ships first, the other five must be inserted above 0018, and both changes touch the end of the same table. State the order in the pull request. | minor | `ls /home/andreaaazo/Dev/monad/monados/claude_docs/decisions`; `claude_docs/README.md`, "The register". | verified (the files); inferred (the conflict) | Those ADRs merging first |

- Runner-up, B, a job in `monados-release.yml`: one file, no second `alert`, no new concurrency group, and the permissions could be written once with an anchor instead of copied and compared. Choose gets `github.event_name != 'push'`, held by one assert, and `queue: max` protects a waiting release. A still looks right to me: in B one lost condition publishes an immutable release, while in A a lost guard costs only a late alarm. That argument holds fully only once finding 3 is fixed.

- Scope: no less and no more than approved.
  - Action 3 is done, with its row, environment, `cache-mode: none` and no setup beside the key.
  - Action 4 is done; the sentence asked for is in the Publish row.
  - Action 5 is left to the body of the pull request, as the brief says; #124 is still open.
  - The workflow also starts when its own file changes. Action 3 does not name that, but it gives the first proof at the merge, and the docs say it.

- Right as it is:
  - The token step equals the one of Publish but for its `id`. A permission added only to the release turns the check red with a clear message.
  - `continue-on-error` on the step, a removed `if`, a renamed `take` and a deleted workflow all turn the check red.
  - At the pinned commit, the action retries only on 5xx and network errors, so a 422 fails at once.
  - The token is revoked by default; run 50422299203 logged "Token revoked" for the same step.
  - The `monad-release` environment on GitHub has a branch policy, and the job asks for `main` too.
  - The top permissions only read; only `alert` writes issues.
  - The concurrency group is the workflow's own name, so the probe cannot cancel a waiting release.
  - A re-run uses the same commit, so "Re-run failed jobs" after accepting the permission is a valid proof, within 30 days.
  - The map, the usage text of `tools/maps/scripts/docs`, `overview.md`, `topics/ci.md`, `alerts.md` and `github.md` agree with the workflow, apart from the findings above.
  - Nothing in `CONTRIBUTING.md`, the workflow or `tools/maps` points to `claude_docs/`.

- Not verified: the probe on GitHub, its alert, and the whole `task check`.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted. The trigger is compared whole | both breaches green before (rerun), 65 after | `bar:` the line of "Prove it" below; the case: these two breaches |
| 2 | Accepted. The jobs and the keys of `take` are compared whole | the breach green before (rerun), 65 after | `bar:` the same line |
| 3 | Accepted. The jobs of the probe, and what starts `monados-release.yml`, are compared whole | both breaches green before (rerun), 65 after | `held:` `.claude/skills/devops-implementa/SKILL.md`, "Each invariant of the target architecture gets its check" |
| 4 | Accepted. The environments are compared | the breach green before (rerun), 65 after | `bar:` the same line |
| 5 | Accepted. The place was asked, and the ADR and `claude_docs/topics/release.md` hold the answer | the question and its answer, below | `held:` `claude_docs/principles.md`, principle 15: a mark "(the user decided)" with no answer behind it; the second, after finding B2 of `claude_docs/reports/plans/2026-12-18-power-management.md`, so the next rung was proposed, below |
| 6 | Accepted. The row names the probe approved, not words of the user | the question of the incident said "parte solo quando un merge su main cambia monados-release.yml"; the user answered "Sì" | |
| 7 | Accepted. B holds its condition by a rule, and an anchor; A still wins, on driver 1 | `task --dir tools/checks yaml:check` green on a copy with an anchor; `github:lint` found no file there, so actionlint and zizmor did not run | |
| 8 | Accepted. The row names the permission, the key and the action | `../CONTRIBUTING.md`, the row | |
| 9 | Accepted. The lines counted again, the sources dated, the revocation said as it is | `wc -l`, 67; the `alert`, 27; `lib/post.js` and `README.md:16` at `f418cff` | |
| 10 | Accepted. Said in "Way back", for the pull request | the files in the main checkout | |

### Rebuttal

None: no finding was rejected.

### To decide

- Where does the probe live? A workflow of its own (recommended), or a job in
  `monados-release.yml`. The user, 2026-12-19: "Workflow a parte (Recommended)".
- A line in "Prove it" of `.claude/skills/devops-implementa/SKILL.md`, which would have
  caught findings 1, 2 and 4: "A check of a configuration compares the whole of what it
  guards (a trigger, a job) with what it must be, never looks for one part of it: what is
  added beside that part passes." The user, 2026-12-19: "Aggiungila (Recommended)". Written in
  this run.
- The next rung for finding 5, in "Open points" of `claude_docs/skills.md`: "The first case
  seeds a mark "(the user decided)" with no answer of the user behind it, a fault that
  critics found twice, on 2026-12-18 and 2026-12-19." The user, 2026-12-19: "Annotalo
  (Recommended)". Written in this run.

## Sources

- The repository at `0732893`: `../.github/workflows/` whole for the release, Settings and
  the alerts; `../.github/actions/setup/action.yml`; `../scripts/ci/alert`;
  `../tools/maps/` (`templates/workflows.tmpl`, `templates/ci.tmpl`, `scripts/docs`,
  `config/gomplate.yml`); `../tools/checks/config/github/`; `../CONTRIBUTING.md`.
- Docs: `CLAUDE.md`, `claude_docs/principles.md`, `critique.md`, `sources.md`, `README.md`,
  `topics/ci.md` with its parts, `topics/release.md`, the register, `templates/adr.md`, the
  report of the incident, `.claude/skills/revisiona/checklist.md`.
- `github/docs` at `92b5c4d58ad6`, by `gh api` 2.107.0, 2026-12-19:
  `actions-group-concurrency.md:3,17-20`, `triggering-a-workflow-paths1.md` and
  `triggering-a-workflow-paths5.md`, `re-run-workflows-and-jobs.md:4,20`,
  `reusing-workflow-configurations.md`, "YAML anchors and aliases".
- `actions/create-github-app-token` at `f418cff399f7` (v3.4.0): `action.yml`,
  `lib/post.js`, `README.md:16`; the release notes of v3.5.0, 2026-12-18.
- The latest releases of `actions/checkout` (v7.0.1), `rhysd/actionlint` (v1.7.12),
  `zizmorcore/zizmor` (v1.33.1) and `hairyhenderson/gomplate` (v5.3.1), each the one pinned,
  by `gh`, 2026-12-19.
- Runs 49947818288, 50419579265 and 50422299203; the environment `monad-release` and its
  branch policy, `main`; issue #124; by `gh`, 2026-12-19.
- Tools: task 3.55.0, gomplate 5.3.1, monad-yamlfmt of the repository, yamllint, actionlint
  1.7.12 and zizmor 1.33.1, pinned by `../tools/`.
