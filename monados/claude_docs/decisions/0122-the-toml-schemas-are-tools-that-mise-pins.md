<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0122. The TOML schemas are tools that mise pins, and a check fetches none

- Status: Accepted
- Supersedes: 0110
- Date: 2026-12-25
- Area: `ci`
- Decided by: the session `manager-sessioni-claude`, which the user delegated

## Context

- ADR 0110 fetched the schemas of mise and Ruff at each run: one red by GitHub, then copies
  here. On 2026-12-25 its 503 turned Checks red twice (#361, #370).
- mise installs a file by its URL (`http:`), with its SHA-256 in `mise.lock`: ADR 0110 did
  not weigh it.

## Drivers

1. Reproducible (principle 5): `task check` changes its answer only with a commit.
2. Fail loud (principle 11): a wrong key or a missing schema is red.
3. Essential (principle 10).

## Options

| Option | Reproducible | Fail loud | Essential |
| --- | --- | --- | --- |
| Status quo | no: two reds in a day | yes | nothing |
| A. Tools of mise | yes, but a download with an empty cache | yes | two entries, a folder of links |
| C. Copies here | yes | yes | 721 KB, new at most releases of mise |
| E. The cache of Tombi, kept by CI | no: 24 hours | offline and empty, green (run) | one more cache |

## Decision

- Chosen: A. `http:mise-schema` and `http:ruff-schema` in `../tools/checks/mise.toml`, at
  the versions of their tools. `lint` and `fmt` give them to Tombi as local files.
- Kept from ADR 0110: the catalog inside Tombi, and no other schema.
- Why it wins over C: driver 3, since its lock, cache, bootstrap and Renovate are those of
  every tool.
- What it loses to C: driver 1 when a lock or mise changes: with an empty cache, four jobs
  download the schemas. Accepted: they download 27 other tools too; mise tries a 503 again
  (run); both reds had a full cache.
- Details: `claude_docs/topics/ci/checks.md`, "JSON, YAML and TOML".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 1 | jobs 160213776431 and 160243500748 | GitHub never failed |
| C | driver 3 | five schemas in mise 2026.12.7 to 12 | a schema turned an empty cache red |
| E | drivers 1, 2 | run | it failed with no schema |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A schema is not installed | exit 69, which says `task bootstrap` | `test_check.py` |
| A tool moves without its schema | the versions are compared; Renovate groups them | `test_check.py`; a lookup of Renovate 44.257.9: one branch |
| The file at the URL changes | its SHA-256 | trial: the install stops |

## Confirmation

- `../tools/checks/scripts/toml/test_check.py`, in `toml:check`: offline, with no cache,
  `lint` and `fmt` refuse a wrong file and a missing schema; the entries are compared whole.

## Critique

- Strongest objection: A does not tie with C on driver 1 (important). Accepted: "What it
  loses to C".

## Consequences

- An update of mise or Ruff asks for `task bootstrap`.
- `tombi.toml` turns `missing-schema-path` off: it looks beside that file. A schema missing
  at the run is still an error.
- `task outdated` cannot check them.

## Revisit when

- A download of a schema turns CI red: then C.
- Tombi carries the schemas of mise and Ruff.
