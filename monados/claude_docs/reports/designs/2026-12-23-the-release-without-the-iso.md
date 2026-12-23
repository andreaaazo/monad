<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of the release without the ISO, 2026-12-23

- Skill: /progetta
- Commit read: `d142141`

## Summary

A release keeps its tag, notes and `stable`, and holds no file. The job ISO only runs
`test:iso`; a person builds the ISO from `stable`, by the steps moved from
`scripts/release/publish` to `installer/README.md`. Level: full, for the release.

## Goals

Past 2 GiB, GitHub's limit for a file, the ISO stops the release and `stable`. Every part of
the request holds; "senza limite" but for the disk of the runner.

- G1, a green commit is released, whatever its ISO weighs: the first release after increment 2.
- G2, each merge builds and tries the ISO: the job ISO, and its rule of `tools/maps`.
- G3, a person builds what CI tried: `github:` and Git give one derivation, Nix's exact recipe
  (verified).
- G4, the steps are said once, and name what the machine has:
  `testTheStepsNameWhatAnInstalledMachineHas`.

Asked: where an ISO comes from, "Costruita da stable (Recommended)" (ADR 0066); where the steps
go, "installer/README.md (Recommended)" (ADR 0067). Weights: Resilient, Verifiable, Secure,
Essential.

## Non-goals

- The private server; the red of `test:iso`, another session's.
- A faster compression than `xz`, chosen for the 2 GiB: `/perf-analizza`.

## Choices

### 1. What the job ISO keeps

| Option | Resilient | Verifiable | Secure | Essential |
| --- | --- | --- | --- | --- |
| Status quo | red past 2 GiB | attested | two writes | an upload each merge |
| No limit, still attested | yes | a signature nobody reads | two writes | a copy of the ISO |
| **`test:iso`, and a rule on the job** | yes | the same recipe | none | a rule |
| `test:iso`, no rule | yes | the job can go unseen | none | the least |

- Why it wins: nothing reads the checksum, the attestation or the artifact any more. They go,
  with `verify-asset` and the size. The rule replaces the one on the attestation, which also
  held that the job existed.
- The attestation also proved that the commit was of `main`, and its ISO tried. Now `choose`
  proves both, with `--event push`: today it also takes the runs of a fork whose branch is
  `main` (reproduced on `cli/cli`).
- Risk, a full runner: a hope. Confirmation: the rule, seen red on four breaches.

### 2. How `release:publish` checks itself

| Option | Resilient | Verifiable | Secure |
| --- | --- | --- | --- |
| **The release is immutable** | one call | GitHub signs tag and commit | writes contents only |
| And `gh release verify` | a call more | the same signature | reads attestations |
| And the commit of the tag | a call more | what `all-tags` holds | the same |

- With no file `gh` makes the release in one call (`create.go`): run again, it only moves
  `stable`. The user refused the third on 2026-12-16.
- `publish` makes the tag, in today's form; `actions: read` goes to Choose.
- Risk, a workflow changed on `main` after the green commit: GitHub documents a refusal
  (`rest/releases`), yet one passed on 2026-12-21, its file the same on `stable`. Then a newer
  green commit goes. Confirmation: monadOS Release.

### 3. The steps

- Where: ADR 0067. The notes keep one line, the link at their tag: a person looks for an
  installer among the releases.
- New: build from `stable` or a tag; keep the stick, for a repair. Gone: the check of the file.
- A unit test compares four commands with the evaluated machine; the firmware has none, as
  today. Rejected: a generated page (principle 12).

### 4. The first release after the merge

The last green commit, `f7914bd`, is older: the new workflow gives its script no folder, and it
stops (reproduced).

| Option | Resilient |
| --- | --- |
| Nothing | a red Sunday |
| **monadOS Release by hand before increment 2** | Publish is then skipped |
| Merge after Sunday 27 | the same, later |

- It leaves a last ISO, the first with `installer enroll`.

## Conflicts

Without Nix, only an older ISO: Secure and Essential win over Resilient (the user decided).

## Pre-mortem

1. The only PC does not start, and none has Nix: keep the stick; choice 4.
2. The release takes an older commit: choice 4.
3. A run not of `main` is released: `--event push`.

## Doors and blast radius

- One-way: a release without its ISO (1, 2), and that of `f7914bd` (4). Migration: "Rollout".
  Backup: the tag, which rebuilds the ISO. Test: `test:iso`; for `publish`, a false `gh`, its
  six ends ("To decide" 3). If wrong, `stable` and the machines stay, and the `red`
  issue says so.
