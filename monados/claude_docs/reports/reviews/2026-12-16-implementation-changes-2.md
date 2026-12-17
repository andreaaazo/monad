<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of changes, 2026-12-16

Written on `HEAD` `e81ae006236b85866d7be0521a4bfe57c9af0b15` of the lane `lane/ci`, local
and not pushed, on top of the uncommitted work of the same lane, which is kept and built
on. Every change is left uncommitted. Started by `/lead-coordina`. GitHub was read with
`gh`, GET only, on 2026-12-16; nothing was written there.

It implements the findings 1 to 4 of the review
`claude_docs/reports/reviews/2026-12-16-changes-2.md` (verdict ready, level full, all
minor, no "To decide"), each as the review fixes it, with the constraint of the
coordinator on finding 3: lines 67 and 68 of `monados/CLAUDE.md` rewritten in place,
still two lines, so the file keeps its 200 lines and no other line changes (the lane
`lane/skills` changes others). The decisions of the user of 2026-12-16 hold: one pull
request; the ruleset on the tags `monados-*` first, by the owner (ADR 0104). Left to the
owner, as agreed: the permission Attestations read of `monad-release`, the tag ruleset and
then `task settings`, the probe of proposal 2 of ADR 0102 before Sunday 2026-12-20 at
20:17.

The level is full, by "The level of a run" of `claude_docs/critique.md`: the run changes
the job Propose, which holds the key of `monad-bench`, and the rules that guard it and the
alerts. Every point is a two-way door: each is undone by a revert of its files, and none
changes what a machine runs. Two subagents ran: the critic, and a mutation trial.

## Sources read again

| Fact | Source | Result |
| --- | --- | --- |
| `contains` on an array, in place of an `\|\|` of values | `github/docs`, `content/actions/reference/workflows-and-actions/expressions.md` at `c5b9dcb2f554`, lines 99-117 | "If `search` is an array, this function returns `true` if the `item` is an element in the array"; the example `contains(fromJSON('["push", "pull_request"]'), github.event_name)` "Instead of writing `github.event_name == "push" \|\| github.event_name == "pull_request"`"; not case sensitive, as every comparison of strings (lines 68, 84) |
| The precedence of the operators | `actions/runner` at `55f52e57985a` (`main` on 2026-12-16), `src/Sdk/DTExpressions2/Expressions2/Tokens/Token.cs`, `Precedence` | `!` 16, `<` `<=` `>` `>=` 11, `==` `!=` 10, `&&` 6, `\|\|` 5; the docs list the operators in that order, without the word precedence; actionlint 1.7.12 (`expr_parser.go`) parses `\|\|`, then `&&`, then the comparisons, the same |
| The names of contexts in any case | the same commit, `ExpressionParser.cs:133` and `:427`; actionlint 1.7.12, `expr_parser.go:116-117` | `ExtensionNamedValues.TryGetValue(name, …)` on a `Dictionary` with `StringComparer.OrdinalIgnoreCase`; actionlint: "Variable name access is case insensitive. github.event and GITHUB.event are the same." |
| `continue-on-error` on a job | `workflow-syntax.md` of `github/docs` at `c5b9dcb2f554`, line 1368 | "Prevents a workflow run from failing when a job fails"; nothing on what the caller of a reusable workflow reports |
| No Propose has failed on GitHub | `gh api repos/andreaaazo/monad/actions/workflows/monados.yml/runs`, then `…/runs/ID/jobs` | three runs of monadOS, 49238761599, 49484759124, 49719547774 (14 to 16 December 2026), all `success`, five Propose each, all `success` |
| `path.Clean` and `filepath.Clean` | gomplate at `v5.3.1`, `docs/content/functions/path.md` and `filepath.md` | both wrap Go's `Clean`; `path` is "useful for manipulating slash-based (`/`) paths, such as in URLs", `filepath` "for local filesystem paths" |
| `strings.Split`, `strings.ToLower`, `tmpl.Exec`, `test.Assert` | gomplate at `v5.3.1`, `docs/content/functions/strings.md`, `tmpl.md`, `test.md` | `strings.Split separator input`; `tmpl.Exec name [context]` returns the result as a string |

No action and no tool changed pin.

## The points

### 1. The rule on the job Propose, and the `if` of the step that merges

