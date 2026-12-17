<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of landing-lanes, 2026-12-17

- `HEAD` read: `5702a7ab1e8fdd06f0a06f5f4d0d54b0233ee79c`, branch `lane/landing`, in the
  worktree `.claude/worktrees/landing` of the root, after the refresh below.
- What it implements: the three points on which the landing of this lane by `/consegna`
  stopped at its step 5 (session `b2d35988`, 2026-12-17 at 03:04), and the note it
  proposed for `claude_docs/skills/landing.md`, as `/lead-coordina` gave them in the
  arguments of the run; the coordinator decided that point 3 is fixed in this lane, since
  it stops every landing and this lane is on `claude_docs/`. No report on disk holds
  them: `/consegna` stopped before it wrote one, so the source is its reply in that
  session. The work of the lane before this run is
  `claude_docs/reports/reviews/2026-12-17-implementation-landing-lanes.md`. The user asked
  for a fast and lean run, `task check` and `task test:unit` only.
- The refresh: `landed` held #99 (`5702a7a`), which the base of the lane, `30b2e4b`,
  lacked (`git merge-base --is-ancestor landed HEAD` exit 1), and the lane held
  uncommitted work. Its commit `06442b4` rebased onto `landed` with no conflict, as
  `4c87702`, then `git reset HEAD~1`: the work uncommitted again on `5702a7a`. No fact of
  what was agreed changed on the new base.
- Level: normal, by "The level of a run" of `claude_docs/critique.md`: it changes the
  guidance that a lane follows at its landing, in `claude_docs/skills/landing.md`, and
  as first written a row of "When to write what" of `claude_docs/README.md`, so it is
  not "docs that change no rule", the light level; no one-way door, and nothing a
  machine, the ISO or a job of CI runs. The critique took the row of the README back
  out; a level is never lowered.

## The points

Every point is a two-way door: lines of docs and of a report not yet on `main`, each
undone by reverting it. Nothing reaches a machine.

| # | Point | Done | Files |
| --- | --- | --- | --- |
| 1 | The trailing spaces that `git diff --check` finds in the report of the lane, lines 125 to 151 | yes | `claude_docs/reports/reviews/2026-12-17-implementation-landing-lanes.md` |
| 2 | `claude_docs/topics/ci.md` behind `claude_docs/README.md`, which the lane changes | yes, with the other four topics that the change of `claude_docs/topics/ci.md` puts behind | `claude_docs/topics/ci.md`, `claude_docs/topics/ci/alerts.md`, `claude_docs/topics/ci/github.md`, `claude_docs/topics/release.md` |
| 3 | `claude_docs/topics/ci/renovate.md` and `claude_docs/topics/ci/checks.md` behind #99 on `main` | yes | the two |
| 4 | The note in `claude_docs/skills/landing.md` | yes, with two open points | `claude_docs/skills/landing.md` |

### 1. The trailing spaces

The 8 lines of the trial output quoted word for word, 125, 127, 130, 134, 142, 145, 149
and 151, ended in a space. `sed --in-place '125,151s/[[:space:]]\+$//'` took it away.
The report is not on `main` yet, and no word of it changed: `diff -Z` of the file before
and after exits 0, and `git diff --check --no-index /dev/null` on it finds 8 lines before
and none after. "A report is a photo of its date" keeps its content; the bytes at the end
of a line are not content.

### 2. `claude_docs/topics/ci.md` and the cycle of the topics

- `claude_docs/topics/ci.md` names `claude_docs/README.md` once, for the rule of "Order"
  that an ADR on `main` changes only its status line and its `Details:` line. The lane
  changes three other sections of `claude_docs/README.md`: "When to write what", "The
  register" and "Checks"; "Order" keeps the rule word for word. So the change touches
  nothing the topic says, and the topic takes the line `In line with: 5702a7a`, the
  commit of `HEAD`, by "When to write what".
