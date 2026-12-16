<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of lane-ci, 2026-12-17

The commit of `HEAD`: `e81ae006236b85866d7be0521a4bfe57c9af0b15`, the branch `lane/ci`,
in the worktree `.claude/worktrees/ci` of the root, with the staged batch of the lane as
its base, kept as it was; this change is the unstaged part on top of it
(`git diff`, 15 files). It implements the findings 1 to 8 of the review
`claude_docs/reports/reviews/2026-12-16-lane-ci.md` (1 blocking, 2 to 4 important, 5 to
8 minor), all in one round as that review recommends, each with the fix it proposes; of
finding 2 only the corrected doc and the open point, since the fix of the code goes to
`/progetta` later. It also writes in the "Open points" of `claude_docs/skills.md` the
three answers of the user to the "To decide" of the design
`claude_docs/reports/designs/2026-12-16-durable-queue.md` of the lane `queue`, read and
not written: (1) the coordinator writes the root `.claude/queue`: yes; (2) one script,
the `Stop` hook of `lane.md`, writes the end record of a turn: yes; (3) a fourth guard
hook in `lead.md`: yes. Started by `/lead-coordina`; the user asked for a fast and lean
round, `task check` and `task test:unit` only. Nothing is committed.

## Level

Full, because the change touches a job of CI that holds a key, the job ISO of monadOS
with `id-token: write`, and the release, `scripts/release/publish` ("The level of a run"
of `claude_docs/critique.md`). The user named no level. So a critic and a mutation trial
ran, and `/revisiona` of the code comes before `/consegna`.

## Doors

Every point is a two-way door: workflows, templates and the configuration of the checks,
a script, and docs, each undone by reverting its lines, with nothing lost. No release is
made by this change: `release:publish` changes how it passes its flags and the text of
the notes of the next release, whose one-way door (ADR 0106) is as before. Nothing
reaches a machine.

## What was touched, in order

1. `.github/workflows/monados.yml`: `modules: false` on the setup of the job ISO, and the
   name of that step.
2. `tools/maps/templates/workflows.tmpl`: the rule of ADR 0107 on the template `writes`,
   but for the jobs `alert`; and a rule on the group of the `alert` of `ci.yml`.
3. `claude_docs/decisions/0107-a-job-with-a-key-installs-only-the-root-tools.md`,
   rewritten in place (a draft of the lane); its line in `claude_docs/decisions/README.md`;
   the row I5 of ADR 0101, a draft of the lane too.
4. `claude_docs/topics/ci.md` and `claude_docs/topics/release.md`: the job ISO beside
   Compare and Publish, and the new rules.
5. `.github/workflows/ci.yml`: the group of the job `alert`, with `queue: max`, and the
   name of its checkout; `tools/checks/config/github/actionlint.yaml`: the key `queue`
   left out for `ci.yml`, as for the benchmarks.
6. `claude_docs/topics/ci/alerts.md`: findings 3 and 7.
7. `scripts/release/publish`: one list of flags for `gh attestation verify` and for the
   notes; `claude_docs/topics/release.md`.
8. `CONTRIBUTING.md` and `claude_docs/topics/release.md`: the run of Monday.
9. `claude_docs/code/benchmarks.md`: the copy of the history, and its open point.
10. `claude_docs/skills/coordinator.md`: the times of the end of a lane, `ToolSearch` and
    `Skill`, and the pointer to the design of the queue.
11. `claude_docs/skills.md`: the answers on the queue, and two open points made shorter
    so the doc stays at 300 lines.

## The points

### 1. The job ISO installs only the tools of the root: done

- Files: `.github/workflows/monados.yml`, `tools/maps/templates/workflows.tmpl`, ADR 0107,
  its register line, the row I5 of ADR 0101, `claude_docs/topics/ci.md`,
  `claude_docs/topics/release.md`. Door: two-way.
- Verified before: `scripts/test/iso` and `scripts/iso/build` resolve only `nix`,
  `scripts/release/build` only `git` and Nix, each with `type -P`; `monados/mise.toml`
  pins only `go`, and ADR 0107 already showed `task` running in `monados/` with the tools
  of the root only. Only CI shows that it is enough.
- The rule now asserts on each job that `writes` marks (an environment, a permission
  `write`, or a secret), not only on a job with an environment. After the critic
  (finding 5) it skips the jobs `alert`, which the rule of I8 holds with its own message.
- Proof, red without the change and green with it, in a scratch copy of the worktree
  (`/home/andreaaazo/.claude/jobs/4920ec33/tmp/scratch`, every file added to git), from
  `tools/maps` with `MISE_TRUSTED_CONFIG_PATHS` set to the copy:
  - the widened rule, the job ISO without `modules: false`: `task docs:check`, exit 201,
    "assertion failed: the job iso of monados.yml writes or holds a key, and the step Set
    up the pinned tools and nix installs the tools of every module beside it: set
    modules: false on each step that uses the setup, so only the tools of the root run in
    the job";
  - with the line: exit 0;
  - the alert of `ci.yml` with `modules: true`: red, first with the message of the key;
    after the fix of finding 5 of the critic, red with the message of I8, "the alert of
    ci.yml installs the tools of every module: set modules: false on each step that uses
    the setup, and use it at least once, so it does not fail where the red it reports
    failed" (copy `scratch2`).
