<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0104. Only `monad-release` creates the tags `monados-*`, and `release:publish` checks that a release made before holds the attested ISO

- Status: Superseded by 0106
- Date: 2026-12-16
- Area: `release`
- Decided by: user

## Context

The review of `e81ae00` (`claude_docs/reports/reviews/2026-12-16-chore-claude-docs-and-skills.md`,
finding 5) found that no ruleset covers tags, so any token that writes contents can
create a tag or a release: `monad-deps`, `monad-bench`, and `monad-settings`, whose token
gets every permission of its App (ADR 0096). When the tag `monados-<date>.<commit>`
existed, `release:publish` printed "already published", checked only that the release is
immutable, and moved `stable`, without comparing the asset of that release with the ISO
it had just verified against the attestation; and `matching-refs` matches by prefix, so a
longer tag counted as published. The user decided on 2026-12-16 to make the ruleset now,
by hand on GitHub, with the check in `release:publish`, and to send whether
`monad-settings` keeps writing contents to `/security-analizza`.

## Drivers

1. Secure by default, from principle 16: the ISO under a tag of a release is the one
   monadOS attested, whoever made the tag.
2. Fail loud, from principle 11: a tag with no release, or a release made before that
   does not hold the attested ISO, stops `stable` with a message, and never passes in
   silence.
3. Essential only, from principle 10: a setting and a few lines of a script, no new
   key, workflow or level of test.

Constraints: `monad-settings` writes contents (ADR 0096, the user decided); one GitHub
App per job that writes (ADR 0027, the user decided); `stable` moves only through monadOS
Release (ADR 0040, the user decided); the settings of GitHub are changed by hand and
recorded by `task settings` (ADR 0096).

## Options

| Option | Secure | Fail loud | Essential |
| --- | --- | --- | --- |
| Status quo | no: any key that writes contents makes the tag first, and `stable` moves past its release, verified in the code (`scripts/release/publish` at `e81ae00`) | no: "already published", exit 0, reproduced with a stub `gh` | yes |
| A ruleset on `refs/tags/monados-*` only | the tag is refused to all but `monad-release`, by the rule "Restrict creations" (`available-rules-for-rulesets.md` of `github/docs` at `1e6ab0ef577d`); the owner can still set it back, so the code trusts a setting, inferred | no: a tag made while the ruleset is off still passes | yes: one setting |
| The check in `release:publish` only: the exact tag, and `gh release verify-asset` on a release made before | a release with another ISO is refused, reproduced with a stub `gh` and with the pinned `gh` 2.106.1 on the release of 14 December | yes: exit 65, with a message for a tag with no release and one for a release without the ISO | yes: a few lines |
| Both | the tag cannot be made by another key, and if one appears anyway with another ISO or with no release, `stable` does not move | yes | a setting and a few lines |
| The digest of the asset from `gh release view`, compared by the script | as the check, but against the digest GitHub reports for the asset (`pkg/cmd/release/shared/fetch.go:76` at `v2.106.1`), with no signature | yes | a comparison written by hand |
| Both, and the check of the author of a release made before and of the commit of its tag | as both, and a release made first by another key with the attested ISO stops `stable` too, even while the ruleset is off: `gh api repos/andreaaazo/monad/releases/tags/monados-20261214.7e15659d58b2` gave on 2026-12-16 the `author` `monad-release[bot]` and the `target_commitish` `7e15659d58b2…`, and `git/ref/tags/` of that tag a `commit` object at that sha; the pinned `gh` reads both (`author` and `targetCommitish` in `pkg/cmd/release/shared/fetch.go` at `v2.106.1`) | yes | a setting and more lines, which refuse what the ruleset already refuses while it holds |

## Decision

- Chosen: both. The owner makes on GitHub a tag ruleset on `refs/tags/monados-*` that
  restricts creations, updates and deletions, with `monad-release` "Exempt" in its bypass
  list, as `stable-branch-release` has it, and `task settings` records it. In
  `release:publish`, the tag counts as published only by its exact name, and on that path
  `gh release verify-asset` must show that the release holds the ISO just verified before
  `stable` moves. `release:publish` does not check the author of a release made before,
  nor the commit of its tag: the user decided on 2026-12-16, answering finding 1b of the
  critic (`claude_docs/reports/reviews/2026-12-16-implementation-chore-claude-docs-and-skills.md`,
  "To decide"), to make the ruleset first, and `/implementa` adds that check if the
  ruleset is ever turned off for long.
- Why it wins: it is the only option that both stops the tag and fails loudly when a
  tag with another ISO, or with none, appears anyway, at the cost of a setting beside the
  few lines of the check; the ruleset alone loses on fail loud, the check alone leaves a
  red release where the ruleset would have refused the tag. A release made first by
  another key with the attested ISO, its own notes, other assets or another commit under
  the tag, passes the check: only the ruleset stops it. Against both with the check of
  the author, it loses on secure only while the ruleset is off, and saves the lines of a
  check that, while the ruleset holds, refuses nothing more.