- `/consegna` held that the line could not do, since it cannot name a commit that exists
  only at the landing. The trial below shows that it does: the line puts the topic in
  the landing commit, which `since_doc` of `claude_docs/checks` takes as the last change
  of the topic, since the landing commit is not an ancestor of `5702a7a`; so the check
  lists nothing for it.
- The change of `claude_docs/topics/ci.md` puts behind each topic that names it: its
  parts `claude_docs/topics/ci/alerts.md` and `claude_docs/topics/ci/github.md` (the
  first trial printed both); and the line in `claude_docs/topics/ci/github.md` puts
  behind `claude_docs/topics/release.md`, which names it (the second trial printed it).
  Each takes the same line: the lane changes, of the paths they name, only the line
  `In line with:` of a topic. The six topics name each other in one cycle, so a change
  to one of them touches all six: the open point of `claude_docs/skills/landing.md`.

### 3. `claude_docs/topics/ci/renovate.md` and `claude_docs/topics/ci/checks.md`

Both name `claude_docs/topics/ci.md`, and `claude_docs/topics/ci/renovate.md` names
`tools/` too. #99 changed in `claude_docs/topics/ci.md` the rule of the group of
`concurrency` of the job `alert`, now `${{ github.workflow }}-alert-${{ github.ref }}`
and nothing else, and added an open point on the faults kept in ADRs 0107 and 0101; in
`tools/maps/templates/workflows.tmpl` it changed only the assertion of that group
(`git show 5702a7a`). Neither page says anything of the job `alert` or of those ADRs:
one is on Renovate, the other on the tools of `task check`. So each takes
`In line with: 5702a7a`.


### 4. The note

- `claude_docs/skills/landing.md`, "The landing", two bullets: a topic that names one of
  the files every lane may touch stops each landing that changes that file without it;
  a change to a topic puts behind each topic that names it, and through the cycle of the
  six topics, putting those in line reaches all six, as #99 left two of them behind on
  `main`, with `tools/` for `claude_docs/topics/ci/renovate.md`; the lane puts each
  such topic in line in its own change, by its text or by the line `In line with:` with
  the commit of `HEAD`, by "When to write what". The commit of `HEAD` differs for each
  lane of a batch once refreshed onto `landed`, so a later lane writes a line of its own.
- As first written, the note named the last commit of `main` in the base of the lane,
  and the row of "When to write what" in `claude_docs/README.md` said so too. The
  critique showed that this value is the same for every lane of a batch, so the second
  lane writes the line the first one landed, the rebase drops it, and the check fails
  with no legal fix (finding 1). Both went back to the commit of `HEAD`; the README is
  again as the lane had it before this run.
- Two open points in `claude_docs/skills/landing.md`: a topic covers every path it names,
  a doc of `claude_docs/` or a whole folder too (`tools/` in
  `claude_docs/topics/ci/renovate.md`), and the cycle makes each change to one topic
  touch all six; and a line that names a landing commit, which the squash leaves off
  `main`, makes `claude_docs/checks` print `fatal: Not a valid object name` on stderr
  once git no longer holds that commit, with exit 0. Each fix changes a rule or a
  function of `claude_docs/checks`, which was not agreed.

## The proof of each test

No test of `task test:unit` covers `claude_docs/`, and this change adds none. The tests
of the agreed points are `claude_docs/checks` and `git diff --check HEAD~1 HEAD` on the
landing commit, the two that stopped the landing. The trial makes that commit as step 2
of `/consegna` would, on `5702a7a`, which is `landed` and `main`: a clone of the repo,
the diff of the lane applied whole, untracked files included, one commit. It then makes
it again with each fix taken out, back to the text of `5702a7a` or of the report before.
The script, run from `$CLAUDE_JOB_DIR/tmp` (`/home/andreaaazo/.claude/jobs/c26d4aa0/tmp`):

