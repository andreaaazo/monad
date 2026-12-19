<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Incident GitHub refused the token of monadOS Release, 2026-12-19

- Skill: /sre-indaga
- Commit: `073289320c6405e61184fafb9418fa50cae64b01`, `main` on 2026-12-19 at 00:51 UTC.
- Severity: SEV 2. The release was blocked; no machine was hurt: `stable` stayed on
  `7e15659` and nothing was published. The fix touches the release, a critical part of
  `claude_docs/overview.md`, so the level is full.

Terms: a *GitHub App* is the identity a workflow writes with. Its *registration* is the
page where its owner lists the permissions it wants; its *installation* is what an account
granted it. An *attestation* is the signed statement that monadOS built the ISO from its
commit.

## Summary

- monadOS Release run 50419579265, started by hand, stopped at "Create a token for
  monad-release": GitHub answered 422, "The permissions requested are not granted to this
  installation".
- Root cause: #98 made Publish ask `attestations: read`, whose request was never accepted
  on the installation of `monad-release`. The pull request wrote it as done with no proof,
  and left the only proof named to the next scheduled release.
- Impact: one run published nothing; no machine was touched, and nothing was lost.
- Where it stands: resolved. The owner accepted the request, and run 50422299203 published
  `monados-20261218.d3c1e8191dc4` and moved `stable` to `d3c1e81` at 01:04:41 UTC. A probe
  that would have seen the fault at the merge is left to `/devops-implementa`.

## Impact

- The release: refused from the merge of #98, 2026-12-17T01:07:57Z, to the acceptance of
  2026-12-19, about 48 hours. One run hit it. With no run by hand, the first would have
  been the one of Sunday 2026-12-20 at 20:17 Europe/Zurich.
- The machines: none changed. They stayed on the release of 2026-12-14, and the updates
  since then waited, security fixes included.