- Two-way: the rest.

## Surface

None added; four permissions gone.

## Data and code

None.

## Tests

- The PC and CI: `testTheStepsNameWhatAnInstalledMachineHas`, unit (3); the rules on the job
  ISO (1) and the token (2), static.
- CI: `test:iso` (G2); monadOS Release Token (2).

`task check` passes on the whole change in scratch, 488 lines.

## Plan

1. `feat(monados): keep the steps of the installation beside the installer`
   - `installer/README.md`; `installer/iso/tests.nix`; the notes of `scripts/release/publish`;
     `README.md`.
   - `claude_docs/`: `code/installer.md`, `code/modules/boot.md`, `topics/release.md`; the map of
     `CLAUDE.md`.
2. `feat(monados): publish the release without the iso`
   - `scripts/release/`: `build` and its task deleted, `publish`, `choose`.
   - `../.github/workflows/`: `monados.yml`, `monados-release.yml`, `monados-release-token.yml`.
   - `../tools/maps/`: the rule, its usage, the map; `../CONTRIBUTING.md`, with `task docs`.
   - `claude_docs/`: `topics/release.md`, `topics/ci.md`, `topics/ci/github.md`,
     `topics/ci/alerts.md`, `code/installer.md`, `code/scripts.md`, `overview.md`; ADR 0065
     deprecated, its words out of `CLAUDE.md` and `skills.md`.

1 waits for a green `test:iso` (ADR 0051); 2 repairs the size.

## Rollout

- Before 2: monadOS Release by hand.
- After 2: monadOS Release Token and monadOS green, then the release. Read only, run today: `gh release view --json tagName,isImmutable,assets`, `gh release
  verify <tag>`, `gh api repos/andreaaazo/monad/git/ref/heads/stable --jq .object.sha`.
- Then "Attestations" of `monad-release` to "No access"; "Re-run all jobs" of monadOS Release
  Token proves it.
- Signal: the `red` issue. A revert brings the limit back: fix forward.

## To decide

Each recommended, and answered yes:

1. `README.md` names `installer/README.md`: "Sì, così".
2. monadOS Release by hand before increment 2: "Sì, la avvio prima".
3. The new `publish` tried only with a false `gh`: "Sì, basta la prova".
4. A line of `/progetta` on the checks a design removes: "Sì, aggiungila"; written.

## Independent design

It found GitHub's refusal and `actions: read`: taken. It cuts increment 2 in two: the first
cannot be reverted alone. No line in the notes: choice 3.

## Independent critique

- Level: full, because the change is to the release.
- Critic: `.claude/agents/critic.md`.
- Count A: 6 findings: 6 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost:
  139405 tokens, 4 minutes.
- Count B: 5 findings: 5 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost:
  138477 tokens, 3 minutes.
- Plan: it found two facts, the refusal of GitHub and the permission of Publish, and changed
  choices 2 and 4. Cost: 288488 tokens, 7 minutes.
- A1, important: `test:iso` never runs `publish`. Accepted: "Doors", "To decide" 3. held:
  `claude_docs/principles.md`, principle 17.
- A2 and B2, important: the refusal of GitHub was written as sure, against the release of
  2026-12-21. Accepted: a risk of choice 2, and choice 4 rests on the script alone. held:
  `.claude/skills/progetta/SKILL.md`, "Each claim says how sure it is".
- B1, important: `choose` takes the runs of a fork whose branch is `main`. Accepted: `--event push`,
  which excludes them and chooses the same commit today. held:
  `.claude/skills/revisiona/checklist.md`, "A check that is moved or removed keeps what it proved
  before", a third time: "To decide" 4.

## Sources

All read on 2026-12-23, with `gh api`, `git` and `nix eval`.

- `github/docs` at `736ba060`: `about-releases.md`, `immutable-releases.md`,
  `scopes-for-oauth-apps.md`, `modifying-a-github-app-registration.md`,
  `fpt-2026-03-10/releases.json`.
- `cli/cli` v2.107.0: `release/create/create.go`, `release/verify/verify.go`.
- nixpkgs of `flake.lock`: `make-iso9660-image.sh`, `-iso-level 3`: no file limit of 4 GiB.
- Runs 51228611628, 51233188625, 50850744649 of `andreaaazo/monad`.
- Not verified: GitHub's refusal for our App; two builds with the same bytes; the time on a PC;
  the free disk of a runner.