```bash
#!/usr/bin/env bash
set -o errexit -o nounset -o pipefail
lane=/home/andreaaazo/Dev/monad/.claude/worktrees/landing
work="$CLAUDE_JOB_DIR/tmp/trial"
rm -rf -- "${work:?}"; mkdir -p -- "$work"
idx=$(mktemp -u "$CLAUDE_JOB_DIR/tmp/idx.XXXX")
GIT_INDEX_FILE=$idx git -C "$lane" add --all
GIT_INDEX_FILE=$idx git -C "$lane" diff --cached --binary HEAD > "$work/lane.patch"
rm -f -- "${idx:?}"
git clone --quiet --no-checkout /home/andreaaazo/Dev/monad "$work/repo"
cd "$work/repo"
run() {
  local name=$1; shift
  git checkout --quiet --force -B "trial" 5702a7a
  git clean --quiet -fdx
  git apply --index "$work/lane.patch"
  local f
  for f in "$@"; do
    if [[ $f == report ]]; then
      cp -- "$CLAUDE_JOB_DIR/tmp/report-before.md" monados/claude_docs/reports/reviews/2026-12-17-implementation-landing-lanes.md
      git add monados/claude_docs/reports/reviews/2026-12-17-implementation-landing-lanes.md
    else
      git checkout --quiet 5702a7a -- "monados/$f"
    fi
  done
  git -c commit.gpgSign=false commit --quiet --message "feat(monados): landing trial $name"
  echo "== $name: $(git log --oneline -1)"
  local rc=0
  (cd monados && ./claude_docs/checks) || rc=$?
  echo "   checks-exit=$rc"
  rc=0
  git diff --check HEAD~1 HEAD >/dev/null || rc=$?
  echo "   diff-check-exit=$rc"
}
run all
run no-ci-mark claude_docs/topics/ci.md
run no-renovate-checks-marks claude_docs/topics/ci/renovate.md claude_docs/topics/ci/checks.md
run no-alerts-github-marks claude_docs/topics/ci/alerts.md claude_docs/topics/ci/github.md
run no-release-mark claude_docs/topics/release.md
run no-whitespace-fix report
```

`report-before.md` is the report of point 1 as it was before this run.

Its output, word for word:

```text
== all: 76cf209 feat(monados): landing trial all
   checks-exit=0
   diff-check-exit=0
== no-ci-mark: 6be9eaf feat(monados): landing trial no-ci-mark
claude_docs/topics/ci.md: 6be9eaf feat(monados): landing trial no-ci-mark
   checks-exit=1
   diff-check-exit=0
== no-renovate-checks-marks: 7d169c0 feat(monados): landing trial no-renovate-checks-marks
claude_docs/topics/ci/renovate.md: 7d169c0 feat(monados): landing trial no-renovate-checks-marks
claude_docs/topics/ci/renovate.md: 5702a7a ci(repo): hold the alert to one group and name no cause for a failed settings request (#99)
claude_docs/topics/ci/checks.md: 7d169c0 feat(monados): landing trial no-renovate-checks-marks
claude_docs/topics/ci/checks.md: 5702a7a ci(repo): hold the alert to one group and name no cause for a failed settings request (#99)
   checks-exit=1
   diff-check-exit=0
== no-alerts-github-marks: b3452f1 feat(monados): landing trial no-alerts-github-marks
claude_docs/topics/ci/github.md: b3452f1 feat(monados): landing trial no-alerts-github-marks
claude_docs/topics/ci/alerts.md: b3452f1 feat(monados): landing trial no-alerts-github-marks
   checks-exit=1
   diff-check-exit=0
== no-release-mark: 47ad6a5 feat(monados): landing trial no-release-mark
claude_docs/topics/release.md: 47ad6a5 feat(monados): landing trial no-release-mark
   checks-exit=1
   diff-check-exit=0
== no-whitespace-fix: 0ad144a feat(monados): landing trial no-whitespace-fix
   checks-exit=0
   diff-check-exit=2
```

Each fix is red without it and green with it: `claude_docs/checks` exits 0 and `git diff
--check` 0 on the landing commit; without each line `In line with:` the check lists the
doc it puts in line and exits 1, and without the fix of point 1 `git diff --check` exits 2.

