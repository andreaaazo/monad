<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# DevOps audit of the CI, from the pull request to the release, 2026-12-26

- Budget: 1600 words (the manager session, for the user, 2026-12-26)
- Skill: /devops-analizza
- Commit read: `b660fe9f`; runs up to 2026-12-26 02:30 UTC.
- The measures, the other matrices, the earlier audits:
  `source/2026-12-26-the-ci-from-the-pull-request-to-the-release/measures.md`.

## Summary

The pipeline is safe; its queue and signal are poor. Since 25 December green pull requests stood 41.5 hours,
most for the rule that a branch be up to date, which in 71 retests found no conflict. No merge had brought 10 of
the last 14 reds of `main`. Worth most: 1, 2 and 3.

## Current map

1. Pull request: Checks, Commits, Lockfiles, Test, and the slice tests whose derivation (the hash of all that builds
   them) changed. `Gate` and GitGuardian let it merge, on a branch up to date (strict).
2. Push to `main`: CI with no slice, then monadOS, one run at a time: slices, hosts, ISO, benchmarks.
3. Twice a week `stable` moves to a commit green in both.

## Metrics

Median and p90, since 24 December.

| Metric | Value | Window | Latest |
| --- | --- | --- | --- |
| CI on a pull request | 9.0 min, 14.5 | last 100 green | 7.5, 12.6 |
| Green to merge, people | 9 min, 101 | 72 merges since the 25th | none |
| First red | 4.8 min, 12.1 | 23 pull requests | none |
| `main` red | 23% of the time | 50 h | none |
| Reds no change had brought | 20 of 37, 11 our intermittent faults | CI, monadOS | none |
| Machine minutes a merge | 147 | 127 merges | none |

