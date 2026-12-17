<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0101. The CI/CD keeps nine invariants: thin YAML by audit, a row for each job by check, and the gates of `stable` only while no key that moves it writes workflows (supersedes 0091)

- Status: Accepted
- Supersedes: 0091
- Date: 2026-12-16
- Area: `ci`
- Decided by: Claude, approved by user

## Context

ADR 0091 set nine invariants, each with its check. The audit of the alignment of the
workflows (`claude_docs/reports/devops/2026-12-16-workflow-alignment.md`) found three of
them short: I2, thin YAML, had no check, and five steps kept logic in YAML; I9, local
parity, checked only the maps, while four jobs that can go red (Propose, Choose,
Publish, Renovate) had no row in "When a Check Fails" of `CONTRIBUTING.md`, and an
alert named nothing to do; I7, the verifiable release, rested on a condition no ADR
wrote. The user approved proposals 3 and 4 and its "To decide 2" on 2026-12-16.

## Drivers

1. Checked by a machine, from principle 11: a broken invariant fails `task check`, not
   the next audit.
2. Essential only, from principle 10: a check costs its rule, its exceptions and its
   trials, and is added when a breach is present.
3. Developer experience, from principle 14: a red job says what to do next, and runs
   where the developer runs it.

Constraints: ADR 0062, built to last (the user decided); one GitHub App per job that
writes (ADR 0027, the user decided), with `monad-deps` and `monad-bench` exempt from
review; `stable` moves only through monadOS Release (ADR 0040, the user decided).

## Options

The options of proposals 3 (I2) and 4 (I9) of the report, with its scores out of 5:

| Option | Checked | Essential | Developer experience |
| --- | --- | --- | --- |
| Status quo: ADR 0091 as written | no: five steps of logic and four missing rows stood unseen until the audit, sure | yes, sure | a red Publish or Renovate sends the owner to the log with no hint, sure |
| I2: a script for each step of logic, no rule (P3 D, 3.80) | no: a new step is seen at the next audit, sure | yes: five scripts, sure | the logic runs on the PC and under ShellCheck, sure |
| I2: the scripts and a rule in `tools/maps` on each `run:` (P3 B, 3.70) | yes | no: the rule needs two exceptions (the gates, the summary) and its own trials, as costly as the five scripts, likely | as P3 D |
| I2: only the title into a task (P3 C, 3.75) | no | yes | four steps keep logic in YAML, three of them silent when they break, sure |
| I9: a row for each job, a rule in `tools/maps`, a link in each alert (P4 B, 4.00) | yes: a job with no row fails `task check`, eight breaches seen to fail | a few lines of template, sure | the alert links the table, sure |
| I9: the rows and the link, no rule (P4 C, 3.90) | no: the next job misses its row again, as four did in the commit that gave two of them their alert, sure | yes | as P4 B until a job is added |

## Decision

- Chosen: P3 D and P4 B. The invariants, each with its check:

  | # | Invariant | Check |
  | --- | --- | --- |
  | I1 | Small: a new slice, host, tool or tool module changes no workflow; a benchmark or a job changes one list, which a check proves | `tools/maps`: the lists of the benchmarks (ADR 0076), the `needs` of each gate and of each `alert`; the pattern `tools/[a-z][a-z0-9-]*` in `renovate.yml` |
  | I2 | Thin YAML: each `run:` calls one task or one script, at most piped to `tee` or redirected into a `GITHUB_*` file; the `exit 1` of the gates, the page of a benchmark in the summary and the glue of the setup action stay | none, by choice: each audit |
  | I3 | Automatic: every pin moves by Renovate, under the same release age | the Dependency Dashboard and each audit; the image of Renovate by ADR 0092 |
  | I4 | Pinned: actions by full commit, enforced by GitHub; runner by version; explicit shell and timeout; tools locked with checksums | zizmor, actionlint, `sha_pinning_required` (ADR 0097), `tools/maps`, `lock:check` |
  | I5 | Least privilege: read only at the top; a job that writes holds its own App key, from an environment only `main` may use; no job that writes or holds a key reads a cache, nor installs more than the tools of the root | zizmor, `tools/maps` (`cache-mode`, ADR 0094; `modules: false` on each setup step of a job that writes or holds a key, ADR 0107; a `run:` that installs tools passes), `.github/settings.json` (environments) |
  | I6 | The settings of GitHub in a file, checked every day as far as a key that only reads can see, and whole by the owner | Settings and `task settings:check` (ADR 0108) |
  | I7 | Verifiable release: `stable` only on a commit green in both gates, its ISO attested and verified, immutable. The gates bind a check by its name and its app, not its workflow, so they hold only while no key that can move `stable` can also add a workflow (ADR 0102), and while every change that reaches `main` passes a review or comes from a bot the user trusts (ADR 0027): the ruleset `side-branches`, once the owner makes it, keeps every other key from the branch of a pull request (ADR 0105) | the rulesets of `stable` and `side-branches`, `release:publish` (ADRs 0073 and 0106), `tools/maps`: the job ISO attests the ISO it keeps; that no key that moves `stable` writes workflows: none, an open point of `claude_docs/topics/ci.md` |
  | I8 | Loud: each workflow that runs on `main` or on a schedule opens an issue `red` when it fails, even when a tool of a module cannot be installed, which links to the table of failures | `tools/maps`: a job `alert` in each, needing the gate or every other job (ADR 0070), that runs the root `scripts/ci/alert` with `modules: false`, which the setup action honours on each step that runs `task` in the forms `claude_docs/topics/ci.md` lists; the link: none |
  | I9 | Local parity: each job that runs a task runs one a developer runs; `task verify` is CI on a pull request, but the title, which `task lint:title` lints; each job but the gates and the alerts has its row in "When a Check Fails", which names the job and its workflow | the maps of `CONTRIBUTING.md`, and the rows, by the `docs:check` of `tools/maps` |