- Details: `claude_docs/topics/release.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | secure | a release made first by another key moves `stable`: "already published", exit 0, reproduced with a stub `gh` on 2026-12-16 | no key but `monad-release` could write contents |
| The ruleset only | fail loud | the owner can turn a ruleset off ("You can change a ruleset's enforcement status without deleting the ruleset", `about-rulesets.md` of `github/docs` at `82fb420ff85c`; `enforcement` takes `disabled`, "Create a repository ruleset" of `src/rest/data/fpt-2026-03-10/repos.json`), and the code would then trust any tag | a ruleset could be set so that its owner could not turn it off |
| The check only | secure | the tag is still made by another key, and the release stays red until the owner removes it | no other key wrote contents |
| The digest of `gh release view` | secure | a digest that GitHub reports, against `verify-asset`, which checks the attestation GitHub signs for an immutable release, and which the notes already tell users to run | the release attestation went away |
| Both, and the check of the author and of the commit of the tag | essential | while the ruleset holds, only `monad-release` creates a tag `monados-*` ("Restrict creations", `available-rules-for-rulesets.md` of `github/docs` at `1e6ab0ef577d`), so the check refuses nothing more, inferred; the user decided on 2026-12-16 to make the ruleset first | the ruleset is turned off for long: then `/implementa` adds the check (the user decided on 2026-12-16) |
| `monad-settings` that only reads | not weighed here | ADR 0096 rejected it, a choice of the user; its context changed with the tags no ruleset protects, so it goes to `/security-analizza` (the user decided on 2026-12-16) | `/security-analizza` finds that the merge settings are not worth a key that writes |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The ruleset is made wrong: another pattern, the bypass "Always allow", or a rule left out | `task settings` writes it into `.github/settings.json`, and Settings compares it every day | a hope until the owner makes it: then the diff of `task settings` shows its `target`, `conditions`, `bypass_actors` and `rules` |
| `verify-asset` refuses a good release, as one made before the immutable releases | the release of 14 December has its release attestation, and its subjects hold the digest of its ISO | on 2026-12-16 its attestation (`gh api repos/andreaaazo/monad/attestations/sha1:7e15659d58b2ce5daa09b8aa6fbca37fd628ad3f?predicate_type=release`) named `monados-20261214.7e15659d58b2.iso` with `sha256:7005ab4e…`, the digest GitHub reports for that asset, and the pinned `gh` refused a file that was not that ISO |
| GitHub does not answer `verify-asset` or `gh release view`, and the owner deletes a good release, whose tag can never be used again | the message says to start monadOS Release again before deleting anything | `verify-asset` reports an error of the API as "no attestations found" (`pkg/cmd/release/verify-asset/verify_asset.go` at `v2.106.1`), so a red alone does not tell the two apart: a hope that the owner reads the message |
| Another key makes the release first with the attested ISO, and its own notes, other assets or another commit under the tag | the ruleset; the check of the author and of the commit of the tag once the ruleset is turned off for long (the user decided on 2026-12-16) | none in the code: the release attestation names no author (its payload on 2026-12-16); a hope until the owner makes the ruleset (`claude_docs/reports/reviews/2026-12-16-implementation-chore-claude-docs-and-skills.md`, finding 1 of its critic) |
| `verify-asset` runs before GitHub attests a release just made | it runs only on a release made before, never right after `gh release create` | the trial with a stub `gh`: no `verify-asset` on the path that creates |
| An older commit is chosen, whose own `release:publish` has neither check | none in the code: the workflow runs the script of the chosen commit | a hope until a commit after the merge is green in CI and monadOS (an open point of `claude_docs/topics/release.md`) |

## Confirmation

- None in `task check` or `task test:unit`: the check is in a Bash script, and a test of
  one with a stub `gh` would be a new level of test, a decision of its own (principle
  13); the ruleset is a setting. Once `task settings` records the ruleset, Settings fails
  when GitHub leaves it.

## Critique

- `claude_docs/reports/reviews/2026-12-16-implementation-chore-claude-docs-and-skills.md`, the critic of the run that wrote this ADR. The strongest objection,
  important: `verify-asset` proves only that the release holds the ISO, not who made it,
  so Driver 2 claimed that "a release made by another key stops `stable`", which the
  code does not do. It ended in part: Driver 2, the reason it wins and the risks now say
  that only the ruleset stops a release made first with the attested ISO; the user
  decided on 2026-12-16 to make the ruleset first, with no check of the author of the
  release or of the commit of its tag in `release:publish` for now. Its second,
  important: a tag with no release ended at exit 70 with a line of the trap, and an
  error of GitHub reads as another ISO; accepted: both exit 65 with a message that says
  to start again before deleting anything.

## Consequences

- The owner cannot create, move or delete a tag `monados-*`: to delete the tag of a
  release, the owner first sets the ruleset to "Disabled".
- A release that another key made first, with another ISO, or a tag with no release,
  stops `stable` with exit 65, and its `alert` opens an issue. GitHub not answering
  fails the same way, so the owner starts monadOS Release again first. Then the owner
  can delete such a release and its tag, but not reuse the name of the tag of an
  immutable release (`immutable-releases.md` of `github/docs` at `81e32d6ea3c9`), so
  that commit is never released and `stable` waits for the next green commit: the
  ruleset is what keeps the name free.

## Revisit when

- The ruleset on the tags `monados-*` is turned off for long: `/implementa` then adds to
  `release:publish` the check of the author of a release made before and of the commit
  of its tag (the user decided on 2026-12-16).
- `/security-analizza` decides whether `monad-settings` keeps writing contents.
- GitHub lets the owner of a personal repository set a ruleset that the owner cannot turn
  off.
