<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0107. A job that writes or holds a key installs only the tools of the root

- Status: Accepted
- Date: 2026-12-16
- Area: `ci`
- Decided by: Claude, approved by user

## Context

A runner of GitHub gives every step passwordless `sudo`, and a compromised action "would
have access to all secrets" (`github-hosted-runners.md:80` and `secure-use.md:131-133`
of `github/docs` at `c5b9dcb2f554`, read by the security audit
`claude_docs/reports/security/2026-12-16-contents-write-keys.md`, T2 and proposal 3). So
any code in a job, before or after the step that makes the token, can take the private
key of its App, and use it until the owner rotates it. Compare of Settings and Publish of
monadOS Release used the setup action with `modules` at its default, `true`, and so
installed cold, at each run, the tools of every module and what they resolve (Rust and
two crates built by `cargo`, Node and its npm packages, Python and its PyPI packages,
Go), while `task settings:check` needs only the `gh` and `jq` of the root, and
`release:publish` the `gh` it builds with Nix. The user approved proposal 3, option B,
on 2026-12-16.

The job ISO of monadOS holds no key of an App, but `id-token: write` and
`attestations: write`: any of its steps can ask GitHub for the OIDC token that signs the
attestation of the ISO, the one proof that `release:publish` checks before it publishes
(`claude_docs/topics/release.md`). It used the setup with `modules` at its default too,
while `scripts/test/iso` resolves only `nix` and `scripts/release/build` only `git` and
Nix. B read only the jobs with an environment; the review
`claude_docs/reports/reviews/2026-12-16-lane-ci.md` (finding 1, blocking) found the job
ISO outside it, so this draft of the lane was rewritten in place (`claude_docs/README.md`,
"The register"), with the fix that review proposed, which the user approved with its
findings 1 to 8 on 2026-12-16.

## Drivers

1. Secure, from principle 16: only what the job runs runs beside its key or the identity
   that signs.
2. Fail loud, from principle 11: a job that writes or holds a key whose setup step brings
   the toolchain back fails `task check`.
3. Essential only, from principle 10: one input, and a rule beside the one of the
   alerts.

## Options

The status quo, B and C are the options of proposal 3 of the audit, with its scores out
of 5; D and E came from the review, unscored:

| Option | Secure | Fail loud | Essential |
| --- | --- | --- | --- |
| Status quo (2.75) | every tool of every module, resolved again at each run, beside the keys of `monad-settings` and `monad-release` and the identity that signs the ISO | nothing to fail | no: a cold `task bootstrap` the jobs do not use |
| B. `modules: false` on the setup of Compare and Publish, and a rule in `tools/maps` on each job with an `environment` (4.50) | the two keys as D; the job ISO keeps every tool of every module beside its identity | for the two keys only: the job ISO passes | an input and a few lines of template |
| C. B without the rule (4.45) | as B, until the next job with a key forgets it | no | an input |
| D. B, `modules: false` on the job ISO too, and the rule on each job that writes or holds a key, by the template `writes` that the rule of `cache-mode` reads | what stays is mise, the `gh`, `jq` and `task` of the root and, for Publish and ISO, `cachix/install-nix-action` and Nix | yes: the job ISO without the line fails, as each step of an `alert` (reproduced, see "Risks") | one line more than B, and a template the rule of `cache-mode` already keeps |
| E. B, and the attestation signed in another job, by the input `subject-digest` of `actions/attest` | none gained: that job would attest the artifact the job ISO uploads, so code in the job ISO decides what is attested either way (`claude_docs/topics/release.md`) | as B | one job more |

## Decision

- Chosen: D. Compare, Publish and the job ISO pass `modules: false`. In the `docs:check`
  of `tools/maps`, the template `setup` tells a step that uses the setup action, by the
  end of its path and with its `@ref` dropped, as `root` when it passes `modules: false`
  and `every` otherwise; each step of a job that the template `writes` marks, the one the
  rule of `cache-mode` reads (an environment, a permission `write`, or a secret named in
  the job or in the `env` of its workflow), must not be `every`, but in a job `alert`,
  which the rule of I8 (ADR 0101) holds to the same through the same template, with its
  own reason: an alert must not fail where the red it reports failed. The rule reads the setup action only: a `run:`
  step that installs the tools itself, such as `task bootstrap` or `mise install`,
  passes it, as the rule of I8 reads only the forms that `claude_docs/topics/ci.md`
  lists, since gomplate has no parser of the shell; I2 keeps each `run:` to one task or
  one script, and each audit reads them.
- Why it wins: it wins over the status quo on every driver; over B on secure and fail
  loud, for the identity that signs the ISO, at the cost of one line; over C on fail
  loud; over E on secure, which E does not change. Renovate and Propose, the other jobs
  with an environment, run no setup: the third-party code beside their keys is the job
  itself (the image of Renovate, `create-pull-request`).
- Details: `claude_docs/topics/ci.md`, "The jobs" and "Built to last", and
  `claude_docs/topics/release.md`, the job ISO.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | secure | `settings.yml`, `monados-release.yml` and `monados.yml` at `e81ae00` passed no `modules`, whose default is `"true"` (`.github/actions/setup/action.yml`) | the keys and the identity of the jobs were worthless |