### The second lane of a batch, finding 1 of the critique

The script that settled finding 1 and finding 2, run from `$CLAUDE_JOB_DIR/tmp`, after
`trial.sh` wrote `trial/lane.patch`: lane a is this lane, landed; lane b changes a line
of `claude_docs/README.md` too.

```bash
#!/usr/bin/env bash
set -o errexit -o nounset -o pipefail
work="$CLAUDE_JOB_DIR/tmp/f1"
rm -rf -- "${work:?}"; mkdir -p -- "$work"
git clone --quiet --no-checkout /home/andreaaazo/Dev/monad "$work/repo"
r="$work/repo"
G() { git -C "$r" -c commit.gpgSign=false "$@"; }
topics=(claude_docs/topics/ci.md claude_docs/topics/ci/alerts.md claude_docs/topics/ci/checks.md claude_docs/topics/ci/github.md claude_docs/topics/ci/renovate.md claude_docs/topics/release.md)
readme_edit() { sed -i 's/^What Claude knows of monados, written,/What Claude knows of monados, all written,/' "$r/monados/claude_docs/README.md"; }
checks() { local rc=0; (cd "$r/monados" && ./claude_docs/checks) || rc=$?; echo "   checks-exit=$rc"; }
G checkout --quiet -B landedsim 5702a7a
G apply --index "$CLAUDE_JOB_DIR/tmp/trial/lane.patch"
G commit --quiet -m 'feat(monados): lane a'
A=$(G rev-parse --short HEAD)
echo "== lane a landed: $A"
echo "== lane b, base main, line = merge-base HEAD main = 5702a7a, then landed"
G checkout --quiet -B laneb 5702a7a
readme_edit
for t in "${topics[@]}"; do G checkout --quiet landedsim -- "monados/$t"; done
G add --all; G commit --quiet -m 'docs(monados): lane b'
G rebase --quiet --onto landedsim HEAD~1
G show --stat --format='   %h %s' HEAD | sed -n 1,4p
checks
echo "== lane b2, refreshed onto landed, line = commit of HEAD = $A"
G checkout --quiet -B laneb2 landedsim
readme_edit
for t in "${topics[@]}"; do sed -i "s/^In line with: 5702a7a\$/In line with: $A/" "$r/monados/$t"; done
G add --all; G commit --quiet -m 'docs(monados): lane b2'
G show --stat --format='   %h %s' HEAD | tail -1
checks
echo "== the line names a commit git does not know"
sed -i "s/^In line with: $A\$/In line with: deadbeefdead/" "$r/monados/claude_docs/topics/ci/renovate.md"
checks
```

Its output, word for word (on the lane before the note went back to the commit of
`HEAD`; the six lines and the README edit it applies are the same):

```text
== lane a landed: 465b9b8
== lane b, base main, line = merge-base HEAD main = 5702a7a, then landed
   290f74b docs(monados): lane b

 monados/claude_docs/README.md | 2 +-
 1 file changed, 1 insertion(+), 1 deletion(-)
claude_docs/topics/ci.md: 290f74b docs(monados): lane b
   checks-exit=1
== lane b2, refreshed onto landed, line = commit of HEAD = 465b9b8
 7 files changed, 7 insertions(+), 7 deletions(-)
   checks-exit=0
== the line names a commit git does not know
fatal: Not a valid object name deadbeefdead
   checks-exit=0
```

### What only a real run shows

- The landing itself, by `/consegna`, with `task verify` and `task docs`: the trial left
  them out, as this change touches no code they read.
- Nothing runs in CI: `claude_docs/` and the skills are not checked there (ADR 0103, Q2).

## Surface

- On the machines: none. No module, `core/`, role, host, contract or flake input
  changes, so `surface.nix` was not run.
- On the PC: none beyond the work of the lane before this run.

## Rollout