- Why it wins: P4 B is the only option for I9 that is checked, and loses to P4 C only
  a few lines of template, accepted because four rows were already missing. P3 D wins on
  essential only: the five scripts close I2 today, and the rule of P3 B would cost as
  much as they do for what one audit found; it loses on checked, accepted because a new
  step of logic in YAML breaks nothing at once.
- Details: `claude_docs/topics/ci.md`, "The jobs" and "Built to last";
  `claude_docs/topics/release.md` for I7.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | checked | five steps of logic and four missing rows, unseen until the audit of 2026-12-16 | the workflows never changed |
| P3 B, a rule on each `run:` | essential | two exceptions and its own trials, for five steps that the scripts already fix (report, P3) | an audit finds a new step of logic in YAML |
| P3 C, the title only | developer experience | the merge wait, the entry test and the version of mise stay in YAML, and fail silently (report, P3) | the title were the only step a developer meets |
| P4 C, no rule | checked | the four rows were missed in the commit that gave two of those jobs their alert (`e81ae00`) | jobs were never added |
| Checked by audits only, from ADR 0091 | checked | four breaches unseen until the audit of 2026-12-16 (ADR 0091) | audits ran at each change |
| Workflows generated from a template, from ADR 0091 | essential | a second source of each workflow; `needs` must stay literal | workflows were added often |
| A script with `yq`, from ADR 0091 | essential | gomplate, pinned in `tools/maps`, already reads every workflow (ADR 0076) | `tools/maps` were dropped |
| Workflow lockfiles for I4 now, from ADR 0091 | checked | Renovate flags its support experimental (`lib/modules/manager/github-actions/readme.md` at 45.38.0), as zizmor 1.33.1; actionlint does not know them | Renovate drops "experimental" |
| zizmor alone, without actionlint, from ADR 0091 | developer experience | actionlint runs ShellCheck on each `run:` (`tools/checks/scripts/github/lint`), which zizmor does not | I2 moves the shell out of YAML: this ADR met it, but dropping actionlint was not proposed or approved, so it stays an open point of `claude_docs/topics/ci.md` |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The rule of the rows never fails | each breach made in a scratch copy | eight failed with their message on 2026-12-16: the row of Renovate, of Propose, of Choose removed; a job of CI renamed; the row only in another table; a job with no name; a job renamed as the job of another workflow; a row naming the wrong workflow (`claude_docs/reports/reviews/2026-12-16-implementation-workflow-alignment.md`) |
| A rule of the alert, of the attestation or of the cache never fails | each breach made in a scratch copy | eighteen failed with their message on 2026-12-16: an alert that runs another command, one without `modules: false`, one with `modules: true`, one whose step has an `if`; the job ISO without `actions/attest`, attesting another path, `SHA256SUMS` or a path out by `..`, uploading another path, either step under an `if`; the setup action with `task bootstrap` or the save of the cache whatever its input, or with no `task bootstrap`; a job without an environment that names `secrets.X`, `secrets['X']` or `toJSON(secrets)`, and a secret in the `env` of a workflow (`claude_docs/reports/reviews/2026-12-16-implementation-chore-claude-docs-and-skills.md`) |
| The rule of the jobs with an environment never fails | each breach made in a scratch copy | nine failed with their message on 2026-12-16: Compare or Publish without `modules: false`, Publish with no `with`, with `modules: true`, with an expression, with the setup named as a remote action, with a second setup step at an unclean path; the alert of Settings without `modules: false`, or with no setup, under the template it now shares (`claude_docs/reports/reviews/2026-12-16-implementation-contents-write-keys.md`) |
| A job of a reusable workflow named apart from its row | the rule builds the name GitHub shows, `Caller (…) / Job` | the row of Propose removed fails with `Benchmark (…) / Propose the result` |
| A new step of logic in YAML | each audit counts the `run:` steps | a hope until the next audit; P3 B is the fallback |
| A title, written by whoever opens a pull request, run as a template of Task or as shell | the title reaches the script only through `PR_TITLE`, which the shell of Task expands as one word; Task runs the templates in `CLI_ARGS` | on 2026-12-16 a title holding `{{.HOME}}`, `{{env "…"}}`, `{{/* … */}}`, `$(id)` and backquotes was linted as written |

