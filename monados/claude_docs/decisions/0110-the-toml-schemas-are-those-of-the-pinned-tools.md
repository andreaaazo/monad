<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0110. The TOML schemas are those of the pinned tools, and no other is fetched

- Status: Superseded by 0122
- Date: 2026-12-25
- Area: `ci`
- Decided by: the session `manager-sessioni-claude`, which the user delegated

## Context

- Tombi took its schemas from SchemaStore, a site of others, at the `main` of each project.
  That of mise changed 100 times in a month.
- With no network and no cache `task check` failed: CI, which has no cache, was red once.
- Analysis: `claude_docs/reports/devops/2026-12-25-schemas-copies-untested-scripts-and-the-long-run.md`, proposal 2.

## Drivers

1. Reproducible (principle 5): `task check` changes its answer only with a commit.
2. Fail loud (principle 11): a wrong key is refused.
3. Essential (principle 10).

## Options

| Option | Reproducible | Fail loud | Essential |
| --- | --- | --- | --- |
| Status quo | no: ten files follow a `main` | yes | nothing |
| A. Only the schemas Tombi carries | yes, with no network | nine files of ten unchecked (run) | one line |
| B. A, and mise and Ruff at their tags | yes; GitHub, with no cache | one file unchecked, `.codex/config.toml` | 25 lines |
| C. Copies of the schemas here | yes, with no network | as B | 750 KB, new at each update |
| D. `TOMBI_OFFLINE` | no: it depends on the cache | with no cache validates nothing, green (run) | one line |

## Decision

- Chosen: B. In `../tools/checks/config/toml/tombi.toml` the catalog is the one inside Tombi,
  and two `[[schemas]]` are those of mise and Ruff at the pinned tag.
- A manager of `../.github/renovate.json` moves both, in the pull request of the tools.
- Why it wins: it alone keeps 1 and 2 with nothing copied. It loses to A and C on the
  network: each run of CI asks GitHub, in Checks.
- Details: `claude_docs/topics/ci/checks.md`, "JSON, YAML and TOML".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 1 | the red of Codex | the catalog had versions |
| A | driver 2 | mise only warns of an unknown key (pinned source) | mise and Ruff refused each wrong key |
| C | driver 3 | 548 KB and 200 KB | GitHub turned this red |
| D | driver 2 | trial | it failed with no cache |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| Tombi reads other schemas, or none | a wrong key is refused; the catalog is compared | `test_check.py` |
| GitHub does not answer: a red | it says to run it again | `test_check.py` |
| A release has no schema there | the lint fails | trial, 404 |
| Renovate leaves a schema behind | each is of the pinned version | `test_check.py` |

## Confirmation

- `../tools/checks/scripts/toml/test_check.py`, in `toml:check`: a wrong file is refused, then
  with no network too; with no schema a right one is red.

## Critique

- Strongest objection: the test stayed green with the catalog of SchemaStore back
  (important). Accepted: the test compares the catalog.

## Consequences

- `.codex/config.toml` of Armorer has no schema; `REUSE.toml`, `statix.toml` and two agents
  of Codex had none. Nor has a `mise.*.toml`.

## Revisit when

- GitHub turns Checks red by a schema, once: then C.
- Tombi carries the schemas of mise and Ruff.
