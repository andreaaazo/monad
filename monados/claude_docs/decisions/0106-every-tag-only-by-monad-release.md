<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0106. Only `monad-release` creates, moves or deletes a tag, any tag, and `release:publish` checks that a release made before holds the attested ISO (supersedes 0104)

- Status: Accepted
- Supersedes: 0104
- Date: 2026-12-16
- Area: `release`
- Decided by: user

## Context

ADR 0104 (the user decided on 2026-12-16) chose a tag ruleset on `refs/tags/monados-*`,
with `monad-release` Exempt, and a check in `release:publish`: the tag counts as
published only by its exact name, and then `gh release verify-asset` must find the ISO
just verified. The ruleset was not made yet. The security audit
`claude_docs/reports/security/2026-12-16-contents-write-keys.md` (T3, proposal 2) read
two facts ADR 0104 did not weigh: GitHub attests a release made by any key, so
`verify-asset`, the first check of the notes, passes on a release under another tag,
which can be marked latest; and Nix 2.35.6 resolves `stable` by asking GitHub for a bare
name (`src/libfetchers/github.cc:412-430` of `NixOS/nix` at `2.35.6`). ADR 0104 did not
reject `~ALL`: its options named only `monados-*`. The user decided on 2026-12-16 that
the ruleset covers every tag.

## Drivers

1. Secure by default, from principle 16: no key but `monad-release` makes a tag, so a
   release, and the ISO under a tag is the one monadOS attested.
2. Fail loud, from principle 11: a tag with no release, or a release made before that
   does not hold the attested ISO, stops `stable` with a message.
3. Essential only, from principle 10: a setting and a few lines of a script.

Constraints: one GitHub App per job that writes (ADR 0027, the user decided); `stable`
moves only through monadOS Release (ADR 0040, the user decided); the settings of GitHub
are made by hand and recorded by `task settings` (ADR 0108).

## Options

The options of proposal 2 of the audit, with its scores out of 5, beside the check of
ADR 0104:

| Option | Secure | Fail loud | Essential |
| --- | --- | --- | --- |
| Status quo: no tag ruleset, the check of ADR 0104 (3.40) | no: any key that writes contents makes a tag and a release under any name | yes, for the tag of the release only | yes |
| ADR 0104: a ruleset on `refs/tags/monados-*`, and the check (3.95) | a release under another tag, marked latest, is still possible, and passes `verify-asset` | yes | yes |
| A ruleset on every tag, `~ALL`, and the check (4.30) | no key but `monad-release` makes a tag, so a release: "Restrict creations" refuses it to all but the bypass list (`available-rules-for-rulesets.md:25-27` of `github/docs` at `dc428f9a2c66`), and a release needs its tag | yes | yes: the same setting, one word apart |
| The same, and `release:publish` checks the author of a release made before and the commit of its tag (3.85) | as above while the ruleset holds, more while it is off | yes | more lines, which refuse nothing more while the ruleset holds |
| The check only | the tag is still made by another key; the release stays red until the owner removes it | yes | yes |
| The ruleset only | while it is off, the code trusts any tag | no | yes |

## Decision

- Chosen: the ruleset on every tag, and the check. The owner makes on GitHub the tag
  ruleset `all-tags`: target `tag`, include `~ALL` ("Include all tags"), the rules
  `creation`, `update` and `deletion`, and `monad-release` "Exempt" in its bypass list,
  as in `stable-branch-release`; `task settings` records it. The steps are in
  `claude_docs/reports/reviews/2026-12-16-implementation-contents-write-keys.md`. In
  `release:publish`, the tag counts as published only by its exact name, and on that
  path `gh release verify-asset` must show that the release holds the ISO just verified
  before `stable` moves; a tag with no release fails with its own message, which names
  the ruleset `all-tags`. `release:publish` does not check the author of a release made
  before, nor the commit of its tag, while the ruleset holds (the user decided on
  2026-12-16, ADR 0104).
- Why it wins: it closes a rogue release under any name and a tag `stable` for the same
  setting as ADR 0104, not made yet, so the change costs nothing; with the check, a tag
  that appears anyway stops `stable` loudly. It loses on convenience: every tag, not
  only `monados-*`, needs the ruleset set to Disabled before the owner makes or deletes
  one; no other tag exists or is planned.