## Confirmation

- `task check`, through the `docs:check` of `tools/maps`, fails when a workflow breaks
  I1, I4, I5, I8, the attestation of I7 or the rows of I9; Settings fails when GitHub
  leaves I6 or the ruleset of the condition of I7 in what a key that only reads sees,
  and the owner's `task settings:check` in the rest. For I8 the rule reads a step of the
  setup action that runs `task` in the forms that `claude_docs/topics/ci.md` lists,
  since gomplate has no parser of the shell: `exec task`, `mise run` or a script that
  runs the task, in a step with no `if`, pass it; for I5 the rule reads the setup action
  only, so a `run:` that installs the tools itself passes it (ADR 0107). I2, the half of
  the condition of I7 that ADR 0102 holds, the checks of `release:publish` and the link
  of I8 have no check.

## Critique

- `claude_docs/reports/reviews/2026-12-16-implementation-workflow-alignment.md`, section
  "Independent critique", at the full level: 9 findings, 11 accepted rows and 1 rejected.
- The strongest objection, blocking: the title of a pull request, passed after `--`, was
  run by Task as a template, so a title could pass the lint and leave another header on
  `main`. It ended accepted: the title passes through `PR_TITLE`, and a title holding
  templates and shell was linted as written. Next, the row of a job matched any
  workflow; the row now names its workflow, and eight breaches fail.
- `claude_docs/reports/reviews/2026-12-16-implementation-chore-claude-docs-and-skills.md`, section "Independent critique", at the full level. Its strongest
  objection against this ADR, minor: the rules of I7 and I8 passed an attestation of
  `SHA256SUMS`, a path out by `..`, and a step of the attestation or of the alert under
  an `if`, so the check of I7 claimed more than it saw. It ended accepted: the rules now
  fail on each, and an upload whose path ends in `/` passes.
- `claude_docs/reports/reviews/2026-12-16-implementation-changes-2.md`, section
  "Independent critique", at the full level, with its mutation trial. Its strongest
  objection, minor: the guard of the key of `monad-bench` and of the tools of the
  modules, an `if` that starts with its test, passed a comparison after it (`… == 'true'
  == false` inverts the test), and the rule of the alert passed the setup named as a
  remote action. It ended accepted: the `if` must be the test alone or followed by `&&`,
  and the alert counts the setup by the end of its path. The review before it,
  `claude_docs/reports/reviews/2026-12-16-changes-2.md` (its finding 2), found the
  "Confirmation" claiming more than the rule of I8 reads; it now names the forms it
  reads.
- `claude_docs/reports/reviews/2026-12-16-implementation-contents-write-keys.md`, section
  "Independent critique", at the full level: 13 findings in two rounds, all accepted.
  Its strongest objection against this ADR, important: the rule of I5 reads only the
  setup action, so a job with an environment that ran `mise install --locked` or
  `task bootstrap` in a `run:` step passed `docs:check`, and I5 claimed more than its
  check saw. It ended accepted: I5, its "Confirmation" and ADR 0107 name what the rule
  reads, and a rule on `run:` was not proposed. Next, I7 said in the present tense that
  `side-branches` keeps other keys out, before the owner made it; it now says "once the
  owner makes it".

## Consequences

- A new job needs its row in "When a Check Fails", or `task check` fails; a new step of
  logic goes into a task or a script of the root `scripts/ci/`.
- Operations stay out: telling the owner that a machine is behind `stable` waits for the
  first real machine (`vader` is a placeholder, ADR 0007).

## Revisit when

- An audit finds a new step of logic in YAML: P3 B.
- zizmor alone, without actionlint: I2 moved the shell out of YAML on 2026-12-16, so
  ShellCheck reads one-line steps there, and mise marked actionlint deprecated on
  2026-12-03 (the analysis, "Next"); the next audit weighs it.
- Renovate drops "experimental" for workflow lockfiles.
- actionlint needs a third ignore, or on 2027-06-30, whichever comes first.