Nothing to `switch` or `boot`, nothing restarted, nothing to check on a machine. The
signal to go back: a landing that `claude_docs/checks` still stops on a doc of
`claude_docs/topics/`.

## Checks

- `task check` from `monados/`, after the fixes of the critique: "all checks passed!", in
  29 seconds, no failed task in its log.
- `task test:unit` from `monados/`, after the same fixes: 95 of 95, in 31 seconds.
- `claude_docs/checks` in the lane: exit 0, before this report and with it.
- On the landing commit of the trial, run again once this report was in the lane:
  `== all: 5dbb419 feat(monados): landing trial all`, `checks-exit=0`,
  `diff-check-exit=0`.

## Verified, and not

- Verified: each line `In line with:` against `git show 5702a7a` and the diff of the
  lane; the trial of the landing commit, each fix red without it and green with it; the
  second lane of a batch and the unknown commit, by `f1.sh`; `git merge-base HEAD main`
  in the lane, `5702a7ab1e8fdd06f0a06f5f4d0d54b0233ee79c`; ADR 0103, Q2, for "no check
  of `claude_docs/` in `task check` or CI".
- Not verified: the landing by `/consegna`, which runs `task verify` too. A first probe
  of the unknown commit, a commit in the clone of the trial, was refused by the
  permission classifier of the session, since a failed `cd` would have run a forced
  checkout in the lane; `f1.sh` ran it with `git -C` instead.
- Found, not touched: in "Checks" of `claude_docs/README.md` a sentence is wrapped short
  ("The generated files do not / count: the locks, the pages and / histories"), as it is
  on `main` at `5702a7a`; it changes nothing it says.

## How to undo

Revert the lines of this change: the six lines `In line with:`, the two bullets and the
two open points of `claude_docs/skills/landing.md`. The trailing spaces are not put
back: they would stop the landing again, at `git diff --check`.

## Independent critique

- Level: normal, because the change rewrites the guidance a lane follows at its
  landing and, as first written, a rule of `claude_docs/README.md`, so not the light
  level of docs that change no rule; no one-way door, and nothing a machine, the ISO or
  a job of CI runs ("The level of a run" of `claude_docs/critique.md`).
- Critic: `.claude/agents/critic.md`.
- Count: 5 findings: 3 accepted, 2 rejected, 0 to decide; 0 withdrawn; 0 settled later
  by the user. Cost: 67,380 tokens, 5.5 minutes, as the completion of the subagent
  reports them.
- Trials: `f1.sh` above settled 2 hypotheses, findings 1 and 2, each rerun by the
  author before its verdict.

### Brief

````markdown
## The work

A change of monados, uncommitted, in the lane worktree
`/home/andreaaazo/Dev/monad/.claude/worktrees/landing` (branch `lane/landing`, base
`5702a7a`, which is `main` and `landed`). Its diff is in
`/home/andreaaazo/.claude/jobs/c26d4aa0/tmp/increment.diff`: it is the diff of this
change alone, against the commit `4c87702`, which holds the work the lane had before it.
That earlier work (the skills, `claude_docs/checks`, ADR 0110, the rest of
`claude_docs/skills/landing.md`) was critiqued in
`monados/claude_docs/reports/reviews/2026-12-17-implementation-landing-lanes.md` and is
not under review here; read it only as context.

## What was agreed

A landing of this lane by `/consegna` stopped on 2026-12-17 at its step 5 on three
faults, to be fixed in this lane:

1. `git diff --check` finds trailing spaces in
   `monados/claude_docs/reports/reviews/2026-12-17-implementation-landing-lanes.md`,
   lines 125 to 151.
2. `monados/claude_docs/topics/ci.md` falls behind `claude_docs/README.md`, which the lane
   changes, once the lane is committed: `claude_docs/checks` fails on the landing commit.
3. `monados/claude_docs/topics/ci/renovate.md` and `monados/claude_docs/topics/ci/checks.md`
   are behind already on `main` after #99 (`5702a7a`): `claude_docs/checks` exits 1 on
   `main`.