- CI and monadOS: untouched by this cause. The red of monadOS on `542a456` (Benchmark
  (memory), issue #125) is another failure, left to another session at the user's word.
- Lost: nothing. The step that publishes was skipped, so no tag and no immutable release
  was made.
- The same cause in the other Apps: no. `monad-deps` (Renovate 50417459052,
  2026-12-19T00:21:51Z), `monad-settings` (Settings 50285863307, 2026-12-18T11:28:31Z) and
  `monad-bench` (Propose in monadOS 50410671671) took their tokens after #98.

## Way back

Done, and verified:

1. On the page of the installation,
   `https://github.com/settings/installations/192658951`, the owner accepted the pending
   request of `monad-release`, Attestations read.
2. The owner started monadOS Release by hand on `main`: run 50422299203, green.
3. The release holds the ISO that monadOS attested, `sha256:c7a2c0a1…902e`, is immutable
   and by `monad-release[bot]`; `stable` is at the commit that Choose printed,
   `d3c1e8191dc4d86e7694e3ede325fcb071930a18` (`gh release view`, `gh api
   repos/andreaaazo/monad/git/matching-refs/heads/stable`).

## Timeline

| UTC | What | Source |
| --- | --- | --- |
| 2026-12-14 08:42 | The first release runs green; its token asks `contents: write` only | run 49246677966; `0c50585:.github/workflows/monados-release.yml:56-60` |
| 2026-12-16 | The reviewer and a critic write that every release fails if the installation lacks Attestations read. The steps for the owner say to save it on the App, then to accept it on the installation, and that "The first green run of monadOS Release after the merge proves it" | `30b2e4b:monados/claude_docs/reports/reviews/2026-12-16-chore-claude-docs-and-skills.md`, finding 4; `…/2026-12-16-implementation-chore-claude-docs-and-skills.md:244-259` |
| 2026-12-17 01:07:57 | #98 merges. Its body says "Done on GitHub by the owner before this commit: … Attestations read on `monad-release`", and that "The first real run is monadOS Release, Sunday 2026-12-20 at 20:17". From here any run of monadOS Release fails, whatever commit it chooses | `gh pr view 98`; `30b2e4b` |
| 2026-12-19 00:38:54 | The owner starts monadOS Release by hand | run 50419579265 |
| 00:39:25 | Choose gives `d3c1e81` and run 50410671671 | its log |
| 00:40:06 | `POST /app/installations/192658951/access_tokens` answers 422; Publish fails | its log, job 155566455422 |
| 00:40:22 | `alert` opens issue #124, 14 seconds after the job ends | issue #124 |
| 00:55 to 00:59 | The owner finds the request pending on the installation, and accepts it | the answer of the owner, "avevo la richiesta aperta ma non l'ho mai accettata" |
| 01:01:23 | The owner starts monadOS Release again | run 50422299203 |
| 01:03:22 | The token is granted | its log, job 155575408893 |
| 01:04:41 | The release is out, and "stable is on d3c1e8191dc4…" | its log |

## Root cause

1. Why did the release stop? GitHub refused the token of `monad-release`: 422, "The
   permissions requested are not granted to this installation" (log, 00:40:06; verified).
2. Why refused? Publish asks `permission-attestations: read` since `30b2e4b`, beside
   `permission-contents: write`, which the green run of 2026-12-14 had. The README of the
   action says: "Setting a permission that the installation does not have will result in an
   error" (`create-github-app-token` at `f418cff`, line 233; verified).
3. Why did the installation lack it? Its request was open and never accepted (the owner).
   "Updated permissions won't take effect on an installation … until the new permissions
   are approved" (`modifying-a-github-app-registration.md:80`; verified). Once accepted,
   the same step passed (run 50422299203; reproduced).
4. Why was it believed done? The steps given to the owner were right: accept it on the
   installation, and a green run is the proof. But they also said to "read it on the page
   of the App", which shows the registration, and nothing made a proof a condition of
   writing "done". The body of #98 wrote it as done, and not among its "Not verified"
   (verified). GitHub also sends the request by email; the owner did not see it.
5. Why did it stay hidden for two days? The only thing that shows it is a token asked with
   the key of the App, or a read signed with that key (`GET
   /repos/{owner}/{repo}/installation`), and the only job with that key is Publish, which
   also publishes. So the proof was left to Sunday: no job could take the token without
   making a release.

- Trigger: the first run of monadOS Release after #98, by hand, 2026-12-19T00:38:54Z.
- Root cause: in the process, a condition of the merge that the login of the owner cannot
  read was written as done with no proof; and the pipeline has no way to take the token of
  the release without making one, so the proof waited for the next release.
- The skill that let it pass: `/consegna`, which writes the body of a pull request and
  whose bar says "what was not verified is written, never left out". That it wrote the
  body of #98 is inferred from its sections and from "Found while preparing this pull
  request". The steps came from `/implementa`, by the shape of their report, and were
  right. Its row is in "Escapes" of `claude_docs/skills.md`. The proposal, in "Rules of
  this repo" of `.claude/skills/consegna/SKILL.md`, after "and what was not verified.":

  > A step the user did outside the repository is written as done only with its proof, a
  > read or what the user shows; otherwise it goes under what was not verified, with what
  > will prove it.

  The user's answer, 2026-12-19: "Aggiungila (Recommended)". Written in this run.

## Detection

- What told the owner: the red run they had started, and issue #124, 14 seconds after it
  failed, the first `alert` of monadOS Release ever seen.
- How long it took: about 47 and a half hours from the merge of #98.
- What should have: a job that takes the token at the merge and publishes nothing. A run
  by hand of monadOS Release on 2026-12-17 was no safe substitute: until monadOS was green
  on `30b2e4b`, at 01:47:16Z, Choose gave a commit whose `release:publish` did not check
  the attestation (`0e433f7`, green in both since 2026-12-16T20:22:52Z), and a granted
  token would have published it for good.

## Fix

### Drivers

1. The release works again, security fixes included (principle 14).
2. Least privilege (principle 16).
3. The ISO is checked against its attestation before it is published
   (`claude_docs/topics/release.md`).
4. A fault fails loud, early, and says what to do (principle 11).

### Options

| Option | 1. Works again | 2. Least privilege | 3. Attestation checked | 4. Loud and early |
| --- | --- | --- | --- | --- |
| Status quo | no, every run fails (run 50419579265; reproduced) | a request pending (the owner) | never reached (verified) | loud, at the release only (verified) |
| A. Accept the request on the installation | yes, with no commit (run 50422299203; reproduced) | one read on data that anyone reads: the attestations of this public repository answer 200 with no login (verified) | yes (the same run; verified) | loud, at the release only, until the probe (verified) |
| B. Drop `permission-attestations` from Publish | after a pull request (inferred) | one permission fewer (verified) | likely: the endpoint has `allowsPublicRead: true`, but its text asks `attestations:read` of a fine-grained token (`repos.json`); not tried with an App | a refusal would read as "has no attestation", a false cause, unless `publish` changes (verified in `publish:236-237`) |
| C. Verify with the `GITHUB_TOKEN`, publish with the App | after a pull request: a second token for one command of `publish` (inferred) | the App only writes contents; the job gets `attestations: read` (inferred) | yes (inferred) | as A (inferred) |
| D. Drop every `permission-*`, so the token takes what the installation grants | after a pull request (inferred) | the token takes whatever the App is ever given, and the audit `github-app` of zizmor needs an exception, as in `settings.yml:60` (verified) | as B | no: a missing permission shows later, as another error (inferred) |

### Why it wins

A wins on driver 1: it needed no commit, and the release was out within ten minutes. It
loses to B and C on driver 2 by one permission, accepted because that permission reads
only what anyone can read. Driver 4 is for the probe below, which holds with A, B or C.

### Rejected

- B, the runner-up. Its strongest case: the permission guards nothing on a public
  repository, and without it there is nothing to accept and nothing to drift. It loses on
  drivers 3 and 4: untried with an App, and a refusal would name a false cause. It would
  win if a token of the App without it read the attestations, and the repository were to
  stay public for good.
- C loses on driver 1: a pull request and a second token in the job to save a read of
  public data. It would win if the repository became private, or if the App had to hold
  contents alone.
- D loses on drivers 2 and 4. It would win only if the action lacked an input for a
  permission that Publish needs, as it does for `monad-settings`.

### The probe

The user chose to add it (below). What it would have done on #98: gone red minutes after
the merge, with no release made. Its cost: a second job beside the key of the release,
with the same action that already runs beside it in Publish; none on other days. It also
tries each new version of that action before a release needs it, since an update by
Renovate changes the same file. Rejected: a daily probe, which costs the same exposure each
day for a fault that only a change can cause; a read of the installation signed with the
key of the App, our own code beside the key where the action does it.

### Risks

- The move of `stable` past a change to a workflow, which the docs held as not verified:
  it passed, with a token that asked no Workflows permission, past six changed files. Not
  tried when `main` has changed the workflows since the commit released: an open point of
  `claude_docs/topics/release.md`.
- The next permission asked of an App before the probe exists: the line added to
  `/consegna`, and `claude_docs/topics/ci/github.md`, which says which page is the proof. A
  hope until the probe.

### Confirmation

If the installation loses the permission, or Publish asks one more, the step "Create a
token for monad-release" goes red: at the next release today, at the merge with the probe.

### Critique

The "Independent critique" below. Its strongest objection: the line first proposed, "a run
that takes the token, started right after the merge", would have made an immutable release
the test of a permission. Accepted: the line was dropped, and the probe took its place.

### Door

Two-way for the permission: the owner can remove it at any time, at once. Two-way for the
probe. The release it let out is one-way, as each one: immutable, its tag never reusable.

### Actions

1. Done by the owner, 2026-12-19: accept Attestations read on the installation of
   `monad-release`.
2. Done by the owner, 2026-12-19: start monadOS Release again, green (run 50422299203).
3. The probe: a job that runs only when a merge into `main` changes
   `../.github/workflows/monados-release.yml`, takes the token of `monad-release` with the
   permissions Publish asks, and publishes nothing; its red opens an issue, as every other.
   `/devops-implementa` designs where it lives, with its ADR. To hold: Choose and Publish
   never run on that event; the permissions are written once, or a check compares the two
   lists; the environment `monad-release`, `cache-mode: none` and no setup beside the key;
   its row in "When a Check Fails".
4. `../CONTRIBUTING.md`, "When a Check Fails", the row "Publish the ISO and move stable":
   it names the failures of `release:publish`, not a token refused before it. Add: "When
   GitHub refuses the token of `monad-release`, a permission the workflow asks waits on
   its installation: accept it there, then start it by hand".
5. The pull request of 3 and 4 ends its Summary with `Closes #124`
   (`claude_docs/topics/ci/alerts.md`, the user decided).
6. Done in this run: `claude_docs/topics/release.md`, `claude_docs/topics/ci/github.md`,
   `claude_docs/topics/ci/alerts.md`, `claude_docs/skills.md`, and the line of
   `.claude/skills/consegna/SKILL.md`.

### To decide

- A probe in CI that runs when a merge changes `monados-release.yml`, takes the token of
  `monad-release` and publishes nothing? Offered: yes, recommended; no, the docs are
  enough; drop the permission (option B). The user's answer, 2026-12-19: "Sì, aggiungilo
  (Recommended)".
- The line of `/consegna`: in "Root cause", with its answer.

## Regression test

- Level: the pipeline. Nothing lower can see it: what an installation grants is in no
  file, and only the key of the App, in an environment that only `main` may use, can ask.
- What it asserts: GitHub grants the token of `monad-release` with every permission that
  Publish asks. Today the step "Create a token for monad-release" asserts it, at each
  release; with action 3, the probe does, at each merge that changes the workflow.
- Proof of the step: red without the acceptance (run 50419579265, 422), green with it (run
  50422299203), on the same commit of the workflow, `0732893`. Proof of the probe: for
  `/devops-implementa`, on a permission the installation does not hold, asked on purpose.

## Lessons

- Well: the workflow stopped before anything immutable was made; the alert worked at its
  first use; the message of GitHub named the cause; the next run needed no commit.
- Badly: the risk was found on 2026-12-16, by the reviewer and a critic, with the right
  steps and the right proof, and still passed, because "done" asked for no proof.
- Luck: the run by hand came almost two days before the one of Sunday, with the owner at
  the PC.

## Independent critique

- Level: full, because the fix touches the release, a critical part of
  `claude_docs/overview.md`.
- Critic: `.claude/agents/critic.md`.
- Count: 12 findings: 12 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 133260 tokens, 5 minutes.
- Trials: none by a subagent: one hypothesis was left once the owner read the page of the
  installation.

### Brief

The work: the draft of a postmortem, `/home/andreaaazo/.claude/jobs/cec2fc1e/tmp/draft.md`, whole: its evidence, its timeline, its chain of whys, its fix. It is about the red run 50419579265 of the workflow monadOS Release of `andreaaazo/monad`. The sections "Independent critique" and the end of "Sources" are not written yet. The actions of the docs named in its "Actions 4" are not done yet either: judge the draft, not their absence.

The repository: `/home/andreaaazo/Dev/monad/.claude/worktrees/incident-release-app-permission`, a clean worktree at `0732893`; the project is its folder `monados/`, and paths in the draft start there. Read first, in `monados/`: `CLAUDE.md`, `claude_docs/overview.md`, `claude_docs/topics/release.md`, `claude_docs/topics/ci.md`, `claude_docs/topics/ci/github.md`, `claude_docs/topics/ci/alerts.md`, `claude_docs/sources.md`, then `../.github/workflows/monados-release.yml`, `scripts/release/choose`, `scripts/release/publish`, and the row of Publish in "When a Check Fails" of `../CONTRIBUTING.md`.

The bar: `monados/.claude/skills/sre-indaga/SKILL.md` (its "Role and bar", its phases and its "Report"), `claude_docs/principles.md`, "An argued choice" of `claude_docs/README.md`, "Reversibility and blast radius", "Deployment and update", "Security" and "Scale of gravity" of `.claude/skills/revisiona/checklist.md`, and "The proposal" of `claude_docs/skills/learning.md` for the line it proposes.

The request, as the user gave it (in Italian): "ho la release rossa. Controlla. Per benchmarks rosso ci pensa un altra sessione non preoccuparti. Guarda solo per release." Asked what the pages of the App and of its installation showed, the user answered: "Perfetto l'ho aggiunto ora a quanto pare avevo la richiesta aperta ma non l'ho mai accettata non l'ho vitsta".

The questions: Is the cause it names the root, or a symptom? Find what is wrong. Each finding with evidence anyone can rerun. Check too that each source says what the draft makes it say, that the steps of "Way back" are right and complete, and that the options are weighed fairly.

Limits: read only, nothing written in the worktree or in `/home/andreaaazo/Dev/monad`; a trial only in a scratch folder under `/home/andreaaazo/.claude/jobs/cec2fc1e/tmp/`; no `WebFetch`; no long test and no build of the ISO or of a virtual machine; `gh` only for calls that read, and never start, rerun or cancel a workflow.

### Reply

- Given: the whole draft, the clean worktree at `0732893`, the bar, the request, and the owner's answer. Not given: the App and installation pages, or what the owner saw there. The brief did not ask for a conclusion. The draft calls its own cause the root; I gave that no weight.
- Tools: Read, Bash, WebSearch, SubagentHandback. I used Bash only (`git`, `gh` GET calls, `jq`, `curl`). No trial was run. My copies of the GitHub docs data are in `/home/andreaaazo/.claude/jobs/cec2fc1e/tmp/critic/`.
- Short answer: the immediate cause (permission not accepted on the installation) is right, and is now proven by a green run. The process root is half right. It blames a skill that the evidence does not support, and it proposes a line that would use an immutable release as a permission test.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **The skill it blames is probably the wrong one.** The draft says `/devops-implementa` let it pass and quotes that skill's bar (`30b2e4b`, `SKILL.md:98-99`). The report holding the owner's steps has the shape of `/implementa` at the full level. The proposed line and the "Escapes" row would then land on a skill that did not do the work, while the one that did stays uncorrected. The draft also never examines `/consegna`, the skill that prepares pull request bodies, although the body is where "Done … by the owner" appears with no proof. | important | `git show 30b2e4b:monados/claude_docs/reports/reviews/2026-12-16-implementation-chore-claude-docs-and-skills.md`: headings "Mutation trial", "The surface on each host", "Rollout", "For the owner, on GitHub". At `30b2e4b`, `/implementa` `SKILL.md:88,107,133` asks for the mutants, the surface of each host and the rollout; the report list of `/devops-implementa` (129-135) asks for none of them. That skill asks for "the settings left to the user", and the sibling `…-implementation-workflow-alignment.md` has that heading. The steps report says it implements findings of a review, not proposals of `/devops-analizza`. | inferred (the report has no `- Skill:` line) | A transcript showing `/devops-implementa` wrote that report |
| 2 | **The proposed line makes a one-way release the test of a permission.** It asks for "a run that takes the token, started right after the merge". For `monad-release` the only such run is monadOS Release, which publishes an immutable release when the token works. Right after #98 merged, the last green commit was `0e433f7`, whose `publish` has no attestation check. Had the permission been accepted, a run then would have published an unchecked ISO under a permanent tag. The line needs a probe that publishes nothing, or must wait until the intended commit is green. | important | `0e433f7`: `Gate` green 2026-12-16T19:45:12Z, `monadOS Gate` 20:22:52Z. #98 merged at 01:07:57Z; monadOS on `30b2e4b` ended at 01:47:16Z. Count of `attestation verify "` in `scripts/release/publish`: `7e15659` 0, `0e433f7` 0, `30b2e4b` 1, `d3c1e81` 1. Publish checks out the chosen commit (`monados-release.yml`, "Check out the commit to release"). Principle 17. | verified (commits and times); inferred (what that run would have done) | `choose` at 01:08Z on 2026-12-17 giving nothing, or a commit with the check |
| 3 | **The best regression test is missing from the options.** The draft weighs only a daily probe, and rejects it because "only a change of a permission can cause" the fault. That argues for a probe on that change: a job on a push to `main` that touches `monados-release.yml`, which takes the token and ends. It would have gone red minutes after #98, costs nothing on other days, and publishes nothing. The repo already has the pattern: Settings runs "after a merge that changes the file". Its real cost, one more job beside the release key, should be weighed for the user. "None below the pipeline" may be true, but it does not answer "none in the pipeline". | important | Draft, "Regression test", "Weighed". `claude_docs/topics/ci/github.md`, "The workflow Settings". `sre-indaga` bar: "ask why the tests did not catch it". Principle 4. | verified (the gap); inferred (the probe, not tried) | A reason such a job cannot take the token on `main` |
| 4 | **The state is out of date: the proof has run and is green.** Run 50422299203, by hand at 01:01:23Z, took the token, verified the attestation, published and moved `stable`. These passages are now false: "has not run yet", "Not yet proven green", "`stable` is at `7e15659`", "The machines stay on the release of 2026-12-14", "What may still stop that run", the risk of the move of `stable`, and Action 2. The refusal window has a proven end: a token was granted at about 01:03Z. | important | `gh run view 50422299203`: Publish success, Alert skipped. Log 01:04:39 release URL, 01:04:41 "stable is on d3c1e8191dc4…". The release `monados-20261218.d3c1e8191dc4` is immutable, by `monad-release[bot]`, ISO digest `c7a2c0a1…902e`, as the draft predicted. `git/matching-refs/heads/stable` gives `d3c1e81`. | verified | none |
| 5 | **An open point of the project is now answered, and the draft leaves it inferred.** `monad-release`, with a token asking only contents write and attestations read, moved `stable` from `7e15659` to `d3c1e81`, across six changed workflow files. Record it in `topics/release.md`, with its limit: one fast-forward, to a commit already on `main`. It does not prove why GitHub allowed it. The open point "Not yet tried: the check of the attestation" closes too; `verify-asset` on an existing release stays untried. | important | `git diff --stat 7e15659 d3c1e81 -- .github/workflows`: 6 files. Log of job 155575408893: `permission-attestations: read`, `permission-contents: write`, then the move. `topics/release.md`, "Open points". | verified | The installation holding Workflows write (the token did not ask for it) |
| 6 | **"Only a token asked with the key of the App shows them" is false.** `GET /app/installations/{installation_id}` and `GET /repos/{owner}/{repo}/installation` return the installation's `permissions`, with a JWT signed by the App's key and no token minted. The key is still needed, so the owner's plain login cannot see them. But a read-only check exists, and whys 4 and 5 and "Regression test" say it does not. It also shows what the installation holds, beyond what was asked. | important | `apps.json` of `github/docs` at `92b5c4d58ad6`: "List installations": "The permissions the installation has are included under the `permissions` key"; the example for "Get an installation" has `permissions`. The 401 the draft cites says "A JSON web token could not be decoded": wrong credential, not a missing read. | verified (docs); not tried | A JWT call that returns no `permissions` |
| 7 | **Why 4 contradicts the timeline.** It says "the proof they asked for was" the App page. The same step 4 of those instructions goes on: "The first green run of monadOS Release after the merge proves it", which the timeline quotes and why 5 relies on. The right proof was named. What failed is that nothing made it a condition of writing "done" or gave it a time before Sunday. The pull request body planned it so ("The first real run is monadOS Release, Sunday 2026-12-20 at 20:17") and does not list the permission under "Not verified". That is the stronger root, and the draft does not cite it. | important | Implementation report at `30b2e4b`, lines 257-259; review finding 4, same file set, "the first green run of monadOS Release proves it"; `gh pr view 98 --json body`. | verified | none |
| 8 | **The fault was visible from the merge, not from 01:47.** The timeline ("from here a release by hand would have shown the fault") and "Detection" ("once monadOS was green on `30b2e4b`") are wrong. The token step is in the workflow of `main` and runs before the chosen commit's script, for any chosen commit; `0e433f7` was already green and ahead of `stable`. The review of 2026-12-16 said so: "for any chosen commit". This matters with finding 2: early detection and a safe release have different start times. | minor | Evidence of finding 2; review finding 4, "What breaks". | inferred from verified facts | as finding 2 |
| 9 | **The options do not meet "An argued choice".** (a) C is dismissed on principle 10, which is not among the drivers; on the matrix it ties A on 3 and 4 and beats it on 2. (b) C's cost is asserted: "a pull request that splits `release:publish`". A second token passed only to the `gh attestation verify` call may need no split, and that variant is not weighed. (c) No option says what would make it win. (d) "Confirmation" is missing. (e) Several cells give no evidence or certainty. (f) D omits that `zizmor`'s `github-app` audit needs an ignore when a token names no permission, as `settings.yml:60` shows. A is still right as the immediate fix. | important | `claude_docs/README.md`, "An argued choice"; `scripts/release/publish:236`; `.github/workflows/settings.yml:60`. | verified (the gaps); inferred (C without a split) | A reason the script cannot take two tokens |
| 10 | **"Then close issue #124" skips a decision of the user.** The pull request of the fix closes the issue with `Closes #<number>`; the owner closes by hand only when no pull request does. Action 3 changes `CONTRIBUTING.md`, so there is one. This is the same class as the last `/consegna` escape (#121). #124 is still open. | minor | `topics/ci/alerts.md`, "The issue"; `claude_docs/skills.md`, "Escapes"; `gh issue view 124`. | verified | The user choosing to close it by hand |
| 11 | **"Way back" step 3 names a fixed commit for a moving choice.** `choose` takes the last green commit when it runs, and monadOS on `0732893` was in progress at 01:01Z. Had it ended green first, the expected tag and `stable` would have differed and a good release would have looked wrong. Harmless now; the steps should say "the commit that Choose prints". | minor | `scripts/release/choose`; `gh run list` at 01:01:45Z: monadOS 50418113998 in progress on `0732893`. | verified | none |
| 12 | **An omitted fact: GitHub notifies about the request.** Both cited pages say GitHub emails or notifies the account's owner, and the owner's steps said so too. The owner reports not having seen it. A blameless account should record that the platform's signal did not reach the owner, as a detection gap; whether the mail was sent is unknown. | minor | `modifying-a-github-app-registration.md:80`; `approving-updated-permissions-for-a-github-app.md`; implementation report at `30b2e4b`, step 3. | verified (docs); not verified (the mail) | The owner finding the mail |

- Root or symptom: whys 1 to 3 hold and are the technical cause. The process root is better put as: "a precondition of the merge that could not be read with the owner's login was written as done, and its only named proof was left to the next scheduled release, because the only run that takes the token also publishes." That explains the two days, and leads to the probe of finding 3 rather than to one more sentence in a bar.
- Runner-up, B (drop `permission-attestations`): the permission guards nothing on a public repository. Its endpoint is marked `allowsPublicRead: true`, and the same endpoint answered 200 with no login for the new ISO. Dropping it removes the whole class: nothing to accept, nothing to drift, one permission fewer (principle 16). The "false cause" message is a wording fix in `publish`. Against it: it is untried with an App token, and the docs ask `attestations:read` of a fine-grained token. With A working, B is a follow-up to weigh, not an urgent fix.
- Right as it is:
  - The 422, its message, the installation number and the skipped publish step match the log of job 155566455422.
  - The times of the run, of Choose (00:39:25) and of issue #124 (14 seconds after the job ended) are right.
  - The run of 2026-12-14 asked only `permission-contents: write` (`0c50585`).
  - The quotes from `README.md:233`, `modifying-a-github-app-registration.md:80` and `scopes-for-oauth-apps.md:77` are accurate, and the draft rightly marks the OAuth rule as inferred for an App.
  - The three reads by the owner's login answer 404, 403 and 401, as written.
  - The runs cited for the other Apps are green and later than #98.
  - The workflows of `d3c1e81` are identical to those of `0732893`.
  - Severity SEV 2 at the full level follows the rule, since the fix touches the release.
  - Option A was the right first move: no commit, and it worked.
  - The `CONTRIBUTING.md` row does lack the refused token, so Action 3 is needed.
- Not verified: what the installation page shows, when the permission was added to the registration, and whether GitHub sent the mail.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted. The skill is `/consegna` for the "done"; the steps came from `/implementa` | the headings of the report at `30b2e4b` ("Mutation trial", "The surface on each host", "Rollout"), asked by `/implementa` `SKILL.md:107,132-134` and not by `/devops-implementa`; the body of #98 | `held:` `.claude/skills/sre-indaga/SKILL.md`, "Evidence names its source" |
| 2 | Accepted. The line was dropped | `git show 0e433f7:monados/scripts/release/publish`, no `attestation verify "`, 1 at `30b2e4b`; its two gates green by 2026-12-16T20:22:52Z | `held:` `claude_docs/principles.md`, principle 17, "a release" |
| 3 | Accepted. Put to the user, who chose it: action 3 | `../.github/workflows/settings.yml`, `push` with `paths` | `held:` `claude_docs/principles.md`, principle 4, "every fixed bug gets the test that reproduces it" |
| 4 | Accepted. The report says what run 50422299203 did | `gh run view 50422299203`, its log, `gh release view monados-20261218.d3c1e8191dc4`, `stable` at `d3c1e81` | `work:` the run came after the draft |
| 5 | Accepted. `claude_docs/topics/release.md` holds it, with its limit | the log of job 155575408893; `git diff --stat 7e15659 d3c1e81 -- .github/workflows`, 6 files | `work:` the run came after the draft |
| 6 | Accepted. Why 5 and `claude_docs/topics/ci/github.md` name the read | `apps.json` of `github/docs` at `92b5c4d58ad6`: both endpoints ask a JWT, and their example holds `permissions` | `held:` `.claude/skills/sre-indaga/SKILL.md`, "Evidence names its source" |
| 7 | Accepted. Why 4 and the root cause rewritten | `30b2e4b:…/2026-12-16-implementation-chore-claude-docs-and-skills.md:257-259`; lines 24-39 of the body of #98 | `held:` `.claude/skills/sre-indaga/SKILL.md`, "Read what failed, in full" |
| 8 | Accepted. Timeline and "Detection" corrected | as finding 2; finding 4 of the review of 2026-12-16, "for any chosen commit" | |
| 9 | Accepted. The matrix, "Rejected" and "Confirmation" rewritten; C weighed without a split | `scripts/release/publish:236`; `../.github/workflows/settings.yml:60` | `held:` `claude_docs/README.md`, "An argued choice" |
| 10 | Accepted. Action 5 | `claude_docs/topics/ci/alerts.md`, "The issue"; #124 open on 2026-12-19 | |
| 11 | Accepted. "Way back" names the commit that Choose printed | `scripts/release/choose` | |
| 12 | Accepted. Why 4 says it | `modifying-a-github-app-registration.md:80` | |

### Rebuttal

None: no finding was rejected.

## Sources

- monadOS Release 49246677966, 50419579265 and 50422299203, monadOS 50410671671 and
  50416518302, Renovate 50417459052, Settings 50285863307, with the logs of the first
  failed job and of the green one; issues #124 and #125; pull request #98; the release
  `monados-20261218.d3c1e8191dc4`; the rulesets: `gh` 2.107.0, 2026-12-19.
- The attestation of the ISO, `repos/andreaaazo/monad/attestations/sha256:c7a2c0a1…902e`,
  with a login and without (200), by `gh` and `curl`; its certificate by `openssl`.
- `actions/create-github-app-token` at `f418cff399f7` (v3.4.0): `action.yml:43`,
  `README.md:233,440`, `lib/get-permissions-from-inputs.js`; v3.5.0 of 2026-12-18, its
  release notes: OIDC, only for an App of an organization, so nothing here changes.
- `github/docs` at `92b5c4d58ad6`: `modifying-a-github-app-registration.md:80-82`,
  `approving-updated-permissions-for-a-github-app.md:17`,
  `reviewing-and-modifying-installed-github-apps.md:37-41`, `scopes-for-oauth-apps.md:77`,
  `repos.json`, `git.json` and `apps.json` of `src/rest/data/fpt-2026-03-10/`,
  `server-to-server-permissions.json` of `src/github-apps/data/fpt-2026-03-10/`; by `gh
  api`, 2026-12-19.
- `cli/cli` at `v2.107.0`: `pkg/cmd/attestation/api/client.go:104-123`.
- The repository at `0732893`: `../.github/workflows/monados-release.yml`, `settings.yml`,
  `scripts/release/choose`, `scripts/release/publish`, `../CONTRIBUTING.md:331-333`,
  `.claude/skills/` (`consegna`, `devops-implementa`, `revisiona/checklist.md`); at
  `30b2e4b`: the skills, the ADRs 0073, 0102 and 0109, and the reports of 2026-12-16 and
  2026-12-17 in `claude_docs/reports/reviews/`; by `git`, 2026-12-19.
- Docs: `CLAUDE.md`, `claude_docs/README.md`, `overview.md`, `principles.md`,
  `sources.md`, `critique.md`, `skills.md`, `skills/learning.md`, `topics/release.md`,
  `topics/ci.md` with its parts, the register of the decisions, and the report
  `claude_docs/reports/incidents/2026-12-18-ci-red-on-pr-79.md`.

Not verified:

- When the permission was added to the App, and whether GitHub sent its email.
- That `/consegna` wrote the body of #98 (inferred from its shape).
- That a token of an App without `attestations: read` reads the attestations of a public
  repository.
- That GitHub lets an App with no Workflows permission move `stable` when `main` has
  changed the workflows since.