| B | secure and fail loud, for the job ISO | `.github/workflows/monados.yml` gives the job ISO `id-token: write`, and B passed its setup with no `modules` (review `claude_docs/reports/reviews/2026-12-16-lane-ci.md`, finding 1) | the job ISO held no identity that signs |
| C | fail loud | a fifth job with a key, or a setup step added later, would bring the whole toolchain back in silence | the jobs with a key never changed |
| E | secure | `topics/release.md`: code in the job ISO decides the digest; SLSA Build Level 3, the isolation that would change it, ADR 0073 rejected | ADR 0073 were superseded by a build isolated from the job that runs the tests |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| `task release:publish` needs a tool of a module | the script builds its `gh` with Nix and calls no `mise` | on 2026-12-16, with the mise CI pins (2026.12.4, `scripts/ci/install-mise --print-version`), only the tools of the root installed by `scripts/bootstrap` in an empty data folder, and Go missing, `task release:publish -- --help` ran in `monados/`, exit 0; past `--help` only monadOS Release shows it, and its `alert` is loud |
| `task test:iso` or `task release:build` needs a tool of a module | `scripts/test/iso` and `scripts/iso/build` resolve only `nix`, `scripts/release/build` only `git` and Nix, each with `type -P`; `task` in `monados/` runs with the tools of the root only, as the row above shows | only the first run of monadOS on `main` that holds this change: a red job ISO opens the issue of its `alert`, and `stable` waits for a green one |
| `task settings:check:read-only` needs a tool of a module | `scripts/settings` resolves only the `gh` and `jq` of the root | the alerts of every workflow already run the root `scripts/ci/alert` that way |
| The rule never fails | each breach made in a scratch copy | nine failed with their message on 2026-12-16 (`claude_docs/reports/reviews/2026-12-16-implementation-contents-write-keys.md`); on 2026-12-17 the rule on `writes` failed on the job ISO without the line, and on the alert of `ci.yml` with `modules: true`, and passed with the line (`claude_docs/reports/reviews/2026-12-17-implementation-lane-ci.md`) |
| A job that writes or holds a key installs the tools of the modules by a `run:` step | none in the rule: a script can install them out of its sight | the critic of `claude_docs/reports/reviews/2026-12-16-implementation-contents-write-keys.md` put `run: mise install --locked` in Compare, and `run: task bootstrap`, and both passed `docs:check`: a hope until the next audit |
| A job holds a credential that `writes` does not count, as a token read from a file | ADR 0027 puts every App key in an environment, and `writes` counts a secret named anywhere and each permission `write` (ADR 0094) | a hope that no credential reaches a job another way |

## Confirmation

- `task check`, through the `docs:check` of `tools/maps`, fails when a step of a job that
  writes or holds a key, by the template `writes`, uses the setup action without
  `modules: false`; a `run:` step that installs tools passes.

## Critique

- `claude_docs/reports/reviews/2026-12-16-implementation-contents-write-keys.md`, section
  "Independent critique", at the full level: 13 findings in two rounds, all accepted.
  Its strongest objection, important: the rule reads only the setup action, so a job
  with an environment that installs the tools of the modules in a `run:` step passes
  `task check`, and the driver claimed more. It ended accepted: the driver, the rule,
  the risks and the confirmation say what the rule reads. Next, Publish runs the setup
  action of the commit it publishes, so the consequence below waits for the first green
  commit after this change.
- `claude_docs/reports/reviews/2026-12-17-implementation-lane-ci.md`, section
  "Independent critique", at the full level, with its mutation trial: 7 findings, all
  accepted. Its strongest objection against this decision, minor: every `alert` holds
  `issues: write`, so the rule on `writes` caught an alert without `modules: false`
  first, with the reason of a key, and the rule of I8, with its own reason, could no
  longer fire. It ended accepted: the rule skips the jobs `alert`, which the rule of I8
  holds, and a breach of each was seen to fail with its own message. Its runner-up, the
  rule on an environment or `id-token: write` alone, loses on fail loud: a future job
  with a secret or another permission `write` would pass. The mutation trial left the
  rule narrowed back to an environment alive on a tree that keeps the line, as each rule
  of `tools/maps` (`claude_docs/topics/ci.md`, "Open points").

## Consequences

- Compare, Publish and the job ISO no longer install the tools of every module: no cold
  `task bootstrap` in any of them. Compare and the job ISO at once; Publish only from
  the first published commit that holds this change, since it checks out the commit it
  publishes and runs that commit's `.github/actions/setup`. An older one has no input
  `modules`, so the runner only warns of it (`Unexpected input(s)`,
  `src/Runner.Worker/ActionRunner.cs:235` of `actions/runner` v2.339.1) and runs
  `task bootstrap` beside the key, as before.
- A new job that writes or holds a key and needs a tool of a module needs a decision
  first.

## Revisit when

- A job that writes or holds a key needs a tool of a module.