- Done as the review fixes it, then tighter after the critic (its finding 1) and the
  mutation trial (M1 to M5, below). In `tools/maps/templates/workflows.tmpl`:
  - the job `propose` of `monados-benchmarks.yml` fails when its `if` holds `needs`, read
    in lower case, since GitHub reads the names of contexts in any case (M3);
  - each of its steps fails unless its `if`, its `${{ }}` trimmed, is
    `needs.measure.outputs.entry == 'true'` alone or followed by ` &&`, and holds no `||`.
    The review asked a prefix and no `||`; a comparison after the prefix rebinds the test
    (`… == 'true' == false` inverts it, `… == 'true' < 1` compares it with `false`),
    while `&&` binds less than every comparison, so what follows it only narrows the test
    (M1, M2, critic's 1). The test is one template, `guarded`, which the rule of the
    setup action now uses too (below).
- `.github/workflows/monados-benchmarks.yml`: the `if` of "Merge it once CI passes, and
  wait until it is merged" names its two operations with
  `contains(fromJSON('["created", "updated"]'), steps.proposal.outputs.pull-request-operation)`,
  as the review wrote it. It is the same condition: `contains` ignores case, and so did
  the two `==` it replaces.
- The rule of the setup action now uses `guarded` too, with `inputs.modules == 'true'`.
  Not in the review's fix, done for its reason: finding 1 was that the two new rules of one
  file differ (principle 13), and its fix was "the same test as the setup action". Tightening
  only the rule of Propose would have made them differ again, and the setup action had the
  same hole: `${{ inputs.modules == 'true' == false }}` on `task bootstrap` passed, and would
  install the tools of every module only in the alerts, against I8.
- Docs: `claude_docs/code/benchmarks.md` (what the rule asks, and why the step that merges
  uses `contains`); `claude_docs/topics/ci.md`, "Built to last" (the list of the rules, and
  a new item on the test `guarded`, its precedence and its case, with their sources).
- Files: the template, the workflow, the two docs. Door: two-way.

### 2. The alert by its cleaned path, and ADR 0101 on I8

- Done. The rule of the alert counts a step as the setup when its `uses`, its `@ref`
  dropped and cleaned as a path, is `.github/actions/setup` or ends in
  `/.github/actions/setup`. The review asked `filepath.Clean`; `path.Clean` is used, the
  same function of Go on Linux, since `uses` is a path with `/` whatever the system, which
  the doc of gomplate gives to `path`, and the template already reads `uses` with
  `path.Base`. The end of the path came from the mutation trial (M4): the same action named
  as `andreaaazo/monad/.github/actions/setup@SHA`, with no input, passed and would install
  the tools of every module in the alert. A remote action of another repository whose path
  ends so is counted too: the rule then asks `modules: false` of it, on the safe side.
- ADR 0101: the row I8 says the setup action honours `modules: false` "on each step that
  runs `task` in the forms `claude_docs/topics/ci.md` lists"; the "Confirmation" says the
  rule of I8 reads those forms, since gomplate has no parser of the shell, and that
  `exec task`, `mise run` or a script that runs the task pass it, each reproduced (table
  below). The ADR is new in this lane, not on `main`, so its text is corrected in place.
- Files: the template, ADR 0101, `claude_docs/topics/ci.md`. Door: two-way.

### 3. The line of `monados/CLAUDE.md`

- Done as the review wrote it: lines 67 and 68, 81 and 71 characters, "From the root,
  `task verify` runs what CI runs on a pull request but the title,
  `PR_TITLE='<title>' task lint:title`, and is short enough for the PC." The list of the
  four tasks stays in the `desc` of `verify` in the root `Taskfile.yml` and in the row
  `verify` of `claude_docs/code/scripts.md`.
- Proof: `wc -l` gives 200; `diff` against `HEAD` and against the lane before this change
  shows only `67,68c67,68`. Door: two-way. No test: words.

### 4. That a Propose that fails leaves monadOS green

- Done: the open point of `claude_docs/code/benchmarks.md` "Not yet seen on GitHub
  either: a job Propose the result that fails, with the caller Benchmark and `monadOS
  Gate` green", with what GitHub documents, the three runs, and its signal; the claim of
  the doc points to it ("see "Open points"").
- After the critic (its finding 2): the row of Propose in "When a Check Fails" of the root
  `CONTRIBUTING.md`, which the review named in its "Where", says "with
  `continue-on-error`, it should leave monadOS green, which no run has shown yet" instead
  of "it never makes monadOS red". The table is written by hand; the rule of the rows reads
  only its first cell.
- Files: `claude_docs/code/benchmarks.md`, `CONTRIBUTING.md`. Door: two-way. No test:
  words; only a failed Propose on GitHub shows it.

### The proof of the rules

`tools/maps/scripts/docs --check` from the root of a scratch clone
(`/home/andreaaazo/.claude/jobs/787f4bc8/tmp/repo`, branch `scratch`: `e81ae00`, the lane
as `f557313`, the change as the critic saw it `fe783e3`, the final one `5023af3`), each
breach applied by `breach.py` beside it and undone with `git checkout`. The exit code on
the lane before this change, on `fe783e3`, and on the final state; 65 comes with the
message of the rule. On each of the three the tree passes, exit 0.

| Breach | Lane | `fe783e3` | Final |
| --- | --- | --- | --- |
| token step `if: needs.measure.outputs.entry == 'true' \|\| always()` | 0 | 65 | 65 |
| token step `if: "!(needs.measure.outputs.entry == 'true')"` | 0 | 65 | 65 |
| token step `if: always() \|\| needs.measure.outputs.entry == 'true'` | 0 | 65 | 65 |
| token step `if: ${{ needs.measure.outputs.entry == 'true' \|\| always() }}` | 0 | 65 | 65 |
| token step `if: needs.measure.outputs.entry == 'true' && success() \|\| always()` | 0 | 65 | 65 |
| token step `if: needs.measure.outputs.entry == 'true' == false` (M1) | 0 | 0 | 65 |
| token step `if: needs.measure.outputs.entry == 'true' < 1` | 0 | 0 | 65 |
| token step `if: needs.measure.outputs.entry == 'true'.x` | 0 | 0 | 65 |
| token step `if: ${{ needs.measure.outputs.entry == 'true' }} && ${{ true }}` (M5) | 0 | 0 | 65 |
| merge step `if: … == 'created' \|\| always()` | 0 | 65 | 65 |
| merge step back to `… && (… == 'created' \|\| … == 'updated')`, the revert of the workflow | 0 | 65 | 65 |
| merge step `… == 'true' == contains(…)` (M2) | 0 | 0 | 65 |
| checkout step with no `if` | 65 | 65 | 65 |
| job `if: … && needs['measure'].outputs['entry'] == 'true'` | 0 | 65 | 65 |
| job `if: … && needs.measure.outputs.entry == 'true'` | 65 | 65 | 65 |
| job `if: … && NEEDS.measure.outputs.entry == 'true'` (M3) | 0 | 0 | 65 |
| setup action `if: ${{ inputs.modules == 'true' == false }}` on `task bootstrap` | 0 | 0 | 65 |
| setup action, a step `run: task monados:bootstrap` with no `if` | 65 | 65 | 65 |
| setup action, `run: exec task monados:bootstrap` with no `if` | 0 | 0 | 0 |
| setup action, `run: mise run monados:bootstrap` with no `if` | 0 | 0 | 0 |
| setup action, `run: scripts/ci/install-modules` with no `if` | 0 | 0 | 0 |
| alert of `renovate.yml`, a second `uses: ./.github/actions//setup` | 0 | 65 | 65 |
| the same, `./.github/actions/setup/.` | 0 | 65 | 65 |
| the same, `./.github/actions/setup/` | 65 | 65 | 65 |
| the same, `andreaaazo/monad/.github/actions/setup@e81ae00…` with `nix: false` (M4) | 0 | 0 | 65 |
| the same, `andreaaazo/monad/.github/actions/setup` | 0 | 0 | 65 |
| control: alert, `./.github/actions//setup` with `modules: false` | 0 | 0 | 0 |
| control: alert, `andreaaazo/monad/.github/actions/setup@…` with `modules: false` | 0 | 0 | 0 |
| control: token step `if: needs.measure.outputs.entry == 'true' && always()` | 0 | 0 | 0 |
| control: token step `if: needs.measure.outputs.entry == 'true'&&!cancelled()` | 0 | 0 | 65 |

The three forms of the setup action that pass are what ADR 0101 now says. The last
control is a right condition that fails: the test is of text, so another spelling of it
fails, on the safe side, with a message that says what to write.

## Mutation trial

A general-purpose subagent at effort `medium`, in its own clone of `fe783e3`
(`/home/andreaaazo/.claude/jobs/787f4bc8/tmp/mutants/`), made seven mutants and ran
`tools/maps/scripts/docs --check` on each, and actionlint and zizmor on each survivor:

| # | Mutant | Result | Rerun and verdict |
| --- | --- | --- | --- |
| M0 | the `if` of "Check out the latest main" dropped | killed, 65 | the rule of point 1 |
| M1 | the token step `if: needs.measure.outputs.entry == 'true' == false` | survived; actionlint and zizmor silent | accepted: rerun, 0 on `fe783e3`; 65 with `guarded` |
| M2 | the merge step `… == 'true' == contains(…)` | survived; lint silent | accepted: rerun, 0; 65 with `guarded` |
| M3 | the job `if: … && NEEDS.measure.outputs.entry == 'true'` | survived; lint silent | accepted: rerun, 0; 65 with the `if` of the job in lower case |
| M4 | a second step `uses: andreaaazo/monad/.github/actions/setup@SHA`, with `nix: false`, in an alert | survived; lint silent | accepted: rerun on `renovate.yml` with `e81ae00…`, 0; 65 with the end of the path |
| M5 | the token step `if: ${{ … == 'true' }} && ${{ true }}` | survived the rule; actionlint (`if-cond`) and zizmor (`unsound-condition`) fail it, so `task check` too | accepted: 65 with `guarded` as well, since after the test comes ` }}` |
| M6 | the trim of `${{` dropped from the rule | killed, 65 | the merge step has `${{ }}` |

The trial made no mutant that relaxes a rule: one would survive by construction, since
no test of the rules exists; that is now an open point of `claude_docs/topics/ci.md`.

## The surface on each host

No file of `modules/`, `core/`, `roles/`, `hosts/` or `installer/` changes: no derivation
of a host or of the ISO changes, and no host gains or loses a port, a privilege or a
package; `surface.nix` was not run. On the runner, nothing new runs: the `if` of the step
that merges is the same condition written another way, and the rules change no workflow.

## Rollout

- No machine changes, so no `switch` or `boot`. The change reaches `main` with the pull
  request of the lane, then CI, monadOS and monadOS Release.
- After the merge, on the first run of monadOS where a benchmark adds an entry: its pull
  request `docs(monados): update the <name> benchmark`, opened by `monad-bench`, merges by
  itself, and the step "Merge it once CI passes, and wait until it is merged" ran. The
  signal to go back: that step skipped while the step before it opened or updated the
  pull request, which then stays open; a revert of the workflow brings back the two `==`.
- The rest of what only CI shows is in the open points of `claude_docs/code/benchmarks.md`:
  a Propose with every step skipped, and a Propose that fails, each with
  `monadOS Gate` green.

## What `task check` and `task test:unit` said

- `task check` from the root of the worktree, on the final state: "all checks passed!",
  exit 0, nothing written (`git status --short`, 45 lines before and after). The same on
  `fe783e3`.
- `task test:unit` from `monados/`, on the final state: "95/95 successful", exit 0. No
  test of `test:unit` covers this change.
- `claude_docs/checks`: no output, exit 0, at the start and at the end.

## Verified, and not verified

- Verified: each breach of the table, rerun on the final template; the sources of
  "Sources read again"; `monados/CLAUDE.md` has 200 lines, with only lines 67 and 68
  changed.
- Not verified: whether GitHub accepts `./.github/actions//setup` or `NEEDS` on a runner
  (the rules refuse both either way); what GitHub reports for a Propose that fails, or with
  every step skipped, inside the reusable workflow (the open points of
  `claude_docs/code/benchmarks.md`).
- The critic saw `fe783e3`, before the test `guarded`, the lower case and the end of the
  path, which came from its finding 1 and from the trial; it did not see them.

## How to undo it

Each point is undone by reverting its files, listed in each point; this run touched
`tools/maps/templates/workflows.tmpl`, `.github/workflows/monados-benchmarks.yml`, the root
`CONTRIBUTING.md`, `monados/CLAUDE.md`, `claude_docs/code/benchmarks.md`,
`claude_docs/topics/ci.md` and ADR 0101, on top of the lane's own changes to the same
files, so a revert takes back the hunks of this report only. Nothing was written on GitHub.

## Left to decide or to do

- Nothing to decide.
- For the owner, as agreed: the permission Attestations read of `monad-release`; the
  ruleset on the tags `monados-*`, then `task settings` from the lane; the probe of
  proposal 2 of ADR 0102 before Sunday 2026-12-20 at 20:17.
- Next: at the full level the skill names `/revisiona` of the code before `/consegna`;
  the review advised `/consegna` after this run with no further review. Against that: the
  test `guarded`, the lower case and the end of the path came after the critic, and only
  the breaches above prove them.
- Found and not touched: the rules of `tools/maps` have no test of their own (the open
  point of `claude_docs/topics/ci.md`).

## Independent critique

- Level: full, because the run changes a job of CI that holds a key (Propose, with
  `monad-bench`) and the rules that guard it and the alerts (`claude_docs/critique.md`,
  "The level of a run").
- Critic: `.claude/agents/critic.md`.
- Count: 2 findings: 2 accepted, 0 rejected, 0 to decide; 0 withdrawn; 0 settled later by
  the user for the critic. Cost: 72,563 tokens, 4 minutes, as the completion of the
  subagent reports them.
- Trials, when they ran: the mutation trial, 7 mutants, 2 killed, 5 survived: M1 to M4
  became the test `guarded`, the lower case and the end of the path; M5 was already caught
  by actionlint and zizmor, and is now caught by the rule too. Cost: 71,979 tokens, 3
  minutes.
- The critic's finding 1 and the trial's M1 and M2 are one fault, found apart.

### Brief

```markdown
Find what is wrong. Each finding with evidence anyone can rerun.

## The work

A change of the lane `lane/ci` of the monad monorepo (worktree `/home/andreaaazo/Dev/monad/.claude/worktrees/ci`; monados is its `monados/`), made on top of the uncommitted work of that lane. A scratch clone holds it as commits on the branch `scratch`: `/home/andreaaazo/.claude/jobs/787f4bc8/tmp/repo`.

- `e81ae00`: the `HEAD` of the lane.
- `f557313`: the uncommitted work of the lane as it stood before this change (the base of this change, not under review).
- `fe783e3` (the tip of `scratch`): this change on top of it, the work under review.

Read it so: `git -C REPO diff f557313 fe783e3` (6 files, 37 lines added: `tools/maps/templates/workflows.tmpl`, `.github/workflows/monados-benchmarks.yml`, `monados/CLAUDE.md`, `monados/claude_docs/code/benchmarks.md`, `monados/claude_docs/topics/ci.md`, `monados/claude_docs/decisions/0101-ci-target-architecture-rows-and-thin-yaml.md`); `git -C REPO show fe783e3:PATH` for a whole file. Attack the diff, and what of the lane it touches.

What was agreed: the findings 1 to 4 of the review `monados/claude_docs/reports/reviews/2026-12-16-changes-2.md`, each as the review fixes it: read its section "Findings", from `## Findings` to `## Doors` (`git -C REPO show fe783e3:monados/claude_docs/reports/reviews/2026-12-16-changes-2.md`), as the request. Two constraints of the coordinator on top: finding 3 rewrites lines 67 and 68 of `monados/CLAUDE.md` in place, still two lines, so the file stays at 200 lines, and touches no other line of it (another lane changes others); every change stays on top of the lane's work. Check that each finding is done as asked, no less and no more, then attack the change itself. Do not read the other files of `monados/claude_docs/reports/`: they are records of the authors.

Decisions of the user of 2026-12-16, which are not defects: one single pull request for `e81ae00` and the lane; the ruleset on the tags `monados-*` first, by the owner (ADR 0104). Left to the owner and known: the permission Attestations read of the App `monad-release`, the tag ruleset and then `task settings`, the probe of proposal 2 of ADR 0102 before Sunday 2026-12-20 at 20:17. Another lane changes `monados/CLAUDE.md`, `monados/claude_docs/README.md`, `monados/claude_docs/checks` and the register; a merge conflict to come with it is not a finding.

For the fidelity of its docs: before the code of each path, read the doc of that path (the rules of `tools/maps` in `monados/claude_docs/topics/ci.md`, "Built to last"; the job Propose in `monados/claude_docs/code/benchmarks.md`; the invariants in ADR 0101), write what the doc says the change does, then find where the code does otherwise. A doc or an ADR that misleads the next session is a finding, since that session trusts the doc and does not read the code again.

## The bar

Judge by, one by one, each read whole:

- `/home/andreaaazo/Dev/monad/.claude/worktrees/ci/monados/claude_docs/principles.md`.
- `/home/andreaaazo/Dev/monad/.claude/worktrees/ci/monados/.claude/skills/revisiona/checklist.md`: its "Scale of gravity", "Reversibility and blast radius", "Security" and "Tests" (no NixOS module, host, boot or disk code changes here: read them for the pipeline).
- The design characteristics of `/home/andreaaazo/Dev/monad/.claude/worktrees/ci/monados/README.md`.
- `/home/andreaaazo/Dev/monad/.claude/worktrees/ci/monados/claude_docs/README.md`: "Limits", "Writing", "When to write what", and "An argued choice" for the ADRs.
- The ADRs in force of the areas touched: `monados/claude_docs/checks --decisions ci claude_docs monados`, run in the `monados/` of your clone; ADR 0101 above all, and 0070, 0094.
- How sources are read: `/home/andreaaazo/Dev/monad/.claude/worktrees/ci/monados/claude_docs/sources.md` (GitHub through `gh api` GETs only; gomplate at the version `tools/maps/mise.toml` pins, actions at the commit the workflows pin).

## Rules you keep by words

- No `WebFetch`. Read GitHub with `gh api` GET calls only: never `--method` other than GET, and `-f` or `-F` only with `--method GET`.
- No long test: no `task test`, `test:slice`, `test:host`, `test:iso`, `iso:build`, `bench`, nothing that builds an image or starts a VM. `task check` and `task test:unit` in your own scratch clone are allowed if you need them, nothing longer.
- Write nothing in `/home/andreaaazo/Dev/monad` or its worktrees, nor in `/home/andreaaazo/.claude/jobs/787f4bc8/tmp/repo`: no file, no git command that writes. Your own scratch clone goes in `/home/andreaaazo/.claude/jobs/787f4bc8/tmp/critic/` (`git clone --quiet /home/andreaaazo/.claude/jobs/787f4bc8/tmp/repo DIR && git -C DIR checkout --quiet scratch`). In it, `MISE_TRUSTED_CONFIG_PATHS` set to the clone lets mise run; the rules of `tools/maps` run with `tools/maps/scripts/docs --check` from the root of the clone (exit 65 and the message of the rule on a breach).
- Never run sudo. Do not delete Docker volumes or touch the git stash.

Return each finding as a row of the table of your definition: number, `file:line`, what breaks and where, gravity by the "Scale of gravity" (blocking, important, minor), how sure (verified, reproduced, inferred), and the evidence as a command and its output or a source and its line. Then the runner-up and what you found right, in one line each. Open your reply with the list of tools you have.
```

### Reply

- What I was given: the diff `f557313..fe783e3` in the scratch clone `/home/andreaaazo/.claude/jobs/787f4bc8/tmp/repo` (6 files), the request (findings 1 to 4 of `monados/claude_docs/reports/reviews/2026-12-16-changes-2.md`, from "Findings" to "Doors"), the coordinator's constraints, and the bar. What I was not given: the author's verdict or how sure the author is. The brief held neither, so there was nothing to ignore. I did not read the other reports.
- Tools: Read, Bash, WebSearch, Yield, SubagentHandback. I did not use WebSearch. I read GitHub only with `gh api` GETs. I wrote only in `/home/andreaaazo/.claude/jobs/787f4bc8/tmp/critic/`, in the clones `c1`, `m-*`, `base` and `fix`, plus the script `bin/tighten.py`.

**Verdict:** all four findings are done as asked. I found no blocking or important defect. Below are two minor gaps the agreed fixes leave open.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **The new step rule of Propose still lets a step run with no entry.** The rule only checks that each step's `if` *starts with* the entry test and holds no `\|\|`. A comparison after the test inverts it: `needs.measure.outputs.entry == 'true' != true` (or `== false`) is read as `(entry == 'true') != true`. With no entry, that is true, so the token step runs and reads the key of `monad-bench`, which the rule's message says it prevents. `claude_docs/code/benchmarks.md:104-106` says the rule fails when the `if` "does not start with the test of the entry or holds a `\|\|`, which could read the key with no entry". That reads as if those were the only ways, so the next session trusts a guard that has a hole. The setup rule (`inputs.modules == 'true'` prefix) has the same hole, but it predates this diff. No file breaks the rule today. | minor | In clones of `fe783e3`, `tools/maps/scripts/docs --check` exits 0 on `if: needs.measure.outputs.entry == 'true' != true` and on `... == 'true' == false` for step `app`. The pinned actionlint 1.7.12, with `tools/checks/config/github/actionlint.yaml` and `-shellcheck=`, prints nothing for either. Evaluation order: `actions/languageservices` `expressions/src/parser.ts` at `656a821a9489`, lines 133-145, `equality()` folds `==`/`!=` left to right. A tighter test closes the hole and keeps today's tree: `(or (eq $condition "needs.measure.outputs.entry == 'true'") (strings.HasPrefix "needs.measure.outputs.entry == 'true' &&" $condition))`. In clone `fix`, the tree exits 0 and the `!= true` breach exits 65 with "the step Create a token for monad-bench ... does not test the entry". | reproduced (rule and actionlint); inferred (GitHub's runner evaluates as the language service does) | A run on GitHub where a step with `if: needs.measure.outputs.entry == 'true' != true` is skipped when the entry is `false`. |
| 2 | **The claim of finding 4 is still stated as fact where a person reads it.** `CONTRIBUTING.md:325`, the Propose row of "When a Check Fails", still says "it never makes monadOS red". `claude_docs/code/benchmarks.md:93-94` still says "does not make monadOS red", only adding "see Open points". The new open point (`benchmarks.md:186-193`) says this is not verified. The change did what the review asked (the review's fix only names the open point), but its own "Where" listed `CONTRIBUTING.md:325`. That row is what someone reads when Propose goes red, and it would mislead them on the one failure the open point waits for. | minor | `grep -n 'never makes monadOS red' CONTRIBUTING.md` gives `325:`. `workflow-syntax.md` of `github/docs` at `c5b9dcb2f554`, line 1368: "Prevents a workflow run from failing when a job fails", which says nothing of what a reusable workflow's caller reports. | verified | A source or a run showing that the caller job reports `success` when a `continue-on-error` job inside the reusable workflow fails. |

- **Runner-up:** for finding 1, the review weighed a parser of the expression in gomplate and rejected it as too much code. The strongest case is the middle ground above: "exactly the entry test, or the entry test followed by `&&`, and no `\|\|`". It is one line, keeps both of today's `if` forms, and refuses the trailing comparison that a bare prefix lets through. For finding 3, keeping the four tasks on the line instead of the title command would have kept the list next to the command, but it drops what the earlier review asked `CLAUDE.md` to say, and a third line would break the 200-line limit. The change's choice is right.

**Right as it is:**
- **Finding 1 as asked:** the rule matches the review's diff word for word. The review's breaches each exit 65 in my clone: `|| always()`, `"!(...)"` and `always() && ...` on the token step, and `needs['measure'].outputs['entry']` in the job's `if`. The tree exits 0.
- **The step that merges:** it now uses `contains(fromJSON('["created", "updated"]'), ...)`. The pinned actionlint accepts it. The citation holds: `expressions.md` at `c5b9dcb2f554`, line 103 (`contains` on an array) and line 117 (the `||` replacement).
- **Finding 2, alert rule:** `path.Clean` (gomplate 5.3.1) instead of the review's `filepath.Clean` gives the same result on Linux. `./.github/actions//setup`, `./.github/actions/setup/.`, `./.github/actions/../actions/setup` and `.github/actions/setup`, each added as a second step with no input in the alert of `renovate.yml`, exit 65 with "the alert of renovate.yml installs the tools of every module".
- **Finding 2, ADR 0101:** the row I8 and the "Confirmation" now say what the rule actually holds, and name `exec task`, `mise run` and a wrapping script as passing. That is accurate. Correcting the Confirmation in place does not change the decision, and the ADR ships unmerged in the same pull request.
- **Finding 3:** only `@@ -67,2 +67,2 @@` of `monados/CLAUDE.md` changed. The file has 200 lines. The two new lines are 81 and 71 characters, and the old 123-character line is gone.
- **Finding 4's evidence:** runs 49238761599, 49484759124 and 49719547774 are the only three monadOS runs. Each is `success` on a `push` to `main`, with five "Propose the result" jobs, all `success` (`gh api .../actions/runs/ID/jobs`). The quoted text is at line 1368 of `workflow-syntax.md` at `c5b9dcb2f554`.
- **`topics/ci.md` "Built to last" and `benchmarks.md:104-110`:** both describe what the new rules check, apart from the gap in finding 1. `topics/ci.md` is 119 lines, `benchmarks.md` 193 and the ADR 138, all within "Limits".
- **`claude_docs/checks`:** it exits 0 at `f557313`. At `fe783e3` it lists `topics/ci/*.md` and `topics/release.md` as behind. That comes from splitting the scratch history into two commits, not from stale text: none of those docs mentions the rules or the paths that changed (`grep` for `actions/setup`, `outputs.entry` and `pull-request-operation` finds nothing there).
- **Scope:** nothing outside the four findings, apart from the "see Open points" pointer at `benchmarks.md:93`, which serves finding 4.
- **Pre-existing, not this diff:** no test fails when a `tools/maps` rule is reverted, so the rules were checked only by hand.

**Files:**
- `/home/andreaaazo/.claude/jobs/787f4bc8/tmp/repo` (`fe783e3`): `tools/maps/templates/workflows.tmpl:87,109-112`, `.github/workflows/monados-benchmarks.yml:104-107`, `monados/claude_docs/code/benchmarks.md:93,104-110,186-193`, `CONTRIBUTING.md:325`.
- `/home/andreaaazo/.claude/jobs/787f4bc8/tmp/critic/fix` holds the tighter rule from finding 1, applied and tested.

### Verdicts

Rows 1 and 2 are the findings of the critic; rows M1 to M5 the survivors of the mutation
trial.

| # | Verdict | Evidence |
| --- | --- | --- |
| 1 | Accepted | Rerun on `fe783e3`: `… == 'true' == false` on the token step, exit 0. Fixed by the test `guarded` (point 1): that breach, `< 1`, `'true'.x` and the same on the setup action fail with 65; the tree passes; the precedence that makes `&&` safe, `Token.cs` of `actions/runner` at `55f52e57985a`. The doc says the `if` must be the test alone or followed by `&&` |
| 2 | Accepted | `grep -n 'never makes monadOS red' CONTRIBUTING.md`: line 325, in the "Where" of finding 4 of the review. The row now says "it should leave monadOS green, which no run has shown yet"; `task check` passes, the rule of the rows reads only the first cell |
| M1 | Accepted | The same fault as row 1; 0 on `fe783e3`, 65 on the final state |
| M2 | Accepted | 0 on `fe783e3`, 65 on the final state, by `guarded` |
| M3 | Accepted | 0 on `fe783e3`; 65 with `strings.ToLower` on the `if` of the job; the case: `ExpressionParser.cs:133,427` of `actions/runner` at `55f52e57985a`, and `expr_parser.go:116-117` of actionlint 1.7.12 |
| M4 | Accepted | 0 on `fe783e3` with `andreaaazo/monad/.github/actions/setup@e81ae00…` and with no `@ref`; 65 once the rule drops the `@ref` and matches the end of the path; the controls with `modules: false` pass |
| M5 | Accepted | Already caught in CI by actionlint (`if-cond`) and zizmor (`unsound-condition`), as the trial reported; now 65 from the rule too, since after the test comes ` }}`, not ` &&` |

### Rebuttal

None: no finding was rejected.

## Sources

All read on 2026-12-16.

- The worktree `lane/ci` at `e81ae00` with its uncommitted work; the scratch clone of this
  run, `/home/andreaaazo/.claude/jobs/787f4bc8/tmp/repo` (`f557313`, `fe783e3`, `5023af3`),
  with `breach.py` beside it.
- `monados/CLAUDE.md`, `claude_docs/principles.md`, the "Design Characteristics" of
  `README.md`, the checklist of `/revisiona`, `claude_docs/README.md`, `critique.md`,
  `sources.md`, "Lanes" of `skills.md`, the docs of each path touched
  (`claude_docs/topics/ci.md` and its parts `checks.md` and `alerts.md`,
  `claude_docs/code/benchmarks.md`), ADR 0101 whole, and the list of the ADRs in force of
  `ci`, `claude_docs` and `monados`; the review
  `claude_docs/reports/reviews/2026-12-16-changes-2.md` whole; the report
  `2026-12-16-implementation-changes.md` for its shape.
- GitHub through `gh`, GET only: `github/docs` at `c5b9dcb2f554` (`expressions.md`,
  `workflow-syntax.md`); `actions/runner` at `55f52e57985a` (`Token.cs`,
  `ExpressionParser.cs`); `rhysd/actionlint` at `v1.7.12` (`expr_parser.go`);
  `hairyhenderson/gomplate` at `v5.3.1` (the docs of `path`, `filepath`, `strings`,
  `test`, `tmpl`); the runs of `monados.yml` and their jobs.
- The gomplate of `tools/maps` and the tools of `tools/checks`, as their locks pin them,
  run in the worktree and in the scratch clone.
