<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0092. Renovate runs the image `renovate/renovate` of Docker Hub, so it updates itself

- Status: Accepted
- Date: 2026-12-16
- Area: `ci`
- Decided by: Claude, approved by user

## Context

`renovate.yml` pinned `ghcr.io/renovatebot/renovate:44.257.9` by digest, and it never
moved: the Docker datasource of Renovate dates a release only on Docker Hub
(`lib/modules/datasource/docker/index.ts`, `releaseTimestampNote`, at 44.257.9), and
with `minimumReleaseAge: 7 days` and the default `minimumReleaseAgeBehaviour`,
`timestamp-required` (`lib/config/options/index.ts`), an update without a date never
ripens. On 2026-12-16 the dashboard listed 45.35.2 with no branch, while 45.38.0 was out.
The analysis: `claude_docs/reports/devops/2026-12-16-all.md`, proposal 1.

## Drivers

1. Security, from principle 16: the job that holds `workflows: write` gets the fixes of
   its engine, after the same release age as every other dependency.
2. Automatic, from ADR 0062 and I3 of ADR 0091: Renovate moves the pin by itself.
3. Reproducible, from principle 5: the same bytes, pinned by digest.

## Options

| Option | Security | Automatic | Reproducible |
| --- | --- | --- | --- |
| Status quo: `ghcr.io`, by digest | stale engine, 24 days and one major behind, sure | never moves, sure | same digest, sure |
| `renovate/renovate` of Docker Hub, same tag and digest | release age kept, sure | moves with a date from `tag_last_pushed`, sure | the same digest `sha256:d6b65ff3…`, read on Docker Hub on 2026-12-16 |
| A rule `minimumReleaseAgeBehaviour: timestamp-optional` for the image | the quarantine lifted for the widest key | moves, sure | same digest |
| `renovate-version` only, no `renovate-image` | the action still pulls from `ghcr.io` (`src/docker.ts` at v48.0.2), so no date, and no digest | never moves | no digest |
| `overrideDatasource: github-releases` for the image | release age kept | moves | the GitHub releases give no digest, so the pin breaks |

## Decision

- Chosen: `renovate/renovate:<tag>@sha256:<digest>` in `renovate-image`. The action uses
  an image with a tag as it is (`src/docker.ts` at v48.0.2), and Renovate extracts it from
  that input whatever its registry (`known-actions/docker-dynamic.ts` at 44.257.9).
- Why it wins: it alone keeps the release age and the digest and moves by itself. It
  loses nothing measurable: GitHub-hosted runners are not subject to the pull limits of
  Docker Hub (`github/docs`, `data/reusables/actions/jobs/dockerhub-ratelimit-ghr.md`).
- Details: `claude_docs/topics/ci/renovate.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | security, automatic | 44.257.9 from 2026-11-22 to 2026-12-16 (`git log -S` of the pin) | never |
| `timestamp-optional` | security | it lifts the quarantine on the dependency with `workflows: write` | Docker Hub stopped giving `tag_last_pushed` |
| `renovate-version` only | automatic, reproducible | the action's default image is `ghcr.io` | never |
| `overrideDatasource: github-releases` | reproducible | no digest in a release of GitHub | the image were pinned by tag only |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The first pull request brings Renovate 45, a major | its notes break nothing here: onboarding is off, binaries are installed, no `hostRules.dnsCache` | the 45.0.0 notes, read on 2026-12-16; its pull request is in the group `renovate workflow`, which a revert undoes |
| Docker Hub dates a digest by its tag (`releaseTimestampNote`) | the image is updated by tag and digest together | a hope: a tag pushed again would look new |

## Confirmation

- The Dependency Dashboard (issue 5) lists `renovate/renovate`, and a branch
  `renovate/renovate-workflow` proposes the newest 45.x at least 7 days old; each audit
  reads the age of the engine.

## Critique

- `claude_docs/reports/reviews/2026-12-16-chore-claude-docs-and-skills.md`, the review of
  `e81ae00` at the full level, with two critics: no finding against this decision. Both
  critics and the reviewer read the digest of `renovate/renovate:44.257.9` on Docker Hub,
  and it is the one pinned.

## Consequences

- Renovate proposes its own engine about once a week, under the release age.

## Revisit when

- Renovate dates the images of `ghcr.io`.
