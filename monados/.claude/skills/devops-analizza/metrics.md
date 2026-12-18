<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The metrics of the pipeline

The numbers `/devops-analizza` measures before it judges, each defined by what it counts,
from which record, over which window, how it is computed, and what makes it wrong. Read
the records through what the forge offers, its API or its CLI, and only read. The report
keeps a table of metric, value, window, the command that read it, and the value of the
latest report, so the next audit compares numbers, not opinions.

The names are of the project, so they are read from its docs, never written here: the
pipeline that runs on each pull request, and the gate that runs after a merge when the
project has one, both in the topics of `claude_docs/topics/` that cover CI and the
release; the label that the dependency bot puts on its pull requests, in its config.

- A metric whose record the project does not have is left out, and the report says so.
- The window is the number of runs, pull requests or releases read, or the days they
  span: name it beside the value.
- The time of a run is the duration the CI records, in minutes rounded down; when only a
  start and a last update exist, their difference, which a rerun lengthens by its wait.
  Say so when a rerun counts.
- A median and a 90th percentile are read on the sorted values: the value at the index
  n × 0.5 and n × 0.9, rounded down and counted from 0, for n values.
- The five metrics of DORA are marked as such: change lead time, deployment frequency,
  failed deployment recovery time, change fail rate and deployment rework rate
  (`dora-team/dora.dev`, `hugo/content/guides/dora-metrics/_index.md`, commit 7a6be973,
  2026-03-12). A project without deployments of its own counts each release as one.

## Feedback

- **The time of CI on a pull request**, in minutes, at the median and the 90th percentile.
  - Record: the completed runs of that pipeline that a pull request started.
  - Window: the last 100.
  - Computed: the time of each run; the count, the median and the 90th percentile.
  - Wrong when: a run cancelled before its end, by a newer push or by hand, counts short.
- **The time of the gate after a merge, and its reds.** A red gate is a change that failed
  after its merge, not a deployment that required immediate intervention: its reds are
  only a proxy of the change fail rate of DORA.
  - Record: the completed runs of the gate on the default branch.
  - Window: the last 100.
  - Computed: the count of runs, the count of those that failed, and the median time.
  - Wrong when: a flaky test makes a red of a change that did not fail.

## Stability

- **The failures and the reruns of each pipeline on the default branch.** A rerun that
  turned green is a flaky test until proven otherwise.
  - Record: the completed runs on the default branch, of every pipeline.
  - Window: the last 200, every pipeline together.
  - Computed: for each pipeline, the count of its runs, of its failures and of its reruns.
  - Wrong when: a pipeline that runs seldom has few runs in the shared window; a run rerun
    until green counts as a success, so its reruns are read beside its failures.
- **The time from a red to the next green**: for each pipeline on the default branch, the
  hours from its first red to its next green. A metric of CI, not of DORA.
  - Record and window: the same runs, the last 200.
  - Computed: for each pipeline, in the order its runs were created, the first failure
    opens a red and the next success closes it; each red gives its hours, rounded down.
  - Wrong when: a red still open at the end of the window is left out, so the value is low
    while an outage lasts.

## Delivery

- **The deployment frequency of DORA**: the deployments of the last 90 days, and the days
  since the last one.
  - Record: the deployments to production where the project records them; for a project
    without deployments of its own, the published releases.
  - Window: 90 days, within the last 100 of them.
  - Computed: the deployments in the window; the days since the newest one.
  - Wrong when: a pre-release, or a release that no deployment took, counts as one.
- **The change lead time of DORA**: the hours from the commit of a change to the first
  deployment or release after its merge, at the median and the 90th percentile.
  - Record: the merged pull requests and their first commits; the deployments as above.
  - Window: the last 200 merged pull requests, against the last 100 deployments.
  - Computed: for each pull request, the first deployment after its merge, and the hours
    from its first commit, rounded down; the count, the median and the 90th percentile.
  - Wrong when: counted from the merge, it leaves out the time before it, and is a lower
    bound: the report says so. A merge not yet deployed is left out, and a deployment
    need not hold every merge before it: both make the value a lower bound too.
- **The failed deployment recovery time of DORA**: the hours from a deployment that failed
  and required immediate intervention to the deployment that recovered it, at the median.
  - Record: the deployments and their failures, only where the project records both.
  - Window: the failed deployments of the last 90 days.
  - Computed: for each failure, its hours, rounded down; the count and the median.
  - Wrong when: a failure still open is left out, so the value is low while it lasts.
- **The deployment rework rate of DORA**: the ratio of the deployments that were unplanned
  but made to fix an incident in production.
  - Record: the deployments marked as fixes of an incident; "not measured" when none are.
  - Window: the deployments of the last 90 days, as above.
  - Computed: the count of the marked ones, the count of all, and their ratio.
  - Wrong when: a fix that is not marked counts as planned, so the value is low.

## Dependencies

- **The open pull requests of the dependency bot**, and the age of the oldest, in days.
  - Record: the open pull requests that carry the label of the dependency bot.
  - Window: all those open today.
  - Computed: their count; the days since the oldest was opened, rounded down; 0 if none.
  - Wrong when: a pull request of the bot without its label is not counted.