- Details: `claude_docs/topics/release.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | secure | any contents key makes a tag and a release (T3 of the audit) | no key but `monad-release` wrote contents |
| ADR 0104, `monados-*` | secure | GitHub attests a release made by any key, so `verify-asset` passes on a release under another tag, marked latest (T3 of the audit) | a tool or a workflow needed a tag other than `monados-*`: none does (`grep` of `.github/` and the `scripts/` folders for `git tag`, `refs/tags`, `/git/refs` and `release create` finds only `release:publish`, 2026-12-16) |
| The check of the author and of the commit of the tag | essential | while the ruleset holds, only `monad-release` makes a tag, so it refuses nothing more, inferred; the user decided on 2026-12-16 to make the ruleset first (ADR 0104) | the ruleset is turned off for long: then `/implementa` adds the check (the user decided on 2026-12-16) |
| The check only | secure | the tag is still made by another key, and the release stays red until the owner removes it | no other key wrote contents |
| The ruleset only | fail loud | the owner can turn a ruleset off (`enforcement: disabled`, "Create a repository ruleset" of `repos.json`), and the code would then trust any tag | a ruleset could be set so that its owner could not turn it off |
| The digest of `gh release view`, from ADR 0104 | secure | a digest GitHub reports, against `verify-asset`, which checks the attestation GitHub signs for an immutable release | the release attestation went away |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The ruleset is made wrong: another pattern, Always instead of Exempt, a rule left out | `task settings` records it | the diff of `task settings` shows its `target`, `conditions`, `bypass_actors` and `rules`; then Settings fails when its conditions or rules leave the file, and `task settings:check` when its bypass list does (ADR 0108) |
| A release made first by another key with the attested ISO, its own notes or another commit under the tag | the ruleset | none in the code while the ruleset holds: the release attestation names no author; a hope until the owner makes the ruleset |
| `verify-asset` refuses a good release, or GitHub does not answer and the owner deletes a good release, whose tag can never be used again | the message says to start monadOS Release again before deleting anything | on 2026-12-16 the release attestation of `monados-20261214.7e15659d58b2` named its ISO with the digest GitHub reports (ADR 0104); `verify-asset` reports an error of the API as "no attestations found" (`verify_asset.go` of `cli/cli` at `v2.106.1`), so for the second a hope that the owner reads the message |
| A tool needs a tag other than `monados-*` | none needed today | the `grep` above; such a tool fails loud at its first tag |
| An older commit is chosen, whose own `release:publish` has neither check | none in the code | a hope until a commit after the merge is green in CI and monadOS (an open point of `claude_docs/topics/release.md`) |

## Confirmation

- None in `task check` or `task test:unit`: the check is in a Bash script, and a test of
  one with a stub `gh` would be a new level of test (principle 13); the ruleset is a
  setting. Once `task settings` records it, Settings and `task settings:check` fail when
  GitHub leaves it.

## Critique

- `claude_docs/reports/reviews/2026-12-16-implementation-contents-write-keys.md`, section
  "Independent critique", at the full level: 13 findings in two rounds, all accepted.
  It found no fault in this ADR. Its strongest objection, as the runner-up: the pattern
  of ADR 0104, `monados-*`, since only the owner installs the ISO and verifies its
  attestation on the tag scheme the owner knows, and one string, `heads/stable` in
  `modules/nix/updates.nix`, would remove the doubt of a bare `stable` without the
  friction on every tag. It stands: the user decided `~ALL` with the reason of the
  audit, and that string is a change of `modules/nix`, left to its lane by the audit's
  "Next". Next, the steps lacked "Block force pushes", which GitHub ticks by default;
  they now untick it, so the rules are the three above.

## Consequences

- The owner cannot create, move or delete any tag: to delete the tag of a release, the
  owner first sets `all-tags` to "Disabled", and to "Active" again after.
- A release that another key made first, with another ISO, or a tag with no release,
  stops `stable` with exit 65, and its `alert` opens an issue. The tag name of a deleted
  immutable release can never be used again (`immutable-releases.md:22` of
  `github/docs`), so that commit is never released and `stable` waits for the next green
  commit.

## Revisit when

- A tool or a workflow needs to make a tag of its own.
- The ruleset is turned off for long: `/implementa` adds the check of the author and of
  the commit of the tag (the user decided on 2026-12-16).
- GitHub lets the owner of a personal repository set a ruleset that the owner cannot
  turn off.
