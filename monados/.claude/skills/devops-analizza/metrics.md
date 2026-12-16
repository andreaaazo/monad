<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The metrics of the pipeline

The numbers `/devops-analizza` measures before it judges, each with its command, tried
on 2026-12-16. Run them from the root of the repo: `gh` finds the repository from git,
and each command only reads. The report keeps a table of metric, value, window, command,
and the value of the latest report, so the next audit compares numbers, not opinions.

The names are of the repo, so they are read from its docs before the commands run, never
written here: `PR_WORKFLOW` is the file of the workflow that runs on each pull request,
and `GATE_WORKFLOW` the one that gates the release after a merge, both in the table of
workflows of `monados/claude_docs/topics/release.md`; `DEPENDENCY_LABEL` is the label
that Renovate puts on its pull requests, in its config (`labels`).

- The window is the number of runs or pull requests that a command lists (`-L`): name it
  beside the value.
- The time of a run goes from `startedAt` to `updatedAt`: close to its length, but a
  rerun adds its wait. Say so when a rerun counts.
- The four keys of DORA (`dora-team/dora.dev`, `hugo/content/guides/dora-metrics/`) are
  marked as such. A personal repo has no deployments: a release that moves `stable` is
  one.

## Feedback

- The time of CI on a pull request, in minutes, at the median and the 90th percentile:

  ```bash
  gh run list --workflow "${PR_WORKFLOW}" --event pull_request --status completed -L 100 --json startedAt,updatedAt --jq '[.[] | ((.updatedAt | fromdate) - (.startedAt | fromdate)) / 60 | floor] | sort | {runs: length, p50_minutes: .[length * 0.5 | floor], p90_minutes: .[length * 0.9 | floor]}'
  ```

- The time of the gate after a merge, and its reds. A red gate is a change that failed
  after its merge: the proxy of the change failure rate of DORA.

  ```bash
  gh run list --workflow "${GATE_WORKFLOW}" --branch main --status completed -L 100 --json startedAt,updatedAt,conclusion --jq '{runs: length, failed: (map(select(.conclusion == "failure")) | length), p50_minutes: ([.[] | ((.updatedAt | fromdate) - (.startedAt | fromdate)) / 60 | floor] | sort | .[length * 0.5 | floor])}'
  ```

## Stability

- The failures and the reruns of each workflow on `main`. A rerun that turned green is a
  flaky test until proven otherwise.

  ```bash
  gh run list --branch main --status completed -L 200 --json workflowName,conclusion,attempt --jq 'group_by(.workflowName)[] | {workflow: .[0].workflowName, runs: length, failed: (map(select(.conclusion == "failure")) | length), rerun: (map(select(.attempt > 1)) | length)}'
  ```

- The time to restore of DORA: for each workflow on `main`, the hours from its first red
  to its next green.

  ```bash
  gh run list --branch main --status completed -L 200 --json workflowName,conclusion,createdAt --jq 'group_by(.workflowName)[] | {workflow: .[0].workflowName, restore_hours: (sort_by(.createdAt) | reduce .[] as $run ({red: null, out: []}; if $run.conclusion == "failure" then (if .red == null then .red = $run.createdAt else . end) elif $run.conclusion == "success" and .red != null then .out += [((($run.createdAt | fromdate) - (.red | fromdate)) / 3600 | floor)] | .red = null else . end) | .out)}'
  ```

## Delivery

- The releases of the last 90 days, and the days since the last one: the deployment
  frequency of DORA.

  ```bash
  gh release list -L 100 --json publishedAt --jq '{last_90_days: (map(select((.publishedAt | fromdate) > (now - 90 * 86400))) | length), days_since_last: (if length > 0 then ((now - (.[0].publishedAt | fromdate)) / 86400 | floor) else null end)}'
  ```

- The lead time for changes of DORA: the hours from the merge of a pull request to the
  first release after it, at the median and the 90th percentile. A release publishes
  the last commit green in every gate, not always the last merge, so the value is a
  lower bound. It needs `jq`, as `monados/claude_docs/sources.md` does for GitLab.

  ```bash
  jq --null-input --argjson releases "$(gh release list -L 100 --json publishedAt)" --argjson prs "$(gh pr list --state merged -L 200 --json mergedAt)" '[$releases[].publishedAt | fromdate] | sort as $published | [$prs[].mergedAt | fromdate | . as $merged | ($published | map(select(. > $merged)) | first) as $release | select($release != null) | ($release - $merged) / 3600 | floor] | sort | {prs: length, p50_hours: .[length * 0.5 | floor], p90_hours: .[length * 0.9 | floor]}'
  ```

## Dependencies

- The open pull requests of Renovate, which carry `DEPENDENCY_LABEL`, and the age of the
  oldest, in days:

  ```bash
  gh pr list --state open --label "${DEPENDENCY_LABEL}" --json createdAt --jq '{open: length, oldest_days: (if length > 0 then (map(now - (.createdAt | fromdate)) | max / 86400 | floor) else 0 end)}'
  ```