And a note for `monados/claude_docs/skills/landing.md`: a page of `topics/` that cites a
file every lane may touch stops every landing that touches it.

## The bar

- `monados/CLAUDE.md` and `monados/claude_docs/principles.md`;
- `monados/.claude/skills/revisiona/checklist.md`, with its "Scale of gravity";
- `monados/claude_docs/README.md`: "Writing", "Reports", "When to write what", "Checks";
- the ADRs in force of `claude_docs`: `monados/claude_docs/checks --decisions claude_docs`
  lists them (0090, 0103, 0110);
- the code that reads the line `In line with:`, the functions `since_doc`, `behind` and
  `check_docs_behind_code` of `monados/claude_docs/checks`.

## Rules you keep by words

- No `WebFetch`. No long test: no `task test`, `task test:slice`, `task test:host`,
  `task test:iso`, `task iso:build`, no benchmark, nothing that builds an image or starts
  a virtual machine. `task check` and `task test:unit` are allowed.
- Write nothing in the lane worktree or in the main checkout
  (`/home/andreaaazo/Dev/monad`), and move no branch there (`landed`, `arrived`,
  `lane/landing`, `main`). To try a commit, clone the repo into a new directory under
  `/home/andreaaazo/.claude/jobs/c26d4aa0/tmp/critic/` and work there only; `git -c
  commit.gpgSign=false` for any commit, and never `cd` into a path that may not exist
  before a command that writes.

## The question

Find what is wrong. Each finding with evidence anyone can rerun.

- Does the change do what was agreed, no less and no more? Does `claude_docs/checks` pass
  on the commit that `/consegna` will make of the lane on `landed`, and does `git diff
  --check` pass on it?
- Is each line `In line with:` true, by the rule of "When to write what": did the commits
  the check would list change nothing the doc says?
- The fidelity of the docs: read the docs this change touched, write what they say, then
  find where `claude_docs/checks` and git do otherwise. A doc that misleads the next
  session is a finding.
- Each finding with its gravity, by the "Scale of gravity", and how sure it is.
````

### Reply

- I was given the uncommitted increment of `lane/landing` (`/home/andreaaazo/.claude/jobs/c26d4aa0/tmp/increment.diff`, measured against `4c87702`), the three agreed faults, the note agreed for `landing.md`, and the bar (CLAUDE.md, principles, the revisiona checklist with its "Scale of gravity", README "Writing", "Reports", "When to write what" and "Checks", ADRs 0090, 0103 and 0110, and `since_doc`, `behind` and `check_docs_behind_code`). I was not given the author's verdict. I did not run `task check`: the scratch clone's `mise.toml` is untrusted, and running `mise trust` would write to the user's global configuration.
- Tools: Read, Bash, WebSearch, Yield, SubagentHandback. WebSearch was not used.

