<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0073. The ISO is tested once, attested by monadOS, then published (supersedes 0042)

- Status: Accepted
- Supersedes: 0042
- Date: 2026-12-16
- Area: `release`
- Decided by: Claude, approved by user

## Context

ADR 0042 rejected `actions/attest` because GitHub already signs an immutable release.
The first release, of 14 December, let that signature be read: its predicate is
`https://in-toto.io/attestation/release/v0.2`, its subjects are the commit of the tag
and the digests of the files, and it names no builder, workflow or run. It proves that
the files did not change after they were published, not that monadOS built the ISO
from that commit, which is what ADR 0042 promised. GitHub documents that artifact
attestations give SLSA v1.0 Build Level 2, free for a public repository.

## Decision

- monadOS tests every commit that reaches `main` and keeps its ISO; monadOS Release runs
  no test and publishes a green commit with the very ISO that was installed in the test
  (the user decided, ADR 0042).
- The job ISO of monadOS attests the ISO with `actions/attest` 4.2.2: a SLSA provenance,
  signed with the identity of the workflow through Sigstore. Only that job has
  `id-token: write` and `attestations: write`.
- `release:publish` verifies it with the pinned `gh` before it publishes: the signer
  `.github/workflows/monados.yml`, the ref `refs/heads/main`, the commit being released,
  and no self-hosted runner. It stops when one does not hold. The token of
  `monad-release` asks to read attestations for this.
- The notes of a release give the command that verifies it.
- The tag and the ISO are named after the date and the commit; GitHub signs the
  immutable release as well.
- `release:publish` stops without `GH_TOKEN`, so the PC never publishes (the user
  decided, ADR 0042).
- Details: `claude_docs/topics/release.md`.

## Rejected

| Option | Why not |
| --- | --- |
| Only the signature of the immutable release | it does not say who built the ISO |
| The same in a reusable workflow, for Build Level 3 | the workflows are restructured for a level that one consumer does not use |
| A key of ours to sign the ISO | a secret to keep, to renew and to lose (ADR 0042) |
| A `release` that runs `release:build` and `release:publish` | from the PC it would publish an ISO that nobody has installed (ADR 0042) |
| `release-please` or `semantic-release` | a version such as `v1.2.0` is for a program others depend on (ADR 0042) |
| The jobs of monadOS Release inside monadOS | one workflow would do two things, and a release would wait in line with the tests (ADR 0042) |

## Consequences

- `monad-release` needs the permission to read attestations, set on GitHub by the user
  before this reaches `main`, or the token cannot be created and the release fails.
- A commit tested before this change has no attestation, and its own `release:publish`
  checks none: until a commit after the merge is green in CI and monadOS, `choose` can
  pick such a commit, and its ISO is released without the check.