Documents only (#371, #372, #383): 5.0 to 9.6 minutes. No test reads them, so Test, List the slices and the VM jobs, 61
to 70% of the work, could be skipped; the rest takes 4 minutes. Not proposed: 9 merges of 142, for a list to keep right.

## Threat model

The model of 23 December stands, but for:

- two good changes that break together: strict today; after proposal 1, the CI of each merge, and both gates of `stable`;
- a forged "last green" (1, 2): read only from runs of `main` by a push.

## Target architecture

ADR 0023 holds, unchanged, with its ten invariants; Loud gains by 1 and 2.

## Scorecard

| Dimension | Level | Latest | Evidence |
| --- | --- | --- | --- |
| 2 Correctness | 2 | 3 | intermittent reds, uncounted |
| 4 Reproducibility | 3 | 2 | schemas pinned |
| 9 Operations | 1 | 1 | user's decision |
| 12 Maintainability | 3 | 2 | copies held equal |

The other nine stay at 3 (`measures.md`). No deprecation ahead touches the repo.

## Proposals

Order: 4, 3, 1a, 2, and 5 after #381; 1b after 1a, on the user's yes. 1a comes early: 3 shares its list, and the
largest gain waits. By number, N:
`/devops-implementa claude_docs/reports/devops/2026-12-26-the-ci-from-the-pull-request-to-the-release.md N`.

Scores 1 to 5; weights: security, durability, speed 3; reproducibility, essential, developer experience 2; cost,
effort 1; at most 85.

### 1. A green pull request merges at once, on any `main`

- Problem: 32 of 72 pull requests waited over 15 minutes once green, 29% of it with `main` red, the rest in the queue:
  strict lets in one merge a CI.
- Drivers: speed; `stable` receives nothing untested; essential.

| Option | Sec | Dur | Speed | Repr | Ess | DX | Cost | Effort | Sum |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Status quo, strict | 5 | 3 | 1 | 5 | 4 | 1 | 2 | 5 | 54 |
| Loose, slices on `main` | 4 | 5 | 5 | 4 | 4 | 5 | 5 | 4 | 77 |
| Strict, a script updates the next | 5 | 3 | 3 | 5 | 2 | 3 | 2 | 3 | 58 |
| Stacked pull requests | 5 | 3 | 3 | 5 | 3 | 2 | 3 | 3 | 59 |
| An organization's merge queue | 5 | 4 | 4 | 5 | 3 | 4 | 3 | 1 | 67 |

- **1a.** On a push, `ci.yml` lists the slices against the last commit of `main` whose CI was green, not `HEAD`: a broken one stays
  red until its cure. With no green one, all run. Against `HEAD^` the next merge
  would skip it and close the issue. Cost: 38 machine
  minutes, on 17% of merges. Effort M; back: the old line.
- **1b.** `strict_required_status_checks_policy` off; `gh pr merge --auto --squash`; `rebaseWhen` to `conflicted`; no update in
  `../scripts/ci/auto-merge`. Effort S; back: the setting on.
- Changed since ADR 0053 rejected it: 80 merges a day, from 15 to 20; slices run before the merge (ADR 0054).
- Gain: up to 29 hours of waiting in two days. Replayed, 10 of the 13 open enter in a row.
- Breaks: two good changes can turn `main`, and each CI after it, red: under 4.2% of merges, at 95%. Of the
  first 100, more than 4 such reds, or one over 2 hours, puts strict back.
- Runner-up: the merge queue tests the sum first; only an organization has it.

### 2. A red of `main` names its merge, or an intermittent fault

- Problem: a red covers 3 merges, and nothing counts the intermittent ones.
- Choice (70): the alert writes, for each red test, the pull requests that changed its derivation since its last green, or
  "intermittent: nothing changed it", with `/sre-indaga` ready. Each intermittent test has an issue that only its cure closes; its comments are the count.
  It is no pardon: `monad-disks replace` was one, and ours.
- Evidence: replayed on 8 slice reds, 7 right, one false suspect; on VM (hosts), #361 alone. The ISO holds
  the repo: its red names every merge.
- Runner-up (50): a rerun needs no code, but a green one buries the fault.
- Effort M; upkeep: a script that no gate reads; back: remove it.

### 3. A pull request that changes a host installs it

- Problem: #361 broke the install of `vader`, unseen until `main` (run 51882645908, #389). VM (hosts)
  would have seen it.
- Drivers: no fault reaches `main` unseen; no useless wait.

| Option | Sec | Dur | Speed | Repr | Ess | DX | Cost | Effort | Sum |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Status quo | 5 | 3 | 2 | 4 | 5 | 2 | 4 | 5 | 61 |
| When its derivation changes | 5 | 5 | 4 | 4 | 4 | 5 | 4 | 4 | 76 |
| Always | 5 | 5 | 3 | 4 | 4 | 3 | 2 | 5 | 68 |

- Gain: the fault in 7 minutes, not 60, on 6 of the last 59 merges.
- Runner-up: always; most runs prove nothing.
- Effort M; upkeep: one job; back: remove it. ADR 0127.

### 4. A passing fault of the network fails no job

- Problem: `curl --retry` leaves a 403 out: 3 of about 2,400 downloads of mise failed, two within 35 minutes.
  4 `git fetch` stood 8 to 10 minutes.
- Choice (78): `--retry-all-errors`, and git's low-speed limit. Tried: a passing 403 ends green, a
  lasting one red. The SHA-256 is still checked.
- Runner-up (61): a person reruns.
- Effort S; `tools/maps` refuses an `env` at the top of `labels.yml`; back: three lines.

### 5. The unit tests of monados run beside the others

- Problem: Test ends last in 120 of 122 runs with no slice.
- Choice (71): two jobs. 7.2 to 5.9 minutes (estimated); measure again after #381.
- Runner-up (64): all at once in one job.
- Effort S; upkeep: one job; back: one job.

## Next

- monadOS runs only what changed since its last green: 52% fewer minutes, no shorter, and intermittent faults hide.
- `/perf-analizza disks`: they set the long run.
- #335 keeps nixpkgs still: `/sre-indaga` on `boot-parts`.

## Already the best

- Pins, permissions, keys, release; slices by derivation.

## To decide

Answered by the session `manager-sessioni-claude`, for the user, on 2026-12-26.

1. Strict off? Recommended: yes. Answer: 1a yes; 1b, the user is asked now.
2. "Nothing merges while `main` is red", lifted by the user, still stands in `CLAUDE.md` (46-47), `claude_docs/skills.md`
   (44-45) and `/consegna` (29-30, 64-66, 138-140). Recommended: "No delivery waits for the default branch: when its long
   tests are red, `/sre-indaga` repairs them in a work of its own (the user decided, 2026-12-26)." Answer: as 1b.
3. Hosts before the merge? Recommended: when they change. Answer: yes.
4. An organization? Recommended: no, the machines' address moves. Answer: no.
5. `monad-events` to Active? Recommended: yes. Answer: as 1b.

## Independent critique

- Level: normal, because an audit with a focus.
- Critic: `.claude/agents/critic.md`.
- Count: 10 findings: 10 accepted, 0 rejected, 0 to decide; 2 withdrawn after the rebuttal. Cost: 179467 tokens, 3
  minutes.

### Brief

The work: the draft of an audit of the whole CI of this monorepo, `/home/andreaaazo/.claude/jobs/67004b38/tmp/draft.md`. Read it whole: its five proposals, its threat model, its metrics, and the choices it leaves to the user. The repository is the git worktree `/home/andreaaazo/Dev/monad/.claude/worktrees/ci-whole-audit` (the project is in `monados/`), at commit b660fe9f; its forge is GitHub, `andreaaazo/monad`, public, on a personal account.

The request it answers, in short: make the CI of the whole monorepo better, from the open pull request to the release (speed, reliability, security, signal), for one maintainer; first what shortens the queue of pull requests; a red of `main` must show by itself, say which merge brought it and reach who repairs it; tell a red by chance from a fault and count it; no money, no new account or key; no security check removed without saying what replaces it; an option already rejected comes back only if its context changed; for each proposal the gain, the upkeep, what breaks and the way back.

The bar, read each first, whole:
- `monados/CLAUDE.md`
- `monados/claude_docs/principles.md`
- "Design characteristics" of `monados/README.md`
- `monados/claude_docs/topics/ci.md` and its parts in `monados/claude_docs/topics/ci/`, `monados/claude_docs/topics/release.md`
- the ADRs in force of the areas `ci` and `release`, by the register `monados/claude_docs/decisions/README.md`: at least 0023, 0051, 0053, 0054, 0056, 0057, 0058, 0073
- "An argued choice" of `monados/claude_docs/README.md`, and `monados/claude_docs/critique.md`
- the files the proposals touch: `.github/workflows/ci.yml`, `.github/workflows/monados.yml`, `.github/workflows/monados-benchmarks.yml`, `.github/settings.json`, `.github/renovate.json`, `scripts/ci/alert`, `scripts/ci/auto-merge`, `scripts/ci/install-mise`, `.github/actions/setup/action.yml`, `monados/scripts/test/slice`, `monados/scripts/test/host`

The records behind the numbers, to rerun them: `gh` in read only on `andreaaazo/monad`; the data already downloaded and the scripts that read it are in `/home/andreaaazo/.claude/jobs/67004b38/tmp` (`runs-*.json`, `prs.json`, `jobs/`, `an/*.py`, `drv-4/`, `sim.sh` with its scratch clone `sim/`). Run the scripts from that folder, for example `cd /home/andreaaazo/.claude/jobs/67004b38/tmp && python3 an/k.py`.

The question: Find what is wrong. Each finding with evidence anyone can rerun.

Limits: change no file of the repository and delete nothing anywhere; no WebFetch; no long test, no virtual machine, no `task check` or `task test:unit`; on GitHub only read: never rerun, cancel, comment or change a setting. A trial that may not end runs under `systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 timeout 120 nice <command>`, in a new folder under `/home/andreaaazo/.claude/jobs/67004b38/tmp/`. If a command asks for a permission, leave it. Reply in at most 400 words, in the shape of your definition.

### Reply

- Given: the draft, repo at b660fe9f, records, bar, forge in read only. Not given: the author's verdict, or any source for "lifted by the user". This reply runs past 400 words. I left one scratch file, `/tmp/iso389.log`, outside the folder you named.
- Tools: Read, Bash, WebSearch, SubagentHandback.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | Proposal 2 would write "by chance" on a real product defect. "It never pardons a guilty one" is false: an unchanged derivation does not separate chance from an intermittent fault, and the fixed sentence hides it. | blocking | `k.py`: run 51643085732, `suspects: []`. Its report, `2026-12-24-monados-red-on-main-disks-server-replace.md`: `monad-disks replace` runs out of room, "`main` is green by chance"; ADR 0072 changed the product. | verified | that report blaming only the test or runner |
| 2 | So "Reds with no fault of the code, 10 of 14" and Correctness's "20 of 37 blame no code" mix intermittent faults of our code and tests with outside faults. | important | The same report; `...-disks-joined.md` blames a race in tests added by #233. | verified for these; the 10 were not recounted | a per-red list naming only outside causes |
| 3 | Proposal 1's replacement control is misdescribed: CI on a push runs no slice test, so it does not test "that merge whole". Two good changes that break a slice show only in monadOS, median 70 minutes, 3 merges a run. | blocking | `ci.yml`, job `list`: `SINCE` is `HEAD` on a push. In `jobs/` since 24 December: 0 of 1,445 slice jobs of push runs were `(true, ...)`. | verified | a push run with a `(true, ...)` job |
| 4 | Proposal 1's gain is not shown to come from strict. Of 10 green waiting pull requests by the owner, 9 had one CI run and were never retested; none of the owner's 72 merges since 25 December had auto-merge enabled. Auto-merge under strict, with branch updates, is not among the options. | important | `prs-open.json` against `runs-ci.yml.json`; `AutoMergeEnabledEvent` in `prs.json` | verified; cause inferred | update attempts on those nine |
| 5 | The 9-minute median covers only the busiest window; the same script gives 1 minute over 129 merges since 23 December (p90 93). | important | `c.py`, lines `person` and `person since 25` | verified | none |
| 6 | "Its own 'would win if' holds" is no change of context: `stable` already required both gates on 17 December, before ADR 0053 rejected this option. Only the merge rate changed. | important | `git show 30b2e4b5:.github/settings.json` | verified | a gate added after 22 December |
| 7 | Zero in 71 is weak at this rate: a 4% bound allows about 3 breaks a day at 80 merges, against a limit of two in 14 days. | important | `e.py`, `l.py`; 3/71 = 4.2% | verified | a larger sample |
| 8 | Proposal 2's early alert misses 5 of 11 red monadOS runs since 24 December, the last four among them: ISO or benchmark only. The 28-minute gain is claimed for all. | important | `jobs/`, failed jobs by run | verified | a design that covers them |
| 9 | Proposals 2 and 3 cite #389 for #361, but #389 opened on a run of 975af11b, before #361 merged, with ISO red and VM (hosts) green. The `vader` failure is in a later run. | important | run 51878305782; `new/hosts.log:3347` | verified | none |

Minor findings dropped: 2 (`renovate.json` missing from what proposal 1 touches; `tools/maps` refuses a top-level `env` in `labels.yml`, where proposal 4 may need git's limit).

- Runner-up: the merge queue tests the combined commit, changed slices included, before it lands, so finding 3 disappears. Its cost is one move of the repository, against a `main` already red 41% of the time by the draft's count.
- Right as it is:
  - All 18 option sums are correct.
  - Proposal 3's check would have caught #361: VM (hosts) fails on `vader` with its message.
  - The four stalled checkouts and their 37 minutes hold.
  - The red retests whose logs I read (#355's Checks, #337, #257) show no conflict with `main`.
  - `monad-events`: its list covers every trigger of the eight workflows.
  - The caches are over 10 GB.

### Verdicts

The first draft had other words in proposals 1 to 3: the report holds what the verdicts changed.

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted: "intermittent", with an issue that only its cure closes | the incident report of `monad-disks replace`: a defect of ours | `held:` `claude_docs/principles.md`, principle 11 |
| 2 | Accepted: each red with its cause, in `measures.md` | the 37 reds sorted by cause, from their logs and incident reports: 11 intermittent faults of ours | `work:` a count that mixed two causes |
| 3 | Accepted: proposal 1a | rerun: 0 real of 1,445 slice jobs of a push; `ci.yml:124` | `held:` `claude_docs/topics/ci/slices.md`, "On a push it is `HEAD`" |
| 4 | Accepted: the option is in the matrix, and the cause is measured | 32 waits: 29% with `main` red; in 31 another merge meanwhile, and each ran CI again | `held:` `.claude/skills/devops-analizza/SKILL.md`, "List every real option" |
| 5 | Accepted: both windows, in `measures.md` | `c.py`, rerun: 1 minute and 93 since the 23rd | `work:` the window that said more |
| 6 | Accepted: that line is gone; the slices before the merge are still a change, ADR 0054 being of the 23rd | `git show 30b2e4b5:.github/settings.json`: both gates | `work:` a condition true since before |
| 7 | Accepted: the bound is said, and the limit is 4 in the first 100 merges | 3 of 71 is 4.2% | `work:` a limit under its own error |
| 8 | Accepted: the early alert is gone | 6 of 13 red runs have only the ISO or a benchmark | `work:` a gain claimed for all |
| 9 | Accepted: run 51882645908 is named | run 51878305782: ISO red, VM (hosts) green | `work:` an issue holds more than one red |
| 10 | Accepted, from the rebuttal: the list is against the last green commit, not `HEAD^` | `scripts/ci/alert:276`: a green closes the issue of its workflow | `work:` a fault of the fix of 3 |

### Rebuttal

Sent:

The draft is corrected: `/home/andreaaazo/.claude/jobs/67004b38/tmp/draft-2.md` (the first one is beside it, `draft.md`; compare them with `diff`). All nine findings are accepted. Read again only what answers the two blocking ones, and for each say whether you withdraw it or keep it, with new evidence.

- Finding 1: proposal 2 no longer says "by chance". A red test that no merge changed since its last green is "intermittent: nothing changed it", a fault to find, of the code, of the test or of the runner, and gets an issue of its own that a green does not close, only a person with the cure; its comments are the count. `monad-disks replace` is named as a case that was a defect of the code.
- Finding 3: proposal 1 gains a third part: on a push `ci.yml` lists the slices against `HEAD^`, not `HEAD`, so each merge runs, alone, the slices whose derivation it changes against the merge before. The draft now says that without it a slice broken by two merges would show only in monadOS. Cost measured on the 47 pull request runs with a changed slice since 24 December: 38 machine minutes at the median, the last slice ends at 13.4 minutes, p90 15.3.

For finding 4, new evidence, only for your information: `python3 an/o.py` in that folder splits the waits of the green pull requests between a red `main` (29%) and the queue, with the merges that landed meanwhile and the runs after the last content.

Same limits as before. Reply in at most 200 words.

Received:

- **Finding 1: withdrawn.** "Intermittent: nothing changed it" says only what an unchanged derivation proves. The fault keeps its own issue, which no green closes, and `monad-disks replace` is named as a defect of ours (`draft-2.md`, proposal 2). The metric now separates our faults from outside ones, so finding 2 goes too.

- **Finding 3: withdrawn as written.** `HEAD^` on a push is the merge before, and `fetch-depth: 2` already fetches it. A merge that gives a slice another derivation runs that slice, alone.

- **New finding from that fix (important, not blocking): the next merge's green hides the red.**
  - Merge A breaks a slice: "CI is red on main" opens. Merge B does not change that slice, so its CI skips it and ends green; `report_green` in `scripts/ci/alert` closes the issue, while `main` is still broken.
  - In `rows.json`, 23 of 24 merges that changed a slice were followed by one that changed none of the same slices.
  - `stable` stays safe, since monadOS runs every slice, but the red stops showing until monadOS reports it, against the request.
  - Inferred from the code, not seen on GitHub.
  - Refuted by: a rule that a green closes the issue only if it ran the red slices. `draft-2.md` has none.

Finding 4's new split: read, not verified.

## Sources

- github/docs `4810584f`, 2026-12-23: merge queue, status checks, cache, Actions policies.
- curl/curl `e31d22f8`, `retry.md`; git/git v2.56.0, `http.adoc`; actions/checkout v7.0.1.
- Software Engineering at Google, 23, `https://abseil.io/resources/swe-book/html/ch23.html`.
- Not verified: proposals 1 to 5 on GitHub.