**Setup.** I cloned the repo into `/home/andreaaazo/.claude/jobs/c26d4aa0/tmp/critic/land`. There, the whole lane (the tracked diff plus the untracked files) is one commit `bbab1d7` on top of `5702a7a`, as `/consegna` step 3 would make it on `landed`.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **The new rule leaves the second lane of a batch with no legal fix.** The rule says to write `In line with: <git merge-base HEAD main>` and never a commit of `landed`. Every lane of one batch has the same main merge-base. Say lane A lands with its six lines, and lane B also changes `claude_docs/README.md` and writes the same six lines. B's rebase then drops those lines as already applied, so B's landing commit no longer touches `ci.md`, and `claude_docs/checks` fails. The only value the rule allows is already in the file, so writing it changes nothing. The only line that would work is a commit of `landed`, which the rule forbids, or a rewrite of the prose of all six topics. The same happens to a lane that refreshes onto `landed` after A: its worktree already holds the line. Changes: `landing.md` (new bullet "The lane that changes a file a topic names…") and the new README row. | important (by the scale, "a check fails": it fails at the next landing, not on this change) | Scratch: `git checkout -B laneb 5702a7a`, change one README line, copy the six topics from `bbab1d7`, commit, then `rebase --onto landedsim HEAD~1` (where `landedsim` = `bbab1d7`). The commit after the rebase shows only `monados/claude_docs/README.md`, and `claude_docs/checks` prints `claude_docs/topics/ci.md: a34c4be docs(monados): lane b`, exit 1. `git merge-base HEAD 5702a7a` = `5702a7a`, the value already in the file. | reproduced | A legal value for B that changes `ci.md` and passes the check, with no prose edit and no `landed` commit. |
| 2 | **The stated reason for "never a commit of `landed`" overstates the harm.** An unknown commit in the line only prints `fatal:` on stderr: the check still exits 0, because once the line is committed, the commit that writes it is the doc's last change, so the value is ignored. That cost is what the rule pays for the dead end of #1. A reader of "which prints `fatal: Not a valid object name`" will take it for a failure. | minor | Scratch, on `bbab1d7`: `sed -i 's/^In line with: 5702a7a$/In line with: deadbeefdead/' claude_docs/topics/ci/renovate.md; bash claude_docs/checks` prints `fatal: Not a valid object name deadbeefdead`, exit 0. `checks:997` ignores the status of `--is-ancestor` past true/false. | reproduced | A run where an unknown commit in a committed line makes `claude_docs/checks` exit non-zero. |
| 3 | **"So a change to one topic puts each topic it leaves out behind" is false as written.** The fall is direct only for the topics that name the changed one. Example: `checks.md` is named only by `ci.md`, so a change to `checks.md` alone puts only `ci.md` behind. Only fixing `ci.md` in the same commit spreads it to all six. The later sentences ("puts that topic in line… every other topic too", and the open point "touch all six") describe the spread correctly. Also, the doc blames the cycle alone for `renovate.md` falling behind on `main`, but #99 also touched `tools/maps/templates/workflows.tmpl`, which falls under the `tools/` that `renovate.md` names. | minor | Scratch: grep of the topic paths each topic names gives `ci→{alerts,checks,github,renovate}`, `release→github`, `alerts→{ci,release}`, `checks→ci`, `github→{ci,release}`, `renovate→ci`. Intersecting with `git show --stat 5702a7a`: renovate.md line 30 `tools/` was touched by #99. | verified | A topic other than `ci.md` that goes behind on a commit that changes `checks.md` alone. |
| 4 | **The edit to the report changes a quote it calls "word for word", and says nothing.** The report says at line 118 "Its output … word for word". The trailing spaces were part of that output. Removing them was the agreed fix and is harmless, but README "Reports" treats a report as a photo of its date, so the change should be said, for example in one line under the quote. | minor | `claude_docs/reports/reviews/2026-12-17-implementation-landing-lanes.md:118`, and the hunks at 125–151 of the diff. | verified | A line in the report that notes the whitespace was removed. |
| 5 | **This increment has no report or critique section of its own** (README "Reports": an implementation keeps the proof of each test and its critique). This only holds if the author does not add one after this critique. | minor | `git status` shows no new report besides the earlier one. | inferred | A report or a section for this increment, added in the lane before it lands. |