- Only in CI: the job ISO of the first run of monadOS on `main` after the merge. Its red
  would be the step "Install a host from the ISO in a virtual machine" or "Build the
  files of the release" failing on a missing tool, with the issue of its `alert`.

### 2. A benchmark can drop an entry: doc and open point done, the fix left to `/progetta`

- Files: `claude_docs/code/benchmarks.md`. Door: none, a doc.
- The doc now says what the code does: the script copies the history of the commit it
  measures, `history.py` appends (`kept.open("a")`), the script writes it back whole, and
  "Propose the result" checks out the latest `main` and unpacks the two files over it.
  The open point names the race, its signal, that nobody reads that diff, the fix that
  changes who writes the history, and two checks that would fail loud (in Propose, in CI
  on the pull request), for `/progetta` to weigh. Verified on
  `.github/workflows/monados-benchmarks.yml`, `scripts/bench/audio` and
  `benchmarks/history.py`; the race itself is inferred, not observed.

### 3. The alert on a pull request: done

- Files: `claude_docs/topics/ci/alerts.md`, and the name of the checkout of the `alert`
  of `ci.yml`, which said the same wrong thing ("so that no code of the pull request gets
  the token"), now "so that no script of the pull request runs with the token". Door:
  two-way.
- Source: `events-that-trigger-workflows.md` of `github/docs` at `dc428f9a2c66`, line 734,
  "rather than in the context of the merge commit, as the `pull_request` event does", and
  its table for `pull_request` (`GITHUB_SHA` the merge commit), read with `gh api` on
  2026-12-17.

### 4. The times of the end of a lane: done

- Files: `claude_docs/skills/coordinator.md`. Door: none, a doc.
- Proof: `jq` on the transcript
  `~/.claude/projects/-home-andreaaazo-Dev-monad--claude-worktrees-ci-monados/0382f7dd-5022-42a0-9091-825d28197962.jsonl`:
  `assistant` with `stop_reason` `end_turn` at `2026-12-16T18:10:52.547Z`, `system`
  `turn_duration` at `18:10:54.847Z`, then `away_summary` at `18:19:10.674Z`; 19:10:52 and
  19:10:54 in Zurich. The open point also points now to the design of the queue.

### 5. The notes give the same check of the attestation: done

- Files: `scripts/release/publish`, `claude_docs/topics/release.md`. Door: two-way; acts at
  the next release.
- After the critic (finding 4), `main` keeps one list, `attestation_flags`, which both
  `gh attestation verify` and `notes` read; `notes` writes it with `printf ' %q'`.
- Verified: the four flags in the `--help` of the pinned `gh`, 2.106.1
  (`/nix/store/f2spm7nzf3vcj79zl6lwrw0pr57y86qw-gh-2.106.1`, built from the pinned
  nixpkgs); `bash -n`; `notes` rendered with sample values in a shell, which wrote
  `gh attestation verify 2026.12.20.iso --repo owner/repo --signer-workflow
  owner/repo/.github/workflows/monados.yml --source-ref refs/heads/main --source-digest
  0123abcd --deny-self-hosted-runners`. No test runs `release:publish`: an open point of
  `claude_docs/topics/release.md`, unchanged. Only CI: Publish of monadOS Release on
  Sunday 2026-12-20; a red would be its step of `release:publish`, with the issue of its
  `alert`.

### 6. The run of Monday: done

- Files: `CONTRIBUTING.md`, `claude_docs/topics/release.md`. Door: none, docs. Verified on
  `scripts/release/choose` (it stops only when the newest green commit is `stable`) and
  the "Consequences" of ADR 0071.

### 7. One issue for one red: done

- Files: `.github/workflows/ci.yml`, `tools/checks/config/github/actionlint.yaml`,
  `tools/maps/templates/workflows.tmpl`, `claude_docs/topics/ci/alerts.md`,
  `claude_docs/topics/ci.md`. Door: two-way.
- The job `alert` of `ci.yml` has a group for the workflow and the ref,
  `cancel-in-progress: false` and, after the critic (finding 2), `queue: max`, so no red
  waiting is dropped (`actions-group-concurrency.md` of `github/docs` at `dc428f9a2c66`,
  lines 15 to 20). actionlint 1.7.12 does not know `queue`, so its configuration leaves
  the key out for `ci.yml`, as for `monados-benchmarks.yml`.
- A rule of `tools/maps`, added after the mutation trial (its mutant 5): the `alert` of
  `ci.yml` has a `concurrency`, `cancel-in-progress: false`, `queue: max`, and a group
  that names `github.ref` and not `github.sha`. Proof in `scratch2`: green unmutated;
  red, "assertion failed: the job alert of ci.yml runs at once for two red pushes, and
  the root scripts/ci/alert could open two issues for one red: …", with the group
  dropped, with `cancel-in-progress: true`, with the group on `github.sha`, with it on
  `github.ref` and `github.sha`, and with `queue` dropped.
- Only on GitHub: two red pushes on `main` in a row.

### 8. `ToolSearch` and `Skill` of `lead`: done as a doc line and an open point

- Files: `claude_docs/skills/coordinator.md`. Door: none, a doc. The review allowed this
  fix or the removal of `Skill` after a trial; the trial needs a real session of the
  coordinator, so `Skill` stays and its removal waits for it (open point).
- Sources, read raw with `curl` on 2026-12-17: `tools-reference.md`, `ToolSearch`
  "Searches for and loads deferred tools"; `skills.md`, lines 581 to 626: a skill named
  at the start of a message runs directly, `disable-model-invocation: true` stops Claude
  only "Not on its own", and a name after plain text "counts as your permission for that
  message". After the critic (finding 1) the doc says what `Skill` reaches: a skill of
  the repo named after plain text, run in the conversation of `lead`, against its
  routes. `Monitor`, `SendMessage` and `TaskStop` were deferred in this session, Claude
  Code 2.1.350.

### The answers on the durable queue: done

- Files: `claude_docs/skills.md`, and the pointer in `claude_docs/skills/coordinator.md`.
  After the critic (finding 6) each answer keeps the bound of its question: the four
  commands that the allowlist pins, the record only when the checks let the turn end,
  the hook that blocks once.

## Mutation trial

One general-purpose subagent at effort `medium`, in its copy
`/home/andreaaazo/.claude/jobs/4920ec33/tmp/mutation/copy`, on the change as it stood
before the critic; each survivor rerun by the author in `scratch2`.

| # | Mutant | Result | Rerun | Verdict |
| --- | --- | --- | --- | --- |
| 1 | `modules: false` of the job ISO dropped | killed by `docs:check` | exit 201 | killed |
| 2 | the rule narrowed back to an environment (and 2b, with mutant 1) | survived | `docs:check` exit 0 | rejected: a rule relaxed on a tree that keeps it passes; a workflow broken on purpose for each rule would be a new level of test, a decision with its ADR (`claude_docs/topics/ci.md`, "Open points"); no job of CI sees it |
| 3 | the assertion inverted, `every` against `root` | killed by `docs:check` | | killed |
| 4 | `writes` not counting a permission `write` (and 4b, with mutant 1) | survived | `docs:check` exit 0 | rejected: as mutant 2 |
| 5 | the `concurrency` of the `alert` of `ci.yml` dropped | survived | `task check` exit 0 | accepted: the rule of point 7, seen red on it and on four other breaches |
| 6 | `--deny-self-hosted-runners` dropped from the notes | survived | `task check` exit 0 | rejected: after point 5 the notes and the call read one list, so this fault no longer stands apart; dropping a flag from the list passes `task check` too, since no test runs `release:publish`, and a test of a Bash script with a stub `gh` would be a new level of test (`claude_docs/topics/release.md`, "Open points"); no job turns red, the release only verifies less |
| 7 | the commit not passed to `notes` | survived | `task check` exit 0 | rejected: as mutant 6; after point 5, `notes` called without the list would write the command with no flags, and only a reader of the release would see it |

## Surface on each host

None changed: the change touches no module, role, host, contract, core, installer or
input of the flake (`git diff --stat` on those paths is empty). The ISO is built by Nix
from the flake; `modules: false` changes which tools mise installs in the job, not what
Nix builds. So `surface.nix` was not run.

## Rollout

- Nothing reaches a machine: no `switch`, no `boot`.
- After the merge, the owner reads the first run of monadOS on `main`: in the job ISO,
  the step "Set up the pinned tools of the root and nix" shows "Install the pinned tools
  of every module" skipped, and the steps of `test:iso`, `release:build` and the
  attestation are green. The signal to go back: the job ISO red on a missing tool; then
  revert the line of `monados.yml` and the rule of `workflows.tmpl` together, since the
  rule fails without the line.
- On Sunday 2026-12-20 the notes of the release hold the whole command of
  `gh attestation verify`.

## What `task check` and `task test:unit` said

- `task check` from the root of the worktree, after the fixes of the critic: exit 0, "all
  checks passed!" (`checks`, actionlint and zizmor, `monad-yamlfmt`, `maps`, `monados`).
  It first failed on the formatting of `ci.yml`, a name too long for one line, which the
  formatter of the repo then folded.
- `task check` from `monados/`: exit 0, "all checks passed!".
- `task test:unit` from `monados/`: "95/95 successful", exit 0.
- `claude_docs/checks`: exit 0, no output.
- Left to CI: the job ISO after the merge, Publish on Sunday, two red pushes.

## Verified, and not

- Verified: each source named above, on its pinned version or commit; each new rule red
  on its breaches and green on the tree; the render of the notes.
- Not verified: that `modules: false` is enough for the job ISO (only CI); the race of
  the benchmarks; whether `initialPrompt` needs `Skill`; that the group of the `alert`
  queues on GitHub as documented.

## How to undo

Revert the unstaged lines of these 15 files (`git checkout -- FILE` on each, before a
commit), or revert their commit; no state is left anywhere.

## Independent critique

- Level: full, because the change touches a job of CI that holds a key and the release
  ("The level of a run" of `claude_docs/critique.md`).
- Critic: `.claude/agents/critic.md`.
- Count: 7 findings: 7 accepted, 0 rejected, 0 to decide; 0 withdrawn after the
  rebuttal; 0 settled later by the user for the critic. Cost: 119,769 tokens, 6.9
  minutes, as the completion of the subagent reports them.
- Trials, when they ran: a general-purpose mutation trial, 7 mutants and 2 combinations:
  2 killed, 5 survived, each rerun by the author (table above); 63,193 tokens, 4.5
  minutes.

### Brief

The brief of the critic, word for word:

```text
Find what is wrong. Each finding with evidence anyone can rerun.

## The work

A change of the monad monorepo, uncommitted, in the worktree `/home/andreaaazo/Dev/monad/.claude/worktrees/ci` (branch `lane/ci`, `HEAD` e81ae006236b85866d7be0521a4bfe57c9af0b15). The worktree holds an earlier batch staged in the index; this change is the unstaged part on top of it, and only it is the work:

    git -C /home/andreaaazo/Dev/monad/.claude/worktrees/ci diff

The same diff, 568 lines, code, docs and ADRs included, is saved at `/home/andreaaazo/.claude/jobs/4920ec33/tmp/brief/change.diff`. The files as they stand are in the worktree.

What was agreed, which this change implements, and nothing else:

1. The findings 1 to 8 of the review `monados/claude_docs/reports/reviews/2026-12-16-lane-ci.md` of that worktree (it is untracked there; read it whole), each with the fix that review proposes. For its finding 2, only the corrected doc and the open point in this round; the real fix of the code goes to a later design. ADR 0107 is a draft of this lane (not on `main`), so it may be rewritten in place, as the review says.
2. In the "Open points" of `monados/claude_docs/skills.md`, the three answers of the user to the "To decide" of the design `/home/andreaaazo/Dev/monad/.claude/worktrees/queue/monados/claude_docs/reports/designs/2026-12-16-durable-queue.md` (another lane, read only): (1) the coordinator writes the root `.claude/queue`: yes; (2) one script, the `Stop` hook of `lane.md`, writes the end-of-turn record: yes; (3) a fourth guard hook in `lead.md`: yes.

Attack by risk: the job of CI that holds the identity that signs the ISO, the rule of `tools/maps`, the release script, the concurrency of the alert, then the docs and ADRs.

Fidelity of the docs: for each path the change touched, read its doc first (`monados/CLAUDE.md`, "Where to look"), write what the doc says the change does, then find where the code does otherwise. A doc that misleads the next session is a finding. Check each source a doc cites (a file of `github/docs` at a commit, a page of `code.claude.com/docs/en/`, a transcript, a command) says what the doc claims.

## The bar

Read each whole before you judge:
- `monados/claude_docs/principles.md`;
- the "Design Characteristics" of `monados/README.md`;
- `monados/.claude/skills/revisiona/checklist.md`, all of its sections, and its "Scale of gravity" for the gravity of each finding;
- `monados/claude_docs/README.md`, "Writing", "Limits" and "An argued choice" (for ADR 0107);
- the ADRs in force of each area the change touches: run `monados/claude_docs/checks --decisions ci release benchmarks claude_docs monados` from `monados/` of the worktree.

## Rules

- No `WebFetch`. Read sources as `monados/claude_docs/sources.md` says: `gh api` (every call a GET) for GitHub, `curl -fsSL` of the raw `.md` page and `grep` for `code.claude.com/docs/en/`.
- No long test: no `task test`, `task test:slice`, `task test:host`, `task test:iso`, `task iso:build`, `task bench`, no image build, no VM, no background session of `claude`. Commands of a couple of minutes at most (`grep`, `nix eval`, `bash -n`, `shellcheck`, `actionlint`, `task docs:check` of `tools/maps`, `task check`, `task test:unit`).
- Write nothing in the worktree, in the main checkout `/home/andreaaazo/Dev/monad`, or in any other worktree. A trial runs in a scratch copy under `/home/andreaaazo/.claude/jobs/4920ec33/tmp/critic/` only. No sudo.

Return your findings in the table of your definition.
```

The brief of the mutation trial, word for word:

```text
You run a mutation trial on one change of the monad monorepo. Read `/home/andreaaazo/Dev/monad/.claude/worktrees/ci/monados/CLAUDE.md` first for the rules of the repo.

## The change

The unstaged diff of the worktree `/home/andreaaazo/Dev/monad/.claude/worktrees/ci` (`git -C /home/andreaaazo/Dev/monad/.claude/worktrees/ci diff`, also saved at `/home/andreaaazo/.claude/jobs/4920ec33/tmp/brief/change.diff`). The worktree also holds an earlier batch, staged in the index; it is the base, not the change. The parts with code:

- `.github/workflows/monados.yml`: the job `iso` (which holds `id-token: write` and `attestations: write`) passes `modules: false` to the setup action.
- `tools/maps/templates/workflows.tmpl`: the rule that a job may not use the setup action without `modules: false` now applies to every job that the template `writes` marks (an environment, a permission `write`, or a secret named in the job or in the workflow `env`), not only to jobs with an `environment`.
- `.github/workflows/ci.yml`: a job-level `concurrency` on the job `alert`.
- `monados/scripts/release/publish`: the release notes pass `--source-ref`, `--source-digest` (the commit) and `--deny-self-hosted-runners` to `gh attestation verify`.

## The tests that cover it

No unit test covers these files. The check that covers the first two is the `docs:check` of `tools/maps`: from the folder `tools/maps` of a copy, `task docs:check` (it runs gomplate over the workflows; it exits 0 and prints nothing but the task line when all holds). `task check` from the root of the copy runs it too, with actionlint, zizmor and the YAML formatter, in about a minute.

## What to do

1. Make a scratch copy of the worktree, files as they stand, under `/home/andreaaazo/.claude/jobs/4920ec33/tmp/mutation/` only: for example `git -C /home/andreaaazo/Dev/monad/.claude/worktrees/ci ls-files -z --cached --others --exclude-standard | xargs -0 cp --parents -t DEST` from the worktree root, then `git init`, `git add -A` and a commit in DEST. Set `MISE_TRUSTED_CONFIG_PATHS=DEST` for every command, and use `/usr/bin/python3 -I` (not the `python3` shim) for any Python. Run the check once on the unmutated copy: it must pass.
2. Make five or six mutants of the change, one at a time, each one small fault a check should catch: for example the line `modules: false` of the job ISO dropped; the rule narrowed back to jobs with an environment; the assertion of the rule inverted or relaxed (`every` against `root`); `writes` no longer counting a permission `write`; the concurrency of the alert dropped; a flag dropped from the notes of `publish`. Revert each before the next.
3. On each mutant run `task docs:check` in `tools/maps` of the copy (and `task check` from the root of the copy for a mutant of `ci.yml` or of `publish`, since actionlint and shellcheck run there). Record which check failed, with its message, or "survived".

## Rules

- No `WebFetch`. No long test: no `task test`, `task test:slice`, `task test:host`, `task test:iso`, `task iso:build`, `task bench`, no image build, no VM, no background session of `claude`. Nothing longer than a couple of minutes.
- Write nothing in `/home/andreaaazo/Dev/monad` or any of its worktrees: only under `/home/andreaaazo/.claude/jobs/4920ec33/tmp/mutation/`. No sudo, no commit outside your copy, no push.

## Return

A table: number, the mutant (file and the exact change), the command, the result (the check that failed with its message, or "survived"), and how sure (reproduced, with the command). Then, for each survivor, whether a check that runs in `task check` could see it, in one line.
```

### Reply

The critic, word for word:

```text
- What I had: the unstaged diff of `lane/ci` on top of its staged batch (`/home/andreaaazo/.claude/jobs/4920ec33/tmp/brief/change.diff`, 568 lines), the review `monados/claude_docs/reports/reviews/2026-12-16-lane-ci.md`, the "To decide" section of the durable-queue design in the `queue` worktree, and the bar the brief named. I read the bar whole: principles, checklist, the `claude_docs/README.md` sections, and the ADRs of the areas. The brief gave no verdict from the author.
- What I ran: every trial ran in a scratch copy, `/home/andreaaazo/.claude/jobs/4920ec33/tmp/critic/wt`. It is a clone at `e81ae00` with the staged diff and then the unstaged diff applied, plus the untracked review. mise trust came from `MISE_TRUSTED_CONFIG_PATHS`, so no state on the PC changed. I wrote nothing in any worktree. Every `gh api` call was a GET.
- Tools: Read, Bash, WebSearch, Yield, SubagentHandback. I did not use WebSearch or Yield.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **`coordinator.md` gets wrong what `Skill` can reach, and that is a boundary of the coordinator.** The new text says that every repo skill has `disable-model-invocation: true`, "so the tool reaches only the skills of the user and of plugins". The source says otherwise. With that field set, Claude can invoke the skill "Not on its own". It is blocked only when the user's message lacks the `/name` as a separate word. A name written after plain text "counts as your permission for that message: Claude can run the skill". So when the user writes something like "ok, poi /revisiona" to `lead`, `lead` can run `/revisiona` (or any repo skill) itself through `Skill`, in its own session, outside a lane. That goes around the routing that ADR 0103 holds by routes and hooks. The next session reads the opposite and keeps the tool as harmless. | important (a doc out of line, on a guard) | `monados/claude_docs/skills/coordinator.md`, the new `ToolSearch`/`Skill` bullet. `curl -fsSL https://code.claude.com/docs/en/skills.md`: the invocation table ("`disable-model-invocation: true` \| Yes \| Not on its own"), the line "If Claude tries when your message doesn't include `/deploy` as a separate word … Claude Code blocks the call", and the "Where you write the skill's name" table, row "After plain text". `monados/.claude/agents/lead.md:7` lists `Skill`. | verified on the source; that the allowlist hook of `lead` would let a skill run this way through is inferred, not tried | A trial in which `lead`, given "… /revisiona" after plain text, gets its `Skill` call blocked; or a source that a skill with `disable-model-invocation` can never be invoked through the `Skill` tool |
| 2 | **The new concurrency on the `alert` job cancels a waiting alert, when the repo already has a form that loses none.** `alerts.md` accepts that a third red push cancels the waiting alert ("which loses only a comment"). It quotes `concurrency.md` at `dc428f9a2c66` for this, but stops halfway through line 19. The rest of that line is "If you need runs to execute sequentially without being canceled, you can opt in to queuing". `queue: max` applies on github.com (`data/features/actions-nga.yml`: `fpt: '*'`). This repo already uses it for exactly this, in `propose` of `monados-benchmarks.yml` (`queue: max`). Its actionlint ignore exists for it (`tools/checks/config/github/actionlint.yaml:11`, ADR 0091 row "a scoped ignore per key"). So the option is missing from the comparison, the chosen form breaks the existing pattern (principle 13), and a red is dropped without a word (principle 11). | minor | `.github/workflows/ci.yml:15-17`; `monados/claude_docs/topics/ci/alerts.md`, the new concurrency bullet; `gh api …/content/actions/concepts/workflows-and-actions/concurrency.md?ref=dc428f9a2c66`, line 19. Pinned actionlint 1.7.12 rejects `queue` without the repo config (`unexpected key "queue" for "concurrency" section`) and accepts it with the config: all workflows pass, `al-ok`. | verified | A reason, written down, why the alert must not queue (for example, a GitHub source that `queue` is not valid on job-level concurrency) |
| 3 | **ADR 0107 cites a proof that does not exist.** The Risks row "The rule never fails" and the Critique both point to `claude_docs/reports/reviews/2026-12-17-implementation-lane-ci.md`. That file is in no worktree path, and `claude_docs/checks` exits 0 anyway, so no gate catches the dangling source. The claim itself holds: I reproduced it (row "Right as it is"). The ADR cannot be handed over until that report exists, with this proof in it. | minor | `ls monados/claude_docs/reports/reviews/ \| grep 12-17` prints nothing. ADR 0107, Risks and Critique. | verified | The report exists, holding the two breaches and their messages, before handover |
| 4 | **The verify flags are written twice in `publish`, with nothing tying the copies together.** The notes now repeat by hand the flags `main()` passes to `gh attestation verify`. A later change to one (a new flag, a changed `BUILT_ON` usage) leaves the user's instruction weaker again with no failure. Finding 5 of the review comes back silently. This breaks principle 9, and no test fails if either copy is reverted (checklist "Tests"). One readonly array, used by both the call and the heredoc (for example `printf '%q '`), keeps a single source. | minor | `monados/scripts/release/publish:101` against `:230-233` | verified | A test that compares the notes with the verify call, or a reason that the two must differ |
| 5 | **The widened rule hides the reason an `alert` has its own rule.** The `writes` loop runs before the alert block, and every `alert` has `issues: write`. So an alert without `modules: false` now fails with the key message ("writes or holds a key … beside it"), not the I8 message ("so it does not fail where the red it reports failed"). The I8 check on `every` can no longer fire for any alert that holds `issues: write`, which today is all of them. The developer gets the wrong reason. | minor | Scratch copy: set the first `modules: false` of `ci.yml` to `true`, run `task docs:check` in `tools/maps`. Output: `assertion failed: the job alert of ci.yml writes or holds a key, and the step Set up the pinned tools of the root installs the tools of every module beside it…`. Template `tools/maps/templates/workflows.tmpl:76-86` against `:100-110`. | reproduced | A template that skips `alert` in the `writes` loop, or a message that names both reasons |
| 6 | **The record of the user's three answers drops the conditions of the questions.** Design "To decide" 1 asks for an append "through four commands that its allowlist pins whole". That is a narrow exception to the user's "edits nothing" (ADR 0103 Q5). Question 2 says "only when the checks let the turn end". Question 3 says the hook "blocks once". `skills.md` keeps none of the three: "the coordinator appends to the root `.claude/queue`; one script … writes the end record; a fourth hook … that guards the watch". `skills.md` is at exactly 300 lines, its limit, and the coordinator paragraph was compressed in the same diff, so the answers seem cut to fit. A session that implements from this open point reads a wider exception than the one the user approved. | minor | `monados/claude_docs/skills.md`, new sub-bullet under "Open points"; `/home/andreaaazo/Dev/monad/.claude/worktrees/queue/monados/claude_docs/reports/designs/2026-12-16-durable-queue.md:619-637`; `wc -l claude_docs/skills.md` gives 300. The date "(the user decided, 2026-12-16)" on the parent line is not verified for these three answers. | verified on the text; the misreading is inferred | The implementation reads the design itself, which the bullet names; or the bullet restates the bounds |
| 7 | **The benchmark open point names a signal no one watches, and leaves out a fix that fails loud without losing the entry.** The signal is "a pull request of `monad-bench` whose diff removes a line". Those pull requests merge by themselves with no review, so nobody looks at that diff. The doc should say so. The comparison covers only a check in Propose, which is `continue-on-error`. It misses a check in CI on the pull request: a history that is not an extension of the base's. CI is the gate `auto-merge` waits on, and it is not `continue-on-error`. The pull request would stay open and red, the `alert` of `ci.yml` fires for a bot's pull request, and the entry is kept for a person to rebase. | minor | `monados/claude_docs/code/benchmarks.md`, the new open point; `.github/workflows/monados-benchmarks.yml` (`continue-on-error: true` on `propose`; `scripts/ci/auto-merge` waits for CI); `ci.yml` alert `if:` allows `pull_request.user.type == 'Bot'` | inferred | A reason that CI on the pull request cannot see the base history (for example, the checkout depth, written down with its cost) |

- Runner-up:
  - For the rule (D): keying it on `environment` or `id-token: write`, not the whole `writes` template, is the strongest alternative. It covers the job ISO just the same, keeps the I8 rule and its message for the alerts (finding 5), and does not make every `issues: write` job count as a key job. D still wins on fail-loud breadth: it uses one template for both `cache-mode` and `modules`, and catches a future job with a secret or any write permission.
  - For the alert, `queue: max` would lose no comment and follow the existing `propose` pattern (finding 2).
  - Option E (signing in another job) is weighed fairly: code in the job ISO still decides the digest.
- Right as it is:
  - Job ISO: `modules: false` is set. Its scripts resolve only `nix` (`scripts/test/iso:129`, `scripts/iso/build:113`) and `git` (`scripts/release/build:120`). `monados/Taskfile.yml` has no `sh:` variables. `monados/mise.toml` pins only `go`. So the fix is plausibly enough; only CI proves it.
  - The widened rule fails on the job ISO without the line ("the job iso of monados.yml writes or holds a key …"), reproduced in scratch, and passes with it. No other job that uses the setup is newly caught.
  - Root `task check` in scratch: exit 0, "all checks passed!". `tools/maps` `docs:check`: exit 0. Pinned actionlint, with the repo config, and shellcheck on `publish`: clean. `claude_docs/checks`: exit 0.
  - The release notes now pass the same `--source-ref ${BUILT_ON} --source-digest ${commit} --deny-self-hosted-runners` as `main()`, and `${commit}` is the published commit.
  - `alerts.md` on `pull_request` is now right. Its quote "in the context of the merge commit" is real (`events-that-trigger-workflows.md` at `dc428f9a2c66:734`), although it sits in the `pull_request_target` section, as the doc says. The checkout of `main` keeps the setup action and `scripts/ci/alert` of the pull request out of the job.
  - The alert's group (workflow and ref) matches the key the script uses to find its issue (workflow and place), so the race it targets is closed.
  - `coordinator.md`, 19:10:52 / 19:10:54: verified with `jq` on the transcript `0382f7dd…` (`end_turn` at `18:10:52.547Z`, `turn_duration` at `18:10:54.847Z`, CET).
  - `ToolSearch` "searches for and loads deferred tools": verified in `tools-reference.md`, line 77.
  - `CONTRIBUTING.md` and `topics/release.md` on the Monday run now match `scripts/release/choose` and the Consequences of ADR 0071.
  - `code/benchmarks.md` now describes what `measure`, `propose` and `scripts/bench/audio` actually do (copy the history, append, write it back whole, unpack over the latest `main`).
  - ADR 0107 is rewritten in place as a lane draft, as `claude_docs/README.md` "The register" allows. Its options matrix has the status quo and four options, each rejected one with its driver and the condition under which it would win.
  - No stale wording of the old "environment only" rule is left in `topics/ci.md`, `release.md`, the ADR 0101 I5 row or the register.
```

The mutation trial, word for word:

```text
## Mutation trial: what I found

I ran 7 mutants and 2 combinations. Only 2 mutants were caught (M1 and M3), both by `docs:check`. The rest survived, because no check in `task check` asserts on what they changed.

**Setup.** I made a scratch copy at `/home/andreaaazo/.claude/jobs/4920ec33/tmp/mutation/copy`: the worktree's files as they stand (the staged batch and the unstaged change), committed with `git init`. Every command ran with `MISE_TRUSTED_CONFIG_PATHS=<copy>`. I wrote nothing outside `/home/andreaaazo/.claude/jobs/4920ec33/tmp/mutation/`.

**Baseline, unmutated:**
- `task docs:check` in `tools/maps`: exit 0.
- `task check` from the root of the copy: exit 0 in 47 s, "all checks passed!".

**How I ran each mutant.** I made one edit at a time with `/usr/bin/python3 -I` (an exact, unique replacement) and ran `/home/andreaaazo/.claude/jobs/4920ec33/tmp/mutation/run.sh N full`. The script runs `task docs:check` in `tools/maps`, plus `task check` from the root when `full` is 1, then reverts with `git checkout -- .`. Logs are in `/home/andreaaazo/.claude/jobs/4920ec33/tmp/mutation/m<N>-*.log`. Every result was reproduced once with that command. The copy is clean at the end.

| # | Mutant (file: exact change) | Command | Result |
|---|---|---|---|
| 1 | `.github/workflows/monados.yml`: the line `modules: false` of the ISO setup step dropped | `task docs:check` | **Caught**, exit 65. `assertion failed: the job iso of monados.yml writes or holds a key, and the step Set up the pinned tools of the root and nix installs the tools of every module beside it: set modules: false on each step that uses the setup, so only the tools of the root run in the job` |
| 2 | `tools/maps/templates/workflows.tmpl`: the rule narrowed back to jobs with an environment, `(ne (tmpl.Exec "setup" .) "every")` → `(or (not (has $job "environment")) (ne (tmpl.Exec "setup" .) "every"))` | `task docs:check` | **Survived**, exit 0 |
| 2b | M2 and M1 together | `task docs:check` | **Survived**, exit 0. The narrowed rule no longer catches the ISO without `modules: false`. |
| 3 | `workflows.tmpl`: the assertion inverted, `"every"` → `"root"` | `task docs:check` | **Caught**, exit 65. `assertion failed: the job alert of ci.yml writes or holds a key, and the step Set up the pinned tools of the root installs the tools of every module beside it: ...` |
| 4 | `workflows.tmpl`: `writes` no longer counts a permission `write`, `{{ if eq . "write" }}{{ $writes = true }}{{ end }}` → `{{ if eq . "write" }}{{ end }}` | `task docs:check` | **Survived**, exit 0 |
| 4b | M4 and M1 together | `task docs:check` | **Survived**, exit 0. The ISO job is marked only through its `write` permissions, so it escapes the rule. |
| 5 | `.github/workflows/ci.yml`: the 3-line job-level `concurrency:` block of `alert` deleted | `task docs:check`, then `task check` | **Survived**, both exit 0 |
| 6 | `monados/scripts/release/publish`: ` --deny-self-hosted-runners` dropped from the `gh attestation verify` line of the notes | `task docs:check`, then `task check` | **Survived**, both exit 0 |
| 7 | `publish`: `"${commit}"` dropped from the call `notes "${tag}" "${repository}" "${mebibytes}" "${commit}"`, so `${4}` is unbound | `task docs:check`, then `task check` | **Survived**, both exit 0 |

## Could a check in `task check` see each survivor?

- **M2 and M4, the template narrowed or weakened:** not as things stand. The workflows obey the rule, so a weaker rule still passes on them, and nothing feeds `docs:check` a workflow that breaks it. 2b and 4b show this concretely. Seeing them would take a fixture inside `docs:check` that must fail: a job with only `permissions: write` (or only a secret) whose setup step lacks `modules: false`.
- **M5, the alert concurrency dropped:** no. `workflows.tmpl` requires a `concurrency` only at the top of a workflow, and neither actionlint nor zizmor asks for one on a job. A one-line `test.Assert` on `$workflow.jobs.alert` in the template would see it.
- **M6, a flag dropped from the notes:** no. The flags sit inside a heredoc of text, so shellcheck cannot see them, and no unit test renders `notes()`. Only a test that runs `notes()` and compares its `gh attestation verify` line with the flags at lines 231-233 of `publish` would catch it.
- **M7, the commit not passed to `notes()`:** no. shellcheck does not flag a positional parameter left out by a caller. Under `set -o nounset` the script would fail only at release time, on the machine, so this too needs a test that runs `notes()`.
```

### Verdicts

| # | Verdict | Evidence |
| --- | --- | --- |
| 1 | Accepted | `skills.md` of `code.claude.com/docs/en/`, read with `curl` on 2026-12-17: line 611, "`disable-model-invocation: true` \| Yes \| Not on its own"; line 604, the call blocked only when the message lacks the name; line 625, a name after plain text "counts as your permission for that message". Fix: `claude_docs/skills/coordinator.md` says what `Skill` reaches, and the open point names the risk and the trial that removal waits for |
| 2 | Accepted | `actions-group-concurrency.md` of `github/docs` at `dc428f9a2c66`, lines 15 to 20 (`queue: max`, up to 100 pending); `queue: max` in `propose` of `monados-benchmarks.yml`, and its ignore in `tools/checks/config/github/actionlint.yaml`. Fix: `queue: max` on the `alert` of `ci.yml`, the ignore for `ci.yml`, the rule asserts it (red with `queue` dropped, in `scratch2`), `claude_docs/topics/ci/alerts.md` rewritten; root `task check` exit 0 |
| 3 | Accepted | the report did not exist when the critic ran. Fix: this report, which holds both breaches and their messages (point 1) |
| 4 | Accepted | `scripts/release/publish`, the two copies read. Fix: one array, `attestation_flags`, read by the call and by `notes` through `printf ' %q'`; `bash -n`, the render with sample values, and root `task check` exit 0 |
| 5 | Accepted | reproduced in `scratch` before the fix (point 1). Fix: the rule skips the jobs `alert`; in `scratch2` the alert of `ci.yml` with `modules: true` fails with the message of I8, and the job ISO without the line still fails with the message of the key |
| 6 | Accepted | the design, lines 619 to 637 of its "To decide", against the bullet. Fix: the bullet keeps the bound of each answer; `claude_docs/skills.md` stays at 300 lines by two shorter open points, and `claude_docs/checks` exits 0 |
| 7 | Accepted | the auto-merge waits for the required checks, and `propose` is `continue-on-error` (`.github/workflows/monados-benchmarks.yml`). Fix: the open point says that nobody reads that diff, and names the check in CI on the pull request beside the one in Propose, for the design to weigh |

### Rebuttal

None: no finding was rejected.

## Sources

- The pinned nixpkgs of `monados/flake.lock` and its `gh`, 2.106.1:
  `gh attestation verify --help`, run on 2026-12-17.
- `github/docs` at `dc428f9a2c666be6295a23ea3e1dc63a5e5634ca`, read with `gh api` on
  2026-12-17: `content/actions/reference/workflows-and-actions/events-that-trigger-workflows.md`
  (the table of `pull_request`, line 734); `content/actions/concepts/workflows-and-actions/concurrency.md`,
  line 19; `data/reusables/actions/actions-group-concurrency.md`, lines 3 to 20.
- `code.claude.com/docs/en/`, read raw with `curl` on 2026-12-17: `skills.md` (lines 581
  to 626), `tools-reference.md` (`ToolSearch`, `Skill`), `sub-agents.md` (`initialPrompt`,
  the field `skills`), `mcp.md` ("Scale with MCP tool search"); Claude Code 2.1.350 on the
  PC (`claude --version`).
- The transcript of the session `0382f7dd`, read with `jq` on 2026-12-17.
- The worktree itself: `.github/workflows/`, `.github/actions/setup/action.yml`,
  `tools/maps/templates/workflows.tmpl`, `scripts/test/iso`, `scripts/iso/build`,
  `scripts/release/build`, `scripts/release/publish`, `scripts/release/choose`,
  `scripts/bench/audio`, `benchmarks/history.py`, ADRs 0071, 0073, 0094, 0101, 0103 and
  0107.
- The design of the queue, read in the worktree of the lane `queue`, not written.