- **Runner-up.** The strongest case is for narrowing what a topic covers in `check_docs_behind_code` to the paths outside `claude_docs/` (the open point the change records and leaves undone). That removes the cycle and the README link at the root, and with them findings 1 and 3: no lane would have to touch six topics to change one shared file. On this change, the option loses only because nobody proposed it. That is a process reason, not a criterion. A cheaper runner-up is to keep the old "commit of `HEAD`" rule. It works for every lane of a batch, including the case in #1, and its only cost is the stderr line of #2, with exit 0.
- **Right as it is.**
  - All three agreed faults are fixed. On the simulated landing commit `bbab1d7`, `git diff --check HEAD~1 HEAD` exits 0 and `claude_docs/checks` exits 0. On `5702a7a`, it still lists `renovate.md` and `checks.md` for #99 and exits 1, as stated.
  - No line is in excess. Dropping the new line from `alerts.md`, `github.md` or `release.md`, one at a time, in a single-commit landing, makes `claude_docs/checks` list that doc and exit 1 each time.
  - Every `In line with:` is true. For `renovate.md` and `checks.md`, #99 changed `ci.md` (alert concurrency, the ADR 0107/0101 note) and `workflows.tmpl` (alert assertion), and neither doc says anything about those. For `ci.md`, the only lane change to a path it names outside the topics is `claude_docs/README.md`. Its "Order" section, which `ci.md:162` cites, is unchanged, and the new draft rule applies only to ADRs that are not on `main` yet, while 0107 and 0101 are on `main`. For the other topics, the only lane changes they see are the `In line with` lines themselves.
  - "nothing in CI runs it (ADR 0103, the user decided)" is verified: no reference to `claude_docs/checks` in `.github/`, the Taskfiles or `scripts/`, and ADR 0103 says "Decided by: user", Q2.
  - `ci.md` names `claude_docs/README.md` (`ci.md:162`), and #99 changed four of the six topics, as the note says.
  - The open point is honest: the topics are one strongly connected graph, so fixing one in the same commit spreads to all six.

### Verdicts

| # | Verdict | Evidence |
| --- | --- | --- |
| 1 | Accepted | Reproduced by `f1.sh`: lane b, its line the commit of `main` the batch shares, lands as a commit of `claude_docs/README.md` alone, and `claude_docs/checks` prints `claude_docs/topics/ci.md: 290f74b docs(monados): lane b`, exit 1; lane b2, refreshed onto `landed`, its line the commit of `HEAD`, lands with all six topics and exits 0. The fix: the note of `claude_docs/skills/landing.md` names the commit of `HEAD`, by "When to write what", and says why a shared commit of `main` fails; the row of `claude_docs/README.md` is back as the lane had it (`git diff 4c87702 -- claude_docs/README.md` prints nothing). |
| 2 | Accepted | Reproduced by `f1.sh`: `fatal: Not a valid object name deadbeefdead`, then exit 0. The sentence that gave this as the reason is gone; the open point of `claude_docs/skills/landing.md` states the stderr line and the exit 0, and that silencing it changes `claude_docs/checks`. |
| 3 | Accepted | Verified on the text: the topics that each topic names, read with `grep`, are as the critic lists them, and `git show --stat 5702a7a` holds `tools/maps/templates/workflows.tmpl`. The note now says that a change to a topic puts behind each topic that names it, and that putting those in line spreads through the cycle to all six; and it names `tools/` beside the cycle for `claude_docs/topics/ci/renovate.md`. |
| 4 | Rejected | `/implementa` says "Never change a report: what was done goes into the code, the docs, the ADRs and your own report", so a line added to the earlier report would break it, and the removal of the trailing spaces, agreed point 1, is said in this report, "1. The trailing spaces", with `diff -Z` exit 0 as the proof that no word changed. Minor: not sent back. |
| 5 | Rejected | This report is that report: it was kept out of the lane until the critique ended, since a report of 2026-12-17 without its "Independent critique" makes `claude_docs/checks` fail ("Checks" of `claude_docs/README.md`), which would have broken the trials of the critic. Minor: not sent back. |

No finding of gravity blocking or important was rejected, so no rebuttal was sent.

## Sources

- `monados/CLAUDE.md`, `claude_docs/principles.md`, the "Design Characteristics" of
  `README.md`, `.claude/skills/revisiona/checklist.md`, `claude_docs/README.md`,
  `claude_docs/critique.md`, `claude_docs/skills/landing.md`, ADRs 0099 and 0103, at
  `5702a7a` with the work of the lane.
- `claude_docs/checks`: `since_doc`, `behind`, `check_docs_behind_code` and
  `check_critiques`.
- `git show 5702a7a`, #99; the reply of `/consegna` in session `b2d35988`.
- git 2.53.0 of the PC.
